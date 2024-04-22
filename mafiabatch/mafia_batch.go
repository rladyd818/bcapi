package mafiabatch

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"gorm.io/gorm"
	"io"
	"strconv"
	"strings"
	"time"
)

const mgrWorkPeriod = 5 * time.Second
const mgrWorkCheckJobPeriod = 1 * time.Minute
const mgrWorkRetryPeriod = 3 * time.Minute
const bachJobLimit = 20
const timeFormatString = "2006-01-02 15:04:05"

const (
	blkchnDvCdKlaytn  = "BC00100001"
	blkchnDvCdEth     = "BC00100002"
	blkchnDvCdPolygon = "BC00100003"

	coinTknCdEth     = "BC00200001"
	coinTknCdKlaytn  = "BC00200002"
	coinTknCdMafi    = "BC00200003"
	coinTknCdReap    = "BC00200005"
	coinTknCdPolygon = "BC00200006"

	smctrtCdUnionERC1155 = "BC00300005"
	smctrtCdMafiKIP7     = "BC00300006"
	smctrtCdReapERC20    = "BC00300007"

	// 스마트컨트랙트상태코드
	smctrtStReg         = "BC00400001" //등록
	smctrtStUnused      = "BC00400002" //미사용
	smctrtStDel         = "BC00400003" //삭제
	smctrtStDeployReady = "BC00400004" //배포준비중
	smctrtStDeploying   = "BC00400005" //배포중
	smctrtStDeployed    = "BC00400006" //배포완료

	cartSmctrtCdERC20   = "BC01000001"
	cartSmctrtCdERC721  = "BC01000002"
	cartSmctrtCdERC1155 = "BC01000003"
	cartSmctrtCdKIP7    = "BC01000004"

	// 배치실행상태코드
	bachExecStIng  = "BT00400001" //실행중
	bachExecStIdle = "BT00400002" //대기중

	trmsDvCdCoin  = "WL00200001"
	trmsDvCdERC20 = "WL00200002"

	trsnKindCdCoin  = "BT00700001"
	trsnKindCdNft   = "BT00700002"
	trsnKindCdERC20 = "BT00700003"
	trsnKindCdMint  = "intMint"
	trsnKindCdBurn  = "intBurn"
	trsnKindCdOther = "intOther"

	trmsStCdTransmitting = "WL00300001"
	trmsStCdSuc          = "WL00300002"
	trmsStCdFail         = "WL00300003"

	bachExecJobCdFeeCharging     = "BT00600001"
	bachExecJobCdApprove         = "BT00600002"
	bachExecJobCdCoinTknTransfer = "BT00600003"
	bachExecJobCdNftTransfer     = "BT00600004"

	bachExecCycCdMin  = "BT00300001"
	bachExecCycCdHour = "BT00300002"
	bachExecCycCdDay  = "BT00300003"

	bachProcStCdProcessing = "BT00500001"
	bachProcStCdSuc        = "BT00500002"
	bachProcStCdFail       = "BT00500003"

	// NFT카드스테이킹상태코드
	nftCrdStkgStReg   = "NF00400001" //스테이킹등록
	nftCrdStkgStCancl = "NF00400002" //스테이킹등록해제

	// 지갑상태코드
	wltStUsing  = "WL00100001" //사용
	wltStUnUsed = "WL00100002" //미사용
	wltStStop   = "WL00100003" //정지

	// internal use
	bachTrackingRedisKeyPrefix    = "Trk_"
	bachTrackingRedisKeyPrefixLen = len(bachTrackingRedisKeyPrefix)
	bachFailedRedisKeyPrefix      = "ERR_"

	bachExecJobCdInit         = ""
	bachExecJobCdClear        = "clear"
	bachExecJobCdClearOnError = "clear on error"

	smctrtTpERC721  = "ERC721"
	smctrtTpERC1155 = "ERC1155"
)

const (
	parsingFail = iota
	parsingSuc
	parsingReceipt
)

type bachJob struct {
	BachExecCd      string    `json:"batch_execu_code" gorm:"primary_key; column:bach_exec_cd"` // 배치실행코드
	BachExecInsttCd string    `json:"batch_execu_instrt_code" gorm:"column:bach_exec_instt_cd"` // 배치실행지시코드
	BachExecCycCd   string    `json:"batch_execu_cycle_code" gorm:"column:bach_exec_cyc_cd"`    // 배치실행주기코드
	ExecStrHr       string    `json:"execu_start_hour" gorm:"column:exec_str_hr"`               // 실행시작시간
	Execdt          time.Time `json:"exedate" gorm:"column:execdt"`                             // 실행일
	BachExecStCd    string    `json:"batch_execu_state_code" gorm:"column:bach_exec_st_cd"`     // 배치실행상태코드
	BachValue       string    `json:"bathc_value" gorm:"column:bach_value"`                     // 배치값
}

