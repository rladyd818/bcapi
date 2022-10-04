package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
)

const stakingRewardPeriod = 1000 * time.Millisecond
const stakingRewardMaxRoutineNum = 32
const stakingRewardMaxCumErrNum = 5
const pushTitle string = "마피아 스테이킹 보상 지급"
const pushTrialMax = 3

var rewardCoinQnt = map[string]int{
	"NF00200011": 16,  // A-Association
	"NF00200021": 8,   // M-Music
	"NF00200022": 8,   // A-Art
	"NF00200023": 8,   // F-Fashion
	"NF00200024": 8,   // I-Influence
	"NF00200041": 120, // union: consigliere
	"NF00200042": 55,  // union: accountant
	"NF00200043": 25,  // union: madam
	"NF00200044": 8,   // union: spy
}

var pushMsgData map[string]string

const (
	stepCalculating = 0 + iota
	stepPushing
)

type mmbInfoForReward struct {
	MmbRegId   string
	StkNotc    bool
	step       int
	pushMsg    string
	pushErrCnt int
}

type bachJobRslt struct {
	BachExecCd     string    `json:"batch_execu_code" gorm:"foreign_key; column:bach_exec_cd"` //배치실행코드
	BachExecSqnc   int       `json:"batch_execu_sequence" gorm:"column:bach_exec_sqnc"`        //배치실행차수
	BachExecdt     time.Time `json:"batch_exedate" gorm:"column:bach_execdt"`                  //배치실행일
	BachExecRsltCd string    `json:"batch_execu_result_code" gorm:"column:bach_exec_rslt_cd"`  //배치실행결과코드
}

type stakingRewardCtx struct {
	beginTm   time.Time
	endTm     time.Time
	loadedNum int
	doneNum   int
	loadDone  bool
	mu        sync.Mutex
	mmbList   []interface{}
	cumErrNum int
	jobRslt   bachJobRslt
}

type mmbNftCrdStkRwrdCalc struct {
	MmbRegId       string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`        //회원등록ID
	NftCrdRegId    string          `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"`  //NFT카드등록ID
	RwrdRegId      string          `json:"reward_reg_id" gorm:"column:rwrd_reg_id"`                    //보상등록ID
	BachExecSqnc   int             `json:"batch_execu_seq" gorm:"column:bach_exec_sqnc"`               //배치실행차수
	NftTknId       int             `json:"nft_token_id" gorm:"column:nft_tkn_id"`                      //NFT토큰ID
	RwrdBlkchnDvCd string          `json:"reward_blockchain_div_code" gorm:"column:rwrd_blkchn_dv_cd"` //보상블록체인구분코드
	RwrdCoinTknCd  string          `json:"reward_coin_token_code" gorm:"column:rwrd_coin_tkn_cd"`      //보상코인토큰코드
	RwrdCoinQnt    decimal.Decimal `json:"reward_coin_quantity" gorm:"column:rwrd_coin_qnt"`           //보상코인수량
	RwrdWltAddr    string          `json:"reward_wallet_address" gorm:"column:rwrd_wlt_addr"`          //보상지갑주소
	Regdt          time.Time       `json:"registdate" gorm:"column:regdt"`                             //등록일
	Regr           string          `json:"regusr" gorm:"column:regr"`                                  //등록자
}

//func setSchedule4StakingReward(b *batch.Batch, tag string) (s *batch.Schedule, err error) {
//	s, err = b.NewPeriodicWorkSchedule("daily", "09h00m00s", setWork4StakingReward, tag)
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "setSchedule4StakingReward->NewPeriodicWorkSchedule", err)
//		return nil, err
//	}
//
//	return s, nil
//}

