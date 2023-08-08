package pint

import (
	"database/sql"
	"github.com/shopspring/decimal"
	"time"
)

// Pint : 포인트
type Pint struct {
	PintRegId    string         `json:"point_reg_id" gorm:"primary_key; column:pint_reg_id"` // 포인트등록ID
	PintRegNo    string         `json:"point_reg_number" gorm:"column:pint_reg_no"`          // 포인트등록번호
	PintNm       string         `json:"point_name" gorm:"column:pint_nm"`                    // 포인트명
	PintStCd     string         `json:"point_state_code" gorm:"column:pint_st_cd"`           // 포인트상태코드
	ApclStrdt    time.Time      `json:"apply_startdt" gorm:"column:apcl_strdt"`              // 적용시작일
	ApclEnddt    time.Time      `json:"apply_enddate" gorm:"column:apcl_enddt"`              // 적용종료일
	ExpdatCnt    int64          `json:"exprydate_count" gorm:"column:expdat_cnt"`            //만료일수
	PintCvsAmt   int64          `json:"point_conversion_amount" gorm:"column:pint_cvs_amt"`  // 포인트환산금액
	TotAcmlPint  int64          `json:"tot_accumulate_point" gorm:"column:tot_acml_pint"`    // 총적립포인트
	TotUsePint   int64          `json:"tot_use_point" gorm:"column:tot_use_pint"`            // 총사용포인트
	TotChagPint  int64          `json:"tot_charg_point" gorm:"column:tot_chag_pint"`         // 총충전포인트
	TotWdrwPint  int64          `json:"tot_withdrawal_point" gorm:"column:tot_wdrw_pint"`    // 총출금포인트
	PintGearDvCd string         `json:"point_prtl_div_code" gorm:"column:pint_gear_dv_cd"`   //포인트연동구분코드
	PintDvCd     string         `json:"point_div_code" gorm:"column:pint_dv_cd"`             //포인트구분코드
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                      // 등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                           // 등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         // 수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                         // 수정자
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
	PmtReqdt         time.Time      `json:"payment_requestdate" gorm:"column:pmt_reqdt"`                                // 결제요청일
	PmtCpldt         sql.NullTime   `json:"payment_compdt" gorm:"column:pmt_cpldt"`                                     // 결제완료일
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
	PintAcmlRegId string    `json:"point_accumulate_reg_id" gorm:"primary_key; column:pint_acml_reg_id"` // 포인트적립등록ID
	PintRegId     string    `json:"point_reg_id" gorm:"column:pint_reg_id"`                              // 포인트등록ID
	MmbRegId      string    `json:"member_reg_id" gorm:"column:mmb_reg_id"`                              // 회원등록ID
	PintAcmlNo    string    `json:"point_accumulate_number" gorm:"column:pint_acml_no"`                  // 포인트적립번호
	PintAcmlCd    string    `json:"point_accumulate_code" gorm:"column:pint_acml_cd"`                    // 포인트적립코드
	PintAcmldt    time.Time `json:"point_accumulatedate" gorm:"column:pint_acmldt"`                      // 포인트적립일
	PintExpdat    time.Time `json:"point_exprydate" gorm:"column:pint_expdat"`                           //포인트만료일
	AcmlPint      int64     `json:"accumulate_point" gorm:"column:acml_pint"`                            // 적립포인트
	PintAcmlStCd  string    `json:"point_accumulate_state_code" gorm:"column:pint_acml_st_cd"`           // 포인트적립상태코드
	CartRegId     string    `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                              //카르텔등록ID
	RelnKy        string    `json:"relation_key" gorm:"column:reln_ky"`                                  // 관련키
}

// TableName : pint_acml
func (PintAcml) TableName() string {
	return "pint_acml"
}

// PintUse : 포인트사용
type PintUse struct {
	PintUseRegId string    `json:"point_use_reg_id" gorm:"primary_key; column:pint_use_reg_id"` // 포인트사용등록ID
	PintRegId    string    `json:"point_reg_id" gorm:"column:pint_reg_id"`                      // 포인트등록ID
	MmbRegId     string    `json:"member_reg_id" gorm:"column:mmb_reg_id"`                      // 회원등록ID
	PintUseNo    string    `json:"point_use_number" gorm:"column:pint_use_no"`                  // 포인트사용번호
	PintUseCd    string    `json:"point_use_code" gorm:"column:pint_use_cd"`                    // 포인트사용코드
	PintUsedy    time.Time `json:"point_useday" gorm:"column:pint_usedy"`                       // 포인트사용일
	UsePint      int64     `json:"use_point" gorm:"column:use_pint"`                            // 사용포인트
	PintUseStCd  string    `json:"point_use_state_code" gorm:"column:pint_use_st_cd"`           // 포인트사용상태코드
	CartRegId    string    `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                      //카르텔등록ID
	RelnKy       string    `json:"relation_key" gorm:"column:reln_ky"`                          // 관련키
}

