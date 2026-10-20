package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	for _, ok := range []string{"", "https://api.day.app/key/{title}/{text}", "http://192.168.1.2:8080/hook", "https://ntfy.sh/topic"} {
		if _, err := Validate(ok); err != nil {
			t.Errorf("%q 应有效: %v", ok, err)
		}
	}
	for _, bad := range []string{"ftp://x", "javascript:alert(1)", "api.day.app/key", "https://"} {
		if _, err := Validate(bad); err == nil {
			t.Errorf("%q 应无效", bad)
		}
	}
}

func TestBuild(t *testing.T) {
	m := Message{Title: "NavPage：2 个服务离线", Text: "OpenWrt / 飞牛 & 其他"}
	ctx := context.Background()

	// 路径中的占位符：斜杠、& 等都要转义，不能改变路径结构
	r, _ := Build(ctx, "https://api.day.app/KEY/{title}/{text}", m)
	if r.Method != "GET" || r.URL.Host != "api.day.app" {
		t.Fatalf("Bark 请求错误: %s %s", r.Method, r.URL)
	}
	segs := strings.Split(r.URL.EscapedPath(), "/") // ["", "KEY", title, text]
	text, _ := url.PathUnescape(segs[len(segs)-1])
	title, _ := url.PathUnescape(segs[len(segs)-2])
	if len(segs) != 4 || text != m.Text || title != m.Title {
		t.Fatalf("路径占位符替换错误: %s", r.URL.EscapedPath())
	}

	// 查询参数中的占位符
	r, _ = Build(ctx, "https://api.telegram.org/botT/sendMessage?chat_id=1&text={text}", m)
	if r.URL.Query().Get("text") != m.Text || r.URL.Query().Get("chat_id") != "1" {
		t.Fatalf("查询占位符替换错误: %s", r.URL)
	}

	// 通用 Webhook：POST JSON
	r, _ = Build(ctx, "https://example.com/hook", m)
	var body map[string]string
	b, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(b, &body)
	if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || body["title"] != m.Title || body["text"] != m.Text {
		t.Fatalf("JSON 请求错误: %s %v", r.Method, body)
	}

	// ntfy：纯文本正文，标题放在请求头
	r, _ = Build(ctx, "https://ntfy.sh/my-topic", m)
	b, _ = io.ReadAll(r.Body)
	if string(b) != m.Text || r.Header.Get("Title") == "" {
		t.Fatalf("ntfy 请求错误: %q %q", b, r.Header.Get("Title"))
	}
}

func TestSendStatus(t *testing.T) {
	code := 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
	defer srv.Close()
	if err := Send(context.Background(), srv.URL, Message{Title: "t", Text: "x"}); err != nil {
		t.Fatal(err)
	}
	code = 403
	if err := Send(context.Background(), srv.URL, Message{Title: "t", Text: "x"}); err == nil {
		t.Fatal("非 2xx 应返回错误")
	}
}
