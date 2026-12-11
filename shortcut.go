package main

import (
	"fmt"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const defaultShortcut = "Ctrl+Alt+9"

// ShortcutService 管理 Qoda 的全局快捷键。
//
// configured shortcut 属于持久化配置；
// ShortcutService 只维护当前运行时实际生效的快捷键。
type ShortcutService struct {
	app     *application.App
	handler func()

	mu     sync.Mutex
	active string
}

func NewShortcutService(
	app *application.App,
	handler func(),
) *ShortcutService {
	return &ShortcutService{
		app:     app,
		handler: handler,
	}
}

// Init 初始化全局快捷键。
//
// configured 为空时直接使用默认快捷键。
// 自定义快捷键注册失败时，自动降级到默认快捷键。
//
// 该方法应该在 Wails ApplicationStarted 之后调用，
// 这样 Register 返回的结果才能反映操作系统层面的注册结果。
func (s *ShortcutService) Init(configured string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	shortcut := strings.TrimSpace(configured)
	if shortcut == "" {
		shortcut = defaultShortcut
	}

	if err := s.registerLocked(shortcut); err == nil {
		return nil
	} else if shortcut == defaultShortcut {
		return fmt.Errorf(
			"register default shortcut %q: %w",
			defaultShortcut,
			err,
		)
	}

	// 自定义快捷键不可用时降级到默认快捷键。
	if err := s.registerLocked(defaultShortcut); err != nil {
		return fmt.Errorf(
			"register shortcut %q failed and fallback %q also failed: %w",
			shortcut,
			defaultShortcut,
			err,
		)
	}

	return nil
}

// Update 修改当前全局快捷键。
//
// shortcut 为空表示恢复默认快捷键。
// 新快捷键会先尝试注册；只有注册成功后才注销旧快捷键，
// 因此修改失败不会破坏当前已经生效的快捷键。
func (s *ShortcutService) Update(shortcut string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	shortcut = strings.TrimSpace(shortcut)
	if shortcut == "" {
		shortcut = defaultShortcut
	}

	// Wails 会对 accelerator 做规范化判断。
	// 如果目标快捷键已经由当前应用注册，则无需重复注册。
	if s.active != "" &&
		s.app.GlobalShortcut.IsRegistered(shortcut) {
		return nil
	}

	if err := s.app.GlobalShortcut.Register(
		shortcut,
		s.handler,
	); err != nil {
		return fmt.Errorf(
			"register global shortcut %q: %w",
			shortcut,
			err,
		)
	}

	old := s.active

	// 新快捷键已经成功注册，现在可以安全释放旧快捷键。
	if old != "" {
		s.app.GlobalShortcut.Unregister(old)
	}

	s.active = shortcut

	return nil
}

// Active 返回当前运行时实际生效的快捷键。
func (s *ShortcutService) Active() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.active
}

func (s *ShortcutService) registerLocked(
	shortcut string,
) error {
	if s.handler == nil {
		return fmt.Errorf("shortcut handler is nil")
	}

	if err := s.app.GlobalShortcut.Register(
		shortcut,
		s.handler,
	); err != nil {
		return fmt.Errorf(
			"register global shortcut %q: %w",
			shortcut,
			err,
		)
	}

	s.active = shortcut

	return nil
}
