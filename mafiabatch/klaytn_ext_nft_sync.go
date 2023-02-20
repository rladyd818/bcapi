package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	klaytnmodel "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"gorm.io/gorm"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/gochain/v3/core/types"
	"github.com/gochain/gochain/v3/rpc"
	"github.com/gochain/web3"
)

const klaytnExtNftSyncPeriod = 15 * time.Second
const klaytnExtNftSyncPeriodFast = 2 * time.Second
const klaytnExtNftSyncPeriodError = 3 * time.Second
const klaytnExtNftSyncBlockNum2Process = 30
const klaytnExtNftSyncBlockNum2ProcessFast = 50
const klaytnExtNftSyncDelay = 60 // 60 secs
const klaytnExtNftSyncReconThr = 30
const klaytnExtNftSyncRtnMax = 8

const erc721TransferHexString = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"        // Transfer(address,address,uint256)
const erc1155TransferSingleHexString = "0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62" // TransferSingle(address,address,address,uint256,uint256)
const erc1155TransferBatchHexString = "0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb"  // TransferBatch(address,address,address,uint256[],uint256[])

var funcSig4Erc721 = []byte{0xC8, 0x7B, 0x56, 0xDD}  // tokenURI(uint256)
var funcSig4Erc1155 = []byte{0x0E, 0x89, 0x34, 0x1C} // uri(uint256)

var value1 = []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}

var klaytnTopicList = []string{erc721TransferHexString, erc1155TransferSingleHexString, erc1155TransferBatchHexString}

// adding 3 nils to retrieve "4 indexed log" only
// (erc20's "Transfer" event has the same signature(topic) with erc721's, but it has "3 indexed log")
// furthermore, erc1155's "TransferSingle" and "TransferBatch" events have "4 indexed log" too.
// *** doesn't work on ethereum ***
var klaytnTopics2Search = [][]string{klaytnTopicList, nil, nil, nil}

var klaytnERC721TransferHash common.Hash
var klaytnERC1155TransferSingleHash common.Hash
var klaytnERC1155TransferBatchHash common.Hash

