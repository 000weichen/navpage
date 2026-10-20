// Package scan 扫描局域网中的 HTTP 服务。
package scan

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"navpage/internal/store"
)

// ErrBusy 已有扫描任务在运行。
var ErrBusy = errors.New("已有扫描任务正在进行")

// IconFetcher 获取服务图标（由 icon.Service 实现）。
type IconFetcher interface {
	FetchIcon(ctx context.Context, urls ...string) (string, error)
}

// Result 一个发现的服务。
type Result struct {
	IP      string `json:"ip"`
	Port    int    `json:"port"`
	URL     string `json:"url"`
	Title   string `json:"title"`
	Service string `json:"service"`
	Icon    string `json:"icon"`
	// Name 建议的书签名称（已过滤“307 Temporary Redirect”等无意义标题）
	Name string `json:"name"`
	// Category 服务类别，识别不了时为空
	Category string `json:"category"`
}

// Snapshot 任务状态快照。
type Snapshot struct {
	ID         string    `json:"id"`
	Targets    string    `json:"targets"`
	State      string    `json:"state"` // running | done | canceled
	Total      int       `json:"total"`
	Done       int       `json:"done"`
	Results    []Result  `json:"results"`
	StartedAt  time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt,omitempty"`
}

type job struct {
	mu     sync.Mutex
	snap   Snapshot
	cancel context.CancelFunc
}

func (j *job) snapshot() Snapshot {
	j.mu.Lock()
	defer j.mu.Unlock()
	s := j.snap
	s.Results = append([]Result{}, j.snap.Results...)
	return s
}

// Scanner 管理扫描任务。
type Scanner struct {
	icons        IconFetcher
	client       *http.Client
	DialTimeout  time.Duration
	Concurrency  int
	ProbeWorkers int

	mu   sync.Mutex
	jobs map[string]*job
}