func setWork4StakingReward(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4StakingReward", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	pushCM00900003 := bmlmafiacommon.PushCM00900003{
		NotcTypCd: "AL00100003", //알림유형코드 - 마피아 스테이킹 보상 지급 알림
		LnkScrnCd: "CM00200400", //링크화면코드 - 스테이킹 메인
	}

	var resultFlag bool
	var errPushMsg string
	resultFlag, errPushMsg, pushMsgData = utility.ConvertStructToMap(pushCM00900003)
	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4StakingReward->ConvertStructToMap", errPushMsg)
		return nil, errors.New(errPushMsg)
	}

	launchTm := workArg.(time.Time)
	refTm := time.Date(launchTm.Year(), launchTm.Month(), launchTm.Day(), 0, 0, 0, 0, launchTm.Location())

	// test
	//insertTestColumns(b.MustGet("db").(*gorm.DB), 7, refTm)
	// test

	var jobRslt bachJobRslt
	db := b.MustGet("db").(*gorm.DB)
	dbSqncSrch := db.Table("bach_job_rslt")
	dbSqncSrch = dbSqncSrch.Select("*")
	dbSqncSrch = dbSqncSrch.Where("bach_exec_cd = ? AND bach_execdt = date(?)", bachExecCd, refTm)
	dbSqncSrch = dbSqncSrch.Order("bach_exec_sqnc DESC").Limit(1).Find(&jobRslt)
	if dbSqncSrch.Error != nil {
		return nil, dbSqncSrch.Error
	}

	if strings.Compare(jobRslt.BachExecCd, "") == 0 { // nothing found
		jobRslt.BachExecCd = bachExecCd
		jobRslt.BachExecSqnc = 0
		jobRslt.BachExecdt = refTm
		jobRslt.BachExecRsltCd = bachExecRsltCdCalculating

		dbSqncInst := db.Table("bach_job_rslt").Create(&jobRslt)
		if dbSqncInst.Error != nil {
			return nil, dbSqncInst.Error
		}
	} else {
		switch jobRslt.BachExecRsltCd {
		case bachExecRsltCdCalculating:
			dbTrunc := db.Exec("TRUNCATE mmb_nft_crd_stk_rwrd_calc") // delete old records
			if dbTrunc.Error != nil {
				return nil, dbTrunc.Error
			}

			jobRslt.BachExecSqnc += 1

			dbSqncInst := db.Table("bach_job_rslt").Create(&jobRslt)
			if dbSqncInst.Error != nil {
				return nil, dbSqncInst.Error
			}

		case bachExecRsltCdMoving: // need to keep moving

		case bachExecRsltCdDone: // it's already done
			return nil, io.EOF

		default:
			return nil, errors.New("unknown 'bachExecRsltCode' detected")
		}
	}

	workCtx := stakingRewardCtx{
		jobRslt:   jobRslt,
		beginTm:   refTm.AddDate(0, 0, -1),
		endTm:     refTm,
		loadedNum: 0,
		doneNum:   0,
		loadDone:  false,
		mmbList:   make([]interface{}, 0, 2*stakingRewardMaxRoutineNum),
	}

	w, err = b.NewPeriodicWork(stakingRewardPeriod, stakingRewardPeriodicFunc, stakingRewardListFunc, stakingRewardMaxRoutineNum, workName, true)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4StakingReward->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func stakingRewardListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	workCtx := w.GetArg().(*stakingRewardCtx)

	defer func() {
		if r := recover(); r != nil {
			if len(argList) > 0 {
				workCtx.mu.Lock()
				workCtx.mmbList = append(workCtx.mmbList, argList...)
				workCtx.mu.Unlock()
				argList = nil
			}

			utility.PrintLog(bcncommon.SystemLogError, "stakingRewardListFunc", "PANIC...", r)

			workCtx.cumErrNum++
			if workCtx.cumErrNum > stakingRewardMaxCumErrNum {
				err = batch.ErrStateError
			} else {
				err = errors.New("panic recovered")
			}
		}
	}()

	if availNum < 1 {
		utility.PrintLog(bcncommon.SystemLogWarn, "stakingRewardListFunc", "availNum is zero... DB is abnormal? Or, network is slow?")
		return nil, nil
	}

	db := w.MustGet("db").(*gorm.DB)

	if strings.Compare(workCtx.jobRslt.BachExecRsltCd, bachExecRsltCdDone) == 0 {
		return nil, io.EOF
	} else if strings.Compare(workCtx.jobRslt.BachExecRsltCd, bachExecRsltCdMoving) == 0 {
		err = moveAllRecords(db, workCtx.jobRslt.BachExecSqnc)
		if err == io.EOF {
			dbUpd := db.Table("bach_job_rslt")
			dbUpd = dbUpd.Where("bach_exec_cd = ? AND bach_execdt = date(?) AND bach_exec_sqnc = ?", workCtx.jobRslt.BachExecCd, workCtx.jobRslt.BachExecdt, workCtx.jobRslt.BachExecSqnc)
			dbUpd = dbUpd.Update("bach_exec_rslt_cd", bachExecRsltCdDone)
			if dbUpd.Error == nil {
				workCtx.jobRslt.BachExecRsltCd = bachExecRsltCdDone
			}

			return nil, io.EOF
		} else {
			return nil, err
		}
	}

	if workCtx.loadDone && workCtx.loadedNum == workCtx.doneNum {
		dbUpd := db.Table("bach_job_rslt")
		dbUpd = dbUpd.Where("bach_exec_cd = ? AND bach_execdt = date(?) AND bach_exec_sqnc = ?", workCtx.jobRslt.BachExecCd, workCtx.jobRslt.BachExecdt, workCtx.jobRslt.BachExecSqnc)
		dbUpd = dbUpd.Update("bach_exec_rslt_cd", bachExecRsltCdMoving)
		if dbUpd.Error == nil {
			workCtx.jobRslt.BachExecRsltCd = bachExecRsltCdMoving
		}
		return nil, nil
	} else if workCtx.loadDone && len(workCtx.mmbList) == 0 {
		return nil, nil
	}

	if availNum > len(workCtx.mmbList) && !workCtx.loadDone {
		num2Read := availNum + (stakingRewardMaxRoutineNum - len(workCtx.mmbList))

		var mmbList []dbmlmafiamem.MmbInfo
		dbMmbSrch := db.Model(&dbmlmafiamem.MmbInfo{})
		dbMmbSrch = dbMmbSrch.Select("mmb_reg_id, mmb_st_cd, stk_notc_yn")
		dbMmbSrch = dbMmbSrch.Where("ntrydt < ?", workCtx.beginTm)
		dbMmbSrch = dbMmbSrch.Where("(SELECT count(*) FROM mmb_nft_crd_stk_hist hist WHERE hist.mmb_reg_id = mmb_reg_id AND hist.regdt < ?) > 0", workCtx.beginTm)
		dbMmbSrch = dbMmbSrch.Order("ntrydt ASC").Offset(workCtx.loadedNum).Limit(num2Read)
		dbMmbSrch = dbMmbSrch.Find(&mmbList)
		if dbMmbSrch.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "stakingRewardListFunc->dbMmbSrch", "Failed to find member list", err)
			workCtx.cumErrNum++
			if workCtx.cumErrNum >= stakingRewardMaxCumErrNum {
				return nil, batch.ErrStateError
			} else {
				return nil, dbMmbSrch.Error
			}
		}

		workCtx.mu.Lock()

		workCtx.loadedNum += len(mmbList)

		if len(mmbList) < num2Read {
			workCtx.loadDone = true
		}

		for idx := 0; idx < len(mmbList); idx++ {
			if strings.Compare(mmbList[idx].MmbStCd, "MB00500005") == 0 || strings.Compare(mmbList[idx].MmbStCd, "MB00500006") == 0 || strings.Compare(mmbList[idx].MmbStCd, "MB00500008") == 0 {
				workCtx.mmbList = append(workCtx.mmbList, &mmbInfoForReward{mmbList[idx].MmbRegId, mmbList[idx].StkNotcYn == "Y", stepCalculating, "", 0})
			} else {
				workCtx.doneNum++
			}
		}

		workCtx.mu.Unlock()
	}

	workCtx.mu.Lock()
	if availNum <= len(workCtx.mmbList) {
		argList = workCtx.mmbList[:availNum]
		workCtx.mmbList = workCtx.mmbList[availNum:]
	} else {
		argList = workCtx.mmbList[:]
		workCtx.mmbList = workCtx.mmbList[:0]
	}
	workCtx.mu.Unlock()

	return argList, err
}

func stakingRewardPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) (err error) {
	workCtx := w.GetArg().(*stakingRewardCtx)
	done := false
	_ = ctx // don't need Context here!

	defer func() {
		if done {
			workCtx.mu.Lock()
			workCtx.doneNum++
			workCtx.mu.Unlock()
		} else {
			workCtx.mu.Lock()
			workCtx.mmbList = append(workCtx.mmbList, arg)
			workCtx.mu.Unlock()
		}

		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "stakingRewardPeriodicFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	mmbInfo := arg.(*mmbInfoForReward)
	db := w.MustGet("db").(*gorm.DB)

	if mmbInfo.step == stepCalculating {
		type stkHistAndInfo struct {
			NftCrdRegId string
			BlkchnDvCd  string
			NftTknId    int
			NftCrdGrdCd string
			WltAddr     string
		}
		var stkHist []stkHistAndInfo

		// get the member's staking history
		dbHistSrch := db.Table("mmb_nft_crd_stk_hist hist")
		dbHistSrch = dbHistSrch.Select("hist.nft_crd_reg_id, crd.blkchn_dv_cd, crd.nft_tkn_id, crd.nft_crd_grd_cd, wlt.wlt_addr")
		dbHistSrch = dbHistSrch.Joins("LEFT OUTER JOIN nft_crd crd ON crd.nft_crd_reg_id = hist.nft_crd_reg_id")
		dbHistSrch = dbHistSrch.Joins("LEFT OUTER JOIN mmb_wlt wlt ON wlt.mmb_reg_id = hist.mmb_reg_id AND wlt.blkchn_dv_cd = crd.blkchn_dv_cd AND wlt.coin_tkn_cd = 'BC00200003'")
		dbHistSrch = dbHistSrch.Where("hist.mmb_reg_id = ?", mmbInfo.MmbRegId)
		dbHistSrch = dbHistSrch.Where("stk_regdt < ? AND (nft_crd_stk_st_cd = 'NF00400001' OR stk_reledt >= ?)", workCtx.beginTm, workCtx.endTm)
		//dbHistSrch = dbHistSrch.Where("!EXISTS (SELECT * FROM mmb_nft_crd_stk_rwrd rwrd WHERE rwrd.mmb_reg_id = ? AND rwrd.nft_crd_reg_id = hist.nft_crd_reg_id AND DATE(rwrd.regdt) = DATE(?))", mmbInfo.MmbRegId, workCtx.endTm)
		dbHistSrch = dbHistSrch.Find(&stkHist)
		if dbHistSrch.Error != nil { // move the mmbInfo to the workCtx.mmbList to be retried
			return dbHistSrch.Error
		} else if len(stkHist) == 0 { // no history... then, nothing to do
			done = true
			return nil
		}

		// get the member's boost card usage and calculate weight
		var boostCrdNum int64
		dbBoostSrch := db.Table("nft_crd")
		dbBoostSrch = dbBoostSrch.Select("nft_crd_reg_id")
		dbBoostSrch = dbBoostSrch.Where("cur_ownr_mmb_reg_id = ?", mmbInfo.MmbRegId)
		dbBoostSrch = dbBoostSrch.Where("nft_crd_grd_cd = 'NF00200031'") // NF00200031: boost card
		dbBoostSrch = dbBoostSrch.Where("utlty_crd_istdt < date(?) AND (utlty_crd_mont_yn = 'Y' OR utlty_crd_mont_reledt >= date(?))", workCtx.beginTm, workCtx.endTm)
		dbBoostSrch = dbBoostSrch.Count(&boostCrdNum)
		if dbBoostSrch.Error != nil { // move the mmbInfo to the workCtx.mmbList to be retried
			return dbBoostSrch.Error
		}
		weight := float64(boostCrdNum)*0.1 + 1

		var rwrdTotal decimal.Decimal

		// insert staking reward records
		rwrdList := make([]mmbNftCrdStkRwrdCalc, 0, len(stkHist))
		for _, hist := range stkHist {
			if _, exist := rewardCoinQnt[hist.NftCrdGrdCd]; !exist {
				utility.PrintLog(bcncommon.SystemLogError, "stakingRewardPeriodicFunc", "unknown 'nftCrdGrdCd' found... ignore it. grdCd:", hist.NftCrdGrdCd)
				continue
			}

			rwrd := mmbNftCrdStkRwrdCalc{
				MmbRegId:       mmbInfo.MmbRegId,
				NftCrdRegId:    hist.NftCrdRegId,
				RwrdRegId:      utility.MakeBizID("R", 5),
				BachExecSqnc:   workCtx.jobRslt.BachExecSqnc,
				NftTknId:       hist.NftTknId,
				RwrdBlkchnDvCd: hist.BlkchnDvCd,
				RwrdCoinTknCd:  "BC00200003", // mafi
				RwrdCoinQnt:    decimal.NewFromFloat(weight * float64(rewardCoinQnt[hist.NftCrdGrdCd])),
				RwrdWltAddr:    hist.WltAddr,
				Regdt:          workCtx.endTm,
				Regr:           "",
			}

			rwrdList = append(rwrdList, rwrd)
			rwrdTotal = rwrdTotal.Add(rwrd.RwrdCoinQnt)
		}

		if len(rwrdList) > 0 {
			dbRwrd := db.Table("mmb_nft_crd_stk_rwrd_calc").Create(rwrdList)
			if dbRwrd.Error == nil {
				mmbInfo.step = stepPushing
				mmbInfo.pushMsg = "마피아로부터 " + rwrdTotal.String() + " mafi 스테이킹 보상 지급이 완료되었습니다."
			} else {
				return dbRwrd.Error
			}
		}
	}

	if mmbInfo.step == stepPushing && mmbInfo.StkNotc {
		resultFlag, errCd, errMsg := utility.PushFirebase(db, "", mmbInfo.MmbRegId, "", pushTitle, mmbInfo.pushMsg, pushMsgData)
		if !resultFlag {
			utility.PrintLog(bcncommon.SystemLogError, "stakingRewardPeriodicFunc->PushFirebase", errCd, errMsg)
			mmbInfo.pushErrCnt++
			if mmbInfo.pushErrCnt < pushTrialMax {
				return errors.New(errMsg)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "stakingRewardPeriodicFunc->PushFirebase", "Failed to push to '"+mmbInfo.MmbRegId+"' "+strconv.Itoa(pushTrialMax)+" times. Ignoring...")
			}
		}
	}

	done = true

	return nil
}

