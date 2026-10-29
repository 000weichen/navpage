package store

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// DefaultEngines 内置搜索引擎。
func DefaultEngines() []Engine {
	return []Engine{
		{ID: "bing", Name: "必应", URL: "https://www.bing.com/search?q=%s"},
		{ID: "google", Name: "Google", URL: "https://www.google.com/search?q=%s"},
		{ID: "baidu", Name: "百度", URL: "https://www.baidu.com/s?wd=%s"},
		{ID: "duckduckgo", Name: "DuckDuckGo", URL: "https://duckduckgo.com/?q=%s"},
		{ID: "github", Name: "GitHub", URL: "https://github.com/search?q=%s&type=repositories"},
		{ID: "bilibili", Name: "哔哩哔哩", URL: "https://search.bilibili.com/all?keyword=%s"},
	}
}

// DefaultSettings 返回默认设置。
func DefaultSettings() Settings {
	return Settings{
		Title: "我的导航",
		Theme: Theme{
			// 与前端 presets 中的「清透冰蓝」一致，作为空数据 / 首次启动的默认外观
			Mode: "auto", Preset: "ice", Primary: "#0369a1", CardStyle: "glass",
			CardOpacity: 0.76, Radius: 16, IconSize: 44, Columns: 0, TextColor: "",
			CardLayout: "row", ShowDesc: true,
			SidebarStyle: "glass", SidebarOpacity: 0.78, SidebarLayout: "floating", SidebarAlign: "top",
		},
		Background: Background{
			Type: "bing", Color: "#1e293b",
			Gradient: Gradient{From: "#4f46e5", To: "#06b6d4", Angle: 135},
			Blur:     0, Mask: 0.25,
		},
		Search: Search{Enabled: true, Engine: "bing", Engines: DefaultEngines(), NewTab: true},
		Widgets: Widgets{
			Clock: true, Date: true, Hitokoto: true, Frequent: true,
			Weather: WeatherSettings{Enabled: false, Provider: "openmeteo", City: "北京"},
		},
		Layout:  Layout{SidebarCollapsed: false, MaxWidth: 1200},
		Network: Network{Mode: "auto", InternalHosts: []string{}},
	}
}

// DefaultData 首次启动时生成的示例数据。
func DefaultData() Data {
	mk := func(title, url, internal, desc string, check bool) Bookmark {
		return Bookmark{ID: NewID(), Title: title, URL: url, InternalURL: internal, Description: desc,
			Icon: Icon{Type: "auto"}, NewTab: true, StatusCheck: check}
	}
	return Data{
		Version:  CurrentVersion,
		Settings: DefaultSettings(),
		Groups: []Group{
			{ID: NewID(), Name: "常用", Icon: "⭐", Bookmarks: []Bookmark{
				mk("GitHub", "https://github.com", "", "代码托管平台", false),
				mk("哔哩哔哩", "https://www.bilibili.com", "", "视频弹幕网站", false),
				mk("知乎", "https://www.zhihu.com", "", "问答社区", false),
				mk("必应", "https://www.bing.com", "", "搜索引擎", false),
			}},
			{ID: NewID(), Name: "开发", Icon: "lucide:code", Bookmarks: []Bookmark{
				mk("MDN Web Docs", "https://developer.mozilla.org", "", "Web 技术文档", false),
				mk("Go", "https://go.dev", "", "Go 语言官网", false),
				mk("Vue.js", "https://vuejs.org", "", "渐进式 JavaScript 框架", false),
				mk("Docker Hub", "https://hub.docker.com", "", "容器镜像仓库", false),
			}},
			{ID: NewID(), Name: "家庭服务", Icon: "lucide:house", Bookmarks: []Bookmark{
				mk("路由器", "", "http://192.168.1.1", "仅内网地址，访客不可见", true),
			}},
		},
	}
}

var colorRe = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

func normColor(v, def string) string {
	v = strings.TrimSpace(v)
	if colorRe.MatchString(v) {
		return v
	}
	return def
}

func oneOf(v, def string, allowed ...string) string {
	for _, a := range allowed {
		if v == a {
			return v
		}
	}
	return def
}

func clampI(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampF(v, lo, hi float64) float64 {
	if v != v || v < lo { // NaN 或过小
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n])
}

