package nft

import "time"

// NftCrd : NFT카드
type NftCrd struct {
	NftCrdRegId     string    `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"`     //NFT카드등록ID
	NftCrdNo        string    `json:"nft_card_number" gorm:"column:nft_crd_no"`                      //NFT카드번호
	NftCrdDvCd      string    `json:"nft_card_div_code" gorm:"column:nft_crd_dv_cd"`                 //NFT카드구분코드
	NftCrdGrdCd     string    `json:"nft_card_grade_code" gorm:"column:nft_crd_grd_cd"`              //NFT카드등급코드
	NftCrdAfltCd    string    `json:"nft_card_affiliate_code" gorm:"column:nft_crd_aflt_cd"`         //NFT카드계열코드
	NftCrdNm        string    `json:"nft_card_name" gorm:"column:nft_crd_nm"`                        //NFT카드명
	NftCrdDestn     string    `json:"nft_card_desctn" gorm:"column:nft_crd_destn"`                   //NFT카드설명
	NftCrdStCd      string    `json:"nft_card_state_code" gorm:"column:nft_crd_st_cd"`               //NFT카드상태코드
	BlkchnDvCd      string    `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                //블록체인구분코드
	SaleAmt         string    `json:"sl_amount" gorm:"column:sale_amt"`                              //판매금액
	SaleComm        string    `json:"sl_commis" gorm:"column:sale_comm"`                             //판매수수료
	SaleCoinTknCd   string    `json:"sl_coin_token_code" gorm:"column:sale_coin_tkn_cd"`             //판매코인토큰코드
	SaleCoinQnt     string    `json:"sl_coin_quantity" gorm:"column:sale_coin_qnt"`                  //판매코인수량
	SaleCommCoinQnt string    `json:"sl_commis_coin_quantity" gorm:"column:sale_comm_coin_qnt"`      //판매수수료코인수량
	SmctrtRegId     string    `json:"smartcontract_reg_id" gorm:"column:smctrt_reg_id"`              //스마트컨트랙트등록ID
	TrsnId          string    `json:"transaction_id" gorm:"column:trsn_id"`                          //트랜잭션ID
	NftTknId        string    `json:"nft_token_id" gorm:"column:nft_tkn_id"`                         //NFT토큰ID
	CurOwnrMmbRegId string    `json:"current_owner_member_reg_id" gorm:"column:cur_ownr_mmb_reg_id"` //현재소유자회원등록ID
	Regdt           time.Time `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr            string    `json:"regusr" gorm:"column:regr"`                                     //등록자
	Moddt           time.Time `json:"moddate" gorm:"column:moddt"`                                   //수정일
	Modifr          string    `json:"modusr" gorm:"column:modifr"`                                   //수정자
}

// TableName : nft_crd
func (NftCrd) TableName() string {
	return "nft_crd"
}

// NftCrdTrscInfo : NFT 카드 거래 정보
type NftCrdTrscInfo struct {
	NftTrscRegId    string `json:"nft_transaction_reg_id" gorm:"primary_key; column:nft_trsc_reg_id"` //NFT거래등록ID
	NftCrdRegId     string `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`                      //NFT카드등록ID
	InoutDvCd       string `json:"insouts_div_code" gorm:"column:inout_dv_cd"`                        //내외부구분코드
	TnsfMmbRegId    string `json:"transfer_member_reg_id" gorm:"column:tnsf_mmb_reg_id"`              //양도회원등록ID
	TnsfWltAddr     string `json:"transfer_wallet_address" gorm:"column:tnsf_wlt_addr"`               //양도지갑주소
	UdtkMmbRegId    string `json:"undertake_member_reg_id" gorm:"column:udtk_mmb_reg_id"`             //양수회원등록ID
	UdtkWltAddr     string `json:"undertake_wallet_address" gorm:"column:udtk_wlt_addr"`              //양수지갑주소
	Trddy           string `json:"trdigday" gorm:"column:trddy"`                                      //거래일
	TrscCpldt       string `json:"transaction_compdt" gorm:"column:trsc_cpldt"`                       //거래완료일
	NftTrscStCd     string `json:"nft_transaction_state_code" gorm:"column:nft_trsc_st_cd"`           //NFT거래상태코드
	TrscBlkchnDvCd  string `json:"transaction_blockchain_div_code" gorm:"column:trsc_blkchn_dv_cd"`   //거래블록체인구분코드
	TrscCoinTknCd   string `json:"transaction_coin_token_code" gorm:"column:trsc_coin_tkn_cd"`        //거래코인토큰코드
	TrscCoinQnt     string `json:"transaction_coin_quantity" gorm:"column:trsc_coin_qnt"`             //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity" gorm:"column:trsc_comm_coin_qnt"` //거래수수료코인수량
	TrscAmt         string `json:"transaction_amount" gorm:"column:trsc_amt"`                         //거래금액
	NftTknId        string `json:"nft_token_id" gorm:"column:nft_tkn_id"`                             //NFT토큰ID
	TrsnId          string `json:"transaction_id" gorm:"column:trsn_id"`                              //트랜잭션ID                //트랜잭션ID
}

