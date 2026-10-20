package weather

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestOpenMeteo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/search":
			if r.URL.Query().Get("name") != "上海" {
				t.Errorf("城市参数错误: %s", r.URL.RawQuery)
			}
			w.Write([]byte(`{"results":[{"name":"上海","latitude":31.22,"longitude":121.46}]}`))
		case "/v1/forecast":
			w.Write([]byte(`{"current":{"temperature_2m":22.5,"relative_humidity_2m":60,"apparent_temperature":23,"is_day":1,"weather_code":61,"wind_speed_10m":10},
				"daily":{"time":["2026-10-19","2026-10-20"],"weather_code":[0,3],"temperature_2m_max":[25,24],"temperature_2m_min":[18,17]}}`))
		}
	}))
	defer srv.Close()
	o := &OpenMeteo{Client: srv.Client(), GeoBase: srv.URL, APIBase: srv.URL}
	w, err := o.Current(context.Background(), Query{City: "上海"}, Credentials{})
	if err != nil {
		t.Fatal(err)
	}
	if w.Location != "上海" || w.Temp != 22.5 || w.Text != "小雨" || w.Icon != "rain" || !w.IsDay || len(w.Daily) != 2 || w.Daily[1].Icon != "overcast" {
		t.Fatalf("解析错误: %+v", w)
	}
}

func TestOpenMeteoCoordsReverseName(t *testing.T) {
	fail := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/reverse":
			if r.Header.Get("User-Agent") == "" || r.URL.Query().Get("lat") != "1.2890" {
				t.Errorf("反查参数错误: %s %q", r.URL.RawQuery, r.Header.Get("User-Agent"))
			}
			if fail {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			w.Write([]byte(`{"name":"中区","address":{"city":"新加坡","country":"新加坡"}}`))
		case "/v1/forecast":
			w.Write([]byte(`{"current":{"temperature_2m":30,"weather_code":0,"is_day":1},"daily":{}}`))
		}
	}))
	defer srv.Close()
	o := &OpenMeteo{Client: srv.Client(), GeoBase: srv.URL, APIBase: srv.URL, ReverseBase: srv.URL}
	q := Query{Lat: 1.289, Lon: 103.85, HasCoords: true}
	if w, err := o.Current(context.Background(), q, Credentials{}); err != nil || w.Location != "新加坡" {
		t.Fatalf("应显示反查到的城市: %+v %v", w, err)
	}
	// 反查失败不影响天气，地名回退为“当前位置”
	fail = true
	if w, err := o.Current(context.Background(), q, Credentials{}); err != nil || w.Location != "当前位置" {
		t.Fatalf("反查失败时应回退: %+v %v", w, err)
	}
}

func TestQWeatherKeyNotLeaked(t *testing.T) {
	const key = "super-secret-key-123"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-QW-Api-Key") != key {
			w.Write([]byte(`{"code":"401"}`))
			return
		}
		if strings.Contains(r.URL.RawQuery, key) {
			t.Error("Key 不应出现在 URL 中")
		}
		switch r.URL.Path {
		case "/geo/v2/city/lookup":
			w.Write([]byte(`{"code":"200","location":[{"name":"杭州","id":"101210101"}]}`))
		case "/v7/weather/now":
			w.Write([]byte(`{"code":"200","now":{"temp":"20","feelsLike":"19","icon":"151","text":"多云","humidity":"70","windSpeed":"12"}}`))
		case "/v7/weather/3d":
			w.Write([]byte(`{"code":"200","daily":[{"fxDate":"2026-10-19","tempMax":"24","tempMin":"16","iconDay":"305","textDay":"小雨"}]}`))
		}
	}))
	defer srv.Close()

	qw := &QWeather{Client: srv.Client()}
	w, err := qw.Current(context.Background(), Query{City: "杭州"}, Credentials{Key: key, Host: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if w.Location != "杭州" || w.Temp != 20 || w.Icon != "partly" || w.IsDay || len(w.Daily) != 1 || w.Daily[0].Icon != "rain" {
		t.Fatalf("解析错误: %+v", w)
	}
	b, _ := json.Marshal(w)
	if strings.Contains(string(b), key) {
		t.Fatal("响应中不应包含 Key")
	}

	_, err = qw.Current(context.Background(), Query{City: "杭州"}, Credentials{Key: "wrong", Host: srv.URL})
	if err == nil || strings.Contains(err.Error(), "wrong") || !strings.Contains(err.Error(), "认证失败") {
		t.Fatalf("错误信息不正确: %v", err)
	}
	if _, err := qw.Current(context.Background(), Query{City: "x"}, Credentials{}); err == nil {
		t.Fatal("未配置 Key 应报错")
	}
}

type countingProvider struct{ n atomic.Int32 }

func (c *countingProvider) Current(ctx context.Context, q Query, cred Credentials) (*Weather, error) {
	c.n.Add(1)
	return &Weather{Location: q.City}, nil
}

func TestServiceCache(t *testing.T) {
	cp := &countingProvider{}
	s := NewService()
	s.Providers = map[string]Provider{"test": cp}
	for i := 0; i < 3; i++ {
		if _, err := s.Get(context.Background(), "test", Query{City: "北京"}, Credentials{}); err != nil {
			t.Fatal(err)
		}
	}
	if cp.n.Load() != 1 {
		t.Fatalf("应命中缓存，实际调用 %d 次", cp.n.Load())
	}
	s.Get(context.Background(), "test", Query{City: "上海"}, Credentials{})
	if cp.n.Load() != 2 {
		t.Fatal("不同城市应分别缓存")
	}
	s.ClearCache()
	s.Get(context.Background(), "test", Query{City: "北京"}, Credentials{})
	if cp.n.Load() != 3 {
		t.Fatal("清空缓存后应重新请求")
	}
	if _, err := s.Get(context.Background(), "test", Query{}, Credentials{}); err == nil {
		t.Fatal("未设置城市应报错")
	}
}
