package klaytnsdkservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlcommon "bcapi/com/bizmodels/common"
	klaytnmodel "bcapi/lib/klaytnsdk/bizmodels/common"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	utility "bcapi/lib/utility"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"sync"

	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/shopspring/decimal"

	// "encoding/hex"
	"math/big"
	"strconv"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/gochain/v3/common/hexutil"
	"github.com/gochain/gochain/v3/core/types"
	"gorm.io/gorm"

	// "github.com/gochain/gochain/v3/crypto"
	"github.com/gochain/gochain/v3/rpc"
	"github.com/gochain/web3"
)

const (
	GasLimit = uint64(8500000)
)

var (
	useConfig   bmlcommon.SysUseConfig // 환경설정
	s3Info      klaytnmodel.S3Info
	abiMap      = make(map[string]string)
	mutex       = new(sync.Mutex)
	loadFlag    = false
	rClientHost string
)

type PSFileInfo struct {
	FileName string `json:"file_name"`
	UserName string `json:"user_name"`
}

func init() {
	useConfig = utility.GetConfig()
	s3Info = klaytnmodel.S3Info{
		AwsS3Region:  useConfig.AwsBucketInfoAwsRegion,
		AwsAccessKey: useConfig.AwsBucketInfoAwsAccessKey,
		AwsSecretKey: useConfig.AwsBucketInfoAwsSecretKey,
		BucketName:   useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile],
	}

	// web3의 rpc클라이언트로 직접 연결이 필요할 때 사용
	switch useConfig.SystemMode {
	case bcncommon.SystemModeReal:
		rClientHost = useConfig.KlaytnServer[1]
	default:
		rClientHost = useConfig.KlaytnServer[0]
	}
}

// CreateAccount : go-ethereum의 keystore를 이용하여 지갑을 생성하여 반환하는 함수
// @Summary :
// @Description :
// @Param ingredients ...string
// @Return bool, string, accounts.Account, string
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
// @Param m klaytnmodel.BalanceOfForm, contractType string, decimals int32, client web3.Client
// @Return int64, string
func BalanceOf(m klaytnmodel.BalanceOfForm, contractType string, decimals int32, client web3.Client) (big.Int, decimal.Decimal, string) {
	fromAddr := common.HexToAddress(m.Account)
	input, errMsg := klaytnsdkutility.GetInputData(abiMap[contractType], "balanceOf", fromAddr)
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
// @Param client web3.Client, ctx context.Context
// @Return uint64, error
func GetLatestBlockNumber(client web3.Client, ctx context.Context) (uint64, error) {
	if ctx == nil {
		ctx = context.TODO()
	}

	block, err := client.GetBlockByNumber(ctx, nil, false)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetLatestBlockNumber->GetBlockByNumber", err.Error())
		return 0, err
	}

	return block.Number.Uint64(), nil
}

// GetBlockByNumber : web3.Client에 연결된 체인에서 블록번호에 해당하는 블록을 가져오는 함수
// @Summary :
// @Description :
// @Param client web3.Client, bNumber uint64, includeTxs bool, ctx context.Context
// @Return *web3.Block
func GetBlockByNumber(client web3.Client, bNumber uint64, includeTxs bool, ctx context.Context) (*web3.Block, error) {
	if ctx == nil {
		ctx = context.TODO()
	}

	blockNumber := new(big.Int).SetUint64(bNumber)
	block, err := client.GetBlockByNumber(ctx, blockNumber, includeTxs)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetBlockByNumber->GetBlockByNumber", err.Error())
		return &web3.Block{}, err
	}

	return block, nil
}

