package common

import bmlmafiacart "bcapi/com/bizmodels/mafia/cart"

// MmbNtryCartPostListInqReply_v2 COM-02-007	회원 가입 카르텔 게시물 목록 조회
type MmbNtryCartPostListInqReply_v2 struct {
	PostList       []PostListForMmbNtryCartPostListInqReq `json:"post_list"`             //게시물목록
	RnwCartGrdInfo bmlmafiacart.RnwCartGrdInfo            `json:"rnwl_cartl_grade_info"` //갱신카르텔등급정보
}
