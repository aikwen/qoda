package runner

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const runtimeValidationTimeout = 5 * time.Second

// ExecutableInfo 描述从运行环境中获取的元信息。
type ExecutableInfo struct {
	Version string `json:"version"`
}

// Validate 校验指定语言的运行环境，并返回其元信息。
// runtimePath 必须为可执行文件的绝对路径。
// 版本查询支持调用方取消，并限制最大执行时间。
func Validate(
	ctx context.Context,
	language string,
	runtimePath string,
) (*ExecutableInfo, error) {
	var args []string

	switch language {
	case "python":
		args = []string{"--version"}
	case "java":
		args = []string{"-version"}
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}

	if !filepath.IsAbs(runtimePath) {
		return nil, fmt.Errorf(
			"runtime path must be absolute: %s",
			runtimePath,
		)
	}

	if !isExecutable(runtimePath) {
		return nil, fmt.Errorf(
			"runtime is not executable: %s",
			runtimePath,
		)
	}

	// 防止异常的运行环境导致版本查询长时间阻塞。
	ctx, cancel := context.WithTimeout(ctx, runtimeValidationTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, runtimePath, args...)

	// 避免运行环境校验时弹出额外的控制台窗口。
	hideConsoleWindow(cmd)

	// 限制进程退出后等待输出管道关闭的时间，
	// 避免其他子进程持有管道导致调用无法返回。
	cmd.WaitDelay = time.Second

	// 部分 Java 版本通过 stderr 输出版本信息，
	// 因此需要同时读取 stdout 和 stderr。
	output, err := cmd.CombinedOutput()

	if ctx.Err() != nil {
		return nil, fmt.Errorf(
			"runtime validation: %w",
			ctx.Err(),
		)
	}

	if err != nil {
		return nil, fmt.Errorf(
			"query runtime version: %w",
			err,
		)
	}

	version := parseRuntimeVersion(language, string(output))
	if version == "" {
		return nil, fmt.Errorf(
			"unrecognized %s version output: %q",
			language,
			strings.TrimSpace(string(output)),
		)
	}

	return &ExecutableInfo{
		Version: version,
	}, nil
}

// parseRuntimeVersion 从运行环境的输出中提取版本号。
// 忽略警告信息及其他无关输出，兼容不同版本的输出格式。
func parseRuntimeVersion(language, output string) string {
	for line := range strings.SplitSeq(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		var version string

		switch language {
		case "python":
			if fields[0] == "Python" {
				version = fields[1]
			}

		case "java":
			if fields[0] != "java" && fields[0] != "openjdk" {
				continue
			}

			// 兼容 java version "21.0.5"
			// 以及 openjdk 21.0.5 等格式。
			if fields[1] == "version" {
				if len(fields) >= 3 {
					version = fields[2]
				}
			} else {
				version = fields[1]
			}
		}

		version = strings.Trim(version, `"`)

		// 版本号必须以数字开头，排除非版本信息。
		if version != "" && version[0] >= '0' && version[0] <= '9' {
			return version
		}
	}

	return ""
}
