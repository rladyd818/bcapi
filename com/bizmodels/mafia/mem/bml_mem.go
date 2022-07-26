package mem

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

// MembersTipListReply MEM-01-001 회원 약관 목록 조회
type MembersTipListReply struct {
	StplList []MembersTip `json:"stip_list"` //약관목록
}
type MembersTip struct {
	StplNo      string `json:"stip_number"`     //약관번호
	StplNm      string `json:"stip_name"`       //약관명
	MdtyYn      string `json:"mdtry_fg"`        //필수여부
	StplOffrCd  string `json:"stip_offer_code"` //약관제공코드
	StplCtt     string `json:"stip_contents"`   //약관내용
	StplFileUrl string `json:"stip_file_url"`   //약관파일URL
}

// SocialCertfcReq MEM-02-001 소셜 인증 요청
type SocialCertfcReq struct {
	MmbSocCertCd     string `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	SocCertCd        string `json:"social_certfc_code" binding:"required"`        //소셜인증코드
	SocCertStateInfo string `json:"social_certfc_state_info" binding:"required"`  //state
	SocialUserID     string `json:"social_user_id"`
	SocialUserEmail  string `json:"social_user_eml"`
	SocialAcsTkn     string `json:"social_acs_tkn"`
	SocialPrvd       string `json:"social_prvd"`
	SocialFake       string `json:"social_fake"`
}
type SocialCertfcReply struct {
	SessTkn      string `json:"session_token"`              //세션토큰
	MmbStCd      string `json:"member_state_code"`          //회원상태코드
	MmbNtryStMsg string `json:"member_entry_state_message"` //회원가입상태메시지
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
	MmbRegId         string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`      //회원등록ID
	MmbStCd          string         `json:"member_state_code" gorm:"column:mmb_st_cd"`                //회원상태코드
	MmbNo            string         `json:"member_number" gorm:"column:mmb_no"`                       //회원번호
	Nick             string         `json:"nickname" gorm:"column:nick"`                              //닉네임
	StMsg            string         `json:"state_message" gorm:"column:st_msg"`                       //상태메시지
	KornNm           string         `json:"korean_name" gorm:"column:korn_nm"`                        //한글성명
	EngNm            string         `json:"eng_name" gorm:"column:eng_nm"`                            //영문성명
	Birthdt          string         `json:"birthday" gorm:"column:birthdt"`                           //생년월일
	GndrCd           string         `json:"gendr_code" gorm:"column:gndr_cd"`                         //성별코드
	Eml              string         `json:"email" gorm:"column:eml"`                                  //이메일
	CphoneCntyNo     string         `json:"mphone_country_number" gorm:"column:cphone_cnty_no"`       //휴대폰국가번호
	CphoneNo         string         `json:"mphone_number" gorm:"column:cphone_no"`                    //휴대폰번호
	Ci               string         `json:"ci" gorm:"column:ci"`                                      //ci
	PinNo            string         `json:"pin_number" gorm:"column:pin_no"`                          //핀번호
	MmbGrdCd         string         `json:"member_grade_code" gorm:"column:mmb_grd_cd"`               //회원등급코드
	ProfNftCrdRegId  string         `json:"profle_nft_card_reg_id" gorm:"column:prof_nft_crd_reg_id"` //프로필NFT카드등록ID
	ActInfoRlseYn    string         `json:"activity_info_release_fg" gorm:"column:act_info_rlse_yn"`  //활동정보공개여부
	SysNotiNotcYn    string         `json:"system_notice_note_fg" gorm:"column:sys_noti_notc_yn"`     //시스템공지알림여부
	StkNotcYn        string         `json:"stakg_note_fg" gorm:"column:stk_notc_yn"`                  //스테이킹알림여부
	CartComentNotcYn string         `json:"cartl_comment_note_fg" gorm:"column:cart_coment_notc_yn"`  //카르텔댓글알림여부
	Ntrydt           time.Time      `json:"entrydate" gorm:"column:ntrydt"`                           //가입일
	Wtddt            time.Time      `json:"withddt" gorm:"column:wtddt"`                              //탈퇴일
	Inactdt          time.Time      `json:"inatvtdt" gorm:"column:inactdt"`                           //휴면일
	Moddt            sql.NullTime   `json:"moddate" gorm:"column:moddt"`                              //수정일
	Modifr           sql.NullString `json:"modusr" gorm:"column:modifr"`                              //수정자
	MmbSocCertCd     string         `json:"member_social_certfc_code" gorm:"column:mmb_soc_cert_cd"`  //회원소셜인증코드
	SocGearKy        string         `json:"social_prtl_key" gorm:"column:soc_gear_ky"`                //소셜연동키
	Regdt            time.Time      `json:"registdate" gorm:"column:regdt"`                           //등록일
	CartNotiNotcYn   string         `json:"cartl_notice_note_fg" gorm:"column:cart_noti_notc_yn"`     //카르텔공지알림여부
}

