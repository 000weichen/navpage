package weather

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// OpenMeteo 免费、无需 Key 的数据源。
type OpenMeteo struct {
	Client  *http.Client
	GeoBase string
	APIBase string
	// ReverseBase 用坐标查地名的服务（OpenStreetMap Nominatim），为空时坐标模式显示“当前位置”
	ReverseBase string
}

// reverseName 用坐标查询城市名，失败时返回空字符串（只影响显示的地名）。
func (o *OpenMeteo) reverseName(ctx context.Context, lat, lon float64) string {
	if o.ReverseBase == "" {
		return ""
	}
	var v struct {
		Name    string `json:"name"`
		Address struct {
			City    string `json:"city"`
			Town    string `json:"town"`
			County  string `json:"county"`
			State   string `json:"state"`
			Country string `json:"country"`
		} `json:"address"`
	}
	u := fmt.Sprintf("%s/reverse?format=jsonv2&zoom=10&accept-language=zh-CN&lat=%.4f&lon=%.4f", o.ReverseBase, lat, lon)
	// Nominatim 的使用规范要求带上能识别应用的 User-Agent
	if err := getJSON(ctx, o.Client, u, map[string]string{"User-Agent": "NavPage/1.0 (self-hosted start page)"}, &v); err != nil {
		return ""
	}
	a := v.Address
	for _, s := range []string{a.City, a.Town, a.County, a.State, v.Name, a.Country} {
		if s = strings.TrimSpace(s); s != "" {
			return s
		}
	}
	return ""
}

// wmo 把 WMO 天气代码转换为中文描述和图标类型。
func wmo(code int) (string, string) {
	switch code {
	case 0:
		return "晴", "clear"
	case 1:
		return "晴间多云", "partly"
	case 2:
		return "多云", "partly"
	case 3:
		return "阴", "overcast"
	case 45, 48:
		return "雾", "fog"
	case 51, 53, 55:
		return "毛毛雨", "drizzle"
	case 56, 57:
		return "冻毛毛雨", "drizzle"
	case 61:
		return "小雨", "rain"
	case 63:
		return "中雨", "rain"
	case 65:
		return "大雨", "rain"
	case 66, 67:
		return "冻雨", "rain"
	case 71:
		return "小雪", "snow"
	case 73:
		return "中雪", "snow"
	case 75:
		return "大雪", "snow"
	case 77:
		return "雪粒", "snow"
	case 80, 81, 82:
		return "阵雨", "rain"
	case 85, 86:
		return "阵雪", "snow"
	case 95:
		return "雷阵雨", "thunder"
	case 96, 99:
		return "雷阵雨伴冰雹", "thunder"
	}
	return "未知", "cloudy"
}

// Current 实现 Provider。
func (o *OpenMeteo) Current(ctx context.Context, q Query, _ Credentials) (*Weather, error) {
	lat, lon, name := q.Lat, q.Lon, q.City
	if !q.HasCoords {
		var geo struct {
			Results []struct {
				Name      string  `json:"name"`
				Latitude  float64 `json:"latitude"`
				Longitude float64 `json:"longitude"`
			} `json:"results"`
		}
		u := o.GeoBase + "/v1/search?count=1&language=zh&format=json&name=" + url.QueryEscape(q.City)
		if err := getJSON(ctx, o.Client, u, nil, &geo); err != nil {
			return nil, err
		}
		if len(geo.Results) == 0 {
			return nil, fmt.Errorf("找不到城市：%s", q.City)
		}
		lat, lon, name = geo.Results[0].Latitude, geo.Results[0].Longitude, geo.Results[0].Name
	} else {
		name = o.reverseName(ctx, lat, lon)
	}
	if name == "" {
		name = "当前位置"
	}
	var f struct {
		Current struct {
			Temp      float64 `json:"temperature_2m"`
			Humidity  float64 `json:"relative_humidity_2m"`
			FeelsLike float64 `json:"apparent_temperature"`
			IsDay     int     `json:"is_day"`
			Code      int     `json:"weather_code"`
			Wind      float64 `json:"wind_speed_10m"`
		} `json:"current"`
		Daily struct {
			Time []string  `json:"time"`
			Code []int     `json:"weather_code"`
			Max  []float64 `json:"temperature_2m_max"`
			Min  []float64 `json:"temperature_2m_min"`
		} `json:"daily"`
	}
	u := fmt.Sprintf("%s/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,relative_humidity_2m,apparent_temperature,is_day,weather_code,wind_speed_10m&daily=weather_code,temperature_2m_max,temperature_2m_min&timezone=auto&forecast_days=3",
		o.APIBase, lat, lon)
	if err := getJSON(ctx, o.Client, u, nil, &f); err != nil {
		return nil, err
	}
	text, icon := wmo(f.Current.Code)
	w := &Weather{
		Location: name, Temp: f.Current.Temp, FeelsLike: f.Current.FeelsLike, Humidity: f.Current.Humidity,
		WindSpeed: f.Current.Wind, Text: text, Icon: icon, IsDay: f.Current.IsDay == 1,
	}
	for i := range f.Daily.Time {
		if i >= len(f.Daily.Code) || i >= len(f.Daily.Max) || i >= len(f.Daily.Min) {
			break
		}
		t, ic := wmo(f.Daily.Code[i])
		w.Daily = append(w.Daily, Day{Date: f.Daily.Time[i], Max: f.Daily.Max[i], Min: f.Daily.Min[i], Text: t, Icon: ic})
	}
	return w, nil
}

