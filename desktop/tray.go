package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

// setupTray 初始化系统托盘及菜单。
func setupTray(
	app *application.App,
	window *application.WebviewWindow,
) {
	tray := app.SystemTray.New()

	tray.SetIcon(trayIcon)
	tray.SetTooltip("Qoda")

	tray.OnClick(func() {
		toggleWindow(app, window)
	})

	menu := app.NewMenu()

	menu.Add("显示").OnClick(func(ctx *application.Context) {
		showWindow(app, window)
	})

	menu.Add("隐藏").OnClick(func(ctx *application.Context) {
		hideWindow(window)
	})

	menu.AddSeparator()

	menu.Add("退出").OnClick(func(ctx *application.Context) {
		app.Quit()
	})

	tray.SetMenu(menu)
}
