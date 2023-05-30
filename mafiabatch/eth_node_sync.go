package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
	"gorm.io/gorm"
)

const ethSyncPeriod = 24 * time.Second
const ethSyncPeriodFast = 2 * time.Second
const ethSyncPeriodError = 3 * time.Second
const ethSyncPeriodRecon = time.Minute

const ethBlockNum2Process = 10
const ethBlockNum2ProcessFast = 8
const ethSafeBlkBufNum = 12 // 12 blocks = 144 seconds
const ethNodeSyncRtnNum = 64
const ethRetryThr = 3
const ethReconThr = uint8(30)

type ethNodeSyncCtx struct {
	bachExecCd      string
	blockNum        uint64
	account         *blkchnAccountInfo
	bcNodeCumErrNum uint8
	dbErrFlag       bool
}

type ethProcResult struct {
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
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthNodeSync->BlockNumber", err)
			return nil, err
		}

		// make some buffer to prevent a timing issue between batch server and api server
		blkNum -= ethSafeBlkBufNum
	} else {
		blkNum, err = strconv.ParseUint(blkNumStr, 10, 64)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthNodeSync->ParseUint", err)
			return nil, err
		}
	}

	account := getBlkchnAccountInfo(blkchnDvCdEth)
	if account == nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthNodeSync->getBlkchnAccountInfo", "failed to get account info handler")
		return nil, errors.New("failed to get account info handler")
	}

	w, err = b.NewTimerWork(ethSyncPeriodFast, ethNodeSyncTimerFunc, workName) // use short period at the beginning
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthNodeSync->NewTimerWork", err)
		return nil, err
	}

	arg := ethNodeSyncCtx{bachExecCd, blkNum, account, 0, false}
	w.SetArg(&arg)

	return w, err
}

func ethNodeSyncTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	workCtx := w.GetArg().(*ethNodeSyncCtx)

	if workCtx.dbErrFlag {
		dbErr := updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.blockNum, 10))
		if dbErr == nil {
			workCtx.dbErrFlag = false
		} else {
			return ethSyncPeriodError, dbErr
		}
	}

	if workCtx.bcNodeCumErrNum >= ethReconThr {
		if workCtx.bcNodeCumErrNum == ethReconThr {
			workCtx.bcNodeCumErrNum++
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "ethNodeSyncTimerFunc", "[FATAL] no response from eth node server")
		}

		utility.PrintLog(nil, bcncommon.SystemLogError, "ethNodeSyncTimerFunc", "Recovering Eth connection...")

		var newClient *ethclient.Client
		var rpcClient *rpc.Client
		var err error
		url := w.MustGet("eth_url").(string)
		useConfig := utility.GetConfig()
		if len(useConfig.EthOrign) > 0 {
			rpcClient, err = rpc.Dial(url)
			if err == nil {
				rpcClient.SetHeader("Origin", useConfig.EthOrign)
				newClient = ethclient.NewClient(rpcClient)
			}
		} else {
			newClient, err = ethclient.Dial(url)
		}
		if err == nil {
			chainID, nodeErr := newClient.ChainID(ctx)
			if nodeErr == nil {
				utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "ethNodeSyncTimerFunc", "Connection RECOVERED!")

				workCtx.bcNodeCumErrNum = 0

				w.Use("eth", newClient)
				w.Use("eth_signer", types.LatestSignerForChainID(chainID))
			} else {
				utility.PrintLog(nil, bcncommon.SystemLogError, "ethNodeSyncTimerFunc->ChainID", nodeErr)
				return ethSyncPeriodRecon, nodeErr
			}
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "ethNodeSyncTimerFunc->Dial", err)
			return ethSyncPeriodRecon, err
		}
	}

	client := w.MustGet("eth").(*ethclient.Client)
	signer := w.MustGet("eth_signer").(types.Signer)

	latestBlockNum, err := client.BlockNumber(ctx)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethNodeSyncTimerFunc->BlockNumber", err)
		workCtx.bcNodeCumErrNum++
		return ethSyncPeriodError, err
	}

	// make some buffer to prevent a timing issue between batch server and api server
	latestBlockNum -= ethSafeBlkBufNum

	if latestBlockNum < workCtx.blockNum {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethNodeSyncTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< lastBlockNum:", workCtx.blockNum)
		return ethSyncPeriodError, errors.New("[FATAL] latest block number is smaller than last block number")
	} else if latestBlockNum == workCtx.blockNum {
		utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethNodeSyncTimerFunc", "No new block to process")
		return ethSyncPeriod, nil
	}

	var delay = ethSyncPeriod
	if latestBlockNum > (workCtx.blockNum + ethBlockNum2Process) {
		if latestBlockNum > (workCtx.blockNum + (20 * ethBlockNum2Process)) {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethNodeSyncTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-workCtx.blockNum)
			latestBlockNum = workCtx.blockNum + ethBlockNum2ProcessFast
		} else {
			latestBlockNum = workCtx.blockNum + ethBlockNum2Process
		}
		delay = ethSyncPeriodFast
	}

	utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethNodeSyncTimerFunc", "Processing Blocks", workCtx.blockNum+1, "~", latestBlockNum)

	for workCtx.blockNum < latestBlockNum {
		var pBlock *types.Block
		pBlock, err = client.BlockByNumber(ctx, new(big.Int).SetUint64(workCtx.blockNum+1))
		if err == nil {
			//utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethNodeSyncTimerFunc", "BlockNum:", workCtx.blockNum+1, "TxNum:", pBlock.Transactions().Len())

			err = ethProcessTransactions(w, ctx, client, workCtx.account, pBlock.Transactions(), time.Unix(int64(pBlock.Time()), 0), signer)
			if err == nil {
				workCtx.blockNum++
				workCtx.bcNodeCumErrNum = 0
			} else {
				utility.PrintLog(nil, bcncommon.SystemLogError, "ethNodeSyncTimerFunc->ethProcessTransactions", "Failed on BlockNum:", workCtx.blockNum+1, "ERR:", err)

				workCtx.bcNodeCumErrNum++
				delay = ethSyncPeriodError
				break
			}
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethNodeSyncTimerFunc->BlockByNumber", err)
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

	return delay, err
}

func ethProcessTransactions(w *batch.Work, ctx context.Context, client *ethclient.Client, account *blkchnAccountInfo, txList types.Transactions, timestamp time.Time, signer types.Signer) error {
	txLen := txList.Len()
	if txLen < 1 {
		//utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethProcessTransactions", "No transaction to process")
		return nil
	}

	//*
	var idx, doneNum, errNum int
	chDone := make(chan ethProcResult, ethNodeSyncRtnNum)

	if txLen >= ethNodeSyncRtnNum {
		for ; idx < ethNodeSyncRtnNum; idx++ {
			go ethProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp, signer)
		}
	} else {
		for ; idx < txLen; idx++ {
			go ethProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp, signer)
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
					go ethProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp, signer)
					idx++
				}
			} else {
				if errNum > ethRetryThr {
					return errors.New("ethRetryNum exceeded")
				} else {
					errNum++
					time.Sleep(10 * time.Millisecond)
					go ethProcessTx(w, ctx, chDone, client, account, doneMsg.tx, timestamp, signer)
				}
			}

		case <-ctx.Done():
			// receive cancel
			return errors.New("canceled")
		}
	}
	/*/
	chDone := make(chan ethProcResult, 256)

	for idx := 0; idx < txLen; idx++ {
		ethProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp, signer)
	}

	return nil
	//*/
}

