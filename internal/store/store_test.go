package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestOpenCreatesDefaults(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	d := s.Get()
	if len(d.Groups) == 0 {
		t.Fatal("首次启动应生成示例分组")
	}
	if _, err := os.Stat(filepath.Join(dir, dataFile)); err != nil {
		t.Fatal("应写入 data.json:", err)
	}
	if s.Secrets().SessionKey == "" {
		t.Fatal("应生成会话密钥")
	}
}

func TestRoundTripAndBackup(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	_, err := s.Update(func(d *Data) error {
		_, err := d.AddGroup(Group{Name: "测试"})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	d := s2.Get()
	if d.Groups[len(d.Groups)-1].Name != "测试" {
		t.Fatal("重新打开后数据丢失")
	}
	if _, err := os.Stat(filepath.Join(dir, backupFile)); err != nil {
		t.Fatal("应保留上一版本备份:", err)
	}
}

func TestConcurrentUpdates(t *testing.T) {
	s, _ := Open(t.TempDir())
	base := len(s.Get().Groups)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = s.Update(func(d *Data) error {
				_, err := d.AddGroup(Group{Name: "并发"})
				return err
			})
		}()
	}
	wg.Wait()
	if got := len(s.Get().Groups); got != base+50 {
		t.Fatalf("期望 %d 个分组，实际 %d", base+50, got)
	}
	raw, _ := os.ReadFile(filepath.Join(s.Dir(), dataFile))
	var d Data
	if err := json.Unmarshal(raw, &d); err != nil || len(d.Groups) != base+50 {
		t.Fatalf("磁盘文件不一致: %v", err)
	}
}

func TestRecoverFromCorruptFile(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	_, _ = s.Update(func(d *Data) error { d.Settings.Title = "第一版"; return nil })
	_, _ = s.Update(func(d *Data) error { d.Settings.Title = "第二版"; return nil })

	// 模拟写到一半断电：主文件被截断，并残留临时文件
	main := filepath.Join(dir, dataFile)
	raw, _ := os.ReadFile(main)
	_ = os.WriteFile(main, raw[:len(raw)/2], 0o644)
	_ = os.WriteFile(filepath.Join(dir, ".tmp-data.json-123"), []byte("{"), 0o644)

	s2, err := Open(dir)
	if err != nil {
		t.Fatal("应从备份恢复:", err)
	}
	if s2.Get().Settings.Title != "第一版" {
		t.Fatalf("恢复的数据不对: %s", s2.Get().Settings.Title)
	}
	if _, err := os.Stat(main + ".corrupt"); err != nil {
		t.Fatal("应保留损坏文件")
	}
	if m, _ := filepath.Glob(filepath.Join(dir, ".tmp-*")); len(m) != 0 {
		t.Fatal("应清理临时文件")
	}
}

func TestCorruptWithoutBackupFails(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, dataFile), []byte("{bad"), 0o644)
	if _, err := Open(dir); err == nil {
		t.Fatal("主文件和备份都不可用时应拒绝启动，避免覆盖用户数据")
	}
}

func TestMigrateFillsDefaults(t *testing.T) {
	raw := []byte(`{"groups":[{"name":"旧数据","bookmarks":[{"title":"x","url":"example.com"}]}],"settings":{"theme":{"mode":"dark"}}}`)
	d, err := ParseData(raw)
	if err != nil {
		t.Fatal(err)
	}
	if d.Version != CurrentVersion {
		t.Fatal("版本应升级")
	}
	if d.Settings.Theme.Mode != "dark" {
		t.Fatal("已有字段应保留")
	}
	if d.Settings.Theme.IconSize != DefaultSettings().Theme.IconSize || len(d.Settings.Search.Engines) == 0 {
		t.Fatal("缺失字段应补默认值")
	}
	// 旧数据没有侧边栏字段：保持原来的毛玻璃悬浮样式
	if d.Settings.Theme.SidebarStyle != "glass" || d.Settings.Theme.SidebarOpacity != 0.72 ||
		d.Settings.Theme.SidebarLayout != "floating" || d.Settings.Theme.SidebarAlign != "top" {
		t.Fatalf("侧边栏默认值错误: %+v", d.Settings.Theme)
	}
	b := d.Groups[0].Bookmarks[0]
	if b.ID == "" || b.URL != "https://example.com" || b.Icon.Type != "auto" {
		t.Fatalf("书签未规整: %+v", b)
	}
	if _, err := ParseData([]byte(`{"version":99}`)); err == nil {
		t.Fatal("更高版本应报错")
	}
}

func TestPublicFilter(t *testing.T) {
	d := Data{Groups: []Group{
		{ID: "g1", Name: "公开", Bookmarks: []Bookmark{
			{ID: "a", URL: "https://a.com", InternalURL: "http://10.0.0.1"},
			{ID: "b", URL: "https://b.com", Private: true},
			{ID: "c", InternalURL: "http://10.0.0.2"},
		}},
		{ID: "g2", Name: "私密", Private: true},
		{ID: "g3", Name: "全内网", Bookmarks: []Bookmark{{ID: "d", InternalURL: "http://10.0.0.3"}}},
		{ID: "g4", Name: "空分组"},
	}}
	d.Settings.Network.InternalHosts = []string{"nas.lan"}
	p := d.Public()
	if len(p.Groups) != 2 || p.Groups[0].ID != "g1" || p.Groups[1].ID != "g4" {
		t.Fatalf("分组过滤错误: %+v", p.Groups)
	}
	if len(p.Groups[0].Bookmarks) != 1 || p.Groups[0].Bookmarks[0].InternalURL != "" {
		t.Fatalf("书签过滤错误: %+v", p.Groups[0].Bookmarks)
	}
	if len(p.Settings.Network.InternalHosts) != 0 {
		t.Fatal("内网主机列表不应暴露")
	}
	if d.Groups[0].Bookmarks[0].InternalURL == "" {
		t.Fatal("Public 不应修改原数据")
	}
}

