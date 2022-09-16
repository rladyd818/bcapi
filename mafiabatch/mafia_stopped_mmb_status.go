package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"gorm.io/gorm"
	"io"
	"strconv"
	"time"
)

const stoppedMmbStatDelay = 300 * time.Millisecond
const stoppedMmbStatDelayOnError = 3 * time.Second

const maxCumErrNum = 5

type stoppedMmbStatCtx struct {
	bachExecCd string
	refTm      time.Time
	total      int
	done       int
	cumErrNum  int
}

func setWork4StoppedMmbStat(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "setWork4StoppedMmbStat", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	workCtx := stoppedMmbStatCtx{
		bachExecCd: bachExecCd,
		refTm:      workArg.(bachCycJobInfo).refTm,
	}

	w, err = b.NewTimerWork(stoppedMmbStatDelay, stoppedMmbStatTimerFunc, workName)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4StoppedMmbStat->NewTimerWork", err)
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
			utility.PrintLog(bcncommon.SystemLogError, "stoppedMmbStatTimerFunc", "PANIC...", r)
			if workCtx.cumErrNum >= maxCumErrNum {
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

	dbUpd := db.Table("mmb_ntry_cart")
	dbUpd = dbUpd.Where("cart_ntry_st_cd = 'CA00300005' AND stop_enddt < ?", workCtx.refTm)
	dbUpd = dbUpd.Limit(limit).Updates(updStr)
	if dbUpd.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "stoppedMmbStatTimerFunc->dbList", "failed to update... err:", dbUpd.Error)
		workCtx.cumErrNum++
		if workCtx.cumErrNum >= maxCumErrNum {
			return 0, batch.ErrStateError
		} else {
			return delay, dbUpd.Error
		}
	}

	if dbUpd.RowsAffected < int64(limit) {
		err = updateBachValue(db, workCtx.bachExecCd, workCtx.refTm.Format(timeFormatString))
		if err == nil {
			return 0, io.EOF
		} else {
			return stoppedMmbStatDelayOnError, err
		}
	} else {
		workCtx.done += int(dbUpd.RowsAffected)
		err = updateBachValue(db, workCtx.bachExecCd, strconv.Itoa(workCtx.done))
		return stoppedMmbStatDelay, err
	}
}
