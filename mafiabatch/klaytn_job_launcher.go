package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	dbmlmafiablk "bcapi/database/dbmodels/mafia/blk"
	"bcapi/lib/batch"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"context"
	"encoding/json"
	"errors"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/gochain/v3/common/hexutil"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const klaytnJobLauncherPeriod = 1 * time.Second
const klaytnJobLauncherCyc4Redis = 5
const klaytnJobLauncherMaxRoutineNum = 32
const klaytnJobLauncherMaxTxErrNum = 3

const klaytnJobBachRedisKeyPrefix = "BlkGathTrsn_K0x"
const klaytnJobBachRedisKeyPrefixLen = len(klaytnJobBachRedisKeyPrefix)
const klaytnJobBachTrackingRedisKeyPrefix = "BlkGathTrsn_Trk_K0x"
const klaytnJobBachTrackingRedisKeyPrefixLen = len(klaytnJobBachTrackingRedisKeyPrefix)

const klaytnContextDumpPrefix = "KCtxDump_"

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
	blkchnDvCd string
	bachJobNm  string
	gathday    time.Time
	mmbWltAddr string
	bizWltAddr string
	smctrtAddr string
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
	saved      bool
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
	TrsnKindCd string          `json:"trsn_kind_cd"`
	CoinTknQnt decimal.Decimal `json:"coin_tkn_qnt"`
	NftTknId   int64           `json:"nft_tkn_id"`
	State      int             `json:"state"`
	ExecJobCd  string          `json:"exec_job_cd"`
	ProcTrsnId string          `json:"proc_trsn_id"`
	GasPrice   int64           `json:"gas_price"`
	GasUsed    int64           `json:"gas_used"`
}

// local dump
type dumpHeader struct {
	State      int    `json:"state"`
	ExecJobCd  string `json:"exec_job_cd"`
	ProcTrsnId string `json:"proc_trsn_id"`
	BizWltAddr string `json:"biz_wlt_addr"`
}

