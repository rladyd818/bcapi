package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	dbmlmafiablk "bcapi/database/dbmodels/mafia/blk"
	"bcapi/lib/batch"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"math/big"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const klaytnJobLauncherPeriod = 2 * time.Second
const klaytnJobLauncherCyc4Redis = 3
const klaytnJobLauncherMaxRoutineNum = 8
const klaytnJobLauncherMaxTxErrNum = 3

const klaytnBachRedisKeyPrefix = "Bach_K0x"
const klaytnBachRedisKeyPrefixLen = len(klaytnBachRedisKeyPrefix)

const (
	jobBachBlkGathTrsn = "BlkGathTrsn"
)

var maxUint256Buf = []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}

const (
	jobStateRun = iota
	jobStateUpdate
	jobStateUpdateRedis
	jobStateTrack
	jobStateClear
)

type jobItem struct {
	key        string
	trsnId     string
	blkchnDvCd string
	bachJobNm  string
	gathday    time.Time
	mmbWltAddr string
	bizWltAddr string
	smctrtAddr string
	smctrtNo   string
	smctrtCd   string
	coinTknCd  string // wallet's coinTknCd when trsnKindCd is trsnKindCdNft
	trsnKindCd string
	coinTknQnt decimal.Decimal
	nftTknId   int64
	execJobCd  string
	procTrsnId string
	gasPrice   int64
	gasUsed    int64
	state      int
	trialCnt   uint
	txErrCnt   uint
	nextTm     time.Time
	updateCtx  interface{}
	isWorking  bool
}

type klaytnJobLauncherCtx struct {
	jobList   []interface{}
	mu        sync.Mutex
	cycCnt    uint
	cumErrNum uint
}

// redis
type jobItemCtx struct {
	BachJobNm  string          `json:"bach_job_nm"`
	Gathday    time.Time       `json:"gathday"`
	MmbWltAddr string          `json:"mmb_wlt_addr"`
	BizWltAddr string          `json:"biz_wlt_addr"`
	SmctrtAddr string          `json:"smctrt_addr"`
	SmctrtNo   string          `json:"smctrt_no"`
	SmctrtCd   string          `json:"smctrt_cd"`
	CoinTknCd  string          `json:"coin_tkn_cd"`
	TrsnKindCd string          `json:"trsn_kind_cd"`
	CoinTknQnt decimal.Decimal `json:"coin_tkn_qnt"`
	NftTknId   int64           `json:"nft_tkn_id"`
	State      int             `json:"state"`
	ExecJobCd  string          `json:"exec_job_cd"`
	ProcTrsnId string          `json:"proc_trsn_id"`
	GasPrice   int64           `json:"gas_price"`
	GasUsed    int64           `json:"gas_used"`
}

