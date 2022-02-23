package ethsdkservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	ethsdkutility "bcapi/lib/ethereumsdk/ethsdkutility"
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
	"math"
	"math/big"
	"strings"
)

// 환경설정
var useConfig bmlcommon.SysUseConfig

// 패키지 로드시 초기화
func init() {
}

// EthBalanceTest :
func EthBalanceTest(pClient *ethclient.Client) bool {

	account := ethsdkutility.GetBalance(pClient, ethsdkutility.ReSetAddr("0x4363b5ae5435d620032f7667630debfc2d295789"))
	utility.PrintLog(bcncommon.SystemLogDebug, "EthBalanceTest->ethValue", account)

	return true
}

// EthTransferringTest :
func EthTransferringTest(pClient *ethclient.Client) bool {

	account := common.HexToAddress(ethsdkutility.ReSetAddr("0x4363b5ae5435d620032f7667630debfc2d295789"))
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

// EthCoinSend : 코인전송
func EthCoinSend(pClient *ethclient.Client, pKyDv string, pPrvtKy string, pFromAddr string, pToAddr string, sendCoin int64) (common.Hash, error) {

	var retInfo common.Hash
	var txErr error
	var key *keystore.Key

	if strings.Compare("BC00200001", pKyDv) == 0 {
		// keystore 키 복호화
		key = ethsdkutility.KyStoreKeyDcrpt(pClient, "D:\\work_script\\eth_install\\geth-private-poa\\keystore\\"+pFromAddr+".json", "5uper53cr3t")

		// 잔액 조회
		balance, err := pClient.BalanceAt(context.Background(), key.Address, nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "getAccountAuth->pClient.BalanceAt(context.Background(), account, nil)", err)
		}
		fmt.Println("balance=", balance) // 25893180161173005034

		// 코인 전송
		zero := big.NewInt(0)
		if balance.Cmp(zero) == 0 {
		} else {
			retInfo, txErr = spcCoinSend(pClient, key.PrivateKey, key.Address.Hex(), pToAddr, ethsdkutility.ChgHexOxAdd(sendCoin, 16), ethsdkutility.ChgHexOxAdd(188182125293, 16), ethsdkutility.ChgHexOxAdd(21000, 16))
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "getAccountAuth->client.SuggestGasPrice(context.Background())", err)
			}
			fmt.Println("retInfo=", retInfo)
		}
	} else {
		// Assuming you've already connected a client, the next step is to load your private key.
		privateKey, err := crypto.HexToECDSA(pPrvtKy)
		if err != nil {
			return retInfo, txErr
		}

		// Function requires the public address of the account we're sending from -- which we can derive from the private key.
		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			return retInfo, txErr
		}

		fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

		// 잔액 조회
		balance, err := pClient.BalanceAt(context.Background(), fromAddress, nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "getAccountAuth->pClient.BalanceAt(context.Background(), account, nil)", err)
		}
		fmt.Println("balance=", balance) // 25893180161173005034

		// 코인 전송
		zero := big.NewInt(0)
		if balance.Cmp(zero) == 0 {
			retInfo, txErr = spcCoinSend(pClient, privateKey, fromAddress.Hex(), pToAddr, ethsdkutility.ChgHexOxAdd(sendCoin, 16), ethsdkutility.ChgHexOxAdd(188182125293, 16), ethsdkutility.ChgHexOxAdd(21000, 16))
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "getAccountAuth->client.SuggestGasPrice(context.Background())", err)
			}
			fmt.Println("retInfo=", retInfo)
		}
	}

	return retInfo, txErr
}

// spcCoinSend : 코인전송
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
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->TransactionReceipt", err)
	}
	if receipt == nil {
		utility.PrintLog(bcncommon.SystemLogError, "coinSend->TransactionReceipt->receipt null", err)
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "coinSend->receipt.Status", receipt.Status)

	return signedTx.Hash(), err
}

// EthSmartcontractDeployTest :
func EthSmartcontractDeployTest(pClient *ethclient.Client) bool {

	// transactOpts 생성
	transactOpts := ethsdkutility.CreKeyStoreTransactOpts(pClient, "D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json", "5uper53cr3t")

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

// EthSmartcontractLoadTest :
func EthSmartcontractLoadTest(pClient *ethclient.Client) bool {

	address := common.HexToAddress("0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9")
	instance, err := Price.NewPrice(address, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractLoadTest->NewPrice", err)
		return false
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmartcontractLoadTest->instance", instance)

	_ = instance

	return true
}

// EthSmartcontractQueryTest :
func EthSmartcontractQueryTest(pClient *ethclient.Client) string {

	address := common.HexToAddress("0xD96b2f7EBB92E94050E3301876763270a6992034")
	instance, err := Price.NewPrice(address, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
	}

	// keystore 키 복호화
	key := ethsdkutility.KyStoreKeyDcrpt(pClient, "D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json", "5uper53cr3t")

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

	address := common.HexToAddress("0xD96b2f7EBB92E94050E3301876763270a6992034")
	instance, err := Price.NewPrice(address, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest", err)
	}

	// transactOpts 생성
	transactOpts := ethsdkutility.CreKeyStoreTransactOpts(pClient, "D:\\work_script\\eth_install\\geth-private-poa\\keystore\\0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9.json", "5uper53cr3t")

	tx, err := instance.SetPrice(transactOpts, big.NewInt(777))
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest", err)
	}

	utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractWriteTest->tx", tx.Hash().Hex())

	return tx.Hash().Hex()
}
