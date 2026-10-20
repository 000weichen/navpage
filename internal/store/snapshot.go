package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// 自动快照：data.json.bak 只保留上一版本，误操作（尤其是覆盖导入）后很难恢复。
// 每天保留一份，导入前额外保留一份，都放在 data/backups/ 里。
const (
	snapshotDir   = "backups"
	dailyPrefix   = "daily-"
	importPrefix  = "pre-import-"
	keepDaily     = 7
	keepPreImport = 5
)

// BackupsDir 返回快照目录。
func (s *Store) BackupsDir() string { return filepath.Join(s.dir, snapshotDir) }

// DailySnapshot 写入当天的快照（当天已有则跳过），并只保留最近 7 天。返回是否新写入。
func (s *Store) DailySnapshot(now time.Time) (bool, error) {
	name := dailyPrefix + now.Format("20060102") + ".json"
	if _, err := os.Stat(filepath.Join(s.BackupsDir(), name)); err == nil {
		return false, nil
	}
	if err := s.writeSnapshot(name); err != nil {
		return false, err
	}
	return true, pruneSnapshots(s.BackupsDir(), dailyPrefix, keepDaily)
}

// PreImportSnapshot 在导入前保存当前数据，只保留最近 5 份。
func (s *Store) PreImportSnapshot(now time.Time) error {
	if err := s.writeSnapshot(importPrefix + now.Format("20060102-150405") + ".json"); err != nil {
		return err
	}
	return pruneSnapshots(s.BackupsDir(), importPrefix, keepPreImport)
}

func (s *Store) writeSnapshot(name string) error {
	s.mu.RLock()
	b := append([]byte(nil), s.last...)
	s.mu.RUnlock()
	if len(b) == 0 {
		return nil
	}
	if err := os.MkdirAll(s.BackupsDir(), 0o755); err != nil {
		return fmt.Errorf("创建快照目录失败: %w", err)
	}
	return writeFileAtomic(filepath.Join(s.BackupsDir(), name), b, 0o644)
}

// pruneSnapshots 按文件名（含日期，可直接排序）只保留最新的 keep 份。
func pruneSnapshots(dir, prefix string, keep int) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), prefix) && strings.HasSuffix(e.Name(), ".json") {
			names = append(names, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	for i := keep; i < len(names); i++ {
		_ = os.Remove(filepath.Join(dir, names[i]))
	}
	return nil
}