func setWork4KlaytnJobLauncher(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	_ = bachExecCd
	_ = workArg

	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4KlaytnJobLauncher", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	workCtx := klaytnJobLauncherCtx{jobList: make([]interface{}, 0, 2*klaytnJobLauncherMaxRoutineNum)}

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	// recovery from unexpected stop/crash (if happened) - load tracking status keys
	trackingKeys, err := rClient.Keys(bachTrackingRedisKeyPrefix + klaytnBachRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		if len(trackingKeys) > 0 {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "setWork4KlaytnJobLauncher", "Found", len(trackingKeys), "redis key(s) to recover")

			firstTm := time.Now().Add(klaytnRetryTime1)
			var jobCtx jobItemCtx
			for _, trackingKey := range trackingKeys {
				err = rClient.GetKey(trackingKey, &jobCtx)
				if err == nil {
					newJob := jobItem{
						key:        trackingKey[bachTrackingRedisKeyPrefixLen:],
						trsnId:     trackingKey[bachTrackingRedisKeyPrefixLen+klaytnBachRedisKeyPrefixLen:],
						blkchnDvCd: blkchnDvCdKlaytn,
						bachJobNm:  jobCtx.BachJobNm,
						gathday:    jobCtx.Gathday,
						mmbWltAddr: jobCtx.MmbWltAddr,
						bizWltAddr: jobCtx.BizWltAddr,
						smctrtAddr: jobCtx.SmctrtAddr,
						smctrtNo:   jobCtx.SmctrtNo,
						smctrtCd:   jobCtx.SmctrtCd,
						coinTknCd:  jobCtx.CoinTknCd,
						trsnKindCd: jobCtx.TrsnKindCd,
						coinTknQnt: jobCtx.CoinTknQnt,
						nftTknId:   jobCtx.NftTknId,
						execJobCd:  jobCtx.ExecJobCd,
						procTrsnId: jobCtx.ProcTrsnId,
						gasPrice:   jobCtx.GasPrice,
						gasUsed:    jobCtx.GasUsed,
						state:      jobCtx.State,
						nextTm:     firstTm,
						isWorking:  false,
					}

					workCtx.jobList = append(workCtx.jobList, &newJob)
					utility.PrintLog(nil, bcncommon.SystemLogTrace, "setWork4KlaytnJobLauncher", "recovering... loaded previous tracking job key: "+newJob.key)
				} else {
					return nil, err
				}
			}
		}
	} else {
		return nil, err
	}

	w, err = b.NewPeriodicWork(klaytnJobLauncherPeriod, klaytnJobLauncherPeriodicFunc, klaytnJobLauncherListFunc, klaytnJobLauncherMaxRoutineNum, workName, true)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4KlaytnJobLauncher->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func klaytnJobLauncherListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	workCtx := w.GetArg().(*klaytnJobLauncherCtx)

	defer func() {
		if r := recover(); r != nil {
			if len(argList) > 0 {
				for idx := 0; idx < len(argList); idx++ {
					argList[idx].(*jobItem).isWorking = false
				}
				argList = nil
			}

			utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnJobLauncherListFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	if availNum <= 0 {
		//utility.PrintLog(nil, bcncommon.SystemLogWarn, "klaytnJobLauncherListFunc", "availNum is zero... BC-Node or DB is abnormal? Or, network is slow?")
		return nil, nil
	}

	argList = make([]interface{}, 0, availNum) // max arguments num should be equal or less than with availNum
	now := time.Now()

	workCtx.mu.Lock()
	for idx := 0; idx < len(workCtx.jobList) && len(argList) < availNum; idx++ {
		item := workCtx.jobList[idx].(*jobItem)
		if item.isWorking == false && item.nextTm.Before(now) {
			item.isWorking = true
			argList = append(argList, workCtx.jobList[idx])
		}
	}
	workCtx.mu.Unlock()

	workCtx.cycCnt++
	if workCtx.cycCnt == klaytnJobLauncherCyc4Redis {
		workCtx.cycCnt = 0

		if len(argList) < availNum { // if there is room to add new jobItem from redis
			rClient := utility.RedisInit()
			if rClient == nil {
				if len(argList) > 0 {
					return argList, nil // ignore redis error because it has to pass argList to batch/work
				} else {
					return nil, errors.New("failed to initialize redis")
				}
			}
			defer rClient.Close()

			keys, rErr := rClient.Keys(klaytnBachRedisKeyPrefix + "*") // adding * as wildcard
			if rErr == nil {
				if len(keys) > 10*klaytnJobLauncherMaxRoutineNum {
					utility.PrintLog(nil, bcncommon.SystemLogWarn, "klaytnJobLauncherListFunc", "System is slow or too many transaction occurred. redis key num:", len(keys))
				}

				var jobCtx jobItemCtx
				for _, key := range keys {
					if rErr = rClient.GetKey(key, &jobCtx); rErr == nil {

						workCtx.mu.Lock()
						exist, _ := findMmbWltAddr(jobCtx.MmbWltAddr, workCtx.jobList)
						workCtx.mu.Unlock()
						if exist {
							continue
						}

						if testMode == testModeFull {
							if rErr = rClient.Rename(key, bachTrackingRedisKeyPrefix+key); rErr == nil {
								newJob := jobItem{
									key:        key,
									trsnId:     key[klaytnBachRedisKeyPrefixLen:],
									blkchnDvCd: blkchnDvCdKlaytn,
									bachJobNm:  jobCtx.BachJobNm,
									gathday:    jobCtx.Gathday,
									mmbWltAddr: jobCtx.MmbWltAddr,
									bizWltAddr: jobCtx.BizWltAddr,
									smctrtAddr: jobCtx.SmctrtAddr,
									smctrtNo:   jobCtx.SmctrtNo,
									smctrtCd:   jobCtx.SmctrtCd,
									coinTknCd:  jobCtx.CoinTknCd,
									trsnKindCd: jobCtx.TrsnKindCd,
									coinTknQnt: jobCtx.CoinTknQnt,
									nftTknId:   jobCtx.NftTknId,
									execJobCd:  jobCtx.ExecJobCd,
									procTrsnId: jobCtx.ProcTrsnId,
									gasPrice:   jobCtx.GasPrice,
									gasUsed:    jobCtx.GasUsed,
									state:      jobCtx.State,
									nextTm:     now,
									isWorking:  true,
								}

								if newJob.state != jobStateTrack {
									newJob.state = jobStateRun
								}

								workCtx.mu.Lock()
								workCtx.jobList = append(workCtx.jobList, &newJob)
								workCtx.mu.Unlock()

								argList = append(argList, &newJob)
								if len(argList) >= availNum {
									break
								}
							}
						}
					}
				}
			}
		}
	}

	return argList, err
}

func klaytnJobLauncherPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) (err error) {
	workCtx := w.GetArg().(*klaytnJobLauncherCtx)
	done := false

	defer func() {
		workCtx.mu.Lock()
		if done {
			exist, idx := findMmbWltAddr(arg.(*jobItem).mmbWltAddr, workCtx.jobList)
			if exist {
				workCtx.jobList = append(workCtx.jobList[0:idx], workCtx.jobList[idx+1:]...)
			} else {
				arg.(*jobItem).isWorking = false
				utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "klaytnJobLauncherPeriodicFunc", "FAILED to find jobItem from the jobList")
				utility.PrintLog(nil, bcncommon.SystemLogFatal, "klaytnJobLauncherPeriodicFunc", "FAILED to find jobItem from the jobList")
			}
		} else {
			arg.(*jobItem).isWorking = false
		}
		workCtx.mu.Unlock()

		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	job := arg.(*jobItem)

	if job.trialCnt < klaytnTrialMax {
		job.trialCnt++
	}

	if job.state != jobStateClear {
		switch job.bachJobNm {
		case jobBachBlkGathTrsn:
			err = handleBachGathTrsnJob(w, ctx, job)

		default:
			// need admin alarm
			utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "[FATAL] Unknown batch job name:"+job.bachJobNm+"... deleting redis key")

			job.execJobCd = bachExecJobCdClearOnError
			job.state = jobStateClear
		}
	}

	/* TODO 이 조건문으로 인해job 이 ERR_ 로 변경된 경우 다시 활성화 시키기 위해서는
	레디스키를 prefix 를 뺀 Bach_ 로 변경하여 준 후 레디스에 값 중 state 를 0으로 변경하면
	redis 의 값을 읽어들여서 새로 job 을 생성시켜 수행하게 됨 */
	if job.state == jobStateTrack && job.trialCnt >= klaytnTrialMax4NotFound {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "Have failed to find this trsnId for about an hour. Deleting redis key:"+job.key, "err", err.Error())
		if err == web3.NotFoundErr || err == ethereum.NotFound {
			job.state = jobStateRun
			job.trialCnt = 0
		} else {
			job.execJobCd = bachExecJobCdClearOnError
			job.state = jobStateClear
		}
	} else if job.trialCnt >= klaytnTrialMax {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "This transaction have been in pending status for about a day. Deleting redis key:"+job.key)
		job.execJobCd = bachExecJobCdClearOnError
		job.state = jobStateClear
	} else if job.txErrCnt >= klaytnJobLauncherMaxTxErrNum {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "Failed to handle this transaction. (multiple failures on BC node). Deleting redis key:"+job.key)
		job.execJobCd = bachExecJobCdClearOnError
		job.state = jobStateClear
	}

	if job.state == jobStateClear {
		if strings.Compare(job.execJobCd, bachExecJobCdClear) == 0 {
			err = delRedisKey(bachTrackingRedisKeyPrefix + job.key)
		} else { // bachExecJobCdClearOnError
			err = renameRedisKey(bachTrackingRedisKeyPrefix+job.key, bachFailedRedisKeyPrefix+job.key)
		}

		if err == nil {
			done = true
			return nil
		}
	}

	if job.trialCnt < klaytnTrialMax1 {
		job.nextTm = job.nextTm.Add(klaytnRetryTime1)
	} else if job.trialCnt < klaytnTrialMax2 {
		job.nextTm = job.nextTm.Add(klaytnRetryTime2)
	} else if job.trialCnt < klaytnTrialMax3 {
		job.nextTm = job.nextTm.Add(klaytnRetryTime3)
	} else {
		job.nextTm = job.nextTm.Add(klaytnRetryTime4)
	}

	return err
}

