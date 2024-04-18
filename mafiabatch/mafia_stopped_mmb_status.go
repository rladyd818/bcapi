package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"gorm.io/gorm"
	"io"
	"time"
)

const stoppedMmbStatDelay = 300 * time.Millisecond
const stoppedMmbStatDelayOnError = 3 * time.Second
const stoppedMmbStatMaxCumErrNum = 5

type stoppedMmbStatCtx struct {
	bachExecCd string
	refTm      time.Time
	total      int
	done       int
	cumErrNum  int
}

func setWork4StoppedMmbStat(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4StoppedMmbStat", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	workCtx := stoppedMmbStatCtx{
		bachExecCd: bachExecCd,
		refTm:      workArg.(time.Time),
	}

	w, err = b.NewTimerWork(stoppedMmbStatDelay, stoppedMmbStatTimerFunc, workName)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4StoppedMmbStat->NewTimerWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func stoppedMmbStatTimerFunc(w *batch.Work, ctx context.Context) (delay time.Duration, err error) {
	_ = ctx
	delay = stoppedMmbStatDelay
	limit := 10
	workCtx := w.GetArg().(*stoppedMmbStatCtx)

	defer func() {
		if r := recover(); r != nil {
			workCtx.cumErrNum++
			utility.PrintLog(nil, bcncommon.SystemLogError, "stoppedMmbStatTimerFunc", "PANIC...", r)
			if workCtx.cumErrNum >= stoppedMmbStatMaxCumErrNum {
				delay = 0
				err = batch.ErrStateError
			} else {
				delay = stoppedMmbStatDelayOnError
				err = errors.New("panic recovered")
			}
		}
	}()

	db := w.MustGet("db").(*gorm.DB)

	updStr := map[string]interface{}{
		"cart_ntry_st_cd": "CA00300004",
		"stop_reledt":     gorm.Expr("now()"),
		"moddt":           gorm.Expr("now()"),
		"modifr":          "",
	}

	if testMode == testModeFull {
		dbUpd := db.Table("mmb_ntry_cart_info")
		dbUpd = dbUpd.Where("cart_ntry_st_cd = 'CA00300005' AND stop_enddt < ?", workCtx.refTm)
		dbUpd = dbUpd.Limit(limit).Updates(updStr)
		if dbUpd.Error != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "stoppedMmbStatTimerFunc->dbList", "failed to update... err:", dbUpd.Error)
			workCtx.cumErrNum++
			if workCtx.cumErrNum >= stoppedMmbStatMaxCumErrNum {
				return 0, batch.ErrStateError
			} else {
				return delay, dbUpd.Error
			}
		}

		workCtx.done += int(dbUpd.RowsAffected)
		if dbUpd.RowsAffected < int64(limit) {
			return 0, io.EOF
		} else {
			return stoppedMmbStatDelay, nil
		}
	}
	return 0, io.EOF
}
