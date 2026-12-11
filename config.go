package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/aikwen/qoda/internal/appstate"
)

const configDirName = "qoda"

type Config struct {
	Workspace string `json:"workspace"`
	Shortcut  string `json:"shortcut"`
}

type ConfigService struct {
	mu   sync.Mutex
	path string
}

func NewConfigService() (*ConfigService, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf(
			"get user config directory: %w",
			err,
		)
	}

	dir := filepath.Join(
		configDir,
		configDirName,
	)

	if err := os.MkdirAll(
		dir,
		0o755,
	); err != nil {
		return nil, fmt.Errorf(
			"create config directory: %w",
			err,
		)
	}

	service := &ConfigService{
		path: filepath.Join(
			dir,
			"config.json",
		),
	}

	if err := service.load(); err != nil {
		return nil, err
	}

	return service, nil
}

func (s *ConfigService) GetConfig() Config {
	return Config{
		Workspace: appstate.GetWorkspace(),
		Shortcut:  appstate.GetShortcut(),
	}
}

func (s *ConfigService) UpdateConfig(
	name string,
	value string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	current := s.GetConfig()
	next := current

	switch name {
	case "workspace":
		if err := validateWorkspace(value); err != nil {
			return err
		}

		next.Workspace = value

	case "shortcut":
		next.Shortcut = value

	default:
		return fmt.Errorf(
			"unknown config: %s",
			name,
		)
	}

	/*
	 * 先完成持久化，再提交运行时状态。
	 * 写盘失败时继续保留旧配置，避免磁盘和内存状态分叉。
	 */
	if err := s.saveLocked(next); err != nil {
		return err
	}

	appstate.SetWorkspace(
		next.Workspace,
	)

	appstate.SetShortcut(
		next.Shortcut,
	)

	return nil
}

func (s *ConfigService) load() error {
	config, err := s.read()
	if err != nil {
		return err
	}

	appstate.SetWorkspace(
		config.Workspace,
	)

	appstate.SetShortcut(
		config.Shortcut,
	)

	return nil
}

func (s *ConfigService) read() (Config, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			config := Config{}

			if err := s.saveLocked(config); err != nil {
				return Config{}, err
			}

			return config, nil
		}

		return Config{}, fmt.Errorf(
			"read config: %w",
			err,
		)
	}

	if len(data) == 0 {
		config := Config{}

		if err := s.saveLocked(config); err != nil {
			return Config{}, err
		}

		return config, nil
	}

	var config Config

	if err := json.Unmarshal(
		data,
		&config,
	); err != nil {
		return Config{}, fmt.Errorf(
			"decode config: %w",
			err,
		)
	}

	return config, nil
}

func (s *ConfigService) saveLocked(
	config Config,
) error {
	data, err := json.MarshalIndent(
		config,
		"",
		"  ",
	)
	if err != nil {
		return fmt.Errorf(
			"encode config: %w",
			err,
		)
	}

	if err := os.WriteFile(
		s.path,
		data,
		0o644,
	); err != nil {
		return fmt.Errorf(
			"write config: %w",
			err,
		)
	}

	return nil
}

func validateWorkspace(
	workspace string,
) error {
	if workspace == "" {
		return nil
	}

	info, err := os.Stat(workspace)
	if err != nil {
		return fmt.Errorf(
			"workspace is unavailable: %w",
			err,
		)
	}

	if !info.IsDir() {
		return fmt.Errorf(
			"workspace is not a directory: %s",
			workspace,
		)
	}

	return nil
}
