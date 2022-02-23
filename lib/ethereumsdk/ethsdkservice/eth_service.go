package ethsdkservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	Price "bcapi/lib/ethereumsdk/smartcontract"
	"bcapi/lib/utility"
	"context"
	"crypto/ecdsa"
	"fmt"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"io/ioutil"
	"math"
	"math/big"
	"path/filepath"
)

// 환경설정
var useConfig bmlcommon.SysUseConfig

// 패키지 로드시 초기화
func init() {
}

// EthBalanceTest :
func EthBalanceTest(pClient *ethclient.Client) bool {

	account := common.HexToAddress(utility.ReSetAddress("0x4363b5ae5435d620032f7667630debfc2d295789"))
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

// EthTransferringTest :
func EthTransferringTest(pClient *ethclient.Client) bool {

	account := common.HexToAddress(utility.ReSetAddress("0x4363b5ae5435d620032f7667630debfc2d295789"))
	balance, err := pClient.BalanceAt(context.Background(), account, nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthTransferringTest(pClient *ethclient.Client)->pClient.BalanceAt(context.Background(), account, nil)", err)
	}
	fmt.Println(balance) // 25893180161173005034

	blockNumber := big.NewInt(5532993)
	balanceAt, err := pClient.BalanceAt(context.Background(), account, blockNumber)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthTransferringTest(pClient *ethclient.Client)->pClient.BalanceAt(context.Background(), account, blockNumber)", err)
	}
	fmt.Println(balanceAt) // 25729324269165216042

	fbalance := new(big.Float)
	fbalance.SetString(balanceAt.String())
	ethValue := new(big.Float).Quo(fbalance, big.NewFloat(math.Pow10(18)))
	fmt.Println(ethValue) // 25.729324269165216041

	pendingBalance, err := pClient.PendingBalanceAt(context.Background(), account)
	fmt.Println(pendingBalance) // 25729324269165216042

	return true
}

// getAccountAuth : 권한 정보 생성
func getAccountAuth(client *ethclient.Client, toAccountKey string, sendCoin int64) *bind.TransactOpts {

	// 체인ID 조회
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		panic(err)
	}

	// 개인키 추출
	privateKey, err := crypto.HexToECDSA(toAccountKey)
	if err != nil {
		panic(err)
	}

	// 공개키 생성
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		panic("invalid key")
	}

	// 전송 주소 추출
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Println("fromAddress=", fromAddress)

	// 잔액 조회
	account := common.HexToAddress(utility.ReSetAddress(fromAddress.String()))
	balance, err := client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "getAccountAuth->pClient.BalanceAt(context.Background(), account, nil)", err)
	}
	fmt.Println("balance=", balance) // 25893180161173005034

	// 코인 전송
	zero := big.NewInt(0)
	if balance.Cmp(zero) == 0 {
		hashInfo, err := spcCoinSend(client, privateKey, utility.ReSetAddress("0x1b0b61512df8f226ba51fe2235503d60566660ba"), fromAddress.Hex(), "0x2386f26fc10000", "0x2bd0875aed", "0x5208")
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "getAccountAuth->client.SuggestGasPrice(context.Background())", err)
		}
		fmt.Println("hashInfo=", hashInfo)
	}

	//fetch the last use nonce of account
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		panic(err)
	}
	fmt.Println("nounce=", nonce)

	// GAS 제안 값 생성
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "getAccountAuth->client.SuggestGasPrice(context.Background())", err)
	}
	fmt.Println("gasPrice=", gasPrice)

	// 권한 생성
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		panic(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(sendCoin) // in wei
	auth.GasLimit = uint64(3000000)   // in units
	auth.GasPrice = big.NewInt(30000000000)
	//auth.GasPrice = gasPrice

	return auth
}

// spcCoinSend : 전용 코인전송
func spcCoinSend(pClient *ethclient.Client, pPrivateKey *ecdsa.PrivateKey, pFromAddress string, pToAddress string, pSendCoin string, pGasPrice string, pGas string) (common.Hash, error) {

	// 체인ID 조회
	chainID, err := pClient.ChainID(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->chainID, err := pClient.ChainID(context.Background())", err)
	}

	//fetch the last use nonce of account
	fromAddress := common.HexToAddress(pFromAddress)
	fmt.Println("fromAddress=", fromAddress.Hex())

	toAddress := common.HexToAddress(pToAddress)
	fmt.Println("fromAddress=", toAddress.Hex())

	nonce, err := pClient.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->nonce, err := pClient.PendingNonceAt", err)
	}
	fmt.Println("nounce=", nonce)

	gasPrice, err := hexutil.DecodeBig(pGasPrice)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->gasPrice, err := hexutil.DecodeBig", err)
	}

	gas, err := hexutil.DecodeUint64(pGas)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->gas, err := hexutil.DecodeUint64", err)
	}

	//to := common.HexToAddress(pToAddress)

	value, err := hexutil.DecodeBig(pSendCoin)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->value, err := hexutil.DecodeBig", err)
	}

	data := common.Hex2Bytes("0x")

	v, err := hexutil.DecodeBig("0x1")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->v, err := hexutil.DecodeBig", err)
	}

	r, err := hexutil.DecodeBig(pToAddress)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->r, err := hexutil.DecodeBig", err)
	}

	s, err := hexutil.DecodeBig(pFromAddress)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->s, err := hexutil.DecodeBig", err)
	}

	newLegacyTx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		GasPrice: gasPrice,
		Gas:      gas,
		To:       &toAddress,
		Value:    value,
		Data:     data,
		V:        v,
		R:        r,
		S:        s,
	})

	signedTx, err := types.SignTx(newLegacyTx, types.NewEIP155Signer(chainID), pPrivateKey)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->types.SignTx(newLegacyTx, types.NewEIP155Signer(chainID), privateKey)", err)
	}

	err = pClient.SendTransaction(context.Background(), signedTx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->pClient.SendTransaction(context.Background(), signedTx)", err)
	}

	fmt.Printf("tx sent: %s", signedTx.Hash().Hex())

	//
	receipt, err := pClient.TransactionReceipt(context.Background(), signedTx.Hash())
	if err != nil {
	}
	if receipt == nil {
	}

	fmt.Printf("status: %v\n", receipt.Status) // status: 1

	return signedTx.Hash(), err
}