// TableName : pint_use
func (PintUse) TableName() string {
	return "pint_use"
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

// CartMmbHoldSposPint : 카르텔회원보유후원포인트
type CartMmbHoldSposPint struct {
	MmbRegId        string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`               //회원등록ID
	PintRegId       string         `json:"point_reg_id" gorm:"primary_key; column:pint_reg_id"`               //포인트등록ID
	CartRegId       string         `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`               //카르텔등록ID
	SposHoldPint    int64          `json:"spnsh_holding_point" gorm:"column:spos_hold_pint"`                  //후원보유포인트
	MmbHoldPintStCd string         `json:"member_holding_point_state_code" gorm:"column:mmb_hold_pint_st_cd"` //회원보유포인트상태코드
	Regdt           time.Time      `json:"registdate" gorm:"column:regdt"`                                    //등록일
	Regr            string         `json:"regusr" gorm:"column:regr"`                                         //등록자
	Moddt           sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                       //수정일
	Modifr          sql.NullString `json:"modusr" gorm:"column:modifr"`                                       //수정자
}

// TableName : cart_mmb_hold_spos_pint
func (CartMmbHoldSposPint) TableName() string {
	return "cart_mmb_hold_spos_pint"
}

// CartMmbSposRcvApc : 카르텔회원후원입금신청
type CartMmbSposRcvApc struct {
	CartSposRcvApcRegId string          `json:"spnsh_receive_applct_reg_id" gorm:"primary_key; column:spos_rcv_apc_reg_id"` //카르텔후원입금신청등록ID
	CartRegId           string          `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                     //카르텔등록ID
	MmbRegId            string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                     //회원등록ID
	PintRegId           string          `json:"point_reg_id" gorm:"column:pint_reg_id"`                                     //포인트등록ID
	PintRcvApcNo        string          `json:"point_receive_applct_number" gorm:"column:pint_rcv_apc_no"`                  //포인트입금신청번호
	RcvStCd             string          `json:"receive_state_code" gorm:"column:rcv_st_cd"`                                 //입금상태코드
	RcvApcdt            time.Time       `json:"receive_applctdate" gorm:"column:rcv_apcdt"`                                 //입금신청일
	RcvApcdtPint        int64           `json:"receive_applctdate_point" gorm:"column:rcv_apcdt_pint"`                      //입금신청일포인트
	PintCvsAmt          int64           `json:"point_conversion_amount" gorm:"column:pint_cvs_amt"`                         //포인트환산금액
	SposCommRt          decimal.Decimal `json:"spnsh_commis_rate" gorm:"column:spos_comm_rt"`                               //후원수수료율
	SposComm            int64           `json:"spnsh_commis" gorm:"column:spos_comm"`                                       //후원수수료
	SposCommExclAmt     int64           `json:"spnsh_commis_exclusion_amount" gorm:"column:spos_comm_excl_amt"`             //후원수수료제외금액
	VatRt               decimal.Decimal `json:"vat_rate" gorm:"column:vat_rt"`                                              //부가가치세율
	Vat                 int64           `json:"vat" gorm:"column:vat"`                                                      //부가가치세
	RcvComm             int64           `json:"receive_commis" gorm:"column:rcv_comm"`                                      //입금수수료
	RcvScheAmt          int64           `json:"receive_schedule_amount" gorm:"column:rcv_sche_amt"`                         //입금예정금액
	RcvCpldt            time.Time       `json:"receive_compdt" gorm:"column:rcv_cpldt"`                                     //입금완료일
	RcvRejdt            time.Time       `json:"receive_rjjectdate" gorm:"column:rcv_rejdt"`                                 //입금거부일
	RcvRejRsn           string          `json:"receive_rjt_reason" gorm:"column:rcv_rej_rsn"`                               //입금거부사유
	FincoCd             string          `json:"finaccom_code" gorm:"column:finco_cd"`                                       //금융사코드
	FincoInfo           string          `json:"finaccom_info" gorm:"column:finco_info"`                                     //금융사정보
	FincoOwnrNm         string          `json:"finaccom_owner_name" gorm:"column:finco_ownr_nm"`                            //금융사소유자명
	RcvAmt              int64           `json:"receive_amount" gorm:"column:rcv_amt"`                                       //입금금액
	Moddt               time.Time       `json:"moddate" gorm:"column:moddt"`                                                //수정일
	Modifr              string          `json:"modusr" gorm:"column:modifr"`                                                //수정자
}

// TableName : cart_mmb_spos_rcv_apc
func (CartMmbSposRcvApc) TableName() string {
	return "cart_mmb_spos_rcv_apc"
}
