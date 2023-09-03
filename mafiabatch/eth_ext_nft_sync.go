package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/ethereumsdk/ethsdkservice"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"gorm.io/gorm"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

const ethExtNftSyncPeriod = 24 * time.Second
const ethExtNftSyncPeriodFast = 2 * time.Second
const ethExtNftSyncPeriodError = 3 * time.Second
const ethExtNftSyncBlockNum2Process = 8
const ethExtNftSyncRtnMax = 8

var ethTopics2Search [][]common.Hash

var ethERC721TransferHash common.Hash
var ethERC1155TransferSingleHash common.Hash
var ethERC1155TransferBatchHash common.Hash

type ethExtNftSyncCtx struct {
	bachExecCd   string
	lastBlockNum uint64
	account      *blkchnAccountInfo
	dbErrFlag    bool
}

func setWork4EthExtNftSync(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	ethERC721TransferHash = common.HexToHash(erc721TransferHexString)
	ethERC1155TransferSingleHash = common.HexToHash(erc1155TransferSingleHexString)
	ethERC1155TransferBatchHash = common.HexToHash(erc1155TransferBatchHexString)

	ethTopicList := []common.Hash{ethERC721TransferHash, ethERC1155TransferSingleHash, ethERC1155TransferBatchHash}
	ethTopics2Search = [][]common.Hash{ethTopicList}

	lastBlockNumStr := workArg.(string)
	var lastBlockNum uint64
	if strings.Compare(lastBlockNumStr, "") != 0 {
		lastBlockNum, err = strconv.ParseUint(lastBlockNumStr, 10, 64)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthExtNftSync->ParseUint", err)
			return nil, err
		}
	} else {
		client := b.MustGet("eth").(*ethclient.Client)

		lastBlockNum, err = ethsdkservice.GetLatestBlockNumber(client, nil)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthExtNftSync->GetLatestBlockNumber", err)
			return nil, err
		}

		// make some delay to prevent a timing issue between batch server and api server
		lastBlockNum -= ethSafeBlkBufNum
	}

	account := getBlkchnAccountInfo(blkchnDvCdEth)
	if account == nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthExtNftSync->getBlkchnAccountInfo", "failed to get account info handler")
		return nil, errors.New("failed to get account info handler")
	}

	w, err = b.NewTimerWork(time.Second, ethExtNftSyncTimerFunc, workName)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthExtNftSync->NewTimerWork", err)
		return w, err
	}

	arg := ethExtNftSyncCtx{bachExecCd, lastBlockNum, account, false}
	w.SetArg(&arg)

	return w, err
}

func ethExtNftSyncTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	workCtx := w.GetArg().(*ethExtNftSyncCtx)
	if workCtx == nil {
		return ethExtNftSyncPeriodError, errors.New("WorkCtx is not ready")
	}

	if workCtx.dbErrFlag {
		dbErr := updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.lastBlockNum, 10))
		if dbErr == nil {
			workCtx.dbErrFlag = false
		} else {
			return ethExtNftSyncPeriodError, dbErr
		}
	}

	client := w.MustGet("eth").(*ethclient.Client)
	account := workCtx.account

	latestBlockNum, err := ethsdkservice.GetLatestBlockNumber(client, ctx)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethExtNftSyncTimerFunc->GetLatestBlockNumber", err)
		return ethExtNftSyncPeriodError, err
	}

	// make some buffer to prevent a timing issue between batch server and api server
	latestBlockNum -= ethSafeBlkBufNum

	if latestBlockNum < workCtx.lastBlockNum {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethExtNftSyncTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< lastBlockNum:", workCtx.lastBlockNum)
		return ethExtNftSyncPeriod, errors.New("[FATAL] latest block number is smaller than last block number")
	} else if latestBlockNum == workCtx.lastBlockNum {
		utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethExtNftSyncTimerFunc", "No new block to process")
		return ethExtNftSyncPeriod, nil
	}

	var delay = ethExtNftSyncPeriod
	if latestBlockNum > (workCtx.lastBlockNum + ethExtNftSyncBlockNum2Process) {
		if latestBlockNum > (workCtx.lastBlockNum + (20 * ethExtNftSyncBlockNum2Process)) {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethExtNftSyncTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-workCtx.lastBlockNum)
			latestBlockNum = workCtx.lastBlockNum + ethExtNftSyncBlockNum2Process
			delay = ethExtNftSyncPeriodFast
		} else {
			latestBlockNum = workCtx.lastBlockNum + ethExtNftSyncBlockNum2Process
		}
	}

	var eventLogs []types.Log
	query := ethereum.FilterQuery{
		Topics:    ethTopics2Search,
		FromBlock: new(big.Int).SetUint64(workCtx.lastBlockNum + 1),
		ToBlock:   new(big.Int).SetUint64(latestBlockNum),
	}

	trial := 1
	for {
		eventLogs, err = client.FilterLogs(ctx, query)
		if err == nil {
			break
		} else if strings.Contains(err.Error(), "query returned more than ") {
			if (workCtx.lastBlockNum + 1) == latestBlockNum {
				// need admin alarm
				utility.PrintLog(nil, bcncommon.SystemLogError, "ethExtNftSyncTimerFunc", "Failed to process block num:", latestBlockNum, " ERR:", err)
				break
			} else {
				latestBlockNum -= (latestBlockNum - workCtx.lastBlockNum) / 2
				query.ToBlock = new(big.Int).SetUint64(latestBlockNum)
			}
		} else {
			if trial >= 3 {
				return ethExtNftSyncPeriodError, err
			} else {
				trial++
				time.Sleep(3 * time.Second)
			}
		}
	}

	utility.PrintLog(nil, bcncommon.SystemLogTrace, "ethExtNftSyncTimerFunc", "Processing Blocks", workCtx.lastBlockNum+1, "~", latestBlockNum, " topicsFound:", len(eventLogs))

	var from, to common.Address
	var tknId, value [][]byte
	var smctrtType string
	var known bool

	nftList := make([]nftInfoType, 0, len(eventLogs))
	for _, log := range eventLogs {
		if log.Removed {
			continue // ignoring removed log
		}

		switch log.Topics[0] {
		case ethERC721TransferHash:
			if len(log.Topics) == 4 {
				from = common.BytesToAddress(log.Topics[1].Bytes())
				to = common.BytesToAddress(log.Topics[2].Bytes())
			} else {
				continue
			}

		case ethERC1155TransferSingleHash:
			from = common.BytesToAddress(log.Topics[2].Bytes())
			to = common.BytesToAddress(log.Topics[3].Bytes())

		case ethERC1155TransferBatchHash:
			from = common.BytesToAddress(log.Topics[2].Bytes())
			to = common.BytesToAddress(log.Topics[3].Bytes())

		default:
			continue
		}

		// for test only
		//to = common.HexToAddress("154168080A9CCb178DeDF02A498A97e5E5D7788a")

		if known, _ = account.isKnownMmbWlt((*blkchnAddr)(&to)); known { // when "to" is known
			if known, _, _, _, _, _, _ = account.isKnownSmctrt((*blkchnAddr)(&log.Address)); !known { // when "smart contract address" is unknown
				if known, _, _ = account.isKnownWlt((*blkchnAddr)(&from)); !known { // when "from" is unknown
					switch log.Topics[0] {
					case ethERC721TransferHash:
						smctrtType = smctrtTpERC721
						tknId = make([][]byte, 1, 1)
						value = make([][]byte, 1, 1)
						tknId[0] = log.Topics[3].Bytes()
						value[0] = value1

						msg := "BlockNum:" + strconv.FormatUint(log.BlockNumber, 10) + " [" + log.Address.String() + "] from:" + from.String() + " to:" + to.String() + " tknId:" + new(big.Int).SetBytes(tknId[0]).String() + " value:" + new(big.Int).SetBytes(value[0]).String()
						utility.PrintLog(nil, bcncommon.SystemLogTrace, "Tx721", msg)

					case ethERC1155TransferSingleHash:
						smctrtType = smctrtTpERC1155
						tknId = make([][]byte, 1, 1)
						value = make([][]byte, 1, 1)
						tknId[0] = log.Data[0:32]
						value[0] = value1

						msg := "BlockNum:" + strconv.FormatUint(log.BlockNumber, 10) + " [" + log.Address.String() + "] from:" + from.String() + " to:" + to.String() + " tknId:" + new(big.Int).SetBytes(tknId[0]).String() + " value:" + new(big.Int).SetBytes(value[0]).String()
						utility.PrintLog(nil, bcncommon.SystemLogTrace, "TxSgl", msg)

					case ethERC1155TransferBatchHash:
						smctrtType = smctrtTpERC1155

						idPtr := new(big.Int).SetBytes(log.Data[0:32]).Uint64()
						valuePtr := new(big.Int).SetBytes(log.Data[32:64]).Uint64()

						idLen := new(big.Int).SetBytes(log.Data[idPtr : idPtr+32]).Uint64()
						valLen := new(big.Int).SetBytes(log.Data[valuePtr : valuePtr+32]).Uint64()

						if idLen > 20 || valLen > 20 {
							utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethExtNftSyncTimerFunc", "TransferBatch: too many transfer from outside. why?? ignoring it... trsnId:", log.TxHash.String())
							continue
						}

						if idLen == valLen {
							tknId = make([][]byte, idLen, idLen)
							value = make([][]byte, valLen, valLen)

							msg := "BlockNum:" + strconv.FormatUint(log.BlockNumber, 10) + " [" + log.Address.String() + "] from:" + from.String() + " to:" + to.String() + " batchNum:" + strconv.Itoa(int(idLen))
							utility.PrintLog(nil, bcncommon.SystemLogTrace, "TxBat", msg)

							for idx := uint64(0); idx < idLen; idx++ {
								idPtr += 32
								valuePtr += 32

								tknId[idx] = log.Data[idPtr : idPtr+32]
								value[idx] = log.Data[valuePtr : valuePtr+32]
							}
						} else {
							utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethExtNftSyncTimerFunc", "TransferBatch: ids-len and values-len are not the same... ignoring this event. trsnId:", log.TxHash.String())
							continue
						}

					default:
						continue
					}

					nftList = append(nftList, nftInfoType{log.TxHash.Hex()[2:], from.Hex()[2:], to.Hex()[2:], log.Address.Hex()[2:], tknId, nil, smctrtType})
				}
			}
		}
	}

	if len(nftList) > 0 {
		err = ethExtNftSyncProcessList(w, ctx, nftList)
		if err == nil {
			workCtx.lastBlockNum = latestBlockNum
		} else {
			return ethExtNftSyncPeriodError, err
		}
	} else {
		workCtx.lastBlockNum = latestBlockNum
	}

	err = updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.lastBlockNum, 10))
	if err != nil {
		workCtx.dbErrFlag = true
		delay = ethExtNftSyncPeriodError
	}

	return delay, err
}

