// Package netutil 提供内网地址判断等网络工具函数。
package netutil

import (
	"net/netip"
	"strings"
)

var cgnat = netip.MustParsePrefix("100.64.0.0/10")

// IsPrivateAddr 判断 IP 是否属于内网、本机或 CGNAT（如 Tailscale）地址。
func IsPrivateAddr(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || cgnat.Contains(ip)
}

// IsPrivateHost 判断主机名（IP 或域名）是否指向内网。
func IsPrivateHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.Trim(host, "[]"), "."))
	if h == "" {
		return false
	}
	if ip, err := netip.ParseAddr(h); err == nil {
		return IsPrivateAddr(ip)
	}
	if h == "localhost" || !strings.Contains(h, ".") {
		return true
	}
	for _, suf := range []string{".local", ".lan", ".home", ".internal", ".localdomain", ".home.arpa", ".localhost"} {
		if strings.HasSuffix(h, suf) {
			return true
		}
	}
	return false
}
