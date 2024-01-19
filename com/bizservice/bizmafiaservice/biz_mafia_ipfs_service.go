package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiaipfs "bcapi/com/bizmodels/mafia/ipfs"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiaipfs "bcapi/database/dbmodels/mafia/ipfs"
	klaytnmodel "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/big"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gochain/web3"
	"gorm.io/gorm"
)

const (
	ipfsAbi    = `[{"inputs":[],"stateMutability":"nonpayable","type":"constructor"},{"inputs":[{"internalType":"string","name":"cid","type":"string"}],"name":"getFileInfoWithCID","outputs":[{"internalType":"string","name":"","type":"string"},{"internalType":"address","name":"","type":"address"},{"internalType":"address","name":"","type":"address"},{"internalType":"bool","name":"","type":"bool"},{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"string","name":"cid","type":"string"}],"name":"getOwnerUKeyWithCID","outputs":[{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"string","name":"cid","type":"string"}],"name":"getReceiverUKeyWithCID","outputs":[{"internalType":"string","name":"","type":"string"},{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"},{"inputs":[],"name":"getUKey","outputs":[{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"string","name":"cid","type":"string"}],"name":"receiveFileOwnership","outputs":[],"stateMutability":"nonpayable","type":"function"},{"inputs":[{"internalType":"string","name":"cid","type":"string"}],"name":"registerFile","outputs":[],"stateMutability":"nonpayable","type":"function"},{"inputs":[{"internalType":"string","name":"uKey","type":"string"}],"name":"registerUser","outputs":[],"stateMutability":"nonpayable","type":"function"},{"inputs":[{"internalType":"string","name":"cid","type":"string"},{"internalType":"address","name":"receiver","type":"address"},{"internalType":"string","name":"fileKey","type":"string"}],"name":"transferFileOwnership","outputs":[],"stateMutability":"nonpayable","type":"function"}]`
	smctrtAddr = "0x9531Dc1BE33DC9d3B03d3f8dFBd2B0623547FA41"
)

