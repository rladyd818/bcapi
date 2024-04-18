package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"io"
	"strconv"
	"sync"
	"time"
)

const stakingRewardPeriod = 1000 * time.Millisecond
const stakingRewardMaxRoutineNum = 128
const stakingRewardMaxCumErrNum = 10
const pushTrialMax = 3

type stkRwrdQnt map[string]float64
type stkPlcy struct {
	CartRegId      string          `gorm:"column:cart_reg_id"`
	BlkchnDvCd     string          `gorm:"column:blkchn_dv_cd"`
	CoinTknCd      string          `gorm:"column:coin_tkn_cd"`
	SmctrtRegId    string          `gorm:"column:smctrt_reg_id"`
	MaxRwrdCoinQnt decimal.Decimal `gorm:"column:max_rwrd_coin_qnt"`
	CurRwrdCoinQnt decimal.Decimal `gorm:"column:cur_rwrd_coin_qnt"`
	rwrdQnt        stkRwrdQnt
}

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

type stakingRewardCtx struct {
	beginTm      time.Time
	endTm        time.Time
	lastMmbRegId string
	loadedNum    int
	doneNum      int
	loadDone     bool
	mu           sync.Mutex
	mmbList      []interface{}
	cumErrNum    int

	uninStkPlcy stkPlcy
	cartStkPlcy map[string]stkPlcy
}