func setWork4KlaytnJobLauncher(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	_ = bachExecCd
	_ = workArg

	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "setWork4KlaytnJobLauncher", "PANIC...", r)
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
	keys, err := rClient.Keys(klaytnJobBachTrackingRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		if len(keys) > 0 {
			utility.PrintLog(bcncommon.SystemLogInfo, "setWork4KlaytnJobLauncher", "Found", len(keys), "redis key(s) to recover")

			firstTm := time.Now().Add(klaytnRetryTime1)
			var jobCtx jobItemCtx
			for _, key := range keys {
				err = rClient.GetKey(key, &jobCtx)
				if err == nil {
					newJob := jobItem{
						key:        key,
						blkchnDvCd: blkchnDvCdKlaytn,
						bachJobNm:  jobCtx.BachJobNm,
						gathday:    jobCtx.Gathday,
						mmbWltAddr: jobCtx.MmbWltAddr,
						bizWltAddr: jobCtx.BizWltAddr,
						smctrtAddr: jobCtx.SmctrtAddr,
						trsnKindCd: jobCtx.TrsnKindCd,
						coinTknQnt: jobCtx.CoinTknQnt,
						nftTknId:   jobCtx.NftTknId,
						execJobCd:  jobCtx.ExecJobCd,
						procTrsnId: jobCtx.ProcTrsnId,
						gasPrice:   jobCtx.GasPrice,
						gasUsed:    jobCtx.GasUsed,
						state:      jobCtx.State,
						nextTm:     firstTm,
					}

					workCtx.jobList = append(workCtx.jobList, &newJob)
					utility.PrintLog(bcncommon.SystemLogError, "setWork4KlaytnJobLauncher", "recovering... loaded previous tracking job key: "+newJob.key)

					dumpKey := klaytnContextDumpPrefix + newJob.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
					fErr := loadJobItemDump(&newJob, dumpKey)
					if fErr == nil {
						newJob.saved = true
						utility.PrintLog(bcncommon.SystemLogError, "setWork4KlaytnJobLauncher", "recovering... found context dump with tracking job key: "+newJob.key)
					} else if errors.Is(fErr, os.ErrNotExist) {
						// normal case : no dumped file... nothing to do
					} else {
						// abnormal case
						return nil, fErr
					}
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
		utility.PrintLog(bcncommon.SystemLogError, "setWork4KlaytnJobLauncher->NewPeriodicWork", err)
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
				workCtx.mu.Lock()
				workCtx.jobList = append(workCtx.jobList, argList...)
				workCtx.mu.Unlock()
				argList = nil
			}

			utility.PrintLog(bcncommon.SystemLogError, "klaytnJobLauncherListFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	if availNum <= 0 {
		utility.PrintLog(bcncommon.SystemLogWarn, "klaytnJobLauncherListFunc", "availNum is zero... BC-Node or DB is abnormal? Or, network is slow?")
		return nil, nil
	}

	argList = make([]interface{}, 0, availNum) // max arguments num should be equal or less than with availNum
	now := time.Now()

	workCtx.mu.Lock()
	for idx := 0; idx < len(workCtx.jobList) && len(argList) < availNum; idx++ {
		item := workCtx.jobList[idx].(*jobItem)
		if item.nextTm.Before(now) {
			// move this jobItem from workCtx.trsnList to argList... NOT COPYING!
			argList = append(argList, workCtx.jobList[idx])
			workCtx.jobList = append(workCtx.jobList[0:idx], workCtx.jobList[idx+1:]...)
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

			keys, rErr := rClient.Keys(klaytnJobBachRedisKeyPrefix + "*") // adding * as wildcard
			if rErr == nil {
				if len(keys) > 2*klaytnJobLauncherMaxRoutineNum {
					utility.PrintLog(bcncommon.SystemLogWarn, "klaytnJobLauncherListFunc", "System is slow or too many transaction occurred. redis key num:", len(keys))
				}

				var jobCtx jobItemCtx
				for _, key := range keys {
					if rErr = rClient.GetKey(key, &jobCtx); rErr == nil {
						trackingKey := klaytnJobBachTrackingRedisKeyPrefix + key[klaytnJobBachRedisKeyPrefixLen:]
						if rErr = rClient.Rename(key, trackingKey); rErr == nil {
							newTrsn := jobItem{
								key:        trackingKey,
								blkchnDvCd: blkchnDvCdKlaytn,
								bachJobNm:  jobCtx.BachJobNm,
								gathday:    jobCtx.Gathday,
								mmbWltAddr: jobCtx.MmbWltAddr,
								bizWltAddr: jobCtx.BizWltAddr,
								smctrtAddr: jobCtx.SmctrtAddr,
								trsnKindCd: jobCtx.TrsnKindCd,
								coinTknQnt: jobCtx.CoinTknQnt,
								nftTknId:   jobCtx.NftTknId,
								execJobCd:  jobCtx.ExecJobCd,
								procTrsnId: jobCtx.ProcTrsnId,
								gasPrice:   jobCtx.GasPrice,
								gasUsed:    jobCtx.GasUsed,
								state:      jobCtx.State,
								nextTm:     now,
							}

							if newTrsn.state != jobStateTrack {
								newTrsn.state = jobStateRun
							}

							argList = append(argList, &newTrsn)
							if len(argList) >= availNum {
								break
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
		if !done {
			workCtx.mu.Lock()
			workCtx.jobList = append(workCtx.jobList, arg)
			workCtx.mu.Unlock()
		}

		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "PANIC...", r)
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
			err = klaytnHandleBachGathTrsnJob(w, ctx, job)

		default:
			// need admin alarm
			utility.PrintLog(bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "[FATAL] Unknown batch job name:"+job.bachJobNm+"... deleting redis key")
			job.state = jobStateClear
		}
	}

	if job.state == jobStateTrack && job.trialCnt >= klaytnTrialMax4NotFound {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "Have failed to find this trsnId for about an hour. Deleting redis key:"+job.key)
		job.state = jobStateClear
	} else if job.trialCnt >= klaytnTrialMax {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "This transaction have been in pending status for about a day. Deleting redis key:"+job.key)
		job.state = jobStateClear
	} else if job.txErrCnt >= klaytnJobLauncherMaxTxErrNum {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "Failed to handle this transaction. (multiple failures on BC node). Deleting redis key:"+job.key)
		job.state = jobStateClear
	}

	if err != nil && (job.state == jobStateUpdate || job.state == jobStateUpdateRedis) {
		if !job.saved {
			dumpKey := klaytnContextDumpPrefix + job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
			if writeJobItemDump(job, dumpKey) == nil {
				job.saved = true
			}
		}
	}

	if job.state == jobStateClear {
		if job.saved {
			dumpKey := klaytnContextDumpPrefix + job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
			removeJobItemDump(dumpKey)
		}

		err = delRedisKey(job.key)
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

func klaytnHandleBachGathTrsnJob(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	if strings.Compare(job.execJobCd, bachExecJobCdInit) == 0 {
		err = klaytnBachGathTrsnJobInit(w, job)
	}

	//if strings.Compare(job.execJobCd, bachExecJobCdRestart) == 0 {
	//	err = klaytnBachGathTrsnJobRestart(w, job)
	//}

	if err == nil && strings.Compare(job.execJobCd, bachExecJobCdFeeCharging) == 0 {
		err = klaytnBachGathTrsnJobFeeCharging(w, ctx, job)
	}

	if err == nil && strings.Compare(job.execJobCd, bachExecJobCdApprove) == 0 {
		err = klaytnBachGathTrsnJobApprove(w, ctx, job)
	}

	if err == nil && strings.Compare(job.execJobCd, bachExecJobCdCoinTknTransfer) == 0 {
		err = klaytnBachGathTrsnJobCoinTknTransfer(w, ctx, job)
	}

	if err == nil && strings.Compare(job.execJobCd, bachExecJobCdNftTransfer) == 0 {
		err = klaytnBachGathTrsnJobNftTransfer(w, ctx, job)
	}

	return err
}

func klaytnBachGathTrsnJobInit(w *batch.Work, job *jobItem) (err error) {
	db := w.MustGet("db").(*gorm.DB)
	trsnId := job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]

	if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
		dbSrch := db.Table("biz_wlt biz")
		dbSrch = dbSrch.Select("biz.wlt_addr")
		dbSrch = dbSrch.Joins("INNER JOIN mmb_wlt wlt ON wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", job.mmbWltAddr, coinTknCdKlaytn)
		dbSrch = dbSrch.Where("biz.biz_wlt_reg_id = wlt.biz_wlt_reg_id")
		dbSrch = dbSrch.Limit(1).Find(&job.bizWltAddr)
		if dbSrch.Error != nil {
			return dbSrch.Error
		} else if strings.Compare(job.bizWltAddr, "") == 0 {
			// need admin alarm
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobInit->dbSrch (coin)", "[FATAL] Failed to find biz wallet... ignoring trsnId:"+trsnId+" mmbWltAddr:"+job.mmbWltAddr)

			job.execJobCd = bachExecJobCdClear
			job.state = jobStateClear

			return errors.New("failed to find biz wallet")
		}

		job.execJobCd = bachExecJobCdFeeCharging
		job.state = jobStateRun

		return
	} else if strings.Compare(job.trsnKindCd, trsnKindCdERC20) == 0 || strings.Compare(job.trsnKindCd, trsnKindCdNft) == 0 {
		var srchRslt struct {
			CntzApvYn  string
			BizWltAddr string
		}

		dbSrch := db.Table("mmb_wlt_cntz_info cntz")
		dbSrch = dbSrch.Select("cntz_apv_yn, biz.wlt_addr AS biz_wlt_addr")
		dbSrch = dbSrch.Joins("INNER JOIN mmb_wlt wlt ON wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", job.mmbWltAddr, coinTknCdMafiKlaytn)
		dbSrch = dbSrch.Joins("INNER JOIN smctrt_info smctrt ON smctrt_addr = ?", "0x"+job.smctrtAddr)
		if strings.Compare(job.trsnKindCd, trsnKindCdERC20) == 0 {
			dbSrch = dbSrch.Joins("INNER JOIN biz_wlt biz ON biz.biz_wlt_reg_id = wlt.biz_wlt_reg_id")
		} else { // trsnKindCdNft
			dbSrch = dbSrch.Joins("INNER JOIN nft_crd nft ON nft.smctrt_reg_id = smctrt.smctrt_reg_id AND nft.nft_tkn_id = ?", job.nftTknId)
			dbSrch = dbSrch.Joins("INNER JOIN biz_wlt biz ON biz.biz_wlt_reg_id = nft.biz_wlt_reg_id")
		}
		dbSrch = dbSrch.Where("cntz.wlt_reg_seq = wlt.wlt_reg_seq AND cntz.smctrt_reg_id = smctrt.smctrt_reg_id")
		dbSrch = dbSrch.Limit(1).Find(&srchRslt)
		if dbSrch.Error != nil {
			return dbSrch.Error
		} else if strings.Compare(srchRslt.BizWltAddr, "") == 0 {
			// need admin alarm
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobInit->dbSrch", "[FATAL] Failed to find biz wallet... ignoring trsnId:"+trsnId+" mmbWltAddr:"+job.mmbWltAddr)

			job.execJobCd = bachExecJobCdClear
			job.state = jobStateClear

			return errors.New("failed to find biz wallet")
		}

		// assign biz wallet address to job struct
		job.bizWltAddr = srchRslt.BizWltAddr

		if strings.Compare(srchRslt.CntzApvYn, "N") == 0 { // need approve
			job.execJobCd = bachExecJobCdFeeCharging
			job.state = jobStateRun
		} else { // don't need approve
			if strings.Compare(job.trsnKindCd, trsnKindCdERC20) == 0 {
				job.execJobCd = bachExecJobCdCoinTknTransfer
			} else {
				job.execJobCd = bachExecJobCdNftTransfer
			}
			job.state = jobStateRun
		}

		return err
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobInit->dbSrch", "Unknown trsnKindCd... ignoring trsnId:"+trsnId+" mmbWltAddr:"+job.mmbWltAddr)

		job.execJobCd = bachExecJobCdClear
		job.state = jobStateClear

		return errors.New("unknown trsnKindCd")
	}
}

func klaytnBachGathTrsnJobFeeCharging(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	client := w.MustGet("klaytn").(web3.Client)
	db := w.MustGet("db").(*gorm.DB)

	if job.state == jobStateRun {
		var trsn *web3.Transaction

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
			value := job.coinTknQnt.Mul(decimal.New(1, 18)).BigInt()
			feeDec, feeBig, gasPrice, gasUsed, err = klaytnCalcTrsnFee2SendCoin(client, job.bizWltAddr, job.mmbWltAddr, value)
			if err != nil {
				return err
			}
		} else {
			feeDec, feeBig, gasPrice, gasUsed, err = klaytnCalcTrsnFee2Approve(client, job.bizWltAddr, job.mmbWltAddr, job.smctrtAddr, job.trsnKindCd)
			if err != nil {
				return err
			}
		}

		job.gasPrice = gasPrice
		job.gasUsed = gasUsed

		path := filepath.Join(blkchnDvCdKlaytn, "0x"+job.bizWltAddr, "0x"+job.bizWltAddr+".json")
		trsn, err = klaytnBachSendCoin(client, job.bizWltAddr, job.mmbWltAddr, feeBig, srchRslt.WltPsw, bcnmafiacommon.Wk, path, bcnmafiacommon.MafiaBucketBwKeyFile, 0, 0)
		if err != nil {
			return err
		}

		utility.PrintLog(bcncommon.SystemLogTrace, "klaytnBachGathTrsnJobFeeCharging-->SendCoin", "sending coin (From:"+job.bizWltAddr+", To:"+job.mmbWltAddr+") to approve execution")

		job.procTrsnId = trsn.Hash.Hex()[2:]
		job.updateCtx = &dbmlmafiablk.BlkGathWltTrsnProc{
			//Gathday:       job.gathday,
			MmbWltAddr:    job.mmbWltAddr,
			TrsnId:        job.key[klaytnJobBachTrackingRedisKeyPrefixLen:],
			BachExecJobCd: bachExecJobCdFeeCharging,
			ProcStrdt:     srchRslt.SrvrTime,
			//ProcEnddt: , // after tracking
			BachProcStCd: bachProcStCdProcessing,
			CoinTknCd:    coinTknCdKlaytn,
			TrmsDvCd:     trmsDvCdCoin,
			CoinTknQnt:   feeDec,
			//CommCoinQnt: , // after tracking
			WdrwWltAddr: job.bizWltAddr,
			RcvWltAddr:  job.mmbWltAddr,
			ProcTrsnId:  job.procTrsnId,
		}

		job.state = jobStateUpdate
	}

	if job.state == jobStateUpdate {
		trsnProc := job.updateCtx.(*dbmlmafiablk.BlkGathWltTrsnProc)

		dbTrsnProc := db.Model(trsnProc).Omit("proc_enddt, comm_coin_qnt").Create(trsnProc)
		if dbTrsnProc.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobFeeCharging-->dbTrsnProc", "failed to insert new 'blk_gath_wlt_trsn_proc'")
			return dbTrsnProc.Error
		}

		if job.saved {
			dumpKey := klaytnContextDumpPrefix + job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
			removeJobItemDump(dumpKey)
			job.saved = false
		}

		job.state = jobStateUpdateRedis
	}

	if job.state == jobStateUpdateRedis {
		job.state = jobStateTrack
		err = updateJobRedisInfo(job)
		if err != nil {
			job.state = jobStateUpdateRedis
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobFeeCharging-->updateJobRedisInfo", "failed to update redis")
			return err
		}

		if job.saved {
			dumpKey := klaytnContextDumpPrefix + job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
			removeJobItemDump(dumpKey)
			job.saved = false
		}

		return nil
	}

	if job.state == jobStateTrack {
		status, result, trkErr := klaytnTrackTrsnStatus(ctx, client, job.procTrsnId, false)
		if status == statusDone {
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					if tx != nil {
						tx.Rollback()
					}
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobFeeCharging", "PANIC...", r)
					err = errors.New("panic recovered")
				}
			}()

			err = klaytnBachUpdateWltTrsnProcTx(tx, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), "", false)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobFeeCharging-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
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
		} else if status == statusNotFound || status == statusPending {
			return nil
		} else { // statusError {
			return trkErr
		}
	}

	return nil
}

