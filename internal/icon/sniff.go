package icon

import (
	"bytes"
	"net/http"
)

// ContentTypes 是允许保存的图片扩展名及其 MIME 类型。
var ContentTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".ico":  "image/x-icon",
	".svg":  "image/svg+xml",
	".avif": "image/avif",
	".bmp":  "image/bmp",
}

// DetectImage 根据文件内容（而非扩展名或响应头）识别图片类型，返回扩展名。
func DetectImage(b []byte) (string, bool) {
	if len(b) >= 12 && string(b[4:8]) == "ftyp" && (string(b[8:12]) == "avif" || string(b[8:12]) == "avis") {
		return ".avif", true
	}
	switch http.DetectContentType(b) {
	case "image/png":
		return ".png", true
	case "image/jpeg":
		return ".jpg", true
	case "image/gif":
		return ".gif", true
	case "image/webp":
		return ".webp", true
	case "image/x-icon", "image/vnd.microsoft.icon":
		return ".ico", true
	case "image/bmp":
		return ".bmp", true
	case "image/avif":
		return ".avif", true
	}
	if isSVG(b) {
		return ".svg", true
	}
	return "", false
}

func isSVG(b []byte) bool {
	if len(b) > 4096 {
		b = b[:4096]
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	t := bytes.ToLower(bytes.TrimSpace(b))
	if bytes.Contains(t, []byte("<html")) {
		return false
	}
	if bytes.HasPrefix(t, []byte("<svg")) {
		return true
	}
	if bytes.HasPrefix(t, []byte("<?xml")) || bytes.HasPrefix(t, []byte("<!--")) || bytes.HasPrefix(t, []byte("<!doctype svg")) {
		return bytes.Contains(t, []byte("<svg"))
	}
	return false
}
