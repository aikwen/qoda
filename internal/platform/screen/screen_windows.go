//go:build windows

package screen

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// getTargetScreen 在 Windows 上跟随当前鼠标所在屏幕。
// GetCursorPos 返回物理屏幕坐标，可直接交给 ScreenManager 匹配显示器。
func getTargetScreen(
	app *application.App,
) *application.Screen {
	x, y, ok := w32.GetCursorPos()
	if !ok {
		return app.Screen.GetPrimary()
	}

	target := app.Screen.ScreenNearestPhysicalPoint(
		application.Point{
			X: x,
			Y: y,
		},
	)

	if target == nil {
		return app.Screen.GetPrimary()
	}

	return target
}
