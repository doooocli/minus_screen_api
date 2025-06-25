package xgoroutine

import (
	"context"
)

type Task struct {
	Fn  func() // 任务函数
	Ctx context.Context
}

type Pool struct {
	workerNum int
	tasks     chan Task
	ctx       context.Context
	cancel    context.CancelFunc
}

func NewPool(workerNum, queueSize int) *Pool {
	ctx, cancel := context.WithCancel(context.Background())
	return &Pool{
		workerNum: workerNum,
		tasks:     make(chan Task, queueSize),
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (p *Pool) Start() {
	for i := 0; i < p.workerNum; i++ {
		go p.worker()
	}
}

func (p *Pool) worker() {
	for {
		select {
		case task, ok := <-p.tasks:
			if !ok {
				return
			}
			task.Fn()
		case <-p.ctx.Done():
			return
		}
	}
}

func (p *Pool) Submit(fn func()) {
	p.tasks <- Task{
		Fn:  fn,
		Ctx: p.ctx,
	}
}

func (p *Pool) Stop() {
	p.cancel()
	close(p.tasks)
}
