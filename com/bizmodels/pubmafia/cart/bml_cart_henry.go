package cart

import bmlcommon "bcapi/com/bizmodels/common"

// AllCartPostListInqReq CART-01-004 전체 카르텔 게시물 목록 조회
type AllCartPostListInqReq struct {
	Srchw string `json:"srchtext" binding:"omitempty"` // 검색어
	bmlcommon.PageInfoReq
}

// CartInfoInqReq "CART-04-001	카르텔 정보 조회"
type CartInfoInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` // 카르텔번호
	bmlcommon.PageInfoReq
}

// PostInfoInqReq "CART-17-002	게시물 정보 조회"
type PostInfoInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
