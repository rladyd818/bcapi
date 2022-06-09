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

// StplInfo : 약관정보
type StplInfo struct {
	StplRegId         string    `json:"stip_reg_id" gorm:"primary_key; column:stpl_reg_id"`      //약관등록ID
	StplNo            string    `json:"stip_number" gorm:"column:stpl_no"`                       //약관번호
	StplCd            string    `json:"stip_code" gorm:"column:stpl_cd"`                         //약관코드
	StplVer           string    `json:"stip_version" gorm:"column:stpl_ver"`                     //약관버전
	MdtyYn            string    `json:"mdtry_fg" gorm:"column:mdty_yn"`                          //필수여부
	StplOffrCd        string    `json:"stip_offer_code" gorm:"column:stpl_offr_cd"`              //약관제공코드
	SrtSeq            string    `json:"sort_seqen" gorm:"column:srt_seq"`                        //정렬순서
	StplStCd          string    `json:"stip_state_code" gorm:"column:stpl_st_cd"`                //약관상태코드
	StplCtt           string    `json:"stip_contents" gorm:"column:stpl_ctt"`                    //약관내용
	StplFileLogicPath string    `json:"stip_file_logic_path" gorm:"column:stpl_file_logic_path"` //약관파일논리경로
	StplFilePhycPath  string    `json:"stip_file_physl_path" gorm:"column:stpl_file_phyc_path"`  //약관파일물리경로
	Regdt             time.Time `json:"registdate" gorm:"column:regdt"`                          //등록일
	Regr              string    `json:"regusr" gorm:"column:regr"`                               //등록자
	Moddt             time.Time `json:"moddate" gorm:"column:moddt"`                             //수정일
	Modifr            string    `json:"modusr" gorm:"column:modifr"`                             //수정자
}

// TableName : stpl_info
func (StplInfo) TableName() string {
	return "stpl_info"
}

// FaqInfo : FAQ정보
type FaqInfo struct {
	FaqRegId     string    `json:"faq_reg_id" gorm:"primary_key; column:faq_reg_id"` //FAQ등록ID
	PrtsFaqRegId string    `json:"parents_faq_reg_id" gorm:"column:prts_faq_reg_id"` //부모FAQ등록ID
	FaqDvCd      string    `json:"faq_div_code" gorm:"column:faq_dv_cd"`             //FAQ구분코드
	FaqNo        int64     `json:"faq_number" gorm:"column:faq_no"`                  //FAQ번호
	Title        string    `json:"title" gorm:"column:title"`                        //제목
	Ctt          string    `json:"contents" gorm:"column:ctt"`                       //내용
	SrtSeq       int64     `json:"sort_seqen" gorm:"column:srt_seq"`                 //정렬순서
	Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                   //등록일
	Regr         string    `json:"regusr" gorm:"column:regr"`                        //등록자
	Moddt        time.Time `json:"moddate" gorm:"column:moddt"`                      //수정일
	Modifr       string    `json:"modusr" gorm:"column:modifr"`                      //수정자
}

// TableName : faq_info
func (FaqInfo) TableName() string {
	return "faq_info"
}

// NotiMttr : 공지사항
type NotiMttr struct {
	NotiMttrRegId string    `json:"notice_mttrs_reg_id" gorm:"primary_key; column:noti_mttr_reg_id"` //공지사항등록ID
	NotiTitle     string    `json:"notice_title" gorm:"column:noti_title"`                           //공지제목
	NotiCtt       string    `json:"notice_contents" gorm:"column:noti_ctt"`                          //공지내용
	Regdt         time.Time `json:"registdate" gorm:"column:regdt"`                                  //등록일
	Regr          string    `json:"regusr" gorm:"column:regr"`                                       //등록자
	Moddt         time.Time `json:"moddate" gorm:"column:moddt"`                                     //수정일
	Modifr        string    `json:"modusr" gorm:"column:modifr"`                                     //수정자

}

// TableName : noti_mttr
func (NotiMttr) TableName() string {
	return "noti_mttr"
}
