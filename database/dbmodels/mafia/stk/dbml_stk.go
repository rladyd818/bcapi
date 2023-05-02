package stk

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

// MmbNftCrdStkHist : 회원NFT카드스테이킹이력
type MmbNftCrdStkHist struct {
	MmbRegId      string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`       //회원등록ID
	NftCrdRegId   string         `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"` //NFT카드등록ID
	RegSeq        int64          `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                //등록SEQ
	NftCrdStkStCd string         `json:"nft_card_stakg_state_code" gorm:"column:nft_crd_stk_st_cd"` //NFT카드스테이킹상태코드
	StkRegdt      time.Time      `json:"stakg_registdate" gorm:"column:stk_regdt"`                  //스테이킹등록일
	StkReledt     time.Time      `json:"stakg_relesdate" gorm:"column:stk_reledt"`                  //스테이킹해제일
	Regdt         time.Time      `json:"registdate" gorm:"column:regdt"`                            //등록일
	Regr          string         `json:"regusr" gorm:"column:regr"`                                 //등록자
	Moddt         sql.NullTime   `json:"moddate" gorm:"column:moddt"`                               //수정일
	Modifr        sql.NullString `json:"modusr" gorm:"column:modifr"`                               //수정자
}

// TableName : mmb_nft_crd_stk_hist
func (MmbNftCrdStkHist) TableName() string {
	return "mmb_nft_crd_stk_hist"
}

// MmbNftCrdStkRwrd : 회원NFT카드스테이킹보상
type MmbNftCrdStkRwrd struct {
	MmbRegId       string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`        //회원등록ID
	NftCrdRegId    string          `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"`  //NFT카드등록ID
	RwrdRegId      string          `json:"reward_reg_id" gorm:"column:rwrd_reg_id"`                    //보상등록ID
	StkRwrdStCd    string          `json:"stakg_reward_state_code" gorm:"column:stk_rwrd_st_cd"`       //스테이킹보상상태코드
	NftTknId       int             `json:"nft_token_id" gorm:"column:nft_tkn_id"`                      //NFT토큰ID
	RwrdBlkchnDvCd string          `json:"reward_blockchain_div_code" gorm:"column:rwrd_blkchn_dv_cd"` //보상블록체인구분코드
	RwrdCoinTknCd  string          `json:"reward_coin_token_code" gorm:"column:rwrd_coin_tkn_cd"`      //보상코인토큰코드
	RwrdCoinQnt    decimal.Decimal `json:"reward_coin_quantity" gorm:"column:rwrd_coin_qnt"`           //보상코인수량
	RwrdWltAddr    string          `json:"reward_wallet_address" gorm:"column:rwrd_wlt_addr"`          //보상지갑주소
	Regdt          time.Time       `json:"registdate" gorm:"column:regdt"`                             //등록일
	Regr           string          `json:"regusr" gorm:"column:regr"`                                  //등록자
	PaymReqdt      sql.NullTime    `json:"pmt_requestdate" gorm:"column:paym_reqdt"`                   //지급요청일
	PaymCpldt      sql.NullTime    `json:"pmt_compdt" gorm:"column:paym_cpldt"`                        //지급완료일
	PaymChgdt      sql.NullTime    `json:"pmt_chgdate" gorm:"column:paym_chgdt"`                       //지급변경일
}

// TableName : mmb_nft_crd_stk_rwrd
func (MmbNftCrdStkRwrd) TableName() string {
	return "mmb_nft_crd_stk_rwrd"
}