// TableName : nft_crd_trsc_info
func (NftCrdTrscInfo) TableName() string {
	return "nft_crd_trsc_info"
}

// NftUtltyCrdSettpInfo : NFT 유틸리티 카드 설정 정보
type NftUtltyCrdSettpInfo struct {
	NftUtltyCrdRegId string `json:"nft_utilty_card_reg_id" gorm:"primary_key; column:nft_utlty_crd_reg_id"` //NFT유틸리티카드등록ID
	NftCrdRegId      string `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`                           //NFT카드등록ID
	Regdt            string `json:"registdate" gorm:"column:regdt"`                                         //등록일
	Regr             string `json:"regusr" gorm:"column:regr"`                                              //등록자
}

// TableName : nft_utlty_crd_settp_info
func (NftUtltyCrdSettpInfo) TableName() string {
	return "nft_utlty_crd_settp_info"
}

// NftCrdGftTrscInfo : NFT 카드 선물 거래 정보
type NftCrdGftTrscInfo struct {
	GftTrscRegId string    `json:"gift_transaction_reg_id" gorm:"primary_key; column:gft_trsc_reg_id"` //선물거래등록ID
	NftCrdRegId  string    `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`                       //NFT카드등록ID
	TnsfMmbRegId string    `json:"transfer_member_reg_id" gorm:"column:tnsf_mmb_reg_id"`               //양도회원등록ID
	UdtkMmbRegId string    `json:"undertake_member_reg_id" gorm:"column:udtk_mmb_reg_id"`              //양수회원등록ID
	GftTrddy     time.Time `json:"gift_trdigday" gorm:"column:gft_trddy"`                              //선물거래일
	GftTrscStCd  string    `json:"gift_transaction_state_code" gorm:"column:gft_trsc_st_cd"`           //선물거래상태코드
	NftTknId     int       `json:"nft_token_id" gorm:"column:nft_tkn_id"`                              //NFT토큰ID
	GftTrscNo    string    `json:"gift_transaction_number" gorm:"column:gft_trsc_no"`                  //선물거래번호
}

// TableName : nft_crd_gft_trsc_info
func (NftCrdGftTrscInfo) TableName() string {
	return "nft_crd_gft_trsc_info"
}

// NftCrdImg : NFT 카드 이미지
type NftCrdImg struct {
	NftCrdRegId  string `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"` //NFT카드등록ID
	ImgResolCd   string `json:"img_resolu_code" gorm:"column:img_resol_cd"`                //이미지해상도코드
	ImgPhycPath  string `json:"img_physl_path" gorm:"column:img_phyc_path"`                //이미지물리경로
	ImgLogicPath string `json:"img_logic_path" gorm:"column:img_logic_path"`               //이미지논리경로
	Regdt        string `json:"registdate" gorm:"column:regdt"`                            //등록일
	Regr         string `json:"regusr" gorm:"column:regr"`                                 //등록자
	Moddt        string `json:"moddate" gorm:"column:moddt"`                               //수정일
	Modifr       string `json:"modusr" gorm:"column:modifr"`                               //수정자
}

// TableName : nft_crd_img
func (NftCrdImg) TableName() string {
	return "nft_crd_img"
}

// SmctrtInfo : 스마트컨트랙트정보
type SmctrtInfo struct {
	SmctrtRegId string    `json:"smartcontract_reg_id" gorm:"primary_key; column:smctrt_reg_id"` //스마트컨트랙트등록ID
	BlkchnDvCd  string    `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                //블록체인구분코드
	SmctrtCd    string    `json:"smartcontract_code" gorm:"column:smctrt_cd"`                    //스마트컨트랙트코드
	SmctrtNm    string    `json:"smartcontract_name" gorm:"column:smctrt_nm"`                    //스마트컨트랙트명
	SmctrtStCd  string    `json:"smartcontract_state_code" gorm:"column:smctrt_st_cd"`           //스마트컨트랙트상태코드
	TrsnId      string    `json:"transaction_id" gorm:"column:trsn_id"`                          //트랜잭션ID
	SmctrtAddr  string    `json:"smartcontract_address" gorm:"column:smctrt_addr"`               //스마트컨트랙트주소
	Regdt       time.Time `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr        string    `json:"regusr" gorm:"column:regr"`                                     //등록자
	Moddt       time.Time `json:"moddate" gorm:"column:moddt"`                                   //수정일
	Modifr      string    `json:"modusr" gorm:"column:modifr"`                                   //수정자
}

// TableName : smctrt_info
func (SmctrtInfo) TableName() string {
	return "smctrt_info"
}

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
