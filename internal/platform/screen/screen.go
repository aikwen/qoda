package screen

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	windowGap   = 12
	windowRatio = 0.75
)

// PositionWindow 将窗口重新定位到当前目标屏幕右侧。
// 目标屏幕由平台实现决定：Windows 跟随鼠标，其它平台暂时使用主屏。
func PositionWindow(
	app *application.App,
	window *application.WebviewWindow,
) {
	target := getTargetScreen(app)
	if target == nil {
		app.Logger.Error("target screen not found")
		return
	}

	workArea := target.WorkArea

	width := int(
		float64(workArea.Width) *
			windowRatio,
	)

	height :=
		workArea.Height -
			windowGap*2

	x :=
		workArea.X +
			workArea.Width -
			width -
			windowGap

	y :=
		workArea.Y +
			windowGap

	window.SetSize(
		width,
		height,
	)

	window.SetPosition(
		x,
		y,
	)
}
