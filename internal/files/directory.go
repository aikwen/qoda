package files

import (
	"io/fs"
	"os"
	"path"
	"strings"
)

type Directory struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// ListDirectories 查询 root 下 dir 指定的相对目录，返回按名称排序的直属子目录。
// dir 为 "." 时查询根目录，不递归扫描。
// 忽略以 "." 开头的目录及根目录下的 styles 保留目录。
// 返回的 Path 均相对于 root，并统一使用 "/" 作为路径分隔符。
func ListDirectories(root *os.Root, dir string) ([]Directory, error) {
	entries, err := fs.ReadDir(root.FS(), dir)
	if err != nil {
		return nil, err
	}

	directories := make([]Directory, 0, len(entries))

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()

		if strings.HasPrefix(name, ".") {
			continue
		}

		// 根目录下的 styles 为保留目录。
		if dir == "." && name == "styles" {
			continue
		}

		directories = append(directories, Directory{
			Name: name,
			Path: path.Join(dir, name),
		})
	}

	return directories, nil
}