type workContext struct {
	name          string
	bachExecCd    string
	bachExecCycCd string
	execStrHr     string
	refTm         time.Time
	tm2Exec       time.Time
	tmExeced      time.Time
	setFunc       func(*batch.Batch, string, string, interface{}) (*batch.Work, error) // *batch.Batch, workName, bachExecCd, arg
	reqState      int
	lastState     int
	w             *batch.Work
}

type workMgrCtx struct {
	tm2DbQuery time.Time
	workList   *[]workContext
	dbWhereStr string
}

type testModeType string

const (
	debugModeFlag                 = false
	testModeFull     testModeType = "FULL"
	testModeReadOnly testModeType = "READONLY"
)

var (
	mgrWork  *batch.Work
	timeZone *time.Location

	testMode testModeType
)

func SetWorks(b *batch.Batch) (err error) {
	// 테스트모드 설정 - testModeFull = 모두 정상실행됨
	testMode = testModeFull
	// -lsm=LOC 로컬모드이면 testModeReadOnly 블록체인 트랜잭션 및 DB 사용하지 않음
	if debugModeFlag {
		testMode = testModeReadOnly
	}

	var workList []workContext

	switch app.GetConfig().SystemRunMode {
	case bcncommon.SystemRunModeMafiaBatch:
		workList = []workContext{
			{name: "AccountSync", setFunc: setWork4AccountSync, bachExecCd: "BT00100001"},
			{name: "KlaytnNodeSync", setFunc: setWork4KlaytnNodeSync, bachExecCd: "BT00100002"},
			{name: "KlaytnTrsnMonitor", setFunc: setWork4KlaytnTrsnMoni, bachExecCd: "BT00100003"},
			{name: "StakingRewardCalc", setFunc: setWork4StakingReward, bachExecCd: "BT00100004"},
			{name: "KlaytnExtNftSync", setFunc: setWork4KlaytnExtNftSync, bachExecCd: "BT00100005"},
			{name: "KlaytnJobLauncher", setFunc: setWork4KlaytnJobLauncher, bachExecCd: "BT00100006"},
			{name: "StoppedMemberStatus", setFunc: setWork4StoppedMmbStat, bachExecCd: "BT00100007"},
			{name: "CoinPriceSync", setFunc: setWork4CoinPriceSync, bachExecCd: "BT00100008"},
			{name: "EthNodeSync", setFunc: setWork4EthNodeSync, bachExecCd: "BT00100009"},
			{name: "EthTrsnMonitor", setFunc: setWork4EthTrsnMoni, bachExecCd: "BT00100010"},
			{name: "EthExtNftSync", setFunc: setWork4EthExtNftSync, bachExecCd: "BT00100011"},
			{name: "EthJobLauncher", setFunc: setWork4EthJobLauncher, bachExecCd: "BT00100012"},
			{name: "PolygonNodeSync", setFunc: setWork4PolygonNodeSync, bachExecCd: "BT00100013"},
			{name: "PolygonTrsnMonitor", setFunc: setWork4PolygonTrsnMoni, bachExecCd: "BT00100014"},
			{name: "PolygonJobLauncher", setFunc: setWork4PolygonJobLauncher, bachExecCd: "BT00100015"},
		}

	// case bcncommon.SystemRunModeMafiaBatchKlaytn:
	//	workList = []workContext{
	//		{name: "AccountSync", setFunc: setWork4AccountSync, bachExecCd: "BT00100001"},
	//		{name: "KlaytnNodeSync", setFunc: setWork4KlaytnNodeSync, bachExecCd: "BT00100002"},
	//		{name: "KlaytnTrsnMonitor", setFunc: setWork4KlaytnTrsnMoni, bachExecCd: "BT00100003"},
	//		{name: "StakingRewardCalc", setFunc: setWork4StakingReward, bachExecCd: "BT00100004"},
	//		{name: "KlaytnExtNftSync", setFunc: setWork4KlaytnExtNftSync, bachExecCd: "BT00100005"},
	//		{name: "KlaytnJobLauncher", setFunc: setWork4KlaytnJobLauncher, bachExecCd: "BT00100006"},
	//		{name: "StoppedMemberStatus", setFunc: setWork4StoppedMmbStat, bachExecCd: "BT00100007"},
	//		{name: "CoinPriceSync", setFunc: setWork4CoinPriceSync, bachExecCd: "BT00100008"},
	//	}
	//
	// case bcncommon.SystemRunModeMafiaBatchEth:
	//	workList = []workContext{
	//		{name: "AccountSync", setFunc: setWork4AccountSync, bachExecCd: "BT00100001"},
	//		{name: "EthNodeSync", setFunc: setWork4EthNodeSync, bachExecCd: "BT00100009"},
	//		{name: "EthTrsnMonitor", setFunc: setWork4EthTrsnMoni, bachExecCd: "BT00100010"},
	//		{name: "EthExtNftSync", setFunc: setWork4EthExtNftSync, bachExecCd: "BT00100011"},
	//		{name: "EthJobLauncher", setFunc: setWork4EthJobLauncher, bachExecCd: "BT00100012"},
	//	}

	default:
		return errors.New("[FATAL] unknown 'system run mode':" + app.GetConfig().SystemRunMode)
	}

	if mgrWork != nil {
		return errors.New("already launched")
	}

	// create workMgr work
	mgrWork, err = b.NewTimerWork(100*time.Millisecond, workMgrTimerFunc, "WorkMgr")
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "SetWorks->NewTimerWork", err)
		return err
	}

	// get time zone
	timeZone = time.Now().Location()

	workCtx := workMgrCtx{tm2DbQuery: time.Now(), workList: &workList}

	if len(*workCtx.workList) == 0 {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "workMgrTimerFunc", "batch job list is empty!")
		return errors.New("wrong batch job list")
	} else if len(*workCtx.workList) > bachJobLimit {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "workMgrTimerFunc", "running", bachJobLimit, "batch jobs... ARE YOU SURE?")
	}

	for idx := 0; idx < len(*workCtx.workList); idx++ {
		(*workCtx.workList)[idx].lastState = batch.StateInited
		if idx == 0 {
			workCtx.dbWhereStr = "bach_exec_cd IN('" + (*workCtx.workList)[idx].bachExecCd
		} else {
			workCtx.dbWhereStr += "', '" + (*workCtx.workList)[idx].bachExecCd
		}

		if idx == len(*workCtx.workList)-1 {
			workCtx.dbWhereStr += "')"
		}
	}

	db := b.MustGet("db").(*gorm.DB)

	if testMode == testModeFull {
		dbUpdate := db.Table("bach_job")
		dbUpdate = dbUpdate.Where(workCtx.dbWhereStr)
		dbUpdate = dbUpdate.Update("bach_exec_st_cd", bachExecStIdle)
		if dbUpdate.Error != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "SetWorks->dbUpdate", "Failed to update bach_job tables. Probably, something wrong in batch job list.")
			return dbUpdate.Error
		}
	}

	mgrWork.SetArg(&workCtx)

	return nil
}

