package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

// newWindow 创建初始隐藏的主窗口。
func newWindow(
	app *application.App,
) *application.WebviewWindow {
	return app.Window.NewWithOptions(
		application.WebviewWindowOptions{
			Name:   "main",
			Title:  "Qoda",
			Width:  1000,
			Height: 800,

			Frameless:     true,
			DisableResize: true,
			HideOnEscape:  true,
			Hidden:        true,

			BackgroundColour: application.NewRGB(
				245, 245, 246,
			),

			URL: "/",

			Windows: application.WindowsWindow{
				HiddenOnTaskbar: true,
			},
		},
	)
}

// showWindow 将窗口定位到目标显示器并获取焦点。
func showWindow(
	app *application.App,
	window *application.WebviewWindow,
) {
	positionWindow(app, window)
	window.Show()
	window.Focus()
}

// hideWindow 隐藏窗口，不销毁 WebView。
func hideWindow(window *application.WebviewWindow) {
	window.Hide()
}

// toggleWindow 根据窗口的可见状态和焦点切换窗口。
func toggleWindow(
	app *application.App,
	window *application.WebviewWindow,
) {
	if !window.IsVisible() {
		showWindow(app, window)
		return
	}

	if !window.IsFocused() {
		window.Focus()
		return
	}

	hideWindow(window)
}
