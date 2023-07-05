package ethsdkservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	ethmodel "bcapi/lib/ethereumsdk/bizmodels/common"
	"bcapi/lib/ethereumsdk/ethsdkutility"
	Price "bcapi/lib/ethereumsdk/smartcontract"
	Test1155 "bcapi/lib/ethereumsdk/test1155"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/utility"
	"context"
	"crypto/ecdsa"
	"math/big"
	"strings"

	klaytnmodel "bcapi/lib/klaytnsdk/bizmodels/common"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	ethcommon "github.com/ethereum/go-ethereum/common"
	ethTypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gochain/gochain/v3/common"
)

// 환경설정
var useConfig bmlcommon.SysUseConfig

// 패키지 로드시 초기화
func init() {
	// 개발/운영모드 환경설정 가져오기
	useConfig = utility.GetConfig()
}

// EthCreKeyStore :
func EthCreKeyStore(pClient *ethclient.Client) (string, bool, string, string) {

	rtnValue := ethsdkutility.CreKeyStore(pClient, useConfig.KeyFileEthKeyStore, bcncommon.SystemEthKeyStorePwd)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthBalance->rtnValue", rtnValue)

	if len(rtnValue) <= 0 {
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	return rtnValue, true, "", ""
}

// EthBalance :
func EthBalance(pClient *ethclient.Client, pAddr string) (string, bool, string, string) {

	ethValue, errCd, errMsg := ethsdkutility.GetBalance(pClient, ethsdkutility.ReSetAddr(pAddr))
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthBalance->ethValue.String()", ethValue.String())
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthBalance->errCd", errCd)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthBalance->errMsg", errMsg)

	if len(errCd) > 0 {
		return ethValue.String(), false, errCd, errMsg
	}
	return ethValue.String(), true, errCd, errMsg
}

// EthCoinSend : 코인전송
func EthCoinSend(pClient *ethclient.Client, pKyDv string, pPrvtKy string, pTrmsAddr string, pRecvAddr string, pTrmsCoin int64, pGasPrice int64, pGas int64) (ethcommon.Hash, bool, string, string) {

	var rtnInfo ethcommon.Hash
	var txErr error
	var key *keystore.Key
	var errCd string
	var errMsg string

	// keystore 복호화 전송
	if strings.Compare("BC00200001", pKyDv) == 0 {

		// keystore 키 복호화
		key, errCd, errMsg = ethsdkutility.KyStoreKeyDcrpt(pClient, useConfig.KeyFileEthKeyStore+pTrmsAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthCoinSend->KyStoreKeyDcrpt", errMsg)
			return rtnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthCoinSend->key", key)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthCoinSend->errCd", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthCoinSend->errMsg", errMsg)

		// 잔액 조회
		balance, err := pClient.BalanceAt(context.Background(), key.Address, nil)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthCoinSend->BalanceAt", err)
			return rtnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthCoinSend->balance", balance)

		// 코인 전송
		trmsCoin := big.NewInt(pTrmsCoin)
		if balance.Cmp(trmsCoin) >= 0 {
			rtnInfo, txErr = ethsdkutility.TransferEth(pClient, key.PrivateKey, key.Address.Hex(), pRecvAddr, ethsdkutility.ChgHexOxAdd(pTrmsCoin, 16), ethsdkutility.ChgHexOxAdd(pGasPrice, 16), ethsdkutility.ChgHexOxAdd(pGas, 16))
			if err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "EthCoinSend->TransferEth", txErr)
				return rtnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthCoinSend->retInfo", rtnInfo)
		} else {
			return rtnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
	} else {

		// Assuming you've already connected a client, the next step is to load your private key.
		privateKey, err := crypto.HexToECDSA(pPrvtKy)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthCoinSend->HexToECDSA", err)
			return rtnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// Function requires the public address of the account we're sending from -- which we can derive from the private key.
		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthCoinSend->publicKeyECDSA", ok)
			return rtnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

		// 잔액 조회
		balance, err := pClient.BalanceAt(context.Background(), fromAddress, nil)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthCoinSend->BalanceAt", err)
			return rtnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthCoinSend->balance", balance)

		// 코인 전송
		trmsCoin := big.NewInt(pTrmsCoin)
		if balance.Cmp(trmsCoin) >= 0 {
			rtnInfo, txErr = ethsdkutility.TransferEth(pClient, privateKey, fromAddress.Hex(), pRecvAddr, ethsdkutility.ChgHexOxAdd(pTrmsCoin, 16), ethsdkutility.ChgHexOxAdd(pGasPrice, 16), ethsdkutility.ChgHexOxAdd(pGas, 16))
			if err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "EthCoinSend->TransferEth", err)
				return rtnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthCoinSend->retInfo", rtnInfo)
		}
	}

	return rtnInfo, true, "", ""
}

