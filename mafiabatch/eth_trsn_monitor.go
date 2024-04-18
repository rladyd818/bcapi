package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/go-redis/redis"
	"math/big"
	"strings"
	"sync"
	"time"
)

const ethMoniPeriod = 1 * time.Second
const ethMoniCyc4Redis = uint(5 * time.Second / ethMoniPeriod) // 5 seconds
const ethSafeBlkBufTm = ethSafeBlkBufNum * 12 * time.Second    // ethSafeBlkBufNum * 12 sec
const ethMoniMaxRoutineNum = 64

const ethMoniRedisKeyPrefix = "E0x"
const ethMoniRedisKeyPrefixLen = len(ethMoniRedisKeyPrefix)

const ethRetryTime1 = 5 * time.Second
const ethRetryTime2 = 30 * time.Second
const ethRetryTime3 = 5 * time.Minute
const ethRetryTime4 = 30 * time.Minute
const ethTrialMax1 = 6                 // 5sec x 6 = 30sec
const ethTrialMax2 = ethTrialMax1 + 9  // 30sec + (30sec x 9) = 30sec + 270sec = 300sec = 5min
const ethTrialMax3 = ethTrialMax2 + 11 // 5min + (5min x 11) = 5min + 55min = 1hour
const ethTrialMax4 = ethTrialMax3 + 46 // 1hour + (30min x 46) = 1hour + 23hour = 1day

const ethTrialMax4NotFound = ethTrialMax3
const ethTrialMax = ethTrialMax4

type ethTrsnMoniCtx struct {
	trsnList  []interface{}
	mu        sync.Mutex
	account   *blkchnAccountInfo
	cycCnt    uint
	cumErrNum uint
}

