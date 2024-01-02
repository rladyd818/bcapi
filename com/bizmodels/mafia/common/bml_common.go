package common

import (
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"time"

	bmlcommon "bcapi/com/bizmodels/common"

	"github.com/gin-gonic/gin"
)

// TestAppSessTknReqInfo : 테스트용 앱세션토큰 요청 정보
type TestAppSessTknReqInfo struct {
	MmbRegId     string `json:"member_reg_id" binding:"required"`             // 회원등록ID
	CntnDvCd     string `json:"conn_div_code" binding:"required"`             // 접속구분코드
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"required"` // 회원소셜인증코드
	Udid         string `json:"uniq_device_id" binding:"required"`            // UDID
	MbleOsCd     string `json:"mobile_opsys_code" binding:"required"`         // 모바일OS코드
	OsVer        string `json:"opsys_version" binding:"omitempty"`            // OS버전
	PushId       string `json:"push_id" binding:"required"`                   // PUSHID
	AppVer       string `json:"app_version" binding:"required"`               // 앱버전
	CntnIp       string `json:"conn_ip" binding:"omitempty"`                  // 접속IP
}

// AppSessTknReqInfo : 앱세션토큰 요청 정보
type AppSessTknReqInfo struct {
	CntnDvCd string `json:"conn_div_code" binding:"required"`      // 접속구분코드
	Udid     string `json:"uniq_device_id" binding:"required"`     // UDID
	MbleOsCd string `json:"mobile_opsys_code" binding:"omitempty"` // 모바일OS코드
	OsVer    string `json:"opsys_version" binding:"omitempty"`     // OS버전
	PushId   string `json:"push_id" binding:"omitempty"`           // PUSHID
	AppVer   string `json:"app_version" binding:"required"`        // 앱버전
	CntnIp   string `json:"conn_ip" binding:"omitempty"`           // 접속IP
}

// AppSessTknReplyInfo : 앱세션토큰 회신 정보
type AppSessTknReplyInfo struct {
	SessTkn       string `json:"session_token"`        // 세션토큰
	AppExecCd     string `json:"app_execu_code"`       // 앱실행코드
	UpdateCd      string `json:"update_code"`          // 업데이트코드
	LnkCd         string `json:"lnk_code"`             // 링크코드
	LnkScrnCd     string `json:"lnk_screen_code"`      // 링크화면코드
	NotcCtt       string `json:"note_contents"`        // 알림내용
	LnkUrl        string `json:"lnk_url"`              // 링크URL
	MainLnkScrnCd string `json:"main_lnk_screen_code"` // 메인링크화면코드
}

// RedisTokenInfo : Redis 저장용 키
type RedisTokenInfo struct {
	TokenInfo           string `json:"key"`                    // 토큰정보
	RsaPrivateKey       string `json:"rsapkey"`                // RSA 개인키
	RsaPublicKey        string `json:"rsapubkey"`              // RSA 공개키
	AppRsaPublicKey     string `json:"apprsapubkey"`           // 앱 RSA 공개키
	SessionAesKey       string `json:"aeskey"`                 // AES 대칭키
	CurCntnHr           string `json:"current_conn_hour"`      // 현재접속시간
	TokenExpireDateTime string `json:"token_expire_date_time"` // 토큰만료시간
}

// WebAppTokenInfo : 토큰 정보
// 토큰 구성 : 토큰타입코드[0]+접속구분코드[1]+회원소셜인증코드[2]+회원번호[3]+회원등록ID[4]+회원접속IP[5]+앱UDID[6]+timestamp[7]
// 토큰타입 : Public(B),Private(P),Security(S)
// 접속구분코드 : CM00500001	APP, CM00500002	Web, CM00500003	Mobile Web
// 회원소셜인증코드 :
// 회원번호 :
// 회원등록ID :
// 회원상태코드 : 미인증(STNC,MB00700001),가입완료(STCC, MB00700002),회원탈퇴(STMR, MB00700003),휴면회원(STIM, MB00700004),정지회원(STSM, MB00700005
// 회원접속IP :
// 앱UDID :
// timestamp : application system datetime
type WebAppTokenInfo struct {
	TokenType         string        // 토큰타입
	TokenCntnDvCd     string        // 접속구분코드
	TokenMmbSocCertCd string        // 회원소셜인증코드
	TokenMmbNo        string        // 회원번호
	TokenMmbRegID     string        // 회원등록ID
	TokenMmbStCd      string        // 회원상태코드
	TokenMmbCntnIP    string        // 회원접속IP
	TokenUDID         string        // 앱UDID
	TokenMbleOsCd     string        // 모바일OS코드
	TokenCphoneNo     string        // 휴대폰번호
	TokenTimeStamp    string        // timestamp
	TokenTimeGap      time.Duration // time gap
}

// PinTknInfo 핀토큰
type PinTknInfo struct {
	MmbRegId  string `json:"member_reg_id"` // 회원등록id
	SessTkn   string `json:"session_token"` // 세션토큰
	TimeStamp string `json:"timestamp"`     // timestamp
}

// MakePinTknParam 핀토큰 생성 요청 파라미터
type MakePinTknParam struct {
	MmbNo    string `json:"member_number"` // 회원번호
	MmbRegId string `json:"member_reg_id"` // 회원등록id
	SessTkn  string `json:"session_token"` // 세션토큰
}

// MakePinTknRtn 핀토큰 생성 반환정보
type MakePinTknRtn struct {
	MmbInfo dbmlmafiamem.MmbInfo
	PinTkn  string `json:"pin_token"` // 핀토큰
}

// PinCertSessTknInfo 핀인증세션토큰
type PinCertSessTknInfo struct {
	MmbRegId  string `json:"member_reg_id"`     // 회원등록id
	PinTkn    string `json:"pin_token"`         // 핀토큰
	ErrTcnt   int64  `json:"error_times_count"` // 오류횟수
	TimeStamp string `json:"timestamp"`         // timestamp
}

// MakePinCertSessTknParam 핀인증세션토큰 생성 요청 파라미터
type MakePinCertSessTknParam struct {
	MmbNo    string `json:"member_number"`     // 회원번호
	MmbRegId string `json:"member_reg_id"`     // 회원등록id
	PinTkn   string `json:"pin_token"`         // 핀토큰
	ErrTcnt  int64  `json:"error_times_count"` // 오류횟수
}

// MakePinCertSessTknRtn 핀인증세션토큰 생성 반환정보
type MakePinCertSessTknRtn struct {
	MmbInfo        dbmlmafiamem.MmbInfo
	PinCertSessTkn string `json:"pin_certfc_session_token" binding:"omitempty"` // 핀인증세션토큰
}

// 삭제 예정
type GetAndCheckWebAppTokenInfo struct {
	TokenInfo  WebAppTokenInfo
	TokenCheck bool  // 토큰 체크 결과
	ResultH    gin.H // 결과
}

// MmbGrdCd : 회원정보, 회원가입카르텔 테이블의 회원등급코드
type MmbGrdCd struct {
	MmbGrdCd     string `json:"member_grade_code" gorm:"column:mmb_grd_cd"`            // 회원등급코드
	CartMmbGrdCd string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` // 카르텔회원등급코드
}

