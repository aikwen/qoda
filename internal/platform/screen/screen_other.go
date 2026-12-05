//go:build !windows

package screen

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// macOS 和 Linux 暂时固定使用主屏幕。
// 后续如果需要跟随鼠标，只需要替换当前平台实现。
func getTargetScreen(
	app *application.App,
) *application.Screen {
	return app.Screen.GetPrimary()
}
