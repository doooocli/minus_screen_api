package cache

import (
	"minus_screen_report/pkg/lib/app"
	"sync"
	"time"
)

type periodLoad[T any] struct {
	data    T
	period  time.Duration
	lock    sync.RWMutex
	load    func() T
	changed func() bool
}

type PeriodLoadCache[T any] interface {
	Get() T
	Load()
}

func PeriodLoad[T any](period time.Duration, load func() T) PeriodLoadCache[T] {
	return PeriodLoadOnChange[T](period, load, nil)
}

func PeriodLoadOnChange[T any](period time.Duration, load func() T, checkChange func() bool) PeriodLoadCache[T] {
	c := &periodLoad[T]{period: period, load: load, changed: checkChange}
	c.data = c.load()
	app.Async(c.loopLoad)
	return c
}

func (c *periodLoad[T]) loopLoad() {
	t := time.NewTicker(c.period)
	defer t.Stop()
	for {
		select {
		case <-t.C:
		case <-app.CTX.Done():
			return
		}
		c.Load()
	}
}

func (c *periodLoad[T]) Load() {
	if c.changed != nil && !c.changed() {
		return
	}
	data := c.load()
	c.lock.Lock()
	defer c.lock.Unlock()
	c.data = data
}

func (c *periodLoad[T]) Get() T {
	c.lock.RLock()
	defer c.lock.RUnlock()
	return c.data
}
