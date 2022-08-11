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

// 컨트랙트 함수 호출에 사용
type ExecTxInfo struct {
	Account      string // 함수 호출자 계정(from)
	To           string // 컨트랙트 주소
	RegID        string // 호출자 회원등록ID
	FuncName     string // 호출할 함수 이름
	Path         string // 키 경로
	ContractType string // 호출할 컨트랙트의 표준(ex. "BC00300001", "BC00300002", "BC00300003", "BC00300004", "BC00300005")
	Bucket       int    // 사용할 버킷
	Password     string // 키를 가져올 때 사용할 암호
}

type SendCoinInfo struct {
	Account  string // 함소 호출자 계정(from)
	To       string // 코인을 전송할 대상자 계정(to)
	RegID    string // 호출자 회원등록ID
	Path     string // 키 경로
	Value    string // 전송할 밸런스 값
	Bucket   int    // 사용할 버킷
	Password string // 키를 가져올 때 사용할 암호
}

type Param struct {
	Name  string
	Value string
	Type  string
}

type EventLogs struct {
	Name    string
	Params  []Param
	Address common.Address
}