// EthSmctrtPriceDeploy : Price smart contract deploy
func EthSmctrtPriceDeploy(pClient *ethclient.Client, pAddr string) (string, string, bool, string, string) {

	// transactOpts 생성
	transactOpts, errCd, errMsg := ethsdkutility.CreKeyStoreTransactOpts(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
	if len(errCd) > 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcDeploy->CreKeyStoreTransactOpts", "")
		return "", "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->transactOpts", transactOpts)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->errCd", errCd)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->errMsg", errMsg)

	// Smart contract 배포
	addr, transaction, instance, err := Price.DeployPrice(transactOpts, pClient)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcDeploy->DeployPrice", err)
		return "", "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->addr", addr)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->transaction", transaction)

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->address.Hex()", addr.Hex())
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->transaction.Hash().Hex()", transaction.Hash().Hex())

	_ = instance

	return addr.Hex(), transaction.Hash().Hex(), true, "", ""
}

// EthSmctrtTest115Deploy : Test115 smart contract deploy
func EthSmctrtTest1155Deploy(pClient *ethclient.Client, pAddr string) (string, string, bool, string, string) {

	// transactOpts 생성
	transactOpts, errCd, errMsg := ethsdkutility.CreKeyStoreTransactOpts(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
	if len(errCd) > 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtTest1155Deploy->CreKeyStoreTransactOpts", "")
		return "", "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->transactOpts", transactOpts)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->errCd", errCd)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->errMsg", errMsg)

	// Smart contract 배포
	addr, transaction, instance, err := Test1155.DeployTest1155(transactOpts, pClient)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtTest1155Deploy->DeployPrice", err)
		return "", "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->addr", addr)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->transaction", transaction)

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->address.Hex()", addr.Hex())
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->transaction.Hash().Hex()", transaction.Hash().Hex())

	_ = instance

	return addr.Hex(), transaction.Hash().Hex(), true, "", ""
}

// EthSmctrtPriceLoad : Price smart contract load
func EthSmctrtTest1155Load(pClient *ethclient.Client, pAddr string) (bool, string, string) {

	addr := ethcommon.HexToAddress(pAddr)
	instance, err := Test1155.NewTest1155(addr, pClient)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtTest1155Load->NewPrice", err)
		return false, "", ""
	}

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtTest1155Load->instance", instance)

	_ = instance

	return true, "", ""
}

// EthSmctrtPriceLoad : Price smart contract load
func EthSmctrtPriceLoad(pClient *ethclient.Client, pAddr string) (bool, string, string) {

	addr := ethcommon.HexToAddress(pAddr)
	instance, err := Price.NewPrice(addr, pClient)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcLoad->NewPrice", err)
		return false, "", ""
	}

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcLoad->instance", instance)

	_ = instance

	return true, "", ""
}

// EthSmctrtPriceInq : 현재  값 조회
func EthSmctrtTest1155Inq(pClient *ethclient.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string) (string, bool, string, string) {

	var rtnVal ethcommon.Address

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->pPrvtKy", pPrvtKy)

	smctrtPrcaddr := ethcommon.HexToAddress(pSmctrtAddr)
	instance, err := Test1155.NewTest1155(smctrtPrcaddr, pClient)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// keystore 복호화 처리
	if strings.Compare("BC00200001", pKyDv) == 0 {
		// keystore 키 복호화
		key, errCd, errMsg := ethsdkutility.KyStoreKeyDcrpt(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcInq->KyStoreKeyDcrpt", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->key", key)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		callOptions := bind.CallOpts{From: key.Address}
		rtnVal, err = instance.GetSender(&callOptions)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmartcontractQueryTest->rtnVal", rtnVal)

	} else {

	}

	return rtnVal.String(), true, "", ""
}

