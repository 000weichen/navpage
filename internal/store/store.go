package store

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	dataFile    = "data.json"
	backupFile  = "data.json.bak"
	secretsFile = "secrets.json"
)

// Secrets 存放不对外暴露的敏感配置。
type Secrets struct {
	SessionKey   string `json:"sessionKey"`
	SessionGen   int    `json:"sessionGen,omitempty"` // 每次“退出所有设备”加一
	QWeatherKey  string `json:"qweatherKey,omitempty"`
	QWeatherHost string `json:"qweatherHost,omitempty"`
	// NotifyURL 离线通知的 Webhook 地址（通常带有令牌，所以和 Key 一样只保存在服务端）
	NotifyURL string `json:"notifyUrl,omitempty"`
}

// Store 是线程安全的 JSON 文件存储。
type Store struct {
	dir string

	mu   sync.RWMutex
	data *Data
	last []byte // 最近一次写入磁盘的内容，用于生成 .bak

	smu     sync.RWMutex
	secrets Secrets
}

// Open 打开（或初始化）数据目录。
func Open(dir string) (*Store, error) {
	for _, sub := range []string{"", "uploads", "icons", "cache"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return nil, fmt.Errorf("创建数据目录失败: %w", err)
		}
	}
	cleanupTemp(dir)
	s := &Store{dir: dir}
	if err := s.loadData(); err != nil {
		return nil, err
	}
	if err := s.loadSecrets(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Dir() string        { return s.dir }
func (s *Store) UploadsDir() string { return filepath.Join(s.dir, "uploads") }
func (s *Store) IconsDir() string   { return filepath.Join(s.dir, "icons") }
func (s *Store) CacheDir() string   { return filepath.Join(s.dir, "cache") }

// Get 返回数据的深拷贝。
func (s *Store) Get() Data {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, _ := clone(s.data)
	return d
}

// Update 在写锁内修改数据并原子落盘。fn 返回错误时不做任何修改。
func (s *Store) Update(fn func(d *Data) error) (Data, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := clone(s.data)
	if err != nil {
		return Data{}, err
	}
	if err := fn(&d); err != nil {
		return Data{}, err
	}
	Normalize(&d)
	if err := s.persist(&d); err != nil {
		return Data{}, err
	}
	s.data = &d
	out, _ := clone(&d)
	return out, nil
}

// ParseData 解析一份 data.json 内容（含版本迁移与规整），用于导入。
func ParseData(raw []byte) (Data, error) {
	d, err := migrate(raw)
	if err != nil {
		return Data{}, err
	}
	Normalize(d)
	return *d, nil
}

func clone(d *Data) (Data, error) {
	var out Data
	b, err := json.Marshal(d)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(b, &out)
	return out, err
}

func migrate(raw []byte) (*Data, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, errors.New("文件为空")
	}
	var probe struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}
	if probe.Version > CurrentVersion {
		return nil, fmt.Errorf("数据版本 %d 高于程序支持的版本 %d，请升级程序", probe.Version, CurrentVersion)
	}
	// 以默认设置为底解析：旧版本缺失的字段自动获得默认值
	d := &Data{Settings: DefaultSettings()}
	if err := json.Unmarshal(raw, d); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}
	// 版本 0（无 version 字段）与 1 没有 tags 字段。缺失的 tags 在 Normalize 中补成空数组。
	// 版本 2 起书签带 tags。版本低于 3 时，把仍停在旧默认值的两套预设不透明度调到当前默认。
	// 已经是版本 3 的文件不再改，避免把用户事后调回旧数值的结果又覆盖掉。
	if probe.Version < 3 {
		migratePresetCardOpacity(&d.Settings.Theme)
	}
	d.Version = CurrentVersion
	return d, nil
}

// cardOpacityEpsilon 判断「正好是旧默认值」。JSON 里的 0.68 经 float64 解析后可能有极小误差。
const cardOpacityEpsilon = 1e-6

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < cardOpacityEpsilon
}

// migratePresetCardOpacity 只改两套预设上仍等于旧默认的卡片不透明度。
// preset 存在 settings.theme.preset，取值是 id（ice / ink），不是界面上的中文名。
// 主题只保存在 data.json，本机 localStorage 不存 cardOpacity。
func migratePresetCardOpacity(t *Theme) {
	switch strings.TrimSpace(t.Preset) {
	case "ice": // 清透冰蓝，旧默认 0.68
		if almostEqual(t.CardOpacity, 0.68) {
			t.CardOpacity = 0.76
		}
	case "ink": // 夜深墨青，旧默认 0.5
		if almostEqual(t.CardOpacity, 0.5) {
			t.CardOpacity = 0.72
		}
	}
}

