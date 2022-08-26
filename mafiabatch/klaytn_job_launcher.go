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
	"errors"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/gochain/v3/common/hexutil"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"math/big"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const klaytnJobLauncherPeriod = 3 * time.Second
const klaytnJobLauncherMaxRoutineNum = 16

const klaytnJobLauncherTrackRetryTime = 15 * time.Minute
const klaytnJobLauncherUpdateRetryTime = 10 * time.Second
const klaytnJobLauncherTrialNumWithoutWait = 3
const klaytnJobLauncherTrialNum4NotFound = 7 // 3*time.Second * 2 + 15*time.Minute * 4 = 1hour 6sec... then delete it
const klaytnJobLauncherTrialMax = 100        // 15min * 100 = 1500min = 25hour... then delete it

const klaytnJobBachRedisKeyPrefix = "BlkGathTrsn_K0x"
const klaytnJobBachRedisKeyPrefixLen = len(klaytnJobBachRedisKeyPrefix)
const klaytnJobBachTrackingRedisKeyPrefix = "BlkGathTrsn_Trk_K0x"
const klaytnJobBachTrackingRedisKeyPrefixLen = len(klaytnJobBachTrackingRedisKeyPrefix)

const (
	jobBachBlkGathTrsn = "BlkGathTrsn"
)

const (
	jobStateRun = iota
	jobStateUpdate
	jobStateUpdateRedis
	jobStateTrack
	jobStateClear
)

type jobItem struct {
	key        string
	bachJobNm  string
	gathday    time.Time
	mmbWltAddr string
	bizWltAddr string
	smctrtAddr string
	trsnKindCd string
	coinTknQnt decimal.Decimal
	nftTknId   int
	execJobCd  string
	procTrsnId string
	state      int
	trialCnt   uint
	nextTm     time.Time
	updateCtx  interface{}
	saved      bool
}

type klaytnJobLauncherCtx struct {
	jobList   []*jobItem
	mu        sync.Mutex
	runCnt    uint
	cumErrNum uint
}

type jobItemCtx struct {
	BachJobNm  string          `json:"bach_job_nm"`
	Gathday    time.Time       `json:"gathday"`
	MmbWltAddr string          `json:"mmb_wlt_addr"`
	BizWltAddr string          `json:"biz_wlt_addr"`
	SmctrtAddr string          `json:"smctrt_addr"`
	TrsnKindCd string          `json:"trsn_kind_cd"`
	CoinTknQnt decimal.Decimal `json:"coin_tkn_qnt"`
	NftTknId   int             `json:"nft_tkn_id"`
	State      int             `json:"state"`
	ExecJobCd  string          `json:"exec_job_cd"`
	ProcTrsnId string          `json:"proc_trsn_id"`
}

