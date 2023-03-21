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

var rewardCoinQnt = map[string]float64{
	"NF00200041": 60,   // union: consigliere
	"NF00200042": 27.5, // union: accountant
	"NF00200043": 12.5, // union: madam
	"NF00200044": 4,    // union: spy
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
	beginTm   time.Time
	endTm     time.Time
	loadedNum int
	doneNum   int
	loadDone  bool
	mu        sync.Mutex
	mmbList   []interface{}
	cumErrNum int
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
			dbMmbSrch = dbMmbSrch.Where("(SELECT count(*) FROM mmb_nft_crd_stk_hist hist WHERE hist.mmb_reg_id = mmb.mmb_reg_id AND hist.stk_regdt < ?) > 0", workCtx.beginTm)
			dbMmbSrch = dbMmbSrch.Order("ntrydt ASC").Offset(workCtx.loadedNum).Limit(num2Read)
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

			workCtx.loadedNum += len(mmbList)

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
		var stkHist []struct {
			NftCrdRegId string
			BlkchnDvCd  string
			NftTknId    int
			NftCrdGrdCd string
			WltAddr     string
		}

		// get the member's staking history
		dbHistSrch := db.Table("mmb_nft_crd_stk_hist hist")
		dbHistSrch = dbHistSrch.Select("hist.nft_crd_reg_id, crd.blkchn_dv_cd, crd.nft_tkn_id, crd.nft_crd_grd_cd, wlt.wlt_addr")
		dbHistSrch = dbHistSrch.Joins("LEFT OUTER JOIN nft_crd crd ON crd.nft_crd_reg_id = hist.nft_crd_reg_id")
		dbHistSrch = dbHistSrch.Joins("LEFT OUTER JOIN mmb_wlt wlt ON wlt.mmb_reg_id = hist.mmb_reg_id AND wlt.blkchn_dv_cd = crd.blkchn_dv_cd AND wlt.coin_tkn_cd = 'BC00200003'")
		dbHistSrch = dbHistSrch.Where("hist.mmb_reg_id = ?", mmbInfo.MmbRegId)
		dbHistSrch = dbHistSrch.Where("stk_regdt < ? AND (nft_crd_stk_st_cd = 'NF00400001' OR stk_reledt >= ?)", workCtx.beginTm, workCtx.endTm)
		dbHistSrch = dbHistSrch.Where("!EXISTS (SELECT * FROM mmb_nft_crd_stk_rwrd rwrd WHERE rwrd.mmb_reg_id = ? AND DATE(rwrd.regdt) = DATE(?))", mmbInfo.MmbRegId, workCtx.endTm)
		dbHistSrch = dbHistSrch.Find(&stkHist)
		if dbHistSrch.Error != nil { // move the mmbInfo to the workCtx.mmbList to be retried
			return dbHistSrch.Error
		} else if len(stkHist) == 0 { // no history... then, nothing to do
			done = true
			return nil
		}

		var rwrdTotal float64
		rwrdList := make([]dbmlmafiastk.MmbNftCrdStkRwrd, 0, len(stkHist))

		// insert staking reward records
		for _, hist := range stkHist {
			if _, exist := rewardCoinQnt[hist.NftCrdGrdCd]; !exist {
				utility.PrintLog(nil, bcncommon.SystemLogError, "stakingRewardPeriodicFunc", "unknown 'nftCrdGrdCd' found... ignore it. grdCd:", hist.NftCrdGrdCd)
				continue
			}

			rwrdList = append(rwrdList, dbmlmafiastk.MmbNftCrdStkRwrd{
				MmbRegId:       mmbInfo.MmbRegId,
				NftCrdRegId:    hist.NftCrdRegId,
				RwrdRegId:      utility.MakeBizID("R", 5),
				StkRwrdStCd:    "NF01200001", // 보상전
				NftTknId:       hist.NftTknId,
				RwrdBlkchnDvCd: hist.BlkchnDvCd,
				RwrdCoinTknCd:  coinTknCdMafi,
				RwrdCoinQnt:    decimal.NewFromFloat(rewardCoinQnt[hist.NftCrdGrdCd]),
				RwrdWltAddr:    hist.WltAddr,
				Regdt:          workCtx.endTm,
				Regr:           "",
				//PaymReqdt: ,
				//PaymCpldt: ,
				//PaymChgdt: ,
			})

			rwrdTotal += rewardCoinQnt[hist.NftCrdGrdCd]
		}

		if len(rwrdList) > 0 {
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

			// 카드별 보상내역 생성
			txRwrd := tx.Table("mmb_nft_crd_stk_rwrd").Omit("paym_reqdt, paym_cpldt, paym_chgdt").Create(rwrdList)
			if txRwrd.Error != nil {
				tx.Rollback()
				return txRwrd.Error
			} else if txRwrd.RowsAffected != int64(len(rwrdList)) {
				tx.Rollback()
				return errors.New("failed to insert staking reward list properly (not all columns were inserted")
			}

			// 회원 스테이킹 보상 보유 현황 테이블 변경 (보유수량 증가)
			// 현재는 klaytn - maf 토큰만 보상
			// 추후 다른 블록체인, 토큰 보상이 생기면 아래 과정을 블록체인-토큰별로 각각 처리해야 함
			updStr := map[string]interface{}{
				"tot_rwrd_qnt": gorm.Expr("tot_rwrd_qnt + ?", rwrdTotal),
				"moddt":        gorm.Expr("now()"),
				"modifr":       "",
			}

			txHoldStat := tx.Table("mmb_stk_rwrd_hold_stat")
			txHoldStat = txHoldStat.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", mmbInfo.MmbRegId, blkchnDvCdKlaytn, coinTknCdMafi)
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
					BlkchnDvCd:  blkchnDvCdKlaytn,
					CoinTknCd:   coinTknCdMafi,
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

			tx = tx.Commit()
			if tx.Error != nil {
				tx.Rollback()
				return tx.Error
			}

			tx = nil

			mmbInfo.step = stepPushing
			mmbInfo.pushMsg = decimal.NewFromFloat(rwrdTotal).String()
		} else { // no list to make
			done = true
			return nil
		}
	}

	if mmbInfo.step == stepPushing && mmbInfo.StkNotc {
		msg := bmlmafiacommon.PushMsgAL00100003{RwrdQnt: mmbInfo.pushMsg}
		resultFlag, errCd, errMsg := utility.MsgTrms(db, bcnmafiacart.NotcTyCdStkRwrdTrm, "", "", mmbInfo.MmbRegId, msg)
		if !resultFlag {
			utility.PrintLog(nil, bcncommon.SystemLogError, "stakingRewardPeriodicFunc->MsgTrms", errCd, errMsg)
			mmbInfo.pushErrCnt++
			if mmbInfo.pushErrCnt < pushTrialMax {
				return errors.New(errMsg)
			} else {
				utility.PrintLog(nil, bcncommon.SystemLogError, "stakingRewardPeriodicFunc->MsgTrms", "Failed to push to '"+mmbInfo.MmbRegId+"' "+strconv.Itoa(pushTrialMax)+" times. Ignoring...")
			}
		}
	}

	done = true

	return nil
}
