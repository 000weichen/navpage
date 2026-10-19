package scan

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sort"
	"strconv"
	"strings"
)

// MaxHosts 单次扫描的地址上限（相当于 /22）。
const MaxHosts = 1024

// MaxProbes 单次扫描的探测次数上限（地址数 × 端口数）。
// 例如单个 IP 的全部 65535 个端口，或 /24 的 1-500 端口；最坏情况下全部超时约需 6 分钟。
const MaxProbes = 131072

// DefaultPorts 常见自托管服务端口。
var DefaultPorts = []int{
	80, 81, 443, 1880, 2283, 2342, 3000, 3001, 3002, 3005, 4533, 5000, 5001, 5005,
	5055, 5244, 5380, 5666, 5678, 5700, 6080, 6767, 6789, 7575, 7878, 8000, 8006,
	8080, 8081, 8082, 8083, 8086, 8088, 8090, 8096, 8112, 8123, 8181, 8200, 8384,
	8443, 8686, 8787, 8888, 8920, 8989, 9000, 9001, 9090, 9091, 9443, 9696, 9117,
	10000, 19999, 32400,
}

// ParseTargets 解析扫描目标，支持 CIDR、单个 IP、逗号/空格分隔的多个目标，仅支持 IPv4。
func ParseTargets(s string) ([]netip.Addr, error) {
	fields := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == ';' })
	if len(fields) == 0 {
		return nil, errors.New("请填写要扫描的网段，如 192.168.1.0/24")
	}
	seen := map[netip.Addr]bool{}
	var out []netip.Addr
	add := func(a netip.Addr) error {
		if seen[a] {
			return nil
		}
		if len(out) >= MaxHosts {
			return fmt.Errorf("扫描地址过多，单次最多 %d 个（/22）", MaxHosts)
		}
		seen[a] = true
		out = append(out, a)
		return nil
	}
	for _, f := range fields {
		if strings.Contains(f, "/") {
			p, err := netip.ParsePrefix(f)
			if err != nil {
				return nil, fmt.Errorf("网段格式错误：%s", f)
			}
			if !p.Addr().Is4() {
				return nil, errors.New("暂只支持 IPv4 网段")
			}
			if p.Bits() < 22 {
				return nil, fmt.Errorf("网段 %s 过大，最大支持 /22", f)
			}
			p = p.Masked()
			first, last := p.Addr(), lastAddr(p)
			for a := first; p.Contains(a); a = a.Next() {
				// /30 以上跳过网络地址和广播地址
				if p.Bits() <= 30 && (a == first || a == last) {
					continue
				}
				if err := add(a); err != nil {
					return nil, err
				}
			}
			continue
		}
		a, err := netip.ParseAddr(f)
		if err != nil || !a.Is4() {
			return nil, fmt.Errorf("IP 格式错误：%s", f)
		}
		if err := add(a); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func lastAddr(p netip.Prefix) netip.Addr {
	b := p.Addr().As4()
	host := 32 - p.Bits()
	v := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	v |= (1 << host) - 1
	return netip.AddrFrom4([4]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)})
}

// NormalizePorts 去重、校验端口；为空时使用默认端口。数量上限由 MaxProbes 在启动扫描时统一限制。
func NormalizePorts(ports []int) ([]int, error) {
	if len(ports) == 0 {
		return append([]int(nil), DefaultPorts...), nil
	}
	seen := map[int]bool{}
	var out []int
	for _, p := range ports {
		if p < 1 || p > 65535 {
			return nil, fmt.Errorf("端口无效：%d", p)
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out, nil
}

// ParsePorts 解析端口描述，支持单个端口和范围，用逗号 / 空格 / 分号分隔，
// 例如 "80, 443, 8000-8100"。为空时使用默认端口。
func ParsePorts(spec string) ([]int, error) {
	fields := strings.FieldsFunc(spec, func(r rune) bool {
		return r == ',' || r == '，' || r == ';' || r == ' ' || r == '\n' || r == '\t'
	})
	if len(fields) == 0 {
		return append([]int(nil), DefaultPorts...), nil
	}
	var ports []int
	for _, f := range fields {
		lo, hi, isRange := strings.Cut(f, "-")
		a, err := parsePort(lo)
		if err != nil {
			return nil, fmt.Errorf("端口格式错误：%s", f)
		}
		b := a
		if isRange {
			if b, err = parsePort(hi); err != nil {
				return nil, fmt.Errorf("端口格式错误：%s", f)
			}
			if a > b {
				return nil, fmt.Errorf("端口范围起点大于终点：%s", f)
			}
		}
		for p := a; p <= b; p++ {
			ports = append(ports, p)
		}
	}
	return NormalizePorts(ports)
}

func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 1 || n > 65535 {
		return 0, errors.New("invalid port")
	}
	return n, nil
}

var dockerNet = netip.MustParsePrefix("172.16.0.0/12")

// SuggestCIDRs 根据本机网卡推测局域网网段。容器使用 bridge 网络时通常只能看到 Docker 内部网段，此时返回空。
// 始终返回非 nil 切片：nil 会被编码为 JSON null，前端读取 length 时报错。
func SuggestCIDRs() []string {
	out := []string{}
	ifaces, err := net.Interfaces()
	if err != nil {
		return out
	}
	seen := map[string]bool{}
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		n := strings.ToLower(ifc.Name)
		if strings.HasPrefix(n, "docker") || strings.HasPrefix(n, "br-") || strings.HasPrefix(n, "veth") ||
			strings.HasPrefix(n, "virbr") || strings.HasPrefix(n, "cni") || strings.HasPrefix(n, "flannel") ||
			strings.HasPrefix(n, "tailscale") || strings.HasPrefix(n, "zt") || strings.Contains(n, "vethernet") {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip, ok := netip.AddrFromSlice(ipn.IP)
			if !ok {
				continue
			}
			ip = ip.Unmap()
			if !ip.Is4() || !ip.IsPrivate() || dockerNet.Contains(ip) {
				continue
			}
			p := netip.PrefixFrom(ip, 24).Masked().String()
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	sort.Strings(out)
	return out
}
