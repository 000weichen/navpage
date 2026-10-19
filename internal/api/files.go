package api

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"navpage/internal/icon"
	"navpage/internal/store"
)

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	u, err := store.NormalizeURL(r.URL.Query().Get("url"))
	if err != nil || u == "" {
		writeError(w, http.StatusBadRequest, "地址无效")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	m, err := s.icons.FetchMeta(ctx, u)
	if err != nil {
		writeError(w, http.StatusBadGateway, "无法访问该网站："+shortErr(err))
		return
	}
	writeJSON(w, http.StatusOK, m)
}

// handleIcon 依次尝试 internal、url 两个地址获取图标。
func (s *Server) handleIcon(w http.ResponseWriter, r *http.Request) {
	var urls []string
	for _, k := range []string{"internal", "url"} {
		if u, err := store.NormalizeURL(r.URL.Query().Get(k)); err == nil && u != "" {
			urls = append(urls, u)
		}
	}
	if len(urls) == 0 {
		writeError(w, http.StatusBadRequest, "地址无效")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	p, err := s.icons.FetchIcon(ctx, urls...)
	if err != nil {
		writeError(w, http.StatusBadGateway, "未能获取图标："+shortErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"icon": p})
}

func shortErr(err error) string {
	msg := err.Error()
	if errors.Is(err, context.DeadlineExceeded) {
		return "请求超时"
	}
	if i := strings.LastIndex(msg, ": "); i >= 0 && len(msg) > 80 {
		msg = msg[i+2:]
	}
	if len(msg) > 120 {
		msg = msg[:120]
	}
	return msg
}

func randomName() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// handleUpload 流式接收上传文件，按内容嗅探类型，不依赖系统临时目录。
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	var limit int64
	switch r.URL.Query().Get("kind") {
	case "icon":
		limit = 5 << 20
	case "background":
		limit = 10 << 20
	default:
		writeError(w, http.StatusBadRequest, "kind 必须为 icon 或 background")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit+(1<<20))
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "请使用 multipart/form-data 上传")
		return
	}
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			writeError(w, http.StatusBadRequest, "缺少 file 字段")
			return
		}
		if err != nil {
			fail(w, err)
			return
		}
		if part.FormName() != "file" {
			part.Close()
			continue
		}
		p, err := s.saveUpload(part, limit)
		part.Close()
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"path": p})
		return
	}
}

func (s *Server) saveUpload(src io.Reader, limit int64) (string, error) {
	head := make([]byte, 4096)
	n, err := io.ReadFull(src, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	head = head[:n]
	ext, ok := icon.DetectImage(head)
	if !ok {
		return "", &httpError{http.StatusUnsupportedMediaType, "只支持 PNG、JPG、GIF、WebP、ICO、SVG、AVIF、BMP 图片"}
	}
	dir := s.store.UploadsDir()
	tmp, err := os.CreateTemp(dir, ".tmp-upload-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) // rename 成功后删除会失败，忽略
	if _, err := tmp.Write(head); err != nil {
		tmp.Close()
		return "", err
	}
	written, err := io.Copy(tmp, io.LimitReader(src, limit-int64(n)+1))
	tmp.Close()
	if err != nil {
		return "", err
	}
	if int64(n)+written > limit {
		return "", &httpError{http.StatusRequestEntityTooLarge, "文件过大"}
	}
	name := randomName() + ext
	if err := os.Rename(tmp.Name(), filepath.Join(dir, name)); err != nil {
		return "", err
	}
	return "/uploads/" + name, nil
}

var dataFileRe = regexp.MustCompile(`^[A-Za-z0-9_-]+\.(png|jpg|gif|webp|ico|svg|avif|bmp)$`)

// serveDataFile 提供上传文件与图标缓存。SVG 加沙箱 CSP，防止其中的脚本执行。
func (s *Server) serveDataFile(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if !dataFileRe.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil || st.IsDir() {
			http.NotFound(w, r)
			return
		}
		ext := filepath.Ext(name)
		h := w.Header()
		h.Set("Content-Type", icon.ContentTypes[ext])
		h.Set("X-Content-Type-Options", "nosniff")
		if ext == ".svg" {
			h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
		}
		// 文件名为内容哈希或随机值，可长期缓存
		h.Set("Cache-Control", "public, max-age=2592000, immutable")
		http.ServeContent(w, r, name, st.ModTime(), f)
	}
}

const indexCSP = "default-src 'self'; img-src * data: blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; " +
	"connect-src 'self'; font-src 'self' data:; object-src 'none'; base-uri 'self'; frame-ancestors 'self'"

// staticAsset 是启动时载入内存的前端文件（含预压缩版本）。
type staticAsset struct {
	body  []byte
	gz    []byte // 压缩后更小时才有
	ctype string
	etag  string
}

var compressible = map[string]bool{".js": true, ".css": true, ".html": true, ".svg": true, ".json": true, ".txt": true}

// assetTypes 固定前端产物的 MIME 类型。mime.TypeByExtension 在 Windows 上读注册表，
// 可能得到错误的值（例如 .svg → image/svg，浏览器会拒绝渲染）。
var assetTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".svg":   "image/svg+xml",
	".json":  "application/json",
	".png":   "image/png",
	".ico":   "image/x-icon",
	".webp":  "image/webp",
	".woff2": "font/woff2",
}

