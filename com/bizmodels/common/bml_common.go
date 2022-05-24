package common

import (
	"time"
)

type PushTestRequest struct {
	PushID           string `json:"pushid" binding:"required"`
	Title            string `json:"title" binding:"required"`
	BodyMessage      string `json:"body_message" binding:"required"`
	MessageDivCode   string `json:"message_div_code" binding:"required"`
	MessageExecuCode string `json:"message_execu_code" binding:"required"`
	ScreenCode       string `json:"screen_code" binding:"required"`
	MessageParm      string `json:"message_parm" binding:"required"`
}

// JSON alias type
type JSON = map[string]interface{}

// DbTimeTerm : 날짜와 날짜사이 차이 계산
type DbTimeTerm struct {
	TermSecond  int
	TermMinute  int
	TermHour    int
	TermDay     int
	TermWeek    int
	TermMonth   int
	TermQuarter int
	TermYear    int
}

// ComResultInfo : 회신 정보
type ComResultInfo struct {
	ResultDetailInfo ComResultDetailInfo `json:"result_info"`
}

// ComResultDetailInfo : 상세 회신 정보
type ComResultDetailInfo struct {
	ResultDivCD   string `json:"result_div_cd"`
	ResultMessage string `json:"result_msg"`
	ResultCD      string `json:"result_cd"`
}

// CrypDataRequestInfo : 암호화 요청 정보
type CrypDataRequestInfo struct {
	RequestCrypData string `json:"rcd"` //암호 문자열
}

// CrypDataResultInfo : 암호화 요청 정보
type CrypDataResultInfo struct {
	ResultCrypData string `json:"rcd"` //암호 문자열
}

// ComCdListRequestInfo : 공통 코드 목록 요청 정보
type ComCdListRequestInfo struct {
	MenuCd string `json:"menu_code" binding:"required"`
}

// CustomComCdListRequestInfo : 특화된 공통 코드 목록 요청 정보
type CustomComCdListRequestInfo struct {
	MenuCd   string
	SrchVal1 string
	SrchVal2 string
	SrchVal3 string
}

// AdmnLgnRequestInfo : 관리자 로그인 요청 정보
type AdmnLgnRequestInfo struct {
	LgnID  string `json:"login_if" binding:"required"`
	LgnPwd string `json:"login_paswd" binding:"required"`
}

// AdmnInfo : 관리자 정보
type AdmnInfo struct {
	AdmnRegID    string `json:"admin_reg_if"`
	AdmnNm       string `json:"admin_name"`
	Eml          string `json:"email"`
	CphoneNo     string `json:"mphone_number"`
	NrstConday   string `json:"nrt_connday"`
	AgcyNm       string `json:"agency_name"`
	AuthGrpCd    string `json:"-"`
	InsucomRegId string `json:"-"`
	CoopcoRegId  string `json:"-"`
}

// AdmnMenuList : 관리자 메뉴 목록
type AdmnMenuList struct {
	MenuCd  string `json:"menu_code"`
	MenuNm  string `json:"menu_name"`
	MenuLvl int    `json:"menu_level"`
	LnkYn   string `json:"lnk_fg"`
	MenuURL string `json:"menu_url"`
}