func setWork4KlaytnJobLauncher(b *batch.Batch, tag string) (w *batch.Work, err error) {
	workCtx := klaytnJobLauncherCtx{jobList: make([]*jobItem, 0, 2*klaytnJobLauncherMaxRoutineNum)}

	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "setWork4KlaytnJobLauncher", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	// recovery from unexpected stop/crash (if happened) - load tracking status keys
	keys, err := rClient.Keys(klaytnJobBachTrackingRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		var jobCtx jobItemCtx
		for _, key := range keys {
			err = rClient.GetKey(key, &jobCtx)
			if err == nil {
				newJob := jobItem{
					key:        key,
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
					state:      jobCtx.State,
				}
				workCtx.jobList = append(workCtx.jobList, &newJob)
				utility.PrintLog(bcncommon.SystemLogError, "setWork4KlaytnJobLauncher", "recovering... loaded previous tracking job key: "+newJob.key)
			} else {
				return nil, err
			}
		}
	} else {
		return nil, err
	}

	w, err = b.NewPeriodicWork(klaytnJobLauncherPeriod, klaytnJobLauncherPeriodicFunc, klaytnJobLauncherListFunc, klaytnJobLauncherMaxRoutineNum, tag, true)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4KlaytnJobLauncher->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func klaytnJobLauncherListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	if availNum < 1 {
		utility.PrintLog(bcncommon.SystemLogWarn, "klaytnJobLauncherListFunc", "availNum is zero... BC-Node or DB is abnormal? Or, network is slow?")
		return nil, nil
	}

	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnJobLauncherListFunc", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	workCtx := w.GetArg().(*klaytnJobLauncherCtx)

	argList = make([]interface{}, 0, availNum) // max arguments num should be equal or less than with availNum
	now := time.Now()

	workCtx.mu.Lock()
	for idx := 0; idx < len(workCtx.jobList) && len(argList) < availNum; idx++ {
		if workCtx.jobList[idx].trialCnt < klaytnJobLauncherTrialNumWithoutWait || workCtx.jobList[idx].nextTm.Before(now) {
			// move this jobItem from workCtx.trsnList to argList... NOT COPYING!
			argList = append(argList, workCtx.jobList[idx])
			workCtx.jobList = append(workCtx.jobList[0:idx], workCtx.jobList[idx+1:]...)
		}
	}
	workCtx.mu.Unlock()

	if len(argList) < availNum { // if there is room to add new jobItem from redis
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
							state:      jobCtx.State,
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

	// DB에 배치 상태 업데이트... 업데이트 주기 설정 필요할듯

	return argList, err
}

func klaytnJobLauncherPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) (err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	job := arg.(*jobItem)

	if job.trialCnt < klaytnJobLauncherTrialMax {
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

	if job.trialCnt >= klaytnJobLauncherTrialMax {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "klaytnJobLauncherPeriodicFunc", "This transaction have been in pending status for about a day. Deleting redis key:"+job.key)
		job.state = jobStateClear
	}

	if job.state == jobStateClear {
		err = delRedisKey(job.key)
		if err == nil {
			return err
		}
	}

	if job.trialCnt >= klaytnJobLauncherTrialNumWithoutWait {
		if job.state == jobStateTrack {
			job.nextTm = time.Now().Add(klaytnJobLauncherTrackRetryTime)
		} else {
			job.nextTm = time.Now().Add(klaytnJobLauncherUpdateRetryTime)
		}
	}

	workCtx := w.GetArg().(*klaytnJobLauncherCtx)

	workCtx.mu.Lock()
	workCtx.jobList = append(workCtx.jobList, job)
	workCtx.mu.Unlock()

	return err
}

func klaytnHandleBachGathTrsnJob(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	if strings.Compare(job.execJobCd, bachExecJobCdInit) == 0 {
		err = klaytnBachGathTrsnJobInit(w, job)
	}

	if strings.Compare(job.execJobCd, bachExecJobCdRestart) == 0 {
		//err = klaytnBachGathTrsnJobRestart(w, job)
	}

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

	return nil
}

func klaytnBachGathTrsnJobInit(w *batch.Work, job *jobItem) (err error) {
	db := w.MustGet("db").(*gorm.DB)
	trsnId := job.key[klaytnJobBachTrackingRedisKeyPrefixLen:]

	var srchRslt struct {
		BizWltAddr    string
		FeeProcTrsnId string
		AprvProcStCd  string
	}
	var dbSrch *gorm.DB

	if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
		job.execJobCd = bachExecJobCdFeeCharging
		job.state = jobStateRun

		return
	} else if strings.Compare(job.trsnKindCd, trsnKindCdERC20) == 0 {
		dbSrch = db.Table("mmb_wlt wlt")
		dbSrch = dbSrch.Select("biz.wlt_addr AS biz_wlt_addr, proc1.trsn_id AS fee_proc_trsn_id, proc2.bach_proc_st_cd AS aprv_proc_st_cd")
		dbSrch = dbSrch.Joins("INNER JOIN biz_wlt biz ON biz.biz_wlt_reg_id = wlt.biz_wlt_reg_id")
		dbSrch = dbSrch.Joins("LEFT OUTER JOIN blk_gath_wlt_trsn_proc proc1 ON proc1.mmb_wlt_addr = (SELECT proc11.mmb_wlt_addr FROM blk_gath_wlt_trsn_proc proc11 WHERE proc11.mmb_wlt_addr = ? AND proc11.bach_exec_job_cd = 'BT00600001' AND proc11.bach_proc_st_cd IN ('BT00500001', 'BT00500002') ORDER BY proc11.proc_strdt DESC LIMIT 1)", job.mmbWltAddr)
		dbSrch = dbSrch.Joins("LEFT OUTER JOIN blk_gath_wlt_trsn_proc proc2 ON proc2.mmb_wlt_addr = (SELECT proc22.mmb_wlt_addr FROM blk_gath_wlt_trsn_proc proc22 WHERE proc22.mmb_wlt_addr = ? AND proc22.bach_exec_job_cd = 'BT00600002' AND proc22.bach_proc_st_cd IN ('BT00500001', 'BT00500002') ORDER BY proc22.proc_strdt DESC LIMIT 1)", job.mmbWltAddr)
		dbSrch = dbSrch.Where("wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", job.mmbWltAddr, coinTknCdMafi)
		dbSrch = dbSrch.Limit(1).Find(&srchRslt)
	} else if strings.Compare(job.trsnKindCd, trsnKindCdNft) == 0 {
		// nft approve 여부 조회
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobInit->dbSrch", "Unknown trsnKindCd... ignoring trsnId:"+trsnId+" mmbWltAddr:"+job.mmbWltAddr)

		job.execJobCd = bachExecJobCdClear
		job.state = jobStateClear

		return errors.New("unknown trsnKindCd")
	}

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

	if strings.Compare(job.trsnKindCd, trsnKindCdCoin) != 0 && strings.Compare(srchRslt.FeeProcTrsnId, "") == 0 { // need approve
		job.execJobCd = bachExecJobCdFeeCharging
		job.state = jobStateRun
	} else { // don't need approve
		if strings.Compare(srchRslt.FeeProcTrsnId, trsnId) == 0 {
			// should not be happened... need admin alarm
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobInit-->dbWltSrch", "something went wrong!")
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobInit-->dbWltSrch", "Possibly, it's duplicated due to restarting...ignoring trsnId:"+trsnId)

			job.execJobCd = bachExecJobCdClear
			job.state = jobStateClear

			return errors.New("internal error")
		} else { // approval is processing or done with another trsnId
			if strings.Compare(srchRslt.AprvProcStCd, bachProcStCdSuc) != 0 { // approval is not done yet
				// need to wait till approval is done
				job.trialCnt = 0

				return nil
			}

			job.execJobCd = bachExecJobCdCoinTknTransfer
			job.state = jobStateRun
		}
	}

	err = updateJobRedisInfo(job)
	if err != nil {
		job.execJobCd = bachExecJobCdInit
	}

	return err
}

