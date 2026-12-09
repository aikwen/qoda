package render

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os/exec"
)

//go:embed worker.rb
var rubyScript string

type rubyRequest struct {
	Source  string `json:"source"`
	BaseDir string `json:"base_dir"`
}

type rubyResponse struct {
	HTML  string `json:"html"`
	Error string `json:"error"`
}

// rubyProcess 管理常驻 Ruby 子进程及其通信管道。
type rubyProcess struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	encoder *json.Encoder
	decoder *json.Decoder
}

// startRuby 启动 Ruby 子进程并建立通信管道。
func startRuby(ctx context.Context) (*rubyProcess, error) {
	executable, err := exec.LookPath("ruby")
	if err != nil {
		return nil, fmt.Errorf("ruby is unavailable: %w", err)
	}

	// 将 Ruby 子进程绑定到 Render Service 的生命周期。
	cmd := exec.CommandContext(
		ctx,
		executable,
		"-e",
		rubyScript,
	)

	configureCommand(cmd)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("create ruby stdin: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		stdin.Close()
		return nil, fmt.Errorf("create ruby stdout: %w", err)
	}

	// stderr 用于输出日志，避免污染 stdout 通信协议。
	cmd.Stderr = log.Writer()

	if err := cmd.Start(); err != nil {
		stdin.Close()
		stdout.Close()
		return nil, fmt.Errorf("start ruby: %w", err)
	}

	return &rubyProcess{
		cmd:     cmd,
		stdin:   stdin,
		encoder: json.NewEncoder(stdin),
		decoder: json.NewDecoder(stdout),
	}, nil
}

// convert 发送渲染请求，并同步等待 Ruby 返回结果。
func (p *rubyProcess) convert(
	source string,
	baseDir string,
) (rubyResponse, error) {
	request := rubyRequest{
		Source:  source,
		BaseDir: baseDir,
	}

	if err := p.encoder.Encode(request); err != nil {
		return rubyResponse{}, fmt.Errorf(
			"send ruby request: %w",
			err,
		)
	}

	var response rubyResponse

	if err := p.decoder.Decode(&response); err != nil {
		return rubyResponse{}, fmt.Errorf(
			"receive ruby response: %w",
			err,
		)
	}

	return response, nil
}

// close 终止 Ruby 子进程并回收资源。
func (p *rubyProcess) close() {
	if p.cmd == nil {
		return
	}

	_ = p.stdin.Close()
	_ = p.cmd.Process.Kill()
	_ = p.cmd.Wait()

	p.cmd = nil
}