// ApndFileRegUrlReqInfo : 첨부파일등록URL요청정보
type ApndFileRegUrlReqInfo struct {
	MmbNo        string `json:"member_number" binding:"required"`            // 회원번호
	FileUpldCd   string `json:"file_upload_code" binding:"required"`         // 파일업로드코드
	ApndFileDvCd string `json:"appendix_file_div_code" binding:"required"`   // 첨부파일구분코드
	RandChrNum   string `json:"random_character_numeral" binding:"required"` // 무작위문자숫자10
	ApndFileNm   string `json:"appendix_file_name" binding:"required"`       // 첨부파일명
}

// ApndFileRegUrlReplyInfo : 첨부파일등록URL회신정보
type ApndFileRegUrlReplyInfo struct {
	FileUrl string `json:"file_url"` // 파일URL
}

// 트랜잭션전송수수료조회 요청
type TrsnTrmsCommInq struct {
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"`    // 블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`        // 코인토큰코드
	RcvWltAddr string `json:"receive_wallet_address" binding:"required"` // 입금지갑주소
}

// 트랜잭션전송수수료조회 응답
type TrsnTrmsCommInqReply struct {
	TrmsComm string `json:"tranmsn_commis"` // 전송수수료
}

// MmbInfoReq :  회원 정보 요청
type MmbInfoReq struct {
	MmbNo    string `json:"member_number" binding:"required"`         // 회원번호
	InqMmbNo string `json:"inquiry_member_number" binding:"required"` // 조회회원번호
	CartNo   string `json:"cartl_number" binding:"omitempty"`         // 카르텔번호

}

