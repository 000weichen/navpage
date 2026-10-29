package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"navpage/internal/notify"
	"navpage/internal/store"
)

type bootstrap struct {
	Admin   bool       `json:"admin"`
	Docker  bool       `json:"docker"`
	Version string     `json:"version"`
	Data    store.Data `json:"data"`
}

func (s *Server) bootstrapFor(r *http.Request) bootstrap {
	d := s.store.Get()
	admin := s.auth.IsAdmin(r)
	if !admin {
		d = d.Public()
	}
	return bootstrap{Admin: admin, Docker: s.docker != nil, Version: Version, Data: d}
}

func (s *Server) handleData(w http.ResponseWriter, r *http.Request) {
	b, err := json.Marshal(s.bootstrapFor(r))
	if err != nil {
		fail(w, err)
		return
	}
	writeBody(w, r, http.StatusOK, "application/json; charset=utf-8", b)
}

// ---- 鉴权 ----

const globalLimitKey = "*"

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := s.auth.ClientIP(r)
	ok, wait := s.auth.Limiter.Check(ip)
	if gok, gwait := s.auth.Global.Check(globalLimitKey); !gok && gwait > wait {
		ok, wait = false, gwait
	}
	if !ok {
		mins := int(wait.Minutes()) + 1
		w.Header().Set("Retry-After", fmt.Sprint(int(wait.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf("失败次数过多，请 %d 分钟后再试", mins))
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &in, 4<<10); err != nil {
		fail(w, err)
		return
	}
	if !s.auth.CheckPassword(in.Password) {
		s.auth.Limiter.Fail(ip)
		s.auth.Global.Fail(globalLimitKey)
		time.Sleep(300 * time.Millisecond)
		writeError(w, http.StatusUnauthorized, "密码错误")
		return
	}
	s.auth.Limiter.Reset(ip)
	s.auth.SetSession(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"admin": true})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.auth.ClearSession(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"admin": false})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"admin": s.auth.IsAdmin(r)})
}

