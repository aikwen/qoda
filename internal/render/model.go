package render

import (
	"context"
	"os"
)

// job 表示一次文档渲染任务。
type job struct {
	ctx    context.Context
	root   *os.Root
	path   string
	force  bool
	result chan result
}

// result 表示文档渲染结果。
type result struct {
	html string
	err  error
}
