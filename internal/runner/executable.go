package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Discover 查找本机指定语言的运行环境。
// 返回去重后的可执行文件绝对路径，不执行版本校验。
func Discover(language string) ([]string, error) {
	var candidates []string

	switch language {
	case "python":
		candidates = discoverPython()
	case "java":
		candidates = discoverJava()
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}

	return filterExecutables(candidates), nil
}

// executableName 根据当前操作系统补充可执行文件后缀。
func executableName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// pathDirectories 获取 PATH 中的绝对目录。
// 忽略空路径和相对路径，避免隐式搜索当前工作目录。
func pathDirectories() []string {
	var directories []string

	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.IsAbs(dir) {
			directories = append(directories, dir)
		}
	}

	return directories
}

// listSubdirectories 枚举指定目录的直属子目录，不递归扫描。
// 目录不存在或无法访问时直接跳过。
func listSubdirectories(root string) []string {
	if !filepath.IsAbs(root) {
		return nil
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}

	var directories []string

	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())

		// 使用 Stat 而不是 DirEntry.IsDir，
		// 以支持指向目录的符号链接。
		info, err := os.Stat(path)
		if err == nil && info.IsDir() {
			directories = append(directories, path)
		}
	}

	return directories
}

// isExecutable 检查候选文件是否满足基本的可执行条件。
// 此处不保证文件确实属于指定语言的运行环境。
func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}

	if runtime.GOOS != "windows" {
		return info.Mode().Perm()&0111 != 0
	}

	return true
}

// filterExecutables 过滤无效路径并去重。
// 保留首次发现的顺序，不解析符号链接，避免合并不同虚拟环境。
func filterExecutables(candidates []string) []string {
	result := make([]string, 0, len(candidates))
	seen := make(map[string]struct{})

	for _, path := range candidates {
		if !filepath.IsAbs(path) {
			continue
		}

		path = filepath.Clean(path)

		key := path
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}

		if _, exists := seen[key]; exists {
			continue
		}

		if !isExecutable(path) {
			continue
		}

		seen[key] = struct{}{}
		result = append(result, path)
	}

	return result
}