// 회원정보회신 - 기본정보
type MmbBasicInfo struct {
	MmbNo         string `json:"member_number" gorm:"column:mmb_no"`                 // 회원번호
	ProfNftCrdImg string `json:"profle_nft_card_img" gorm:"column:img_logic_path"`   // 프로필NFT카드이미지
	Nick          string `json:"nickname" gorm:"column:nick"`                        // 닉네임
	StMsg         string `json:"state_message" gorm:"column:st_msg"`                 // 상태메시지
	VstCnt        int64  `json:"visitor_count" gorm:"column:vist_tcnt"`              // 방문자수
	WrtgAtclCnt   int64  `json:"writing_articles_count" gorm:"column:cart_post_cnt"` // 작성글수
	MmbFrndYn     string `json:"member_friend_fg"`                                   // 회원친구여부
	BlkMmbYn      string `json:"blok_member_fg"`                                     // 차단회원여부
	SelfYn        string `json:"self_fg"`                                            // 본인여부
}

// 회원정보회신 - 관심분야목록
type CncrnSphrList struct {
	CncrnSphrCd     string `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"` // 관심분야코드
	CncrnSphrNm     string `json:"concern_sphere_name" gorm:"column:com_cd_nm"`     // 관심분야명
	CncrnSphrImgUrl string `json:"concern_sphere_img_url" gorm:"column:img_url"`    // 관심분야이미지url
}

// MmbInfoReply : 회원정보회신
type MmbInfoReply struct {
	MmbBasicInfo  MmbBasicInfo
	CncrnSphrList []CncrnSphrList `json:"concern_sphere_list"` // 관심분야목록
}

// MmbNtryCartListReq : 회원가입카르텔목록요청
type MmbNtryCartListReq struct {
	MmbNo      string `json:"member_number" binding:"required"`         // 회원번호
	InqMmbNo   string `json:"inquiry_member_number" binding:"required"` // 조회회원번호
	PageNo     int64  `json:"page_number" binding:"required"`           // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`            // 페이지당출력레코드수
}

// 회원가입카르텔목록회신 : 카르텔검색결과
type CartSrchRslt struct {
	CartNo     string `json:"cartl_number" gorm:"column:cart_no"`         // 카르텔번호
	CartNm     string `json:"cartl_name" gorm:"column:cart_nm"`           // 카르텔명
	CartImgUrl string `json:"cartl_img_url" gorm:"column:img_logic_path"` // 카르텔이미지URL
}

// MmbNtryCartListReply : 회원가입카르텔목록회신
type MmbNtryCartListReply struct {
	CartSrchRslt []CartSrchRslt         `json:"cartl_search_result"` // 카르텔검색결과
	PageInfo     bmlcommon.PageDtlsInfo `json:"page_info"`           // 페이지정보
}

// FrndAddInfoReq : 친구추가정보요청
type FrndAddInfoReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        // 회원번호
	FrndMmbNo string `json:"friend_member_number" binding:"required"` // 친구회원번호
	NotcYn    string `json:"note_fg" binding:"required"`              // 알림여부
}