// IPFSAccountCreReqInfo : IPFS 계정 생성
// @Summary : IPFS에 계정을 생성한다
// @Description :
func IPFSAccountCreReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaipfs.IPFSAccountCre, client web3.Client) (bool, string, string, bmlmafiaipfs.IPFSAccountCreRes) {
	var ret bmlmafiaipfs.IPFSAccountCreRes

	req, err := http.NewRequest(http.MethodPost, "ipfs server url/account", nil)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->http.NewRequest", err.Error())
		return false, "", "IPFS 계정 생성에 실패하였습니다.", bmlmafiaipfs.IPFSAccountCreRes{}
	}

	// 요청 헤더 정의
	req.Header.Add("Content-Type", "application/json")

	httpClient := &http.Client{}
	res, err := httpClient.Do(req)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->httpClient.Do", err.Error())
		return false, "", "IPFS 계정 생성에 실패하였습니다.", bmlmafiaipfs.IPFSAccountCreRes{}
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->io.ReadAll", err.Error())
		return false, "", "IPFS 계정 생성에 실패하였습니다.", bmlmafiaipfs.IPFSAccountCreRes{}
	}

	if res.StatusCode != 200 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->res.StatusCode", err.Error())
		return false, "", "IPFS 계정 생성에 실패하였습니다.", bmlmafiaipfs.IPFSAccountCreRes{}
	}

	if err := json.Unmarshal(body, &ret); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->json.Unmarshal", err.Error())
		return false, "", "IPFS 계정 생성에 실패하였습니다.", bmlmafiaipfs.IPFSAccountCreRes{}
	}

	if len(ret.Prvkey) > 0 && len(ret.WltAddr) > 0 {
		// 새로 생성된 IPFS 계정 정보
		ipfsMmbWltInfo := dbmlmafiaipfs.IpfsMmbWlt{
			MmbRegId: pMmbInfo.MmbRegId,
			WltAddr:  ret.WltAddr,
			Prvkey:   ret.Prvkey,
		}

		if err := db.Create(&ipfsMmbWltInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->db.Create", err.Error())
			return false, "", "IPFS 계정 생성에 실패하였습니다.", bmlmafiaipfs.IPFSAccountCreRes{}
		}
	} else {
		return false, "", "IPFS 계정 생성에 실패하였습니다.", bmlmafiaipfs.IPFSAccountCreRes{}
	}

	// callMsgData := klaytnmodel.CallMsgData{
	// 	Client:   client,
	// 	FromAddr: common.HexToAddress(wltAddr),
	// 	ToAddr:   common.HexToAddress(smctrtAddr),
	// 	Value:    big.NewInt(0),
	// }

	// getUKeyOut, errMsg, _ := CallMsg(callMsgData, ipfsAbi, "getUKey", client)
	// if strings.Compare(errMsg, "") != 0 {
	// 	return false, "", "", bmlmafiaipfs.IPFSAccountCreRes{}
	// }

	// length := new(big.Int).SetBytes(getUKeyOut[32:64])

	// // 길이가 0이면 빈 문자열
	// if length.Sign() != 0 {
	// 	return false, "", "", bmlmafiaipfs.IPFSAccountCreRes{}
	// }

	// password, errMsg := klaytnsdkutility.GetPassword(wltInfo.WltPsw, bcnmafiacommon.MWk)
	// if strings.Compare(errMsg, "") != 0 {
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogWarn, "AccountCreReqInfo->klaytnsdkutility.GetPassword", errMsg)
	// 	return false, "", "", bmlmafiaipfs.IPFSAccountCreRes{}
	// }

	// KeyFilePath := filepath.Join(wltInfo.BlkchnDvCd, pMmbInfo.MmbRegId, wltAddr+".json")

	// execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
	// 	Account:      wltAddr,
	// 	To:           smctrtAddr,
	// 	RegID:        pMmbInfo.MmbRegId,
	// 	FuncName:     "registerUser",
	// 	Path:         KeyFilePath,
	// 	ContractType: ipfsAbi,
	// 	Bucket:       bcnmafiacommon.MafiaBucketMmKeyFile,
	// 	Password:     password,
	// }

	// tx, errMsg := ExecNewTx(execTxInfo, client, pMmbInfo.MmbNo)
	// if strings.Compare(errMsg, "") != 0 {
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->ExecNewTx", "execTxInfo", execTxInfo)
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800014, errMsg)
	// 	return false, "", "", bmlmafiaipfs.IPFSAccountCreRes{}
	// }

	// // 트랜잭션 상태 확인
	// var txStatus = bcnmafiacommon.TxStatusP
	// for i := 0; i < 3; i++ {
	// 	time.Sleep(1 * time.Second)

	// 	isChecked, _ := klaytnsdkservice.CheckTxHash(tx, client)
	// 	if isChecked {
	// 		receipt, err := klaytnsdkservice.GetTransactionReceiptNew(tx.Hash)
	// 		txStatus = klaytnsdkservice.CheckReceiptStatus(tx.Hash.String(), receipt, err)
	// 	}

	// 	if strings.Compare(txStatus, bcnmafiacommon.TxStatusF) == 0 {
	// 		return false, "", "", bmlmafiaipfs.IPFSAccountCreRes{}
	// 	} else if strings.Compare(txStatus, bcnmafiacommon.TxStatusS) == 0 {
	// 		break
	// 	}
	// }

	// /*
	// 	가스비 측정 프로세스
	// */
	// var (
	// 	value = hexutil.EncodeUint64(0)
	// 	data  = string(make([]byte, 0))
	// 	to    common.Address
	// )

	// // from
	// from := common.HexToAddress(wltAddr)

	// input, errMsg = klaytnsdkutility.GetInputData(IpfsAbi, "registerUser", pMmbInfo.MmbNo)
	// if strings.Compare(errMsg, "") != 0 {
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo-->GetInputData", "uKey: ", pMmbInfo.MmbNo)
	// 	return false, "", ""
	// }

	// data = hexutil.Encode(input)

	// // 컨트랙트의 함수를 호출해야하므로 to는 스마트 컨트랙트 주소로 설정
	// to = common.HexToAddress("0x9531Dc1BE33DC9d3B03d3f8dFBd2B0623547FA41")

	// msg := map[string]interface{}{
	// 	"From":  from,
	// 	"To":    to,
	// 	"Value": value,
	// 	"Data":  data,
	// }

	// out, _, _, err := klaytnsdkservice.GetEstimateGas(msg, client)
	// if err != nil {
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo-->GetEstimateGas", "from", from.String(), "to", to.String(), "value", value, "data", data)
	// 	return false, "", ""
	// }

	// cartNftSaleComInfo, err := getCartNftSaleComInfo(db, pMmbInfo.CntnDvCd, pRequest.CartNftSaleNo)
	// if err != nil {
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NonPrgrNftSaleInq->getCartNftSaleComInfo", err.Error())
	// 	return false, bcnmafiacommon.E002300001, bcnmafiacommon.E002300001Msg, reply
	// }

	// // '판매중' 카르텔 NFT 판매인 경우 다른 API를 호출해야하므로 재시도 안내
	// if strings.Compare(cartNftSaleComInfo.SaleStCd, bcnmafiasale.SaleStCdInProgress) == 0 {
	// 	errCtx := errors.Errorf("CartNftSaleNo: %s, SaleStNm: %s", pRequest.CartNftSaleNo, cartNftSaleComInfo.SaleStNm)
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NonPrgrNftSaleInq", errors.Wrap(errCtx, "해당 판매코드상태 미지원 API"))
	// 	return false, bcnmafiacommon.E002300002, bcnmafiacommon.E002300002Msg, reply
	// }

	// // '삭제' 카르텔 NFT 판매인 경우 오류 반환
	// if strings.Compare(cartNftSaleComInfo.SaleStCd, bcnmafiasale.SaleStCdDel) == 0 {
	// 	errCtx := errors.Errorf("CartNftSaleNo: %s, SaleStNm: %s", pRequest.CartNftSaleNo, cartNftSaleComInfo.SaleStNm)
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NonPrgrNftSaleInq", errors.Wrap(errCtx, "해당 판매코드상태 미지원 API"))
	// 	return false, bcnmafiacommon.E002300001, bcnmafiacommon.E002300001Msg, reply
	// }

	// //
	// if err := utility.RecastStruct(cartNftSaleComInfo, &reply); err != nil {
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NonPrgrNftSaleInq->RecastStruct", err.Error())
	// 	return false, bcnmafiacommon.E002300001, bcnmafiacommon.E002300001Msg, reply
	// }

	return true, "", "", ret
}

