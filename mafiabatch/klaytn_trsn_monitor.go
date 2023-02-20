package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	"bcapi/lib/batch"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"context"
	"errors"
	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/go-redis/redis"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"math/big"
	"strings"
	"sync"
	"time"
)

const klaytnMoniPeriod = 1 * time.Second
const klaytnMoniCyc4Redis = 5
const klaytnMoniMaxRoutineNum = 64

const klaytnMoniRedisKeyPrefix = "K0x"
const klaytnMoniRedisKeyPrefixLen = len(klaytnMoniRedisKeyPrefix)

const klaytnRetryTime1 = 5 * time.Second
const klaytnRetryTime2 = 30 * time.Second
const klaytnRetryTime3 = 5 * time.Minute
const klaytnRetryTime4 = 30 * time.Minute
const klaytnTrialMax1 = 6                    // 5sec x 6 = 30sec
const klaytnTrialMax2 = klaytnTrialMax1 + 9  // 30sec + (30sec x 9) = 30sec + 270sec = 300sec = 5min
const klaytnTrialMax3 = klaytnTrialMax2 + 11 // 5min + (5min x 11) = 5min + 55min = 1hour
const klaytnTrialMax4 = klaytnTrialMax3 + 46 // 1hour + (30min x 46) = 1hour + 23hour = 1day

const klaytnTrialMax4NotFound = klaytnTrialMax3
const klaytnTrialMax = klaytnTrialMax4

const (
	moniStateTrack = iota
	moniStateUpdate
	moniStateClear
	moniStateClearOnError

	statusDone = iota
	statusPending
	statusNotFound
	statusError
)

type trsnMoniItem struct {
	key      string
	trsnId   string
	value    klaytnsdkbmlcommon.ValuesForBatch
	info     *trsnInfo
	step     int
	trialCnt uint
	nextTm   time.Time
}

type klaytnTrsnMoniCtx struct {
	trsnList  []interface{}
	mu        sync.Mutex
	cycCnt    uint
	cumErrNum uint
}

func setWork4KlaytnTrsnMoni(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	_ = bachExecCd
	_ = workArg

	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "setWork4KlaytnTrsnMoni", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	workCtx := klaytnTrsnMoniCtx{trsnList: make([]interface{}, 0, 2*klaytnMoniMaxRoutineNum)}

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	// recovery from unexpected stop/crash (if happened) - load tracking status keys
	trackingKeys, err := rClient.Keys(bachTrackingRedisKeyPrefix + klaytnMoniRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		if len(trackingKeys) > 0 {
			utility.PrintLog_Legacy(bcncommon.SystemLogInfo, "setWork4KlaytnTrsnMoni", "Found", len(trackingKeys), "redis key(s) to recover")

			firstTm := time.Now().Add(klaytnRetryTime1)
			for _, trackingKey := range trackingKeys {
				newTrsn := trsnMoniItem{
					key:    trackingKey[bachTrackingRedisKeyPrefixLen:],
					trsnId: trackingKey[bachTrackingRedisKeyPrefixLen+klaytnMoniRedisKeyPrefixLen:],
					step:   moniStateTrack,
					nextTm: firstTm,
				}
				err = rClient.GetKey(trackingKey, &newTrsn.value)
				if err != nil {
					return nil, err
				}
				workCtx.trsnList = append(workCtx.trsnList, &newTrsn)
				utility.PrintLog_Legacy(bcncommon.SystemLogError, "setWork4KlaytnTrsnMoni", "recovering... loaded previous tracking transaction key: "+newTrsn.key)
			}
		}
	} else {
		return nil, err
	}

	w, err = b.NewPeriodicWork(klaytnMoniPeriod, klaytnTrsnMoniPeriodicFunc, klaytnTrsnMoniListFunc, klaytnMoniMaxRoutineNum, workName, true)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "setWork4KlaytnTrsnMoni->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func klaytnTrsnMoniListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	workCtx := w.GetArg().(*klaytnTrsnMoniCtx)

	defer func() {
		if r := recover(); r != nil {
			if len(argList) > 0 {
				workCtx.mu.Lock()
				workCtx.trsnList = append(workCtx.trsnList, argList...)
				workCtx.mu.Unlock()
				argList = nil
			}

			utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	if availNum <= 0 {
		utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "klaytnTrsnMoniListFunc", "availNum is zero... BC-Node or DB is abnormal? Or, network is slow?")
		return nil, nil
	}

	argList = make([]interface{}, 0, availNum) // max arguments num should be equal or less than availNum
	now := time.Now()

	workCtx.mu.Lock()
	for idx := 0; idx < len(workCtx.trsnList) && len(argList) < availNum; idx++ {
		item := workCtx.trsnList[idx].(*trsnMoniItem)
		if item.step > moniStateTrack || item.nextTm.Before(now) {
			// move this trsnMoniItem from workCtx.trsnList to argList... NOT COPYING!
			argList = append(argList, workCtx.trsnList[idx])
			workCtx.trsnList = append(workCtx.trsnList[0:idx], workCtx.trsnList[idx+1:]...)
		}
	}
	workCtx.mu.Unlock()

	workCtx.cycCnt++
	if workCtx.cycCnt == klaytnMoniCyc4Redis {
		workCtx.cycCnt = 0

		if len(argList) < availNum { // if there is room to add new klaytnTrsnItem from redis
			rClient := utility.RedisInit()
			if rClient == nil {
				if len(argList) > 0 {
					return argList, nil // ignore redis error because it has to pass argList to batch/work
				} else {
					return nil, errors.New("failed to initialize redis")
				}
			}
			defer rClient.Close()

			keys, rErr := rClient.Keys(klaytnMoniRedisKeyPrefix + "*") // adding * as wildcard
			if rErr == nil {
				if len(keys) > 2*klaytnMoniMaxRoutineNum {
					utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "klaytnTrsnMoniListFunc", "System is slow or too many transaction occurred. redis key num:", len(keys))
				}

				for _, key := range keys {
					newTrsn := trsnMoniItem{step: moniStateTrack, nextTm: now}
					if rErr = rClient.GetKey(key, &newTrsn.value); rErr == nil {
						if rErr = rClient.Rename(key, bachTrackingRedisKeyPrefix+key); rErr == nil {
							newTrsn.key = key
							newTrsn.trsnId = key[klaytnMoniRedisKeyPrefixLen:]

							argList = append(argList, &newTrsn)
							if len(argList) >= availNum {
								break
							}
						}
					} else if rErr == redis.Nil {
						utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Found a transaction key, but no information in it. key name:", len(keys))
					}
				}
			}
		}
	}

	return argList, err
}

func klaytnTrsnMoniPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) (err error) {
	workCtx := w.GetArg().(*klaytnTrsnMoniCtx)
	done := false

	defer func() {
		if !done {
			workCtx.mu.Lock()
			workCtx.trsnList = append(workCtx.trsnList, arg)
			workCtx.mu.Unlock()
		}

		if r := recover(); r != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnTrsnMoniPeriodicFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	trsn := arg.(*trsnMoniItem)

	var status int
	var result *trsnInfo

	if trsn.trialCnt < klaytnTrialMax {
		trsn.trialCnt++
	}

	if trsn.step == moniStateTrack {
		status, result, err = klaytnTrackTrsnStatus(ctx, w.MustGet("klaytn").(web3.Client), trsn.trsnId, true)
		if status == statusDone {
			trsn.info = result
			trsn.step = moniStateUpdate
		} else if status == statusNotFound && trsn.trialCnt >= klaytnTrialMax4NotFound {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnTrsnMoniPeriodicFunc", "Have failed to find this trsnId for about an hour. Deleting redis key:"+trsn.key)
			trsn.step = moniStateClearOnError
		} else if trsn.trialCnt >= klaytnTrialMax {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnTrsnMoniPeriodicFunc", "This transaction have been in pending status for about a day. Deleting redis key:"+trsn.key)
			trsn.step = moniStateClearOnError
		}
	}

	if trsn.step == moniStateUpdate {
		err = updateDBWithTrackResult(w, ctx, trsn.trsnId, trsn.value, trsn.info)
		if err == nil {
			trsn.step = moniStateClear
		} else if trsn.trialCnt >= klaytnTrialMax {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnTrsnMoniPeriodicFunc", "Have failed to update DB for a long time. Deleting redis key:"+trsn.key)
			trsn.step = moniStateClearOnError
		}
	}

	if trsn.step == moniStateClear {
		err = delRedisKey(bachTrackingRedisKeyPrefix + trsn.key)
		if err == nil {
			done = true
			return err
		}
	} else if trsn.step == moniStateClearOnError {
		err = renameRedisKey(bachTrackingRedisKeyPrefix+trsn.key, bachFailedRedisKeyPrefix+trsn.key)
		if err == nil {
			done = true
			return err
		}
	}

	if trsn.step == moniStateTrack {
		if trsn.trialCnt < klaytnTrialMax1 {
			trsn.nextTm = trsn.nextTm.Add(klaytnRetryTime1)
		} else if trsn.trialCnt < klaytnTrialMax2 {
			trsn.nextTm = trsn.nextTm.Add(klaytnRetryTime2)
		} else if trsn.trialCnt < klaytnTrialMax3 {
			trsn.nextTm = trsn.nextTm.Add(klaytnRetryTime3)
		} else {
			trsn.nextTm = trsn.nextTm.Add(klaytnRetryTime4)
		}
	} else {
		trsn.nextTm = trsn.nextTm.Add(klaytnRetryTime1)
	}

	return err
}

func klaytnTrackTrsnStatus(ctx context.Context, client web3.Client, trsnId string, need2Parse bool) (status int, rslt *trsnInfo, err error) {
	var tx *web3.Transaction
	txHash := common.HexToHash(trsnId)
	tx, err = client.GetTransactionByHash(ctx, txHash)
	if err == nil {
		if tx == nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogTrace, "klaytnTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- failed to get block without error")
			return statusError, nil, errors.New("tx info is nil without error")
		}

		if tx.BlockNumber == nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogTrace, "klaytnTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Pending")
			return statusPending, nil, nil
		} else {
			block, errBlk := klaytnsdkservice.GetBlockByNumber(client, tx.BlockNumber.Uint64(), false, ctx)
			if errBlk != nil {
				utility.PrintLog_Legacy(bcncommon.SystemLogTrace, "klaytnTrackTrsnStatus->GetBlockByNumber", "TX:0x"+trsnId, "- Pending - failed to get block")
				return statusPending, nil, nil //errBlk
			}

			receipt, errRcpt := klaytnsdkservice.GetTransactionReceiptNew(txHash)
			if errRcpt == nil {
				rslt = &trsnInfo{blkchnDvCd: blkchnDvCdKlaytn}

				if tx.To == nil { // smart contract creation
					rslt.from = (*blkchnAddr)(&receipt.From)
					rslt.to = nil
					rslt.smctrt = (*blkchnAddr)(&receipt.ContractAddress)
					rslt.amount = big.NewInt(0)
				} else {
					if len(tx.Input) > 0 { // smart contract
						if need2Parse {
							if known, _, smctrtCd, coinTknCd := haveKlaytnSmctrt((*blkchnAddr)(tx.To)); known {
								parsed, method, newFrom, newTo, tknId, newAmount, trsnKindCd, _ := parseSmctrtInput(smctrtCd, tx.Input, (*blkchnAddr)(&receipt.From))
								if parsed == parsingSuc {
									rslt.method = method
									rslt.from = newFrom
									rslt.to = newTo
									rslt.smctrt = (*blkchnAddr)(tx.To)
									rslt.smctrtCd = smctrtCd
									rslt.amount = newAmount
									rslt.nftTknId = tknId
									rslt.coinTknCd = coinTknCd
									rslt.trsnKindCd = trsnKindCd
								} else if parsed == parsingReceipt {
									newFrom, newTo, tknId, newAmount, err = klaytnParseReceipt(method, receipt, smctrtCd)
									if err == nil {
										rslt.method = method
										rslt.from = newFrom
										rslt.to = newTo
										rslt.smctrt = (*blkchnAddr)(tx.To)
										rslt.smctrtCd = smctrtCd
										rslt.amount = newAmount
										rslt.nftTknId = tknId
										rslt.coinTknCd = coinTknCd
										rslt.trsnKindCd = trsnKindCd
									} else {
										return statusError, nil, errors.New("failed to parse receipt's event logs")
									}
								} else {
									return statusError, nil, errors.New("failed to parse smart contract input")
								}
							} else {
								return statusError, nil, errors.New("unknown smart contract... can't parse input")
							}
						}
					} else { // coin transfer
						rslt.from = (*blkchnAddr)(&receipt.From)
						rslt.to = (*blkchnAddr)(tx.To)
						rslt.smctrt = nil
						rslt.amount = tx.Value
						rslt.coinTknCd = coinTknCdKlaytn
						rslt.trsnKindCd = trsnKindCdCoin
					}
				}

				rslt.fee = new(big.Int).Mul(new(big.Int).SetUint64(receipt.EffectiveGasPrice), new(big.Int).SetUint64(receipt.GasUsed))
				rslt.timestamp = block.Timestamp

				if receipt.Status > 0 {
					rslt.trmsStCd = trmsStCdSuc
				} else {
					rslt.trmsStCd = trmsStCdFail
				}

				return statusDone, rslt, nil
			} else {
				utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnTrackTrsnStatus->GetTransactionReceiptNew", "TX:0x"+trsnId, "- Failed to get receipt. ERR:"+errRcpt.Error())
				return statusPending, nil, errRcpt // returning pending status
			}
		}
	} else {
		if err == web3.NotFoundErr {
			utility.PrintLog_Legacy(bcncommon.SystemLogTrace, "klaytnTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Not Found")
			return statusNotFound, nil, nil
		} else {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Failed to get transaction. ERR:"+err.Error())
			return statusError, nil, err
		}
	}
}

