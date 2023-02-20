package klaytnsdkutility

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/ioutil"

	// "path"
	"path/filepath"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlcommon "bcapi/com/bizmodels/common"
	klaytn_model "bcapi/lib/klaytnsdk/bizmodels/common"
	utility "bcapi/lib/utility"
	"math/big"
	"net/http"

	// "net/url"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	ethcommon "github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	ethcrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"

	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/gochain/v3/common/hexutil"
	"github.com/gochain/gochain/v3/core/types"
	"github.com/gochain/gochain/v3/crypto"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
)

var (
	GAS_LIMIT = uint64(8500000)
	useConfig bmlcommon.SysUseConfig // 환경설정
)

func init() {
	useConfig = utility.GetConfig()
}

// ConvertArrayToBuff : 배열(슬라이스)을 buffer로 변환해주는 함수
// @Summary :
// @Description :
// @Param target []interface{}
// @Return *bytes.Buffer
func ConvertArrayToBuff(target []interface{}) *bytes.Buffer {
	pbytes, _ := json.Marshal(target)
	buff := bytes.NewBuffer(pbytes)

	return buff
}

// ConvertStructToBuff : 구조체를 buffer로 변환해주는 함수
// @Summary :
// @Description :
// @Param target []interface{}
// @Return *bytes.Buffer
func ConvertStructToBuff(target interface{}) *bytes.Buffer {
	pbytes, _ := json.Marshal(target)
	buff := bytes.NewBuffer(pbytes)

	return buff
}

// DoClient : *http.Requset를 넣으면 요청을 실행한 후 응답과 응답body를 읽은 []byte를 반환함
// @Summary :
// @Description :
// @Param req *http.Request
// @Return []byte, *http.Response
func DoClient(req *http.Request) ([]byte, *http.Response) {
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		panic(err)
	}

	bytes, _ := ioutil.ReadAll(res.Body)

	return bytes, res
}

// ConvertTx : *types.Transaction의 트랜젝션 데이터들을 web3.Transaction으로 변환하여 반환함
// @Summary :
// @Description :
// @Param tx *types.Transaction, from common.Address
// @Return *web3.Transaction
func ConvertTx(tx *types.Transaction, from common.Address) *web3.Transaction {
	rtx := &web3.Transaction{}
	rtx.Nonce = tx.Nonce()
	rtx.GasPrice = tx.GasPrice()
	rtx.GasLimit = tx.Gas()
	rtx.To = tx.To()
	rtx.Value = tx.Value()
	rtx.Input = tx.Data()
	rtx.Hash = tx.Hash()
	rtx.From = from
	rtx.V, rtx.R, rtx.S = tx.RawSignatureValues()

	return rtx
}

// ConvertTxEth : *ethtypes.Transaction의 트랜젝션 데이터들을 web3.Transaction으로 변환하여 반환함
// @Summary :
// @Description :
// @Param tx *ethtypes.Transaction, from common.Address
// @Return *web3.Transaction
func ConvertTxEth(tx *ethtypes.Transaction, from common.Address) *web3.Transaction {
	rtx := &web3.Transaction{}
	rtx.Nonce = tx.Nonce()
	rtx.GasPrice = tx.GasPrice()
	rtx.GasLimit = tx.Gas()
	rtx.To = (*common.Address)(tx.To())
	rtx.Value = tx.Value()
	rtx.Input = tx.Data()
	rtx.Hash = common.Hash(tx.Hash())
	rtx.From = from
	rtx.V, rtx.R, rtx.S = tx.RawSignatureValues()

	return rtx
}

// MakeHash : ingredients로 들어온 메시지(string)들을 순서대로 버퍼에 담아서 sha512로 암호화 하여 반환하는 함수
// @Summary :
// @Description :
// @Param ingredients ...string
// @Return string, string
func MakeHash(ingredients ...string) (string, string) {
	if ingredients == nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "MakePassword-->parameter", ingredients)
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300001)
		return "", bcnmafiacommon.E000300001Msg
	}

	targetString := bytes.NewBuffer(make([]byte, 0))
	for _, data := range ingredients {
		targetString.WriteString(data)
	}

	// 평문을 해쉬로 만듬
	hashedByte := sha512.Sum512(targetString.Bytes())

	return hexutil.Encode(hashedByte[:])[2:], ""
}

