package common

import (
	"crypto/ecdsa"
	"math/big"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
)

type CreateAccountForm struct {
	Nickname string `json:"nickname"`
}

type CallFuncForm struct {
	Account  string `json:"account"`
	To       string `json:"to"`
	Nickname string `json:"nickname"`
	Price    int64  `json:"price"`
}

type DeployContractForm struct {
	Account  string `json:"account"`
	Nickname string `json:"nickname"`
}

type MintForm struct {
	Account  string `json:"account"`
	To       string `json:"to"`
	Nickname string `json:"nickname"`
	TokenID  int64  `json:"tokenID"`
}

type BalanceOfForm struct {
	Account string `json:"account"`
	To      string `json:"to"`
}

type OwnerOfForm struct {
	Account string `json:"account"`
	To      string `json:"to"`
	TokenID int64  `json:"tokenID"`
}

type ReqTxForm struct {
	Hash string `json:"hash"`
}

type ReqGetBalance struct {
	Account string `json:"account"`
}

type CommonTxData struct {
	Key        *keystore.Key     `json:"key"`
	PrivateKey *ecdsa.PrivateKey `json:"privateKey"`
	ChainID    *big.Int          `json:"chainID"`
}

type TxData struct {
	CommonTxData
	Client   web3.Client `json:"client"`
	Input    []byte      `json:"input"`
	FromAddr string      `json:"fromAddr"`
	ToAddr   string      `json:"toAddr"`
	Value    *big.Int    `json:"value"`
}

type CallMsgData struct {
	Client   web3.Client    `json:"client"`
	FromAddr common.Address `json:"fromAddr"`
	ToAddr   common.Address `json:"toAddr"`
	Input    []byte         `json:"input"`
	Value    *big.Int       `json:"value"`
}

type S3Info struct {
	AwsS3Region       string
	AwsAccessKey      string
	AwsSecretKey      string
	AwsSetProfileName string
	BucketName        string
	S3Client          *s3.Client
}

type ExecTxInfo struct {
	Account      string
	To           string
	RegID        string
	FuncName     string
	ContractType string
}

type SendCoinInfo struct {
	Account string
	To      string
	RegID   string
	Value   string
}