// GetTransactionReceipt : web3.Client에 연결된 체인에서 hash에 해당하는 receipt를 가져오는 함수
// @Summary :
// @Description :
// @Param client web3.Client, hashHex string, ctx context.Context
// @Return *web3.Receipt, error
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
// @Param txHash common.Hash
// @Return *klaytnmodel.ReceiptNew, error
func GetTransactionReceiptNew(txHash common.Hash) (*klaytnmodel.ReceiptNew, error) {
	rClient, err := rpc.Dial(rClientHost)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetTransactionReceiptNew->Dial", err.Error())
		return &klaytnmodel.ReceiptNew{}, err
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
// @Param
// @Return uint64, error
func BlockNumber() (uint64, error) {
	var emptyRet uint64
	rClient, err := rpc.Dial(rClientHost)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "BlockNumber->Dial", err.Error())
		return emptyRet, err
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
// @Param sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, value *big.Int, client web3.Client
// @Return *web3.Transaction, string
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
// @Param sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, value *big.Int, client web3.Client
// @Return *web3.Transaction, string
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
// @Param sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, value *big.Int, client web3.Client, gasPrice, gasLimit int64
// @Return *web3.Transaction, string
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
// @Param msg map[string]interface{}, client web3.Client
// @Return string, int64, int64, error
func GetEstimateGas(msg map[string]interface{}, client web3.Client) (string, int64, int64, error) {
	var emptyRet string
	rClient, err := rpc.Dial(rClientHost)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->Dial", err.Error())
		return emptyRet, 0, 0, err
	}

	gasPrice, errGas := client.GetGasPrice(context.Background())
	if errGas != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->GetGasPrice", errGas)
		return emptyRet, 0, 0, errGas
	}

	gasPriceString := common.ToHex(gasPrice.Bytes())
	for {
		if strings.Compare(gasPriceString[:3], "0x0") == 0 {
			gasPriceString = gasPriceString[:2] + gasPriceString[3:]
		} else {
			break
		}
	}
	msg["GasPrice"] = gasPriceString
	// msg["maxPriorityFeePerGas"] = gasPriceString
	// msg["maxFeePerGas"] = gasPriceString
	msg["Gas"] = hexutil.EncodeUint64(GasLimit)

	var gasUsedHexStr string
	callError := rClient.CallContext(context.TODO(), &gasUsedHexStr, "eth_estimateGas", msg)
	if callError != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->CallContext.eth_estimateGas", callError.Error())
		return emptyRet, 0, 0, callError
	}

	gasUsedInt64, err := strconv.ParseInt(gasUsedHexStr, 0, 64)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->ParseInt", err.Error())
		return emptyRet, 0, 0, err
	}

	var feeHistory klaytnmodel.FeeHistory
	historyError := rClient.CallContext(context.TODO(), &feeHistory, "eth_feeHistory", []interface{}{"0x1", "latest", make([]float64, 0)}...)
	if historyError != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->CallContext.eth_feeHistory", historyError.Error())
		return emptyRet, 0, 0, historyError
	}

	if feeHistory.BaseFeePerGas == nil || len(feeHistory.BaseFeePerGas) == 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->length check", callError.Error())
		return emptyRet, 0, 0, errors.New("length error")
	}

	gasInt64, err := strconv.ParseInt(feeHistory.BaseFeePerGas[0].String(), 0, 64)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->ParseInt", err.Error())
		return emptyRet, 0, 0, err
	}

	ret := klaytnsdkutility.GetTxFee(gasInt64, gasUsedInt64)

	return ret, gasInt64, gasUsedInt64, nil
}

// GetEstimateGasWithRpcClient : rpc 클라이언트를 파라미터로 받아 트랜잭션 실행 가스를 예측하여 반환하는 함수
// @Summary :
// @Description :
// @Param msg map[string]interface{}, rClient *rpc.Client
// @Return string, int64, int64, error
func GetEstimateGasWithRpcClient(msg map[string]interface{}, rClient *rpc.Client) (string, int64, int64, error) {
	var emptyRet string
	var gasPriceStr string
	callError := rClient.CallContext(context.TODO(), &gasPriceStr, "eth_gasPrice")
	if callError != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->CallContext.eth_estimateGas", callError.Error())
		return emptyRet, 0, 0, callError
	}

	msg["GasPrice"] = gasPriceStr
	msg["Gas"] = hexutil.EncodeUint64(GasLimit)

	var gasUsedHexStr string
	callError = rClient.CallContext(context.TODO(), &gasUsedHexStr, "eth_estimateGas", msg)
	if callError != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->CallContext.eth_estimateGas", callError.Error())
		return emptyRet, 0, 0, callError
	}

	gasUsedInt64, err := strconv.ParseInt(gasUsedHexStr, 0, 64)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->ParseInt", err.Error())
		return emptyRet, 0, 0, err
	}

	var feeHistory klaytnmodel.FeeHistory
	historyError := rClient.CallContext(context.TODO(), &feeHistory, "eth_feeHistory", []interface{}{"0x1", "latest", make([]float64, 0)}...)
	if historyError != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->CallContext.eth_feeHistory", historyError.Error())
		return emptyRet, 0, 0, historyError
	}

	if feeHistory.BaseFeePerGas == nil || len(feeHistory.BaseFeePerGas) == 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->length check", callError.Error())
		return emptyRet, 0, 0, errors.New("length error")
	}

	gasInt64, err := strconv.ParseInt(feeHistory.BaseFeePerGas[0].String(), 0, 64)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetEstimateGas->ParseInt", err.Error())
		return emptyRet, 0, 0, err
	}

	ret := klaytnsdkutility.GetTxFee(gasInt64, gasUsedInt64)

	return ret, gasInt64, gasUsedInt64, nil
}

