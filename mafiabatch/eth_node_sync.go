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
	"gorm.io/gorm"
	"math/big"
	"strconv"
	"strings"
	"time"
)

const ethSyncPeriod = 5 * time.Second
const ethSyncPeriodFast = 20 * time.Millisecond
const ethSyncPeriodError = 3 * time.Second

const ethMaxBlockNum2Process = 20
const ethBufferBlockNum = 6 // 1 min
const ethMaxNodeQueryNum = 8
const ethMaxRetryNum = uint8(3)

type ethNodeSyncCtx struct {
	bachExecCd      string
	blockNum        uint64
	bcNodeCumErrNum uint8
	dbErrFlag       bool
	signer          types.Signer
}

type ethQueryResult struct {
	tx  *types.Transaction
	err error
}

func setWork4EthNodeSync(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	blkNumStr := workArg.(string)
	var blkNum uint64
	if strings.Compare(blkNumStr, "") == 0 {
		client := b.MustGet("eth").(*ethclient.Client)

		newCtx, cancel := context.WithTimeout(context.TODO(), 30*time.Second)
		defer cancel()

		blkNum, err = client.BlockNumber(newCtx)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4EthNodeSync->BlockNumber", err)
			return nil, err
		}

		// make some buffer to prevent a timing issue between batch server and api server
		blkNum -= ethBufferBlockNum
	} else {
		blkNum, err = strconv.ParseUint(blkNumStr, 10, 64)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "setWork4EthNodeSync->ParseUint", err)
			return
		}
	}

	arg := ethNodeSyncCtx{bachExecCd, blkNum, 0, false, nil}

	client := b.MustGet("eth").(*ethclient.Client)

	newCtx, cancel := context.WithTimeout(context.TODO(), 30*time.Second)
	defer cancel()

	chainID, nodeErr := client.ChainID(newCtx)
	if nodeErr == nil {
		arg.signer = types.LatestSignerForChainID(chainID)
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4EthNodeSync->ChainID", err)
		return nil, nodeErr
	}

	w, err = b.NewTimerWork(ethSyncPeriodFast, ethTimerFunc, workName) // use short period at the beginning
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4EthNodeSync->NewTimerWork", err)
		return w, err
	}

	w.SetArg(&arg)

	return w, err
}

func ethTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	workCtx := w.GetArg().(*ethNodeSyncCtx)

	if workCtx.dbErrFlag {
		dbErr := updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.blockNum, 10))
		if dbErr == nil {
			workCtx.dbErrFlag = false
		} else {
			return ethSyncPeriodError, dbErr
		}
	}

	// start recovering when ethCumErrNum is greater than ethMaxRetryNum.
	// connect to eth_url, then get new ethClient, and get new signer
	if workCtx.bcNodeCumErrNum > ethMaxRetryNum {
		utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc", "Recovering...")

		url := w.MustGet("eth_url").(string)
		newClient, err := ethclient.Dial(url)
		if err == nil {
			chainID, err := newClient.ChainID(ctx)
			if err == nil {
				utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc", "Connection RECOVERED!")

				workCtx.bcNodeCumErrNum = 0
				workCtx.signer = types.LatestSignerForChainID(chainID)

				w.Use("eth", newClient)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc->ChainID", err)
				return 5 * ethSyncPeriodError, err
			}
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc->Dial", err)
			return 5 * ethSyncPeriodError, err
		}
	}

	client := w.MustGet("eth").(*ethclient.Client)

	latestBlockNum, err := client.BlockNumber(ctx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc->BlockNumber", err)
		workCtx.bcNodeCumErrNum++
		return ethSyncPeriodError, err
	}

	// make some buffer to prevent a timing issue between batch server and api server
	latestBlockNum -= ethBufferBlockNum

	if latestBlockNum < workCtx.blockNum {
		utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< lastBlockNum:", workCtx.blockNum)
		return ethSyncPeriodError, errors.New("[FATAL] latest block number is smaller than last block number")
	} else if latestBlockNum == workCtx.blockNum {
		utility.PrintLog(bcncommon.SystemLogTrace, "ethTimerFunc", "No new block to process")
		return ethSyncPeriod, nil
	}

	var delay = ethSyncPeriod
	if latestBlockNum > (workCtx.blockNum + ethMaxBlockNum2Process) {
		if latestBlockNum > (workCtx.blockNum + (10 * ethMaxBlockNum2Process)) {
			utility.PrintLog(bcncommon.SystemLogWarn, "ethTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-workCtx.blockNum)
		}
		latestBlockNum = workCtx.blockNum + ethMaxBlockNum2Process
		delay = ethSyncPeriodFast
	}

	for workCtx.blockNum < latestBlockNum {
		pBlock, err := client.BlockByNumber(ctx, new(big.Int).SetUint64(workCtx.blockNum+1))
		if err == nil {
			utility.PrintLog(bcncommon.SystemLogTrace, "ethTimerFunc", "BlockNum:", workCtx.blockNum+1, "TxNum:", pBlock.Transactions().Len())

			if ethProcessTransactions(ctx, client, pBlock.Transactions(), workCtx.signer) == nil {
				workCtx.blockNum++
				workCtx.bcNodeCumErrNum = 0
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "ethTimerFunc->ethProcessTransactions", "Failed on BlockNum:", workCtx.blockNum+1, "ERR:", err)

				workCtx.bcNodeCumErrNum++
				delay = ethSyncPeriodError
				break
			}
		} else {
			utility.PrintLog(bcncommon.SystemLogWarn, "ethTimerFunc->BlockByNumber", err)
			workCtx.bcNodeCumErrNum++
			delay = ethSyncPeriodError
			break
		}
	}

	err = updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.blockNum, 10))
	if err != nil {
		workCtx.dbErrFlag = true
		delay = ethSyncPeriodError
	}

	return delay, nil
}