func updateDBWithTrackResult(w *batch.Work, ctx context.Context, trsnId string, redisVal klaytnsdkbmlcommon.ValuesForBatch, rslt *trsnInfo) error {
	switch rslt.trsnKindCd {
	case trsnKindCdCoin:
		if strings.Compare(redisVal.Function, "coinTransfer") != 0 {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "updateDBWithTrackResult", "something wrong... trsnKindCd is 'coin' whereas redis funcName is not 'coinTransfer'")
		}
		return updateCoinTrsnRslt(w, ctx, trsnId, redisVal.WltRegSeq, rslt)

	case trsnKindCdERC20:
		if strings.Compare(redisVal.Function, "transfer") != 0 {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "updateDBWithTrackResult", "something wrong... trsnKindCd is 'erc20' whereas redis funcName is not 'transfer'")
		}
		return updateTknTrsnRslt(w, ctx, trsnId, redisVal.WltRegSeq, rslt)

	case trsnKindCdNft:
		if rslt.method == 0xf242432a { // safeTransferFrom(0xf242432a)
			if strings.Compare(redisVal.Function, "safeTransferFrom") != 0 {
				utility.PrintLog_Legacy(bcncommon.SystemLogError, "updateDBWithTrackResult", "something wrong... trsnKindCd is 'nft-transfer' whereas redis funcName is not 'safeTransferFrom'")
			}

			if strings.Compare(rslt.smctrtCd, smctrtCdUnionERC1155) == 0 {
				return updateNftTrsnRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
			} else {
				return updateCartNftTrsnRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
			}
		} else if rslt.method == 0x6112e8ac { // mint(0x6112e8ac)
			if strings.Compare(redisVal.Function, "mint") != 0 {
				utility.PrintLog_Legacy(bcncommon.SystemLogError, "updateDBWithTrackResult", "something wrong... trsnKindCd is 'nft-mint' whereas redis funcName is not 'mint'")
			}

			if strings.Compare(rslt.smctrtCd, smctrtCdUnionERC1155) == 0 {
				return updateNftMintRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
			} else {
				return updateCartNftMintRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
			}
		} else if rslt.method == 0xf5298aca { // burn(0xf5298aca)
			if strings.Compare(redisVal.Function, "burn") != 0 {
				utility.PrintLog_Legacy(bcncommon.SystemLogError, "updateDBWithTrackResult", "something wrong... trsnKindCd is 'nft-burn' whereas redis funcName is not 'burn'")
			}

			if strings.Compare(rslt.smctrtCd, smctrtCdUnionERC1155) == 0 {
				return updateNftBurnRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
			} else {
				return updateCartNftBurnRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
			}
		}
	}

	return errors.New("[FATAL] unknown trsnKindCd - method. should not be happened")
}

