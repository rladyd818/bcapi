package ethsdkutility

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	ethmodel "bcapi/lib/ethereumsdk/bizmodels/common"
	"bcapi/lib/utility"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io/ioutil"
	"math"
	"math/big"
	"net/http"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	bmlcommon "bcapi/com/bizmodels/common"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	ethcrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/gochain/v3/core/types"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
)

var (
	GAS_LIMIT = uint64(70000)
	useConfig bmlcommon.SysUseConfig // 환경설정
)

func init() {
	useConfig = utility.GetConfig()
}

// ChgHex : change hex, dec
func ChgHex(pVal int64, pBase int) string {
	rtnValue := strconv.FormatInt(int64(pVal), pBase)
	return rtnValue
}

// ChgHexOxAdd : change hex, dec
func ChgHexOxAdd(pVal int64, pBase int) string {
	rtnValue := "0x" + ChgHex(pVal, pBase)
	return rtnValue
}

// CalcTrsnExps : 전송비용 계산
func CalcTrsnExps(pClient *ethclient.Client) ethmodel.TransactionFeeInfo {
	var rtnInfo ethmodel.TransactionFeeInfo
	var gasPrice *big.Int
	var gasLimit *big.Int
	var transactionFee *big.Int
	var err error

	gasPrice, err = pClient.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CalcTrsnExps->CalcTrsnExps", err)
		return rtnInfo
	}

	gasLimit = big.NewInt(21000)

	transactionFee = transactionFee.Mul(gasPrice, gasLimit)

	rtnInfo.GasPrice = gasPrice
	rtnInfo.GasLimit = gasLimit
	rtnInfo.TransactionFee = transactionFee

	return rtnInfo
}

// ChgEthValue : wei(10^18)->eth
func ChgEthValue(pBalance *big.Int) big.Float {
	fbalance := new(big.Float)
	fbalance.SetString(pBalance.String())
	ethValue := new(big.Float).Quo(fbalance, big.NewFloat(math.Pow10(18)))
	return *ethValue
}

// ReSetAddr : lower to value...
func ReSetAddr(pAddress string) string {
	return strings.ToLower(pAddress)
}

// CreKeyStore : Keystore 생성
func CreKeyStore(pClient *ethclient.Client, pKeyStoreFilePath string, pPwd string) string {
	ks := keystore.NewKeyStore(pKeyStoreFilePath, keystore.StandardScryptN, keystore.StandardScryptP)
	account, err := ks.NewAccount(pPwd)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreKeyStore->NewAccount", err)
		return ""
	}

	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "CreKeyStore>account.Address.Hex()", account.Address.Hex())

	return account.Address.Hex()
}

// GetBalance : Balance 조회
func GetBalance(pClient *ethclient.Client, pAddress string) (decimal.Decimal, string, string) {

	var rtnVal decimal.Decimal

	account := ethcommon.HexToAddress(pAddress)
	balance, err := pClient.BalanceAt(context.Background(), account, nil)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetBalance->BalanceAt", err)
		return rtnVal, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "GetBalance>balance", balance)

	header, err := pClient.HeaderByNumber(context.Background(), nil)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetBalance->HeaderByNumber", err)
		return rtnVal, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	blockNumber := big.NewInt(header.Number.Int64())
	balanceAt, err := pClient.BalanceAt(context.Background(), account, blockNumber)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetBalance->BalanceAt", err)
		return rtnVal, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "GetBalance->balanceAt", balanceAt)

	//fbalance := new(big.Float)
	//fbalance.SetString(balanceAt.String())
	//ethValue := new(big.Float).Quo(fbalance, big.NewFloat(math.Pow10(18)))
	//utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "GetBalance->fbalance", fbalance)
	//utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "GetBalance->ethValue", ethValue)

	pendingBalance, err := pClient.PendingBalanceAt(context.Background(), account)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetBalance->PendingBalanceAt", err)
		return rtnVal, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "GetBalance->PendingBalanceAt", pendingBalance)

	wei := new(big.Int)
	wei.SetString(balanceAt.String(), 10)
	rtnVal = ToDecimal(wei, 18)

	return rtnVal, "", ""
}