func klaytnBachGathTrsnJobApprove(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	client := w.MustGet("klaytn").(web3.Client)
	db := w.MustGet("db").(*gorm.DB)

	if job.state == jobStateRun {
		trsn, srvrTime, err := klaytnSendApproveReq(db, client, job.blkchnDvCd, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, job.gasPrice, job.gasUsed)
		if err != nil {
			return nil
		}

		job.procTrsnId = trsn.Hash.Hex()[2:]
		job.updateCtx = &dbmlmafiablk.BlkGathWltTrsnProc{
			//Gathday:       job.gathday,
			MmbWltAddr:    job.mmbWltAddr,
			TrsnId:        job.key[klaytnJobBachTrackingRedisKeyPrefixLen:],
			BachExecJobCd: bachExecJobCdApprove,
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

		txAprvTrsn := db.Model(&aprvTrsn).Omit("proc_enddt, coin_tkn_cd, trms_dv_cd, coin_tkn_qnt, comm_coin_qnt").Create(&aprvTrsn)
		if txAprvTrsn.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobApprove-->txAprvTrsn", "failed to insert new 'blk_gath_wlt_trsn_proc'")
			return txAprvTrsn.Error
		}

		if job.saved {
			dumpKey := klaytnContextDumpPrefix + job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
			removeJobItemDump(dumpKey)
			job.saved = false
		}

		job.state = jobStateUpdateRedis
	}

	if job.state == jobStateUpdateRedis {
		job.state = jobStateTrack
		err = updateJobRedisInfo(job)
		if err != nil {
			job.state = jobStateUpdateRedis
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobApprove-->updateJobRedisInfo", "failed to update redis")
			return err
		}

		if job.saved {
			dumpKey := klaytnContextDumpPrefix + job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
			removeJobItemDump(dumpKey)
			job.saved = false
		}

		return nil
	}

	if job.state == jobStateTrack {
		status, result, trkErr := klaytnTrackTrsnStatus(ctx, client, job.procTrsnId, false)
		if status == statusDone {
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					if tx != nil {
						tx.Rollback()
					}
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobApprove", "PANIC...", r)
					err = errors.New("panic recovered")
				}
			}()

			err = klaytnBachUpdateWltTrsnProcTx(tx, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), "", false)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobApprove-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
				tx.Rollback()
				return err
			}

			txCntz := tx.Table("mmb_wlt_cntz_info cntz, mmb_wlt wlt, smctrt_info smctrt")
			txCntz = txCntz.Where("wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", job.mmbWltAddr, coinTknCdMafiKlaytn)
			txCntz = txCntz.Where("smctrt_addr = ?", "0x"+job.smctrtAddr)
			txCntz = txCntz.Where("cntz.wlt_reg_seq = wlt.wlt_reg_seq AND cntz.smctrt_reg_id = smctrt.smctrt_reg_id")
			txCntz = txCntz.Update("cntz_apv_yn", "Y")
			if txCntz.Error != nil {
				tx.Rollback()
				return txCntz.Error
			} else if txCntz.RowsAffected != 1 {
				utility.PrintLog(bcncommon.SystemLogWarn, "klaytnBachGathTrsnJobApprove-->UpdateProcTx", "failed to update 'cntz_apv_yn' with procTrsnId:"+job.procTrsnId)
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

func klaytnBachGathTrsnJobCoinTknTransfer(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	client := w.MustGet("klaytn").(web3.Client)
	db := w.MustGet("db").(*gorm.DB)

	if job.state == jobStateRun {
		var trsn *web3.Transaction
		var srvrTime time.Time
		var coinTknCd2Send, trmsDvCd2Send string

		if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
			var srchRslt struct {
				MmbRegId  string
				MmbWltPsw string
				SrvrTime  time.Time
			}

			dbSrch := db.Table("mmb_wlt wlt")
			dbSrch = dbSrch.Select("wlt.mmb_reg_id, wlt.wlt_psw AS mmb_wlt_psw, biz.wlt_addr AS biz_wlt_addr, biz.wlt_psw AS biz_wlt_psw, biz.hold_coin_qnt, now() AS srvr_time")
			dbSrch = dbSrch.Joins("INNER JOIN biz_wlt biz ON biz.biz_wlt_reg_id = wlt.biz_wlt_reg_id")
			dbSrch = dbSrch.Where("wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", job.mmbWltAddr, coinTknCdKlaytn)
			dbSrch = dbSrch.Limit(1).Find(&srchRslt)
			if dbSrch.Error != nil {
				return dbSrch.Error
			}

			path := filepath.Join(blkchnDvCdKlaytn, srchRslt.MmbRegId, "0x"+job.mmbWltAddr+".json")
			value := job.coinTknQnt.Mul(decimal.New(1, 18)).BigInt()
			trsn, err = klaytnBachSendCoin(client, job.mmbWltAddr, job.bizWltAddr, value, srchRslt.MmbWltPsw, bcnmafiacommon.MWk, path, bcnmafiacommon.MafiaBucketMmKeyFile, job.gasPrice, job.gasUsed)
			if err != nil {
				return err
			}

			srvrTime = srchRslt.SrvrTime
			coinTknCd2Send = coinTknCdKlaytn
			trmsDvCd2Send = trmsDvCdCoin
		} else { // trsnKindCdERC20
			var bizWlt struct {
				WltPsw   string
				SmctrtCd string
				SrvrTime time.Time
			}

			dbBizWlt := db.Table("biz_wlt biz").Select("wlt_psw, smctrt_cd, now() AS srvr_time")
			dbBizWlt = dbBizWlt.Joins("LEFT OUTER JOIN smctrt_info smctrt ON smctrt_addr = ? AND smctrt.blkchn_dv_cd = ? AND smctrt_st_cd = 'BC00400001'", "0x"+job.smctrtAddr, job.blkchnDvCd)
			dbBizWlt = dbBizWlt.Where("wlt_addr = ? AND biz.blkchn_dv_cd = ? AND wlt_st_cd = 'WL00100001'", job.bizWltAddr, job.blkchnDvCd)
			dbBizWlt = dbBizWlt.Limit(1).Find(&bizWlt)
			if dbBizWlt.Error != nil {
				return dbBizWlt.Error
			}

			value := job.coinTknQnt.Mul(decimal.New(1, mafiTokenDecimals)).BigInt()
			trsn, err = klaytnBachTransferFrom(client, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, value, job.nftTknId, bizWlt.WltPsw, bizWlt.SmctrtCd)
			if err != nil {
				return err
			}

			srvrTime = bizWlt.SrvrTime
			coinTknCd2Send = coinTknCdMafiKlaytn
			trmsDvCd2Send = trmsDvCdERC20
		}

		job.procTrsnId = trsn.Hash.Hex()[2:]
		job.updateCtx = &dbmlmafiablk.BlkGathWltTrsnProc{
			//Gathday:       job.gathday,
			MmbWltAddr:    job.mmbWltAddr,
			TrsnId:        job.key[klaytnJobBachTrackingRedisKeyPrefixLen:],
			BachExecJobCd: bachExecJobCdCoinTknTransfer,
			ProcStrdt:     srvrTime,
			//ProcEnddt: , after tracking
			BachProcStCd: bachProcStCdProcessing,
			CoinTknCd:    coinTknCd2Send,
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

		dbSendTrsn := db.Model(&sendTrsn).Omit("proc_enddt, comm_coin_qnt").Create(&sendTrsn)
		if dbSendTrsn.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->dbSendTrsn", "failed to insert new 'blk_gath_wlt_trsn_proc'")
			return dbSendTrsn.Error
		}

		if job.saved {
			dumpKey := klaytnContextDumpPrefix + job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
			removeJobItemDump(dumpKey)
			job.saved = false
		}

		job.state = jobStateUpdateRedis
	}

	if job.state == jobStateUpdateRedis {
		job.state = jobStateTrack
		err = updateJobRedisInfo(job)
		if err != nil {
			job.state = jobStateUpdateRedis
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->updateJobRedisInfo", "failed to update redis")
			return err
		}

		if job.saved {
			dumpKey := klaytnContextDumpPrefix + job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
			removeJobItemDump(dumpKey)
			job.saved = false
		}

		return nil
	}

	if job.state == jobStateTrack {
		status, result, trkErr := klaytnTrackTrsnStatus(ctx, client, job.procTrsnId, false)
		if status == statusDone {
			if strings.Compare(result.trmsStCd, trmsStCdSuc) == 0 {
				// get coin balance
				coinBal, errBal := client.GetBalance(ctx, "0x"+job.bizWltAddr, nil)
				if errBal != nil {
					return errBal
				}

				// get token balance
				var tknBalDec decimal.Decimal
				if strings.Compare(job.trsnKindCd, trsnKindCdERC20) == 0 {
					balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
						Account: job.bizWltAddr,
						To:      job.smctrtAddr,
					}

					var errMsg string
					_, tknBalDec, errMsg = klaytnsdkservice.BalanceOf(balanceOfForm, smctrtCdERC20, mafiTokenDecimals, client)
					if strings.Compare(errMsg, "") != 0 {
						return errors.New("failed to get token balance")
					}
				}

				tx := db.Begin()
				defer func() {
					if r := recover(); r != nil {
						if tx != nil {
							tx.Rollback()
						}
						utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer", "PANIC...", r)
						err = errors.New("panic recovered")
					}
				}()

				err = klaytnBachUpdateWltTrsnProcTx(tx, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), job.key[klaytnJobBachTrackingRedisKeyPrefixLen:], true)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
					tx.Rollback()
					return err
				}

				err = klaytnUpdateMmbBizWltBal(tx, job.mmbWltAddr, job.bizWltAddr, job.coinTknQnt, coinBal, job.trsnKindCd == trsnKindCdERC20, tknBalDec)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->klaytnUpdateMmbBizWltBal", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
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
				err = klaytnBachUpdateWltTrsnProcTx(db, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), "", false)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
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

