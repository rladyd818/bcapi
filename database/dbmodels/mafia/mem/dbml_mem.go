package mem

import "time"

// MmbMbleMchryInfo : 회원모바일기기정보
type MmbMbleMchryInfo struct {
	Udid          string    `json:"uniq_device_if" gorm:"primary_key; column:udid"`             //접속기기 고유ID
	MmbRegID      string    `json:"member_reg_if" gorm:"column:mmb_reg_id"`                     //회원등록ID
	MbleMchryStCd string    `json:"mobile_machinery_state_code" gorm:"column:mble_mchry_st_cd"` //모바일기기상태코드
	OsDvCd        string    `json:"opsys_div_code" gorm:"column:os_dv_cd"`                      //OS구분코드
	OsInfo        string    `json:"opsys_info" gorm:"column:os_info"`                           //OS정보
	PushID        string    `json:"push_if" gorm:"column:push_id"`                              //푸시ID
	CntnIP        string    `json:"conn_ip" gorm:"column:cntn_ip"`                              //접속IP
	Instdd        time.Time `json:"-" gorm:"column:instdd"`                                     //설치일
	Modd          time.Time `json:"-" gorm:"column:modd"`                                       //수정일
}

// TableName : MmbMbleMchryInfo
func (MmbMbleMchryInfo) TableName() string {
	return "mmb_dvic"
}