// KyStoreKeyDcrpt : Keystore key 복호화
func KyStoreKeyDcrpt(pClient *ethclient.Client, pKeyStoreFilePath string, pPwd string) (*keystore.Key, string, string) {

	// 배포 account keystore 체크
	if !filepath.IsAbs(pKeyStoreFilePath) {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "KyStoreKeyDcrpt->IsAbs", "")
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 배포 account keystore 파일 읽기
	data, err := ioutil.ReadFile(pKeyStoreFilePath)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "KyStoreKeyDcrpt->ReadFile", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// key 복호화
	key, err := keystore.DecryptKey(data, pPwd)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "KyStoreKeyDcrpt->DecryptKey", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 개발 완료 시 주석 처리 : 민감정보
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "KyStoreKeyDcrpt->key.PrivateKey", key.PrivateKey)
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "KyStoreKeyDcrpt->key.PrivateKey.PublicKey", key.PrivateKey.PublicKey)

	return key, "", ""
}

// CreKeyStoreTransactOpts : transactOpts 생성
func CreKeyStoreTransactOpts(pClient *ethclient.Client, pKeyStoreFilePath string, pPwd string) (*bind.TransactOpts, string, string) {

	// 배포 account keystore 체크
	if !filepath.IsAbs(pKeyStoreFilePath) {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreTransactOpts->IsAbs", "")
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 배포 account keystore 파일 읽기
	data, err := ioutil.ReadFile(pKeyStoreFilePath)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreTransactOpts->ReadFile", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// key 복호화
	key, err := keystore.DecryptKey(data, pPwd)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreTransactOpts->DecryptKey", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "key.PrivateKey", key.PrivateKey)
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "key.PrivateKey.PublicKey", key.PrivateKey.PublicKey)

	// nonce 생성
	nonce, err := pClient.PendingNonceAt(context.Background(), key.Address)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreTransactOpts->PendingNonceAt", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// gasprice 조회
	gasPrice, err := pClient.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreTransactOpts->SuggestGasPrice", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// chainid 조회
	chainID, err := pClient.ChainID(context.Background())
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreTransactOpts->ChainID", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// TransactOpts 설정
	transactOpts, err := bind.NewKeyedTransactorWithChainID(key.PrivateKey, chainID)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreTransactOpts->NewKeyedTransactorWithChainID", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	transactOpts.Nonce = big.NewInt(int64(nonce))
	transactOpts.Value = big.NewInt(0)      // in wei
	transactOpts.GasLimit = uint64(3000000) // in units
	transactOpts.GasPrice = gasPrice

	return transactOpts, "", ""
}

// GetLatestBlock from blockchain
func GetLatestBlock(pClient *ethclient.Client) *ethmodel.Block {
	// We add a recover function from panics to prevent our API from crashing due to an unexpected error
	defer func() {
		if err := recover(); err != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetLatestBlock", err)
		}
	}()

	// Query the latest block
	header, _ := pClient.HeaderByNumber(context.Background(), nil)
	blockNumber := big.NewInt(header.Number.Int64())
	block, err := pClient.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetLatestBlock->BlockByNumber", err)
		return nil
	}

	// Build the response to our model
	_block := &ethmodel.Block{
		BlockNumber:       block.Number().Int64(),
		Timestamp:         block.Time(),
		Difficulty:        block.Difficulty().Uint64(),
		Hash:              block.Hash().String(),
		TransactionsCount: len(block.Transactions()),
		Transactions:      []ethmodel.Transaction{},
	}

	for _, tx := range block.Transactions() {
		_block.Transactions = append(_block.Transactions, ethmodel.Transaction{
			Hash:     tx.Hash().String(),
			Value:    tx.Value().String(),
			Gas:      tx.Gas(),
			GasPrice: tx.GasPrice().Uint64(),
			Nonce:    tx.Nonce(),
			To:       tx.To().String(),
		})
	}

	return _block
}

