package files

import (
	"errors"
	"io/fs"
	"os"
)

const (
	styleFilePath = "styles/index.css"
)

// ReadStyle 读取 root 下的全局 CSS 样式。
// 样式文件不存在时返回空字符串，其他读取错误正常返回。
func ReadStyle(root *os.Root) (string, error) {
	data, err := fs.ReadFile(root.FS(), styleFilePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil
		}

		return "", err
	}

	return string(data), nil
}
