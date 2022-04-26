/**
이더리움 SDK의 비즈니스모델 구조와 동일
클레이튼 또한 같이서 동일하게 구성하였으나, 향후 클레이튼 SDK에 영향으로 변경될 여지가 있음.
*/

package common

import "math/big"

// 트랜젝션 비용 정보
type TransactionFeeInfo struct {
	GasPrice       *big.Int `json:"gasPrice"`
	GasLimit       *big.Int `json:"gasLimit"`
	TransactionFee *big.Int `json:"transactionFee"`
}

// Block data structure
type Block struct {
	BlockNumber       int64         `json:"blockNumber"`
	Timestamp         uint64        `json:"timestamp"`
	Difficulty        uint64        `json:"difficulty"`
	Hash              string        `json:"hash"`
	TransactionsCount int           `json:"transactionsCount"`
	Transactions      []Transaction `json:"transactions"`
}

// Transaction data structure
type Transaction struct {
	Hash     string `json:"hash"`
	Value    string `json:"value"`
	Gas      uint64 `json:"gas"`
	GasPrice uint64 `json:"gasPrice"`
	Nonce    uint64 `json:"nonce"`
	To       string `json:"to"`
	Pending  bool   `json:"pending"`
}

// TransferKlayRequest data structure
type TransferKlayRequest struct {
	PrivKey string `json:"privKey"`
	To      string `json:"to"`
	Amount  int64  `json:"amount"`
}

// HashResponse data structure
type HashResponse struct {
	Hash string `json:"hash"`
}

// BalanceResponse data structure
type BalanceResponse struct {
	Address string `json:"address"`
	Balance string `json:"balance"`
	Symbol  string `json:"symbol"`
	Units   string `json:"units"`
}

// Error data structure
type Error struct {
	Code    uint64 `json:"code"`
	Message string `json:"message"`
}
