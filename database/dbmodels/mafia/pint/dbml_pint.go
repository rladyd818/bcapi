package pint

import (
	"database/sql"
	"github.com/shopspring/decimal"
	"time"
)

// Pint : 포인트
type Pint struct {
	PintRegId   string         `json:"point_reg_id" gorm:"primary_key; column:pint_reg_id"` // 포인트등록ID
	PintRegNo   string         `json:"point_reg_number" gorm:"column:pint_reg_no"`          // 포인트등록번호
	PintNm      string         `json:"point_name" gorm:"column:pint_nm"`                    // 포인트명
	PintStCd    string         `json:"point_state_code" gorm:"column:pint_st_cd"`           // 포인트상태코드
	ApclStrdt   time.Time      `json:"apply_startdt" gorm:"column:apcl_strdt"`              // 적용시작일
	ApclEnddt   time.Time      `json:"apply_enddate" gorm:"column:apcl_enddt"`              // 적용종료일
	PintCvsAmt  int64          `json:"point_conversion_amount" gorm:"column:pint_cvs_amt"`  // 포인트환산금액
	TotAcmlPint int64          `json:"tot_accumulate_point" gorm:"column:tot_acml_pint"`    // 총적립포인트
	TotUsePint  int64          `json:"tot_use_point" gorm:"column:tot_use_pint"`            // 총사용포인트
	TotChagPint int64          `json:"tot_charg_point" gorm:"column:tot_chag_pint"`         // 총충전포인트
	TotWdrwPint int64          `json:"tot_withdrawal_point" gorm:"column:tot_wdrw_pint"`    // 총출금포인트
	Regdt       time.Time      `json:"registdate" gorm:"column:regdt"`                      // 등록일
	Regr        string         `json:"regusr" gorm:"column:regr"`                           // 등록자
	Moddt       sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         // 수정일
	Modifr      sql.NullString `json:"modusr" gorm:"column:modifr"`                         // 수정자
}

// TableName : pint_reg_id
func (Pint) TableName() string {
	return "pint_reg_id"
}

// PintChagInfo : 포인트충전정보
type PintChagInfo struct {
	PintChagRegId string         `json:"point_charg_reg_id" gorm:"primary_key; column:pint_chag_reg_id"` // 포인트충전등록ID
	PintRegId     string         `json:"point_reg_id" gorm:"column:pint_reg_id"`                         // 포인트등록ID
	PintChagNo    string         `json:"point_charg_number" gorm:"column:pint_chag_no"`                  // 포인트충전번호
	PintChagNm    string         `json:"point_charg_name" gorm:"column:pint_chag_nm"`                    // 포인트충전명
	PmtTypCd      string         `json:"payment_type_code" gorm:"column:pmt_typ_cd"`                     // 결제유형코드
	MbleOsCd      string         `json:"mobile_opsys_code" gorm:"column:mble_os_cd"`                     // 모바일OS코드
	IapPriceId    string         `json:"inapp_price_id" gorm:"column:iap_price_id"`                      // 인앱가격ID
	ChagPmtAmt    int64          `json:"charg_payment_amount" gorm:"column:chag_pmt_amt"`                // 충전결제금액
	ChagPint      int64          `json:"charg_point" gorm:"column:chag_pint"`                            // 충전포인트
	UseYn         string         `json:"use_fg" gorm:"column:use_yn"`                                    // 사용여부
	Regdt         time.Time      `json:"registdate" gorm:"column:regdt"`                                 // 등록일
	Regr          string         `json:"regusr" gorm:"column:regr"`                                      // 등록자
	Moddt         sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                    // 수정일
	Modifr        sql.NullString `json:"modusr" gorm:"column:modifr"`                                    // 수정자
}

// TableName : pint_chag_info
func (PintChagInfo) TableName() string {
	return "pint_chag_info"
}

