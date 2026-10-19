package icon

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pngBytes(t *testing.T, size int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestFetchMetaPicksBestIcon(t *testing.T) {
	big := pngBytes(t, 192)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!doctype html><html><head>
			<title>  示例   站点 - 首页 </title>
			<meta name="description" content="一个测试站点">
			<meta property="og:site_name" content="示例">
			<link rel="icon" href="/small.png" sizes="16x16">
			<link rel="manifest" href="/manifest.json">
			</head><body><link rel="icon" href="/ignored.png"></body></html>`))
	})
	mux.HandleFunc("/small.png", func(w http.ResponseWriter, r *http.Request) { w.Write(pngBytes(t, 16)) })
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"icons":[{"src":"/icons/192.png","sizes":"192x192"},{"src":"/mono.png","sizes":"512x512","purpose":"monochrome"}]}`))
	})
	mux.HandleFunc("/icons/192.png", func(w http.ResponseWriter, r *http.Request) { w.Write(big) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	dir := t.TempDir()
	s := New(dir)
	m, err := s.FetchMeta(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if m.Title != "示例" || m.Description != "一个测试站点" {
		t.Fatalf("元信息错误: %+v", m)
	}
	got, err := os.ReadFile(filepath.Join(dir, strings.TrimPrefix(m.Icon, "/icons/")))
	if err != nil || !bytes.Equal(got, big) {
		t.Fatalf("应选择 192px 的 manifest 图标: %s %v", m.Icon, err)
	}
}

func TestFaviconFallbackAndHTMLRejected(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<html><head><title>T</title><link rel="icon" href="/fake.png"></head></html>`))
	})
	// 很多站点对不存在的路径返回 200 + HTML，必须按内容识别
	mux.HandleFunc("/fake.png", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<!doctype html><html><body>not found page ................</body></html>`))
	})
	ico := append([]byte{0, 0, 1, 0, 1, 0}, bytes.Repeat([]byte{1}, 64)...)
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.Write(ico) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	s := New(t.TempDir())
	path, err := s.FetchIcon(context.Background(), srv.URL)
	if err != nil || !strings.HasSuffix(path, ".ico") {
		t.Fatalf("应回退到 favicon.ico: %s %v", path, err)
	}
}

func TestOversizeAndTimeout(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<html><head><link rel="icon" href="/huge.png"><link rel="icon" href="/slow.png"></head></html>`))
	})
	mux.HandleFunc("/huge.png", func(w http.ResponseWriter, r *http.Request) {
		w.Write(pngBytes(t, 8))
		w.Write(make([]byte, maxIconBytes+10))
	})
	mux.HandleFunc("/slow.png", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(3 * time.Second):
		case <-r.Context().Done():
		}
	})
	mux.HandleFunc("/favicon.ico", http.NotFound)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	s := New(t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := s.FetchIcon(ctx, srv.URL); err == nil {
		t.Fatal("超大和超时的图标都不应成功")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("超时控制未生效")
	}
}

func TestThirdPartyFallback(t *testing.T) {
	img := pngBytes(t, 64)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("domain") == "example.org" {
			w.Write(img)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	s := New(t.TempDir())
	s.Fallbacks = []func(string) string{
		func(h string) string { return srv.URL + "/miss?domain=none" },
		func(h string) string { return srv.URL + "/s2?domain=" + h },
	}
	path, err := s.tryFallbacks(context.Background(), "example.org")
	if err != nil || !strings.HasSuffix(path, ".png") {
		t.Fatalf("第三方兜底失败: %s %v", path, err)
	}
}

func TestDetectImage(t *testing.T) {
	cases := map[string]string{
		string(pngBytes(t, 4)):                       ".png",
		`<?xml version="1.0"?><svg xmlns="x"></svg>`: ".svg",
		`<svg viewBox="0 0 1 1"></svg>`:              ".svg",
	}
	for in, want := range cases {
		if got, ok := DetectImage([]byte(in)); !ok || got != want {
			t.Errorf("识别错误: want %s got %s", want, got)
		}
	}
	for _, bad := range []string{"<!doctype html><html><svg></svg></html>", "hello", `{"a":1}`} {
		if _, ok := DetectImage([]byte(bad)); ok {
			t.Errorf("不应识别为图片: %s", bad)
		}
	}
}

func TestGBKPage(t *testing.T) {
	// "测试" 的 GBK 编码
	gbk := []byte{0xb2, 0xe2, 0xca, 0xd4}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=gbk")
		w.Write(append(append([]byte("<html><head><title>"), gbk...), []byte("</title></head></html>")...))
	}))
	defer srv.Close()
	m, _ := New(t.TempDir()).FetchMeta(context.Background(), srv.URL)
	if m.Title != "测试" {
		t.Fatalf("GBK 页面标题解码错误: %q", m.Title)
	}
}
