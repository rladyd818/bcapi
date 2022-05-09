package batch

import (
	"context"
	"errors"
	"sync"
	"time"
)

const (
	stateInited = (int)(0 + iota)
	stateRunning
	stateStopping
	stateStopped
	stateMax
)

var stateNames = [stateMax]string{"inited", "running", "stopping", "stopped"}


type WorkFunc func(w *Work, ctx context.Context, arg interface{}) error // error
type ListFunc func(w *Work, availNum int) ([]interface{}, error) // arg list, error
type TimerFunc func(w *Work, ctx context.Context) (time.Duration, error) // delay 4 next time (0 to stop), error

type Batch struct {
	ctx    context.Context
	cancel context.CancelFunc

	mu    sync.RWMutex
	keys  map[string]interface{}
	works []*Work

	state int
	stop chan bool
}

func NewBatch(ctx context.Context) *Batch {
	b := Batch{
		state: stateInited,
	}

	if ctx == nil {
		b.ctx, b.cancel = context.WithCancel(context.Background())
	} else {
		b.ctx, b.cancel = context.WithCancel(ctx)
	}

	b.keys = make(map[string]interface{})
	b.stop = make(chan bool)

	logt("Batch (%p) created!", &b)

	return &b
}

func (b *Batch) NewPeriodicWork(period time.Duration, wf WorkFunc, lf ListFunc, maxWorks int) (*Work, error) {
	b.mu.RLock()
	if b.state == stateStopping {
		b.mu.RUnlock()
		return nil, errors.New("Can't add new work while it's \"stopping\" state")
	}
	b.mu.RUnlock()

	ctx, cancel := context.WithCancel(b.ctx)

	work, err := newPeriodicWork(b, ctx, cancel, period, wf, lf, maxWorks)
	if err == nil {
		b.mu.Lock()

		b.works = append(b.works, work)

		if b.state == stateRunning {
			work.Run()
		}

		b.mu.Unlock()
	}

	return work, err
}

func (b *Batch) NewTimerWork(delay time.Duration, tf TimerFunc) (*Work, error) {
	b.mu.RLock()
	if b.state == stateStopping {
		b.mu.RUnlock()
		return nil, errors.New("Can't add new work while it's \"stopping\" state")
	}
	b.mu.RUnlock()

	ctx, cancel := context.WithCancel(b.ctx)

	work, err := newTimerWork(b, ctx, cancel, delay, tf)
	if err == nil {
		b.mu.Lock()

		b.works = append(b.works, work)

		if b.state == stateRunning {
			work.Run()
		}

		b.mu.Unlock()
	}

	return work, err
}

func (b *Batch) Use(key string, value interface{}) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.keys[key] = value
}

func (b *Batch) Get(key string) (value interface{}, exist bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	value, exist = b.keys[key]
	return
}

func (b *Batch) MustGet(key string) interface{} {
	b.mu.RLock()
	defer b.mu.RUnlock()

	value, exist := b.keys[key]
	if exist {
		return value
	} else {
		panic("[BATCH] Can't find key \"" + key + "\"")
	}
}

func (b *Batch) Run() {
	b.mu.Lock()

	if b.state != stateInited && b.state != stateStopped {
		logef("Can't run batch since it's not inited/stopped. (state:%s)", stateNames[b.state])
		b.mu.Unlock()
		return
	}

	b.state = stateRunning

	for _, work := range b.works {
		work.Run()
	}

	b.mu.Unlock()

block:
	for {
		select {
		case <-b.ctx.Done():
			logt("Received b.ctx.Done (Batch context seems canceled)")

			b.mu.Lock()
			b.state = stateStopping
			b.mu.Unlock()

			go b.checkStopped()

			// no need to call cancel function of works... children contexts will be canceled right away

			break block

		case wait := <-b.stop:
			if wait {
				b.checkStopped()
			} else {
				go b.checkStopped()
			}

			break block
		}
	}

	logt("BATCH-loop exited!")
}

func (b *Batch) Cancel() {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.state != stateRunning {
		logef("Can't cancel batch while it's \"%s\")", stateNames[b.state])
		return
	}

	logt("Canceling BATCH... calling cancel function")
	b.cancel()
}

func (b *Batch) Stop() {
	b.mu.RLock()

	if b.state != stateRunning {
		b.mu.RUnlock()

		logef("Can't stop batch while it's \"%s\")", stateNames[b.state])
		return
	}

	b.mu.RUnlock()

	logt("Stopping BATCH...")

	b.mu.Lock()
	b.state = stateStopping
	b.mu.Unlock()

	for _, work := range b.works {
		work.Stop()
	}

	b.stop <- false // no-wait
}

func (b *Batch) Report() {
	logi("------------------------- BATCH STATUS -------------------------")

	b.mu.RLock()
	logif("STATE: %s, %d works", stateNames[b.state], len(b.works))
	b.mu.RUnlock()

	for i, work := range b.works {
		logif(" [%d] WORK(%p)", i, work)
		work.Report()
	}

	logi("----------------------------------------------------------------")
}

func (b *Batch) checkStopped() {
	ticker := time.NewTicker(100 * time.Millisecond)

	for {
		select {
		case <-ticker.C:
			stoppedNum := 0
			for _, work := range b.works { // length of b.works can't be changed while it's stopping state. so no need mutex lock here!
				workState := work.GetState()
				if workState == stateStopped || workState == stateInited {
					stoppedNum++
				}
			}

			if stoppedNum == len(b.works) {
				b.mu.Lock()
				b.state = stateStopped
				b.mu.Unlock()

				logt("All works are stopped --> BATCH STOPPED")
				return
			}
		}
	}
}
