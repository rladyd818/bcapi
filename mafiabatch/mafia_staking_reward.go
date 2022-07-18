package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/go-redis/redis"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"sync"
	"time"
)

const stakingRewardPeriod = 1500 * time.Millisecond
const stakingRewardMaxRoutineNum = 128
const stakingRewardRedisKey string = "BAT_stakingRewardInfo"
const stakingRewardAt = "09h00m00s"

var rewardCoinQnt = map[string]int{
	"NF00200005": 120, // union: consigliere
	"NF00200004": 55,  // union: accountant
	"NF00200003": 25,  // union: madam
	"NF00200002": 8,   // union: spy
	"NF00200011": 16,  // A-Association
	"NF00200021": 8,   // M-Music
	"NF00200022": 8,   // A-Art
	"NF00200023": 8,   // F-Fashion
	"NF00200024": 8,   // I-Influence
}

type mmbInfoForReward struct {
	MmbRegId string
	StkNotc  bool
}

type stakingRewardCtx struct {
	mu           sync.Mutex
	mmbList      []mmbInfoForReward
	retryMmbList []*mmbInfoForReward
	done         uint
	total        uint
	beginTm      time.Time
	endTm        time.Time
	nextUpdateTm time.Time
	cumErrNum    uint
}

type stakingRewardInfo struct {
	Time      time.Time `json:"time"`
	Done      uint      `json:"done"`
	Total     uint      `json:"total"`
	CumErrNum uint      `json:"cum_err_num"`
}

func SetWork4StakingReward(b *batch.Batch, tag string) (w *batch.Work, err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4StakingReward", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	now := time.Now()
	dur, _ := time.ParseDuration(stakingRewardAt)
	if err != nil {
		return nil, err
	}

	workCtx := stakingRewardCtx{}
	workCtx.endTm = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Add(dur)
	workCtx.beginTm = workCtx.endTm.AddDate(0, 0, -1)

	db := b.MustGet("db").(*gorm.DB)
	db = db.Table("mmb_info mmb")
	db = db.Select("mmb.mmb_reg_id, stk_notc_yn = 'Y' AS stk_notc")
	db = db.Where("mmb_st_cd = 'MB00500005' OR mmb_st_cd = 'MB00500006' OR mmb_st_cd = 'MB00500008'") // MB00500005:가입완료, ...6:정지, ...8:휴면
	db = db.Where("ntrydt < ?", workCtx.beginTm)
	db = db.Where("(SELECT count(*) FROM mmb_nft_crd_stk_hist hist WHERE hist.mmb_reg_id = mmb.mmb_reg_id) > 0")
	db = db.Where("(SELECT IFNULL(MAX(rwrd.regdt), '1970-01-01 00:00:01') FROM mmb_nft_crd_stk_rwrd rwrd WHERE rwrd.mmb_reg_id = mmb.mmb_reg_id) < ?", workCtx.endTm)
	db = db.Order("ntrydt ASC")
	tx := db.Scan(&workCtx.mmbList)
	if tx.Error != nil || len(workCtx.mmbList) < 0 {
		return nil, err
	}

	workCtx.done = 0
	workCtx.total = uint(len(workCtx.mmbList))
	workCtx.nextUpdateTm = now

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	var info stakingRewardInfo
	rErr := rClient.GetKey(stakingRewardRedisKey, &info)
	if rErr != nil && rErr != redis.Nil {
		return nil, rErr
	}

	w, err = b.NewPeriodicWork(stakingRewardPeriod, stakingRewardPeriodicFunc, stakingRewardListFunc, stakingRewardMaxRoutineNum, tag)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4StakingReward->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func stakingRewardListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "stakingRewardListFunc", "PANIC...", r)
			if len(argList) > 0 {
				*err = nil // if argList is allocated, the panic could be "not critical". so ignore it. (Or, need to move argList's elements to retryList)
			} else {
				*err = errors.New("panic recovered")
			}
		}
	}(&err)

	if availNum < 1 {
		utility.PrintLog(bcncommon.SystemLogWarn, "stakingRewardListFunc", "availNum is zero... DB is abnormal? Or, network is slow?")
		return nil, nil
	}

	workCtx := w.GetArg().(*stakingRewardCtx)

	workCtx.mu.Lock()
	var fromListLen, fromRetryListLen int
	if len(workCtx.mmbList) >= availNum {
		fromListLen = availNum
		fromRetryListLen = 0
	} else if (len(workCtx.mmbList) + len(workCtx.retryMmbList)) >= availNum {
		fromListLen = len(workCtx.mmbList)
		fromRetryListLen = availNum - fromListLen
	} else {
		fromListLen = len(workCtx.mmbList)
		fromRetryListLen = len(workCtx.retryMmbList)
	}

	argList = make([]interface{}, fromListLen+fromRetryListLen, fromListLen+fromRetryListLen)
	argIdx := 0

	if fromListLen > 0 {
		mmbIdx := len(workCtx.mmbList)
		for ; argIdx < fromListLen; argIdx++ {
			mmbIdx--
			argList[argIdx] = &workCtx.mmbList[mmbIdx]
		}
		workCtx.mmbList = workCtx.mmbList[:mmbIdx]
	}

	if fromRetryListLen > 0 {
		retryMmbIdx := 0
		for ; retryMmbIdx < fromRetryListLen; retryMmbIdx++ {
			argList[argIdx] = workCtx.retryMmbList[retryMmbIdx]
			argIdx++
		}
		workCtx.retryMmbList = workCtx.retryMmbList[retryMmbIdx:]
	}
	workCtx.mu.Unlock()

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	var info stakingRewardInfo
	now := time.Now()
	if workCtx.nextUpdateTm.After(now) {
		workCtx.nextUpdateTm = now.Add(time.Minute)
		info.Time = now
		info.Total = workCtx.total
		info.Done = workCtx.done
		info.CumErrNum = workCtx.cumErrNum

		rErr := rClient.SetKey(stakingRewardRedisKey, &info, 0)
		if rErr != nil {
			utility.PrintLog(bcncommon.SystemLogError, "stakingRewardListFunc->SetKey", rErr)
		}
	}

	return argList, err
}

func stakingRewardPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) (err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "stakingRewardPeriodicFunc", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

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
	d1 := db.Table("mmb_nft_crd_stk_hist hist")
	d1 = d1.Select("hist.nft_crd_reg_id, crd.blkchn_dv_cd, crd.nft_tkn_id, crd.nft_crd_grd_cd, wlt.wlt_addr")
	d1 = d1.Joins("LEFT OUTER JOIN nft_crd crd ON crd.nft_crd_reg_id = hist.nft_crd_reg_id")
	d1 = d1.Joins("LEFT OUTER JOIN mmb_wlt wlt ON wlt.mmb_reg_id = hist.mmb_reg_id AND wlt.blkchn_dv_cd = crd.blkchn_dv_cd AND wlt.coin_tkn_cd = 'BC00200003'")
	d1 = d1.Where("hist.mmb_reg_id = ?", mmbInfo.MmbRegId)
	d1 = d1.Where("stk_regdt < ? AND (nft_crd_stk_st_cd = 'NF00400001' OR stk_reledt >= ?)", workCtx.beginTm, workCtx.endTm)
	tx := d1.Find(&stkHist)
	if tx.Error != nil { // move the mmbInfo to the retryList
		workCtx.mu.Lock()
		workCtx.retryMmbList = append(workCtx.retryMmbList, mmbInfo)
		workCtx.mu.Unlock()
		return tx.Error
	} else if len(stkHist) == 0 { // no history... then, nothing to do
		workCtx.mu.Lock()
		workCtx.done++
		workCtx.mu.Unlock()
		return nil
	}

	// get the member's boost card usage and calculate weight
	var boostCrdNum int64
	d2 := db.Table("nft_crd")
	d2 = d2.Select("nft_crd_reg_id")
	d2 = d2.Where("cur_ownr_mmb_reg_id = ?", mmbInfo.MmbRegId)
	d2 = d2.Where("nft_crd_grd_cd = 'NF00200031'") // NF00200031: boost card
	d2 = d2.Where("utlty_crd_istdt < ? AND (utlty_crd_mont_yn = 'Y' OR utlty_crd_mont_reledt >= ?)", workCtx.beginTm, workCtx.endTm)
	tx = d2.Count(&boostCrdNum)
	if tx.Error != nil { // move the mmbInfo to the retryList
		workCtx.mu.Lock()
		workCtx.retryMmbList = append(workCtx.retryMmbList, mmbInfo)
		workCtx.mu.Unlock()
		return tx.Error
	}
	weight := float64(boostCrdNum)*0.1 + 1

	// insert staking reward records
	rwrdList := make([]dbmlmafiastk.MmbNftCrdStkRwrd, len(stkHist), len(stkHist))
	now := time.Now()
	for idx, hist := range stkHist {
		rwrdList[idx].MmbRegId = mmbInfo.MmbRegId
		rwrdList[idx].NftCrdRegId = hist.NftCrdRegId
		rwrdList[idx].RwrdRegId = utility.MakeBizID("R", 5)
		rwrdList[idx].NftTknId = hist.NftTknId
		rwrdList[idx].RwrdBlkchnDvCd = hist.BlkchnDvCd
		rwrdList[idx].RwrdCoinTknCd = "BC00200003" // Mafi
		rwrdList[idx].RwrdCoinQnt = decimal.NewFromFloat(weight * float64(rewardCoinQnt[hist.NftCrdGrdCd]))
		rwrdList[idx].RwrdWltAddr = hist.WltAddr
		rwrdList[idx].Regdt = now
		rwrdList[idx].Regr = "BATCH"
	}

	tx = db.Model(&dbmlmafiastk.MmbNftCrdStkRwrd{}).Create(rwrdList)
	if tx.Error != nil {
		workCtx.mu.Lock()
		workCtx.retryMmbList = append(workCtx.retryMmbList, mmbInfo)
		workCtx.mu.Unlock()
		return tx.Error
	}

	workCtx.mu.Lock()
	workCtx.done++
	workCtx.mu.Unlock()

	return nil
}
