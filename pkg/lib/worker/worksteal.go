package worker

import (
	"minus_screen_report/pkg/lib/app"
	"minus_screen_report/pkg/lib/config"
	"sync"
	"time"
)

var (
	fNum = config.Int("lib.worker.workers.num", 2, "")
)

type Workers[T any] struct {
	num     int
	running map[int]bool
	rlock   sync.Mutex
	ch      chan T
	handler func(T)
}

func (w *Workers[T]) isRunning(id int) bool {
	w.rlock.Lock()
	defer w.rlock.Unlock()
	return w.running[id]
}

func (w *Workers[T]) setRunning(id int, running bool) {
	w.rlock.Lock()
	defer w.rlock.Unlock()
	if running {
		w.running[id] = true
	} else {
		delete(w.running, id)
	}
}

func NewWorkers[T any](handler func(T)) *Workers[T] {
	w := &Workers[T]{
		running: map[int]bool{},
		ch:      make(chan T),
		handler: handler,
	}
	w.SetNum(*fNum)
	app.Async(func() {
		for {
			for i := 0; i < w.num; i++ {
				if !w.isRunning(i) {
					w.runWorker(i)
				}
			}
			time.Sleep(time.Second)
		}
	})
	return w
}

func (w *Workers[T]) SetNum(num int) *Workers[T] {
	if num < 1 {
		num = 1
	}
	w.num = num
	return w
}

func (w *Workers[T]) Handle(msg T) {
	w.ch <- msg
}

func (w *Workers[T]) runWorker(id int) {
	w.setRunning(id, true)
	app.AsyncSafe(func() {
		defer w.setRunning(id, false)
		for {
			select {
			case <-app.CTX.Done():
				return
			case msg := <-w.ch:
				w.handler(msg)
				if id >= w.num {
					return
				}
			}
		}
	})
}
