package polygonsdkservice

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	klaytnmodel "bcapi/lib/klaytnsdk/bizmodels/common"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"bytes"
	"context"
	"fmt"
	"math/big"
	"path/filepath"
	"strconv"
	"strings"

	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/shopspring/decimal"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/gochain/v3/common/hexutil"
	"github.com/gochain/gochain/v3/core/types"
	"github.com/gochain/gochain/v3/rpc"
	"github.com/gochain/web3"
)

const (
	GasLimit = uint64(8500000)
)

var (
	rClientHost  string
	rClientOrign string
)

type PSFileInfo struct {
	FileName string `json:"file_name"`
	UserName string `json:"user_name"`
}

func init() {
	// web3의 rpc클라이언트로 직접 연결이 필요할 때 사용
	rClientHost = app.GetConfig().PolygonServer[0]
	rClientOrign = app.GetConfig().PolygonOrign
}

// CreateAccount : go-ethereum의 keystore를 이용하여 지갑을 생성하여 반환하는 함수
// @Summary :
// @Description :
func CreateAccount(localKeystorePath string, ingredients ...string) (bool, string, accounts.Account, string) {
	if ingredients == nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "CreateAccount->ingredients", ingredients)
		return false, "", accounts.Account{}, ""
	}

	ingredient := filepath.Join(ingredients...)

	ingredientsBuf := bytes.NewBuffer(make([]byte, 0))
	ingredientsBuf.WriteString(ingredient)

	localKeystorePath += ingredient

	hashed, errMsg := klaytnsdkutility.MakeHash(ingredient)
	if strings.Compare(errMsg, "") != 0 {
		return false, errMsg, accounts.Account{}, ""
	}

	ks := keystore.NewKeyStore(localKeystorePath, keystore.StandardScryptN, keystore.StandardScryptP)
	account, err := ks.NewAccount(hashed)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "CreateAccount->NewAccount", err.Error())
		return false, err.Error(), accounts.Account{}, ""
	}

	return true, "", account, hashed
}

// func DeployContract(m klaytnmodel.DeployContractForm, client web3.Client) (*web3.Transaction, string) {
// 	key, err := klaytnsdkutility.GetKey(m.Account, m.Nickname)
// 	if err != nil {
// 		return nil, "cannot get key"
// 	}

// 	privateKeyByte := crypto.FromECDSA(key.PrivateKey)
// 	privateKey := hex.EncodeToString(privateKeyByte)
// 	binData, abiData := klaytnsdkutility.GetContractData("Price")

// 	gasPrice, errGas := client.GetGasPrice(context.Background())
// 	if errGas != nil {
// 		return nil, "gas price error"
// 	}

// 	tx, errDeploy := web3.DeployContract(context.Background(), client, privateKey, binData, abiData, gasPrice, GasLimit)
// 	if errDeploy != nil {
// 		return nil, "deploy error"
// 	}

// 	return tx, ""
// }

// BalanceOf : 컨트랙트의 balanceOf를 호출하여 지갑에 해당하는 토큰밸런스를 반환하는 함수
// @Summary :
// @Description :
func BalanceOf(m klaytnmodel.BalanceOfForm, contractType string, decimals int32, client web3.Client) (big.Int, decimal.Decimal, string) {
	fromAddr := common.HexToAddress(m.Account)
	input, errMsg := klaytnsdkutility.GetInputData(klaytnsdkservice.GetAbiMap()[contractType], "balanceOf", fromAddr)
	if strings.Compare(errMsg, "") != 0 {
		var emptyRet big.Int
		return emptyRet, decimal.Zero, errMsg
	}
	callMsgData := klaytnmodel.CallMsgData{
		Client:   client,
		FromAddr: fromAddr,
		ToAddr:   common.HexToAddress(m.To),
		Input:    input,
		Value:    big.NewInt(0),
	}

	out, errMsg, _ := klaytnsdkutility.CallMsg(callMsgData)
	ret := big.NewInt(0).SetBytes(out)

	retDecimal := decimal.NewFromBigInt(ret, -decimals)

	return *ret, retDecimal, errMsg
}