// IPFSAccountRegReqInfo : IPFS 계정 등록
// @Summary : IPFS에 계정을 등록한다
// @Description :
func IPFSAccountRegReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaipfs.IPFSAccountReg, client web3.Client) (bool, string, string, bmlmafiaipfs.IPFSAccountRegRes) {
	var ret bmlmafiaipfs.IPFSAccountRegRes

	wltAddr := pRequest.WltAddr
	privateKey := pRequest.Prvkey

	// 0x prefix확인
	if !strings.HasPrefix(pRequest.WltAddr, "0x") {
		wltAddr = "0x" + wltAddr
	} else {
		pRequest.WltAddr = pRequest.WltAddr[2:]
	}
	if !strings.HasPrefix(pRequest.Prvkey, "0x") {
		privateKey = "0x" + privateKey
	} else {
		pRequest.Prvkey = pRequest.Prvkey[2:]
	}

	// 키 길이 확인
	if wltAddrLen := len(wltAddr); wltAddrLen != 42 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSAccountRegReqInfo->wltAddrLen", wltAddrLen)
		return false, "", "지갑 주소를 다시 확인해주세요.", bmlmafiaipfs.IPFSAccountRegRes{}
	}
	if privateKeyLen := len(privateKey); privateKeyLen != 66 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSAccountRegReqInfo->privateKeyLen", privateKeyLen)
		return false, "", "개인키를 다시 확인해주세요.", bmlmafiaipfs.IPFSAccountRegRes{}
	}

	// 키의 형식이 16진수로 되어 있는지 확인
	if _, err := hex.DecodeString(wltAddr); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSAccountRegReqInfo->hex.DecodeString", err.Error())
		return false, "", "지갑 주소를 다시 확인해주세요.", bmlmafiaipfs.IPFSAccountRegRes{}
	}
	if _, err := hex.DecodeString(privateKey); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSAccountRegReqInfo->hex.DecodeString", err.Error())
		return false, "", "개인키를 다시 확인해주세요.", bmlmafiaipfs.IPFSAccountRegRes{}
	}

	// 이미 등록된 정보가 있는지 확인
	var isExistsWltInfo bool
	dbIsExistsWltInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM ipfs_mmb_wlt
			WHERE wlt_addr = ? AND private_key = ? AND mmb_reg_id = ?
		)
	`, pRequest.Prvkey, pRequest.WltAddr, pMmbInfo.MmbRegId)
	if err := dbIsExistsWltInfo.Take(&isExistsWltInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSAccountRegReqInfo->dbIsExistsWltInfo.Take", err.Error())
		return false, "", "IPFS 계정 등록에 실패하였습니다.", bmlmafiaipfs.IPFSAccountRegRes{}
	}

	if isExistsWltInfo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSAccountRegReqInfo->isExistsWltInfo")
		return false, "", "이미 IPFS에 등록된 정보입니다.", bmlmafiaipfs.IPFSAccountRegRes{}
	}

	ipfsData := bmlmafiaipfs.IPFSAccountRegToIPFS{WltAddr: wltAddr, Prvkey: privateKey}
	pbytes, _ := json.Marshal(ipfsData)
	buff := bytes.NewBuffer(pbytes)

	req, err := http.NewRequest(http.MethodPost, "ipfs server url/account", buff)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->http.NewRequest", err.Error())
		return false, "", "IPFS 계정 등록에 실패하였습니다.", bmlmafiaipfs.IPFSAccountRegRes{}
	}

	// 요청 헤더 정의
	req.Header.Add("Content-Type", "application/json")

	httpClient := &http.Client{}
	res, err := httpClient.Do(req)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->httpClient.Do", err.Error())
		return false, "", "IPFS 계정 등록에 실패하였습니다.", bmlmafiaipfs.IPFSAccountRegRes{}
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->io.ReadAll", err.Error())
		return false, "", "IPFS 계정 등록에 실패하였습니다.", bmlmafiaipfs.IPFSAccountRegRes{}
	}

	if res.StatusCode != 200 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->res.StatusCode", err.Error())
		return false, "", "IPFS 계정 등록에 실패하였습니다.", bmlmafiaipfs.IPFSAccountRegRes{}
	}

	if err := json.Unmarshal(body, &ret); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->json.Unmarshal", err.Error())
		return false, "", "IPFS 계정 등록에 실패하였습니다.", bmlmafiaipfs.IPFSAccountRegRes{}
	}

	if ret.Result {
		// 새로 생성된 IPFS 계정 정보
		ipfsMmbWltInfo := dbmlmafiaipfs.IpfsMmbWlt{
			MmbRegId: pMmbInfo.MmbRegId,
			WltAddr:  pRequest.WltAddr,
			Prvkey:   pRequest.Prvkey,
		}

		if err := db.Create(&ipfsMmbWltInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AccountCreReqInfo->db.Create", err.Error())
			return false, "", "IPFS 계정 등록에 실패하였습니다.", bmlmafiaipfs.IPFSAccountRegRes{}
		}
	} else {
		return false, "", "IPFS 계정 등록에 실패하였습니다.", bmlmafiaipfs.IPFSAccountRegRes{}
	}

	return true, "", "", ret
}

// IPFSFileUpldReqInfo : IPFS 파일 업로드
// @Summary : IPFS에 파일을 업로드한다
// @Description :
func IPFSFileUpldReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaipfs.IPFSFileUpld, client web3.Client) (bool, string, string, bmlmafiaipfs.IPFSFileUpldRes) {
	var ret bmlmafiaipfs.IPFSFileUpldRes

	wltAddr := pRequest.WltAddr
	privateKey := pRequest.Prvkey

	// 0x prefix확인
	if !strings.HasPrefix(pRequest.WltAddr, "0x") {
		wltAddr = "0x" + wltAddr
	} else {
		pRequest.WltAddr = pRequest.WltAddr[2:]
	}
	if !strings.HasPrefix(pRequest.Prvkey, "0x") {
		privateKey = "0x" + privateKey
	} else {
		pRequest.Prvkey = pRequest.Prvkey[2:]
	}

	// 키 길이 확인
	if wltAddrLen := len(wltAddr); wltAddrLen != 42 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->wltAddrLen", wltAddrLen)
		return false, "", "지갑 주소를 다시 확인해주세요.", bmlmafiaipfs.IPFSFileUpldRes{}
	}
	if privateKeyLen := len(privateKey); privateKeyLen != 66 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->privateKeyLen", privateKeyLen)
		return false, "", "개인키를 다시 확인해주세요.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	// 키의 형식이 16진수로 되어 있는지 확인
	if _, err := hex.DecodeString(wltAddr); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->hex.DecodeString", err.Error())
		return false, "", "지갑 주소를 다시 확인해주세요.", bmlmafiaipfs.IPFSFileUpldRes{}
	}
	if _, err := hex.DecodeString(privateKey); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->hex.DecodeString", err.Error())
		return false, "", "개인키를 다시 확인해주세요.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	// 이미 등록된 정보가 있는지 확인
	var isExistsWltInfo bool
	dbIsExistsWltInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM ipfs_mmb_wlt
			WHERE wlt_addr = ? AND private_key = ? AND mmb_reg_id = ?
		)
	`, pRequest.Prvkey, pRequest.WltAddr, pMmbInfo.MmbRegId)
	if err := dbIsExistsWltInfo.Take(&isExistsWltInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->dbIsExistsWltInfo.Take", err.Error())
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	if !isExistsWltInfo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->isExistsWltInfo")
		return false, "", "IPFS에 등록되지 않은 정보입니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	formData := &bytes.Buffer{}
	multipartWriter := multipart.NewWriter(formData)
	wltAddrErr := multipartWriter.WriteField("wlt_addr", wltAddr)
	if wltAddrErr != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->multipartWriter.WriteField")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	privateKeyErr := multipartWriter.WriteField("private_key", privateKey)
	if privateKeyErr != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->multipartWriter.WriteField")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	filenameErr := multipartWriter.WriteField("filename", "여기에 사용할 파일이름 넣어주세요")
	if filenameErr != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->multipartWriter.WriteField")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	pathErr := multipartWriter.WriteField("path", "여기에 사용할 경로를 넣어주세요")
	if pathErr != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->multipartWriter.WriteField")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	crypYnErr := multipartWriter.WriteField("crypto_fg", "Y")
	if crypYnErr != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->multipartWriter.WriteField")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	fileWriter, err := multipartWriter.CreateFormFile("file", pRequest.File.Filename)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->multipartWriter.CreateFormFile")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	file, err := pRequest.File.Open()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->pRequest.File.Open")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	_, err = io.Copy(fileWriter, file)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->io.Copy")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	jsonFileWriter, err := multipartWriter.CreateFormFile("json_file", pRequest.JsonFile.Filename)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->multipartWriter.CreateFormFile")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	jsonFile, err := pRequest.JsonFile.Open()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->pRequest.File.Open")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	_, err = io.Copy(jsonFileWriter, jsonFile)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->io.Copy")
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}
	multipartWriter.Close()

	req, err := http.NewRequest(http.MethodPost, "ipfs server url/account", formData)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->http.NewRequest", err.Error())
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	// 요청 헤더 정의
	req.Header.Add("Content-Type", multipartWriter.FormDataContentType())

	httpClient := &http.Client{}
	res, err := httpClient.Do(req)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->httpClient.Do", err.Error())
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->io.ReadAll", err.Error())
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	if res.StatusCode != 200 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->res.StatusCode", err.Error())
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	if err := json.Unmarshal(body, &ret); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileUpldReqInfo->json.Unmarshal", err.Error())
		return false, "", "파일 업로드에 실패하였습니다.", bmlmafiaipfs.IPFSFileUpldRes{}
	}

	return true, "", "", ret
}