// QWeather 和风天气，需要 API Key；新版控制台会分配独立的 API Host。
type QWeather struct {
	Client *http.Client
}

// qwIcon 把和风天气图标代码转换为统一图标类型。
func qwIcon(code string) (string, bool) {
	n, _ := strconv.Atoi(code)
	night := (n >= 150 && n < 200) || n == 350 || n == 351 || n == 456 || n == 457
	switch {
	case n == 100 || n == 150 || n == 900 || n == 901:
		return "clear", !night
	case (n >= 101 && n <= 103) || (n >= 151 && n <= 153):
		return "partly", !night
	case n == 104:
		return "overcast", true
	case n >= 302 && n <= 304:
		return "thunder", !night
	case n == 309:
		return "drizzle", true
	case n >= 300 && n < 400:
		return "rain", !night
	case n >= 400 && n < 500:
		return "snow", !night
	case n >= 500 && n < 600:
		return "fog", true
	}
	return "cloudy", true
}

func qwErr(code string) error {
	switch code {
	case "401":
		return errors.New("和风天气认证失败，请检查 API Key 和 API Host")
	case "402":
		return errors.New("和风天气超过访问次数或余额不足")
	case "403":
		return errors.New("和风天气无访问权限")
	case "404":
		return errors.New("和风天气：查询的地区不存在")
	case "429":
		return errors.New("和风天气请求过于频繁")
	}
	return fmt.Errorf("和风天气返回错误码 %s", code)
}

func num(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

func qwBase(host string) string {
	host = strings.TrimRight(strings.TrimSpace(host), "/")
	if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
		return host
	}
	return "https://" + host
}

// Current 实现 Provider。
func (qw *QWeather) Current(ctx context.Context, q Query, cred Credentials) (*Weather, error) {
	if cred.Key == "" {
		return nil, errors.New("未配置和风天气 API Key")
	}
	host := cred.Host
	if host == "" {
		host = "devapi.qweather.com"
	}
	base := qwBase(host)
	geoBase := base
	// 旧版公共域名的城市搜索在单独的 geoapi 域名；新版独立 API Host 同域
	if host == "devapi.qweather.com" || host == "api.qweather.com" {
		geoBase = "https://geoapi.qweather.com"
	}
	// Key 通过请求头传递，避免出现在 URL 和错误信息中
	hdr := map[string]string{"X-QW-Api-Key": cred.Key}

	loc := q.City
	if q.HasCoords {
		loc = fmt.Sprintf("%.2f,%.2f", q.Lon, q.Lat)
	}
	var geo struct {
		Code     string `json:"code"`
		Location []struct {
			Name string `json:"name"`
			ID   string `json:"id"`
		} `json:"location"`
	}
	if err := getJSON(ctx, qw.Client, geoBase+"/geo/v2/city/lookup?number=1&location="+url.QueryEscape(loc), hdr, &geo); err != nil {
		return nil, err
	}
	if geo.Code != "200" {
		return nil, qwErr(geo.Code)
	}
	if len(geo.Location) == 0 {
		return nil, fmt.Errorf("找不到城市：%s", q.City)
	}
	id, name := geo.Location[0].ID, geo.Location[0].Name

	var now struct {
		Code string `json:"code"`
		Now  struct {
			Temp      string `json:"temp"`
			FeelsLike string `json:"feelsLike"`
			Icon      string `json:"icon"`
			Text      string `json:"text"`
			Humidity  string `json:"humidity"`
			WindSpeed string `json:"windSpeed"`
		} `json:"now"`
	}
	if err := getJSON(ctx, qw.Client, base+"/v7/weather/now?location="+url.QueryEscape(id), hdr, &now); err != nil {
		return nil, err
	}
	if now.Code != "200" {
		return nil, qwErr(now.Code)
	}
	icon, isDay := qwIcon(now.Now.Icon)
	w := &Weather{
		Location: name, Temp: num(now.Now.Temp), FeelsLike: num(now.Now.FeelsLike), Humidity: num(now.Now.Humidity),
		WindSpeed: num(now.Now.WindSpeed), Text: now.Now.Text, Icon: icon, IsDay: isDay,
	}
	var daily struct {
		Code  string `json:"code"`
		Daily []struct {
			Date    string `json:"fxDate"`
			Max     string `json:"tempMax"`
			Min     string `json:"tempMin"`
			IconDay string `json:"iconDay"`
			TextDay string `json:"textDay"`
		} `json:"daily"`
	}
	// 预报失败不影响实时天气
	if err := getJSON(ctx, qw.Client, base+"/v7/weather/3d?location="+url.QueryEscape(id), hdr, &daily); err == nil && daily.Code == "200" {
		for _, d := range daily.Daily {
			ic, _ := qwIcon(d.IconDay)
			w.Daily = append(w.Daily, Day{Date: d.Date, Max: num(d.Max), Min: num(d.Min), Text: d.TextDay, Icon: ic})
		}
	}
	return w, nil
}
