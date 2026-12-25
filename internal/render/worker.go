package render

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// work 串行消费任务队列，并在服务退出时释放 Ruby 进程资源。
func (s *Service) work() {
	defer s.closeRuby()

	for {
		select {
		case <-s.ctx.Done():
			return

		case j := <-s.queue:
			if s.ctx.Err() != nil {
				return
			}

			if err := j.ctx.Err(); err != nil {
				j.result <- result{err: err}
				continue
			}

			j.result <- s.render(j.root, j.path, j.force)
		}
	}
}

// render 渲染 root 下 path 指定的相对路径文档。
// 使用绝对路径作为缓存标识，force 为 true 时跳过缓存。
// 返回包含 HTML 内容或执行错误的渲染结果。
func (s *Service) render(
	root *os.Root,
	path string,
	force bool,
) result {
	// 仅允许小写 .adoc 扩展名。
	if filepath.Ext(path) != ".adoc" {
		return result{
			err: fmt.Errorf("invalid document extension: %s", path),
		}
	}

	// 获取文件元数据，用于类型检查和缓存校验。
	info, err := fs.Stat(root.FS(), path)
	if err != nil {
		return result{
			err: fmt.Errorf("stat document: %w", err),
		}
	}

	// 排除目录、命名管道等特殊文件。
	if !info.Mode().IsRegular() {
		return result{
			err: fmt.Errorf("not a regular file: %s", path),
		}
	}

	// 构造绝对路径，避免不同根目录下的缓存冲突。
	absolutePath := filepath.Join(
		root.Name(),
		filepath.FromSlash(path),
	)

	// 非强制刷新时优先使用有效缓存。
	if !force {
		if html, cached := s.cache.get(absolutePath, info); cached {
			return result{html: html}
		}
	}

	// 在 root 的访问范围内读取文档源码。
	data, err := fs.ReadFile(root.FS(), path)
	if err != nil {
		return result{
			err: fmt.Errorf("read document: %w", err),
		}
	}

	source := string(data)
	baseDir := filepath.Dir(absolutePath)

	// 调用 Ruby 子进程编译文档，失败时返回降级 HTML。
	html, err := s.convertAsciiDoc(source, baseDir)
	if err != nil {
		title := strings.TrimSuffix(
			filepath.Base(path),
			".adoc",
		)

		return result{
			html: renderFallback(title, source, err),
		}
	}

	// 仅缓存成功编译的结果。
	s.cache.put(absolutePath, info, html)

	return result{html: html}
}

// convertAsciiDoc 使用常驻 Ruby 子进程编译 AsciiDoc。
// Ruby 进程尚未启动时，按需创建进程并建立通信管道。
// IPC 通信失败时关闭当前进程，下一次渲染时重新启动。
// 文档编译失败时仅返回错误，保留 Ruby 进程。
func (s *Service) convertAsciiDoc(
	source string,
	baseDir string,
) (string, error) {
	start := time.Now()

	if s.ruby == nil {
		process, err := startRuby(s.ctx)
		if err != nil {
			return "", err
		}

		s.ruby = process
	}

	response, err := s.ruby.convert(source, baseDir)
	if err != nil {
		s.closeRuby()
		return "", err
	}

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

// closeRuby 关闭当前 Ruby 子进程并释放相关资源。
func (s *Service) closeRuby() {
	if s.ruby != nil {
		s.ruby.close()
		s.ruby = nil
	}
}
