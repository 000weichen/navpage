package status

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestOnlineOfflineTimeout(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized) // 需要登录的服务也算在线
	}))
	defer ok.Close()

	noHead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer noHead.Close()

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer slow.Close()

	l, _ := net.Listen("tcp", "127.0.0.1:0")
	closedURL := "http://" + l.Addr().String()
	l.Close()

	c := New()
	c.SetTimeout(300 * time.Millisecond)
	c.CheckAll(context.Background(), []Target{
		{ID: "ok", URL: ok.URL}, {ID: "nohead", URL: noHead.URL},
		{ID: "slow", URL: slow.URL}, {ID: "closed", URL: closedURL},
	})
	r := c.Results()
	if !r["ok"].Online || r["ok"].Code != 401 {
		t.Errorf("ok: %+v", r["ok"])
	}
	if !r["nohead"].Online || r["nohead"].Code != 200 {
		t.Errorf("HEAD 不支持时应回退 GET: %+v", r["nohead"])
	}
	if r["slow"].Online || r["slow"].Error == "" {
		t.Errorf("超时应离线: %+v", r["slow"])
	}
	if r["closed"].Online {
		t.Errorf("端口关闭应离线: %+v", r["closed"])
	}

	c.CheckAll(context.Background(), []Target{{ID: "ok", URL: ok.URL}})
	if len(c.Results()) != 1 {
		t.Fatal("已删除的目标应被清除")
	}
}

func TestChangeNotifications(t *testing.T) {
	var up atomic.Bool
	up.Store(true)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !up.Load() {
			// 模拟服务挂掉：直接断开连接
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			conn.Close()
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New()
	c.SetTimeout(500 * time.Millisecond)
	var got [][]Change
	c.OnChange = func(ch []Change) { got = append(got, ch) }
	ts := []Target{{ID: "a", URL: srv.URL, Title: "服务 A"}}
	run := func() { c.CheckAll(context.Background(), ts) }

	run() // 在线，无变化
	up.Store(false)
	run() // 第一次失败：未达到阈值，不通知
	if len(got) != 0 {
		t.Fatalf("偶尔失败一次不应通知: %+v", got)
	}
	run() // 连续第二次失败：判定离线
	if len(got) != 1 || got[0][0].Online || got[0][0].Title != "服务 A" {
		t.Fatalf("应通知离线: %+v", got)
	}
	run() // 仍然离线：不重复通知
	if len(got) != 1 {
		t.Fatalf("离线期间不应重复通知: %+v", got)
	}
	up.Store(true)
	run() // 恢复
	if len(got) != 2 || !got[1][0].Online {
		t.Fatalf("应通知恢复: %+v", got)
	}

	// 取消的检测（程序关闭）不应判定离线
	up.Store(false)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c.CheckAll(ctx, ts)
	c.CheckAll(ctx, ts)
	if len(got) != 2 {
		t.Fatalf("取消的检测不应产生通知: %+v", got)
	}
}