// GetPassword : 암호화된 비밀번호를 개인키로 복호화하여 반환하는 함수
// @Summary :
// @Description :
// @Param encStr string, key string
// @Return string, string
func GetPassword(encStr string, key string) (string, string) {
	if strings.Compare(encStr, "") == 0 || strings.Compare(key, "") == 0 {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetPassword-->encStr", encStr)
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetPassword-->key", key)
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300015)
		return "", bcnmafiacommon.E000300015Msg
	}

	hashed, errCd := utility.Ase256cbcDec(encStr, key)
	if strings.Compare(errCd, "") != 0 {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetPassword-->Ase256cbcDec", errCd)
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300016)
		return "", bcnmafiacommon.E000300001Msg
	}

	return hashed, ""
}

// GetKey : 지갑키가 위치한 경로와 저장된 버킷, 복호화된 비밀번호를 넣으면 지갑키를 반환하는 함수
// @Summary :
// @Description :
// @Param keyPath string, bucket int, password string
// @Return *keystore.Key, error
func GetKey(keyPath string, bucket int, password string) (*keystore.Key, error) {
	resultFlag, err, keyFilePath := GetKeyDownLoadURL(keyPath, bucket)
	if !resultFlag {
		return &keystore.Key{}, err
	}

	resp, err := http.Get(keyFilePath)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetKey-->Get", err.Error())
		return &keystore.Key{}, err
	}
	defer resp.Body.Close()

	// 결과 출력
	keyData, err := ioutil.ReadAll(resp.Body)
	utility.PrintLog_Legacy(bcncommon.SystemLogInfo, "GetKey-->ReadAll KeyData", string(keyData))

	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetKey-->ReadAll", err.Error())
		return &keystore.Key{}, err
	}

	key, err := keystore.DecryptKey(keyData, password)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetKey-->DecryptKey", err.Error())
		return &keystore.Key{}, err
	}

	return key, nil
}

// GetPrivateKey : 지갑키에서 개인키를 추출하여 반환함
// @Summary :
// @Description :
// @Param key *keystore.Key
// @Return *ecdsa.PrivateKey, error
func GetPrivateKey(key *keystore.Key) (*ecdsa.PrivateKey, error) {
	privateKeyByte := crypto.FromECDSA(key.PrivateKey)
	privateKeyHex := hex.EncodeToString(privateKeyByte)
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetPrivateKey-->HexToECDSA", err.Error())
		return &ecdsa.PrivateKey{}, err
	}

	return privateKey, nil
}

// GetPrivateKeyEth : 지갑키에서 개인키를 ethereum암호방식으로 추출하여 반환함
// @Summary :
// @Description :
// @Param key *keystore.Key
// @Return *ecdsa.PrivateKey, error
func GetPrivateKeyEth(key *keystore.Key) (*ecdsa.PrivateKey, error) {
	privateKeyByte := ethcrypto.FromECDSA(key.PrivateKey)
	privateKeyHex := hex.EncodeToString(privateKeyByte)
	privateKey, err := ethcrypto.HexToECDSA(privateKeyHex)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetPrivateKeyEth-->HexToECDSA", err.Error())
		return &ecdsa.PrivateKey{}, err
	}

	return privateKey, nil
}

// GetParsedAbi : abi문자열을 abi구조체로 파싱하여 반환하는 함수
// @Summary :
// @Description :
// @Param abiStr string
// @Return abi.ABI, error
func GetParsedAbi(abiStr string) (abi.ABI, error) {
	parsed, err := abi.JSON(strings.NewReader(abiStr))
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetParsedAbi-->JSON", err.Error())
		return abi.ABI{}, err
	}

	return parsed, nil
}

