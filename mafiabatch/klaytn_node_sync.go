package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/batch"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"context"
	"encoding/hex"
	"errors"
	"github.com/go-redis/redis"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"gorm.io/gorm"
	"math/big"
	"time"
)

const klaytnSyncPeriod = 5 * time.Second
const klaytnSyncPeriodFast = 20 * time.Millisecond
const klaytnSyncPeriodError = 3 * time.Second

const klaytnMaxBlockNum2Process = 100
const klaytnBufferBlockNum = 10
const klaytnMaxNodeQueryNum = 8
const klaytnMaxRetryNum = uint8(3)

const klaytnRedisKey string = "BAT_KlaytnNodeSyncInfo"

type klaytnNodeSyncCtx struct {
	blockNum        uint64
	bcNodeCumErrNum uint8
	redisErrFlag    bool
}

type klaytnBlockInfo struct {
	BlockNum  uint64    `json:"block_num"`
	Time      time.Time `json:"time"`
	CumErrNum uint8     `json:"cum_err_num"`
}

type klaytnQueryResult struct {
	tx  *web3.Transaction
	err error
}

func SetWork4KlaytnNodeSync(b *batch.Batch, tag string) (*batch.Work, error) {
	rClient := utility.RedisInit()
	if rClient == nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnNodeSync->RedisInit", "failed to initialize REDIS")
		return nil, errors.New("failed to initialize REDIS")
	}
	defer rClient.Close()

	var block klaytnBlockInfo
	err := rClient.GetKey(klaytnRedisKey, &block)
	if err == redis.Nil {
		client := b.MustGet("klaytn").(web3.Client)

		block.BlockNum, err = klaytnsdkservice.GetLatestBlockNumber(client, nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnNodeSync->GetLatestBlockNumber", err)
			return nil, err
		}

		// make some buffer to prevent a timing issue between batch server and api server (which runs smart contract)
		block.BlockNum -= klaytnBufferBlockNum

		block.Time = time.Now()
		block.CumErrNum = 0

		err = rClient.SetKey(klaytnRedisKey, &block, 0)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnNodeSync->SetKey", err)
			return nil, err
		}
	} else if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnNodeSync->GetKey", err)
		return nil, err
	}

	arg := klaytnNodeSyncCtx{block.BlockNum, 0, false}

	w, err := b.NewTimerWork(klaytnSyncPeriodFast, klaytnTimerFunc, tag) // use short period at the beginning
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnNodeSync->NewTimerWork", err)
		return nil, err
	}
	w.SetArg(&arg)

	return w, nil
}

func klaytnTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	workCtx := w.GetArg().(*klaytnNodeSyncCtx)

	if workCtx.redisErrFlag {
		block := klaytnBlockInfo{workCtx.blockNum, time.Now(), workCtx.bcNodeCumErrNum}
		redisErr := updateRedis(klaytnRedisKey, &block)
		if redisErr == nil {
			workCtx.redisErrFlag = false
		} else {
			return klaytnSyncPeriodError, redisErr
		}
	}

	if workCtx.bcNodeCumErrNum > klaytnMaxRetryNum {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc", "Recovering...")

		url := w.MustGet("klaytn_url").(string)
		newClient, err := web3.Dial(url)
		if err == nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc", "Connection RECOVERED!")

			workCtx.bcNodeCumErrNum = 0
			w.Use("klaytn", newClient)
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc->Dial", err)
			return 5 * klaytnSyncPeriodError, err
		}
	}

	client := w.MustGet("klaytn").(web3.Client)

	latestBlockNum, err := klaytnsdkservice.GetLatestBlockNumber(client, ctx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc->GetLatestBlockNumber", err)
		workCtx.bcNodeCumErrNum++
		return klaytnSyncPeriodError, err
	}

	// make some buffer to prevent a timing issue between batch server and api server (which runs smart contract)
	latestBlockNum -= klaytnBufferBlockNum

	if latestBlockNum < workCtx.blockNum {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< lastBlockNum:", workCtx.blockNum)
		return klaytnSyncPeriodError, errors.New("[FATAL] latest block number is smaller than last block number")
	} else if latestBlockNum == workCtx.blockNum {
		utility.PrintLog(bcncommon.SystemLogTrace, "klaytnTimerFunc", "No new block to process")
		return klaytnSyncPeriod, nil
	}

	var delay = klaytnSyncPeriod
	if latestBlockNum > (workCtx.blockNum + klaytnMaxBlockNum2Process) {
		if latestBlockNum > (workCtx.blockNum + (10 * klaytnMaxBlockNum2Process)) {
			utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-workCtx.blockNum)
		}
		latestBlockNum = workCtx.blockNum + klaytnMaxBlockNum2Process
		delay = klaytnSyncPeriodFast
	}

	for workCtx.blockNum < latestBlockNum {
		pBlock, err := klaytnsdkservice.GetBlockByNumber(client, workCtx.blockNum+1, true, ctx)
		if err == nil {
			utility.PrintLog(bcncommon.SystemLogTrace, "klaytnTimerFunc", "BlockNum:", workCtx.blockNum+1, "TxNum:", pBlock.TxCount())

			err = klaytnProcessTransactions(w, ctx, client, pBlock.TxDetails, pBlock.Timestamp)
			if err == nil {
				workCtx.blockNum++
				workCtx.bcNodeCumErrNum = 0
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc->klaytnProcessTransactions", "Failed on BlockNum:", workCtx.blockNum+1, "ERR:", err)

				workCtx.bcNodeCumErrNum++
				delay = klaytnSyncPeriodError
				break
			}
		} else {
			utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTimerFunc->GetBlockByNumber", err)
			workCtx.bcNodeCumErrNum++
			delay = klaytnSyncPeriodError
			break
		}
	}

	block := klaytnBlockInfo{workCtx.blockNum, time.Now(), workCtx.bcNodeCumErrNum}
	redisErr := updateRedis(klaytnRedisKey, &block)
	if redisErr != nil {
		workCtx.redisErrFlag = true
		if err == nil {
			delay = klaytnSyncPeriodError
			err = redisErr
		}
	}

	//w.SetArg(workCtx) // no need to set the "pointer" which is the same with the old one

	return delay, nil
}

