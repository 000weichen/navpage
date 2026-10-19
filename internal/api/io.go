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
