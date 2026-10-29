package api

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"navpage/internal/config"
	"navpage/internal/status"
	"navpage/internal/store"
)

const testPassword = "test-password"

type client struct {
	t      *testing.T
	srv    *Server
	cookie *http.Cookie
}

func newTestServer(t *testing.T) *client {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	web := fstest.MapFS{
		"index.html":    {Data: []byte("<html><head></head>app</html>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
		"assets/big.js": {Data: []byte(strings.Repeat("console.log('navpage');\n", 200))},
	}
	return &client{t: t, srv: New(&config.Config{AdminPassword: testPassword}, st, web)}
}

func (c *client) do(method, path string, body any) *httptest.ResponseRecorder {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.RemoteAddr = "192.0.2.1:1234"
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	rec := httptest.NewRecorder()
	c.srv.Handler().ServeHTTP(rec, req)
	return rec
}

func (c *client) login() {
	c.t.Helper()
	rec := c.do("POST", "/api/auth/login", map[string]string{"password": testPassword})
	if rec.Code != 200 {
		c.t.Fatalf("登录失败: %d %s", rec.Code, rec.Body)
	}
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == "navpage_session" {
			c.cookie = ck
		}
	}
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("解析响应失败: %v %s", err, rec.Body)
	}
	return v
}

func TestHealthAndSPA(t *testing.T) {
	c := newTestServer(t)
	if rec := c.do("GET", "/api/health", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("health: %d", rec.Code)
	}
	for _, p := range []string{"/", "/some/route", "/index.html"} {
		rec := c.do("GET", p, nil)
		body := rec.Body.String()
		if rec.Code != 200 || !strings.HasSuffix(body, "</head>app</html>") || rec.Header().Get("Content-Security-Policy") == "" {
			t.Fatalf("%s 应回退到 index.html: %d %s", p, rec.Code, body)
		}
	}
	rec := c.do("GET", "/assets/app.js", nil)
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("静态资源: %d", rec.Code)
	}
	if rec := c.do("GET", "/assets/missing.js", nil); rec.Code != 404 {
		t.Fatalf("缺失资源应 404: %d", rec.Code)
	}
	if rec := c.do("GET", "/api/nope", nil); rec.Code != 404 {
		t.Fatalf("未知接口应 404: %d", rec.Code)
	}
}

func TestAuthFlow(t *testing.T) {
	c := newTestServer(t)
	if rec := c.do("POST", "/api/groups", map[string]string{"name": "x"}); rec.Code != 401 {
		t.Fatalf("未登录写操作应 401: %d", rec.Code)
	}
	if rec := c.do("POST", "/api/auth/login", map[string]string{"password": "wrong"}); rec.Code != 401 {
		t.Fatalf("错误密码应 401: %d", rec.Code)
	}
	c.login()
	if me := decode[map[string]bool](t, c.do("GET", "/api/auth/me", nil)); !me["admin"] {
		t.Fatal("登录后应为管理员")
	}
	// 篡改 Cookie
	c.cookie.Value += "x"
	if me := decode[map[string]bool](t, c.do("GET", "/api/auth/me", nil)); me["admin"] {
		t.Fatal("篡改的 Cookie 不应通过")
	}
}

func TestLoginRateLimit(t *testing.T) {
	c := newTestServer(t)
	for i := 0; i < 5; i++ {
		c.do("POST", "/api/auth/login", map[string]string{"password": "wrong"})
	}
	if rec := c.do("POST", "/api/auth/login", map[string]string{"password": testPassword}); rec.Code != 429 {
		t.Fatalf("超过次数应被限流: %d", rec.Code)
	}
}

