package core

import (
	"github.com/aikwen/qoda/internal/files"
)

// ListDirectories 查询数据根目录下 dir 指定的直属子目录。
// dir 为相对路径，"." 表示根目录。
func (c *Core) ListDirectories(dir string) ([]files.Directory, error) {
	data, err := c.getData()
	if err != nil {
		return nil, err
	}

	return files.ListDirectories(data.root, dir)
}

// ListDocuments 查询指定目录下的直属 AsciiDoc 文档。
// dir 为相对路径，返回应用 .sort 排序规则后的文档列表。
func (c *Core) ListDocuments(dir string) ([]files.Document, error) {
	data, err := c.getData()
	if err != nil {
		return nil, err
	}

	return files.ListDocuments(data.root, dir)
}

// ReadStyle 读取数据根目录下的全局 CSS 样式。
// 样式文件不存在时返回空字符串。
func (c *Core) ReadStyle() (string, error) {
	data, err := c.getData()
	if err != nil {
		return "", err
	}

	return files.ReadStyle(data.root)
}