func setWork4EthTrsnMoni(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	_ = bachExecCd
	_ = workArg

	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthTrsnMoni", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	account := getBlkchnAccountInfo(blkchnDvCdEth)
	if account == nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthTrsnMoni->getBlkchnAccountInfo", "failed to get account info handler")
		return nil, errors.New("failed to get account info handler")
	}

	workCtx := ethTrsnMoniCtx{trsnList: make([]interface{}, 0, 2*ethMoniMaxRoutineNum), account: account}

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	// recovery from unexpected stop/crash (if happened) - load tracking status keys
	trackingKeys, err := rClient.Keys(bachTrackingRedisKeyPrefix + ethMoniRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		if len(trackingKeys) > 0 {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "setWork4EthTrsnMoni", "Found", len(trackingKeys), "redis key(s) to recover")

			firstTm := time.Now().Add(3 * time.Second) // 재시작 경우 초기 병목현상을 줄이기 위하여 3초 시간 지연
			for _, trackingKey := range trackingKeys {
				newTrsn := trsnMoniItem{
					key:    trackingKey[bachTrackingRedisKeyPrefixLen:],
					trsnId: trackingKey[bachTrackingRedisKeyPrefixLen+ethMoniRedisKeyPrefixLen:],
					step:   moniStateTrack,
					nextTm: firstTm,
				}
				err = rClient.GetKey(trackingKey, &newTrsn.value)
				if err != nil {
					return nil, err
				}
				workCtx.trsnList = append(workCtx.trsnList, &newTrsn)
				utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthTrsnMoni", "recovering... loaded previous tracking transaction key: "+newTrsn.key)
			}
		}
	} else {
		return nil, err
	}

	w, err = b.NewPeriodicWork(ethMoniPeriod, ethTrsnMoniPeriodicFunc, ethTrsnMoniListFunc, ethMoniMaxRoutineNum, workName, true)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthTrsnMoni->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func ethTrsnMoniListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	workCtx := w.GetArg().(*ethTrsnMoniCtx)

	defer func() {
		if r := recover(); r != nil {
			if len(argList) > 0 {
				workCtx.mu.Lock()
				workCtx.trsnList = append(workCtx.trsnList, argList...)
				workCtx.mu.Unlock()
				argList = nil
			}

			utility.PrintLog(nil, bcncommon.SystemLogError, "ethTrsnMoniListFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	if availNum <= 0 {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethTrsnMoniListFunc", "availNum is zero... BC-Node or DB is abnormal? Or, network is slow?")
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
	if workCtx.cycCnt == ethMoniCyc4Redis {
		workCtx.cycCnt = 0

		workCtx.mu.Lock()
		defer workCtx.mu.Unlock()

		if len(workCtx.trsnList) < ethMoniMaxRoutineNum { // if there is room to add new ethTrsnItem from redis
			rClient := utility.RedisInit()
			if rClient == nil {
				if len(argList) > 0 {
					return argList, nil // ignore redis error because it has to pass argList to batch/work
				} else {
					return nil, errors.New("failed to initialize redis")
				}
			}
			defer rClient.Close()

			keys, rErr := rClient.Keys(ethMoniRedisKeyPrefix + "*") // adding * as wildcard
			if rErr == nil && len(keys) > 0 {
				if len(keys) > 2*ethMoniMaxRoutineNum {
					utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethTrsnMoniListFunc", "System is slow or too many transaction occurred. redis key num:", len(keys))
				}

				firstTm := now.Add(ethSafeBlkBufTm) // 이더리움 "block re-org" 상황을 대비한 초기 지연 추가

				for _, key := range keys {
					newTrsn := trsnMoniItem{step: moniStateTrack, nextTm: firstTm}
					if rErr = rClient.GetKey(key, &newTrsn.value); rErr == nil {
						if testMode == testModeFull {
							if rErr = rClient.Rename(key, bachTrackingRedisKeyPrefix+key); rErr == nil {
								newTrsn.key = key
								newTrsn.trsnId = key[ethMoniRedisKeyPrefixLen:]

								workCtx.trsnList = append(workCtx.trsnList, &newTrsn)
								if len(workCtx.trsnList) >= ethMoniMaxRoutineNum {
									break
								}
							}
						}
					} else if rErr == redis.Nil {
						utility.PrintLog(nil, bcncommon.SystemLogError, "ethTrsnMoniListFunc", "Found a transaction key, but no information in it. key name:", len(keys))
					}
				}
			}
		}
	}

	return argList, err
}

func ethTrsnMoniPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) (err error) {
	workCtx := w.GetArg().(*ethTrsnMoniCtx)
	done := false

	defer func() {
		if !done {
			workCtx.mu.Lock()
			workCtx.trsnList = append(workCtx.trsnList, arg)
			workCtx.mu.Unlock()
		}

		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "ethTrsnMoniPeriodicFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	trsn := arg.(*trsnMoniItem)

	var status int
	var result *trsnInfo

	if trsn.trialCnt < ethTrialMax {
		trsn.trialCnt++
	}

	if trsn.step == moniStateTrack {
		status, result, err = ethTrackTrsnStatus(ctx, w.MustGet("eth").(*ethclient.Client), w.MustGet("eth_signer").(types.Signer), trsn.trsnId, true, workCtx.account)
		if status == statusDone {
			trsn.info = result
			trsn.step = moniStateUpdate
		} else if status == statusNotFound && trsn.trialCnt >= ethTrialMax4NotFound {
			utility.PrintLog(nil, bcncommon.SystemLogError, "ethTrsnMoniPeriodicFunc", "Have failed to find this trsnId for about an hour. Deleting redis key:"+trsn.key)
			trsn.step = moniStateClearOnError
		} else if trsn.trialCnt >= ethTrialMax {
			utility.PrintLog(nil, bcncommon.SystemLogError, "ethTrsnMoniPeriodicFunc", "This transaction have been in pending status for about a day. Deleting redis key:"+trsn.key)
			trsn.step = moniStateClearOnError
		}
	}

	if trsn.step == moniStateUpdate {
		err = updateDBWithTrackResult(w, ctx, trsn.trsnId, trsn.value, trsn.info)
		if err == nil {
			trsn.step = moniStateClear
		} else if trsn.trialCnt >= ethTrialMax {
			utility.PrintLog(nil, bcncommon.SystemLogError, "ethTrsnMoniPeriodicFunc", "Have failed to update DB for a long time. Deleting redis key:"+trsn.key)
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
		if trsn.trialCnt < ethTrialMax1 {
			trsn.nextTm = trsn.nextTm.Add(ethRetryTime1)
		} else if trsn.trialCnt < ethTrialMax2 {
			trsn.nextTm = trsn.nextTm.Add(ethRetryTime2)
		} else if trsn.trialCnt < ethTrialMax3 {
			trsn.nextTm = trsn.nextTm.Add(ethRetryTime3)
		} else {
			trsn.nextTm = trsn.nextTm.Add(ethRetryTime4)
		}
	} else {
		trsn.nextTm = trsn.nextTm.Add(ethRetryTime1)
	}

	return err
}

func ethTrackTrsnStatus(ctx context.Context, client *ethclient.Client, signer types.Signer, trsnId string, need2Parse bool, account *blkchnAccountInfo) (status int, rslt *trsnInfo, err error) {
	txHash := common.HexToHash(trsnId)

	tx, isPending, errTrsn := client.TransactionByHash(ctx, txHash)
	if errTrsn == nil {
		if isPending {
			utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethTrackTrsnStatus->TransactionByHash", "TX:0x"+trsnId, "- Pending")
			return statusPending, nil, nil
		} else if tx == nil {
			utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethTrackTrsnStatus->TransactionByHash", "TX:0x"+trsnId, "- failed to get transaction without error")
			return statusError, nil, errors.New("tx info is nil without error")
		}

		var receipt *types.Receipt
		to := tx.To()
		receipt, err = client.TransactionReceipt(ctx, txHash)
		if err == nil {
			var latestBlkNum uint64
			latestBlkNum, err = client.BlockNumber(ctx)
			if err != nil {
				return statusError, nil, err
			} else if latestBlkNum < (receipt.BlockNumber.Uint64() + ethSafeBlkBufNum) {
				return statusPending, nil, nil
			}

			rslt = &trsnInfo{blkchnDvCd: blkchnDvCdEth}

			from, errTx := types.Sender(signer, tx)
			if errTx != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "ethTrackTrsnStatus->Sender", "FAILED to get 'from' - type:", tx.Type(), "Ignoring... trsnId: 0x"+trsnId)
				return statusError, nil, errTx
			}

			if to == nil { // smart contract creation
				rslt.from = (*blkchnAddr)(&from)
				rslt.to = nil
				rslt.smctrt = (*blkchnAddr)(&receipt.ContractAddress)
				rslt.amount = big.NewInt(0)
			} else {
				if len(tx.Data()) > 0 { // smart contract
					if need2Parse {
						if known, _, _, smctrtCd, coinTknCd, _, _ := account.isKnownSmctrt((*blkchnAddr)(to)); known {
							parsed, method, newFrom, newTo, tknId, newAmount, trsnKindCd, _ := parseSmctrtInput(smctrtCd, tx.Data(), (*blkchnAddr)(&from))
							if parsed == parsingSuc {
								rslt.method = method
								rslt.from = newFrom
								rslt.to = newTo
								rslt.smctrt = (*blkchnAddr)(to)
								rslt.smctrtCd = smctrtCd
								rslt.amount = newAmount
								rslt.nftTknId = tknId
								rslt.coinTknCd = coinTknCd
								rslt.trsnKindCd = trsnKindCd
							} else if parsed == parsingReceipt {
								newFrom, newTo, tknId, newAmount, err = ethParseReceipt(method, receipt, smctrtCd)
								if err == nil {
									rslt.method = method
									rslt.from = newFrom
									rslt.to = newTo
									rslt.smctrt = (*blkchnAddr)(to)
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
					rslt.from = (*blkchnAddr)(&from)
					rslt.to = (*blkchnAddr)(to)
					rslt.smctrt = nil
					rslt.amount = tx.Value()
					rslt.coinTknCd = coinTknCdEth
					rslt.trsnKindCd = trsnKindCdCoin
				}
			}

			var block *types.Block
			block, err = client.BlockByNumber(ctx, receipt.BlockNumber)
			if err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethTrackTrsnStatus->BlockByNumber", "TX:0x"+trsnId, "Failed to get block")
				return statusError, nil, nil
			}

			baseFee := block.BaseFee()
			tip, _ := tx.EffectiveGasTip(baseFee)
			gasPrice := new(big.Int).Add(tip, baseFee)

			rslt.fee = new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(receipt.GasUsed))
			rslt.timestamp = time.Unix(int64(block.Time()), 0)

			if receipt.Status > 0 {
				rslt.trmsStCd = trmsStCdSuc
			} else {
				rslt.trmsStCd = trmsStCdFail
			}

			return statusDone, rslt, nil
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "ethTrackTrsnStatus->GetTransactionReceiptNew", "TX:0x"+trsnId, "- Failed to get receipt. ERR:"+err.Error())
			return statusPending, nil, err // returning pending status
		}
	} else {
		if errTrsn == ethereum.NotFound {
			utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethTrackTrsnStatus->TransactionByHash", "TX:0x"+trsnId, "- Not Found")
			return statusNotFound, nil, errTrsn
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "ethTrackTrsnStatus->TransactionByHash", "TX:0x"+trsnId, "- Failed to get transaction. ERR:"+errTrsn.Error())
			return statusError, nil, errTrsn
		}
	}
}