// GetInputData : 트랜잭션에 담을 inputData를 만들어서 반환함
// @Summary :
// @Description :
// @Param abiStr string, method string, parameters ...interface{}
// @Return []byte, string
func GetInputData(abiStr string, method string, parameters ...interface{}) ([]byte, string) {
	parsed, err := abi.JSON(strings.NewReader(abiStr))
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetInputData-->JSON")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300003, err.Error())
		return []byte{}, bcnmafiacommon.E000300003Msg
	}

	input, err := parsed.Pack(method, parameters...)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetInputData-->Pack")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300004, err.Error())
		return []byte{}, bcnmafiacommon.E000300004Msg
	}

	return input, ""
}

// CreateTx : 트랜잭션을 생성하여 반환하는 함수
// @Summary :
// @Description :
// @Param privateKey *ecdsa.PrivateKey, client web3.Client, to string, input []byte, value *big.Int
// @Return *types.Transaction, string
func CreateTx(privateKey *ecdsa.PrivateKey, client web3.Client, to string, input []byte, value *big.Int) (*types.Transaction, string) {
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreateTx-->publicKey.(*ecdsa.PublicKey)", ok)
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300005)
		return nil, bcnmafiacommon.E000300005Msg
	}

	gasPrice, err := client.GetGasPrice(context.Background())
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreateTx-->GetGasPrice")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300006, err.Error())
		return nil, bcnmafiacommon.E000300006Msg
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	toAddress := common.HexToAddress(to)

	nonce, err := client.GetPendingTransactionCount(context.Background(), fromAddress)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreateTx-->GetPendingTransactionCount")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300007, err.Error())
		return nil, bcnmafiacommon.E000300007Msg
	}

	tx := types.NewTransaction(nonce, toAddress, value, GAS_LIMIT, gasPrice, input)

	return tx, ""
}

// ToDecimal : Klay 혹은 Eth를 ston, wei로 변환하여 반환하는 함수
// @Summary :
// @Description :
// @Param ivalue interface{}, decimals int
// @Return decimal.Decimal
func ToDecimal(ivalue interface{}, decimals int) decimal.Decimal {
	value := new(big.Int)
	switch v := ivalue.(type) {
	case string:
		value.SetString(v, 10)
	case *big.Int:
		value = v
	}

	mul := decimal.NewFromFloat(float64(10)).Pow(decimal.NewFromFloat(float64(decimals)))
	num, _ := decimal.NewFromString(value.String())
	result := num.Div(mul)

	return result
}

// func GetContractData(name string) (string, string) {
// 	dirPath, err := os.Getwd()
// 	if err != nil {
// 		panic(err)
// 	}

// 	binDataByte, err := ioutil.ReadFile(dirPath + "/" + name + ".bin")
// 	if err != nil {
// 		panic(err)
// 	}

// 	binData := hexutil.Encode(binDataByte)

// 	abiDataByte, err := ioutil.ReadFile(dirPath + "/" + name + ".abi")
// 	if err != nil {
// 		panic(err)
// 	}
// 	abiData := string(abiDataByte)

// 	return binData, abiData
// }

// GetCommonTxData : 지갑키, 개인키, 체인ID를 담은 구조체를 반환하는 함수
// @Summary :
// @Description :
// @Param keyPath string, bucket int, password string, client web3.Client
// @Return klaytn_model.CommonTxData, string
func GetCommonTxData(keyPath string, bucket int, password string, client web3.Client) (klaytn_model.CommonTxData, string) {
	key, err := GetKey(keyPath, bucket, password)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxData-->GetKey")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300011, err.Error())
		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300011Msg
	}

	privateKey, err := GetPrivateKey(key)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxData-->GetPrivateKey")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300014, err.Error())
		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300014Msg
	}

	chainID, err := client.GetChainID(context.Background())
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxData-->GetChainID")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300008, err.Error())
		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300008Msg
	}

	return klaytn_model.CommonTxData{Key: key, PrivateKey: privateKey, ChainID: chainID}, ""
}

