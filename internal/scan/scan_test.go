package scan

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"
	"time"

	"navpage/internal/store"
)

func TestParseTargets(t *testing.T) {
	a, err := ParseTargets("192.168.1.0/24")
	if err != nil || len(a) != 254 || a[0].String() != "192.168.1.1" || a[253].String() != "192.168.1.254" {
		t.Fatalf("/24 解析错误: %d %v", len(a), err)
	}
	a, err = ParseTargets("10.0.0.0/22")
	if err != nil || len(a) != 1022 {
		t.Fatalf("/22 解析错误: %d %v", len(a), err)
	}
	if _, err := ParseTargets("10.0.0.0/21"); err == nil {
		t.Fatal("/21 应超出上限")
	}
	a, err = ParseTargets("192.168.1.5, 192.168.1.5 10.0.0.1/32")
	if err != nil || len(a) != 2 {
		t.Fatalf("多目标解析错误: %v %v", a, err)
	}
	for _, bad := range []string{"", "abc", "::1/120", "300.1.1.1"} {
		if _, err := ParseTargets(bad); err == nil {
			t.Errorf("%q 应报错", bad)
		}
	}
	if _, err := NormalizePorts([]int{0}); err == nil {
		t.Fatal("端口 0 应报错")
	}
	if p, _ := NormalizePorts(nil); len(p) != len(DefaultPorts) {
		t.Fatal("空端口应使用默认值")
	}
}

func TestParsePorts(t *testing.T) {
	p, err := ParsePorts("80, 443，8000-8003 80;9000")
	if err != nil || !reflect.DeepEqual(p, []int{80, 443, 8000, 8001, 8002, 8003, 9000}) {
		t.Fatalf("混合写法解析错误: %v %v", p, err)
	}
	if p, err := ParsePorts("1-65535"); err != nil || len(p) != 65535 {
		t.Fatalf("全端口范围: %d %v", len(p), err)
	}
	if p, _ := ParsePorts("  "); len(p) != len(DefaultPorts) {
		t.Fatal("空描述应使用默认端口")
	}
	for _, bad := range []string{"0", "65536", "abc", "100-50", "80-", "-80", "1-2-3", "80-abc"} {
		if _, err := ParsePorts(bad); err == nil {
			t.Errorf("%q 应报错", bad)
		}
	}
}

func TestSuggestCIDRsNotNil(t *testing.T) {
	// 容器内没有局域网网卡时也要返回空数组，接口不能输出 null
	if SuggestCIDRs() == nil {
		t.Fatal("SuggestCIDRs 不应返回 nil")
	}
}

func TestStartProbeLimit(t *testing.T) {
	s := New(nil)
	// /24 有 254 个地址，1000 个端口超出上限；校验在启动任务前完成，不会真正发起扫描
	ports, _ := ParsePorts("1-1000")
	_, err := s.Start("192.168.1.0/24", ports)
	var ve *store.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("超出探测上限应返回校验错误: %v", err)
	}
}

func TestFingerprint(t *testing.T) {
	cases := []struct {
		title string
		hdr   http.Header
		body  string
		want  string
	}{
		{"Jellyfin", nil, "", "Jellyfin"},
		{"Home Assistant", nil, "", "Home Assistant"},
		{"", http.Header{"X-Plex-Protocol": {"1.0"}}, "", "Plex"},
		{"路由器", nil, `<link href="/luci-static/bootstrap/cascade.css">`, "OpenWrt"},
		{"随便什么", nil, "hello", ""},
	}
	for _, c := range cases {
		if c.hdr == nil {
			c.hdr = http.Header{}
		}
		if got := Fingerprint(c.title, c.hdr, []byte(c.body)); got != c.want {
			t.Errorf("%q => %q, want %q", c.title, got, c.want)
		}
	}
}

func TestJunkTitleAndDisplayName(t *testing.T) {
	junk := []string{
		"", "307 Temporary Redirect", "404 Not Found", "HTTP 502", "Error", "a2d8f9590197", "192.168.28.15:443",
		"http://10.0.0.1:8080/", "localhost", "Welcome to nginx!", "Index of /", "403 Forbidden", "Vite App", "登录",
	}
	for _, s := range junk {
		if !IsJunkTitle(s) {
			t.Errorf("%q 应判定为无意义标题", s)
		}
	}
	good := []string{"New API", "MiniDLNA 1.3.3", "Home Assistant", "我的网盘", "Sub2API - AI API Gateway", "Error Tracker"}
	for _, s := range good {
		if IsJunkTitle(s) {
			t.Errorf("%q 不应判定为无意义标题", s)
		}
	}
	cases := []struct {
		r    Result
		want string
	}{
		{Result{IP: "192.168.1.2", Port: 80, Title: "OpenWrt - LuCI", Service: "OpenWrt"}, "OpenWrt"},
		{Result{IP: "192.168.1.2", Port: 3000, Title: "New API"}, "New API"},
		{Result{IP: "192.168.1.2", Port: 8080, Title: "307 Temporary Redirect"}, "192.168.1.2:8080"},
		{Result{IP: "192.168.1.2", Port: 9000, Title: ""}, "192.168.1.2:9000"},
	}
	for _, c := range cases {
		if got := DisplayName(c.r); got != c.want {
			t.Errorf("%+v => %q, want %q", c.r, got, c.want)
		}
	}
	if Category("Jellyfin") != catMedia || Category("OpenWrt") != catNetwork || Category("未知") != "" {
		t.Fatal("服务类别错误")
	}
}

type fakeIcons struct{}

func (fakeIcons) FetchIcon(ctx context.Context, urls ...string) (string, error) {
	return "/icons/fake.png", nil
}

func TestScanLocalhost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<html><head><title>Jellyfin</title></head></html>"))
	}))
	defer srv.Close()
	_, portStr, _ := net.SplitHostPort(srv.Listener.Addr().String())
	port, _ := strconv.Atoi(portStr)

	l, _ := net.Listen("tcp", "127.0.0.1:0")
	_, closedStr, _ := net.SplitHostPort(l.Addr().String())
	closed, _ := strconv.Atoi(closedStr)
	l.Close()

	s := New(fakeIcons{})
	snap, err := s.Start("127.0.0.1", []int{port, closed})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Start("127.0.0.1", []int{port}); err != ErrBusy {
		// 任务可能已经极快完成，此时允许启动新任务
		if got, _ := s.Get(snap.ID); got.State == "running" {
			t.Fatal("运行中应拒绝新任务")
		}
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		got, ok := s.Get(snap.ID)
		if !ok {
			t.Fatal("任务丢失")
		}
		if got.State == "done" {
			if got.Done != 2 || len(got.Results) != 1 {
				t.Fatalf("结果错误: %+v", got)
			}
			r := got.Results[0]
			if r.Service != "Jellyfin" || r.Port != port || r.Icon != "/icons/fake.png" || r.Name != "Jellyfin" || r.Category != catMedia {
				t.Fatalf("识别错误: %+v", r)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("扫描超时")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
