package blockchainsdkservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/ethereumsdk/ethsdkservice"
	klaytnmodel "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/utility"
	"context"
	"errors"

	ethcommon "github.com/ethereum/go-ethereum/common"
	ethTypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
)

// CheckTxHash : 트랜잭션의 hash로 블록생성여부를 확인하는 함수
// @Summary :
// @Description :
// @Param tx interface{}, client interface{}
// @Return bool
func CheckTxHash(tx interface{}, client interface{}, ctx context.Context) (bool, *ethTypes.Transaction) {

	var (
		ret   bool
		ethTx *ethTypes.Transaction
	)
	switch tx.(type) {
	case *ethTypes.Transaction:
		clientEth, ok := client.(*ethclient.Client)
		if !ok {
			return false, &ethTypes.Transaction{}
		}

		transaction, ok := tx.(*ethTypes.Transaction)
		if !ok {
			return false, &ethTypes.Transaction{}
		}

		ret, ethTx = ethsdkservice.CheckTxHash(transaction, clientEth, ctx)
	case *web3.Transaction:
		clientKlay, ok := client.(web3.Client)
		if !ok {
			return false, &ethTypes.Transaction{}
		}

		transaction, ok := tx.(*web3.Transaction)
		if !ok {
			return false, &ethTypes.Transaction{}
		}

		ret, _ = klaytnsdkservice.CheckTxHash(transaction, clientKlay)
	default:
		//
		return false, &ethTypes.Transaction{}
	}

	return ret, ethTx
}

// GetTransactionReceiptNew : web3.Client에 연결된 체인에서 hash에 해당하는 receipt를 가져오는 함수(effectiveGasPrice포함)
// @Summary :
// @Description :
// @Param txHash common.Hash
// @Return *klaytnmodel.ReceiptNew, error
func GetTransactionReceiptNew(txHash interface{}, client interface{}, ctx context.Context) (*klaytnmodel.ReceiptNew, error) {
	var (
		receipt *klaytnmodel.ReceiptNew
		err     error
	)

	switch txHash.(type) {
	case common.Hash:
		web3Hash, ok := txHash.(common.Hash)
		if !ok {
			return &klaytnmodel.ReceiptNew{}, errors.New("convert interface{} to common.Hash error")
		}

		receipt, err = klaytnsdkservice.GetTransactionReceiptNew(web3Hash)

	case ethcommon.Hash:
		ethHash, ok := txHash.(ethcommon.Hash)
		if !ok {
			return &klaytnmodel.ReceiptNew{}, errors.New("convert interface{} to ethcommon.Hash error")
		}

		ethClient, ok := client.(*ethclient.Client)
		if !ok {
			return &klaytnmodel.ReceiptNew{}, errors.New("convert interface{} to *ethclient.Client error")
		}

		receipt, err = ethsdkservice.GetTransactionReceiptNew(ethHash, ethClient, ctx)
	}

	return receipt, err
}

