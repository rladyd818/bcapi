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
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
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
	hex_value := strconv.FormatInt(int64(pVal), pBase)
	return hex_value
}

// ChgHexOxAdd : change hex, dec
func ChgHexOxAdd(pVal int64, pBase int) string {
	hex_value := "0x" + ChgHex(pVal, pBase)
	return hex_value
}

// CalcTrsnExps :
func CalcTrsnExps(pClient *ethclient.Client) bmlethcommon.TransactionFeeInfo {
	var gasPrice *big.Int
	var err error
	var gasLimit *big.Int
	var transactionFee *big.Int

	gasPrice, err = pClient.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CalcTrsnExps->SuggestGasPrice", err)
	}

	gasLimit = big.NewInt(21000)

	transactionFee = transactionFee.Mul(gasPrice, gasLimit)

	transactionFeeInfo := bmlethcommon.TransactionFeeInfo{
		GasPrice:       gasPrice,
		GasLimit:       gasLimit,
		TransactionFee: transactionFee,
	}

	return transactionFeeInfo
}

// ChgEthValue : wei(10^18)->eth
func ChgEthValue(pBalance big.Int) big.Float {
	fbalance := new(big.Float)
	fbalance.SetString(pBalance.String())
	ethValue := new(big.Float).Quo(fbalance, big.NewFloat(math.Pow10(18)))
	return *ethValue
}

// ReSetAddr :
func ReSetAddr(pAddress string) string {
	return strings.ToLower(pAddress)
}

// CreKeyStore : Keystore 생성
func CreKeyStore(pKeyStoreFilePath string, pPwd string) string {
	ks := keystore.NewKeyStore(pKeyStoreFilePath, keystore.StandardScryptN, keystore.StandardScryptP)
	account, err := ks.NewAccount(pPwd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreKeyStore->NewAccount", err)
	}
	return account.Address.Hex()
}

// GetBalance : Balance 조회
func GetBalance(pClient *ethclient.Client, pAddress string) bool {

	account := common.HexToAddress(pAddress)
	balance, err := pClient.BalanceAt(context.Background(), account, nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthBalanceTest(pClient *ethclient.Client)->pClient.BalanceAt(context.Background(), account, nil)", err)
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "EthBalanceTest(pClient *ethclient.Client)->balance", balance) // 25893180161173005034

	header, err := pClient.HeaderByNumber(context.Background(), nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthBalanceTest(pClient *ethclient.Client)->pClient.HeaderByNumber(context.Background(), nil)", err)
	}

	blockNumber := big.NewInt(header.Number.Int64())
	balanceAt, err := pClient.BalanceAt(context.Background(), account, blockNumber)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthBalanceTest(pClient *ethclient.Client)->pClient.BalanceAt(context.Background(), account, blockNumber), account, nil)", err)
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "EthBalanceTest(pClient *ethclient.Client)->balanceAt", balanceAt) // 25729324269165216042

	fbalance := new(big.Float)
	fbalance.SetString(balanceAt.String())
	ethValue := new(big.Float).Quo(fbalance, big.NewFloat(math.Pow10(18)))
	utility.PrintLog(bcncommon.SystemLogDebug, "EthBalanceTest(pClient *ethclient.Client)->ethValue", ethValue) // 25.729324269165216041

	pendingBalance, err := pClient.PendingBalanceAt(context.Background(), account)
	utility.PrintLog(bcncommon.SystemLogDebug, "EthBalanceTest(pClient *ethclient.Client)->pendingBalance", pendingBalance) // 25729324269165216042

	return true
}

// KyStoreKeyDcrpt : Keystore key 복호화
func KyStoreKeyDcrpt(pClient *ethclient.Client, pKeyStoreFilePath string, pPwd string) *keystore.Key {

	// 배포 account keystore 체크
	if !filepath.IsAbs(pKeyStoreFilePath) {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->IsAbs", "")
	}

	// 배포 account keystore 파일 읽기
	data, err := ioutil.ReadFile(pKeyStoreFilePath)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->ReadFile", err)
	}

	// key 복호화
	key, err := keystore.DecryptKey(data, pPwd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->DecryptKey", err)
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey", key.PrivateKey)
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey.PublicKey", key.PrivateKey.PublicKey)

	return key
}

// CreKeyStoreTransactOpts :
func CreKeyStoreTransactOpts(pClient *ethclient.Client, pKeyStoreFilePath string, pPwd string) *bind.TransactOpts {

	// 배포 account keystore 체크
	if !filepath.IsAbs(pKeyStoreFilePath) {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->IsAbs", "")
	}

	// 배포 account keystore 파일 읽기
	data, err := ioutil.ReadFile(pKeyStoreFilePath)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->ReadFile", err)
	}

	// key 복호화
	key, err := keystore.DecryptKey(data, pPwd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->DecryptKey", err)
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey", key.PrivateKey)
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey.PublicKey", key.PrivateKey.PublicKey)

	// nonce 생성
	nonce, err := pClient.PendingNonceAt(context.Background(), key.Address)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->PendingNonceAt", err)
	}

	// gasprice 조회
	gasPrice, err := pClient.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->SuggestGasPrice", err)
	}

	// chainid 조회
	chainID, err := pClient.ChainID(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CreTransactOpts->ChainID", err)
	}

	// TransactOpts 설정
	transactOpts, err := bind.NewKeyedTransactorWithChainID(key.PrivateKey, chainID)
	transactOpts.Nonce = big.NewInt(int64(nonce))
	transactOpts.Value = big.NewInt(0)      // in wei
	transactOpts.GasLimit = uint64(3000000) // in units
	transactOpts.GasPrice = gasPrice

	return transactOpts
}

// GetLatestBlock from blockchain
func GetLatestBlock(client ethclient.Client) *bmlethcommon.Block {
	// We add a recover function from panics to prevent our API from crashing due to an unexpected error
	defer func() {
		if err := recover(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetLatestBlock", err)
		}
	}()

	// Query the latest block
	header, _ := client.HeaderByNumber(context.Background(), nil)
	blockNumber := big.NewInt(header.Number.Int64())
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetLatestBlock->BlockByNumber", err)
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
func GetTxByHash(client ethclient.Client, hash common.Hash) *bmlethcommon.Transaction {

	defer func() {
		if err := recover(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetTxByHash->recover", err)
		}
	}()

	tx, pending, err := client.TransactionByHash(context.Background(), hash)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetTxByHash->TransactionByHash", err)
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

// TransferEth from one account to another
func TransferEth(client ethclient.Client, privKey string, to string, amount int64) (string, error) {

	defer func() {
		if err := recover(); err != nil {
			fmt.Println(err)
		}
	}()

	// Assuming you've already connected a client, the next step is to load your private key.
	privateKey, err := crypto.HexToECDSA(privKey)
	if err != nil {
		return "", err
	}

	// Function requires the public address of the account we're sending from -- which we can derive from the private key.
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return "", err
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// Now we can read the nonce that we should use for the account's transaction.
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return "", err
	}

	value := big.NewInt(amount) // in wei (1 eth)
	gasLimit := uint64(21000)   // in units
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return "", err
	}

	// We figure out who we're sending the ETH to.
	toAddress := common.HexToAddress(to)
	var data []byte

	// We create the transaction payload
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, data)

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return "", err
	}

	// We sign the transaction using the sender's private key
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return "", err
	}

	// Now we are finally ready to broadcast the transaction to the entire network
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return "", err
	}

	// We return the transaction hash
	return signedTx.Hash().String(), nil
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
