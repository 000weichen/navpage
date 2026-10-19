package importer

import (
	"strings"
	"testing"
)

const chromeSample = `<!DOCTYPE NETSCAPE-Bookmark-file-1>
<!-- This is an automatically generated file. -->
<META HTTP-EQUIV="Content-Type" CONTENT="text/html; charset=UTF-8">
<TITLE>Bookmarks</TITLE>
<H1>Bookmarks</H1>
<DL><p>
    <DT><H3 ADD_DATE="1700000000" PERSONAL_TOOLBAR_FOLDER="true">书签栏</H3>
    <DL><p>
        <DT><A HREF="https://github.com/" ADD_DATE="1700000000" ICON="data:image/png;base64,AAAA">GitHub</A>
        <DT><H3 ADD_DATE="1700000000">开发</H3>
        <DL><p>
            <DT><A HREF="https://go.dev/">Go &amp; 工具</A>
            <DT><H3>前端</H3>
            <DL><p>
                <DT><A HREF="https://vuejs.org/">Vue</A>
            </DL><p>
        </DL><p>
        <DT><A HREF="javascript:alert(1)">脚本书签</A>
    </DL><p>
    <DT><H3 ADD_DATE="1700000000">其他书签</H3>
    <DL><p>
        <DT><A HREF="https://example.com/"></A>
    </DL><p>
</DL><p>`

const firefoxSample = `<!DOCTYPE NETSCAPE-Bookmark-file-1>
<meta http-equiv="Content-Security-Policy" content="default-src 'self'; script-src 'none'; img-src data: *; object-src 'none'"></meta>
<META HTTP-EQUIV="Content-Type" CONTENT="text/html; charset=UTF-8">
<TITLE>Bookmarks</TITLE>
<H1>书签菜单</H1>
<DL><p>
    <DT><A HREF="https://www.mozilla.org/zh-CN/" ADD_DATE="1">Mozilla</A>
    <DT><A HREF="place:sort=8&maxResults=10">最近使用</A>
    <DT><H3 ADD_DATE="1" PERSONAL_TOOLBAR_FOLDER="true">书签工具栏</H3>
    <DL><p>
        <DT><A HREF="https://developer.mozilla.org/">MDN</A>
    </DL><p>
    <DT><H3 ADD_DATE="1" UNFILED_BOOKMARKS_FOLDER="true">其他书签</H3>
    <DL><p>
        <DT><H3>阅读</H3>
        <DL><p>
            <DT><A HREF="https://www.zhihu.com/">知乎</A>
            <DD>问答社区
        </DL><p>
    </DL><p>
</DL>`

func names(fs []Folder) map[string][]Bookmark {
	m := map[string][]Bookmark{}
	for _, f := range fs {
		m[f.Name] = f.Bookmarks
	}
	return m
}

func TestChrome(t *testing.T) {
	fs, err := ParseNetscape(strings.NewReader(chromeSample))
	if err != nil {
		t.Fatal(err)
	}
	m := names(fs)
	if len(m["书签栏"]) != 1 || m["书签栏"][0].Title != "GitHub" {
		t.Errorf("书签栏: %+v", m["书签栏"])
	}
	if len(m["开发"]) != 1 || m["开发"][0].Title != "Go & 工具" {
		t.Errorf("开发: %+v", m["开发"])
	}
	if len(m["开发 / 前端"]) != 1 {
		t.Errorf("嵌套文件夹: %+v", m)
	}
	if len(m["其他书签"]) != 1 || m["其他书签"][0].Title != "example.com" {
		t.Errorf("空标题应使用域名: %+v", m["其他书签"])
	}
	for _, f := range fs {
		for _, b := range f.Bookmarks {
			if strings.HasPrefix(b.URL, "javascript") {
				t.Error("应忽略非 http 链接")
			}
		}
	}
}

func TestFirefox(t *testing.T) {
	fs, err := ParseNetscape(strings.NewReader(firefoxSample))
	if err != nil {
		t.Fatal(err)
	}
	m := names(fs)
	if len(m[rootName]) != 1 || m[rootName][0].Title != "Mozilla" {
		t.Errorf("根目录书签: %+v", m)
	}
	if len(m["书签工具栏"]) != 1 || len(m["阅读"]) != 1 {
		t.Errorf("内置文件夹处理错误: %+v", m)
	}
}

func TestEmpty(t *testing.T) {
	if _, err := ParseNetscape(strings.NewReader("<html>nothing</html>")); err == nil {
		t.Fatal("没有书签时应报错")
	}
}