// PintChagPmtInfo : 포인트충전결제정보
type PintChagPmtInfo struct {
	PintChagPmtRegId string         `json:"point_charg_payment_reg_id" gorm:"primary_key; column:pint_chag_pmt_reg_id"` // 포인트충전결제등록ID
	MmbRegId         string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                     // 회원등록ID
	PmtTypCd         string         `json:"payment_type_code" gorm:"column:pmt_typ_cd"`                                 // 결제유형코드
	MbleOsCd         string         `json:"mobile_opsys_code" gorm:"column:mble_os_cd"`                                 // 모바일OS코드
	ChagPmtNo        string         `json:"charg_payment_number" gorm:"column:chag_pmt_no"`                             // 충전결제번호
	PintChagRegId    string         `json:"point_charg_reg_id" gorm:"column:pint_chag_reg_id"`                          // 포인트충전등록ID
	ChagPint         int64          `json:"charg_point" gorm:"column:chag_pint"`                                        // 충전포인트
	Pmtdt            time.Time      `json:"pmtdate" gorm:"column:pmtdt"`                                                // 결제일
	PmtReqdt         time.Time      `json:"payment_requestdate" gorm:"column:pmt_reqdt"`                                //결제요청일
	PmtCpldt         time.Time      `json:"payment_compdt" gorm:"column:pmt_cpldt"`                                     //결제완료일
	PmtStCd          string         `json:"payment_state_code" gorm:"column:pmt_st_cd"`                                 // 결제상태코드
	PmtMetdRegId     string         `json:"payment_mthd_reg_id" gorm:"column:pmt_metd_reg_id"`                          // 결제수단등록ID
	PmtAmt           int64          `json:"payment_amount" gorm:"column:pmt_amt"`                                       // 결제금액
	LegtPmtApvNo     sql.NullString `json:"leglter_payment_approval_number" gorm:"column:legt_pmt_apv_no"`              // 법정화폐결제승인번호
	ItlmMmsCnt       int64          `json:"installment_months_count" gorm:"column:itlm_mms_cnt"`                        // 할부개월수
	LegtTrsnNo       sql.NullString `json:"leglter_transaction_number" gorm:"column:legt_trsn_no"`                      // 법정화폐트랜잭션번호
	PgTrscNo         sql.NullString `json:"pg_transaction_number" gorm:"column:pg_trsc_no"`                             // PG거래번호
	PgOrdrNo         sql.NullString `json:"pg_order_number" gorm:"column:pg_ordr_no"`                                   // PG주문번호
	PmtCancldt       sql.NullTime   `json:"payment_canceldate" gorm:"column:pmt_cancldt"`                               // 결제취소일
	LegtCanTrsnNo    sql.NullString `json:"leglter_ccl_transaction_number" gorm:"column:legt_can_trsn_no"`              // 법정화폐취소트랜잭션번호
}

// TableName : pint_chag_pmt_info
func (PintChagPmtInfo) TableName() string {
	return "pint_chag_pmt_info"
}

// PintAcml : 포인트적립
type PintAcml struct {
	PintAcmlRegId    string         `json:"point_accumulate_reg_id" gorm:"primary_key; column:pint_acml_reg_id"` // 포인트적립등록ID
	PintRegId        string         `json:"point_reg_id" gorm:"column:pint_reg_id"`                              // 포인트등록ID
	MmbRegId         string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                              // 회원등록ID
	PintAcmlNo       string         `json:"point_accumulate_number" gorm:"column:pint_acml_no"`                  // 포인트적립번호
	PintAcmlCd       string         `json:"point_accumulate_code" gorm:"column:pint_acml_cd"`                    // 포인트적립코드
	PintAcmldt       time.Time      `json:"point_accumulatedate" gorm:"column:pint_acmldt"`                      // 포인트적립일
	AcmlPint         int64          `json:"accumulate_point" gorm:"column:acml_pint"`                            // 적립포인트
	PintAcmlStCd     string         `json:"point_accumulate_state_code" gorm:"column:pint_acml_st_cd"`           // 포인트적립상태코드
	PintChagPmtRegId sql.NullString `json:"point_charg_payment_reg_id" gorm:"column:pint_chag_pmt_reg_id"`       // 포인트충전결제등록ID -> 삭제 예정
	SposRegId        sql.NullString `json:"spnsh_reg_id" gorm:"column:spos_reg_id"`                              // 후원등록ID -> 삭제 예정
	RelnKy           string         `json:"relation_key" gorm:"column:reln_ky"`                                  //관련키
}

// TableName : pint_acml
func (PintAcml) TableName() string {
	return "pint_acml"
}

