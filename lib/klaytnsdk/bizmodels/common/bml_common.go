package common

import (
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"math/big"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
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

/********** receipt의 event관련 **********/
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

type Event struct {
	Name   string                 `json:"name"`
	Fields map[string]interface{} `json:"fields"`
}

/********** receipt관련 **********/
// effectiveGasPrice필드가 추가된 receipt구조체
type ReceiptNew struct {
	PostState         []byte
	Status            uint64
	CumulativeGasUsed uint64
	EffectiveGasPrice uint64
	Bloom             types.Bloom
	Logs              []*types.Log
	TxHash            common.Hash
	TxIndex           uint64
	ContractAddress   common.Address
	GasUsed           uint64
	ParsedLogs        []Event
	BlockHash         common.Hash
	BlockNumber       uint64
	From              common.Address
	To                *common.Address
}

func (r *ReceiptNew) UnmarshalJSON(data []byte) error {
	var rr rpcReceiptNew
	err := json.Unmarshal(data, &rr)
	if err != nil {
		return err
	}
	return rr.copyTo(r)
}

func (r *ReceiptNew) MarshalJSON() ([]byte, error) {
	var rr rpcReceiptNew
	rr.copyFrom(r)
	return json.Marshal(&rr)
}

// eth_transactionReceipt 응답을 *ReceiptNew로 Unmarshal할 때 사용
type rpcReceiptNew struct {
	PostState         *hexutil.Bytes  `json:"root"`
	Status            *hexutil.Uint64 `json:"status"`
	CumulativeGasUsed *hexutil.Uint64 `json:"cumulativeGasUsed"`
	EffectiveGasPrice *hexutil.Uint64 `json:"effectiveGasPrice"`
	Bloom             *types.Bloom    `json:"logsBloom"`
	Logs              []*types.Log    `json:"logs"`
	TxHash            *common.Hash    `json:"transactionHash"`
	TxIndex           *hexutil.Uint64 `json:"transactionIndex"`
	ContractAddress   *common.Address `json:"contractAddress"`
	GasUsed           *hexutil.Uint64 `json:"gasUsed"`
	ParsedLogs        *[]Event        `json:"parsedLogs"`
	BlockHash         *common.Hash    `json:"blockHash"`
	BlockNumber       *hexutil.Uint64 `json:"blockNumber"`
	From              *common.Address `json:"from"`
	To                *common.Address `json:"to"`
}

func (rr *rpcReceiptNew) copyTo(r *ReceiptNew) error {
	if rr.PostState != nil {
		r.PostState = *rr.PostState
	}

	if rr.Status != nil {
		r.Status = uint64(*rr.Status)
	}

	if rr.CumulativeGasUsed == nil {
		return errors.New("missing 'cumulativeGasUsed'")
	}

	r.CumulativeGasUsed = uint64(*rr.CumulativeGasUsed)
	r.EffectiveGasPrice = uint64(*rr.EffectiveGasPrice)
	r.Bloom = *rr.Bloom

	if rr.Logs == nil {
		return errors.New("missing 'logs'")
	}

	r.Logs = rr.Logs
	if rr.TxHash == nil {
		return errors.New("missing 'transactionHash'")
	}

	r.TxHash = *rr.TxHash
	if rr.TxIndex == nil {
		return errors.New("missing 'transactionIndex'")
	}

	r.TxIndex = uint64(*rr.TxIndex)
	if rr.ContractAddress != nil {
		r.ContractAddress = *rr.ContractAddress
	}

	if rr.GasUsed == nil {
		return errors.New("missing 'gasUsed'")
	}

	r.GasUsed = uint64(*rr.GasUsed)
	if rr.BlockHash == nil {
		return errors.New("missing 'blockHash'")
	}

	r.BlockHash = *rr.BlockHash
	if rr.BlockNumber == nil {
		return errors.New("missing 'blockNumber'")
	}

	r.BlockNumber = uint64(*rr.BlockNumber)
	if rr.From == nil {
		return errors.New("missing 'from'")
	}

	r.From = *rr.From
	if rr.To != nil {
		r.To = rr.To
	}

	return nil
}

func (rr *rpcReceiptNew) copyFrom(r *ReceiptNew) {
	rr.PostState = (*hexutil.Bytes)(&r.PostState)
	rr.Status = (*hexutil.Uint64)(&r.Status)
	rr.CumulativeGasUsed = (*hexutil.Uint64)(&r.CumulativeGasUsed)
	rr.Bloom = &r.Bloom
	rr.Logs = r.Logs
	rr.TxHash = &r.TxHash
	rr.TxIndex = (*hexutil.Uint64)(&r.TxIndex)
	rr.ContractAddress = &r.ContractAddress
	rr.GasUsed = (*hexutil.Uint64)(&r.GasUsed)
	rr.ParsedLogs = &r.ParsedLogs
	rr.BlockHash = &r.BlockHash
	rr.BlockNumber = (*hexutil.Uint64)(&r.BlockNumber)
	rr.From = &r.From
	rr.To = r.To
}

// eth_feeHistory콜에 사용
type FeeHistory struct {
	OldestBlock   *hexutil.Uint64     `json:"oldestBlock"`
	BaseFeePerGas []*hexutil.Uint64   `json:"baseFeePerGas"`
	GasUsedRatio  []*float64          `json:"gasUsedRatio"`
	Reward        [][]*hexutil.Uint64 `json:"reward"`
}

// batch서버로 넘길 때 사용
type ValuesForBatch struct {
	WltRegSeq   int64
	NftCrdRegId string
	Function    string
}
