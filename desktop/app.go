package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

// Run 初始化桌面应用并启动事件循环。
func Run() error {
	app := application.New(application.Options{
		Name:        "Qoda",
		Description: "AsciiDoc Reader",

		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	window := newWindow(app)

	setupTray(app, window)
	setupShortcut(app, window)

	return app.Run()
}