// GetTxByHash by a given hash
func GetTxByHash(pClient *ethclient.Client, pHash ethcommon.Hash) *ethmodel.Transaction {

	defer func() {
		if err := recover(); err != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetTxByHash->recover", err)
		}
	}()

	tx, pending, err := pClient.TransactionByHash(context.Background(), pHash)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetTxByHash->TransactionByHash", err)
		return nil
	}

	return &ethmodel.Transaction{
		Hash:     tx.Hash().String(),
		Value:    tx.Value().String(),
		Gas:      tx.Gas(),
		GasPrice: tx.GasPrice().Uint64(),
		To:       tx.To().String(),
		Pending:  pending,
		Nonce:    tx.Nonce(),
	}
}

// GetAddressBalance returns the given address balance =P
func GetAddressBalance(client ethclient.Client, address string) (string, error) {
	account := ethcommon.HexToAddress(address)
	balance, err := client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		return "0", err
	}

	return balance.String(), nil
}

// TransferEth : 코인전송
func TransferEth(pClient *ethclient.Client, pPrivateKey *ecdsa.PrivateKey, pTrmsAddr string, pRecvAddr string, pSendCoin string, pGasPrice string, pGas string) (ethcommon.Hash, error) {

	var rtnVal ethcommon.Hash

	// 체인ID 조회
	chainID, err := pClient.ChainID(context.Background())
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->ChainID", err)
		return rtnVal, err
	}

	//fetch the last use nonce of account
	trmsAddr := ethcommon.HexToAddress(pTrmsAddr)
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->trmsAddr", trmsAddr)
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->trmsAddr.Hex()", trmsAddr.Hex())

	recvAddr := ethcommon.HexToAddress(pRecvAddr)
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->recvAddr", recvAddr)
	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->recvAddr.Hex()", recvAddr.Hex())
	nonce, err := pClient.PendingNonceAt(context.Background(), trmsAddr)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->PendingNonceAt", err)
		return rtnVal, err
	}
	fmt.Println("nounce=", nonce)

	gasPrice, err := hexutil.DecodeBig(pGasPrice)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->pGasPrice DecodeBig", err)
		return rtnVal, err
	}

	zeroCheck := big.NewInt(0)
	if gasPrice.Cmp(zeroCheck) == 0 {
		// GAS 제안 값 생성
		gasPrice, err = pClient.SuggestGasPrice(context.Background())
		if err != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->SuggestGasPrice", err)
		}
	}

	gas, err := hexutil.DecodeUint64(pGas)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->pGas DecodeUint64", err)
		return rtnVal, err
	}

	//to := common.HexToAddress(pToAddress)

	value, err := hexutil.DecodeBig(pSendCoin)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->pSendCoin DecodeBig", err)
		return rtnVal, err
	}

	data := common.Hex2Bytes("0x")

	v, err := hexutil.DecodeBig("0x1")
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->0x1 DecodeBig", err)
		return rtnVal, err
	}

	r, err := hexutil.DecodeBig(pRecvAddr)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->pToAddress DecodeBig", err)
		return rtnVal, err
	}

	s, err := hexutil.DecodeBig(pTrmsAddr)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->pFromAddress DecodeBig", err)
		return rtnVal, err
	}

	newLegacyTx := ethtypes.NewTx(&ethtypes.LegacyTx{
		Nonce:    nonce,
		GasPrice: gasPrice,
		Gas:      gas,
		To:       &recvAddr,
		Value:    value,
		Data:     data,
		V:        v,
		R:        r,
		S:        s,
	})

	signedTx, err := ethtypes.SignTx(newLegacyTx, ethtypes.NewEIP155Signer(chainID), pPrivateKey)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->SignTx", err)
		return rtnVal, err
	}

	err = pClient.SendTransaction(context.Background(), signedTx)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->SendTransaction", err)
		return rtnVal, err
	}

	utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->signedTx", signedTx)

	rtnVal = signedTx.Hash()

	// 최종 블록 조회
	header, err := pClient.HeaderByNumber(context.Background(), nil)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->HeaderByNumber", err)
		return rtnVal, err
	}

	// 블록 정보 조회
	block, err := pClient.BlockByNumber(context.Background(), header.Number)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->BlockByNumber", err)
		return rtnVal, err
	}

	for _, tx := range block.Transactions() {
		utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->signedTx.Hash().Hex()", signedTx.Hash().Hex())
		utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->signedTx.Value().String()", signedTx.Value().String())
		utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->signedTx.Gas()", signedTx.Gas())
		utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->signedTx.GasPrice().Uint64()", signedTx.GasPrice().Uint64())
		utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->signedTx.Nonce()", signedTx.Nonce())
		utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->signedTx.Data()", signedTx.Data())
		utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->signedTx.To().Hex()", signedTx.To().Hex())

		if msg, err := signedTx.AsMessage(ethtypes.NewEIP155Signer(chainID), big.NewInt(1)); err == nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->AsMessage", err)
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->msg.From().Hex()", msg.From().Hex())
			return rtnVal, err
		}

		receipt, err := pClient.TransactionReceipt(context.Background(), tx.Hash())
		if err != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->TransactionReceipt", err)
			return rtnVal, err
		}

		utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->receipt.Status", receipt.Status)
	}

	signer := ethtypes.NewEIP155Signer(signedTx.ChainId())
	sender, err := signer.Sender(signedTx)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->AsMessage", err)
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->sender.Hex()", sender.Hex())
		return rtnVal, err
	}

	////
	//receipt, err := pClient.TransactionReceipt(context.Background(), signedTx.Hash())
	//if err != nil {
	//	utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->TransactionReceipt", err)
	//	return rtnVal, err
	//}
	//if receipt == nil {
	//	utility.PrintLog_Legacy(bcncommon.SystemLogError, "TransferEth->receipt null", receipt)
	//	return rtnVal, err
	//}
	//
	//utility.PrintLog_Legacy(bcncommon.SystemLogDebug, "TransferEth->receipt.Status", receipt.Status)

	return rtnVal, nil
}

