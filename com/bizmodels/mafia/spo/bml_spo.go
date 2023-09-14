package spo

import "bcapi/lib/utility/page"

// SposReq 후원 요청
type SposReq struct {
	MmbNo    string `json:"member_number" binding:"required"`               // 회원번호
	CartNo   string `json:"cartl_number" binding:"required"`                // 카르텔번호
	SposPint int64  `json:"spnsh_point" binding:"required,min=1,max=50000"` // 후원포인트
	SposMsg  string `json:"spnsh_message" binding:"omitempty,max=2000"`     // 후원메시지
	Pin_No   string `json:"pinnumber" binding:"required"`                   // 핀번호
}

// SposReply
type SposReply struct {
	Nick     string `json:"nickname"`    // 닉네임
	CartNm   string `json:"cartl_name"`  // 카르텔명
	SposPint string `json:"spnsh_point"` // 후원포인트
}

type SposPtclListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  // 카르텔번호
	SrchYr     string `json:"search_year" binding:"required"`   // 검색연도
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

type SposPtclListInqReply struct {
	SposPtclList []SposPtcl           `json:"spnsh_particulars_list"` // 후원내역목록
	PageInfo     *page.SimplyPageInfo `json:"page_info"`              // 페이지정보
}

type SposPtcl struct {
	SposNo      string `json:"spnsh_number"`          // 후원번호
	SposPintQnt int64  `json:"spnsh_point_quantity"`  // 후원포인트수량
	SposMmbNo   string `json:"spnsh_member_number"`   // 후원회원번호
	SposMmbNick string `json:"spnsh_member_nickname"` // 후원회원닉네임
	Sposdy      string `json:"spnshday"`              // 후원일
	SposMsg     string `json:"spnsh_message"`         // 후원메시지
}

type SposSttcInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	SrchYy string `json:"search_year" binding:"required"`   // 검색연
	SrchMm string `json:"search_mm" binding:"required"`     // 검색월
}

type SposSttcInqReply struct {
	TotCmltSposPint string     `json:"tot_accumulation_spnsh_point"` // 총누적후원포인트
	SposSttcList    []SposSttc `json:"spnsh_statistics_list"`        // 후원통계목록
}

type SposSttc struct {
	Yy       string `json:"year"`        // 연
	Mm       string `json:"mm"`          // 월
	SposPint int64  `json:"spnsh_point"` // 후원포인트
}
