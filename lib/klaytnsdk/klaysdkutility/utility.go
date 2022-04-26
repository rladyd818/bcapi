package klaysdkutility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlklaycommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/utility"
	"context"
	"crypto/ecdsa"
	"fmt"
	"github.com/klaytn/klaytn/accounts/abi/bind"
	"github.com/klaytn/klaytn/accounts/keystore"
	"github.com/klaytn/klaytn/blockchain/types"
	"github.com/klaytn/klaytn/client"
	"github.com/klaytn/klaytn/common"
	"github.com/klaytn/klaytn/common/hexutil"
	"github.com/shopspring/decimal"
	"io/ioutil"
	"math"
	"math/big"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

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
func CalcTrsnExps(pClient *client.Client) bmlklaycommon.TransactionFeeInfo {
	var rtnInfo bmlklaycommon.TransactionFeeInfo
	var gasPrice *big.Int
	var gasLimit *big.Int
	var transactionFee *big.Int
	var err error

	gasPrice, err = pClient.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CalcTrsnExps->CalcTrsnExps", err)
		return rtnInfo
	}

	gasLimit = big.NewInt(21000)

	transactionFee = transactionFee.Mul(gasPrice, gasLimit)

	rtnInfo.GasPrice = gasPrice
	rtnInfo.GasLimit = gasLimit
	rtnInfo.TransactionFee = transactionFee

	return rtnInfo
}

// ChgKlayValue : wei(10^18)->klay
func ChgKlayValue(pBalance *big.Int) big.Float {
	fbalance := new(big.Float)
	fbalance.SetString(pBalance.String())
	klayValue := new(big.Float).Quo(fbalance, big.NewFloat(math.Pow10(18)))
	return *klayValue
}

// ReSetAddr : lower to value...
func ReSetAddr(pAddress string) string {
	return strings.ToLower(pAddress)
}

// CreKeyStore : Keystore 생성
func CreKeyStore(pClient *client.Client, pKeyStoreFilePath string, pPwd string) string {
	ks := keystore.NewKeyStore(pKeyStoreFilePath, keystore.StandardScryptN, keystore.StandardScryptP)
	account, err := ks.NewAccount(pPwd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreKeyStore->NewAccount", err)
		return ""
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "CreKeyStore>account.Address.Hex()", account.Address.Hex())

	return account.Address.Hex()
}

// GetBalance : Balance 조회
func GetBalance(pClient *client.Client, pAddress string) (decimal.Decimal, string, string) {

	var rtnVal decimal.Decimal

	account := common.HexToAddress(pAddress)
	balance, err := pClient.BalanceAt(context.Background(), account, nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetBalance->BalanceAt", err)
		return rtnVal, bcncommon.E000200004, bcncommon.E000200004Msg
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "GetBalance>balance", balance)

	header, err := pClient.HeaderByNumber(context.Background(), nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetBalance->HeaderByNumber", err)
		return rtnVal, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	blockNumber := big.NewInt(header.Number.Int64())
	balanceAt, err := pClient.BalanceAt(context.Background(), account, blockNumber)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetBalance->BalanceAt", err)
		return rtnVal, bcncommon.E000200004, bcncommon.E000200004Msg
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "GetBalance->balanceAt", balanceAt)

	pendingBalance, err := pClient.PendingBalanceAt(context.Background(), account)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetBalance->PendingBalanceAt", err)
		return rtnVal, bcncommon.E000200004, bcncommon.E000200004Msg
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "GetBalance->PendingBalanceAt", pendingBalance)

	wei := new(big.Int)
	wei.SetString(balanceAt.String(), 10)
	rtnVal = ToDecimal(wei, 18)

	return rtnVal, "", ""
}

