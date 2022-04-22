package ethsdkservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"bcapi/lib/ethereumsdk/ethsdkutility"
	Price "bcapi/lib/ethereumsdk/smartcontract"
	Test1155 "bcapi/lib/ethereumsdk/test1155"
	"bcapi/lib/utility"
	"context"
	"crypto/ecdsa"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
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
	utility.PrintLog(bcncommon.SystemLogDebug, "EthBalance->rtnValue", rtnValue)

	if len(rtnValue) <= 0 {
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	return rtnValue, true, "", ""
}

// EthBalance :
func EthBalance(pClient *ethclient.Client, pAddr string) (string, bool, string, string) {

	ethValue, errCd, errMsg := ethsdkutility.GetBalance(pClient, ethsdkutility.ReSetAddr(pAddr))
	utility.PrintLog(bcncommon.SystemLogDebug, "EthBalance->ethValue.String()", ethValue.String())
	utility.PrintLog(bcncommon.SystemLogDebug, "EthBalance->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "EthBalance->errMsg", errMsg)

	if len(errCd) > 0 {
		return ethValue.String(), false, errCd, errMsg
	}
	return ethValue.String(), true, errCd, errMsg
}

// EthCoinSend : 코인전송
func EthCoinSend(pClient *ethclient.Client, pKyDv string, pPrvtKy string, pTrmsAddr string, pRecvAddr string, pTrmsCoin int64, pGasPrice int64, pGas int64) (common.Hash, bool, string, string) {

	var rtnInfo common.Hash
	var txErr error
	var key *keystore.Key
	var errCd string
	var errMsg string

	// keystore 복호화 전송
	if strings.Compare("BC00200001", pKyDv) == 0 {

		// keystore 키 복호화
		key, errCd, errMsg = ethsdkutility.KyStoreKeyDcrpt(pClient, useConfig.KeyFileEthKeyStore+pTrmsAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "EthCoinSend->KyStoreKeyDcrpt", errMsg)
			return rtnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthCoinSend->key", key)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthCoinSend->errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthCoinSend->errMsg", errMsg)

		// 잔액 조회
		balance, err := pClient.BalanceAt(context.Background(), key.Address, nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "EthCoinSend->BalanceAt", err)
			return rtnInfo, false, bcncommon.E000200004, bcncommon.E000200004Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthCoinSend->balance", balance)

		// 코인 전송
		trmsCoin := big.NewInt(pTrmsCoin)
		if balance.Cmp(trmsCoin) >= 0 {
			rtnInfo, txErr = ethsdkutility.TransferEth(pClient, key.PrivateKey, key.Address.Hex(), pRecvAddr, ethsdkutility.ChgHexOxAdd(pTrmsCoin, 16), ethsdkutility.ChgHexOxAdd(pGasPrice, 16), ethsdkutility.ChgHexOxAdd(pGas, 16))
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "EthCoinSend->TransferEth", txErr)
				return rtnInfo, false, bcncommon.E000200001, bcncommon.E000200001Msg
			}
			utility.PrintLog(bcncommon.SystemLogDebug, "EthCoinSend->retInfo", rtnInfo)
		} else {
			return rtnInfo, false, bcncommon.E000200005, bcncommon.E000200005Msg
		}
	} else {

		// Assuming you've already connected a client, the next step is to load your private key.
		privateKey, err := crypto.HexToECDSA(pPrvtKy)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "EthCoinSend->HexToECDSA", err)
			return rtnInfo, false, bcncommon.E000200003, bcncommon.E000200003Msg
		}

		// Function requires the public address of the account we're sending from -- which we can derive from the private key.
		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			utility.PrintLog(bcncommon.SystemLogError, "EthCoinSend->publicKeyECDSA", ok)
			return rtnInfo, false, bcncommon.E000200003, bcncommon.E000200003Msg
		}

		fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

		// 잔액 조회
		balance, err := pClient.BalanceAt(context.Background(), fromAddress, nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "EthCoinSend->BalanceAt", err)
			return rtnInfo, false, bcncommon.E000200004, bcncommon.E000200004Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthCoinSend->balance", balance)

		// 코인 전송
		trmsCoin := big.NewInt(pTrmsCoin)
		if balance.Cmp(trmsCoin) >= 0 {
			rtnInfo, txErr = ethsdkutility.TransferEth(pClient, privateKey, fromAddress.Hex(), pRecvAddr, ethsdkutility.ChgHexOxAdd(pTrmsCoin, 16), ethsdkutility.ChgHexOxAdd(pGasPrice, 16), ethsdkutility.ChgHexOxAdd(pGas, 16))
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "EthCoinSend->TransferEth", err)
				return rtnInfo, false, bcncommon.E000200001, bcncommon.E000200001Msg
			}
			utility.PrintLog(bcncommon.SystemLogDebug, "EthCoinSend->retInfo", rtnInfo)
		}
	}

	return rtnInfo, true, "", ""
}

