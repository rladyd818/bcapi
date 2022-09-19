package batch

import (
	"context"
	"errors"
	"sync"
	"time"
)

const (
	StateInited = (int)(0 + iota)
	StateRunning
	StateStopping
	StateStopped
	StateDone
	StateError
	StateMax
)

var ErrStateError = errors.New("can't continue to work")

var stateNames = [StateMax]string{"inited", "running", "stopping", "stopped", "done", "error"}

type PeriodicFunc func(w *Work, ctx context.Context, arg interface{}) error // error
type ListFunc func(w *Work, availNum int) ([]interface{}, error)            // arg list, error
type TimerFunc func(w *Work, ctx context.Context) (time.Duration, error)    // delay 2 next call (0 to stop), error
type SetWorkFunc func(b *Batch, tag string) (*Work, error)

type Batch struct {
	parent context.Context

	ctx    context.Context
	cancel context.CancelFunc

	mu        sync.RWMutex
	keys      map[string]interface{}
	works     []*Work
	schedules []*Schedule

	state int
	stop  chan bool
}

func NewBatch(parentCtx context.Context) *Batch {
	b := Batch{
		state: StateInited,
	}

	if parentCtx == nil {
		b.parent = context.Background()
	} else {
		b.parent = parentCtx
	}

	b.keys = make(map[string]interface{})
	b.stop = make(chan bool)

	logtf("Batch (%p) created!", &b)

	return &b
}

func (b *Batch) NewPeriodicWork(period time.Duration, pf PeriodicFunc, lf ListFunc, maxRoutines int, tag string, bAutoStart bool) (*Work, error) {
	b.mu.RLock()
	if b.state == StateStopping {
		b.mu.RUnlock()
		return nil, errors.New("can't add new work while batch is stopping")
	}
	b.mu.RUnlock()

	work, err := newPeriodicWork(b, period, pf, lf, maxRoutines, tag)
	if err == nil {
		b.mu.Lock()

		b.works = append(b.works, work)

		if b.state == StateRunning && bAutoStart {
			err = work.Run()
		}

		b.mu.Unlock()
	}

	return work, err
}

func (b *Batch) NewTimerWork(delay time.Duration, tf TimerFunc, tag string) (*Work, error) {
	b.mu.RLock()
	if b.state == StateStopping {
		b.mu.RUnlock()
		return nil, errors.New("can't add new work while batch is stopping")
	}
	b.mu.RUnlock()

	work, err := newTimerWork(b, delay, tf, tag)
	if err == nil {
		b.mu.Lock()

		b.works = append(b.works, work)

		if b.state == StateRunning {
			err = work.Run()
		}

		b.mu.Unlock()
	}

	return work, err
}

// mode: "daily", at: "09h30m10s"
// mode: "monday", "tuesday", ..., "sunday", "monthly", at: "09h30m10s"
// mode: "monthly", at: "15d09h30m10s"
func (b *Batch) NewPeriodicWorkSchedule(mode string, at string, sf SetWorkFunc, tag string) (*Schedule, error) {
	b.mu.RLock()
	if b.state == StateStopping {
		b.mu.RUnlock()
		return nil, errors.New("can't add new work while batch is stopping")
	}
	b.mu.RUnlock()

	schedule, err := NewSchedule(b, mode, at, sf, tag)
	if err != nil {
		return nil, err
	}

	b.mu.Lock()
	b.schedules = append(b.schedules, schedule)
	b.mu.Unlock()

	return schedule, nil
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

	if b.state != StateInited && b.state != StateStopped {
		logef("Can't run batch since it's not inited/stopped. (state:%s)", stateNames[b.state])
		b.mu.Unlock()
		return
	}

	b.ctx, b.cancel = context.WithCancel(b.parent)
	b.state = StateRunning

	for _, work := range b.works {
		err := work.Run()
		if err != nil {
			logwf("Failed to run Work(%p,%s). error:%s", work, work.tag, err)
		}
	}

	for _, schedule := range b.schedules {
		err := schedule.Run()
		if err != nil {
			logwf("Failed to run Schedule(%p,%s). error:%s", schedule, schedule.tag, err)
		}
	}

	b.mu.Unlock()

block:
	for {
		select {
		case <-b.ctx.Done():
			logt("Received b.ctx.Done (Batch context seems canceled)")

			b.mu.Lock()
			b.state = StateStopping
			b.mu.Unlock()

			// no need to call works' cancel()... children contexts will be canceled right away

			go b.checkStopped()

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
	b.mu.Lock()
	if b.state != StateRunning {
		b.mu.Unlock()

		logef("Can't cancel batch while it's \"%s\")", stateNames[b.state])
		return
	}
	b.state = StateStopping
	b.mu.Unlock()

	logt("Canceling BATCH... calling cancel function")
	b.cancel()
}

func (b *Batch) Stop() {
	b.mu.Lock()
	if b.state != StateRunning {
		b.mu.Unlock()

		logef("Can't stop batch while it's \"%s\")", stateNames[b.state])
		return
	}
	b.state = StateStopping
	b.mu.Unlock()

	logt("Stopping BATCH...")

	for _, work := range b.works {
		err := work.Stop()
		if err != nil {
			logwf("Failed to stop Work(%p,%s). error:%s", work, work.tag, err)
		}
	}

	for _, schedule := range b.schedules {
		err := schedule.Stop()
		if err != nil {
			logwf("Failed to stop Schedule(%p,%s). error:%s", schedule, schedule.tag, err)
		}
	}

	b.stop <- false // no wait
}

func (b *Batch) Report() {
	logi("------------------------- BATCH STATUS -------------------------")

	b.mu.RLock()
	logif("STATE: %s, %d works", stateNames[b.state], len(b.works))
	b.mu.RUnlock()

	for i, work := range b.works {
		logif(" [%d] WORK(%p,%s)", i, work, work.tag)
		work.Report()
	}

	for i, schedule := range b.schedules {
		logif(" [%d] SCHEDULE(%p,%s)", i, schedule, schedule.tag)
		schedule.Report()
	}

	logi("----------------------------------------------------------------")
}

func (b *Batch) checkStopped() {
	timer := time.NewTimer(200 * time.Millisecond)

	for {
		select {
		case <-timer.C:
			stoppedNum := 0
			for _, work := range b.works { // length of b.works can't be changed while it's stopping state. so no need mutex lock here!
				workState := work.GetState()
				if workState == StateStopped || workState == StateInited || workState == StateDone || workState == StateError {
					stoppedNum++
				}
			}

			for _, schedule := range b.schedules { // length of b.works can't be changed while it's stopping state. so no need mutex lock here!
				workState := schedule.GetState()
				if workState == StateStopped || workState == StateInited || workState == StateDone || workState == StateError {
					stoppedNum++
				}
			}

			if stoppedNum == (len(b.works) + len(b.schedules)) {
				b.mu.Lock()
				b.state = StateStopped
				b.mu.Unlock()

				b.cancel()

				b.ctx = nil
				b.cancel = nil

				logt("All works and schedules are stopped --> BATCH STOPPED")
				return
			} else {
				timer.Reset(200 * time.Millisecond)
			}
		}
	}
}
