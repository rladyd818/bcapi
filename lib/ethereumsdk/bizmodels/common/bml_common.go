package common

import (
	"crypto/ecdsa"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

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

// TransferEthRequest data structure
type TransferEthRequest struct {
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

// 코인전송에 사용
type SendCoinInfo struct {
	Account  string // 함소 호출자 계정(from)
	To       string // 코인을 전송할 대상자 계정(to)
	RegID    string // 호출자 회원등록ID
	Path     string // 키 경로
	Value    string // 전송할 밸런스 값
	Bucket   int    // 사용할 버킷
	Password string // 키를 가져올 때 사용할 암호
}

type CommonTxData struct {
	Key        *keystore.Key     `json:"key"`
	PrivateKey *ecdsa.PrivateKey `json:"privateKey"`
	ChainID    *big.Int          `json:"chainID"`
}

type TxData struct {
	CommonTxData
	Client   *ethclient.Client `json:"client"`
	Input    []byte            `json:"input"`
	FromAddr string            `json:"fromAddr"`
	ToAddr   string            `json:"toAddr"`
	Value    *big.Int          `json:"value"`
}

type CallMsgData struct {
	Client   *ethclient.Client `json:"client"`
	FromAddr common.Address    `json:"fromAddr"`
	ToAddr   common.Address    `json:"toAddr"`
	Input    []byte            `json:"input"`
	Value    *big.Int          `json:"value"`
}
