package batch

import (
	"container/list"
	"context"
	"errors"
	"io"
	"sync"
	"time"
)

type routineCtx struct {
	ctx    context.Context
	cancel context.CancelFunc
	time   time.Time
	arg    interface{}
}

type Work struct {
	batch *Batch

	//-> not protected by mutex... DO NOT USE in WorkFunc!
	tag string
	arg interface{}
	//<- not protected by mutex... DO NOT USE in WorkFunc!

	ctx    context.Context
	cancel context.CancelFunc
	stop   chan bool

	wf WorkFunc
	lf ListFunc
	tf TimerFunc

	mu       sync.RWMutex
	period   time.Duration
	maxWorks int
	state    int

	routineList *list.List
}

func newPeriodicWork(b *Batch, period time.Duration, wf WorkFunc, lf ListFunc, maxWorks int) (*Work, error) {
	if b == nil || period <= 0 || maxWorks < 0 {
		return nil, errors.New("wrong params")
	}

	if wf == nil {
		return nil, errors.New("WorkFunc SHOULD NOT be nil")
	}

	ctx, cancel := context.WithCancel(b.ctx)

	w := Work{
		batch:    b,
		ctx:      ctx,
		cancel:   cancel,
		wf:       wf,
		lf:       lf,
		tf:       nil,
		period:   period,
		maxWorks: maxWorks,
		state:    stateInited,
	}
	w.routineList = list.New()
	w.stop = make(chan bool, 1)

	logtf("Work (%p) created! [WorkFunc:%p, ListFunc:%p, period:%d, maxWorks:%d", &w, wf, lf, period, maxWorks)

	return &w, nil
}

func newTimerWork(b *Batch, delay time.Duration, tf TimerFunc) (*Work, error) {
	if b == nil || delay <= 0 {
		return nil, errors.New("wrong params")
	}

	if tf == nil {
		return nil, errors.New("TimerFunc SHOULD NOT be nil")
	}

	ctx, cancel := context.WithCancel(b.ctx)

	w := Work{
		batch:    b,
		ctx:      ctx,
		cancel:   cancel,
		wf:       nil,
		lf:       nil,
		tf:       tf,
		period:   delay,
		maxWorks: 0,
		state:    stateInited,
	}
	w.routineList = list.New()
	w.stop = make(chan bool, 1)

	logtf("Work (%p) created! [TimerFunc:%p, delay:%d", &w, tf, delay)

	return &w, nil
}

func (w *Work) GetCtx() context.Context {
	return w.ctx
}

func (w *Work) GetBatch() *Batch {
	return w.batch
}

func (w *Work) SetTag(tag string) {
	w.tag = tag
}

func (w *Work) GetTag() string {
	return w.tag
}

func (w *Work) SetArg(arg interface{}) {
	w.arg = arg
}

func (w *Work) GetArg() interface{} {
	return w.arg
}

func (w *Work) Use(key string, value interface{}) {
	w.batch.Use(key, value)
}

func (w *Work) Get(key string) (value interface{}, exist bool) {
	return w.batch.Get(key)
}

func (w *Work) MustGet(key string) interface{} {
	return w.batch.MustGet(key)
}

func (w *Work) setState(state int) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	w.state = state
}

func (w *Work) GetState() int {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return w.state
}

func (w *Work) Run() {
	w.mu.Lock()
	if w.state != stateInited && w.state != stateStopped {
		w.mu.Unlock()
		return
	}

	w.state = stateRunning
	w.mu.Unlock()

	logtf("Work (%p, %s) started!]", w, w.tag)

	if w.wf != nil {
		go w.loop()
	} else if w.tf != nil {
		go w.wait()
	} else {
		panic("WorkFunc and TimerFunc are NIL!!")
	}
}

func (w *Work) Cancel() {
	if w.GetState() != stateRunning {
		logef("Can't cancel work while it's \"%s\")", stateNames[w.state])
		return
	}

	logtf("  Canceling WORK(%p)-(tag:%s)... calling cancel function", w, w.tag)

	w.cancel() // call work's cancel function
}

func (w *Work) Stop() {
	if w.GetState() != stateRunning {
		logef("Can't stop work while it's \"%s\")", stateNames[w.state])
		return
	}

	logtf("  Stopping WORK(%p)-(tag:%s)...", w, w.tag)

	w.stop <- false // send stop signal
}