// ExecTx : 트랜잭션을 요청하는 함수
// @Summary :
// @Description :
// @Param execTxInfo klaytnmodel.ExecTxInfo, client web3.Client, args ...interface{}
// @Return *web3.Transaction, string
func ExecTx(execTxInfo klaytnmodel.ExecTxInfo, client web3.Client, args ...interface{}) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxData(execTxInfo.Path, execTxInfo.Bucket, execTxInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	input, errMsg := klaytnsdkutility.GetInputData(abiMap[execTxInfo.ContractType], execTxInfo.FuncName, args...)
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
// @Param execTxInfo klaytnmodel.ExecTxInfo, client web3.Client, args ...interface{}
// @Return *web3.Transaction, string
func ExecNewTx(execTxInfo klaytnmodel.ExecTxInfo, client web3.Client, args ...interface{}) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxDataNew(execTxInfo.Path, execTxInfo.Bucket, execTxInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	input, errMsg := klaytnsdkutility.GetInputData(abiMap[execTxInfo.ContractType], execTxInfo.FuncName, args...)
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

// ExecNewTxWithFixedFee : 지정한 gasPrice, gasLimit 값을 사용하여 트랜잭션을 요청하는 함수(EIP-1559 동적 가스비 적용)
// @Summary :
// @Description : ExecNewTx 함수에서 파생
// @Param execTxInfo klaytnmodel.ExecTxInfo, client web3.Client, garPrice, gasLimit int64, args ...interface{}
// @Return *web3.Transaction, string
func ExecNewTxWithFixedFee(execTxInfo klaytnmodel.ExecTxInfo, client web3.Client, gasPrice, gasLimit int64, args ...interface{}) (*web3.Transaction, string) {
	commonTxData, errMsg := klaytnsdkutility.GetCommonTxDataNew(execTxInfo.Path, execTxInfo.Bucket, execTxInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	input, errMsg := klaytnsdkutility.GetInputData(abiMap[execTxInfo.ContractType], execTxInfo.FuncName, args...)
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

// GetLatestAbiMap : Get latest abi info from s3 bucket
// @Summary : This function is automatically called by goroutin every 5minutes to get the latest abi information from the s3 bucket
// @Description :
// @Param db *gorm.DB
// @Return
func GetLatestAbiMap(db *gorm.DB) {
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "getLatestAbiMap-->Notice", "abi최신화 시작")

	abiMapNew := make(map[string]string)

	type smctrtAbiMap struct {
		SmctrtAddr string
		AbiKey     string
		Path       string
	}

	var cartSmctrtInfo []smctrtAbiMap
	dbCartSmctrtInfo := db.Select("smctrt_addr, smctrt_no as abi_key, abi_file_path as path")
	dbCartSmctrtInfo = dbCartSmctrtInfo.Table("cart_smctrt_info")
	dbCartSmctrtInfo = dbCartSmctrtInfo.Where("smctrt_st_cd = 'BC00400001'")
	dbCartSmctrtInfo = dbCartSmctrtInfo.Scan(&cartSmctrtInfo)
	if err := dbCartSmctrtInfo.Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "getLatestAbiMap->dbCartSmctrtInfo.Scan", err.Error())
		utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "getLatestAbiMap-->카르텔 abi파일 전체 load 실패")
		return
	}

	for _, info := range cartSmctrtInfo {

		u, err := url.Parse(info.Path)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "getLatestAbiMap->dbCartSmctrtInfo.Scan", err.Error())
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "getLatestAbiMap-->abi파일 load 실패", "smctrt_addr: ", info.SmctrtAddr, " ", "smctrt_no: ", info.AbiKey, " ", "abi_file_path: ", info.Path)
			continue
		}
		abiPath := u.Path

		if strings.HasPrefix(abiPath, "/") {
			abiPath = abiPath[1:]
		}

		abi, err := klaytnsdkutility.GetAbi(abiPath)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "getLatestAbiMap-->GetAbi", err.Error())
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "getLatestAbiMap-->abi파일 load 실패", "smctrt_addr: ", info.SmctrtAddr, " ", "smctrt_no: ", info.AbiKey, " ", "abi_file_path: ", info.Path)
			continue
		}

		abiMapNew[info.AbiKey] = abi
	}

	// 스마트컨트랙트정보와 스마트컨트랙트구분코드에 해당하는 참조값 모두 가져옴
	var smctrtInfo []smctrtAbiMap
	dbSmctrtInfo := db.Select("smctrt_addr, smctrt_cd as abi_key, refn_value_1 as path")
	dbSmctrtInfo = dbSmctrtInfo.Table("smctrt_info si")
	dbSmctrtInfo = dbSmctrtInfo.Joins("JOIN com_cd_info ccm ON si.smctrt_cd = ccm.com_cd")
	dbSmctrtInfo = dbSmctrtInfo.Where("smctrt_st_cd = 'BC00400001'")
	dbSmctrtInfo = dbSmctrtInfo.Scan(&smctrtInfo)
	if err := dbSmctrtInfo.Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "getLatestAbiMap->dbSmctrtInfo.Scan", err.Error())
		utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "getLatestAbiMap-->카르텔 abi파일 전체 load 실패")
		return
	}

	for _, info := range smctrtInfo {
		// 유틸리티카드에 해당하는 스마트컨트랙트 코드
		if strings.Compare(info.AbiKey, "BC00300000") == 0 {
			continue
		}

		abiPath := filepath.Join(info.SmctrtAddr, info.Path)
		abiPath = strings.ReplaceAll(abiPath, "\\", "/")
		abi, err := klaytnsdkutility.GetAbi(abiPath)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "getLatestAbiMap-->GetAbi", err.Error())
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "getLatestAbiMap-->abi파일 load 실패", "smctrt_addr: ", info.SmctrtAddr, " ", "smctrt_no: ", info.AbiKey, " ", "abi_file_path: ", info.Path)
			continue
		}

		abiMapNew[info.AbiKey] = abi
	}
	mutex.Lock()
	defer mutex.Unlock()
	abiMap = abiMapNew
}