func handleBachGathTrsnJob(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	if strings.Compare(job.execJobCd, bachExecJobCdInit) == 0 {
		err = bachGathTrsnJobInit(w, ctx, job)
	}

	if err == nil && strings.Compare(job.execJobCd, bachExecJobCdFeeCharging) == 0 {
		err = bachGathTrsnJobFeeCharging(w, ctx, job)
	}

	if err == nil && strings.Compare(job.execJobCd, bachExecJobCdApprove) == 0 {
		err = bachGathTrsnJobApprove(w, ctx, job)
	}

	if err == nil && strings.Compare(job.execJobCd, bachExecJobCdCoinTknTransfer) == 0 {
		err = bachGathTrsnJobCoinTknTransfer(w, ctx, job)
	}

	if err == nil && strings.Compare(job.execJobCd, bachExecJobCdNftTransfer) == 0 {
		err = bachGathTrsnJobNftTransfer(w, ctx, job)
	}

	return err
}

func bachGathTrsnJobInit(w *batch.Work, ctx context.Context, job *jobItem) error {
	db := w.MustGet("db").(*gorm.DB)

	if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
		job.execJobCd = bachExecJobCdFeeCharging
		job.state = jobStateRun

		return nil
	} else if strings.Compare(job.trsnKindCd, trsnKindCdERC20) == 0 {
		var cntzApvYn string

		dbSrch := db.Table("mmb_wlt_cntz_info cntz")
		dbSrch = dbSrch.Select("cntz_apv_yn")
		dbSrch = dbSrch.Joins("INNER JOIN mmb_wlt wlt ON wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", job.mmbWltAddr, job.coinTknCd)
		dbSrch = dbSrch.Joins("INNER JOIN smctrt_info smctrt ON smctrt_addr = ?", "0x"+job.smctrtAddr)
		dbSrch = dbSrch.Where("cntz.wlt_reg_seq = wlt.wlt_reg_seq AND cntz.smctrt_reg_id = smctrt.smctrt_reg_id")
		dbSrch = dbSrch.Limit(1).Find(&cntzApvYn)
		if dbSrch.Error != nil {
			return dbSrch.Error
		}

		if strings.Compare(strings.ToUpper(cntzApvYn), "Y") == 0 { // doesn't need approve
			job.execJobCd = bachExecJobCdCoinTknTransfer
			job.state = jobStateRun
		} else { // "N" or ""(i.e. not found case) need approve
			job.execJobCd = bachExecJobCdFeeCharging
			job.state = jobStateRun
		}

		return nil
	} else if strings.Compare(job.trsnKindCd, trsnKindCdNft) == 0 {
		isApproved, err := bachIsApproved(w, ctx, job.blkchnDvCd, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, job.smctrtNo, job.smctrtCd)
		if err != nil {
			return err
		}

		if isApproved { // doesn't need approve
			job.execJobCd = bachExecJobCdNftTransfer
			job.state = jobStateRun
		} else {
			job.execJobCd = bachExecJobCdFeeCharging
			job.state = jobStateRun
		}

		return nil
	} else {
		utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobInit->dbSrch", "Unknown trsnKindCd... ignoring trsnId:"+job.trsnId+" mmbWltAddr:"+job.mmbWltAddr)

		job.execJobCd = bachExecJobCdClearOnError
		job.state = jobStateClear

		return errors.New("unknown trsnKindCd")
	}
}

func bachGathTrsnJobFeeCharging(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	db := w.MustGet("db").(*gorm.DB)

	if job.state == jobStateRun {
		var srchRslt struct {
			WltPsw      string
			HoldCoinQnt decimal.Decimal
			SrvrTime    time.Time
		}

		dbWltSrch := db.Table("biz_wlt")
		dbWltSrch = dbWltSrch.Select("wlt_psw, hold_coin_qnt, now() AS srvr_time")
		dbWltSrch = dbWltSrch.Where("wlt_addr = ?", job.bizWltAddr)
		dbWltSrch = dbWltSrch.Limit(1).Find(&srchRslt)
		if dbWltSrch.Error != nil {
			return dbWltSrch.Error
		}

		var feeDec decimal.Decimal
		var feeBig *big.Int
		var gasPrice, gasUsed int64
		if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
			//value := job.coinTknQnt.Shift(18).BigInt() // 실제 전송할 금액으로 계산할 필요 없음. 잔액 부족 에러 발생 가능성
			value := big.NewInt(1)
			feeBig, feeDec, gasPrice, gasUsed, err = bachCalcTrsnFee2SendCoin(w, ctx, job.blkchnDvCd, job.bizWltAddr, job.mmbWltAddr, value) // switching "from" and "to" addresses to avoid insufficient balance
			if err != nil {
				return err
			}
		} else {
			feeBig, feeDec, gasPrice, gasUsed, err = bachCalcTrsnFee2Approve(w, ctx, job.blkchnDvCd, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, job.trsnKindCd)
			if err != nil {
				return err
			}
		}

		job.gasPrice = gasPrice
		job.gasUsed = gasUsed

		var procTrsnId string
		path := filepath.Join(job.blkchnDvCd, "0x"+job.bizWltAddr, "0x"+job.bizWltAddr+".json")
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobFeeCharging", "bachSendCoin in , mmbWltAddr:", job.mmbWltAddr)
		procTrsnId, err = bachSendCoin(w, job.blkchnDvCd, job.bizWltAddr, job.mmbWltAddr, feeBig, srchRslt.WltPsw, bcnmafiacommon.Wk, path, bcnmafiacommon.MafiaBucketBwKeyFile, 0, 0)
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobFeeCharging", "bachSendCoin out, mmbWltAddr:", job.mmbWltAddr)
		if err != nil {
			return err
		}

		utility.PrintLog(nil, bcncommon.SystemLogTrace, "bachGathTrsnJobFeeCharging->SendCoin", "sending coin (From:"+job.bizWltAddr+", To:"+job.mmbWltAddr+") for coin-send/token-approve fee")

		job.procTrsnId = procTrsnId
		job.updateCtx = &dbmlmafiablk.BlkGathWltTrsnProc{
			//Gathday:       job.gathday,
			MmbWltAddr:    job.mmbWltAddr,
			TrsnId:        job.trsnId,
			BachExecJobCd: job.execJobCd,
			ProcStrdt:     srchRslt.SrvrTime,
			//ProcEnddt: , // after tracking
			BachProcStCd: bachProcStCdProcessing,
			CoinTknCd:    blkchnCoinCd[job.blkchnDvCd],
			TrmsDvCd:     trmsDvCdCoin,
			CoinTknQnt:   feeDec,
			//CommCoinQnt: , // after tracking
			WdrwWltAddr: job.bizWltAddr,
			RcvWltAddr:  job.mmbWltAddr,
			ProcTrsnId:  job.procTrsnId,
		}

		job.state = jobStateUpdate

		time.Sleep(5 * time.Millisecond)
	}

	if job.state == jobStateUpdate {
		trsnProc := job.updateCtx.(*dbmlmafiablk.BlkGathWltTrsnProc)

		if testMode == testModeFull {
			dbTrsnProc := db.Model(trsnProc).Omit("proc_enddt, comm_coin_qnt").Create(trsnProc)
			if dbTrsnProc.Error != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobFeeCharging->dbTrsnProc", "failed to insert new 'blk_gath_wlt_trsn_proc'")
				return dbTrsnProc.Error
			}
		}

		job.state = jobStateUpdateRedis
	}

	if job.state == jobStateUpdateRedis {
		job.state = jobStateTrack
		err = updateJobRedisInfo(job)
		if err != nil {
			job.state = jobStateUpdateRedis
			utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobFeeCharging->updateJobRedisInfo", "failed to update redis")
			return err
		}

		return nil
	}

	if job.state == jobStateTrack {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobFeeCharging", "bachTrackTrsnStatus in , procTrsnId:", job.procTrsnId, " mmbWltAddr:", job.mmbWltAddr)
		status, result, trkErr := bachTrackTrsnStatus(w, ctx, job.blkchnDvCd, job.procTrsnId, false, nil)
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobFeeCharging", "bachTrackTrsnStatus out, procTrsnId:", job.procTrsnId, " mmbWltAddr:", job.mmbWltAddr)
		if status == statusDone {
			time.Sleep(5 * time.Millisecond)

			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					if tx != nil {
						tx.Rollback()
					}
					utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobFeeCharging", "PANIC...", r)
					err = errors.New("panic recovered")
				}
			}()

			err = bachUpdateWltTrsnProcTx(tx, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), "", false)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobFeeCharging->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
				return err
			}

			tx = tx.Commit()
			if tx.Error != nil {
				tx.Rollback()
				return tx.Error
			}

			tx = nil

			if strings.Compare(result.trmsStCd, trmsStCdSuc) == 0 {
				if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
					job.execJobCd = bachExecJobCdCoinTknTransfer
					job.state = jobStateRun
				} else {
					job.execJobCd = bachExecJobCdApprove
					job.state = jobStateRun
				}
			} else {
				// retry
				job.state = jobStateRun
				job.txErrCnt++
			}

			job.trialCnt = 0

			time.Sleep(10 * time.Millisecond)
			// 에러를 반환해야만 해당 잡의 시간을 체크해서 처리를 중지시킬 수 있음
			//} else if status == statusNotFound || status == statusPending {
			//	return nil
		} else { // statusError {
			return trkErr
		}
	}

	return nil
}

