package main

import "fmt"

// ShortcutConfigService 负责协调快捷键运行时状态与持久化配置。
type ShortcutConfigService struct {
	shortcut *ShortcutService
	config   *ConfigService
}

func NewShortcutConfigService(
	shortcut *ShortcutService,
	config *ConfigService,
) *ShortcutConfigService {
	return &ShortcutConfigService{
		shortcut: shortcut,
		config:   config,
	}
}

// UpdateShortcut 修改并持久化全局快捷键。
//
// value 为空表示恢复默认快捷键。
// 快捷键切换成功但配置保存失败时，会尝试恢复原来的运行时快捷键。
func (s *ShortcutConfigService) UpdateShortcut(
	value string,
) error {
	old := s.shortcut.Active()

	if err := s.shortcut.Update(value); err != nil {
		return err
	}

	if err := s.config.UpdateConfig(
		"shortcut",
		value,
	); err != nil {
		// 配置持久化失败，恢复修改前实际生效的快捷键。
		if rollbackErr := s.shortcut.Update(old); rollbackErr != nil {
			return fmt.Errorf(
				"save shortcut config: %v; rollback shortcut: %w",
				err,
				rollbackErr,
			)
		}

		return fmt.Errorf(
			"save shortcut config: %w",
			err,
		)
	}

	return nil
}