// IsValidAddress validate hex address
func IsValidAddress(iaddress interface{}) bool {
	re := regexp.MustCompile("^0x[0-9a-fA-F]{40}$")
	switch v := iaddress.(type) {
	case string:
		return re.MatchString(v)
	case common.Address:
		return re.MatchString(v.Hex())
	default:
		return false
	}
}

// IsZeroAddress validate if it's a 0 address
func IsZeroAddress(iaddress interface{}) bool {
	var address common.Address
	switch v := iaddress.(type) {
	case string:
		address = common.HexToAddress(v)
	case common.Address:
		address = v
	default:
		return false
	}

	zeroAddressBytes := common.FromHex("0x0000000000000000000000000000000000000000")
	addressBytes := address.Bytes()
	return reflect.DeepEqual(addressBytes, zeroAddressBytes)
}

// ToDecimal wei to decimals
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

// ToWei decimals to wei
func ToWei(iamount interface{}, decimals int) *big.Int {
	amount := decimal.NewFromFloat(0)
	switch v := iamount.(type) {
	case string:
		amount, _ = decimal.NewFromString(v)
	case float64:
		amount = decimal.NewFromFloat(v)
	case int64:
		amount = decimal.NewFromFloat(float64(v))
	case decimal.Decimal:
		amount = v
	case *decimal.Decimal:
		amount = *v
	}

	mul := decimal.NewFromFloat(float64(10)).Pow(decimal.NewFromFloat(float64(decimals)))
	result := amount.Mul(mul)

	wei := new(big.Int)
	wei.SetString(result.String(), 10)

	return wei
}

