package cart

// RcmdCartListReqInfo 추천카르텔목록요청정보
type RcmdCartListReqInfo struct {
	PageNo     int64 `json:"page_number" binding:"required"` // 페이지번호
	Pagerecnum int64 `json:"pagerecnum" binding:"required"`  // 페이지당출력레코드수
}

// AllCartListReqInfo : 전체카르텔목록요청정보
type AllCartListReqInfo struct {
	Srchw           string `json:"srchtext" binding:"omitempty"`               // 검색어
	CartCncrnSphrCd string `json:"cartlconcernspherecode" binding:"omitempty"` // 카르텔관심분야코드
}