// PintUse : 포인트사용
type PintUse struct {
	PintUseRegId     string         `json:"point_use_reg_id" gorm:"primary_key; column:pint_use_reg_id"`        // 포인트사용등록ID
	PintRegId        string         `json:"point_reg_id" gorm:"column:pint_reg_id"`                             // 포인트등록ID
	MmbRegId         string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                             // 회원등록ID
	PintUseNo        string         `json:"point_use_number" gorm:"column:pint_use_no"`                         // 포인트사용번호
	PintUseCd        string         `json:"point_use_code" gorm:"column:pint_use_cd"`                           // 포인트사용코드
	PintUsedy        time.Time      `json:"point_useday" gorm:"column:pint_usedy"`                              // 포인트사용일
	UsePint          int64          `json:"use_point" gorm:"column:use_pint"`                                   // 사용포인트
	PintUseStCd      string         `json:"point_use_state_code" gorm:"column:pint_use_st_cd"`                  // 포인트사용상태코드
	PintWdrwReqRegId sql.NullString `json:"point_withdrawal_request_reg_id" gorm:"column:pint_wdrw_req_reg_id"` // 포인트출금요청등록ID -> 삭제 예정
	SposRegId        sql.NullString `json:"spnsh_reg_id" gorm:"column:spos_reg_id"`                             // 후원등록ID -> 삭제 예정
	RelnKy           string         `json:"relation_key" gorm:"column:reln_ky"`                                 //관련키
}

// TableName : pint_use
func (PintUse) TableName() string {
	return "pint_use"
}

// PintWdrwReq : 포인트출금요청
type PintWdrwReq struct {
	PintWdrwReqRegId string          `json:"point_withdrawal_request_reg_id" gorm:"primary_key; column:pint_wdrw_req_reg_id"` // 포인트출금요청등록ID
	PintRegId        string          `json:"point_reg_id" gorm:"column:pint_reg_id"`                                          // 포인트등록ID
	MmbRegId         string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                          // 회원등록ID
	PintWdrwReqNo    string          `json:"point_withdrawal_request_number" gorm:"column:pint_wdrw_req_no"`                  // 포인트출금요청번호
	PintWdrwReqdt    time.Time       `json:"point_withdrawal_requestdate" gorm:"column:pint_wdrw_reqdt"`                      // 포인트출금요청일
	WdrwReqPint      int64           `json:"withdrawal_request_point" gorm:"column:wdrw_req_pint"`                            // 출금요청포인트
	PintCvsAmt       int64           `json:"point_conversion_amount" gorm:"column:pint_cvs_amt"`                              // 포인트환산금액
	WdrwReqAmt       int64           `json:"withdrawal_request_amount" gorm:"column:wdrw_req_amt"`                            // 출금요청금액
	PintPlfrmCommRt  decimal.Decimal `json:"point_platform_commis_rate" gorm:"column:pint_plfrm_comm_rt"`                     // 포인트플랫폼수수료율
	PintPlfrmComm    int64           `json:"point_platform_commis" gorm:"column:pint_plfrm_comm"`                             // 포인트플랫폼수수료
	WdrwComm         int64           `json:"withdrawal_commis" gorm:"column:wdrw_comm"`                                       // 출금수수료
	PintWdrwStCd     string          `json:"point_withdrawal_state_code" gorm:"column:pint_wdrw_st_cd"`                       // 포인트출금상태코드
	Repdt            time.Time       `json:"replydate" gorm:"column:repdt"`                                                   // 회신일
	ReplyCtt         string          `json:"reply_contents" gorm:"column:reply_ctt"`                                          // 회신내용
	AdmnRegId        string          `json:"admin_reg_id" gorm:"column:admn_reg_id"`                                          // 관리자등록ID
}

// TableName : pint_wdrw_req
func (PintWdrwReq) TableName() string {
	return "pint_wdrw_req"
}

// MmbHoldPint : 회원보유포인트
type MmbHoldPint struct {
	MmbRegId        string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`               // 회원등록ID
	PintRegId       string         `json:"point_reg_id" gorm:"primary_key; column:pint_reg_id"`               // 포인트등록ID
	HoldPint        int64          `json:"holding_point" gorm:"column:hold_pint"`                             // 보유포인트
	MmbHoldPintStCd string         `json:"member_holding_point_state_code" gorm:"column:mmb_hold_pint_st_cd"` // 회원보유포인트상태코드
	Regdt           time.Time      `json:"registdate" gorm:"column:regdt"`                                    // 등록일
	Regr            string         `json:"regusr" gorm:"column:regr"`                                         // 등록자
	Moddt           sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                       // 수정일
	Modifr          sql.NullString `json:"modusr" gorm:"column:modifr"`                                       // 수정자
}

// TableName : mmb_hold_pint
func (MmbHoldPint) TableName() string {
	return "mmb_hold_pint"
}
