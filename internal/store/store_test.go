package store

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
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
	// 旧数据没有侧边栏 / 预设字段时，补当前默认（清透冰蓝）
	def := DefaultSettings().Theme
	if d.Settings.Theme.Preset != "ice" || d.Settings.Theme.SidebarStyle != def.SidebarStyle ||
		d.Settings.Theme.SidebarOpacity != def.SidebarOpacity ||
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

func TestSnapshots(t *testing.T) {
	s, _ := Open(t.TempDir())
	day := time.Date(2026, 10, 1, 10, 0, 0, 0, time.Local)
	for i := 0; i < 10; i++ {
		d := day.AddDate(0, 0, i)
		if wrote, err := s.DailySnapshot(d); err != nil || !wrote {
			t.Fatalf("第 %d 天应写入快照: %v", i, err)
		}
		// 同一天第二次不重复写
		if wrote, _ := s.DailySnapshot(d.Add(time.Hour)); wrote {
			t.Fatal("同一天不应重复写入")
		}
	}
	for i := 0; i < 8; i++ {
		if err := s.PreImportSnapshot(day.Add(time.Duration(i) * time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(s.BackupsDir())
	var daily, pre []string
	for _, e := range entries {
		switch {
		case strings.HasPrefix(e.Name(), dailyPrefix):
			daily = append(daily, e.Name())
		case strings.HasPrefix(e.Name(), importPrefix):
			pre = append(pre, e.Name())
		}
	}
	if len(daily) != keepDaily || daily[0] != "daily-20261004.json" {
		t.Fatalf("每日快照应保留最近 %d 份: %v", keepDaily, daily)
	}
	if len(pre) != keepPreImport {
		t.Fatalf("导入前快照应保留 %d 份: %v", keepPreImport, pre)
	}
	// 快照内容就是当前数据，可以直接用于恢复
	raw, _ := os.ReadFile(filepath.Join(s.BackupsDir(), daily[0]))
	if d, err := ParseData(raw); err != nil || len(d.Groups) != len(s.Get().Groups) {
		t.Fatalf("快照内容无效: %v", err)
	}
}

func TestPatchAndMoveBookmarks(t *testing.T) {
	d := Data{Groups: []Group{
		{ID: "g1", Bookmarks: []Bookmark{{ID: "a"}, {ID: "b", StatusCheck: true}, {ID: "c"}}},
		{ID: "g2", Bookmarks: []Bookmark{{ID: "x"}}},
	}}
	yes, no := true, false
	if n := d.PatchBookmarks([]string{"a", "b", "nope"}, BookmarkPatch{Private: &yes, StatusCheck: &no}); n != 2 {
		t.Fatalf("应修改 2 个，实际 %d", n)
	}
	if !d.Groups[0].Bookmarks[0].Private || d.Groups[0].Bookmarks[1].StatusCheck || d.Groups[0].Bookmarks[2].Private {
		t.Fatalf("批量修改结果错误: %+v", d.Groups[0].Bookmarks)
	}
	// x 已在目标分组中不动；c、a 按页面顺序（a 在前）追加到末尾
	n, err := d.MoveBookmarks([]string{"c", "x", "a"}, "g2")
	if err != nil || n != 2 {
		t.Fatalf("批量移动: %d %v", n, err)
	}
	var got []string
	for _, b := range d.Groups[1].Bookmarks {
		got = append(got, b.ID)
	}
	if len(d.Groups[0].Bookmarks) != 1 || d.Groups[0].Bookmarks[0].ID != "b" || len(got) != 3 || got[1] != "a" || got[2] != "c" {
		t.Fatalf("批量移动结果错误: %+v %v", d.Groups[0].Bookmarks, got)
	}
	if _, err := d.MoveBookmarks([]string{"b"}, "nope"); err != ErrNotFound {
		t.Fatal("目标分组不存在应返回 ErrNotFound")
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
	if s.Theme.Radius != 32 || s.Theme.Primary != DefaultSettings().Theme.Primary || s.Background.URL != "" || s.Background.Upload != "" {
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

func TestTagsMigrationRoundTrip(t *testing.T) {
	raw := []byte(`{"version":1,"groups":[{"id":"g","name":"常用","bookmarks":[
		{"id":"a","title":"没有标签","url":"https://a.example.com"},
		{"id":"b","title":"有标签","url":"https://b.example.com","tags":[" 影视 ","影视","下载",""]}
	]}]}`)
	d, err := ParseData(raw)
	if err != nil {
		t.Fatal(err)
	}
	if d.Version != CurrentVersion {
		t.Fatalf("版本应升到 %d，得到 %d", CurrentVersion, d.Version)
	}
	a := d.Groups[0].Bookmarks[0]
	if a.Tags == nil || len(a.Tags) != 0 {
		t.Fatalf("缺失 tags 应为空数组: %#v", a.Tags)
	}
	b := d.Groups[0].Bookmarks[1]
	if strings.Join(b.Tags, ",") != "影视,下载" {
		t.Fatalf("标签未去空白去重: %#v", b.Tags)
	}
	out, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte(`"tags":[]`)) || !bytes.Contains(out, []byte(`"影视"`)) {
		t.Fatalf("导出 JSON 应包含空标签数组和已有标签: %s", out)
	}
	again, err := ParseData(out)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(again.Groups[0].Bookmarks[1].Tags, ",") != "影视,下载" {
		t.Fatalf("往返后标签丢失: %#v", again.Groups[0].Bookmarks[1].Tags)
	}

	long := strings.Repeat("标", maxTagRunes+3)
	clamped, err := ParseData([]byte(`{"version":1,"groups":[{"name":"g","bookmarks":[{"title":"x","url":"https://c.example.com","tags":["` + long + `","1","2","3","4","5","6","7","8","9"]}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	tags := clamped.Groups[0].Bookmarks[0].Tags
	if len(tags) != maxBookmarkTags || tags[0] != strings.Repeat("标", maxTagRunes) {
		t.Fatalf("导入应截断超长并限制数量: %#v", tags)
	}
}

func TestValidateTags(t *testing.T) {
	ok := Bookmark{URL: "https://a.example.com", Tags: []string{"代码", " 代码 ", "文档"}}
	if err := ValidateBookmark(&ok); err != nil {
		t.Fatal(err)
	}
	if strings.Join(ok.Tags, ",") != "代码,文档" {
		t.Fatalf("合法标签未规整: %#v", ok.Tags)
	}
	tooLong := Bookmark{URL: "https://a.example.com", Tags: []string{strings.Repeat("啊", maxTagRunes+1)}}
	if err := ValidateBookmark(&tooLong); err == nil {
		t.Fatal("超长标签应拒绝")
	}
	many := Bookmark{URL: "https://a.example.com"}
	for i := 0; i < maxBookmarkTags+1; i++ {
		many.Tags = append(many.Tags, string(rune('a'+i)))
	}
	if err := ValidateBookmark(&many); err == nil {
		t.Fatal("超出数量应拒绝")
	}
	empty := Bookmark{URL: "https://a.example.com"}
	if err := ValidateBookmark(&empty); err != nil || empty.Tags == nil || len(empty.Tags) != 0 {
		t.Fatalf("未提供标签应为空数组: err=%v tags=%#v", err, empty.Tags)
	}
}

func TestMigratePresetCardOpacity(t *testing.T) {
	// ParseData 也是 JSON 导入的入口，旧备份和启动时走同一段迁移。
	cases := []struct {
		name    string
		version int
		preset  string
		opacity float64
		want    float64
	}{
		{"ice 0.68 to 0.76", 2, "ice", 0.68, 0.76},
		{"ink 0.5 to 0.72", 2, "ink", 0.5, 0.72},
		{"ink 0.6 unchanged", 2, "ink", 0.6, 0.6},
		{"other preset unchanged", 2, "forest", 0.5, 0.5},
		{"v3 not remigrated", 3, "ice", 0.68, 0.68},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(map[string]any{
				"version": tc.version,
				"settings": map[string]any{
					"theme": map[string]any{"preset": tc.preset, "cardOpacity": tc.opacity},
				},
				"groups": []any{},
			})
			if err != nil {
				t.Fatal(err)
			}
			d, err := ParseData(raw)
			if err != nil {
				t.Fatal(err)
			}
			if d.Version != CurrentVersion {
				t.Fatalf("版本应为 %d，得到 %d", CurrentVersion, d.Version)
			}
			if d.Settings.Theme.Preset != tc.preset {
				t.Fatalf("预设应保持 %s，得到 %s", tc.preset, d.Settings.Theme.Preset)
			}
			if math.Abs(d.Settings.Theme.CardOpacity-tc.want) > 1e-9 {
				t.Fatalf("cardOpacity 应为 %v，得到 %v", tc.want, d.Settings.Theme.CardOpacity)
			}
		})
	}
}

func TestCardOpacityMigrationPersistedWithBackup(t *testing.T) {
	dir := t.TempDir()
	raw := []byte(`{"version":2,"settings":{"theme":{"preset":"ink","cardOpacity":0.5}},"groups":[]}`)
	main := filepath.Join(dir, dataFile)
	if err := os.WriteFile(main, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Get().Settings.Theme.CardOpacity; math.Abs(got-0.72) > 1e-9 || s.Get().Version != CurrentVersion {
		t.Fatalf("启动后应升到版本 %d 且不透明度为 0.72，得到 version=%d opacity=%v", CurrentVersion, s.Get().Version, got)
	}
	bak, err := os.ReadFile(filepath.Join(dir, backupFile))
	if err != nil {
		t.Fatal("应把迁移前的文件写入备份:", err)
	}
	if !bytes.Equal(bak, raw) {
		t.Fatalf("备份应是迁移前原文:\n%s", bak)
	}
	disk, err := os.ReadFile(main)
	if err != nil {
		t.Fatal(err)
	}
	var saved Data
	if err := json.Unmarshal(disk, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Version != CurrentVersion || math.Abs(saved.Settings.Theme.CardOpacity-0.72) > 1e-9 {
		t.Fatalf("磁盘未写回迁移结果: version=%d opacity=%v", saved.Version, saved.Settings.Theme.CardOpacity)
	}

	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(s2.Get().Settings.Theme.CardOpacity-0.72) > 1e-9 {
		t.Fatalf("再次打开不应改不透明度: %v", s2.Get().Settings.Theme.CardOpacity)
	}
	bak2, err := os.ReadFile(filepath.Join(dir, backupFile))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bak2, raw) {
		t.Fatal("没有新的写入时，备份应保持迁移前原文")
	}
}

func TestCurrentVersionFileNotRewritten(t *testing.T) {
	dir := t.TempDir()
	raw := []byte(`{"version":3,"settings":{"theme":{"preset":"ice","cardOpacity":0.68}},"groups":[]}`)
	main := filepath.Join(dir, dataFile)
	if err := os.WriteFile(main, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(s.Get().Settings.Theme.CardOpacity-0.68) > 1e-9 || s.Get().Settings.Theme.Preset != "ice" {
		t.Fatalf("版本 3 的 0.68 应保持: %+v", s.Get().Settings.Theme)
	}
	disk, err := os.ReadFile(main)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(disk, raw) {
		t.Fatalf("版本 3 的文件不应被重写:\n%s", disk)
	}
	if _, err := os.Stat(filepath.Join(dir, backupFile)); !os.IsNotExist(err) {
		t.Fatal("版本 3 的文件不应生成备份")
	}
}

func TestPublicHidesPrivateTags(t *testing.T) {
	d := Data{Groups: []Group{
		{ID: "g1", Name: "公开", Bookmarks: []Bookmark{
			{ID: "pub", URL: "https://a.example.com", InternalURL: "http://10.0.0.1", Tags: []string{"公开标签"}},
			{ID: "bare", URL: "https://bare.example.com"},
			{ID: "empty", URL: "https://empty.example.com", Tags: []string{}},
			{ID: "priv", URL: "https://secret.example.com", Private: true, Tags: []string{"机密标签"}},
			{ID: "only-internal", InternalURL: "http://10.0.0.2", Tags: []string{"内网标签"}},
		}},
		{ID: "g2", Name: "私密分组", Private: true, Bookmarks: []Bookmark{
			{ID: "hidden", URL: "https://hidden.example.com", Tags: []string{"分组机密"}},
		}},
	}}
	p := d.Public()
	if len(p.Groups) != 1 || len(p.Groups[0].Bookmarks) != 3 {
		t.Fatalf("访客应只看到公开书签: %+v", p.Groups)
	}
	got := p.Groups[0].Bookmarks[0]
	if got.InternalURL != "" || strings.Join(got.Tags, ",") != "公开标签" {
		t.Fatalf("公开书签应保留自己的标签并去掉内网地址: %+v", got)
	}
	for _, b := range p.Groups[0].Bookmarks[1:] {
		if b.Tags == nil || len(b.Tags) != 0 {
			t.Fatalf("没有标签的公开书签应得到空数组: %#v", b.Tags)
		}
	}
	blob, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(blob, []byte(`"tags":null`)) || !bytes.Contains(blob, []byte(`"tags":[]`)) {
		t.Fatalf("无标签书签应序列化为 tags:[]: %s", blob)
	}
	for _, secret := range []string{"机密标签", "内网标签", "分组机密", "secret.example.com", "hidden.example.com", "10.0.0.1"} {
		if bytes.Contains(blob, []byte(secret)) {
			t.Fatalf("访客数据泄露 %q: %s", secret, blob)
		}
	}
	if d.Groups[0].Bookmarks[0].InternalURL == "" || d.Groups[0].Bookmarks[1].Tags != nil || len(d.Groups[0].Bookmarks[3].Tags) != 1 {
		t.Fatal("Public 不应修改原数据")
	}
}
