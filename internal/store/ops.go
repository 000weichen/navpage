package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// ErrNotFound 表示分组或书签不存在。
var ErrNotFound = errors.New("资源不存在")

// ValidationError 表示输入不合法，API 层会映射为 400。
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func invalid(format string, a ...any) error {
	return &ValidationError{Msg: fmt.Sprintf(format, a...)}
}

// NewID 生成 12 位随机十六进制 ID。
func NewID() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

var safeFileRe = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[a-z0-9]{2,5}$`)

func isLocalPath(v, prefix string) bool {
	return strings.HasPrefix(v, prefix) && safeFileRe.MatchString(strings.TrimPrefix(v, prefix))
}

// NormalizeURL 补全协议并校验地址，仅允许 http/https。空字符串原样返回。
func NormalizeURL(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	if len(s) > 2048 {
		return "", errors.New("地址过长")
	}
	if !strings.Contains(s, "://") {
		host := s
		if i := strings.IndexAny(host, "/?#"); i >= 0 {
			host = host[:i]
		}
		h := host
		if hh, _, err := net.SplitHostPort(host); err == nil {
			h = hh
		}
		h = strings.Trim(h, "[]")
		if net.ParseIP(h) != nil || h == "localhost" || !strings.Contains(h, ".") {
			s = "http://" + s
		} else {
			s = "https://" + s
		}
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", errors.New("格式不正确")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", errors.New("仅支持 http/https 协议")
	}
	if u.Hostname() == "" {
		return "", errors.New("缺少主机名")
	}
	u.Scheme = scheme
	return u.String(), nil
}

func hostOf(raw string) string {
	if u, err := url.Parse(raw); err == nil {
		return u.Hostname()
	}
	return raw
}

func collapseSpace(s string) string { return strings.Join(strings.Fields(s), " ") }

// ValidateGroup 校验并规整分组字段。
func ValidateGroup(g *Group) error {
	g.Name = collapseSpace(g.Name)
	if g.Name == "" {
		return invalid("分组名称不能为空")
	}
	if utf8.RuneCountInString(g.Name) > 40 {
		return invalid("分组名称不能超过 40 个字符")
	}
	g.Icon = strings.TrimSpace(g.Icon)
	if len(g.Icon) > 64 {
		return invalid("分组图标过长")
	}
	return nil
}

func validateIcon(ic *Icon) error {
	ic.Value = strings.TrimSpace(ic.Value)
	switch ic.Type {
	case "", "auto":
		ic.Type = "auto"
		if ic.Value != "" && !isLocalPath(ic.Value, "/icons/") {
			ic.Value = ""
		}
	case "upload":
		if !isLocalPath(ic.Value, "/uploads/") {
			return invalid("上传的图标路径无效")
		}
	case "url":
		u, err := NormalizeURL(ic.Value)
		if err != nil || u == "" {
			return invalid("图标地址无效")
		}
		ic.Value = u
	case "letter":
		if utf8.RuneCountInString(ic.Value) > 4 {
			return invalid("文字图标最多 4 个字符")
		}
	default:
		return invalid("未知的图标类型: %s", ic.Type)
	}
	return nil
}

const (
	maxBookmarkTags = 8
	maxTagRunes     = 16
)

// normalizeTagList 去掉空白和重复标签。strict 为 true 时超长或超过数量返回错误，否则截断。
// nil 与清理后为空都返回空切片，保证 JSON 写出 "tags": []。
func normalizeTagList(in []string, strict bool) ([]string, error) {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, raw := range in {
		tag := collapseSpace(raw)
		if tag == "" {
			continue
		}
		if utf8.RuneCountInString(tag) > maxTagRunes {
			if strict {
				return nil, invalid("单个标签不能超过 %d 个字符", maxTagRunes)
			}
			tag = strings.TrimSpace(string([]rune(tag)[:maxTagRunes]))
			if tag == "" {
				continue
			}
		}
		if seen[tag] {
			continue
		}
		if len(out) >= maxBookmarkTags {
			if strict {
				return nil, invalid("标签最多 %d 个", maxBookmarkTags)
			}
			break
		}
		seen[tag] = true
		out = append(out, tag)
	}
	return out, nil
}

// ValidateBookmark 校验并规整书签字段。
func ValidateBookmark(b *Bookmark) error {
	var err error
	if b.URL, err = NormalizeURL(b.URL); err != nil {
		return invalid("外网地址无效：%v", err)
	}
	if b.InternalURL, err = NormalizeURL(b.InternalURL); err != nil {
		return invalid("内网地址无效：%v", err)
	}
	if b.URL == "" && b.InternalURL == "" {
		return invalid("外网地址和内网地址至少填写一个")
	}
	b.Title = collapseSpace(b.Title)
	if b.Title == "" {
		if b.URL != "" {
			b.Title = hostOf(b.URL)
		} else {
			b.Title = hostOf(b.InternalURL)
		}
	}
	if utf8.RuneCountInString(b.Title) > 60 {
		return invalid("标题不能超过 60 个字符")
	}
	b.Description = strings.TrimSpace(b.Description)
	if utf8.RuneCountInString(b.Description) > 200 {
		return invalid("描述不能超过 200 个字符")
	}
	tags, err := normalizeTagList(b.Tags, true)
	if err != nil {
		return err
	}
	b.Tags = tags
	return validateIcon(&b.Icon)
}

// GroupIndex 返回分组下标，不存在返回 -1。
func (d *Data) GroupIndex(id string) int {
	for i := range d.Groups {
		if d.Groups[i].ID == id {
			return i
		}
	}
	return -1
}

// BookmarkIndex 返回书签所在的分组下标和书签下标。
func (d *Data) BookmarkIndex(id string) (int, int) {
	for gi := range d.Groups {
		for bi := range d.Groups[gi].Bookmarks {
			if d.Groups[gi].Bookmarks[bi].ID == id {
				return gi, bi
			}
		}
	}
	return -1, -1
}

// AddGroup 新建空分组。
func (d *Data) AddGroup(g Group) (Group, error) {
	if err := ValidateGroup(&g); err != nil {
		return Group{}, err
	}
	g.ID = NewID()
	g.Bookmarks = []Bookmark{}
	d.Groups = append(d.Groups, g)
	return g, nil
}

// UpdateGroup 更新分组名称、图标和私密属性。
func (d *Data) UpdateGroup(id string, in Group) (Group, error) {
	gi := d.GroupIndex(id)
	if gi < 0 {
		return Group{}, ErrNotFound
	}
	if err := ValidateGroup(&in); err != nil {
		return Group{}, err
	}
	g := &d.Groups[gi]
	g.Name, g.Icon, g.Private = in.Name, in.Icon, in.Private
	return *g, nil
}

// DeleteGroup 删除分组及其书签。
func (d *Data) DeleteGroup(id string) error {
	gi := d.GroupIndex(id)
	if gi < 0 {
		return ErrNotFound
	}
	d.Groups = append(d.Groups[:gi], d.Groups[gi+1:]...)
	return nil
}

// ReorderGroups 按给定 ID 顺序排列分组，未列出的分组保持原顺序排在后面。
func (d *Data) ReorderGroups(ids []string) {
	pos := map[string]int{}
	for i, id := range ids {
		if _, ok := pos[id]; !ok {
			pos[id] = i
		}
	}
	sort.SliceStable(d.Groups, func(a, b int) bool {
		pa, oka := pos[d.Groups[a].ID]
		pb, okb := pos[d.Groups[b].ID]
		if oka && okb {
			return pa < pb
		}
		return oka && !okb
	})
}

// AddBookmark 在分组末尾添加书签。
func (d *Data) AddBookmark(groupID string, b Bookmark) (Bookmark, error) {
	gi := d.GroupIndex(groupID)
	if gi < 0 {
		return Bookmark{}, ErrNotFound
	}
	if err := ValidateBookmark(&b); err != nil {
		return Bookmark{}, err
	}
	b.ID = NewID()
	d.Groups[gi].Bookmarks = append(d.Groups[gi].Bookmarks, b)
	return b, nil
}

// UpdateBookmark 整体替换书签字段（ID 不变）。
func (d *Data) UpdateBookmark(id string, b Bookmark) (Bookmark, error) {
	gi, bi := d.BookmarkIndex(id)
	if gi < 0 {
		return Bookmark{}, ErrNotFound
	}
	if err := ValidateBookmark(&b); err != nil {
		return Bookmark{}, err
	}
	b.ID = id
	d.Groups[gi].Bookmarks[bi] = b
	return b, nil
}

// DeleteBookmark 删除书签。
func (d *Data) DeleteBookmark(id string) error {
	gi, bi := d.BookmarkIndex(id)
	if gi < 0 {
		return ErrNotFound
	}
	bs := d.Groups[gi].Bookmarks
	d.Groups[gi].Bookmarks = append(bs[:bi], bs[bi+1:]...)
	return nil
}

// DeleteBookmarks 批量删除书签，不存在的 id 忽略，返回实际删除数量。
func (d *Data) DeleteBookmarks(ids []string) int {
	del := make(map[string]bool, len(ids))
	for _, id := range ids {
		del[id] = true
	}
	n := 0
	for gi := range d.Groups {
		kept := d.Groups[gi].Bookmarks[:0]
		for _, b := range d.Groups[gi].Bookmarks {
			if del[b.ID] {
				n++
				continue
			}
			kept = append(kept, b)
		}
		d.Groups[gi].Bookmarks = kept
	}
	return n
}

// BookmarkPatch 批量修改书签的开关字段，nil 表示不修改。
type BookmarkPatch struct {
	Private     *bool `json:"private"`
	StatusCheck *bool `json:"statusCheck"`
	NewTab      *bool `json:"newTab"`
}

// PatchBookmarks 批量修改书签，不存在的 id 忽略，返回实际修改数量。
func (d *Data) PatchBookmarks(ids []string, p BookmarkPatch) int {
	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	n := 0
	for gi := range d.Groups {
		for bi := range d.Groups[gi].Bookmarks {
			b := &d.Groups[gi].Bookmarks[bi]
			if !want[b.ID] {
				continue
			}
			if p.Private != nil {
				b.Private = *p.Private
			}
			if p.StatusCheck != nil {
				b.StatusCheck = *p.StatusCheck
			}
			if p.NewTab != nil {
				b.NewTab = *p.NewTab
			}
			n++
		}
	}
	return n
}

// MoveBookmarks 把多个书签按页面上的先后顺序追加到目标分组末尾，已在目标分组中的不动。返回移动数量。
func (d *Data) MoveBookmarks(ids []string, groupID string) (int, error) {
	ti := d.GroupIndex(groupID)
	if ti < 0 {
		return 0, ErrNotFound
	}
	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	var moved []Bookmark
	for gi := range d.Groups {
		if gi == ti {
			continue
		}
		kept := d.Groups[gi].Bookmarks[:0]
		for _, b := range d.Groups[gi].Bookmarks {
			if want[b.ID] {
				moved = append(moved, b)
				continue
			}
			kept = append(kept, b)
		}
		d.Groups[gi].Bookmarks = kept
	}
	d.Groups[ti].Bookmarks = append(d.Groups[ti].Bookmarks, moved...)
	return len(moved), nil
}

// ReorderBookmarks 将分组内书签按 ids 排序。ids 中属于其他分组的书签会被移动到该分组。
func (d *Data) ReorderBookmarks(groupID string, ids []string) error {
	gi := d.GroupIndex(groupID)
	if gi < 0 {
		return ErrNotFound
	}
	used := map[string]bool{}
	ordered := make([]Bookmark, 0, len(ids))
	for _, id := range ids {
		if used[id] {
			continue
		}
		g2, b2 := d.BookmarkIndex(id)
		if g2 < 0 {
			continue
		}
		ordered = append(ordered, d.Groups[g2].Bookmarks[b2])
		used[id] = true
	}
	for i := range d.Groups {
		kept := make([]Bookmark, 0, len(d.Groups[i].Bookmarks))
		for _, b := range d.Groups[i].Bookmarks {
			if !used[b.ID] {
				kept = append(kept, b)
			}
		}
		if i == gi {
			ordered = append(ordered, kept...)
		} else {
			d.Groups[i].Bookmarks = kept
		}
	}
	d.Groups[gi].Bookmarks = ordered
	return nil
}

// MoveBookmark 把书签移动到目标分组的 index 位置（index < 0 表示末尾）。
func (d *Data) MoveBookmark(id, groupID string, index int) error {
	gi, bi := d.BookmarkIndex(id)
	if gi < 0 {
		return ErrNotFound
	}
	ti := d.GroupIndex(groupID)
	if ti < 0 {
		return ErrNotFound
	}
	b := d.Groups[gi].Bookmarks[bi]
	src := d.Groups[gi].Bookmarks
	d.Groups[gi].Bookmarks = append(src[:bi], src[bi+1:]...)
	dst := d.Groups[ti].Bookmarks
	if index < 0 || index > len(dst) {
		index = len(dst)
	}
	dst = append(dst, Bookmark{})
	copy(dst[index+1:], dst[index:])
	dst[index] = b
	d.Groups[ti].Bookmarks = dst
	return nil
}

// SetAutoIcon 为仍处于“自动且未获取”状态的书签写入图标路径。
func (d *Data) SetAutoIcon(id, path string) bool {
	gi, bi := d.BookmarkIndex(id)
	if gi < 0 {
		return false
	}
	b := &d.Groups[gi].Bookmarks[bi]
	if b.Icon.Type != "auto" || b.Icon.Value != "" {
		return false
	}
	b.Icon.Value = path
	return true
}

// MergeGroups 合并分组：同名分组追加不重复的书签，否则新建分组。返回新增分组数和书签数。
func (d *Data) MergeGroups(groups []Group) (int, int) {
	ng, nb := 0, 0
	for _, g := range groups {
		gi := -1
		for i := range d.Groups {
			if d.Groups[i].Name == g.Name {
				gi = i
				break
			}
		}
		if gi < 0 {
			g.ID = NewID()
			for i := range g.Bookmarks {
				g.Bookmarks[i].ID = NewID()
			}
			if g.Bookmarks == nil {
				g.Bookmarks = []Bookmark{}
			}
			d.Groups = append(d.Groups, g)
			ng++
			nb += len(g.Bookmarks)
			continue
		}
		nb += d.AppendUnique(gi, g.Bookmarks)
	}
	return ng, nb
}

// AppendUnique 把书签追加到第 gi 个分组，跳过地址（外网 + 内网）已存在的，返回实际添加数量。
func (d *Data) AppendUnique(gi int, list []Bookmark) int {
	exists := map[string]bool{}
	for _, b := range d.Groups[gi].Bookmarks {
		exists[b.URL+"|"+b.InternalURL] = true
	}
	n := 0
	for _, b := range list {
		key := b.URL + "|" + b.InternalURL
		if exists[key] {
			continue
		}
		exists[key] = true
		b.ID = NewID()
		d.Groups[gi].Bookmarks = append(d.Groups[gi].Bookmarks, b)
		n++
	}
	return n
}

// Normalize 规整整份数据：补全 ID、修正非法字段。
func Normalize(d *Data) {
	d.Version = CurrentVersion
	normalizeSettings(&d.Settings)
	if d.Groups == nil {
		d.Groups = []Group{}
	}
	seen := map[string]bool{}
	for gi := range d.Groups {
		g := &d.Groups[gi]
		if g.ID == "" || seen[g.ID] {
			g.ID = NewID()
		}
		seen[g.ID] = true
		if strings.TrimSpace(g.Name) == "" {
			g.Name = "未命名分组"
		}
		if g.Bookmarks == nil {
			g.Bookmarks = []Bookmark{}
		}
		for bi := range g.Bookmarks {
			b := &g.Bookmarks[bi]
			if b.ID == "" || seen[b.ID] {
				b.ID = NewID()
			}
			seen[b.ID] = true
			if u, err := NormalizeURL(b.URL); err == nil {
				b.URL = u
			} else {
				b.URL = ""
			}
			if u, err := NormalizeURL(b.InternalURL); err == nil {
				b.InternalURL = u
			} else {
				b.InternalURL = ""
			}
			if validateIcon(&b.Icon) != nil {
				b.Icon = Icon{Type: "auto"}
			}
			b.Tags, _ = normalizeTagList(b.Tags, false)
		}
	}
}