// MmbCartNftStkRwrd : 회원카르텔NFT스테이킹보상
type MmbCartNftStkRwrd struct {
	MmbRegId       string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`         //회원등록ID
	CartNftRegId   string          `json:"cartl_nft_reg_id" gorm:"primary_key; column:cart_nft_reg_id"` //카르텔NFT등록ID
	RwrdRegId      string          `json:"reward_reg_id" gorm:"column:rwrd_reg_id"`                     //보상등록ID
	StkRwrdStCd    string          `json:"stakg_reward_state_code" gorm:"column:stk_rwrd_st_cd"`        //스테이킹보상상태코드
	NftTknId       int             `json:"nft_token_id" gorm:"column:nft_tkn_id"`                       //NFT토큰ID
	RwrdBlkchnDvCd string          `json:"reward_blockchain_div_code" gorm:"column:rwrd_blkchn_dv_cd"`  //보상블록체인구분코드
	RwrdCoinTknCd  string          `json:"reward_coin_token_code" gorm:"column:rwrd_coin_tkn_cd"`       //보상코인토큰코드
	RwrdCoinQnt    decimal.Decimal `json:"reward_coin_quantity" gorm:"column:rwrd_coin_qnt"`            //보상코인수량
	RwrdWltAddr    string          `json:"reward_wallet_address" gorm:"column:rwrd_wlt_addr"`           //보상지갑주소
	Regdt          time.Time       `json:"registdate" gorm:"column:regdt"`                              //등록일
	Regr           string          `json:"regusr" gorm:"column:regr"`                                   //등록자
	PaymReqdt      sql.NullTime    `json:"pmt_requestdate" gorm:"column:paym_reqdt"`                    //지급요청일
	PaymCpldt      sql.NullTime    `json:"pmt_compdt" gorm:"column:paym_cpldt"`                         //지급완료일
	PaymChgdt      sql.NullTime    `json:"pmt_chgdate" gorm:"column:paym_chgdt"`                        //지급변경일
}

// TableName : mmb_cart_nft_stk_rwrd
func (MmbCartNftStkRwrd) TableName() string {
	return "mmb_cart_nft_stk_rwrd"
}

// MmbNftCrdStkRwrdPaym : 회원NFT카드스테이킹보상지급
type MmbNftCrdStkRwrdPaym struct {
	MmbRegId       string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`        //회원등록ID
	NftCrdRegId    string          `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"`  //NFT카드등록ID
	RwrdRegId      string          `json:"reward_reg_id" gorm:"column:rwrd_reg_id"`                    //보상등록ID
	NftTknId       string          `json:"nft_token_id" gorm:"column:nft_tkn_id"`                      //NFT토큰ID
	TrsnId         string          `json:"transaction_id" gorm:"column:trsn_id"`                       //트랜잭션ID
	RwrdBlkchnDvCd string          `json:"reward_blockchain_div_code" gorm:"column:rwrd_blkchn_dv_cd"` //보상블록체인구분코드
	RwrdCoinTknCd  string          `json:"reward_coin_token_code" gorm:"column:rwrd_coin_tkn_cd"`      //보상코인토큰코드
	RwrdCoinQnt    decimal.Decimal `json:"reward_coin_quantity" gorm:"column:rwrd_coin_qnt"`           //보상코인수량
	RwrdWltAddr    string          `json:"reward_wallet_address" gorm:"column:rwrd_wlt_addr"`          //보상지갑주소
	Regdt          time.Time       `json:"registdate" gorm:"column:regdt"`                             //등록일
	Regr           string          `json:"regusr" gorm:"column:regr"`                                  //등록자
}

// TableName : mmb_nft_crd_stk_rwrd_paym
func (MmbNftCrdStkRwrdPaym) TableName() string {
	return "mmb_nft_crd_stk_rwrd_paym"
}

// MmbStkRwrdHoldStat : 회원스테이킹보상보유현황
type MmbStkRwrdHoldStat struct {
	MmbRegId    string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`         //회원등록ID
	BlkchnDvCd  string          `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"` //블록체인구분코드
	CoinTknCd   string          `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`      //코인토큰코드
	TotRwrdQnt  decimal.Decimal `json:"tot_reward_quantity" gorm:"column:tot_rwrd_qnt"`              //총보상수량
	TotWitdrQnt decimal.Decimal `json:"tot_wthdwl_quantity" gorm:"column:tot_witdr_qnt"`             //총인출수량
	Regdt       time.Time       `json:"registdate" gorm:"column:regdt"`                              //등록일
	Regr        string          `json:"regusr" gorm:"column:regr"`                                   //등록자
	Moddt       sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                 //수정일
	Modifr      sql.NullString  `json:"modusr" gorm:"column:modifr"`                                 //수정자
}

