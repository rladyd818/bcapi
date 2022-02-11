package ethservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	test "bcapi/lib/ethereumsdk/smartcontract"
	"bcapi/lib/utility"
	"context"
	"crypto/ecdsa"
	"fmt"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"math"
	"math/big"
)

// 환경설정
var useConfig bmlcommon.SysUseConfig

// 패키지 로드시 초기화
func init() {
}

// EthBalanceTest :
func EthBalanceTest(pClient *ethclient.Client) bool {

	account := common.HexToAddress("0x57b6818e6a18c7a380b6bddc22d785ed34f27b67")
	balance, err := pClient.BalanceAt(context.Background(), account, nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthBalanceTest(pClient *ethclient.Client)->pClient.BalanceAt(context.Background(), account, nil)", err)
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "EthBalanceTest(pClient *ethclient.Client)->balance", balance) // 25893180161173005034

	blockNumber := big.NewInt(5532993)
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

	account := common.HexToAddress("0x57b6818e6a18c7a380b6bddc22d785ed34f27b67")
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

// EthSmartcontractDeployTest :
func EthSmartcontractDeployTest(pClient *ethclient.Client) {

	privateKey, err := crypto.HexToECDSA("b0ac22adcad37213c7c565810a50f1772291e7b0ce53fb73e7ec2a3c75bc13b5")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->crypto.HexToECDSA", err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		utility.PrintLog(bcncommon.SystemLogError, "error casting public key to ECDSA", "")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := pClient.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->pClient.PendingNonceAt(context.Background(), fromAddress)", err)
	}

	gasPrice, err := pClient.SuggestGasPrice(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->pClient.SuggestGasPrice(context.Background()))", err)
	}

	chainID, err := pClient.NetworkID(context.Background())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->pClient.NetworkID(context.Background()))", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->bind.NewKeyedTransactorWithChainID(privateKey, chainID))", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)     // in wei
	auth.GasLimit = uint64(300000) // in units
	auth.GasPrice = gasPrice

	address, tx, instance, err := test.DeployTest(auth, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractDeployTest->est.DeployTest(auth, pClient))", err)
	}

	fmt.Println(address.Hex())   // 0x147B8eb97fD247D06C4006D269c90C1908Fb5D54
	fmt.Println(tx.Hash().Hex()) // 0xdae8ba5444eefdc99f4d45cd0c4f24056cba6a02cefbf78066ef9f4188ff7dc0

	_ = instance
}

// EthSmartcontractLoadTest :
func EthSmartcontractLoadTest(pClient *ethclient.Client) {

	//client, err := ethclient.Dial("http://3.37.125.54:8545")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//address := common.HexToAddress("0x147B8eb97fD247D06C4006D269c90C1908Fb5D54")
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

	//client, err := ethclient.Dial("http://3.37.125.54:8545")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//address := common.HexToAddress("0x147B8eb97fD247D06C4006D269c90C1908Fb5D54")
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

	//client, err := ethclient.Dial("http://3.37.125.54:8545")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//privateKey, err := crypto.HexToECDSA("fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19")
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
