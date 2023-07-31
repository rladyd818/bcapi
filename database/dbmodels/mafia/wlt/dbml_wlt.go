package wlt

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

// MmbWlt : 회원지갑
type MmbWlt struct {
	MmbRegId             string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                              //회원등록ID
	WltRegSeq            int64           `json:"wallet_reg_seq" gorm:"column:wlt_reg_seq"`                                         //지갑등록SEQ
	BlkchnDvCd           string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                                   //블록체인구분코드
	CoinTknCd            string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                                        //코인토큰코드
	WltNm                string          `json:"wallet_name" gorm:"column:wlt_nm"`                                                 //지갑명
	WltStCd              string          `json:"wallet_state_code" gorm:"column:wlt_st_cd"`                                        //지갑상태코드
	PrvkeyFilePath       string          `json:"private_key_file_path" gorm:"column:prvkey_file_path"`                             //개인키파일경로
	WltAddr              string          `json:"wallet_address" gorm:"column:wlt_addr"`                                            //지갑주소
	WltPsw               string          `json:"wallet_passwd" gorm:"column:wlt_psw"`                                              //지갑암호
	WltPswVrfcVer        int64           `json:"wallet_passwd_verification_version" gorm:"column:wlt_psw_vrfc_ver"`                //지갑암호검증버전
	HoldCoinQnt          decimal.Decimal `json:"holding_coin_quantity" gorm:"column:hold_coin_qnt"`                                //보유코인수량
	BizWltRegId          string          `json:"biz_wallet_reg_id" gorm:"column:biz_wlt_reg_id"`                                   //업무지갑등록ID
	ExtnWdrwTcnt         int64           `json:"external_withdrawal_times_count" gorm:"column:extn_wdrw_tcnt"`                     //외부출금횟수
	ExtnWdrwProcStCd     string          `json:"external_withdrawal_process_state_code" gorm:"column:extn_wdrw_proc_st_cd"`        //외부출금처리상태코드
	ExtnWdrwProcStChgday sql.NullTime    `json:"external_withdrawal_process_state_chgdate" gorm:"column:extn_wdrw_proc_st_chgday"` //외부출금처리상태변경일
	Regdt                time.Time       `json:"registdate" gorm:"column:regdt"`                                                   //등록일
	Regr                 string          `json:"regusr" gorm:"column:regr"`                                                        //등록자
	Moddt                sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                                      //수정일
	Modifr               sql.NullString  `json:"modusr" gorm:"column:modifr"`                                                      //수정자
}

// TableName : mmb_wlt
func (MmbWlt) TableName() string {
	return "mmb_wlt"
}

// MmbWltHist : 회원지갑이력
type MmbWltHist struct {
	LogCredt             time.Time       `json:"log_creatdate" gorm:"primary_key; column:log_credt"`                               //로그생성일
	MmbRegId             string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                              //회원등록ID
	WltRegSeq            int64           `json:"wallet_reg_seq" gorm:"column:wlt_reg_seq"`                                         //지갑등록SEQ
	WltHistDvCd          string          `json:"wallet_history_div_code" gorm:"column:wlt_hist_dv_cd"`                             //지갑이력구분코드
	BlkchnDvCd           string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                                   //블록체인구분코드
	CoinTknCd            string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                                        //코인토큰코드
	WltNm                string          `json:"wallet_name" gorm:"column:wlt_nm"`                                                 //지갑명
	WltStCd              string          `json:"wallet_state_code" gorm:"column:wlt_st_cd"`                                        //지갑상태코드
	PrvkeyFilePath       string          `json:"private_key_file_path" gorm:"column:prvkey_file_path"`                             //개인키파일경로
	WltAddr              string          `json:"wallet_address" gorm:"column:wlt_addr"`                                            //지갑주소
	WltPsw               string          `json:"wallet_passwd" gorm:"column:wlt_psw"`                                              //지갑암호
	HoldCoinQnt          decimal.Decimal `json:"holding_coin_quantity" gorm:"column:hold_coin_qnt"`                                //보유코인수량
	BizWltRegId          string          `json:"biz_wallet_reg_id" gorm:"column:biz_wlt_reg_id"`                                   //업무지갑등록ID
	ExtnWdrwTcnt         int64           `json:"external_withdrawal_times_count" gorm:"column:extn_wdrw_tcnt"`                     //외부출금횟수
	ExtnWdrwProcStCd     string          `json:"external_withdrawal_process_state_code" gorm:"column:extn_wdrw_proc_st_cd"`        //외부출금처리상태코드
	ExtnWdrwProcStChgday sql.NullTime    `json:"external_withdrawal_process_state_chgdate" gorm:"column:extn_wdrw_proc_st_chgday"` //외부출금처리상태변경일
	Regdt                time.Time       `json:"registdate" gorm:"column:regdt"`                                                   //등록일
	Regr                 string          `json:"regusr" gorm:"column:regr"`                                                        //등록자
	Moddt                sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                                      //수정일
	Modifr               sql.NullString  `json:"modusr" gorm:"column:modifr"`                                                      //수정자
}