func klaytnBachGathTrsnJobNftTransfer(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	client := w.MustGet("klaytn").(web3.Client)
	db := w.MustGet("db").(*gorm.DB)

	if job.state == jobStateRun {
		var bizWlt struct {
			WltPsw   string
			SmctrtCd string
			SrvrTime time.Time
		}

		dbBizWlt := db.Table("biz_wlt biz").Select("wlt_psw, smctrt_cd, now() AS srvr_time")
		dbBizWlt = dbBizWlt.Joins("LEFT OUTER JOIN smctrt_info smctrt ON smctrt_addr = ? AND smctrt.blkchn_dv_cd = ? AND smctrt_st_cd = 'BC00400001'", "0x"+job.smctrtAddr, job.blkchnDvCd)
		dbBizWlt = dbBizWlt.Where("wlt_addr = ? AND biz.blkchn_dv_cd = ? AND wlt_st_cd = 'WL00100001'", job.bizWltAddr, job.blkchnDvCd)
		dbBizWlt = dbBizWlt.Limit(1).Find(&bizWlt)
		if dbBizWlt.Error != nil {
			return dbBizWlt.Error
		}

		trsn, err := klaytnBachTransferFrom(client, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, big.NewInt(job.coinTknQnt.IntPart()), job.nftTknId, bizWlt.WltPsw, bizWlt.SmctrtCd)
		if err != nil {
			return err
		}

		job.procTrsnId = trsn.Hash.Hex()[2:]
		job.updateCtx = &dbmlmafiablk.BlkGathNftTrsnProc{
			//Gathday:       job.gathday,
			MmbWltAddr:    job.mmbWltAddr,
			TrsnId:        job.key[klaytnJobBachTrackingRedisKeyPrefixLen:],
			BachExecJobCd: bachExecJobCdCoinTknTransfer,
			ProcStrdt:     bizWlt.SrvrTime,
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

		dbSendTrsn := db.Model(&sendTrsn).Omit("proc_enddt, comm_coin_qnt").Create(&sendTrsn)
		if dbSendTrsn.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobNftTransfer-->dbSendTrsn", "failed to insert new 'blk_gath_wlt_trsn_proc'")
			return dbSendTrsn.Error
		}

		if job.saved {
			dumpKey := klaytnContextDumpPrefix + job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
			removeJobItemDump(dumpKey)
			job.saved = false
		}

		job.state = jobStateUpdateRedis
	}

	if job.state == jobStateUpdateRedis {
		job.state = jobStateTrack
		err = updateJobRedisInfo(job)
		if err != nil {
			job.state = jobStateUpdateRedis
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobNftTransfer-->updateJobRedisInfo", "failed to update redis")
			return err
		}

		if job.saved {
			dumpKey := klaytnContextDumpPrefix + job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]
			removeJobItemDump(dumpKey)
			job.saved = false
		}

		return nil
	}

	if job.state == jobStateTrack {
		status, result, trkErr := klaytnTrackTrsnStatus(ctx, client, job.procTrsnId, false)
		if status == statusDone {
			if strings.Compare(result.trmsStCd, trmsStCdSuc) == 0 {
				trmsStCd := trmsStCdFail

				var srchRslt struct {
					NftCrdRegId string
					MmbRegId    string
				}

				dbSrch := db.Table("nft_crd crd, mmb_wlt wlt").Select("crd.nft_crd_reg_id, wlt.mmb_reg_id")
				dbSrch = dbSrch.Joins("INNER JOIN smctrt_info smctrt ON smctrt.smctrt_addr = ? AND smctrt.smctrt_st_cd = 'BC00400001'", "0x"+job.smctrtAddr)
				dbSrch = dbSrch.Where("crd.smctrt_reg_id = smctrt.smctrt_reg_id AND nft_tkn_id = ?", job.nftTknId)
				dbSrch = dbSrch.Where("wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", job.mmbWltAddr, coinTknCdMafiKlaytn)
				dbSrch = dbSrch.Limit(1).Find(&srchRslt)
				if dbSrch.Error != nil {
					return dbSrch.Error
				} else if strings.Compare(srchRslt.NftCrdRegId, "") == 0 {
					// need admin alarm
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobNftTransfer-->dbSrch", "failed to find NFT card by smctrtAddr:"+job.smctrtAddr+" nftTknId:", job.nftTknId)
				} else if strings.Compare(srchRslt.MmbRegId, "") == 0 {
					// need admin alarm
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobNftTransfer-->dbSrch", "failed to find mmbRegId by wltAddr:"+job.mmbWltAddr)
				} else {
					trmsStCd = result.trmsStCd
				}

				tx := db.Begin()
				defer func() {
					if r := recover(); r != nil {
						if tx != nil {
							tx.Rollback()
						}
						utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer", "PANIC...", r)
						err = errors.New("panic recovered")
					}
				}()

				if err = klaytnBachUpdateNftTrsnProcTx(tx, job.procTrsnId, trmsStCd, decimal.NewFromBigInt(result.fee, -18), job.key[klaytnJobBachTrackingRedisKeyPrefixLen:], srchRslt.NftCrdRegId, srchRslt.MmbRegId, true); err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobNftTransfer-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
					return err
				}

				err = klaytnBachUpdateBizWltCoin(client, ctx, tx, job.bizWltAddr)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->klaytnBachUpdateBizWltCoin", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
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
				if err = klaytnBachUpdateNftTrsnProcTx(db, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), job.key[klaytnJobBachTrackingRedisKeyPrefixLen:], "", "", false); err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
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

func klaytnBachSendCoin(client web3.Client, fromAddr, toAddr string, value *big.Int, passwd, key, path string, bucket int, gasPrice, gasUsed int64) (trsn *web3.Transaction, err error) {
	password, errMsg := klaytnsdkutility.GetPassword(passwd, key)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnBachSendCoin-->GetPassword", bcnmafiacommon.E000900013+": "+errMsg)
		return nil, errors.New(errMsg)
	}

	sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{
		Account:  fromAddr,
		To:       toAddr,
		Path:     path,
		Bucket:   bucket,
		Password: password,
	}

	if gasUsed == 0 {
		trsn, errMsg = klaytnsdkservice.SendCoinNew(sendCoinInfo, value, client)
	} else {
		trsn, errMsg = klaytnsdkservice.SendCoinWithFixedFee(sendCoinInfo, value, client, gasPrice, gasUsed)
	}
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnBachSendCoin-->SendCoinNew", errMsg)
		return nil, errors.New(errMsg)
	}

	return trsn, err
}

