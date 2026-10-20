package scan

import (
	"net/http"
	"strings"
)

// 服务类别，用作“按类型自动分组”时的分组名。
const (
	catMedia   = "影音媒体"
	catStorage = "存储与 NAS"
	catNetwork = "网络设备"
	catOps     = "开发运维"
	catHome    = "智能家居"
	catDash    = "其他服务"
)

type fingerprint struct {
	name   string
	cat    string
	title  []string
	body   []string
	header []string // 存在即匹配的响应头
}

// fingerprints 顺序即优先级，越具体的放越前面。
var fingerprints = []fingerprint{
	{name: "Jellyfin", cat: catMedia, title: []string{"jellyfin"}},
	{name: "Emby", cat: catMedia, title: []string{"emby"}},
	{name: "Plex", cat: catMedia, title: []string{"plex"}, header: []string{"X-Plex-Protocol"}},
	{name: "Home Assistant", cat: catHome, title: []string{"home assistant"}},
	{name: "Portainer", cat: catOps, title: []string{"portainer"}},
	{name: "qBittorrent", cat: catMedia, title: []string{"qbittorrent"}},
	{name: "Transmission", cat: catMedia, title: []string{"transmission"}, header: []string{"X-Transmission-Session-Id"}},
	{name: "OpenList", cat: catStorage, title: []string{"openlist"}},
	{name: "AList", cat: catStorage, title: []string{"alist"}},
	{name: "飞牛 fnOS", cat: catStorage, title: []string{"飞牛", "fnos"}, body: []string{"fnos"}},
	{name: "群晖 DSM", cat: catStorage, title: []string{"synology", "diskstation"}, body: []string{"synology", "syno."}},
	{name: "威联通 QTS", cat: catStorage, title: []string{"qts", "qnap"}, body: []string{"qnap"}},
	{name: "iStoreOS", cat: catNetwork, title: []string{"istoreos"}},
	{name: "OpenWrt", cat: catNetwork, title: []string{"openwrt", "immortalwrt"}, body: []string{"/luci-static/", "cgi-bin/luci"}},
	{name: "Proxmox VE", cat: catOps, title: []string{"proxmox"}},
	{name: "TrueNAS", cat: catStorage, title: []string{"truenas"}},
	{name: "Unraid", cat: catStorage, title: []string{"unraid"}},
	{name: "Nextcloud", cat: catStorage, title: []string{"nextcloud"}},
	{name: "Immich", cat: catMedia, title: []string{"immich"}},
	{name: "PhotoPrism", cat: catMedia, title: []string{"photoprism"}},
	{name: "Vaultwarden", cat: catDash, title: []string{"vaultwarden", "bitwarden"}},
	{name: "Gitea", cat: catOps, title: []string{"gitea"}},
	{name: "Forgejo", cat: catOps, title: []string{"forgejo"}},
	{name: "GitLab", cat: catOps, title: []string{"gitlab"}},
	{name: "Grafana", cat: catOps, title: []string{"grafana"}},
	{name: "Prometheus", cat: catOps, title: []string{"prometheus"}},
	{name: "Uptime Kuma", cat: catOps, title: []string{"uptime kuma"}},
	{name: "Nginx Proxy Manager", cat: catNetwork, title: []string{"nginx proxy manager"}},
	{name: "Sonarr", cat: catMedia, title: []string{"sonarr"}},
	{name: "Radarr", cat: catMedia, title: []string{"radarr"}},
	{name: "Prowlarr", cat: catMedia, title: []string{"prowlarr"}},
	{name: "Jackett", cat: catMedia, title: []string{"jackett"}},
	{name: "Pi-hole", cat: catNetwork, title: []string{"pi-hole"}},
	{name: "AdGuard Home", cat: catNetwork, title: []string{"adguard"}},
	{name: "Syncthing", cat: catStorage, title: []string{"syncthing"}},
	{name: "File Browser", cat: catStorage, title: []string{"file browser", "filebrowser"}},
	{name: "Navidrome", cat: catMedia, title: []string{"navidrome"}},
	{name: "Komga", cat: catMedia, title: []string{"komga"}},
	{name: "Calibre-Web", cat: catMedia, title: []string{"calibre"}},
	{name: "Jupyter", cat: catOps, title: []string{"jupyter"}},
	{name: "code-server", cat: catOps, title: []string{"code-server"}},
	{name: "Node-RED", cat: catHome, title: []string{"node-red"}},
	{name: "Frigate", cat: catHome, title: []string{"frigate"}},
	{name: "Dockge", cat: catOps, title: []string{"dockge"}},
	{name: "1Panel", cat: catOps, title: []string{"1panel"}},
	{name: "宝塔面板", cat: catOps, title: []string{"宝塔"}},
	{name: "Cockpit", cat: catOps, title: []string{"cockpit"}},
	{name: "Webmin", cat: catOps, title: []string{"webmin"}},
	{name: "MinIO", cat: catStorage, title: []string{"minio"}},
	{name: "Memos", cat: catDash, title: []string{"memos"}},
	{name: "青龙面板", cat: catOps, title: []string{"青龙"}},
	{name: "Sun-Panel", cat: catDash, title: []string{"sun-panel"}},
	{name: "Homarr", cat: catDash, title: []string{"homarr"}},
	{name: "Dashy", cat: catDash, title: []string{"dashy"}},
	{name: "Heimdall", cat: catDash, title: []string{"heimdall"}},
	{name: "pfSense", cat: catNetwork, title: []string{"pfsense"}},
	{name: "OPNsense", cat: catNetwork, title: []string{"opnsense"}},
	{name: "MikroTik RouterOS", cat: catNetwork, title: []string{"routeros", "mikrotik"}},
	{name: "小米路由器", cat: catNetwork, title: []string{"小米路由器", "xiaomi"}},
	{name: "华为路由器", cat: catNetwork, title: []string{"huawei", "华为"}},
	{name: "TP-LINK", cat: catNetwork, title: []string{"tp-link", "tplink"}},
	{name: "华硕路由器", cat: catNetwork, title: []string{"asus"}},
	{name: "H3C", cat: catNetwork, title: []string{"h3c"}},
	{name: "Nginx", cat: catOps, title: []string{"welcome to nginx"}},
}

// Category 返回服务名对应的类别，未知服务返回空字符串。
func Category(service string) string {
	for _, f := range fingerprints {
		if f.name == service {
			return f.cat
		}
	}
	return ""
}

// Fingerprint 根据标题、响应头和页面内容识别服务名，识别不了返回空字符串。
func Fingerprint(title string, h http.Header, body []byte) string {
	t := strings.ToLower(title)
	var lb string
	for _, f := range fingerprints {
		for _, s := range f.title {
			if strings.Contains(t, s) {
				return f.name
			}
		}
		for _, k := range f.header {
			if h.Get(k) != "" {
				return f.name
			}
		}
		if len(f.body) > 0 {
			if lb == "" {
				if len(body) > 64<<10 {
					body = body[:64<<10]
				}
				lb = strings.ToLower(string(body))
			}
			for _, s := range f.body {
				if strings.Contains(lb, s) {
					return f.name
				}
			}
		}
	}
	return ""
}
