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
	"sync"
	"time"
)

const klaytnMoniPeriod = 3 * time.Second
const klaytnMoniMaxRoutineNum = 64

const klaytnMoniRedisKey string = "BAT_KlaytnNodeSyncInfo"
const klaytnMoniRedisKeyPrefix = "K0x"
const klaytnMoniRedisKeyPrefixLen = len(klaytnMoniRedisKeyPrefix)
const klaytnMoniTrackingRedisKeyPrefix = "Trk_" + klaytnMoniRedisKeyPrefix
const klaytnMoniTrackingRedisKeyPrefixLen = len(klaytnMoniTrackingRedisKeyPrefix)

const klaytnMoniTrackRetryTime = 15 * time.Minute
const klaytnMoniUpdateRetryTime = 10 * time.Second
const klaytnMoniTrialNumWithoutWait = 3
const klaytnMoniTrialNum4NotFound = 7 // 3*time.Second * 2 + 15*time.Minute * 4 = 1hour 6sec... then delete it
const klaytnMoniTrialMax = 100        // 15min * 100 = 1500min = 25hour... then delete it

const (
	stepTracking = iota
	stepUpdating
	stepClearing

	statusDone = iota
	statusPending
	statusNotFound
	statusError
)

type trackResult struct {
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
	key      string
	trsnInfo *trackResult
	step     int
	trialCnt uint
	nextTm   time.Time
}

type klaytnTrsnMoniCtx struct {
	trsnList  []*trsnItem
	mu        sync.Mutex
	runCnt    uint
	cumErrNum uint
}

type klaytnMoniInfo struct {
	Time      time.Time `json:"time"`
	CumErrNum uint      `json:"cum_err_num"`
}

func SetWork4KlaytnTrsnMoni(b *batch.Batch, tag string) (w *batch.Work, err error) {
	workCtx := klaytnTrsnMoniCtx{trsnList: make([]*trsnItem, 0, 2*klaytnMoniMaxRoutineNum)}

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

	// recovery from unexpected stop/crash (if happened) - load tracking status keys
	keys, err := rClient.Keys(klaytnMoniTrackingRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		for _, key := range keys {
			newTrsn := trsnItem{key: key, step: stepTracking}
			workCtx.trsnList = append(workCtx.trsnList, &newTrsn)
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnTrsnMoni", "recovering... loaded previous tracking transaction key: "+newTrsn.key)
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
	if availNum < 1 {
		utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTrsnMoniListFunc", "availNum is zero... BC-Node or DB is abnormal? Or, network is slow?")
		return nil, nil
	}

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

	argList = make([]interface{}, 0, availNum) // max arguments num should be equal or less than with availNum
	now := time.Now()

	workCtx.mu.Lock()
	for idx := 0; idx < len(workCtx.trsnList) && len(argList) < availNum; idx++ {
		if workCtx.trsnList[idx].trialCnt < klaytnMoniTrialNumWithoutWait || workCtx.trsnList[idx].nextTm.Before(now) {
			// move this trsnItem from workCtx.trsnList to argList... NOT COPYING!
			argList = append(argList, workCtx.trsnList[idx])
			workCtx.trsnList = append(workCtx.trsnList[0:idx], workCtx.trsnList[idx+1:]...)
		}
	}
	workCtx.mu.Unlock()

	if len(argList) < availNum { // if there is room to add new trsnItem from redis
		keys, rErr := rClient.Keys(klaytnMoniRedisKeyPrefix + "*") // adding * as wildcard
		if rErr == nil {
			if len(keys) > 2*klaytnMoniMaxRoutineNum {
				utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTrsnMoniListFunc", "System is slow or too many transaction occurred. redis key num:", len(keys))
			}

			for _, key := range keys {
				trackingKey := klaytnMoniTrackingRedisKeyPrefix + key[klaytnMoniRedisKeyPrefixLen:]
				if rErr = rClient.Rename(key, trackingKey); rErr == nil {
					newTrsn := trsnItem{key: trackingKey, step: stepTracking}
					argList = append(argList, &newTrsn)
					if len(argList) >= availNum {
						break
					}
				}
			}
		}
	}

	info := klaytnMoniInfo{now, workCtx.cumErrNum}
	rErr := rClient.SetKey(klaytnMoniRedisKey, &info, 0)
	if rErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniTimerFunc->SetKey", rErr)
	}

	return argList, err
}

func klaytnTrsnMoniPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) (err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniPeriodicFunc", "PANIC...", r)
			*err = errors.New("panic recovered")
		}
	}(&err)

	trsn := arg.(*trsnItem)
	trsnId := trsn.key[klaytnMoniTrackingRedisKeyPrefixLen:]

	var status int
	var result *trackResult

	if trsn.trialCnt < klaytnMoniTrialMax {
		trsn.trialCnt++
	}

	if trsn.step == stepTracking {
		status, result, err = klaytnTrackTrsnStatus(ctx, w.MustGet("klaytn").(web3.Client), trsnId)
		if status == statusDone {
			trsn.trsnInfo = result
			trsn.step = stepUpdating
		} else if status == statusNotFound && trsn.trialCnt >= klaytnMoniTrialNum4NotFound {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniPeriodicFunc", "Have failed to find this trsnId for about an hour. Deleting redis key:"+trsn.key)
			trsn.step = stepClearing
		} else if trsn.trialCnt >= klaytnMoniTrialMax {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTrsnMoniPeriodicFunc", "This transaction have been in pending status for about a day. Deleting redis key:"+trsn.key)
			trsn.step = stepClearing
		}
	}

	if trsn.step == stepUpdating {
		err = updateDBWithTrackResult(w, trsnId, trsn.trsnInfo)
		if err == nil {
			trsn.step = stepClearing
		}
	}

	if trsn.step == stepClearing {
		err = delRedisKey(trsn.key)
		if err == nil {
			return err
		}
	}

	if trsn.trialCnt >= klaytnMoniTrialNumWithoutWait {
		if trsn.step == stepTracking {
			trsn.nextTm = time.Now().Add(klaytnMoniTrackRetryTime)
		} else {
			trsn.nextTm = time.Now().Add(klaytnMoniUpdateRetryTime)
		}
	}

	workCtx := w.GetArg().(*klaytnTrsnMoniCtx)

	workCtx.mu.Lock()
	workCtx.trsnList = append(workCtx.trsnList, trsn)
	workCtx.mu.Unlock()

	return err
}

