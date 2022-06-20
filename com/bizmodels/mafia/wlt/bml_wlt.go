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

// 회원지갑목록조회 지갑목록
type WltList struct {
	CoinTknCd     string `json:"coin_token_code"`       //코인토큰코드
	CoinTknNm     string `json:"coin_token_name"`       //코인토큰명
	CoinTknImgUrl string `json:"coin_token_img_url"`    //코인토큰이미지url
	HoldCoinQnt   int64  `json:"holding_coin_quantity"` //보유코인수량
}

// 회원지갑목록조회 요청
type MmbWltListInq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 회원지갑목록조회 응답
type MmbWltListInqReply struct {
	WltList []WltList `json:"wallet_list"` //지갑목록
}