// KyStoreKeyDcrpt : Keystore key 복호화
func KyStoreKeyDcrpt(pClient *client.Client, pKeyStoreFilePath string, pPwd string) (keystore.Key, string, string) {

	// 배포 account keystore 체크
	if !filepath.IsAbs(pKeyStoreFilePath) {
		utility.PrintLog(bcncommon.SystemLogError, "KyStoreKeyDcrpt->IsAbs", "")
		return nil, bcncommon.E000200002, bcncommon.E000200002Msg
	}

	// 배포 account keystore 파일 읽기
	data, err := ioutil.ReadFile(pKeyStoreFilePath)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KyStoreKeyDcrpt->ReadFile", err)
		return nil, bcncommon.E000200002, bcncommon.E000200002Msg
	}

	// key 복호화
	key, err := keystore.DecryptKey(data, pPwd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KyStoreKeyDcrpt->DecryptKey", err)
		return nil, bcncommon.E000200002, bcncommon.E000200002Msg
	}

	// 개발 완료 시 주석 처리 : 민감정보
	utility.PrintLog(bcncommon.SystemLogDebug, "KyStoreKeyDcrpt->key.PrivateKey", key.GetPrivateKey())
	utility.PrintLog(bcncommon.SystemLogDebug, "KyStoreKeyDcrpt->key.PrivateKey.PublicKey", key.GetPrivateKey().PublicKey)

	return key, "", ""
}

// CreKeyStoreTransactOpts : transactOpts 생성
func CreKeyStoreTransactOpts(pClient *client.Client, pKeyStoreFilePath string, pPwd string) (*bind.TransactOpts, string, string) {

	// 배포 account keystore 체크
	if !filepath.IsAbs(pKeyStoreFilePath) {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->IsAbs", "")
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 배포 account keystore 파일 읽기
	data, err := ioutil.ReadFile(pKeyStoreFilePath)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->ReadFile", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// key 복호화
	key, err := keystore.DecryptKey(data, pPwd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->DecryptKey", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey", key.GetPrivateKey())
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey.PublicKey", key.GetPrivateKey().PublicKey)

	// nonce 생성
	nonce, err := pClient.PendingNonceAt(context.Background(), key.GetAddress())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->PendingNonceAt", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// gasprice 조회
	gasPrice, err := pClient.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->SuggestGasPrice", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	/*
		// chainid 조회
		chainID, err := pClient.ChainID(context.Background())
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->ChainID", err)
			return nil, bcncommon.E000100001, bcncommon.E000100001Msg
		}
	*/

	// TransactOpts 설정
	// key *ecdsa.PrivateKey
	transactOpts := bind.NewKeyedTransactor(key.GetPrivateKey())

	transactOpts.Nonce = big.NewInt(int64(nonce))
	transactOpts.Value = big.NewInt(0)      // in wei
	transactOpts.GasLimit = uint64(3000000) // in units
	transactOpts.GasPrice = gasPrice

	return transactOpts, "", ""
}

