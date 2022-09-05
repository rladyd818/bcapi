package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/go-redis/redis"
	"gorm.io/gorm"
	"strings"
	"time"
)

const redisReqKeyPrefix = "workReq_"
const redisStatusKeyPrefix = "workStatus_"
const timeFormatString = "2006-01-02 15:04:05"
const mgrWorkPeriod = 30 * time.Second

const mgrDbMode = "redis"

//const mgrDbMode = "db"

const (
	blkchnDvCdKlaytn = "BC00100001"
	blkchnDvCdEth    = "BC00100002"

	coinTknCdEth    = "BC00200001"
	coinTknCdKlaytn = "BC00200002"
	coinTknCdMafi   = "BC00200003"

	smctrtCdERC20   = "BC00300001"
	smctrtCdERC721  = "BC00300002"
	smctrtCdERC1155 = "BC00300003"
	smctrtCdStaking = "BC00300004"

	trmsDvCdCoin  = "WL00200001"
	trmsDvCdERC20 = "WL00200002"

	trsnKindCdCoin  = "BT00700001"
	trsnKindCdNft   = "BT00700002"
	trsnKindCdERC20 = "BT00700003"

	trmsStCdPen  = "WL00300001"
	trmsStCdSuc  = "WL00300002"
	trmsStCdFail = "WL00300003"

	inoutDvCdIn  = "CM00600001"
	inoutDvCdOut = "CM00600002"

	bachExecInsttCdRun  = "BT00200001"
	bachExecInsttCdStop = "BT00200002"

	bachExecCycCdMin  = "BT00300001"
	bachExecCycCdHour = "BT00300002"
	bachExecCycCdDay  = "BT00300003"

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

type workContext struct {
	name       string
	setFunc    func(*batch.Batch, string) (*batch.Work, error)
	req        workReq
	status     workStatus
	w          *batch.Work
	bAutoStart bool
	key        string
}

type scheContext struct {
	name        string
	setScheFunc func(*batch.Batch, string) (*batch.Schedule, error)
	status      workStatus
	s           *batch.Schedule
}

type workReq struct {
	Req     string `json:"req"`
	TmAtReq string `json:"req_time"`
}

type workStatus struct {
	Stat     string `json:"status"`
	TmAtStat string `json:"status_time"`
}

var mgrWork *batch.Work
var bachExecCdString string

//////////////////////////////////////////////////////////////////////////////////////
// REGISTER WORKS HERE!!!
var workList = []workContext{
	{name: "AccountSync", setFunc: setWork4AccountSync, key: "BT00100001", bAutoStart: true},
	//{name: "EthNodeSync", setFunc: setWork4EthNodeSync},
	//{name: "KlaytnNodeSync", setFunc: setWork4KlaytnNodeSync, key: "BT00100002"},
	{name: "KlaytnTrsnMonitor", setFunc: setWork4KlaytnTrsnMoni, key: "BT00100003"},
	{name: "KlaytnJobLauncher", setFunc: setWork4KlaytnJobLauncher, key: "BT00100006", bAutoStart: true},
	//{name: "StakingRewardCalc", setFunc: setWork4StakingReward, key: "BT00100004"},
}

var scheList = []scheContext{
	//{name: "StakingRewardCalc", setScheFunc: setSchedule4StakingReward},
}

///////////////////////////////////////////////////////////////////////////////////

func SetWorks(b *batch.Batch) error {
	var err error
	now := time.Now().Format(timeFormatString)

	if strings.Compare(mgrDbMode, "redis") == 0 {
		// init workList status
		for idx := 0; idx < len(workList); idx++ {
			workList[idx].status.Stat = "stopped"
			workList[idx].status.TmAtStat = now
			if workList[idx].bAutoStart {
				workList[idx].req.Req = "run"
				workList[idx].w, err = workList[idx].setFunc(b, workList[idx].name)
				if err == nil {
					workList[idx].status.Stat = workList[idx].w.GetStateString()
				} else {
					utility.PrintLog(bcncommon.SystemLogError, "SetWorks->setFunc:"+workList[idx].name, err)
					workList[idx].status.Stat = "error"
				}
			}
		}

		// run scheList
		for idx := 0; idx < len(scheList); idx++ {
			scheList[idx].s, err = scheList[idx].setScheFunc(b, scheList[idx].name)
			if err == nil {
				//scheList[idx].status.Stat = scheList[idx].s.GetStateString()
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "SetWorks->setScheFunc:"+scheList[idx].name, err)
				scheList[idx].status.Stat = "error"
			}
		}

		// create workMgr work
		mgrWork, err = b.NewTimerWork(1*time.Second, workMgrTimerFuncUsingRedis, "WorkMgr")
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWorks->NewTimerWork", err)
			return err
		}
	} else if strings.Compare(mgrDbMode, "db") == 0 {
		// init workList status
		for idx := 0; idx < len(workList); idx++ {
			workList[idx].status.Stat = "stopped"
			workList[idx].status.TmAtStat = now
			if workList[idx].bAutoStart {
				workList[idx].req.Req = "run"
				workList[idx].w, err = workList[idx].setFunc(b, workList[idx].name)
				if err == nil {
					workList[idx].status.Stat = workList[idx].w.GetStateString()
				} else {
					utility.PrintLog(bcncommon.SystemLogError, "SetWorks->setFunc:"+workList[idx].name, err)
					workList[idx].status.Stat = "error"
				}
			}
			if strings.Compare(workList[idx].key, "") == 0 {
				if idx == 0 {
					bachExecCdString = workList[idx].key
				} else {
					bachExecCdString += ", " + workList[idx].key
				}
			}
		}

		// create workMgr work
		mgrWork, err = b.NewTimerWork(1*time.Second, workMgrTimerFuncUsingDb, "WorkMgr")
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWorks->NewTimerWork", err)
			return err
		}
	} else {
		return errors.New("unknown workMgr mode. Please check it")
	}

	return nil
}

