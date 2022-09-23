package mnglgn

// LgnReqInfo : 로그인 요청 정보
type LgnReqInfo struct {
	AdmnId  string `json:"admin_id" binding:"required"`    //관리자ID
	AdmnPwd string `json:"admin_paswd" binding:"required"` //관리자비밀번호
}

// LgnReplyInfo : 로그인 회신 정보
type LgnReplyInfo struct {
	SessTkn  string `json:"session_token"`  //세션토큰
	AdmnNo   string `json:"admin_number"`   //관리자번호
	FstLgnYn string `json:"first_login_fg"` //최초로그인여부
}
