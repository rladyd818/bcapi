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
	"time"
)

const klaytnSyncPeriod = 5 * time.Second
const klaytnSyncPeriodFast = 20 * time.Millisecond
const klaytnSyncPeriodError = 3 * time.Second

const klaytnMaxBlockNum2Process = 40
const klaytnMaxNodeQueryNum = 8
const klaytnMaxRetryNum = 3

var klaytnCumErrNum = 0

type klaytnQueryResult struct {
	tx  *web3.Transaction
	err error
}

func klaytnNodeSyncSetWorks(b *batch.Batch) error {
	w, err := b.NewTimerWork(klaytnSyncPeriodFast, klaytnTimerFunc) // use short period at the beginning
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnNodeSyncSetWorks->NewTimerWork", err)
		return err
	}

	//*
	// need to get blockNum2Read form Redis
	blockNum2Read := uint64(92331966) //10400000 //10723785 //10723586
	/*/
	client := w.MustGet("klaytn").(web3.Client)
	blockNum2Read, err := klaytnsdkservice.GetLatestBlockNumber(client)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnNodeSyncSetWorks->BlockNumber", err)
		return err
	}
	blockNum2Read -= 600
	//*/

	w.SetTag("KlaytnNodeSyncWork")
	w.SetArg(blockNum2Read)

	return nil
}

func klaytnTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	if klaytnCumErrNum > klaytnMaxRetryNum {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc", "Recovering...")

		url := w.MustGet("klaytn_url").(string)
		newClient, err := web3.Dial(url)
		if err == nil {
			w.Use("klaytn", newClient)
			klaytnCumErrNum = 0
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc->Dial", err)
			return 5 * klaytnSyncPeriodError, err
		}
	}

	client := w.MustGet("klaytn").(web3.Client)
	blockNum2Read := w.GetArg().(uint64)

	latestBlockNum, err := klaytnsdkservice.GetLatestBlockNumber(client)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc->BlockNumber", err)
		klaytnCumErrNum++
		return klaytnSyncPeriodError, err
	}

	if latestBlockNum < (blockNum2Read - 1) {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< lastBlockNum:", blockNum2Read)
		return klaytnSyncPeriodError, errors.New("[FATAL] latest block number is smaller than last block number")
	} else if latestBlockNum == (blockNum2Read - 1) {
		utility.PrintLog(bcncommon.SystemLogTrace, "klaytnTimerFunc", "No new block to process")
		return klaytnSyncPeriod, nil
	}

	var delay = klaytnSyncPeriod
	if latestBlockNum > (blockNum2Read + klaytnMaxBlockNum2Process - 1) {
		utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-blockNum2Read)
		latestBlockNum = blockNum2Read + klaytnMaxBlockNum2Process - 1
		delay = klaytnSyncPeriodFast
	}

	for blockNum2Read <= latestBlockNum {
		pBlock, err := klaytnsdkservice.GetBlockByNumber(client, blockNum2Read, true)
		if err == nil {
			//utility.PrintLog(bcncommon.SystemLogTrace, "klaytnTimerFunc", "BlockNum:", blockNum2Read, "TxNum:", pBlock.TxCount())

			if klaytnProcessTransactions(ctx, client, pBlock.TxDetails) == nil {
				blockNum2Read++

				// need to update redis blockNum2Read
				w.SetArg(blockNum2Read)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc->klaytnProcessTransactions", "Failed on BlockNum:", blockNum2Read, "ERR:", err)

				klaytnCumErrNum++
				return klaytnSyncPeriodError, err
			}
		} else {
			utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTimerFunc->BlockByNumber", err)
			klaytnCumErrNum++
			return klaytnSyncPeriodError, err
		}
	}

	return delay, nil
}

func klaytnProcessTransactions(ctx context.Context, client web3.Client, txList []*web3.Transaction) error {
	txLen := len(txList)
	if txLen < 1 {
		//utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTransactions", "No transaction to process")
		return nil
	}

	//*
	var idx, doneNum, errNum int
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
				if false {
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
				if false {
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
	//newCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	//defer cancel()

	receipt, err := klaytnsdkservice.GetTransactionReceipt(client, txHash.Hex())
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
