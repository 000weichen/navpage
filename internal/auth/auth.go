// Package auth 实现单管理员的密码登录、HMAC 签名会话和登录限流。
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	CookieName = "navpage_session"
	SessionTTL = 30 * 24 * time.Hour
)

// Manager 管理会话的签发与校验。
type Manager struct {
	pwHash     [32]byte
	password   string
	sessionKey string
	secure     bool
	trustProxy bool
	Limiter    *Limiter
	// Global 限制所有来源的登录失败总次数，防止换 IP 暴力破解
	Global *Limiter
	now    func() time.Time

	mu  sync.RWMutex
	key []byte
}

// New 创建会话管理器。签名密钥由持久化的随机密钥、密码和会话代数共同派生：
// 修改密码或调用 Rotate（退出所有设备）都会使旧会话全部失效。
func New(password, sessionKey string, generation int, secure, trustProxy bool) *Manager {
	m := &Manager{
		pwHash:     sha256.Sum256([]byte(password)),
		password:   password,
		sessionKey: sessionKey,
		secure:     secure,
		trustProxy: trustProxy,
		Limiter:    NewLimiter(5, 15*time.Minute, 15*time.Minute),
		Global:     NewLimiter(30, time.Hour, 30*time.Minute),
		now:        time.Now,
	}
	m.Rotate(generation)
	return m
}

// Rotate 切换到新的会话代数，之前签发的所有令牌立即失效。
func (m *Manager) Rotate(generation int) {
	mac := hmac.New(sha256.New, []byte(m.sessionKey))
	mac.Write([]byte("navpage-session-v1|" + strconv.Itoa(generation) + "|" + m.password))
	m.mu.Lock()
	m.key = mac.Sum(nil)
	m.mu.Unlock()
}

// CheckPassword 恒定时间比较密码。
func (m *Manager) CheckPassword(pw string) bool {
	h := sha256.Sum256([]byte(pw))
	return subtle.ConstantTimeCompare(h[:], m.pwHash[:]) == 1
}

func (m *Manager) sign(payload string) string {
	m.mu.RLock()
	key := m.key
	m.mu.RUnlock()
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// Token 生成新的会话令牌。
func (m *Manager) Token() (string, time.Time) {
	exp := m.now().Add(SessionTTL)
	p := "v1." + strconv.FormatInt(exp.Unix(), 10)
	return p + "." + m.sign(p), exp
}

// Verify 校验令牌签名与有效期。
func (m *Manager) Verify(tok string) bool {
	i := strings.LastIndexByte(tok, '.')
	if i < 0 {
		return false
	}
	payload, sig := tok[:i], tok[i+1:]
	if !strings.HasPrefix(payload, "v1.") {
		return false
	}
	exp, err := strconv.ParseInt(payload[3:], 10, 64)
	if err != nil || m.now().Unix() >= exp {
		return false
	}
	return hmac.Equal([]byte(sig), []byte(m.sign(payload)))
}

// IsHTTPS 判断请求是否经由 HTTPS 到达：COOKIE_SECURE=true、直接 TLS，
// 或开启 TRUST_PROXY 时反向代理（Cloudflare Tunnel、Nginx 等）传来 X-Forwarded-Proto: https。
// 这样局域网 HTTP 访问可以正常登录，而经过 HTTPS 的会话 Cookie 仍然带 Secure 标志。
func (m *Manager) IsHTTPS(r *http.Request) bool {
	if m.secure || r.TLS != nil {
		return true
	}
	if !m.trustProxy {
		return false
	}
	proto := r.Header.Get("X-Forwarded-Proto")
	if i := strings.IndexByte(proto, ','); i >= 0 {
		proto = proto[:i] // 多层代理时取第一跳（客户端到最外层代理）
	}
	return strings.EqualFold(strings.TrimSpace(proto), "https")
}

// SetSession 写入会话 Cookie。
func (m *Manager) SetSession(w http.ResponseWriter, r *http.Request) {
	tok, exp := m.Token()
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: tok, Path: "/", Expires: exp,
		MaxAge: int(SessionTTL.Seconds()), HttpOnly: true, Secure: m.IsHTTPS(r), SameSite: http.SameSiteLaxMode,
	})
}

// ClearSession 清除会话 Cookie。
func (m *Manager) ClearSession(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: m.IsHTTPS(r), SameSite: http.SameSiteLaxMode,
	})
}

// IsAdmin 判断请求是否携带有效的管理员会话。
func (m *Manager) IsAdmin(r *http.Request) bool {
	c, err := r.Cookie(CookieName)
	return err == nil && m.Verify(c.Value)
}

// ClientIP 返回客户端 IP。开启 TRUST_PROXY 时取 X-Forwarded-For 最后一跳（由最近的代理追加）。
func (m *Manager) ClientIP(r *http.Request) string {
	if m.trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
				return ip
			}
		}
		if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Limiter 是按 key（客户端 IP）统计失败次数的登录限流器。
type Limiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	lockout time.Duration
	m       map[string]*attempt
	now     func() time.Time
}

type attempt struct {
	count  int
	first  time.Time
	locked time.Time
}

// NewLimiter 在 window 内失败 max 次后锁定 lockout 时长。
func NewLimiter(max int, window, lockout time.Duration) *Limiter {
	return &Limiter{max: max, window: window, lockout: lockout, m: map[string]*attempt{}, now: time.Now}
}

// Check 返回是否允许尝试，以及被锁定时的剩余时间。
func (l *Limiter) Check(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := l.m[key]
	if a == nil {
		return true, 0
	}
	if now := l.now(); now.Before(a.locked) {
		return false, a.locked.Sub(now)
	}
	return true, 0
}

// Fail 记录一次失败。
func (l *Limiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	a := l.m[key]
	if a == nil || now.Sub(a.first) > l.window {
		a = &attempt{first: now}
		l.m[key] = a
	}
	a.count++
	if a.count >= l.max {
		a.locked = now.Add(l.lockout)
		a.count = 0
		a.first = now
	}
	if len(l.m) > 1024 {
		for k, v := range l.m {
			if now.Sub(v.first) > l.window && now.After(v.locked) {
				delete(l.m, k)
			}
		}
	}
}

// Reset 登录成功后清除记录。
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, key)
}