// EthSmctrtPriceDeploy : Price smart contract deploy
func EthSmctrtPriceDeploy(pClient *ethclient.Client, pAddr string) (string, string, bool, string, string) {

	// transactOpts 생성
	transactOpts, errCd, errMsg := ethsdkutility.CreKeyStoreTransactOpts(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
	if len(errCd) > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcDeploy->CreKeyStoreTransactOpts", "")
		return "", "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->transactOpts", transactOpts)
	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->errMsg", errMsg)

	// Smart contract 배포
	addr, transaction, instance, err := Price.DeployPrice(transactOpts, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcDeploy->DeployPrice", err)
		return "", "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->addr", addr)
	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->transaction", transaction)

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->address.Hex()", addr.Hex())
	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcDeploy->transaction.Hash().Hex()", transaction.Hash().Hex())

	_ = instance

	return addr.Hex(), transaction.Hash().Hex(), true, "", ""
}

// EthSmctrtTest115Deploy : Test115 smart contract deploy
func EthSmctrtTest1155Deploy(pClient *ethclient.Client, pAddr string) (string, string, bool, string, string) {

	// transactOpts 생성
	transactOpts, errCd, errMsg := ethsdkutility.CreKeyStoreTransactOpts(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
	if len(errCd) > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtTest1155Deploy->CreKeyStoreTransactOpts", "")
		return "", "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->transactOpts", transactOpts)
	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->errMsg", errMsg)

	// Smart contract 배포
	addr, transaction, instance, err := Test1155.DeployTest1155(transactOpts, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtTest1155Deploy->DeployPrice", err)
		return "", "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->addr", addr)
	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->transaction", transaction)

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->address.Hex()", addr.Hex())
	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtTest1155Deploy->transaction.Hash().Hex()", transaction.Hash().Hex())

	_ = instance

	return addr.Hex(), transaction.Hash().Hex(), true, "", ""
}