func klaytnTrackTrsnStatus(ctx context.Context, client web3.Client, trsnId string) (status int, result *trackResult, err error) {
	txHash := common.HexToHash(trsnId)
	tx, err := client.GetTransactionByHash(ctx, txHash)
	if err == nil {
		if tx == nil {
			utility.PrintLog(bcncommon.SystemLogTrace, "klaytnTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- failed to get block without error")
			return statusError, nil, errors.New("tx info is nil without error")
		}

		if tx.BlockNumber == nil {
			utility.PrintLog(bcncommon.SystemLogTrace, "klaytnTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Pending")
			return statusPending, nil, nil
		} else {
			block, err := klaytnsdkservice.GetBlockByNumber(client, tx.BlockNumber.Uint64(), false, ctx)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogTrace, "klaytnTrackTrsnStatus->GetBlockByNumber", "TX:0x"+trsnId, "- Pending - failed to get block")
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
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTrackTrsnStatus->GetTransactionReceipt", "TX:0x"+trsnId, "- Failed to get receipt. ERR:"+err.Error())
				return statusPending, nil, err // returning pending status
			}
		}
	} else {
		if err == web3.NotFoundErr {
			utility.PrintLog(bcncommon.SystemLogTrace, "klaytnTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Not Found")
			return statusNotFound, nil, nil
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTrackTrsnStatus->GetTransactionByHash", "TX:0x"+trsnId, "- Failed to get transaction. ERR:"+err.Error())
			return statusError, nil, err
		}
	}
}

func updateDBWithTrackResult(w *batch.Work, trsnId string, result *trackResult) error {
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
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "updateTxResult", "Failed insert new MmbWltTrscInfo with trsnId:0x"+trsnId)
	}

	return tx.Error
}

func newTrackResult(trsnNum int) *trackResult {
	result := trackResult{}
	result.trsnNum = trsnNum
	result.from = make([]*common.Address, trsnNum)
	result.to = make([]*common.Address, trsnNum)
	result.value = make([]*big.Int, trsnNum)
	return &result
}

func delRedisKey(key string) error {
	rClient := utility.RedisInit()
	if rClient == nil {
		return errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	return rClient.DelKey(key)
}