// TableName : mmb_wlt_hist
func (MmbWltHist) TableName() string {
	return "mmb_wlt_hist"
}

// MmbWltTrscInfo : 회원지갑거래정보
type MmbWltTrscInfo struct {
	TrscRegId     string          `json:"transaction_reg_id" gorm:"primary_key; column:trsc_reg_id"` //거래등록ID
	InoutDvCd     string          `json:"insouts_div_code" gorm:"column:inout_dv_cd"`                //내외부구분코드
	BlkchnDvCd    string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`            //블록체인구분코드
	CoinTknCd     string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                 //코인토큰코드
	WltTrscDvCd   string          `json:"wallet_transaction_div_code" gorm:"column:wlt_trsc_dv_cd"`  //지갑거래구분코드
	TrmsDvCd      string          `json:"tranmsn_div_code" gorm:"column:trms_dv_cd"`                 //전송구분코드
	TrmsStCd      string          `json:"tranmsn_state_code" gorm:"column:trms_st_cd"`               //전송상태코드
	WdrwMmbRegId  string          `json:"withdrawal_member_reg_id" gorm:"column:wdrw_mmb_reg_id"`    //출금회원등록ID
	WdrwWltAddr   string          `json:"withdrawal_wallet_address" gorm:"column:wdrw_wlt_addr"`     //출금지갑주소
	RcvMmbRegId   string          `json:"receive_member_reg_id" gorm:"column:rcv_mmb_reg_id"`        //입금회원등록ID
	RcvWltAddr    string          `json:"receive_wallet_address" gorm:"column:rcv_wlt_addr"`         //입금지갑주소
	SmctrtAddr    string          `json:"smartcontract_address" gorm:"column:smctrt_addr"`           //스마트컨트랙트주소
	TrmsCoin      decimal.Decimal `json:"tranmsn_coin" gorm:"column:trms_coin"`                      //전송코인
	TrmsCoinComm  decimal.Decimal `json:"tranmsn_coin_commis" gorm:"column:trms_coin_comm"`          //전송코인수수료
	TrsnId        string          `json:"transaction_id" gorm:"column:trsn_id"`                      //트랜잭션ID
	TrmsReqdt     sql.NullTime    `json:"tranmsn_requestdate" gorm:"column:trms_reqdt"`              //전송요청일
	Trmsdt        sql.NullTime    `json:"tranmsndt" gorm:"column:trmsdt"`                            //전송일
	TrmsCancldt   sql.NullTime    `json:"tranmsn_canceldate" gorm:"column:trms_cancldt"`             //전송취소일
	WltTrscNo     string          `json:"wallet_transaction_number" gorm:"column:wlt_trsc_no"`       //지갑거래번호
	MmbRegId      string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                    //회원등록ID
	WltRegSeq     int64           `json:"wallet_reg_seq" gorm:"column:wlt_reg_seq"`                  //지갑등록SEQ
	PlfrmTrmsComm decimal.Decimal `json:"platform_tranmsn_commis" gorm:"column:plfrm_trms_comm"`     //플랫폼전송수수료
}

// TableName : mmb_wlt_trsc_info
func (MmbWltTrscInfo) TableName() string {
	return "mmb_wlt_trsc_info"
}

// MmbWltCntzInfo : 회원지갑중앙화정보
type MmbWltCntzInfo struct {
	MmbRegId    string `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	WltRegSeq   int64  `json:"wallet_reg_seq" gorm:"column:wlt_reg_seq"`            //지갑등록SEQ
	SmctrtRegId string `json:"smartcontract_reg_id" gorm:"column:smctrt_reg_id"`    //스마트컨트랙트등록ID
	CntzApvYn   string `json:"centz_approval_fg" gorm:"column:cntz_apv_yn"`         //중앙화승인여부
}

// TableName : mmb_wlt_cntz_info
func (MmbWltCntzInfo) TableName() string {
	return "mmb_wlt_cntz_info"
}

