package runner

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// 匹配 python、python3、python3.12 等解释器名称。
// 不匹配 pythonw、python-config 等辅助程序。
var pythonNamePattern = regexp.MustCompile(
	`(?i)^python(3(\.[0-9]+)?)?(\.exe)?$`,
)

// discoverPython 合并不同来源的 Python 解释器候选路径。
func discoverPython() []string {
	var candidates []string

	directories := pathDirectories()

	switch runtime.GOOS {
	case "linux":
		directories = append(
			directories,
			"/usr/bin",
			"/usr/local/bin",
		)

	case "darwin":
		directories = append(
			directories,
			"/usr/bin",
			"/usr/local/bin",
			"/opt/homebrew/bin",
		)
	}

	for _, dir := range directories {
		candidates = append(candidates, scanPythonDirectory(dir)...)
	}

	candidates = append(candidates, discoverPythonInstallations()...)
	candidates = append(candidates, discoverPythonVirtualEnvs()...)
	candidates = append(candidates, discoverCondaPythons()...)

	return candidates
}

// scanPythonDirectory 查找指定目录下符合命名规则的 Python 文件。
func scanPythonDirectory(dir string) []string {
	if !filepath.IsAbs(dir) {
		return nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var candidates []string

	for _, entry := range entries {
		if pythonNamePattern.MatchString(entry.Name()) {
			candidates = append(
				candidates,
				filepath.Join(dir, entry.Name()),
			)
		}
	}

	return candidates
}

// pythonFromHome 根据 Python 安装目录或虚拟环境目录
// 构建对应平台下可能的解释器路径。
func pythonFromHome(home string) []string {
	if !filepath.IsAbs(home) {
		return nil
	}

	if runtime.GOOS == "windows" {
		return []string{
			filepath.Join(home, "python.exe"),
			filepath.Join(home, "Scripts", "python.exe"),
		}
	}

	return scanPythonDirectory(filepath.Join(home, "bin"))
}

// discoverPythonInstallations 搜索各平台常见的 Python 安装位置。
func discoverPythonInstallations() []string {
	var roots []string

	switch runtime.GOOS {
	case "windows":
		roots = []string{
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Python"),
			os.Getenv("ProgramFiles"),
			os.Getenv("ProgramFiles(x86)"),
			`C:\`,
		}

	case "darwin":
		roots = []string{
			"/Library/Frameworks/Python.framework/Versions",
			"/System/Library/Frameworks/Python.framework/Versions",
		}
	}

	var candidates []string

	for _, root := range roots {
		for _, dir := range listSubdirectories(root) {
			// Windows 目录中只检查以 Python 开头的安装目录。
			if runtime.GOOS == "windows" &&
				!strings.HasPrefix(
					strings.ToLower(filepath.Base(dir)),
					"python",
				) {
				continue
			}

			candidates = append(candidates, pythonFromHome(dir)...)
		}
	}

	return candidates
}

// discoverPythonVirtualEnvs 发现 pyenv 和 virtualenvwrapper
// 管理的虚拟环境。
func discoverPythonVirtualEnvs() []string {
	home, _ := os.UserHomeDir()

	pyenvRoot := os.Getenv("PYENV_ROOT")
	if pyenvRoot == "" {
		pyenvRoot = filepath.Join(home, ".pyenv")
	}

	virtualenvRoot := os.Getenv("WORKON_HOME")
	if virtualenvRoot == "" {
		virtualenvRoot = filepath.Join(home, ".virtualenvs")
	}

	roots := []string{
		filepath.Join(pyenvRoot, "versions"),
		virtualenvRoot,
	}

	var candidates []string

	for _, root := range roots {
		for _, dir := range listSubdirectories(root) {
			candidates = append(candidates, pythonFromHome(dir)...)
		}
	}

	return candidates
}

// discoverCondaPythons 发现 Conda 基础环境及独立虚拟环境。
// 优先利用 Conda 维护的环境路径记录，再检查常见安装位置。
func discoverCondaPythons() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	var candidates []string

	// Conda 在用户目录下维护已知环境的路径记录。
	data, err := os.ReadFile(
		filepath.Join(home, ".conda", "environments.txt"),
	)

	if err == nil {
		for line := range strings.SplitSeq(string(data), "\n") {
			envPath := strings.TrimSpace(line)

			candidates = append(
				candidates,
				pythonFromHome(envPath)...,
			)
		}
	}

	roots := []string{
		filepath.Join(home, "miniconda3"),
		filepath.Join(home, "anaconda3"),
		filepath.Join(home, "miniforge3"),
		filepath.Join(home, "mambaforge"),
	}

	if runtime.GOOS == "windows" {
		roots = append(
			roots,
			filepath.Join(os.Getenv("ProgramData"), "miniconda3"),
			filepath.Join(os.Getenv("ProgramData"), "anaconda3"),
		)
	}

	// 当前已激活的 Conda 环境。
	candidates = append(
		candidates,
		pythonFromHome(os.Getenv("CONDA_PREFIX"))...,
	)

	for _, root := range roots {
		// Conda 基础环境。
		candidates = append(candidates, pythonFromHome(root)...)

		// Conda 管理的独立环境。
		for _, env := range listSubdirectories(
			filepath.Join(root, "envs"),
		) {
			candidates = append(candidates, pythonFromHome(env)...)
		}
	}

	return candidates
}