// EthSmctrtPriceInq : Price 값 조회
func EthSmctrtPriceInq(pClient *ethclient.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string) (string, bool, string, string) {

	var rtnVal *big.Int

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->pPrvtKy", pPrvtKy)

	smctrtPrcaddr := ethcommon.HexToAddress(pSmctrtAddr)
	instance, err := Price.NewPrice(smctrtPrcaddr, pClient)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// keystore 복호화 처리
	if strings.Compare("BC00200001", pKyDv) == 0 {
		// keystore 키 복호화
		key, errCd, errMsg := ethsdkutility.KyStoreKeyDcrpt(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcInq->KyStoreKeyDcrpt", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->key", key)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		callOptions := bind.CallOpts{From: key.Address}
		rtnVal, err = instance.GetPrice(&callOptions)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmartcontractQueryTest->rtnVal", rtnVal)

	} else {

	}

	return rtnVal.String(), true, "", ""
}

// EthSmctrtMint : nft민트
func EthSmctrtMint(pClient *ethclient.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string, pPrice int64) (string, bool, string, string) {

	var rtnVal string

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->pPrvtKy", pPrvtKy)

	smctrtPrcaddr := ethcommon.HexToAddress(pSmctrtAddr)

	instance, err := Test1155.NewTest1155(smctrtPrcaddr, pClient)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcSave->NewPrice", err)
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// keystore 복호화 처리
	if strings.Compare("BC00200001", pKyDv) == 0 {

		// transactOpts 생성
		transactOpts, errCd, errMsg := ethsdkutility.CreKeyStoreTransactOpts(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcSave->CreKeyStoreTransactOpts", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->transactOpts", transactOpts)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		to := ethcommon.HexToAddress(pAddr)
		tx, err := instance.Mint(transactOpts, to, big.NewInt(1), big.NewInt(1))
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcSave->SetPrice", err)
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->tx", tx.Hash().Hex())

		rtnVal = tx.Hash().Hex()
	} else {

	}

	return rtnVal, true, "", ""
}

// EthSmctrtPriceSave : Price 값 저장
func EthSmctrtPriceSave(pClient *ethclient.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string, pPrice int64) (string, bool, string, string) {

	var rtnVal string

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->pPrvtKy", pPrvtKy)

	smctrtPrcaddr := ethcommon.HexToAddress(pSmctrtAddr)

	instance, err := Price.NewPrice(smctrtPrcaddr, pClient)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcSave->NewPrice", err)
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// keystore 복호화 처리
	if strings.Compare("BC00200001", pKyDv) == 0 {

		// transactOpts 생성
		transactOpts, errCd, errMsg := ethsdkutility.CreKeyStoreTransactOpts(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcSave->CreKeyStoreTransactOpts", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->transactOpts", transactOpts)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		tx, err := instance.SetPrice(transactOpts, big.NewInt(pPrice))
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcSave->SetPrice", err)
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->tx", tx.Hash().Hex())

		rtnVal = tx.Hash().Hex()
	} else {

	}

	return rtnVal, true, "", ""
}

// EthSmctrtBalanceOf : nft보유 확인
func EthSmctrtBalanceOf(pClient *ethclient.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string, pPrice int64) (string, bool, string, string) {

	var rtnVal string

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->pPrvtKy", pPrvtKy)

	smctrtPrcaddr := ethcommon.HexToAddress(pSmctrtAddr)

	instance, err := Test1155.NewTest1155(smctrtPrcaddr, pClient)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcSave->NewPrice", err)
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// keystore 복호화 처리
	if strings.Compare("BC00200001", pKyDv) == 0 {

		// transactOpts 생성
		key, errCd, errMsg := ethsdkutility.KyStoreKeyDcrpt(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmctrtPrcInq->KyStoreKeyDcrpt", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->key", key)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		account := ethcommon.HexToAddress(pAddr)
		// callOptions := &bind.CallOpts{From: key.Address}
		rtnVal, err := instance.BalanceOf(nil, account, big.NewInt(0))
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		utility.PrintLog(nil, bcncommon.SystemLogError, "EthSmartcontractQueryTest->rtnVal", rtnVal)
	} else {

	}

	return rtnVal, true, "", ""
}

// GetLatestBlockNumber : *ethclient.Client에 연결된 체인의 마지막 블록번호를 가져오는 함수
// @Summary :
// @Description :
// @Param client *ethclient.Client, ctx context.Context
// @Return uint64, error
func GetLatestBlockNumber(client *ethclient.Client, ctx context.Context) (uint64, error) {
	if ctx == nil {
		ctx = context.TODO()
	}

	block, err := client.BlockByNumber(ctx, nil)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetLatestBlockNumber->BlockByNumber", err.Error())
		return 0, err
	}

	return block.NumberU64(), nil
}

