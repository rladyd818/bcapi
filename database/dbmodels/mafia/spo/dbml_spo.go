package spo

import (
	"database/sql"
	"github.com/shopspring/decimal"
	"time"
)

// Spos : 후원
type Spos struct {
	SposRegId    string    `json:"spnsh_reg_id" gorm:"column:spos_reg_id"`            // 후원등록ID
	PintRegId    string    `json:"point_reg_id" gorm:"column:pint_reg_id"`            // 포인트등록ID
	SposMmbRegId string    `json:"spnsh_member_reg_id" gorm:"column:spos_mmb_reg_id"` // 후원회원등록ID
	MmbRegId     string    `json:"member_reg_id" gorm:"column:mmb_reg_id"`            // 회원등록ID
	SposNo       string    `json:"spnsh_number" gorm:"column:spos_no"`                // 후원번호
	Sposdy       time.Time `json:"spnshday" gorm:"column:sposdy"`                     // 후원일
	SposPint     int64     `json:"spnsh_point" gorm:"column:spos_pint"`               // 후원포인트
	CartRegId    string    `json:"cartl_reg_id" gorm:"column:cart_reg_id"`            // 카르텔등록ID
	SposMsg      string    `json:"spnsh_message" gorm:"column:spos_msg"`              // 후원메시지
}

// TableName : spos
func (Spos) TableName() string {
	return "spos"
}

// CartMmbSposRcvApc : 카르텔회원후원입금신청
type CartMmbSposRcvApc struct {
	CartSposRcvApcRegId string          `json:"spnsh_receive_applct_reg_id" gorm:"primary_key; column:cart_spos_rcv_apc_reg_id"` // 카르텔후원입금신청등록ID
	CartRegId           string          `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                          // 카르텔등록ID
	MmbRegId            string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                          // 회원등록ID
	PintRegId           string          `json:"point_reg_id" gorm:"column:pint_reg_id"`                                          // 포인트등록ID
	PintRcvApcNo        string          `json:"point_receive_applct_number" gorm:"column:pint_rcv_apc_no"`                       // 포인트입금신청번호
	RcvStCd             string          `json:"receive_state_code" gorm:"column:rcv_st_cd"`                                      // 입금상태코드
	RcvApcdt            time.Time       `json:"receive_applctdate" gorm:"column:rcv_apcdt"`                                      // 입금신청일
	RcvApcPint          int64           `json:"receive_applct_point" gorm:"column:rcv_apc_pint"`                                 // 입금신청포인트
	PintCvsAmt          int64           `json:"point_conversion_amount" gorm:"column:pint_cvs_amt"`                              // 포인트환산금액
	SposCommRt          decimal.Decimal `json:"spnsh_commis_rate" gorm:"column:spos_comm_rt"`                                    // 후원수수료율
	SposComm            int64           `json:"spnsh_commis" gorm:"column:spos_comm"`                                            // 후원수수료
	SposCommExclAmt     int64           `json:"spnsh_commis_exclusion_amount" gorm:"column:spos_comm_excl_amt"`                  // 후원수수료제외금액
	VatRt               decimal.Decimal `json:"vat_rate" gorm:"column:vat_rt"`                                                   // 부가가치세율
	Vat                 int64           `json:"vat" gorm:"column:vat"`                                                           // 부가가치세
	RcvComm             int64           `json:"receive_commis" gorm:"column:rcv_comm"`                                           // 입금수수료
	RcvScheAmt          int64           `json:"receive_schedule_amount" gorm:"column:rcv_sche_amt"`                              // 입금예정금액
	RcvCpldt            sql.NullTime    `json:"receive_compdt" gorm:"column:rcv_cpldt"`                                          // 입금완료일
	RcvRejdt            sql.NullTime    `json:"receive_rjjectdate" gorm:"column:rcv_rejdt"`                                      // 입금거부일
	RcvRejRsn           sql.NullString  `json:"receive_rjt_reason" gorm:"column:rcv_rej_rsn"`                                    // 입금거부사유
	FincoCd             string          `json:"finaccom_code" gorm:"column:finco_cd"`                                            // 금융사코드
	FinInfo             string          `json:"finac_info" gorm:"column:fin_info"`                                               // 금융정보
	FinOwnrNm           string          `json:"finac_owner_name" gorm:"column:fin_ownr_nm"`                                      // 금융소유자명
	RcvAmt              int64           `json:"receive_amount" gorm:"column:rcv_amt"`                                            // 입금금액
	Moddt               sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                                     // 수정일
	Modifr              sql.NullString  `json:"modusr" gorm:"column:modifr"`                                                     // 수정자
}

// TableName : cart_mmb_spos_rcv_apc
func (CartMmbSposRcvApc) TableName() string {
	return "cart_mmb_spos_rcv_apc"
}
