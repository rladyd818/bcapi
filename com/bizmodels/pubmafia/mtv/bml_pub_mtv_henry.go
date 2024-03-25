package mtv

import (
	bmlcommon "bcapi/com/bizmodels/common"
)

// VideoSersInfoListInqReq MTV-01-001 동영상 게시판 시리즈 단편 목록 조회
type VideoSersInfoListInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"` //게시판번호
	Srchw  string `json:"srchtext" binding:"omitempty"`    //검색어
	bmlcommon.PageInfoReq
}

// VideoShrtEpsodListInqReq MTV-01-002 동영상 단편 에피소드 목록 조회
type VideoShrtEpsodListInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"` //게시판번호
	Srchw  string `json:"srchtext" binding:"omitempty"`    //검색어
	bmlcommon.PageInfoReq
}

// VideoSersInfoEpsodListInqReq MTV-01-003 동영상 시리즈 정보 에피소드 목록 조회
type VideoSersInfoEpsodListInqReq struct {
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`        //게시판번호
	PrtsPostNo string `json:"parents_post_number" binding:"required"` //부모게시물번호
	bmlcommon.PageInfoReq
}

// VideoSersEpsodShrtListInqReq MTV-01-005 동영상 시리즈 에피소드 단편 목록 조회
type VideoSersEpsodShrtListInqReq struct {
	CartNo  string `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNo   string `json:"board_number" binding:"required"`     //게시판번호
	BltnNo  string `json:"bulletin_number" binding:"omitempty"` //게시번호
	CtgrCd  string `json:"catgy_code" binding:"omitempty"`      //카테고리코드
	PostLvl int64  `json:"post_level" binding:"omitempty"`      //게시물레벨
	Srchw   string `json:"srchtext" binding:"omitempty"`        //검색어
	bmlcommon.PageInfoReq
}

// VideoPostInfoInqReq MTV-01-006 동영상 게시물 정보 조회
type VideoPostInfoInqReq struct {
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