// GetBlockByNumber : *ethclient.Client에 연결된 체인에서 블록번호에 해당하는 블록을 가져오는 함수
// @Summary :
// @Description :
// @Param client *ethclient.Client, bNumber uint64, ctx context.Context
// @Return *web3.Block
func GetBlockByNumber(client *ethclient.Client, bNumber uint64, ctx context.Context) (*ethTypes.Block, error) {
	if ctx == nil {
		ctx = context.TODO()
	}

	blockNumber := new(big.Int).SetUint64(bNumber)
	block, err := client.BlockByNumber(ctx, blockNumber)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetBlockByNumber->GetBlockByNumber", err.Error())
		return &ethTypes.Block{}, err
	}

	return block, nil
}

// CheckTxHash : 트랜잭션의 hash로 블록생성여부를 확인하는 함수
// @Summary :
// @Description :
// @Param tx interface{}, client *ethclient.Client
// @Return bool
func CheckTxHash(tx *ethTypes.Transaction, client *ethclient.Client, ctx context.Context) (bool, *ethTypes.Transaction) {

	var ret bool
	txByHash, isPending, err := client.TransactionByHash(ctx, tx.Hash())
	switch err {
	case ethereum.NotFound:
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxHash-->TransactionByHash", "block not created yet")
		return ret, txByHash
	case nil:
		if txByHash == nil {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxHash-->TransactionByHash", "receipt is nil")
		} else if isPending {
			/*
				** 이더리움 클라이언트의 TransactionByHash로 받는 *ethTypes.Transaction구조체에는 BlockNumber필드가 존재하지 않음 **
				https://github.com/ethereum/go-ethereum/issues/15210
			*/
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxHash-->TransactionByHash", "transaction '"+tx.Hash().String()+"' is pending")
		} else {
			// 성공
			ret = true
		}

	default:
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "CheckTxHash-->TransactionReceipt", err.Error())
	}

	return ret, txByHash
}

// GetTransactionReceipt : *ethclient.Client에 연결된 체인에서 hash에 해당하는 receipt를 가져오는 함수
// @Summary :
// @Description :
// @Param client *ethclient.Client, hashHex string, ctx context.Context
// @Return *ethTypes.Receipt, error
func GetTransactionReceipt(client *ethclient.Client, hashHex string, ctx context.Context) (*ethTypes.Receipt, error) {
	if ctx == nil {
		ctx = context.TODO()
	}

	comHash := ethcommon.HexToHash(hashHex)
	receipt, err := client.TransactionReceipt(ctx, comHash)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetTransactionReceipt->TransactionReceipt", err.Error())
		return &ethTypes.Receipt{}, err
	}

	// 동작상의 에러는 없지만 아직 receipt이 생성되지 않은 경우를 처리하기 위함
	if err == nil {
		if receipt == nil {
			return nil, ethereum.NotFound
		}
	}

	return receipt, nil
}

// GetTransactionReceiptNew : web3.Client에 연결된 체인에서 hash에 해당하는 receipt를 가져오는 함수(effectiveGasPrice포함)
// @Summary :
// @Description :
// @Param txHash ethcommon.Hash, client *ethclient.Client
// @Return *klaytnmodel.ReceiptNew, error
func GetTransactionReceiptNew(txHash ethcommon.Hash, client *ethclient.Client, ctx context.Context) (*klaytnmodel.ReceiptNew, error) {

	// var receipt *klaytnmodel.ReceiptNew
	ethReceipt, err := client.TransactionReceipt(ctx, txHash)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetTransactionReceiptNew->TransactionReceipt", err.Error())
		return &klaytnmodel.ReceiptNew{}, err
	}

	// 동작상의 에러는 없지만 아직 receipt이 생성되지 않은 경우를 처리하기 위함
	if err == nil {
		if ethReceipt == nil {
			return nil, ethereum.NotFound
		}
	}

	receipt := &klaytnmodel.ReceiptNew{
		PostState:         ethReceipt.PostState,
		Status:            ethReceipt.Status,
		CumulativeGasUsed: ethReceipt.CumulativeGasUsed,
		Bloom:             ethReceipt.Bloom,
		Logs:              ethReceipt.Logs,
		TxHash:            common.Hash(ethReceipt.TxHash),
		TxIndex:           uint64(ethReceipt.TransactionIndex),
		ContractAddress:   common.BytesToAddress(ethReceipt.ContractAddress.Bytes()),
		GasUsed:           ethReceipt.GasUsed,
		BlockHash:         common.Hash(ethReceipt.BlockHash),
		BlockNumber:       ethReceipt.BlockNumber.Uint64(),
	}

	return receipt, err
}

