package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"navpage/internal/importer"
	"navpage/internal/scan"
	"navpage/internal/store"
)

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	b, err := json.MarshalIndent(s.store.Get(), "", "  ")
	if err != nil {
		fail(w, err)
		return
	}
	name := "navpage-backup-" + time.Now().Format("20060102-150405") + ".json"
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	writeBody(w, r, http.StatusOK, "application/json; charset=utf-8", b)
}

func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Format  string `json:"format"` // json | html
		Mode    string `json:"mode"`   // replace | merge
		Content string `json:"content"`
	}
	if err := decodeJSON(w, r, &in, 20<<20); err != nil {
		fail(w, err)
		return
	}
	if in.Mode != "replace" && in.Mode != "merge" {
		writeError(w, http.StatusBadRequest, "mode 必须为 replace 或 merge")
		return
	}
	var groups []store.Group
	var full *store.Data
	switch in.Format {
	case "json":
		d, err := store.ParseData([]byte(in.Content))
		if err != nil {
			writeError(w, http.StatusBadRequest, "备份文件无效："+err.Error())
			return
		}
		full, groups = &d, d.Groups
	case "html":
		folders, err := importer.ParseNetscape(strings.NewReader(in.Content))
		if err != nil {
			writeError(w, http.StatusBadRequest, "书签文件无效："+err.Error())
			return
		}
		groups = foldersToGroups(folders)
	default:
		writeError(w, http.StatusBadRequest, "format 必须为 json 或 html")
		return
	}

	s.snapshotBeforeImport()
	var ng, nb int
	_, err := s.store.Update(func(d *store.Data) error {
		if in.Mode == "replace" {
			if full != nil {
				*d = *full
			} else {
				d.Groups = groups
			}
			ng = len(d.Groups)
			for _, g := range d.Groups {
				nb += len(g.Bookmarks)
			}
			return nil
		}
		ng, nb = d.MergeGroups(groups)
		return nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.enqueueMissingIcons()
	writeJSON(w, http.StatusOK, map[string]int{"groups": ng, "bookmarks": nb})
}

// ---- 浏览器书签：预览后选择性导入 ----

type importBookmark struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type importFolder struct {
	Name      string           `json:"name"`
	Bookmarks []importBookmark `json:"bookmarks"`
}

// maxImportBookmarks 单次选择性导入的书签上限。
const maxImportBookmarks = 5000

// handleImportPreview 解析浏览器导出的书签 HTML，只返回文件夹和书签列表，不写入数据。
func (s *Server) handleImportPreview(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(w, r, &in, 20<<20); err != nil {
		fail(w, err)
		return
	}
	folders, err := importer.ParseNetscape(strings.NewReader(in.Content))
	if err != nil {
		writeError(w, http.StatusBadRequest, "书签文件无效："+err.Error())
		return
	}
	out := make([]importFolder, 0, len(folders))
	for _, f := range folders {
		bs := make([]importBookmark, 0, len(f.Bookmarks))
		for _, b := range f.Bookmarks {
			bs = append(bs, importBookmark{Title: b.Title, URL: b.URL})
		}
		out = append(out, importFolder{Name: f.Name, Bookmarks: bs})
	}
	writeJSON(w, http.StatusOK, map[string]any{"folders": out})
}

// handleImportBookmarks 导入用户在预览中勾选的书签：
// groupId 为空时每个文件夹对应一个分组（同名分组追加），否则全部追加到指定分组。地址重复的书签会跳过。
func (s *Server) handleImportBookmarks(w http.ResponseWriter, r *http.Request) {
	var in struct {
		GroupID string         `json:"groupId"`
		Folders []importFolder `json:"folders"`
	}
	if err := decodeJSON(w, r, &in, 8<<20); err != nil {
		fail(w, err)
		return
	}
	var groups []store.Group
	total, invalid := 0, 0
	for _, f := range in.Folders {
		g := store.Group{Name: f.Name, Icon: "lucide:folder"}
		for _, ib := range f.Bookmarks {
			total++
			b := store.Bookmark{Title: ib.Title, URL: ib.URL, Icon: store.Icon{Type: "auto"}, NewTab: true}
			if store.ValidateBookmark(&b) != nil {
				invalid++
				continue
			}
			g.Bookmarks = append(g.Bookmarks, b)
		}
		if len(g.Bookmarks) == 0 {
			continue
		}
		if in.GroupID == "" && store.ValidateGroup(&g) != nil {
			invalid += len(g.Bookmarks)
			continue
		}
		groups = append(groups, g)
	}
	if total == 0 {
		writeError(w, http.StatusBadRequest, "请至少选择一个书签")
		return
	}
	if total > maxImportBookmarks {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("单次最多导入 %d 个书签", maxImportBookmarks))
		return
	}

	s.snapshotBeforeImport()
	var ng, nb int
	_, err := s.store.Update(func(d *store.Data) error {
		if in.GroupID == "" {
			ng, nb = d.MergeGroups(groups)
			return nil
		}
		gi := d.GroupIndex(in.GroupID)
		if gi < 0 {
			return store.ErrNotFound
		}
		for _, g := range groups {
			nb += d.AppendUnique(gi, g.Bookmarks)
		}
		return nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.enqueueMissingIcons()
	writeJSON(w, http.StatusOK, map[string]int{
		"groups": ng, "bookmarks": nb, "duplicates": total - invalid - nb, "invalid": invalid,
	})
}

func foldersToGroups(folders []importer.Folder) []store.Group {
	var out []store.Group
	for _, f := range folders {
		g := store.Group{Name: f.Name, Icon: "lucide:folder"}
		if store.ValidateGroup(&g) != nil {
			continue
		}
		for _, ib := range f.Bookmarks {
			b := store.Bookmark{Title: ib.Title, URL: ib.URL, Icon: store.Icon{Type: "auto"}, NewTab: true}
			if store.ValidateBookmark(&b) == nil {
				g.Bookmarks = append(g.Bookmarks, b)
			}
		}
		if len(g.Bookmarks) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// ---- 局域网扫描 ----

func (s *Server) handleScanInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"suggestions": scan.SuggestCIDRs(),
		"ports":       scan.DefaultPorts,
		"maxHosts":    scan.MaxHosts,
		"maxProbes":   scan.MaxProbes,
		"docker":      s.docker != nil,
	})
}

func (s *Server) handleScanStart(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Targets  string `json:"targets"`
		Ports    []int  `json:"ports"`
		PortSpec string `json:"portSpec"` // 支持范围，如 "80,443,8000-8100"；优先于 ports
	}
	if err := decodeJSON(w, r, &in, 16<<10); err != nil {
		fail(w, err)
		return
	}
	ports := in.Ports
	if strings.TrimSpace(in.PortSpec) != "" {
		var err error
		if ports, err = scan.ParsePorts(in.PortSpec); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	snap, err := s.scanner.Start(in.Targets, ports)
	if errors.Is(err, scan.ErrBusy) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, snap)
}

func (s *Server) handleScanGet(w http.ResponseWriter, r *http.Request) {
	snap, ok := s.scanner.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "扫描任务不存在")
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) handleScanCancel(w http.ResponseWriter, r *http.Request) {
	if !s.scanner.Cancel(r.PathValue("id")) {
		writeError(w, http.StatusNotFound, "扫描任务不存在")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDockerContainers(w http.ResponseWriter, r *http.Request) {
	if s.docker == nil {
		writeError(w, http.StatusNotFound, "未启用 Docker 容器发现（ENABLE_DOCKER_DISCOVERY）")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	list, err := s.docker.List(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("读取容器列表失败：%v", shortErr(err)))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"containers": list})
}
