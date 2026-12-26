//go:build !windows

package runner

import (
	"fmt"
	"os/exec"
	"runtime"
)

// configureProcess 暂未实现非 Windows 平台的进程管理。
func configureProcess(_ *exec.Cmd) error {
	return fmt.Errorf(
		"runner execution is not supported on %s",
		runtime.GOOS,
	)
}