// func OwnerOf(m klaytnmodel.OwnerOfForm, client web3.Client) (string, string) {
// 	input, errMsg := klaytnsdkutility.GetInputData(PriceABI, "ownerOf", big.NewInt(m.TokenID))
// 	if errMsg != "" {
// 		var emptyRet string
// 		return emptyRet, errMsg
// 	}
// 	callMsgData := klaytnmodel.CallMsgData{
// 		Client:   client,
// 		FromAddr: common.HexToAddress(m.Account),
// 		ToAddr:   common.HexToAddress(m.To),
// 		Input:    input,
// 		Value:    big.NewInt(0),
// 	}

// 	out, errMsg, _ := klaytnsdkutility.CallMsg(callMsgData)
// 	ret := common.Bytes2Hex(out)

// 	return ret, errMsg
// }

// GetLatestBlockNumber : web3.Client에 연결된 체인의 마지막 블록번호를 가져오는 함수
// @Summary :
// @Description :
func GetLatestBlockNumber(client web3.Client, ctx context.Context) (uint64, error) {
	if ctx == nil {
		ctx = context.TODO()
	}

	block, err := client.GetBlockByNumber(ctx, nil, false)
	if err != nil {
		if strings.Compare(err.Error(), "server returned non-empty transaction list but block header indicates no transactions") == 0 {
			// print warning log since this is not real error (known polygon issue)
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "GetLatestBlockNumber->GetBlockByNumber", err.Error())
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "GetLatestBlockNumber->GetBlockByNumber", err.Error())
		}
		return 0, err
	}

	return block.Number.Uint64(), nil
}

// GetBlockByNumber : web3.Client에 연결된 체인에서 블록번호에 해당하는 블록을 가져오는 함수
// @Summary :
// @Description :
func GetBlockByNumber(client web3.Client, bNumber uint64, includeTxs bool, ctx context.Context) (*web3.Block, error) {
	if ctx == nil {
		ctx = context.TODO()
	}

	blockNumber := new(big.Int).SetUint64(bNumber)
	block, err := client.GetBlockByNumber(ctx, blockNumber, includeTxs)
	if err != nil {
		if strings.Compare(err.Error(), "server returned non-empty transaction list but block header indicates no transactions") == 0 {
			// print warning log since this is not real error (known polygon issue)
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "GetBlockByNumber->GetBlockByNumber", err.Error())
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "GetBlockByNumber->GetBlockByNumber", err.Error())
		}
		return &web3.Block{}, err
	}

	return block, nil
}

// GetTransactionReceipt : web3.Client에 연결된 체인에서 hash에 해당하는 receipt를 가져오는 함수
// @Summary :
// @Description :
func GetTransactionReceipt(client web3.Client, hashHex string, ctx context.Context) (*web3.Receipt, error) {
	if ctx == nil {
		ctx = context.TODO()
	}

	comHash := common.HexToHash(hashHex)
	receipt, err := client.GetTransactionReceipt(ctx, comHash)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetTransactionReceipt->GetTransactionReceipt", err.Error())
		return &web3.Receipt{}, err
	}

	return receipt, nil
}

// GetTransactionReceiptNew : web3.Client에 연결된 체인에서 hash에 해당하는 receipt를 가져오는 함수(effectiveGasPrice포함)
// @Summary :
// @Description :
func GetTransactionReceiptNew(txHash common.Hash) (*klaytnmodel.ReceiptNew, error) {
	rClient, err := rpc.Dial(rClientHost)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetTransactionReceiptNew->Dial", err.Error())
		return &klaytnmodel.ReceiptNew{}, err
	}

	if len(rClientOrign) > 0 {
		rClient.SetHeader("Origin", rClientOrign)
	}

	var receipt *klaytnmodel.ReceiptNew
	callError := rClient.CallContext(context.TODO(), &receipt, "eth_getTransactionReceipt", txHash)
	if err == nil {
		if receipt == nil {
			return nil, web3.NotFoundErr
		}
	}

	return receipt, callError
}

