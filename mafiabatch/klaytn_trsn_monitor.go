package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/batch"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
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
	from      *common.Address
	to        *common.Address
	smctrt    *common.Address
	trmsStCd  string
	value     *big.Int
	fee       *big.Int
	nftTknId  *big.Int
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

func setWork4KlaytnTrsnMoni(b *batch.Batch, tag string) (w *batch.Work, err error) {
	workCtx := klaytnTrsnMoniCtx{trsnList: make([]*trsnItem, 0, 2*klaytnMoniMaxRoutineNum)}

	defer func(err *error) {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnTrsnMoni", "PANIC...", r)
			*err = errors.New("panic recovered")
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

	w, err = b.NewPeriodicWork(klaytnMoniPeriod, klaytnTrsnMoniPeriodicFunc, klaytnTrsnMoniListFunc, klaytnMoniMaxRoutineNum, tag, true)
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
		status, result, err = klaytnTrackTrsnStatus(ctx, w.MustGet("klaytn").(web3.Client), trsnId, true)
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

func klaytnTrackTrsnStatus(ctx context.Context, client web3.Client, trsnId string, need2Parse bool) (status int, rslt *trackResult, err error) {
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
				rslt = &trackResult{}

				if tx.To == nil { // smart contract creation
					rslt.from = &receipt.From
					rslt.to = nil
					rslt.value = big.NewInt(0)
					rslt.smctrt = &receipt.ContractAddress
				} else {
					if len(tx.Input) > 0 { // smart contract
						if need2Parse {
							if known, _, smctrtCd := haveKlaytnSmctrt((*blkchnAddr)(tx.To)); known {
								if parsed, newFrom, newTo, tknId, newValue, _ := klaytnParseInput4NodeSync(smctrtCd, tx.Input, receipt.From); parsed {
									rslt.from = &newFrom
									rslt.to = newTo
									rslt.value = newValue
									rslt.nftTknId = tknId
									rslt.smctrt = tx.To
								} else {
									return statusError, nil, errors.New("failed to parse smart contract input")
								}
							} else {
								return statusError, nil, errors.New("unknown smart contract... can't parse input")
							}
						}
					} else { // coin transfer
						rslt.from = &receipt.From
						rslt.to = tx.To
						rslt.value = tx.Value
						rslt.smctrt = nil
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

func updateDBWithTrackResult(w *batch.Work, trsnId string, rslt *trackResult) error {
	db := w.MustGet("db").(*gorm.DB)
	var trscFromDb []dbmlmafiawlt.MmbWltTrscInfo

	trmsCoin := decimal.NewFromBigInt(rslt.value, -18)
	trmsCoinComm := decimal.NewFromBigInt(rslt.fee, -18)

	//result := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "trsn_id"}}, UpdateAll: true}).Create(&newTrsc)
	tx := db.Model(&dbmlmafiawlt.MmbWltTrscInfo{}).Select("*").Where("trsn_id = ?", trsnId).Find(&trscFromDb)
	if tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "updateDBWithTrackResult->Updates", "Failed to find transaction info in DB with trsnId:0x"+trsnId)
		return tx.Error
	}

	var need2Create bool

	if tx.RowsAffected == 0 { // no transaction in DB... have to create new one
		utility.PrintLog(bcncommon.SystemLogError, "updateDBWithTrackResult", "Failed to find tracked transaction info with trsnId:0x"+trsnId, "Inserting new transaction info...")
		need2Create = true
	} else if tx.RowsAffected == 1 { // ideal case... just update it
		tx = db.Model(&dbmlmafiawlt.MmbWltTrscInfo{}).Where("trsc_reg_id = ?", trscFromDb[0].TrscRegId)
		tx = tx.Updates(dbmlmafiawlt.MmbWltTrscInfo{TrmsStCd: rslt.trmsStCd, TrmsCoin: trmsCoin, TrmsCoinComm: trmsCoinComm, Trmsdt: rslt.timestamp})
		if tx.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "updateDBWithTrackResult->Updates", "Failed to update transaction info with trsnId:0x"+trsnId)
		}
		return tx.Error
	} else { //if tx.RowsAffected > 1 { // find the same one and update it
		var fromHex, toHex string
		if rslt.from != nil {
			fromHex = rslt.from.Hex()[2:]
		}

		if rslt.to != nil {
			toHex = rslt.to.Hex()[2:]
		}

		for idx := 0; idx < len(trscFromDb); idx++ {
			if trscFromDb[idx].TrmsStCd == trmsStCdPen && trscFromDb[idx].WdrwWltAddr == fromHex && trscFromDb[idx].RcvWltAddr == toHex && trscFromDb[idx].TrmsCoin.Equal(trmsCoin) {
				utility.PrintLog(bcncommon.SystemLogWarn, "updateDBWithTrackResult->Updates", "Multiple transactions found in DB with trsnId:0x"+trsnId, "Updating the most similar one... trsc_reg_id:", trscFromDb[idx].TrscRegId)

				tx = db.Model(&dbmlmafiawlt.MmbWltTrscInfo{}).Where("trsc_reg_id = ?", trscFromDb[idx].TrscRegId)
				tx = tx.Updates(dbmlmafiawlt.MmbWltTrscInfo{TrmsStCd: rslt.trmsStCd, TrmsCoinComm: trmsCoinComm, Trmsdt: rslt.timestamp})
				if tx.Error != nil {
					utility.PrintLog(bcncommon.SystemLogError, "updateDBWithTrackResult->Updates", "Failed to update transaction info with trsnId:0x"+trsnId)
				}
				return tx.Error
			}
		}

		utility.PrintLog(bcncommon.SystemLogError, "updateDBWithTrackResult", "Multiple transactions found in DB with trsnId:0x"+trsnId, "But, no the same one... Creating new transaction info.")
		need2Create = true
	}

	if need2Create { // create new trsc
		newTrsc := dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:    utility.MakeBizID("T", 5),
			InoutDvCd:    inoutDvCdIn,
			BlkchnDvCd:   blkchnDvCdKlaytn,
			TrmsStCd:     rslt.trmsStCd,
			TrmsCoin:     trmsCoin,
			TrmsCoinComm: trmsCoinComm,
			TrsnId:       trsnId,
			Trmsdt:       rslt.timestamp,
		}

		if rslt.from != nil {
			newTrsc.WdrwWltAddr = rslt.from.Hex()[2:]
			_, newTrsc.WdrwMmbRegId = haveKlaytnAccount((*blkchnAddr)(rslt.from))
		}

		if rslt.to != nil {
			newTrsc.RcvWltAddr = rslt.to.Hex()[2:]
			_, newTrsc.RcvMmbRegId = haveKlaytnAccount((*blkchnAddr)(rslt.to))
		}

		if rslt.smctrt != nil {
			newTrsc.SmctrtAddr = rslt.smctrt.Hex()[2:]

			isKnownSmctrt, _, smctrtCd := haveKlaytnSmctrt((*blkchnAddr)(rslt.smctrt))
			if isKnownSmctrt {
				if smctrtCd == smctrtCdERC20 {
					newTrsc.CoinTknCd = coinTknCdMafi
					newTrsc.TrmsDvCd = trmsDvCdERC20
				} else if smctrtCd == smctrtCdERC721 {
					newTrsc.CoinTknCd = coinTknCdMafi
					newTrsc.TrmsDvCd = trmsDvCdERC20
				} else if smctrtCd == smctrtCdERC1155 {
					newTrsc.CoinTknCd = coinTknCdMafi
					newTrsc.TrmsDvCd = trmsDvCdERC20
				}
			}
		} else {
			newTrsc.CoinTknCd = coinTknCdKlaytn
			newTrsc.TrmsDvCd = trmsDvCdCoin
		}

		tx = db.Create(&newTrsc)
		if tx.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "updateDBWithTrackResult->Create", "Failed to insert tracked transaction info with trsnId:0x"+trsnId)
			return tx.Error
		}
	}

	return nil
}

func delRedisKey(key string) error {
	rClient := utility.RedisInit()
	if rClient == nil {
		return errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	return rClient.DelKey(key)
}