func updateCoinTrsnRslt(w *batch.Work, ctx context.Context, trsnId string, wltRegSeq int64, rslt *trsnInfo) (err error) {
	coinDecimals := coinTknDecimals[rslt.coinTknCd]

	// assume this transaction is withdrawal to an external account
	bizWltAddr := rslt.from.String()

	// get coin balance
	coinBal, errBal := bachCoinBalance(w, ctx, rslt.blkchnDvCd, bizWltAddr, nil)
	if errBal != nil {
		return errBal
	}

	// update string for trsc_info, mmb_wlt wlt
	updStr := map[string]interface{}{
		"biz.hold_coin_qnt":   decimal.NewFromBigInt(coinBal, -coinDecimals),
		"biz.modifr":          "",
		"biz.moddt":           gorm.Expr("now()"),
		"trsc.trms_st_cd":     rslt.trmsStCd,
		"trsc.trms_coin_comm": decimal.NewFromBigInt(rslt.fee, -coinDecimals),
		"trsc.trmsdt":         rslt.timestamp,
		"wlt.modifr":          "",
		"wlt.moddt":           gorm.Expr("now()"),
	}

	db := w.MustGet("db").(*gorm.DB)
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			if tx != nil {
				tx.Rollback()
			}
			err = errors.New("panic recovered")
		}
	}()

	var wltTrscInfo struct {
		TrmsCoinComm     decimal.Decimal `gorm:"column:trms_coin_comm"`
		ExtnWdrwProcStCd string          `gorm:"column:extn_wdrw_proc_st_cd"`
	}
	wltTrscInfo.TrmsCoinComm = decimal.Zero

	txWltTrscInfo := tx.Table("mmb_wlt_trsc_info trsc")
	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		txWltTrscInfo = txWltTrscInfo.Select("trsc.trms_coin_comm, plcy.extn_wdrw_proc_st_cd")
		txWltTrscInfo = txWltTrscInfo.Joins("INNER JOIN mmb_wlt wlt ON wlt.wlt_reg_seq = ?", wltRegSeq)
		txWltTrscInfo = txWltTrscInfo.Joins("INNER JOIN extn_wdrw_plcy plcy ON plcy.coin_tkn_cd = ? AND plcy.extn_wdrw_str_tcnt <= (wlt.extn_wdrw_tcnt+1) AND plcy.extn_wdrw_end_tcnt >= (wlt.extn_wdrw_tcnt+1)", rslt.coinTknCd)
	} else {
		txWltTrscInfo = txWltTrscInfo.Select("trsc.trms_coin_comm")
	}
	txWltTrscInfo = txWltTrscInfo.Where("trsc.trsn_id = ? AND trsc.trms_st_cd = 'WL00300001' AND trsc.blkchn_dv_cd = ?", trsnId, rslt.blkchnDvCd)
	txWltTrscInfo = txWltTrscInfo.Limit(1).Find(&wltTrscInfo)
	if txWltTrscInfo.Error != nil {
		tx.Rollback()
		return txWltTrscInfo.Error
	} else if wltTrscInfo.TrmsCoinComm.Equal(decimal.Zero) {
		tx.Rollback()
		return errors.New("failed to find coin wallet or trsc info")
	}

	// calc fee compensation = trsc trms_coin_comm - rslt.fee
	feeComp := wltTrscInfo.TrmsCoinComm.Sub(decimal.NewFromBigInt(rslt.fee, -coinDecimals))

	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		updStr["wlt.hold_coin_qnt"] = gorm.Expr("wlt.hold_coin_qnt + ?", feeComp)
		updStr["wlt.extn_wdrw_tcnt"] = gorm.Expr("wlt.extn_wdrw_tcnt + 1")
		updStr["wlt.extn_wdrw_proc_st_cd"] = wltTrscInfo.ExtnWdrwProcStCd
	} else {
		sum := decimal.NewFromBigInt(rslt.amount, -coinDecimals).Add(feeComp)
		updStr["wlt.hold_coin_qnt"] = gorm.Expr("wlt.hold_coin_qnt + ?", sum)
	}

	txUpd := tx.Table("biz_wlt biz, mmb_wlt_trsc_info trsc, mmb_wlt wlt")
	txUpd = txUpd.Where("biz.wlt_addr = ?", bizWltAddr)
	txUpd = txUpd.Where("trsc.trsn_id = ? AND trsc.trms_st_cd = 'WL00300001' AND trsc.blkchn_dv_cd = ?", trsnId, rslt.blkchnDvCd)
	txUpd = txUpd.Where("wlt.wlt_reg_seq = ?", wltRegSeq)
	txUpd = txUpd.Updates(updStr)
	if txUpd.Error != nil {
		tx.Rollback()
		return txUpd.Error
	} else if txUpd.RowsAffected != 3 {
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

func updateTknTrsnRslt(w *batch.Work, ctx context.Context, trsnId string, wltRegSeq int64, rslt *trsnInfo) (err error) {
	coinDecimals := coinTknDecimals[blkchnCoinCd[rslt.blkchnDvCd]]
	tokenDecimals := coinTknDecimals[rslt.coinTknCd]

	// assume this transaction is withdrawal to an external account
	bizWltAddr := rslt.from.String()

	// get coin balance
	coinBal, errBal := bachCoinBalance(w, ctx, rslt.blkchnDvCd, bizWltAddr, nil)
	if errBal != nil {
		return errBal
	}

	var tknBalDec decimal.Decimal
	// get token balance
	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		_, tknBalDec, err = bachTokenBalance(w, ctx, rslt.blkchnDvCd, bizWltAddr, rslt.smctrt.String(), tokenDecimals)
		if err != nil {
			return err
		}
	}

	db := w.MustGet("db").(*gorm.DB)
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			if tx != nil {
				tx.Rollback()
			}
			err = errors.New("panic recovered")
		}
	}()

	var wltTrscInfo struct {
		TrmsCoinComm     decimal.Decimal `gorm:"column:trms_coin_comm"`
		ExtnWdrwProcStCd string          `gorm:"column:extn_wdrw_proc_st_cd"`
		CoinWltRegSeq    int64           `gorm:"column:wlt_reg_seq"`
	}
	wltTrscInfo.TrmsCoinComm = decimal.Zero

	txWltTrscInfo := tx.Table("mmb_wlt_trsc_info trsc")
	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		txWltTrscInfo = txWltTrscInfo.Select("trsc.trms_coin_comm, plcy.extn_wdrw_proc_st_cd, coin_wlt.wlt_reg_seq")
		txWltTrscInfo = txWltTrscInfo.Joins("INNER JOIN mmb_wlt wlt ON wlt.wlt_reg_seq = ?", wltRegSeq)
		txWltTrscInfo = txWltTrscInfo.Joins("INNER JOIN extn_wdrw_plcy plcy ON plcy.coin_tkn_cd = ? AND plcy.extn_wdrw_str_tcnt <= (wlt.extn_wdrw_tcnt+1) AND plcy.extn_wdrw_end_tcnt >= (wlt.extn_wdrw_tcnt+1)", rslt.coinTknCd)
	} else {
		txWltTrscInfo = txWltTrscInfo.Select("trsc.trms_coin_comm, coin_wlt.wlt_reg_seq")
		txWltTrscInfo = txWltTrscInfo.Joins("INNER JOIN mmb_wlt wlt ON wlt.wlt_reg_seq = ?", wltRegSeq)
	}
	txWltTrscInfo = txWltTrscInfo.Joins("INNER JOIN mmb_wlt coin_wlt ON coin_wlt.mmb_reg_id = wlt.mmb_reg_id AND coin_wlt.coin_tkn_cd = ?", blkchnCoinCd[rslt.blkchnDvCd])
	txWltTrscInfo = txWltTrscInfo.Where("trsc.trsn_id = ? AND trsc.trms_st_cd = 'WL00300001' AND trsc.blkchn_dv_cd = ?", trsnId, rslt.blkchnDvCd)
	txWltTrscInfo = txWltTrscInfo.Limit(1).Find(&wltTrscInfo)
	if txWltTrscInfo.Error != nil {
		tx.Rollback()
		return txWltTrscInfo.Error
	} else if wltTrscInfo.TrmsCoinComm.Equal(decimal.Zero) {
		tx.Rollback()
		return errors.New("failed to find coin wallet or trsc info")
	}

	// calc fee compensation = trsc trms_coin_comm - rslt.fee
	feeComp := wltTrscInfo.TrmsCoinComm.Sub(decimal.NewFromBigInt(rslt.fee, -coinDecimals))

	// update string for trsc_info, mmb_wlt coin_wlt
	updStr := map[string]interface{}{
		"trsc.trms_st_cd":        rslt.trmsStCd,
		"trsc.trms_coin_comm":    decimal.NewFromBigInt(rslt.fee, -coinDecimals),
		"trsc.trmsdt":            rslt.timestamp,
		"wlt.modifr":             "",
		"wlt.moddt":              gorm.Expr("now()"),
		"coin_wlt.hold_coin_qnt": gorm.Expr("coin_wlt.hold_coin_qnt + ?", feeComp),
		"coin_wlt.modifr":        "",
		"coin_wlt.moddt":         gorm.Expr("now()"),
		"biz.hold_coin_qnt":      decimal.NewFromBigInt(coinBal, -coinDecimals),
		"biz.modifr":             "",
		"biz.moddt":              gorm.Expr("now()"),
	}

	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		updStr["wlt.extn_wdrw_tcnt"] = gorm.Expr("wlt.extn_wdrw_tcnt + 1")
		updStr["wlt.extn_wdrw_proc_st_cd"] = wltTrscInfo.ExtnWdrwProcStCd
		updStr["bwt.hold_tkn_qnt"] = tknBalDec
		updStr["bwt.modifr"] = ""
		updStr["bwt.moddt"] = gorm.Expr("now()")

		txUpd := tx.Table("mmb_wlt_trsc_info trsc, mmb_wlt wlt, mmb_wlt coin_wlt, biz_wlt biz, biz_wlt_tkn bwt")
		txUpd = txUpd.Where("trsc.trsn_id = ? AND trsc.trms_st_cd = 'WL00300001' AND trsc.blkchn_dv_cd = ?", trsnId, rslt.blkchnDvCd)
		txUpd = txUpd.Where("wlt.wlt_reg_seq = ?", wltRegSeq)
		txUpd = txUpd.Where("coin_wlt.wlt_reg_seq = ?", wltTrscInfo.CoinWltRegSeq)
		txUpd = txUpd.Where("biz.wlt_addr = ?", bizWltAddr)
		txUpd = txUpd.Where("bwt.biz_wlt_reg_id = biz.biz_wlt_reg_id AND bwt.coin_tkn_cd = ?", rslt.coinTknCd)
		txUpd = txUpd.Updates(updStr)
		if txUpd.Error != nil {
			tx.Rollback()
			return txUpd.Error
		} else if txUpd.RowsAffected != 5 {
			tx.Rollback()
			return errors.New("failed to update")
		}
	} else {
		updStr["wlt.hold_coin_qnt"] = gorm.Expr("wlt.hold_coin_qnt + ?", decimal.NewFromBigInt(rslt.amount, -tokenDecimals))

		txUpd := tx.Table("mmb_wlt_trsc_info trsc, mmb_wlt wlt, mmb_wlt coin_wlt, biz_wlt biz")
		txUpd = txUpd.Where("trsc.trsn_id = ? AND trsc.trms_st_cd = 'WL00300001' AND trsc.blkchn_dv_cd = ?", trsnId, rslt.blkchnDvCd)
		txUpd = txUpd.Where("wlt.wlt_reg_seq = ?", wltRegSeq)
		txUpd = txUpd.Where("coin_wlt.wlt_reg_seq = ?", wltTrscInfo.CoinWltRegSeq)
		txUpd = txUpd.Where("biz.wlt_addr = ?", bizWltAddr)
		txUpd = txUpd.Updates(updStr)
		if txUpd.Error != nil {
			tx.Rollback()
			return txUpd.Error
		} else if txUpd.RowsAffected != 4 {
			tx.Rollback()
			return errors.New("failed to update")
		}
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		return tx.Error
	}

	tx = nil

	return nil
}

