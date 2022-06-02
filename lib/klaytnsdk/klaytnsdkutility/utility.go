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
	"path"
	"path/filepath"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	klaytn_model "bcapi/lib/klaytnsdk/bizmodels/common"
	utility "bcapi/lib/utility"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gochain/gochain/v3/rlp"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/keystore"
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

// 배열(슬라이스)을 buffer로 변환해주는 함수
func ConvertArrayToBuff(target []interface{}) *bytes.Buffer {
	pbytes, _ := json.Marshal(target)
	buff := bytes.NewBuffer(pbytes)

	return buff
}

// 구조체를 buffer로 변환해주는 함수
func ConvertStructToBuff(target interface{}) *bytes.Buffer {
	pbytes, _ := json.Marshal(target)
	buff := bytes.NewBuffer(pbytes)

	return buff
}

// 파라미터로 *http.Requse를 넣으면 요청을 실행한 후 응답과 응답body를 읽은 []byte를 반환함
func DoClient(req *http.Request) ([]byte, *http.Response) {
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		panic(err)
	}

	bytes, _ := ioutil.ReadAll(res.Body)

	return bytes, res
}

// types.Transaction의 트랜젝션 데이터들을 web3.Transaction으로 변환하여 반환함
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

func GetPassword(ingredient string) (string, string) {
	if ingredient == "" {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetPassword->nickname", ingredient)
		return "", "nickname cannot be empty-string"
	}
	password := sha512.Sum512([]byte(ingredient))

	return hexutil.Encode(password[:])[2:], ""
}

// key파일 이름에 해당하는 경로를 반환함
func GetKeystorePath(filename string, foldername string) (string, error) {
	if filename == "" || foldername == "" {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetKeystorePath->filename", filename)
		utility.PrintLog(bcncommon.SystemLogDebug, "GetKeystorePath->foldername", foldername)
		return "", errors.New("account & nickname cannot be empty-string")
	}

	u, err := url.Parse("https://mafia-nft.s3.ap-northeast-2.amazonaws.com")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetKeystorePath->Parse", err)
		return "", err
	}

	u.Path = path.Join(u.Path, filepath.Base(useConfig.KeyFileKlayKeyStore), foldername, filename+".json")

	return u.String(), nil
}

// 계정에 해당하는 키를 반환함
func GetKey(account string, ingredient string) (*keystore.Key, error) {
	keyFilePath, err := GetKeystorePath(account, ingredient)
	if err != nil {
		return &keystore.Key{}, err
	}

	resp, err := http.Get(keyFilePath)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetKey->Get", err)
		return &keystore.Key{}, err
	}
	defer resp.Body.Close()

	// 결과 출력
	keyData, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetKey->ReadAll", err)
		return &keystore.Key{}, err
	}

	password, errMsg := GetPassword(ingredient)
	if errMsg != "" {
		return &keystore.Key{}, errors.New(errMsg)
	}

	key, err := keystore.DecryptKey(keyData, password)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetKey->DecryptKey", err)
		return &keystore.Key{}, err
	}

	return key, nil
}

// key에서 privateKey를 추출하여 반환함
func GetPrivateKey(key *keystore.Key) (*ecdsa.PrivateKey, error) {
	privateKeyByte := crypto.FromECDSA(key.PrivateKey)
	privateKeyHex := hex.EncodeToString(privateKeyByte)
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetPrivateKey->HexToECDSA", err)
		return &ecdsa.PrivateKey{}, err
	}

	return privateKey, nil
}

// 트랜잭션에 담을 inputData를 만들어서 반환함
func GetInputData(abiStr string, method string, parameters ...interface{}) ([]byte, string) {
	parsed, err := abi.JSON(strings.NewReader(abiStr))
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetInputData->JSON", err)
		return []byte{}, "cannot parse abi"
	}

	input, err := parsed.Pack(method, parameters...)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetInputData->Pack", err)
		return []byte{}, "cannot Pack parsed abi"
	}

	return input, ""
}

// 트랜잭션을 생성함
func CreateTx(privateKey *ecdsa.PrivateKey, client web3.Client, to string, input []byte, value *big.Int) (*types.Transaction, string) {
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		utility.PrintLog(bcncommon.SystemLogDebug, "CreateTx->publicKey.(*ecdsa.PublicKey)", ok)
		return nil, "*ecdsa.PublicKey assertion error"
	}

	gasPrice, err := client.GetGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CreateTx->GetGasPrice", err)
		return nil, "cannot get gas price"
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	toAddress := common.HexToAddress(to)

	nonce, err := client.GetPendingTransactionCount(context.Background(), fromAddress)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CreateTx->GetPendingTransactionCount", err)
		return nil, "cannot get pending transaction count"
	}

	tx := types.NewTransaction(nonce, toAddress, value, GAS_LIMIT, gasPrice, input)

	return tx, ""
}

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

func GetContractData(name string) (string, string) {
	dirPath, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	binDataByte, err := ioutil.ReadFile(dirPath + "/" + name + ".bin")
	if err != nil {
		panic(err)
	}

	binData := hexutil.Encode(binDataByte)

	abiDataByte, err := ioutil.ReadFile(dirPath + "/" + name + ".abi")
	if err != nil {
		panic(err)
	}
	abiData := string(abiDataByte)

	return binData, abiData
}

func GetCommonTxData(account string, nickname string, client web3.Client) (klaytn_model.CommonTxData, string) {
	key, err := GetKey(account, nickname)
	if err != nil {
		return klaytn_model.CommonTxData{}, "cannot get key"
	}

	privateKey, err := GetPrivateKey(key)
	if err != nil {
		return klaytn_model.CommonTxData{}, "cannot get private key"
	}

	chainID, err := client.GetChainID(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetCommonTxData->GetChainID", err)
		return klaytn_model.CommonTxData{}, "cannot get chainID"
	}

	return klaytn_model.CommonTxData{Key: key, PrivateKey: privateKey, ChainID: chainID}, ""
}

func SendTx(txData klaytn_model.TxData) (*web3.Transaction, string) {
	tx, creaTxErr := CreateTx(txData.PrivateKey, txData.Client, txData.ToAddr, txData.Input, txData.Value)
	if creaTxErr != "" {
		return nil, creaTxErr
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(txData.ChainID), txData.PrivateKey)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SendTx->SignTx", err)
		return nil, "cannot sign transaction"
	}

	raw, err := rlp.EncodeToBytes(signedTx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SendTx->EncodeToBytes", err)
		return nil, "cannot encode signedTx to bytes"
	}

	err = txData.Client.SendRawTransaction(context.Background(), raw)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SendTx->SendRawTransactino", err)
		return nil, "cannot send raw transaction"
	}

	rtx := ConvertTx(signedTx, common.HexToAddress(txData.FromAddr))

	return rtx, ""
}

func CallMsg(callMsgData klaytn_model.CallMsgData) ([]byte, string) {
	var emptyRet []byte
	gasPrice, errGas := callMsgData.Client.GetGasPrice(context.Background())
	if errGas != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CallMsg->GetGasPrice", errGas)
		return emptyRet, "gas price error"
	}

	msg := web3.CallMsg{From: &callMsgData.FromAddr, To: &callMsgData.ToAddr, Gas: GAS_LIMIT, GasPrice: gasPrice, Value: callMsgData.Value, Data: callMsgData.Input}

	out, err := callMsgData.Client.Call(context.Background(), msg)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CallMsg->Call", err)
		return emptyRet, "eth_call error"
	}

	return out, ""
}
