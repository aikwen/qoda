package render

import (
	"context"
	"sync"
)

// Task 表示一次 AsciiDoc 渲染任务。
type Task struct {
	ID   int64
	Path string
}

// Result 表示一次渲染任务的执行结果。
type Result struct {
	HTML string
	Err  error
}

// Service 管理渲染任务及渲染器的生命周期。
type Service struct {
	taskCh chan job
	workCh chan job

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// New 创建渲染服务。
func New() *Service {
	ctx, cancel := context.WithCancel(context.Background())

	s := &Service{
		taskCh: make(chan job),
		workCh: make(chan job),
		ctx:    ctx,
		cancel: cancel,
	}

	s.wg.Go(s.schedule)
	s.wg.Go(s.work)

	return s
}

// Submit 提交渲染任务，并返回用于接收结果的 Channel。
func (s *Service) Submit(task Task) <-chan Result {
	resultCh := make(chan Result, 1)

	select {
	case s.taskCh <- job{
		task:     task,
		resultCh: resultCh,
	}:
	case <-s.ctx.Done():
		resultCh <- Result{}
		close(resultCh)
	}

	return resultCh
}

// Close 关闭渲染服务并释放相关资源。
func (s *Service) Close() {
	s.cancel()
	s.wg.Wait()
}