func klaytnProcessTransactions(w *batch.Work, ctx context.Context, client web3.Client, txList []*web3.Transaction, timestamp time.Time) error {
	txLen := len(txList)
	if txLen < 1 {
		//utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTransactions", "No transaction to process")
		return nil
	}

	//*
	var idx, doneNum int
	var errNum uint8
	chDone := make(chan klaytnQueryResult, klaytnMaxNodeQueryNum)

	if txLen >= klaytnMaxNodeQueryNum {
		for ; idx < klaytnMaxNodeQueryNum; idx++ {
			go klaytnProcessTx(w, ctx, chDone, client, txList[idx], timestamp)
		}
	} else {
		for ; idx < txLen; idx++ {
			go klaytnProcessTx(w, ctx, chDone, client, txList[idx], timestamp)
		}
	}

	for {
		select {
		case doneMsg := <-chDone:
			if doneMsg.err == nil {
				doneNum++
				if doneNum >= txLen {
					return nil
				} else if idx < txLen {
					go klaytnProcessTx(w, ctx, chDone, client, txList[idx], timestamp)
					idx++
				}
			} else {
				if errNum > klaytnMaxRetryNum {
					return errors.New("klaytnMaxRetryNum exceeded")
				} else {
					errNum++
					go klaytnProcessTx(w, ctx, chDone, client, doneMsg.tx, timestamp)
				}
			}

		case <-ctx.Done():
			// receive cancel
			return errors.New("canceled")
		}
	}
	/*/ // for test purpose (no goroutine)
	chDone := make(chan klaytnQueryResult, 256)

	for idx := 0; idx < txLen; idx++ {
		klaytnProcessTx(w, ctx, chDone, client, txList[idx], timestamp)
	}

	return nil
	//*/
}

