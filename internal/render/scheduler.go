package render

type job struct {
	task     Task
	resultCh chan Result
}

func (s *Service) schedule() {
	defer close(s.workCh)

	var lastID int64

	for {
		var j job

		select {
		case <-s.ctx.Done():
			return

		case j = <-s.taskCh:
		}

		// 拒绝乱序到达的过期任务。
		if j.task.ID <= lastID {
			j.resultCh <- Result{}
			close(j.resultCh)
			continue
		}

		lastID = j.task.ID

	dispatch:
		for {
			select {
			case <-s.ctx.Done():
				// 淘汰尚未派发的任务 j，并退出 Scheduler。
				j.resultCh <- Result{}
				close(j.resultCh)
				return

			case s.workCh <- j:
				// 任务派发成功，退出内层循环，等待新的任务。
				break dispatch

			case next := <-s.taskCh:
				// 当前任务 j 尚未派发，此时收到新的任务 next。

				// 拒绝过期任务。
				if next.task.ID <= lastID {
					next.resultCh <- Result{}
					close(next.resultCh)
					continue
				}

				// 淘汰尚未派发的旧任务。
				j.resultCh <- Result{}
				close(j.resultCh)

				// 保留最新任务。
				j = next
				lastID = next.task.ID
			}
		}
	}
}
