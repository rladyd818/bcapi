package wlt

// 클레이튼주소정보조회 요청
type KlytAddrInfoInq struct {
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
}

// 클레이튼주소정보조회 응답
type KlytAddrInfoInqReply struct {
	WltAddr string `json:"wallet_address"` //지갑주소
}

// 클레이튼지갑생성 요청
type KlytWltCre struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