func updateNftTrsnRslt(w *batch.Work, ctx context.Context, trsnId, nftCrdRegId string, rslt *trsnInfo) (err error) {
	// assume this transaction is withdrawal to an external account
	bizWltAddr := rslt.from.String()

	coinDecimals := coinTknDecimals[blkchnCoinCd[rslt.blkchnDvCd]]

	// get coin balance
	coinBal, errBal := bachCoinBalance(w, ctx, rslt.blkchnDvCd, bizWltAddr, nil)
	if errBal != nil {
		return errBal
	}

	// update string for all tables
	updTrscStr := map[string]interface{}{
		"trsc.trsc_comm_coin_qnt": decimal.NewFromBigInt(rslt.fee, -coinDecimals),
		"trsc.trsc_cpldt":         rslt.timestamp,
		"nft.modifr":              "",
		"nft.moddt":               gorm.Expr("now()"),
		"biz.hold_coin_qnt":       decimal.NewFromBigInt(coinBal, -coinDecimals),
		"biz.modifr":              "",
		"biz.moddt":               gorm.Expr("now()"),
	}

	db := w.MustGet("db").(*gorm.DB)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			if tx != nil {
				tx.Rollback()
			}
			err = errors.New("panic recovered")
		}
	}()

	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		updTrscStr["trsc.nft_trsc_st_cd"] = "NF00700008" // 소유권이전완료

		updTrscStr["nft.nft_crd_st_cd"] = "NF00300012" // 출금완료
		updTrscStr["nft.cur_ownr_mmb_reg_id"] = ""
	} else {
		updTrscStr["trsc.nft_trsc_st_cd"] = "NF00700012" // 소유권이전실패

		updTrscStr["nft.nft_crd_st_cd"] = "NF00300004" // 보유중
	}

	txUpdTrsc := tx.Table("nft_crd_trsc_info trsc, nft_crd nft, biz_wlt biz")
	txUpdTrsc = txUpdTrsc.Where("trsc.pch_trsn_id = ? AND trsc.trsc_blkchn_dv_cd = ? AND trsc.nft_trsc_st_cd = 'NF00700007'", trsnId, rslt.blkchnDvCd) // NF00700007: 소유권이전중
	txUpdTrsc = txUpdTrsc.Where("nft.nft_crd_reg_id = ? AND nft.nft_crd_st_cd = 'NF00300011'", nftCrdRegId)                                            // NF00300011: 출금중
	txUpdTrsc = txUpdTrsc.Where("biz.wlt_addr = ?", bizWltAddr)
	txUpdTrsc = txUpdTrsc.Updates(updTrscStr)
	if txUpdTrsc.Error != nil {
		tx.Rollback()
		return txUpdTrsc.Error
	} else if txUpdTrsc.RowsAffected != 3 {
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

func updateCartNftTrsnRslt(w *batch.Work, ctx context.Context, trsnId, nftCrdRegId string, rslt *trsnInfo) (err error) {
	// assume this transaction is withdrawal to an external account
	bizWltAddr := rslt.from.String()

	coinDecimals := coinTknDecimals[blkchnCoinCd[rslt.blkchnDvCd]]

	// get coin balance
	coinBal, errBal := bachCoinBalance(w, ctx, rslt.blkchnDvCd, bizWltAddr, nil)
	if errBal != nil {
		return errBal
	}

	// update string for all tables
	updTrscStr := map[string]interface{}{
		"trsc.trsc_comm_coin_qnt": decimal.NewFromBigInt(rslt.fee, -coinDecimals),
		"trsc.trsc_cpldt":         rslt.timestamp,
		"nft.modifr":              "",
		"nft.moddt":               gorm.Expr("now()"),
		"biz.hold_coin_qnt":       decimal.NewFromBigInt(coinBal, -coinDecimals),
		"biz.modifr":              "",
		"biz.moddt":               gorm.Expr("now()"),
	}

	db := w.MustGet("db").(*gorm.DB)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			if tx != nil {
				tx.Rollback()
			}
			err = errors.New("panic recovered")
		}
	}()

	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		updTrscStr["trsc.nft_trsc_st_cd"] = "NF00700008" // 소유권이전완료

		updTrscStr["nft.cart_nft_st_cd"] = "NF00300012" // 출금완료
		updTrscStr["nft.cur_ownr_mmb_reg_id"] = ""
	} else {
		updTrscStr["trsc.nft_trsc_st_cd"] = "NF00700012" // 소유권이전실패

		updTrscStr["nft.cart_nft_st_cd"] = "NF00300004" // 보유중
	}

	txUpdTrsc := tx.Table("cart_nft_trsc_info trsc, cart_nft nft, biz_wlt biz")
	txUpdTrsc = txUpdTrsc.Where("trsc.pch_trsn_id = ? AND trsc.trsc_blkchn_dv_cd = ? AND trsc.nft_trsc_st_cd = 'NF00700007'", trsnId, rslt.blkchnDvCd) // NF00700007: 소유권이전중
	txUpdTrsc = txUpdTrsc.Where("nft.cart_nft_reg_id = ? AND nft.cart_nft_st_cd = 'NF00300011'", nftCrdRegId)                                          // NF00300011: 출금중
	txUpdTrsc = txUpdTrsc.Where("biz.wlt_addr = ?", bizWltAddr)
	txUpdTrsc = txUpdTrsc.Updates(updTrscStr)
	if txUpdTrsc.Error != nil {
		tx.Rollback()
		return txUpdTrsc.Error
	} else if txUpdTrsc.RowsAffected != 3 {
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

func updateNftMintRslt(w *batch.Work, ctx context.Context, trsnId, nftCrdRegId string, rslt *trsnInfo) (err error) {
	bizWltAddr := rslt.from.String()

	coinDecimals := coinTknDecimals[blkchnCoinCd[rslt.blkchnDvCd]]

	// get coin balance
	coinBal, errBal := bachCoinBalance(w, ctx, rslt.blkchnDvCd, bizWltAddr, nil)
	if errBal != nil {
		return errBal
	}

	updTrscStr := map[string]interface{}{
		"biz.hold_coin_qnt": decimal.NewFromBigInt(coinBal, -coinDecimals),
		"biz.modifr":        "",
		"biz.moddt":         gorm.Expr("now()"),
	}

	db := w.MustGet("db").(*gorm.DB)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			if tx != nil {
				tx.Rollback()
			}
			err = errors.New("panic recovered")
		}
	}()

	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		updTrscStr["nft.nft_tkn_id"] = rslt.nftTknId.Int64()
		updTrscStr["nft.nft_crd_st_cd"] = "NF00300009"
	} else {
		updTrscStr["nft.nft_crd_st_cd"] = "NF00300010"

		txDel := tx.Delete(&dbmlmafianft.NftCrdImg{NftCrdRegId: nftCrdRegId})
		if txDel.Error != nil {
			tx.Rollback()
			return txDel.Error
		} else if txDel.RowsAffected < 1 {
			// need admin alarm
			utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "updateNftMintRslt-->txDel", "failed to delete nft_crd_img")
		}
	}

	txUpdNft := tx.Table("nft_crd nft, biz_wlt biz")
	txUpdNft = txUpdNft.Where("nft.nft_crd_reg_id = ? AND nft.trsn_id = ? AND nft.nft_crd_st_cd = 'NF00300008'", nftCrdRegId, trsnId)
	txUpdNft = txUpdNft.Where("biz.wlt_addr = ?", bizWltAddr)
	txUpdNft = txUpdNft.Updates(updTrscStr)
	if txUpdNft.Error != nil {
		tx.Rollback()
		return txUpdNft.Error
	} else if txUpdNft.RowsAffected != 2 {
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

func updateCartNftMintRslt(w *batch.Work, ctx context.Context, trsnId, nftCrdRegId string, rslt *trsnInfo) (err error) {
	bizWltAddr := rslt.from.String()

	coinDecimals := coinTknDecimals[blkchnCoinCd[rslt.blkchnDvCd]]

	// get coin balance
	coinBal, errBal := bachCoinBalance(w, ctx, rslt.blkchnDvCd, bizWltAddr, nil)
	if errBal != nil {
		return errBal
	}

	updTrscStr := map[string]interface{}{
		"biz.hold_coin_qnt": decimal.NewFromBigInt(coinBal, -coinDecimals),
		"biz.modifr":        "",
		"biz.moddt":         gorm.Expr("now()"),
	}

	db := w.MustGet("db").(*gorm.DB)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			if tx != nil {
				tx.Rollback()
			}
			err = errors.New("panic recovered")
		}
	}()

	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		updTrscStr["nft.nft_tkn_id"] = rslt.nftTknId.Int64()
		updTrscStr["nft.cart_nft_st_cd"] = "NF00300009"
	} else {
		updTrscStr["nft.cart_nft_st_cd"] = "NF00300010"

		txDel := tx.Delete(&dbmlmafiacart.CartNftImg{CartNftRegId: nftCrdRegId})
		if txDel.Error != nil {
			tx.Rollback()
			return txDel.Error
		} else if txDel.RowsAffected < 1 {
			// need admin alarm
			utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "updateCartNftMintRslt-->txDel", "failed to delete cart_nft_img")
		}
	}

	txUpdNft := tx.Table("cart_nft nft, biz_wlt biz")
	txUpdNft = txUpdNft.Where("nft.cart_nft_reg_id = ? AND nft.trsn_id = ? AND nft.cart_nft_st_cd = 'NF00300008'", nftCrdRegId, trsnId)
	txUpdNft = txUpdNft.Where("biz.wlt_addr = ?", bizWltAddr)
	txUpdNft = txUpdNft.Updates(updTrscStr)
	if txUpdNft.Error != nil {
		tx.Rollback()
		return txUpdNft.Error
	} else if txUpdNft.RowsAffected != 2 {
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

func updateNftBurnRslt(w *batch.Work, ctx context.Context, trsnId, nftCrdRegId string, rslt *trsnInfo) (err error) {
	bizWltAddr := rslt.from.String()

	coinDecimals := coinTknDecimals[blkchnCoinCd[rslt.blkchnDvCd]]

	// get coin balance
	coinBal, errBal := bachCoinBalance(w, ctx, rslt.blkchnDvCd, bizWltAddr, nil)
	if errBal != nil {
		return errBal
	}

	updTrscStr := map[string]interface{}{
		"nft.modifr":              "",
		"nft.moddt":               gorm.Expr("now()"),
		"trsc.trsc_comm_coin_qnt": decimal.NewFromBigInt(rslt.fee, -coinDecimals),
		"trsc.trsc_cpldt":         rslt.timestamp,
		"biz.hold_coin_qnt":       decimal.NewFromBigInt(coinBal, -coinDecimals),
		"biz.modifr":              "",
		"biz.moddt":               gorm.Expr("now()"),
	}

	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		updTrscStr["nft.nft_crd_st_cd"] = "NF00300014"
		updTrscStr["nft.cur_ownr_mmb_reg_id"] = ""
		updTrscStr["trsc.nft_trsc_st_cd"] = "NF00700009"
	} else {
		updTrscStr["nft.nft_crd_st_cd"] = "NF00300004"
		updTrscStr["trsc.nft_trsc_st_cd"] = "NF00700011"
	}

	db := w.MustGet("db").(*gorm.DB)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			if tx != nil {
				tx.Rollback()
			}
			err = errors.New("panic recovered")
		}
	}()

	txUpdTrsc := tx.Table("nft_crd_trsc_info trsc, nft_crd nft, biz_wlt biz")
	txUpdTrsc = txUpdTrsc.Where("trsc.pch_trsn_id = ? AND trsc.nft_trsc_st_cd = 'NF00700010' AND trsc.trsc_blkchn_dv_cd = ?", trsnId, rslt.blkchnDvCd)
	txUpdTrsc = txUpdTrsc.Where("nft.nft_crd_reg_id = ? AND nft.nft_crd_st_cd = 'NF00300013'", nftCrdRegId)
	txUpdTrsc = txUpdTrsc.Where("biz.wlt_addr = ?", bizWltAddr)
	txUpdTrsc = txUpdTrsc.Updates(updTrscStr)
	if txUpdTrsc.Error != nil {
		tx.Rollback()
		return txUpdTrsc.Error
	} else if txUpdTrsc.RowsAffected != 3 {
		tx.Rollback()
		return txUpdTrsc.Error
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		return tx.Error
	}

	tx = nil

	return nil
}