// GetCommonTxDataNew : 지갑키, 개인키(ethereum), 체인ID를 담은 구조체를 반환하는 함수(EIP-1559 트랜잭션 사용)
// @Summary :
// @Description :
// @Param keyPath string, bucket int, password string, client web3.Client
// @Return klaytn_model.CommonTxData, string
func GetCommonTxDataNew(keyPath string, bucket int, password string, client web3.Client) (klaytn_model.CommonTxData, string) {
	key, err := GetKey(keyPath, bucket, password)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxDataNew-->GetKey")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300011, err.Error())
		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300011Msg
	}

	privateKey, err := GetPrivateKeyEth(key)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxDataNew-->GetPrivateKey")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300014, err.Error())
		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300014Msg
	}

	chainID, err := client.GetChainID(context.Background())
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxDataNew-->GetChainID")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300008, err.Error())
		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300008Msg
	}

	return klaytn_model.CommonTxData{Key: key, PrivateKey: privateKey, ChainID: chainID}, ""
}

// SendTx : Legacy 트랜잭션을 전송하고, *web3.Transaction을 반환하는 함수
// @Summary :
// @Description :
// @Param txData klaytn_model.TxData
// @Return *web3.Transaction, string
func SendTx(txData klaytn_model.TxData) (*web3.Transaction, string) {
	tx, creaTxErr := CreateTx(txData.PrivateKey, txData.Client, txData.ToAddr, txData.Input, txData.Value)
	if strings.Compare(creaTxErr, "") != 0 {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendTx-->CreateTx")
		return nil, creaTxErr
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(txData.ChainID), txData.PrivateKey)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendTx-->SignTx")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300012, err.Error())
		return nil, bcnmafiacommon.E000300012Msg
	}

	raw, err := rlp.EncodeToBytes(signedTx)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendTx-->EncodeToBytes")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300013, err.Error())
		return nil, bcnmafiacommon.E000300013Msg
	}

	err = txData.Client.SendRawTransaction(context.Background(), raw)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendTx-->SendRawTransactino")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300009, err.Error())
		return nil, bcnmafiacommon.E000300009Msg
	}

	rtx := ConvertTx(signedTx, common.HexToAddress(txData.FromAddr))

	return rtx, ""
}

// SendNewTx : EIP-1559 트랜잭션을 전송하고, *web3.Transaction을 반환하는 함수
// @Summary :
// @Description :
// @Param txData klaytn_model.TxData, gasPrice, gasLimit int64
// @Return *web3.Transaction, string
func SendNewTx(txData klaytn_model.TxData, gasPrice, gasLimit int64) (*web3.Transaction, string) {
	tx, creaTxErr := CreateTx(txData.PrivateKey, txData.Client, txData.ToAddr, txData.Input, txData.Value)
	if strings.Compare(creaTxErr, "") != 0 {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendNewTx-->CreateTx")
		return nil, creaTxErr
	}

	// override gasPrice
	var gasPriceTemp *big.Int
	if gasPrice == 0 {
		gasPriceTemp = tx.GasPrice()
	} else {
		gasPriceTemp = big.NewInt(gasPrice)
	}

	// override gasLimit
	var gasLimitTemp uint64
	if gasLimit == 0 {
		gasLimitTemp = GAS_LIMIT
	} else {
		gasLimitTemp = uint64(gasLimit)
	}

	ethTx := ethtypes.NewTx(&ethtypes.DynamicFeeTx{
		ChainID:   txData.ChainID,
		Nonce:     tx.Nonce(),
		GasTipCap: gasPriceTemp,
		GasFeeCap: gasPriceTemp,
		Gas:       gasLimitTemp,
		To:        (*ethcommon.Address)(tx.To()),
		Value:     txData.Value,
		Data:      txData.Input,
	})

	signedTx, err := ethtypes.SignTx(ethTx, ethtypes.LatestSignerForChainID(txData.ChainID), txData.PrivateKey)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendNewTx-->SignTx")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300012, err.Error())
		return nil, bcnmafiacommon.E000300012Msg
	}

	// txType에 맞는 rlp인코드
	raw, err := signedTx.MarshalBinary()
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendNewTx-->MarshalBinary")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300013, err.Error())
		return nil, bcnmafiacommon.E000300013Msg
	}

	/*
		** rlp encode관련 **
		https://ethereum.stackexchange.com/questions/124447/eth-sendrawtransaction-with-dynamicfeetx-returns-expected-input-list-for-types
	*/
	err = txData.Client.SendRawTransaction(context.Background(), raw)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendNewTx-->SendRawTransactino")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300009, err.Error())
		return nil, bcnmafiacommon.E000300009Msg
	}

	rtx := ConvertTxEth(signedTx, common.HexToAddress(txData.FromAddr))

	return rtx, ""
}

