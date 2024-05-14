package cart

import (
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
)

// AllCartPostListInqReq CART-01-004 전체 카르텔 게시물 목록 조회
type AllCartPostListInqReq struct {
	Srchw string `json:"srchtext" binding:"omitempty"` // 검색어
	bmlcommon.PageInfoReq
}

// MainVideoSersInfoListInqReq CART-03-005 메인 동영상 시리즈 정보 목록 조회, CART-03-006 메인 동영상 단편 에피소드 목록 조회
type MainVideoSersInfoListInqReq struct {
	Srchw string `json:"srchtext" binding:"omitempty"` //검색어
	bmlcommon.PageInfoReq
}

// MainVideoEpsodShrtListInqReq CART-03-007 메인 동영상 에피소드 단편 목록 조회
type MainVideoEpsodShrtListInqReq struct {
	CtgrCd  string `json:"catgy_code" binding:"omitempty"` //카테고리코드
	PostLvl int64  `json:"post_level" binding:"omitempty"` //게시물레벨
	Srchw   string `json:"srchtext" binding:"omitempty"`   //검색어
	bmlcommon.PageInfoReq
}

// CartInfoInqReq "CART-04-001	카르텔 정보 조회"
type CartInfoInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` // 카르텔번호
	bmlcommon.PageInfoReq
}

// BltnAtclListInqReq "CART-04-002	게시물 목록 조회"
type BltnAtclListInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` // 카르텔번호
	bmlcommon.PageInfoReq
}

// CartMenuInqReq "CART-04-003	카르텔 메뉴 조회"
type CartMenuInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` // 카르텔번호
}

// BrdTypCbyCartMenuInqReq CART-04-005 게시판 유형별 카르텔 메뉴 조회
type BrdTypCbyCartMenuInqReq struct {
	CartNo       string                    `json:"cartl_number" binding:"required"`          //카르텔번호
	BrdTypCdList []bmlmafiacart.BrdTypList `json:"board_type_code_list" binding:"omitempty"` //게시판유형코드목록
}

// CartMmbGrdListReq : CART-09-006	카르텔 회원 등급 목록 조회 요청
type CartMmbGrdListReq struct {
	CartNo string `json:"cartl_number" binding:"required"` // 카르텔번호
}

// BrdAuthPlcyInqReq "CART-10-005	게시판 권한 정책 조회"
type BrdAuthPlcyInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"` // 게시판번호
}

// PostInfoInqReq "CART-17-002	게시물 정보 조회"
type PostInfoInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}

// BrdInfoInqReq CART-17-007 게시판 정보 조회
type BrdInfoInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"` // 게시판번호
}

// BrdPostListInqReq CART-17-008 게시판 게시물 목록 조회
type BrdPostListInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"` // 게시판번호
	Srchw  string `json:"srchtext" binding:"omitempty"`    // 검색어
	bmlcommon.PageInfoReq
}

// CartNotiMttrListInqReq "CART-19-001	공지사항 목록 조회"
type CartNotiMttrListInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` // 카르텔번호
	Srchw  string `json:"srchtext" binding:"omitempty"`    // 검색어
	bmlcommon.PageInfoReq
}

// OnlneCherListInqReq "CART-20-001	한줄응원 목록 조회"
type OnlneCherListInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` // 카르텔번호
	Srchw  string `json:"srchtext" binding:"omitempty"`    // 검색어
	bmlcommon.PageInfoReq
}