// EthSmartcontractDeployTest :
func EthSmartcontractDeployTest(pClient *ethclient.Client) bool {

	// 배포 account keystore 체크
	if !filepath.IsAbs("D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json") {
		utility.PrintLog(bcncommon.SystemLogError, "Not in File", "")
	}

	// 배포 account keystore 파일 읽기
	data, err := ioutil.ReadFile("D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->ioutil.ReadFile", err)
	}

	// key 복호화
	key, err := keystore.DecryptKey(data, "5uper53cr3t")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest-> keystore.DecryptKey", err)
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey", key.PrivateKey)
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey.PublicKey", key.PrivateKey.PublicKey)

	// nonce 생성
	nonce, err := pClient.PendingNonceAt(context.Background(), key.Address)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest", err)
	}

	// gasprice 조회
	gasPrice, err := pClient.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest", err)
	}

	// chainid 조회
	chainID, err := pClient.ChainID(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest", err)
	}

	// TransactOpts 설정
	transactOpts, err := bind.NewKeyedTransactorWithChainID(key.PrivateKey, chainID)
	transactOpts.Nonce = big.NewInt(int64(nonce))
	transactOpts.Value = big.NewInt(0)      // in wei
	transactOpts.GasLimit = uint64(3000000) // in units
	transactOpts.GasPrice = gasPrice

	// Smart contract 배포
	address, transaction, instance, err := Price.DeployPrice(transactOpts, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "DeployTest", err)
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "address", address)
	utility.PrintLog(bcncommon.SystemLogDebug, "transaction", transaction)

	utility.PrintLog(bcncommon.SystemLogDebug, "address.Hex()", address.Hex())
	utility.PrintLog(bcncommon.SystemLogDebug, "transaction.Hash().Hex()", transaction.Hash().Hex())

	_ = instance

	return true
}

// Keystore 생성
func CreateKeyStore(pFilePath string, pPwd string) string {
	ks := keystore.NewKeyStore(pFilePath, keystore.StandardScryptN, keystore.StandardScryptP)
	account, err := ks.NewAccount(pPwd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "createKs", err)
	}
	return account.Address.Hex()
}

// EthSmartcontractLoadTest :
func EthSmartcontractLoadTest(pClient *ethclient.Client) bool {

	address := common.HexToAddress("0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9")
	instance, err := Price.NewPrice(address, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractLoadTest", err)
	}

	utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractLoadTest->instance", instance)

	_ = instance

	return true
}

// EthSmartcontractQueryTest :
func EthSmartcontractQueryTest(pClient *ethclient.Client) string {

	// 배포 account keystore 체크
	if !filepath.IsAbs("D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json") {
		utility.PrintLog(bcncommon.SystemLogError, "Not in File", "")
	}

	// 배포 account keystore 파일 읽기
	data, err := ioutil.ReadFile("D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->ioutil.ReadFile", err)
	}

	// key 복호화
	key, err := keystore.DecryptKey(data, "5uper53cr3t")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest-> keystore.DecryptKey", err)
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey", key.PrivateKey)
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey.PublicKey", key.PrivateKey.PublicKey)

	address := common.HexToAddress("0xD96b2f7EBB92E94050E3301876763270a6992034")
	instance, err := Price.NewPrice(address, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
	}

	callOptions := bind.CallOpts{From: key.Address}
	val, err := instance.GetPrice(&callOptions)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
	}

	utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest->val", val)

	return ""
}

// EthSmartcontractWriteTest :
func EthSmartcontractWriteTest(pClient *ethclient.Client) string {

	// 배포 account keystore 체크
	if !filepath.IsAbs("D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json") {
		utility.PrintLog(bcncommon.SystemLogError, "Not in File", "")
	}

	// 배포 account keystore 파일 읽기
	data, err := ioutil.ReadFile("D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest->ioutil.ReadFile", err)
	}

	// key 복호화
	key, err := keystore.DecryptKey(data, "5uper53cr3t")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest-> keystore.DecryptKey", err)
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey", key.PrivateKey)
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey.PublicKey", key.PrivateKey.PublicKey)

	// nonce 생성
	nonce, err := pClient.PendingNonceAt(context.Background(), key.Address)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest", err)
	}

	// gasprice 조회
	gasPrice, err := pClient.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest", err)
	}

	// chainid 조회
	chainID, err := pClient.ChainID(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest", err)
	}

	// TransactOpts 설정
	transactOpts, err := bind.NewKeyedTransactorWithChainID(key.PrivateKey, chainID)
	transactOpts.Nonce = big.NewInt(int64(nonce))
	transactOpts.Value = big.NewInt(0)      // in wei
	transactOpts.GasLimit = uint64(3000000) // in units
	transactOpts.GasPrice = gasPrice

	address := common.HexToAddress("0xD96b2f7EBB92E94050E3301876763270a6992034")
	instance, err := Price.NewPrice(address, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest", err)
	}

	tx, err := instance.SetPrice(transactOpts, big.NewInt(777))
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest", err)
	}

	utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest->tx", tx.Hash().Hex())

	return tx.Hash().Hex()
}
