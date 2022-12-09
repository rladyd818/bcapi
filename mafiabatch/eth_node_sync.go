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
	"gorm.io/gorm"
)

const ethSyncPeriod = 12 * time.Second
const ethSyncPeriodFast = time.Second
const ethSyncPeriodError = 3 * time.Second

const ethBlockNum2Process = 2
const ethBlockNum2ProcessFast = 4
const ethBufferBlockNum = 5 // 60 secs
const ethNodeSyncRtnNum = 16
const ethRetryThr = 3
const ethReconThr = uint8(30)

type ethNodeSyncCtx struct {
	bachExecCd      string
	blockNum        uint64
	bcNodeCumErrNum uint8
	dbErrFlag       bool
	signer          types.Signer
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
			utility.PrintLog(bcncommon.SystemLogError, "setWork4EthNodeSync->BlockNumber", err)
			return nil, err
		}

		// make some buffer to prevent a timing issue between batch server and api server
		blkNum -= ethBufferBlockNum
	} else {
		blkNum, err = strconv.ParseUint(blkNumStr, 10, 64)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "setWork4EthNodeSync->ParseUint", err)
			return nil, err
		}
	}

	client := b.MustGet("eth").(*ethclient.Client)

	newCtx, cancel := context.WithTimeout(context.TODO(), 30*time.Second)
	defer cancel()

	chainID, nodeErr := client.ChainID(newCtx)
	if nodeErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4EthNodeSync->ChainID", nodeErr)
		return nil, nodeErr
	}

	w, err = b.NewTimerWork(ethSyncPeriodFast, ethNodeSyncTimerFunc, workName) // use short period at the beginning
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4EthNodeSync->NewTimerWork", err)
		return nil, err
	}

	arg := ethNodeSyncCtx{bachExecCd, blkNum, 0, false, types.LatestSignerForChainID(chainID)}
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

	if workCtx.bcNodeCumErrNum > ethReconThr {
		utility.PrintLog(bcncommon.SystemLogError, "ethNodeSyncTimerFunc", "Recovering Eth connection...")

		url := w.MustGet("eth_url").(string)
		newClient, err := ethclient.Dial(url)
		if err == nil {
			chainID, nodeErr := newClient.ChainID(ctx)
			if nodeErr == nil {
				utility.PrintLog(bcncommon.SystemLogInfo, "ethNodeSyncTimerFunc", "Connection RECOVERED!")

				workCtx.bcNodeCumErrNum = 0
				workCtx.signer = types.LatestSignerForChainID(chainID)

				w.Use("eth", newClient)
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "ethNodeSyncTimerFunc->ChainID", nodeErr)
				return 5 * ethSyncPeriodError, nodeErr
			}
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "ethNodeSyncTimerFunc->Dial", err)
			return 5 * ethSyncPeriodError, err
		}
	}

	client := w.MustGet("eth").(*ethclient.Client)

	latestBlockNum, err := client.BlockNumber(ctx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethNodeSyncTimerFunc->BlockNumber", err)
		workCtx.bcNodeCumErrNum++
		return ethSyncPeriodError, err
	}

	// make some buffer to prevent a timing issue between batch server and api server
	latestBlockNum -= ethBufferBlockNum

	if latestBlockNum < workCtx.blockNum {
		utility.PrintLog(bcncommon.SystemLogError, "ethNodeSyncTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< lastBlockNum:", workCtx.blockNum)
		return ethSyncPeriodError, errors.New("[FATAL] latest block number is smaller than last block number")
	} else if latestBlockNum == workCtx.blockNum {
		utility.PrintLog(bcncommon.SystemLogTrace, "ethNodeSyncTimerFunc", "No new block to process")
		return ethSyncPeriod, nil
	}

	var delay = ethSyncPeriod
	if latestBlockNum > (workCtx.blockNum + ethBlockNum2Process) {
		if latestBlockNum > (workCtx.blockNum + (20 * ethBlockNum2Process)) {
			utility.PrintLog(bcncommon.SystemLogWarn, "ethNodeSyncTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-workCtx.blockNum)
			latestBlockNum = workCtx.blockNum + ethBlockNum2ProcessFast
		} else {
			latestBlockNum = workCtx.blockNum + ethBlockNum2Process
		}
		delay = ethSyncPeriodFast
	}

	utility.PrintLog(bcncommon.SystemLogTrace, "ethNodeSyncTimerFunc", "Processing Blocks", workCtx.blockNum+1, "~", latestBlockNum)

	for workCtx.blockNum < latestBlockNum {
		var pBlock *types.Block
		pBlock, err = client.BlockByNumber(ctx, new(big.Int).SetUint64(workCtx.blockNum+1))
		if err == nil {
			//utility.PrintLog(bcncommon.SystemLogTrace, "ethNodeSyncTimerFunc", "BlockNum:", workCtx.blockNum+1, "TxNum:", pBlock.Transactions().Len())

			err = ethProcessTransactions(w, ctx, client, pBlock.Transactions(), time.Unix(int64(pBlock.Time()), 0), workCtx.signer)
			if err == nil {
				workCtx.blockNum++
				workCtx.bcNodeCumErrNum = 0
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "ethNodeSyncTimerFunc->ethProcessTransactions", "Failed on BlockNum:", workCtx.blockNum+1, "ERR:", err)

				workCtx.bcNodeCumErrNum++
				delay = ethSyncPeriodError
				break
			}
		} else {
			utility.PrintLog(bcncommon.SystemLogWarn, "ethNodeSyncTimerFunc->BlockByNumber", err)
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

func ethProcessTransactions(w *batch.Work, ctx context.Context, client *ethclient.Client, txList types.Transactions, timestamp time.Time, signer types.Signer) error {
	txLen := txList.Len()
	if txLen < 1 {
		//utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTransactions", "No transaction to process")
		return nil
	}

	//*
	var idx, doneNum, errNum int
	chDone := make(chan ethProcResult, ethNodeSyncRtnNum)

	if txLen >= ethNodeSyncRtnNum {
		for ; idx < ethNodeSyncRtnNum; idx++ {
			go ethProcessTx(w, ctx, chDone, client, txList[idx], timestamp, signer)
		}
	} else {
		for ; idx < txLen; idx++ {
			go ethProcessTx(w, ctx, chDone, client, txList[idx], timestamp, signer)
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
					go ethProcessTx(w, ctx, chDone, client, txList[idx], timestamp, signer)
					idx++
				}
			} else {
				if errNum > ethRetryThr {
					return errors.New("ethRetryNum exceeded")
				} else {
					errNum++
					time.Sleep(10 * time.Millisecond)
					go ethProcessTx(w, ctx, chDone, client, doneMsg.tx, timestamp, signer)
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
		ethProcessTx(w, ctx, chDone, client, txList[idx], timestamp, signer)
	}

	return nil
	//*/
}

func ethProcessTx(w *batch.Work, ctx context.Context, chDone chan ethProcResult, client *ethclient.Client, tx *types.Transaction, timestamp time.Time, signer types.Signer) {
	hash := tx.Hash()
	to := tx.To()
	from, errTx := types.Sender(signer, tx)
	if errTx != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethProcessTx", "FAILED to get 'from' - type:", tx.Type(), "Ignoring... trsnId:", hash.Hex())
		chDone <- ethProcResult{tx, nil}
		return
	}

	var bSuc bool
	var err, errIgnr error
	if to == nil {
		//utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTx", "TX:"+hash.Hex(), "- Contract Creation", "From:"+from.Hex())
	} else {
		if len(tx.Data()) > 0 { // smart contract
			// we only concern known smart contracts!
			if isKnownSmctrt, smctrtRegId, smctrtCd := haveEthSmctrt((*blkchnAddr)(to)); isKnownSmctrt {
				if parsed, _, newFrom, newTo, tknId, amount, trsnKindCd, parseErr := ethParseInput4NodeSync(smctrtCd, tx.Data(), &from); parsed == parsingSuc {
					if isKnownFrom, _, _ := haveEthAccount((*blkchnAddr)(&from)); !isKnownFrom { // when "from" is unknown
						if isKnownTo, toMmbRegId := haveEthMmbAccount((*blkchnAddr)(newTo)); isKnownTo { // when "to" is known member
							bSuc, err = ethCheckReceipt(ctx, client, hash)
							if err == nil && bSuc { // process succeeded transaction only
								utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTx", "Tx:"+hash.Hex(), "Unknown-From:"+newFrom.Hex(), "-> To:"+newTo.Hex(), "Val:"+amount.String(), "Smctrt:"+to.Hex())

								if strings.Compare(trsnKindCd, trsnKindCdERC20) == 0 {
									errIgnr = insertCoinTknTrscInfo(w, blkchnDvCdEth, coinTknCdEthMafi, trmsDvCdERC20, toMmbRegId, newFrom.Hex()[2:], newTo.Hex()[2:], to.Hex()[2:], hash.Hex()[2:], amount, timestamp)
								} else if strings.Compare(trsnKindCd, trsnKindCdNft) == 0 {
									errIgnr = insertNftTrscInfo(w, blkchnDvCdEth, newFrom.Hex()[2:], toMmbRegId, newTo.Hex()[2:], smctrtRegId, to.Hex()[2:], hash.Hex()[2:], tknId, amount, timestamp)
								} else {
									// should be failed on parsing... no chance to hit here
								}
							}
						}
					}
				} else {
					if parseErr != nil {
						utility.PrintLog(bcncommon.SystemLogError, "ethProcessTx", "Failed to parse eth smctrt contract input: ", parseErr)
					} else {
						utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTx", "Unknown eth smctrt contract function detected")
					}
				}
			} else {
				// need to handle unknown (out of mafia system) contract case
			}
		} else { // coin transfer
			// we only concern "unknown 'from' and known 'to'" case
			if isKnownTo, toMmbRegId := haveEthMmbAccount((*blkchnAddr)(to)); isKnownTo { // when "to" is known member
				if isKnownFrom, _, _ := haveEthAccount((*blkchnAddr)(&from)); !isKnownFrom { // when "from" is unknown
					bSuc, err = ethCheckReceipt(ctx, client, hash)
					if err == nil && bSuc { // process succeeded transaction only
						utility.PrintLog(bcncommon.SystemLogTrace, "ethProcessTx", "Tx:"+hash.Hex(), "Unknown-From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+tx.Value().String())
						errIgnr = insertCoinTknTrscInfo(w, blkchnDvCdEth, coinTknCdEth, trmsDvCdCoin, toMmbRegId, from.Hex()[2:], to.Hex()[2:], "", hash.Hex()[2:], tx.Value(), timestamp)
					}
				}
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
		utility.PrintLog(bcncommon.SystemLogError, "ethCheckReceipt->TransactionReceipt", "TX:"+txHash.Hex(), "- Failed to get receipt. ERR:"+err.Error())
		return false, err
	}

	if receipt.Status > 0 {
		return true, nil
	} else {
		return false, nil
	}
}

func ethParseInput4NodeSync(smctrtCd string, input []byte, from *common.Address) (parsed int, method uint32, parsedFrom *common.Address, parsedTo *common.Address, parsedId *big.Int, parsedAmount *big.Int, trsnKindCd string, err error) {
	if len(input) < 4 {
		return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data")
	}

	method = uint32(input[0])<<24 | uint32(input[1])<<16 | uint32(input[2])<<8 | uint32(input[3])

	switch method {
	case 0xa9059cbb: // function: transfer(0xa9059cbb) - 4bytes [0:4]
		// arg1: to address - 32bytes [4:36]
		// arg2: amount - 32bytes [36:68]
		// erc20 only

		if len(input) != 68 { // 4 + 32 + 32
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (eth) 'erc20:transfer' function")
		}

		var to common.Address
		parsedTo = &to

		parsedFrom = from
		parsedTo.SetBytes(input[4:36])
		parsedAmount = new(big.Int).SetBytes(input[36:68])
		trsnKindCd = trsnKindCdERC20
		parsed = parsingSuc

	case 0x23b872dd: // function: transferFrom(0x23b872dd) - 4bytes [0:4]
		// arg1: from address - 32bytes [4:36]
		// arg2: to address - 32bytes [36:68]
		// arg3: amount(when erc20)/id(when erc721) - 32bytes [68:100]
		// erc20, erc721

		if len(input) < 100 { // 4 + 32 + 32 + 32
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (eth) 'erc20/721:transferFrom' function")
		}

		var newFrom, to common.Address
		parsedFrom = &newFrom
		parsedTo = &to

		parsedFrom.SetBytes(input[4:36])
		parsedTo.SetBytes(input[36:68])
		if strings.Compare(smctrtCd, smctrtCdERC20) == 0 {
			parsedAmount = new(big.Int).SetBytes(input[68:100])
			trsnKindCd = trsnKindCdERC20
		} else { // smctrtCdERC721
			parsedId = new(big.Int).SetBytes(input[68:100])
			parsedAmount = big.NewInt(1)
			trsnKindCd = trsnKindCdNft
		}
		parsed = parsingSuc

	case 0xf242432a: // function: safeTransferFrom(0xf242432a) - 4bytes [0:4]
		// arg1: from address - 32bytes [4:36]
		// arg2: to address - 32bytes [36:68]
		// arg3: id - 32bytes [68:100]
		// arg4: amount - 32bytes [100:132] - erc1155 only
		// arg5: data - # bytes [132:] - optional
		// erc721(no amount arg), erc1155

		if strings.Compare(smctrtCd, smctrtCdERC721) == 0 && len(input) < 100 { // 4 + 32 + 32 + 32 + #
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (eth) 'erc721:safeTransferFrom' function")
		} else if len(input) < 132 { // 4 + 32 + 32 + 32 + 32 + #
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (eth) 'erc1155:safeTransferFrom' function")
		}

		var newFrom, to common.Address
		parsedFrom = &newFrom
		parsedTo = &to

		parsedFrom.SetBytes(input[4:36])
		parsedTo.SetBytes(input[36:68])
		parsedId = new(big.Int).SetBytes(input[68:100])
		if strings.Compare(smctrtCd, smctrtCdERC721) == 0 {
			parsedAmount = big.NewInt(1)
		} else {
			parsedAmount = new(big.Int).SetBytes(input[100:132])
		}
		trsnKindCd = trsnKindCdNft
		parsed = parsingSuc

	case 0x6112e8ac: // function: mint(0x6112e8ac) - 4bytes [0:4]
		// since input data don't have token ID, needs to parse event logs from receipt
		parsed = parsingReceipt
		trsnKindCd = trsnKindCdNft

	case 0xf5298aca: // function: burn(0xf5298aca) - 4bytes [0:4]
		// arg1: from address - 32bytes [4:36]
		// arg2: id - 32bytes [36:68]
		// arg3: amount - 32bytes [68:100]
		// erc1155

		var newFrom common.Address
		parsedFrom = &newFrom
		parsedFrom.SetBytes(input[4:36])

		parsedId = new(big.Int).SetBytes(input[36:68])
		parsedAmount = new(big.Int).SetBytes(input[68:100])

		trsnKindCd = trsnKindCdNft
		parsed = parsingSuc

	default:
		// unknown (or not need to parse) functions
		// do nothing, so it returns all default values including nil for error
		parsed = parsingFail
	}

	return
}
