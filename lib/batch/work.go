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

	//-> not protected by mutex... DO NOT CHANGE in PeriodicFunc/TimerFunc!
	tag string
	arg interface{}
	//<- not protected by mutex... DO NOT CHANGE in PeriodicFunc/TimerFunc!

	ctx    context.Context
	cancel context.CancelFunc
	stop   chan bool

	pf PeriodicFunc
	lf ListFunc
	tf TimerFunc

	mu          sync.RWMutex
	period      time.Duration
	maxRoutines int
	state       int

	routineList *list.List
}

func newPeriodicWork(b *Batch, period time.Duration, pf PeriodicFunc, lf ListFunc, maxRoutines int, tag string) (*Work, error) {
	if b == nil || period <= 0 || maxRoutines < 0 {
		return nil, errors.New("wrong params")
	}

	if pf == nil {
		return nil, errors.New("PeriodicFunc SHOULD NOT be nil")
	}

	w := Work{
		batch:       b,
		ctx:         nil,
		cancel:      nil,
		pf:          pf,
		lf:          lf,
		tf:          nil,
		period:      period,
		maxRoutines: maxRoutines,
		state:       StateInited,
		tag:         tag,
	}
	w.routineList = list.New()
	w.stop = make(chan bool, 1)

	logtf("Work(%p,%s) created! [PeriodicFunc:%p, ListFunc:%p, period:%d, maxRoutines:%d", &w, tag, pf, lf, period, maxRoutines)

	return &w, nil
}

func newTimerWork(b *Batch, delay time.Duration, tf TimerFunc, tag string) (*Work, error) {
	if b == nil || delay <= 0 {
		return nil, errors.New("wrong params")
	}

	if tf == nil {
		return nil, errors.New("TimerFunc SHOULD NOT be nil")
	}

	w := Work{
		batch:       b,
		ctx:         nil,
		cancel:      nil,
		pf:          nil,
		lf:          nil,
		tf:          tf,
		period:      delay,
		maxRoutines: 0,
		state:       StateInited,
		tag:         tag,
	}
	w.routineList = list.New()
	w.stop = make(chan bool, 1)

	logtf("Work(%p,%s) created! [TimerFunc:%p, delay:%d", &w, tag, tf, delay)

	return &w, nil
}

func (w *Work) GetCtx() context.Context {
	return w.ctx
}

func (w *Work) GetBatch() *Batch {
	return w.batch
}

func (w *Work) SetTag(tag string) {
	logwf("Work(%p,%s) tag changed to [%s]", w, w.tag, tag)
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
	w.mu.Lock()
	defer w.mu.Unlock()

	w.state = state
}

func (w *Work) GetState() int {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return w.state
}

func (w *Work) GetStateString() string {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return stateNames[w.state]
}

func (w *Work) Run() error {
	w.mu.Lock()

	if w.pf == nil && w.tf == nil {
		w.state = StateError
		w.mu.Unlock()

		logef("something wrong. this work(%p,%s) is not created properly", w, w.tag)
		return errors.New("this work is not created properly")
	}

	if !(w.state == StateInited || w.state == StateStopped || w.state == StateDone || w.state == StateError) {
		w.mu.Unlock()

		return errors.New("wrong state to run")
	}

	w.ctx, w.cancel = context.WithCancel(w.batch.ctx)
	w.state = StateRunning
	w.mu.Unlock()

	logtf("Work(%p,%s) is started!", w, w.tag)

	if w.pf != nil {
		go w.loop()
	} else { //if w.tf != nil {
		go w.timer()
	}

	return nil
}

func (w *Work) Cancel() {
	w.mu.Lock()
	if w.state != StateRunning {
		w.mu.Unlock()

		logef("Can't cancel work while it's '%s')", stateNames[w.state])
		return
	}

	w.state = StateStopping
	w.mu.Unlock()

	logtf("  Canceling work(%p,%s)... calling cancel function", w, w.tag)
	w.cancel() // call work's cancel function
}

func (w *Work) Stop() error {
	w.mu.Lock()
	if w.state != StateRunning {
		w.mu.Unlock()

		logef("Can't stop work while it's '%s')", stateNames[w.state])
		return errors.New("wrong state to stop")
	}

	w.state = StateStopping
	w.mu.Unlock()

	logtf("  Stopping work(%p,%s)...", w, w.tag)
	w.stop <- false // no wait

	return nil
}