func workMgrTimerFuncUsingRedis(w *batch.Work, ctx context.Context) (delay time.Duration, err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "workMgrTimerFunc", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	delay = mgrWorkPeriod

	rClient := utility.RedisInit()
	if rClient == nil {
		utility.PrintLog(bcncommon.SystemLogError, "workMgrFunc->RedisInit", "failed to initialize REDIS")
		return mgrWorkPeriod, errors.New("failed to initialize REDIS")
	}
	defer rClient.Close()

	for idx := 0; idx < len(workList); idx++ {
		workItem := &workList[idx]

		bChanged := false // flag for status change

		// check if workItem's status is changed
		if workItem.w != nil {
			curStatus := workItem.w.GetStateString()
			if workItem.status.Stat != curStatus {
				utility.PrintLog(bcncommon.SystemLogTrace, "workMgrFunc->statusCheck:"+workItem.name, "status changed: "+workItem.status.Stat+" -> "+curStatus)
				if workItem.req.Req == "run" && workItem.status.Stat == "running" && curStatus != "running" {
					utility.PrintLog(bcncommon.SystemLogError, "workMgrFunc->statusCheck", "something happened in ", workItem.name)
				}

				workItem.status.Stat = curStatus
				bChanged = true
			}
		}

		err := rClient.GetKey(redisReqKeyPrefix+workItem.name, &workItem.req)
		if err == redis.Nil {
			//utility.PrintLog(bcncommon.SystemLogTrace, "workMgrFunc->GetKey:"+workItem.name, "no key to launch")
			continue
		} else if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "workMgrFunc->GetKey:"+workItem.name, err)
			continue
		}

		if workItem.req.Req == "run" && workItem.status.Stat != "running" {
			bChanged = true

			if workItem.w == nil {
				workItem.w, err = workItem.setFunc(w.GetBatch(), workItem.name)
				if err == nil {
					workItem.status.Stat = workItem.w.GetStateString()
				} else {
					utility.PrintLog(bcncommon.SystemLogError, "workMgrFunc->setFunc:"+workItem.name, err)
					workItem.status.Stat = "error"
				}
			} else {
				err = workItem.w.Run()
				if err != nil {
					workItem.status.Stat = "error"
				} else {
					workItem.status.Stat = workItem.w.GetStateString()
				}
			}
		} else if workItem.req.Req == "stop" && (workItem.status.Stat != "stopped" && workItem.status.Stat != "stopping") {
			bChanged = true

			if workItem.w == nil {
				// nothing to do and should not be happened
				utility.PrintLog(bcncommon.SystemLogError, "workMgrFunc->statusCheck:"+workItem.name, "[FATAL] something went wrong. this should not be happened")
				continue
			}

			err = workItem.w.Stop()
			if err == nil || err.Error() == "wrong state to stop" {
				workItem.status.Stat = workItem.w.GetStateString()
			} else {
				workItem.status.Stat = "error"
			}
		}

		if bChanged {
			workItem.status.TmAtStat = time.Now().Format(timeFormatString)
			rClient.SetKey(redisStatusKeyPrefix+workItem.name, &workItem.status, 0)
		}
	}

	return mgrWorkPeriod, nil
}