// FrndDelInfoReq : 친구삭제정보요청
type FrndDelInfoReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        // 회원번호
	FrndMmbNo string `json:"friend_member_number" binding:"required"` // 친구회원번호
}

// MmbBlkInfoReq : 회원차단정보요청
type MmbBlkInfoReq struct {
	MmbNo    string `json:"member_number" binding:"required"`      // 회원번호
	BlkMmbNo string `json:"blok_member_number" binding:"required"` // 차단회원번호
}

// FrndNpotNotcReq : 친구새글알림요청
type FrndNpotNotcReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        // 회원번호
	FrndMmbNo string `json:"friend_member_number" binding:"required"` // 친구회원번호
	NotcYn    string `json:"note_fg" binding:"required"`              // 알림여부
}

// PushMsgAL00100001 : 마피아 공지 알림
type PushMsgAL00100001 struct {
	NotcTitle string `json:"note_title"`    // 알림제목
	NotcCtt   string `json:"note_contents"` // 알림내용
	NotiNo    string `json:"notice_number"` // 공지번호
}

// PushMsgDataAL00100001 : 마피아 공지 알림 메시지 데이터
type PushMsgDataAL00100001 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	NotiNo    string `json:"notice_number"`   // 공지번호
}

// PushMsgAL00100002 : 친구 알림
type PushMsgAL00100002 struct {
	FrndNick      string `json:"friend_nickname"`        // 친구닉네임
	CartNm        string `json:"cartl_name"`             // 카르텔명
	BrdNm         string `json:"board_name"`             // 게시판명
	BltnatclTitle string `json:"bulletinarticles_title"` // 게시글제목
	CartNo        string `json:"cartl_number"`           // 카르텔번호
	BrdNo         string `json:"board_number"`           // 게시판번호
	BrdTypCd      string `json:"board_type_code"`        // 게시판유형코드
	BltnNo        string `json:"bulletin_number"`        // 게시번호
}

// PushMsgDataAL00100002 : 친구 알림 메시지 데이터
type PushMsgDataAL00100002 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
	BrdNo     string `json:"board_number"`    // 게시판번호
	BrdTypCd  string `json:"board_type_code"` // 게시판유형코드
	BltnNo    string `json:"bulletin_number"` // 게시번호
}

// PushMsgAL00100003 : 마피아 스테이킹 보상 지급 알림
type PushMsgAL00100003 struct {
	RwrdQnt string `json:"reward_quantity"` // 보상수량
}

// PushMsgDataAL00100003 : 마피아 스테이킹 보상 지급 알림 메시지 데이터
type PushMsgDataAL00100003 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
}

// PushMsgAL00100004 : 카르텔 회원 초대 알림
type PushMsgAL00100004 struct {
	CartNo      string `json:"cartl_number"`               // 카르텔번호
	CartNm      string `json:"cartl_name"`                 // 카르텔명
	IvtnMmbNick string `json:"invitation_member_nickname"` // 초대회원닉네임
}

// PushMsgDataAL00100004 : 카르텔 회원 초대 알림 메시지 데이터
type PushMsgDataAL00100004 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
}

// PushMsgAL00100005 : 카르텔 회원 가입 승인 알림
type PushMsgAL00100005 struct {
	CartNo string `json:"cartl_number"` // 카르텔번호
	CartNm string `json:"cartl_name"`   // 카르텔명
}

// PushMsgDataAL00100005 : 카르텔 회원 가입 승인 알림 메시지 데이터
type PushMsgDataAL00100005 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
}

// PushMsgAL00100006 : 카르텔 공지 알림
type PushMsgAL00100006 struct {
	CartNm    string `json:"cartl_name"`      // 카르텔명
	NotiTitle string `json:"notice_title"`    // 공지제목
	Regdt     string `json:"registdate"`      // 등록일
	CartNo    string `json:"cartl_number"`    // 카르텔번호
	BrdNo     string `json:"board_number"`    // 게시판번호
	BrdTypCd  string `json:"board_type_code"` // 게시판유형코드
	BltnNo    string `json:"bulletin_number"` // 게시번호
}

