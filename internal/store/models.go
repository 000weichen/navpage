// Package store 负责数据模型与 JSON 文件持久化。
package store

// CurrentVersion 是当前数据文件格式版本。
// 2 起书签带 tags。3 起：版本低于 3 时，仍停在旧默认不透明度的清透冰蓝（preset ice、0.68）
// 和夜深墨青（preset ink、0.5）分别调到 0.76 和 0.72。其余数值、其余预设，以及已经是版本 3 的数据不动。
const CurrentVersion = 3

// Data 是 data.json 的完整结构。
type Data struct {
	Version  int      `json:"version"`
	Settings Settings `json:"settings"`
	Groups   []Group  `json:"groups"`
}

// Group 是一个书签分组。
type Group struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Icon      string     `json:"icon"`
	Private   bool       `json:"private"`
	Bookmarks []Bookmark `json:"bookmarks"`
}

// Icon 描述书签图标来源。Type: auto | upload | url | letter。
type Icon struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Bookmark 是单个书签。
type Bookmark struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	InternalURL string `json:"internalUrl"`
	Description string `json:"description"`
	Icon        Icon   `json:"icon"`
	NewTab      bool   `json:"newTab"`
	StatusCheck bool   `json:"statusCheck"`
	Private     bool   `json:"private"`
	// Tags 书签标签。缺失时迁移为空数组；访客看不到私密书签，因此也看不到它们的标签。
	Tags []string `json:"tags"`
}

// Settings 是全部界面设置。
type Settings struct {
	Title      string     `json:"title"`
	Theme      Theme      `json:"theme"`
	Background Background `json:"background"`
	Search     Search     `json:"search"`
	Widgets    Widgets    `json:"widgets"`
	Layout     Layout     `json:"layout"`
	Network    Network    `json:"network"`
}

// Theme 主题设置。
type Theme struct {
	Mode        string  `json:"mode"` // light | dark | auto
	Preset      string  `json:"preset"`
	Primary     string  `json:"primary"`
	CardStyle   string  `json:"cardStyle"` // glass | solid | transparent
	CardOpacity float64 `json:"cardOpacity"`
	Radius      int     `json:"radius"`
	IconSize    int     `json:"iconSize"`
	Columns     int     `json:"columns"`    // 0 = 自动
	TextColor   string  `json:"textColor"`  // 背景上文字颜色，空 = 自动
	CardLayout  string  `json:"cardLayout"` // row | tile
	ShowDesc    bool    `json:"showDesc"`
	// 侧边栏外观，独立于卡片和预设主题
	SidebarStyle   string  `json:"sidebarStyle"` // glass | solid | transparent
	SidebarOpacity float64 `json:"sidebarOpacity"`
	SidebarLayout  string  `json:"sidebarLayout"` // floating（悬浮圆角）| docked（贴边）
	SidebarAlign   string  `json:"sidebarAlign"`  // 分组列表在侧边栏中的位置：top | center | bottom
}

// Gradient 渐变背景。
type Gradient struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Angle int    `json:"angle"`
}

// Background 背景设置。
type Background struct {
	Type     string   `json:"type"`   // bing | upload | url | color | gradient
	Upload   string   `json:"upload"` // /uploads/xxx
	URL      string   `json:"url"`
	Color    string   `json:"color"`
	Gradient Gradient `json:"gradient"`
	Blur     int      `json:"blur"`
	Mask     float64  `json:"mask"`
}

// Engine 搜索引擎，URL 中的 %s 会被替换为关键词。
type Engine struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Search 搜索设置。
type Search struct {
	Enabled bool     `json:"enabled"`
	Engine  string   `json:"engine"`
	Engines []Engine `json:"engines"`
	NewTab  bool     `json:"newTab"`
}

// WeatherSettings 天气组件设置。
type WeatherSettings struct {
	Enabled   bool    `json:"enabled"`
	Provider  string  `json:"provider"` // openmeteo | qweather
	City      string  `json:"city"`
	UseCoords bool    `json:"useCoords"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
}

// Widgets 小组件设置。
type Widgets struct {
	Clock       bool            `json:"clock"`
	ShowSeconds bool            `json:"showSeconds"`
	Hour12      bool            `json:"hour12"`
	Date        bool            `json:"date"`
	Hitokoto    bool            `json:"hitokoto"`
	Weather     WeatherSettings `json:"weather"`
	// Frequent 在书签上方显示“最近常用”（按每台设备自己的访问记录）
	Frequent bool `json:"frequent"`
	// Compact 紧凑模式：缩小时钟，减少书签上方占用的空间
	Compact bool `json:"compact"`
}

// Layout 布局设置。
type Layout struct {
	SidebarCollapsed bool `json:"sidebarCollapsed"`
	MaxWidth         int  `json:"maxWidth"`
}

// Network 内外网设置。
type Network struct {
	Mode          string   `json:"mode"` // auto | internal | external
	InternalHosts []string `json:"internalHosts"`
}

// Public 返回对访客可见的数据：去掉私密分组/书签、内网地址和定位信息。
func (d Data) Public() Data {
	out := Data{Version: d.Version, Settings: d.Settings, Groups: make([]Group, 0, len(d.Groups))}
	out.Settings.Network.InternalHosts = []string{}
	out.Settings.Widgets.Weather.Lat = 0
	out.Settings.Widgets.Weather.Lon = 0
	for _, g := range d.Groups {
		if g.Private {
			continue
		}
		ng := g
		ng.Bookmarks = make([]Bookmark, 0, len(g.Bookmarks))
		for _, b := range g.Bookmarks {
			if b.Private || b.URL == "" {
				continue
			}
			b.InternalURL = ""
			// 拷贝标签，避免和原数据共享底层数组。
			// make 的长度即使是 0 也是非 nil 切片；append 到 nil 上拷贝空切片会变回 nil，JSON 就会变成 null。
			tags := make([]string, len(b.Tags))
			copy(tags, b.Tags)
			b.Tags = tags
			ng.Bookmarks = append(ng.Bookmarks, b)
		}
		// 原本有书签但全部被过滤的分组，对访客隐藏
		if len(ng.Bookmarks) == 0 && len(g.Bookmarks) > 0 {
			continue
		}
		out.Groups = append(out.Groups, ng)
	}
	return out
}