func sourceVersion(raw []byte) int {
	var probe struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return 0
	}
	return probe.Version
}

func readData(path string) (*Data, []byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	d, err := migrate(raw)
	if err != nil {
		return nil, nil, err
	}
	Normalize(d)
	return d, raw, nil
}

func (s *Store) loadData() error {
	mainPath := filepath.Join(s.dir, dataFile)
	d, raw, err := readData(mainPath)
	if err == nil {
		s.data, s.last = d, raw
		// 低于当前版本时立刻写回。persist 会先把原文（s.last）写入 .bak，再原子替换 data.json。
		// 版本已是当前值时不重写，手调过的不透明度也不会被再次迁移。
		if sourceVersion(raw) < CurrentVersion {
			return s.persist(d)
		}
		return nil
	}
	if errors.Is(err, os.ErrNotExist) {
		def := DefaultData()
		Normalize(&def)
		s.data = &def
		return s.persist(&def)
	}
	log.Printf("警告: %s 读取失败（%v），尝试从备份恢复", mainPath, err)
	bd, _, berr := readData(filepath.Join(s.dir, backupFile))
	if berr != nil {
		return fmt.Errorf("数据文件损坏且备份不可用: %v（备份: %v）", err, berr)
	}
	corrupt := mainPath + ".corrupt"
	_ = os.Rename(mainPath, corrupt)
	log.Printf("已从备份恢复数据，损坏的文件保存为 %s", corrupt)
	s.data = bd
	return s.persist(bd)
}

// persist 先把上一版写入 .bak，再原子替换 data.json。
func (s *Store) persist(d *Data) error {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if bytes.Equal(b, s.last) {
		return nil
	}
	if s.last != nil {
		if err := writeFileAtomic(filepath.Join(s.dir, backupFile), s.last, 0o644); err != nil {
			return fmt.Errorf("写入备份失败: %w", err)
		}
	}
	if err := writeFileAtomic(filepath.Join(s.dir, dataFile), b, 0o644); err != nil {
		return fmt.Errorf("写入数据失败: %w", err)
	}
	s.last = b
	return nil
}

// Secrets 返回敏感配置副本。
func (s *Store) Secrets() Secrets {
	s.smu.RLock()
	defer s.smu.RUnlock()
	return s.secrets
}

// UpdateSecrets 修改并保存敏感配置。
func (s *Store) UpdateSecrets(fn func(*Secrets)) error {
	s.smu.Lock()
	defer s.smu.Unlock()
	next := s.secrets
	fn(&next)
	if err := s.saveSecrets(next); err != nil {
		return err
	}
	s.secrets = next
	return nil
}

func (s *Store) loadSecrets() error {
	path := filepath.Join(s.dir, secretsFile)
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &s.secrets); err != nil {
			return fmt.Errorf("%s 损坏: %w", path, err)
		}
	case errors.Is(err, os.ErrNotExist):
	default:
		return err
	}
	if s.secrets.SessionKey == "" {
		k := make([]byte, 32)
		if _, err := rand.Read(k); err != nil {
			return err
		}
		s.secrets.SessionKey = hex.EncodeToString(k)
		return s.saveSecrets(s.secrets)
	}
	return nil
}

func (s *Store) saveSecrets(sec Secrets) error {
	b, err := json.MarshalIndent(sec, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(s.dir, secretsFile), b, 0o600)
}

// writeFileAtomic 写临时文件 -> fsync -> rename，保证不会留下写了一半的目标文件。
func writeFileAtomic(path string, b []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".tmp-"+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	done := false
	defer func() {
		if !done {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(b); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	done = true
	if df, err := os.Open(dir); err == nil {
		_ = df.Sync() // 部分平台（Windows）不支持目录 fsync，忽略错误
		_ = df.Close()
	}
	return nil
}

func cleanupTemp(dir string) {
	matches, _ := filepath.Glob(filepath.Join(dir, ".tmp-*"))
	for _, m := range matches {
		_ = os.Remove(m)
	}
}