// PushMsgDataAL00100006 : 카르텔 공지 알림 메시지 데이터
type PushMsgDataAL00100006 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
	BrdNo     string `json:"board_number"`    // 게시판번호
	BrdTypCd  string `json:"board_type_code"` // 게시판유형코드
	BltnNo    string `json:"bulletin_number"` // 게시번호
}

// PushMsgAL00100007 : 카르텔 게시글 댓글 알림
type PushMsgAL00100007 struct {
	CartNm        string `json:"cartl_name"`             // 카르텔명
	BrdNm         string `json:"board_name"`             // 게시판명
	BltnatclTitle string `json:"bulletinarticles_title"` // 게시글제목
	WrtrNick      string `json:"writer_nickname"`        // 작성자닉네임
	CartNo        string `json:"cartl_number"`           // 카르텔번호
	BrdNo         string `json:"board_number"`           // 게시판번호
	BrdTypCd      string `json:"board_type_code"`        // 게시판유형코드
	BltnNo        string `json:"bulletin_number"`        // 게시번호
}

// PushMsgDataAL00100007 : 카르텔 게시글 댓글 알림 메시지 데이터
type PushMsgDataAL00100007 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
	BrdNo     string `json:"board_number"`    // 게시판번호
	BrdTypCd  string `json:"board_type_code"` // 게시판유형코드
	BltnNo    string `json:"bulletin_number"` // 게시번호
}

// PushMsgAL00100008 : 카르텔 게시글 감정 표현 알림
type PushMsgAL00100008 struct {
	CartNm        string `json:"cartl_name"`             // 카르텔명
	BrdNm         string `json:"board_name"`             // 게시판명
	BltnatclTitle string `json:"bulletinarticles_title"` // 게시글제목
	WrtrNick      string `json:"writer_nickname"`        // 작성자닉네임
	CartNo        string `json:"cartl_number"`           // 카르텔번호
	BrdNo         string `json:"board_number"`           // 게시판번호
	BrdTypCd      string `json:"board_type_code"`        // 게시판유형코드
	BltnNo        string `json:"bulletin_number"`        // 게시번호
}

// PushMsgDataAL00100008 : 카르텔 게시글 감정 표현 알림 메시지 데이터
type PushMsgDataAL00100008 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
	BrdNo     string `json:"board_number"`    // 게시판번호
	BrdTypCd  string `json:"board_type_code"` // 게시판유형코드
	BltnNo    string `json:"bulletin_number"` // 게시번호
}

// PushMsgAL00100009 : 카르텔 회원 정지 알림
type PushMsgAL00100009 struct {
	CartNo     string `json:"cartl_number"`   // 카르텔번호
	CartNm     string `json:"cartl_name"`     // 카르텔명
	Nick       string `json:"nickname"`       // 닉네임
	StopDayCnt string `json:"stop_day_count"` // 정지일수
}

// PushMsgDataAL00100009 : 카르텔 회원 정지 알림 메시지 데이터
type PushMsgDataAL00100009 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
}

// PushMsgAL00100010 : 카르텔 권한 변경 알림
type PushMsgAL00100010 struct {
	CartNo    string `json:"cartl_number"`          // 카르텔번호
	CartNm    string `json:"cartl_name"`            // 카르텔명
	Nick      string `json:"nickname"`              // 닉네임
	BefAuthNm string `json:"before_authority_name"` // 전권한명
	AfAuthNm  string `json:"after_authority_name"`  // 후권한명
}

// PushMsgDataAL00100010 : 카르텔 권한 변경 알림 메시지 데이터
type PushMsgDataAL00100010 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
}