// IPFSFileDnldReqInfo : IPFS 파일 다운로드
// @Summary : IPFS에 파일을 다운로드한다
// @Description :
func IPFSFileDnldReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaipfs.IPFSFileDnld, c *gin.Context) (bool, string, string) {

	wltAddr := pRequest.OwnrWltAddr
	privateKey := pRequest.OwnrPrvkey

	// 0x prefix확인
	if !strings.HasPrefix(pRequest.OwnrWltAddr, "0x") {
		wltAddr = "0x" + wltAddr
	} else {
		pRequest.OwnrWltAddr = pRequest.OwnrWltAddr[2:]
	}
	if !strings.HasPrefix(pRequest.OwnrPrvkey, "0x") {
		privateKey = "0x" + privateKey
	} else {
		pRequest.OwnrPrvkey = pRequest.OwnrPrvkey[2:]
	}

	// 키 길이 확인
	if wltAddrLen := len(wltAddr); wltAddrLen != 42 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileDnldReqInfo->wltAddrLen", wltAddrLen)
		return false, "", "지갑 주소를 다시 확인해주세요."
	}
	if privateKeyLen := len(privateKey); privateKeyLen != 66 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileDnldReqInfo->privateKeyLen", privateKeyLen)
		return false, "", "개인키를 다시 확인해주세요."
	}

	// 키의 형식이 16진수로 되어 있는지 확인
	if _, err := hex.DecodeString(wltAddr); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileDnldReqInfo->hex.DecodeString", err.Error())
		return false, "", "지갑 주소를 다시 확인해주세요."
	}
	if _, err := hex.DecodeString(privateKey); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileDnldReqInfo->hex.DecodeString", err.Error())
		return false, "", "개인키를 다시 확인해주세요."
	}

	// 이미 등록된 정보가 있는지 확인
	var isExistsWltInfo bool
	dbIsExistsWltInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM ipfs_mmb_wlt
			WHERE wlt_addr = ? AND private_key = ? AND mmb_reg_id = ?
		)
	`, pRequest.OwnrPrvkey, pRequest.OwnrWltAddr, pMmbInfo.MmbRegId)
	if err := dbIsExistsWltInfo.Take(&isExistsWltInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileDnldReqInfo->dbIsExistsWltInfo.Take", err.Error())
		return false, "", "파일 다운로드에 실패하였습니다."
	}

	if !isExistsWltInfo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileDnldReqInfo->isExistsWltInfo")
		return false, "", "IPFS에 등록되지 않은 정보입니다."
	}

	ipfsData := bmlmafiaipfs.IPFSFileDnldToIPFS{FileUrl: pRequest.FileUrl, OwnrWltAddr: wltAddr, OwnrPrvkey: privateKey}
	pbytes, _ := json.Marshal(ipfsData)
	buff := bytes.NewBuffer(pbytes)

	req, err := http.NewRequest(http.MethodPost, "ipfs server url/account", buff)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileDnldReqInfo->http.NewRequest", err.Error())
		return false, "", "파일 다운로드에 실패하였습니다."
	}

	// 요청 헤더 정의
	req.Header.Add("Content-Type", "application/json")

	httpClient := &http.Client{}
	res, err := httpClient.Do(req)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileDnldReqInfo->httpClient.Do", err.Error())
		return false, "", "파일 다운로드에 실패하였습니다."
	}
	defer res.Body.Close()

	multipartReader := multipart.NewReader(res.Body, res.Header.Get("Content-Type"))
	for {
		part, err := multipartReader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileDnldReqInfo->multipartReader.NextPart", err.Error())
			return false, "", "파일 다운로드에 실패하였습니다."
		}

		var fileBuf bytes.Buffer
		_, err = io.Copy(&fileBuf, part)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "IPFSFileDnldReqInfo->io.Copy", err.Error())
			return false, "", "파일 다운로드에 실패하였습니다."
		}

		c.DataFromReader(http.StatusOK, int64(fileBuf.Len()), part.Header.Get("Content-Type"), &fileBuf, nil)
	}

	return true, "", ""
}

// ExecNewTx : 트랜잭션을 요청하는 함수(EIP-1559 동적 가스비 적용)
// @Summary :
// @Description :
func ExecNewTx(execTxInfo klaytnmodel.ExecTxInfo, client web3.Client, args ...interface{}) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxDataNew(execTxInfo.Path, execTxInfo.Bucket, execTxInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	// 원래 abiMap[execTxInfo.ContractType]형태지만 임시방편으로 ContractType에 abi를 바로 넣어서 쓰는걸로 함
	input, errMsg := klaytnsdkutility.GetInputData(execTxInfo.ContractType, execTxInfo.FuncName, args...)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	txData := klaytnmodel.TxData{
		CommonTxData: commonTxData,
		Client:       client,
		ToAddr:       execTxInfo.To,
		FromAddr:     execTxInfo.Account,
		Input:        input,
		Value:        big.NewInt(0),
	}

	return klaytnsdkutility.SendNewTx(txData, 0, 0)
}

// CallMsg :
// @Summary :
// @Description :
func CallMsg(callMsgData klaytnmodel.CallMsgData, abi string, funcName string, client web3.Client, args ...interface{}) ([]byte, string, error) {
	input, errMsg := klaytnsdkutility.GetInputData(abi, funcName, args...)
	if strings.Compare(errMsg, "") != 0 {
		return []byte{}, errMsg, nil
	}

	callMsgData.Input = input

	return klaytnsdkutility.CallMsg(callMsgData)
}

// FileOwnsTnsfReqInfo : 파일 소유권 양도
// @Summary : IPFS에 파일 소유권을 양도한다
// @Description :
func FileOwnsTnsfReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaipfs.FileOwnsTnsf, client web3.Client) (bool, string, string, bmlmafiaipfs.FileOwnsTnsfRes) {
	var ret bmlmafiaipfs.FileOwnsTnsfRes

	ownerWltAddr := pRequest.OwnrWltAddr
	privateKey := pRequest.OwnrPrvkey
	receiverWltAddr := pRequest.RecvrWltAddr

	// 0x prefix확인
	if !strings.HasPrefix(pRequest.OwnrWltAddr, "0x") {
		ownerWltAddr = "0x" + ownerWltAddr
	} else {
		pRequest.OwnrWltAddr = pRequest.OwnrWltAddr[2:]
	}
	if !strings.HasPrefix(pRequest.OwnrPrvkey, "0x") {
		privateKey = "0x" + privateKey
	} else {
		pRequest.OwnrPrvkey = pRequest.OwnrPrvkey[2:]
	}
	if !strings.HasPrefix(pRequest.RecvrWltAddr, "0x") {
		receiverWltAddr = "0x" + receiverWltAddr
	} else {
		pRequest.RecvrWltAddr = pRequest.RecvrWltAddr[2:]
	}

	// 키 길이 확인
	if wltAddrLen := len(ownerWltAddr); wltAddrLen != 42 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->wltAddrLen", wltAddrLen)
		return false, "", "지갑 주소를 다시 확인해주세요.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}
	if privateKeyLen := len(privateKey); privateKeyLen != 66 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->privateKeyLen", privateKeyLen)
		return false, "", "개인키를 다시 확인해주세요.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}
	if recvrWltAddrLen := len(receiverWltAddr); recvrWltAddrLen != 42 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->recvrWltAddrLen", recvrWltAddrLen)
		return false, "", "지갑 주소를 다시 확인해주세요.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}

	// 키의 형식이 16진수로 되어 있는지 확인
	if _, err := hex.DecodeString(ownerWltAddr); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->hex.DecodeString", err.Error())
		return false, "", "지갑 주소를 다시 확인해주세요.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}
	if _, err := hex.DecodeString(privateKey); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->hex.DecodeString", err.Error())
		return false, "", "개인키를 다시 확인해주세요.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}
	if _, err := hex.DecodeString(receiverWltAddr); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->hex.DecodeString", err.Error())
		return false, "", "지갑 주소를 다시 확인해주세요.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}

	// 이미 등록된 정보가 있는지 확인
	var isExistsWltInfo bool
	dbIsExistsWltInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM ipfs_mmb_wlt
			WHERE wlt_addr = ? AND private_key = ? AND mmb_reg_id = ?
		)
	`, pRequest.OwnrPrvkey, pRequest.OwnrWltAddr, pMmbInfo.MmbRegId)
	if err := dbIsExistsWltInfo.Take(&isExistsWltInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->dbIsExistsWltInfo.Take", err.Error())
		return false, "", "파일 소유권 양도에 실패하였습니다.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}

	if !isExistsWltInfo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->isExistsWltInfo")
		return false, "", "IPFS에 등록되지 않은 정보입니다.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}

	ipfsData := bmlmafiaipfs.FileOwnsTnsfToIPFS{FileUrl: pRequest.FileUrl, OwnrWltAddr: ownerWltAddr, OwnrPrvkey: privateKey, RecvrWltAddr: receiverWltAddr}
	pbytes, _ := json.Marshal(ipfsData)
	buff := bytes.NewBuffer(pbytes)

	req, err := http.NewRequest(http.MethodPost, "ipfs server url/account", buff)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->http.NewRequest", err.Error())
		return false, "", "파일 소유권 양도에 실패하였습니다.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}

	// 요청 헤더 정의
	req.Header.Add("Content-Type", "application/json")

	httpClient := &http.Client{}
	res, err := httpClient.Do(req)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->httpClient.Do", err.Error())
		return false, "", "파일 소유권 양도에 실패하였습니다.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->io.ReadAll", err.Error())
		return false, "", "파일 소유권 양도에 실패하였습니다.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}

	if res.StatusCode != 200 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->res.StatusCode", err.Error())
		return false, "", "파일 소유권 양도에 실패하였습니다.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}

	if err := json.Unmarshal(body, &ret); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsTnsfReqInfo->json.Unmarshal", err.Error())
		return false, "", "파일 소유권 양도에 실패하였습니다.", bmlmafiaipfs.FileOwnsTnsfRes{}
	}

	return true, "", "", ret
}

