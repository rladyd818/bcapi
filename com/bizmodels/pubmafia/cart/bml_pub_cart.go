package cart

import (
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
)

// RcmdCartListReqInfo 추천카르텔목록요청정보
type RcmdCartListReqInfo struct {
	PageNo     int64 `json:"page_number" binding:"required"` // 페이지번호
	Pagerecnum int64 `json:"pagerecnum" binding:"required"`  // 페이지당출력레코드수
}

// AllCartListReqInfo : 전체카르텔목록요청정보
type AllCartListReqInfo struct {
	Srchw       string `json:"srchtext" binding:"omitempty"`            // 검색어
	CncrnSphrCd string `json:"concern_sphere_code" binding:"omitempty"` // 카르텔관심분야코드
	bmlcommon.PageInfoReq
}

// 카르텔구독가능플랜목록조회 요청
type CartSscrpPosbPlanListInq struct {
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
}

// 카르텔구독가능플랜목록조회 회신
type CartSscrpPosbPlanListInqReply struct {
	CartNo        string                          `json:"cartl_number"`               //카르텔번호
	SscrpPlanList []bmlmafiassc.CartSscrpPosbPlan `json:"subscrp_plan_list" gorm:"-"` //구독플랜목록
}

// ShtplPostListInq : 숏플게시물목록요청정보
type ShtplPostListInq struct {
	CartNo     string `json:"cartl_number" binding:"omitempty"` // 카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}