// WebAppTokenInfo : 토큰 정보
// 토큰 구성 : 토큰타입코드[0]+시스템구분코드[1]+회원구분코드[2]+로그인구분코드[3]+회원번호[4]+회원등록ID[5]+회원접속IP[6]+회원상태코드[7]+앱UDID[8]+timestamp[9]
// 토큰타입 : Public(B),Private(P),Security(S)
// 접속시스템구분코드 : PC웹(PW,CM01100001),모바일웹(MW,CM01100002),앱(AP,CM01100003)
// 접속구분코드 : 제휴접속(CC)
// 제휴사등록ID :
// 회원구분코드 : 비회원(NM,MB00100001),정회원(MM,MB00100002),제휴사회원(CM,MB00100003)
// 로그인구분코드 : ID/PWD(ID,MB00200001),SMS본인인증(SM,MB00200002),휴대폰번호/계약번호(CN,MB00200003)
// 회원번호 :
// 회원등록ID :
// 회원상태코드 : 미인증(STNC,MB00700001),가입완료(STCC, MB00700002),회원탈퇴(STMR, MB00700003),휴면회원(STIM, MB00700004),정지회원(STSM, MB00700005
// 회원접속IP :
// 앱UDID :
// timestamp : application system datetime
type WebAppTokenInfo struct {
	TokenType          string        //토큰타입
	TokenCntnSysCd     string        //접속시스템구분코드
	TokenCntnDvCd      string        //접속구분코드
	TokenCoopcoRegID   string        //제휴사등록ID
	TokenMmbDvCd       string        //회원구분코드
	TokenLgnDvCd       string        //로그인구분코드
	TokenMmbNo         string        //회원번호
	TokenMmbRegID      string        //회원등록ID
	TokenMmbStCd       string        //회원상태코드
	TokenMmbCntnIP     string        //회원접속IP
	TokenUDID          string        //앱UDID
	TokenTimeStamp     string        //timestamp
	TokenTimeGap       time.Duration //time gap
	TokenSessionAESKey string        //세션AES대칭키
}

// MngTokenInfo : 관리자 토큰 정보
type MngTokenInfo struct {
	TokenTimeStamp    string
	TokenMngUserID    string
	TokenAuthGrpCd    string
	TokenInsucomRegId string
	TokenCoopcoRegId  string
	TokenTimeGap      time.Duration //time gap
}

// CommMaxRegSeqInfo : MAX RegSeq
type CommMaxRegSeqInfo struct {
	MaxRegSeq int
}

// CommMaxSrtSeqInfo : MAX SortSeq
type CommMaxSrtSeqInfo struct {
	MaxSrtSeq int
}

// SmsRequestInfo : SMS 요청 정보
type SmsRequestInfo struct {
	ReqSeq     string //CP요청 번호
	SiteCode   string //
	AuthType   string //없으면 기본 선택화면, X: 공인인증서, M: 핸드폰, C: 카드
	RtnURL     string //
	ErrURL     string //
	PopUpGubun string //Y : 취소버튼 있음 / N : 취소버튼 없음
	Customize  string //없으면 기본 웹페이지 / Mobile : 모바일페이지
	Gender     string //없으면 기본 선택화면, 0: 여자, 1: 남자
}

// SmsResultInfo : SMS 회신 정보
type SmsResultInfo struct {
	ReqSeq       string //CP요청 번호
	ResSeq       string //고유 번호 , 나이스에서 생성한 값
	AuthType     string //인증수단
	Name         string //이름
	BirthDate    string //생년월일(YYYYMMDD)
	Gender       string //성별
	NationalInfo string //내.외국인정보
	Di           string //중복가입값(64byte)
	Ci           string //연계정보 확인값(88byte)
	MobileNo     string //휴대폰번호(계약된 경우)
	MobileCo     string //통신사(계약된 경우)
}

// AesEncTestRequestInfo : aes암호화 테스트 요청 정보
type AesEncTestRequestInfo struct {
	TestVal string `json:"test_val" binding:"required"` //AES256 암호화 데이터
}

// AesDecTestRequestInfo : aes암호화 테스트 요청 정보
type AesDecTestRequestInfo struct {
	TestKey string `json:"test_key" binding:"required"` //AES256 암호화 데이터
	TestVal string `json:"test_val" binding:"required"` //AES256 암호화 데이터
}

// AesEncDecTestRequestInfo : aes암호화 테스트 요청 정보
type AesEncDecTestRequestInfo struct {
	TestKey string `json:"test_key" binding:"required"` //AES256 암호화 데이터
	TestVal string `json:"test_val" binding:"required"` //AES256 암호화 데이터
}

// RsaEncTestRequestInfo : RSA암호화 테스트 요청 정보
type RsaEncTestRequestInfo struct {
	TestKey string `json:"test_key" binding:"required"` //AES256 암호화 데이터
	TestVal string `json:"test_val" binding:"required"` //AES256 암호화 데이터
}

// HashAesEncTestRequestInfo : 암호화 테스트 요청 정보
type HashAesEncTestRequestInfo struct {
	TestVal1 string `json:"test_val1" binding:"required"` //AES256 암호화 데이터
}