// FileOwnsUdtkReqInfo : 파일 소유권 양수
// @Summary : IPFS에 파일 소유권을 양도한다
// @Description :
func FileOwnsUdtkReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaipfs.FileOwnsUdtk, client web3.Client) (bool, string, string, bmlmafiaipfs.FileOwnsUdtkRes) {
	var ret bmlmafiaipfs.FileOwnsUdtkRes

	privateKey := pRequest.RecvrPrvkey
	receiverWltAddr := pRequest.RecvrWltAddr

	if !strings.HasPrefix(pRequest.RecvrPrvkey, "0x") {
		privateKey = "0x" + privateKey
	} else {
		pRequest.RecvrPrvkey = pRequest.RecvrPrvkey[2:]
	}
	if !strings.HasPrefix(pRequest.RecvrWltAddr, "0x") {
		receiverWltAddr = "0x" + receiverWltAddr
	} else {
		pRequest.RecvrWltAddr = pRequest.RecvrWltAddr[2:]
	}

	// 키 길이 확인
	if privateKeyLen := len(privateKey); privateKeyLen != 66 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->privateKeyLen", privateKeyLen)
		return false, "", "개인키를 다시 확인해주세요.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}
	if recvrWltAddrLen := len(receiverWltAddr); recvrWltAddrLen != 42 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->recvrWltAddrLen", recvrWltAddrLen)
		return false, "", "지갑 주소를 다시 확인해주세요.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}

	// 키의 형식이 16진수로 되어 있는지 확인
	if _, err := hex.DecodeString(privateKey); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->hex.DecodeString", err.Error())
		return false, "", "개인키를 다시 확인해주세요.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}
	if _, err := hex.DecodeString(receiverWltAddr); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->hex.DecodeString", err.Error())
		return false, "", "지갑 주소를 다시 확인해주세요.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}

	// 이미 등록된 정보가 있는지 확인
	var isExistsWltInfo bool
	dbIsExistsWltInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM ipfs_mmb_wlt
			WHERE wlt_addr = ? AND private_key = ? AND mmb_reg_id = ?
		)
	`, pRequest.RecvrPrvkey, pRequest.RecvrWltAddr, pMmbInfo.MmbRegId)
	if err := dbIsExistsWltInfo.Take(&isExistsWltInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->dbIsExistsWltInfo.Take", err.Error())
		return false, "", "파일 소유권 양수에 실패하였습니다.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}

	if !isExistsWltInfo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->isExistsWltInfo")
		return false, "", "IPFS에 등록되지 않은 정보입니다.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}

	ipfsData := bmlmafiaipfs.FileOwnsUdtkToIPFS{FileUrl: pRequest.FileUrl, RecvrWltAddr: receiverWltAddr, RecvrPrvkey: privateKey}
	pbytes, _ := json.Marshal(ipfsData)
	buff := bytes.NewBuffer(pbytes)

	req, err := http.NewRequest(http.MethodPost, "ipfs server url/account", buff)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->http.NewRequest", err.Error())
		return false, "", "파일 소유권 양수에 실패하였습니다.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}

	// 요청 헤더 정의
	req.Header.Add("Content-Type", "application/json")

	httpClient := &http.Client{}
	res, err := httpClient.Do(req)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->httpClient.Do", err.Error())
		return false, "", "파일 소유권 양수에 실패하였습니다.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->io.ReadAll", err.Error())
		return false, "", "파일 소유권 양수에 실패하였습니다.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}

	if res.StatusCode != 200 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->res.StatusCode", err.Error())
		return false, "", "파일 소유권 양수에 실패하였습니다.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}

	if err := json.Unmarshal(body, &ret); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FileOwnsUdtkReqInfo->json.Unmarshal", err.Error())
		return false, "", "파일 소유권 양수에 실패하였습니다.", bmlmafiaipfs.FileOwnsUdtkRes{}
	}

	return true, "", "", ret
}

// GrpCreReqInfo : 그룹 생성 요청 정보
// @Summary : IPFS 그룹 생성을 요청한다.
// @Description :
func GrpCreReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaipfs.GrpCreReq, client web3.Client) (bool, string, string, bmlmafiaipfs.GrpCreReqRes) {
	var ret bmlmafiaipfs.GrpCreReqRes

	ipfsData := bmlmafiaipfs.GrpCreReqToIPFS{GrpNm: pRequest.GrpNm}
	pbytes, _ := json.Marshal(ipfsData)
	buff := bytes.NewBuffer(pbytes)

	req, err := http.NewRequest(http.MethodPost, "ipfs server url/account", buff)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GrpCreReqInfo->http.NewRequest", err.Error())
		return false, "", "그룹 생성에 실패하였습니다.", bmlmafiaipfs.GrpCreReqRes{}
	}

	// 요청 헤더 정의
	req.Header.Add("Content-Type", "application/json")

	httpClient := &http.Client{}
	res, err := httpClient.Do(req)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GrpCreReqInfo->httpClient.Do", err.Error())
		return false, "", "그룹 생성에 실패하였습니다.", bmlmafiaipfs.GrpCreReqRes{}
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GrpCreReqInfo->io.ReadAll", err.Error())
		return false, "", "그룹 생성에 실패하였습니다.", bmlmafiaipfs.GrpCreReqRes{}
	}

	if res.StatusCode != 200 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GrpCreReqInfo->res.StatusCode", err.Error())
		return false, "", "그룹 생성에 실패하였습니다.", bmlmafiaipfs.GrpCreReqRes{}
	}

	if err := json.Unmarshal(body, &ret); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GrpCreReqInfo->json.Unmarshal", err.Error())
		return false, "", "그룹 생성에 실패하였습니다.", bmlmafiaipfs.GrpCreReqRes{}
	}

	return true, "", "", ret
}

// LnkRnwReqInfo : 링크 갱신
// @Summary : IPFS 링크를 갱신한다.
// @Description :
func LnkRnwReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaipfs.LnkRnw, client web3.Client) (bool, string, string, bmlmafiaipfs.LnkRnwRes) {
	var ret bmlmafiaipfs.LnkRnwRes

	ipfsData := bmlmafiaipfs.GrpCreReqToIPFS{GrpNm: pRequest.GrpNm}
	pbytes, _ := json.Marshal(ipfsData)
	buff := bytes.NewBuffer(pbytes)

	req, err := http.NewRequest(http.MethodPost, "ipfs server url/account", buff)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LnkRnwReqInfo->http.NewRequest", err.Error())
		return false, "", "링크 갱신에 실패하였습니다.", bmlmafiaipfs.LnkRnwRes{}
	}

	// 요청 헤더 정의
	req.Header.Add("Content-Type", "application/json")

	httpClient := &http.Client{}
	res, err := httpClient.Do(req)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LnkRnwReqInfo->httpClient.Do", err.Error())
		return false, "", "링크 갱신에 실패하였습니다.", bmlmafiaipfs.LnkRnwRes{}
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LnkRnwReqInfo->io.ReadAll", err.Error())
		return false, "", "링크 갱신에 실패하였습니다.", bmlmafiaipfs.LnkRnwRes{}
	}

	if res.StatusCode != 200 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LnkRnwReqInfo->res.StatusCode", err.Error())
		return false, "", "링크 갱신에 실패하였습니다.", bmlmafiaipfs.LnkRnwRes{}
	}

	if err := json.Unmarshal(body, &ret); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LnkRnwReqInfo->json.Unmarshal", err.Error())
		return false, "", "링크 갱신에 실패하였습니다.", bmlmafiaipfs.LnkRnwRes{}
	}

	return true, "", "", ret
}
