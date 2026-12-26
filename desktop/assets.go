package desktop

import "embed"

//go:embed all:frontend/dist
var assets embed.FS

//go:embed assets/windows/icon.ico
var trayIcon []byte
