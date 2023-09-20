package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/polygonsdk/polygonsdkservice"
	"bcapi/lib/utility"
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gochain/gochain/v3/rpc"
	"github.com/gochain/web3"
	"gorm.io/gorm"
)

const polygonSyncPeriod = 11 * time.Second
const polygonSyncPeriodFast = 2 * time.Second
const polygonSyncPeriodError = 3 * time.Second
const polygonSyncPeriodRecon = time.Minute

const polygonBlockNum2Process = 27
const polygonBlockNum2ProcessFast = 55
const polygonSafeBlkBufNum = 128 // 128 blocks = 256 seconds
const polygonNodeSyncRtnNum = 32
const polygonRetryThr = 3
const polygonReconThr = uint8(30)

type polygonNodeSyncCtx struct {
	bachExecCd      string
	blockNum        uint64
	account         *blkchnAccountInfo
	bcNodeCumErrNum uint8
	dbErrFlag       bool
}

func setWork4PolygonNodeSync(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	var blkNum uint64

	blkNumStr := workArg.(string)
	if strings.Compare(blkNumStr, "") == 0 {
		client := b.MustGet("polygon").(web3.Client)

		blkNum, err = polygonsdkservice.GetLatestBlockNumber(client, nil)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4PolygonNodeSync->GetLatestBlockNumber", err)
			return nil, err
		}

		blkNum -= polygonSafeBlkBufNum
	} else {
		blkNum, err = strconv.ParseUint(blkNumStr, 10, 64)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4PolygonNodeSync->ParseUint", err)
			return nil, err
		}
	}

	w, err = b.NewTimerWork(polygonSyncPeriodFast, polygonNodeSyncTimerFunc, workName) // use short period at the beginning
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4PolygonNodeSync->NewTimerWork", err)
		return nil, err
	}

	account := getBlkchnAccountInfo(blkchnDvCdPolygon)
	if account == nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4PolygonNodeSync->getBlkchnAccountInfo", "failed to get account info handler")
		return nil, errors.New("failed to get account info handler")
	}

	arg := polygonNodeSyncCtx{bachExecCd, blkNum, account, 0, false}
	w.SetArg(&arg)

	return w, err
}

func polygonNodeSyncTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	arg := w.GetArg()
	if arg == nil {
		return time.Second, errors.New("arg is not set yet")
	}
	workCtx := arg.(*polygonNodeSyncCtx)

	if workCtx.dbErrFlag {
		dbErr := updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.blockNum, 10))
		if dbErr == nil {
			workCtx.dbErrFlag = false
		} else {
			return polygonSyncPeriodError, dbErr
		}
	}

	if workCtx.bcNodeCumErrNum >= polygonReconThr {
		if workCtx.bcNodeCumErrNum == polygonReconThr {
			workCtx.bcNodeCumErrNum++
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "polygonNodeSyncTimerFunc", "[FATAL] no response from polygon node server")
		}

		utility.PrintLog(nil, bcncommon.SystemLogError, "polygonNodeSyncTimerFunc", "Recovering Polygon connection...")

		rpcClient, err := rpc.Dial(w.MustGet("polygon_url").(string))
		if err == nil {
			if len(w.MustGet("polygon_origin").(string)) > 0 {
				rpcClient.SetHeader("Origin", w.MustGet("polygon_origin").(string))
			}

			newClient := web3.NewClient(rpcClient)

			var num uint64
			num, err = polygonsdkservice.GetLatestBlockNumber(newClient, nil)
			if err == nil && num > workCtx.blockNum {
				utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "polygonNodeSyncTimerFunc", "Connection RECOVERED! [polygon]")

				workCtx.bcNodeCumErrNum = 0
				w.Use("polygon", newClient)
			} else {
				utility.PrintLog(nil, bcncommon.SystemLogError, "polygonNodeSyncTimerFunc->GetLatestBlockNumber", "failed to get latest blockNum. err:", err)
				return polygonSyncPeriodRecon, err
			}
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonNodeSyncTimerFunc->Dial", err)
			return polygonSyncPeriodRecon, err
		}
	}

	client := w.MustGet("polygon").(web3.Client)

	latestBlockNum, err := polygonsdkservice.GetLatestBlockNumber(client, ctx)
	if err != nil {
		if strings.Compare(err.Error(), "server returned non-empty transaction list but block header indicates no transactions") == 0 {
			// ignore this error since this is known polygon issue (not real error)
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "polygonNodeSyncTimerFunc->GetLatestBlockNumber", err)
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonNodeSyncTimerFunc->GetLatestBlockNumber", err)
			workCtx.bcNodeCumErrNum++
		}
		return polygonSyncPeriodError, err
	}

	// make some buffer to prevent a timing issue between batch server and api server
	latestBlockNum -= polygonSafeBlkBufNum

	if latestBlockNum < workCtx.blockNum {
		if (workCtx.blockNum - latestBlockNum) >= (polygonSafeBlkBufNum / 2) {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonNodeSyncTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< lastBlockNum:", workCtx.blockNum, " Reorg happened with big depth.")
			return polygonSyncPeriodError, errors.New("[FATAL] latest block number is smaller than last block number")
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "polygonNodeSyncTimerFunc", "latestBlockNum:", latestBlockNum, "< lastBlockNum:", workCtx.blockNum)
			return polygonSyncPeriod, nil
		}
	} else if latestBlockNum == workCtx.blockNum {
		utility.PrintLog(nil, bcncommon.SystemLogTrace, "polygonNodeSyncTimerFunc", "No new block to process")
		return polygonSyncPeriod, nil
	}

	var delay = polygonSyncPeriod
	if latestBlockNum > (workCtx.blockNum + polygonBlockNum2Process) {
		if latestBlockNum > (workCtx.blockNum + (20 * polygonBlockNum2Process)) {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "polygonNodeSyncTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-workCtx.blockNum)
			latestBlockNum = workCtx.blockNum + polygonBlockNum2ProcessFast
		} else {
			latestBlockNum = workCtx.blockNum + polygonBlockNum2Process
		}
		delay = polygonSyncPeriodFast
	}

	utility.PrintLog(nil, bcncommon.SystemLogTrace, "polygonNodeSyncTimerFunc", "Processing Blocks", workCtx.blockNum+1, "~", latestBlockNum)

	for workCtx.blockNum < latestBlockNum {
		var pBlock *web3.Block
		pBlock, err = polygonsdkservice.GetBlockByNumber(client, workCtx.blockNum+1, true, ctx)
		if err == nil {
			//utility.PrintLog(nil, bcncommon.SystemLogTrace, "polygonNodeSyncTimerFunc", "BlockNum:", workCtx.blockNum+1, "TxNum:", pBlock.TxCount())

			bcErr, dbErr := polygonProcessTransactions(w, ctx, client, workCtx.account, pBlock.TxDetails, pBlock.Timestamp)
			if bcErr == nil && dbErr == nil {
				workCtx.blockNum++
				workCtx.bcNodeCumErrNum = 0
			} else {
				if bcErr != nil {
					utility.PrintLog(nil, bcncommon.SystemLogError, "polygonNodeSyncTimerFunc->polygonProcessTransactions", "Failed on BlockNum:", workCtx.blockNum+1, "err:", bcErr)
					workCtx.bcNodeCumErrNum++
				} else {
					utility.PrintLog(nil, bcncommon.SystemLogError, "polygonNodeSyncTimerFunc->polygonProcessTransactions", "db error:", dbErr)
				}

				delay = polygonSyncPeriodError
				break
			}
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "polygonNodeSyncTimerFunc->GetBlockByNumber", err)

			if strings.Compare(err.Error(), "server returned non-empty transaction list but block header indicates no transactions") == 0 {
				// skip this block since this error happens when a block doesn't have any transaction
				workCtx.blockNum++
			} else {
				workCtx.bcNodeCumErrNum++
				delay = polygonSyncPeriodError
				break
			}
		}
	}

	err = updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.blockNum, 10))
	if err != nil {
		workCtx.dbErrFlag = true
		delay = polygonSyncPeriodError
	}

	return delay, err
}

func polygonProcessTransactions(w *batch.Work, ctx context.Context, client web3.Client, account *blkchnAccountInfo, txList []*web3.Transaction, timestamp time.Time) (bcErr error, dbErr error) {
	txLen := len(txList)
	if txLen < 1 {
		//utility.PrintLog(nil, bcncommon.SystemLogTrace, "polygonProcessTransactions", "No transaction to process")
		return nil, nil
	}

	//*
	var idx, doneNum, bcErrNum, dbErrNum int
	chDone := make(chan trsnProcResult, polygonNodeSyncRtnNum)

	if txLen >= polygonNodeSyncRtnNum {
		for ; idx < polygonNodeSyncRtnNum; idx++ {
			go polygonProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp)
		}
	} else {
		for ; idx < txLen; idx++ {
			go polygonProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp)
		}
	}

	for {
		select {
		case doneMsg := <-chDone:
			if doneMsg.bcErr == nil && doneMsg.dbErr == nil {
				doneNum++
				if doneNum >= txLen {
					return nil, nil
				} else if idx < txLen {
					go polygonProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp)
					idx++
				}
			} else if doneMsg.bcErr != nil {
				if bcErrNum >= polygonRetryThr {
					return doneMsg.bcErr, nil
				} else {
					bcErrNum++
					time.Sleep(100 * time.Millisecond)
					go polygonProcessTx(w, ctx, chDone, client, account, doneMsg.tx, timestamp)
				}
			} else { // if doneMsg.dbErr != nil {
				if dbErrNum >= polygonRetryThr {
					return nil, doneMsg.dbErr
				} else {
					dbErrNum++
					time.Sleep(100 * time.Millisecond)
					go polygonProcessTx(w, ctx, chDone, client, account, doneMsg.tx, timestamp)
				}
			}

		case <-ctx.Done():
			// receive cancel
			return errors.New("canceled"), errors.New("canceled")
		}
	}
	/*/ // for test purpose (no goroutine)
	chDone := make(chan trsnProcResult, 256)

	for idx := 0; idx < txLen; idx++ {
		polygonProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp)
	}

	return nil, nil
	//*/
}

