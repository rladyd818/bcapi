package stk

// Klaytn스테이킹요청 요청
type KlytStkReq struct {
	MmbNo    string `json:"member_number" binding:"required"`   //회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` //NFT카드번호
}

// Klaytn스테이킹해제 요청
type KlytStkRls struct {
	MmbNo    string `json:"member_number" binding:"required"`   //회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` //NFT카드번호
}

// 스테이킹메인정보조회 요청
type StkMainInfoInq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 스테이킹메인정보조회 응답
type StkMainInfoInqReply struct {
	TotRwrdTknQnt  string `json:"tot_reward_token_quantity"`   //총보상토큰수량
	TodyRwrdTknQnt string `json:"today_reward_token_quantity"` //오늘보상토큰수량
	StkCoinCnt     string `json:"stakg_coin_count"`            //스테이킹코인수
}