// CheckTxStatus : 해당되는 메인넷을 통해 transaction상태를 확인하고 receipt를 반환한다.
// @Summary :
// @Description :
// @Param tx interface{}, client interface{}, status *string
// @Return bool, *klaytnmodel.ReceiptNew, string
func CheckTxStatus(tx interface{}, client interface{}, status *string) (bool, *klaytnmodel.ReceiptNew, string) {
	var (
		receipt *klaytnmodel.ReceiptNew
		hashStr string
	)

	switch client.(type) {
	case web3.Client:
		web3Client, clientOk := client.(web3.Client)
		if !clientOk {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "CheckTxStatus-->client.(web3.Client)")
			return false, receipt, hashStr
		}

		web3Tx, txOk := tx.(*web3.Transaction)
		if !txOk {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "CheckTxStatus-->tx.(*web3.Transaction)")
			return false, receipt, hashStr
		}

		hashStr = web3Tx.Hash.Hex()

		isChecked, _ := klaytnsdkservice.CheckTxHash(web3Tx, web3Client)
		if isChecked {
			_receipt, err := klaytnsdkservice.GetTransactionReceiptNew(web3Tx.Hash)
			if err != nil {
				utility.PrintLog_Legacy(bcncommon.SystemLogError, "CheckTxStatus-->klaytnsdkservice.GetTransactionReceiptNew")
				utility.PrintLog_Legacy(bcncommon.SystemLogError, err.Error())
				return false, receipt, hashStr
			}
			*status = klaytnsdkservice.CheckReceiptStatus(web3Tx.Hash.String(), _receipt, err)
			receipt = _receipt
		}

	case *ethclient.Client:
		ethClient, clientOk := client.(*ethclient.Client)
		if !clientOk {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "CheckTxStatus-->client.(*ethclient.Client)")
			return false, receipt, hashStr
		}

		ethTx, txOk := tx.(*ethTypes.Transaction)
		if !txOk {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "CheckTxStatus-->tx.(*ethTypes.Transaction)")
			return false, receipt, hashStr
		}

		hashStr = ethTx.Hash().Hex()

		isChecked, txByHash := ethsdkservice.CheckTxHash(ethTx, ethClient, context.TODO())
		if isChecked {
			_receipt, _ := ethsdkservice.GetTransactionReceiptNew(ethTx.Hash(), ethClient, context.TODO())
			// receipt.From = common.HexToAddress(pKlytWltWdrwReq.RcvWltAddr)
			// receipt.To = (*common.Address)(txByHash.To())
			effectiveGasPrice, err := txByHash.EffectiveGasTip(nil)
			if err != nil {
				utility.PrintLog_Legacy(bcncommon.SystemLogError, "CheckTxStatus-->EffectiveGasTip")
				utility.PrintLog_Legacy(bcncommon.SystemLogError, err.Error())
				return false, &klaytnmodel.ReceiptNew{}, hashStr
			}
			receipt.EffectiveGasPrice = effectiveGasPrice.Uint64()
			*status = klaytnsdkservice.CheckReceiptStatus(ethTx.Hash().String(), _receipt, err)

			receipt = _receipt
		}
	}

	return true, receipt, hashStr
}

// // GetCommonTxData : 지갑키, 개인키, 체인ID를 담은 구조체를 반환하는 함수
// // @Summary :
// // @Description :
// // @Param keyPath string, bucket int, password string, client web3.Client
// // @Return klaytn_model.CommonTxData, string
// func GetCommonTxData(keyPath string, bucket int, password string, client web3.Client) (klaytn_model.CommonTxData, string) {
// 	key, err := GetKey(keyPath, bucket, password)
// 	if err != nil {
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxData-->GetKey")
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300011, err.Error())
// 		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300011Msg
// 	}

// 	privateKey, err := GetPrivateKey(key)
// 	if err != nil {
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxData-->GetPrivateKey")
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300014, err.Error())
// 		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300014Msg
// 	}

// 	chainID, err := client.GetChainID(context.Background())
// 	if err != nil {
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxData-->GetChainID")
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300008, err.Error())
// 		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300008Msg
// 	}

// 	return klaytn_model.CommonTxData{Key: key, PrivateKey: privateKey, ChainID: chainID}, ""
// }

// // GetCommonTxDataNew : 지갑키, 개인키(ethereum), 체인ID를 담은 구조체를 반환하는 함수(EIP-1559 트랜잭션 사용)
// // @Summary :
// // @Description :
// // @Param keyPath string, bucket int, password string, client web3.Client
// // @Return klaytn_model.CommonTxData, string
// func GetCommonTxDataNew(keyPath string, bucket int, password string, client web3.Client) (klaytn_model.CommonTxData, string) {
// 	key, err := GetKey(keyPath, bucket, password)
// 	if err != nil {
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxDataNew-->GetKey")
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300011, err.Error())
// 		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300011Msg
// 	}

// 	privateKey, err := GetPrivateKeyEth(key)
// 	if err != nil {
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxDataNew-->GetPrivateKey")
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300014, err.Error())
// 		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300014Msg
// 	}

// 	chainID, err := client.GetChainID(context.Background())
// 	if err != nil {
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, "GetCommonTxDataNew-->GetChainID")
// 		utility.PrintLog_Legacy(bcncommon.SystemLogError, bcnmafiacommon.E000300008, err.Error())
// 		return klaytn_model.CommonTxData{}, bcnmafiacommon.E000300008Msg
// 	}

// 	return klaytn_model.CommonTxData{Key: key, PrivateKey: privateKey, ChainID: chainID}, ""
// }
