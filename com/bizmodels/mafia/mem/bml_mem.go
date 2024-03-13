package mem

import (
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// MmbStplListReply MEM-01-001 회원 약관 목록 조회
type MmbStplListReply struct {
	StplList []MmbStp `json:"stip_list"` //약관목록
}
type MmbStp struct {
	StplNo      string `json:"stip_number"`     //약관번호
	StplNm      string `json:"stip_name"`       //약관명
	MdtyYn      string `json:"mdtry_fg"`        //필수여부
	StplCd      string `json:"stip_code"`       //약관코드
	StplOffrCd  string `json:"stip_offer_code"` //약관제공코드
	StplCtt     string `json:"stip_contents"`   //약관내용
	StplFileUrl string `json:"stip_file_url"`   //약관파일URL
}

// SocCertReq MEM-02-001 소셜 인증 요청
type SocCertReq struct {
	MmbSocCertCd string    `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	SocCertCd    string    `json:"social_certfc_code" binding:"required"`        //소셜인증코드
	AgrmStplList []AgrmStp `json:"agree_stip_list" binding:"required"`           //동의약관목록
}
type SocCertReply struct {
	SessTkn      string `json:"session_token"`              //세션토큰
	MmbStCd      string `json:"member_state_code"`          //회원상태코드
	MmbNtryStMsg string `json:"member_entry_state_message"` //회원가입상태메시지
}

type AgrmStp struct {
	StplNo string `json:"stip_number" binding:"required"` //약관번호
}

// HttpReqNRes 소셜인증용 http request, response
type HttpReqNRes struct {
	Req *http.Request
	Res gin.ResponseWriter
}

// MmbStWithSocial 맴버 등록 및 로그인을 위한의 소셜정보와 상태코드
type MmbStWithSocial struct {
	MmbRegId     string    //회원등록ID
	MmbSocCertCd string    //회원소셜인증코드
	SocGearKy    string    //소셜연동키
	MmbStCd      string    //회원상태코드
	MmbNtryStMsg string    //회원상태메시지
	WithdrawalDt time.Time //회원탈퇴일
}

type MmbInfoNSocial struct {
	MmbRegId        string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`      //회원등록ID
	MmbNtryTypCd    string         `json:"member_entry_type_code" gorm:"column:mmb_ntry_typ_cd"`     //회원가입유형코드
	MmbStCd         string         `json:"member_state_code" gorm:"column:mmb_st_cd"`                //회원상태코드
	MmbNo           string         `json:"member_number" gorm:"column:mmb_no"`                       //회원번호
	Nick            string         `json:"nickname" gorm:"column:nick"`                              //닉네임
	StMsg           string         `json:"state_message" gorm:"column:st_msg"`                       //상태메시지
	KornNm          string         `json:"korean_name" gorm:"column:korn_nm"`                        //한글성명
	EngNm           string         `json:"eng_name" gorm:"column:eng_nm"`                            //영문성명
	Birthdt         string         `json:"birthday" gorm:"column:birthdt"`                           //생년월일
	GndrCd          string         `json:"gendr_code" gorm:"column:gndr_cd"`                         //성별코드
	Eml             string         `json:"email" gorm:"column:eml"`                                  //이메일
	CphoneCntyNo    string         `json:"mphone_country_number" gorm:"column:cphone_cnty_no"`       //휴대폰국가번호
	CphoneNo        string         `json:"mphone_number" gorm:"column:cphone_no"`                    //휴대폰번호
	Ci              string         `json:"ci" gorm:"column:ci"`                                      //ci
	PinNo           string         `json:"pin_number" gorm:"column:pin_no"`                          //핀번호
	MmbGrdCd        string         `json:"member_grade_code" gorm:"column:mmb_grd_cd"`               //회원등급코드
	ProfNftCrdRegId string         `json:"profle_nft_card_reg_id" gorm:"column:prof_nft_crd_reg_id"` //프로필NFT카드등록ID
	ActInfoRlseYn   string         `json:"activity_info_release_fg" gorm:"column:act_info_rlse_yn"`  //활동정보공개여부
	SysNotiNotcYn   string         `json:"system_notice_note_fg" gorm:"column:sys_noti_notc_yn"`     //시스템공지알림여부
	StkNotcYn       string         `json:"stakg_note_fg" gorm:"column:stk_notc_yn"`                  //스테이킹알림여부
	Ntrydt          time.Time      `json:"entrydate" gorm:"column:ntrydt"`                           //가입일
	Wtddt           sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                              //탈퇴일
	Inactdt         sql.NullTime   `json:"inatvtdt" gorm:"column:inactdt"`                           //휴면일
	GoglOtimpKy     string         `json:"gogle_otp_key" gorm:"column:gogl_otimp_ky"`                //구글OTP키
	ChgGoglOtimpKy  string         `json:"chg_gogle_otp_key" gorm:"column:chg_gogl_otimp_ky"`        //변경구글OTP키
	Moddt           sql.NullTime   `json:"moddate" gorm:"column:moddt"`                              //수정일
	Modifr          sql.NullString `json:"modusr" gorm:"column:modifr"`                              //수정자
	MmbSocCertCd    string         `json:"member_social_certfc_code" gorm:"column:mmb_soc_cert_cd"`  //회원소셜인증코드
	SocGearKy       string         `json:"social_prtl_key" gorm:"column:soc_gear_ky"`                //소셜연동키
	Regdt           time.Time      `json:"registdate" gorm:"column:regdt"`                           //등록일
}

// CncrnSphrSaveReq MEM-04-001 관심분야 저장 요청
type CncrnSphrSaveReq struct {
	CncrnSphrCds []CncrnSphrCd `json:"concern_sphere_list" binding:"required"` //관심분야코드목록
}
type CncrnSphrCd struct {
	CncrnSphrCd string `json:"concern_sphere_code" binding:"required"` //관심분야코드
}
type CncrnSphrSaveReply struct {
}

// NickSaveReq MEM-04-002 닉네임 저장 요청
type NickSaveReq struct {
	Nick  string `json:"nickname" binding:"required"`      //닉네임
	StMsg string `json:"state_message" binding:"required"` //상태메시지
}
type NickSaveReply struct {
}

// NickSaveReqV110 MEM-04-002 닉네임 저장 요청
type NickSaveReqV110 struct {
	Nick  string `json:"nickname" binding:"required"`      //닉네임
	StMsg string `json:"state_message" binding:"required"` //상태메시지
	Eml   string `json:"email" binding:"omitempty"`        //이메일
}
type NickSaveReplyV110 struct {
	SessTkn string `json:"session_token"` //세션토큰
	MmbNo   string `json:"member_number"` //회원번호
}

// Pin_NoSaveReq MEM-04-003 핀번호 저장 요청
type Pin_NoSaveReq struct {
	Pin_No     string `json:"pinnumber" binding:"required"`              //핀번호
	CnfmPin_No string `json:"confirmation_pinnumber" binding:"required"` //확인핀번호
}
type Pin_NoSaveReply struct {
	SessTkn string `json:"session_token"` //세션토큰
	MmbNo   string `json:"member_number"` //회원번호
}

// Pin_NoSaveReplyV110 MEM-04-003 핀번호 저장 요청
type Pin_NoSaveReplyV110 struct {
	SessTkn string `json:"session_token"` //세션토큰
}

// Pin_NoSaveReplyV120 MEM-04-003 핀번호 저장 요청
type Pin_NoSaveReplyV120 struct {
	MmbNo   string `json:"member_number"` //회원번호
	SessTkn string `json:"session_token"` //세션토큰
	PinTkn  string `json:"pin_token"`     //핀토큰
}

// Pin_NoSaveReqV200 MEM-04-003 핀번호 저장 요청
type Pin_NoSaveReqV200 struct {
	Pin_No     string   `json:"pinnumber" binding:"required"`              //핀번호
	CnfmPin_No string   `json:"confirmation_pinnumber" binding:"required"` //확인핀번호
	NtryCartNo []string `json:"entry_cartl_number" binding:"required"`     //가입카르텔번호
}

// GoglOtimpKyInqReq MEM-04-004 Google OTP 키 조회
type GoglOtimpKyInqReq struct {
}
type GoglOtimpKyInqReply struct {
	GoglOtimpKy string `json:"gogle_otp_key"` //구글OTP키
	MmbNo       string `json:"member_number"` //회원번호
}

// GoglOtimpCertReq MEM-04-005 Google OTP 키 조회
type GoglOtimpCertReq struct {
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` //구글OTP인증번호
}
type GoglOtimpCertReply struct {
}

// CphoneCertNoReq MEM-04-006	휴대폰SMS 인증번호 요청
type CphoneCertNoReq struct {
	CphoneNo string `json:"mphone_number" binding:"required"` //휴대폰번호
}
type CphoneCertNoReply struct {
	CertReqKy string `json:"certfc_request_key"` //인증요청키
}

// SmsReq sms api - request form
type SmsReq struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Message string `json:"message"`
}

// SmsRes sms api - response
type SmsRes struct {
	Success bool   `json:"success"`
	Code    string `json:"code"`
}
type SmsErrMsgs struct {
	Messages []string `json:"messages"`
}

// CphoneCertNoCnfmReq MEM-04-007	휴대폰SMS 인증번호 확인
type CphoneCertNoCnfmReq struct {
	CphoneNo  string `json:"mphone_number" binding:"required"`      //휴대폰번호
	CertReqKy string `json:"certfc_request_key" binding:"required"` //인증요청키
	CertNo    string `json:"certfc_number" binding:"required"`      //인증번호
}
type CphoneCertNoCnfmReply struct {
	SessTkn string `json:"session_token"` //세션토큰
}

// LgnSocCertReq MEM-05-001 로그인 소셜 인증 요청
type LgnSocCertReq struct {
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	SocCertCd    string `json:"social_certfc_code" binding:"required"`        //소셜인증코드
}
type LgnSocCertReply struct {
	SessTkn      string `json:"session_token"`              //세션토큰
	MmbStCd      string `json:"member_state_code"`          //회원상태코드
	MmbNtryStMsg string `json:"member_entry_state_message"` //회원가입상태메시지
}

// LgnPin_NoCnfmReq MEM-05-002 로그인 핀번호 확인 요청
type LgnPin_NoCnfmReq struct {
	Pin_No string `json:"pinnumber" binding:"required"` //핀번호
}
type LgnPin_NoCnfmReply struct {
	GoglOtimpRegYn string `json:"gogle_otp_reg_fg"` //구글OTP등록여부
	SessTkn        string `json:"session_token"`    //세션토큰
	MmbNo          string `json:"member_number"`    //회원번호
}
type LgnPin_NoCnfmReplyV110 struct {
	GoglOtimpRegYn string                           `json:"gogle_otp_reg_fg"` //구글OTP등록여부
	SessTkn        string                           `json:"session_token"`    //세션토큰
	MmbNo          string                           `json:"member_number"`    //회원번호
	UiSettpList    []UiSettpListForLgnPin_NoCnfmReq `json:"ui_settup_list"`   //UI설정정보
}
type LgnPin_NoCnfmReplyV120 struct {
	GoglOtimpRegYn string                           `json:"gogle_otp_reg_fg"` //구글OTP등록여부
	SessTkn        string                           `json:"session_token"`    //세션토큰
	PinTkn         string                           `json:"pin_token"`        //핀토큰
	MmbNo          string                           `json:"member_number"`    //회원번호
	UiSettpList    []UiSettpListForLgnPin_NoCnfmReq `json:"ui_settup_list"`   //UI설정정보
}
type UiSettpListForLgnPin_NoCnfmReq struct {
	UiDvCd    string `json:"ui_div_code"`    //UI구분코드
	UiSettpCd string `json:"ui_settup_code"` //UI설정코드
}

// LgnPinNoPinTknCnfmReq MEM-05-004 로그인 핀번호 핀토큰 확인 요청
type LgnPinNoPinTknCnfmReq struct {
	MmbNo          string `json:"member_number" binding:"required"`             //회원번호
	Pin_No         string `json:"pinnumber" binding:"required"`                 //핀번호
	PinTkn         string `json:"pin_token" binding:"required"`                 //핀토큰
	PinCertSessTkn string `json:"pin_certfc_session_token" binding:"omitempty"` //핀인증세션토큰
}
type LgnPinNoPinTknCnfmReply struct {
	GoglOtimpRegYn string                           `json:"gogle_otp_reg_fg"`                             //구글OTP등록여부
	SessTkn        string                           `json:"session_token"`                                //세션토큰
	MmbNo          string                           `json:"member_number"`                                //회원번호
	PinTkn         string                           `json:"pin_token"`                                    //핀토큰
	PinCertSessTkn string                           `json:"pin_certfc_session_token" binding:"omitempty"` //핀인증세션토큰
	UiSettpList    []UiSettpListForLgnPin_NoCnfmReq `json:"ui_settup_list"`                               //UI설정정보
}

// PinNoChgPinCertReq MEM-17-001 핀 번호 변경 핀 인증
type PinNoChgPinCertReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	Pin_No string `json:"pinnumber" binding:"required"`     //핀번호
}
type PinNoChgSocCertCertReply struct {
	SessTkn string `json:"session_token"` //세션토큰
}
type PinNoChgSocCertCertReplyV120 struct {
}

// PinNoChgSaveReq MEM-17-002 핀번호 변경 저장
type PinNoChgSaveReq struct {
	MmbNo         string `json:"member_number" binding:"required"`              //회원번호
	ChgPin_No     string `json:"chg_pinnumber" binding:"required"`              //변경핀번호
	ChgPin_NoCnfm string `json:"chg_pinnumber_confirmation" binding:"required"` //변경핀번호확인
}
type PinNoChgSaveReply struct {
	SessTkn string `json:"session_token"` //세션토큰
}
type PinNoChgSaveReplyV120 struct {
}

// GoglOtimpChgSocCertCnfmReq MEM-21-001 구글 OTP 변경 소셜 인증 확인
type GoglOtimpChgSocCertCnfmReq struct {
	MmbNo        string `json:"member_number" binding:"required"`             //회원번호
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	SocCertCd    string `json:"social_certfc_code" binding:"required"`        //소셜인증코드
}
type GoglOtimpChgSocCertCnfmReply struct {
	SessTkn string `json:"session_token"` //세션토큰
}
type GoglOtimpChgSocCertCnfmReplyV120 struct {
}

// GoglPtimpChgPinNoCnfmReq MEM-21-002 구글 OTP 변경 핀번호 확인
type GoglPtimpChgPinNoCnfmReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	Pin_No string `json:"pinnumber" binding:"required"`     //핀번호
}
type GoglPtimpChgPinNoCnfmReply struct {
}

// GoglOtimpChgKyInqReq MEM-21-003 Google OTP 변경 키 조회
type GoglOtimpChgKyInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type GoglOtimpChgKyInqReply struct {
	GoglOtimpKy string `json:"gogle_otp_key"` //구글OTP키
	MmbNo       string `json:"member_number"` //회원번호
}

// GoglOtimpChgCertReq MEM-21-004 Google OTP 변경
type GoglOtimpChgCertReq struct {
	MmbNo           string `json:"member_number" binding:"required"`           //회원번호
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` //구글OTP인증번호
}
type GoglOtimpChgCertReply struct {
}

// PinNoLostRegSocCertReq MEM-22-001 핀 번호 분실 등록 소셜 인증
type PinNoLostRegSocCertReq struct {
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	SocCertCd    string `json:"social_certfc_code" binding:"required"`        //소셜인증코드
}
type PinNoLostRegSocCertReply struct {
	SessTkn string `json:"session_token"` //세션토큰
}

// PinNoLostRegGoglOtimpCertReq MEM-22-002 핀 번호 분실 등록 구글 OTP 인증
type PinNoLostRegGoglOtimpCertReq struct {
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` //구글OTP인증번호
}
type PinNoLostRegGoglOtimpCertReply struct {
	SessTkn string `json:"session_token"` //세션토큰
}

// PinNoLostSaveReq MEM-22-003 핀번호 분실 저장
type PinNoLostSaveReq struct {
	CphoneNo   string `json:"mphone_number" binding:"required"`          //휴대폰번호
	CertReqKy  string `json:"certfc_request_key" binding:"required"`     //인증요청키
	CertNo     string `json:"certfc_number" binding:"required"`          //인증번호
	Pin_No     string `json:"pinnumber" binding:"required"`              //핀번호
	CnfmPin_No string `json:"confirmation_pinnumber" binding:"required"` //확인핀번호
}
type PinNoLostSaveReply struct {
	GoglOtimpRegYn string `json:"gogle_otp_reg_fg"` //구글OTP등록여부
	SessTkn        string `json:"session_token"`    //세션토큰
	MmbNo          string `json:"member_number"`    //회원번호
}
type PinNoLostSaveReplyV120 struct {
	GoglOtimpRegYn string `json:"gogle_otp_reg_fg"` //구글OTP등록여부
	MmbNo          string `json:"member_number"`    //회원번호
}

// PinNoLostCphoneCertNoReq MEM-22-004	핀번호 분실 휴대폰 인증번호 요청
type PinNoLostCphoneCertNoReq struct {
	CphoneNo string `json:"mphone_number" binding:"required"` //휴대폰번호
}
type PinNoLostCphoneCertNoReply struct {
	CertReqKy string `json:"certfc_request_key"` //인증요청키
}

// MmbShtplDtlsListInqReq MEM-28-003 회원 숏플 상세목록 조회
type MmbShtplDtlsListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`   //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`    //카르텔번호
	BltnNo     string `json:"bulletin_number" binding:"required"` //게시번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`      //페이지당출력레코드수
}
type MmbShtplDtlsListInqReply = bmlmafiacart.ShtplBltnAtclListInqReply
type MmbShtplDtlsListInqReplyV110 = bmlmafiacart.ShtplBltnAtclListInqReplyV110

//////////////////////////// V3 ///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// SocCertReqV200 MEM-02-001 소셜 인증 요청
type SocCertReqV200 struct {
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	SocCertCd    string `json:"social_certfc_code" binding:"required"`        //소셜인증코드
}

// NickSaveReqV200 MEM-04-002 닉네임 저장 요청
type NickSaveReqV200 struct {
	Nick         string    `json:"nickname" binding:"required"`        //닉네임
	StMsg        string    `json:"state_message" binding:"required"`   //상태메시지
	Eml          string    `json:"email" binding:"omitempty"`          //이메일
	AgrmStplList []AgrmStp `json:"agree_stip_list" binding:"required"` //동의약관목록
}
