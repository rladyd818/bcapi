package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/utility"
	"context"
	"errors"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
)

const polygonMoniPeriod = 1 * time.Second
const polygonMoniCyc4Redis = 5
const polygonSafeBlkBufTm = polygonSafeBlkBufNum * 2 * time.Second // polygonSafeBlkBufNum * 2 sec
const polygonMoniMaxRoutineNum = 64

const polygonMoniRedisKeyPrefix = "P0x"
const polygonMoniRedisKeyPrefixLen = len(polygonMoniRedisKeyPrefix)

const polygonRetryTime1 = 1 * time.Minute
const polygonRetryTime2 = 2 * time.Minute
const polygonRetryTime3 = 5 * time.Minute
const polygonRetryTime4 = 30 * time.Minute
const polygonTrialMax1 = 10                    // 1min x 10 = 10min
const polygonTrialMax2 = polygonTrialMax1 + 10 // 10min + (2min x 10) = 10min + 20min = 30min
const polygonTrialMax3 = polygonTrialMax2 + 6  // 30min + (5min x 6) = 30min + 30min = 1hour
const polygonTrialMax4 = polygonTrialMax3 + 46 // 1hour + (30min x 46) = 1hour + 23hour = 1day

const polygonTrialMax4NotFound = polygonTrialMax3
const polygonTrialMax = polygonTrialMax4

type trsnMoniCtx struct {
	trsnList  []interface{}
	mu        sync.Mutex
	account   *blkchnAccountInfo
	cycCnt    uint
	cumErrNum uint
}

