package scan

import (
	"net/netip"
	"regexp"
	"strings"
)

// 没有信息量的页面标题：HTTP 状态页、报错页、默认欢迎页、容器 ID、裸地址等。
// 这些标题直接当书签名会出现“307 Temporary Redirect”“a2d8f9590197”之类的条目。
var (
	statusTitleRe = regexp.MustCompile(`^(?:HTTP\s*)?[1-5]\d{2}\b`)
	junkPhraseRe  = regexp.MustCompile(`(?i)\b(?:bad request|bad gateway|forbidden|unauthorized|not found|moved permanently|temporary redirect|permanent redirect|service unavailable|gateway time-?out|internal server error|access denied|it works!?)\b|^index of /|^(?:error|redirect(?:ing)?|loading\.*|untitled|document|home|login|sign in|welcome|default page|test page|vite app|react app)$|^welcome to (?:nginx|openresty|tengine|caddy|apache|iis)|无法访问|访问被拒绝|页面不存在|^(?:登录|首页|错误|加载中\.*)$`)
	hexIDRe       = regexp.MustCompile(`^[0-9a-f]{12}(?:[0-9a-f]{52})?$`)
	addrTitleRe   = regexp.MustCompile(`^(?:https?://)?(?:\d{1,3}(?:\.\d{1,3}){3}|\[[0-9a-fA-F:]+\]|localhost)(?::\d{1,5})?/?$`)
)

// IsJunkTitle 判断页面标题是否不适合直接作为书签名称。
func IsJunkTitle(t string) bool {
	t = strings.TrimSpace(t)
	if t == "" {
		return true
	}
	if statusTitleRe.MatchString(t) || junkPhraseRe.MatchString(t) || hexIDRe.MatchString(strings.ToLower(t)) {
		return true
	}
	if addrTitleRe.MatchString(t) {
		return true
	}
	if _, err := netip.ParseAddr(strings.Trim(t, "[]")); err == nil {
		return true
	}
	return false
}

// DisplayName 为扫描结果生成书签名称：识别出的服务名 > 有意义的页面标题 > 地址:端口。
func DisplayName(r Result) string {
	if r.Service != "" {
		return r.Service
	}
	if !IsJunkTitle(r.Title) {
		return r.Title
	}
	if ip, err := netip.ParseAddr(r.IP); err == nil {
		return netip.AddrPortFrom(ip, uint16(r.Port)).String()
	}
	return r.IP
}