// BlockNumber : web3.Client에 연결된 체인에서 블록번호를 가져오는 함수
// @Summary :
// @Description :
func BlockNumber() (uint64, error) {
	var emptyRet uint64
	rClient, err := rpc.Dial(rClientHost)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "BlockNumber->Dial", err.Error())
		return emptyRet, err
	}

	if len(rClientOrign) > 0 {
		rClient.SetHeader("Origin", rClientOrign)
	}

	var blockNumber string
	callError := rClient.CallContext(context.Background(), &blockNumber, "eth_blockNumber")
	if callError != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "BlockNumber->CallContext", callError.Error())
		return emptyRet, err
	}

	ret, err := hexutil.DecodeUint64(blockNumber)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "BlockNumber->DecodeUint64", err.Error())
		return emptyRet, err
	}

	return ret, nil
}

// SendCoin : 코인을 전송하는 함수
// @Summary :
// @Description :
func SendCoin(sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, value *big.Int, client web3.Client) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxData(sendCoinInfo.Path, sendCoinInfo.Bucket, sendCoinInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	txData := klaytnmodel.TxData{
		CommonTxData: commonTxData,
		Client:       client,
		ToAddr:       sendCoinInfo.To,
		FromAddr:     sendCoinInfo.Account,
		Input:        make([]byte, 0),
		Value:        value,
	}

	return klaytnsdkutility.SendTx(txData)
}

// SendCoinNew : 코인을 전송하는 함수(EIP-1559)
// @Summary :
// @Description :
func SendCoinNew(sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, value *big.Int, client web3.Client) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxDataNew(sendCoinInfo.Path, sendCoinInfo.Bucket, sendCoinInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	txData := klaytnmodel.TxData{
		CommonTxData: commonTxData,
		Client:       client,
		ToAddr:       sendCoinInfo.To,
		FromAddr:     sendCoinInfo.Account,
		Input:        make([]byte, 0),
		Value:        value,
	}

	return klaytnsdkutility.SendNewTx(txData, 0, 0)
}

// SendCoinWithFixedFee : 지정한 gasPrice, gasLimit 값을 사용하여 코인을 전송하는 함수(EIP-1559)
// @Summary :
// @Description : SendCoinNew 함수에서 파생
func SendCoinWithFixedFee(sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, value *big.Int, client web3.Client, gasPrice, gasLimit int64) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxDataNew(sendCoinInfo.Path, sendCoinInfo.Bucket, sendCoinInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	txData := klaytnmodel.TxData{
		CommonTxData: commonTxData,
		Client:       client,
		ToAddr:       sendCoinInfo.To,
		FromAddr:     sendCoinInfo.Account,
		Input:        make([]byte, 0),
		Value:        value,
	}

	return klaytnsdkutility.SendNewTx(txData, gasPrice, gasLimit)
}

// GetEstimateGas : 트랜잭션 실행 가스를 예측하여 반환하는 함수
// @Summary :
// @Description :
func GetEstimateGas(msg map[string]interface{}, client web3.Client) (string, int64, int64, error) {
	rClient, err := rpc.Dial(rClientHost)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->Dial", err.Error())
		return "", 0, 0, err
	}

	if len(rClientOrign) > 0 {
		rClient.SetHeader("Origin", rClientOrign)
	}

	var gasPrice *big.Int
	gasPrice, err = client.GetGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->GetGasPrice", err)
		return "", 0, 0, err
	}

	var ret string
	err = rClient.CallContext(context.TODO(), &ret, "eth_estimateGas", msg)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->CallContext", err)
		return "", 0, 0, err
	}

	var gasUsed uint64
	gasUsed, err = strconv.ParseUint(ret, 0, 64)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->ParseUint", err)
		return "", 0, 0, err
	}

	fee := klaytnsdkutility.GetTxFee(gasPrice.Int64(), int64(gasUsed))

	return fee, gasPrice.Int64(), int64(gasUsed), nil
}

