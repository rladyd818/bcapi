package adp

import "time"

// UninCrdAirdpInfo : 유니온카드에어드롭정보
type UninCrdAirdpInfo struct {
	AirdpDvCd   string `json:"airdrp_div_code" gorm:"primary_key; column:airdp_dv_cd"`        //에어드롭구분코드
	NftCrdGrdCd string `json:"nft_card_grade_code" gorm:"primary_key; column:nft_crd_grd_cd"` //NFT카드등급코드
	BlkchnDvCd  string `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"`   //블록체인구분코드
	CoinTknCd   string `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`        //코인토큰코드
	CoinQnt     int    `json:"coin_quantity" gorm:"column:coin_qnt"`                          //코인수량
}

// TableName : unin_crd_airdp_info
func (UninCrdAirdpInfo) TableName() string {
	return "unin_crd_airdp_info"
}

// MmbUninCrdAirdp : 회원유니온카드에어드롭
type MmbUninCrdAirdp struct {
	AirdpDvCd    string    `json:"airdrp_div_code" gorm:"primary_key; column:airdp_dv_cd"`        //에어드롭구분코드
	NftCrdGrdCd  string    `json:"nft_card_grade_code" gorm:"primary_key; column:nft_crd_grd_cd"` //NFT카드등급코드
	BlkchnDvCd   string    `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"`   //블록체인구분코드
	CoinTknCd    string    `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`        //코인토큰코드
	MmbRegId     string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`           //회원등록ID
	HoldCnt      int       `json:"holding_count" gorm:"column:hold_cnt"`                          //보유수
	CoinQnt      int       `json:"coin_quantity" gorm:"column:coin_qnt"`                          //코인수량
	AirdpCoinQnt int       `json:"airdrp_coin_quantity" gorm:"column:airdp_coin_qnt"`             //에어드롭코인수량
	Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                                //등록일
}

// TableName : mmb_unin_crd_airdp
func (MmbUninCrdAirdp) TableName() string {
	return "mmb_unin_crd_airdp"
}

// MmbAirdp : 회원에어드롭
type MmbAirdp struct {
	MmbRegId  string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`    //회원등록ID
	WltRegSeq int64     `json:"wallet_reg_seq" gorm:"primary_key; column:wlt_reg_seq"`  //지갑등록SEQ
	Paydt     time.Time `json:"payabdate" gorm:"primary_key; column:paydt"`             //지급일
	AirdpDvCd string    `json:"airdrp_div_code" gorm:"primary_key; column:airdp_dv_cd"` //에어드롭구분코드
	CoinQnt   int       `json:"coin_quantity" gorm:"column:coin_qnt"`                   //코인수량
	Regdt     time.Time `json:"registdate" gorm:"column:regdt"`                         //등록일
}

// TableName : mmb_airdp
func (MmbAirdp) TableName() string {
	return "mmb_airdp"
}