// GetLatestBlock from blockchain
func GetLatestBlock(pClient *client.Client) *bmlklaycommon.Block {
	// We add a recover function from panics to prevent our API from crashing due to an unexpected error
	defer func() {
		if err := recover(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetLatestBlock", err)
		}
	}()

	// Query the latest block
	header, _ := pClient.HeaderByNumber(context.Background(), nil)
	blockNumber := big.NewInt(header.Number.Int64())
	block, err := pClient.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetLatestBlock->BlockByNumber", err)
		return nil
	}

	// Build the response to our model
	_block := &bmlklaycommon.Block{
		BlockNumber: block.Number().Int64(),
		Timestamp:   block.Time().Uint64(),
		//Difficulty:        block.Difficulty().Uint64(), //Klaytn's consensus mechanism is not based on PoW, indicating the technical concept of block difficulty is not applicable to Klaytn core.
		Hash:              block.Hash().String(),
		TransactionsCount: len(block.Transactions()),
		Transactions:      []bmlklaycommon.Transaction{},
	}

	for _, tx := range block.Transactions() {
		_block.Transactions = append(_block.Transactions, bmlklaycommon.Transaction{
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
func GetTxByHash(pClient *client.Client, pHash common.Hash) *bmlklaycommon.Transaction {

	defer func() {
		if err := recover(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetTxByHash->recover", err)
		}
	}()

	tx, pending, err := pClient.TransactionByHash(context.Background(), pHash)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetTxByHash->TransactionByHash", err)
		return nil
	}

	return &bmlklaycommon.Transaction{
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
func GetAddressBalance(client client.Client, address string) (string, error) {
	account := common.HexToAddress(address)
	balance, err := client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		return "0", err
	}

	return balance.String(), nil
}

// TransferKlay : 코인전송
func TransferKlay(pClient *client.Client, pPrivateKey *ecdsa.PrivateKey, pTrmsAddr string, pRecvAddr string, pSendCoin string, pGasPrice string, pGas string) (common.Hash, error) {

	var rtnVal common.Hash

	// 체인ID 조회
	chainID, err := pClient.ChainID(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->ChainID", err)
		return rtnVal, err
	}

	//fetch the last use nonce of account
	trmsAddr := common.HexToAddress(pTrmsAddr)
	utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->trmsAddr", trmsAddr)
	utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->trmsAddr.Hex()", trmsAddr.Hex())

	recvAddr := common.HexToAddress(pRecvAddr)
	utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->recvAddr", recvAddr)
	utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->recvAddr.Hex()", recvAddr.Hex())
	nonce, err := pClient.PendingNonceAt(context.Background(), trmsAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->PendingNonceAt", err)
		return rtnVal, err
	}
	fmt.Println("nounce=", nonce)

	gasPrice, err := hexutil.DecodeBig(pGasPrice)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->pGasPrice DecodeBig", err)
		return rtnVal, err
	}

	zeroCheck := big.NewInt(0)
	if gasPrice.Cmp(zeroCheck) == 0 {
		// GAS 제안 값 생성
		gasPrice, err = pClient.SuggestGasPrice(context.Background())
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->SuggestGasPrice", err)
		}
	}

	gas, err := hexutil.DecodeUint64(pGas)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->pGas DecodeUint64", err)
		return rtnVal, err
	}

	//to := common.HexToAddress(pToAddress)

	value, err := hexutil.DecodeBig(pSendCoin)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->pSendCoin DecodeBig", err)
		return rtnVal, err
	}

	data := common.Hex2Bytes("0x")

	// nonce uint64, to common.Address, amount *big.Int, gasLimit uint64, gasPrice *big.Int, data []byte
	newLegacyTx := types.NewTransaction(
		nonce, common.StringToAddress(pRecvAddr), value, gas, gasPrice, data,
	)

	signedTx, err := types.SignTx(newLegacyTx, types.NewEIP155Signer(chainID), pPrivateKey)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->SignTx", err)
		return rtnVal, err
	}

	err = pClient.SendTransaction(context.Background(), signedTx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->SendTransaction", err)
		return rtnVal, err
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->signedTx", signedTx)

	rtnVal = signedTx.Hash()

	// 최종 블록 조회
	header, err := pClient.HeaderByNumber(context.Background(), nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->HeaderByNumber", err)
		return rtnVal, err
	}

	// 블록 정보 조회
	block, err := pClient.BlockByNumber(context.Background(), header.Number)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->BlockByNumber", err)
		return rtnVal, err
	}

	for _, tx := range block.Transactions() {
		utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->signedTx.Hash().Hex()", signedTx.Hash().Hex())
		utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->signedTx.Value().String()", signedTx.Value().String())
		utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->signedTx.Gas()", signedTx.Gas())
		utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->signedTx.GasPrice().Uint64()", signedTx.GasPrice().Uint64())
		utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->signedTx.Nonce()", signedTx.Nonce())
		utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->signedTx.Data()", signedTx.Data())
		utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->signedTx.To().Hex()", signedTx.To().Hex())

		receipt, err := pClient.TransactionReceipt(context.Background(), tx.Hash())
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->TransactionReceipt", err)
			return rtnVal, err
		}

		utility.PrintLog(bcncommon.SystemLogDebug, "TransferKlay->receipt.Status", receipt.Status)
	}

	signer := types.NewEIP155Signer(signedTx.ChainId())
	sender, err := signer.Sender(signedTx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->AsMessage", err)
		utility.PrintLog(bcncommon.SystemLogError, "TransferKlay->sender.Hex()", sender.Hex())
		return rtnVal, err
	}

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