func klaytnBachGathTrsnJobFeeCharging(w *batch.Work, ctx context.Context, job *jobItem) (err error) {
	client := w.MustGet("klaytn").(web3.Client)
	db := w.MustGet("db").(*gorm.DB)

	if job.state == jobStateRun {
		var tranInfo *web3.Transaction
		var coinTknCd2Send string
		if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
			coinTknCd2Send = coinTknCdKlaytn
		} else {
			coinTknCd2Send = coinTknCdMafi
		}

		var srchRslt struct {
			BizWltAddr  string
			BizWltPsw   string
			HoldCoinQnt decimal.Decimal
			SrvrTime    time.Time
		}

		dbWltSrch := db.Table("mmb_wlt wlt")
		dbWltSrch = dbWltSrch.Select("biz.wlt_addr AS biz_wlt_addr, biz.wlt_psw AS biz_wlt_psw, biz.hold_coin_qnt, now() AS srvr_time")
		dbWltSrch = dbWltSrch.Joins("INNER JOIN biz_wlt biz ON biz.biz_wlt_reg_id = wlt.biz_wlt_reg_id")
		dbWltSrch = dbWltSrch.Where("wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", job.mmbWltAddr, coinTknCd2Send)
		dbWltSrch = dbWltSrch.Limit(1).Find(&srchRslt)
		if dbWltSrch.Error != nil {
			return dbWltSrch.Error
		}

		job.bizWltAddr = srchRslt.BizWltAddr

		mmbWlt := common.HexToAddress(job.mmbWltAddr)
		smctrt := common.HexToAddress(job.smctrtAddr)

		var feeDec decimal.Decimal
		var feeBig *big.Int
		if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
			//feeDec, feeInt, err = klaytnCalcTrsnFee2SendCoin(client, job.bizWltAddr, &mmbWlt)
		} else {
			feeDec, feeBig, err = klaytnCalcTrsnFee2Approve(client, job.bizWltAddr, &mmbWlt, &smctrt, job.trsnKindCd)
			if err != nil {
				return err
			}
		}

		path := filepath.Join(blkchnDvCdKlaytn, "0x"+job.bizWltAddr, "0x"+job.bizWltAddr+".json")
		tranInfo, err = klaytnBachSendCoin(client, job.bizWltAddr, job.mmbWltAddr, feeBig, srchRslt.BizWltPsw, bcnmafiacommon.Wk, path, bcnmafiacommon.MafiaBucketBwKeyFile)
		if err != nil {
			return err
		}

		utility.PrintLog(bcncommon.SystemLogTrace, "klaytnBachGathTrsnJobFeeCharging-->SendCoin", "sending coin (From:"+job.bizWltAddr+", To:"+job.mmbWltAddr+") to approve execution")

		job.procTrsnId = tranInfo.Hash.Hex()[2:]
		job.updateCtx = &dbmlmafiablk.BlkGathWltTrsnProc{
			Gathday:       job.gathday,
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
		if dbTrsnProc.Error == nil {
			job.state = jobStateUpdateRedis
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobFeeCharging-->dbTrsnProc", "failed to insert new 'blk_gath_wlt_trsn_proc'")
			if job.saved == false {
				// save job.updateCtx to redis
				// if failed... need admin alarm
				job.saved = true
			}

			return dbTrsnProc.Error
		}
	}

	if job.state == jobStateUpdateRedis {
		err = updateJobRedisInfo(job)
		if err != nil {
			return err
		}

		if job.saved {
			// delete it
		}

		job.state = jobStateTrack
		job.trialCnt = 0
	}

	if job.state == jobStateTrack {
		status, result, trkErr := klaytnTrackTrsnStatus(ctx, client, job.procTrsnId)
		if status == statusDone {
			err = klaytnBachGathTrsnJobUpdateProcTx(db, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), "", false)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobFeeCharging-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
				return err
			}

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
			}

			job.trialCnt = 0
		} else if status == statusNotFound || status == statusPending {
			return web3.NotFoundErr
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
		trsnInfo, srvrTime, err := klaytnSendApproveReq(db, client, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr)
		if err != nil {
			return nil
		}

		job.updateCtx = &dbmlmafiablk.BlkGathWltTrsnProc{
			Gathday:       job.gathday,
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
			ProcTrsnId:  trsnInfo.Hash.Hex()[2:],
		}

		job.state = jobStateUpdate
	}

	if job.state == jobStateUpdate {
		aprvTrsn := job.updateCtx.(*dbmlmafiablk.BlkGathWltTrsnProc)

		txAprvTrsn := db.Model(&aprvTrsn).Omit("proc_enddt, coin_tkn_cd, trms_dv_cd, coin_tkn_qnt, comm_coin_qnt").Create(&aprvTrsn)
		if txAprvTrsn.Error == nil {
			job.state = jobStateUpdateRedis
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobApprove-->txAprvTrsn", "failed to insert new 'blk_gath_wlt_trsn_proc'")

			if job.saved == false {
				// save job.updateCtx to redis
				// if failed... need admin alarm
				job.saved = true
			}

			return txAprvTrsn.Error
		}
	}

	if job.state == jobStateUpdateRedis {
		err = updateJobRedisInfo(job)
		if err != nil {
			return err
		}

		if job.saved {
			// delete it
		}

		job.state = jobStateTrack
		job.trialCnt = 0
	}

	if job.state == jobStateTrack {
		status, result, trkErr := klaytnTrackTrsnStatus(ctx, client, job.procTrsnId)
		if status == statusDone {
			if err = klaytnBachGathTrsnJobUpdateProcTx(db, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), "", false); err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobFeeCharging-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
				return err
			}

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
			}

			job.trialCnt = 0
		} else if status == statusPending || status == statusPending {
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
		var trsnInfo *web3.Transaction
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
			trsnInfo, err = klaytnBachSendCoin(client, job.mmbWltAddr, job.bizWltAddr, value, srchRslt.MmbWltPsw, bcnmafiacommon.MWk, path, bcnmafiacommon.MafiaBucketMmKeyFile)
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
			dbBizWlt = dbBizWlt.Joins("LEFT OUTER JOIN smctrt_info smctrt ON smctrt_addr = ? AND smctrt.blkchn_dv_cd = 'BC00100001' AND smctrt_st_cd = 'BC00400001'", "0x"+job.smctrtAddr)
			dbBizWlt = dbBizWlt.Where("wlt_addr = ? AND biz.blkchn_dv_cd = 'BC00100001' AND wlt_st_cd = 'WL00100001'", job.bizWltAddr)
			dbBizWlt = dbBizWlt.Limit(1).Find(&bizWlt)
			if dbBizWlt.Error != nil {
				return dbBizWlt.Error
			}

			trsnInfo, err = klaytnBachTransferFrom(client, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, big.NewInt(job.coinTknQnt.IntPart()), job.nftTknId, bizWlt.WltPsw, bizWlt.SmctrtCd)
			if err != nil {
				return err
			}

			srvrTime = bizWlt.SrvrTime
			coinTknCd2Send = coinTknCdMafi
			trmsDvCd2Send = trmsDvCdERC20
		}

		job.updateCtx = &dbmlmafiablk.BlkGathWltTrsnProc{
			Gathday:       job.gathday,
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
			ProcTrsnId:  trsnInfo.Hash.Hex()[2:],
		}

		job.state = jobStateUpdate
	}

	if job.state == jobStateUpdate {
		sendTrsn := job.updateCtx.(*dbmlmafiablk.BlkGathWltTrsnProc)

		dbSendTrsn := db.Model(&sendTrsn).Omit("proc_enddt, comm_coin_qnt").Create(&sendTrsn)
		if dbSendTrsn.Error == nil {
			job.state = jobStateUpdateRedis
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->dbSendTrsn", "failed to insert new 'blk_gath_wlt_trsn_proc'")

			if job.saved == false {
				// save job.updateCtx to redis
				// if failed... need admin alarm
				job.saved = true
			}

			return dbSendTrsn.Error
		}
	}

	if job.state == jobStateUpdateRedis {
		err = updateJobRedisInfo(job)
		if err != nil {
			return err
		}

		if job.saved {
			// delete it
		}

		job.state = jobStateTrack
		job.trialCnt = 0
	}

	if job.state == jobStateTrack {
		status, result, trkErr := klaytnTrackTrsnStatus(ctx, client, job.procTrsnId)
		if status == statusDone {
			tx := db.Begin()
			defer func(err *error) {
				if r := recover(); r != nil {
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer", "PANIC...", r)
					*err = errors.New("panic recovered")
				}
			}(&err)

			if strings.Compare(result.trmsStCd, trmsStCdSuc) == 0 {
				//coinTknCd := coinTknCdMafi
				//bTkn := true
				//if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
				//	coinTknCd = coinTknCdKlaytn
				//	bTkn = false
				//}

				err = klaytnBachGathTrsnJobUpdateProcTx(tx, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), job.key[klaytnJobBachTrackingRedisKeyPrefixLen:], true)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
					tx.Rollback()
					return err
				}

				err = klaytnBachUpdateWltBalc(client, ctx, tx, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, job.coinTknQnt, job.trsnKindCd == trsnKindCdERC20)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->klaytnBachUpdateWltBalc", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
					tx.Rollback()
					return err
				}

				//err = klaytnBachUpdateBizWlt(client, ctx, tx, job.bizWltAddr, job.smctrtAddr, bTkn)
				//if err != nil {
				//	utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->klaytnBachUpdateBizWlt", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
				//	tx.Rollback()
				//	return err
				//}
				//
				//err = klaytnBachUpdateMmbWlt(tx, job.mmbWltAddr, coinTknCd, job.coinTknQnt)
				//if err != nil {
				//	utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->klaytnBachUpdateMmbWlt", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
				//	tx.Rollback()
				//	return err
				//}

				tx.Commit()

				job.execJobCd = bachExecJobCdClear
				job.state = jobStateClear
			} else {
				if err = klaytnBachGathTrsnJobUpdateProcTx(tx, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), "", false); err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
					tx.Rollback()
					return err
				}

				tx.Commit()

				// retry
				if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
					job.execJobCd = bachExecJobCdFeeCharging
					job.state = jobStateRun
				} else {
					job.state = jobStateRun
				}
			}

			job.trialCnt = 0
		} else if status == statusPending || status == statusPending {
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
		dbBizWlt = dbBizWlt.Joins("LEFT OUTER JOIN smctrt_info smctrt ON smctrt_addr = ? AND smctrt.blkchn_dv_cd = 'BC00100001' AND smctrt_st_cd = 'BC00400001'", "0x"+job.smctrtAddr)
		dbBizWlt = dbBizWlt.Where("wlt_addr = ? AND biz.blkchn_dv_cd = 'BC00100001' AND wlt_st_cd = 'WL00100001'", job.bizWltAddr)
		dbBizWlt = dbBizWlt.Limit(1).Find(&bizWlt)
		if dbBizWlt.Error != nil {
			return dbBizWlt.Error
		}

		trsnInfo, err := klaytnBachTransferFrom(client, job.mmbWltAddr, job.bizWltAddr, job.smctrtAddr, big.NewInt(job.coinTknQnt.IntPart()), job.nftTknId, bizWlt.WltPsw, bizWlt.SmctrtCd)
		if err != nil {
			return err
		}

		job.updateCtx = &dbmlmafiablk.BlkGathNftTrsnProc{
			Gathday:       job.gathday,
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
			ProcTrsnId:  trsnInfo.Hash.Hex()[2:],
		}

		job.state = jobStateUpdate
	}

	if job.state == jobStateUpdate {
		sendTrsn := job.updateCtx.(*dbmlmafiablk.BlkGathNftTrsnProc)

		dbSendTrsn := db.Model(&sendTrsn).Omit("proc_enddt, comm_coin_qnt").Create(&sendTrsn)
		if dbSendTrsn.Error == nil {
			job.state = jobStateUpdateRedis
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->dbSendTrsn", "failed to insert new 'blk_gath_wlt_trsn_proc'")

			if job.saved == false {
				// save job.updateCtx to redis
				// if failed... need admin alarm
				job.saved = true
			}

			return dbSendTrsn.Error
		}
	}

	if job.state == jobStateUpdateRedis {
		err = updateJobRedisInfo(job)
		if err != nil {
			return err
		}

		if job.saved {
			// delete it
		}

		job.state = jobStateTrack
		job.trialCnt = 0
	}

	if job.state == jobStateTrack {
		status, result, trkErr := klaytnTrackTrsnStatus(ctx, client, job.procTrsnId)
		if status == statusDone {
			if err = klaytnBachGathTrsnJobUpdateProcTx(db, job.procTrsnId, result.trmsStCd, decimal.NewFromBigInt(result.fee, -18), job.key[klaytnJobBachTrackingRedisKeyPrefixLen:], true); err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobCoinTknTransfer-->UpdateProcTx", "failed to update 'blk_gath_wlt_trsn_proc' with procTrsnId:"+job.procTrsnId)
				return err
			}

			if strings.Compare(result.trmsStCd, trmsStCdSuc) == 0 {
				job.execJobCd = bachExecJobCdClear
				job.state = jobStateClear
			} else {
				// retry
				if strings.Compare(job.trsnKindCd, trsnKindCdCoin) == 0 {
					job.execJobCd = bachExecJobCdFeeCharging
					job.state = jobStateRun
				} else {
					job.state = jobStateRun
				}
			}

			job.trialCnt = 0
		} else if status == statusPending || status == statusPending {
		} else { // statusError {
			return trkErr
		}
	}

	return nil
}

