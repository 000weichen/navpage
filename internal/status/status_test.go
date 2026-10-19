package status

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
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