func updateRedis(key string, value interface{}) (err error) { // pass pointer of data for value
	err = nil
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

func workMgrTimerFuncUsingDb(w *batch.Work, ctx context.Context) (delay time.Duration, err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "workMgrTimerFunc", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	delay = mgrWorkPeriod

	type bachJob struct {
		BachExecCd      string
		BachExecInsttCd string
		BachExecCycCd   string
		execStrHr       string
		execdt          time.Time
	}
	var bachJobList []bachJob

	db := w.MustGet("db").(*gorm.DB)
	d := db.Table("bach_job")
	d = d.Select("bach_exec_cd, bach_exec_instt_cd, bach_exec_cyc_cd, exec_str_hr, execdt")
	d = d.Where("bach_exec_cd IN (?)", bachExecCdString)
	tx := d.Find(&bachJobList)
	if tx.Error != nil {
		return delay, errors.New("failed to get batch job list")
	}

	for idx := 0; idx < len(workList); idx++ {
		workItem := &workList[idx]

		bChanged := false // flag for status change

		// check if workItem's status is changed
		if workItem.w != nil {
			curStatus := workItem.w.GetStateString()
			if workItem.status.Stat != curStatus {
				utility.PrintLog(bcncommon.SystemLogTrace, "workMgrFunc->statusCheck:"+workItem.name, "status changed: "+workItem.status.Stat+" -> "+curStatus)
				if workItem.req.Req == "run" && workItem.status.Stat == "running" && curStatus != "running" {
					utility.PrintLog(bcncommon.SystemLogError, "workMgrFunc->statusCheck", "something happened in ", workItem.name)
				}

				workItem.status.Stat = curStatus
				bChanged = true
			}
		}

		jobId := func() int {
			for i, job := range bachJobList {
				if job.BachExecCd == workItem.key {
					return i
				}
			}
			return -1
		}()

		if jobId < 0 {
			continue // no key to handle it
		}

		if workItem.req.Req == "run" && workItem.status.Stat != "running" {
			bChanged = true

			if workItem.w == nil {
				workItem.w, err = workItem.setFunc(w.GetBatch(), workItem.name)
				if err == nil {
					workItem.status.Stat = workItem.w.GetStateString()
				} else {
					utility.PrintLog(bcncommon.SystemLogError, "workMgrFunc->setFunc:"+workItem.name, err)
					workItem.status.Stat = "error"
				}
			} else {
				err = workItem.w.Run()
				if err != nil {
					workItem.status.Stat = "error"
				} else {
					workItem.status.Stat = workItem.w.GetStateString()
				}
			}
		} else if workItem.req.Req == "stop" && (workItem.status.Stat != "stopped" && workItem.status.Stat != "stopping") {
			bChanged = true

			if workItem.w == nil {
				// nothing to do and should not be happened
				utility.PrintLog(bcncommon.SystemLogError, "workMgrFunc->statusCheck:"+workItem.name, "[FATAL] something went wrong. this should not be happened")
				continue
			}

			err = workItem.w.Stop()
			if err == nil || err.Error() == "wrong state to stop" {
				workItem.status.Stat = workItem.w.GetStateString()
			} else {
				workItem.status.Stat = "error"
			}
		}

		if bChanged {
			workItem.status.TmAtStat = time.Now().Format(timeFormatString)
			//rClient.SetKey(redisStatusKeyPrefix+workItem.name, &workItem.status, 0)
		}
	}

	return mgrWorkPeriod, nil
}
