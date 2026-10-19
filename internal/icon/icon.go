// Package icon 抓取网站标题、描述和图标，并把图标缓存到本地。
package icon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html/charset"

	"navpage/internal/netutil"
)

const (
	maxPageBytes     = 2 << 20
	maxIconBytes     = 1 << 20
	maxManifestBytes = 256 << 10
	userAgent        = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36 NavPage/1.0"
)

// Meta 是 /api/meta 的返回结果。
type Meta struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

// Job 是后台图标抓取任务。
type Job struct {
	BookmarkID string
	URLs       []string
}

// Service 负责网页元信息与图标的抓取和缓存。
type Service struct {
	dir       string
	secure    *http.Client
	insecure  *http.Client
	Fallbacks []func(host string) string

	queue   chan Job
	mu      sync.Mutex
	pending map[string]bool
}

var errNoIcon = errors.New("未找到可用图标")

// New 创建图标服务，图标保存在 dir 目录。
func New(dir string) *Service {
	return &Service{
		dir:      dir,
		secure:   newClient(false),
		insecure: newClient(true),
		Fallbacks: []func(string) string{
			func(h string) string { return "https://favicon.im/" + url.PathEscape(h) + "?larger=true" },
			func(h string) string { return "https://www.google.com/s2/favicons?sz=128&domain=" + url.QueryEscape(h) },
		},
		queue:   make(chan Job, 2048),
		pending: map[string]bool{},
	}
}

func newClient(insecure bool) *http.Client {
	tr := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 8 * time.Second,
		MaxIdleConns:          8,
		IdleConnTimeout:       30 * time.Second,
		// 仅用于内网地址：NAS、路由器等普遍使用自签证书
		TLSClientConfig: &tls.Config{InsecureSkipVerify: insecure}, //nolint:gosec
	}
	return &http.Client{
		Transport: tr,
		Timeout:   12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("重定向次数过多")
			}
			return nil
		},
	}
}

func (s *Service) clientFor(u *url.URL) *http.Client {
	if netutil.IsPrivateHost(u.Hostname()) {
		return s.insecure
	}
	return s.secure
}

