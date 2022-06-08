package mem

import "time"

// MmbDvicInfo : 회원모바일기기정보
type MmbDvicInfo struct {
	MmbRegId string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`    //회원등록ID
	Udid     string    `json:"uniq_device_id" gorm:column:"udid"`                      //UDID
	MbleOsCd string    `json:"mobile_opsys_code" gorm:column:"mble_os_cd"`             //모바일OS코드
	OsVer    string    `json:"opsys_version" gorm:column:"os_ver"`                     //OS버전
	DvicStCd string    `json:"device_state_code" gorm:column:"dvic_st_cd"`             //디바이스상태코드
	PushId   string    `json:"push_id" gorm:column:"push_id"`                          //PUSHID
	Regdt    time.Time `json:"registdate" gorm:"autoCreateTime:nano; column:"regdt"`   //등록일
	Moddt    time.Time `json:"moddate" gorm:"autoCreateTime:nano; gorm:column:"moddt"` //수정일

}

// TableName : MmbDvicInfo
func (MmbDvicInfo) TableName() string {
	return "mmb_dvic"
}
