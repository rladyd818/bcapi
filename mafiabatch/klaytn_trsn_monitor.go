package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"math/big"
	"math/rand"
	"sync"
	"time"
)

const klaytnMoniPeriod = 10 * time.Second
const klaytnMoniLongTermPeriod = 15 // in minutes
const klaytnMoniMaxRoutineNum = 64
const klaytnMoniRedisKey string = "BAT_KlaytnNodeSyncInfo"
const klaytnRedisKeyPrefix = "K0x"
const klaytnRedisKeyPrefixLen = len(klaytnRedisKeyPrefix)
const klaytnPendingRedisKeyPrefix = "PendK0x"
const klaytnPendingRedisKeyPrefixLen = len(klaytnPendingRedisKeyPrefix)
const klaytnRetryNum = 3
const klaytnRetryPeriod = 3 * time.Second

const (
	status_Processing = iota
	status_Success
	status_Fail
	status_NotFound
	status_Pending
	status_Err
	status_Waiting
)

type trackResult struct {
	trsnNum   int
	from      []*common.Address
	to        []*common.Address
	value     []*big.Int
	smctrt    string
	coinTkn   string
	trmsDv    string
	fee       *big.Int
	timestamp time.Time
}

type trsnItem struct {
	trsnId    string
	status    int
	nextTm    time.Time
	isPending bool
}

type klaytnTrsnMoniCtx struct {
	cumErrNum   uint8
	trsnList    []*trsnItem
	pendingList []*trsnItem
	mu          sync.Mutex
}

type klaytnMoniInfo struct {
	Time      time.Time `json:"time"`
	CumErrNum uint8     `json:"cum_err_num"`
}

func SetWork4KlaytnTrsnMoni(b *batch.Batch, tag string) (w *batch.Work, err error) {
	arg := klaytnTrsnMoniCtx{trsnList: make([]*trsnItem, 0, 2*klaytnMoniMaxRoutineNum), pendingList: make([]*trsnItem, 0, klaytnMoniMaxRoutineNum)}

	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnTrsnMoni", "PANIC...", r)
			*err = errors.New("panic recovered... which probably happened during initializing redis")
		}
	}(&err)

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	newKeys, err := rClient.Keys(klaytnPendingRedisKeyPrefix + "*") // adding * as wildcard
	if err != nil {
		return nil, err
	}

	now := time.Now()
	for _, key := range newKeys {
		newItem := trsnItem{key, status_Waiting, now.Add((time.Duration)((klaytnMoniLongTermPeriod/2)+(rand.Int()%klaytnMoniLongTermPeriod)) * time.Minute), true}
		arg.pendingList = append(arg.pendingList, &newItem)
	}

	w, err = b.NewPeriodicWork(klaytnMoniPeriod, klaytnTrsnMoniPeriodicFunc, klaytnTrsnMoniListFunc, klaytnMoniMaxRoutineNum, tag)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnTrsnMoni->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&arg)

	return w, nil
}

func klaytnTrsnMoniListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "PANIC...", r)
			*err = errors.New("panic recovered... which probably happened during initializing redis")
		}
	}(&err)

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	workCtx := w.GetArg().(*klaytnTrsnMoniCtx)
	now := time.Now()

	workCtx.mu.Lock()
	for idx := len(workCtx.trsnList) - 1; idx >= 0; idx-- {
		status := workCtx.trsnList[idx].status
		if status == status_Processing {
			// nothing can do... but wait more
		} else if status == status_Success || status == status_Fail {
			// DONE!!
			if rErr := rClient.DelKey(workCtx.trsnList[idx].trsnId); rErr == nil {
				workCtx.trsnList = append(workCtx.trsnList[0:idx], workCtx.trsnList[idx+1:]...)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to delete redis key:"+workCtx.trsnList[idx].trsnId)
			}
		} else if status == status_NotFound {
			// for "not found" case, just delete it with log... probably wrong key
			if rErr := rClient.DelKey(workCtx.trsnList[idx].trsnId); rErr == nil {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to find transaction info with ID:"+workCtx.trsnList[idx].trsnId, "Please check the this ID manually.")
				workCtx.trsnList = append(workCtx.trsnList[0:idx], workCtx.trsnList[idx+1:]...)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to delete redis key:"+workCtx.trsnList[idx].trsnId)
			}
		} else if status == status_Pending {
			// change redis key...
			newKey := klaytnPendingRedisKeyPrefix + workCtx.trsnList[idx].trsnId[klaytnRedisKeyPrefixLen:]
			if rErr := rClient.Rename(workCtx.trsnList[idx].trsnId, newKey); rErr == nil {
				// replace the transaction info with newKey, nextTime, status for retrial, and insert the transaction into pendingList
				workCtx.trsnList[idx].trsnId = newKey
				workCtx.trsnList[idx].isPending = true
				workCtx.trsnList[idx].status = status_Waiting
				workCtx.trsnList[idx].nextTm = now.Add((time.Duration)((klaytnMoniLongTermPeriod/2)+(rand.Int()%klaytnMoniLongTermPeriod)) * time.Minute)
				workCtx.pendingList = append(workCtx.pendingList, workCtx.trsnList[idx])

				// then, remove the transaction from the tranList
				workCtx.trsnList = append(workCtx.trsnList[0:idx], workCtx.trsnList[idx+1:]...)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to rename redis key:"+workCtx.trsnList[idx].trsnId)
			}
		} else if status == status_Err {
			// remove it from the key list. so, let batch/work retry it
			workCtx.trsnList = append(workCtx.trsnList[0:idx], workCtx.trsnList[idx+1:]...)
		}
	}

	for idx := len(workCtx.pendingList) - 1; idx >= 0; idx-- {
		status := workCtx.pendingList[idx].status
		if status == status_Processing || status == status_Waiting {
			// nothing can do... but wait more
		} else if status == status_Success || status == status_Fail {
			// DONE!!
			if rErr := rClient.DelKey(workCtx.pendingList[idx].trsnId); rErr == nil {
				workCtx.pendingList = append(workCtx.pendingList[0:idx], workCtx.pendingList[idx+1:]...)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to delete redis key:"+workCtx.pendingList[idx].trsnId)
			}
		} else if status == status_NotFound {
			// for "not found" case, just delete it with log... probably wrong key
			if rErr := rClient.DelKey(workCtx.pendingList[idx].trsnId); rErr == nil {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to find transaction info with ID:"+workCtx.pendingList[idx].trsnId, "Please check the this ID manually.")
				workCtx.pendingList = append(workCtx.pendingList[0:idx], workCtx.pendingList[idx+1:]...)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to delete redis key:"+workCtx.pendingList[idx].trsnId)
			}
		} else if status == status_Pending || status == status_Err {
			workCtx.pendingList[idx].status = status_Waiting
			workCtx.pendingList[idx].nextTm = now.Add((time.Duration)(klaytnMoniLongTermPeriod) * time.Minute)
		}
	}
	workCtx.mu.Unlock()

	if availNum < 1 {
		utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTrsnMoniListFunc", "availNum is zero... too many requests or BC node is abnormal")
		return nil, nil
	}

	newKeys, err := rClient.Keys(klaytnRedisKeyPrefix + "*") // adding * as wildcard
	if err != nil {
		return nil, err
	}

	if len(newKeys) > 2*klaytnMoniMaxRoutineNum {
		utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTrsnMoniListFunc", "System is slow or many pending transaction occurred. Current monitoring transaction number is", len(newKeys))
	}

	argList = make([]interface{}, 0, availNum) // max arguments num should be equal or less than with availNum

	workCtx.mu.Lock()
	for _, key := range newKeys {
		if findTrsnId(key, workCtx.trsnList) == -1 {
			newItem := trsnItem{status: status_Processing, trsnId: key, isPending: false}
			workCtx.trsnList = append(workCtx.trsnList, &newItem)
			argList = append(argList, &newItem)
			if len(argList) >= availNum {
				break
			}
		}
	}

	for idx := 0; idx < len(workCtx.pendingList) && len(argList) < availNum; idx++ {
		if workCtx.pendingList[idx].status == status_Waiting && workCtx.pendingList[idx].nextTm.Before(now) {
			workCtx.pendingList[idx].status = status_Processing
			argList = append(argList, workCtx.pendingList[idx])
		}
	}
	workCtx.mu.Unlock()

	info := klaytnMoniInfo{time.Now(), workCtx.cumErrNum}
	rErr := rClient.SetKey(klaytnMoniRedisKey, &info, 0)
	if rErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniTimerFunc->SetKey", rErr)
	}

	return argList, err
}

func klaytnTrsnMoniPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) error {
	client := w.MustGet("klaytn").(web3.Client)
	trsn := arg.(*trsnItem)

	var status int
	var result *trackResult
	var err error
	var trsnId string
	var trialNum int
	var trmsSt string

	if trsn.isPending {
		trsnId = trsn.trsnId[klaytnPendingRedisKeyPrefixLen:]
		trialNum = 1
	} else {
		trsnId = trsn.trsnId[klaytnRedisKeyPrefixLen:]
		trialNum = klaytnRetryNum
	}

retryLoop:
	for trial := 1; trial <= trialNum; trial++ {
		status, result, err = klaytnTrackTxStatus(ctx, client, trsnId)
		switch status {
		case status_Success:
			trmsSt = trmsSt_Done
			break retryLoop

		case status_Fail:
			trmsSt = trmsSt_Fail
			break retryLoop

		default:
			if trial < trialNum {
				time.Sleep(time.Duration(trial) * klaytnRetryPeriod)
			}
		}
	}

	if status == status_Success || status == status_Fail {
		var fromRegId, toRegId, fromHex, toHex string

		for idx := 0; idx < result.trsnNum; idx++ {
			if result.from[idx] != nil {
				_, fromRegId = haveKlaytnAccount((*blkchnAddr)(result.from[idx]))
				fromHex = result.from[idx].Hex()[2:]
			}

			if result.to[idx] != nil {
				_, toRegId = haveKlaytnAccount((*blkchnAddr)(result.to[idx]))
				toHex = result.to[idx].Hex()[2:]
			}

			err = insertTxInfo(w, blkchn_Klaytn, result.coinTkn, result.trmsDv, trmsSt, fromRegId, fromHex, toRegId, toHex, result.smctrt, result.value[idx], result.fee, common.HexToHash(trsnId), result.timestamp, false)
			if err != nil {
				status = status_Err
			}
		}
	}

	workCtx := w.GetArg().(*klaytnTrsnMoniCtx)

	workCtx.mu.Lock()
	trsn.status = status
	workCtx.mu.Unlock()

	return err
}

func klaytnTrackTxStatus(ctx context.Context, client web3.Client, trsnId string) (status int, result *trackResult, err error) {
	txHash := common.HexToHash(trsnId)
	tx, err := client.GetTransactionByHash(ctx, txHash)
	if err == nil {
		if tx == nil {
			return status_Err, nil, errors.New("tx info is nil without error")
		}

		if tx.BlockNumber == nil {
			return status_Pending, nil, nil
		} else {
			block, err := klaytnsdkservice.GetBlockByNumber(client, tx.BlockNumber.Uint64(), false, ctx)
			if err != nil {
				return status_Pending, nil, nil
			}

			receipt, err := klaytnsdkservice.GetTransactionReceipt(client, trsnId, ctx)
			if err == nil {
				fee := new(big.Int).Mul(tx.GasPrice, new(big.Int).SetUint64(receipt.GasUsed))

				if tx.To == nil {
					// smart contract creation

					result = newTrackResult(1)
					result.from[0] = &receipt.From
					result.to[0] = nil
					result.value[0] = big.NewInt(0)
					result.smctrt = receipt.ContractAddress.Hex()[2:]
				} else {
					if len(tx.Input) > 0 {
						// smart contract
						internalTxNum := 1

						result = newTrackResult(internalTxNum)
						result.smctrt = receipt.To.Hex()[2:]

						isKnownSmctrt, smctrtCd := haveKlaytnSmctrt((*blkchnAddr)(receipt.To))
						if isKnownSmctrt {
							if smctrtCd == smctrt_ERC20 {
								result.coinTkn = coinTkn_Mafi
								result.trmsDv = trmsDv_ERC20
							} else if smctrtCd == smctrt_ERC20 {
								result.coinTkn = coinTkn_Mafi
								result.trmsDv = trmsDv_ERC20
							} else if smctrtCd == smctrt_ERC1155 {
								result.coinTkn = coinTkn_Mafi
								result.trmsDv = trmsDv_ERC20
							}
						}

						for idx := 0; idx < internalTxNum; idx++ {
							result.from[0] = &receipt.From
							//result.to[0] =
							//result.value[0] =
						}

					} else {
						result = newTrackResult(1)
						result.from[0] = &receipt.From
						result.to[0] = receipt.To
						result.value[0] = tx.Value
						result.coinTkn = coinTkn_Klaytn
						result.trmsDv = trmsDv_Coin
					}
				}

				result.fee = fee
				result.timestamp = block.Timestamp

				if receipt.Status > 0 {
					return status_Success, result, nil
				} else {
					return status_Fail, result, nil
				}
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrackTxStatus->GetTransactionReceipt", "TX:0x"+trsnId, "- Failed to get receipt. ERR:"+err.Error())
				return status_Pending, nil, err // returning pending status
			}
		}
	} else {
		if err == web3.NotFoundErr {
			return status_NotFound, nil, nil
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTrackTxStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Failed to get transaction. ERR:"+err.Error())
			return status_Err, nil, err
		}
	}
}

func findTrsnId(key string, list []*trsnItem) int {
	for idx, rtn := range list {
		if key == rtn.trsnId {
			return idx
		}
	}
	return -1
}

func newTrackResult(trsnNum int) *trackResult {
	result := trackResult{}
	result.trsnNum = trsnNum
	result.from = make([]*common.Address, trsnNum)
	result.to = make([]*common.Address, trsnNum)
	result.value = make([]*big.Int, trsnNum)
	return &result
}