func polygonProcessTx(w *batch.Work, ctx context.Context, chDone chan trsnProcResult, client web3.Client, account *blkchnAccountInfo, tx *web3.Transaction, timestamp time.Time) {
	if tx == nil {
		utility.PrintLog(nil, bcncommon.SystemLogFatal, "polygonProcessTx", "tx is nil")
		chDone <- trsnProcResult{tx, errors.New("tx is nil"), nil}
		return
	}

	var bcErr, dbErr error
	var receipt *web3.Receipt

	to := tx.To
	from := tx.From
	txHash := tx.Hash

	if to == nil {
		// Contract Creation: nothing to do
	} else {
		if len(tx.Input) > 0 { // smart contract
			if isKnownSmctrt, smctrtRegId, smctrtNo, smctrtCd, coinTknCd, bCart, _ := account.isKnownSmctrt((*blkchnAddr)(to)); isKnownSmctrt {
				if receipt, bcErr = polygonsdkservice.GetTransactionReceipt(client, txHash.Hex(), ctx); bcErr == nil && receipt.Status > 0 { // process succeeded transaction only
					if errParse, trsnKindCd, newFrom, newTo, tknId, amount := parsePlfrmSmctrtLog(receipt.Logs); errParse == nil {
						switch trsnKindCd {
						case trsnKindCdERC20, trsnKindCdNft:
							if isKnownFrom, _, _ := account.isKnownWlt(newFrom); !isKnownFrom { // when "from" is unknown
								if isKnownTo, toMmbRegId := account.isKnownMmbWlt(newTo); isKnownTo { // when "to" is known member
									utility.PrintLog(nil, bcncommon.SystemLogTrace, "polygonProcessTx", "Tx:"+txHash.Hex(), "Unknown-From:0x"+newFrom.String(), "-> To:0x"+newTo.String(), "Val:"+amount.String(), "Smctrt:"+to.Hex())

									if strings.Compare(trsnKindCd, trsnKindCdERC20) == 0 {
										dbErr = insertCoinTknTrscInfo(w, account.blkchnDvCd, coinTknCd, trmsDvCdERC20, toMmbRegId, newFrom.String(), newTo.String(), to.Hex()[2:], smctrtNo, smctrtCd, txHash.Hex()[2:], amount, timestamp)
									} else if strings.Compare(trsnKindCd, trsnKindCdNft) == 0 {
										if bCart {
											dbErr = insertCartNftTrscInfo(w, account.blkchnDvCd, newFrom.String(), toMmbRegId, newTo.String(), smctrtRegId, to.Hex()[2:], smctrtNo, smctrtCd, txHash.Hex()[2:], tknId, amount, timestamp)
										} else {
											dbErr = insertUnionNftTrscInfo(w, account.blkchnDvCd, newFrom.String(), toMmbRegId, newTo.String(), smctrtRegId, to.Hex()[2:], smctrtNo, smctrtCd, txHash.Hex()[2:], tknId, amount, timestamp)
										}
									}
								}
							}

						default: // trsnKindCdMint, trsnKindCdBurn, trsnKindCdOther
							// do nothing because we are looking for token/nft transfer event only
						}
					} else {
						bcErr = errParse
						utility.PrintLog(nil, bcncommon.SystemLogError, "polygonProcessTx", "Failed to parse smctrt log: ", errParse)
					}
				}
			}
		} else { // coin transfer
			// we only concern "unknown 'from' and known 'to'" case
			if isKnownTo, toMmbRegId := account.isKnownMmbWlt((*blkchnAddr)(to)); isKnownTo { // when "to" is known member
				if isKnownFrom, _, _ := account.isKnownWlt((*blkchnAddr)(&from)); !isKnownFrom { // when "from" is unknown
					if receipt, bcErr = polygonsdkservice.GetTransactionReceipt(client, txHash.Hex(), ctx); bcErr == nil && receipt.Status > 0 { // process succeeded transaction only
						utility.PrintLog(nil, bcncommon.SystemLogTrace, "polygonProcessTx", "Tx:"+txHash.Hex(), "Unknown-From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+tx.Value.String())
						dbErr = insertCoinTknTrscInfo(w, account.blkchnDvCd, blkchnCoinCd[account.blkchnDvCd], trmsDvCdCoin, toMmbRegId, from.Hex()[2:], to.Hex()[2:], "", "", "", txHash.Hex()[2:], tx.Value, timestamp)
					}
				}
			}
		}
	}

	chDone <- trsnProcResult{tx, bcErr, dbErr}
}
