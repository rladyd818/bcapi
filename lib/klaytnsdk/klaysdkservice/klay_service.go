package klaysdkservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaysdkutility"
	Price "bcapi/lib/klaytnsdk/smartcontract"
	"bcapi/lib/utility"
	"context"
	"math/big"
	"strings"

	"github.com/klaytn/klaytn/accounts/abi/bind"
	"github.com/klaytn/klaytn/accounts/keystore"
	"github.com/klaytn/klaytn/client"
	"github.com/klaytn/klaytn/common"
	//"github.com/klaytn/klaytn/crypto"
	//"github.com/ethereum/go-ethereum/crypto"
)

// 환경설정
var useConfig bmlcommon.SysUseConfig

// 패키지 로드시 초기화
func init() {
	// 개발/운영모드 환경설정 가져오기
	useConfig = utility.GetConfig()
}

// KlayCreKeyStore :
func KlayCreKeyStore(pClient *client.Client) (string, bool, string, string) {

	rtnValue := klaysdkutility.CreKeyStore(pClient, useConfig.KeyFileKlayKeyStore, bcncommon.SystemKlayKeyStorePwd)
	utility.PrintLog(bcncommon.SystemLogDebug, "KlayBalance->rtnValue", rtnValue)

	if len(rtnValue) <= 0 {
		return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	return rtnValue, true, "", ""
}

// KlayBalance :
func KlayBalance(pClient *client.Client, pAddr string) (string, bool, string, string) {

	KlayValue, errCd, errMsg := klaysdkutility.GetBalance(pClient, klaysdkutility.ReSetAddr(pAddr))
	utility.PrintLog(bcncommon.SystemLogDebug, "KlayBalance->KlayValue.String()", KlayValue.String())
	utility.PrintLog(bcncommon.SystemLogDebug, "KlayBalance->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "KlayBalance->errMsg", errMsg)

	if len(errCd) > 0 {
		return KlayValue.String(), false, errCd, errMsg
	}
	return KlayValue.String(), true, errCd, errMsg
}

// KlayCoinSend : 코인전송
func KlayCoinSend(pClient *client.Client, pKyDv string, pPrvtKy string, pTrmsAddr string, pRecvAddr string, pTrmsCoin int64, pGasPrice int64, pGas int64) (common.Hash, bool, string, string) {

	var rtnInfo common.Hash
	var txErr error
	var key keystore.Key
	var errCd string
	var errMsg string

	// keystore 복호화 전송
	if strings.Compare("BC00200001", pKyDv) == 0 {

		// keystore 키 복호화
		key, errCd, errMsg = klaysdkutility.KyStoreKeyDcrpt(pClient, useConfig.KeyFileKlayKeyStore+pTrmsAddr+".json", bcncommon.SystemKlayKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlayCoinSend->KyStoreKeyDcrpt", errMsg)
			return rtnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "KlayCoinSend->key", key)
		utility.PrintLog(bcncommon.SystemLogDebug, "KlayCoinSend->errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "KlayCoinSend->errMsg", errMsg)

		// 잔액 조회
		balance, err := pClient.BalanceAt(context.Background(), key.GetAddress(), nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlayCoinSend->BalanceAt", err)
			return rtnInfo, false, bcncommon.E000200004, bcncommon.E000200004Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "KlayCoinSend->balance", balance)

		// 코인 전송
		trmsCoin := big.NewInt(pTrmsCoin)
		if balance.Cmp(trmsCoin) >= 0 {
			rtnInfo, txErr = klaysdkutility.TransferKlay(pClient, key.GetPrivateKey(), key.GetAddress().Hex(), pRecvAddr, klaysdkutility.ChgHexOxAdd(pTrmsCoin, 16), klaysdkutility.ChgHexOxAdd(pGasPrice, 16), klaysdkutility.ChgHexOxAdd(pGas, 16))
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlayCoinSend->TransferKlay", txErr)
				return rtnInfo, false, bcncommon.E000200001, bcncommon.E000200001Msg
			}
			utility.PrintLog(bcncommon.SystemLogDebug, "KlayCoinSend->retInfo", rtnInfo)
		} else {
			return rtnInfo, false, bcncommon.E000200005, bcncommon.E000200005Msg
		}
	} else {

		//// Assuming you've already connected a client, the next step is to load your private key.
		//privateKey, err := crypto.HexToECDSA(pPrvtKy)
		//if err != nil {
		//	utility.PrintLog(bcncommon.SystemLogError, "KlayCoinSend->HexToECDSA", err)
		//	return rtnInfo, false, bcncommon.E000200003, bcncommon.E000200003Msg
		//}
		//
		//// Function requires the public address of the account we're sending from -- which we can derive from the private key.
		//publicKey := privateKey.Public()
		//publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		//if !ok {
		//	utility.PrintLog(bcncommon.SystemLogError, "KlayCoinSend->publicKeyECDSA", ok)
		//	return rtnInfo, false, bcncommon.E000200003, bcncommon.E000200003Msg
		//}
		//
		//fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
		//
		//// 잔액 조회
		//balance, err := pClient.BalanceAt(context.Background(), fromAddress, nil)
		//if err != nil {
		//	utility.PrintLog(bcncommon.SystemLogError, "KlayCoinSend->BalanceAt", err)
		//	return rtnInfo, false, bcncommon.E000200004, bcncommon.E000200004Msg
		//}
		//utility.PrintLog(bcncommon.SystemLogDebug, "KlayCoinSend->balance", balance)

		//// 코인 전송
		//trmsCoin := big.NewInt(pTrmsCoin)
		//if balance.Cmp(trmsCoin) >= 0 {
		//	rtnInfo, txErr = klaysdkutility.TransferKlay(pClient, privateKey, fromAddress.Hex(), pRecvAddr, klaysdkutility.ChgHexOxAdd(pTrmsCoin, 16), klaysdkutility.ChgHexOxAdd(pGasPrice, 16), klaysdkutility.ChgHexOxAdd(pGas, 16))
		//	if err != nil {
		//		utility.PrintLog(bcncommon.SystemLogError, "KlayCoinSend->TransferKlay", err)
		//		return rtnInfo, false, bcncommon.E000200001, bcncommon.E000200001Msg
		//	}
		//	utility.PrintLog(bcncommon.SystemLogDebug, "KlayCoinSend->retInfo", rtnInfo)
		//}
	}

	return rtnInfo, true, "", ""
}

// EthSmctrtPriceDeploy : Price smart contract deploy
func EthSmctrtPriceDeploy(pClient *client.Client, pAddr string) (string, string, bool, string, string) {

	// transactOpts 생성
	transactOpts, errCd, errMsg := klaysdkutility.CreKeyStoreTransactOpts(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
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

// EthSmctrtPriceLoad : Price smart contract load
func EthSmctrtPriceLoad(pClient *client.Client, pAddr string) (bool, string, string) {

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

// EthSmctrtPriceInq : Price 값 조회
func EthSmctrtPriceInq(pClient *client.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string) (string, bool, string, string) {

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
		key, errCd, errMsg := klaysdkutility.KyStoreKeyDcrpt(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
		if len(errCd) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "EthSmctrtPrcInq->KyStoreKeyDcrpt", "")
			return "", false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->key", key)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "EthSmctrtPrcSave->errMsg", errMsg)

		callOptions := bind.CallOpts{From: common.Address(key.GetAddress())}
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

// EthSmctrtPriceSave : Price 값 저장
func EthSmctrtPriceSave(pClient *client.Client, pKyDv string, pSmctrtAddr string, pAddr string, pPrvtKy string, pPrice int64) (string, bool, string, string) {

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
		transactOpts, errCd, errMsg := klaysdkutility.CreKeyStoreTransactOpts(pClient, useConfig.KeyFileEthKeyStore+pAddr+".json", bcncommon.SystemEthKeyStorePwd)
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
