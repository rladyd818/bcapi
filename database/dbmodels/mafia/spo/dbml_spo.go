package spo

import "time"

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