// loadAssets 把嵌入的前端文件读入内存并预先 gzip，之后每次请求不再压缩。
func loadAssets(web fs.FS) map[string]*staticAsset {
	out := map[string]*staticAsset{}
	_ = fs.WalkDir(web, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		b, err := fs.ReadFile(web, p)
		if err != nil {
			return nil
		}
		ext := path.Ext(p)
		ct := assetTypes[ext]
		if ct == "" {
			ct = mime.TypeByExtension(ext)
		}
		if ct == "" {
			ct = http.DetectContentType(b)
		}
		sum := sha256.Sum256(b)
		a := &staticAsset{body: b, ctype: ct, etag: `"` + hex.EncodeToString(sum[:8]) + `"`}
		if compressible[ext] && len(b) > 1024 {
			if gz := gzipBytes(b); len(gz) < len(b) {
				a.gz = gz
			}
		}
		out[p] = a
		return nil
	})
	return out
}

func gzipBytes(b []byte) []byte {
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	_, _ = zw.Write(b)
	_ = zw.Close()
	return buf.Bytes()
}

func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		enc, q, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(enc), "gzip") && strings.TrimSpace(q) != "q=0" {
			return true
		}
	}
	return false
}

// writeBody 写出响应体，客户端支持时用 gzip 压缩（小于 1KB 的内容不压缩）。
func writeBody(w http.ResponseWriter, r *http.Request, status int, ctype string, b []byte) {
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Add("Vary", "Accept-Encoding")
	if len(b) > 1024 && acceptsGzip(r) {
		b = gzipBytes(b)
		h.Set("Content-Encoding", "gzip")
	}
	h.Set("Content-Length", strconv.Itoa(len(b)))
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_, _ = w.Write(b)
	}
}

func (s *Server) serveAsset(w http.ResponseWriter, r *http.Request, a *staticAsset, cache string) {
	h := w.Header()
	h.Set("Cache-Control", cache)
	h.Set("ETag", a.etag)
	h.Set("Vary", "Accept-Encoding")
	h.Set("Content-Type", a.ctype)
	if match := r.Header.Get("If-None-Match"); match != "" && strings.Contains(match, a.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	body := a.body
	if a.gz != nil && acceptsGzip(r) {
		body = a.gz
		h.Set("Content-Encoding", "gzip")
	}
	h.Set("Content-Length", strconv.Itoa(len(body)))
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

// spaHandler 提供前端静态资源，未知路径回退到 index.html。
func (s *Server) spaHandler() http.Handler {
	assets := loadAssets(s.web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		p := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if p != "" && p != "index.html" {
			if a, ok := assets[p]; ok {
				cache := "no-cache"
				if strings.HasPrefix(p, "assets/") {
					cache = "public, max-age=31536000, immutable"
				}
				s.serveAsset(w, r, a, cache)
				return
			}
			// 带扩展名的资源不存在时返回 404，避免把 HTML 当作 JS/CSS
			if path.Ext(p) != "" {
				http.NotFound(w, r)
				return
			}
		}
		s.serveIndex(w, r, assets["index.html"])
	})
}

// bootMarker 是 index.html 中注入首屏数据的位置。
const bootMarker = "</head>"

// serveIndex 返回 index.html，并把首屏数据（与 /api/data 相同）直接嵌进页面：
// 前端无需等待额外请求即可按用户的主题、背景和书签渲染，避免刷新时闪烁。
func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request, a *staticAsset) {
	if a == nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, "前端尚未构建：请在 web 目录执行 npm run build 后重新编译")
		return
	}
	page := a.body
	// json.Marshal 默认转义 < > &，内容不可能提前闭合 script 标签
	if boot, err := json.Marshal(s.bootstrapFor(r)); err == nil {
		if i := bytes.Index(page, []byte(bootMarker)); i >= 0 {
			var buf bytes.Buffer
			buf.Grow(len(page) + len(boot) + 64)
			buf.Write(page[:i])
			buf.WriteString(`<script id="np-boot" type="application/json">`)
			buf.Write(boot)
			buf.WriteString("</script>")
			buf.Write(page[i:])
			page = buf.Bytes()
		}
	}
	h := w.Header()
	// 内容随登录状态变化，不允许任何缓存
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", indexCSP)
	writeBody(w, r, http.StatusOK, "text/html; charset=utf-8", page)
}