// GetEstimateGasWithRpcClient : rpc 클라이언트를 파라미터로 받아 트랜잭션 실행 가스를 예측하여 반환하는 함수
// @Summary :
// @Description :
func GetEstimateGasWithRpcClient(msg map[string]interface{}, rClient *rpc.Client) (string, int64, int64, error) {
	gasPrice, err := web3.NewClient(rClient).GetGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->GetGasPrice", err)
		return "", 0, 0, err
	}

	var ret string
	err = rClient.CallContext(context.TODO(), &ret, "eth_estimateGas", msg)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->CallContext", err)
		return "", 0, 0, err
	}

	var gasUsed uint64
	gasUsed, err = strconv.ParseUint(ret, 0, 64)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->ParseUint", err)
		return "", 0, 0, err
	}

	fee := klaytnsdkutility.GetTxFee(gasPrice.Int64(), int64(gasUsed))

	return fee, gasPrice.Int64(), int64(gasUsed), nil
}

// ExecTx : 트랜잭션을 요청하는 함수
// @Summary :
// @Description :
func ExecTx(execTxInfo klaytnmodel.ExecTxInfo, client web3.Client, args ...interface{}) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxData(execTxInfo.Path, execTxInfo.Bucket, execTxInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	input, errMsg := klaytnsdkutility.GetInputData(klaytnsdkservice.GetAbiMap()[execTxInfo.ContractType], execTxInfo.FuncName, args...)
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

	return klaytnsdkutility.SendTx(txData)
}

