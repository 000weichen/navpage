// Package status 定时检测书签地址是否在线。
package status

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Target 是一个待检测的地址。
type Target struct {
	ID    string
	URL   string
	Title string
}

// Change 是一次在线状态变化：连续 FailThreshold 次检测失败判定为离线，之后第一次成功判定为恢复。
type Change struct {
	ID     string
	Title  string
	URL    string
	Online bool
	Error  string
}

// Result 是检测结果。
type Result struct {
	Online    bool      `json:"online"`
	Code      int       `json:"code,omitempty"`
	Latency   int64     `json:"latency"`
	Error     string    `json:"error,omitempty"`
	CheckedAt time.Time `json:"checkedAt"`
}

// Checker 状态检测器。
type Checker struct {
	client      *http.Client
	Interval    time.Duration
	Concurrency int
	// FailThreshold 连续失败多少次才算离线，避免偶尔超时就发通知
	FailThreshold int
	// OnChange 每轮检测后调用一次（有变化时），在检测协程中执行
	OnChange func([]Change)

	mu      sync.RWMutex
	results map[string]Result
	fails   map[string]int  // 连续失败次数
	down    map[string]bool // 已判定为离线（已通知过）
	trigger chan struct{}
}

// New 创建检测器：每 5 分钟一次，并发 10。
func New() *Checker {
	return &Checker{
		client: &http.Client{
			Timeout: 8 * time.Second,
			Transport: &http.Transport{
				Proxy:             http.ProxyFromEnvironment,
				DialContext:       (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
				DisableKeepAlives: true,
				// 只判断可达性，不读取内容；内网服务普遍是自签证书
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
			},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		Interval:      5 * time.Minute,
		Concurrency:   10,
		FailThreshold: 2,
		results:       map[string]Result{},
		fails:         map[string]int{},
		down:          map[string]bool{},
		trigger:       make(chan struct{}, 1),
	}
}

// SetTimeout 修改单次请求超时（测试用）。
func (c *Checker) SetTimeout(d time.Duration) { c.client.Timeout = d }

// Results 返回结果副本。
func (c *Checker) Results() map[string]Result {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]Result, len(c.results))
	for k, v := range c.results {
		out[k] = v
	}
	return out
}

// Trigger 立即触发一次检测。
func (c *Checker) Trigger() {
	select {
	case c.trigger <- struct{}{}:
	default:
	}
}

// Run 循环检测，直到 ctx 结束。
func (c *Checker) Run(ctx context.Context, targets func() []Target) {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		case <-c.trigger:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		}
		c.CheckAll(ctx, targets())
		timer.Reset(c.Interval)
	}
}

// CheckAll 并发检测所有目标，并用新结果替换旧结果（已删除的书签随之清除）。
func (c *Checker) CheckAll(ctx context.Context, ts []Target) {
	out := make(map[string]Result, len(ts))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, c.Concurrency)
	for _, t := range ts {
		wg.Add(1)
		sem <- struct{}{}
		go func(t Target) {
			defer wg.Done()
			defer func() { <-sem }()
			r := c.Check(ctx, t.URL)
			mu.Lock()
			out[t.ID] = r
			mu.Unlock()
		}(t)
	}
	wg.Wait()
	// 正在关闭时所有请求都会失败，不能据此判定离线
	if ctx.Err() != nil {
		return
	}
	c.mu.Lock()
	changes := c.track(ts, out)
	c.results = out
	c.mu.Unlock()
	if len(changes) > 0 && c.OnChange != nil {
		c.OnChange(changes)
	}
}

// track 根据本轮结果更新连续失败计数，返回状态变化（调用方持有 c.mu）。
func (c *Checker) track(ts []Target, out map[string]Result) []Change {
	var changes []Change
	seen := make(map[string]bool, len(ts))
	for _, t := range ts {
		seen[t.ID] = true
		r := out[t.ID]
		if r.Online {
			c.fails[t.ID] = 0
			if c.down[t.ID] {
				delete(c.down, t.ID)
				changes = append(changes, Change{ID: t.ID, Title: t.Title, URL: t.URL, Online: true})
			}
			continue
		}
		c.fails[t.ID]++
		if c.fails[t.ID] >= c.FailThreshold && !c.down[t.ID] {
			c.down[t.ID] = true
			changes = append(changes, Change{ID: t.ID, Title: t.Title, URL: t.URL, Error: r.Error})
		}
	}
	// 已删除或关闭检测的书签不再跟踪
	for id := range c.fails {
		if !seen[id] {
			delete(c.fails, id)
			delete(c.down, id)
		}
	}
	return changes
}

// Check 检测单个地址：先 HEAD，失败或不支持时再 GET。收到任何 HTTP 响应即视为在线。
func (c *Checker) Check(ctx context.Context, url string) Result {
	start := time.Now()
	resp, err := c.do(ctx, http.MethodHead, url)
	// 连接级错误（超时、拒绝、DNS）用 GET 重试也没有意义，直接判定离线；
	// 其他错误（如服务端对 HEAD 直接断开）或 405/501 再用 GET 试一次
	if (err != nil && !isConnErr(err)) || (err == nil && (resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotImplemented)) {
		if resp != nil {
			resp.Body.Close()
		}
		start = time.Now()
		resp, err = c.do(ctx, http.MethodGet, url)
	}
	r := Result{CheckedAt: time.Now(), Latency: time.Since(start).Milliseconds()}
	if err != nil {
		r.Error = describe(err)
		return r
	}
	resp.Body.Close()
	r.Online = true
	r.Code = resp.StatusCode
	return r
}

func (c *Checker) do(ctx context.Context, method, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NavPage-StatusCheck/1.0")
	return c.client.Do(req)
}

func isConnErr(err error) bool {
	var ne net.Error
	var opErr *net.OpError
	var dnsErr *net.DNSError
	return (errors.As(err, &ne) && ne.Timeout()) || errors.As(err, &dnsErr) ||
		(errors.As(err, &opErr) && opErr.Op == "dial")
}

func describe(err error) string {
	var ne net.Error
	var dnsErr *net.DNSError
	msg := err.Error()
	switch {
	case errors.As(err, &dnsErr):
		return "域名解析失败"
	case errors.As(err, &ne) && ne.Timeout():
		return "连接超时"
	case strings.Contains(msg, "connection refused"), strings.Contains(msg, "actively refused"):
		return "连接被拒绝"
	case strings.Contains(msg, "no route to host"), strings.Contains(msg, "unreachable"):
		return "主机不可达"
	}
	if len(msg) > 120 {
		msg = msg[:120]
	}
	return msg
}
