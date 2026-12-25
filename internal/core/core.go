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

var ErrClosed = errors.New("core is closed")

// Core 管理数据根目录及渲染服务的生命周期，提供统一的文档访问接口。
type Core struct {
	mu       sync.RWMutex
	root     *os.Root
	renderer *render.Service
}

// New 根据 dataPath 初始化 Core。
// opts 用于覆盖 Render Service 的默认配置。
func New(dataPath string, opts ...render.Option) (*Core, error) {
	root, err := openDataRoot(dataPath)
	if err != nil {
		return nil, err
	}

	renderer, err := render.New(opts...)
	if err != nil {
		_ = root.Close()
		return nil, fmt.Errorf("initialize renderer: %w", err)
	}

	return &Core{
		root:     root,
		renderer: renderer,
	}, nil
}

// DataPath 返回当前数据根目录的绝对路径。
func (c *Core) DataPath() (string, error) {
	root, err := c.getRoot()
	if err != nil {
		return "", err
	}

	return root.Name(), nil
}

// SetDataPath 切换当前数据根目录。
// 新目录打开失败时保留原目录，不重启渲染服务或清空缓存。
// 切换后尚未完成文件读取的旧请求可能返回错误。
func (c *Core) SetDataPath(dataPath string) error {
	root, err := openDataRoot(dataPath)
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.root == nil {
		_ = root.Close()
		return ErrClosed
	}

	oldRoot := c.root
	c.root = root

	if err := oldRoot.Close(); err != nil {
		log.Printf("close previous data root: %v", err)
	}

	return nil
}

// ListDirectories 查询数据根目录下 dir 指定的直属子目录。
// dir 为相对路径，"." 表示根目录。
func (c *Core) ListDirectories(dir string) ([]Directory, error) {
	root, err := c.getRoot()
	if err != nil {
		return nil, err
	}

	return listDirectories(root, dir)
}

// ListDocuments 查询指定目录下的直属 AsciiDoc 文档。
// dir 为相对路径，返回应用 .sort 排序规则后的文档列表。
func (c *Core) ListDocuments(dir string) ([]Document, error) {
	root, err := c.getRoot()
	if err != nil {
		return nil, err
	}

	return listDocuments(root, dir)
}

// ReadStyle 读取数据根目录下的全局 CSS 样式。
// 样式文件不存在时返回空字符串。
func (c *Core) ReadStyle() (string, error) {
	root, err := c.getRoot()
	if err != nil {
		return "", err
	}

	return readStyle(root)
}

// Render 渲染数据根目录下 path 指定的相对路径文档。
// ctx 控制请求取消及超时，force 为 true 时跳过缓存。
// 返回渲染后的 HTML 内容及执行错误。
func (c *Core) Render(
	ctx context.Context,
	path string,
	force bool,
) (string, error) {
	root, err := c.getRoot()
	if err != nil {
		return "", err
	}

	return c.renderer.Render(ctx, root, path, force)
}

// Close 关闭渲染服务及数据根目录，等待后台渲染资源释放。
// 允许重复调用。
func (c *Core) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.root == nil {
		return nil
	}

	c.renderer.Close()

	root := c.root
	c.root = nil

	return root.Close()
}

// getRoot 获取当前数据根目录。
// 返回的 Root 可能因目录切换或 Core 关闭而失效。
func (c *Core) getRoot() (*os.Root, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.root == nil {
		return nil, ErrClosed
	}

	return c.root, nil
}

// openDataRoot 将数据目录标准化为绝对路径并打开 Root。
func openDataRoot(dataPath string) (*os.Root, error) {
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

	return root, nil
}