func klaytnBachTransferFrom(client web3.Client, mmbWltAddr, bizWltAddr, smctrtAddr string, coinTknQnt *big.Int, nftTknId int64, passwd, smctrtCd string) (trsn *web3.Transaction, err error) {
	password, errMsg := klaytnsdkutility.GetPassword(passwd, bcnmafiacommon.Wk)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnBachTransferFrom-->GetPassword", bcnmafiacommon.E000900013+": "+errMsg)
		return nil, errors.New(errMsg)
	}

	execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
		Account:      bizWltAddr,
		To:           smctrtAddr,
		Path:         filepath.Join(blkchnDvCdKlaytn, "0x"+bizWltAddr, "0x"+bizWltAddr+".json"),
		ContractType: smctrtCd,
		Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
		Password:     password,
	}

	if strings.Compare(smctrtCd, smctrtCdERC20) == 0 {
		execTxInfo.FuncName = "transferFrom"
		tknQnt := coinTknQnt
		trsn, errMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(mmbWltAddr), common.HexToAddress(bizWltAddr), tknQnt)
	} else { // erc721, erc1155(nft, staking, union, ...)
		execTxInfo.FuncName = "safeTransferFrom"
		trsn, errMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(mmbWltAddr), common.HexToAddress(bizWltAddr), big.NewInt(nftTknId), big.NewInt(1), []byte{})
	}

	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnBachTransferFrom-->ExecNewTx", errMsg)
		return nil, errors.New(errMsg)
	}

	return trsn, nil
}

