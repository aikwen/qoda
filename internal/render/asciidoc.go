package render

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"os/exec"
	"time"
)

//go:embed fallback.html
var fallbackTemplate string

type fallbackData struct {
	Title   string
	Message string
	Source  string
}

// AsciiDoc 将源码转换为可直接嵌入页面的 HTML。
// 转换器不可用或转换失败时返回 fallback HTML，保证 Note 仍然可读。
func AsciiDoc(
	title string,
	source string,
	baseDir string,
) string {
	html, err := convertAsciiDoc(
		source,
		baseDir,
	)
	if err == nil {
		return html
	}

	return renderFallback(
		title,
		source,
		err,
	)
}

func convertAsciiDoc(
	source string,
	baseDir string,
) (string, error) {
	executable, err := exec.LookPath(
		"asciidoctor",
	)
	if err != nil {
		return "", fmt.Errorf(
			"asciidoctor is unavailable: %w",
			err,
		)
	}

	args := []string{
		"-s",
		"-o",
		"-",
		"-a",
		"source-highlighter=rouge",
		"-a",
		"rouge-style=github",
		"-a",
		"rouge-css=class",
		"-a",
		"stem=latexmath",
		"-a",
		"showtitle",
	}

	if baseDir != "" {
		args = append(
			args,
			"-B",
			baseDir,
		)
	}

	// Asciidoctor 使用 "-" 表示从 stdin 读取输入。
	args = append(args, "-")

	cmd := exec.Command(
		executable,
		args...,
	)
	configureCommand(cmd)

	cmd.Stdin = bytes.NewBufferString(
		source,
	)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	if err := cmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return "", fmt.Errorf(
				"asciidoctor failed: %s",
				stderr.String(),
			)
		}

		return "", fmt.Errorf(
			"asciidoctor failed: %w",
			err,
		)
	}
	log.Printf(
		"asciidoctor rendered in %s",
		time.Since(start),
	)

	return stdout.String(), nil
}

func renderFallback(
	title string,
	source string,
	renderErr error,
) string {
	tmpl, err := template.New(
		"fallback",
	).Parse(fallbackTemplate)
	if err != nil {
		return fallbackEmergency(
			title,
			source,
			renderErr,
		)
	}

	var output bytes.Buffer

	err = tmpl.Execute(
		&output,
		fallbackData{
			Title:   title,
			Message: renderErr.Error(),
			Source:  source,
		},
	)
	if err != nil {
		return fallbackEmergency(
			title,
			source,
			renderErr,
		)
	}

	return output.String()
}

func fallbackEmergency(
	title string,
	source string,
	renderErr error,
) string {
	return fmt.Sprintf(
		"<h1>%s</h1><p>%s</p><pre>%s</pre>",
		template.HTMLEscapeString(title),
		template.HTMLEscapeString(
			renderErr.Error(),
		),
		template.HTMLEscapeString(source),
	)
}