func ethProcessTransactions(ctx context.Context, client *ethclient.Client, txList types.Transactions, signer types.Signer) error {
	txLen := txList.Len()
	if txLen < 1 {
		//utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTransactions", "No transaction to process")
		return nil
	}

	//*
	var idx, doneNum int
	var errNum uint8
	chDone := make(chan ethQueryResult, ethMaxNodeQueryNum)

	if txLen >= ethMaxNodeQueryNum {
		for ; idx < ethMaxNodeQueryNum; idx++ {
			go ethProcessTx(ctx, chDone, client, txList[idx], signer)
		}
	} else {
		for ; idx < txLen; idx++ {
			go ethProcessTx(ctx, chDone, client, txList[idx], signer)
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
					go ethProcessTx(ctx, chDone, client, txList[idx], signer)
					idx++
				}
			} else {
				if errNum > ethMaxRetryNum {
					return errors.New("ethMaxRetryNum exceeded")
				} else {
					errNum++
					go ethProcessTx(ctx, chDone, client, doneMsg.tx, signer)
				}
			}

		case <-ctx.Done():
			// receive cancel
			return errors.New("canceled")
		}
	}
	/*/
	chDone := make(chan ethQueryResult, 256)

	for idx := 0; idx < txLen; idx++ {
		ethProcessTx(ctx, chDone, client, txList[idx])
	}

	return nil
	//*/
}

func ethProcessTx(ctx context.Context, chDone chan ethQueryResult, client *ethclient.Client, tx *types.Transaction, signer types.Signer) {
	hash := tx.Hash()
	to := tx.To()
	from, err := types.Sender(signer, tx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethProcessTx", "TX:"+hash.Hex(), "- FAILED to get 'FROM' - type:", tx.Type())
	}

	var update bool
	err = nil
	if to == nil {
		//utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTx", "TX:"+hash.Hex(), "- Contract Creation/Deploy", "From:"+from.Hex())
	} else {
		isToKnown, _, _ := haveEthAccount((*blkchnAddr)(to))
		isFromKnown, _, _ := haveEthAccount((*blkchnAddr)(&from))

		if isToKnown || isFromKnown {
			if len(tx.Data()) > 0 {
				if isKnownSmctrt, _, _ := haveEthSmctrt((*blkchnAddr)(to)); isKnownSmctrt {
					utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTx", "Tx:"+hash.Hex(), "From:"+from.Hex(), "-> Contract:"+to.Hex(), "Val:"+tx.Value().String())

					// need to check whether 'to' is known/own contract
					// and from, tx.Data() as input
					// if yes, need to call updateDB
					if false {
						update, err = ethCheckReceipt(ctx, client, hash)
						if err == nil && update {
							err = ethUpdateDB(hash, &from, to, tx.Value())
						}
					}
				} else {
					// need to handle unknown (out of mafia system) contract case
				}
			} else {
				// no contract
				utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTx", "Tx:"+hash.Hex(), "From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+tx.Value().String())

				// need to check whether 'to' is members' account
				// if yes, need to call updateDB
				if false {
					update, err = ethCheckReceipt(ctx, client, hash)
					if err == nil && update {
						err = ethUpdateDB(hash, &from, to, tx.Value())
					}
				}
			}
		}
	}

	chDone <- ethQueryResult{tx, err}
}

func ethCheckReceipt(ctx context.Context, client *ethclient.Client, txHash common.Hash) (bool, error) { // (needUpdateDB bool, err error)
	newCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	receipt, err := client.TransactionReceipt(newCtx, txHash)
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
	//utility.PrintLog(bcncommon.SystemLogTrace, "ethUpdateDB", "[DB] Tx:"+txHash.Hex(), "From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+value.String())

	return nil
}
