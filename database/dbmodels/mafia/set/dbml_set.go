package set

import (
	"bcapi/vendor/github.com/shopspring/decimal"
	"time"
)

// MmbSttlStat : 회원정산현황
type MmbSttlStat struct {
	MmbRegId       string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`        //회원등록ID
	TotSttlAmt     int64          `json:"tot_settle_amount" gorm:"column:tot_sttl_amt"`               //총정산금액
	TotSttlApcAmt  int64          `json:"tot_settle_applct_amount" gorm:"column:tot_sttl_apc_amt"`    //총정산신청금액
	TotSttlPosbAmt int64          `json:"tot_settle_possible_amount" gorm:"column:tot_sttl_posb_amt"` //총정산가능금액
	Moddt          sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                // 수정일
	Modifr         sql.NullString `json:"modusr" gorm:"column:modifr"`                                // 수정자
}

// TableName : mmb_sttl_stat
func (MmbSttlStat) TableName() string {
	return "mmb_sttl_stat"
}

// MmbSttlRcvApc : 회원정산입금신청
type MmbSttlRcvApc struct {
	SttlRcvApcRegId string          `json:"settle_receive_applct_reg_id" gorm:"primary_key; column:sttl_rcv_apc_reg_id"` //정산입금신청등록ID
	MmbRegId        string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                      //회원등록ID
	SttlRcvApcNo    string          `json:"settle_receive_applct_number" gorm:"column:sttl_rcv_apc_no"`                  //정산입금신청번호
	SttlTgtCd       string          `json:"settle_target_code" gorm:"column:sttl_tgt_cd"`                                //정산대상코드
	RcvStCd         string          `json:"receive_state_code" gorm:"column:rcv_st_cd"`                                  //입금상태코드
	RcvApcdt        time.Time       `json:"receive_applctdate" gorm:"column:rcv_apcdt"`                                  //입금신청일
	SttlPosbAmt     int64           `json:"settle_possible_amount" gorm:"column:sttl_posb_amt"`                          //정산가능금액
	SttlApcAmt      int64           `json:"settle_applct_amount" gorm:"column:sttl_apc_amt"`                             //정산신청금액
	VatRt           decimal.Decimal `json:"vat_rate" gorm:"column:vat_rt"`                                               //부가가치세율
	Vat             int64           `json:"vat" gorm:"column:vat"`                                                       //부가가치세
	RcvComm         int64           `json:"receive_commis" gorm:"column:rcv_comm"`                                       //입금수수료
	RcvScheAmt      int64           `json:"receive_schedule_amount" gorm:"column:rcv_sche_amt"`                          //입금예정금액
	RcvCpldt        time.Time       `json:"receive_compdt" gorm:"column:rcv_cpldt"`                                      //입금완료일
	RcvRejdt        time.Time       `json:"receive_rjjectdate" gorm:"column:rcv_rejdt"`                                  //입금거부일
	RcvRejRsn       string          `json:"receive_rjt_reason" gorm:"column:rcv_rej_rsn"`                                //입금거부사유
	FincoCd         string          `json:"finaccom_code" gorm:"column:finco_cd"`                                        //금융사코드
	FinInfo         string          `json:"finac_info" gorm:"column:fin_info"`                                           //금융정보
	FinOwnrNm       string          `json:"finac_owner_name" gorm:"column:fin_ownr_nm"`                                  //금융소유자명
	RcvAmt          int64           `json:"receive_amount" gorm:"column:rcv_amt"`                                        //입금금액
	Regdt           time.Time       `json:"registdate" gorm:"column:regdt"`                                              // 등록일
	Regr            string          `json:"regusr" gorm:"column:regr"`                                                   // 등록자
	Moddt           sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                                 // 수정일
	Modifr          sql.NullString  `json:"modusr" gorm:"column:modifr"`                                                 // 수정자
}

// TableName : mmb_sttl_rcv_apc
func (MmbSttlRcvApc) TableName() string {
	return "mmb_sttl_rcv_apc"
}

// MmbSttlFinInfo : 회원정산금융정보
type MmbSttlFinInfo struct {
	MmbRegId  string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	FinDvCd   string         `json:"finac_div_code" gorm:"primary_key; column:fin_dv_cd"` //금융구분코드
	FincoCd   string         `json:"finaccom_code" gorm:"column:finco_cd"`                //금융사코드
	UseYn     string         `json:"use_fg" gorm:"column:use_yn"`                         //사용여부
	FinInfo   string         `json:"finac_info" gorm:"column:fin_info"`                   //금융정보
	FinOwnrNm string         `json:"finac_owner_name" gorm:"column:fin_ownr_nm"`          //금융소유자명
	Regdt     time.Time      `json:"registdate" gorm:"column:regdt"`                      // 등록일
	Regr      string         `json:"regusr" gorm:"column:regr"`                           // 등록자
	Moddt     sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         // 수정일
	Modifr    sql.NullString `json:"modusr" gorm:"column:modifr"`                         // 수정자
}

// TableName : mmb_sttl_fin_info
func (MmbSttlFinInfo) TableName() string {
	return "mmb_sttl_fin_info"
}