// TableName : mmb_stk_rwrd_hold_stat
func (MmbStkRwrdHoldStat) TableName() string {
	return "mmb_stk_rwrd_hold_stat"
}

// MmbStkRwrdWitdr : 회원스테이킹보상인출
type MmbStkRwrdWitdr struct {
	MmbRegId         string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`               //회원등록ID
	RwrdWitdrSeq     int64           `json:"reward_wthdwl_seq" gorm:"primary_key; column:rwrd_witdr_seq"`       //보상인출SEQ
	StkRwrdWitdrStCd string          `json:"stakg_reward_wthdwl_state_code" gorm:"column:stk_rwrd_witdr_st_cd"` //스테이킹보상인출상태코드
	BlkchnDvCd       string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                    //블록체인구분코드
	CoinTknCd        string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                         //코인토큰코드
	WitdrCoinTknQnt  decimal.Decimal `json:"wthdwl_coin_token_quantity" gorm:"column:witdr_coin_tkn_qnt"`       //인출코인토큰수량
	WitdrReqdt       time.Time       `json:"wthdwl_requestdate" gorm:"column:witdr_reqdt"`                      //인출요청일
	WitdrCpldt       time.Time       `json:"wthdwl_compdt" gorm:"column:witdr_cpldt"`                           //인출완료일
}

// TableName : mmb_stk_rwrd_witdr
func (MmbStkRwrdWitdr) TableName() string {
	return "mmb_stk_rwrd_witdr"
}

// CartStkPlcy : 카르텔스테이킹정책
type CartStkPlcy struct {
	CartRegId      string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`          //카르텔등록ID
	BlkchnDvCd     string          `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"`  //블록체인구분코드
	CoinTknCd      string          `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`       //코인토큰코드
	SmctrtRegId    string          `json:"smartcontract_reg_id" gorm:"column:smctrt_reg_id"`             //스마트컨트랙트등록ID
	RwrdLimtYn     string          `json:"reward_limit_fg" gorm:"column:rwrd_limt_yn"`                   //보상제한여부
	MaxRwrdCoinQnt decimal.Decimal `json:"maximum_reward_coin_quantity" gorm:"column:max_rwrd_coin_qnt"` //최대보상코인수량
	CurRwrdCoinQnt decimal.Decimal `json:"current_reward_coin_quantity" gorm:"column:cur_rwrd_coin_qnt"` //현재보상코인수량
	Regdt          time.Time       `json:"registdate" gorm:"column:regdt"`                               //등록일
	Regr           string          `json:"regusr" gorm:"column:regr"`                                    //등록자
	Moddt          sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                  //수정일
	Modifr         sql.NullString  `json:"modusr" gorm:"column:modifr"`                                  //수정자
}

// TableName : cart_stk_plcy
func (CartStkPlcy) TableName() string {
	return "cart_stk_plcy"
}

