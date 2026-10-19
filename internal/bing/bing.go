// Package bing 每天拉取一次必应壁纸并缓存到本地。
package bing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const maxImageBytes = 12 << 20

// Info 是当天壁纸信息。
type Info struct {
	Date      string `json:"date"`
	Title     string `json:"title"`
	Copyright string `json:"copyright"`
	File      string `json:"file"`
}

// Service 必应壁纸缓存服务。
type Service struct {
	dir      string
	client   *http.Client
	APIBases []string

	mu       sync.Mutex
	cur      *Info
	lastFail time.Time
	now      func() time.Time
}

// New 创建服务，图片缓存到 dir。
func New(dir string) *Service {
	return &Service{
		dir:      dir,
		client:   &http.Client{Timeout: 30 * time.Second},
		APIBases: []string{"https://www.bing.com", "https://cn.bing.com"},
		now:      time.Now,
	}
}

// Get 返回当天壁纸信息；拉取失败时返回最近一次缓存。
func (s *Service) Get(ctx context.Context) (*Info, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	today := now.Format("20060102")
	if s.cur == nil {
		s.cur = s.loadMeta()
	}
	if s.cur != nil && s.cur.Date == today {
		return s.cur, nil
	}
	// 失败后 10 分钟内不重复请求
	if !s.lastFail.IsZero() && now.Sub(s.lastFail) < 10*time.Minute {
		if s.cur != nil {
			return s.cur, nil
		}
		return nil, errors.New("必应壁纸暂时不可用")
	}
	info, err := s.fetch(ctx, today)
	if err != nil {
		s.lastFail = now
		if s.cur != nil {
			return s.cur, nil
		}
		return nil, err
	}
	s.lastFail = time.Time{}
	s.cur = info
	s.saveMeta(info)
	s.prune(info.File)
	return info, nil
}

// ImagePath 返回当天壁纸的本地文件路径。
func (s *Service) ImagePath(ctx context.Context) (string, error) {
	info, err := s.Get(ctx)
	if err != nil {
		return "", err
	}
	return filepath.Join(s.dir, info.File), nil
}

func (s *Service) fetch(ctx context.Context, today string) (*Info, error) {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return nil, err
	}
	var lastErr error
	for _, base := range s.APIBases {
		info, err := s.fetchFrom(ctx, base, today)
		if err == nil {
			return info, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("获取必应壁纸失败: %w", lastErr)
}

func (s *Service) fetchFrom(ctx context.Context, base, today string) (*Info, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/HPImageArchive.aspx?format=js&idx=0&n=1&mkt=zh-CN", nil)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var data struct {
		Images []struct {
			URL       string `json:"url"`
			URLBase   string `json:"urlbase"`
			Title     string `json:"title"`
			Copyright string `json:"copyright"`
		} `json:"images"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&data); err != nil {
		return nil, err
	}
	if len(data.Images) == 0 {
		return nil, errors.New("接口未返回图片")
	}
	img := data.Images[0]
	imgURL := img.URL
	if img.URLBase != "" {
		imgURL = img.URLBase + "_1920x1080.jpg"
	}
	if !strings.HasPrefix(imgURL, "http") {
		imgURL = base + imgURL
	}
	ireq, _ := http.NewRequestWithContext(ctx, http.MethodGet, imgURL, nil)
	iresp, err := s.client.Do(ireq)
	if err != nil {
		return nil, err
	}
	defer iresp.Body.Close()
	if iresp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("图片 HTTP %d", iresp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(iresp.Body, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxImageBytes {
		return nil, errors.New("图片过大")
	}
	ct := http.DetectContentType(b)
	if !strings.HasPrefix(ct, "image/") {
		return nil, errors.New("返回内容不是图片")
	}
	file := "bing-" + today + ".jpg"
	tmp := filepath.Join(s.dir, ".tmp-"+file)
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, filepath.Join(s.dir, file)); err != nil {
		os.Remove(tmp)
		return nil, err
	}
	return &Info{Date: today, Title: img.Title, Copyright: img.Copyright, File: file}, nil
}

func (s *Service) loadMeta() *Info {
	b, err := os.ReadFile(filepath.Join(s.dir, "meta.json"))
	if err != nil {
		return nil
	}
	var info Info
	if json.Unmarshal(b, &info) != nil || info.File == "" || strings.ContainsAny(info.File, `/\`) {
		return nil
	}
	if _, err := os.Stat(filepath.Join(s.dir, info.File)); err != nil {
		return nil
	}
	return &info
}

func (s *Service) saveMeta(info *Info) {
	b, _ := json.Marshal(info)
	_ = os.WriteFile(filepath.Join(s.dir, "meta.json"), b, 0o644)
}

// prune 只保留最近 3 张壁纸。
func (s *Service) prune(keep string) {
	files, _ := filepath.Glob(filepath.Join(s.dir, "bing-*.jpg"))
	sort.Sort(sort.Reverse(sort.StringSlice(files)))
	for i, f := range files {
		if i >= 3 && filepath.Base(f) != keep {
			os.Remove(f)
		}
	}
}