type extnNft struct {
	ExtnNftRegId string         `json:"external_nft_reg_id" gorm:"primary_key; column:extn_nft_reg_id"` //외부NFT등록ID
	ExtnNftNo    string         `json:"external_nft_number" gorm:"column:extn_nft_no"`                  //외부NFT번호
	ExtnNftStCd  string         `json:"external_nft_state_code" gorm:"column:extn_nft_st_cd"`           //외부NFT상태코드
	BlkchnDvCd   string         `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                 //블록체인구분코드
	SmctrtAddr   string         `json:"smartcontract_address" gorm:"column:smctrt_addr"`                //스마트컨트랙트주소
	TrmsWltAddr  string         `json:"tranmsn_wallet_address" gorm:"column:trms_wlt_addr"`             //전송지갑주소
	TrsnId       string         `json:"transaction_id" gorm:"column:trsn_id"`                           //트랜잭션ID
	NftTknId     string         `json:"nft_token_id" gorm:"column:nft_tkn_id"`                          //NFT토큰ID
	MmbRegId     string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                         //회원등록ID
	WltRegSeq    int64          `json:"wallet_reg_seq" gorm:"column:wlt_reg_seq"`                       //지갑등록SEQ
	ImgUrl       string         `json:"img_url" gorm:"column:img_url"`                                  //이미지URL
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                                 //등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                                      //등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                    //수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                                    //수정자
	Wdrwday      time.Time      `json:"withdrawalday" gorm:"column:wdrwday"`                            //출금일
	WdrwWltAddr  string         `json:"withdrawal_wallet_address" gorm:"column:wdrw_wlt_addr"`          //출금지갑주소
}

type klaytnExtNftSyncCtx struct {
	bachExecCd      string
	rClient         *rpc.Client
	lastBlockNum    uint64
	bcNodeCumErrNum uint8
	dbErrFlag       bool
}

type nftInfoType struct {
	trsnId     string
	from       string
	to         string
	smctrt     string
	tknIds     [][]byte
	imageUris  []string
	smctrtType string
}

type extNftRtnResult struct {
	info *nftInfoType
	err  error
}

type erc1155TokenJsonType struct { // erc1155 json type includes all erc721 json type items in it
	Name        string      `json:"name"`
	Decimals    uint64      `json:"decimals"`
	Description string      `json:"description"`
	Image       string      `json:"image"`
	Properties  interface{} `json:"properties"`
}

func setWork4KlaytnExtNftSync(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	klaytnERC721TransferHash = common.HexToHash(erc721TransferHexString)
	klaytnERC1155TransferSingleHash = common.HexToHash(erc1155TransferSingleHexString)
	klaytnERC1155TransferBatchHash = common.HexToHash(erc1155TransferBatchHexString)

	url := b.MustGet("klaytn_url").(string)
	rClient, rErr := rpc.Dial(url)
	if rErr != nil {
		return nil, rErr
	} else if rClient == nil {
		return nil, errors.New("failed to connect to klaytn node")
	}

	lastBlockNumStr := workArg.(string)
	var lastBlockNum uint64
	if strings.Compare(lastBlockNumStr, "") != 0 {
		lastBlockNum, err = strconv.ParseUint(lastBlockNumStr, 10, 64)
		if err != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "setWork4KlaytnExtNftSync->ParseUint", err)
			return nil, err
		}
	} else {
		client := b.MustGet("klaytn").(web3.Client)

		lastBlockNum, err = klaytnsdkservice.GetLatestBlockNumber(client, nil)
		if err != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "setWork4KlaytnExtNftSync->GetLatestBlockNumber", err)
			return nil, err
		}

		// make some delay to prevent a timing issue between batch server and api server
		lastBlockNum -= klaytnExtNftSyncDelay
	}

	w, err = b.NewTimerWork(time.Second, klaytnExtNftSyncTimerFunc, workName)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "setWork4KlaytnExtNftSync->NewTimerWork", err)
		return w, err
	}

	arg := klaytnExtNftSyncCtx{bachExecCd, rClient, lastBlockNum, 0, false}
	w.SetArg(&arg)

	return w, err
}

func klaytnExtNftSyncTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	workCtx := w.GetArg().(*klaytnExtNftSyncCtx)
	if workCtx == nil {
		return klaytnExtNftSyncPeriodError, errors.New("WorkCtx is not ready")
	}

	if workCtx.dbErrFlag {
		dbErr := updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.lastBlockNum, 10))
		if dbErr == nil {
			workCtx.dbErrFlag = false
		} else {
			return klaytnExtNftSyncPeriodError, dbErr
		}
	}

	if workCtx.bcNodeCumErrNum > klaytnExtNftSyncReconThr {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnExtNftSyncTimerFunc", "Recovering connection to klaytn node server ...")

		url := w.MustGet("klaytn_url").(string)
		newClient, err := rpc.Dial(url)
		if err == nil && newClient != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnExtNftSyncTimerFunc", "Connection RECOVERED!")

			workCtx.rClient = newClient
			workCtx.bcNodeCumErrNum = 0
		} else {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnExtNftSyncTimerFunc->Dial", err)
			return 2 * klaytnExtNftSyncPeriodError, err
		}
	}

	client := w.MustGet("klaytn").(web3.Client)

	latestBlockNum, err := klaytnsdkservice.GetLatestBlockNumber(client, ctx)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnExtNftSyncTimerFunc->GetLatestBlockNumber", err)
		workCtx.bcNodeCumErrNum++
		return klaytnExtNftSyncPeriodError, err
	}

	// make some buffer to prevent a timing issue between batch server and api server
	latestBlockNum -= klaytnExtNftSyncDelay

	if latestBlockNum < workCtx.lastBlockNum {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnExtNftSyncTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< lastBlockNum:", workCtx.lastBlockNum)
		return klaytnExtNftSyncPeriod, errors.New("[FATAL] latest block number is smaller than last block number")
	} else if latestBlockNum == workCtx.lastBlockNum {
		utility.PrintLog_Legacy(bcncommon.SystemLogTrace, "klaytnExtNftSyncTimerFunc", "No new block to process")
		return klaytnExtNftSyncPeriod, nil
	}

	var delay = klaytnExtNftSyncPeriod
	if latestBlockNum > (workCtx.lastBlockNum + klaytnExtNftSyncBlockNum2Process) {
		if latestBlockNum > (workCtx.lastBlockNum + (20 * klaytnExtNftSyncBlockNum2Process)) {
			utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "klaytnExtNftSyncTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-workCtx.lastBlockNum)
			latestBlockNum = workCtx.lastBlockNum + klaytnExtNftSyncBlockNum2ProcessFast
			delay = klaytnExtNftSyncPeriodFast
		} else {
			latestBlockNum = workCtx.lastBlockNum + klaytnExtNftSyncBlockNum2Process
		}
	}

	var eventLogs []types.Log
	eventLogs, err = klaytnsdkservice.GetLogs(workCtx.rClient, ctx, workCtx.lastBlockNum+1, latestBlockNum, nil, klaytnTopics2Search, nil)
	if err != nil {
		if strings.Compare(err.Error(), "query returned more than 10000 results") == 0 {
			for {
				latestBlockNum -= (latestBlockNum - workCtx.lastBlockNum) / 2
				eventLogs, err = klaytnsdkservice.GetLogs(workCtx.rClient, ctx, workCtx.lastBlockNum+1, latestBlockNum, nil, klaytnTopics2Search, nil)
				if err == nil {
					break
				} else if (workCtx.lastBlockNum+1) == latestBlockNum && strings.Compare(err.Error(), "query returned more than 10000 results") == 0 {
					// need admin alarm
					utility.PrintLog_Legacy(bcncommon.SystemLogTrace, "klaytnExtNftSyncTimerFunc", "Failed to process block num:", latestBlockNum, " ERR:", err)
					break
				} else if strings.Compare(err.Error(), "query returned more than 10000 results") != 0 {
					workCtx.bcNodeCumErrNum++
					return klaytnExtNftSyncPeriodError, err
				}
			}
		} else {
			workCtx.bcNodeCumErrNum++
			return klaytnExtNftSyncPeriodError, err
		}
	}

	utility.PrintLog_Legacy(bcncommon.SystemLogTrace, "klaytnExtNftSyncTimerFunc", "Processing Blocks", workCtx.lastBlockNum+1, "~", latestBlockNum, " topicsFound:", len(eventLogs))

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
		case klaytnERC721TransferHash:
			from = common.BytesToAddress(log.Topics[1].Bytes())
			to = common.BytesToAddress(log.Topics[2].Bytes())

		case klaytnERC1155TransferSingleHash:
			from = common.BytesToAddress(log.Topics[2].Bytes())
			to = common.BytesToAddress(log.Topics[3].Bytes())

		case klaytnERC1155TransferBatchHash:
			from = common.BytesToAddress(log.Topics[2].Bytes())
			to = common.BytesToAddress(log.Topics[3].Bytes())

		default:
			continue
		}

		// for test only
		//to = common.HexToAddress("0a6f659E766306AaEC732b7373DC9a1cd8611fAf")

		if known, _ = haveKlaytnMmbAccount((*blkchnAddr)(&to)); known { // when "to" is known
			if known, _, _, _ = haveKlaytnSmctrt((*blkchnAddr)(&log.Address)); !known { // when "smart contract address" is unknown
				if known, _, _ = haveKlaytnAccount((*blkchnAddr)(&from)); !known { // when "from" is unknown
					switch log.Topics[0] {
					case klaytnERC721TransferHash:
						smctrtType = smctrtTpERC721
						tknId = make([][]byte, 1, 1)
						value = make([][]byte, 1, 1)
						tknId[0] = log.Topics[3].Bytes()
						value[0] = value1

						msg := "BlockNum:" + strconv.FormatUint(log.BlockNumber, 10) + " [" + log.Address.String() + "] from:" + from.String() + " to:" + to.String() + " tknId:" + new(big.Int).SetBytes(tknId[0]).String() + " value:" + new(big.Int).SetBytes(value[0]).String()
						utility.PrintLog_Legacy(bcncommon.SystemLogTrace, "Tx721", msg)

					case klaytnERC1155TransferSingleHash:
						smctrtType = smctrtTpERC1155
						tknId = make([][]byte, 1, 1)
						value = make([][]byte, 1, 1)
						tknId[0] = log.Data[0:32]
						value[0] = value1

						msg := "BlockNum:" + strconv.FormatUint(log.BlockNumber, 10) + " [" + log.Address.String() + "] from:" + from.String() + " to:" + to.String() + " tknId:" + new(big.Int).SetBytes(tknId[0]).String() + " value:" + new(big.Int).SetBytes(value[0]).String()
						utility.PrintLog_Legacy(bcncommon.SystemLogTrace, "TxSgl", msg)

					case klaytnERC1155TransferBatchHash:
						smctrtType = smctrtTpERC1155

						idPtr := new(big.Int).SetBytes(log.Data[0:32]).Uint64()
						valuePtr := new(big.Int).SetBytes(log.Data[32:64]).Uint64()

						idLen := new(big.Int).SetBytes(log.Data[idPtr : idPtr+32]).Uint64()
						valLen := new(big.Int).SetBytes(log.Data[valuePtr : valuePtr+32]).Uint64()

						if idLen > 20 || valLen > 20 {
							utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "klaytnExtNftSyncTimerFunc", "TransferBatch: too many transfer from outside. why?? ignoring it... trsnId:", log.TxHash.String())
							continue
						}

						if idLen == valLen {
							tknId = make([][]byte, idLen, idLen)
							value = make([][]byte, valLen, valLen)

							msg := "BlockNum:" + strconv.FormatUint(log.BlockNumber, 10) + " [" + log.Address.String() + "] from:" + from.String() + " to:" + to.String() + " batchNum:" + strconv.Itoa(int(idLen))
							utility.PrintLog_Legacy(bcncommon.SystemLogTrace, "TxBat", msg)

							for idx := uint64(0); idx < idLen; idx++ {
								idPtr += 32
								valuePtr += 32

								tknId[idx] = log.Data[idPtr : idPtr+32]
								value[idx] = log.Data[valuePtr : valuePtr+32]
							}
						} else {
							utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "klaytnExtNftSyncTimerFunc", "TransferBatch: ids-len and values-len are not the same... ignoring this event. trsnId:", log.TxHash.String())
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
		err = klaytnExtNftSyncProcessList(w, ctx, nftList)
		if err == nil {
			workCtx.bcNodeCumErrNum = 0
			workCtx.lastBlockNum = latestBlockNum
		} else {
			workCtx.bcNodeCumErrNum++
			return klaytnExtNftSyncPeriodError, err
		}
	} else {
		workCtx.lastBlockNum = latestBlockNum
	}

	err = updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.lastBlockNum, 10))
	if err != nil {
		workCtx.dbErrFlag = true
		delay = klaytnExtNftSyncPeriodError
	}

	return delay, err
}

func klaytnExtNftSyncProcessList(w *batch.Work, ctx context.Context, extNftList []nftInfoType) error {
	nftLen := len(extNftList)

	//*
	var idx, doneNum, errNum int
	chDone := make(chan extNftRtnResult, klaytnExtNftSyncRtnMax)

	for idx = 0; idx < nftLen && idx < klaytnExtNftSyncRtnMax; idx++ {
		go klaytnExtNftSyncProcess(w, ctx, &extNftList[idx], chDone)
	}

	for {
		select {
		case doneNft := <-chDone:
			if doneNft.err == nil {
				doneNum++
				if doneNum >= nftLen {
					return nil
				} else if idx < nftLen {
					go klaytnExtNftSyncProcess(w, ctx, &extNftList[idx], chDone)
					idx++
				}
			} else {
				if errNum > klaytnRetryThr {
					return errors.New("klaytnMaxRetryNum exceeded")
				} else {
					errNum++
					time.Sleep(10 * time.Millisecond)
					go klaytnExtNftSyncProcess(w, ctx, doneNft.info, chDone)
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
		klaytnExtNftSyncProcess(w, ctx, &extNftList[idx], chDone)
	}

	return nil
	//*/
}

func klaytnExtNftSyncProcess(w *batch.Work, ctx context.Context, nftInfo *nftInfoType, chDone chan extNftRtnResult) {
	_ = ctx

	tokenUris, err := klaytnGetTokenUri(w, nftInfo.smctrt, nftInfo.smctrtType, nftInfo.tknIds)
	if err == nil {
		nftInfo.imageUris = make([]string, len(tokenUris), len(tokenUris))

		for idx, uri := range tokenUris {
			if strings.HasSuffix(uri, ".png") || strings.HasSuffix(uri, ".jpg") || strings.HasSuffix(uri, ".jpeg") || strings.HasSuffix(uri, ".gif") {
				// in case of... tokenUri is not uri of json file but imageUri itself
				nftInfo.imageUris[idx] = uri
			} else if strings.HasPrefix(uri, "data:image") {
				// need admin alarm
				// don't support embedded image in tokenUri... ignoring this case because it can't be processed
				utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnExtNftSyncProcess", "failed to process this event log. trsnId:"+nftInfo.trsnId)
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
						utility.PrintLog_Legacy(bcncommon.SystemLogError, "klaytnExtNftSyncProcess", "failed to get image url. trsnId:"+nftInfo.trsnId)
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

	errDb := insertNftInfoIntoDb(w, blkchnDvCdKlaytn, nftInfo)
	if errDb != nil {
		chDone <- extNftRtnResult{nftInfo, errDb}
		return
	}

	chDone <- extNftRtnResult{nftInfo, nil}
	return
}

func klaytnGetTokenUri(w *batch.Work, smctrt string, smctrtType string, tknIds [][]byte) (tokenUris []string, err error) {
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

	callMsgData := klaytnmodel.CallMsgData{
		Client:   w.MustGet("klaytn").(web3.Client),
		FromAddr: common.Address{},
		ToAddr:   common.HexToAddress(smctrt),
		Input:    input,
		Value:    big.NewInt(0),
	}

	ret, _, errCall := klaytnsdkutility.CallMsg(callMsgData)
	if errCall != nil {
		errMsg := strings.ToLower(errCall.Error())
		if strings.Contains(errMsg, "nonexistent token") {
			utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "klaytnGetTokenUri", "NO token information from BC node. Is it burnt?")
		} else if strings.Contains(errMsg, "execution reverted") {
			utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "klaytnGetTokenUri", "failed to get the token due to BC node's internal error... could be burnt")
		} else {
			utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "klaytnGetTokenUri", "failed to get the token due to BC node's internal error. err:"+errMsg)
		}

		return nil, errCall
	}

	valuePtr := new(big.Int).SetBytes(ret[0:32]).Uint64()
	valueLen := new(big.Int).SetBytes(ret[valuePtr : valuePtr+32]).Uint64()
	if valueLen == 0 {
		utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "klaytnGetTokenUri", "NO token information from BC node. Is it burnt?")
		return nil, errors.New("no token information from BC node (is it burnt?)")
	}

	tokenUriBase := string(ret[valuePtr+32 : valuePtr+32+valueLen])
	if len(tokenUriBase) <= 0 {
		utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "klaytnGetTokenUri", "failed to parse tokenUri string")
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

func getImageUriFromTokenUri(tokenUri string) (imageUri string, err error, bAccessFail bool) { // bAccessFail is set in case of timeout, not found
	timeoutVal := 15 * time.Second

	// change ipfs address to http proxy
	if len(tokenUri) >= 7 && strings.Compare(strings.ToLower(tokenUri[0:7]), "ipfs://") == 0 {
		tokenUri = "https://ipfs.io/ipfs/" + tokenUri[7:]
		timeoutVal = 20 * time.Second
	}

	req, hErr := http.NewRequest("GET", tokenUri, nil)
	if hErr != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "getImageUriFromTokenUri", hErr)
		return "[FAILED TO GET JSON]", hErr, false
	}

	client := &http.Client{Timeout: timeoutVal}
	resp, reqErr := client.Do(req)
	if reqErr != nil {
		errMsg := strings.ToLower(reqErr.Error())
		if strings.Contains(errMsg, "deadline exceeded") {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "getImageUriFromTokenUri", reqErr)
			return "", reqErr, true
		} else if strings.Contains(errMsg, "too many requests") {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "getImageUriFromTokenUri", reqErr)
			return "", reqErr, true
		} else {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "getImageUriFromTokenUri", reqErr)
			return "[FAILED TO GET JSON]", reqErr, false
		}
	}

	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "getImageUriFromTokenUri", "failed to close http connection. err:", errClose)
		}
	}()

	switch resp.StatusCode {
	case 200:
		break

	case 403: // forbidden:
		utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "getImageUriFromTokenUri", "forbidden to download NFT token. could be private", tokenUri)
		return "", errors.New("forbidden"), false

	case 404: // not found
		utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "getImageUriFromTokenUri", "not found... failed to reach to NFT token.", tokenUri)
		return "", errors.New("not found"), false

	default:
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "getImageUriFromTokenUri", "failed to get NFT token.", resp.Status)
		return "", errors.New(resp.Status), false
	}

	var jsonToken erc1155TokenJsonType
	dec := json.NewDecoder(resp.Body)
	err = dec.Decode(&jsonToken)
	if err != nil {
		// need admin alarm
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "getImageUriFromTokenUri", "failed to decode NFT(token) info:", tokenUri, "err:", err)
		return "", err, false
	} else if strings.Compare(jsonToken.Image, "") == 0 {
		errMsg := "NO image uri info in the token:" + tokenUri
		utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "getImageUriFromTokenUri", errMsg)
		return "", nil, false
	} else if strings.HasPrefix(jsonToken.Image, "data:") {
		return "", nil, false
	}

	return jsonToken.Image, nil, false
}

func getImageUriFromJson(jsonStr string) (imageUri string, err error) {
	var jsonByte []byte
	if strings.HasPrefix(jsonStr, "data:application/json;utf8,") {
		jsonByte = []byte(jsonStr[len("data:application/json;utf8,"):])
	} else if strings.HasPrefix(jsonStr, "data:application/json;utf-8,") {
		jsonByte = []byte(jsonStr[len("data:application/json;utf-8,"):])
	} else if strings.HasPrefix(jsonStr, "data:application/json;base64,") {
		jsonByte, err = base64.StdEncoding.DecodeString(jsonStr[len("data:application/json;base64,"):])
		if err != nil {
			return "", errors.New("failed to decode json in token")
		}
	} else {
		jsonByte = []byte(jsonStr[len("data:application/json,"):])
	}

	var jsonToken erc1155TokenJsonType
	err = json.Unmarshal(jsonByte, &jsonToken)
	if err != nil {
		// need admin alarm
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "getImageUriFromJson", "failed to decode token json. err:", err)
		return "", err
	} else if strings.Compare(jsonToken.Image, "") == 0 {
		errMsg := "NO image uri info in the token json:"
		utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "getImageUriFromJson", errMsg)
		return "", nil
	} else if strings.HasPrefix(jsonToken.Image, "data:") {
		return "", nil
	}

	return jsonToken.Image, nil
}

func insertNftInfoIntoDb(w *batch.Work, blkchnDvCd string, nftInfo *nftInfoType) (err error) {
	db := w.MustGet("db").(*gorm.DB)

	var coinTknCd string
	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		coinTknCd = coinTknCdMafi
	case blkchnDvCdEth:
		coinTknCd = coinTknCdEth
	default:
		return errors.New("unsupported blkchnDvCd")
	}

	var existCheck struct {
		WltRegSeq int64     `gorm:"column:wlt_reg_seq"`
		MmbRegId  string    `gorm:"column:mmb_reg_id"`
		SvrTm     time.Time `gorm:"column:svr_tm"`
		ExistNum  int       `gorm:"column:exist_num"`
	}

	smctrtAddr := "0x" + nftInfo.smctrt

	dbFind := db.Table("mmb_wlt")
	dbFind = dbFind.Select("wlt_reg_seq, mmb_reg_id, now() AS svr_tm, (select count(*) from extn_nft where blkchn_dv_cd = ? AND trsn_id = ? AND smctrt_addr = ? AND nft_tkn_id = ?) AS exist_num", blkchnDvCd, nftInfo.trsnId, smctrtAddr, new(big.Int).SetBytes(nftInfo.tknIds[0]).String())
	dbFind = dbFind.Where("wlt_addr = ? AND coin_tkn_cd = ? AND wlt_st_cd = 'WL00100001'", nftInfo.to, coinTknCd)
	dbFind = dbFind.Find(&existCheck)
	if dbFind.Error != nil {
		return dbFind.Error
	} else if existCheck.ExistNum > 0 {
		utility.PrintLog_Legacy(bcncommon.SystemLogWarn, "insertNftInfoIntoDb", "Duplicate! seems like this transaction was already processed. trsnId:", nftInfo.trsnId)
		return nil
	}

	extNftInfo := make([]extnNft, len(nftInfo.imageUris), len(nftInfo.imageUris))
	for idx := 0; idx < len(extNftInfo); idx++ {
		extNftInfo[idx].ExtnNftRegId = utility.MakeBizID("EN", 4)
		extNftInfo[idx].ExtnNftNo = utility.MakeBizNumber("EC", 18)
		extNftInfo[idx].ExtnNftStCd = "NF01800001" //입금완료
		extNftInfo[idx].BlkchnDvCd = blkchnDvCd
		extNftInfo[idx].SmctrtAddr = smctrtAddr
		extNftInfo[idx].TrmsWltAddr = nftInfo.to
		extNftInfo[idx].TrsnId = nftInfo.trsnId
		extNftInfo[idx].NftTknId = new(big.Int).SetBytes(nftInfo.tknIds[idx]).String()
		extNftInfo[idx].MmbRegId = existCheck.MmbRegId
		extNftInfo[idx].WltRegSeq = existCheck.WltRegSeq
		extNftInfo[idx].ImgUrl = nftInfo.imageUris[idx]
		extNftInfo[idx].Regdt = existCheck.SvrTm
		//extNftInfo[idx].Regr
		//extNftInfo[idx].Moddt
		//extNftInfo[idx].Modifr
		extNftInfo[idx].Wdrwday = existCheck.SvrTm
		extNftInfo[idx].WdrwWltAddr = nftInfo.from
	}

	dbCreate := db.Table("extn_nft").Create(extNftInfo)
	if dbCreate.Error != nil {
		return dbCreate.Error
	}

	return nil
}

func makeTokenUriInput(funcSig, src []byte) []byte {
	dst := make([]byte, 36, 36)

	sigLen := len(funcSig)
	if len(src) > (len(dst) - sigLen) {
		return nil //errors.New("dst buffer is shorter than the src buffer")
	}

	for idx := 0; idx < sigLen; idx++ {
		dst[idx] = funcSig[idx]
	}

	for idx := 0; idx < len(src); idx++ {
		dst[sigLen+idx] = src[idx]
	}

	return dst
}