func updateCartNftBurnRslt(w *batch.Work, ctx context.Context, trsnId, nftCrdRegId string, rslt *trsnInfo) (err error) {
	bizWltAddr := rslt.from.String()

	coinDecimals := coinTknDecimals[blkchnCoinCd[rslt.blkchnDvCd]]

	// get coin balance
	coinBal, errBal := bachCoinBalance(w, ctx, rslt.blkchnDvCd, bizWltAddr, nil)
	if errBal != nil {
		return errBal
	}

	updTrscStr := map[string]interface{}{
		"nft.modifr":              "",
		"nft.moddt":               gorm.Expr("now()"),
		"trsc.trsc_comm_coin_qnt": decimal.NewFromBigInt(rslt.fee, -coinDecimals),
		"trsc.trsc_cpldt":         rslt.timestamp,
		"biz.hold_coin_qnt":       decimal.NewFromBigInt(coinBal, -coinDecimals),
		"biz.modifr":              "",
		"biz.moddt":               gorm.Expr("now()"),
	}

	if strings.Compare(rslt.trmsStCd, trmsStCdSuc) == 0 {
		updTrscStr["nft.cart_nft_st_cd"] = "NF00300014"
		updTrscStr["nft.cur_ownr_mmb_reg_id"] = ""
		updTrscStr["trsc.nft_trsc_st_cd"] = "NF00700009"
	} else {
		updTrscStr["nft.cart_nft_st_cd"] = "NF00300004"
		updTrscStr["trsc.nft_trsc_st_cd"] = "NF00700011"
	}

	db := w.MustGet("db").(*gorm.DB)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			if tx != nil {
				tx.Rollback()
			}
			err = errors.New("panic recovered")
		}
	}()

	txUpdTrsc := tx.Table("cart_nft_trsc_info trsc, cart_nft nft, biz_wlt biz")
	txUpdTrsc = txUpdTrsc.Where("trsc.pch_trsn_id = ? AND trsc.nft_trsc_st_cd = 'NF00700010' AND trsc.trsc_blkchn_dv_cd = ?", trsnId, rslt.blkchnDvCd)
	txUpdTrsc = txUpdTrsc.Where("nft.cart_nft_reg_id = ? AND nft.cart_nft_st_cd = 'NF00300013'", nftCrdRegId)
	txUpdTrsc = txUpdTrsc.Where("biz.wlt_addr = ?", bizWltAddr)
	txUpdTrsc = txUpdTrsc.Updates(updTrscStr)
	if txUpdTrsc.Error != nil {
		tx.Rollback()
		return txUpdTrsc.Error
	} else if txUpdTrsc.RowsAffected != 3 {
		tx.Rollback()
		return txUpdTrsc.Error
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		return tx.Error
	}

	tx = nil

	return nil
}

