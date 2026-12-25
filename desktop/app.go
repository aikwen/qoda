package desktop

import (
	"log"

	"github.com/aikwen/qoda/internal/core"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// desktopState 管理桌面应用的运行时组件。
type desktopState struct {
	config   *ConfigStore
	core     *core.Core
	shortcut *ShortcutService
}

// Run 初始化桌面应用并启动事件循环。
func Run() error {
	config, err := NewConfigStore()
	if err != nil {
		return err
	}

	cfg := config.Get()

	reader, err := core.New("")
	if err != nil {
		return err
	}

	defer func() {
		if err := reader.Close(); err != nil {
			log.Printf("close core: %v", err)
		}
	}()

	// 恢复数据目录，失败时保留未配置状态。
	if cfg.Workspace != "" {
		if err := reader.SetDataPath(cfg.Workspace); err != nil {
			log.Printf("initialize data directory: %v", err)
		}
	}

	app := application.New(application.Options{
		Name:        "Qoda",
		Description: "AsciiDoc Reader",

		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	window := newWindow(app)

	setupTray(app, window)

	state := &desktopState{
		config: config,
		core:   reader,
		shortcut: setupShortcut(
			app,
			window,
			cfg.Shortcut,
		),
	}

	app.RegisterService(
		application.NewService(
			NewCoreBridge(state.core),
		),
	)

	app.RegisterService(
		application.NewService(
			NewSettingsService(app, state),
		),
	)

	return app.Run()
}