func klaytnBachSendCoin(client web3.Client, fromAddr, toAddr string, value *big.Int, passwd, key, path string, bucket int) (trsnInfo *web3.Transaction, err error) {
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

	trsnInfo, errMsg = klaytnsdkservice.SendCoinNew(sendCoinInfo, value, client)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnBachGathTrsnJobInit-->SendCoin", errMsg)
		return nil, errors.New(errMsg)
	}

	return trsnInfo, err
}

func klaytnBachTransferFrom(client web3.Client, mmbWltAddr, bizWltAddr, smctrtAddr string, coinTknQnt *big.Int, nftTknId int, passwd, smctrtCd string) (trsnInfo *web3.Transaction, err error) {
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
		trsnInfo, errMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(mmbWltAddr), common.HexToAddress(bizWltAddr), tknQnt)
	} else if strings.Compare(smctrtCd, smctrtCdERC1155) == 0 {
		execTxInfo.FuncName = "safeTransferFrom"
		trsnInfo, errMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(mmbWltAddr), common.HexToAddress(bizWltAddr), big.NewInt(int64(nftTknId)), big.NewInt(1))
	} else {
		return nil, errors.New("unknown smart contract type")
	}

	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnBachTransferFrom-->ExecNewTx", errMsg)
		return nil, errors.New(errMsg)
	}

	return trsnInfo, nil
}

