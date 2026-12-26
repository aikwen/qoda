package core

import (
	"errors"
	"fmt"
	"sync"

	"github.com/aikwen/qoda/internal/render"
)

var (
	ErrClosed = errors.New("core is closed")
	ErrNoData = errors.New("data directory is not configured")
)

// Core 管理数据根目录及渲染服务，提供统一的文档访问接口。
type Core struct {
	mu       sync.RWMutex
	data     *dataState
	renderer *render.Service
	closed   bool
}

// New 初始化 Core 及渲染服务。
// dataPath 为空时不打开数据目录，后续可通过 SetDataPath 设置。
// opts 用于覆盖 Render Service 的默认配置。
func New(dataPath string, opts ...render.Option) (*Core, error) {
	var data *dataState

	if dataPath != "" {
		state, err := openDataState(dataPath)
		if err != nil {
			return nil, err
		}

		data = state
	}

	renderer, err := render.New(opts...)
	if err != nil {
		if data != nil {
			_ = data.close()
		}

		return nil, fmt.Errorf(
			"initialize renderer: %w", err,
		)
	}

	return &Core{
		data:     data,
		renderer: renderer,
	}, nil
}

// Close 关闭 Core，取消当前目录关联的渲染请求，
// 等待渲染服务退出后释放数据根目录，允许重复调用。
func (c *Core) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}

	c.closed = true

	data := c.data
	c.data = nil

	if data != nil {
		data.cancel()
	}

	c.renderer.Close()

	if data != nil {
		return data.root.Close()
	}

	return nil
}