// New 创建扫描器。
func New(icons IconFetcher) *Scanner {
	return &Scanner{
		icons: icons,
		client: &http.Client{
			Timeout: 6 * time.Second,
			Transport: &http.Transport{
				DialContext:       (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
				DisableKeepAlives: true,
				TLSClientConfig:   &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // 局域网设备多为自签证书
			},
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
		DialTimeout:  700 * time.Millisecond,
		Concurrency:  256,
		ProbeWorkers: 16,
		jobs:         map[string]*job{},
	}
}

// Start 启动后台扫描任务。
func (s *Scanner) Start(targets string, ports []int) (Snapshot, error) {
	addrs, err := ParseTargets(targets)
	if err != nil {
		return Snapshot{}, &store.ValidationError{Msg: err.Error()}
	}
	ports, err = NormalizePorts(ports)
	if err != nil {
		return Snapshot{}, &store.ValidationError{Msg: err.Error()}
	}
	if n := len(addrs) * len(ports); n > MaxProbes {
		return Snapshot{}, &store.ValidationError{Msg: fmt.Sprintf(
			"扫描量过大：%d 个地址 × %d 个端口 = %d 次，单次最多 %d 次。请缩小网段或减少端口",
			len(addrs), len(ports), n, MaxProbes)}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, j := range s.jobs {
		snap := j.snapshot()
		if snap.State == "running" {
			return Snapshot{}, ErrBusy
		}
		if time.Since(snap.FinishedAt) > 30*time.Minute {
			delete(s.jobs, id)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	j := &job{cancel: cancel, snap: Snapshot{
		ID: store.NewID(), Targets: targets, State: "running",
		Total: len(addrs) * len(ports), Results: []Result{}, StartedAt: time.Now(),
	}}
	s.jobs[j.snap.ID] = j
	go s.run(ctx, j, addrs, ports)
	return j.snapshot(), nil
}

// Get 查询任务。
func (s *Scanner) Get(id string) (Snapshot, bool) {
	s.mu.Lock()
	j := s.jobs[id]
	s.mu.Unlock()
	if j == nil {
		return Snapshot{}, false
	}
	return j.snapshot(), true
}

// Cancel 取消任务。
func (s *Scanner) Cancel(id string) bool {
	s.mu.Lock()
	j := s.jobs[id]
	s.mu.Unlock()
	if j == nil {
		return false
	}
	j.mu.Lock()
	if j.snap.State == "running" {
		j.snap.State = "canceled"
	}
	j.mu.Unlock()
	j.cancel()
	return true
}

type probe struct {
	ip   netip.Addr
	port int
}

func (s *Scanner) run(ctx context.Context, j *job, addrs []netip.Addr, ports []int) {
	defer j.cancel()
	work := make(chan probe)
	open := make(chan probe, 64)

	var dialWG sync.WaitGroup
	for i := 0; i < s.Concurrency; i++ {
		dialWG.Add(1)
		go func() {
			defer dialWG.Done()
			d := net.Dialer{Timeout: s.DialTimeout}
			for p := range work {
				if ctx.Err() == nil {
					if c, err := d.DialContext(ctx, "tcp", netip.AddrPortFrom(p.ip, uint16(p.port)).String()); err == nil {
						c.Close()
						open <- p
					}
				}
				j.mu.Lock()
				j.snap.Done++
				j.mu.Unlock()
			}
		}()
	}
	go func() {
		// 外层按端口、内层按地址：并发连接分散到不同主机，扫大量端口时不会集中冲击同一台设备
	feed:
		for _, p := range ports {
			for _, a := range addrs {
				select {
				case work <- probe{a, p}:
				case <-ctx.Done():
					break feed
				}
			}
		}
		close(work)
		dialWG.Wait()
		close(open)
	}()

	var probeWG sync.WaitGroup
	for i := 0; i < s.ProbeWorkers; i++ {
		probeWG.Add(1)
		go func() {
			defer probeWG.Done()
			for p := range open {
				if ctx.Err() != nil {
					continue
				}
				if r, ok := s.probeHTTP(ctx, p); ok {
					j.mu.Lock()
					j.snap.Results = append(j.snap.Results, r)
					j.mu.Unlock()
				}
			}
		}()
	}
	probeWG.Wait()

	j.mu.Lock()
	defer j.mu.Unlock()
	sort.Slice(j.snap.Results, func(a, b int) bool {
		ra, rb := j.snap.Results[a], j.snap.Results[b]
		ia, _ := netip.ParseAddr(ra.IP)
		ib, _ := netip.ParseAddr(rb.IP)
		if ia != ib {
			return ia.Less(ib)
		}
		return ra.Port < rb.Port
	})
	if j.snap.State == "running" {
		j.snap.State = "done"
	}
	j.snap.FinishedAt = time.Now()
}

var tlsPorts = map[int]bool{443: true, 5001: true, 8443: true, 8920: true, 9443: true, 10000: true}

var titleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

func extractTitle(body []byte) string {
	m := titleRe.FindSubmatch(body)
	if m == nil {
		return ""
	}
	t := strings.Join(strings.Fields(html.UnescapeString(string(m[1]))), " ")
	if r := []rune(t); len(r) > 60 {
		t = string(r[:60])
	}
	return t
}

func buildURL(scheme string, ip netip.Addr, port int) string {
	if (scheme == "http" && port == 80) || (scheme == "https" && port == 443) {
		return fmt.Sprintf("%s://%s", scheme, ip)
	}
	return fmt.Sprintf("%s://%s", scheme, net.JoinHostPort(ip.String(), strconv.Itoa(port)))
}

// probeHTTP 判断端口上是否是 HTTP(S) 服务，并识别标题、服务名和图标。
func (s *Scanner) probeHTTP(ctx context.Context, p probe) (Result, bool) {
	schemes := []string{"http", "https"}
	if tlsPorts[p.port] {
		schemes = []string{"https", "http"}
	}
	for _, sc := range schemes {
		u := buildURL(sc, p.ip, p.port)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 NavPage-Scanner/1.0")
		resp, err := s.client.Do(req)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
		resp.Body.Close()
		// HTTP 请求打到 HTTPS 端口时，nginx 等会返回 400，换协议重试
		if sc == "http" && resp.StatusCode == http.StatusBadRequest && strings.Contains(strings.ToLower(string(body)), "https") {
			continue
		}
		title := extractTitle(body)
		r := Result{IP: p.ip.String(), Port: p.port, URL: u, Title: title, Service: Fingerprint(title, resp.Header, body)}
		r.Name, r.Category = DisplayName(r), Category(r.Service)
		if s.icons != nil {
			ictx, cancel := context.WithTimeout(ctx, 15*time.Second)
			r.Icon, _ = s.icons.FetchIcon(ictx, u)
			cancel()
		}
		return r, true
	}
	return Result{}, false
}