func klaytnBachUpdateWltTrsnProcTx(tx *gorm.DB, procTrsnId, trmsStCd string, fee decimal.Decimal, trsnId string, bTrsnDone bool) error {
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
			utility.PrintLog(bcncommon.SystemLogWarn, "klaytnBachUpdateWltTrsnProcTx->txNftProc", "something wrong... is it duplicate? need to check blk_gath_trsn with trsnId:", trsnId)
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
}

func klaytnBachUpdateNftTrsnProcTx(tx *gorm.DB, procTrsnId, trmsStCd string, fee decimal.Decimal, trsnId, nftCrdRegId, mmbRegId string, bTrsnDone bool) error {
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
		updStr["trsc.nft_trsc_st_cd"] = "NF00700008"

		updStr["crd.cur_ownr_mmb_reg_id"] = mmbRegId
		updStr["crd.nft_crd_st_cd"] = "NF00300004"
		updStr["crd.moddt"] = gorm.Expr("now()")
		updStr["crd.modifr"] = ""

		txNftProc := tx.Table("blk_gath_nft_trsn_proc proc, nft_crd_trsc_info trsc, nft_crd crd")
		txNftProc = txNftProc.Where("proc.proc_trsn_id = ?", procTrsnId)
		txNftProc = txNftProc.Where("trsc.pch_trsn_id = ?", trsnId)
		txNftProc = txNftProc.Where("crd.nft_crd_reg_id = ?", nftCrdRegId)
		txNftProc = txNftProc.Updates(updStr)
		if txNftProc.Error != nil {
			return txNftProc.Error
		} else if txNftProc.RowsAffected != 3 {
			return errors.New("failed to update")
		}
		return nil
	} else {
		txNftProc := tx.Table("blk_gath_nft_trsn_proc proc")
		txNftProc = txNftProc.Where("proc.proc_trsn_id = ?", procTrsnId)
		txNftProc = txNftProc.Updates(updStr)
		if txNftProc.Error != nil {
			return txNftProc.Error
		} else if txNftProc.RowsAffected != 1 {
			return errors.New("failed to update")
		}
		return nil
	}
}