// PushMsgAL00100011 : 카르텔 개설 신청 결과 알림
type PushMsgAL00100011 struct {
	CartNo  string `json:"cartl_number"`                               // 카르텔번호
	Nick    string `json:"nickname" gorm:"column:nick"`                // 닉네임
	CartNm  string `json:"cartl_name" gorm:"column:cart_nm"`           // 카르텔명
	ReqStNm string `json:"request_state_name" gorm:"column:req_st_nm"` // 요청상태명
}

// PushMsgDataAL00100011 : 카르텔 개설 신청 결과 알림 메시지 데이터
type PushMsgDataAL00100011 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
}

// PushMsgAL00100012 : 후원 알림
type PushMsgAL00100012 struct {
	CartNo   string `json:"cartl_number"`  // 카르텔번호
	SposPint string `json:"spnsh_point"`   // 후원포인트
	SposMsg  string `json:"spnsh_message"` // 후원메시지
}

// PushMsgDataAL00100012 : 후원 알림 메시지 데이터
type PushMsgDataAL00100012 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
}

// PushMsgAL00100013 : 런치패드 판매 시작 알림
type PushMsgAL00100013 struct {
	NftSaleNm string `json:"nft_sl_name"` //NFT판매명
}

// PushMsgDataAL00100013 : 런치패드 판매 시작 알림
type PushMsgDataAL00100013 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
}

// PushMsgAL00100014 : 런치패드 판매 종료 알림
type PushMsgAL00100014 struct {
	NftSaleNm string `json:"nft_sl_name"` //NFT판매명
}

// PushMsgDataAL00100014 : 런치패드 판매 종료 알림
type PushMsgDataAL00100014 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
}

// PushMsgAL00100015 : 런치패드 판매 예정 알림
type PushMsgAL00100015 struct {
	NftSaleNm string `json:"nft_sl_name"` //NFT판매명
	SaleStrdt string `json:"sl_startdt"`  //판매시작일
}

// PushMsgDataAL00100015 : 런치패드 판매 예정 알림
type PushMsgDataAL00100015 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
}

// PushMsgAL00100016 : 카르텔 투표 진행(신규) 상태 변경
type PushMsgAL00100016 struct {
	CartNm   string `json:"cartl_name"`        //카르텔명
	CartNo   string `json:"cartl_number"`      //카르텔번호
	VotTitle string `json:"vote_title"`        //투표제목
	VotBrdNo string `json:"vote_board_number"` //투표게시판번호
	VotNo    string `json:"vote_number"`       //투표번호
}

// PushMsgDataAL00100016 : 카르텔 투표 진행(신규) 상태 변경
type PushMsgDataAL00100016 struct {
	NotcTypCd string `json:"note_type_code"`    // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"`   // 링크화면코드
	CartNo    string `json:"cartl_number"`      //카르텔번호
	VotBrdNo  string `json:"vote_board_number"` //투표게시판번호
	VotNo     string `json:"vote_number"`       //투표번호
}

// PushMsgAL00100017 : 참여한 카르텔 투표 종료 상태 변경
type PushMsgAL00100017 struct {
	CartNm   string `json:"cartl_name"`        //카르텔명
	CartNo   string `json:"cartl_number"`      //카르텔번호
	VotTitle string `json:"vote_title"`        //투표제목
	VotBrdNo string `json:"vote_board_number"` //투표게시판번호
	VotNo    string `json:"vote_number"`       //투표번호
}

// PushMsgDataAL00100017 : 참여한 카르텔 투표 종료 상태 변경
type PushMsgDataAL00100017 struct {
	NotcTypCd string `json:"note_type_code"`    // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"`   // 링크화면코드
	CartNo    string `json:"cartl_number"`      //카르텔번호
	VotBrdNo  string `json:"vote_board_number"` //투표게시판번호
	VotNo     string `json:"vote_number"`       //투표번호
}

// MsgTrmsList : 메시지 전송 목록
type MsgTrmsList struct {
	MsgTrmsInfo []MsgTrmsInfo `json:"message_tranmsn_info"` // 메시지전송정보
}