func klaytnParseReceipt(method uint32, receipt *klaytnsdkbmlcommon.ReceiptNew, smctrtCd string) (parsedFrom *blkchnAddr, parsedTo *blkchnAddr, parsedId *big.Int, parsedAmount *big.Int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("panic recovered")
		}
	}()

	switch method {
	case 0x6112e8ac: // mint(0x6112e8ac)
		eventArgs, err2 := klaytnFindEventFromReceipt(receipt, smctrtCd, "TransferSingle")
		if err2 != nil {
			return parsedFrom, parsedTo, parsedId, parsedAmount, err2
		}

		parsedFrom = new(blkchnAddr)
		parsedFrom.SetBytes(eventArgs["operator"].(ethcommon.Hash).Bytes()) // 'from' in mint function should be 0... assigning operator address to 'from' (operator should be biz wallet address)
		parsedTo = new(blkchnAddr)
		parsedTo.SetBytes(eventArgs["to"].(ethcommon.Hash).Bytes())
		parsedId = eventArgs["id"].(*big.Int)
		parsedAmount = eventArgs["value"].(*big.Int)

		return
	}

	return
}

func klaytnFindEventFromReceipt(receipt *klaytnsdkbmlcommon.ReceiptNew, smctrtCd string, name2Find string) (map[string]interface{}, error) {
	abiMap := klaytnsdkservice.GetAbiMap()
	if abiMap == nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnFindEventFromReceipt", "failed to get AbiMap")
		return nil, errors.New("failed to get abiMap")
	}

	abi, exist := abiMap[smctrtCd]
	if !exist {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnFindEventFromReceipt", "failed to get abi with smctrtCd:"+smctrtCd)
		return nil, errors.New("unknown abi with smart contract code:" + smctrtCd)
	}

	parsedAbi, abiErr := klaytnsdkutility.GetParsedAbi(abi)
	if abiErr != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnFindEventFromReceipt", "failed to get parsed abi")
		return nil, errors.New("failed to parse abi")
	}

	for _, log := range receipt.Logs {
		event, err := parsedAbi.EventByID(ethcommon.BytesToHash(log.Topics[0].Bytes()))
		if err == nil && strings.Compare(event.Name, name2Find) == 0 {
			dataList, err := parsedAbi.Unpack(event.Name, log.Data)
			if err != nil {
				utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnFindEventFromReceipt-->Unpack", "failed to unpack:", abiErr)
				return nil, errors.New("failed to unpack data list")
			}

			eventArgs := make(map[string]interface{})
			topicIndex := 1
			dataIndex := 0

			for _, input := range event.Inputs {
				if input.Indexed {
					eventArgs[input.Name] = log.Topics[topicIndex]
					topicIndex++
				} else {
					eventArgs[input.Name] = dataList[dataIndex]
					dataIndex++
				}
			}

			return eventArgs, nil
		}
	}

	return nil, errors.New("failed to find '" + name2Find + "' event")
}

func delRedisKey(key string) error {
	rClient := utility.RedisInit()
	if rClient == nil {
		return errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	return rClient.DelKey(key)
}
