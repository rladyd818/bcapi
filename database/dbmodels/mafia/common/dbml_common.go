package common

import "time"

// AppVerInfo : 앱버전정보
type AppVerInfo struct {
	MbleOsCd         string    `json:"mobile_opsys_code" gorm:"primary_key; column:mble_os_cd"` //모바일OS코드
	AppVer           string    `json:"app_version" gorm:"primary_key; column:app_ver"`          //앱버전
	AppVerStCd       string    `json:"app_version_state_code" gorm:"column:app_ver_st_cd"`      //앱버전상태코드
	UpdateCd         string    `json:"update_code" gorm:"column:update_cd"`                     //업데이트코드
	LnkCd            string    `json:"lnk_code" gorm:"column:lnk_cd"`                           //링크코드
	LnkScrnCd        string    `json:"lnk_screen_code" gorm:"column:lnk_scrn_cd"`               //링크화면코드
	LnkScrnRelayInfo string    `json:"lnk_screen_relay_info" gorm:"column:lnk_scrn_relay_info"` //링크화면전달정보
	LnkUrl           string    `json:"lnk_url" gorm:"column:lnk_url"`                           //링크url
	NotcCtt          string    `json:"note_contents" gorm:"column:notc_ctt"`                    //알림내용
	Regdt            time.Time `json:"registdate" gorm:"column:regdt"`                          //등록일
	Regr             string    `json:"regusr" gorm:"column:regr"`                               //등록자
	Moddt            time.Time `json:"moddate" gorm:"column:moddt"`                             //수정일
	Modifr           string    `json:"modusr" gorm:"column:modifr"`                             //수정자
}

// TableName : mmb_dvic
func (AppVerInfo) TableName() string {
	return "app_ver_info"
}
