package api

import (
	"context"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"navpage/internal/weather"
)

func (s *Server) handleBing(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	info, err := s.bing.Get(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, "必应壁纸暂时不可用")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"url": "/api/bing/image?d=" + info.Date, "title": info.Title, "copyright": info.Copyright, "date": info.Date,
	})
}

func (s *Server) handleBingImage(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	p, err := s.bing.ImagePath(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, "必应壁纸暂时不可用")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeFile(w, r, p)
}

// handleWeather 公开接口：只使用服务端保存的设置，访客无法借此代理任意请求。
func (s *Server) handleWeather(w http.ResponseWriter, r *http.Request) {
	ws := s.store.Get().Settings.Widgets.Weather
	if !ws.Enabled {
		writeError(w, http.StatusNotFound, "天气组件未启用")
		return
	}
	sec := s.store.Secrets()
	q := weather.Query{City: ws.City}
	if ws.UseCoords {
		q = weather.Query{Lat: ws.Lat, Lon: ws.Lon, HasCoords: true}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	res, err := s.weather.Get(ctx, ws.Provider, q, weather.Credentials{Key: sec.QWeatherKey, Host: sec.QWeatherHost})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

type quote struct {
	Text string `json:"text"`
	From string `json:"from"`
}

var localQuotes = []quote{
	{"路漫漫其修远兮，吾将上下而求索。", "屈原《离骚》"},
	{"不积跬步，无以至千里；不积小流，无以成江海。", "荀子《劝学》"},
	{"Talk is cheap. Show me the code.", "Linus Torvalds"},
	{"行到水穷处，坐看云起时。", "王维《终南别业》"},
	{"简单是可靠的先决条件。", "Edsger W. Dijkstra"},
	{"长风破浪会有时，直挂云帆济沧海。", "李白《行路难》"},
	{"Stay hungry, stay foolish.", "Steve Jobs"},
	{"千里之行，始于足下。", "老子《道德经》"},
	{"业精于勤，荒于嬉；行成于思，毁于随。", "韩愈《进学解》"},
	{"Premature optimization is the root of all evil.", "Donald Knuth"},
}

// hitokoto 代理一言接口：每分钟最多请求一次上游，失败时使用本地语录。
type hitokoto struct {
	client   *http.Client
	url      string
	mu       sync.Mutex
	cur      *quote
	at       time.Time
	failedAt time.Time
}

func newHitokoto() *hitokoto {
	return &hitokoto{client: &http.Client{Timeout: 5 * time.Second}, url: "https://v1.hitokoto.cn/?encode=json"}
}

func (h *hitokoto) get(ctx context.Context) quote {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	if h.cur != nil && now.Sub(h.at) < time.Minute {
		return *h.cur
	}
	if now.Sub(h.failedAt) > 5*time.Minute {
		if q, err := h.fetch(ctx); err == nil {
			h.cur, h.at = &q, now
			return q
		}
		h.failedAt = now
	}
	return localQuotes[rand.IntN(len(localQuotes))]
}

func (h *hitokoto) fetch(ctx context.Context) (quote, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, h.url, nil)
	resp, err := h.client.Do(req)
	if err != nil {
		return quote{}, err
	}
	defer resp.Body.Close()
	var v struct {
		Hitokoto string  `json:"hitokoto"`
		From     string  `json:"from"`
		FromWho  *string `json:"from_who"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&v); err != nil || v.Hitokoto == "" {
		return quote{}, io.ErrUnexpectedEOF
	}
	from := v.From
	if v.FromWho != nil && *v.FromWho != "" {
		from = *v.FromWho + "《" + v.From + "》"
	}
	return quote{Text: v.Hitokoto, From: from}, nil
}

func (s *Server) handleHitokoto(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, s.hito.get(ctx))
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.status.Results())
}

func (s *Server) handleStatusRefresh(w http.ResponseWriter, r *http.Request) {
	s.status.Trigger()
	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}
