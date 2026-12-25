package desktop

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/aikwen/qoda/internal/core"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type Settings struct {
	DataPath string `json:"dataPath"`
	Shortcut string `json:"shortcut"`
}

// SettingsService 管理桌面应用的配置修改及平台相关操作。
type SettingsService struct {
	mu    sync.RWMutex
	app   *application.App
	state *desktopState
}

func NewSettingsService(
	app *application.App,
	state *desktopState,
) *SettingsService {
	return &SettingsService{
		app:   app,
		state: state,
	}
}

// GetSettings 返回当前运行时实际生效的配置。
func (s *SettingsService) GetSettings() (Settings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path, err := s.currentDataPath()
	if err != nil {
		return Settings{}, err
	}

	return Settings{
		DataPath: path,
		Shortcut: s.state.shortcut.Active(),
	}, nil
}

// SetDataPath 切换数据目录并持久化配置。
// 配置保存失败时，尝试恢复原来的数据目录。
func (s *SettingsService) SetDataPath(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if path != "" {
		absolutePath, err := filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("resolve data path: %w", err)
		}

		path = absolutePath
	}

	old, err := s.currentDataPath()
	if err != nil {
		return err
	}

	if err := s.state.core.SetDataPath(path); err != nil {
		return err
	}

	config := s.state.config.Get()
	config.Workspace = path

	if err := s.state.config.Save(config); err != nil {
		if rollbackErr := s.state.core.SetDataPath(old); rollbackErr != nil {
			return fmt.Errorf(
				"save data path: %w; rollback: %w",
				err,
				rollbackErr,
			)
		}

		return fmt.Errorf("save data path: %w", err)
	}

	return nil
}

// SetShortcut 更换全局快捷键并持久化配置。
// 配置保存失败时，尝试恢复原来实际生效的快捷键。
func (s *SettingsService) SetShortcut(shortcut string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	shortcut = strings.TrimSpace(shortcut)
	if shortcut == "" {
		shortcut = defaultShortcut
	}

	old := s.state.shortcut.Active()

	if err := s.state.shortcut.Update(shortcut); err != nil {
		return err
	}

	config := s.state.config.Get()
	config.Shortcut = s.state.shortcut.Active()

	if err := s.state.config.Save(config); err != nil {
		var rollbackErr error

		if old == "" {
			rollbackErr = s.state.shortcut.clear()
		} else {
			rollbackErr = s.state.shortcut.Update(old)
		}

		if rollbackErr != nil {
			return fmt.Errorf(
				"save shortcut: %w; rollback: %w",
				err,
				rollbackErr,
			)
		}

		return fmt.Errorf("save shortcut: %w", err)
	}

	return nil
}

// ChooseDirectory 打开系统目录选择器。
// 用户取消选择时返回空字符串。
func (s *SettingsService) ChooseDirectory() (string, error) {
	path, err := s.app.Dialog.OpenFile().
		SetTitle("Choose data directory").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()

	if err != nil {
		return "", fmt.Errorf("choose directory: %w", err)
	}

	return path, nil
}

// currentDataPath 返回当前数据目录，未配置时返回空字符串。
func (s *SettingsService) currentDataPath() (string, error) {
	path, err := s.state.core.DataPath()
	if errors.Is(err, core.ErrNoData) {
		return "", nil
	}

	return path, err
}
