package pmt

import (
	"database/sql"
	"time"
)

// MmbLegtPmtMetdInfo : 회원법정화폐결제수단정보
type MmbLegtPmtMetdInfo struct {
	PmtMetdRegId string         `json:"payment_mthd_reg_id" gorm:"primary_key; column:pmt_metd_reg_id"` //결제수단등록ID
	MmbRegId     string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                         //회원등록ID
	PmtMetdNo    string         `json:"payment_mthd_number" gorm:"column:pmt_metd_no"`                  //결제수단번호
	PmtMetdDvCd  string         `json:"payment_mthd_div_code" gorm:"column:pmt_metd_dv_cd"`             //결제수단구분코드
	PmtMetdNm    string         `json:"payment_mthd_name" gorm:"column:pmt_metd_nm"`                    //결제수단명
	PmtMetdStCd  string         `json:"payment_mthd_state_code" gorm:"column:pmt_metd_st_cd"`           //결제수단상태코드
	PmtMetdRegNo string         `json:"payment_mthd_reg_number" gorm:"column:pmt_metd_reg_no"`          //결제수단등록번호
	PmtTkn       string         `json:"payment_token" gorm:"column:pmt_tkn"`                            //결제토큰
	RpsPmtMetdYn string         `json:"representation_payment_mthd_fg" gorm:"column:rps_pmt_metd_yn"`   //대표결제수단여부
	SrtSeq       int64          `json:"sort_seqen" gorm:"column:srt_seq"`                               //정렬순서
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                                 //등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                                      //등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                    //수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                                    //수정자
}

// TableName : mmb_legt_pmt_metd_info
func (MmbLegtPmtMetdInfo) TableName() string {
	return "mmb_legt_pmt_metd_info"
}

// PmtMnyGearInfo : 결제화폐연동정보
type PmtMnyGearInfo struct {
	PmtMnyCd   string         `json:"payment_money_code" gorm:"primary_key; column:pmt_mny_cd"` //결제화폐코드
	CoinTknCd  string         `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                //코인토큰코드
	BlkchnDvCd string         `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`           //블록체인구분코드
	Regdt      time.Time      `json:"registdate" gorm:"column:regdt"`                           //등록일
	Regr       string         `json:"regusr" gorm:"column:regr"`                                //등록자
	Moddt      sql.NullTime   `json:"moddate" gorm:"column:moddt"`                              //수정일
	Modifr     sql.NullString `json:"modusr" gorm:"column:modifr"`                              //수정자
}

// TableName : pmt_mny_gear_info
func (PmtMnyGearInfo) TableName() string {
	return "pmt_mny_gear_info"
}