func (w *Work) loop() {
	timer := time.NewTimer(w.period)

loop:
	for {
		select {
		case <-timer.C:
			beginTm := time.Now()

			avail := -1
			if w.maxRoutines > 0 {
				w.mu.RLock()
				avail = w.maxRoutines - w.routineList.Len()
				w.mu.RUnlock()
			}

			if w.lf == nil {
				if avail == -1 || avail > 0 {
					go w.workLauncher(nil) // "no ListFunc" means there is no arg from ListFunc to PeriodicFunc
				} else {
					logwf("Work(%p,%s): new work-launch is blocked due to maxRoutines limit (%d)", w, w.tag, w.maxRoutines)
				}
			} else {
				argList, err := w.lf(w, avail)
				if err == nil {
					for _, arg := range argList {
						go w.workLauncher(arg)
					}
				} else if err == io.EOF {
					timer.Stop()
					w.cancel()

					w.ctx = nil
					w.cancel = nil

					w.setState(StateDone)

					logtf("Work(%p,%s) - Received EOF from ListFunc... setting status as 'DONE'", w, w.tag)
					break loop
				} else if err == ErrStateError {
					timer.Stop()
					w.cancel()

					w.ctx = nil
					w.cancel = nil

					w.setState(StateError)

					logtf("Work(%p,%s) - Received 'StateError' from ListFunc... setting status as 'ERROR'", w, w.tag)
					break loop
				} else {
					logef("ListFunc returned error(%s)", err)
				}
			}

			timer.Reset(w.period - (time.Now().Sub(beginTm)))

		case <-w.ctx.Done():
			timer.Stop()

			w.setState(StateStopping)

			logtf("Work(%p,%s) received ctx.done (cancel)", w, w.tag)

			// no need to call routines' cancel()... children contexts will be canceled right away

			go w.checkStopped()

			break loop

		case wait := <-w.stop:
			timer.Stop()

			logtf("Work(%p,%s) received 'stop' command", w, w.tag)

			if wait {
				w.checkStopped()
			} else {
				go w.checkStopped()
			}

			break loop

		default:
			time.Sleep(time.Millisecond)
		}
	}

	logtf("Work(%p,%s) LOOP EXITED!", w, w.tag)
}

func (w *Work) timer() {
	timer := time.NewTimer(w.period)

loop:
	for {
		select {
		case <-timer.C:
			newDelay, err := w.timerLauncher()
			if err != nil && err != io.EOF {
				logef("Work(%p,%s) - TimerFunc got failed (%s)", w, w.tag, err)
			}

			if newDelay > 0 {
				timer = time.NewTimer(newDelay)
			} else {
				w.cancel()

				w.ctx = nil
				w.cancel = nil

				if err == io.EOF {
					w.setState(StateDone)
					logtf("Work(%p,%s) timer-loop exiting - no more work from client... setting status as 'Done'", w, w.tag)
				} else if err == ErrStateError {
					w.setState(StateError)
					logtf("Work(%p,%s) timer-loop exiting - client returned error to stop... setting status as 'Error'", w, w.tag)
				}

				logtf("Work(%p,%s) TIMER-LOOP EXITED", w, w.tag)
				return
			}

		case <-w.ctx.Done():
			timer.Stop()

			logtf("Work(%p,%s) received ctx.done (cancel) while waiting)", w, w.tag)
			break loop

		case <-w.stop:
			timer.Stop()

			logtf("Work(%p,%s) received stop command while waiting)", w, w.tag)
			break loop

		default:
			time.Sleep(time.Millisecond)
		}
	}

	w.cancel()

	w.ctx = nil
	w.cancel = nil

	// since wait function runs synchronously, no need to run "checkStopped" function here
	w.setState(StateStopped)

	logtf("Work(%p,%s) TIMER-LOOP EXITED", w, w.tag)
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

	err := w.pf(w, newRtn.ctx, arg)
	if err != nil {
		logef("PeriodicFunc FAILED! (%s)", err)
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
	if err != nil && delay > 0 {
		logef("TimerFunc FAILED! (%s)", err)
	}

	w.mu.Lock()
	w.routineList.Remove(elem)
	w.mu.Unlock()

	return
}

func (w *Work) checkStopped( /*waitTimeInSec int*/ ) {
	timer := time.NewTimer(200 * time.Millisecond)
	//waitTimer := time.NewTimer(time.Duration(waitTimeInSec) * time.Second)

	for {
		select {
		case <-timer.C:
			w.mu.RLock()
			working := w.routineList.Len()
			w.mu.RUnlock()

			if working == 0 {
				w.cancel()

				w.ctx = nil
				w.cancel = nil

				w.setState(StateStopped)

				logtf(" Work(%p,%s): All routines are done... exiting", w, w.tag)
				return
			} else {
				timer.Reset(200 * time.Millisecond)
			}

		//case <-waitTimer.C:
		//	timer.Stop()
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

		default:
			time.Sleep(time.Millisecond)
		}
	}
}

func (w *Work) Report() {
	w.mu.RLock()
	defer w.mu.RUnlock()

	logif("- Work(%p,%s) has %d routines", w, w.tag, w.routineList.Len())

	for r := w.routineList.Front(); r != nil; r = r.Next() {
		logif("--- Routine-Context: %p", r.Value.(routineCtx).ctx)
	}
}
