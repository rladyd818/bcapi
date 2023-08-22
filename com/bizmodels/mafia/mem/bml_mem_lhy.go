package mem

import (
	"database/sql"
	"time"
)

// MmbInfo : 회원정보
type MmbInfo struct {
	ReqPathTail      string         `json:"request_path_tail"`                                        // gin request path tail - 첨부파일 이미지 종류 구분용도
	ReqId            string         `json:"request_id"`                                               // gin request id
	SessionToken     string         `json:"session_token"`                                            // session token
	CntnDvCd         string         `json:"conn_div_code"`                                            // 접속구분코드 - PC, 모바일 구분에 따른 이미지 해상도 구분용도
	MbleOsCd         string         `json:"mobile_opsys_code"`                                        // 모바일OS코드
	MmbRegId         string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`      // 회원등록ID
	MmbNtryTypCd     string         `json:"member_entry_type_code" gorm:"column:mmb_ntry_typ_cd"`     // 회원가입유형코드
	MmbStCd          string         `json:"member_state_code" gorm:"column:mmb_st_cd"`                // 회원상태코드
	MmbNo            string         `json:"member_number" gorm:"column:mmb_no"`                       // 회원번호
	Nick             string         `json:"nickname" gorm:"column:nick"`                              // 닉네임
	StMsg            string         `json:"state_message" gorm:"column:st_msg"`                       // 상태메시지
	KornNm           string         `json:"korean_name" gorm:"column:korn_nm"`                        // 한글성명
	EngNm            string         `json:"eng_name" gorm:"column:eng_nm"`                            // 영문성명
	DomfgrDvCd       string         `json:"domtfrgr_div_code" gorm:"column:domfgr_dv_cd"`             // 내외국인구분코드
	Birthdt          string         `json:"birthday" gorm:"column:birthdt"`                           // 생년월일
	GndrCd           string         `json:"gendr_code" gorm:"column:gndr_cd"`                         // 성별코드
	Eml              string         `json:"email" gorm:"column:eml"`                                  // 이메일
	LgnPwd           string         `json:"login_paswd" gorm:"column:lgn_pwd"`                        // 로그인비밀번호
	CphoneCntyNo     string         `json:"mphone_country_number" gorm:"column:cphone_cnty_no"`       // 휴대폰국가번호
	CphoneNo         string         `json:"mphone_number" gorm:"column:cphone_no"`                    // 휴대폰번호
	Ci               string         `json:"ci" gorm:"column:ci"`                                      // ci
	PinNo            string         `json:"pin_number" gorm:"column:pin_no"`                          // 핀번호
	MmbGrdCd         string         `json:"member_grade_code" gorm:"column:mmb_grd_cd"`               // 회원등급코드
	ProfNftCrdRegId  string         `json:"profle_nft_card_reg_id" gorm:"column:prof_nft_crd_reg_id"` // 프로필NFT카드등록ID
	ActInfoRlseYn    string         `json:"activity_info_release_fg" gorm:"column:act_info_rlse_yn"`  // 활동정보공개여부
	SysNotiNotcYn    string         `json:"system_notice_note_fg" gorm:"column:sys_noti_notc_yn"`     // 시스템공지알림여부
	StkNotcYn        string         `json:"stakg_note_fg" gorm:"column:stk_notc_yn"`                  // 스테이킹알림여부
	SmsCphoneCertDay time.Time      `json:"sms_mphone_certfc_day" gorm:"column:sms_cphone_cert_day"`  // SMS휴대폰인증일
	Ntrydt           time.Time      `json:"entrydate" gorm:"column:ntrydt"`                           // 가입일
	Wtddt            sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                              // 탈퇴일
	Inactdt          sql.NullTime   `json:"inatvtdt" gorm:"column:inactdt"`                           // 휴면일
	GoglOtimpRegYn   string         `json:"gogle_otp_reg_fg" gorm:"column:gogl_otimp_reg_yn"`         // 구글OTP등록여부
	GoglOtimpKy      string         `json:"gogle_otp_key" gorm:"column:gogl_otimp_ky"`                // 구글OTP키
	ChgGoglOtimpKy   string         `json:"chg_gogle_otp_key" gorm:"column:chg_gogl_otimp_ky"`        // 변경구글OTP키
	CphoneSefCertYn  string         `json:"mphone_self_certfc_fg" gorm:"column:cphone_sef_cert_yn"`   // 휴대폰본인인증여부
	CphoneSefCertdt  sql.NullTime   `json:"mphone_self_certfdate" gorm:"column:cphone_sef_certdt"`    // 휴대폰본인인증일
	LgnErrTcnt       int64          `json:"login_error_times_count" gorm:"column:lgn_err_tcnt"`       //로그인오류횟수
	Moddt            sql.NullTime   `json:"moddate" gorm:"column:moddt"`                              // 수정일
	Modifr           sql.NullString `json:"modusr" gorm:"column:modifr"`                              // 수정자
}

// LgnReq : MEM-05-003 ID/PWD 로그인 요청
type LgnReq struct {
	LgnId  string `json:"login_id" binding:"required"`    // 로그인ID
	LgnPwd string `json:"login_paswd" binding:"required"` // 로그인비밀번호
}

// LgnReply : MEM-05-003 ID/PWD 로그인 회신
type LgnReply struct {
	SessTkn        string `json:"session_token"`    // 세션토큰
	MmbNo          string `json:"member_number"`    // 회원번호
	GoglOtimpRegYn string `json:"gogle_otp_reg_fg"` // 구글OTP등록여부
}
