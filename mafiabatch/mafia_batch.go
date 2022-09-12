package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"gorm.io/gorm"
	"strings"
	"time"
)

const mgrWorkPeriod = 1 * time.Minute
const limit = 20
const workStateError = -1

const (
	blkchnDvCdKlaytn = "BC00100001"
	blkchnDvCdEth    = "BC00100002"

	coinTknCdEth    = "BC00200001"
	coinTknCdKlaytn = "BC00200002"
	coinTknCdMafi   = "BC00200003"

	smctrtCdERC20  = "BC00300001"
	smctrtCdERC721 = "BC00300002"
	//smctrtCdERC1155 = "BC00300003"

	trmsDvCdCoin  = "WL00200001"
	trmsDvCdERC20 = "WL00200002"

	trsnKindCdCoin  = "BT00700001"
	trsnKindCdNft   = "BT00700002"
	trsnKindCdERC20 = "BT00700003"

	trmsStCdPen  = "WL00300001"
	trmsStCdSuc  = "WL00300002"
	trmsStCdFail = "WL00300003"

	bachProcStCdProcessing = "BT00500001"
	bachProcStCdSuc        = "BT00500002"
	bachProcStCdFail       = "BT00500003"

	bachExecJobCdFeeCharging     = "BT00600001"
	bachExecJobCdApprove         = "BT00600002"
	bachExecJobCdCoinTknTransfer = "BT00600003"
	bachExecJobCdNftTransfer     = "BT00600004"

	// internal use
	bachExecJobCdInit    = ""
	bachExecJobCdRestart = "restart"
	bachExecJobCdClear   = "clear"
)

const (
	parsingFail = iota
	parsingSuc
	parsingReceipt
)

type bachJob struct {
	BachExecCd      string    `json:"batch_execu_code" gorm:"primary_key; column:bach_exec_cd"` //배치실행코드
	BachExecInsttCd string    `json:"batch_execu_instrt_code" gorm:"column:bach_exec_instt_cd"` //배치실행지시코드
	BachExecCycCd   string    `json:"batch_execu_cycle_code" gorm:"column:bach_exec_cyc_cd"`    //배치실행주기코드
	ExecStrHr       string    `json:"execu_start_hour" gorm:"column:exec_str_hr"`               //실행시작시간
	Execdt          time.Time `json:"exedate" gorm:"column:execdt"`                             //실행일
	BachExecStCd    string    `json:"batch_execu_state_code" gorm:"column:bach_exec_st_cd"`     //배치실행상태코드
	BachValue       string    `json:"bathc_value" gorm:"column:bach_value"`                     // 배치값
}

type workContext struct {
	name          string
	bachExecCd    string
	bachExecCycCd string
	execStrHr     string
	tm2Exec       time.Time
	tmExeced      time.Time
	setFunc       func(*batch.Batch, string, string, string) (*batch.Work, error)
	reqState      int
	lastState     int
	w             *batch.Work
}

var mgrWork *batch.Work

//////////////////////////////////////////////////////////////////////////////////////
// REGISTER WORKS HERE!!!
var initList = []workContext{
	{name: "AccountSync", setFunc: setWork4AccountSync, bachExecCd: "BT00100001"},
	{name: "KlaytnNodeSync", setFunc: setWork4KlaytnNodeSync, bachExecCd: "BT00100002"},
	{name: "KlaytnTrsnMonitor", setFunc: setWork4KlaytnTrsnMoni, bachExecCd: "BT00100003"},
	{name: "StakingRewardCalc", setFunc: setWork4StakingReward, bachExecCd: "BT00100004"},
	//{name: "StakingRewardAlarm", setFunc: setWork4StakingRewardAlarm, bachExecCd: "BT00100005"},
	{name: "KlaytnJobLauncher", setFunc: setWork4KlaytnJobLauncher, bachExecCd: "BT00100006"},
	//{name: "EthNodeSync", setFunc: setWork4EthNodeSync},
}

///////////////////////////////////////////////////////////////////////////////////

func SetWorks(b *batch.Batch) (err error) {
	if mgrWork != nil {
		return errors.New("already launched")
	}

	// create workMgr work
	mgrWork, err = b.NewTimerWork(1*time.Second, workMgrTimerFunc, "WorkMgr")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWorks->NewTimerWork", err)
		return err
	}

	mgrWork.SetArg(initList)

	return nil
}