func klaytnBachGathTrsnJobUpdateProcTx(tx *gorm.DB, procTrsnId, trmsStCd string, fee decimal.Decimal, trsnId string, bTrsnDone bool) error {
	var bachProcStCd string
	if strings.Compare(trmsStCd, trmsStCdSuc) == 0 {
		bachProcStCd = bachProcStCdSuc

		if bTrsnDone {
			txWltTrsc := tx.Table("mmb_wlt_trsc_info").Where("trsn_id = ?", trsnId).Update("trms_st_cd", trmsStCdSuc)
			if txWltTrsc.Error != nil {
				return txWltTrsc.Error
			} else if txWltTrsc.RowsAffected != 1 {
				return errors.New("failed update mmb_wlt_trsc_info status with trsnId:" + trsnId)
			}
		}
	} else {
		bachProcStCd = bachProcStCdFail
	}

	txProc := tx.Model(&dbmlmafiablk.BlkGathWltTrsnProc{}).Where("proc_trsn_id = ?", procTrsnId)
	//txProc = txProc.Updates(&dbmlmafiablk.BlkGathWltTrsnProc{ProcEnddt: time.Now(), BachProcStCd: bachProcStCd, CommCoinQnt: fee})
	txProc = txProc.Updates(map[string]interface{}{"proc_enddt": gorm.Expr("now()"), "bach_proc_st_cd": bachProcStCd, "comm_coin_qnt": fee})
	if txProc.Error != nil {
		return txProc.Error
	} else if txProc.RowsAffected != 1 {
		return errors.New("failed to update")
	}
	return nil
}