// GftCancelTestRequestInfo : 쿠폰 취소 요청 정보
type GftCancelTestRequestInfo struct {
	NoCpn string `json:"no_cpn" binding:"required"` //
}

// PushTestRequestInfo : PUSH 요청 정보
type PushTestRequestInfo struct {
	MmbRegID    string `json:"member_reg_if" binding:"omitempty"`
	MsgTmplCd   string `json:"templet_code" binding:"omitempty"`  //
	PushID      string `json:"push_id" binding:"omitempty"`       //
	PushTitle   string `json:"push_title" binding:"omitempty"`    //
	PushMessage string `json:"push_message" binding:"omitempty"`  //
	NoteDivCd   string `json:"note_div_code" binding:"omitempty"` //
	ActionCd    string `json:"action_cd" binding:"omitempty"`     //
	ActionParm  string `json:"action_parm" binding:"omitempty"`   //
}

// AppInitRequestInfo : 앱 초기화 요청 정보
//{"uniq_device_if": "diviceuniqueid123456789","opsys_div_code": "DV00100002","app_version": "1.0.0","opsys_info": "iOS 14.2","push_if": "pushid123456789","conn_ip": "127.0.0.1"}
type AppInitRequestInfo struct {
	CrypData string `json:"d" binding:"required"` //공유 AES256 암호화 데이터
}

// AppInitMmbMbleMchryInfo : 앱 초기화 회원모바일기기 정보
type AppInitMmbMbleMchryInfo struct {
	Udid      string `json:"uniq_device_if" binding:"required"` //접속기기 고유ID
	OsCd      string `json:"opsys_div_code" binding:"required"` //OS구분코드
	AppVer    string `json:"app_version" binding:"required"`    //앱버전
	OsInfo    string `json:"opsys_info" binding:"required"`     //OS정보
	PushID    string `json:"push_if" binding:"required"`        //푸시ID
	CntnIP    string `json:"conn_ip" binding:"required"`        //접속IP
	AppPubkey string `json:"app_publickey" binding:"required"`  //앱공개키
}

// RedisTokenInfo : Redis 저장용 키
type RedisTokenInfo struct {
	TokenInfo       string `json:"key"`          //토큰정보
	RsaPrivateKey   string `json:"rsapkey"`      //RSA 개인키
	RsaPublicKey    string `json:"rsapubkey"`    //RSA 공개키
	AppRsaPublicKey string `json:"apprsapubkey"` //앱 RSA 공개키
	SessionAesKey   string `json:"aeskey"`       //AES 대칭키
}

// AppInitResultCrypInfo : 앱 초기화 회신 정보
type AppInitResultCrypInfo struct {
	ScrtTkn         string `json:"security_token"`        //보안토큰
	ServerPublicKey string `json:"pkey"`                  //서버RSA공개키
	AppExecCd       string `json:"app_execution_code"`    //앱실행코드
	AppExecGud      string `json:"app_execution_guide"`   //앱실행안내
	AppExecLnkURL   string `json:"app_execution_lnk_url"` //앱실행링크URL
}

// AppInitResultInfo : 앱 초기화 회신 정보
//{"security_token": "","pkey": ""}
type AppInitResultInfo struct {
	CrypData string `json:"d"` //AES256 암호화 데이터
}

// AppRhRequestInfo : 앱RH 요청 정보
//{"security_token": "","app_publickey": ""}
type AppRhRequestInfo struct {
	CrypData string `json:"d" binding:"required"` //공유 AES256 암호화 데이터
}

// AppRhInfo : 앱RH 요청 정보
type AppRhInfo struct {
	AppSign  string `json:"app_sign"`   //앱서명
	HashCryp string `json:"hsh_crypto"` //해시암호화 --> 서버RSA공개키 암호화 데이터
}

// AppRhResultCrypInfo : 앱RH 회신 암호화 정보
type AppRhResultCrypInfo struct {
	ScrtTkn    string `json:"security_token"` //보안토큰
	ServerAkey string `json:"sessionkey"`     //AES 대칭키 -> 앱RSA공개키 암호화 데이터
}