// SmsSelfCertfcInfoReq MEM-03-001 SMS 본인인증 정보 요청
type SmsSelfCertfcInfoReq struct {
}
type SmsSelfCertfcInfoReply struct {
	SmsCertfcRequestKey string `json:"certfc_request_key"` // sms 인증 요청키
}

// SmsSelfCertfcResultConfirmationReq MEM-03-003 SMS 본인인증 결과 확인 요청
type SmsSelfCertfcResultConfirmationReq struct {
	SmsCertfcRequestKey    string `json:"certfc_request_key"`         // sms 인증 요청키
	SmsSelfCertfcResultKey string `json:"sms_self_certfc_result_key"` // sms 본인인증 결과키
	AgreeStipList          []struct {
		StplNo string `json:"stip_number"` //약관번호
	} `json:"agree_stip_list"`
}
type SmsSelfCertfcResultConfirmationReply struct {
	SessTkn string `json:"session_token"` //세션토큰
}

// CncrnSphrSaveReq MEM-04-001 관심분야 저장 요청
type CncrnSphrSaveReq struct {
	MmbNo        string        `json:"member_number"`                          //회원번호
	CncrnSphrCds []CncrnSphrCd `json:"concern_sphere_list" binding:"required"` //관심분야코드목록
}
type CncrnSphrCd struct {
	CncrnSphrCd string `json:"concern_sphere_code" binding:"required"` //관심분야코드
}
type CncrnSphrSaveReply struct {
}

// NicknameSaveReq MEM-04-002 닉네임 저장 요청
type NicknameSaveReq struct {
	MmbNo string `json:"member_number"`               //회원번호
	Nick  string `json:"nickname" binding:"required"` //닉네임
}
type NicknameSaveReply struct {
}

// PinNumberSaveReq MEM-04-003 핀번호 저장 요청
type PinNumberSaveReq struct {
	Pin_No     int64 `json:"pinnumber" binding:"required"`              //핀번호
	CnfmPin_No int64 `json:"confirmation_pinnumber" binding:"required"` //확인핀번호
}
type PinNumberSaveReply struct {
	SessTkn string `json:"session_token"` //세션토큰
	MmbNo   string `json:"member_number"` //회원번호
}

// LoginSocialCertfcReq MEM-05-001 로그인 소셜 인증 요청
type LoginSocialCertfcReq = SocialCertfcReq
type LoginSocialCertfcReply struct {
	SessTkn      string `json:"session_token"`              //세션토큰
	MmbStCd      string `json:"member_state_code"`          //회원상태코드
	MmbNtryStMsg string `json:"member_entry_state_message"` //회원가입상태메시지
}

// LoginPinNumberConfirmationReq MEM-05-002 로그인 핀번호 확인 요청
type LoginPinNumberConfirmationReq struct {
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	KkoCertCd    string `json:"kako_certfc_code" binding:"required"`          //카카오인증코드
	Pin_No       int64  `json:"pinnumber" binding:"required"`                 //핀번호
}
type LoginPinNumberConfirmationReply struct {
	SessTkn      string `json:"session_token"`              //세션토큰
	MmbStCd      string `json:"member_state_code"`          //회원상태코드
	MmbNtryStMsg string `json:"member_entry_state_message"` //회원가입상태메시지

}

// ProviderIndex : 인증 공급자
// TODO : 인증 개발용 더미. 삭제 예정
type ProviderIndex struct {
	Providers    []string
	ProvidersMap map[string]string
}

type HttpReqNRes struct {
	Req *http.Request
	Res gin.ResponseWriter
}