func klaytnBachUpdateWltBalc(client web3.Client, ctx context.Context, tx *gorm.DB, mmbWltAddr, bizWltAddr, smctrtAddr string, coinTknQnt decimal.Decimal, bTkn bool) error {
	balance, err := client.GetBalance(ctx, "0x"+bizWltAddr, nil)
	if err != nil {
		return err
	}
	balanceDecimal := decimal.NewFromBigInt(balance, -18)

	updStr := map[string]interface{}{
		"mmb.hold_coin_qnt": gorm.Expr("mmb.hold_coin_qnt + ?", coinTknQnt),
		"mmb.modifr":        "",
		"mmb.moddt":         gorm.Expr("now()"),
		"biz.hold_coin_qnt": balanceDecimal,
		"biz.modifr":        "",
		"biz.moddt":         gorm.Expr("now()"),
	}

	var coinTknCd = coinTknCdKlaytn
	if bTkn {
		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: bizWltAddr,
			To:      smctrtAddr,
		}

		holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, smctrtCdERC20, client)
		if strings.Compare(errMsg, "") != 0 {
			return errors.New("failed to get token balance")
		}

		updStr["biz.hold_tkn_qnt"] = decimal.NewFromInt(holdTkn)
		coinTknCd = coinTknCdMafi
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

