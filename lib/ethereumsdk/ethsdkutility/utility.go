package ethsdkutility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlethcommon "bcapi/lib/ethereumsdk/common"
	"bcapi/lib/utility"
	"context"
	"crypto/ecdsa"
	"fmt"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"io/ioutil"
	"math"
	"math/big"
	"path/filepath"
	"strconv"
	"strings"
)

// ChgHex : change hex, dec
func ChgHex(pVal int64, pBase int) string {
	rtnValue := strconv.FormatInt(int64(pVal), pBase)
	return rtnValue
}

//var sugGasPrice *big.Int
//tmpGasPrice, err := strconv.ParseInt(pGasPrice, 10, 64)
//if err != nil {
//utility.PrintLog(bcncommon.SystemLogError, "TransferEth->ParseInt", err)
//return rtnVal, err
//}
//
//if tmpGasPrice == 0 {
//// GAS 제안 값 생성
//sugGasPrice, err = pClient.SuggestGasPrice(context.Background())
//if err != nil {
//utility.PrintLog(bcncommon.SystemLogError, "TransferEth->SuggestGasPrice", err)
//}
//} else {
//tmpSetGasPrice := big.NewInt(tmpGasPrice)
//sugGasPrice.Set(tmpSetGasPrice)
//}

// ChgHexOxAdd : change hex, dec
func ChgHexOxAdd(pVal int64, pBase int) string {
	rtnValue := "0x" + ChgHex(pVal, pBase)
	return rtnValue
}

