package runner

import (
	"os"
	"path/filepath"
	"runtime"
)

// discoverJava 查找 PATH、JAVA_HOME 和常见安装目录中的 Java。
func discoverJava() []string {
	var candidates []string

	// 从 PATH 查找 Java 可执行文件。
	for _, dir := range pathDirectories() {
		candidates = append(
			candidates,
			filepath.Join(dir, executableName("java")),
		)
	}

	// JAVA_HOME 可能没有加入 PATH。
	candidates = append(
		candidates,
		javaFromHome(os.Getenv("JAVA_HOME"))...,
	)

	for _, root := range javaInstallRoots() {
		// root 本身可能就是一个 JDK 安装目录。
		candidates = append(candidates, javaFromHome(root)...)

		// root 也可能包含多个不同版本的 JDK。
		for _, dir := range listSubdirectories(root) {
			candidates = append(candidates, javaFromHome(dir)...)
		}
	}

	return candidates
}

// javaFromHome 根据 JDK 安装目录构建 Java 可执行文件路径。
// macOS 的 JDK 可能采用 .jdk/Contents/Home 的 Bundle 结构。
func javaFromHome(home string) []string {
	if !filepath.IsAbs(home) {
		return nil
	}

	candidates := []string{
		filepath.Join(home, "bin", executableName("java")),
	}

	if runtime.GOOS == "darwin" {
		candidates = append(
			candidates,
			filepath.Join(home, "Contents", "Home", "bin", "java"),
		)
	}

	return candidates
}

// javaInstallRoots 返回当前平台常见的 JDK 安装目录。
// 只检查已知位置，不执行全盘递归搜索。
func javaInstallRoots() []string {
	var roots []string

	home, err := os.UserHomeDir()
	if err == nil {
		roots = append(
			roots,
			filepath.Join(home, ".jdks"),
			filepath.Join(home, ".sdkman", "candidates", "java"),
			filepath.Join(home, ".gradle", "jdks"),
		)
	}

	// SDKMAN 支持自定义安装位置。
	if dir := os.Getenv("SDKMAN_CANDIDATES_DIR"); dir != "" {
		roots = append(roots, filepath.Join(dir, "java"))
	}

	switch runtime.GOOS {
	case "windows":
		vendors := []string{
			"Java",
			"Microsoft",
			"Eclipse Adoptium",
			"AdoptOpenJDK",
			"Zulu",
			"Amazon Corretto",
			"BellSoft",
		}

		for _, base := range []string{
			os.Getenv("ProgramFiles"),
			os.Getenv("ProgramFiles(x86)"),
		} {
			if base == "" {
				continue
			}

			for _, vendor := range vendors {
				roots = append(
					roots,
					filepath.Join(base, vendor),
				)
			}
		}

		roots = append(roots, `C:\Java`)

	case "linux":
		roots = append(
			roots,
			"/usr/java",
			"/opt/java",
			"/usr/lib/jvm",
		)

	case "darwin":
		roots = append(
			roots,
			"/Library/Java/JavaVirtualMachines",
			"/System/Library/Java/JavaVirtualMachines",
		)

		if home != "" {
			roots = append(
				roots,
				filepath.Join(home, "Library", "Java", "JavaVirtualMachines"),
			)
		}
	}

	return roots
}
