//go:build windows

package desktop

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// getTargetScreen 返回鼠标所在的显示器，获取失败时返回主显示器。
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