func klaytnBachUpdateBizWlt(client web3.Client, ctx context.Context, tx *gorm.DB, bizWltAddr, smctrtAddr string, bTkn bool) error {
	balance, err := client.GetBalance(ctx, "0x"+bizWltAddr, nil)
	if err != nil {
		return err
	}
	balanceDecimal := decimal.NewFromBigInt(balance, -18)

	updatesStr := map[string]interface{}{"hold_coin_qnt": balanceDecimal, "modifr": "", "moddt": gorm.Expr("now()")}

	if bTkn {
		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: bizWltAddr,
			To:      smctrtAddr,
		}

		holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, smctrtCdERC20, client)
		if strings.Compare(errMsg, "") != 0 {
			return errors.New("failed to get token balance")
		}

		updatesStr["hold_tkn_qnt"] = decimal.NewFromInt(holdTkn)
	}

	txBizWlt := tx.Table("biz_wlt")
	txBizWlt = txBizWlt.Where("wlt_addr = ?", bizWltAddr)
	txBizWlt = txBizWlt.Updates(updatesStr)
	if txBizWlt.Error != nil {
		return txBizWlt.Error
	} else if txBizWlt.RowsAffected == 0 {
		return errors.New("failed to update")
	} else {
		return nil
	}
}

func klaytnBachUpdateMmbWlt(tx *gorm.DB, mmbWltAddr string, coinTknCd string, coinTknQnt decimal.Decimal) error {
	//if strings.Compare(coinTknCd, coinTknCdKlaytn) == 0 {
	//	txProc := tx.Table("UPDATE mmb_wlt SET hold_coin_qnt = (hold_coin_qnt+?), modifr = '', moddt = now() WHERE wlt_addr = ? AND coin_tkn_cd = ?", coinTknQnt, mmbWltAddr, coinTknCd)
	//} else { // mafi
	//	txProc := tx.Table("UPDATE mmb_wlt SET hold_coin_qnt = (hold_coin_qnt+?), modifr = '', moddt = now() WHERE wlt_addr = ? AND coin_tkn_cd = ?", coinTknQnt.IntPart(), mmbWltAddr, coinTknCd)
	//}

	txMmbWlt := tx.Table("mmb_wlt")
	txMmbWlt = txMmbWlt.Where("wlt_addr = ? AND coin_tkn_cd = ?", mmbWltAddr, coinTknCd)
	txMmbWlt = txMmbWlt.Updates(map[string]interface{}{"hold_coin_qnt": gorm.Expr("hold_coin_qnt + ?", coinTknQnt), "modifr": "", "moddt": gorm.Expr("now()")})
	if txMmbWlt.Error != nil {
		return txMmbWlt.Error
	} else if txMmbWlt.RowsAffected == 0 {
		return errors.New("failed to update")
	} else {
		return nil
	}
}

