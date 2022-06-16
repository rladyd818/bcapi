package wlt

// 클레이튼주소정보조회 요청
type Klaytnaddressinfoinquiry struct {
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
}

type KlytWltCre struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
