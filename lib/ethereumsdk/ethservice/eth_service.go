package ethservice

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
	if !filepath.IsAbs("D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json") {
		utility.PrintLog(bcncommon.SystemLogError, "Not in File", "")
	}

	data, err := ioutil.ReadFile("D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->ioutil.ReadFile", err)
	}

	key, err := keystore.DecryptKey(data, "5uper53cr3t")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest-> keystore.DecryptKey", err)
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey", key.PrivateKey)
	utility.PrintLog(bcncommon.SystemLogDebug, "key.PrivateKey.PublicKey", key.PrivateKey.PublicKey)

	nonce, err := pClient.PendingNonceAt(context.Background(), key.Address)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest", err)
	}

	gasPrice, err := pClient.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest", err)
	}

	chainID, err := pClient.ChainID(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(key.PrivateKey, chainID)
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)      // in wei
	auth.GasLimit = uint64(3000000) // in units
	auth.GasPrice = gasPrice

	address, transaction, instance, err := Price.DeployPrice(auth, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "DeployTest", err)
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "address", address)
	utility.PrintLog(bcncommon.SystemLogDebug, "transaction", transaction)

	fmt.Println(address.Hex())
	fmt.Println(transaction.Hash().Hex())

	_ = instance

	return true
}

func getAccountPrivateKey() *ecdsa.PrivateKey {
	// replace the private key here
	accountPrivateKey := "8d40c21d502a20bdcd20a1df0db339dece7ef4d42981b35f0f6bd9bf7cca167f"
	privateKey, err := crypto.HexToECDSA(accountPrivateKey)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "getAccountPrivateKey", err)
	}
	return privateKey
}

func getAccountPublicKey() common.Address {
	publicKey := getAccountPrivateKey().Public()
	publicKeyECDSA, err := publicKey.(*ecdsa.PublicKey)
	if !err {
		utility.PrintLog(bcncommon.SystemLogError, "getAccountPublicKey", err)
	}

	address := crypto.PubkeyToAddress(*publicKeyECDSA)
	utility.PrintLog(bcncommon.SystemLogDebug, "address.Hex()", address.Hex())

	return address
}

func CreateKeyStore() string {
	ks := keystore.NewKeyStore("D:\\work_script\\eth_install\\keystore", keystore.StandardScryptN, keystore.StandardScryptP)
	password := "5uper53cr3t"
	account, err := ks.NewAccount(password)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "createKs", err)
	}

	fmt.Println(account.Address.Hex()) // 0x20F8D42FB0F667F2E53930fed426f225752453b3

	return account.Address.Hex()
}

//func track(pClient *ethclient.Client, transaction *types.Transaction) {
//	headers := make(chan *types.Header)
//	var err error
//	subscription, err := pClient.SubscribeNewHead(context.Background(), headers)
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "getAccountPublicKey", err)
//	}
//	defer subscription.Unsubscribe()
//
//	for {
//		select {
//		case err := <-subscription.Err():
//			utility.PrintLog(bcncommon.SystemLogError, "getAccountPublicKey", err)
//		case <-headers:
//			// got block, checking transaction
//			transactionLocated := checkTransactionOnce(transaction)
//			if transactionLocated {
//				return
//			}
//		case <-time.After(60 * time.Second):
//			utility.PrintLog(bcncommon.SystemLogError, "getAccountPublicKey", err)
//		}
//	}
//}
//
//func (wrapper *EthereumTransactionWrapper) checkTransactionOnce(transaction *types.Transaction) bool {
//	_, pending, err := Client.TransactionByHash(context.Background(), transaction.Hash())
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "getAccountPublicKey", err)
//	}
//	if pending {
//		return false
//	}
//
//	receipt, err := client.TransactionReceipt(context.Background(), transaction.Hash())
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "getAccountPublicKey", err)
//	}
//	if receipt.Status == 1 {
//		return true
//	}
//	utility.PrintLog(bcncommon.SystemLogError, "getAccountPublicKey", err)
//	// dead code
//	return true
//}

//func getTransactionOptions(client *ethclient.Client) *bind.TransactOpts {
//	nonce, err := client.PendingNonceAt(context.Background(), getAccountPublicKey())
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "getTransactionOptions", err)
//	}
//
//	gasPrice, err := client.SuggestGasPrice(context.Background())
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "getTransactionOptions", err)
//	}
//	}
//
//	chainID, err := pClient.ChainID(context.Background())
//	if err != nil {
//		panic(err)
//	}
//
//	transactOpts := bind.NewKeyedTransactorWithChainID(getSystemAccountPrivateKey(), chainID)
//	transactOpts.Nonce = big.NewInt(int64(nonce))
//	transactOpts.Value = big.NewInt(0)
//	// you might need to update gas price if you have extremly large contract
//	transactOpts.GasLimit = uint64(3000000)
//	transactOpts.GasPrice = gasPrice
//
//	return transactOpts
//}

// EthSmartcontractLoadTest :
func EthSmartcontractLoadTest(pClient *ethclient.Client) {

	//address := common.HexToAddress("0x57b6818e6a18c7a380b6bddc22d785ed34f27b67")
	//instance, err := store.NewStore(address, client)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//fmt.Println("contract is loaded")
	//_ = instance
}

// EthSmartcontractQueryTest :
func EthSmartcontractQueryTest(pClient *ethclient.Client) {

	//address := common.HexToAddress("0x57b6818e6a18c7a380b6bddc22d785ed34f27b67")
	//instance, err := store.NewStore(address, client)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//version, err := instance.Version(nil)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//fmt.Println(version) // "1.0"
}