// CalcTrsnExps :
func CalcTrsnExps(pClient *ethclient.Client) bmlethcommon.TransactionFeeInfo {
	var rtnInfo bmlethcommon.TransactionFeeInfo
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

// ChgEthValue : wei(10^18)->eth
func ChgEthValue(pBalance big.Int) big.Float {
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
func CreKeyStore(pKeyStoreFilePath string, pPwd string) string {
	ks := keystore.NewKeyStore(pKeyStoreFilePath, keystore.StandardScryptN, keystore.StandardScryptP)
	account, err := ks.NewAccount(pPwd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreKeyStore->NewAccount", err)
		return ""
	}
	return account.Address.Hex()
}

// GetBalance : Balance 조회
func GetBalance(pClient *ethclient.Client, pAddress string) (*big.Float, string, string) {

	var rtnVal *big.Float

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

	fbalance := new(big.Float)
	fbalance.SetString(balanceAt.String())
	ethValue := new(big.Float).Quo(fbalance, big.NewFloat(math.Pow10(18)))
	utility.PrintLog(bcncommon.SystemLogDebug, "GetBalance->fbalance", fbalance)
	utility.PrintLog(bcncommon.SystemLogDebug, "GetBalance->ethValue", ethValue)

	pendingBalance, err := pClient.PendingBalanceAt(context.Background(), account)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetBalance->PendingBalanceAt", err)
		return rtnVal, bcncommon.E000200004, bcncommon.E000200004Msg
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "GetBalance->PendingBalanceAt", pendingBalance)

	return ethValue, "", ""
}

// KyStoreKeyDcrpt : Keystore key 복호화
func KyStoreKeyDcrpt(pClient *ethclient.Client, pKeyStoreFilePath string, pPwd string) (*keystore.Key, string, string) {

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
	utility.PrintLog(bcncommon.SystemLogDebug, "KyStoreKeyDcrpt->key.PrivateKey", key.PrivateKey)
	utility.PrintLog(bcncommon.SystemLogDebug, "KyStoreKeyDcrpt->key.PrivateKey.PublicKey", key.PrivateKey.PublicKey)

	return key, "", ""
}

// CreKeyStoreTransactOpts :
func CreKeyStoreTransactOpts(pClient *ethclient.Client, pKeyStoreFilePath string, pPwd string) (*bind.TransactOpts, string, string) {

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
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey", key.PrivateKey)
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey.PublicKey", key.PrivateKey.PublicKey)

	// nonce 생성
	nonce, err := pClient.PendingNonceAt(context.Background(), key.Address)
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

	// chainid 조회
	chainID, err := pClient.ChainID(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->ChainID", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// TransactOpts 설정
	transactOpts, err := bind.NewKeyedTransactorWithChainID(key.PrivateKey, chainID)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->NewKeyedTransactorWithChainID", err)
		return nil, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	transactOpts.Nonce = big.NewInt(int64(nonce))
	transactOpts.Value = big.NewInt(0)      // in wei
	transactOpts.GasLimit = uint64(3000000) // in units
	transactOpts.GasPrice = gasPrice

	return transactOpts, "", ""
}

// GetLatestBlock from blockchain
func GetLatestBlock(pClient *ethclient.Client) *bmlethcommon.Block {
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
	_block := &bmlethcommon.Block{
		BlockNumber:       block.Number().Int64(),
		Timestamp:         block.Time(),
		Difficulty:        block.Difficulty().Uint64(),
		Hash:              block.Hash().String(),
		TransactionsCount: len(block.Transactions()),
		Transactions:      []bmlethcommon.Transaction{},
	}

	for _, tx := range block.Transactions() {
		_block.Transactions = append(_block.Transactions, bmlethcommon.Transaction{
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
func GetTxByHash(pClient *ethclient.Client, pHash common.Hash) *bmlethcommon.Transaction {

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

	return &bmlethcommon.Transaction{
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
	account := common.HexToAddress(address)
	balance, err := client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		return "0", err
	}

	return balance.String(), nil
}

// TransferEth : 코인전송
func TransferEth(pClient *ethclient.Client, pPrivateKey *ecdsa.PrivateKey, pTrmsAddr string, pRecvAddr string, pSendCoin string, pGasPrice string, pGas string) (common.Hash, error) {

	var rtnVal common.Hash

	// 체인ID 조회
	chainID, err := pClient.ChainID(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->ChainID", err)
		return rtnVal, err
	}

	//fetch the last use nonce of account
	trmsAddr := common.HexToAddress(pTrmsAddr)
	utility.PrintLog(bcncommon.SystemLogDebug, "TransferEth->trmsAddr", trmsAddr)
	utility.PrintLog(bcncommon.SystemLogDebug, "TransferEth->trmsAddr.Hex()", trmsAddr.Hex())

	recvAddr := common.HexToAddress(pRecvAddr)
	utility.PrintLog(bcncommon.SystemLogDebug, "TransferEth->recvAddr", recvAddr)
	utility.PrintLog(bcncommon.SystemLogDebug, "TransferEth->recvAddr.Hex()", recvAddr.Hex())
	nonce, err := pClient.PendingNonceAt(context.Background(), trmsAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->PendingNonceAt", err)
		return rtnVal, err
	}
	fmt.Println("nounce=", nonce)

	gasPrice, err := hexutil.DecodeBig(pGasPrice)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->pGasPrice DecodeBig", err)
		return rtnVal, err
	}

	zeroCheck := big.NewInt(0)
	if gasPrice.Cmp(zeroCheck) == 0 {
		// GAS 제안 값 생성
		gasPrice, err = pClient.SuggestGasPrice(context.Background())
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "TransferEth->SuggestGasPrice", err)
		}
	}

	gas, err := hexutil.DecodeUint64(pGas)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->pGas DecodeUint64", err)
		return rtnVal, err
	}

	//to := common.HexToAddress(pToAddress)

	value, err := hexutil.DecodeBig(pSendCoin)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->pSendCoin DecodeBig", err)
		return rtnVal, err
	}

	data := common.Hex2Bytes("0x")

	v, err := hexutil.DecodeBig("0x1")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->0x1 DecodeBig", err)
		return rtnVal, err
	}

	r, err := hexutil.DecodeBig(pRecvAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->pToAddress DecodeBig", err)
		return rtnVal, err
	}

	s, err := hexutil.DecodeBig(pTrmsAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->pFromAddress DecodeBig", err)
		return rtnVal, err
	}

	newLegacyTx := types.NewTx(&types.LegacyTx{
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

	signedTx, err := types.SignTx(newLegacyTx, types.NewEIP155Signer(chainID), pPrivateKey)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->SignTx", err)
		return rtnVal, err
	}

	err = pClient.SendTransaction(context.Background(), signedTx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->SendTransaction", err)
		return rtnVal, err
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "TransferEth->signedTx.Hash().Hex()", signedTx.Hash().Hex())

	//
	receipt, err := pClient.TransactionReceipt(context.Background(), signedTx.Hash())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->TransactionReceipt", err)
		return rtnVal, err
	}
	if receipt == nil {
		utility.PrintLog(bcncommon.SystemLogError, "TransferEth->receipt null", receipt)
		return rtnVal, err
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "TransferEth->receipt.Status", receipt.Status)

	rtnVal = signedTx.Hash()

	return rtnVal, nil
}