func moveAllRecords(db *gorm.DB, sqnc int) (err error) {
	moveLimit := int64(1000)
	tx := db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			err = errors.New("panic recovered")
		}
	}()

	//*
	txMove := tx.Exec(`
		INSERT INTO mmb_nft_crd_stk_rwrd (mmb_reg_id, nft_crd_reg_id, rwrd_reg_id, nft_tkn_id, rwrd_blkchn_dv_cd, rwrd_coin_tkn_cd, rwrd_coin_qnt, rwrd_wlt_addr, regdt, regr, stk_rwrd_st_cd)
		(SELECT mmb_reg_id, nft_crd_reg_id, rwrd_reg_id, nft_tkn_id, rwrd_blkchn_dv_cd, rwrd_coin_tkn_cd, rwrd_coin_qnt, rwrd_wlt_addr, regdt, regr, 'NF01200001' AS stk_rwrd_st_cd
		FROM mmb_nft_crd_stk_rwrd_calc
		WHERE bach_exec_sqnc = ? ORDER BY mmb_reg_id, nft_crd_reg_id, rwrd_reg_id ASC LIMIT ?)
		`, sqnc, moveLimit)
	if txMove.Error != nil {
		tx.Rollback()
		return txMove.Error
	}

	txDel := tx.Exec(`
		DELETE FROM mmb_nft_crd_stk_rwrd_calc
		WHERE bach_exec_sqnc = ? ORDER BY mmb_reg_id, nft_crd_reg_id, rwrd_reg_id ASC LIMIT ?
		`, sqnc, moveLimit)
	if txDel.Error != nil {
		tx.Rollback()
		return txDel.Error
	}
	/*/
	var rwrdList []dbmlmafiastk.MmbNftCrdStkRwrd

	txList := tx.Table("mmb_nft_crd_stk_rwrd_calc")
	txList = txList.Select("*").Omit("bach_exec_sqnc")
	txList = txList.Where("bach_exec_sqnc", sqnc)
	txList = txList.Limit(int(moveLimit))
	txList = txList.Find(&rwrdList)
	if txList.Error != nil {
		tx.Rollback()
		return txList.Error
	}

	if len(rwrdList) == 0 {
		tx.Rollback()
		return io.EOF
	}

	txInsert := tx.Model(&[]dbmlmafiastk.MmbNftCrdStkRwrd{})
	txInsert = txInsert.Omit("paym_regdt, paym_cpldt")
	txInsert = txInsert.Create(&rwrdList)
	if txInsert.Error != nil {
		tx.Rollback()
		return txInsert.Error
	}

	txDel := tx.Table("mmb_nft_crd_stk_rwrd_calc").Delete(&rwrdList)
	if txDel.Error != nil {
		tx.Rollback()
		return txDel.Error
	}
	//*/

	tx = tx.Commit()
	if tx.Error == nil {
		if txDel.RowsAffected < moveLimit {
			return io.EOF
		} else {
			return nil
		}
	} else {
		tx.Rollback()
		return tx.Error
	}
}