// EthSmctrtPriceLoad : Price smart contract load
func EthSmctrtTest1155Load(pClient *ethclient.Client, pAddr string) (bool, string, string) {

	addr := common.HexToAddress(pAddr)
	instance, err := Test1155.NewTest1155(addr, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtTest1155Load->NewPrice", err)
		return false, "", ""
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtTest1155Load->instance", instance)

	_ = instance

	return true, "", ""
}

// EthSmctrtPriceLoad : Price smart contract load
func EthSmctrtPriceLoad(pClient *ethclient.Client, pAddr string) (bool, string, string) {

	addr := common.HexToAddress(pAddr)
	instance, err := Price.NewPrice(addr, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcLoad->NewPrice", err)
		return false, "", ""
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcLoad->instance", instance)

	_ = instance

	return true, "", ""
}

// EthSmctrtPriceInq : 현재  값 조회
func EthSmctrtTest1155Inq(pClient *ethclient.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string) (string, bool, string, string) {

	var rtnVal common.Address

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->pPrvtKy", pPrvtKy)

	smctrtPrcaddr := common.HexToAddress(pSmctrtAddr)
	instance, err := Test1155.NewTest1155(smctrtPrcaddr, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// keystore 복호화 처리
	if strings.Compare("BC00200001", pKyDv) == 0 {
		// keystore 키 복호화
		key, errCd, errMsg := ethsdkutility.KyStoreKeyDcrpt(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcInq->KyStoreKeyDcrpt", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->key", key)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		callOptions := bind.CallOpts{From: key.Address}
		rtnVal, err = instance.GetSender(&callOptions)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest->rtnVal", rtnVal)

	} else {

	}

	return rtnVal.String(), true, "", ""
}

// EthSmctrtPriceInq : Price 값 조회
func EthSmctrtPriceInq(pClient *ethclient.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string) (string, bool, string, string) {

	var rtnVal *big.Int

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->pPrvtKy", pPrvtKy)

	smctrtPrcaddr := common.HexToAddress(pSmctrtAddr)
	instance, err := Price.NewPrice(smctrtPrcaddr, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// keystore 복호화 처리
	if strings.Compare("BC00200001", pKyDv) == 0 {
		// keystore 키 복호화
		key, errCd, errMsg := ethsdkutility.KyStoreKeyDcrpt(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcInq->KyStoreKeyDcrpt", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->key", key)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		callOptions := bind.CallOpts{From: key.Address}
		rtnVal, err = instance.GetPrice(&callOptions)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest->rtnVal", rtnVal)

	} else {

	}

	return rtnVal.String(), true, "", ""
}

// EthSmctrtMint : nft민트
func EthSmctrtMint(pClient *ethclient.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string, pPrice int64) (string, bool, string, string) {

	var rtnVal string

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->pPrvtKy", pPrvtKy)

	smctrtPrcaddr := common.HexToAddress(pSmctrtAddr)

	instance, err := Test1155.NewTest1155(smctrtPrcaddr, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcSave->NewPrice", err)
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// keystore 복호화 처리
	if strings.Compare("BC00200001", pKyDv) == 0 {

		// transactOpts 생성
		transactOpts, errCd, errMsg := ethsdkutility.CreKeyStoreTransactOpts(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcSave->CreKeyStoreTransactOpts", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->transactOpts", transactOpts)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		to := common.HexToAddress(pAddr)
		tx, err := instance.Mint(transactOpts, to, big.NewInt(1), big.NewInt(1))
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcSave->SetPrice", err)
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->tx", tx.Hash().Hex())

		rtnVal = tx.Hash().Hex()
	} else {

	}

	return rtnVal, true, "", ""
}

// EthSmctrtPriceSave : Price 값 저장
func EthSmctrtPriceSave(pClient *ethclient.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string, pPrice int64) (string, bool, string, string) {

	var rtnVal string

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->pPrvtKy", pPrvtKy)

	smctrtPrcaddr := common.HexToAddress(pSmctrtAddr)

	instance, err := Price.NewPrice(smctrtPrcaddr, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcSave->NewPrice", err)
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// keystore 복호화 처리
	if strings.Compare("BC00200001", pKyDv) == 0 {

		// transactOpts 생성
		transactOpts, errCd, errMsg := ethsdkutility.CreKeyStoreTransactOpts(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcSave->CreKeyStoreTransactOpts", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->transactOpts", transactOpts)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		tx, err := instance.SetPrice(transactOpts, big.NewInt(pPrice))
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcSave->SetPrice", err)
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->tx", tx.Hash().Hex())

		rtnVal = tx.Hash().Hex()
	} else {

	}

	return rtnVal, true, "", ""
}

// EthSmctrtBalanceOf : nft보유 확인
func EthSmctrtBalanceOf(pClient *ethclient.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string, pPrice int64) (string, bool, string, string) {

	var rtnVal string

	utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->pPrvtKy", pPrvtKy)

	smctrtPrcaddr := common.HexToAddress(pSmctrtAddr)

	instance, err := Test1155.NewTest1155(smctrtPrcaddr, pClient)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcSave->NewPrice", err)
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// keystore 복호화 처리
	if strings.Compare("BC00200001", pKyDv) == 0 {

		// transactOpts 생성
		key, errCd, errMsg := ethsdkutility.KyStoreKeyDcrpt(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcInq->KyStoreKeyDcrpt", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->key", key)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		account := common.HexToAddress(pAddr)
		// callOptions := &bind.CallOpts{From: key.Address}
		rtnVal, err := instance.BalanceOf(nil, account, big.NewInt(0))
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest", err)
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		utility.PrintLog(bcncommon.SystemLogError, "EthSmartcontractQueryTest->rtnVal", rtnVal)
	} else {

	}

	return rtnVal, true, "", ""
}
