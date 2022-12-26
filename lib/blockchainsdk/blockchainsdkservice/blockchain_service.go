package blockchainsdkservice

import (
	"bcapi/lib/ethereumsdk/ethsdkservice"
	klaytnmodel "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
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

		ret = klaytnsdkservice.CheckTxHash(transaction, clientKlay)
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
