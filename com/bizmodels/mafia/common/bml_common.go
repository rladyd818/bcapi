package common

import "time"

// AppSessTknReqInfo : 앱세션토큰요청정보
type AppSessTknReqInfo struct {
	CntnDvCd string //접속구분코드
	Udid     string //UDID
	MbleOsCd string //모바일OS코드
	OsVer    string //OS버전
	PushId   string //PUSHID
	AppVer   string //앱버전
	CntnIp   string //접속IP
}

// WebAppTokenInfo : 토큰 정보
// 토큰타입 : Public(B),Private(P),Security(S)
type WebAppTokenInfo struct {
	TokenType          string        //토큰타입
	TokenCntnDvCd      string        //접속구분코드
	TokenMmbSocCertCd  string        //회원소셜인증코드
	TokenMmbNo         string        //회원번호
	TokenMmbRegID      string        //회원등록ID
	TokenMmbStCd       string        //회원상태코드
	TokenMmbCntnIP     string        //회원접속IP
	TokenUDID          string        //앱UDID
	TokenTimeStamp     string        //timestamp
	TokenTimeGap       time.Duration //time gap
	TokenSessionAESKey string        //세션AES대칭키
}