// CallMsg : Msg성 요청을 하고 응답을 반환하는 함수
// @Summary :
// @Description :
// @Param callMsgData klaytn_model.CallMsgData
// @Return []byte, string
func CallMsg(callMsgData klaytn_model.CallMsgData) ([]byte, string, error) {
	var emptyRet []byte
	gasPrice, errGas := callMsgData.Client.GetGasPrice(context.Background())
	if errGas != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CallMsg-->GetGasPrice")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300006, errGas.Error())
		return emptyRet, bcnmafiacommon.E000300006Msg, errGas
	}

	msg := web3.CallMsg{From: &callMsgData.FromAddr, To: &callMsgData.ToAddr, Gas: GAS_LIMIT, GasPrice: gasPrice, Value: callMsgData.Value, Data: callMsgData.Input}

	out, err := callMsgData.Client.Call(context.Background(), msg)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CallMsg-->Call", err)
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300010, err.Error())
		return emptyRet, bcnmafiacommon.E000300010Msg, err
	}

	return out, "", nil
}

// GetTxFee : Int64로 된 gasPrice와 gasUsed로 트랜잭션 수수료를 계산하여 decimal string로 반환하는 함수
// @Summary :
// @Description :
// @Param gasPrice int64, gasUsed int64
// @Return string
func GetTxFee(gasPrice int64, gasUsed int64) string {
	// gasPrice
	price := big.NewInt(gasPrice)

	// gasUsed
	used := big.NewInt(gasUsed)

	// txFee = gasPrice * gasUsed
	txFeeBig := new(big.Int).Mul(price, used)

	// txFeeDecimal = txFeeBig / 10^18 (in klaytn unit)
	txFeeDecimal := decimal.NewFromBigInt(txFeeBig, -18)

	return txFeeDecimal.String()
}

// GetKeyUploadURL : 지갑 개인키를 보관할 경로와 저장소 버킷으로 presigned upload url을 생성하여 반환하는 함수
// @Summary :
// @Description :
// @Param keyFilePath string, bucket int
// @Return bool, error, string
func GetKeyUploadURL(keyFilePath string, bucket int) (bool, error, string) {
	var err error
	resultFlag, uploadUrl := utility.AwsS3PresingnUpLoadFile(useConfig.AwsBlockBucketInfoBucketName[bucket], keyFilePath)
	if !resultFlag {
		err = errors.New("지갑키 파일 업로드 URL생성 실패")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetKeyUploadURL->AwsS3PresingnUpLoadFile", err)
		return false, err, ""
	}

	return true, err, uploadUrl
}

// GetKeyDownLoadURL : 지갑 개인키를 보관중인 경로와 저장소 버킷으로 presigned download url을 생성하여 반환하는 함수
// @Summary :
// @Description :
// @Param keyFilePath string, bucket int
// @Return bool, error, string
func GetKeyDownLoadURL(keyFilePath string, bucket int) (bool, error, string) {
	var err error
	resultFlag, downloadUrl := utility.AwsS3PresingnDownLoadFile(useConfig.AwsBlockBucketInfoBucketName[bucket], keyFilePath)
	if !resultFlag {
		err = errors.New("지갑키 파일 다운로드 URL생성 실패")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetKeyDownLoadURL->AwsS3PresingnDownLoadFile", err)
		return false, err, ""
	}

	return true, err, downloadUrl
}