func klaytnUpdateMmbBizWltBal(tx *gorm.DB, mmbWltAddr, bizWltAddr string, coinTknQnt decimal.Decimal, coinBal *big.Int, bTkn bool, tknBalDec decimal.Decimal) error {
	updStr := map[string]interface{}{
		"mmb.hold_coin_qnt": gorm.Expr("mmb.hold_coin_qnt + ?", coinTknQnt),
		"mmb.modifr":        "",
		"mmb.moddt":         gorm.Expr("now()"),
		"biz.hold_coin_qnt": decimal.NewFromBigInt(coinBal, -18),
		"biz.modifr":        "",
		"biz.moddt":         gorm.Expr("now()"),
	}

	var coinTknCd = coinTknCdKlaytn
	if bTkn {
		updStr["biz.hold_tkn_qnt"] = tknBalDec
		coinTknCd = coinTknCdMafiKlaytn
	}

	txUpdWlt := tx.Table("mmb_wlt mmb, biz_wlt biz")
	txUpdWlt = txUpdWlt.Where("mmb.wlt_addr = ? AND mmb.coin_tkn_cd = ?", mmbWltAddr, coinTknCd)
	txUpdWlt = txUpdWlt.Where("biz.wlt_addr = ?", bizWltAddr)
	txUpdWlt = txUpdWlt.Updates(updStr)
	if txUpdWlt.Error != nil {
		return txUpdWlt.Error
	} else if txUpdWlt.RowsAffected != 2 {
		return errors.New("failed to update")
	} else {
		return nil
	}
}

func klaytnBachUpdateBizWltCoin(client web3.Client, ctx context.Context, tx *gorm.DB, bizWltAddr string) error {
	balance, err := client.GetBalance(ctx, "0x"+bizWltAddr, nil)
	if err != nil {
		return err
	}
	balanceDecimal := decimal.NewFromBigInt(balance, -18)

	txUpdWlt := tx.Table("biz_wlt")
	txUpdWlt = txUpdWlt.Where("wlt_addr = ?", bizWltAddr)
	txUpdWlt = txUpdWlt.Updates(map[string]interface{}{"hold_coin_qnt": balanceDecimal, "modifr": "", "moddt": gorm.Expr("now()")})
	if txUpdWlt.Error != nil {
		return txUpdWlt.Error
	} else if txUpdWlt.RowsAffected != 1 {
		return errors.New("failed to update")
	} else {
		return nil
	}
}

func klaytnCalcTrsnFee2SendCoin(client web3.Client, bizWltAddr, mmbWltAddr string, value *big.Int) (decimal.Decimal, *big.Int, int64, int64, error) {
	mmbWlt := common.HexToAddress(mmbWltAddr)
	bizWlt := common.HexToAddress(bizWltAddr)

	msg := map[string]interface{}{
		"From":  bizWlt, //mmbWlt,
		"To":    mmbWlt, //bizWlt,
		"Value": hexutil.EncodeUint64(value.Uint64()),
		"Data":  "",
	}

	feeString, gasPrice, gasUsed, err := klaytnsdkservice.GetEstimateGas(msg, client)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnCalcTrsnFee2SendCoin-->GetEstimateGas", err)
		return decimal.Zero, nil, 0, 0, err
	}

	feeDec, err := decimal.NewFromString(feeString)
	if err != nil {
		return decimal.Zero, nil, 0, 0, err
	}

	feeBig := feeDec.Mul(decimal.New(1, 18)).BigInt()
	return feeDec, feeBig, gasPrice, gasUsed, nil
}

func klaytnCalcTrsnFee2Approve(client web3.Client, bizWltAddr, mmbWltAddr, smctrtAddr string, trsnKindCd string) (decimal.Decimal, *big.Int, int64, int64, error) {
	input := make([]byte, 68, 68)

	if strings.Compare(trsnKindCd, trsnKindCdERC20) == 0 {
		// set approve function signature
		input[0] = 0x09
		input[1] = 0x5e
		input[2] = 0xa7
		input[3] = 0xb3

		// set amount - 32bytes-0xFF (max uint256)
		for idx := 36; idx < 68; idx++ {
			input[idx] = 0xFF
		}
	} else { // trsnKindCdNft
		// set setApprovalForAll function signature
		input[0] = 0xa2
		input[1] = 0x2c
		input[2] = 0xb4
		input[3] = 0x65

		// set approved - true (bool)
		input[67] = 0x01
	}

	// set address - 12bytes 0x00 + 20bytes address
	operatorWlt := common.HexToAddress("0x" + mmbWltAddr) //common.HexToAddress("0x" + bizWltAddr)
	for i := 0; i < 20; i++ {
		input[16+i] = operatorWlt[i]
	}

	msg := map[string]interface{}{
		"From":  common.HexToAddress(bizWltAddr), //common.HexToAddress(mmbWltAddr),
		"To":    common.HexToAddress(smctrtAddr),
		"Value": hexutil.EncodeUint64(0),
		"Data":  hexutil.Encode(input),
	}

	feeString, gasPrice, gasUsed, err := klaytnsdkservice.GetEstimateGas(msg, client)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnCalcTrsnFee2Approve-->GetEstimateGas", err)
		return decimal.Zero, nil, 0, 0, err
	}

	feeDec, err := decimal.NewFromString(feeString)
	if err != nil {
		return decimal.Zero, nil, 0, 0, err
	}

	feeBig := feeDec.Mul(decimal.New(1, 18)).BigInt()
	return feeDec, feeBig, gasPrice, gasUsed, nil
}