func klaytnCalcTrsnFee2Approve(client web3.Client, bizWltAddr string, mmbWlt, smctrt *common.Address, trsnKindCd string) (decimal.Decimal, *big.Int, error) {
	input := make([]byte, 68, 68)

	// set approve function signature
	input[0] = 0x09
	input[1] = 0x5e
	input[2] = 0xa7
	input[3] = 0xb3

	// set address - 12bytes 0x00 + 20bytes address
	bizWlt := common.HexToAddress("0x" + bizWltAddr)
	for i := 0; i < 20; i++ {
		input[16+i] = bizWlt[i]
	}

	// set amount - 24bytes-0x00 + 8bytes max int64
	input[60] = 0x7F
	input[61] = 0xFF
	input[62] = 0xFF
	input[63] = 0xFF
	input[64] = 0xFF
	input[65] = 0xFF
	input[66] = 0xFF
	input[67] = 0xFF

	//abiMap := klaytnsdkservice.GetAbiMap()
	//input, errMsg := klaytnsdkutility.GetInputData(abiMap["BC00300004"], "setApprovalForAll", common.HexToAddress("0x"+srchRslt.BizWltAddr), true)
	//if strings.Compare(errMsg, "") != 0 {
	//	utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetInputData", errMsg)
	//	return errors.New(errMsg)
	//}

	msg := map[string]interface{}{
		"From":  *mmbWlt,
		"To":    *smctrt,
		"Value": hexutil.EncodeUint64(0),
		"Data":  hexutil.Encode(input),
	}

	feeString, err := klaytnsdkservice.GetEstimateGas(msg, client)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnCalcTrsnFee4Approval-->GetEstimateGas", err)
		return decimal.Zero, nil, err
	}

	feeDec, err := decimal.NewFromString(feeString)
	if err != nil {
		return decimal.Zero, nil, err
	}

	feeBig := feeDec.Mul(decimal.New(1, 18)).BigInt()
	return feeDec, feeBig, nil
}

func klaytnSendApproveReq(db *gorm.DB, client web3.Client, mmbWltAddr, bizWltAddr, smctrtAddr string) (trsn *web3.Transaction, srvrTime time.Time, err error) {
	var wltInfo struct {
		MmbRegId string
		WltPsw   string
		SmctrtCd string
		SrvrTime time.Time
	}

	dbMmbWlt := db.Table("mmb_wlt wlt").Select("mmb_reg_id, wlt_psw, smctrt_cd, now() AS srvr_time")
	dbMmbWlt = dbMmbWlt.Joins("LEFT OUTER JOIN smctrt_info smctrt ON smctrt_addr = ? AND smctrt.blkchn_dv_cd = 'BC00100001' AND smctrt_st_cd = 'BC00400001'", "0x"+smctrtAddr)
	dbMmbWlt = dbMmbWlt.Where("wlt_addr = ? AND coin_tkn_cd = ? AND wlt_st_cd = 'WL00100001'", mmbWltAddr, coinTknCdMafi)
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
		trsn, errMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(bizWltAddr), big.NewInt(0x7FFFFFFF))
	} else if strings.Compare(wltInfo.SmctrtCd, smctrtCdERC1155) == 0 {
		execTxInfo.FuncName = "setApprovalForAll"
		trsn, errMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(bizWltAddr), true)
	} else {
		return nil, srvrTime, errors.New("unknown smart contract type")
	}

	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnSendApproveReq-->ExecNewTx", errMsg)
		return nil, srvrTime, errors.New(errMsg)
	}

	return trsn, wltInfo.SrvrTime, nil
}

func updateJobRedisInfo(job *jobItem) (err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "updateJobRedisInfo", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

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
	}
	err = rClient.SetKey(job.key, &jobCtx, 0)

	return err
}