func bachGathTrsnJobApprove(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	db := w.MustGet("db").(*gorm.DB)

	if job.state == jobStateRun {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobApprove", "bachSendApproveReq in , mmbWltAddr:", job.mmbWltAddr)
		procTrsnId, srvrTime, err := bachSendApproveReq(w, job.blkchnDvCd, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, job.smctrtNo, job.smctrtCd, job.coinTknCd, job.gasPrice, job.gasUsed)
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobApprove", "bachSendApproveReq out, mmbWltAddr:", job.mmbWltAddr)
		if err != nil {
			return nil
		}

		job.procTrsnId = procTrsnId
		job.updateCtx = &dbmlmafiablk.BlkGathWltTrsnProc{
			//Gathday:       job.gathday,
			MmbWltAddr:    job.mmbWltAddr,
			TrsnId:        job.trsnId,
			BachExecJobCd: job.execJobCd,
			ProcStrdt:     srvrTime,
			//ProcEnddt: , after tracking
			BachProcStCd: bachProcStCdProcessing,
			//CoinTknCd: null,
			//TrmsDvCd: null,
			//CoinTknQnt: null,
			//CommCoinQnt: , after tracking
			WdrwWltAddr: job.mmbWltAddr,
			RcvWltAddr:  job.bizWltAddr,
			ProcTrsnId:  job.procTrsnId,
		}

		job.state = jobStateUpdate
	}

	if job.state == jobStateUpdate {
		aprvTrsn := job.updateCtx.(*dbmlmafiablk.BlkGathWltTrsnProc)

		if testMode == testModeFull {
			txAprvTrsn := db.Model(&aprvTrsn).Omit("proc_enddt, coin_tkn_cd, trms_dv_cd, coin_tkn_qnt, comm_coin_qnt").Create(&aprvTrsn)
			if txAprvTrsn.Error != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobApprove->txAprvTrsn", "failed to insert new 'blk_gath_wlt_trsn_proc'")
				return txAprvTrsn.Error
			}
		}

		job.state = jobStateUpdateRedis
	}

	if job.state == jobStateUpdateRedis {
		job.state = jobStateTrack
		err = updateJobRedisInfo(job)
		if err != nil {
			job.state = jobStateUpdateRedis
			utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobApprove->updateJobRedisInfo", "failed to update redis")
			return err
		}

		return nil
	}

	if job.state == jobStateTrack {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobApprove", "bachTrackTrsnStatus in , procTrsnId:", job.procTrsnId, " mmbWltAddr:", job.mmbWltAddr)
		status, result, trkErr := bachTrackTrsnStatus(w, ctx, job.blkchnDvCd, job.procTrsnId, false, nil)
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobApprove", "bachTrackTrsnStatus out, procTrsnId:", job.procTrsnId, " mmbWltAddr:", job.mmbWltAddr)
		if status == statusDone {
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					if tx != nil {
						tx.Rollback()
					}
					utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobApprove", "PANIC...", r)
					err = errors.New("panic recovered")
				}
			}()

			err = bachUpdateWltTrsnProcTx(tx, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), "", false)
			if err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobApprove->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
				tx.Rollback()
				return err
			}

			if testMode == testModeFull {
				if strings.Compare(job.trsnKindCd, trsnKindCdERC20) == 0 && strings.Compare(result.trmsStCd, trmsStCdSuc) == 0 {
					txCntz := tx.Exec(`
					INSERT INTO mmb_wlt_cntz_info (mmb_reg_id, wlt_reg_seq, smctrt_reg_id, cntz_apv_yn)
					SELECT wlt.mmb_reg_id, wlt.wlt_reg_seq, smctrt.smctrt_reg_id, 'Y'
					FROM mmb_wlt wlt, smctrt_info smctrt
					WHERE wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ? AND smctrt.smctrt_addr = ?
					ON DUPLICATE KEY UPDATE cntz_apv_yn = 'Y'
				`, job.mmbWltAddr, job.coinTknCd, "0x"+job.smctrtAddr)
					if txCntz.Error != nil {
						tx.Rollback()
						return txCntz.Error
					} else if txCntz.RowsAffected == 0 {
						utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobApprove->txCntz", "failed to insert/update mmb_wlt_cntz_info with mmbWltAddr:"+job.mmbWltAddr, " coinTknCd:"+job.coinTknCd)
					}
				}
			}

			tx = tx.Commit()
			if tx.Error != nil {
				tx.Rollback()
				return tx.Error
			}

			tx = nil

			if strings.Compare(result.trmsStCd, trmsStCdSuc) == 0 {
				if strings.Compare(job.trsnKindCd, trsnKindCdERC20) == 0 {
					job.execJobCd = bachExecJobCdCoinTknTransfer
					job.state = jobStateRun
				} else {
					job.execJobCd = bachExecJobCdNftTransfer
					job.state = jobStateRun
				}
			} else {
				// retry from fee charging
				job.execJobCd = bachExecJobCdFeeCharging
				job.state = jobStateRun
				job.txErrCnt++
			}

			job.trialCnt = 0
		} else if status == statusNotFound || status == statusPending {
			return nil
		} else { // statusError {
			return trkErr
		}
	}

	return nil
}

