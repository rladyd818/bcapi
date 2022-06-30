package stk

// Klaytn스테이킹요청 요청
type KlytStkReq struct {
	MmbNo    string `json:"member_number" binding:"required"`   //회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` //NFT카드번호
}