// BlockNumber : client *ethclient.Client에 연결된 체인에서 블록번호를 가져오는 함수
// @Summary :
// @Description :
// @Param client *ethclient.Client
// @Return uint64, error
func BlockNumber(client *ethclient.Client, ctx context.Context) (uint64, error) {
	ret, err := client.BlockNumber(ctx)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "BlockNumber->BlockNumber", err.Error())
		return uint64(0), err
	}

	return ret, nil
}

// SendCoin : 코인을 전송하는 함수
// @Summary :
// @Description :
// @Param sendCoinInfo ethmodel.SendCoinInfo, value *big.Int, client *ethclient.Client
// @Return *ethTypes.Transaction, string
func SendCoin(sendCoinInfo ethmodel.SendCoinInfo, value *big.Int, client *ethclient.Client) (*ethTypes.Transaction, string) {
	commonTxData, errMsg := ethsdkutility.GetCommonTxData(sendCoinInfo.Path, sendCoinInfo.Bucket, sendCoinInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	txData := ethmodel.TxData{
		CommonTxData: commonTxData,
		Client:       client,
		ToAddr:       sendCoinInfo.To,
		FromAddr:     sendCoinInfo.Account,
		Input:        make([]byte, 0),
		Value:        value,
	}

	return ethsdkutility.SendTx(txData)
}

// SendCoinNew : 코인을 전송하는 함수(EIP-1559)
// @Summary :
// @Description :
// @Param sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, value *big.Int, client web3.Client
// @Return *ethTypes.Transaction
func SendCoinNew(sendCoinInfo ethmodel.SendCoinInfo, value *big.Int, client *ethclient.Client) (*ethTypes.Transaction, string) {
	commonTxData, errMsg := ethsdkutility.GetCommonTxDataNew(sendCoinInfo.Path, sendCoinInfo.Bucket, sendCoinInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return nil, errMsg
	}

	txData := ethmodel.TxData{
		CommonTxData: commonTxData,
		Client:       client,
		ToAddr:       sendCoinInfo.To,
		FromAddr:     sendCoinInfo.Account,
		Input:        make([]byte, 0),
		Value:        value,
	}

	return ethsdkutility.SendNewTx(txData, 0, 0)
}

// CheckTxStatus : 해당되는 메인넷을 통해 transaction상태를 확인하고 receipt를 반환한다.
// @Summary :
// @Description :
// @Param tx interface{}, client interface{}, status *string
// @Return bool, *klaytnmodel.ReceiptNew, string
func CheckTxStatus(tx interface{}, ethClient *ethclient.Client, status *string) (bool, *klaytnmodel.ReceiptNew, string) {
	var (
		receipt *klaytnmodel.ReceiptNew
		hashStr string
	)

	ethTx, txOk := tx.(*ethTypes.Transaction)
	if !txOk {
		utility.PrintLog(nil, bcncommon.SystemLogError, "CheckTxStatus-->tx.(*ethTypes.Transaction)")
		return false, receipt, hashStr
	}

	hashStr = ethTx.Hash().Hex()

	isChecked, txByHash := CheckTxHash(ethTx, ethClient, context.TODO())
	if isChecked {
		_receipt, _ := GetTransactionReceiptNew(ethTx.Hash(), ethClient, context.TODO())
		// receipt.From = common.HexToAddress(pKlytWltWdrwReq.RcvWltAddr)
		// receipt.To = (*common.Address)(txByHash.To())
		effectiveGasPrice, err := txByHash.EffectiveGasTip(nil)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "CheckTxStatus-->EffectiveGasTip")
			utility.PrintLog(nil, bcncommon.SystemLogError, err.Error())
			return false, &klaytnmodel.ReceiptNew{}, hashStr
		}
		_receipt.EffectiveGasPrice = effectiveGasPrice.Uint64()
		*status = klaytnsdkservice.CheckReceiptStatus(ethTx.Hash().String(), _receipt, err)

		receipt = _receipt
	}

	return true, receipt, hashStr
}
