package core

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/aikwen/qoda/internal/render"
)

var (
	ErrClosed = errors.New("core is closed")
	ErrNoData = errors.New("data directory is not configured")
)

// dataState 管理当前数据根目录及其生命周期。
type dataState struct {
	root   *os.Root
	ctx    context.Context
	cancel context.CancelFunc
}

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

// DataPath 返回当前数据根目录的绝对路径。
func (c *Core) DataPath() (string, error) {
	data, err := c.getData()
	if err != nil {
		return "", err
	}

	return data.root.Name(), nil
}

// SetDataPath 设置、切换或清除当前数据根目录。
// dataPath 为空时释放当前数据目录，恢复未配置状态。
// 新目录打开失败时保留原目录。
// 目录切换时取消旧目录关联的渲染请求，不重启渲染服务或清空缓存。
func (c *Core) SetDataPath(dataPath string) error {
	var data *dataState

	if dataPath != "" {
		state, err := openDataState(dataPath)
		if err != nil {
			return err
		}

		data = state
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		if data != nil {
			_ = data.close()
		}

		return ErrClosed
	}

	oldData := c.data
	c.data = data

	if oldData != nil {
		if err := oldData.close(); err != nil {
			log.Printf(
				"close previous data root: %v",
				err,
			)
		}
	}

	return nil
}

// ListDirectories 查询数据根目录下 dir 指定的直属子目录。
// dir 为相对路径，"." 表示根目录。
func (c *Core) ListDirectories(dir string) ([]Directory, error) {
	data, err := c.getData()
	if err != nil {
		return nil, err
	}

	return listDirectories(data.root, dir)
}

// ListDocuments 查询指定目录下的直属 AsciiDoc 文档。
// dir 为相对路径，返回应用 .sort 排序规则后的文档列表。
func (c *Core) ListDocuments(dir string) ([]Document, error) {
	data, err := c.getData()
	if err != nil {
		return nil, err
	}

	return listDocuments(data.root, dir)
}

// ReadStyle 读取数据根目录下的全局 CSS 样式。
// 样式文件不存在时返回空字符串。
func (c *Core) ReadStyle() (string, error) {
	data, err := c.getData()
	if err != nil {
		return "", err
	}

	return readStyle(data.root)
}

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

// getData 获取当前数据目录及其生命周期状态。
// 返回的 dataState 可能因目录切换或 Core 关闭而失效。
func (c *Core) getData() (*dataState, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil, ErrClosed
	}

	if c.data == nil {
		return nil, ErrNoData
	}

	return c.data, nil
}

// openDataState 打开指定数据根目录并初始化其 Context。
func openDataState(dataPath string) (*dataState, error) {
	if dataPath == "" {
		return nil, errors.New("data path is empty")
	}

	absolutePath, err := filepath.Abs(dataPath)
	if err != nil {
		return nil, fmt.Errorf("resolve data path: %w", err)
	}

	root, err := os.OpenRoot(absolutePath)
	if err != nil {
		return nil, fmt.Errorf("open data root: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &dataState{
		root:   root,
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

// close 取消当前数据目录关联的请求并关闭 Root。
func (d *dataState) close() error {
	d.cancel()
	return d.root.Close()
}
