package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const createNoWindow = 0x08000000

// configureProcess 配置 Windows 子进程的启动及终止行为。
func configureProcess(cmd *exec.Cmd) error {
	hideConsoleWindow(cmd)

	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}

		return killProcessTree(cmd.Process)
	}

	return nil
}

// killProcessTree 使用 Windows 的 taskkill 终止进程树。
// 当递归终止失败时，降级为仅终止主进程。
func killProcessTree(process *os.Process) error {
	// 父 Context 此时已经取消，因此使用独立的 Context
	// 执行进程终止命令。
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	// 使用系统目录下的 taskkill.exe，
	// 避免从 PATH 中加载同名程序。
	taskkill := filepath.Join(
		os.Getenv("SystemRoot"),
		"System32",
		"taskkill.exe",
	)

	var treeErr error

	if filepath.IsAbs(taskkill) {
		cmd := exec.CommandContext(
			ctx,
			taskkill,
			"/F",
			"/PID",
			strconv.Itoa(process.Pid),
			"/T",
		)

		hideConsoleWindow(cmd)

		output, err := cmd.CombinedOutput()
		if err == nil {
			return nil
		}

		treeErr = fmt.Errorf(
			"kill process tree: %w: %s",
			err,
			output,
		)
	} else {
		treeErr = errors.New("cannot resolve taskkill.exe path")
	}

	// 与 IDEA 的降级思路类似，
	// 至少尝试保证直接启动的进程能够被终止。
	err := process.Kill()

	if err == nil || errors.Is(err, os.ErrProcessDone) {
		return err
	}

	return errors.Join(treeErr, err)
}

// hideConsoleWindow 隐藏 Windows 子进程的控制台窗口。
// 保留调用方已经设置的其他进程属性。
func hideConsoleWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}

	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= createNoWindow
}
