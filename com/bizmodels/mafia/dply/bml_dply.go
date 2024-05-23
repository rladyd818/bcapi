package dply

type DplyTestReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	Symbol     string `json:"symbol" binding:"required"`
	Name       string `json:"name" binding:"required"`
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"`
	// CoinTknCd  string `json:"coin_tkn_cd"`
}
