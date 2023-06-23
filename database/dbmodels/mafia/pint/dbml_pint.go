package pint

import (
	"database/sql"
	"time"
)

// Pint : 포인트
type Pint struct {
	PintRegId   string         `json:"point_reg_id" gorm:"primary_key; column:pint_reg_id"` //포인트등록ID
	PintRegNo   string         `json:"point_reg_number" gorm:"column:pint_reg_no"`          //포인트등록번호
	PintStCd    string         `json:"point_state_code" gorm:"column:pint_st_cd"`           //포인트상태코드
	ApclStrdt   time.Time      `json:"apply_startdt" gorm:"column:apcl_strdt"`              //적용시작일
	ApclEnddt   time.Time      `json:"apply_enddate" gorm:"column:apcl_enddt"`              //적용종료일
	PintCvsAmt  int64          `json:"point_conversion_amount" gorm:"column:pint_cvs_amt"`  //포인트환산금액
	TotAcmlPint int64          `json:"tot_accumulate_point" gorm:"column:tot_acml_pint"`    //총적립포인트
	TotUsePint  int64          `json:"tot_use_point" gorm:"column:tot_use_pint"`            //총사용포인트
	TotChagPint int64          `json:"tot_charg_point" gorm:"column:tot_chag_pint"`         //총충전포인트
	TotWdrwPint int64          `json:"tot_withdrawal_point" gorm:"column:tot_wdrw_pint"`    //총출금포인트
	Regdt       time.Time      `json:"registdate" gorm:"column:regdt"`                      //등록일
	Regr        string         `json:"regusr" gorm:"column:regr"`                           //등록자
	Moddt       sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         //수정일
	Modifr      sql.NullString `json:"modusr" gorm:"column:modifr"`                         //수정자
}

// TableName : pint_reg_id
func (Pint) TableName() string {
	return "pint_reg_id"
}
