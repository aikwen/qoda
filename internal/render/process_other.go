//go:build !windows

package render

import "os/exec"

func configureCommand(cmd *exec.Cmd) {}
