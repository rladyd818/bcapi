package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"math/big"
	"time"
)

const ethSyncPeriod = 5 * time.Second
const ethSyncPeriodFast = 20 * time.Millisecond
const ethSyncPeriodError = 3 * time.Second

const ethMaxBlockNum2Process = 20
const ethMaxNodeQueryNum = 8
const ethMaxRetryNum = 3

var ethSigner types.Signer
var ethCumErrNum = 0

type ethQueryResult struct {
	tx  *types.Transaction
	err error
}

func ethNodeSyncSetWorks(b *batch.Batch) error {
	w, err := b.NewTimerWork(ethSyncPeriodFast, ethTimerFunc) // use short period at the beginning
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethNodeSyncSetWorks->NewTimerWork", err)
		return err
	}

	pClient := b.MustGet("eth").(*ethclient.Client)

	newCtx, cancel := context.WithTimeout(w.GetCtx(), 10*time.Second)
	defer cancel()

	chainID, err := pClient.ChainID(newCtx)
	if err == nil {
		ethSigner = types.LatestSignerForChainID(chainID)
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "ethNodeSyncSetWorks->ChainID", err)
		return err
	}

	//*
	// need to get blockNum2Read form Redis
	var blockNum2Read uint64 = 10404500 //10723785 //10723586
	/*/
	blockNum2Read, err := pClient.BlockNumber(newCtx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethNodeSyncSetWorks->BlockNumber", err)
		return err
	}
	//*/

	w.SetTag("EthereumNodeSyncWork")
	w.SetArg(blockNum2Read)

	return nil
}

func ethTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	// start recovering when ethCumErrNum is greater than ethMaxRetryNum.
	// connect to eth_url, then get new ethClient, and get new signer
	if ethCumErrNum > ethMaxRetryNum {
		utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc", "Recovering...")

		url := w.MustGet("eth_url").(string)
		newClient, err := ethclient.Dial(url)
		if err == nil {
			chainID, err := newClient.ChainID(ctx)
			if err == nil {
				ethSigner = types.LatestSignerForChainID(chainID)

				utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc", "Connection RECOVERED!")

				w.Use("eth", newClient)
				ethCumErrNum = 0
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc->ChainID", err)
			}
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc->Dial", err)
			return 5 * ethSyncPeriodError, err
		}
	}

	pClient := w.MustGet("eth").(*ethclient.Client)
	blockNum2Read := w.GetArg().(uint64)

	latestBlockNum, err := pClient.BlockNumber(ctx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc->BlockNumber", err)
		ethCumErrNum++
		return ethSyncPeriodError, err
	}

	if latestBlockNum < (blockNum2Read - 1) {
		utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< lastBlockNum:", blockNum2Read)
		return ethSyncPeriodError, errors.New("[FATAL] latest block number is smaller than last block number")
	} else if latestBlockNum == (blockNum2Read - 1) {
		utility.PrintLog(bcncommon.SystemLogTrace, "ethTimerFunc", "No new block to process")
		return ethSyncPeriod, nil
	}

	var delay = ethSyncPeriod
	if latestBlockNum > (blockNum2Read + ethMaxBlockNum2Process - 1) {
		utility.PrintLog(bcncommon.SystemLogWarn, "ethTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-blockNum2Read)
		latestBlockNum = blockNum2Read + ethMaxBlockNum2Process - 1
		delay = ethSyncPeriodFast
	}

	for blockNum2Read <= latestBlockNum {
		pBlock, err := pClient.BlockByNumber(ctx, new(big.Int).SetUint64(blockNum2Read))
		if err == nil {
			utility.PrintLog(bcncommon.SystemLogTrace, "ethTimerFunc", "BlockNum:", blockNum2Read, "TxNum:", pBlock.Transactions().Len())

			if ethProcessTransactions(ctx, pClient, pBlock.Transactions()) == nil {
				blockNum2Read++

				// need to update redis blockNum2Read
				w.SetArg(blockNum2Read)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc->ethProcessTransactions", "Failed on BlockNum:", blockNum2Read, "ERR:", err)

				ethCumErrNum++
				return ethSyncPeriodError, err
			}
		} else {
			utility.PrintLog(bcncommon.SystemLogWarn, "ethTimerFunc->BlockByNumber", err)
			ethCumErrNum++
			return ethSyncPeriodError, err
		}
	}

	return delay, nil
}