func ethExtNftSyncProcessList(w *batch.Work, ctx context.Context, extNftList []nftInfoType) error {
	nftLen := len(extNftList)

	//*
	var idx, doneNum, errNum int
	chDone := make(chan extNftRtnResult, ethExtNftSyncRtnMax)

	for idx = 0; idx < nftLen && idx < ethExtNftSyncRtnMax; idx++ {
		go ethExtNftSyncProcess(w, ctx, &extNftList[idx], chDone)
	}

	for {
		select {
		case doneNft := <-chDone:
			if doneNft.err == nil {
				doneNum++
				if doneNum >= nftLen {
					return nil
				} else if idx < nftLen {
					go ethExtNftSyncProcess(w, ctx, &extNftList[idx], chDone)
					idx++
				}
			} else {
				if errNum > ethRetryThr {
					return errors.New("ethMaxRetryNum exceeded")
				} else {
					errNum++
					time.Sleep(10 * time.Millisecond)
					go ethExtNftSyncProcess(w, ctx, doneNft.info, chDone)
				}
			}

		case <-ctx.Done():
			// receive cancel
			return errors.New("canceled")
		}
	}
	/*/ // for test purpose (no goroutine)
	chDone := make(chan extNftRtnResult, 256)

	for idx := 0; idx < nftLen; idx++ {
		ethExtNftSyncProcess(w, ctx, &extNftList[idx], chDone)
	}

	return nil
	//*/
}