func (w *Work) loop() {
	ticker := time.NewTicker(w.period)

loop:
	for {
		select {
		case <-ticker.C:
			if w.lf == nil {
				go w.workLauncher(nil) // "no ListFunc" means there is no arg from ListFunc to pass to WorkFunc
			} else {
				avail := -1
				if w.maxWorks > 0 {
					w.mu.RLock()
					avail = w.maxWorks - w.routineList.Len()
					w.mu.RUnlock()
				}

				argList, err := w.lf(w, avail)
				if err == nil {
					for _, arg := range argList {
						go w.workLauncher(arg)
					}
				} else if err == io.EOF {
					ticker.Stop()

					w.Stop()
				} else {
					logef("ListFunc returned error(%s)", err)
				}
			}

		case <-w.ctx.Done():
			ticker.Stop()

			logtf("Work(%p) received ctx.done (cancel)", w)

			// no need to call cancel function of routines... child contexts will be canceled right away

			w.setState(stateStopping)

			go w.checkStopped()

			break loop

		case wait := <-w.stop:
			ticker.Stop()

			logtf("Work(%p) received \"stop\" command", w)

			w.setState(stateStopping)

			if wait {
				w.checkStopped()
			} else {
				go w.checkStopped()
			}

			break loop
		}
	}

	logtf("Work(%p) LOOP EXITED!", w)
}

func (w *Work) wait() {
	timer := time.NewTimer(w.period)

loop:
	for {
		select {
		case <-timer.C:
			newDelay, err := w.timerLauncher()
			if err != nil {
				logef("Work(%p) - TimerFunc got failed (%s)", w, err)
			}

			if newDelay > 0 {
				timer = time.NewTimer(newDelay)
			} else {
				logtf("Work(%p) wait-loop exiting - no more work from client", w)
				break loop
			}

		case <-w.ctx.Done():
			timer.Stop()

			logtf("Work(%p) received ctx.done (cancel) while waiting)", w)
			break loop

		case <-w.stop:
			timer.Stop()

			logtf("Work(%p) received stop command while waiting)", w)
			break loop
		}
	}

	// since wait function runs synchronously, no need to run "checkStopped" function here
	w.setState(stateStopped)

	logtf("Work(%p) WAIT-LOOP EXITED", w)
}

func (w *Work) workLauncher(arg interface{}) {
	newRtn := routineCtx{
		arg:  arg,
		time: time.Now(),
	}
	newRtn.ctx, newRtn.cancel = context.WithCancel(w.ctx)
	defer newRtn.cancel()

	w.mu.Lock()
	elem := w.routineList.PushBack(newRtn)
	w.mu.Unlock()

	err := w.wf(w, newRtn.ctx, arg)
	if err != nil {
		logef("WorkFunc FAILED! (%s)", err)
	}

	w.mu.Lock()
	w.routineList.Remove(elem)
	w.mu.Unlock()
}

func (w *Work) timerLauncher() (delay time.Duration, err error) {
	newRtn := routineCtx{
		arg:  nil,
		time: time.Now(),
	}
	newRtn.ctx, newRtn.cancel = context.WithCancel(w.ctx)
	defer newRtn.cancel()

	w.mu.Lock()
	elem := w.routineList.PushBack(newRtn)
	w.mu.Unlock()

	delay, err = w.tf(w, newRtn.ctx)
	if err != nil {
		logef("TimerFunc FAILED! (%s)", err)
	}

	w.mu.Lock()
	w.routineList.Remove(elem)
	w.mu.Unlock()

	return
}

func (w *Work) checkStopped( /*waitTimeInSec int*/ ) {
	ticker := time.NewTicker(50 * time.Millisecond)
	//timer := time.NewTimer(time.Duration(waitTimeInSec) * time.Second)

	for {
		select {
		case <-ticker.C:
			w.mu.RLock()
			working := w.routineList.Len()
			w.mu.RUnlock()

			if working == 0 {
				w.setState(stateStopped)

				logtf(" Work (%p): All routines are done... exiting", w)
				return
			}

			//case <-timer.C:
			//	ticker.Stop()
			//
			//	w.mu.RLock()
			//	working := w.routineList.Len()
			//	w.mu.RUnlock()
			//
			//	loge("-------------------------------------------------------------------------------------------------")
			//	logef("[FATAL] %d routine/routines is/are not closed for %s seconds. Check the below list", w, waitTimeInSec)
			//	loge("-------------------------------------------------------------------------------------------------")
			//
			//	return
		}
	}
}

func (w *Work) Report() {
	w.mu.RLock()
	defer w.mu.RUnlock()

	logif("- Work(%p) has %d routines", w, w.routineList.Len())

	for r := w.routineList.Front(); r != nil; r = r.Next() {
		logif("--- Routine-Context: %p", r.Value.(routineCtx).ctx)
	}
}