func setWork4StakingReward(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	_ = bachExecCd

	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "SetWork4StakingReward", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	launchTm := workArg.(time.Time)
	refTm := time.Date(launchTm.Year(), launchTm.Month(), launchTm.Day(), 0, 0, 0, 0, launchTm.Location())

	workCtx := stakingRewardCtx{
		beginTm:   refTm.AddDate(0, 0, -1),
		endTm:     refTm,
		loadedNum: 0,
		doneNum:   0,
		loadDone:  false,
		mmbList:   make([]interface{}, 0, 2*stakingRewardMaxRoutineNum),
	}

	// need to load staking reward policy
	db := b.MustGet("db").(*gorm.DB)

	// 1. load union staking policy and reward policy
	dbStkPlcy := db.Table("stk_plcy")
	dbStkPlcy = dbStkPlcy.Select("blkchn_dv_cd, coin_tkn_cd, smctrt_reg_id, max_rwrd_coin_qnt, cur_rwrd_coin_qnt")
	dbStkPlcy = dbStkPlcy.Where("rwrd_limt_yn = 'N'")
	dbStkPlcy = dbStkPlcy.Limit(1).Find(&workCtx.uninStkPlcy) // 현재 유니온 카드는 하나의 타입(스마트 컨트랙트)만 존재
	if dbStkPlcy.Error != nil {
		return nil, dbStkPlcy.Error
	} else if dbStkPlcy.RowsAffected != 1 {
		return nil, errors.New("no union card staking policy found")
	}

	var tempRwrdPlcy []struct {
		NftCrdGrdCd string          `gorm:"column:nft_crd_grd_cd"`
		RwrdCoinQnt decimal.Decimal `gorm:"column:rwrd_coin_qnt"`
	}

	dbStkRwrdPlcy := db.Table("stk_rwrd_plcy")
	dbStkRwrdPlcy = dbStkRwrdPlcy.Select("nft_crd_grd_cd, rwrd_coin_qnt")
	dbStkRwrdPlcy = dbStkRwrdPlcy.Where("blkchn_dv_cd = ? AND coin_tkn_cd = ?", workCtx.uninStkPlcy.BlkchnDvCd, workCtx.uninStkPlcy.CoinTknCd)
	dbStkRwrdPlcy = dbStkRwrdPlcy.Where("hall_strdt <= ? AND ? < hall_enddt", workCtx.beginTm, workCtx.beginTm)
	dbStkRwrdPlcy = dbStkRwrdPlcy.Find(&tempRwrdPlcy)
	if dbStkRwrdPlcy.Error != nil {
		return nil, dbStkRwrdPlcy.Error
	} else if len(tempRwrdPlcy) != 4 { // 현재 유니온 카드는 4종류
		return nil, errors.New("no union card staking reward policy found")
	}

	workCtx.uninStkPlcy.rwrdQnt = make(stkRwrdQnt)
	for idx := 0; idx < len(tempRwrdPlcy); idx++ {
		workCtx.uninStkPlcy.rwrdQnt[tempRwrdPlcy[idx].NftCrdGrdCd], _ = tempRwrdPlcy[idx].RwrdCoinQnt.Float64()
	}

	// 2. load cartel staking policy and reward policy
	var cartStkPlcy []stkPlcy
	workCtx.cartStkPlcy = make(map[string]stkPlcy)

	dbCartStkPlcy := db.Table("cart_stk_plcy")
	dbCartStkPlcy = dbCartStkPlcy.Select("cart_reg_id, blkchn_dv_cd, coin_tkn_cd, smctrt_reg_id, max_rwrd_coin_qnt, cur_rwrd_coin_qnt")
	dbCartStkPlcy = dbCartStkPlcy.Where("rwrd_limt_yn = 'N'")
	dbCartStkPlcy = dbCartStkPlcy.Find(&cartStkPlcy)
	if dbCartStkPlcy.Error != nil {
		return nil, dbCartStkPlcy.Error
	}

	for idx := 0; idx < len(cartStkPlcy); idx++ {
		var tempCartRwrdPlcy []struct {
			CartNftKindRegId string          `gorm:"column:cart_nft_kind_reg_id"`
			RwrdCoinQnt      decimal.Decimal `gorm:"column:rwrd_coin_qnt"`
		}

		dbCartStkRwrdPlcy := db.Table("cart_stk_rwrd_plcy")
		dbCartStkRwrdPlcy = dbCartStkRwrdPlcy.Select("cart_nft_kind_reg_id, rwrd_coin_qnt")
		dbCartStkRwrdPlcy = dbCartStkRwrdPlcy.Where("cart_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", cartStkPlcy[idx].CartRegId, cartStkPlcy[idx].BlkchnDvCd, cartStkPlcy[idx].CoinTknCd)
		dbCartStkRwrdPlcy = dbCartStkRwrdPlcy.Where("hall_strdt <= ? AND ? < hall_enddt", workCtx.beginTm, workCtx.beginTm)
		dbCartStkRwrdPlcy = dbCartStkRwrdPlcy.Find(&tempCartRwrdPlcy)
		if dbCartStkRwrdPlcy.Error != nil {
			return nil, dbCartStkRwrdPlcy.Error
		} else if len(tempCartRwrdPlcy) == 0 { // if there is no reward policy
			utility.PrintLog(nil, bcncommon.SystemLogError, "SetWork4StakingReward", "no cartel staking reward policy found. cart_reg_id:"+cartStkPlcy[idx].CartRegId)
			return nil, errors.New("no cartel staking reward policy found")
		}

		cartStkPlcy[idx].rwrdQnt = make(stkRwrdQnt)
		for idx2 := 0; idx2 < len(tempCartRwrdPlcy); idx2++ {
			cartStkPlcy[idx].rwrdQnt[tempCartRwrdPlcy[idx2].CartNftKindRegId], _ = tempCartRwrdPlcy[idx2].RwrdCoinQnt.Float64()
		}

		workCtx.cartStkPlcy[cartStkPlcy[idx].CartRegId] = cartStkPlcy[idx]
	}

	w, err = b.NewPeriodicWork(stakingRewardPeriod, stakingRewardPeriodicFunc, stakingRewardListFunc, stakingRewardMaxRoutineNum, workName, true)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "SetWork4StakingReward->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func stakingRewardListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	if availNum < 1 {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "stakingRewardListFunc", "availNum is zero... DB is abnormal? Or, network is slow?")
		return nil, nil
	}

	workCtx := w.GetArg().(*stakingRewardCtx)
	if workCtx == nil {
		return nil, errors.New("arg is not set yet")
	}

	defer func() {
		if r := recover(); r != nil {
			if len(argList) > 0 {
				workCtx.mu.Lock()
				workCtx.mmbList = append(workCtx.mmbList, argList...)
				workCtx.mu.Unlock()
				argList = nil
			}

			utility.PrintLog(nil, bcncommon.SystemLogError, "stakingRewardListFunc", "PANIC...", r)

			workCtx.cumErrNum++
			if workCtx.cumErrNum > stakingRewardMaxCumErrNum {
				err = batch.ErrStateError
			} else {
				err = errors.New("panic recovered")
			}
		}
	}()

	if workCtx.loadDone {
		if workCtx.loadedNum <= workCtx.doneNum {
			return nil, io.EOF
		} else if len(workCtx.mmbList) == 0 {
			// need to wait till all jobs in periodic function are done
			return nil, nil
		}
	} else {
		if availNum > len(workCtx.mmbList) {
			num2Read := availNum + (stakingRewardMaxRoutineNum - len(workCtx.mmbList))

			var mmbList []dbmlmafiamem.MmbInfo
			db := w.MustGet("db").(*gorm.DB)
			dbMmbSrch := db.Table("mmb_info mmb")
			dbMmbSrch = dbMmbSrch.Select("mmb_reg_id, mmb_st_cd, stk_notc_yn")
			dbMmbSrch = dbMmbSrch.Where("ntrydt < ?", workCtx.beginTm)
			dbMmbSrch = dbMmbSrch.Where("mmb_reg_id > ?", workCtx.lastMmbRegId)
			dbMmbSrch = dbMmbSrch.Where("(SELECT count(*) FROM mmb_nft_crd_stk_hist hist WHERE hist.mmb_reg_id = mmb.mmb_reg_id AND hist.stk_regdt < ? AND (hist.nft_crd_stk_st_cd = 'NF00400001' OR hist.stk_reledt >= ?)) > 0 OR (SELECT count(*) FROM mmb_cart_nft_stk_hist chist WHERE chist.mmb_reg_id = mmb.mmb_reg_id AND chist.stk_regdt < ? AND (chist.nft_stk_st_cd = 'NF00400001' OR chist.stk_reledt >= ?)) > 0", workCtx.beginTm, workCtx.endTm, workCtx.beginTm, workCtx.endTm)
			dbMmbSrch = dbMmbSrch.Order("mmb_reg_id ASC").Limit(num2Read)
			dbMmbSrch = dbMmbSrch.Find(&mmbList)
			if dbMmbSrch.Error != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "stakingRewardListFunc->dbMmbSrch", "Failed to find member list", err)
				workCtx.cumErrNum++
				if workCtx.cumErrNum >= stakingRewardMaxCumErrNum {
					return nil, batch.ErrStateError
				} else {
					return nil, dbMmbSrch.Error
				}
			}

			workCtx.mu.Lock()

			if len(mmbList) > 0 {
				workCtx.lastMmbRegId = mmbList[len(mmbList)-1].MmbRegId
				workCtx.loadedNum += len(mmbList)
			}

			if len(mmbList) < num2Read {
				workCtx.loadDone = true
			}

			for idx := 0; idx < len(mmbList); idx++ {
				switch mmbList[idx].MmbStCd {
				case "MB00500005": // 가입완료
					fallthrough
				case "MB00500006": // 정지
					fallthrough
				case "MB00500008": // 휴면
					workCtx.mmbList = append(workCtx.mmbList, &mmbInfoForReward{mmbList[idx].MmbRegId, mmbList[idx].StkNotcYn == "Y", stepCalculating, "", 0})

				default:
					workCtx.doneNum++
				}
			}

			workCtx.mu.Unlock()
		}
	}

	workCtx.mu.Lock()
	if availNum < len(workCtx.mmbList) {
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
	_ = ctx // don't need Context here!

	workCtx := w.GetArg().(*stakingRewardCtx)
	done := false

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
			utility.PrintLog(nil, bcncommon.SystemLogError, "stakingRewardPeriodicFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	mmbInfo := arg.(*mmbInfoForReward)
	db := w.MustGet("db").(*gorm.DB)

	if mmbInfo.step == stepCalculating {
		var rwrdTotal float64
		var rwrdList []dbmlmafiastk.MmbNftCrdStkRwrd
		var cartRwrdList []dbmlmafiastk.MmbCartNftStkRwrd
		var uninRwrdQnt float64
		rwrdQntPerCart := make(map[string]float64)

		// get union nft card staking history
		var stkHist []struct {
			NftCrdRegId string `gorm:"column:nft_crd_reg_id"`
			NftTknId    int    `gorm:"column:nft_tkn_id"`
			NftCrdGrdCd string `gorm:"column:nft_crd_grd_cd"`
			WltAddr     string `gorm:"column:wlt_addr"`
		}

		dbHistSrch := db.Table("mmb_nft_crd_stk_hist hist")
		dbHistSrch = dbHistSrch.Select("hist.nft_crd_reg_id, crd.nft_tkn_id, crd.nft_crd_grd_cd, wlt.wlt_addr")
		dbHistSrch = dbHistSrch.Joins("INNER JOIN nft_crd crd ON crd.nft_crd_reg_id = hist.nft_crd_reg_id")
		dbHistSrch = dbHistSrch.Joins("INNER JOIN mmb_wlt wlt ON wlt.mmb_reg_id = hist.mmb_reg_id AND wlt.blkchn_dv_cd = ? AND wlt.coin_tkn_cd = ?", workCtx.uninStkPlcy.BlkchnDvCd, workCtx.uninStkPlcy.CoinTknCd)
		dbHistSrch = dbHistSrch.Where("hist.mmb_reg_id = ?", mmbInfo.MmbRegId)
		dbHistSrch = dbHistSrch.Where("hist.stk_regdt < ? AND (hist.nft_crd_stk_st_cd = 'NF00400001' OR hist.stk_reledt >= ?)", workCtx.beginTm, workCtx.endTm)
		dbHistSrch = dbHistSrch.Where("!EXISTS (SELECT * FROM mmb_nft_crd_stk_rwrd rwrd WHERE rwrd.mmb_reg_id = ? AND DATE(rwrd.regdt) = DATE(?))", mmbInfo.MmbRegId, workCtx.endTm)
		dbHistSrch = dbHistSrch.Find(&stkHist)
		if dbHistSrch.Error != nil { // move the mmbInfo to the workCtx.mmbList to be retried
			return dbHistSrch.Error
		}

		if len(stkHist) > 0 {
			// generate union staking reward records
			rwrdList = make([]dbmlmafiastk.MmbNftCrdStkRwrd, 0, len(stkHist))
			for _, hist := range stkHist {
				rwrd, exist := workCtx.uninStkPlcy.rwrdQnt[hist.NftCrdGrdCd]
				if !exist {
					utility.PrintLog(nil, bcncommon.SystemLogError, "stakingRewardPeriodicFunc", "unknown 'nftCrdGrdCd' found... ignore it. grdCd:", hist.NftCrdGrdCd)
					continue
				}

				rwrdList = append(rwrdList, dbmlmafiastk.MmbNftCrdStkRwrd{
					MmbRegId:       mmbInfo.MmbRegId,
					NftCrdRegId:    hist.NftCrdRegId,
					RwrdRegId:      utility.MakeBizID("R", 5),
					StkRwrdStCd:    "NF01200001", // 보상전
					NftTknId:       hist.NftTknId,
					RwrdBlkchnDvCd: workCtx.uninStkPlcy.BlkchnDvCd,
					RwrdCoinTknCd:  workCtx.uninStkPlcy.CoinTknCd,
					RwrdCoinQnt:    decimal.NewFromFloat(rwrd),
					RwrdWltAddr:    hist.WltAddr,
					Regdt:          workCtx.endTm,
					Regr:           "",
					//PaymReqdt: ,
					//PaymCpldt: ,
					//PaymChgdt: ,
				})

				rwrdTotal += rwrd
				uninRwrdQnt += rwrd
			}
		}

		// get cartel nft card staking history
		var cartStkHist []struct {
			CartNftRegId     string `gorm:"column:cart_nft_reg_id"`
			CartRegId        string `gorm:"column:cart_reg_id"`
			NftTknId         int    `gorm:"column:nft_tkn_id"`
			CartNftKindRegId string `gorm:"column:cart_nft_kind_reg_id"`
			WltAddr          string `gorm:"column:wlt_addr"`
		}

		dbCartHistSrch := db.Table("mmb_cart_nft_stk_hist hist")
		dbCartHistSrch = dbCartHistSrch.Select("hist.cart_nft_reg_id, crd.cart_reg_id, crd.nft_tkn_id, crd.cart_nft_kind_reg_id, wlt.wlt_addr")
		dbCartHistSrch = dbCartHistSrch.Joins("INNER JOIN cart_nft crd ON crd.cart_nft_reg_id = hist.cart_nft_reg_id")
		dbCartHistSrch = dbCartHistSrch.Joins("INNER JOIN cart_stk_plcy plcy ON plcy.cart_reg_id = crd.cart_reg_id")
		dbCartHistSrch = dbCartHistSrch.Joins("INNER JOIN mmb_wlt wlt ON wlt.mmb_reg_id = hist.mmb_reg_id AND wlt.blkchn_dv_cd = plcy.blkchn_dv_cd AND wlt.coin_tkn_cd = plcy.coin_tkn_cd")
		dbCartHistSrch = dbCartHistSrch.Where("hist.mmb_reg_id = ?", mmbInfo.MmbRegId)
		dbCartHistSrch = dbCartHistSrch.Where("hist.stk_regdt < ? AND (hist.nft_stk_st_cd = 'NF00400001' OR hist.stk_reledt >= ?)", workCtx.beginTm, workCtx.endTm)
		dbCartHistSrch = dbCartHistSrch.Where("!EXISTS (SELECT * FROM mmb_cart_nft_stk_rwrd rwrd WHERE rwrd.mmb_reg_id = ? AND DATE(rwrd.regdt) = DATE(?))", mmbInfo.MmbRegId, workCtx.endTm)
		dbCartHistSrch = dbCartHistSrch.Find(&cartStkHist)
		if dbCartHistSrch.Error != nil { // move the mmbInfo to the workCtx.mmbList to be retried
			return dbCartHistSrch.Error
		}

		if len(cartStkHist) > 0 {
			// generate cartel staking reward records
			cartRwrdList = make([]dbmlmafiastk.MmbCartNftStkRwrd, 0, len(cartStkHist))
			for _, hist := range cartStkHist {
				rwrd, exist := workCtx.cartStkPlcy[hist.CartRegId].rwrdQnt[hist.CartNftKindRegId]
				if !exist {
					utility.PrintLog(nil, bcncommon.SystemLogError, "stakingRewardPeriodicFunc", "unknown 'cartNftKindRegId' found... ignore it. kindRegCd:", hist.CartNftKindRegId)
					continue
				}

				cartRwrdList = append(cartRwrdList, dbmlmafiastk.MmbCartNftStkRwrd{
					MmbRegId:       mmbInfo.MmbRegId,
					CartNftRegId:   hist.CartNftRegId,
					RwrdRegId:      utility.MakeBizID("R", 5),
					StkRwrdStCd:    "NF01200001", // 보상전
					NftTknId:       hist.NftTknId,
					RwrdBlkchnDvCd: workCtx.cartStkPlcy[hist.CartRegId].BlkchnDvCd,
					RwrdCoinTknCd:  workCtx.cartStkPlcy[hist.CartRegId].CoinTknCd,
					RwrdCoinQnt:    decimal.NewFromFloat(rwrd),
					RwrdWltAddr:    hist.WltAddr,
					Regdt:          workCtx.endTm,
					Regr:           "",
					//PaymReqdt: ,
					//PaymCpldt: ,
					//PaymChgdt: ,
				})

				rwrdTotal += rwrd
				if _, exist = rwrdQntPerCart[hist.CartRegId]; exist {
					rwrdQntPerCart[hist.CartRegId] += rwrd
				} else {
					rwrdQntPerCart[hist.CartRegId] = rwrd
				}
			}
		}

		if len(rwrdList) > 0 || len(cartRwrdList) > 0 {
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					if tx != nil {
						tx.Rollback()
					}

					utility.PrintLog(nil, bcncommon.SystemLogError, "stakingRewardPeriodicFunc", "PANIC...", r)
					err = errors.New("panic recovered")
				}
			}()

			if testMode == testModeFull {
				// union nft
				if len(rwrdList) > 0 {
					txRwrd := tx.Table("mmb_nft_crd_stk_rwrd").Omit("paym_reqdt, paym_cpldt, paym_chgdt").Create(rwrdList)
					if txRwrd.Error != nil {
						tx.Rollback()
						return txRwrd.Error
					} else if txRwrd.RowsAffected != int64(len(rwrdList)) {
						tx.Rollback()
						return errors.New("failed to insert (union) staking reward list properly (not all columns were inserted")
					}
				}

				// cartel nft
				if len(cartRwrdList) > 0 {
					txRwrd := tx.Table("mmb_cart_nft_stk_rwrd").Omit("paym_reqdt, paym_cpldt, paym_chgdt").Create(cartRwrdList)
					if txRwrd.Error != nil {
						tx.Rollback()
						return txRwrd.Error
					} else if txRwrd.RowsAffected != int64(len(cartRwrdList)) {
						tx.Rollback()
						return errors.New("failed to insert (cartel) staking reward list properly (not all columns were inserted")
					}
				}
			}

			// 회원 스테이킹 보상 보유 현황 테이블 변경 (보유수량 증가)
			// 현재는 klaytn - maf 토큰만 보상
			// 추후 다른 블록체인, 토큰 보상이 생기면 아래 과정을 블록체인-토큰별로 각각 처리해야 함
			updStr := map[string]interface{}{
				"tot_rwrd_qnt": gorm.Expr("tot_rwrd_qnt + ?", rwrdTotal),
				"moddt":        gorm.Expr("now()"),
				"modifr":       "",
			}

			if testMode == testModeFull {
				txHoldStat := tx.Table("mmb_stk_rwrd_hold_stat")
				txHoldStat = txHoldStat.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", mmbInfo.MmbRegId, workCtx.uninStkPlcy.BlkchnDvCd, workCtx.uninStkPlcy.CoinTknCd)
				txHoldStat = txHoldStat.Updates(updStr)
				if txHoldStat.Error != nil {
					tx.Rollback()
					return txHoldStat.Error
				} else if txHoldStat.RowsAffected > 1 {
					tx.Rollback()
					return errors.New("rows affected num should be 1. (not " + strconv.FormatInt(txHoldStat.RowsAffected, 10) + ")")
				} else if txHoldStat.RowsAffected == 0 { // no rows to update... insert new one
					holdStat := dbmlmafiastk.MmbStkRwrdHoldStat{
						MmbRegId:    mmbInfo.MmbRegId,
						BlkchnDvCd:  workCtx.uninStkPlcy.BlkchnDvCd,
						CoinTknCd:   workCtx.uninStkPlcy.CoinTknCd,
						TotRwrdQnt:  decimal.NewFromFloat(rwrdTotal),
						TotWitdrQnt: decimal.Zero,
						Regdt:       workCtx.endTm,
					}

					txNewHoldStat := tx.Model(holdStat)
					txNewHoldStat = txNewHoldStat.Create(holdStat)
					if txNewHoldStat.Error != nil {
						tx.Rollback()
						return txNewHoldStat.Error
					} else if txNewHoldStat.RowsAffected != 1 {
						tx.Rollback()
						return errors.New("failed to insert new mmbStkRwrdHoldStat row")
					}
				}

				// 유니온 스테이킹 보상 수량 업데이트
				updRwrdQnt := map[string]interface{}{
					"cur_rwrd_coin_qnt": gorm.Expr("cur_rwrd_coin_qnt + ?", uninRwrdQnt),
					"moddt":             gorm.Expr("now()"),
					"modifr":            "",
				}

				txUninPlcy := tx.Table("stk_plcy")
				txUninPlcy = txUninPlcy.Where("blkchn_dv_cd = ? AND coin_tkn_cd = ? AND smctrt_reg_id = ?", workCtx.uninStkPlcy.BlkchnDvCd, workCtx.uninStkPlcy.CoinTknCd, workCtx.uninStkPlcy.SmctrtRegId)
				txUninPlcy = txUninPlcy.Updates(updRwrdQnt)
				if txUninPlcy.Error != nil {
					tx.Rollback()
					return txUninPlcy.Error
				} else if txUninPlcy.RowsAffected != 1 {
					tx.Rollback()
					return errors.New("rows affected num should be 1 for union staking policy")
				}

				for cartRegId, rwrd := range rwrdQntPerCart {
					if _, exist := workCtx.cartStkPlcy[cartRegId]; !exist {
						continue
					}

					updRwrdQnt["cur_rwrd_coin_qnt"] = gorm.Expr("cur_rwrd_coin_qnt + ?", rwrd)

					txCartPlcy := tx.Table("cart_stk_plcy")
					txCartPlcy = txCartPlcy.Where("cart_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ? AND smctrt_reg_id = ?", cartRegId, workCtx.cartStkPlcy[cartRegId].BlkchnDvCd, workCtx.cartStkPlcy[cartRegId].CoinTknCd, workCtx.cartStkPlcy[cartRegId].SmctrtRegId)
					txCartPlcy = txCartPlcy.Updates(updRwrdQnt)
					if txCartPlcy.Error != nil {
						tx.Rollback()
						return txCartPlcy.Error
					} else if txCartPlcy.RowsAffected != 1 {
						tx.Rollback()
						return errors.New("rows affected num should be 1 for cartel staking policy")
					}
				}
			}

			tx = tx.Commit()
			if tx.Error != nil {
				tx.Rollback()
				return tx.Error
			}

			tx = nil

			mmbInfo.step = stepPushing
			mmbInfo.pushMsg = decimal.NewFromFloat(rwrdTotal).String()
		} else { // no history... then, nothing to do
			done = true
			return nil
		}
	}

	if mmbInfo.step == stepPushing && mmbInfo.StkNotc {
		msg := bmlmafiacommon.PushMsgAL00100003{RwrdQnt: mmbInfo.pushMsg}
		resultFlag, _, errMsg := utility.MsgTrms(db, bcnmafiacart.NotcTyCdStkRwrdTrm, "", "", mmbInfo.MmbRegId, msg)
		if !resultFlag {
			mmbInfo.pushErrCnt++
			if mmbInfo.pushErrCnt < pushTrialMax {
				return errors.New(errMsg)
			} else {
				utility.PrintLog(nil, bcncommon.SystemLogWarn, "stakingRewardPeriodicFunc->MsgTrms", "Failed to push to '"+mmbInfo.MmbRegId+"' "+strconv.Itoa(pushTrialMax)+" times. Ignoring...")
			}
		}
	}

	done = true

	return nil
}