// ExtnWdrwPlcy : 외부출금정책
type ExtnWdrwPlcy struct {
	BlkchnDvCd       string          `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"`               //블록체인구분코드
	CoinTknCd        string          `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`                    //코인토큰코드
	ExtnWdrwPlcyNo   string          `json:"external_withdrawal_policy_number" gorm:"column:extn_wdrw_plcy_no"`         //외부출금정책번호
	ExtnWdrwStrTcnt  int64           `json:"external_withdrawal_start_times_count" gorm:"column:extn_wdrw_str_tcnt"`    //외부출금시작횟수
	ExtnWdrwEndTcnt  int64           `json:"external_withdrawal_end_times_count" gorm:"column:extn_wdrw_end_tcnt"`      //외부출금종료횟수
	MaxWdrwPosbQnt   decimal.Decimal `json:"maximum_withdrawal_possible_quantity" gorm:"column:max_wdrw_posb_qnt"`      //최대출금가능수량
	Regdt            time.Time       `json:"registdate" gorm:"column:regdt"`                                            //등록일
	Regr             string          `json:"regusr" gorm:"column:regr"`                                                 //등록자
	Moddt            sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                               //수정일
	Modifr           sql.NullString  `json:"modusr" gorm:"column:modifr"`                                               //수정자
	ExtnWdrwProcStCd string          `json:"external_withdrawal_process_state_code" gorm:"column:extn_wdrw_proc_st_cd"` //외부출금처리상태코드
}

// TableName : extn_wdrw_plcy
func (ExtnWdrwPlcy) TableName() string {
	return "extn_wdrw_plcy"
}

// UnfyCoinTknCnntInfo : 통합코인토큰연결정보
type UnfyCoinTknCnntInfo struct {
	CoinTknUnfyCd string `json:"coin_token_unify_code" gorm:"column:coin_tkn_unfy_cd"` //코인토큰통합코드
	CoinTknCd     string `json:"coin_token_code" gorm:"column:coin_tkn_cd"`            //코인토큰코드
	BlkchnDvCd    string `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`       //블록체인구분코드
	UseYn         string `json:"use_fg" gorm:"column:use_yn"`                          //사용여부
	Regdt         string `json:"registdate" gorm:"column:regdt"`                       //등록일
	Regr          string `json:"regusr" gorm:"column:regr"`                            //등록자
	Moddt         string `json:"moddate" gorm:"column:moddt"`                          //수정일
	Modifr        string `json:"modusr" gorm:"column:modifr"`                          //수정자
}

// TableName : unfy_coin_tkn_info
func (UnfyCoinTknCnntInfo) TableName() string {
	return "unfy_coin_tkn_info"
}

// UnfyCoinTknCnntInfo : 통합코인토큰정보
type UnfyCoinTknInfo struct {
	CoinTknUnfyCd string `json:"coin_token_unify_code" gorm:"column:coin_tkn_unfy_cd"` //코인토큰통합코드
	UseYn         string `json:"use_fg" gorm:"column:use_yn"`                          //사용여부
	Regdt         string `json:"registdate" gorm:"column:regdt"`                       //등록일
	Regr          string `json:"regusr" gorm:"column:regr"`                            //등록자
	Moddt         string `json:"moddate" gorm:"column:moddt"`                          //수정일
	Modifr        string `json:"modusr" gorm:"column:modifr"`                          //수정자          //수정자
}

// TableName : unfy_coin_tkn_info
func (UnfyCoinTknInfo) TableName() string {
	return "unfy_coin_tkn_info"
}

// ExtnWdrwWltAddr : 외부출금지갑주소
type ExtnWdrwWltAddr struct {
	MmbRegId         string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                    //회원등록ID
	WltRegSeq        int64          `json:"wallet_reg_seq" gorm:"column:wlt_reg_seq"`                                  //지갑등록SEQ
	WdrwWltAddr      string         `json:"withdrawal_wallet_address" gorm:"column:wdrw_wlt_addr"`                     //출금지갑주소
	ExtnWdrwProcStCd string         `json:"external_withdrawal_process_state_code" gorm:"column:extn_wdrw_proc_st_cd"` //외부출금처리상태코드
	ExtnWdrwTcnt     int64          `json:"external_withdrawal_times_count" gorm:"column:extn_wdrw_tcnt"`              //외부출금횟수
	Regdt            time.Time      `json:"registdate" gorm:"column:regdt"`                                            //등록일
	Regr             string         `json:"regusr" gorm:"column:regr"`                                                 //등록자
	Moddt            sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                               //수정일
	Modifr           sql.NullString `json:"modusr" gorm:"column:modifr"`                                               //수정자
}

// TableName : extn_wdrw_wlt_addr
func (ExtnWdrwWltAddr) TableName() string {
	return "extn_wdrw_wlt_addr"
}
