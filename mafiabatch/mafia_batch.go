package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	utility "bcapi/lib/utility"
	"context"
	"math/rand"
	"time"
)

///////////////////////////////////////////
// 테스트 / 임시 구현
///////////////////////////////////////////

func SetWorks(b *batch.Batch) {
	var err error

	_, err = b.NewPeriodicWork(time.Second, workFunc1, listFunc1, 8)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWorks->NewPeriodicWork", err)
	}

	_, err = b.NewTimerWork(time.Second*3, timerFunc2)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWorks->NewTimerWork", err)
	}

	_, err = b.NewPeriodicWork(time.Second*10, workFunc3, listFunc3, 10)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWorks->NewPeriodicWork", err)
	}
}

var cc1 int = 0
var cc2 int = 0
var cc3 int = 0

func listFunc1(w *batch.Work, avail int) ([]interface{}, error) {
	a := rand.Intn(avail)
	utility.PrintLog(bcncommon.SystemLogError, "listFunc1->avail", avail)
	utility.PrintLog(bcncommon.SystemLogError, "listFunc1->list len", a)

	var list []interface{}
	list = make([]interface{}, a, a)

	for i := range list {
		list[i] = cc1
		cc1++
	}

	return list, nil
}

func listFunc3(w *batch.Work, avail int) ([]interface{}, error) {
	a := rand.Intn(avail)
	utility.PrintLog(bcncommon.SystemLogError, "listFunc3->avail", avail)
	utility.PrintLog(bcncommon.SystemLogError, "listFunc3->list len", a)

	var list []interface{}
	list = make([]interface{}, a, a)

	for i := range list {
		list[i] = cc3
		cc3++
	}

	return list, nil
}

func workFunc1(w *batch.Work, workCtx context.Context, arg interface{}) error {
	utility.PrintLog(bcncommon.SystemLogError, "workFunc1->start", arg)
	r := rand.Intn(4)
	time.Sleep(time.Duration(r) * time.Second)
	utility.PrintLog(bcncommon.SystemLogError, "workFunc1->end", arg)

	return nil
}

func timerFunc2(w *batch.Work, workCtx context.Context) (time.Duration, error) {
	utility.PrintLog(bcncommon.SystemLogError, "timerFunc2->start")
	r := rand.Intn(6)
	time.Sleep(time.Duration(r) * time.Second)
	utility.PrintLog(bcncommon.SystemLogError, "timerFunc2->end")

	return time.Duration(2000), nil
}

func workFunc3(w *batch.Work, workCtx context.Context, arg interface{}) error {
	utility.PrintLog(bcncommon.SystemLogError, "workFunc3->start", arg)
	r := rand.Intn(10)
	timer := time.NewTimer(time.Duration(r) * time.Second)

loop:
	for {
		select {
		case <-timer.C:
			break loop

		case <-workCtx.Done():
			timer.Stop()
			utility.PrintLog(bcncommon.SystemLogError, "workFunc1->Canceled", arg)
			break loop
		}
	}

	utility.PrintLog(bcncommon.SystemLogError, "workFunc1->end", arg)

	return nil
}
