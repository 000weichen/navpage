package icon

import (
	"encoding/json"
	"io"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

type candidate struct {
	url   string
	score int
}

type pageInfo struct {
	Title       string
	Description string
	Icons       []candidate
	Manifest    string
}

func cleanText(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

// parseSizes 解析 sizes 属性（如 "32x32 64x64" 或 "any"），返回最大边长。
func parseSizes(s string) int {
	best := 0
	for _, f := range strings.Fields(strings.ToLower(s)) {
		if f == "any" {
			return 256
		}
		if i := strings.IndexByte(f, 'x'); i > 0 {
			if n, err := strconv.Atoi(f[:i]); err == nil && n > best {
				best = n
			}
		}
	}
	return best
}

// scoreFor 越大越优先：理想尺寸 64~256，过大的图标轻微降权。
func scoreFor(size int) int {
	if size <= 256 {
		return size
	}
	return 256 - (size-256)/8
}

func guessSize(href, typ string) int {
	ext := strings.ToLower(path.Ext(strings.SplitN(href, "?", 2)[0]))
	switch {
	case ext == ".svg" || strings.Contains(typ, "svg"):
		return 256
	case ext == ".ico":
		return 32
	default:
		return 48
	}
}

// parseHTML 从页面中提取标题、描述、图标候选和 manifest 地址。
func parseHTML(r io.Reader, base *url.URL) pageInfo {
	var p pageInfo
	z := html.NewTokenizer(r)
	var inTitle bool
	var title strings.Builder
	var siteName, appName, ogDesc string

	resolve := func(href string) string {
		href = strings.TrimSpace(href)
		if href == "" {
			return ""
		}
		if strings.HasPrefix(href, "data:image/") {
			return href
		}
		u, err := base.Parse(href)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return ""
		}
		return u.String()
	}

loop:
	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			break loop
		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := z.TagName()
			attrs := map[string]string{}
			for hasAttr {
				var k, v []byte
				k, v, hasAttr = z.TagAttr()
				attrs[string(k)] = string(v)
			}
			switch string(name) {
			case "title":
				if tt == html.StartTagToken && title.Len() == 0 {
					inTitle = true
				}
			case "base":
				if u, err := base.Parse(attrs["href"]); err == nil && attrs["href"] != "" {
					base = u
				}
			case "meta":
				key := strings.ToLower(attrs["name"])
				if key == "" {
					key = strings.ToLower(attrs["property"])
				}
				content := attrs["content"]
				switch key {
				case "description":
					p.Description = cleanText(content, 200)
				case "og:description":
					ogDesc = cleanText(content, 200)
				case "og:site_name":
					siteName = cleanText(content, 60)
				case "application-name", "apple-mobile-web-app-title":
					if appName == "" {
						appName = cleanText(content, 60)
					}
				}
			case "link":
				rels := strings.Fields(strings.ToLower(attrs["rel"]))
				href := resolve(attrs["href"])
				if href == "" {
					continue
				}
				for _, rel := range rels {
					switch rel {
					case "manifest":
						p.Manifest = href
					case "apple-touch-icon", "apple-touch-icon-precomposed":
						size := parseSizes(attrs["sizes"])
						if size == 0 {
							size = 180
						}
						p.Icons = append(p.Icons, candidate{href, scoreFor(size) + 10})
					case "icon":
						size := parseSizes(attrs["sizes"])
						if size == 0 {
							size = guessSize(href, attrs["type"])
						}
						p.Icons = append(p.Icons, candidate{href, scoreFor(size)})
					}
				}
			case "body":
				break loop
			}
		case html.TextToken:
			if inTitle {
				title.Write(z.Text())
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			switch string(name) {
			case "title":
				inTitle = false
			case "head":
				break loop
			}
		}
	}

	t := cleanText(title.String(), 100)
	switch {
	case siteName != "" && utf8.RuneCountInString(siteName) <= 30:
		p.Title = siteName
	case appName != "" && utf8.RuneCountInString(appName) <= 30:
		p.Title = appName
	default:
		p.Title = t
	}
	if p.Description == "" {
		p.Description = ogDesc
	}
	return p
}

// parseManifest 解析 Web App Manifest 中的图标。
func parseManifest(b []byte, base *url.URL) []candidate {
	var m struct {
		Icons []struct {
			Src     string `json:"src"`
			Sizes   string `json:"sizes"`
			Type    string `json:"type"`
			Purpose string `json:"purpose"`
		} `json:"icons"`
	}
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	var out []candidate
	for _, ic := range m.Icons {
		purpose := strings.ToLower(ic.Purpose)
		if strings.Contains(purpose, "monochrome") {
			continue
		}
		u, err := base.Parse(ic.Src)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			continue
		}
		size := parseSizes(ic.Sizes)
		if size == 0 {
			size = guessSize(ic.Src, ic.Type)
		}
		score := scoreFor(size)
		if purpose == "maskable" { // 可遮罩图标四周留白较多
			score -= 20
		}
		out = append(out, candidate{u.String(), score})
	}
	return out
}

func sortCandidates(c []candidate) {
	sort.SliceStable(c, func(i, j int) bool { return c[i].score > c[j].score })
}
