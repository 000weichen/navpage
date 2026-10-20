// Package api 实现 HTTP 路由与处理函数。
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"navpage/internal/auth"
	"navpage/internal/bing"
	"navpage/internal/config"
	"navpage/internal/dockerdisc"
	"navpage/internal/icon"
	"navpage/internal/notify"
	"navpage/internal/scan"
	"navpage/internal/status"
	"navpage/internal/store"
	"navpage/internal/weather"
)

// Version 由 main 在编译时注入。
var Version = "dev"

// Server 聚合所有服务。
type Server struct {
	cfg     *config.Config
	store   *store.Store
	auth    *auth.Manager
	icons   *icon.Service
	bing    *bing.Service
	weather *weather.Service
	status  *status.Checker
	scanner *scan.Scanner
	docker  *dockerdisc.Client
	hito    *hitokoto
	web     fs.FS
	handler http.Handler
}

// New 创建服务器。web 是前端构建产物的文件系统。
func New(cfg *config.Config, st *store.Store, web fs.FS) *Server {
	sec := st.Secrets()
	s := &Server{
		cfg:     cfg,
		store:   st,
		auth:    auth.New(cfg.AdminPassword, sec.SessionKey, sec.SessionGen, cfg.CookieSecure, cfg.TrustProxy),
		icons:   icon.New(st.IconsDir()),
		bing:    bing.New(filepath.Join(st.CacheDir(), "bing")),
		weather: weather.NewService(),
		status:  status.New(),
		hito:    newHitokoto(),
		web:     web,
	}
	s.scanner = scan.New(s.icons)
	s.status.OnChange = s.onStatusChange
	if cfg.EnableDockerDiscovery {
		s.docker = dockerdisc.New(cfg.DockerHost)
	}
	s.handler = s.routes()
	return s
}

// Handler 返回根 HTTP 处理器。
func (s *Server) Handler() http.Handler { return s.handler }

// Start 启动后台任务：图标抓取、状态检测、文件清理。
func (s *Server) Start(ctx context.Context) {
	s.icons.Run(ctx, 3, s.onIconResolved)
	s.enqueueMissingIcons()
	go s.status.Run(ctx, s.statusTargets)
	go s.gcLoop(ctx)
	go s.bingLoop(ctx)
	go s.backupLoop(ctx)
}

// backupLoop 启动时以及每小时检查一次，保证每天有一份快照（当天已有则跳过）。
func (s *Server) backupLoop(ctx context.Context) {
	t := time.NewTimer(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, err := s.store.DailySnapshot(time.Now()); err != nil {
				log.Printf("写入每日快照失败: %v", err)
			}
			t.Reset(time.Hour)
		}
	}
}

// snapshotBeforeImport 导入会改动大量数据，先留一份快照；失败只记录日志，不阻止导入。
func (s *Server) snapshotBeforeImport() {
	if err := s.store.PreImportSnapshot(time.Now()); err != nil {
		log.Printf("导入前快照失败: %v", err)
	}
}

