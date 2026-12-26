package core

import "context"

// Render 渲染数据根目录下 path 指定的相对路径文档。
// 请求取消、超时或数据目录切换时取消等待。
// force 为 true 时跳过缓存，返回渲染后的 HTML 内容及执行错误。
func (c *Core) Render(
	ctx context.Context,
	path string,
	force bool,
) (string, error) {
	data, err := c.getData()
	if err != nil {
		return "", err
	}

	renderCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// 将数据目录的取消信号关联到当前渲染请求。
	stop := context.AfterFunc(data.ctx, cancel)
	defer stop()

	// 避免向队列提交已失效目录的请求。
	if data.ctx.Err() != nil {
		cancel()
	}

	return c.renderer.Render(
		renderCtx,
		data.root,
		path,
		force,
	)
}