func setWork4PolygonTrsnMoni(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	_ = bachExecCd
	_ = workArg

	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4PolygonTrsnMoni", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	account := getBlkchnAccountInfo(blkchnDvCdPolygon)
	if account == nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4PolygonTrsnMoni->getBlkchnAccountInfo", "failed to get account info handler")
		return nil, errors.New("failed to get account info handler")
	}

	workCtx := trsnMoniCtx{trsnList: make([]interface{}, 0, 2*polygonMoniMaxRoutineNum), account: account}

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	// recovery from unexpected stop/crash (if happened) - load tracking status keys
	trackingKeys, err := rClient.Keys(bachTrackingRedisKeyPrefix + polygonMoniRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		if len(trackingKeys) > 0 {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "setWork4PolygonTrsnMoni", "Found", len(trackingKeys), "redis key(s) to recover")

			firstTm := time.Now().Add(polygonRetryTime1)
			for _, trackingKey := range trackingKeys {
				newTrsn := trsnMoniItem{
					key:    trackingKey[bachTrackingRedisKeyPrefixLen:],
					trsnId: trackingKey[bachTrackingRedisKeyPrefixLen+polygonMoniRedisKeyPrefixLen:],
					step:   moniStateTrack,
					nextTm: firstTm,
				}
				err = rClient.GetKey(trackingKey, &newTrsn.value)
				if err != nil {
					return nil, err
				}
				workCtx.trsnList = append(workCtx.trsnList, &newTrsn)
				utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4PolygonTrsnMoni", "recovering... loaded previous tracking transaction key: "+newTrsn.key)
			}
		}
	} else {
		return nil, err
	}

	w, err = b.NewPeriodicWork(polygonMoniPeriod, polygonTrsnMoniPeriodicFunc, polygonTrsnMoniListFunc, polygonMoniMaxRoutineNum, workName, true)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4PolygonTrsnMoni->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func polygonTrsnMoniListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	arg := w.GetArg()
	if arg == nil {
		return nil, errors.New("arg is not set yet")
	}
	workCtx := arg.(*trsnMoniCtx)

	defer func() {
		if r := recover(); r != nil {
			if len(argList) > 0 {
				workCtx.mu.Lock()
				workCtx.trsnList = append(workCtx.trsnList, argList...)
				workCtx.mu.Unlock()
				argList = nil
			}

			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonTrsnMoniListFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	if availNum <= 0 {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "polygonTrsnMoniListFunc", "availNum is zero... BC-Node or DB is abnormal? Or, network is slow?")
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
	if workCtx.cycCnt == polygonMoniCyc4Redis {
		workCtx.cycCnt = 0

		if len(argList) < availNum { // if there is room to add new trsnItem from redis
			rClient := utility.RedisInit()
			if rClient == nil {
				if len(argList) > 0 {
					return argList, nil // ignore redis error because it has to pass argList to batch/work
				} else {
					return nil, errors.New("failed to initialize redis")
				}
			}
			defer rClient.Close()

			keys, rErr := rClient.Keys(polygonMoniRedisKeyPrefix + "*") // adding * as wildcard
			if rErr == nil {
				if len(keys) > 2*polygonMoniMaxRoutineNum {
					utility.PrintLog(nil, bcncommon.SystemLogWarn, "polygonTrsnMoniListFunc", "System is slow or too many transaction occurred. redis key num:", len(keys))
				}

				firstTm := now.Add(polygonSafeBlkBufTm) // polygon re-org 상황을 대비한 초기 지연 추가

				for _, key := range keys {
					newTrsn := trsnMoniItem{step: moniStateTrack, nextTm: firstTm}
					if rErr = rClient.GetKey(key, &newTrsn.value); rErr == nil {
						if testMode == testModeFull {
							if rErr = rClient.Rename(key, bachTrackingRedisKeyPrefix+key); rErr == nil {
								newTrsn.key = key
								newTrsn.trsnId = key[polygonMoniRedisKeyPrefixLen:]

								argList = append(argList, &newTrsn)
								if len(argList) >= availNum {
									break
								}
							}
						}
					} else if rErr == redis.Nil {
						utility.PrintLog(nil, bcncommon.SystemLogError, "polygonTrsnMoniListFunc", "Found a transaction key, but no information in it. key name:", len(keys))
					}
				}
			}
		}
	}

	return argList, err
}

func polygonTrsnMoniPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) (err error) {
	workCtx := w.GetArg().(*trsnMoniCtx)
	done := false

	defer func() {
		if !done {
			workCtx.mu.Lock()
			workCtx.trsnList = append(workCtx.trsnList, arg)
			workCtx.mu.Unlock()
		}

		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonTrsnMoniPeriodicFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	trsn := arg.(*trsnMoniItem)

	var status int
	var result *trsnInfo

	if trsn.trialCnt < polygonTrialMax {
		trsn.trialCnt++
	}

	if trsn.step == moniStateTrack {
		status, result, err = polygonTrackTrsnStatus(ctx, w.MustGet("polygon").(web3.Client), trsn.trsnId, true, workCtx.account)
		if status == statusDone {
			trsn.info = result
			trsn.step = moniStateUpdate
		} else if status == statusNotFound && trsn.trialCnt >= polygonTrialMax4NotFound {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonTrsnMoniPeriodicFunc", "Have failed to find this trsnId for about an hour. Deleting redis key:"+trsn.key)
			trsn.step = moniStateClearOnError
		} else if trsn.trialCnt >= polygonTrialMax {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonTrsnMoniPeriodicFunc", "This transaction have been in pending status for about a day. Deleting redis key:"+trsn.key)
			trsn.step = moniStateClearOnError
		}
	}

	if trsn.step == moniStateUpdate {
		err = polygonUpdateDBWithTrackResult(w, ctx, trsn.trsnId, trsn.value, trsn.info)
		if err == nil {
			trsn.step = moniStateClear
		} else if trsn.trialCnt >= polygonTrialMax {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonTrsnMoniPeriodicFunc", "Have failed to update DB for a long time. Deleting redis key:"+trsn.key)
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
		if trsn.trialCnt < polygonTrialMax1 {
			trsn.nextTm = trsn.nextTm.Add(polygonRetryTime1)
		} else if trsn.trialCnt < polygonTrialMax2 {
			trsn.nextTm = trsn.nextTm.Add(polygonRetryTime2)
		} else if trsn.trialCnt < polygonTrialMax3 {
			trsn.nextTm = trsn.nextTm.Add(polygonRetryTime3)
		} else {
			trsn.nextTm = trsn.nextTm.Add(polygonRetryTime4)
		}
	} else {
		trsn.nextTm = trsn.nextTm.Add(polygonRetryTime1)
	}

	return err
}

func polygonTrackTrsnStatus(ctx context.Context, client web3.Client, trsnId string, need2Parse bool, account *blkchnAccountInfo) (status int, rslt *trsnInfo, err error) {
	var block *web3.Block
	var tx *web3.Transaction
	var receipt *web3.Receipt

	tx, err = client.GetTransactionByHash(ctx, common.HexToHash(trsnId))
	if err == nil {
		if tx == nil {
			utility.PrintLog(nil, bcncommon.SystemLogTrace, "polygonTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- failed to get block without error")
			return statusError, nil, errors.New("tx info is nil without error")
		} else if tx.BlockNumber == nil {
			utility.PrintLog(nil, bcncommon.SystemLogTrace, "polygonTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Pending")
			return statusPending, nil, nil
		}

		time.Sleep(5 * time.Millisecond)

		// check block height to avoid block re-org
		block, err = client.GetBlockByNumber(ctx, nil, false)
		if err != nil {
			return statusError, nil, err
		} else if new(big.Int).Sub(block.Number, tx.BlockNumber).Uint64() < polygonSafeBlkBufNum {
			return statusPending, nil, nil
		}

		time.Sleep(5 * time.Millisecond)

		block, err = client.GetBlockByNumber(ctx, tx.BlockNumber, false)
		if err != nil {
			return statusError, nil, err
		}

		time.Sleep(5 * time.Millisecond)

		receipt, err = client.GetTransactionReceipt(ctx, tx.Hash)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonTrackTrsnStatus->GetTransactionReceipt", "TX:0x"+trsnId, "- Failed to get receipt. ERR:"+err.Error())
			return statusError, nil, err
		}

		rslt = &trsnInfo{blkchnDvCd: blkchnDvCdPolygon}

		if tx.To == nil { // smart contract creation
			rslt.from = (*blkchnAddr)(&receipt.From)
			rslt.to = nil
			rslt.smctrt = (*blkchnAddr)(&receipt.ContractAddress)
			rslt.amount = big.NewInt(0)
		} else {
			if len(tx.Input) > 0 { // smart contract
				if need2Parse {
					if known, _, _, smctrtCd, coinTknCd, _, _ := account.isKnownSmctrt((*blkchnAddr)(tx.To)); known {
						if errParse, trsnKindCd, newFrom, newTo, tknId, amount := parsePlfrmSmctrtLog(receipt.Logs); errParse == nil {
							rslt.from = newFrom
							rslt.to = newTo
							rslt.smctrt = (*blkchnAddr)(tx.To)
							rslt.smctrtCd = smctrtCd
							rslt.amount = amount
							rslt.nftTknId = tknId
							rslt.coinTknCd = coinTknCd
							rslt.trsnKindCd = trsnKindCd
						} else {
							return statusError, nil, errParse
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
				rslt.coinTknCd = coinTknCdPolygon
				rslt.trsnKindCd = trsnKindCdCoin
			}
		}

		rslt.fee = new(big.Int).Mul(tx.GasPrice, new(big.Int).SetUint64(receipt.GasUsed))
		rslt.timestamp = block.Timestamp

		if receipt.Status > 0 {
			rslt.trmsStCd = trmsStCdSuc
		} else {
			rslt.trmsStCd = trmsStCdFail
		}

		return statusDone, rslt, nil
	} else {
		if err == web3.NotFoundErr {
			utility.PrintLog(nil, bcncommon.SystemLogTrace, "polygonTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Not Found")
			return statusNotFound, nil, nil
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Failed to get transaction. ERR:"+err.Error())
			return statusError, nil, err
		}
	}
}

func polygonUpdateDBWithTrackResult(w *batch.Work, ctx context.Context, trsnId string, redisVal klaytnsdkbmlcommon.ValuesForBatch, rslt *trsnInfo) error {
	switch rslt.trsnKindCd {
	case trsnKindCdCoin:
		if strings.Compare(redisVal.Function, "coinTransfer") != 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonUpdateDBWithTrackResult", "something wrong... trsnKindCd is 'coin' whereas redis funcName is not 'coinTransfer'")
		}
		return updateCoinTrsnRslt(w, ctx, trsnId, redisVal.WltRegSeq, rslt)

	case trsnKindCdERC20:
		if strings.Compare(redisVal.Function, "transfer") != 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonUpdateDBWithTrackResult", "something wrong... trsnKindCd is 'erc20' whereas redis funcName is not 'transfer'")
		}
		return updateTknTrsnRslt(w, ctx, trsnId, redisVal.WltRegSeq, rslt)

	case trsnKindCdNft:
		if strings.Compare(redisVal.Function, "safeTransferFrom") != 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonUpdateDBWithTrackResult", "something wrong... trsnKindCd is 'nft-transfer' whereas redis funcName is not 'safeTransferFrom'")
		}

		if strings.Compare(rslt.smctrtCd, smctrtCdUnionERC1155) == 0 {
			return updateNftTrsnRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
		} else {
			return updateCartNftTrsnRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
		}

	case trsnKindCdMint:
		if strings.Compare(redisVal.Function, "mint") != 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonUpdateDBWithTrackResult", "something wrong... trsnKindCd is 'nft-mint' whereas redis funcName is not 'mint'")
		}

		if strings.Compare(rslt.smctrtCd, smctrtCdUnionERC1155) == 0 {
			return updateNftMintRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
		} else {
			return updateCartNftMintRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
		}

	case trsnKindCdBurn:
		if strings.Compare(redisVal.Function, "burn") != 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonUpdateDBWithTrackResult", "something wrong... trsnKindCd is 'nft-burn' whereas redis funcName is not 'burn'")
		}

		if strings.Compare(rslt.smctrtCd, smctrtCdUnionERC1155) == 0 {
			return updateNftBurnRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
		} else {
			return updateCartNftBurnRslt(w, ctx, trsnId, redisVal.NftCrdRegId, rslt)
		}
	}

	return errors.New("[FATAL] unknown trsnKindCd. should not be happened")
}