// MsgTrmsInfo : 메시지 전송 정보
type MsgTrmsInfo struct {
	MmbRegId     string `json:"member_reg_id" gorm:"column:mmb_reg_id"`              // 회원등록ID
	SndgMmbRegId string `json:"sending_member_reg_id" gorm:"column:sndg_mmb_reg_id"` // 발송회원등록ID
	PushId       string `json:"push_id" gorm:"column:push_id"`                       // 푸시ID
}

// PushCM00900002 : 친구 알림 -> 삭제예졍
type PushCM00900002 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
	CartNo    string `json:"cartl_number"`    // 카르텔번호
	BrdNo     string `json:"board_number"`    // 게시판번호
	BltnNo    string `json:"bulletin_number"` // 게시번호
}

// PushCM00900003 : 보상 지급 알림-> 삭제예졍
type PushCM00900003 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
}

// PushCM00900004 : 회원 초대 알림-> 삭제예졍
type PushCM00900004 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
}

// PushCM00900005 : 카르텔 회원 가입 승인 알림-> 삭제예졍
type PushCM00900005 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
}

// PushCM00900009 : 카르텔 회원 정지 알림-> 삭제예졍
type PushCM00900009 struct {
	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
}

// AppVerInfoReq : 앱버전정보요청
type AppVerInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	AppVer string `json:"app_version" binding:"omitempty"`  // 앱버전
}

// AppVerInfo : 앱버전정보
type AppVerInfo struct {
	ComCd     string `json:"common_code"`     // 공통코드
	RefnValue string `json:"reference_value"` // 참조값
}

// AppVerInfoReply : 앱버전정보회신
type AppVerInfoReply struct {
	// UpdateCd  string `json:"update_code" gorm:"update_cd"` //업데이트코드
	// VerInfo   string `json:"version_info" gorm:"app_ver"`  //버전정보
	// UpdateUrl string `json:"update_url" gorm:"lnk_url"`    //업데이트URL
	UpdateCd  string `json:"update_code"`    // 업데이트코드
	UpdateMsg string `json:"update_message"` // 업데이트메시지
	UpdateUrl string `json:"update_url"`     // 업데이트URL
}

// NewNoInfo : 신규 번호
type NewNoInfo struct {
	NewNo string `json:"new_number" gorm:"column:new_no"` // 신규번호
}

// BizWltCre : 업무지갑생성
type BizWltCre struct {
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"`  // 블록체인구분코드
	UtlzDvCd   string `json:"utilization_div_code" binding:"required"` // 이용구분코드
}

// MmbNrstNotcReq : 회원최근알림요청
type MmbNrstNotcReq struct {
	Ctt       string `json:"nrt_note_receive_fg"`    // 최근알림수신여부
	SymptyCnt int64  `json:"nrt_note_receive_count"` // 최근알림수신수
}

// MmbNrstNotcInfoReply : 회원최근알림정보회신
type MmbNrstNotcInfoReply struct {
	Ctt       string `json:"nrt_note_receive_fg"`    // 최근알림수신여부
	SymptyCnt int64  `json:"nrt_note_receive_count"` // 최근알림수신수
}

// LgnMainPoupInfoReqInfo : 로그인 메인 팝업 정보 요청 정보
type LgnMainPoupInfoReqInfo struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

// LgnMainPoupInfoReplyInfo : 로그인 메인 팝업 정보 요청 회신 정보
type LgnMainPoupInfoReplyInfo struct {
	PoupId string `json:"popup_id" gorm:"column:poup_id"`  // 팝업ID
	Title  string `json:"title" gorm:"column:noti_title"`  // 제목
	Ctt    string `json:"contents" gorm:"column:noti_ctt"` // 내용
}

type PintChagProcReq struct {
	MmbNo      string `json:"member_number"`      // 회원번호
	PintChagNo string `json:"point_charg_number"` // 포인트충전번호
}

type PintChagProcReply struct {
	ChagBefPint int64 `json:"charg_before_point"` // 충전전포인트
	ChagAfPint  int64 `json:"charg_after_point"`  // 충전후포인트
}
