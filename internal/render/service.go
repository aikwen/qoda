package render

import (
	"context"
	"errors"
	"os"
)

var ErrClosed = errors.New("render service is closed")

// Service 管理渲染任务队列、缓存及 Ruby 进程的生命周期。
type Service struct {
	queue chan job

	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}

	cache *renderCache
	ruby  *rubyProcess
}

// New 根据默认配置和传入的 Options 创建渲染服务，
// 完成配置校验后启动后台任务处理协程。
func New(opts ...Option) (*Service, error) {
	cfg := defaultConfig()

	for _, opt := range opts {
		opt(&cfg)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())

	s := &Service{
		queue:  make(chan job, cfg.queueCapacity),
		ctx:    ctx,
		cancel: cancel,
		done:   make(chan struct{}),
		cache:  newRenderCache(cfg.cacheCapacity),
	}

	go func() {
		defer close(s.done)
		s.work()
	}()

	return s, nil
}

// Render 提交文档渲染任务，并同步等待渲染结果。
// root 为文档访问的根目录，
// path 为相对于 root 的文档路径。
// force 为 true 时跳过缓存，重新编译文档并在成功后更新缓存。
// 返回渲染后的 HTML 内容及执行错误。
func (s *Service) Render(
	ctx context.Context,
	root *os.Root,
	path string,
	force bool,
) (string, error) {
	if root == nil {
		return "", errors.New("render root is nil")
	}

	return s.submit(ctx, job{
		root:  root,
		path:  path,
		force: force,
	})
}

// Close 关闭渲染服务，停止处理新的任务并取消等待中的请求。
// 阻塞等待后台 Worker 退出及 Ruby 子进程资源释放。
func (s *Service) Close() {
	s.cancel()
	<-s.done
}

// submit 将任务提交至 FIFO 队列，并同步等待执行结果。
// j 为待执行的渲染任务。
// 队列已满时阻塞等待，直至任务入队或上下文取消。
// 返回渲染后的 HTML 内容及执行错误
func (s *Service) submit(
	ctx context.Context,
	j job,
) (string, error) {

	// 快速路径检查 service 是否被关闭
	if s.ctx.Err() != nil {
		return "", ErrClosed
	}

	// ctx 是否被取消
	if err := ctx.Err(); err != nil {
		return "", err
	}

	j.ctx = ctx
	j.result = make(chan result, 1)

	// 等待任务入队，响应请求取消或服务关闭。
	select {
	case s.queue <- j:
	case <-ctx.Done():
		return "", ctx.Err()
	case <-s.ctx.Done():
		return "", ErrClosed
	}

	// 等待任务结果，响应请求取消或服务关闭。
	select {
	case res := <-j.result:
		return res.html, res.err
	case <-ctx.Done():
		return "", ctx.Err()
	case <-s.ctx.Done():
		return "", ErrClosed
	}
}
