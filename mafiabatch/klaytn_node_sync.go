package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/go-redis/redis"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"math/big"
	"time"
)

const klaytnSyncPeriod = 5 * time.Second
const klaytnSyncPeriodFast = 20 * time.Millisecond
const klaytnSyncPeriodError = 3 * time.Second

const klaytnMaxBlockNum2Process = 100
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

		//block.BlockNum = 92331966 //10400000 //10723785 //10723586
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

			err = klaytnProcessTransactions(ctx, client, pBlock.TxDetails)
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

	//w.SetArg(workCtx) // no need to set the "pointer"

	return delay, nil
}

func klaytnProcessTransactions(ctx context.Context, client web3.Client, txList []*web3.Transaction) error {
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
			go klaytnProcessTx(ctx, chDone, client, txList[idx])
		}
	} else {
		for ; idx < txLen; idx++ {
			go klaytnProcessTx(ctx, chDone, client, txList[idx])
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
					go klaytnProcessTx(ctx, chDone, client, txList[idx])
					idx++
				}
			} else {
				if errNum > klaytnMaxRetryNum {
					return errors.New("klaytnMaxRetryNum exceeded")
				} else {
					errNum++
					go klaytnProcessTx(ctx, chDone, client, doneMsg.tx)
				}
			}

		case <-ctx.Done():
			// receive cancel
			return errors.New("canceled")
		}
	}
	/*/
	chDone := make(chan klaytnQueryResult, 256)

	for idx := 0; idx < txLen; idx++ {
		klaytnProcessTx(ctx, chDone, client, txList[idx])
	}

	return nil
	//*/
}

func klaytnProcessTx(ctx context.Context, chDone chan klaytnQueryResult, client web3.Client, tx *web3.Transaction) {
	hash := tx.Hash
	to := tx.To
	from := tx.From

	var update bool
	var err error
	if to == nil {
		//utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "TX:"+hash.Hex(), "- Contract Creation/Deploy", "From:"+from.Hex())
	} else {
		isToKnown, _ := haveKlaytnAccount((*blkchnAddr)(to))
		isFromKnown, _ := haveKlaytnAccount((*blkchnAddr)(&from))

		if isToKnown || isFromKnown {
			if len(tx.Input) > 0 {
				// smart contract execution
				utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "Tx:"+hash.Hex(), "From:"+from.Hex(), "-> Contract:"+to.Hex(), "Val:"+tx.Value.String())

				// need to check whether 'to' is known/own contract
				// and from, tx.Input
				// if yes, need to call klaytnUpdateDB
				if true {
					update, err = klaytnCheckReceipt(ctx, client, hash)
					if err == nil && update {
						err = klaytnUpdateDB(hash, &from, to, tx.Value)
					}
				}
			} else {
				// no contract
				utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "Tx:"+hash.Hex(), "From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+tx.Value.String())

				// need to check whether 'to' is members' account
				// if yes, need to call updateDB
				if true {
					update, err = klaytnCheckReceipt(ctx, client, hash)
					if err == nil && update {
						err = klaytnUpdateDB(hash, &from, to, tx.Value)
					}
				}
			}
		}
	}

	chDone <- klaytnQueryResult{tx, err}
}

func klaytnCheckReceipt(ctx context.Context, client web3.Client, txHash common.Hash) (bool, error) { // (needUpdateDB bool, err error)
	newCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	receipt, err := klaytnsdkservice.GetTransactionReceipt(client, txHash.Hex(), newCtx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "checkReceipt->TransactionReceipt", "TX:"+txHash.Hex(), "- Failed to get receipt. ERR:"+err.Error())
		return false, err
	}

	if receipt.Status == 0 {
		utility.PrintLog(bcncommon.SystemLogTrace, "checkReceipt", "TX:"+txHash.Hex(), "- receipt status is FAILED... ignoring")
		return false, nil
	}

	return true, nil
}

func klaytnUpdateDB(txHash common.Hash, from *common.Address, to *common.Address, value *big.Int) error {
	//utility.PrintLog(bcncommon.SystemLogTrace, "klaytnUpdateDB", "[DB] Tx:"+txHash.Hex(), "From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+value.String())

	return nil
}