func insertTestColumns(db *gorm.DB, sqnc int, refTm time.Time) {
	num2Insert := 500
	rwrdList := make([]mmbNftCrdStkRwrdCalc, num2Insert, num2Insert)

	mmbRegIds := []string{"M20220725160800eEEPY", "M20220725162012lvOKL", "M20220816064428HEmUY", "M20220816084011zDOvB", "M20220823023135gnXsm", "M20220816050709Sx9Qe", "M20220727122001GWGwZ", "M20220727121039AhXIB", "M20220725165426dnA0y", "M20220725165257UQgii"}
	for _, mmbRegId := range mmbRegIds {
		nftCrdRegIds := []string{"NC202208121030214MAQ", "NC20220802103130mWPv", "NC20220823165842Xn5Q", "NC20220823170752dAXV", "NC202208231709076ZTS", "NC20220823170913TjUI", "NC20220823170920Qp5X", "NC20220823171318M3tI", "NC20220823171342mhC5", "NC20220823171350KxWI"}
		for _, nftCrdRegId := range nftCrdRegIds {
			for idx := 0; idx < num2Insert; idx++ {
				rwrdList[idx].MmbRegId = mmbRegId
				rwrdList[idx].NftCrdRegId = nftCrdRegId
				for {
					id := utility.MakeBizID("R", 5)
					if checkDuplicate(id, rwrdList, idx) {
						rwrdList[idx].RwrdRegId = id
						break
					}
				}
				rwrdList[idx].BachExecSqnc = sqnc
				rwrdList[idx].NftTknId = 4
				rwrdList[idx].RwrdBlkchnDvCd = "BC00100001"
				rwrdList[idx].RwrdCoinTknCd = "BC00200003" // mafi
				rwrdList[idx].RwrdCoinQnt = decimal.NewFromFloat(1.2 * float64(rewardCoinQnt["NF00200021"]))
				rwrdList[idx].RwrdWltAddr = "DE8BA0f7B882211083d182040cFb1F69F3151B27"
				rwrdList[idx].Regdt = refTm
				rwrdList[idx].Regr = ""
			}

			dbRwrd := db.Table("mmb_nft_crd_stk_rwrd_calc").Create(rwrdList)
			if dbRwrd.Error != nil {
				utility.PrintLog(bcncommon.SystemLogError, "insertTestColumns->dbRwrd", "failed to insert test records. err:", dbRwrd.Error)
			}
		}
	}

	utility.PrintLog(bcncommon.SystemLogError, "insertTestColumns", "Done")
}

func checkDuplicate(id string, list []mmbNftCrdStkRwrdCalc, num int) bool {
	for idx := 0; idx < num; idx++ {
		if id == list[idx].RwrdRegId {
			return false
		}
	}

	return true
}