func ethExtNftSyncProcess(w *batch.Work, ctx context.Context, nftInfo *nftInfoType, chDone chan extNftRtnResult) {
	tokenUris, err := ethGetTokenUri(w, ctx, nftInfo.smctrt, nftInfo.smctrtType, nftInfo.tknIds)
	if err == nil {
		nftInfo.imageUris = make([]string, len(tokenUris), len(tokenUris))

		for idx, uri := range tokenUris {
			if strings.HasSuffix(uri, ".png") || strings.HasSuffix(uri, ".jpg") || strings.HasSuffix(uri, ".jpeg") || strings.HasSuffix(uri, ".gif") {
				// in case of... tokenUri is not uri of json file but imageUri itself
				nftInfo.imageUris[idx] = uri
			} else if strings.HasPrefix(uri, "data:image") {
				// need admin alarm
				// don't support embedded image in tokenUri... ignoring this case because it can't be processed
				utility.PrintLog(nil, bcncommon.SystemLogError, "ethExtNftSyncProcess", "failed to process this event log. trsnId:"+nftInfo.trsnId)
				nftInfo.imageUris[idx] = ""
			} else if strings.HasPrefix(uri, "data:application/json") {
				nftInfo.imageUris[idx], err = getImageUriFromJson(uri)
			} else {
				var bAccessFail bool
				trialCnt := 1
				for {
					nftInfo.imageUris[idx], err, bAccessFail = getImageUriFromTokenUri(uri)
					if err == nil {
						break
					} else if bAccessFail == false || trialCnt >= 3 {
						// ignoring this case because it can't be processed
						utility.PrintLog(nil, bcncommon.SystemLogError, "ethExtNftSyncProcess", "failed to get image url. trsnId:"+nftInfo.trsnId)
						break
					}

					trialCnt++
					time.Sleep(1000 * time.Millisecond)
				}
			}
		}
	} else {
		nftInfo.imageUris = make([]string, len(nftInfo.tknIds), len(nftInfo.tknIds))
		for idx := 0; idx < len(nftInfo.imageUris); idx++ {
			nftInfo.imageUris[idx] = ""
		}
	}

	errDb := insertNftInfoIntoDb(w, blkchnDvCdEth, nftInfo)
	if errDb != nil {
		chDone <- extNftRtnResult{nftInfo, errDb}
		return
	}

	chDone <- extNftRtnResult{nftInfo, nil}
	return
}

func ethGetTokenUri(w *batch.Work, ctx context.Context, smctrt string, smctrtType string, tknIds [][]byte) (tokenUris []string, err error) {
	var input []byte
	switch smctrtType {
	case smctrtTpERC721:
		input = makeTokenUriInput(funcSig4Erc721, tknIds[0])

	case smctrtTpERC1155:
		input = makeTokenUriInput(funcSig4Erc1155, tknIds[0])

	default:
		return nil, errors.New("unsupported smart contract type")
	}

	if input == nil {
		return nil, errors.New("wrong tknId format")
	}

	client := w.MustGet("eth").(*ethclient.Client)

	toAddr := common.HexToAddress(smctrt)
	callMsgData := ethereum.CallMsg{
		From:  common.Address{},
		To:    &toAddr,
		Value: big.NewInt(0),
		Data:  input,
	}

	ret, errCall := client.CallContract(ctx, callMsgData, nil)
	if errCall != nil {
		errMsg := strings.ToLower(errCall.Error())
		if strings.Contains(errMsg, "nonexistent token") {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethGetTokenUri", "NO token information from BC node. Is it burnt?")
		} else if strings.Contains(errMsg, "execution reverted") {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethGetTokenUri", "failed to get the token due to BC node's internal error... could be burnt")
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethGetTokenUri", "failed to get the token due to BC node's internal error. err:"+errMsg)
		}

		return nil, errCall
	}

	valuePtr := new(big.Int).SetBytes(ret[0:32]).Uint64()
	valueLen := new(big.Int).SetBytes(ret[valuePtr : valuePtr+32]).Uint64()
	if valueLen == 0 {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethGetTokenUri", "NO token information from BC node. Is it burnt?")
		return nil, errors.New("no token information from BC node (is it burnt?)")
	}

	tokenUriBase := string(ret[valuePtr+32 : valuePtr+32+valueLen])
	if len(tokenUriBase) <= 0 {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethGetTokenUri", "failed to parse tokenUri string")
		return nil, errors.New("failed to parse tokenUri string")
	}

	switch smctrtType {
	case smctrtTpERC721:
		tokenUris = make([]string, 1, 1)
		tokenUris[0] = tokenUriBase

	case smctrtTpERC1155:
		num := len(tknIds)
		tokenUris = make([]string, num, num)

		for idx := 0; idx < num; idx++ {
			tokenUris[idx] = strings.Replace(tokenUriBase, "{id}", new(big.Int).SetBytes(tknIds[idx]).String(), -1)
		}
	}

	return tokenUris, nil
}
