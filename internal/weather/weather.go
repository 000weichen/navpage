// Package weather 代理 Open-Meteo 与和风天气接口，并缓存结果。
package weather

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Query 查询条件：城市名或经纬度。
type Query struct {
	City      string
	Lat, Lon  float64
	HasCoords bool
}

// Credentials 和风天气凭据。
type Credentials struct {
	Key  string
	Host string
}

// Day 每日预报。
type Day struct {
	Date string  `json:"date"`
	Max  float64 `json:"max"`
	Min  float64 `json:"min"`
	Text string  `json:"text"`
	Icon string  `json:"icon"`
}

// Weather 统一的天气结果。Icon 取值：clear partly cloudy overcast fog drizzle rain snow thunder。
type Weather struct {
	Provider  string    `json:"provider"`
	Location  string    `json:"location"`
	Temp      float64   `json:"temp"`
	FeelsLike float64   `json:"feelsLike"`
	Humidity  float64   `json:"humidity"`
	WindSpeed float64   `json:"windSpeed"`
	Text      string    `json:"text"`
	Icon      string    `json:"icon"`
	IsDay     bool      `json:"isDay"`
	Daily     []Day     `json:"daily"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Provider 天气数据源。
type Provider interface {
	Current(ctx context.Context, q Query, cred Credentials) (*Weather, error)
}

type entry struct {
	w   *Weather
	err error
	at  time.Time
}

// Service 带缓存的天气服务。
type Service struct {
	Providers map[string]Provider
	ttl       time.Duration
	errTTL    time.Duration
	now       func() time.Time

	mu    sync.Mutex
	cache map[string]entry
}

// NewService 创建默认服务（Open-Meteo + 和风天气，缓存 30 分钟）。
func NewService() *Service {
	c := &http.Client{Timeout: 10 * time.Second}
	return &Service{
		Providers: map[string]Provider{
			"openmeteo": &OpenMeteo{
				Client: c, GeoBase: "https://geocoding-api.open-meteo.com", APIBase: "https://api.open-meteo.com",
				ReverseBase: "https://nominatim.openstreetmap.org",
			},
			"qweather": &QWeather{Client: c},
		},
		ttl:    30 * time.Minute,
		errTTL: 2 * time.Minute,
		now:    time.Now,
		cache:  map[string]entry{},
	}
}

// Get 查询天气，命中缓存时不请求上游。
func (s *Service) Get(ctx context.Context, provider string, q Query, cred Credentials) (*Weather, error) {
	p, ok := s.Providers[provider]
	if !ok {
		return nil, fmt.Errorf("未知的天气数据源: %s", provider)
	}
	if q.City == "" && !q.HasCoords {
		return nil, errors.New("未设置城市")
	}
	kh := sha256.Sum256([]byte(cred.Key + "|" + cred.Host))
	key := fmt.Sprintf("%s|%s|%v|%.3f|%.3f|%s", provider, q.City, q.HasCoords, q.Lat, q.Lon, hex.EncodeToString(kh[:6]))

	s.mu.Lock()
	if e, ok := s.cache[key]; ok {
		ttl := s.ttl
		if e.err != nil {
			ttl = s.errTTL
		}
		if s.now().Sub(e.at) < ttl {
			s.mu.Unlock()
			return e.w, e.err
		}
	}
	s.mu.Unlock()

	w, err := p.Current(ctx, q, cred)
	if err == nil {
		w.Provider = provider
		w.UpdatedAt = s.now()
	}
	s.mu.Lock()
	if len(s.cache) > 32 {
		s.cache = map[string]entry{}
	}
	s.cache[key] = entry{w: w, err: err, at: s.now()}
	s.mu.Unlock()
	return w, err
}

// ClearCache 清空缓存（修改凭据后调用）。
func (s *Service) ClearCache() {
	s.mu.Lock()
	s.cache = map[string]entry{}
	s.mu.Unlock()
}

func getJSON(ctx context.Context, c *http.Client, url string, header map[string]string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	for k, val := range header {
		req.Header.Set(k, val)
	}
	resp, err := c.Do(req)
	if err != nil {
		return errors.New("连接天气服务失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("天气服务返回 HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(v); err != nil {
		return errors.New("天气服务返回格式异常")
	}
	return nil
}
