package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/aikwen/qoda/internal/appstate"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type FileExplorerService struct {
	app *application.App
}

func NewFileExplorerService(
	app *application.App,
) *FileExplorerService {
	return &FileExplorerService{
		app: app,
	}
}

// SelectWorkspace 打开系统目录选择器。
// 用户取消选择时返回空字符串，不视为错误。
func (s *FileExplorerService) SelectWorkspace() (
	string,
	error,
) {
	path, err := s.app.Dialog.OpenFile().
		SetTitle("选择笔记目录").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
	if err != nil {
		return "", fmt.Errorf(
			"select workspace: %w",
			err,
		)
	}

	return path, nil
}

// OpenCardFolder 在系统文件管理器中打开指定 Card 目录。
func (s *FileExplorerService) OpenCardFolder(
	cardID string,
) error {
	root := appstate.GetWorkspace()
	if root == "" {
		return fmt.Errorf(
			"workspace is not configured",
		)
	}

	if !validFileName(cardID) {
		return fmt.Errorf(
			"invalid card id: %s",
			cardID,
		)
	}

	path := filepath.Join(
		root,
		cardID,
	)

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf(
			"get card folder %q: %w",
			cardID,
			err,
		)
	}

	if !info.IsDir() {
		return fmt.Errorf(
			"card is not a directory: %s",
			cardID,
		)
	}

	if err := openFolder(path); err != nil {
		return fmt.Errorf(
			"open card folder %q: %w",
			cardID,
			err,
		)
	}

	return nil
}

// validFileName 限制参数只能表示当前目录下的单个名称，
// 避免前端传入路径逃逸 workspace。
func validFileName(name string) bool {
	if name == "" ||
		name == "." ||
		name == ".." {
		return false
	}

	return filepath.Base(name) == name
}

func openFolder(path string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command(
			"explorer",
			path,
		).Start()

	case "darwin":
		return exec.Command(
			"open",
			path,
		).Start()

	case "linux":
		return exec.Command(
			"xdg-open",
			path,
		).Start()

	default:
		return fmt.Errorf(
			"unsupported platform: %s",
			runtime.GOOS,
		)
	}
}