// CartStkRwrdPlcy : 카르텔스테이킹보상정책
type CartStkRwrdPlcy struct {
	CartRegId        string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`                   //카르텔등록ID
	BlkchnDvCd       string          `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"`           //블록체인구분코드
	CoinTknCd        string          `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`                //코인토큰코드
	CartNftKindRegId string          `json:"cartl_nft_kind_reg_id" gorm:"primary_key; column:cart_nft_kind_reg_id"` //카르텔NFT종류등록ID
	RegSeq           int64           `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                            //등록SEQ
	HallStrdt        time.Time       `json:"halflf_startdt" gorm:"column:hall_strdt"`                               //반감기시작일
	HallEnddt        time.Time       `json:"halflf_enddate" gorm:"column:hall_enddt"`                               //반감기종료일
	RwrdCoinQnt      decimal.Decimal `json:"reward_coin_quantity" gorm:"column:rwrd_coin_qnt"`                      //보상코인수량
	Regdt            time.Time       `json:"registdate" gorm:"column:regdt"`                                        //등록일
	Regr             string          `json:"regusr" gorm:"column:regr"`                                             //등록자
	Moddt            sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                           //수정일
	Modifr           sql.NullString  `json:"modusr" gorm:"column:modifr"`                                           //수정자
}

// TableName : cart_stk_rwrd_plcy
func (CartStkRwrdPlcy) TableName() string {
	return "cart_stk_rwrd_plcy"
}

// MmbCartNftStkHist : 회원카르텔NFT스테이킹이력
type MmbCartNftStkHist struct {
	MmbRegId     string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`         //회원등록ID
	CartNftRegId string         `json:"cartl_nft_reg_id" gorm:"primary_key; column:cart_nft_reg_id"` //카르텔NFT등록ID
	RegSeq       int64          `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                  //등록SEQ
	NftStkStCd   string         `json:"nft_stakg_state_code" gorm:"column:nft_stk_st_cd"`            //NFT스테이킹상태코드
	StkRegdt     time.Time      `json:"stakg_registdate" gorm:"column:stk_regdt"`                    //스테이킹등록일
	StkReledt    time.Time      `json:"stakg_relesdate" gorm:"column:stk_reledt"`                    //스테이킹해제일
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                              //등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                                   //등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                 //수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                                 //수정자
}

// TableName : mmb_cart_nft_stk_hist
func (MmbCartNftStkHist) TableName() string {
	return "mmb_cart_nft_stk_hist"
}

// MmbNftStkRwrd : 회원NFT스테이킹보상
type MmbNftStkRwrd struct {
	MmbRegId       string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`        //회원등록ID
	NftCrdRegId    string          `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"`  //NFT카드등록ID
	RwrdRegId      string          `json:"reward_reg_id" gorm:"primary_key; column:rwrd_reg_id"`       //보상등록ID
	StkRwrdStCd    string          `json:"stakg_reward_state_code" gorm:"column:stk_rwrd_st_cd"`       //스테이킹보상상태코드
	NftTknId       int64           `json:"nft_token_id" gorm:"column:nft_tkn_id"`                      //NFT토큰ID
	RwrdBlkchnDvCd string          `json:"reward_blockchain_div_code" gorm:"column:rwrd_blkchn_dv_cd"` //보상블록체인구분코드
	RwrdCoinTknCd  string          `json:"reward_coin_token_code" gorm:"column:rwrd_coin_tkn_cd"`      //보상코인토큰코드
	RwrdCoinQnt    decimal.Decimal `json:"reward_coin_quantity" gorm:"column:rwrd_coin_qnt"`           //보상코인수량
	RwrdWltAddr    string          `json:"reward_wallet_address" gorm:"column:rwrd_wlt_addr"`          //보상지갑주소
	Regdt          time.Time       `json:"registdate" gorm:"column:regdt"`                             //등록일
	Regr           string          `json:"regusr" gorm:"column:regr"`                                  //등록자
	PaymReqdt      time.Time       `json:"pmt_requestdate" gorm:"column:paym_reqdt"`                   //지급요청일
	PaymCpldt      sql.NullTime    `json:"pmt_compdt" gorm:"column:paym_cpldt"`                        //지급완료일
	PaymChgdt      sql.NullTime    `json:"pmt_chgdate" gorm:"column:paym_chgdt"`                       //지급변경일
}

// TableName : mmb_nft_stk_rwrd
func (MmbNftStkRwrd) TableName() string {
	return "mmb_nft_stk_rwrd"
}
