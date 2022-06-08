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

// TableName : mmb_dvic
func (MmbDvicInfo) TableName() string {
	return "mmb_dvic"
}

// MmbInfo : 회원정보
type MmbInfo struct {
	MmbRegId        string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`      //회원등록ID
	MmbStCd         string    `json:"member_state_code" gorm:column:"mmb_st_cd"`                //회원상태코드
	MmbNo           string    `json:"member_number" gorm:column:"mmb_no"`                       //회원번호
	Nick            string    `json:"nickname" gorm:column:"nick"`                              //닉네임
	StMsg           string    `json:"state_message" gorm:column:"st_msg"`                       //상태메시지
	KornNm          string    `json:"korean_name" gorm:column:"korn_nm"`                        //한글성명
	EngNm           string    `json:"eng_name" gorm:column:"eng_nm"`                            //영문성명
	Birthdt         string    `json:"birthday" gorm:column:"birthdt"`                           //생년월일
	GndrCd          string    `json:"gendr_code" gorm:column:"gndr_cd"`                         //성별코드
	Eml             string    `json:"email" gorm:column:"eml"`                                  //이메일
	CphoneCntyNo    string    `json:"mphone_country_number" gorm:column:"cphone_cnty_no"`       //휴대폰국가번호
	CphoneNo        string    `json:"mphone_number" gorm:column:"cphone_no"`                    //휴대폰번호
	PinNo           string    `json:"pin_number" gorm:column:"pin_no"`                          //핀번호
	MmbGrdCd        string    `json:"member_grade_code" gorm:column:"mmb_grd_cd"`               //회원등급코드
	ProfNftCrdRegId string    `json:"profle_nft_card_reg_id" gorm:column:"prof_nft_crd_reg_id"` //프로필NFT카드등록ID
	ActInfoRlseYn   string    `json:"activity_info_release_fg" gorm:column:"act_info_rlse_yn"`  //활동정보공개여부
	SysNotiNotcYn   string    `json:"system_notice_note_fg" gorm:column:"sys_noti_notc_yn"`     //시스템공지알림여부
	StkNotcYn       string    `json:"stakg_note_fg" gorm:column:"stk_notc_yn"`                  //스테이킹알림여부
	AllComentNotcYn string    `json:"all_comment_note_fg" gorm:column:"all_coment_notc_yn"`     //전체댓글알림여부
	Ntrydt          time.Time `json:"entrydate" gorm:column:"ntrydt"`                           //가입일
	Wtddt           time.Time `json:"withddt" gorm:column:"wtddt"`                              //탈퇴일
	Inactdt         time.Time `json:"inatvtdt" gorm:column:"inactdt"`                           //휴면일
	Moddt           time.Time `json:"moddate" gorm:column:"moddt"`                              //수정일
	Modifr          string    `json:"modusr" gorm:column:"modifr"`                              //수정자

}

// TableName : mmb_info
func (MmbInfo) TableName() string {
	return "mmb_info"
}