func workMgrTimerFunc(w *batch.Work, ctx context.Context) (delay time.Duration, err error) {
	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	_ = ctx
	delay = mgrWorkPeriod

	db := w.MustGet("db").(*gorm.DB)
	workCtx := w.GetArg().(*workMgrCtx)

	// check if workItem's status is changed
	for idx := 0; idx < len(*workCtx.workList); idx++ {
		work := &(*workCtx.workList)[idx]

		if work.w != nil {
			curState := work.w.GetState()
			if work.lastState != curState {
				updStr := map[string]interface{}{}

				if curState == batch.StateStopped {
					updStr["bach_exec_st_cd"] = "BT00400002"
				} else if curState == batch.StateDone {
					updStr["bach_exec_st_cd"] = "BT00400002"
					updStr["bach_value"] = work.refTm.Format(timeFormatString)
				} else if curState == batch.StateError {
					updStr["bach_exec_st_cd"] = "BT00400002"
				}

				if work.reqState == batch.StateRunning && work.lastState == batch.StateRunning && (curState != batch.StateRunning && curState != batch.StateDone) {
					// need admin alarm
					utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc->stateCheck", "unexpected-stop happened in "+work.name)
				}

				if testMode == testModeFull {
					if len(updStr) > 0 {
						dbUpdate := db.Table("bach_job")
						dbUpdate = dbUpdate.Where("bach_exec_cd = ?", work.bachExecCd)
						dbUpdate = dbUpdate.Updates(updStr)
						if dbUpdate.Error == nil {
							if curState == batch.StateDone {
								if strings.Compare(work.bachExecCycCd, bachExecCycCdHour) == 0 {
									work.refTm = work.refTm.Add(1 * time.Hour)
									work.tm2Exec = work.refTm
									work.w = nil
								} else if strings.Compare(work.bachExecCycCd, bachExecCycCdDay) == 0 {
									work.refTm = work.refTm.AddDate(0, 0, 1)
									work.tm2Exec = work.refTm
									work.w = nil
								}
							} else if curState == batch.StateStopped {
								work.w = nil
							} else if curState == batch.StateError {
								if work.lastState == batch.StateRunning && strings.Compare(work.bachExecCycCd, bachExecCycCdMin) != 0 {
									work.tm2Exec = work.tm2Exec.Add(mgrWorkRetryPeriod)
									work.w = nil
								}
							}

							work.lastState = curState
						} else {
							utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc", "failed to update 'bach_job' table. err:", dbUpdate.Error)
						}
					}
				}
			}

			if work.reqState != curState {
				if !((work.reqState == batch.StateRunning && curState == batch.StateDone) || (work.reqState == batch.StateStopped && curState == batch.StateStopping)) {
					utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc", "something went wrong. reqState:"+strconv.Itoa(work.reqState)+" curSate:"+strconv.Itoa(curState))
				}
			}
		}
	}

	if workCtx.tm2DbQuery.After(time.Now()) {
		return delay, nil
	}
	workCtx.tm2DbQuery = workCtx.tm2DbQuery.Add(mgrWorkCheckJobPeriod)

	var bachJobs []bachJob
	dbBachJobs := db.Table("bach_job").Select("*")
	dbBachJobs = dbBachJobs.Where(workCtx.dbWhereStr)
	dbBachJobs = dbBachJobs.Find(&bachJobs)
	if dbBachJobs.Error != nil {
		return delay, dbBachJobs.Error
	}

	// for test only
	if testMode != testModeFull {
		utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "workMgrTimerFunc", "mafia_batch test mode", "jobs", bachJobs)
		bachJobs[1].BachExecInsttCd = "BT00200001"
	}

	now, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		return delay, errors.New(errMsg)
	}

	// set batch job instruction (from db to workList)
	for _, job := range bachJobs {
		work := findJobFromJobList(job.BachExecCd, *workCtx.workList)
		if work == nil { // unknown batch job... skip... should not be happened
			continue
		}

		updStr := map[string]interface{}{}

		switch job.BachExecInsttCd {
		case "BT00200001": // run
			work.reqState = batch.StateRunning
			if strings.Compare(job.BachExecCycCd, bachExecCycCdMin) == 0 { // when cycle code is 'minute'
				if work.lastState != batch.StateRunning {
					if work.w == nil {
						work.w, err = work.setFunc(w.GetBatch(), work.name, work.bachExecCd, job.BachValue)
						if err == nil {
							work.lastState = batch.StateRunning
							work.tmExeced = now

							updStr["bach_exec_st_cd"] = "BT00400001"
							updStr["execdt"] = work.tmExeced
						} else {
							utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc->setFunc", "failed to setFunc '"+work.name+"'. err:", err)
						}
					} else {
						err = work.w.Run()
						if err == nil {
							work.lastState = batch.StateRunning
							work.tmExeced = now

							updStr["bach_exec_st_cd"] = "BT00400001"
							updStr["execdt"] = work.tmExeced
						} else {
							work.lastState = work.w.GetState()
							utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc->Run", "failed to run '"+work.name+"'. err:", err)
						}
					}
				}
			} else { // when cycle code is NOT 'minute'
				if strings.Compare(job.BachExecCycCd, work.bachExecCycCd) != 0 || strings.Compare(job.ExecStrHr, work.execStrHr) != 0 {
					work.bachExecCycCd = job.BachExecCycCd
					work.execStrHr = job.ExecStrHr

					var lastTm time.Time
					if strings.Compare(job.BachValue, "") == 0 {
						lastTm = now
					} else {
						parsedTm, tmErr := time.ParseInLocation(timeFormatString, job.BachValue, timeZone)
						if tmErr == nil && parsedTm.Before(now) {
							lastTm = parsedTm
						} else {
							lastTm = now
						}
					}

					nextTm, parseErr := calcNextBachTm(work.bachExecCycCd, work.execStrHr, lastTm)
					if parseErr == nil {
						work.refTm = nextTm
						work.tm2Exec = nextTm
					} else {
						// need admin alarm
						utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc->parseBachStrHr", "failed to parse 'execStrHr'. err:"+work.name+"'. err:", parseErr)
					}
				}

				if !now.Before(work.tm2Exec) && work.lastState != batch.StateRunning && work.w == nil {
					work.w, err = work.setFunc(w.GetBatch(), work.name, work.bachExecCd, work.refTm)
					if err == nil {
						work.lastState = batch.StateRunning
						work.tmExeced = now

						updStr["bach_exec_st_cd"] = "BT00400001"
						updStr["execdt"] = work.tmExeced
					} else if err == io.EOF {
						utility.PrintLog(nil, bcncommon.SystemLogWarn, "workMgrTimerFunc->setFunc", "already done! changed "+work.name+" 'exec_str_hr'?")

						work.tmExeced = now

						updStr["execdt"] = work.tmExeced
						updStr["bach_value"] = work.refTm.Format(timeFormatString)
					} else {
						utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc->setFunc", "failed to run '"+work.name+"'. err:", err)
					}
				}
			}

		case "BT00200002": // stop
			work.reqState = batch.StateStopped
			if work.lastState == batch.StateRunning && work.w != nil {
				err = work.w.Stop()
				if err != nil && err.Error() != "wrong state to stop" {
					utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc->stop", "failed to stop '"+work.name+"'. err:", err)
				}
			}

		default:
			utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc", "unknown 'BachExecInsttCd':"+job.BachExecInsttCd)
			continue
		}

		if testMode == testModeFull {
			if len(updStr) > 0 {
				dbUpdate := db.Table("bach_job")
				dbUpdate = dbUpdate.Where("bach_exec_cd = ?", work.bachExecCd)
				dbUpdate = dbUpdate.Updates(updStr)
				if dbUpdate.Error == nil {
					if err == io.EOF {
						if strings.Compare(work.bachExecCycCd, bachExecCycCdHour) == 0 {
							work.refTm = work.refTm.Add(1 * time.Hour)
							work.tm2Exec = work.refTm
						} else if strings.Compare(work.bachExecCycCd, bachExecCycCdDay) == 0 {
							work.refTm = work.refTm.AddDate(0, 0, 1)
							work.tm2Exec = work.refTm
						}
					}
				} else {
					utility.PrintLog(nil, bcncommon.SystemLogError, "workMgrTimerFunc", "failed to update 'bach_job' table. err:", dbUpdate.Error)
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

func calcNextBachTm(bachExecCycCd, strHr string, lastTm time.Time) (at time.Time, err error) {
	elem := strings.Split(strHr, ":")

	tmStr := ""
	if len(elem) == 2 {
		tmStr = elem[0] + "h" + elem[1] + "m"
	} else if len(elem) == 3 {
		tmStr = elem[0] + "h" + elem[1] + "m" + elem[2] + "s"
	} else {
		return at, errors.New("wrong time expression")
	}

	dur, parseErr := time.ParseDuration(tmStr)
	if parseErr != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "parseBachStrHr->ParseDuration", parseErr)
		return at, errors.New("wrong time expression")
	}

	if strings.Compare(bachExecCycCd, bachExecCycCdHour) == 0 {
		at = time.Date(lastTm.Year(), lastTm.Month(), lastTm.Day(), lastTm.Hour(), 0, 0, 0, lastTm.Location()).Add(dur)
		if !at.After(lastTm) {
			at = at.Add(1 * time.Hour)
		}
	} else if strings.Compare(bachExecCycCd, bachExecCycCdDay) == 0 {
		at = time.Date(lastTm.Year(), lastTm.Month(), lastTm.Day(), 0, 0, 0, 0, lastTm.Location()).Add(dur)
		if !at.After(lastTm) {
			at = at.AddDate(0, 0, 1)
		}
	} else {
		err = errors.New("not supported 'bachExecCycCd'")
	}

	return at, err
}

// utility functions
func updateBachValue(db *gorm.DB, bachExecCd, bachValue string) error {
	if testMode == testModeFull {
		dbUpdate := db.Table("bach_job")
		dbUpdate = dbUpdate.Where("bach_exec_cd = ?", bachExecCd)
		dbUpdate = dbUpdate.Update("bach_value", bachValue)
		return dbUpdate.Error
	}
	return nil
}
