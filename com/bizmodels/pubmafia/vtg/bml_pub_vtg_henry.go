package vtg

import (
	bmlcommon "bcapi/com/bizmodels/common"
)

// CartVotBrdListInqReq : VTG-01-001 카르텔 투표 게시판 목록 조회
type CartVotBrdListInqReq struct {
	//MmbNo          string `json:"member_number" binding:"required"`           //회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            //카르텔번호
	VotRlseSettpYn string `json:"vote_release_settup_fg" binding:"omitempty"` //투표공개설정여부
}

// CartVotBrdDtlsInqReq : VTG-01-006 카르텔 투표 게시판 상세 조회
type CartVotBrdDtlsInqReq struct {
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
}

// CartVotBrdPrgrListInqReq : VTG-03-001 카르텔 투표 게시판 진행 목록 조회
type CartVotBrdPrgrListInqReq struct {
	//MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	bmlcommon.PageInfoReq
}

// CartVotBrdEndListInqReq : VTG-03-002 카르텔 투표 게시판 종료 목록 조회
type CartVotBrdEndListInqReq struct {
	//MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	bmlcommon.PageInfoReq
}

// CartVotInfoInqReq : VTG-03-003 카르텔 투표 정보 조회
type CartVotInfoInqReq struct {
	//MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
}
