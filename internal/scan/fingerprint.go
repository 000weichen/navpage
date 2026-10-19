package scan

import (
	"net/http"
	"strings"
)

type fingerprint struct {
	name   string
	title  []string
	body   []string
	header []string // 存在即匹配的响应头
}

// fingerprints 顺序即优先级，越具体的放越前面。
var fingerprints = []fingerprint{
	{name: "Jellyfin", title: []string{"jellyfin"}},
	{name: "Emby", title: []string{"emby"}},
	{name: "Plex", title: []string{"plex"}, header: []string{"X-Plex-Protocol"}},
	{name: "Home Assistant", title: []string{"home assistant"}},
	{name: "Portainer", title: []string{"portainer"}},
	{name: "qBittorrent", title: []string{"qbittorrent"}},
	{name: "Transmission", title: []string{"transmission"}, header: []string{"X-Transmission-Session-Id"}},
	{name: "OpenList", title: []string{"openlist"}},
	{name: "AList", title: []string{"alist"}},
	{name: "飞牛 fnOS", title: []string{"飞牛", "fnos"}, body: []string{"fnos"}},
	{name: "群晖 DSM", title: []string{"synology", "diskstation"}, body: []string{"synology", "syno."}},
	{name: "威联通 QTS", title: []string{"qts", "qnap"}, body: []string{"qnap"}},
	{name: "iStoreOS", title: []string{"istoreos"}},
	{name: "OpenWrt", title: []string{"openwrt", "immortalwrt"}, body: []string{"/luci-static/", "cgi-bin/luci"}},
	{name: "Proxmox VE", title: []string{"proxmox"}},
	{name: "TrueNAS", title: []string{"truenas"}},
	{name: "Unraid", title: []string{"unraid"}},
	{name: "Nextcloud", title: []string{"nextcloud"}},
	{name: "Immich", title: []string{"immich"}},
	{name: "PhotoPrism", title: []string{"photoprism"}},
	{name: "Vaultwarden", title: []string{"vaultwarden", "bitwarden"}},
	{name: "Gitea", title: []string{"gitea"}},
	{name: "Forgejo", title: []string{"forgejo"}},
	{name: "GitLab", title: []string{"gitlab"}},
	{name: "Grafana", title: []string{"grafana"}},
	{name: "Prometheus", title: []string{"prometheus"}},
	{name: "Uptime Kuma", title: []string{"uptime kuma"}},
	{name: "Nginx Proxy Manager", title: []string{"nginx proxy manager"}},
	{name: "Sonarr", title: []string{"sonarr"}},
	{name: "Radarr", title: []string{"radarr"}},
	{name: "Prowlarr", title: []string{"prowlarr"}},
	{name: "Jackett", title: []string{"jackett"}},
	{name: "Pi-hole", title: []string{"pi-hole"}},
	{name: "AdGuard Home", title: []string{"adguard"}},
	{name: "Syncthing", title: []string{"syncthing"}},
	{name: "File Browser", title: []string{"file browser", "filebrowser"}},
	{name: "Navidrome", title: []string{"navidrome"}},
	{name: "Komga", title: []string{"komga"}},
	{name: "Calibre-Web", title: []string{"calibre"}},
	{name: "Jupyter", title: []string{"jupyter"}},
	{name: "code-server", title: []string{"code-server"}},
	{name: "Node-RED", title: []string{"node-red"}},
	{name: "Frigate", title: []string{"frigate"}},
	{name: "Dockge", title: []string{"dockge"}},
	{name: "1Panel", title: []string{"1panel"}},
	{name: "宝塔面板", title: []string{"宝塔"}},
	{name: "Cockpit", title: []string{"cockpit"}},
	{name: "Webmin", title: []string{"webmin"}},
	{name: "MinIO", title: []string{"minio"}},
	{name: "Memos", title: []string{"memos"}},
	{name: "青龙面板", title: []string{"青龙"}},
	{name: "Sun-Panel", title: []string{"sun-panel"}},
	{name: "Homarr", title: []string{"homarr"}},
	{name: "Dashy", title: []string{"dashy"}},
	{name: "Heimdall", title: []string{"heimdall"}},
	{name: "pfSense", title: []string{"pfsense"}},
	{name: "OPNsense", title: []string{"opnsense"}},
	{name: "MikroTik RouterOS", title: []string{"routeros", "mikrotik"}},
	{name: "小米路由器", title: []string{"小米路由器", "xiaomi"}},
	{name: "华为路由器", title: []string{"huawei", "华为"}},
	{name: "TP-LINK", title: []string{"tp-link", "tplink"}},
	{name: "华硕路由器", title: []string{"asus"}},
	{name: "H3C", title: []string{"h3c"}},
	{name: "Nginx", title: []string{"welcome to nginx"}},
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
