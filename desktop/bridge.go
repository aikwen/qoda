package desktop

import (
	"context"

	"github.com/aikwen/qoda/internal/core"
	"github.com/aikwen/qoda/internal/files"
)

// CoreBridge 向桌面客户端暴露 Core 的文档访问接口。
type CoreBridge struct {
	core *core.Core
}

func NewCoreBridge(c *core.Core) *CoreBridge {
	return &CoreBridge{
		core: c,
	}
}

// ListDirectories 查询指定相对路径下的直属子目录。
func (b *CoreBridge) ListDirectories(
	dir string,
) ([]files.Directory, error) {
	return b.core.ListDirectories(dir)
}

// ListDocuments 查询指定相对路径下的 AsciiDoc 文档。
func (b *CoreBridge) ListDocuments(
	dir string,
) ([]files.Document, error) {
	return b.core.ListDocuments(dir)
}

// Render 渲染指定相对路径的 AsciiDoc 文档。
// force 为 true 时跳过渲染缓存。
func (b *CoreBridge) Render(
	ctx context.Context,
	path string,
	force bool,
) (string, error) {
	return b.core.Render(ctx, path, force)
}

// ReadStyle 读取当前数据目录下的全局 CSS 样式。
func (b *CoreBridge) ReadStyle() (string, error) {
	return b.core.ReadStyle()
}
