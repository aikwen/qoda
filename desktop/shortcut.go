package desktop

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const defaultShortcut = "Ctrl+Alt+9"

// setupShortcut 在应用启动后注册全局快捷键，用于切换主窗口的显示状态。
func setupShortcut(
	app *application.App,
	window *application.WebviewWindow,
) {
	app.Event.OnApplicationEvent(
		events.Common.ApplicationStarted,
		func(e *application.ApplicationEvent) {
			err := app.GlobalShortcut.Register(
				defaultShortcut,
				func() {
					toggleWindow(app, window)
				},
			)

			if err != nil {
				log.Printf(
					"register global shortcut %q: %v",
					defaultShortcut,
					err,
				)
			}
		},
	)
}
