package bing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestCacheHitExpiryAndStale(t *testing.T) {
	var apiHits atomic.Int32
	var fail atomic.Bool
	jpeg := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 100)...)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			http.Error(w, "down", 500)
			return
		}
		if r.URL.Path == "/HPImageArchive.aspx" {
			apiHits.Add(1)
			w.Write([]byte(`{"images":[{"url":"/th?id=x.jpg","urlbase":"/th?id=OHR.Test","title":"标题","copyright":"© 作者"}]}`))
			return
		}
		w.Write(jpeg)
	}))
	defer srv.Close()

	now := time.Date(2026, 10, 19, 9, 0, 0, 0, time.Local)
	s := New(t.TempDir())
	s.APIBases = []string{srv.URL}
	s.now = func() time.Time { return now }

	info, err := s.Get(context.Background())
	if err != nil || info.Title != "标题" || info.Date != "20261019" {
		t.Fatalf("首次获取失败: %+v %v", info, err)
	}
	if _, err := s.Get(context.Background()); err != nil || apiHits.Load() != 1 {
		t.Fatalf("同一天应命中缓存，实际请求 %d 次", apiHits.Load())
	}

	// 重启后从磁盘读取缓存
	s2 := New(s.dir)
	s2.APIBases = []string{srv.URL}
	s2.now = s.now
	if _, err := s2.Get(context.Background()); err != nil || apiHits.Load() != 1 {
		t.Fatal("重启后应读取磁盘缓存")
	}

	now = now.Add(24 * time.Hour)
	if info, _ := s.Get(context.Background()); info.Date != "20261020" || apiHits.Load() != 2 {
		t.Fatal("第二天应重新拉取")
	}

	fail.Store(true)
	now = now.Add(24 * time.Hour)
	info, err = s.Get(context.Background())
	if err != nil || info.Date != "20261020" {
		t.Fatalf("拉取失败时应返回旧缓存: %+v %v", info, err)
	}
}