// bingLoop 启动时以及每天零点过后预先下载必应壁纸，避免当天第一个访问者等待下载。
func (s *Server) bingLoop(ctx context.Context) {
	t := time.NewTimer(3 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 1, 0, 0, now.Location()).Sub(now)
		if s.store.Get().Settings.Background.Type == "bing" {
			c, cancel := context.WithTimeout(ctx, time.Minute)
			info, err := s.bing.Get(c)
			cancel()
			if err != nil || info.Date != now.Format("20060102") {
				next = 15 * time.Minute // 失败或拿到的是旧缓存，稍后重试
			}
		}
		t.Reset(next)
	}
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	a := s.requireAdmin

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": Version})
	})
	mux.HandleFunc("GET /api/data", s.handleData)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/auth/me", s.handleMe)
	mux.HandleFunc("POST /api/auth/revoke", a(s.handleRevokeAll))

	mux.HandleFunc("PUT /api/settings", a(s.handleUpdateSettings))
	mux.HandleFunc("GET /api/secrets", a(s.handleGetSecrets))
	mux.HandleFunc("PUT /api/secrets", a(s.handlePutSecrets))
	mux.HandleFunc("POST /api/notify/test", a(s.handleNotifyTest))

	mux.HandleFunc("POST /api/groups", a(s.handleCreateGroup))
	mux.HandleFunc("PUT /api/groups/order", a(s.handleReorderGroups))
	mux.HandleFunc("PUT /api/groups/{id}", a(s.handleUpdateGroup))
	mux.HandleFunc("DELETE /api/groups/{id}", a(s.handleDeleteGroup))
	mux.HandleFunc("POST /api/groups/{id}/bookmarks", a(s.handleCreateBookmark))
	mux.HandleFunc("POST /api/groups/{id}/bookmarks/batch", a(s.handleBatchBookmarks))
	mux.HandleFunc("PUT /api/groups/{id}/bookmarks/order", a(s.handleReorderBookmarks))
	mux.HandleFunc("PUT /api/bookmarks/{id}", a(s.handleUpdateBookmark))
	mux.HandleFunc("DELETE /api/bookmarks/{id}", a(s.handleDeleteBookmark))
	mux.HandleFunc("POST /api/bookmarks/delete", a(s.handleDeleteBookmarks))
	mux.HandleFunc("POST /api/bookmarks/patch", a(s.handlePatchBookmarks))
	mux.HandleFunc("POST /api/bookmarks/move", a(s.handleMoveBookmarks))
	mux.HandleFunc("POST /api/bookmarks/{id}/move", a(s.handleMoveBookmark))

	mux.HandleFunc("GET /api/meta", a(s.handleMeta))
	mux.HandleFunc("GET /api/icon", a(s.handleIcon))
	mux.HandleFunc("POST /api/uploads", a(s.handleUpload))
	mux.HandleFunc("GET /uploads/{name}", s.serveDataFile(s.store.UploadsDir()))
	mux.HandleFunc("GET /icons/{name}", s.serveDataFile(s.store.IconsDir()))

	mux.HandleFunc("GET /api/bing", s.handleBing)
	mux.HandleFunc("GET /api/bing/image", s.handleBingImage)
	mux.HandleFunc("GET /api/weather", s.handleWeather)
	mux.HandleFunc("GET /api/hitokoto", s.handleHitokoto)

	mux.HandleFunc("GET /api/status", a(s.handleStatus))
	mux.HandleFunc("POST /api/status/refresh", a(s.handleStatusRefresh))

	mux.HandleFunc("GET /api/export", a(s.handleExport))
	mux.HandleFunc("POST /api/import", a(s.handleImport))
	mux.HandleFunc("POST /api/import/preview", a(s.handleImportPreview))
	mux.HandleFunc("POST /api/import/bookmarks", a(s.handleImportBookmarks))

	mux.HandleFunc("GET /api/scan/info", a(s.handleScanInfo))
	mux.HandleFunc("POST /api/scan", a(s.handleScanStart))
	mux.HandleFunc("GET /api/scan/{id}", a(s.handleScanGet))
	mux.HandleFunc("DELETE /api/scan/{id}", a(s.handleScanCancel))
	mux.HandleFunc("GET /api/docker/containers", a(s.handleDockerContainers))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "接口不存在")
	})
	mux.Handle("/", s.spaHandler())
	return s.middleware(mux)
}

func isSafeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// middleware 设置安全响应头，并对所有写请求做 CSRF 校验。
// 浏览器跨站请求无法在不经 CORS 预检的情况下携带自定义请求头，而本服务不允许任何跨域。
func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
			if !isSafeMethod(r.Method) && r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
				writeError(w, http.StatusForbidden, "缺少 X-Requested-With 请求头")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireAdmin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.auth.IsAdmin(r) {
			writeError(w, http.StatusUnauthorized, "请先登录")
			return
		}
		h(w, r)
	}
}

// httpError 携带状态码的错误。
type httpError struct {
	status int
	msg    string
}

func (e *httpError) Error() string { return e.msg }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// fail 把错误映射为合适的 HTTP 状态码。
func fail(w http.ResponseWriter, err error) {
	var ve *store.ValidationError
	var he *httpError
	var mbe *http.MaxBytesError
	switch {
	case errors.As(err, &ve):
		writeError(w, http.StatusBadRequest, ve.Msg)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.As(err, &he):
		writeError(w, he.status, he.msg)
	case errors.As(err, &mbe):
		writeError(w, http.StatusRequestEntityTooLarge, "请求体过大")
	default:
		log.Printf("内部错误: %v", err)
		writeError(w, http.StatusInternalServerError, "服务器内部错误")
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any, max int64) error {
	mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mt != "application/json" {
		return &httpError{http.StatusUnsupportedMediaType, "Content-Type 必须为 application/json"}
	}
	r.Body = http.MaxBytesReader(w, r.Body, max)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return err
		}
		return &httpError{http.StatusBadRequest, "请求格式错误"}
	}
	return nil
}