func ethProcessTx(w *batch.Work, ctx context.Context, chDone chan ethProcResult, client *ethclient.Client, account *blkchnAccountInfo, tx *types.Transaction, timestamp time.Time, signer types.Signer) {
	hash := tx.Hash()
	to := tx.To()
	from, errTx := types.Sender(signer, tx)
	if errTx != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethProcessTx", "FAILED to get 'from' - type:", tx.Type(), "Ignoring... trsnId:", hash.Hex())
		chDone <- ethProcResult{tx, nil}
		return
	}

	var bSuc bool
	var err, errIgnr error
	if to == nil {
		//utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethProcessTx", "TX:"+hash.Hex(), "- Contract Creation", "From:"+from.Hex())
	} else {
		if len(tx.Data()) > 0 { // smart contract
			// we only concern known smart contracts!
			if isKnownSmctrt, smctrtRegId, smctrtNo, smctrtCd, coinTknCd, bCart, _ := account.isKnownSmctrt((*blkchnAddr)(to)); isKnownSmctrt {
				if parsed, _, newFrom, newTo, tknId, amount, trsnKindCd, parseErr := parseSmctrtInput(smctrtCd, tx.Data(), (*blkchnAddr)(&from)); parsed == parsingSuc {
					if isKnownFrom, _, isBizWlt := account.isKnownWlt(newFrom); !isKnownFrom { // when "from" is unknown
						if isKnownTo, toMmbRegId := account.isKnownMmbWlt(newTo); isKnownTo { // when "to" is known member
							bSuc, err = ethCheckReceipt(ctx, client, hash)
							if err == nil && bSuc { // process succeeded transaction only
								utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethProcessTx", "Tx:"+hash.Hex(), "Unknown-From:0x"+newFrom.String(), "-> To:0x"+newTo.String(), "Val:"+amount.String(), "Smctrt:"+to.Hex())

								if strings.Compare(trsnKindCd, trsnKindCdERC20) == 0 {
									errIgnr = insertCoinTknTrscInfo(w, blkchnDvCdEth, coinTknCd, trmsDvCdERC20, toMmbRegId, newFrom.String(), newTo.String(), to.Hex()[2:], smctrtNo, smctrtCd, hash.Hex()[2:], amount, timestamp)
								} else if strings.Compare(trsnKindCd, trsnKindCdNft) == 0 {
									if bCart {
										errIgnr = insertCartNftTrscInfo(w, blkchnDvCdEth, newFrom.String(), toMmbRegId, newTo.String(), smctrtRegId, to.Hex()[2:], smctrtNo, smctrtCd, hash.Hex()[2:], tknId, amount, timestamp)
									} else {
										errIgnr = insertUnionNftTrscInfo(w, blkchnDvCdEth, newFrom.String(), toMmbRegId, newTo.String(), smctrtRegId, to.Hex()[2:], smctrtNo, smctrtCd, hash.Hex()[2:], tknId, amount, timestamp)
									}
								} else {
									// should be failed on parsing... no chance to hit here
								}
							}
						}
					} else if isBizWlt { // when "from" is biz wallet
						//if isKnownTo, _, _ := account.isKnownWlt(newTo); !isKnownTo { // when "to" is unknown member
						//	errIgnr = checkInternalTranInfo(w, blkchnDvCdEth, trsnKindCd, smctrtCd, hash.Hex()[2:], newFrom.String())
						//}
					}
				} else {
					if parseErr != nil {
						utility.PrintLog(nil, bcncommon.SystemLogError, "ethProcessTx", "Failed to parse eth smctrt contract input: ", parseErr)
					} else {
						utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethProcessTx", "Unknown eth smctrt contract function detected")
					}
				}
			} else {
				// need to handle unknown (out of mafia system) contract case
			}
		} else { // coin transfer
			// we only concern "unknown 'from' and known 'to'" case
			if isKnownTo, toMmbRegId := account.isKnownMmbWlt((*blkchnAddr)(to)); isKnownTo { // when "to" is known member
				if isKnownFrom, _, _ := account.isKnownWlt((*blkchnAddr)(&from)); !isKnownFrom { // when "from" is unknown
					bSuc, err = ethCheckReceipt(ctx, client, hash)
					if err == nil && bSuc { // process succeeded transaction only
						utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethProcessTx", "Tx:"+hash.Hex(), "Unknown-From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+tx.Value().String())
						errIgnr = insertCoinTknTrscInfo(w, blkchnDvCdEth, coinTknCdEth, trmsDvCdCoin, toMmbRegId, from.Hex()[2:], to.Hex()[2:], "", "", "", hash.Hex()[2:], tx.Value(), timestamp)
					}
				}
			} else {
				//if isKnownFrom, _, isBizWlt := account.isKnownWlt((*blkchnAddr)(&from)); isKnownFrom && isBizWlt { // when "from" is known and bizWlt
				//	errIgnr = checkInternalTranInfo(w, blkchnDvCdEth, trsnKindCdCoin, "", hash.Hex()[2:], from.Hex()[2:])
				//}
			}
		}
	}

	_ = errIgnr // for future use

	chDone <- ethProcResult{tx, err}
}

func ethCheckReceipt(ctx context.Context, client *ethclient.Client, txHash common.Hash) (bool, error) { // (bSuc bool, err error)
	newCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	receipt, err := client.TransactionReceipt(newCtx, txHash)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethCheckReceipt->TransactionReceipt", "TX:"+txHash.Hex(), "- Failed to get receipt. ERR:"+err.Error())
		return false, err
	}

	if receipt.Status > 0 {
		return true, nil
	} else {
		return false, nil
	}
}