// EthSmartcontractWriteTest :
func EthSmartcontractWriteTest(pClient *ethclient.Client) {

	//privateKey, err := crypto.HexToECDSA("b0ac22adcad37213c7c565810a50f1772291e7b0ce53fb73e7ec2a3c75bc13b5")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//publicKey := privateKey.Public()
	//publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	//if !ok {
	//	log.Fatal("error casting public key to ECDSA")
	//}
	//
	//fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	//nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//gasPrice, err := client.SuggestGasPrice(context.Background())
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//auth := bind.NewKeyedTransactor(privateKey)
	//auth.Nonce = big.NewInt(int64(nonce))
	//auth.Value = big.NewInt(0)     // in wei
	//auth.GasLimit = uint64(300000) // in units
	//auth.GasPrice = gasPrice
	//
	//address := common.HexToAddress("0x147B8eb97fD247D06C4006D269c90C1908Fb5D54")
	//instance, err := store.NewStore(address, client)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//key := [32]byte{}
	//value := [32]byte{}
	//copy(key[:], []byte("foo"))
	//copy(value[:], []byte("bar"))
	//
	//tx, err := instance.SetItem(auth, key, value)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//fmt.Printf("tx sent: %s", tx.Hash().Hex()) // tx sent: 0x8d490e535678e9a24360e955d75b27ad307bdfb97a1dca51d0f3035dcee3e870
	//
	//result, err := instance.Items(nil, key)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//fmt.Println(string(result[:])) // "bar"
}

//client, err1 := ethclient.Dial("http://3.37.125.54:8545")
////client, err1 := ethclient.Dial("http://116.126.85.25:8545")
//if err1 != nil {
//	utility.PrintLog(bcncommon.SystemLogInfo, "getBalance", err1)
//}
//defer client.Close()

//conn, err := grpc.Dial("http://3.37.125.54:8545", grpc.WithInsecure())
//if err != nil {
//	log.Fatalf("did not connect: %v", err)
//}
//defer conn.Close()

//rpcClient, err := rpc.DialContext(c, "http://3.37.125.54:8545")
//if err != nil {
//	utility.PrintLog(bcncommon.SystemLogInfo, "getBalance", err)
//}
//ethClient := ethclient.NewClient(rpcClient)
//defer ethClient.Close()

//client, err := ethclient.Dial("http://3.37.125.54:8545")
////client, err := ethclient.Dial("http://116.126.85.25:8545")
//if err != nil {
//	utility.PrintLog(bcncommon.SystemLogInfo, "getBalance", err)
//}
//defer client.Close()

//utility.PrintLog(bcncommon.SystemLogInfo, "getBalance->client", err)
//utility.PrintLog(bcncommon.SystemLogInfo, "getBalance->err", err)
//
//account := common.HexToAddress("0x71c7656ec7ab88b098defb751b7401b5f6d8976f")
//balance, err := client.BalanceAt(context.Background(), account, nil)
//if err != nil {
//	utility.PrintLog(bcncommon.SystemLogInfo, "getBalance", err)
//}
//fmt.Println(balance) // 25893180161173005034

//// EthSmartcontractDeployTest :
//func EthSmartcontractDeployTest(pClient *ethclient.Client) bool {
//
//	privateKey, err := crypto.HexToECDSA("b0ac22adcad37213c7c565810a50f1772291e7b0ce53fb73e7ec2a3c75bc13b5")
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->crypto.HexToECDSA", err)
//	}
//
//	//data := []byte("hello")
//	//hash := crypto.Keccak256Hash(data)
//	//fmt.Println(hash.Hex()) // 0x1c8aff950685c2ed4bc3174f3472287b56d9517b9c948127319a09a7a36deac8
//	//
//	//signature, err := crypto.Sign(hash.Bytes(), privateKey)
//	//if err != nil {
//	//	utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->crypto.Sign", err)
//	//}
//	//
//	//fmt.Println(hexutil.Encode(signature))
//
//	publicKey := privateKey.Public()
//	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
//	if !ok {
//		utility.PrintLog(bcncommon.SystemLogError, "error casting public key to ECDSA", "")
//	}
//
//	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
//	nonce, err := pClient.PendingNonceAt(context.Background(), fromAddress)
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->pClient.PendingNonceAt(context.Background(), fromAddress)", err)
//	}
//
//	gasPrice, err := pClient.SuggestGasPrice(context.Background())
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->pClient.SuggestGasPrice(context.Background()))", err)
//	}
//
//	chainID, err := pClient.NetworkID(context.Background())
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->pClient.NetworkID(context.Background()))", err)
//	}
//
//	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->bind.NewKeyedTransactorWithChainID(privateKey, chainID))", err)
//	}
//	auth.Nonce = big.NewInt(int64(nonce))
//	auth.Value = big.NewInt(0)     // in wei
//	auth.GasLimit = uint64(300000) // in units
//	auth.GasPrice = gasPrice
//
//	address, tx, instance, err := test.DeployTest(auth, pClient)
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->est.DeployTest(auth, pClient))", err)
//	}
//
//	fmt.Println(address.Hex())   // 0x147B8eb97fD247D06C4006D269c90C1908Fb5D54
//	fmt.Println(tx.Hash().Hex()) // 0xdae8ba5444eefdc99f4d45cd0c4f24056cba6a02cefbf78066ef9f4188ff7dc0
//
//	_ = instance
//
//	return true
//}