func bachGathTrsnJobCoinTknTransfer(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	db := w.MustGet("db").(*gorm.DB)

	if job.state == jobStateRun {
		var procTrsnId string
		var procStrdt time.Time
		var trmsDvCd2Send string

		decimals, _ := coinTknDecimals[job.coinTknCd]
		value := job.coinTknQnt.Shift(decimals).BigInt()

		if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
			var srchRslt struct {
				MmbRegId  string
				MmbWltPsw string
				SrvrTime  time.Time
			}

			dbSrch := db.Table("mmb_wlt wlt")
			dbSrch = dbSrch.Select("wlt.mmb_reg_id, wlt.wlt_psw AS mmb_wlt_psw, biz.wlt_addr AS biz_wlt_addr, biz.wlt_psw AS biz_wlt_psw, biz.hold_coin_qnt, now() AS srvr_time")
			dbSrch = dbSrch.Joins("INNER JOIN biz_wlt biz ON biz.biz_wlt_reg_id = wlt.biz_wlt_reg_id")
			dbSrch = dbSrch.Where("wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", job.mmbWltAddr, job.coinTknCd)
			dbSrch = dbSrch.Limit(1).Find(&srchRslt)
			if dbSrch.Error != nil {
				return dbSrch.Error
			}

			path := filepath.Join(blkchnDvCdKlaytn, srchRslt.MmbRegId, "0x"+job.mmbWltAddr+".json")
			procTrsnId, err = bachSendCoin(w, job.blkchnDvCd, job.mmbWltAddr, job.bizWltAddr, value, srchRslt.MmbWltPsw, bcnmafiacommon.MWk, path, bcnmafiacommon.MafiaBucketMmKeyFile, job.gasPrice, job.gasUsed)
			if err != nil {
				return err
			}

			procStrdt = srchRslt.SrvrTime
			trmsDvCd2Send = trmsDvCdCoin
		} else { // trsnKindCdERC20
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobCoinTknTransfer", "bachTransferFrom in , mmbWltAddr:", job.mmbWltAddr)
			procTrsnId, procStrdt, err = bachTransferFrom(w, job.blkchnDvCd, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, job.smctrtNo, job.smctrtCd, value, job.nftTknId)
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobCoinTknTransfer", "bachTransferFrom out, mmbWltAddr:", job.mmbWltAddr)
			if err != nil {
				return err
			}

			trmsDvCd2Send = trmsDvCdERC20
		}

		job.procTrsnId = procTrsnId
		job.updateCtx = &dbmlmafiablk.BlkGathWltTrsnProc{
			//Gathday:       job.gathday,
			MmbWltAddr:    job.mmbWltAddr,
			TrsnId:        job.trsnId,
			BachExecJobCd: job.execJobCd,
			ProcStrdt:     procStrdt,
			//ProcEnddt: , after tracking
			BachProcStCd: bachProcStCdProcessing,
			CoinTknCd:    job.coinTknCd,
			TrmsDvCd:     trmsDvCd2Send,
			CoinTknQnt:   job.coinTknQnt,
			//CommCoinQnt: , after tracking
			WdrwWltAddr: job.mmbWltAddr,
			RcvWltAddr:  job.bizWltAddr,
			ProcTrsnId:  job.procTrsnId,
		}

		job.state = jobStateUpdate
	}

	if job.state == jobStateUpdate {
		sendTrsn := job.updateCtx.(*dbmlmafiablk.BlkGathWltTrsnProc)

		if testMode == testModeFull {
			dbSendTrsn := db.Model(&sendTrsn).Omit("proc_enddt, comm_coin_qnt").Create(&sendTrsn)
			if dbSendTrsn.Error != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobCoinTknTransfer->dbSendTrsn", "failed to insert new 'blk_gath_wlt_trsn_proc'")
				return dbSendTrsn.Error
			}
		}

		job.state = jobStateUpdateRedis
	}

	if job.state == jobStateUpdateRedis {
		job.state = jobStateTrack
		err = updateJobRedisInfo(job)
		if err != nil {
			job.state = jobStateUpdateRedis
			utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobCoinTknTransfer->updateJobRedisInfo", "failed to update redis")
			return err
		}

		return nil
	}

	if job.state == jobStateTrack {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobCoinTknTransfer", "bachTrackTrsnStatus in , procTrsnId:", job.procTrsnId, " mmbWltAddr:", job.mmbWltAddr)
		status, result, trkErr := bachTrackTrsnStatus(w, ctx, job.blkchnDvCd, job.procTrsnId, false, nil)
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachGathTrsnJobCoinTknTransfer", "bachTrackTrsnStatus out, procTrsnId:", job.procTrsnId, " mmbWltAddr:", job.mmbWltAddr)
		if status == statusDone {
			if strings.Compare(result.trmsStCd, trmsStCdSuc) == 0 {
				// get coin balance
				coinBal, errBal := bachCoinBalance(w, ctx, job.blkchnDvCd, job.bizWltAddr, nil)
				if errBal != nil {
					return errBal
				}

				// get token balance
				var tknBalDec decimal.Decimal
				if strings.Compare(job.trsnKindCd, trsnKindCdERC20) == 0 {
					decimals, _ := coinTknDecimals[job.coinTknCd]

					_, tknBalDec, err = bachTokenBalance(w, ctx, job.blkchnDvCd, job.bizWltAddr, job.smctrtAddr, decimals)
					if err != nil {
						return err
					}
				}

				tx := db.Begin()
				defer func() {
					if r := recover(); r != nil {
						if tx != nil {
							tx.Rollback()
						}
						utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobCoinTknTransfer", "PANIC...", r)
						err = errors.New("panic recovered")
					}
				}()

				err = bachUpdateWltTrsnProcTx(tx, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), job.trsnId, true)
				if err != nil {
					utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobCoinTknTransfer->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
					tx.Rollback()
					return err
				}

				err = bachUpdateMmbBizWltBal(tx, job.mmbWltAddr, job.bizWltAddr, job.coinTknCd, job.coinTknQnt, coinBal, job.trsnKindCd == trsnKindCdERC20, tknBalDec)
				if err != nil {
					utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobCoinTknTransfer->bachUpdateMmbBizWltBal", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
					tx.Rollback()
					return err
				}

				tx = tx.Commit()
				if tx.Error != nil {
					tx.Rollback()
					return tx.Error
				}

				tx = nil

				job.execJobCd = bachExecJobCdClear
				job.state = jobStateClear
			} else {
				// don't need db transaction rollback here since it's failure case which needs to update a table only
				err = bachUpdateWltTrsnProcTx(db, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), "", false)
				if err != nil {
					utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobCoinTknTransfer->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
					return err
				}

				// retry
				if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
					job.execJobCd = bachExecJobCdFeeCharging
					job.state = jobStateRun
				} else {
					job.state = jobStateRun
				}
				job.txErrCnt++
			}

			job.trialCnt = 0
		} else if status == statusNotFound || status == statusPending {
			return nil
		} else { // statusError {
			return trkErr
		}
	}

	return nil
}

