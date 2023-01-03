package drp

import (
	"database/sql"
	"time"
)

// CoopcoInfo : 제휴사정보
type CoopcoInfo struct {
	CoopcoRegId   string         `json:"copncom_reg_id" gorm:"column:coopco_reg_id"`           //제휴사등록ID
	CoopcoNo      string         `json:"copncom_number" gorm:"column:coopco_no"`               //제휴사번호
	CoopcoStCd    string         `json:"copncom_state_code" gorm:"column:coopco_st_cd"`        //제휴사상태코드
	CertEdcKy     string         `json:"certfc_encdc_key" gorm:"column:cert_edc_ky"`           //인증암복호화키
	CertTkn       string         `json:"certfc_token" gorm:"column:cert_tkn"`                  //인증토큰
	CertTknExpdat string         `json:"certfc_token_exprydate" gorm:"column:cert_tkn_expdat"` //인증토큰만료일
	Regdt         time.Time      `json:"registdate" gorm:"column:regdt"`                       //등록일
	Regr          string         `json:"regusr" gorm:"column:regr"`                            //등록자
	Moddt         sql.NullTime   `json:"moddate" gorm:"column:moddt"`                          //수정일
	Modifr        sql.NullString `json:"modusr" gorm:"column:modifr"`                          //수정자
}

// TableName : coopco_info
func (CoopcoInfo) TableName() string {
	return "coopco_info"
}
