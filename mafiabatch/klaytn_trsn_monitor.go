package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/batch"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"gorm.io/gorm"
	"math/big"
	"math/rand"
	"sync"
	"time"
)

const klaytnMoniPeriod = 15 * time.Second
const klaytnMoniLongTermPeriodInSec = 15 * 60 // in second
const klaytnMoniRetryNum4NotFound = 4         // 15 min * 4 = 1 hour

const klaytnMoniMaxRoutineNum = 64
const klaytnMoniRedisKey string = "BAT_KlaytnNodeSyncInfo"
const klaytnRedisKeyPrefix = "K0x"
const klaytnRedisKeyPrefixLen = len(klaytnRedisKeyPrefix)
const klaytnTrackingRedisKeyPrefix = "Trk_" + klaytnRedisKeyPrefix
const klaytnTrackingRedisKeyPrefixLen = len(klaytnTrackingRedisKeyPrefix)
const klaytnLongTermRedisKeyPrefix = "Pnd_" + klaytnRedisKeyPrefix
const klaytnLongTermRedisKeyPrefixLen = len(klaytnLongTermRedisKeyPrefix)
const klaytnRetryNum = 3
const klaytnRetryPeriod = 3 * time.Second

const (
	statusWaiting = iota
	statusTracking
	statusClearing
	statusError
	statusDone
	statusPending
	statusNotFound
)

type trackResult struct {
	trsnId    string
	trsnNum   int
	from      []*common.Address
	to        []*common.Address
	value     []*big.Int
	smctrt    string
	coinTkn   string
	trmsDv    string
	trmsSt    string
	fee       *big.Int
	timestamp time.Time
}

