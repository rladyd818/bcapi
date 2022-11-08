package blk

import (
	"github.com/shopspring/decimal"
	"time"
)

// BlkGathTrsn : 블록수집전송
type BlkGathTrsn struct {
	Gathday     time.Time       `json:"gathrday" gorm:"primary_key; column:gathday"`      //수집일
	MmbWltAddr  string          `json:"member_wallet_address" gorm:"column:mmb_wlt_addr"` //회원지갑주소
	TrsnId      string          `json:"transaction_id" gorm:"column:trsn_id"`             //트랜잭션ID
	BlkchnDvCd  string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`   //블록체인구분코드
	TrsnKindCd  string          `json:"transaction_kind_code" gorm:"column:trsn_kind_cd"` //트랜잭션종류코드
	CoinTknQnt  decimal.Decimal `json:"coin_token_quantity" gorm:"column:coin_tkn_qnt"`   //코인토큰수량
	NftTknId    int64           `json:"nft_token_id" gorm:"column:nft_tkn_id"`            //NFT토큰ID
	CommCoinQnt decimal.Decimal `json:"commis_coin_quantity" gorm:"column:comm_coin_qnt"` //수수료코인수량
	SmctrtAddr  string          `json:"smartcontract_address" gorm:"column:smctrt_addr"`  //스마트컨트랙트주소
}

// TableName : blk_gath_trsn
func (BlkGathTrsn) TableName() string {
	return "blk_gath_trsn"
}

// BlkGathWltTrsnProc //블록수집지갑트랜잭션처리
type BlkGathWltTrsnProc struct {
	//Gathday       time.Time       `json:"gathrday" gorm:"primary_key; column:gathday"`                      //수집일
	MmbWltAddr    string          `json:"member_wallet_address" gorm:"primary_key; column:mmb_wlt_addr"`    //회원지갑주소
	TrsnId        string          `json:"transaction_id" gorm:"primary_key; column:trsn_id"`                //트랜잭션ID
	BachExecJobCd string          `json:"batch_execu_job_code" gorm:"primary_key; column:bach_exec_job_cd"` //배치실행작업코드
	ProcStrdt     time.Time       `json:"process_startdt" gorm:"column:proc_strdt"`                         //처리시작일
	ProcEnddt     time.Time       `json:"process_enddate" gorm:"column:proc_enddt"`                         //처리종료일
	BachProcStCd  string          `json:"batch_process_state_code" gorm:"column:bach_proc_st_cd"`           //배치처리상태코드
	CoinTknCd     string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                        //코인토큰코드
	TrmsDvCd      string          `json:"tranmsn_div_code" gorm:"column:trms_dv_cd"`                        //전송구분코드
	CoinTknQnt    decimal.Decimal `json:"coin_token_quantity" gorm:"column:coin_tkn_qnt"`                   //코인토큰수량
	CommCoinQnt   decimal.Decimal `json:"commis_coin_quantity" gorm:"column:comm_coin_qnt"`                 //수수료코인수량
	WdrwWltAddr   string          `json:"withdrawal_wallet_address" gorm:"column:wdrw_wlt_addr"`            //출금지갑주소
	RcvWltAddr    string          `json:"receive_wallet_address" gorm:"column:rcv_wlt_addr"`                //입금지갑주소
	ProcTrsnId    string          `json:"process_transaction_id" gorm:"primary_key; column:proc_trsn_id"`   //처리트랜잭션ID
}

// TableName : blk_gath_wlt_trsn_proc
func (BlkGathWltTrsnProc) TableName() string {
	return "blk_gath_wlt_trsn_proc"
}

// BlkGathNftTrsnProc //블록수집NFT트랜잭션처리
type BlkGathNftTrsnProc struct {
	//Gathday       time.Time       `json:"gathrday" gorm:"primary_key; column:gathday"`                      //수집일
	MmbWltAddr    string          `json:"member_wallet_address" gorm:"primary_key; column:mmb_wlt_addr"`    //회원지갑주소
	TrsnId        string          `json:"transaction_id" gorm:"primary_key; column:trsn_id"`                //트랜잭션ID
	BachExecJobCd string          `json:"batch_execu_job_code" gorm:"primary_key; column:bach_exec_job_cd"` //배치실행작업코드
	ProcStrdt     time.Time       `json:"process_startdt" gorm:"column:proc_strdt"`                         //처리시작일
	ProcEnddt     time.Time       `json:"process_enddate" gorm:"column:proc_enddt"`                         //처리종료일
	BachProcStCd  string          `json:"batch_process_state_code" gorm:"column:bach_proc_st_cd"`           //배치처리상태코드
	NftTknId      int64           `json:"nft_token" gorm:"column:nft_tkn_id"`                               //NFT토큰
	TnsfWltAddr   string          `json:"transfer_wallet_address" gorm:"column:tnsf_wlt_addr"`              //양도지갑주소
	UdtkWltAddr   string          `json:"undertake_wallet_address" gorm:"column:udtk_wlt_addr"`             //양수지갑주소
	CommCoinQnt   decimal.Decimal `json:"commis_coin_quantity" gorm:"column:comm_coin_qnt"`                 //수수료코인수량
	ProcTrsnId    string          `json:"process_transaction_id" gorm:"primary_key; column:proc_trsn_id"`   //처리트랜잭션ID
}

// TableName : blk_gath_nft_trsn_proc
func (BlkGathNftTrsnProc) TableName() string {
	return "blk_gath_nft_trsn_proc"
}
