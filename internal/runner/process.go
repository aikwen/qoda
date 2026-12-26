package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// RunConfig 描述可复用的代码执行配置。
// Args 为传递给用户程序的命令行参数。
// Env 为附加环境变量，格式为 KEY=VALUE。
// Timeout 为 0 时不限制执行时间。
type RunConfig struct {
	Language   string
	Executable string
	WorkDir    string
	Args       []string
	Env        []string
	Timeout    time.Duration
}

// ProcessResult 描述进程结束后的执行信息。
// 不保存标准输入及输出内容。
type ProcessResult struct {
	ExitCode int
	Duration time.Duration
}

// Process 管理一次独立的代码执行。
// 标准输出及标准错误由调用方提供的 Writer 消费。
type Process struct {
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	ctx       context.Context
	cancel    context.CancelFunc
	startedAt time.Time
}

// Start 校验执行配置并启动子进程。
// 此方法不等待进程结束，调用方必须调用 Wait 回收进程资源。
// stdout 和 stderr 可以分别收到子进程的实时输出。
func Start(
	ctx context.Context,
	config RunConfig,
	sourcePath string,
	stdout io.Writer,
	stderr io.Writer,
) (*Process, error) {
	if err := validateRunConfig(config, sourcePath); err != nil {
		return nil, err
	}

	// 每次执行前重新校验运行环境，
	// 不依赖调用方之前的校验结果。
	if _, err := Validate(ctx, config.Language, config.Executable); err != nil {
		return nil, err
	}

	args, err := buildCommandArgs(config, sourcePath)
	if err != nil {
		return nil, err
	}

	var cancel context.CancelFunc

	if config.Timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, config.Timeout)
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}

	cmd := exec.CommandContext(ctx, config.Executable, args...)

	cmd.Dir = config.WorkDir
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	// 在继承当前环境变量的基础上应用用户配置。
	// 相同名称的环境变量以后出现的值为准。
	if len(config.Env) > 0 {
		cmd.Env = append(cmd.Environ(), config.Env...)
	}

	// 防止进程结束后，遗留子进程持有输出管道，
	// 导致 Wait 长时间等待。
	cmd.WaitDelay = 2 * time.Second

	// 应用平台相关的进程启动及终止策略。
	if err := configureProcess(cmd); err != nil {
		cancel()
		return nil, err
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("create stdin pipe: %w", err)
	}

	startedAt := time.Now()

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		cancel()

		return nil, fmt.Errorf("start process: %w", err)
	}

	return &Process{
		cmd:       cmd,
		stdin:     stdin,
		ctx:       ctx,
		cancel:    cancel,
		startedAt: startedAt,
	}, nil
}

// Write 向运行中的子进程写入标准输入。
// 不自动追加换行符，由调用方决定输入内容。
func (p *Process) Write(data []byte) (int, error) {
	return p.stdin.Write(data)
}

// CloseInput 关闭标准输入管道，使子进程收到 EOF。
func (p *Process) CloseInput() error {
	return p.stdin.Close()
}

// Wait 等待进程退出及输出复制完成，并释放 Context 资源。
// 每个 Process 只允许调用一次 Wait。
// 用户程序以非零状态退出属于正常执行结果。
func (p *Process) Wait() (*ProcessResult, error) {
	defer p.cancel()

	err := p.cmd.Wait()

	result := &ProcessResult{
		ExitCode: p.cmd.ProcessState.ExitCode(),
		Duration: time.Since(p.startedAt),
	}

	// 区分主动取消、执行超时和程序自身退出。
	if ctxErr := p.ctx.Err(); ctxErr != nil {
		return result, ctxErr
	}

	if err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); ok {
			return result, nil
		}

		return result, fmt.Errorf("wait process: %w", err)
	}

	return result, nil
}

// validateRunConfig 校验执行配置、源文件及工作目录。
// 不负责运行环境的版本校验。
func validateRunConfig(config RunConfig, sourcePath string) error {
	if !filepath.IsAbs(sourcePath) {
		return fmt.Errorf("source path must be absolute: %s", sourcePath)
	}

	info, err := os.Stat(sourcePath)
	if err != nil {
		return fmt.Errorf("stat source file: %w", err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("source is not a regular file: %s", sourcePath)
	}

	if !filepath.IsAbs(config.WorkDir) {
		return fmt.Errorf(
			"working directory must be absolute: %s",
			config.WorkDir,
		)
	}

	info, err = os.Stat(config.WorkDir)
	if err != nil {
		return fmt.Errorf("stat working directory: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf(
			"invalid working directory: %s",
			config.WorkDir,
		)
	}

	if config.Timeout < 0 {
		return errors.New("timeout must not be negative")
	}

	return nil
}

// buildCommandArgs 根据语言类型构建单文件执行命令。
// 程序参数统一追加在源文件路径之后。
func buildCommandArgs(config RunConfig, sourcePath string) ([]string, error) {
	var args []string

	switch config.Language {
	case "python":
		// 禁用 Python 标准输出缓冲，
		// 保证 Console 能够及时接收输出。
		args = []string{"-u", sourcePath}

	case "java":
		// Java 11+ 支持直接运行单文件 Java 源代码。
		if !strings.EqualFold(filepath.Ext(sourcePath), ".java") {
			return nil, errors.New("java source file must have .java extension")
		}

		args = []string{sourcePath}

	default:
		return nil, fmt.Errorf(
			"unsupported language: %s",
			config.Language,
		)
	}

	return append(args, config.Args...), nil
}
