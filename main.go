package main

import (
	"embed"
	"log"

	"github.com/aikwen/qoda/internal/render"
	"github.com/aikwen/qoda/internal/workspace"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	configService, err := NewConfigService()
	if err != nil {
		log.Fatal(err)
	}

	renderService := render.New()
	defer renderService.Close()

	workspaceService := workspace.NewService(renderService)

	app := application.New(application.Options{
		Name:        "Qoda",
		Description: "A lightweight local knowledge browser.",
		Services: []application.Service{
			application.NewService(configService),
			application.NewService(workspaceService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	// 添加资源管理器相关的功能
	fileExplorerService :=
		NewFileExplorerService(app)

	app.RegisterService(
		application.NewService(
			fileExplorerService,
		),
	)

	window := app.Window.NewWithOptions(
		application.WebviewWindowOptions{
			Name:  "main",
			Title: "Qoda",

			// 窗口首次创建时使用临时尺寸，
			// 每次显示前都会根据目标屏幕重新计算。
			Width:  1000,
			Height: 700,

			Frameless:     true,
			DisableResize: true,
			HideOnEscape:  true,
			Hidden:        true,

			BackgroundColour: application.NewRGB(
				245,
				245,
				246,
			),

			URL: "/",

			Windows: application.WindowsWindow{
				ExStyle: w32.WS_EX_TOOLWINDOW |
					w32.WS_EX_NOREDIRECTIONBITMAP,
			},
		},
	)

	shortcutService := NewShortcutService(
		app,
		func() {
			toggleWindow(
				app,
				window,
			)
		},
	)

	shortcutConfigService :=
		NewShortcutConfigService(
			shortcutService,
			configService,
		)

	app.RegisterService(
		application.NewService(
			shortcutConfigService,
		),
	)

	app.Event.OnApplicationEvent(
		events.Common.ApplicationStarted,
		func(e *application.ApplicationEvent) {
			config := configService.GetConfig()

			if err := shortcutService.Init(
				config.Shortcut,
			); err != nil {
				log.Printf(
					"initialize global shortcut: %v",
					err,
				)
			}
		},
	)

	setupTray(
		app,
		window,
	)

	if err := app.Run(); err != nil {
		log.Printf("run application: %v", err)
	}
}