// AppRhResultInfo : 앱RH 회신 정보
//{"security_token": "","akey": ""}
type AppRhResultInfo struct {
	CrypData string `json:"d" binding:"required"` //AES256 암호화 데이터
}

// MarshalInfo : 마샬정보
type MarshalInfo struct {
	Data string `json:"d"` //데이터
}

// IssTknRequestInfo : 토큰 요청 정보
type IssTknRequestInfo struct {
	CrypData string `json:"d" binding:"required"` //세션AES256 암호화 데이터
}

// IssTknInfo : 토큰 요청 정보
//{\"member_number\": \"MM220201007124451757\"}
type IssTknInfo struct {
	MmbNo string `json:"member_number"` //회원번호
}

// IssTknResultCrypInfo : 토큰 회신 암호화 정보
type IssTknResultCrypInfo struct {
	ScrtTkn string `json:"security_token"` //보안토큰
}

// IssTknResultInfo : 토큰 회신 정보
type IssTknResultInfo struct {
	CrypData string `json:"d" binding:"required"` //AES256 암호화 데이터
}

// PushNotcSendInfo : PUSH 발송 정보
type PushNotcSendInfo struct {
	MmbRegID   string //
	MsgTmplCd  string //
	NoteDivCd  string //
	ActionCd   string //
	ActionParm string //
}

// NotiMttrListRequestInfo : 공지사항 목록 요청 정보
type NotiMttrListRequestInfo struct {
	NotiTrmStrday string `json:"notice_term_start_day"  binding:"omitempty"`
	NotiTrmEndday string `json:"notice_term_end_day"  binding:"omitempty"`
	Title         string `json:"title"  binding:"omitempty"`
	PageNo        int    `json:"page_no" binding:"required"` //
}

// NotiMttrListResultInfo : 공지사항 목록 회신 정보
type NotiMttrListResultInfo struct {
	NotiMttrRegID string `json:"notice_mttrs_reg_if"` //공지사항등록ID
	NotiNo        string `json:"notice_number"`       //공지번호
	NotiDvNm      string `json:"notice_div_name"`     //공지구분코드
	NotiTrmDay    string `json:"notice_term_day"`     //공지기간시작일
	Inqcnt        int    `json:"inqcnt"`              //조회수
	Title         string `json:"title"`               //제목
	Ctt           string `json:"contents"`            //내용
	Regday        string `json:"regdate"`             //등록일
}

// NotiMttrInfoRequestInfo : 공지사항 상세정보 요청 정보
type NotiMttrInfoRequestInfo struct {
	NotiMttrRegID string `json:"notice_mttrs_reg_if" binding:"required"` //공지사항등록ID
}

// NotiMttrInfoResultInfo : 공지사항 상세정보 회신 정보
type NotiMttrInfoResultInfo struct {
	NotiMttrRegID string `json:"notice_mttrs_reg_if"`   //공지사항등록ID
	NotiNo        string `json:"notice_number"`         //공지번호
	NotiDvCd      string `json:"notice_div_code"`       //공지구분코드
	NotiDvNm      string `json:"notice_div_name"`       //공지구분코드
	NotiTrmStrday string `json:"notice_term_start_day"` //공지기간시작일
	NotiTrmEndday string `json:"notice_term_end_day"`   //공지기간종료일
	Inqcnt        int    `json:"inqcnt"`                //조회수
	Title         string `json:"title"`                 //제목
	Ctt           string `json:"contents"`              //내용
	Regday        string `json:"regdate"`               //등록일
	Modd          string `json:"moddate"`               //수정일
}

// NotiMttrInfoNewChgRequestInfo : 공지사항 상세정보 등록 수정
type NotiMttrInfoNewChgRequestInfo struct {
	NotiMttrRegID string `json:"notice_mttrs_reg_if" binding:"omitempty"`  //공지사항등록ID
	NotiDvCd      string `json:"notice_div_code" binding:"required"`       //공지구분코드
	NotiTrmStrday string `json:"notice_term_start_day" binding:"required"` //공지기간시작일
	NotiTrmEndday string `json:"notice_term_end_day" binding:"required"`   //공지기간종료일
	Title         string `json:"title" binding:"required"`                 //제목
	Ctt           string `json:"contents" binding:"required"`              //내용
}

