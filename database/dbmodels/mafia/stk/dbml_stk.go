package stk

import "time"

// MmbNftCrdStkHist : 회원NFT카드스테이킹이력
type MmbNftCrdStkHist struct {
	MmbRegId           string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                              //회원등록ID
	NftCrdRegId        string    `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"`                        //NFT카드등록ID
	NftCrdStkHistRegId string    `json:"nft_card_stakg_history_reg_id" gorm:"primary_key; column:nft_crd_stk_hist_reg_id"` //NFT카드스테이킹이력등록ID
	NftCrdStkStCd      string    `json:"nft_card_stakg_state_code" gorm:"column:nft_crd_stk_st_cd"`                        //NFT카드스테이킹상태코드
	TrsnId             string    `json:"transaction_id" gorm:"column:trsn_id"`                                             //트랜잭션ID
	Regdt              time.Time `json:"registdate" gorm:"column:regdt"`                                                   //등록일
	Regr               string    `json:"regusr" gorm:"column:regr"`                                                        //등록자

}

// TableName : mmb_nft_crd_stk_hist
func (MmbNftCrdStkHist) TableName() string {
	return "mmb_nft_crd_stk_hist"
}

// MmbNftCrdStkRwrd : 회원NFT카드스테이킹보상
type MmbNftCrdStkRwrd struct {
	MmbRegId       string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`        //회원등록ID
	NftCrdRegId    string    `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"`  //NFT카드등록ID
	RwrdRegId      string    `json:"reward_reg_id" gorm:"column:rwrd_reg_id"`                    //보상등록ID
	NftTknId       string    `json:"nft_token_id" gorm:"column:nft_tkn_id"`                      //NFT토큰ID
	TrsnId         string    `json:"transaction_id" gorm:"column:trsn_id"`                       //트랜잭션ID
	RwrdBlkchnDvCd string    `json:"reward_blockchain_div_code" gorm:"column:rwrd_blkchn_dv_cd"` //보상블록체인구분코드
	RwrdCoinTknCd  string    `json:"reward_coin_token_code" gorm:"column:rwrd_coin_tkn_cd"`      //보상코인토큰코드
	RwrdCoinQnt    string    `json:"reward_coin_quantity" gorm:"column:rwrd_coin_qnt"`           //보상코인수량
	RwrdWltAddr    string    `json:"reward_wallet_address" gorm:"column:rwrd_wlt_addr"`          //보상지갑주소
	Regdt          time.Time `json:"registdate" gorm:"column:regdt"`                             //등록일
	Regr           string    `json:"regusr" gorm:"column:regr"`                                  //등록자
}

// TableName : mmb_nft_crd_stk_rwrd
func (MmbNftCrdStkRwrd) TableName() string {
	return "mmb_nft_crd_stk_rwrd"
}
