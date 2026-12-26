package desktop

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const configDirName = "qoda"
const configFileName = "config.json"

type Config struct {
	Workspace string `json:"workspace"`
	Shortcut  string `json:"shortcut"`
}

type ConfigStore struct {
	mu     sync.RWMutex
	path   string
	config Config
}

// NewConfigStore 加载用户配置。
// 配置文件不存在或内容为空时使用默认配置，不立即写盘。
func NewConfigStore() (*ConfigStore, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf(
			"get user config directory: %w", err,
		)
	}

	s := &ConfigStore{
		path: filepath.Join(
			configDir,
			configDirName,
			configFileName,
		),
	}

	config, err := s.read()
	if err != nil {
		return nil, err
	}

	s.config = config

	return s, nil
}

// Get 返回当前配置的副本。
func (s *ConfigStore) Get() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.config
}

// Save 持久化配置，写入成功后更新内存中的配置。
func (s *ConfigStore) Save(config Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.write(config); err != nil {
		return err
	}

	s.config = config

	return nil
}

// read 读取配置文件，兼容旧版本的空快捷键配置。
func (s *ConfigStore) read() (Config, error) {
	config := Config{
		Shortcut: defaultShortcut,
	}

	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return config, nil
		}

		return Config{}, fmt.Errorf(
			"read config: %w", err,
		)
	}

	if len(bytes.TrimSpace(data)) == 0 {
		return config, nil
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf(
			"decode config: %w", err,
		)
	}

	if config.Shortcut == "" {
		config.Shortcut = defaultShortcut
	}

	return config, nil
}

// write 先将配置写入同目录的临时文件，再替换原配置文件。
func (s *ConfigStore) write(config Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}

	dir := filepath.Dir(s.path)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	file, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary config: %w", err)
	}

	tempPath := file.Name()
	defer os.Remove(tempPath)

	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return fmt.Errorf("write temporary config: %w", err)
	}

	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync temporary config: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close temporary config: %w", err)
	}

	if err := os.Rename(tempPath, s.path); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}

	return nil
}
