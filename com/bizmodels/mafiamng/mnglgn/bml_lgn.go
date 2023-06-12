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
	ReqPathTail  string `json:"request_path_tail"`                                   // gin request path tail - 첨부파일 이미지 종류 구분용도
	ReqId        string `json:"request_id"`                                          // gin request id
	SessionToken string `json:"session_token"`                                       // session token
	AdmnRegId    string `json:"admin_reg_id" gorm:"primary_key; column:admn_reg_id"` //관리자등록ID
	AdmnNo       string `json:"admin_number" gorm:"column:admn_no"`                  //관리자번호
	AdmnNm       string `json:"admin_name" gorm:"column:admn_nm"`                    //관리자성명
	LgnId        string `json:"login_id" gorm:"column:lgn_id"`                       //로그인ID
	LgnPwd       string `json:"login_paswd" gorm:"column:lgn_pwd"`                   //로그인비밀번호
	AdmnStCd     string `json:"admin_state_code" gorm:"column:admn_st_cd"`           //관리자상태코드
	Eml          string `json:"email" gorm:"column:eml"`                             //이메일
	CphoneNo     string `json:"mphone_number" gorm:"column:cphone_no"`               //휴대폰번호
	NrstCondt    string `json:"nrt_conndate" gorm:"column:nrst_condt"`               //최근접속일
	AuthGrpCd    string `json:"authority_group_code" gorm:"column:auth_grp_cd"`      //권한그룹코드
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