// ExecNewTx : 트랜잭션을 요청하는 함수(EIP-1559 동적 가스비 적용)
// @Summary :
// @Description :
func ExecNewTx(execTxInfo klaytnmodel.ExecTxInfo, client web3.Client, args ...interface{}) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxDataNew(execTxInfo.Path, execTxInfo.Bucket, execTxInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	input, errMsg := klaytnsdkutility.GetInputData(klaytnsdkservice.GetAbiMap()[execTxInfo.ContractType], execTxInfo.FuncName, args...)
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

// DeployContract : 컨트랙트를 배포하는 함수
// @Summary :
// @Description :
func DeployContract(execTxInfo klaytnmodel.ExecTxInfo, abiStr string, bytecode []byte, client web3.Client, args ...interface{}) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxDataNew(execTxInfo.Path, execTxInfo.Bucket, execTxInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	parsed, err := abi.JSON(strings.NewReader(abiStr))
	if err != nil {
		return nil, err.Error()
	}

	argsInput, err := parsed.Pack("", args...)
	if err != nil {
		return nil, err.Error()
	}

	txData := klaytnmodel.TxData{
		CommonTxData: commonTxData,
		Client:       client,
		ToAddr:       execTxInfo.To,
		FromAddr:     execTxInfo.Account,
		Input:        append(bytecode, argsInput...),
		Value:        big.NewInt(0),
	}

	return klaytnsdkutility.SendNewTx(txData, 0, 0)
}

// ExecNewTxWithFixedFee : 지정한 gasPrice, gasLimit 값을 사용하여 트랜잭션을 요청하는 함수(EIP-1559 동적 가스비 적용)
// @Summary :
// @Description : ExecNewTx 함수에서 파생
func ExecNewTxWithFixedFee(execTxInfo klaytnmodel.ExecTxInfo, client web3.Client, gasPrice, gasLimit int64, args ...interface{}) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxDataNew(execTxInfo.Path, execTxInfo.Bucket, execTxInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	input, errMsg := klaytnsdkutility.GetInputData(klaytnsdkservice.GetAbiMap()[execTxInfo.ContractType], execTxInfo.FuncName, args...)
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

	return klaytnsdkutility.SendNewTx(txData, gasPrice, gasLimit)
}

// GetEventLogs : receipt의 event log를 읽어서 반환하는 함수
// @Summary :
// @Description :
func GetEventLogs(receipt klaytnsdkbmlcommon.ReceiptNew, abi string) (bool, []klaytnsdkbmlcommon.EventLogs) {
	var logs []klaytnsdkbmlcommon.EventLogs
	parsedAbi, _ := klaytnsdkutility.GetParsedAbi(abi)

	for _, logItem := range receipt.Logs {
		log := klaytnsdkbmlcommon.EventLogs{}
		log.Address = common.Address(logItem.Address)

		topicZero := ethcommon.BytesToHash(logItem.Topics[0].Bytes())
		event, err := parsedAbi.EventByID(topicZero)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->EventByID", "topicZero: "+topicZero.String())
			utility.PrintLog(nil, bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->EventByID", err.Error())
			return false, []klaytnsdkbmlcommon.EventLogs{}
		}
		log.Name = event.Name
		dataList, err := parsedAbi.Unpack(event.Name, logItem.Data)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->Unpack", "event.Name: "+event.Name)
			utility.PrintLog(nil, bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->Unpack", err.Error())
			return false, []klaytnsdkbmlcommon.EventLogs{}
		}

		params := make([]klaytnsdkbmlcommon.Param, 0, len(event.Inputs))
		topicIndex := 1 // indexed value are put in topic
		dataIndex := 0  // no indexed value are put in data
		for _, input := range event.Inputs {
			param := klaytnsdkbmlcommon.Param{}

			param.Name = input.Name
			param.Type = input.Type.String()
			var value interface{}
			if input.Indexed {
				value = logItem.Topics[topicIndex]
				topicIndex++
			} else {
				value = dataList[dataIndex]
				dataIndex++
			}
			param.Value = fmt.Sprintf("%v", value)

			params = append(params, param)
		}
		log.Params = params

		logs = append(logs, log)
	}

	if logs == nil {
		logs = make([]klaytnsdkbmlcommon.EventLogs, 0)
	}

	return true, logs
}

// GetNftEventLogs : receipt의 event log를 읽어서 반환하는 함수, 0번째 이벤트만 체크
// @Summary :
// @Description :
func GetNftEventLogs(receipt klaytnsdkbmlcommon.ReceiptNew, abi string) (bool, []klaytnsdkbmlcommon.EventLogs) {
	var logs []klaytnsdkbmlcommon.EventLogs
	parsedAbi, _ := klaytnsdkutility.GetParsedAbi(abi)

	logItem := receipt.Logs[0]

	log := klaytnsdkbmlcommon.EventLogs{}
	log.Address = common.Address(logItem.Address)

	topicZero := ethcommon.BytesToHash(logItem.Topics[0].Bytes())
	event, err := parsedAbi.EventByID(topicZero)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->EventByID", "topicZero: "+topicZero.String())
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->EventByID", err.Error())
		return false, []klaytnsdkbmlcommon.EventLogs{}
	}
	log.Name = event.Name
	dataList, err := parsedAbi.Unpack(event.Name, logItem.Data)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->Unpack", "event.Name: "+event.Name)
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->Unpack", err.Error())
		return false, []klaytnsdkbmlcommon.EventLogs{}
	}

	params := make([]klaytnsdkbmlcommon.Param, 0, len(event.Inputs))
	topicIndex := 1 // indexed value are put in topic
	dataIndex := 0  // no indexed value are put in data
	for _, input := range event.Inputs {
		param := klaytnsdkbmlcommon.Param{}

		param.Name = input.Name
		param.Type = input.Type.String()
		var value interface{}
		if input.Indexed {
			value = logItem.Topics[topicIndex]
			topicIndex++
		} else {
			value = dataList[dataIndex]
			dataIndex++
		}
		param.Value = fmt.Sprintf("%v", value)

		params = append(params, param)
	}
	log.Params = params

	logs = append(logs, log)

	if logs == nil {
		logs = make([]klaytnsdkbmlcommon.EventLogs, 0)
	}

	return true, logs
}

