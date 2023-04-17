package mngsys

import (
	"bcapi/lib/utility/page"
)

// AdmnListReq - 관리자목록요청
type AdmnListReq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                //관리자번호
	AdmnNm          string `json:"admin_name" binding:"omitempty"`                 //관리자명
	LgnId           string `json:"login_id" binding:"omitempty"`                   //로그인ID
	AdmnTrmSrchDvCd string `json:"admin_term_search_div_code" binding:"omitempty"` //관리자기간검색구분코드
	Strdt           string `json:"startdt" binding:"omitempty"`                    //시작일
	Enddt           string `json:"enddate" binding:"omitempty"`                    //종료일
	Eml             string `json:"email" binding:"omitempty"`                      //이메일
	CphoneNo        string `json:"mphone_number" binding:"omitempty"`              //휴대폰번호
	AdmnStCd        string `json:"admin_state_code" binding:"omitempty"`           //관리자상태코드
	PageNo          int64  `json:"page_number" binding:"required"`                 //페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                  //페이지당출력레코드수
}

// 관리자목록회신 - 관리자목록
type AdmnList struct {
	AdmnNo     string `json:"admin_number"`          //관리자번호
	AdmnNm     string `json:"admin_name"`            //관리자성명
	LgnId      string `json:"login_id"`              //로그인ID
	AdmnStCdNm string `json:"admin_state_code_name"` //관리자상태코드명
	Eml        string `json:"email"`                 //이메일
	CphoneNo   string `json:"mphone_number"`         //휴대폰번호
	NrstCondt  string `json:"nrt_conndate"`          //최근접속일
}

// AdmnListReply - 관리자목록회신
type AdmnListReply struct {
	AdmnList []AdmnList           `json:"admin_list"` //관리자목록
	PageInfo *page.SimplyPageInfo `json:"page_info"`  //페이지정보
}

// AdmnDtlsInfoReq - 관리자상세정보요청
type AdmnDtlsInfoReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`         //관리자번호
	InqAdmnNo  string `json:"inquiry_admin_number" binding:"required"` //조회관리자번호
	PageNo     int64  `json:"page_number" binding:"required"`          //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`           //페이지당출력레코드수
}

// AdminBasicInfo - 관리자기본정보
type AdminBasicInfo struct {
	AdmnNo     string `json:"admin_number"`          //관리자번호
	AdmnNm     string `json:"admin_name"`            //관리자명
	LgnId      string `json:"login_id"`              //로그인ID
	AdmnStCdNm string `json:"admin_state_code_name"` //관리자상태코드명
	Eml        string `json:"email"`                 //이메일
	CphoneNo   string `json:"mphone_number"`         //휴대폰번호
	NrstCondt  string `json:"nrt_conndate"`          //최근접속일
}

// LgnPtclList - 로그인내역목록
type LgnPtcl struct {
	CntnHr      string `json:"conn_hour"`           //접속시간
	AdmnLogCdNm string `json:"admin_log_code_name"` //관리자로그코드명
}

// AdmnDtlsInfoReply - 관리자상세정보회신
type AdmnDtlsInfoReply struct {
	AdminBasicInfo                      // 관리자기본정보
	LgnPtcl        []LgnPtcl            `json:"login_particulars"` //로그인내역
	PageInfo       *page.SimplyPageInfo `json:"page_info"`         //페이지정보
}

// AdmnPwdInitReq - 관리자비밀번호초기화요청
type AdmnPwdInitReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`  //관리자번호
	CphoneNo string `json:"mphone_number" binding:"required"` //휴대폰번호
}