// CalcGasCost calculate gas cost given gas limit (units) and gas price (wei)
func CalcGasCost(gasLimit uint64, gasPrice *big.Int) *big.Int {
	gasLimitBig := big.NewInt(int64(gasLimit))
	return gasLimitBig.Mul(gasLimitBig, gasPrice)
}

// SigRSV signatures R S V returned as arrays
func SigRSV(isig interface{}) ([32]byte, [32]byte, uint8) {
	var sig []byte
	switch v := isig.(type) {
	case []byte:
		sig = v
	case string:
		sig, _ = hexutil.Decode(v)
	}

	sigstr := common.Bytes2Hex(sig)
	rS := sigstr[0:64]
	sS := sigstr[64:128]
	R := [32]byte{}
	S := [32]byte{}
	copy(R[:], common.FromHex(rS))
	copy(S[:], common.FromHex(sS))
	vStr := sigstr[128:130]
	vI, _ := strconv.Atoi(vStr)
	V := uint8(vI + 27)

	return R, S, V
}

//
//// Create an account
//key, err := crypto.GenerateKey()
//
//// Get the address
//address := crypto.PubkeyToAddress(key.PublicKey).Hex()
//// 0x8ee3333cDE801ceE9471ADf23370c48b011f82a6
//
//// Get the private key
//privateKey := hex.EncodeToString(key.D.Bytes())
//// 05b14254a1d0c77a49eae3bdf080f926a2df17d8e2ebdf7af941ea001481e57f

//
//privateKey,_ := crypto.GenerateKey()
//
//privateKeyBytes := crypto.FromECDSA(privateKey)
//fmt.Printf("Private key: %s\n",hexutil.Encode(privateKeyBytes)[2:])
//
//publicKey := privateKey.Public()
//publicKeyECDSA, _ := publicKey.(*ecdsa.PublicKey)
//
//
//publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
//fmt.Printf("Public key:\t %s\n",hexutil.Encode(publicKeyBytes)[4:])
//
//address := crypto.PubkeyToAddress(*publicKeyECDSA).Hex()
//fmt.Printf("Public address (from ECDSA): \t%s\n",address)
//
//hash := sha3.NewLegacyKeccak256()
//hash.Write(publicKeyBytes[1:])
//fmt.Printf("Public address (Hash of public key):\t%s\n",hexutil.Encode(hash.Sum(nil)[12:]))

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

// GetCommonTxData : 지갑키, 개인키, 체인ID를 담은 구조체를 반환하는 함수
// @Summary :
// @Description :
// @Param keyPath string, bucket int, password string, client *ethclient.Client
// @Return ethmodel.CommonTxData, string
func GetCommonTxData(keyPath string, bucket int, password string, client *ethclient.Client) (ethmodel.CommonTxData, string) {
	key, err := GetKey(keyPath, bucket, password)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxData-->GetKey")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300011, err.Error())
		return ethmodel.CommonTxData{}, bcnmafiacommon.E000300011Msg
	}

	privateKey, err := GetPrivateKey(key)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxData-->GetPrivateKey")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300014, err.Error())
		return ethmodel.CommonTxData{}, bcnmafiacommon.E000300014Msg
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxData-->GetChainID")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300008, err.Error())
		return ethmodel.CommonTxData{}, bcnmafiacommon.E000300008Msg
	}

	return ethmodel.CommonTxData{Key: key, PrivateKey: privateKey, ChainID: chainID}, ""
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