func TestCSRFAndContentType(t *testing.T) {
	c := newTestServer(t)
	c.login()
	req := httptest.NewRequest("POST", "/api/groups", strings.NewReader(`{"name":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(c.cookie)
	rec := httptest.NewRecorder()
	c.srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatalf("缺少 CSRF 头应 403: %d", rec.Code)
	}
	req = httptest.NewRequest("POST", "/api/groups", strings.NewReader(`{"name":"x"}`))
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.AddCookie(c.cookie)
	rec = httptest.NewRecorder()
	c.srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 415 {
		t.Fatalf("非 JSON 应 415: %d", rec.Code)
	}
}

func TestGuestFiltering(t *testing.T) {
	c := newTestServer(t)
	c.login()
	g := decode[store.Group](t, c.do("POST", "/api/groups", map[string]any{"name": "秘密", "private": true}))
	c.do("POST", "/api/groups/"+g.ID+"/bookmarks", map[string]any{"title": "x", "url": "https://x.com"})
	pub := decode[store.Group](t, c.do("POST", "/api/groups", map[string]any{"name": "公开"}))
	c.do("POST", "/api/groups/"+pub.ID+"/bookmarks", map[string]any{"title": "nas", "url": "https://nas.example.com", "internalUrl": "http://192.168.1.10:5000"})

	guest := &client{t: t, srv: c.srv}
	bs := decode[bootstrap](t, guest.do("GET", "/api/data", nil))
	if bs.Admin {
		t.Fatal("访客不应是管理员")
	}
	for _, gg := range bs.Data.Groups {
		if gg.Name == "秘密" {
			t.Fatal("访客不应看到私密分组")
		}
		for _, b := range gg.Bookmarks {
			if b.InternalURL != "" {
				t.Fatal("访客不应看到内网地址")
			}
		}
	}
	if rec := guest.do("GET", "/api/export", nil); rec.Code != 401 {
		t.Fatal("访客不能导出")
	}
	admin := decode[bootstrap](t, c.do("GET", "/api/data", nil))
	if !admin.Admin || len(admin.Data.Groups) != len(bs.Data.Groups)+1+1 { // 默认数据中“家庭服务”只有内网书签
		t.Fatalf("管理员应看到全部分组: %d vs %d", len(admin.Data.Groups), len(bs.Data.Groups))
	}
}

func TestCRUDFlow(t *testing.T) {
	c := newTestServer(t)
	c.login()

	if rec := c.do("POST", "/api/groups", map[string]string{"name": "  "}); rec.Code != 400 {
		t.Fatalf("空名称应 400: %d", rec.Code)
	}
	g1 := decode[store.Group](t, c.do("POST", "/api/groups", map[string]string{"name": "A", "icon": "🏠"}))
	g2 := decode[store.Group](t, c.do("POST", "/api/groups", map[string]string{"name": "B"}))

	if rec := c.do("PUT", "/api/groups/"+g1.ID, map[string]string{"name": "A2"}); rec.Code != 200 {
		t.Fatalf("更新分组: %d", rec.Code)
	}
	if rec := c.do("PUT", "/api/groups/nope", map[string]string{"name": "x"}); rec.Code != 404 {
		t.Fatalf("不存在的分组应 404: %d", rec.Code)
	}

	if rec := c.do("POST", "/api/groups/"+g1.ID+"/bookmarks", map[string]any{"title": "bad", "url": "javascript:alert(1)"}); rec.Code != 400 {
		t.Fatalf("非法 URL 应 400: %d", rec.Code)
	}
	if rec := c.do("POST", "/api/groups/"+g1.ID+"/bookmarks", map[string]any{"title": "empty"}); rec.Code != 400 {
		t.Fatalf("无地址应 400: %d", rec.Code)
	}
	b1 := decode[store.Bookmark](t, c.do("POST", "/api/groups/"+g1.ID+"/bookmarks", map[string]any{"title": "Go", "url": "go.dev", "icon": map[string]string{"type": "letter", "value": "G"}}))
	if b1.URL != "https://go.dev" || !b1.NewTab || !b1.StatusCheck {
		t.Fatalf("书签默认值错误: %+v", b1)
	}
	b2 := decode[store.Bookmark](t, c.do("POST", "/api/groups/"+g1.ID+"/bookmarks", map[string]any{"title": "Vue", "url": "https://vuejs.org", "newTab": false}))

	upd := decode[store.Bookmark](t, c.do("PUT", "/api/bookmarks/"+b1.ID, map[string]any{"title": "Golang", "url": "https://go.dev", "description": "d"}))
	if upd.Title != "Golang" || upd.ID != b1.ID {
		t.Fatalf("更新书签: %+v", upd)
	}

	// 组内排序
	if rec := c.do("PUT", "/api/groups/"+g1.ID+"/bookmarks/order", map[string]any{"ids": []string{b2.ID, b1.ID}}); rec.Code != 204 {
		t.Fatalf("排序: %d", rec.Code)
	}
	d := c.srv.store.Get()
	if gi := d.GroupIndex(g1.ID); d.Groups[gi].Bookmarks[0].ID != b2.ID {
		t.Fatal("组内排序未生效")
	}
	// 跨组移动
	if rec := c.do("POST", "/api/bookmarks/"+b1.ID+"/move", map[string]any{"groupId": g2.ID, "index": 0}); rec.Code != 204 {
		t.Fatalf("移动: %d", rec.Code)
	}
	d = c.srv.store.Get()
	if gi, _ := d.BookmarkIndex(b1.ID); d.Groups[gi].ID != g2.ID {
		t.Fatal("跨组移动未生效")
	}
	// 分组排序
	order := decode[map[string][]string](t, c.do("PUT", "/api/groups/order", map[string]any{"ids": []string{g2.ID, g1.ID}}))
	if order["ids"][0] != g2.ID || order["ids"][1] != g1.ID {
		t.Fatalf("分组排序: %v", order)
	}
	// 批量添加
	rec := c.do("POST", "/api/groups/"+g2.ID+"/bookmarks/batch", map[string]any{"bookmarks": []map[string]any{
		{"title": "NAS", "internalUrl": "http://192.168.1.2:5000"}, {"title": "Router", "internalUrl": "192.168.1.1"},
	}})
	if rec.Code != 201 {
		t.Fatalf("批量添加: %d %s", rec.Code, rec.Body)
	}
	// 删除
	if rec := c.do("DELETE", "/api/bookmarks/"+b2.ID, nil); rec.Code != 204 {
		t.Fatalf("删除书签: %d", rec.Code)
	}
	if rec := c.do("DELETE", "/api/bookmarks/"+b2.ID, nil); rec.Code != 404 {
		t.Fatalf("重复删除应 404: %d", rec.Code)
	}
	if rec := c.do("DELETE", "/api/groups/"+g1.ID, nil); rec.Code != 204 {
		t.Fatalf("删除分组: %d", rec.Code)
	}
}

func TestSettingsAndSecrets(t *testing.T) {
	c := newTestServer(t)
	c.login()
	s := decode[store.Settings](t, c.do("PUT", "/api/settings", map[string]any{"theme": map[string]any{"radius": 20, "mode": "dark"}}))
	if s.Theme.Radius != 20 || s.Theme.Mode != "dark" || s.Theme.IconSize == 0 || s.Title == "" {
		t.Fatalf("部分更新应保留其他字段: %+v", s.Theme)
	}
	rec := c.do("PUT", "/api/secrets", map[string]string{"qweatherKey": "my-secret-key", "qweatherHost": "https://abc.re.qweatherapi.com/"})
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "my-secret-key") {
		t.Fatalf("Key 不应回显: %s", rec.Body)
	}
	v := decode[map[string]any](t, c.do("GET", "/api/secrets", nil))
	if v["qweatherKeySet"] != true || v["qweatherHost"] != "abc.re.qweatherapi.com" {
		t.Fatalf("secrets: %v", v)
	}
	for _, p := range []string{"/api/data", "/api/export"} {
		if strings.Contains(c.do("GET", p, nil).Body.String(), "my-secret-key") {
			t.Fatalf("%s 泄露了 Key", p)
		}
	}
}

func TestNotifySecretAndTest(t *testing.T) {
	var got []string
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Path)
	}))
	defer hook.Close()

	c := newTestServer(t)
	c.login()
	if rec := c.do("POST", "/api/notify/test", map[string]any{}); rec.Code != 400 {
		t.Fatalf("未设置地址时测试应 400: %d", rec.Code)
	}
	if rec := c.do("PUT", "/api/secrets", map[string]string{"notifyUrl": "ftp://x"}); rec.Code != 400 {
		t.Fatalf("非 http 地址应 400: %d", rec.Code)
	}
	url := hook.URL + "/tok-123/{title}/{text}"
	rec := c.do("PUT", "/api/secrets", map[string]string{"notifyUrl": url})
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "tok-123") {
		t.Fatalf("通知地址（含令牌）不应回显: %s", rec.Body)
	}
	if v := decode[map[string]any](t, c.do("GET", "/api/secrets", nil)); v["notifySet"] != true || v["notifyHost"] == "" {
		t.Fatalf("secrets: %v", v)
	}
	if rec := c.do("POST", "/api/notify/test", map[string]any{}); rec.Code != 200 || len(got) != 1 || !strings.HasPrefix(got[0], "/tok-123/") {
		t.Fatalf("测试通知: %d %v", rec.Code, got)
	}
	// 状态变化时发送通知
	c.srv.onStatusChange([]status.Change{{Title: "OpenWrt", Error: "连接超时"}, {Title: "飞牛", Online: true}})
	if len(got) != 2 {
		t.Fatalf("状态变化应发送通知: %v", got)
	}
	m := statusMessage([]status.Change{{Title: "OpenWrt", Error: "连接超时"}, {Title: "飞牛", Online: true}})
	if m.Title != "NavPage：1 个服务离线，1 个恢复" || !strings.Contains(m.Text, "OpenWrt 离线（连接超时）") {
		t.Fatalf("通知内容: %+v", m)
	}
	// 清空地址后不再发送
	c.do("PUT", "/api/secrets", map[string]string{"notifyUrl": ""})
	c.srv.onStatusChange([]status.Change{{Title: "x"}})
	if len(got) != 2 {
		t.Fatal("清空地址后不应发送")
	}
}

func TestUploadAndServe(t *testing.T) {
	c := newTestServer(t)
	c.login()
	upload := func(content []byte) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("file", "a.png")
		fw.Write(content)
		mw.Close()
		req := httptest.NewRequest("POST", "/api/uploads?kind=icon", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		req.AddCookie(c.cookie)
		rec := httptest.NewRecorder()
		c.srv.Handler().ServeHTTP(rec, req)
		return rec
	}
	var img bytes.Buffer
	png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 8, 8)))
	rec := upload(img.Bytes())
	if rec.Code != 201 {
		t.Fatalf("上传失败: %d %s", rec.Code, rec.Body)
	}
	p := decode[map[string]string](t, rec)["path"]
	if !strings.HasPrefix(p, "/uploads/") || !strings.HasSuffix(p, ".png") {
		t.Fatalf("路径错误: %s", p)
	}
	get := c.do("GET", p, nil)
	if get.Code != 200 || get.Header().Get("Content-Type") != "image/png" || get.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("读取上传文件: %d %v", get.Code, get.Header())
	}
	if rec := upload([]byte("<html><script>alert(1)</script></html>")); rec.Code != 415 {
		t.Fatalf("伪装的 HTML 应被拒绝: %d", rec.Code)
	}
	svg := upload([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	sp := decode[map[string]string](t, svg)["path"]
	if h := c.do("GET", sp, nil).Header().Get("Content-Security-Policy"); !strings.Contains(h, "sandbox") {
		t.Fatalf("SVG 应带沙箱 CSP: %q", h)
	}
	if rec := c.do("GET", "/uploads/..%2f..%2fdata.json", nil); rec.Code != 404 {
		t.Fatalf("路径穿越应 404: %d", rec.Code)
	}
}

func TestGuestOmitsPrivateBookmarkTags(t *testing.T) {
	c := newTestServer(t)
	c.login()
	admin := decode[bootstrap](t, c.do("GET", "/api/data", nil))
	if len(admin.Data.Groups) == 0 {
		t.Fatal("默认数据应有分组")
	}
	gid := admin.Data.Groups[0].ID
	pub := c.do("POST", "/api/groups/"+gid+"/bookmarks", map[string]any{
		"title": "公开站", "url": "https://public.example.com", "tags": []string{"可见标签"},
	})
	if pub.Code != http.StatusCreated {
		t.Fatalf("创建公开书签: %d %s", pub.Code, pub.Body)
	}
	priv := c.do("POST", "/api/groups/"+gid+"/bookmarks", map[string]any{
		"title": "私密站", "url": "https://hidden-tag.example.com", "private": true, "tags": []string{"机密标签"},
	})
	if priv.Code != http.StatusCreated {
		t.Fatalf("创建私密书签: %d %s", priv.Code, priv.Body)
	}
	c.cookie = nil
	guest := c.do("GET", "/api/data", nil)
	if guest.Code != http.StatusOK {
		t.Fatalf("访客读取: %d %s", guest.Code, guest.Body)
	}
	body := guest.Body.String()
	for _, secret := range []string{"机密标签", "hidden-tag.example.com"} {
		if strings.Contains(body, secret) {
			t.Fatalf("访客响应泄露 %q", secret)
		}
	}
	if !strings.Contains(body, "可见标签") || !strings.Contains(body, `"tags"`) {
		t.Fatalf("公开书签的标签应出现在访客数据中: %s", body)
	}
}

func TestGuestUntaggedBookmarksMarshalEmptyTags(t *testing.T) {
	c := newTestServer(t)
	c.login()
	admin := decode[bootstrap](t, c.do("GET", "/api/data", nil))
	if len(admin.Data.Groups) == 0 {
		t.Fatal("默认数据应有分组")
	}
	gid := admin.Data.Groups[0].ID
	created := c.do("POST", "/api/groups/"+gid+"/bookmarks", map[string]any{
		"title": "无标签", "url": "https://untagged.example.com",
	})
	if created.Code != http.StatusCreated {
		t.Fatalf("创建无标签书签: %d %s", created.Code, created.Body)
	}
	priv := c.do("POST", "/api/groups/"+gid+"/bookmarks", map[string]any{
		"title": "私密站", "url": "https://hidden-tag.example.com", "private": true, "tags": []string{"机密标签"},
	})
	if priv.Code != http.StatusCreated {
		t.Fatalf("创建私密书签: %d %s", priv.Code, priv.Body)
	}
	c.cookie = nil

	assertGuest := func(raw string) {
		t.Helper()
		if strings.Contains(raw, `"tags":null`) || strings.Contains(raw, `"tags": null`) {
			t.Fatalf("访客数据把空标签写成了 null: %s", raw)
		}
		if !strings.Contains(raw, `"tags":[]`) {
			t.Fatalf("无标签书签应序列化为 tags:[]: %s", raw)
		}
		for _, secret := range []string{"机密标签", "hidden-tag.example.com"} {
			if strings.Contains(raw, secret) {
				t.Fatalf("访客响应泄露 %q", secret)
			}
		}
		var bs bootstrap
		if err := json.Unmarshal([]byte(raw), &bs); err != nil {
			t.Fatalf("解析访客数据: %v", err)
		}
		if bs.Admin {
			t.Fatal("访客不应是管理员")
		}
		var found bool
		for _, g := range bs.Data.Groups {
			if g.Private {
				t.Fatal("访客不应看到私密分组")
			}
			for _, b := range g.Bookmarks {
				if b.Private {
					t.Fatal("访客不应看到私密书签")
				}
				if b.Tags == nil {
					t.Fatalf("书签 %q 的 tags 为 nil，应为空数组", b.Title)
				}
				if b.URL == "https://untagged.example.com" {
					found = true
					if len(b.Tags) != 0 {
						t.Fatalf("无标签书签应为空数组: %#v", b.Tags)
					}
				}
			}
		}
		if !found {
			t.Fatal("访客数据应包含无标签的公开书签")
		}
	}

	guest := c.do("GET", "/api/data", nil)
	if guest.Code != http.StatusOK {
		t.Fatalf("访客读取 /api/data: %d %s", guest.Code, guest.Body)
	}
	assertGuest(guest.Body.String())

	page := c.do("GET", "/", nil).Body.String()
	const marker = `<script id="np-boot" type="application/json">`
	start := strings.Index(page, marker)
	if start < 0 {
		t.Fatalf("未注入首屏数据: %s", page)
	}
	rest := page[start+len(marker):]
	end := strings.Index(rest, "</script>")
	if end < 0 {
		t.Fatal("首屏数据未闭合")
	}
	assertGuest(rest[:end])
}

func TestImportExport(t *testing.T) {
	c := newTestServer(t)
	c.login()
	exp := c.do("GET", "/api/export", nil)
	if exp.Code != 200 || !strings.Contains(exp.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("导出: %d", exp.Code)
	}
	before := c.srv.store.Get()

	html := `<DL><p><DT><H3>工具</H3><DL><p><DT><A HREF="https://tool.example.com">工具站</A></DL><p></DL>`
	res := decode[map[string]int](t, c.do("POST", "/api/import", map[string]string{"format": "html", "mode": "merge", "content": html}))
	if res["groups"] != 1 || res["bookmarks"] != 1 {
		t.Fatalf("导入书签: %v", res)
	}
	// 再次合并不应产生重复
	res = decode[map[string]int](t, c.do("POST", "/api/import", map[string]string{"format": "html", "mode": "merge", "content": html}))
	if res["groups"] != 0 || res["bookmarks"] != 0 {
		t.Fatalf("重复导入应去重: %v", res)
	}
	// 用导出的 JSON 覆盖恢复
	rec := c.do("POST", "/api/import", map[string]string{"format": "json", "mode": "replace", "content": exp.Body.String()})
	if rec.Code != 200 {
		t.Fatalf("恢复: %d %s", rec.Code, rec.Body)
	}
	after := c.srv.store.Get()
	a, _ := json.Marshal(before)
	b, _ := json.Marshal(after)
	if !bytes.Equal(a, b) {
		t.Fatal("导出再导入后数据应一致")
	}
	if rec := c.do("POST", "/api/import", map[string]string{"format": "json", "mode": "replace", "content": "{bad"}); rec.Code != 400 {
		t.Fatalf("坏文件应 400: %d", rec.Code)
	}
}

func TestSelectiveImportAndBatchDelete(t *testing.T) {
	c := newTestServer(t)
	c.login()

	// 预览：书签栏是一个文件夹，子文件夹拍平成单独的分组；不写入数据
	html := `<DL><p>
<DT><H3 PERSONAL_TOOLBAR_FOLDER="true">书签栏</H3><DL><p>
  <DT><A HREF="https://a.example.com">A</A>
  <DT><H3>工具</H3><DL><p><DT><A HREF="https://t.example.com">T</A></DL><p>
</DL><p></DL>`
	before := len(c.srv.store.Get().Groups)
	pv := decode[struct {
		Folders []importFolder `json:"folders"`
	}](t, c.do("POST", "/api/import/preview", map[string]string{"content": html}))
	if len(pv.Folders) != 2 || pv.Folders[0].Name != "书签栏" || pv.Folders[1].Name != "工具" || len(c.srv.store.Get().Groups) != before {
		t.Fatalf("预览结果错误: %+v", pv.Folders)
	}

	// 按文件夹导入：只导入勾选的
	res := decode[map[string]int](t, c.do("POST", "/api/import/bookmarks", map[string]any{
		"folders": []importFolder{{Name: "书签栏", Bookmarks: []importBookmark{{Title: "A", URL: "https://a.example.com"}}}},
	}))
	if res["groups"] != 1 || res["bookmarks"] != 1 {
		t.Fatalf("按文件夹导入: %v", res)
	}
	d := c.srv.store.Get()
	g := d.Groups[len(d.Groups)-1]
	if g.Name != "书签栏" || len(g.Bookmarks) != 1 {
		t.Fatalf("应新建分组「书签栏」: %+v", g)
	}

	// 导入到指定分组：重复地址跳过，无效地址计数
	res = decode[map[string]int](t, c.do("POST", "/api/import/bookmarks", map[string]any{
		"groupId": g.ID,
		"folders": []importFolder{{Name: "x", Bookmarks: []importBookmark{
			{Title: "A", URL: "https://a.example.com"}, {Title: "T", URL: "https://t.example.com"}, {Title: "坏", URL: "javascript:alert(1)"},
		}}},
	}))
	if res["groups"] != 0 || res["bookmarks"] != 1 || res["duplicates"] != 1 || res["invalid"] != 1 {
		t.Fatalf("导入到指定分组: %v", res)
	}
	if rec := c.do("POST", "/api/import/bookmarks", map[string]any{"groupId": "nope", "folders": []importFolder{{Name: "x", Bookmarks: []importBookmark{{URL: "https://z.example.com"}}}}}); rec.Code != 404 {
		t.Fatalf("分组不存在应 404: %d", rec.Code)
	}
	if rec := c.do("POST", "/api/import/bookmarks", map[string]any{"folders": []importFolder{}}); rec.Code != 400 {
		t.Fatalf("未选择书签应 400: %d", rec.Code)
	}

	// 批量删除
	g = c.srv.store.Get().Groups[len(c.srv.store.Get().Groups)-1]
	ids := []string{g.Bookmarks[0].ID, g.Bookmarks[1].ID, "nope"}
	del := decode[map[string]int](t, c.do("POST", "/api/bookmarks/delete", map[string]any{"ids": ids}))
	if del["deleted"] != 2 || len(c.srv.store.Get().Groups[len(c.srv.store.Get().Groups)-1].Bookmarks) != 0 {
		t.Fatalf("批量删除: %v", del)
	}
	if rec := c.do("POST", "/api/bookmarks/delete", map[string]any{"ids": []string{}}); rec.Code != 400 {
		t.Fatalf("空列表应 400: %d", rec.Code)
	}

	// 批量设置与批量移动
	d = c.srv.store.Get()
	src, dst := d.Groups[0], d.Groups[1]
	pids := []string{src.Bookmarks[0].ID, src.Bookmarks[1].ID}
	if r := decode[map[string]int](t, c.do("POST", "/api/bookmarks/patch", map[string]any{"ids": pids, "private": true})); r["updated"] != 2 {
		t.Fatalf("批量设置: %v", r)
	}
	if b := c.srv.store.Get().Groups[0].Bookmarks; !b[0].Private || !b[1].Private {
		t.Fatal("批量设置未生效")
	}
	if rec := c.do("POST", "/api/bookmarks/patch", map[string]any{"ids": pids}); rec.Code != 400 {
		t.Fatalf("没有修改字段应 400: %d", rec.Code)
	}
	if r := decode[map[string]int](t, c.do("POST", "/api/bookmarks/move", map[string]any{"ids": pids, "groupId": dst.ID})); r["moved"] != 2 {
		t.Fatalf("批量移动: %v", r)
	}
	if got := c.srv.store.Get().Groups[1].Bookmarks; len(got) != len(dst.Bookmarks)+2 || got[len(got)-2].ID != pids[0] {
		t.Fatalf("批量移动结果错误: %+v", got)
	}
	if rec := c.do("POST", "/api/bookmarks/move", map[string]any{"ids": pids, "groupId": "nope"}); rec.Code != 404 {
		t.Fatalf("目标分组不存在应 404: %d", rec.Code)
	}

	// 访客不能调用
	guest := newTestServer(t)
	for _, p := range []string{"/api/bookmarks/delete", "/api/bookmarks/patch", "/api/bookmarks/move"} {
		if rec := guest.do("POST", p, map[string]any{"ids": []string{"a"}}); rec.Code != 401 {
			t.Fatalf("访客调用 %s 应 401: %d", p, rec.Code)
		}
	}
	if rec := guest.do("POST", "/api/import/preview", map[string]string{"content": html}); rec.Code != 401 {
		t.Fatalf("访客预览应 401: %d", rec.Code)
	}
}

func TestScanValidation(t *testing.T) {
	c := newTestServer(t)
	c.login()
	if rec := c.do("POST", "/api/scan", map[string]any{"targets": "10.0.0.0/16"}); rec.Code != 400 {
		t.Fatalf("过大网段应 400: %d", rec.Code)
	}
	if rec := c.do("POST", "/api/scan", map[string]any{"targets": "10.0.0.1", "portSpec": "9000-80"}); rec.Code != 400 {
		t.Fatalf("反向端口范围应 400: %d", rec.Code)
	}
	if rec := c.do("POST", "/api/scan", map[string]any{"targets": "10.0.0.0/24", "portSpec": "1-65535"}); rec.Code != 400 {
		t.Fatalf("超出探测上限应 400: %d", rec.Code)
	}
	if rec := c.do("GET", "/api/scan/info", nil); rec.Code != 200 {
		t.Fatalf("scan info: %d", rec.Code)
	}
	if rec := c.do("GET", "/api/docker/containers", nil); rec.Code != 404 {
		t.Fatalf("未启用 Docker 发现应 404: %d", rec.Code)
	}
}

// 首屏数据嵌入 index.html，并与登录状态对应：访客看不到私密内容
func TestIndexBootstrapInjection(t *testing.T) {
	c := newTestServer(t)
	c.login()
	g := decode[store.Group](t, c.do("POST", "/api/groups", map[string]any{"name": "仅自己</script><b>", "private": true}))
	c.do("POST", "/api/groups/"+g.ID+"/bookmarks", map[string]any{"url": "https://secret.example.com"})

	extract := func(cl *client) bootstrap {
		body := cl.do("GET", "/", nil).Body.String()
		start := strings.Index(body, `<script id="np-boot" type="application/json">`)
		if start < 0 {
			t.Fatalf("未注入首屏数据: %s", body)
		}
		rest := body[start+len(`<script id="np-boot" type="application/json">`):]
		end := strings.Index(rest, "</script>")
		var bs bootstrap
		if err := json.Unmarshal([]byte(rest[:end]), &bs); err != nil {
			t.Fatalf("首屏数据无法解析（可能被提前闭合）: %v", err)
		}
		return bs
	}
	admin := extract(c)
	if !admin.Admin || admin.Data.Groups[len(admin.Data.Groups)-1].Name != "仅自己</script><b>" {
		t.Fatal("管理员首屏数据应包含私密分组，且特殊字符不能破坏页面")
	}
	guest := extract(&client{t: t, srv: c.srv})
	if guest.Admin {
		t.Fatal("访客不应是管理员")
	}
	for _, gg := range guest.Data.Groups {
		if gg.Private {
			t.Fatal("访客首屏数据不应包含私密分组")
		}
	}
	if cc := c.do("GET", "/", nil).Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("index.html 不应被缓存: %q", cc)
	}
}

func TestGzip(t *testing.T) {
	c := newTestServer(t)
	get := func(path string, gz bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		if gz {
			req.Header.Set("Accept-Encoding", "gzip, deflate, br")
		}
		rec := httptest.NewRecorder()
		c.srv.Handler().ServeHTTP(rec, req)
		return rec
	}
	plain := get("/assets/big.js", false)
	zipped := get("/assets/big.js", true)
	if plain.Header().Get("Content-Encoding") != "" || zipped.Header().Get("Content-Encoding") != "gzip" {
		t.Fatal("应按 Accept-Encoding 返回 gzip")
	}
	zr, err := gzip.NewReader(zipped.Body)
	if err != nil {
		t.Fatal(err)
	}
	unz, _ := io.ReadAll(zr)
	if !bytes.Equal(unz, plain.Body.Bytes()) || zipped.Body.Len() >= plain.Body.Len() {
		t.Fatal("解压后内容应一致且体积更小")
	}
	// ETag 协商缓存
	req := httptest.NewRequest("GET", "/assets/big.js", nil)
	req.Header.Set("If-None-Match", plain.Header().Get("ETag"))
	rec := httptest.NewRecorder()
	c.srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Fatalf("ETag 匹配应返回 304: %d", rec.Code)
	}
	if get("/api/data", true).Header().Get("Content-Encoding") != "gzip" {
		t.Fatal("/api/data 应支持 gzip")
	}
}

func TestRevokeAllSessions(t *testing.T) {
	c := newTestServer(t)
	c.login()
	other := &client{t: t, srv: c.srv, cookie: c.cookie}
	rec := c.do("POST", "/api/auth/revoke", map[string]any{})
	if rec.Code != 200 {
		t.Fatalf("revoke: %d", rec.Code)
	}
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == "navpage_session" {
			c.cookie = ck
		}
	}
	if me := decode[map[string]bool](t, other.do("GET", "/api/auth/me", nil)); me["admin"] {
		t.Fatal("其他设备的会话应失效")
	}
	if me := decode[map[string]bool](t, c.do("GET", "/api/auth/me", nil)); !me["admin"] {
		t.Fatal("当前设备应保持登录")
	}
	if c.srv.store.Secrets().SessionGen != 1 {
		t.Fatal("会话代数应持久化")
	}
}

func TestGlobalLoginLimit(t *testing.T) {
	c := newTestServer(t)
	for i := 0; i < 30; i++ {
		req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"password":"wrong"}`))
		req.RemoteAddr = fmt.Sprintf("198.51.100.%d:1", i)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		c.srv.Handler().ServeHTTP(httptest.NewRecorder(), req)
	}
	if rec := c.do("POST", "/api/auth/login", map[string]string{"password": testPassword}); rec.Code != 429 {
		t.Fatalf("换 IP 暴力破解应触发全局限流: %d", rec.Code)
	}
}