// NotiMttrInfoDelRequestInfo : 공지사항 삭제
type NotiMttrInfoDelRequestInfo struct {
	NotiMttrRegID string `json:"notice_mttrs_reg_if" binding:"required"` //공지사항등록ID
}

// AppPushChgRequestInfo : 앱 Push ID 변경 요청 정보
type AppPushChgRequestInfo struct {
	MmbNo  string `json:"member_number" binding:"required"`  //회원번호
	Udid   string `json:"uniq_device_if" binding:"required"` //접속기기 고유ID
	PushID string `json:"push_if" binding:"required"`        //푸시ID
}

// EvntListRequestInfo : 이벤트 목록 조회 요청 정보
type EvntListRequestInfo struct {
	Srchw      string `json:"srchtext" binding:"required"`        //검색어
	EvntStrday string `json:"event_start_day" binding:"required"` //이벤트시작일
	EvntEndday string `json:"event_end_day" binding:"required"`   //이벤트종료일
	PageNo     int    `json:"page_no" binding:"required"`         //
}

// EvntListResultInfo : 이벤트 목록 조회 회신 정보
type EvntListResultInfo struct {
	EvntRegID     string `json:"event_reg_if"`           //이벤트등록ID
	EvntTitle     string `json:"event_title"`            //이벤트제목
	EvntStrEndDay string `json:"event_start_end_day"`    //이벤트시작일/종료일
	EvntStNm      string `json:"event_state_name"`       //이벤트상태명
	ScrnMvgDvNm   string `json:"screen_moving_div_name"` //화면이동구분명
	Regday        string `json:"regdate"`                //등록일
}

// EvntRequestInfo : 이벤트 상세정보 요청 정보
type EvntRequestInfo struct {
	EvntRegID string `json:"event_reg_if"  binding:"required"` //이벤트등록ID
}

// EvntResultInfo : 이벤트 상세정보 조회 회신 정보
type EvntResultInfo struct {
	EvntRegID   string `json:"event_reg_if"`           //이벤트등록ID
	EvntTitle   string `json:"event_title"`            //이벤트제목
	EvntCtt     string `json:"event_contents"`         //이벤트내용
	EvntStrday  string `json:"event_start_day"`        //이벤트시작일
	EvntEndday  string `json:"event_end_day"`          //이벤트종료일
	EvntStCd    string `json:"event_state_code"`       //이벤트상태코드
	ScrnMvgDvCd string `json:"screen_moving_div_code"` //화면이동구분코드
	ScrnMvgCd   string `json:"screen_moving_code"`     //화면이동코드
	ScrnMvgURL  string `json:"screen_moving_url"`      //화면이동URL
	SrtSeq      string `json:"sort_seqen"`             //정렬순서
	Regday      string `json:"regdate"`                //등록일
	Modd        string `json:"moddate"`                //수정일
}

// EvntNewChgRequestInfo : 이벤트 등록/수정 요청 정보
type EvntNewChgRequestInfo struct {
	EvntRegID   string `json:"event_reg_if"`           //이벤트등록ID
	EvntTitle   string `json:"event_title"`            //이벤트제목
	EvntCtt     string `json:"event_contents"`         //이벤트내용
	EvntStrday  string `json:"event_start_day"`        //이벤트시작일
	EvntEndday  string `json:"event_end_day"`          //이벤트종료일
	EvntStCd    string `json:"event_state_code"`       //이벤트상태코드
	ScrnMvgDvCd string `json:"screen_moving_div_code"` //화면이동구분코드
	ScrnMvgCd   string `json:"screen_moving_code"`     //화면이동코드
	ScrnMvgURL  string `json:"screen_moving_url"`      //화면이동URL
}

// EvntDelRequestInfo : 이벤트 삭제 요청 정보
type EvntDelRequestInfo struct {
	EvntRegID string `json:"event_reg_if"  binding:"required"` //이벤트등록ID
}

type PSFileInfo struct {
	FileName string `json:"file_name"`
	UserName string `json:"user_name"`
}