func klaytnSendApproveReq(db *gorm.DB, client web3.Client, blkchnDvCd, mmbWltAddr, bizWltAddr, smctrtAddr string, gasPrice, gasLimit int64) (trsn *web3.Transaction, srvrTime time.Time, err error) {
	var wltInfo struct {
		MmbRegId string
		WltPsw   string
		SmctrtCd string
		SrvrTime time.Time
	}

	dbMmbWlt := db.Table("mmb_wlt wlt").Select("mmb_reg_id, wlt_psw, smctrt_cd, now() AS srvr_time")
	dbMmbWlt = dbMmbWlt.Joins("LEFT OUTER JOIN smctrt_info smctrt ON smctrt_addr = ? AND smctrt.blkchn_dv_cd = ? AND smctrt_st_cd = 'BC00400001'", "0x"+smctrtAddr, blkchnDvCd)
	dbMmbWlt = dbMmbWlt.Where("wlt_addr = ? AND coin_tkn_cd = ? AND wlt_st_cd = 'WL00100001'", mmbWltAddr, coinTknCdMafiKlaytn)
	dbMmbWlt = dbMmbWlt.Limit(1).Find(&wltInfo)
	if dbMmbWlt.Error != nil {
		return nil, srvrTime, dbMmbWlt.Error
	} else if strings.Compare(wltInfo.WltPsw, "") == 0 {
		return nil, srvrTime, errors.New("failed to find member wallet passwd")
	} else if strings.Compare(wltInfo.SmctrtCd, "") == 0 {
		return nil, srvrTime, errors.New("failed to find smart contract info")
	}

	password, errMsg := klaytnsdkutility.GetPassword(wltInfo.WltPsw, bcnmafiacommon.MWk)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnSendApproveReq-->GetPassword", errMsg)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
		return nil, srvrTime, errors.New(errMsg)
	}

	execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
		Account:      mmbWltAddr,
		To:           smctrtAddr,
		Path:         filepath.Join(blkchnDvCdKlaytn, wltInfo.MmbRegId, "0x"+mmbWltAddr+".json"),
		ContractType: wltInfo.SmctrtCd,
		Bucket:       bcnmafiacommon.MafiaBucketMmKeyFile,
		Password:     password,
		//RegID:,
	}

	if strings.Compare(wltInfo.SmctrtCd, smctrtCdERC20) == 0 {
		execTxInfo.FuncName = "approve"
		trsn, errMsg = klaytnsdkservice.ExecNewTxWithFixedFee(execTxInfo, client, gasPrice, gasLimit, common.HexToAddress(bizWltAddr), new(big.Int).SetBytes(maxUint256Buf))
	} else { // erc721, erc1155(nft, staking, union, ...)
		execTxInfo.FuncName = "setApprovalForAll"
		trsn, errMsg = klaytnsdkservice.ExecNewTxWithFixedFee(execTxInfo, client, gasPrice, gasLimit, common.HexToAddress(bizWltAddr), true)
	}

	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnSendApproveReq-->ExecNewTx", errMsg)
		return nil, srvrTime, errors.New(errMsg)
	}

	return trsn, wltInfo.SrvrTime, nil
}

func updateJobRedisInfo(job *jobItem) (err error) {
	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "updateJobRedisInfo", "PANIC...", r)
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
		TrsnKindCd: job.trsnKindCd,
		CoinTknQnt: job.coinTknQnt,
		NftTknId:   job.nftTknId,
		State:      job.state,
		ExecJobCd:  job.execJobCd,
		ProcTrsnId: job.procTrsnId,
		GasPrice:   job.gasPrice,
		GasUsed:    job.gasUsed,
	}
	err = rClient.SetKey(job.key, &jobCtx, 0)

	return err
}

func writeJobItemDump(job *jobItem, key string) (err error) {
	done := false

	file, fErr := os.Create(key)
	if fErr != nil {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "writeJobItemDump", "failed to create file. file name:", key)
		return fErr
	}

	defer func() {
		if file.Close() != nil {
			utility.PrintLog(bcncommon.SystemLogError, "writeJobItemDump", "failed to close file. file name:", key)
		}

		if !done {
			// need admin alarm
			if os.Remove(key) != nil {
				utility.PrintLog(bcncommon.SystemLogError, "writeJobItemDump", "failed to remove file. file name:", key)
			}
		}
	}()

	encoder := json.NewEncoder(file)

	header := dumpHeader{
		State:      job.state,
		ExecJobCd:  job.execJobCd,
		ProcTrsnId: job.procTrsnId,
		BizWltAddr: job.bizWltAddr,
	}

	err = encoder.Encode(header)
	if err != nil {
		return err
	}

	if job.state == jobStateUpdate {
		err = encoder.Encode(job.updateCtx)
		if err != nil {
			return err
		}
	}

	done = true
	return nil
}

func loadJobItemDump(job *jobItem, key string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("panic recovered")
		}
	}()

	file, fErr := os.Open(key)
	if fErr != nil {
		return fErr
	}

	defer func() {
		if file.Close() != nil {
			utility.PrintLog(bcncommon.SystemLogError, "loadJobItemDump", "failed to close file. file name:", key)
		}
	}()

	decoder := json.NewDecoder(file)

	var header dumpHeader
	err = decoder.Decode(&header)
	if err != nil {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "loadJobItemDump", "failed to decode dump header. file name:", key)
		return
	}

	if header.State == jobStateUpdate {
		switch header.ExecJobCd {
		case bachExecJobCdFeeCharging:
			var ctx dbmlmafiablk.BlkGathWltTrsnProc
			job.updateCtx = &ctx

		case bachExecJobCdApprove:
			var ctx dbmlmafiablk.BlkGathWltTrsnProc
			job.updateCtx = &ctx

		case bachExecJobCdCoinTknTransfer:
			var ctx dbmlmafiablk.BlkGathWltTrsnProc
			job.updateCtx = &ctx

		case bachExecJobCdNftTransfer:
			var ctx dbmlmafiablk.BlkGathNftTrsnProc
			job.updateCtx = &ctx

			//default: should not be happened
		}

		err = decoder.Decode(job.updateCtx)
		if err == nil {
			job.state = header.State
			job.execJobCd = header.ExecJobCd
			job.procTrsnId = header.ProcTrsnId
			job.bizWltAddr = header.BizWltAddr
		} else {
			// need admin alarm
			utility.PrintLog(bcncommon.SystemLogError, "loadJobItemDump", "failed to decode dump context. file name:", key)

			job.updateCtx = nil
			return err
		}
	} else if header.State == jobStateUpdateRedis {
		job.state = header.State
		job.execJobCd = header.ExecJobCd
		job.procTrsnId = header.ProcTrsnId
		job.bizWltAddr = header.BizWltAddr
	}

	return nil
}

func removeJobItemDump(key string) {
	err := os.Remove(key)
	if err != nil {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "removeJobItemDump", "failed to remove file. file name:", key)
	}
}
