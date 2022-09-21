package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"io"
	"strings"
	"sync"
	"time"
)

const stakingRewardPeriod = 1000 * time.Millisecond
const stakingRewardMaxRoutineNum = 32
const stakingRewardMaxCumErrNum = 5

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

type mmbInfoForReward struct {
	MmbRegId string
	StkNotc  bool
}

type stakingRewardCtx struct {
	bachExecCd string
	beginTm    time.Time
	endTm      time.Time
	loadedNum  int
	doneNum    int
	loadDone   bool
	mu         sync.Mutex
	mmbList    []interface{}
	cumErrNum  int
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

	refTm := workArg.(time.Time)
	workCtx := stakingRewardCtx{
		bachExecCd: bachExecCd,
		beginTm:    refTm.AddDate(0, 0, -1),
		endTm:      refTm,
		loadedNum:  0,
		doneNum:    0,
		loadDone:   false,
		mmbList:    make([]interface{}, 0, 2*stakingRewardMaxRoutineNum),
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

	if workCtx.loadDone && workCtx.loadedNum == workCtx.doneNum {
		return nil, io.EOF
	} else if workCtx.loadDone && len(workCtx.mmbList) == 0 {
		return nil, nil
	}

	if availNum > len(workCtx.mmbList) && !workCtx.loadDone {
		db := w.MustGet("db").(*gorm.DB)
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
				workCtx.mmbList = append(workCtx.mmbList, &mmbInfoForReward{mmbList[idx].MmbRegId, mmbList[idx].StkNotcYn == "Y"})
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
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "stakingRewardPeriodicFunc", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	_ = ctx // don't need Context here!

	mmbInfo := arg.(*mmbInfoForReward)
	workCtx := w.GetArg().(*stakingRewardCtx)
	db := w.MustGet("db").(*gorm.DB)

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
		workCtx.mu.Lock()
		workCtx.mmbList = append(workCtx.mmbList, arg)
		workCtx.mu.Unlock()
		return dbHistSrch.Error
	} else if len(stkHist) == 0 { // no history... then, nothing to do
		workCtx.mu.Lock()
		workCtx.doneNum++
		workCtx.mu.Unlock()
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
		workCtx.mu.Lock()
		workCtx.mmbList = append(workCtx.mmbList, arg)
		workCtx.mu.Unlock()
		return dbBoostSrch.Error
	}
	weight := float64(boostCrdNum)*0.1 + 1

	// insert staking reward records
	rwrdList := make([]dbmlmafiastk.MmbNftCrdStkRwrd, 0, len(stkHist))
	for _, hist := range stkHist {
		if _, exist := rewardCoinQnt[hist.NftCrdGrdCd]; !exist {
			utility.PrintLog(bcncommon.SystemLogError, "stakingRewardPeriodicFunc", "unknown 'nftCrdGrdCd' found... ignore it. grdCd:", hist.NftCrdGrdCd)
			continue
		}

		rwrd := dbmlmafiastk.MmbNftCrdStkRwrd{
			MmbRegId:       mmbInfo.MmbRegId,
			NftCrdRegId:    hist.NftCrdRegId,
			RwrdRegId:      utility.MakeBizID("R", 5),
			NftTknId:       hist.NftTknId,
			RwrdBlkchnDvCd: hist.BlkchnDvCd,
			RwrdCoinTknCd:  "BC00200003", // mafi
			RwrdCoinQnt:    decimal.NewFromFloat(weight * float64(rewardCoinQnt[hist.NftCrdGrdCd])),
			RwrdWltAddr:    hist.WltAddr,
			Regdt:          workCtx.endTm,
			Regr:           "",
		}

		rwrdList = append(rwrdList, rwrd)
	}

	dbRwrd := db.Model(&dbmlmafiastk.MmbNftCrdStkRwrd{}).Create(rwrdList)
	if dbRwrd.Error != nil { // move the mmbInfo to the workCtx.mmbList to be retried
		workCtx.mu.Lock()
		workCtx.mmbList = append(workCtx.mmbList, arg)
		workCtx.mu.Unlock()
		return dbRwrd.Error
	}

	workCtx.mu.Lock()
	workCtx.doneNum++
	workCtx.mu.Unlock()

	return nil
}
