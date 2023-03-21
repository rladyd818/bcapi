package common

import bmlmafiacart "bcapi/com/bizmodels/mafia/cart"

// MmbNtryCartPostListInqReply_v2 COM-02-007	회원 가입 카르텔 게시물 목록 조회
type MmbNtryCartPostListInqReply_v2 struct {
	PostList          []PostListForMmbNtryCartPostListInqReq `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdChgInfo         `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}
