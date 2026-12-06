package main

import (
	_ "embed"

	"github.com/aikwen/qoda/internal/platform/screen"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed build/windows/icon.ico
var trayIcon []byte

func setupTray(
	app *application.App,
	window *application.WebviewWindow,
) {
	tray := app.SystemTray.New()

	tray.SetIcon(trayIcon)
	tray.SetTooltip("Qoda")

	tray.OnClick(func() {
		toggleWindow(
			app,
			window,
		)
	})

	menu := app.NewMenu()

	menu.Add("显示").OnClick(
		func(ctx *application.Context) {
			showWindow(
				app,
				window,
			)
		},
	)

	menu.Add("隐藏").OnClick(
		func(ctx *application.Context) {
			hideWindow(window)
		},
	)

	menu.AddSeparator()

	menu.Add("退出").OnClick(
		func(ctx *application.Context) {
			app.Quit()
		},
	)

	tray.SetMenu(menu)
}

func showWindow(
	app *application.App,
	window *application.WebviewWindow,
) {
	// 显示前重新读取当前屏幕环境，兼容多屏、RDP 和 DPI 变化。
	screen.PositionWindow(
		app,
		window,
	)

	window.Show()
	window.Focus()
}

func activateWindow(
	window *application.WebviewWindow,
) {
	window.Show()
	window.Focus()
}

func hideWindow(
	window *application.WebviewWindow,
) {
	window.Hide()
}

func toggleWindow(
	app *application.App,
	window *application.WebviewWindow,
) {
	if !window.IsVisible() {
		showWindow(
			app,
			window,
		)
		return
	}

	if !window.IsFocused() {
		activateWindow(window)
		return
	}

	hideWindow(window)
}
