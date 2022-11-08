package mngcommon

// BrdListInqReq : W-MNG-COM-01-004	게시판 목록 조회
type BrdListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
}
type BrdListInqReply struct {
	Brds []BrdList `json:"board_list"` //게시판목록
}

type BrdList struct {
	//CartNo   string `json:"cart_number"`      //카르텔번호
	BrdNo string `json:"board_number"` //게시판번호
	BrdNm string `json:"board_name"`   //게시판명
	//BrdStCd  string `json:"board_state_code"` //게시판상태코드
	//BrdStNm  string `json:"board_state_name"` //게시판상태명
	//BrdTypCd string `json:"board_type_code"`  //게시판유형코드
	//BrdTypNm string `json:"board_type_name"`  //게시판유형명
}