func bachGathTrsnJobNftTransfer(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	db := w.MustGet("db").(*gorm.DB)

	if job.state == jobStateRun {
		procTrsnId, strdt, errTrsn := bachTransferFrom(w, job.blkchnDvCd, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, job.smctrtNo, job.smctrtCd, big.NewInt(job.coinTknQnt.IntPart()), job.nftTknId)
		if errTrsn != nil {
			return errTrsn
		}

		job.procTrsnId = procTrsnId
		job.updateCtx = &dbmlmafiablk.BlkGathNftTrsnProc{
			//Gathday:       job.gathday,
			MmbWltAddr:    job.mmbWltAddr,
			TrsnId:        job.trsnId,
			BachExecJobCd: job.execJobCd,
			ProcStrdt:     strdt,
			//ProcEnddt: , after tracking
			BachProcStCd: bachProcStCdProcessing,
			NftTknId:     job.nftTknId,
			//CommCoinQnt: , after tracking
			TnsfWltAddr: job.mmbWltAddr,
			UdtkWltAddr: job.bizWltAddr,
			ProcTrsnId:  job.procTrsnId,
		}

		job.state = jobStateUpdate
	}

	if job.state == jobStateUpdate {
		sendTrsn := job.updateCtx.(*dbmlmafiablk.BlkGathNftTrsnProc)

		if testMode == testModeFull {
			dbSendTrsn := db.Model(&sendTrsn).Omit("proc_enddt, comm_coin_qnt").Create(&sendTrsn)
			if dbSendTrsn.Error != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobNftTransfer->dbSendTrsn", "failed to insert new 'blk_gath_wlt_trsn_proc'")
				return dbSendTrsn.Error
			}
		}

		job.state = jobStateUpdateRedis
	}

	if job.state == jobStateUpdateRedis {
		job.state = jobStateTrack
		err = updateJobRedisInfo(job)
		if err != nil {
			job.state = jobStateUpdateRedis
			utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobNftTransfer->updateJobRedisInfo", "failed to update redis")
			return err
		}

		return nil
	}

	if job.state == jobStateTrack {
		status, result, trkErr := bachTrackTrsnStatus(w, ctx, job.blkchnDvCd, job.procTrsnId, false, nil)
		if status == statusDone {
			if strings.Compare(result.trmsStCd, trmsStCdSuc) == 0 {
				decimals := coinTknDecimals[blkchnCoinCd[job.blkchnDvCd]]

				var srchRslt struct {
					NftCrdRegId string `gorm:"column:nft_crd_reg_id"`
					MmbRegId    string `gorm:"column:mmb_reg_id"`
				}

				var dbSrch *gorm.DB
				if strings.Compare(job.smctrtCd, smctrtCdUnionERC1155) == 0 {
					dbSrch = db.Table("nft_crd nft, mmb_wlt wlt").Select("nft.nft_crd_reg_id, wlt.mmb_reg_id")
					dbSrch = dbSrch.Joins("INNER JOIN smctrt_info smctrt ON smctrt.smctrt_addr = ? AND smctrt.smctrt_st_cd = 'BC00400001'", "0x"+job.smctrtAddr)
				} else {
					dbSrch = db.Table("cart_nft nft, mmb_wlt wlt").Select("nft.cart_nft_reg_id AS nft_crd_reg_id, wlt.mmb_reg_id")
					dbSrch = dbSrch.Joins("INNER JOIN cart_smctrt_info smctrt ON smctrt.smctrt_addr = ? AND smctrt.smctrt_st_cd = 'BC00400001'", "0x"+job.smctrtAddr)
				}
				dbSrch = dbSrch.Where("nft.smctrt_reg_id = smctrt.smctrt_reg_id AND nft_tkn_id = ?", job.nftTknId)
				dbSrch = dbSrch.Where("wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", job.mmbWltAddr, job.coinTknCd)
				dbSrch = dbSrch.Limit(1).Find(&srchRslt)
				if dbSrch.Error != nil {
					return dbSrch.Error
				} else if strings.Compare(srchRslt.NftCrdRegId, "") == 0 {
					// need admin alarm
					utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobNftTransfer->dbSrch", "failed to find NFT card by smctrtAddr:"+job.smctrtAddr+" nftTknId:", job.nftTknId)
				} else if strings.Compare(srchRslt.MmbRegId, "") == 0 {
					// need admin alarm
					utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobNftTransfer->dbSrch", "failed to find mmbRegId by wltAddr:"+job.mmbWltAddr)
				}

				coinBal, errBal := bachCoinBalance(w, ctx, job.blkchnDvCd, job.bizWltAddr, nil)
				if errBal != nil {
					return errBal
				}

				if err = bachUpdateNftTrsnProcTx(db, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -decimals), decimal.NewFromBigInt(coinBal, -decimals), job.trsnId, srchRslt.NftCrdRegId, srchRslt.MmbRegId, job.bizWltAddr, job.smctrtCd, true); err != nil {
					utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobNftTransfer->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
					return err
				}

				job.execJobCd = bachExecJobCdClear
				job.state = jobStateClear
			} else {
				if err = bachUpdateNftTrsnProcTx(db, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), decimal.Zero, job.trsnId, "", "", job.bizWltAddr, job.smctrtCd, job.txErrCnt >= (klaytnJobLauncherMaxTxErrNum-1)); err != nil {
					utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobCoinTknTransfer->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
					return err
				}

				// retry
				job.state = jobStateRun
				job.txErrCnt++
			}

			job.trialCnt = 0
		} else if status == statusNotFound || status == statusPending {
			return nil
		} else { // statusError {
			return trkErr
		}
	}

	return nil
}