// CheckTxHash : 트랜잭션의 hash로 블록생성여부를 확인하는 함수
// @Summary :
// @Description :
func CheckTxHash(tx *web3.Transaction, client web3.Client) (bool, *web3.Transaction) {

	/*
		** 트랜잭션 해시에 있는 input data decode **
		https://ethereum.stackexchange.com/questions/29809/how-to-decode-input-data-with-abi-using-golang
	*/

	var ret bool
	txByHash, err := client.GetTransactionByHash(context.Background(), tx.Hash)
	switch err {
	case web3.NotFoundErr:
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", "block not created yet")
		return ret, txByHash
	case nil:
		if txByHash == nil {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", "txByHash is nil")
		} else if txByHash.BlockNumber == nil {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", "transaction '"+tx.Hash.String()+"' is nil")
		} else {
			// 성공
			ret = true
		}
	default:
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", err.Error())
	}

	return ret, txByHash
}

// CheckReceiptStatus : klaytn_service의 GetTransactionReceiptNew의 반환값들을 넣고, receipt상태를 확인하여 반환하는 함수
// @Summary :
// @Description :
func CheckReceiptStatus(txHashStr string, receipt *klaytnsdkbmlcommon.ReceiptNew, err error) string {
	txStatus := "WL00300001" // 전송중
	switch err {
	case web3.NotFoundErr:
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionReceipt", "receipt not created yet")
	case nil:
		if receipt == nil {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionReceipt", "transaction "+txHashStr+"'s receipt is nil")
		}
		if receipt.Status == 0 {
			txStatus = "WL00300003" // 실패
		} else if receipt.Status == 1 {
			txStatus = "WL00300002" // 성공
		}
	default:
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionReceipt", err.Error())
	}

	return txStatus
}

// GetLogs : web3.Client에 연결된 체인에서 필터링된 로그를 반환하는 함수
// @Summary :
// @Description :
func GetLogs(rClient *rpc.Client, ctx context.Context, fromBlock, toBlock uint64, addresses, topics [][]string, pBlockHash *string) (logs []types.Log, err error) {
	if rClient == nil {
		rClient, err = rpc.Dial(rClientHost)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "GetLogs->Dial", err)
			return nil, err
		}

		if len(rClientOrign) > 0 {
			rClient.SetHeader("Origin", rClientOrign)
		}
	}

	if ctx == nil {
		ctx = context.TODO()
	}

	msg := map[string]interface{}{
		"FromBlock": hexutil.EncodeUint64(fromBlock),
		"ToBlock":   hexutil.EncodeUint64(toBlock),
	}

	if addresses != nil {
		msg["Address"] = addresses
	}

	if topics != nil {
		msg["Topics"] = topics
	}

	if pBlockHash != nil {
		msg["BlockHash"] = *pBlockHash
	}

	err = rClient.CallContext(ctx, &logs, "klay_getLogs", msg)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetLogs->CallContext", err)
		return nil, err
	}

	return logs, nil
}

// CheckTxStatus : 해당되는 메인넷을 통해 transaction상태를 확인하고 receipt를 반환한다.
// @Summary :
// @Description :
func CheckTxStatus(tx interface{}, client web3.Client, status *string) (bool, *klaytnmodel.ReceiptNew, string) {
	var (
		receipt *klaytnmodel.ReceiptNew
		hashStr string
	)

	web3Tx, txOk := tx.(*web3.Transaction)
	if !txOk {
		utility.PrintLog(nil, bcncommon.SystemLogError, "CheckTxStatus-->tx.(*web3.Transaction)")
		return false, receipt, hashStr
	}

	hashStr = web3Tx.Hash.Hex()

	isChecked, _ := CheckTxHash(web3Tx, client)
	if isChecked {
		_receipt, err := GetTransactionReceiptNew(web3Tx.Hash)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "CheckTxStatus-->klaytnsdkservice.GetTransactionReceiptNew")
			utility.PrintLog(nil, bcncommon.SystemLogError, err.Error())
			return false, receipt, hashStr
		}
		*status = CheckReceiptStatus(web3Tx.Hash.String(), _receipt, err)
		receipt = _receipt
	}

	return true, receipt, hashStr
}
