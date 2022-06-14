package common

import "time"

// AppSessTknReqInfo : 앱세션토큰 요청 정보
type AppSessTknReqInfo struct {
	CntnDvCd string `json:"conn_div_code" binding:"required"`     //접속구분코드
	Udid     string `json:"uniq_device_id" binding:"required"`    //UDID
	MbleOsCd string `json:"mobile_opsys_code" binding:"required"` //모바일OS코드
	OsVer    string `json:"opsys_version" binding:"omitempty"`    //OS버전
	PushId   string `json:"push_id" binding:"required"`           //PUSHID
	AppVer   string `json:"app_version" binding:"required"`       //앱버전
	CntnIp   string `json:"conn_ip" binding:"required"`           //접속IP
}

// AppSessTknReplyInfo : 앱세션토큰 회신 정보
type AppSessTknReplyInfo struct {
	SessTkn   string `json:"session_token"`   //세션토큰
	UpdateCd  string `json:"update_code"`     //업데이트코드
	LnkCd     string `json:"lnk_code"`        //링크코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
	NotcCtt   string `json:"note_contents"`   //알림내용
	LnkUrl    string `json:"lnk_url"`         //링크URL
}

// RedisTokenInfo : Redis 저장용 키
type RedisTokenInfo struct {
	TokenInfo       string `json:"key"`          //토큰정보
	RsaPrivateKey   string `json:"rsapkey"`      //RSA 개인키
	RsaPublicKey    string `json:"rsapubkey"`    //RSA 공개키
	AppRsaPublicKey string `json:"apprsapubkey"` //앱 RSA 공개키
	SessionAesKey   string `json:"aeskey"`       //AES 대칭키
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
	TokenAplFprnt      string        //어플리케이션 지문 : 앱UDID, 웹브라우져지문등
	TokenTimeStamp     string        //timestamp
	TokenTimeGap       time.Duration //time gap
	TokenSessionAESKey string        //세션AES대칭키
}