func ethParseReceipt(method uint32, receipt *types.Receipt, smctrtCd string) (parsedFrom *blkchnAddr, parsedTo *blkchnAddr, parsedId *big.Int, parsedAmount *big.Int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("panic recovered")
		}
	}()

	switch method {
	case 0x6112e8ac: // mint(0x6112e8ac)
		eventArgs, err2 := ethFindEventFromReceipt(receipt, smctrtCd, "TransferSingle")
		if err2 != nil {
			return parsedFrom, parsedTo, parsedId, parsedAmount, err2
		}

		parsedFrom = new(blkchnAddr)
		parsedFrom.SetBytes(eventArgs["operator"].(common.Hash).Bytes()) // 'from' in mint function should be 0... assigning operator address to 'from' (operator should be biz wallet address)
		parsedTo = new(blkchnAddr)
		parsedTo.SetBytes(eventArgs["to"].(common.Hash).Bytes())
		parsedId = eventArgs["id"].(*big.Int)
		parsedAmount = eventArgs["value"].(*big.Int)

		return
	}

	return
}

func ethFindEventFromReceipt(receipt *types.Receipt, smctrtCd string, name2Find string) (map[string]interface{}, error) {
	abiMap := klaytnsdkservice.GetAbiMap()
	if abiMap == nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethFindEventFromReceipt", "failed to get AbiMap")
		return nil, errors.New("failed to get abiMap")
	}

	abi, exist := abiMap[smctrtCd]
	if !exist {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethFindEventFromReceipt", "failed to get abi with smctrtCd:"+smctrtCd)
		return nil, errors.New("unknown abi with smart contract code:" + smctrtCd)
	}

	parsedAbi, abiErr := klaytnsdkutility.GetParsedAbi(abi)
	if abiErr != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethFindEventFromReceipt", "failed to get parsed abi")
		return nil, errors.New("failed to parse abi")
	}

	for _, log := range receipt.Logs {
		event, err := parsedAbi.EventByID(common.BytesToHash(log.Topics[0].Bytes()))
		if err == nil && strings.Compare(event.Name, name2Find) == 0 {
			dataList, err := parsedAbi.Unpack(event.Name, log.Data)
			if err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "ethFindEventFromReceipt-->Unpack", "failed to unpack:", abiErr)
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