// ---- 后台任务 ----

func (s *Server) onIconResolved(j icon.Job, path string) {
	_, err := s.store.Update(func(d *store.Data) error {
		d.SetAutoIcon(j.BookmarkID, path)
		return nil
	})
	if err != nil {
		log.Printf("保存图标失败: %v", err)
	}
}

func iconURLs(b store.Bookmark) []string {
	var urls []string
	if b.InternalURL != "" {
		urls = append(urls, b.InternalURL)
	}
	if b.URL != "" {
		urls = append(urls, b.URL)
	}
	return urls
}

func (s *Server) maybeEnqueue(b store.Bookmark) {
	if b.Icon.Type == "auto" && b.Icon.Value == "" {
		s.icons.Enqueue(icon.Job{BookmarkID: b.ID, URLs: iconURLs(b)})
	}
}

// enqueueMissingIcons 为所有“自动”但尚未获取（或文件已丢失）的图标排队抓取。
func (s *Server) enqueueMissingIcons() {
	d := s.store.Get()
	var lost []string
	for _, g := range d.Groups {
		for _, b := range g.Bookmarks {
			if b.Icon.Type != "auto" {
				continue
			}
			if b.Icon.Value != "" && !s.icons.Exists(b.Icon.Value) {
				lost = append(lost, b.ID)
				b.Icon.Value = ""
			}
			s.maybeEnqueue(b)
		}
	}
	if len(lost) > 0 {
		_, _ = s.store.Update(func(d *store.Data) error {
			for _, id := range lost {
				if gi, bi := d.BookmarkIndex(id); gi >= 0 {
					d.Groups[gi].Bookmarks[bi].Icon.Value = ""
				}
			}
			return nil
		})
	}
}

func (s *Server) statusTargets() []status.Target {
	d := s.store.Get()
	var ts []status.Target
	for _, g := range d.Groups {
		for _, b := range g.Bookmarks {
			if !b.StatusCheck {
				continue
			}
			u := b.InternalURL
			if u == "" {
				u = b.URL
			}
			ts = append(ts, status.Target{ID: b.ID, URL: u, Title: b.Title})
		}
	}
	return ts
}

// statusMessage 把一轮检测中的状态变化整理成一条通知。
func statusMessage(changes []status.Change) notify.Message {
	var down, up []string
	for _, c := range changes {
		if c.Online {
			up = append(up, "✅ "+c.Title+" 已恢复")
		} else {
			line := "🔴 " + c.Title + " 离线"
			if c.Error != "" {
				line += "（" + c.Error + "）"
			}
			down = append(down, line)
		}
	}
	var title string
	switch {
	case len(down) > 0 && len(up) > 0:
		title = fmt.Sprintf("NavPage：%d 个服务离线，%d 个恢复", len(down), len(up))
	case len(down) > 0:
		title = fmt.Sprintf("NavPage：%d 个服务离线", len(down))
	default:
		title = fmt.Sprintf("NavPage：%d 个服务已恢复", len(up))
	}
	return notify.Message{Title: title, Text: strings.Join(append(down, up...), "\n")}
}

// onStatusChange 在线状态变化时发送通知（未配置通知地址时什么也不做）。
func (s *Server) onStatusChange(changes []status.Change) {
	hook := s.store.Secrets().NotifyURL
	if hook == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := notify.Send(ctx, hook, statusMessage(changes)); err != nil {
		log.Printf("发送离线通知失败: %v", err)
	}
}

// gcLoop 每天清理一次未被引用、且超过 24 小时的图标和上传文件。
func (s *Server) gcLoop(ctx context.Context) {
	t := time.NewTimer(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.gcFiles()
			t.Reset(24 * time.Hour)
		}
	}
}

func (s *Server) gcFiles() {
	d := s.store.Get()
	used := map[string]bool{}
	if d.Settings.Background.Upload != "" {
		used[d.Settings.Background.Upload] = true
	}
	for _, g := range d.Groups {
		for _, b := range g.Bookmarks {
			used[b.Icon.Value] = true
		}
	}
	for prefix, dir := range map[string]string{"/icons/": s.store.IconsDir(), "/uploads/": s.store.UploadsDir()} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") || used[prefix+e.Name()] {
				continue
			}
			info, err := e.Info()
			if err != nil || time.Since(info.ModTime()) < 24*time.Hour {
				continue
			}
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