type trsnItem struct {
	key           string
	trsnInfo      *trackResult
	status        int
	nextTm        time.Time
	isLongPending bool
	notFoundCount int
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
	workCtx := klaytnTrsnMoniCtx{trsnList: make([]*trsnItem, 0, 2*klaytnMoniMaxRoutineNum), pendingList: make([]*trsnItem, 0, klaytnMoniMaxRoutineNum)}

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

	// recovery from unexpected stop/crash (if happened)
	// 1. load tracking status keys
	keys, err := rClient.Keys(klaytnTrackingRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		if len(keys) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnTrsnMoni", "recovering tracking transaction keys...")

			for _, key := range keys {
				newTrsn := trsnItem{key: key, status: statusWaiting}
				workCtx.trsnList = append(workCtx.trsnList, &newTrsn)
				utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnTrsnMoni", "loaded tracking transaction key: "+newTrsn.key)
			}
		}
	} else {
		return nil, err
	}

	// 2. load long-term status keys
	keys, err = rClient.Keys(klaytnLongTermRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		if len(keys) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnTrsnMoni", "recovering pending transaction keys...")

			now := time.Now()
			for _, key := range keys {
				newTrsn := trsnItem{key: key, status: statusWaiting, isLongPending: true}
				newTrsn.nextTm = now.Add((time.Duration)(rand.Int()%klaytnMoniLongTermPeriodInSec) * time.Second)
				workCtx.pendingList = append(workCtx.pendingList, &newTrsn)
				utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnTrsnMoni", "loaded pending transaction key: "+newTrsn.key)
			}
		}
	} else {
		return nil, err
	}

	w, err = b.NewPeriodicWork(klaytnMoniPeriod, klaytnTrsnMoniPeriodicFunc, klaytnTrsnMoniListFunc, klaytnMoniMaxRoutineNum, tag)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnTrsnMoni->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func klaytnTrsnMoniListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	workCtx := w.GetArg().(*klaytnTrsnMoniCtx)
	now := time.Now()

	// handle trsnList status first
	workCtx.mu.Lock()
	for idx := len(workCtx.trsnList) - 1; idx >= 0; idx-- {
		status := workCtx.trsnList[idx].status
		if status == statusWaiting || status == statusTracking {
			// nothing can do... but wait more
		} else if status == statusDone || status == statusClearing {
			// DONE!!
			if rErr := rClient.DelKey(workCtx.trsnList[idx].key); rErr == nil {
				workCtx.trsnList = append(workCtx.trsnList[0:idx], workCtx.trsnList[idx+1:]...)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to delete redis key:"+workCtx.trsnList[idx].key)
				workCtx.trsnList[idx].status = statusClearing
			}
		} else if status == statusPending || status == statusNotFound {
			// change redis key, and insert it to long term list
			pendingKey := klaytnLongTermRedisKeyPrefix + workCtx.trsnList[idx].key[klaytnTrackingRedisKeyPrefixLen:]
			if rErr := rClient.Rename(workCtx.trsnList[idx].key, pendingKey); rErr == nil {
				// replace the transaction info with newKey, nextTime, status for retrial, and insert the transaction into pendingList
				workCtx.trsnList[idx].key = pendingKey
				workCtx.trsnList[idx].status = statusWaiting
				workCtx.trsnList[idx].nextTm = now.Add((time.Duration)((klaytnMoniLongTermPeriodInSec/2)+(rand.Int()%klaytnMoniLongTermPeriodInSec)) * time.Second)
				workCtx.trsnList[idx].isLongPending = true
				workCtx.pendingList = append(workCtx.pendingList, workCtx.trsnList[idx])

				// then, remove the transaction from the tranList
				workCtx.trsnList = append(workCtx.trsnList[0:idx], workCtx.trsnList[idx+1:]...)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to rename redis key:"+workCtx.trsnList[idx].key)
			}
		} else if status == statusError {
			// replace the status with statusWaiting to retry it
			workCtx.trsnList[idx].status = statusWaiting
		}
	}
	workCtx.mu.Unlock()

	workCtx.mu.Lock()
	// handle pendingList status
	for idx := len(workCtx.pendingList) - 1; idx >= 0; idx-- {
		status := workCtx.pendingList[idx].status
		if status == statusWaiting || status == statusTracking {
			// nothing can do... but wait more
		} else if status == statusDone || status == statusClearing {
			// DONE!!
			if rErr := rClient.DelKey(workCtx.pendingList[idx].key); rErr == nil {
				workCtx.pendingList = append(workCtx.pendingList[0:idx], workCtx.pendingList[idx+1:]...)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to delete redis key:"+workCtx.pendingList[idx].key)
				workCtx.trsnList[idx].status = statusClearing
			}
		} else if status == statusPending || status == statusError {
			workCtx.pendingList[idx].nextTm = workCtx.pendingList[idx].nextTm.Add(klaytnMoniLongTermPeriodInSec * time.Second)
			workCtx.pendingList[idx].status = statusWaiting
		} else if status == statusNotFound {
			if workCtx.pendingList[idx].notFoundCount >= klaytnMoniRetryNum4NotFound {
				// for "not found" case, delete it with log... probably wrong key
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to find transaction info with key:"+workCtx.pendingList[idx].key)
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Please check the this key manually... TrsnID:"+workCtx.pendingList[idx].key[klaytnLongTermRedisKeyPrefixLen:])
				if rErr := rClient.DelKey(workCtx.pendingList[idx].key); rErr == nil {
					workCtx.pendingList = append(workCtx.pendingList[0:idx], workCtx.pendingList[idx+1:]...)
				} else {
					utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniListFunc", "Failed to delete redis key:"+workCtx.pendingList[idx].key)
					workCtx.trsnList[idx].status = statusClearing
				}
			} else {
				workCtx.pendingList[idx].notFoundCount++
				workCtx.pendingList[idx].nextTm = workCtx.pendingList[idx].nextTm.Add(klaytnMoniLongTermPeriodInSec * time.Second)
				workCtx.pendingList[idx].status = statusWaiting
			}
		}
	}
	workCtx.mu.Unlock()

	if availNum < 1 {
		utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTrsnMoniListFunc", "availNum is zero... BC node is abnormal or network is slow?")
		return nil, nil
	}

	argList = make([]interface{}, 0, availNum) // max arguments num should be equal or less than with availNum

	workCtx.mu.Lock()
	for idx := 0; idx < len(workCtx.trsnList) && len(argList) < availNum; idx++ {
		if workCtx.trsnList[idx].status == statusWaiting {
			workCtx.trsnList[idx].status = statusTracking
			argList = append(argList, workCtx.trsnList[idx])
		}
	}
	workCtx.mu.Unlock()

	if len(argList) >= availNum { // no room to add new redis key... return here
		return argList, nil
	}

	newKeys, err := rClient.Keys(klaytnRedisKeyPrefix + "*") // adding * as wildcard
	if err != nil {
		return nil, err
	}

	if len(newKeys) > 2*klaytnMoniMaxRoutineNum {
		utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTrsnMoniListFunc", "System is slow or too many transaction occurred. Current monitoring transaction number is", len(newKeys))
	}

	workCtx.mu.Lock()
	for _, key := range newKeys {
		trackingKey := klaytnTrackingRedisKeyPrefix + key[klaytnRedisKeyPrefixLen:]
		if rErr := rClient.Rename(key, trackingKey); rErr == nil {
			newItem := trsnItem{status: statusTracking, key: trackingKey}
			workCtx.trsnList = append(workCtx.trsnList, &newItem)
			argList = append(argList, &newItem)
			if len(argList) >= availNum {
				break
			}
		}
	}

	for idx := 0; idx < len(workCtx.pendingList) && len(argList) < availNum; idx++ {
		if workCtx.pendingList[idx].status == statusWaiting && workCtx.pendingList[idx].nextTm.Before(now) {
			workCtx.pendingList[idx].status = statusTracking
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

	if trsn.isLongPending {
		trsnId = trsn.key[klaytnLongTermRedisKeyPrefixLen:]
		trialNum = 1
	} else {
		trsnId = trsn.key[klaytnTrackingRedisKeyPrefixLen:]
		trialNum = klaytnRetryNum
	}

	if trsn.trsnInfo == nil {
		for trial := 1; trial <= trialNum; trial++ {
			status, result, err = klaytnTrackTxStatus(ctx, client, trsnId)
			if status == statusDone {
				trsn.trsnInfo = result
				break
			} else if trial < trialNum {
				time.Sleep(time.Duration(trial) * klaytnRetryPeriod)
			}
		}
	}

	if trsn.trsnInfo != nil {
		for trial := 1; trial <= trialNum; trial++ {
			status = updateTxResult(w, trsnId, trsn.trsnInfo)
			if status == statusDone {
				break
			} else if trial < trialNum {
				time.Sleep(time.Duration(trial) * klaytnRetryPeriod)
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
			return statusError, nil, errors.New("tx info is nil without error")
		}

		if tx.BlockNumber == nil {
			return statusPending, nil, nil
		} else {
			block, err := klaytnsdkservice.GetBlockByNumber(client, tx.BlockNumber.Uint64(), false, ctx)
			if err != nil {
				return statusPending, nil, nil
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
							result.from[idx] = &receipt.From
							//result.to[idx] = &receipt.From
							//result.value[idx] = big.NewInt(int64(idx))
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
					result.trmsSt = trmsSt_Suc
				} else {
					result.trmsSt = trmsSt_Fail
				}

				return statusDone, result, nil
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrackTxStatus->GetTransactionReceipt", "TX:0x"+trsnId, "- Failed to get receipt. ERR:"+err.Error())
				return statusPending, nil, err // returning pending status
			}
		}
	} else {
		if err == web3.NotFoundErr {
			return statusNotFound, nil, nil
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTrackTxStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Failed to get transaction. ERR:"+err.Error())
			return statusError, nil, err
		}
	}
}

func updateTxResult(w *batch.Work, trsnId string, result *trackResult) int {
	trscList := make([]wlt.MmbWltTrscInfo, result.trsnNum, result.trsnNum)

	klaytnFee := klaytnsdkutility.ToDecimal(result.fee, 18)

	for idx := 0; idx < result.trsnNum; idx++ {
		trscList[idx].TrscRegId = utility.MakeBizID("T", 5)

		if result.from[idx] != nil {
			_, trscList[idx].WdrwMmbRegId = haveKlaytnAccount((*blkchnAddr)(result.from[idx]))
			trscList[idx].WdrwWltAddr = result.from[idx].Hex()[2:]
		}

		if result.to[idx] != nil {
			_, trscList[idx].RcvMmbRegId = haveKlaytnAccount((*blkchnAddr)(result.to[idx]))
			trscList[idx].RcvWltAddr = result.to[idx].Hex()[2:]
		}

		trscList[idx].TrmsCoin = klaytnsdkutility.ToDecimal(result.value[idx], 18)

		trscList[idx].InoutDvCd = inoutDv_In
		trscList[idx].BlkchnDvCd = blkchn_Klaytn
		trscList[idx].CoinTknCd = result.coinTkn
		trscList[idx].TrmsDvCd = result.trmsDv
		trscList[idx].TrmsStCd = result.trmsSt
		trscList[idx].SmctrtAddr = result.smctrt
		trscList[idx].TrmsCoinComm = klaytnFee
		trscList[idx].TrsnId = trsnId
		trscList[idx].Trmsdt = result.timestamp
	}

	db := w.MustGet("db").(*gorm.DB)
	// don't check "trsn_id" duplicate because smart contract can have multiple transactions with the same transactionID (hash)
	//result := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "trsn_id"}}, UpdateAll: true}).Create(&newTrsc)
	tx := db.Create(&trscList)
	if tx.Error == nil {
		utility.PrintLog(bcncommon.SystemLogTrace, "updateTxResult", "Inserted new MmbWltTrscInfo with trsnId:0x"+trsnId)
		return statusDone
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "updateTxResult", "Failed insert new MmbWltTrscInfo with trsnId:0x"+trsnId)
		return statusError
	}
}

func newTrackResult(trsnNum int) *trackResult {
	result := trackResult{}
	result.trsnNum = trsnNum
	result.from = make([]*common.Address, trsnNum)
	result.to = make([]*common.Address, trsnNum)
	result.value = make([]*big.Int, trsnNum)
	return &result
}

//func findTrsnId(key string, list []*trsnItem) int {
//	for idx, trsn := range list {
//		if key == trsn.key {
//			return idx
//		}
//	}
//	return -1
//}