func TestReorderAndMove(t *testing.T) {
	d := Data{Groups: []Group{
		{ID: "g1", Bookmarks: []Bookmark{{ID: "a"}, {ID: "b"}, {ID: "c"}}},
		{ID: "g2", Bookmarks: []Bookmark{{ID: "x"}}},
	}}
	if err := d.ReorderBookmarks("g2", []string{"b", "x"}); err != nil {
		t.Fatal(err)
	}
	ids := func(g Group) (s string) {
		for _, b := range g.Bookmarks {
			s += b.ID
		}
		return
	}
	if ids(d.Groups[0]) != "ac" || ids(d.Groups[1]) != "bx" {
		t.Fatalf("跨组排序错误: %s %s", ids(d.Groups[0]), ids(d.Groups[1]))
	}
	if err := d.MoveBookmark("x", "g1", 1); err != nil {
		t.Fatal(err)
	}
	if ids(d.Groups[0]) != "axc" || ids(d.Groups[1]) != "b" {
		t.Fatalf("移动错误: %s %s", ids(d.Groups[0]), ids(d.Groups[1]))
	}
	d.Groups = append(d.Groups, Group{ID: "g3"})
	d.ReorderGroups([]string{"g3", "g1"})
	if d.Groups[0].ID != "g3" || d.Groups[1].ID != "g1" || d.Groups[2].ID != "g2" {
		t.Fatal("分组排序错误")
	}
}

func TestDeleteBookmarksAndAppendUnique(t *testing.T) {
	d := Data{Groups: []Group{
		{ID: "g1", Bookmarks: []Bookmark{{ID: "a", URL: "https://a.com"}, {ID: "b"}, {ID: "c"}}},
		{ID: "g2", Bookmarks: []Bookmark{{ID: "x"}}},
	}}
	if n := d.DeleteBookmarks([]string{"b", "x", "nope"}); n != 2 {
		t.Fatalf("应删除 2 个，实际 %d", n)
	}
	if len(d.Groups[0].Bookmarks) != 2 || d.Groups[0].Bookmarks[1].ID != "c" || len(d.Groups[1].Bookmarks) != 0 {
		t.Fatalf("批量删除结果错误: %+v", d.Groups)
	}
	n := d.AppendUnique(0, []Bookmark{{URL: "https://a.com"}, {URL: "https://new.com"}, {URL: "https://new.com"}})
	if n != 1 || len(d.Groups[0].Bookmarks) != 3 || d.Groups[0].Bookmarks[2].ID == "" {
		t.Fatalf("追加去重错误: %d %+v", n, d.Groups[0].Bookmarks)
	}
}

func TestNormalizeURL(t *testing.T) {
	cases := map[string]string{
		"github.com":          "https://github.com",
		"192.168.1.2:8096":    "http://192.168.1.2:8096",
		"localhost:3000/x":    "http://localhost:3000/x",
		"nas:5000":            "http://nas:5000",
		"HTTPS://Example.com": "https://Example.com",
	}
	for in, want := range cases {
		got, err := NormalizeURL(in)
		if err != nil || got != want {
			t.Errorf("%s => %s, %v (want %s)", in, got, err, want)
		}
	}
	for _, bad := range []string{"javascript:alert(1)", "ftp://x.com", "data:text/html,1", "http://"} {
		if _, err := NormalizeURL(bad); err == nil {
			t.Errorf("%s 应被拒绝", bad)
		}
	}
}

func TestSettingsNormalize(t *testing.T) {
	s := DefaultSettings()
	s.Theme.Radius = 999
	s.Theme.Primary = "red;}"
	s.Background.URL = "javascript:alert(1)"
	s.Background.Upload = "/uploads/../../etc/passwd"
	s.Search.Engines = []Engine{{Name: "坏", URL: "javascript:%s"}, {ID: "ok", Name: "好", URL: "https://x.com/s/%s"}}
	s.Search.Engine = "missing"
	normalizeSettings(&s)
	if s.Theme.Radius != 32 || s.Theme.Primary != "#3b82f6" || s.Background.URL != "" || s.Background.Upload != "" {
		t.Fatalf("设置未校正: %+v", s)
	}
	s.Theme.SidebarStyle, s.Theme.SidebarOpacity, s.Theme.SidebarLayout, s.Theme.SidebarAlign = "neon", 3, "left", "middle"
	normalizeSettings(&s)
	if s.Theme.SidebarStyle != "glass" || s.Theme.SidebarOpacity != 1 || s.Theme.SidebarLayout != "floating" || s.Theme.SidebarAlign != "top" {
		t.Fatalf("侧边栏设置未校正: %+v", s.Theme)
	}
	if len(s.Search.Engines) != 1 || s.Search.Engine != "ok" {
		t.Fatalf("搜索引擎校正错误: %+v", s.Search)
	}
}
