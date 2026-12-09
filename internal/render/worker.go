package render

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type worker struct {
	ctx   context.Context
	cache *renderCache
	ruby  *rubyProcess
}

// work 串行消费 Scheduler 派发的渲染任务。
func (s *Service) work() {
	w := &worker{
		ctx:   s.ctx,
		cache: newRenderCache(),
	}

	defer w.close()

	for j := range s.workCh {
		result := w.render(j.task)

		j.resultCh <- result
		close(j.resultCh)
	}
}

// render 执行单次渲染任务。
func (w *worker) render(task Task) Result {
	info, err := os.Stat(task.Path)
	if err != nil {
		return Result{
			Err: fmt.Errorf("stat note: %w", err),
		}
	}

	if info.IsDir() {
		return Result{
			Err: fmt.Errorf("not a file: %s", task.Path),
		}
	}

	// 查询缓存。
	if html, cached := w.cache.get(task.Path, info); cached {
		return Result{
			HTML: html,
		}
	}

	// 缓存未命中，读取最新的文档源码。
	data, err := os.ReadFile(task.Path)
	if err != nil {
		return Result{
			Err: fmt.Errorf("read note: %w", err),
		}
	}

	source := string(data)
	baseDir := filepath.Dir(task.Path)

	// 执行 AsciiDoc 编译。
	html, err := w.convertAsciiDoc(source, baseDir)
	if err != nil {
		title := strings.TrimSuffix(
			filepath.Base(task.Path),
			filepath.Ext(task.Path),
		)

		return Result{
			HTML: renderFallback(title, source, err),
		}
	}

	// 仅缓存成功编译的 HTML。
	w.cache.put(task.Path, info, html)

	return Result{
		HTML: html,
	}
}

// convertAsciiDoc 使用常驻 Ruby 子进程编译 AsciiDoc。
func (w *worker) convertAsciiDoc(
	source string,
	baseDir string,
) (string, error) {
	start := time.Now()

	// 懒加载 Ruby 子进程。
	if w.ruby == nil {
		process, err := startRuby(w.ctx)
		if err != nil {
			return "", err
		}

		w.ruby = process
	}

	response, err := w.ruby.convert(source, baseDir)
	if err != nil {
		// IPC 通信失败，销毁当前子进程。
		w.close()
		return "", err
	}

	// 编译失败，但 Ruby 子进程仍然可用。
	if response.Error != "" {
		return "", fmt.Errorf(
			"asciidoctor failed: %s",
			response.Error,
		)
	}

	log.Printf(
		"asciidoctor rendered in %s",
		time.Since(start),
	)

	return response.HTML, nil
}

// close 关闭当前 Ruby 子进程。
func (w *worker) close() {
	if w.ruby != nil {
		w.ruby.close()
		w.ruby = nil
	}
}