// handleRevokeAll 退出所有设备：切换会话代数使所有旧会话失效，并为当前设备重新签发会话。
func (s *Server) handleRevokeAll(w http.ResponseWriter, r *http.Request) {
	var gen int
	err := s.store.UpdateSecrets(func(sec *store.Secrets) {
		sec.SessionGen++
		gen = sec.SessionGen
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.auth.Rotate(gen)
	s.auth.SetSession(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"admin": true})
}

// ---- 设置 ----

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	if err := decodeJSON(w, r, &raw, 64<<10); err != nil {
		fail(w, err)
		return
	}
	// 在当前设置基础上合并，支持只提交部分字段
	d, err := s.store.Update(func(d *store.Data) error {
		if err := json.Unmarshal(raw, &d.Settings); err != nil {
			return &store.ValidationError{Msg: "设置格式错误"}
		}
		return nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d.Settings)
}

var hostRe = regexp.MustCompile(`^[A-Za-z0-9.-]+(:\d{1,5})?$`)

// secretsView 只告诉前端“是否已设置”，通知地址也只返回主机名（地址里通常带令牌）。
func (s *Server) secretsView() map[string]any {
	sec := s.store.Secrets()
	notifyHost := ""
	if u, err := url.Parse(sec.NotifyURL); err == nil {
		notifyHost = u.Host
	}
	return map[string]any{
		"qweatherKeySet": sec.QWeatherKey != "", "qweatherHost": sec.QWeatherHost,
		"notifySet": sec.NotifyURL != "", "notifyHost": notifyHost,
	}
}

// handleNotifyTest 发送一条测试通知，结果直接返回给前端。
func (s *Server) handleNotifyTest(w http.ResponseWriter, r *http.Request) {
	hook := s.store.Secrets().NotifyURL
	if hook == "" {
		writeError(w, http.StatusBadRequest, "还没有设置通知地址")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	msg := notify.Message{Title: "NavPage 测试通知", Text: "收到这条消息说明离线通知配置正确。"}
	if err := notify.Send(ctx, hook, msg); err != nil {
		writeError(w, http.StatusBadGateway, "发送失败："+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleGetSecrets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.secretsView())
}

func (s *Server) handlePutSecrets(w http.ResponseWriter, r *http.Request) {
	var in struct {
		QWeatherKey  *string `json:"qweatherKey"`
		QWeatherHost *string `json:"qweatherHost"`
		NotifyURL    *string `json:"notifyUrl"`
	}
	if err := decodeJSON(w, r, &in, 4<<10); err != nil {
		fail(w, err)
		return
	}
	var hook string
	if in.NotifyURL != nil {
		var err error
		if hook, err = notify.Validate(*in.NotifyURL); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	var host string
	if in.QWeatherHost != nil {
		host = strings.TrimSpace(*in.QWeatherHost)
		host = strings.TrimPrefix(strings.TrimPrefix(host, "https://"), "http://")
		host = strings.TrimRight(host, "/")
		if host != "" && !hostRe.MatchString(host) {
			writeError(w, http.StatusBadRequest, "API Host 格式错误，例如 abc123.re.qweatherapi.com")
			return
		}
	}
	if in.QWeatherKey != nil && len(*in.QWeatherKey) > 256 {
		writeError(w, http.StatusBadRequest, "API Key 过长")
		return
	}
	err := s.store.UpdateSecrets(func(sec *store.Secrets) {
		if in.QWeatherKey != nil {
			sec.QWeatherKey = strings.TrimSpace(*in.QWeatherKey)
		}
		if in.QWeatherHost != nil {
			sec.QWeatherHost = host
		}
		if in.NotifyURL != nil {
			sec.NotifyURL = hook
		}
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.weather.ClearCache()
	writeJSON(w, http.StatusOK, s.secretsView())
}

// ---- 分组 ----

type groupInput struct {
	Name    string `json:"name"`
	Icon    string `json:"icon"`
	Private bool   `json:"private"`
}

func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	var in groupInput
	if err := decodeJSON(w, r, &in, 8<<10); err != nil {
		fail(w, err)
		return
	}
	var out store.Group
	_, err := s.store.Update(func(d *store.Data) (err error) {
		out, err = d.AddGroup(store.Group{Name: in.Name, Icon: in.Icon, Private: in.Private})
		return
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) handleUpdateGroup(w http.ResponseWriter, r *http.Request) {
	var in groupInput
	if err := decodeJSON(w, r, &in, 8<<10); err != nil {
		fail(w, err)
		return
	}
	var out store.Group
	_, err := s.store.Update(func(d *store.Data) (err error) {
		out, err = d.UpdateGroup(r.PathValue("id"), store.Group{Name: in.Name, Icon: in.Icon, Private: in.Private})
		return
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDeleteGroup(w http.ResponseWriter, r *http.Request) {
	_, err := s.store.Update(func(d *store.Data) error { return d.DeleteGroup(r.PathValue("id")) })
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type orderInput struct {
	IDs []string `json:"ids"`
}

func (s *Server) handleReorderGroups(w http.ResponseWriter, r *http.Request) {
	var in orderInput
	if err := decodeJSON(w, r, &in, 64<<10); err != nil {
		fail(w, err)
		return
	}
	d, err := s.store.Update(func(d *store.Data) error { d.ReorderGroups(in.IDs); return nil })
	if err != nil {
		fail(w, err)
		return
	}
	ids := make([]string, 0, len(d.Groups))
	for _, g := range d.Groups {
		ids = append(ids, g.ID)
	}
	writeJSON(w, http.StatusOK, map[string][]string{"ids": ids})
}

// ---- 书签 ----

type bookmarkInput struct {
	Title       string     `json:"title"`
	URL         string     `json:"url"`
	InternalURL string     `json:"internalUrl"`
	Description string     `json:"description"`
	Icon        store.Icon `json:"icon"`
	NewTab      *bool      `json:"newTab"`
	StatusCheck *bool      `json:"statusCheck"`
	Private     bool       `json:"private"`
	Tags        []string   `json:"tags"`
}

func (in bookmarkInput) toBookmark() store.Bookmark {
	b := store.Bookmark{Title: in.Title, URL: in.URL, InternalURL: in.InternalURL, Description: in.Description,
		Icon: in.Icon, NewTab: true, StatusCheck: true, Private: in.Private, Tags: in.Tags}
	if in.NewTab != nil {
		b.NewTab = *in.NewTab
	}
	if in.StatusCheck != nil {
		b.StatusCheck = *in.StatusCheck
	}
	return b
}

func (s *Server) handleCreateBookmark(w http.ResponseWriter, r *http.Request) {
	var in bookmarkInput
	if err := decodeJSON(w, r, &in, 16<<10); err != nil {
		fail(w, err)
		return
	}
	var out store.Bookmark
	_, err := s.store.Update(func(d *store.Data) (err error) {
		out, err = d.AddBookmark(r.PathValue("id"), in.toBookmark())
		return
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.maybeEnqueue(out)
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) handleBatchBookmarks(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Bookmarks []bookmarkInput `json:"bookmarks"`
	}
	if err := decodeJSON(w, r, &in, 1<<20); err != nil {
		fail(w, err)
		return
	}
	if len(in.Bookmarks) == 0 || len(in.Bookmarks) > 200 {
		writeError(w, http.StatusBadRequest, "一次可添加 1~200 个书签")
		return
	}
	var out []store.Bookmark
	_, err := s.store.Update(func(d *store.Data) error {
		for i, bi := range in.Bookmarks {
			b, err := d.AddBookmark(r.PathValue("id"), bi.toBookmark())
			if err != nil {
				if ve, ok := err.(*store.ValidationError); ok {
					return &store.ValidationError{Msg: fmt.Sprintf("第 %d 个书签：%s", i+1, ve.Msg)}
				}
				return err
			}
			out = append(out, b)
		}
		return nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	for _, b := range out {
		s.maybeEnqueue(b)
	}
	writeJSON(w, http.StatusCreated, map[string]any{"bookmarks": out})
}

func (s *Server) handleUpdateBookmark(w http.ResponseWriter, r *http.Request) {
	var in bookmarkInput
	if err := decodeJSON(w, r, &in, 16<<10); err != nil {
		fail(w, err)
		return
	}
	var out store.Bookmark
	_, err := s.store.Update(func(d *store.Data) (err error) {
		out, err = d.UpdateBookmark(r.PathValue("id"), in.toBookmark())
		return
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.maybeEnqueue(out)
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDeleteBookmark(w http.ResponseWriter, r *http.Request) {
	_, err := s.store.Update(func(d *store.Data) error { return d.DeleteBookmark(r.PathValue("id")) })
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleDeleteBookmarks 批量删除书签（一次写入），不存在的 id 忽略。
func (s *Server) handleDeleteBookmarks(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []string `json:"ids"`
	}
	if err := decodeJSON(w, r, &in, 512<<10); err != nil {
		fail(w, err)
		return
	}
	if len(in.IDs) == 0 || len(in.IDs) > 5000 {
		writeError(w, http.StatusBadRequest, "一次可删除 1~5000 个书签")
		return
	}
	var n int
	_, err := s.store.Update(func(d *store.Data) error {
		n = d.DeleteBookmarks(in.IDs)
		return nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"deleted": n})
}

// handlePatchBookmarks 批量设置私密、在线检测、新标签页。
func (s *Server) handlePatchBookmarks(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []string `json:"ids"`
		store.BookmarkPatch
	}
	if err := decodeJSON(w, r, &in, 512<<10); err != nil {
		fail(w, err)
		return
	}
	if len(in.IDs) == 0 || len(in.IDs) > 5000 {
		writeError(w, http.StatusBadRequest, "一次可修改 1~5000 个书签")
		return
	}
	if in.Private == nil && in.StatusCheck == nil && in.NewTab == nil {
		writeError(w, http.StatusBadRequest, "没有要修改的字段")
		return
	}
	var n int
	_, err := s.store.Update(func(d *store.Data) error {
		n = d.PatchBookmarks(in.IDs, in.BookmarkPatch)
		return nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	if in.StatusCheck != nil && *in.StatusCheck {
		s.status.Trigger()
	}
	writeJSON(w, http.StatusOK, map[string]int{"updated": n})
}

// handleMoveBookmarks 批量移动书签到某个分组末尾。
func (s *Server) handleMoveBookmarks(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs     []string `json:"ids"`
		GroupID string   `json:"groupId"`
	}
	if err := decodeJSON(w, r, &in, 512<<10); err != nil {
		fail(w, err)
		return
	}
	if len(in.IDs) == 0 || len(in.IDs) > 5000 {
		writeError(w, http.StatusBadRequest, "一次可移动 1~5000 个书签")
		return
	}
	var n int
	_, err := s.store.Update(func(d *store.Data) (err error) {
		n, err = d.MoveBookmarks(in.IDs, in.GroupID)
		return
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"moved": n})
}

func (s *Server) handleReorderBookmarks(w http.ResponseWriter, r *http.Request) {
	var in orderInput
	if err := decodeJSON(w, r, &in, 64<<10); err != nil {
		fail(w, err)
		return
	}
	_, err := s.store.Update(func(d *store.Data) error { return d.ReorderBookmarks(r.PathValue("id"), in.IDs) })
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMoveBookmark(w http.ResponseWriter, r *http.Request) {
	var in struct {
		GroupID string `json:"groupId"`
		Index   *int   `json:"index"`
	}
	if err := decodeJSON(w, r, &in, 4<<10); err != nil {
		fail(w, err)
		return
	}
	idx := -1
	if in.Index != nil {
		idx = *in.Index
	}
	_, err := s.store.Update(func(d *store.Data) error { return d.MoveBookmark(r.PathValue("id"), in.GroupID, idx) })
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
