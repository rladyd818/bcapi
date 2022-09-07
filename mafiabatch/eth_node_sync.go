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
	"github.com/go-redis/redis"
	"math/big"
	"time"
)

const ethSyncPeriod = 5 * time.Second
const ethSyncPeriodFast = 20 * time.Millisecond
const ethSyncPeriodError = 3 * time.Second

const ethMaxBlockNum2Process = 20
const ethMaxNodeQueryNum = 8
const ethMaxRetryNum = uint8(3)

const ethRedisKey string = "BAT_EthNodeSyncInfo"

type ethNodeSyncCtx struct {
	blockNum        uint64
	bcNodeCumErrNum uint8
	redisErrFlag    bool
	signer          types.Signer
}

type ethBlockInfo struct {
	BlockNum  uint64    `json:"block_num"`
	Time      time.Time `json:"time"`
	CumErrNum uint8     `json:"cum_err_num"`
}

type ethQueryResult struct {
	tx  *types.Transaction
	err error
}

func setWork4EthNodeSync(b *batch.Batch, tag string) (*batch.Work, error) {
	rClient := utility.RedisInit()
	if rClient == nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4EthNodeSync->RedisInit", "failed to initialize REDIS")
		return nil, errors.New("failed to initialize REDIS")
	}
	defer rClient.Close()

	var block ethBlockInfo
	err := rClient.GetKey(ethRedisKey, &block)
	if err == redis.Nil {
		client := b.MustGet("eth").(*ethclient.Client)

		newCtx, cancel := context.WithTimeout(context.TODO(), 10*time.Second)
		defer cancel()

		block.BlockNum, err = client.BlockNumber(newCtx)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4EthNodeSync->BlockNumber", err)
			return nil, err
		}

		//block.BlockNum = 10404500
		block.Time = time.Now()
		block.CumErrNum = 0

		err = rClient.SetKey(ethRedisKey, &block, 0)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4EthNodeSync->SetKey", err)
			return nil, err
		}
	} else if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4EthNodeSync->GetKey", err)
		return nil, err
	}

	arg := ethNodeSyncCtx{block.BlockNum, 0, false, nil}

	client := b.MustGet("eth").(*ethclient.Client)

	newCtx, cancel := context.WithTimeout(context.TODO(), 10*time.Second)
	defer cancel()

	chainID, err := client.ChainID(newCtx)
	if err == nil {
		arg.signer = types.LatestSignerForChainID(chainID)
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4EthNodeSync->ChainID", err)
		return nil, err
	}

	w, err := b.NewTimerWork(ethSyncPeriodFast, ethTimerFunc, tag) // use short period at the beginning
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4EthNodeSync->NewTimerWork", err)
		return nil, err
	}
	w.SetArg(&arg)

	return w, nil
}

func ethTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	workCtx := w.GetArg().(*ethNodeSyncCtx)

	if workCtx.redisErrFlag {
		block := ethBlockInfo{workCtx.blockNum, time.Now(), workCtx.bcNodeCumErrNum}
		redisErr := updateRedis(ethRedisKey, &block)
		if redisErr == nil {
			workCtx.redisErrFlag = false
		} else {
			return ethSyncPeriodError, redisErr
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

	block := ethBlockInfo{workCtx.blockNum, time.Now(), workCtx.bcNodeCumErrNum}
	redisErr := updateRedis(ethRedisKey, &block)
	if redisErr != nil {
		workCtx.redisErrFlag = true
		if err == nil {
			delay = ethSyncPeriodError
			err = redisErr
		}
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