// get 下载 URL，超过 limit 时：truncate=true 截断返回，否则报错。
func (s *Service) get(ctx context.Context, raw string, limit int64, truncate bool) ([]byte, *http.Response, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, nil, fmt.Errorf("无效地址: %s", raw)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,image/*,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	resp, err := s.clientFor(u).Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, resp, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, resp, err
	}
	if int64(len(b)) > limit {
		if !truncate {
			return nil, resp, errors.New("响应过大")
		}
		b = b[:limit]
	}
	return b, resp, nil
}

func (s *Service) fetchPage(ctx context.Context, raw string) (pageInfo, *url.URL, error) {
	b, resp, err := s.get(ctx, raw, maxPageBytes, true)
	if err != nil {
		return pageInfo{}, nil, err
	}
	final := resp.Request.URL
	r, err := charset.NewReader(bytes.NewReader(b), resp.Header.Get("Content-Type"))
	if err != nil {
		r = bytes.NewReader(b)
	}
	p := parseHTML(r, final)
	if p.Manifest != "" {
		if mb, mresp, err := s.get(ctx, p.Manifest, maxManifestBytes, false); err == nil {
			p.Icons = append(p.Icons, parseManifest(mb, mresp.Request.URL)...)
		}
	}
	return p, final, nil
}

// FetchMeta 获取网页标题、描述，并下载最佳图标。
func (s *Service) FetchMeta(ctx context.Context, raw string) (Meta, error) {
	base, err := url.Parse(raw)
	if err != nil {
		return Meta{}, err
	}
	var m Meta
	p, final, perr := s.fetchPage(ctx, raw)
	if perr == nil {
		m.Title, m.Description = p.Title, p.Description
		base = final
	}
	path, ierr := s.resolve(ctx, base, p.Icons, true)
	m.Icon = path
	if perr != nil && ierr != nil {
		return m, perr
	}
	return m, nil
}

// FetchIcon 依次尝试多个地址（如内网地址、外网地址），返回本地图标路径（/icons/xxx）。
func (s *Service) FetchIcon(ctx context.Context, urls ...string) (string, error) {
	var public *url.URL
	for _, raw := range urls {
		if raw == "" {
			continue
		}
		base, err := url.Parse(raw)
		if err != nil {
			continue
		}
		if public == nil && !netutil.IsPrivateHost(base.Hostname()) {
			public = base
		}
		p, final, perr := s.fetchPage(ctx, raw)
		if perr == nil {
			base = final
		}
		if path, err := s.resolve(ctx, base, p.Icons, false); err == nil {
			return path, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	if public != nil {
		return s.tryFallbacks(ctx, public.Hostname())
	}
	return "", errNoIcon
}

func (s *Service) resolve(ctx context.Context, base *url.URL, cands []candidate, withFallback bool) (string, error) {
	sortCandidates(cands)
	if fav, err := base.Parse("/favicon.ico"); err == nil {
		cands = append(cands, candidate{url: fav.String()})
	}
	tried := map[string]bool{}
	for _, c := range cands {
		if tried[c.url] {
			continue
		}
		tried[c.url] = true
		if path, err := s.download(ctx, c.url); err == nil {
			return path, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	if withFallback && !netutil.IsPrivateHost(base.Hostname()) {
		return s.tryFallbacks(ctx, base.Hostname())
	}
	return "", errNoIcon
}

func (s *Service) tryFallbacks(ctx context.Context, host string) (string, error) {
	for _, fb := range s.Fallbacks {
		if path, err := s.download(ctx, fb(host)); err == nil {
			return path, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	return "", errNoIcon
}

func (s *Service) download(ctx context.Context, raw string) (string, error) {
	var b []byte
	if strings.HasPrefix(raw, "data:image/") {
		i := strings.Index(raw, ";base64,")
		if i < 0 {
			return "", errors.New("不支持的 data URI")
		}
		dec, err := base64.StdEncoding.DecodeString(raw[i+8:])
		if err != nil {
			return "", err
		}
		b = dec
	} else {
		var err error
		if b, _, err = s.get(ctx, raw, maxIconBytes, false); err != nil {
			return "", err
		}
	}
	if len(b) < 32 || len(b) > maxIconBytes {
		return "", errors.New("图标大小异常")
	}
	ext, ok := DetectImage(b)
	if !ok {
		return "", errors.New("不是图片")
	}
	return s.Save(b, ext)
}

// Save 以内容哈希命名保存图标，返回 /icons/ 路径。
func (s *Service) Save(b []byte, ext string) (string, error) {
	sum := sha256.Sum256(b)
	name := hex.EncodeToString(sum[:12]) + ext
	dst := filepath.Join(s.dir, name)
	if _, err := os.Stat(dst); err == nil {
		return "/icons/" + name, nil
	}
	tmp, err := os.CreateTemp(s.dir, ".tmp-icon-*")
	if err != nil {
		return "", err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return "", err
	}
	tmp.Close()
	if err := os.Rename(tmp.Name(), dst); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return "/icons/" + name, nil
}

// Exists 判断 /icons/ 路径对应的文件是否存在。
func (s *Service) Exists(path string) bool {
	name := strings.TrimPrefix(path, "/icons/")
	if name == path || strings.ContainsAny(name, `/\`) {
		return false
	}
	_, err := os.Stat(filepath.Join(s.dir, name))
	return err == nil
}

// Enqueue 提交后台抓取任务，同一书签不会重复排队。
func (s *Service) Enqueue(j Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending[j.BookmarkID] {
		return
	}
	select {
	case s.queue <- j:
		s.pending[j.BookmarkID] = true
	default:
	}
}

// Run 启动后台抓取协程，抓到图标后调用 done。
func (s *Service) Run(ctx context.Context, workers int, done func(j Job, path string)) {
	for i := 0; i < workers; i++ {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case j := <-s.queue:
					c, cancel := context.WithTimeout(ctx, 45*time.Second)
					path, err := s.FetchIcon(c, j.URLs...)
					cancel()
					s.mu.Lock()
					delete(s.pending, j.BookmarkID)
					s.mu.Unlock()
					if err == nil && path != "" {
						done(j, path)
					}
				}
			}
		}()
	}
}
