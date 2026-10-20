package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPasswordAndToken(t *testing.T) {
	m := New("secret-pass", "key", 0, false, false)
	if !m.CheckPassword("secret-pass") || m.CheckPassword("wrong") || m.CheckPassword("") {
		t.Fatal("密码校验错误")
	}
	tok, _ := m.Token()
	if !m.Verify(tok) {
		t.Fatal("有效令牌应通过")
	}
	// 篡改有效期
	parts := strings.Split(tok, ".")
	forged := parts[0] + ".9999999999." + parts[2]
	if m.Verify(forged) {
		t.Fatal("篡改的令牌不应通过")
	}
	if m.Verify("garbage") || m.Verify("") {
		t.Fatal("非法令牌不应通过")
	}
	// 修改密码后旧令牌失效
	m2 := New("new-pass", "key", 0, false, false)
	if m2.Verify(tok) {
		t.Fatal("改密码后旧令牌应失效")
	}
	// 退出所有设备：切换会话代数后旧令牌失效，新令牌有效
	m.Rotate(1)
	if m.Verify(tok) {
		t.Fatal("Rotate 后旧令牌应失效")
	}
	tok2, _ := m.Token()
	if !m.Verify(tok2) || !New("secret-pass", "key", 1, false, false).Verify(tok2) {
		t.Fatal("新代数签发的令牌应有效，且重启后仍有效")
	}
}

func TestTokenExpiry(t *testing.T) {
	m := New("p", "k", 0, false, false)
	tok, _ := m.Token()
	m.now = func() time.Time { return time.Now().Add(SessionTTL + time.Minute) }
	if m.Verify(tok) {
		t.Fatal("过期令牌不应通过")
	}
}

func TestSecureCookieDetection(t *testing.T) {
	plain := httptest.NewRequest("GET", "http://192.168.1.2:3080/", nil)
	viaTunnel := httptest.NewRequest("GET", "/", nil)
	viaTunnel.Header.Set("X-Forwarded-Proto", "https")
	chained := httptest.NewRequest("GET", "/", nil)
	chained.Header.Set("X-Forwarded-Proto", "https, http")
	cases := []struct {
		secure, trust bool
		r             *http.Request
		want          bool
	}{
		{false, false, plain, false},
		{false, false, viaTunnel, false}, // 不信任代理时不能根据请求头判断，否则可伪造
		{false, true, plain, false},      // 局域网直接 HTTP 访问：不加 Secure，否则无法登录
		{false, true, viaTunnel, true},   // 经过 HTTPS 隧道：自动加 Secure
		{false, true, chained, true},
		{true, false, plain, true}, // COOKIE_SECURE=true 时始终加
	}
	for i, c := range cases {
		m := New("p", "k", 0, c.secure, c.trust)
		rec := httptest.NewRecorder()
		m.SetSession(rec, c.r)
		if got := rec.Result().Cookies()[0].Secure; got != c.want {
			t.Errorf("用例 %d: Secure=%v, want %v", i, got, c.want)
		}
	}
}

func TestCookieRoundTrip(t *testing.T) {
	m := New("p", "k", 0, true, false)
	rec := httptest.NewRecorder()
	m.SetSession(rec, httptest.NewRequest("GET", "/", nil))
	c := rec.Result().Cookies()[0]
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("Cookie 属性不正确: %+v", c)
	}
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(c)
	if !m.IsAdmin(req) {
		t.Fatal("应识别为管理员")
	}
	if m.IsAdmin(httptest.NewRequest("GET", "/", nil)) {
		t.Fatal("无 Cookie 不应为管理员")
	}
}

func TestLimiter(t *testing.T) {
	now := time.Now()
	l := NewLimiter(3, time.Minute, 5*time.Minute)
	l.now = func() time.Time { return now }
	for i := 0; i < 3; i++ {
		if ok, _ := l.Check("ip"); !ok {
			t.Fatal("锁定过早")
		}
		l.Fail("ip")
	}
	if ok, wait := l.Check("ip"); ok || wait <= 0 {
		t.Fatal("应被锁定")
	}
	if ok, _ := l.Check("other"); !ok {
		t.Fatal("其他 IP 不受影响")
	}
	now = now.Add(6 * time.Minute)
	if ok, _ := l.Check("ip"); !ok {
		t.Fatal("锁定应过期")
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "1.2.3.4:5678"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 9.9.9.9")
	if ip := New("p", "k", 0, false, false).ClientIP(r); ip != "1.2.3.4" {
		t.Fatal("不信任代理时应使用 RemoteAddr:", ip)
	}
	if ip := New("p", "k", 0, false, true).ClientIP(r); ip != "9.9.9.9" {
		t.Fatal("信任代理时应使用最后一跳:", ip)
	}
}