func ethProcessTransactions(ctx context.Context, pClient *ethclient.Client, txList types.Transactions) error {
	if txList.Len() < 1 {
		utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTransactions", "No transaction to process")
		return nil
	}

	//*
	var idx, doneNum, errNum int
	txLen := txList.Len()
	chDone := make(chan ethQueryResult, ethMaxNodeQueryNum)

	if txLen >= ethMaxNodeQueryNum {
		for ; idx < ethMaxNodeQueryNum; idx++ {
			go ethProcessTx(ctx, chDone, pClient, txList[idx])
		}
	} else {
		for ; idx < txLen; idx++ {
			go ethProcessTx(ctx, chDone, pClient, txList[idx])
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
					go ethProcessTx(ctx, chDone, pClient, txList[idx])
					idx++
				}
			} else {
				if errNum > ethMaxRetryNum {
					return errors.New("ethMaxRetryNum exceeded")
				} else {
					errNum++
					go ethProcessTx(ctx, chDone, pClient, doneMsg.tx)
				}
			}

		case <-ctx.Done():
			// receive cancel
			return errors.New("canceled")
		}
	}
	/*/
	txLen := txList.Len()
	chDone := make(chan ethQueryResult, 256)

	for idx := 0; idx < txLen; idx++ {
		ethProcessTx(ctx, chDone, pClient, txList[idx])
	}

	return nil
	//*/
}

func ethProcessTx(ctx context.Context, chDone chan ethQueryResult, pClient *ethclient.Client, tx *types.Transaction) {
	hash := tx.Hash()
	to := tx.To()
	from, err := types.Sender(ethSigner, tx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethProcessTx", "TX:"+hash.Hex(), "- FAILED to get 'FROM' - type:", tx.Type())
	}

	var update bool
	err = nil
	if to == nil {
		utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTx", "TX:"+hash.Hex(), "- Contract Creation/Deploy", "From:"+from.Hex())
	} else {
		if len(tx.Data()) > 0 {
			// smart contract execution
			//utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTx", "Tx:"+hash.Hex(), "From:"+from.Hex(), "-> Contract:"+to.Hex(), "Val:"+tx.Value().String())

			// need to check whether 'to' is known/own contract
			// and from, tx.Data() as input
			// if yes, need to call updateDB
			if true {
				update, err = ethCheckReceipt(ctx, pClient, hash)
				if err == nil && update {
					err = ethUpdateDB(hash, &from, to, tx.Value())
				}
			}
		} else {
			// no contract
			//utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTx", "Tx:"+hash.Hex(), "From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+tx.Value().String())

			// need to check whether 'to' is members' account
			// if yes, need to call updateDB
			if true {
				update, err = ethCheckReceipt(ctx, pClient, hash)
				if err == nil && update {
					err = ethUpdateDB(hash, &from, to, tx.Value())
				}
			}
		}
	}

	chDone <- ethQueryResult{tx, err}
}

func ethCheckReceipt(ctx context.Context, pClient *ethclient.Client, txHash common.Hash) (bool, error) { // (needUpdateDB bool, err error)
	newCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	receipt, err := pClient.TransactionReceipt(newCtx, txHash)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethCheckReceipt->TransactionReceipt", "TX:"+txHash.Hex(), "- Failed to get receipt. ERR:"+err.Error())
		return false, err
	}

	if receipt.Status == 0 {
		utility.PrintLog(bcncommon.SystemLogTrace, "ethCheckReceipt", "TX:"+txHash.Hex(), "- receipt status is FAILED... ignoring")
		return false, nil
	}

	return true, nil
}

func ethUpdateDB(txHash common.Hash, from *common.Address, to *common.Address, value *big.Int) error {
	utility.PrintLog(bcncommon.SystemLogTrace, "ethUpdateDB", "[DB] Tx:"+txHash.Hex(), "From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+value.String())

	return nil
}