// DeleteRemoteKeyFile : 지갑 개인키를 보관중인 경로와 저장소 버킷에 있는 지갑 개인키를 삭제하는 함수
// @Summary :
// @Description :
// @Param keyFilePath string, ingredient, address string, bucket int
// @Return bool
func DeleteRemoteKeyFile(keyFilePath string, ingredient, address string, bucket int) bool {
	psKey := filepath.Join(filepath.Base(keyFilePath), ingredient, address+".json")
	resultFlag := utility.AwsS3DeleteFile(useConfig.AwsBlockBucketInfoBucketName[bucket], psKey)
	if !resultFlag {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "DeleteRemoteKeyFile->AwsS3DeleteFile", "s3 지갑키 파일 삭제 실패")
		return false
	}

	return true
}

// DeleteLocalKeyFile : 로컬 경로에 있는 지갑 개인키를 삭제하는 함수
// @Summary :
// @Description :
// @Param keyFilePath string
// @Return bool
func DeleteLocalKeyFile(keyFilePath string) bool {
	err := os.RemoveAll(keyFilePath)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "DeleteLocalKeyFile->Remove", err.Error())
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "DeleteLocalKeyFile->keyFile", "생성된 지갑키 파일 삭제 실패")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "DeleteLocalKeyFile->keyFilePath", keyFilePath)
		return false
	}

	utility.PrintLog_Legacy(bcncommon.SystemLogInfo, "DeleteLocalKeyFile->Remove", "'"+keyFilePath+"' 삭제 성공")
	return true
}

// UploadKeyFile : 로컬에 있는 지갑 개인키를 presigned upload url을 통해 실제 업로드 하는 함수
// @Summary :
// @Description :
// @Param keyFilePath string, uploadURL string
// @Return bool, string
func UploadKeyFile(keyFilePath string, uploadURL string) (bool, string) {
	keyFile, err := os.Open(keyFilePath)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "UploadKeyFile->ReadFile", err.Error())
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "UploadKeyFile->keyFilePath", keyFilePath)
		return false, err.Error()
	}
	defer keyFile.Close()

	stat, _ := keyFile.Stat()
	req, err := http.NewRequest("PUT", uploadURL, keyFile)
	req.Header.Add("Content-Type", "binary/octet-stream")
	req.ContentLength = stat.Size()

	body, res := DoClient(req)
	defer res.Body.Close()

	// 성공시 body에 데이터 없음
	if len(body) > 0 {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "UploadKeyFile->DoClient body", string(body))
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "UploadKeyFile->DoClient", "키 파일 업로드 실패")
		return false, "지갑생성 오류"
	}

	return true, ""
}

// GetAbiURL : 버킷에 저장된 abi파일을 다운로드할 수 있는 presigned download url을 반환하는 함수
// @Summary :
// @Description :
// @Param abiPath string
// @Return bool, error, string
func GetAbiURL(abiPath string) (bool, error, string) {
	var err error
	resultFlag, downloadUrl := utility.AwsS3PresingnDownLoadFile(useConfig.AwsBucketInfoBucketName[0], abiPath)
	if !resultFlag {
		err = errors.New("abi 파일 다운로드 URL생성 실패")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetAbiURL->AwsS3PresingnDownLoadFile", err.Error())
		return false, err, ""
	}

	return true, err, downloadUrl
}

// GetAbi : 버킷에 있는 abi파일 데이터를 읽어서 반환하는 함수
// @Summary :
// @Description :
// @Param abiPath string
// @Return string, error
func GetAbi(abiPath string) (string, error) {
	resultFlag, err, abiURL := GetAbiURL(abiPath)
	if !resultFlag {
		return "", err
	}

	resp, err := http.Get(abiURL)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetAbi-->Get", err.Error())
		return "", err
	}
	defer resp.Body.Close()

	// 결과 출력
	abiData, err := ioutil.ReadAll(resp.Body)

	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetAbi-->abiData", string(abiData))
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetAbi-->ReadAll", err.Error())
		return "", err
	}

	return string(abiData), nil
}