// normalizeSettings 校正非法值，保证前端拿到的设置总是合法的。
func normalizeSettings(s *Settings) {
	def := DefaultSettings()
	s.Title = truncate(strings.TrimSpace(s.Title), 40)
	if s.Title == "" {
		s.Title = def.Title
	}

	t := &s.Theme
	t.Mode = oneOf(t.Mode, def.Theme.Mode, "light", "dark", "auto")
	t.Preset = truncate(strings.TrimSpace(t.Preset), 32)
	t.Primary = normColor(t.Primary, def.Theme.Primary)
	t.CardStyle = oneOf(t.CardStyle, def.Theme.CardStyle, "glass", "solid", "transparent")
	t.CardOpacity = clampF(t.CardOpacity, 0, 1)
	t.Radius = clampI(t.Radius, 0, 32)
	t.IconSize = clampI(t.IconSize, 24, 96)
	t.Columns = clampI(t.Columns, 0, 12)
	if t.TextColor != "" {
		t.TextColor = normColor(t.TextColor, "")
	}
	t.CardLayout = oneOf(t.CardLayout, def.Theme.CardLayout, "row", "tile")
	t.SidebarStyle = oneOf(t.SidebarStyle, def.Theme.SidebarStyle, "glass", "solid", "transparent")
	t.SidebarOpacity = clampF(t.SidebarOpacity, 0, 1)
	t.SidebarLayout = oneOf(t.SidebarLayout, def.Theme.SidebarLayout, "floating", "docked")
	t.SidebarAlign = oneOf(t.SidebarAlign, def.Theme.SidebarAlign, "top", "center", "bottom")

	b := &s.Background
	b.Type = oneOf(b.Type, def.Background.Type, "bing", "upload", "url", "color", "gradient")
	if b.Upload != "" && !isLocalPath(b.Upload, "/uploads/") {
		b.Upload = ""
	}
	if b.URL != "" {
		if u, err := NormalizeURL(b.URL); err == nil {
			b.URL = u
		} else {
			b.URL = ""
		}
	}
	b.Color = normColor(b.Color, def.Background.Color)
	b.Gradient.From = normColor(b.Gradient.From, def.Background.Gradient.From)
	b.Gradient.To = normColor(b.Gradient.To, def.Background.Gradient.To)
	b.Gradient.Angle = clampI(b.Gradient.Angle, 0, 360)
	b.Blur = clampI(b.Blur, 0, 40)
	b.Mask = clampF(b.Mask, 0, 0.9)

	engines := make([]Engine, 0, len(s.Search.Engines))
	seen := map[string]bool{}
	for _, e := range s.Search.Engines {
		e.ID = truncate(strings.TrimSpace(e.ID), 32)
		e.Name = truncate(strings.TrimSpace(e.Name), 20)
		e.URL = strings.TrimSpace(e.URL)
		if e.Name == "" || !strings.Contains(e.URL, "%s") || len(e.URL) > 1024 {
			continue
		}
		lower := strings.ToLower(e.URL)
		if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
			continue
		}
		if _, err := NormalizeURL(strings.ReplaceAll(e.URL, "%s", "x")); err != nil {
			continue
		}
		if e.ID == "" || seen[e.ID] {
			e.ID = NewID()
		}
		seen[e.ID] = true
		engines = append(engines, e)
		if len(engines) >= 20 {
			break
		}
	}
	if len(engines) == 0 {
		engines = DefaultEngines()
	}
	s.Search.Engines = engines
	found := false
	for _, e := range engines {
		if e.ID == s.Search.Engine {
			found = true
			break
		}
	}
	if !found {
		s.Search.Engine = engines[0].ID
	}

	w := &s.Widgets.Weather
	w.Provider = oneOf(w.Provider, def.Widgets.Weather.Provider, "openmeteo", "qweather")
	w.City = truncate(strings.TrimSpace(w.City), 50)
	w.Lat = clampF(w.Lat, -90, 90)
	w.Lon = clampF(w.Lon, -180, 180)

	if s.Layout.MaxWidth == 0 {
		s.Layout.MaxWidth = def.Layout.MaxWidth
	}
	s.Layout.MaxWidth = clampI(s.Layout.MaxWidth, 720, 3000)

	s.Network.Mode = oneOf(s.Network.Mode, def.Network.Mode, "auto", "internal", "external")
	hosts := make([]string, 0, len(s.Network.InternalHosts))
	for _, h := range s.Network.InternalHosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == "" || len(h) > 253 {
			continue
		}
		hosts = append(hosts, h)
		if len(hosts) >= 20 {
			break
		}
	}
	s.Network.InternalHosts = hosts
}
