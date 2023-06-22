package mnglgn

// LgnReqInfo : 로그인 요청 정보
type LgnReqInfo struct {
	AdmnId  string `json:"admin_id" binding:"required"`    //관리자ID
	AdmnPwd string `json:"admin_paswd" binding:"required"` //관리자비밀번호
	CntnIp  string `json:"conn_ip" binding:"omitempty"`    //접속IP
}

// LgnReplyInfo : 로그인 회신 정보
type LgnReplyInfo struct {
	SessTkn  string `json:"session_token"`  //세션토큰
	AdmnNo   string `json:"admin_number"`   //관리자번호
	FstLgnYn string `json:"first_login_fg"` //최초로그인여부
}

// AdmnInfo : 관리자정보
type AdmnInfo struct {
	ReqPathTail    string `json:"request_path_tail"`    // gin request path tail - 첨부파일 이미지 종류 구분용도
	ReqId          string `json:"request_id"`           // gin request id
	SessionToken   string `json:"session_token"`        // session token
	AdmnRegId      string `json:"admin_reg_id"`         //관리자등록ID
	AdmnNo         string `json:"admin_number"`         //관리자번호
	AdmnNm         string `json:"admin_name"`           //관리자성명
	LgnId          string `json:"login_id"`             //로그인ID
	LgnPwd         string `json:"login_paswd"`          //로그인비밀번호
	AdmnStCd       string `json:"admin_state_code"`     //관리자상태코드
	Eml            string `json:"email"`                //이메일
	CphoneNo       string `json:"mphone_number"`        //휴대폰번호
	NrstCondt      string `json:"nrt_conndate"`         //최근접속일
	GoglOtimpRegYn string `json:"gogle_otp_reg_fg"`     //구글OTP등록여부
	GoglOtimpKy    string `json:"gogle_otp_key"`        //구글OTP키
	ChgGoglOtimpKy string `json:"chg_gogle_otp_key"`    //변경구글OTP키
	Regdt          string `json:"registdate"`           //등록일
	Regr           string `json:"regusr"`               //등록자
	Moddt          string `json:"moddate"`              //수정일
	Modifr         string `json:"modusr"`               //수정자
	AuthGrpCd      string `json:"authority_group_code"` //권한그룹코드
}

func (ai *AdmnInfo) InitAdmnInfo() {
	ai.AdmnRegId = ""
	ai.AdmnNo = ""
	ai.AdmnNm = ""
	ai.LgnId = ""
	ai.LgnPwd = ""
	ai.AdmnStCd = ""
	ai.Eml = ""
	ai.CphoneNo = ""
	ai.NrstCondt = ""
	ai.AuthGrpCd = ""
}

// FstLgnPwdChgReqInfo : 최초로그인비밀번호변경요청정보
type FstLgnPwdChgReqInfo struct {
	AdmnNo     string `json:"admin_number" binding:"required"`           //관리자번호
	CurPwd     string `json:"current_paswd" binding:"required"`          //현재비밀번호
	ChgPwd     string `json:"chg_paswd" binding:"required"`              //변경비밀번호
	ChgCnfmPwd string `json:"chg_confirmation_paswd" binding:"required"` //변경확인비밀번호

}

// FstLgnPwdChgReplyInfo : 최초로그인비밀번호변경회신정보
type FstLgnPwdChgReplyInfo struct {
	SessTkn string `json:"session_token"` //세션토큰
}

// AdmnLgoutReqInfo : 관리자로그아웃요청정보
type AdmnLgoutReqInfo struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
}

// AdmnGoglOtimpKyInqReply : W-MNG-LGI-01-004 관리자 Google OTP 키 조회
type AdmnGoglOtimpKyInqReply struct {
	GoglOtimpKy string `json:"gogle_otp_key"` //구글OTP키
}

// AdmnOtimpCertReq : W-MNG-LGI-01-005 관리자 Google OTP 인증
type AdmnOtimpCertReq struct {
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` //구글OTP인증번호
}
type AdmnOtimpCertReply struct {
	SessTkn string `json:"session_token"` //세션토큰
}

// AdmnLgnOtimpCertReq : W-MNG-LGI-01-006 관리자 로그인 Google OTP 인증
type AdmnLgnOtimpCertReq struct {
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` //구글OTP인증번호
}
type AdmnLgnOtimpCertReply struct {
	SessTkn string `json:"session_token"` //세션토큰
}

type ModAdminStReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	AdmnSt string `json:"admin_status_code" binding:"required"`
}
type ModAdminStReply struct {
	AdmnSt string `json:"admin_state_code"`
}

type GetAdminStReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
}
type GetAdminStReply struct {
	AdmnSt string `json:"admin_state_code"`
}