func bachUpdateWltTrsnProcTx(tx *gorm.DB, procTrsnId, trmsStCd string, fee decimal.Decimal, trsnId string, bTrsnDone bool) error {

	if testMode != testModeFull {
		return nil
	}

	updStr := map[string]interface{}{
		"proc.proc_enddt":    gorm.Expr("now()"),
		"proc.comm_coin_qnt": fee,
	}

	if strings.Compare(trmsStCd, trmsStCdSuc) == 0 {
		updStr["proc.bach_proc_st_cd"] = bachProcStCdSuc
	} else {
		updStr["proc.bach_proc_st_cd"] = bachProcStCdFail
	}

	if bTrsnDone && strings.Compare(trmsStCd, trmsStCdSuc) == 0 {
		updStr["trsc.trms_st_cd"] = trmsStCd

		txNftProc := tx.Table("blk_gath_wlt_trsn_proc proc, mmb_wlt_trsc_info trsc")
		txNftProc = txNftProc.Where("proc.proc_trsn_id = ?", procTrsnId)
		txNftProc = txNftProc.Where("trsc.trsn_id = ?", trsnId)
		txNftProc = txNftProc.Updates(updStr)
		if txNftProc.Error != nil {
			return txNftProc.Error
		} else if txNftProc.RowsAffected == 1 {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "bachUpdateWltTrsnProcTx->txNftProc", "something wrong... is it duplicate? need to check blk_gath_trsn with trsnId:", trsnId)
			return nil
		} else if txNftProc.RowsAffected == 2 { // normal case
			return nil
		} else {
			return errors.New("failed to update")
		}
	} else {
		txNftProc := tx.Table("blk_gath_wlt_trsn_proc proc")
		txNftProc = txNftProc.Where("proc.proc_trsn_id = ?", procTrsnId)
		txNftProc = txNftProc.Updates(updStr)
		if txNftProc.Error != nil {
			return txNftProc.Error
		} else if txNftProc.RowsAffected != 1 {
			return errors.New("failed to update")
		}
		return nil
	}

	return nil
}

