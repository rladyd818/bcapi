package common

import "time"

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

type AwsPsFileInfo struct {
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
	TokenType          string    //토큰타입
	TokenCntnSysCd     string    //접속시스템구분코드
	TokenCntnDvCd      string    //접속구분코드
	TokenCoopcoRegID   string    //제휴사등록ID
	TokenMmbDvCd       string    //회원구분코드
	TokenLgnDvCd       string    //로그인구분코드
	TokenMmbNo         string    //회원번호
	TokenMmbRegID      string    //회원등록ID
	TokenMmbStCd       string    //회원상태코드
	TokenMmbCntnIP     string    //회원접속IP
	TokenUDID          string    //앱UDID
	TokenTimeStamp     string    //timestamp
	TokenTimeGap       time.Time //time gap
	TokenSessionAESKey string    //세션AES대칭키
	Token1             string    //앱버전
	Token2             string    //앱최신여부

}