// GetCommonTxDataNew : 지갑키, 개인키(ethereum), 체인ID를 담은 구조체를 반환하는 함수(EIP-1559 트랜잭션 사용)
// @Summary :
// @Description :
// @Param keyPath string, bucket int, password string, client *ethclient.Client
// @Return klaytn_model.CommonTxData, string
func GetCommonTxDataNew(keyPath string, bucket int, password string, client *ethclient.Client) (ethmodel.CommonTxData, string) {
	key, err := GetKey(keyPath, bucket, password)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxDataNew-->GetKey")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300011, err.Error())
		return ethmodel.CommonTxData{}, bcnmafiacommon.E000300011Msg
	}

	privateKey, err := GetPrivateKeyEth(key)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxDataNew-->GetPrivateKey")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300014, err.Error())
		return ethmodel.CommonTxData{}, bcnmafiacommon.E000300014Msg
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxDataNew-->ChainID")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300008, err.Error())
		return ethmodel.CommonTxData{}, bcnmafiacommon.E000300008Msg
	}

	return ethmodel.CommonTxData{Key: key, PrivateKey: privateKey, ChainID: chainID}, ""
}

// CreateTx : 트랜잭션을 생성하여 반환하는 함수
// @Summary :
// @Description :
// @Param privateKey *ecdsa.PrivateKey, client *ethclient.Client, to string, input []byte, value *big.Int
// @Return *types.Transaction, string
func CreateTx(privateKey *ecdsa.PrivateKey, client *ethclient.Client, to string, input []byte, value *big.Int) (*ethtypes.Transaction, string) {
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreateTx-->publicKey.(*ecdsa.PublicKey)", ok)
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300005)
		return nil, bcnmafiacommon.E000300005Msg
	}

	gasPrice, err := client.SuggestGasPrice(context.TODO())
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreateTx-->SuggestGasPrice")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300006, err.Error())
		return nil, bcnmafiacommon.E000300006Msg
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	toAddress := ethcommon.HexToAddress(to)

	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "CreateTx-->PendingNonceAt")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300007, err.Error())
		return nil, bcnmafiacommon.E000300007Msg
	}

	tx := ethtypes.NewTransaction(nonce, toAddress, value, GAS_LIMIT, gasPrice, input)

	return tx, ""
}

// SendTx : Legacy 트랜잭션을 전송하고, *ethtypes.Transaction을 반환하는 함수
// @Summary :
// @Description :
// @Param txData ethmodel.TxData
// @Return *ethtypes.Transaction, string
func SendTx(txData ethmodel.TxData) (*ethtypes.Transaction, string) {
	tx, creaTxErr := CreateTx(txData.PrivateKey, txData.Client, txData.ToAddr, txData.Input, txData.Value)
	if strings.Compare(creaTxErr, "") != 0 {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendTx-->CreateTx")
		return nil, creaTxErr
	}

	signedTx, err := ethtypes.SignTx(tx, ethtypes.NewEIP155Signer(txData.ChainID), txData.PrivateKey)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendTx-->SignTx")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300012, err.Error())
		return nil, bcnmafiacommon.E000300012Msg
	}

	err = txData.Client.SendTransaction(context.TODO(), signedTx)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendTx-->SendTransaction")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300009, err.Error())
		return nil, bcnmafiacommon.E000300009Msg
	}

	// rtx := ConvertTxEth(signedTx, common.HexToAddress(txData.FromAddr))

	return signedTx, ""
}

// SendNewTx : EIP-1559 트랜잭션을 전송하고, *ethtypes.Transaction을 반환하는 함수
// @Summary :
// @Description :
// @Param txData ethmodel.TxData, gasPrice, gasLimit int64
// @Return *ethtypes.Transaction, string
func SendNewTx(txData ethmodel.TxData, gasPrice, gasLimit int64) (*ethtypes.Transaction, string) {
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

	err = txData.Client.SendTransaction(context.TODO(), signedTx)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "SendNewTx-->SendRawTransactino")
		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300009, err.Error())
		return nil, bcnmafiacommon.E000300009Msg
	}

	// rtx := ConvertTxEth(signedTx, common.HexToAddress(txData.FromAddr))

	return signedTx, ""
}
