package desktop

import (
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const defaultShortcut = "Ctrl+Alt+9"

// ShortcutService 管理当前实际生效的全局快捷键。
type ShortcutService struct {
	app     *application.App
	handler func()

	mu     sync.RWMutex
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
// configured 为空时使用默认快捷键，自定义快捷键注册失败时降级至默认快捷键。
// 应在 Wails ApplicationStarted 之后调用。
func (s *ShortcutService) Init(configured string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	shortcut := strings.TrimSpace(configured)
	if shortcut == "" {
		shortcut = defaultShortcut
	}

	err := s.registerLocked(shortcut)
	if err == nil {
		return nil
	}

	if shortcut == defaultShortcut {
		return err
	}

	log.Printf(
		"register shortcut %q failed: %v; fallback to %q",
		shortcut,
		err,
		defaultShortcut,
	)

	if fallbackErr := s.registerLocked(defaultShortcut); fallbackErr != nil {
		return fmt.Errorf(
			"register shortcut: %v; fallback: %w",
			err,
			fallbackErr,
		)
	}

	return nil
}

// Update 更换全局快捷键。
// 先注册新快捷键，注册成功后再注销旧快捷键。
// shortcut 为空时恢复默认快捷键。
func (s *ShortcutService) Update(shortcut string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	shortcut = strings.TrimSpace(shortcut)
	if shortcut == "" {
		shortcut = defaultShortcut
	}

	// 避免重复注册当前快捷键。
	if s.active != "" &&
		s.app.GlobalShortcut.IsRegistered(shortcut) {
		return nil
	}

	old := s.active

	if err := s.registerLocked(shortcut); err != nil {
		return err
	}

	if old != "" {
		s.app.GlobalShortcut.Unregister(old)
	}

	return nil
}

// Active 返回当前实际生效的快捷键。
func (s *ShortcutService) Active() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.active
}

// registerLocked 注册快捷键并更新运行时状态。
// 调用方必须持有写锁。
func (s *ShortcutService) registerLocked(shortcut string) error {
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

// setupShortcut 创建快捷键服务，并在应用启动后完成注册。
func setupShortcut(
	app *application.App,
	window *application.WebviewWindow,
	configured string,
) *ShortcutService {
	service := NewShortcutService(
		app,
		func() {
			toggleWindow(app, window)
		},
	)

	app.Event.OnApplicationEvent(
		events.Common.ApplicationStarted,
		func(e *application.ApplicationEvent) {
			if err := service.Init(configured); err != nil {
				log.Printf(
					"initialize global shortcut: %v",
					err,
				)
			}
		},
	)

	return service
}

// clear 注销当前全局快捷键，恢复未注册状态。
func (s *ShortcutService) clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.active == "" {
		return nil
	}

	s.app.GlobalShortcut.Unregister(s.active)

	if s.app.GlobalShortcut.IsRegistered(s.active) {
		return fmt.Errorf(
			"unregister global shortcut %q failed",
			s.active,
		)
	}

	s.active = ""

	return nil
}