func klaytnProcessTx(w *batch.Work, ctx context.Context, chDone chan klaytnQueryResult, client web3.Client, tx *web3.Transaction, timestamp time.Time) {
	hash := tx.Hash
	to := tx.To
	from := tx.From

	var bSuc bool
	var err error
	var gasUsed uint64
	if to == nil {
		//utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "TX:"+hash.Hex(), "- Contract Creation", "From:"+from.Hex())
	} else {
		if len(tx.Input) > 0 { // smart contract
			// we only concern known smart contract!
			isKnownSmctrt, smctrtCd := haveKlaytnSmctrt((*blkchnAddr)(to))
			if isKnownSmctrt {
				utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "Tx:"+hash.Hex(), "From:"+from.Hex(), "-> Contract:"+to.Hex(), "Val:"+tx.Value.String())

				// need to check whether this txID is tracked by tx-batch
				// possibly, 'from' can tell it by checking whether 'from' is known/member account or not
				if isKnown, _ := haveKlaytnAccount((*blkchnAddr)(&from)); isKnown {
					// this tx should be tracked by tx-batch... no more work here
				} else {
					// need to parse input data to figure out the method, from, and to
					// then make tx log and insert it to db
					if len(tx.Input) >= 4 {
						// parse method, from, and to, val here!
						// and get "from"'s mmbRegId and "to"'s mmbRegId
						// when from or to is known, insert tx info into the db

						var coinTknCd string
						if smctrtCd == smctrt_ERC20 {
							coinTknCd = coinTkn_Mafi
						} else if smctrtCd == smctrt_ERC721 || smctrtCd == smctrt_ERC1155 {
							coinTknCd = smctrt_ERC20 //coinTkn_NFT
						} else {
							utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "[FATAL] Unknown smart contract code:"+smctrtCd)
							coinTknCd = smctrt_ERC20 //coinTkn_NFT
						}

						bSuc, gasUsed, err = klaytnCheckReceipt(ctx, client, hash)
						if err == nil {
							fee := new(big.Int).Mul(tx.GasPrice, new(big.Int).SetUint64(gasUsed))
							if bSuc {
								err = insertTxInfo(w, blkchn_Klaytn, coinTknCd, trmsDv_ERC20, trmsSt_Done, "", "", "", "", to.Hex()[2:], tx.Value, fee, hash, timestamp, true)
							} else {
								err = insertTxInfo(w, blkchn_Klaytn, coinTknCd, trmsDv_ERC20, trmsSt_Fail, "", "", "", "", to.Hex()[2:], tx.Value, fee, hash, timestamp, true)
							}
						}
					} else {
						utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "[FATAL] CORNER CASE: len(tx.Input) is less than 4... can't handle this case yet")
					}
				}
			}
		} else {
			// we only concern "unknown 'from' and known 'to'" case
			if isKnownTo, toMmbRegId := haveKlaytnAccount((*blkchnAddr)(to)); isKnownTo {
				if isKnownFrom, _ := haveKlaytnAccount((*blkchnAddr)(&from)); !isKnownFrom {
					utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "Tx:"+hash.Hex(), "Unknown-From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+tx.Value.String())

					bSuc, gasUsed, err = klaytnCheckReceipt(ctx, client, hash)
					if err == nil {
						fee := new(big.Int).Mul(tx.GasPrice, new(big.Int).SetUint64(gasUsed))
						if bSuc {
							err = insertTxInfo(w, blkchn_Klaytn, coinTkn_Klaytn, trmsDv_Coin, trmsSt_Done, "", from.Hex()[2:], toMmbRegId, to.Hex()[2:], "", tx.Value, fee, hash, timestamp, true)
						} else {
							err = insertTxInfo(w, blkchn_Klaytn, coinTkn_Klaytn, trmsDv_Coin, trmsSt_Fail, "", from.Hex()[2:], toMmbRegId, to.Hex()[2:], "", tx.Value, fee, hash, timestamp, true)
						}
					}
				}
			}
		}
	}

	chDone <- klaytnQueryResult{tx, err}
}

func klaytnCheckReceipt(ctx context.Context, client web3.Client, txHash common.Hash) (bool, uint64, error) { // (bSuc bool, gasUsed uint64, err error)
	newCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	receipt, err := klaytnsdkservice.GetTransactionReceipt(client, txHash.Hex(), newCtx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "checkReceipt->TransactionReceipt", "TX:"+txHash.Hex(), "- Failed to get receipt. ERR:"+err.Error())
		return false, 0, err
	}

	if receipt.Status > 0 {
		return true, receipt.GasUsed, nil
	} else {
		return false, receipt.GasUsed, nil
	}
}

func insertTxInfo(w *batch.Work, blkchnDvCd, coinTknCd, trmsDvCd, trmsStCd, wdrwMmbRegId, fromHex, rcvMmbRegId, toHex, smctrtAddr string, value, fee *big.Int, txHash common.Hash, timestamp time.Time, bExt bool) error {
	db := w.MustGet("db").(*gorm.DB)

	trscRegId := utility.MakeBizID("T", 5)

	trsnId := make([]byte, len(txHash)*2)
	hex.Encode(trsnId, txHash[:])

	klaytnVal := klaytnsdkutility.ToDecimal(value, 18)
	klaytnFee := klaytnsdkutility.ToDecimal(fee, 18)

	newTrsc := wlt.MmbWltTrscInfo{
		TrscRegId:    trscRegId,
		BlkchnDvCd:   blkchnDvCd,
		CoinTknCd:    coinTknCd,
		TrmsDvCd:     trmsDvCd,
		TrmsStCd:     trmsStCd,
		WdrwMmbRegId: wdrwMmbRegId,
		WdrwWltAddr:  fromHex,
		RcvMmbRegId:  rcvMmbRegId,
		RcvWltAddr:   toHex,
		SmctrtAddr:   smctrtAddr,
		TrmsCoin:     klaytnVal,
		TrmsCoinComm: klaytnFee,
		TrsnId:       string(trsnId),
		Trmsdt:       timestamp,
	}

	if bExt {
		newTrsc.InoutDvCd = "CM00600002"
	} else {
		newTrsc.InoutDvCd = "CM00600001"
	}

	// don't check "trsn_id" duplicate because smart contract can have multiple transactions with the same transactionID (hash)
	//result := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "trsn_id"}}, UpdateAll: true}).Create(&newTrsc)
	result := db.Create(&newTrsc)
	if result.Error == nil {
		if result.RowsAffected != 1 {
			utility.PrintLog(bcncommon.SystemLogWarn, "insertTxInfo", "[DB] Duplicate on mmb_wlt_trsc_info.trsn_id:0x"+string(trsnId))
		}
		return nil
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "insertTxInfo", "[DB] Tx:"+txHash.Hex(), "Failed to insert into mmb_wlt_trsc_info with trsn_id:0x"+string(trsnId))
		return result.Error
	}
}
