//go:build !windows

package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

// getTargetScreen 返回主显示器。
func getTargetScreen(
	app *application.App,
) *application.Screen {
	return app.Screen.GetPrimary()
}