// GetAbiMap : 사용하는 모든 컨트랙트의 abi가 담긴 map을 반환하는 함수
// @Summary :
// @Description :
// @Param
// @Return map[string]string
func GetAbiMap() map[string]string {
	mutex.Lock()
	defer mutex.Unlock()
	return abiMap
}

// GetEventLogs : receipt의 event log를 읽어서 반환하는 함수
// @Summary :
// @Description :
// @Param receipt klaytnsdkbmlcommon.ReceiptNew, abi string
// @Return bool, []klaytnsdkbmlcommon.EventLogs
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

// CheckTxHash : 트랜잭션의 hash로 블록생성여부를 확인하는 함수
// @Summary :
// @Description :
// @Param tx *web3.Transaction, client web3.Client
// @Return bool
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
// @Param tx txHashStr string, receipt *klaytnsdkbmlcommon.ReceiptNew, err error
// @Return string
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
// @Param client rpc.Client, ctx context.Context, fromBlock uint64, toBlock uint64, addresses, topics []string, pBlockHash *string
// @Return *web3.Receipt, error
func GetLogs(rClient *rpc.Client, ctx context.Context, fromBlock, toBlock uint64, addresses, topics [][]string, pBlockHash *string) (logs []types.Log, err error) {
	if rClient == nil {
		rClient, err = rpc.Dial(rClientHost)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "GetLogs->Dial", err)
			return nil, err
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
// @Param tx interface{}, client interface{}, status *string
// @Return bool, *klaytnmodel.ReceiptNew, string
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
