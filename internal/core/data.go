package core

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// dataState 管理当前数据根目录及其生命周期。
type dataState struct {
	root   *os.Root
	ctx    context.Context
	cancel context.CancelFunc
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