func bachUpdateNftTrsnProcTx(db *gorm.DB, procTrsnId, trmsStCd string, fee, bizCoinBal decimal.Decimal, trsnId, nftCrdRegId, mmbRegId, bizWltAddr, smctrtCd string, bTrsnDone bool) (err error) {

	if testMode != testModeFull {
		return nil
	}

	var txUpd *gorm.DB
	var rows2Update int64
	var trscTable, nftTable, nftRegIdColumn, nftStCdColumn string

	if strings.Compare(smctrtCd, smctrtCdUnionERC1155) == 0 {
		trscTable = ", nft_crd_trsc_info trsc"
		nftTable = ", nft_crd nft"
		nftRegIdColumn = "nft.nft_crd_reg_id"
		nftStCdColumn = "nft.nft_crd_st_cd"
	} else {
		trscTable = ", cart_nft_trsc_info trsc"
		nftTable = ", cart_nft nft"
		nftRegIdColumn = "nft.cart_nft_reg_id"
		nftStCdColumn = "nft.cart_nft_st_cd"
	}

	updStr := map[string]interface{}{
		"proc.proc_enddt":    gorm.Expr("now()"),
		"proc.comm_coin_qnt": fee,
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			if tx != nil {
				tx.Rollback()
			}
			utility.PrintLog(nil, bcncommon.SystemLogError, "bachGathTrsnJobCoinTknTransfer", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	if strings.Compare(trmsStCd, trmsStCdSuc) == 0 {
		rows2Update = 4

		updStr["proc.bach_proc_st_cd"] = bachProcStCdSuc

		updStr["biz.hold_coin_qnt"] = bizCoinBal
		updStr["biz.modifr"] = ""
		updStr["biz.moddt"] = gorm.Expr("now()")

		updStr["trsc.nft_trsc_st_cd"] = "NF00700008" // 소유권이전완료

		updStr["nft.cur_ownr_mmb_reg_id"] = mmbRegId
		updStr[nftStCdColumn] = "NF00300004"
		updStr["nft.moddt"] = gorm.Expr("now()")
		updStr["nft.modifr"] = ""

		txUpd = tx.Table("blk_gath_nft_trsn_proc proc, biz_wlt biz" + trscTable + nftTable)
		txUpd = txUpd.Where("proc.proc_trsn_id = ?", procTrsnId)
		txUpd = txUpd.Where("biz.wlt_addr = ?", bizWltAddr)
		txUpd = txUpd.Where("trsc.pch_trsn_id = ?", trsnId)
		txUpd = txUpd.Where(nftRegIdColumn+" = ?", nftCrdRegId)
		txUpd = txUpd.Updates(updStr)
	} else { // trmsStCd == trmsStCdFail
		updStr["proc.bach_proc_st_cd"] = bachProcStCdFail

		if bTrsnDone {
			rows2Update = 2

			updStr["trsc.nft_trsc_st_cd"] = "NF00700012" // 소유권이전실패

			txUpd = tx.Table("blk_gath_nft_trsn_proc proc" + trscTable)
			txUpd = txUpd.Where("proc.proc_trsn_id = ?", procTrsnId)
			txUpd = txUpd.Where("trsc.pch_trsn_id = ?", trsnId)
			txUpd = txUpd.Updates(updStr)
		} else {
			rows2Update = 1

			txUpd = tx.Table("blk_gath_nft_trsn_proc proc")
			txUpd = txUpd.Where("proc.proc_trsn_id = ?", procTrsnId)
			txUpd = txUpd.Updates(updStr)
		}
	}

	if txUpd.Error != nil {
		tx.Rollback()
		return txUpd.Error
	} else if txUpd.RowsAffected != rows2Update {
		tx.Rollback()
		return errors.New("failed to update")
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		return tx.Error
	}

	tx = nil

	return nil
}

func bachUpdateMmbBizWltBal(tx *gorm.DB, mmbWltAddr, bizWltAddr, coinTknCd string, coinTknQnt decimal.Decimal, coinBal *big.Int, bTkn bool, tknBalDec decimal.Decimal) error {

	if testMode != testModeFull {
		return nil
	}

	updStr := map[string]interface{}{
		"mmb.hold_coin_qnt": gorm.Expr("mmb.hold_coin_qnt + ?", coinTknQnt),
		"mmb.modifr":        "",
		"mmb.moddt":         gorm.Expr("now()"),
		"biz.hold_coin_qnt": decimal.NewFromBigInt(coinBal, -18),
		"biz.modifr":        "",
		"biz.moddt":         gorm.Expr("now()"),
	}

	var rows2Update int64
	var txUpdWlt *gorm.DB
	if bTkn {
		rows2Update = 3

		updStr["bwt.hold_tkn_qnt"] = tknBalDec
		updStr["bwt.modifr"] = ""
		updStr["bwt.moddt"] = gorm.Expr("now()")

		txUpdWlt = tx.Table("mmb_wlt mmb, biz_wlt biz, biz_wlt_tkn bwt")
		txUpdWlt = txUpdWlt.Where("bwt.biz_wlt_reg_id = biz.biz_wlt_reg_id AND bwt.coin_tkn_cd = ?", coinTknCd)
	} else {
		rows2Update = 2

		txUpdWlt = tx.Table("mmb_wlt mmb, biz_wlt biz")
	}
	txUpdWlt = txUpdWlt.Where("mmb.wlt_addr = ? AND mmb.coin_tkn_cd = ?", mmbWltAddr, coinTknCd)
	txUpdWlt = txUpdWlt.Where("biz.wlt_addr = ?", bizWltAddr)
	txUpdWlt = txUpdWlt.Updates(updStr)
	if txUpdWlt.Error != nil {
		return txUpdWlt.Error
	} else if txUpdWlt.RowsAffected != rows2Update {
		return errors.New("failed to update")
	} else {
		return nil
	}

	return nil
}

func updateJobRedisInfo(job *jobItem) (err error) {

	if testMode != testModeFull {
		return err
	}

	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "updateJobRedisInfo", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	rClient := utility.RedisInit()
	if rClient == nil {
		return errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	jobCtx := jobItemCtx{
		BachJobNm:  job.bachJobNm,
		Gathday:    job.gathday,
		MmbWltAddr: job.mmbWltAddr,
		BizWltAddr: job.bizWltAddr,
		SmctrtAddr: job.smctrtAddr,
		SmctrtNo:   job.smctrtNo,
		SmctrtCd:   job.smctrtCd,
		CoinTknCd:  job.coinTknCd,
		TrsnKindCd: job.trsnKindCd,
		CoinTknQnt: job.coinTknQnt,
		NftTknId:   job.nftTknId,
		State:      job.state,
		ExecJobCd:  job.execJobCd,
		ProcTrsnId: job.procTrsnId,
		GasPrice:   job.gasPrice,
		GasUsed:    job.gasUsed,
	}
	err = rClient.SetKey(bachTrackingRedisKeyPrefix+job.key, &jobCtx, 0)

	return err
}

func klaytnBachSendCoin(client web3.Client, sendCoinInfo *klaytnsdkbmlcommon.SendCoinInfo, value *big.Int, gasPrice, gasLimit int64) (trsnId string, err error) {

	if testMode != testModeFull {
		return "", nil
	}

	var trsn *web3.Transaction
	var errMsg string

	if gasLimit == 0 {
		trsn, errMsg = klaytnsdkservice.SendCoinNew(*sendCoinInfo, value, client)
	} else {
		trsn, errMsg = klaytnsdkservice.SendCoinWithFixedFee(*sendCoinInfo, value, client, gasPrice, gasLimit)
	}

	if strings.Compare(errMsg, "") == 0 {
		return trsn.Hash.Hex()[2:], err
	} else {
		utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnBachSendCoin->SendCoinNew", errMsg)
		return "", errors.New(errMsg)
	}
}

func klaytnSendApproveReq(client web3.Client, execTxInfo *klaytnsdkbmlcommon.ExecTxInfo, bizWltAddr, smctrtCd string, gasPrice, gasLimit int64) (trsnId string, err error) {

	if testMode != testModeFull {
		return "", nil
	}

	var errMsg string
	var trsn *web3.Transaction
	if strings.Compare(smctrtCd, smctrtCdMafiKIP7) == 0 {
		execTxInfo.FuncName = "approve"
		trsn, errMsg = klaytnsdkservice.ExecNewTxWithFixedFee(*execTxInfo, client, gasPrice, gasLimit, common.HexToAddress(bizWltAddr), new(big.Int).SetBytes(maxUint256Buf))
	} else { // erc721, erc1155(nft, staking, union, ...)
		execTxInfo.FuncName = "setApprovalForAll"
		trsn, errMsg = klaytnsdkservice.ExecNewTxWithFixedFee(*execTxInfo, client, gasPrice, gasLimit, common.HexToAddress(bizWltAddr), true)
	}

	if strings.Compare(errMsg, "") == 0 {
		return trsn.Hash.Hex()[2:], nil
	} else {
		utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnSendApproveReq->ExecNewTx", errMsg)
		return "", errors.New(errMsg)
	}
}

func klaytnBachTransferFrom(client web3.Client, execTxInfo *klaytnsdkbmlcommon.ExecTxInfo, mmbWltAddr, bizWltAddr, smctrtCd string, coinTknQnt *big.Int, nftTknId int64) (trsnId string, err error) {

	if testMode != testModeFull {
		return "", nil
	}

	var trsn *web3.Transaction
	var errMsg string
	if strings.Compare(smctrtCd, smctrtCdMafiKIP7) == 0 {
		execTxInfo.FuncName = "transferFrom"
		tknQnt := coinTknQnt
		trsn, errMsg = klaytnsdkservice.ExecNewTx(*execTxInfo, client, common.HexToAddress(mmbWltAddr), common.HexToAddress(bizWltAddr), tknQnt)
	} else if strings.Compare(smctrtCd, cartSmctrtCdERC721) == 0 { // erc721
		execTxInfo.FuncName = "safeTransferFrom"
		trsn, errMsg = klaytnsdkservice.ExecNewTx(*execTxInfo, client, common.HexToAddress(mmbWltAddr), common.HexToAddress(bizWltAddr), big.NewInt(nftTknId))
	} else { // erc1155(nft, staking, union, ...)
		execTxInfo.FuncName = "safeTransferFrom"
		trsn, errMsg = klaytnsdkservice.ExecNewTx(*execTxInfo, client, common.HexToAddress(mmbWltAddr), common.HexToAddress(bizWltAddr), big.NewInt(nftTknId), big.NewInt(1), []byte{})
	}

	if strings.Compare(errMsg, "") == 0 {
		return trsn.Hash.Hex()[2:], nil
	} else {
		utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnBachTransferFrom->ExecNewTx", errMsg)
		return "", errors.New(errMsg)
	}
}

func findMmbWltAddr(addr string, list []interface{}) (exist bool, index int) {
	for idx := 0; idx < len(list); idx++ {
		if addr == list[idx].(*jobItem).mmbWltAddr {
			return true, idx
		}
	}
	return false, 0
}