func workMgrTimerFunc(w *batch.Work, ctx context.Context) (delay time.Duration, err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "workMgrTimerFunc", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	_ = ctx
	delay = mgrWorkPeriod

	workList := w.GetArg().([]workContext)

	db := w.MustGet("db").(*gorm.DB)

	var bachJobs []bachJob
	dbBachJobs := db.Table("bach_job").Select("*")
	dbBachJobs = dbBachJobs.Limit(limit).Find(&bachJobs)
	if dbBachJobs.Error != nil {
		return delay, dbBachJobs.Error
	}

	if len(bachJobs) >= limit {
		utility.PrintLog(bcncommon.SystemLogWarn, "workMgrTimerFunc", "running", limit, "batch jobs? or any problem in db? if you are running 20+ batch jobs, you need to increase 'limit' number in 'mafia_batch.go' file.")
	}

	// set batch job instruction (from db to workList)
	for _, job := range bachJobs {
		work := findJobFromJobList(job.BachExecCd, workList)
		if work == nil {
			continue
		}

		bChanged := false // flag for state change

		// check if workItem's status is changed
		if work.w != nil {
			curState := work.w.GetState()
			if work.lastState != curState {
				if work.reqState == batch.StateRunning && work.lastState == batch.StateRunning && (curState != batch.StateRunning && curState != batch.StateDone) {
					utility.PrintLog(bcncommon.SystemLogError, "workMgrTimerFunc->stateCheck", "unexpected-stop happened in "+work.name)
				}

				if !(work.reqState == batch.StateStopped && work.lastState == batch.StateStopping && curState == batch.StateStopped) {
					work.lastState = curState
					bChanged = true
				}
			}
		}

		switch job.BachExecInsttCd {
		case "BT00200001": // run
			work.reqState = batch.StateRunning
			if strings.Compare(job.BachExecCycCd, "BT00300003") == 0 { // cycle code: day
				if strings.Compare(job.BachExecCycCd, work.bachExecCycCd) != 0 || strings.Compare(job.ExecStrHr, work.execStrHr) != 0 {
					work.bachExecCycCd = job.BachExecCycCd
					work.execStrHr = job.ExecStrHr

					now := time.Now()
					dur, parseErr := time.ParseDuration(job.ExecStrHr)
					if parseErr != nil {
						utility.PrintLog(bcncommon.SystemLogError, "workMgrTimerFunc->ParseDuration", parseErr)
						break
					}

					work.tm2Exec = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Add(dur)
					if now.After(work.tm2Exec) {
						work.tm2Exec = work.tm2Exec.AddDate(0, 0, 1)
					}
				}
			} else { // not scheduled jobs... meaning jobs should be always running
				if work.lastState != batch.StateRunning {
					if work.w == nil {
						work.w, err = work.setFunc(w.GetBatch(), work.name, work.bachExecCd, job.BachValue)
						if err == nil {
							work.lastState = work.w.GetState()
							work.tmExeced = time.Now()
							bChanged = true
						} else {
							work.lastState = workStateError
							utility.PrintLog(bcncommon.SystemLogError, "workMgrTimerFunc->setFunc", "failed to setFunc '"+work.name+"'. err:", err)
						}
					} else {
						err = work.w.Run()
						if err == nil {
							work.lastState = work.w.GetState()
							work.tmExeced = time.Now()
							bChanged = true
						} else {
							work.lastState = workStateError
							utility.PrintLog(bcncommon.SystemLogError, "workMgrTimerFunc->Run", "failed to run '"+work.name+"'. err:", err)
						}
					}
				}
			}

		case "BT00200002": // stop
			work.reqState = batch.StateStopped
			if work.lastState != batch.StateStopped && work.lastState != batch.StateStopping && work.lastState != batch.StateDone {
				if work.w == nil {
					work.lastState = batch.StateStopped
					bChanged = true
				} else {
					err = work.w.Stop()
					if err == nil || err.Error() == "wrong state to stop" {
						work.lastState = work.w.GetState()
						bChanged = true
					} else {
						work.lastState = workStateError
					}
				}
			}

		default:
			utility.PrintLog(bcncommon.SystemLogError, "workMgrTimerFunc", "unknown 'BachExecInsttCd':"+job.BachExecInsttCd)
			continue
		}

		if bChanged {
			updStr := map[string]interface{}{}

			if work.lastState == batch.StateRunning && strings.Compare(job.BachExecStCd, "BT00400001") != 0 {
				updStr["bach_exec_st_cd"] = "BT00400001"
			} else if work.lastState != batch.StateRunning && strings.Compare(job.BachExecStCd, "BT00400002") != 0 {
				updStr["bach_exec_st_cd"] = "BT00400002"
			}

			if !work.tmExeced.IsZero() && !work.tmExeced.Equal(job.Execdt) {
				updStr["execdt"] = work.tmExeced
			}

			if len(updStr) > 0 {
				dbUpdate := db.Table("bach_job")
				dbUpdate = dbUpdate.Where("bach_exec_cd = ?", job.BachExecCd)
				dbUpdate = dbUpdate.Updates(updStr)
				if dbUpdate.Error != nil {
					utility.PrintLog(bcncommon.SystemLogError, "workMgrTimerFunc", "failed to update 'bach_job' table. err:", dbUpdate.Error)
				}
			}
		}
	}

	return delay, nil
}

func findJobFromJobList(execCd string, list []workContext) *workContext {
	for i := 0; i < len(list); i++ {
		if strings.Compare(execCd, list[i].bachExecCd) == 0 {
			return &list[i]
		}
	}

	return nil
}

// utility functions
func updateRedis(key string, value interface{}) (err error) { // pass pointer of data for value
	defer func(err *error) {
		r := recover()
		if r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "updateRedis->RedisInit", r)
			*err = errors.New("panic recovered while initializing redis")
		}
	}(&err)

	rClient := utility.RedisInit()
	if rClient == nil {
		utility.PrintLog(bcncommon.SystemLogError, "updateRedis->RedisInit", "failed to initialize REDIS")
		return errors.New("failed to initialize REDIS")
	}

	err = rClient.SetKey(key, value, 0)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "updateRedis->SetKey", err)
		return err
	}

	rClient.Close()
	return err
}

func updateBachValue(db *gorm.DB, bachExecCd, bachValue string) error {
	dbUpdate := db.Table("bach_job")
	dbUpdate = dbUpdate.Where("bach_exec_cd = ?", bachExecCd)
	dbUpdate = dbUpdate.Update("bach_value", bachValue)
	return dbUpdate.Error
}
