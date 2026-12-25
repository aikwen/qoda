package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

const (
	windowWidthRatio  = 0.70
	windowHeightRatio = 0.85
)

// positionWindow 将窗口调整到目标显示器工作区域的中央。
func positionWindow(
	app *application.App,
	window *application.WebviewWindow,
) {
	target := getTargetScreen(app)
	if target == nil {
		app.Logger.Error("target screen not found")
		return
	}

	area := target.WorkArea

	width := int(float64(area.Width) * windowWidthRatio)
	height := int(float64(area.Height) * windowHeightRatio)

	x := area.X + (area.Width-width)/2
	y := area.Y + (area.Height-height)/2

	window.SetSize(width, height)
	window.SetPosition(x, y)
}
