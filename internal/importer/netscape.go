// Package importer 解析浏览器导出的 Netscape 书签 HTML。
package importer

import (
	"errors"
	"io"
	"net/url"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// Bookmark 导入的书签。
type Bookmark struct {
	Title string
	URL   string
}

// Folder 导入后对应一个分组。
type Folder struct {
	Name      string
	Bookmarks []Bookmark
}

const rootName = "导入的书签"

type level struct {
	name    string
	special bool // 书签栏 / 其他书签等浏览器内置文件夹
}

// ParseNetscape 解析书签文件，嵌套文件夹拍平成 “父 / 子” 形式的分组名。
func ParseNetscape(r io.Reader) ([]Folder, error) {
	z := html.NewTokenizer(r)
	var stack []level
	var pending *level
	var inH3, inA bool
	var text strings.Builder
	var href string
	folders := map[string]*Folder{}
	var order []string
	total := 0

	add := func(title, link string) {
		u, err := url.Parse(strings.TrimSpace(link))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return
		}
		name := folderName(stack)
		f := folders[name]
		if f == nil {
			f = &Folder{Name: name}
			folders[name] = f
			order = append(order, name)
		}
		title = strings.Join(strings.Fields(title), " ")
		if title == "" {
			title = u.Hostname()
		}
		f.Bookmarks = append(f.Bookmarks, Bookmark{Title: truncate(title, 60), URL: u.String()})
		total++
	}

	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			if errors.Is(z.Err(), io.EOF) {
				if total == 0 {
					return nil, errors.New("文件中没有找到书签")
				}
				out := make([]Folder, 0, len(order))
				for _, n := range order {
					out = append(out, *folders[n])
				}
				return out, nil
			}
			return nil, z.Err()
		case html.StartTagToken:
			name, hasAttr := z.TagName()
			attrs := map[string]string{}
			for hasAttr {
				var k, v []byte
				k, v, hasAttr = z.TagAttr()
				attrs[string(k)] = string(v)
			}
			switch string(name) {
			case "h3":
				inH3 = true
				text.Reset()
				_, tb := attrs["personal_toolbar_folder"]
				_, ub := attrs["unfiled_bookmarks_folder"]
				pending = &level{special: tb || ub}
			case "a":
				inA = true
				text.Reset()
				href = attrs["href"]
			case "dl":
				if pending != nil {
					stack = append(stack, *pending)
					pending = nil
				} else {
					stack = append(stack, level{})
				}
			}
		case html.TextToken:
			if inH3 || inA {
				text.Write(z.Text())
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			switch string(name) {
			case "h3":
				inH3 = false
				if pending != nil {
					pending.name = strings.Join(strings.Fields(text.String()), " ")
				}
			case "a":
				if inA {
					add(text.String(), href)
				}
				inA = false
			case "dl":
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			}
		}
	}
}

// folderName 生成分组名：跳过空层级；位于路径首位的书签栏等内置文件夹不出现在名称里。
func folderName(stack []level) string {
	var parts []string
	var special string
	for _, l := range stack {
		if l.name == "" {
			continue
		}
		if l.special && len(parts) == 0 && special == "" {
			special = l.name
			continue
		}
		parts = append(parts, l.name)
	}
	if len(parts) == 0 {
		if special != "" {
			return truncate(special, 40)
		}
		return rootName
	}
	name := strings.Join(parts, " / ")
	for utf8.RuneCountInString(name) > 40 && len(parts) > 1 {
		parts = parts[1:]
		name = strings.Join(parts, " / ")
	}
	return truncate(name, 40)
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
