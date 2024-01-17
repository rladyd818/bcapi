package nft

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

// NftCrd : NFT카드
type NftCrd struct {
	NftCrdRegId        string         `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"`       //NFT카드등록ID
	NftCrdNo           string         `json:"nft_card_number" gorm:"column:nft_crd_no"`                        //NFT카드번호
	NftCrdIssNo        string         `json:"nft_card_issue_number" gorm:"column:nft_crd_iss_no"`              //NFT카드발행번호
	NftCrdIssSeq       int64          `json:"nft_card_issue_seq" gorm:"column:nft_crd_iss_seq"`                //NFT카드발행SEQ
	NftCrdDvCd         string         `json:"nft_card_div_code" gorm:"column:nft_crd_dv_cd"`                   //NFT카드구분코드
	NftCrdGrdCd        string         `json:"nft_card_grade_code" gorm:"column:nft_crd_grd_cd"`                //NFT카드등급코드
	NftCrdAfltCd       string         `json:"nft_card_affiliate_code" gorm:"column:nft_crd_aflt_cd"`           //NFT카드계열코드
	NftCrdNm           string         `json:"nft_card_name" gorm:"column:nft_crd_nm"`                          //NFT카드명
	NftCrdDestn        string         `json:"nft_card_desctn" gorm:"column:nft_crd_destn"`                     //NFT카드설명
	NftCrdStCd         string         `json:"nft_card_state_code" gorm:"column:nft_crd_st_cd"`                 //NFT카드상태코드
	BlkchnDvCd         string         `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                  //블록체인구분코드
	SmctrtRegId        string         `json:"smartcontract_reg_id" gorm:"column:smctrt_reg_id"`                //스마트컨트랙트등록ID
	TrsnId             string         `json:"transaction_id" gorm:"column:trsn_id"`                            //트랜잭션ID
	NftTknId           int64          `json:"nft_token_id" gorm:"column:nft_tkn_id"`                           //NFT토큰ID
	CurOwnrMmbRegId    string         `json:"current_owner_member_reg_id" gorm:"column:cur_ownr_mmb_reg_id"`   //현재소유자회원등록ID
	NftCrdHoldDvCd     string         `json:"nft_card_holding_div_code" gorm:"column:nft_crd_hold_dv_cd"`      //NFT카드보유구분코드
	UtltyCrdMontYn     string         `json:"utilty_card_mount_fg" gorm:"column:utlty_crd_mont_yn"`            //유틸리티카드장착여부
	UtltyCrdIstdt      sql.NullTime   `json:"utilty_card_installationdate" gorm:"column:utlty_crd_istdt"`      //유틸리티카드장착일
	UtltyCrdMontReledt sql.NullTime   `json:"utilty_card_mount_relesdate" gorm:"column:utlty_crd_mont_reledt"` //유틸리티카드장착해제일
	BizWltRegId        string         `json:"biz_wallet_reg_id" gorm:"column:biz_wlt_reg_id"`                  //업무지갑등록ID
	CmbnRcgnValue      string         `json:"combination_recognition_value" gorm:"column:cmbn_rcgn_value"`     //조합식별값
	CertKy             string         `json:"certfc_key" gorm:"column:cert_ky"`                                //인증키
	SaleNftCrdRegId    string         `json:"sl_nft_card_reg_id" gorm:"column:sale_nft_crd_reg_id"`            //판매NFT카드등록ID
	Regdt              time.Time      `json:"registdate" gorm:"column:regdt"`                                  //등록일
	Regr               string         `json:"regusr" gorm:"column:regr"`                                       //등록자
	Moddt              sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                     //수정일
	Modifr             sql.NullString `json:"modusr" gorm:"column:modifr"`                                     //수정자
}

// TableName : nft_crd
func (NftCrd) TableName() string {
	return "nft_crd"
}

// NftCrdImg : NFT 카드 이미지
type NftCrdImg struct {
	NftCrdRegId  string         `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"` //NFT카드등록ID
	ImgResolCd   string         `json:"img_resolu_code" gorm:"column:img_resol_cd"`                //이미지해상도코드
	ImgPhycPath  string         `json:"img_physl_path" gorm:"column:img_phyc_path"`                //이미지물리경로
	ImgLogicPath string         `json:"img_logic_path" gorm:"column:img_logic_path"`               //이미지논리경로
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                            //등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                                 //등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                               //수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                               //수정자
}

// TableName : nft_crd_img
func (NftCrdImg) TableName() string {
	return "nft_crd_img"
}

// NftUtltyCrdSettpInfo : NFT 유틸리티 카드 설정 정보
type NftUtltyCrdSettpInfo struct {
	NftUtltyCrdRegId string    `json:"nft_utilty_card_reg_id" gorm:"primary_key; column:nft_utlty_crd_reg_id"` //NFT유틸리티카드등록ID
	NftCrdRegId      string    `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`                           //NFT카드등록ID
	Regdt            time.Time `json:"registdate" gorm:"column:regdt"`                                         //등록일
	Regr             string    `json:"regusr" gorm:"column:regr"`                                              //등록자
}

// TableName : nft_utlty_crd_settp_info
func (NftUtltyCrdSettpInfo) TableName() string {
	return "nft_utlty_crd_settp_info"
}

// NftCrdTrscInfo : NFT 카드 거래 정보
type NftCrdTrscInfo struct {
	NftTrscRegId    string          `json:"nft_transaction_reg_id" gorm:"primary_key; column:nft_trsc_reg_id"` //NFT거래등록ID
	NftCrdRegId     string          `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`                      //NFT카드등록ID
	InoutDvCd       string          `json:"insouts_div_code" gorm:"column:inout_dv_cd"`                        //내외부구분코드
	TrscDvCd        string          `json:"transaction_div_code" gorm:"column:trsc_dv_cd"`                     //거래구분코드
	TnsfMmbRegId    string          `json:"transfer_member_reg_id" gorm:"column:tnsf_mmb_reg_id"`              //양도회원등록ID
	TnsfWltAddr     string          `json:"transfer_wallet_address" gorm:"column:tnsf_wlt_addr"`               //양도지갑주소
	UdtkMmbRegId    string          `json:"undertake_member_reg_id" gorm:"column:udtk_mmb_reg_id"`             //양수회원등록ID
	UdtkWltAddr     string          `json:"undertake_wallet_address" gorm:"column:udtk_wlt_addr"`              //양수지갑주소
	Trddy           time.Time       `json:"trdigday" gorm:"column:trddy"`                                      //거래일
	TrscCpldt       sql.NullTime    `json:"transaction_compdt" gorm:"column:trsc_cpldt"`                       //거래완료일
	NftTrscStCd     string          `json:"nft_transaction_state_code" gorm:"column:nft_trsc_st_cd"`           //NFT거래상태코드
	TrscBlkchnDvCd  string          `json:"transaction_blockchain_div_code" gorm:"column:trsc_blkchn_dv_cd"`   //거래블록체인구분코드
	TrscCoinTknCd   string          `json:"transaction_coin_token_code" gorm:"column:trsc_coin_tkn_cd"`        //거래코인토큰코드
	TrscCoinQnt     decimal.Decimal `json:"transaction_coin_quantity" gorm:"column:trsc_coin_qnt"`             //거래코인수량
	TrscCommCoinQnt decimal.Decimal `json:"transaction_commis_coin_quantity" gorm:"column:trsc_comm_coin_qnt"` //거래수수료코인수량
	TrscAmt         int64           `json:"transaction_amount" gorm:"column:trsc_amt"`                         //거래금액
	NftTknId        int64           `json:"nft_token_id" gorm:"column:nft_tkn_id"`                             //NFT토큰ID
	PchTrsnId       string          `json:"purchase_transaction_id" gorm:"column:pch_trsn_id"`                 //구매트랜잭션ID
	PlfrmTrmsComm   decimal.Decimal `json:"platform_tranmsn_commis" gorm:"column:plfrm_trms_comm"`             //플랫폼전송수수료
}

// TableName : nft_crd_trsc_info
func (NftCrdTrscInfo) TableName() string {
	return "nft_crd_trsc_info"
}

// NftCrdGftTrscInfo : NFT 카드 선물 거래 정보
type NftCrdGftTrscInfo struct {
	GftTrscRegId string    `json:"gift_transaction_reg_id" gorm:"primary_key; column:gft_trsc_reg_id"` //선물거래등록ID
	NftCrdRegId  string    `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`                       //NFT카드등록ID
	TnsfMmbRegId string    `json:"transfer_member_reg_id" gorm:"column:tnsf_mmb_reg_id"`               //양도회원등록ID
	UdtkMmbRegId string    `json:"undertake_member_reg_id" gorm:"column:udtk_mmb_reg_id"`              //양수회원등록ID
	GftTrddy     time.Time `json:"gift_trdigday" gorm:"column:gft_trddy"`                              //선물거래일
	GftTrscStCd  string    `json:"gift_transaction_state_code" gorm:"column:gft_trsc_st_cd"`           //선물거래상태코드
	NftTknId     int64     `json:"nft_token_id" gorm:"column:nft_tkn_id"`                              //NFT토큰ID
	GftTrscNo    string    `json:"gift_transaction_number" gorm:"column:gft_trsc_no"`                  //선물거래번호
}

// TableName : nft_crd_gft_trsc_info
func (NftCrdGftTrscInfo) TableName() string {
	return "nft_crd_gft_trsc_info"
}

// SmctrtInfo : 스마트컨트랙트정보
type SmctrtInfo struct {
	SmctrtRegId string         `json:"smartcontract_reg_id" gorm:"primary_key; column:smctrt_reg_id"` //스마트컨트랙트등록ID
	BlkchnDvCd  string         `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                //블록체인구분코드
	SmctrtCd    string         `json:"smartcontract_code" gorm:"column:smctrt_cd"`                    //스마트컨트랙트코드
	SmctrtNm    string         `json:"smartcontract_name" gorm:"column:smctrt_nm"`                    //스마트컨트랙트명
	SmctrtStCd  string         `json:"smartcontract_state_code" gorm:"column:smctrt_st_cd"`           //스마트컨트랙트상태코드
	TrsnId      string         `json:"transaction_id" gorm:"column:trsn_id"`                          //트랜잭션ID
	SmctrtAddr  string         `json:"smartcontract_address" gorm:"column:smctrt_addr"`               //스마트컨트랙트주소
	Regdt       time.Time      `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr        string         `json:"regusr" gorm:"column:regr"`                                     //등록자
	Moddt       sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                   //수정일
	Modifr      sql.NullString `json:"modusr" gorm:"column:modifr"`                                   //수정자
}

// TableName : smctrt_info
func (SmctrtInfo) TableName() string {
	return "smctrt_info"
}

// NftCrdPriceInfo : NFT카드가격정보
type NftCrdPriceInfo struct {
	BlkchnDvCd    string          `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"` //블록체인구분코드
	SaleCoinTknCd string          `json:"sl_coin_token_code" gorm:"column:sale_coin_tkn_cd"`           //판매코인토큰코드
	SaleCoinQnt   decimal.Decimal `json:"sl_coin_quantity" gorm:"column:sale_coin_qnt"`                //판매코인수량
	Regdt         time.Time       `json:"registdate" gorm:"column:regdt"`                              //등록일
	Regr          string          `json:"regusr" gorm:"column:regr"`                                   //등록자
	Moddt         sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                 //수정일
	Modifr        sql.NullString  `json:"modusr" gorm:"column:modifr"`                                 //수정자
}

// TableName : nft_crd_price_info
func (NftCrdPriceInfo) TableName() string {
	return "nft_crd_price_info"
}

// UninCrdMingInfo : 유니온카드민팅정보
type UninCrdMingInfo struct {
	UninCrdMingRegId string `json:"union_card_mintg_reg_id" gorm:"primary_key; column:unin_crd_ming_reg_id"` //유니온카드민팅등록ID
	NftCrdDvCd       string `json:"nft_card_div_code" gorm:"column:nft_crd_dv_cd"`                           //NFT카드구분코드
	NftCrdGrdCd      string `json:"nft_card_grade_code" gorm:"column:nft_crd_grd_cd"`                        //NFT카드등급코드
	NftCrdAfltCd     string `json:"nft_card_affiliate_code" gorm:"column:nft_crd_aflt_cd"`                   //NFT카드계열코드
	IssQnt           int    `json:"issue_quantity" gorm:"column:iss_qnt"`                                    //발행수량
	IssCpltQnt       int    `json:"issue_compl_quantity" gorm:"column:iss_cplt_qnt"`                         //발행완료수량
	NftNm            string `json:"nft_name" gorm:"column:nft_nm"`                                           //NFT명
	NftDestn         string `json:"nft_desctn" gorm:"column:nft_destn"`                                      //NFT설명
	CertKyPfx        string `json:"certfc_key_prfix" gorm:"column:cert_ky_pfx"`                              //인증키프리픽스
	IssNoPfx         string `json:"issue_number_prfix" gorm:"column:iss_no_pfx"`                             //발행번호프리픽스
	ImgFilePfx       string `json:"img_file_prfix" gorm:"column:img_file_pfx"`                               //이미지파일프리픽스
	SaleNftCrdRegId  string `json:"sl_nft_card_reg_id" gorm:"column:sale_nft_crd_reg_id"`                    //판매NFT카드등록ID
}

// TableName : union_card_mintg_info
func (UninCrdMingInfo) TableName() string {
	return "union_card_mintg_info"
}

// UninCrdMingJobInfo : 유니온카드민팅작업정보
type UninCrdMingJobInfo struct {
	UninCrdMingRegId string `json:"union_card_mintg_reg_id" gorm:"primary_key; column:unin_crd_ming_reg_id"` //유니온카드민팅등록ID
	Seq              int64  `json:"seq" gorm:"primary_key; column:seq"`                                      //SEQ
	NftMingStCd      string `json:"nft_mintg_state_code" gorm:"column:nft_ming_st_cd"`                       //NFT민팅상태코드
	CertKy           string `json:"certfc_key" gorm:"column:cert_ky"`                                        //인증키
	NftCrdNo         string `json:"nft_card_number" gorm:"column:nft_crd_no"`                                //NFT카드번호
	TrsnId           string `json:"transaction_id" gorm:"column:trsn_id"`                                    //트랜잭션ID
	NftTknId         string `json:"nft_token_id" gorm:"column:nft_tkn_id"`                                   //NFT토큰ID
	MingCpldt        string `json:"mintg_compdt" gorm:"column:ming_cpldt"`                                   //민팅완료일
}

// TableName : union_card_mintg_job_info
func (UninCrdMingJobInfo) TableName() string {
	return "union_card_mintg_job_info"
}

// SaleNftCrd : 판매NFT카드
type SaleNftCrd struct {
	SaleNftCrdRegId     string         `json:"sl_nft_card_reg_id" gorm:"primary_key; column:sale_nft_crd_reg_id"`             //판매NFT카드등록ID
	NftSaleNo           string         `json:"nft_sl_number" gorm:"primary_key; column:nft_sale_no"`                          //NFT판매번호
	NftCrdDvCd          string         `json:"nft_card_div_code" gorm:"primary_key; column:nft_crd_dv_cd"`                    //NFT카드구분코드
	NftCrdGrdCd         string         `json:"nft_card_grade_code" gorm:"primary_key; column:nft_crd_grd_cd"`                 //NFT카드등급코드
	SaleNm              string         `json:"sl_name" gorm:"primary_key; column:sale_nm"`                                    //판매명
	SaleStrdt           sql.NullTime   `json:"sl_startdt" gorm:"primary_key; column:sale_strdt"`                              //판매시작일
	SaleEnddt           sql.NullTime   `json:"sl_enddate" gorm:"primary_key; column:sale_enddt"`                              //판매종료일
	PatSaleYn           string         `json:"partial_sl_fg" gorm:"column:pat_sale_yn"`                                       //분할판매여부
	DcSaleYn            string         `json:"dc_sl_fg" gorm:"column:dc_sale_yn"`                                             //할인판매여부
	MmbSaleRsvYn        string         `json:"member_sl_reserve_fg" gorm:"column:mmb_sale_rsv_yn"`                            //회원판매예약여부
	SaleQnt             int64          `json:"sl_quantity" gorm:"column:sale_qnt"`                                            //판매수량
	SaleCpltQnt         int64          `json:"sl_compl_quantity" gorm:"column:sale_cplt_qnt"`                                 //판매완료수량
	CaovQnt             int64          `json:"carovr_quantity" gorm:"column:caov_qnt"`                                        //이월수량
	BefCaovQnt          int64          `json:"before_carovr_quantity" gorm:"column:bef_caov_qnt"`                             //전이월수량
	BefCaovCpltQnt      int64          `json:"before_carovr_compl_quantity" gorm:"column:bef_caov_cplt_qnt"`                  //전이월완료수량
	BefCaovExecYn       string         `json:"before_carovr_execu_fg" gorm:"primary_key; column:bef_caov_exec_yn"`            //전이월실행여부
	CaovSaleNftCrdRegId string         `json:"carovr_sl_nft_card_reg_id" gorm:"primary_key; column:caov_sale_nft_crd_reg_id"` //이월판매NFT카드등록ID
	TotSaleQnt          int64          `json:"tot_sl_quantity" gorm:"column:tot_sale_qnt"`                                    //총판매수량
	NftNm               string         `json:"nft_name" gorm:"column:nft_nm"`                                                 //NFT명
	NftDestn            string         `json:"nft_desctn" gorm:"column:nft_destn"`                                            //NFT설명
	SaleStCd            string         `json:"sl_state_code" gorm:"column:sale_st_cd"`                                        //판매상태코드
	SaleBlkchnDvCd      string         `json:"sl_blockchain_div_code" gorm:"column:sale_blkchn_dv_cd"`                        //판매블록체인구분코드
	SaleCoinTknCd       string         `json:"sl_coin_token_code" gorm:"column:sale_coin_tkn_cd"`                             //판매코인토큰코드
	SaleCoinTknQnt      string         `json:"sl_coin_token_quantity" gorm:"column:sale_coin_tkn_qnt"`                        //판매코인토큰수량
	SaleLegtDvCd        string         `json:"sl_leglter_div_code" gorm:"column:sale_legt_dv_cd"`                             //판매법정화폐구분코드
	SaleLegtPrice       int64          `json:"sl_leglter_price" gorm:"column:sale_legt_price"`                                //판매법정화폐가격
	SaleImgUrl          string         `json:"sl_img_url" gorm:"column:sale_img_url"`                                         //판매이미지URL
	Regdt               time.Time      `json:"registdate" gorm:"column:regdt"`                                                //등록일
	Regr                string         `json:"regusr" gorm:"column:regr"`                                                     //등록자
	Moddt               sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                                   //수정일
	Modifr              sql.NullString `json:"modusr" gorm:"column:modifr"`                                                   //수정자
	CartRegId           string         `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                        //카르텔등록ID
}

// TableName : sale_nft_crd
func (SaleNftCrd) TableName() string {
	return "sale_nft_crd"
}

// MafCrdItemCmbn : 마피아카드아이템조합
type MafCrdItemCmbn struct {
	MafCrdItemCmbnRegId string `json:"mafi_card_item_combination_reg_id" gorm:"primary_key; column:maf_crd_item_cmbn_reg_id"` //마피아카드아이템조합등록ID
	MafCrdItemCmbnNm    string `json:"mafi_card_item_combination_name" gorm:"column:maf_crd_item_cmbn_nm"`                    //마피아카드아이템조합명
	MafCrdItemCmbnStCd  string `json:"mafi_card_item_combination_state_code" gorm:"column:maf_crd_item_cmbn_st_cd"`           //마피아카드아이템조합상태코드
	MafCrdItemCmbnCd    string `json:"mafi_card_item_combination_code" gorm:"column:maf_crd_item_cmbn_cd"`                    //마피아카드아이템조합코드
}

// TableName : maf_crd_item_cmbn
func (MafCrdItemCmbn) TableName() string {
	return "maf_crd_item_cmbn"
}

// MafCrdItem : 마피아카드아이템
type MafCrdItem struct {
	MafCrdItemCmbnRegId string `json:"mafi_card_item_combination_reg_id" gorm:"primary_key; column:maf_crd_item_cmbn_reg_id"` //마피아카드아이템조합등록ID
	Seq                 int64  `json:"seq" gorm:"primary_key; column:seq"`                                                    //SEQ
	MafCrdItemCtgrCd    string `json:"mafi_card_item_catgy_code" gorm:"column:maf_crd_item_ctgr_cd"`                          //마피아카드아이템카테고리코드
}

// TableName : maf_crd_item
func (MafCrdItem) TableName() string {
	return "maf_crd_item"
}

// MafCrdItemImg : 마피아카드아이템이미지
type MafCrdItemImg struct {
	MafCrdItemCtgrCd string `json:"mafi_card_item_catgy_code" gorm:"primary_key; column:maf_crd_item_ctgr_cd"` //마피아카드아이템카테고리코드
	MafCrdItemCd     string `json:"mafi_card_item_code" gorm:"primary_key; column:maf_crd_item_cd"`            //마피아카드아이템코드
	ItemSeq          int64  `json:"item_seq" gorm:"primary_key; column:item_seq"`                              //아이템SEQ
	ImgNm            string `json:"img_name" gorm:"column:img_nm"`                                             //이미지명
}

// TableName : maf_crd_item_img
func (MafCrdItemImg) TableName() string {
	return "maf_crd_item_img"
}

// MafCrdMingItem : 마피아카드민팅아이템
type MafCrdMingItem struct {
	NftCrdRegId         string `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"`                             //NFT카드등록ID
	MafCrdItemCmbnRegId string `json:"mafi_card_item_combination_reg_id" gorm:"primary_key; column:maf_crd_item_cmbn_reg_id"` //마피아카드아이템조합등록ID
	Seq                 int64  `json:"seq" gorm:"primary_key; column:seq"`                                                    //SEQ
	MafCrdItemCtgrCd    string `json:"mafi_card_item_catgy_code" gorm:"primary_key; column:maf_crd_item_ctgr_cd"`             //마피아카드아이템카테고리코드
	MafCrdItemCd        string `json:"mafi_card_item_code" gorm:"primary_key; column:maf_crd_item_cd"`                        //마피아카드아이템코드
	ItemSeq             int64  `json:"item_seq" gorm:"primary_key; column:item_seq"`                                          //아이템SEQ
	MafCrdMingRegId     string `json:"mafi_card_mintg_reg_id" gorm:"column:maf_crd_ming_reg_id"`                              //마피아카드민팅등록ID}
}

// TableName : maf_crd_ming_item
func (MafCrdMingItem) TableName() string {
	return "maf_crd_ming_item"
}

// MafCrdMingInfo : 마피아카드민팅정보
type MafCrdMingInfo struct {
	MafCrdMingRegId      string `json:"mafi_card_mintg_reg_id" gorm:"primary_key; column:maf_crd_ming_reg_id"`  //마피아카드민팅등록ID
	NftCrdDvCd           string `json:"nft_card_div_code" gorm:"column:nft_crd_dv_cd"`                          //NFT카드구분코드
	NftCrdGrdCd          string `json:"nft_card_grade_code" gorm:"column:nft_crd_grd_cd"`                       //NFT카드등급코드
	NftCrdAfltCd         string `json:"nft_card_affiliate_code" gorm:"column:nft_crd_aflt_cd"`                  //NFT카드계열코드
	IssQnt               int64  `json:"issue_quantity" gorm:"column:iss_qnt"`                                   //발행수량
	IssCpltQnt           int64  `json:"issue_compl_quantity" gorm:"column:iss_cplt_qnt"`                        //발행완료수량
	NftNm                string `json:"nft_name" gorm:"column:nft_nm"`                                          //NFT명
	NftDestn             string `json:"nft_desctn" gorm:"column:nft_destn"`                                     //NFT설명
	CertKyPfx            string `json:"certfc_key_prfix" gorm:"column:cert_ky_pfx"`                             //인증키프리픽스
	IssNoPfx             string `json:"issue_number_prfix" gorm:"column:iss_no_pfx"`                            //발행번호프리픽스
	ImgFilePfx           string `json:"img_file_prfix" gorm:"column:img_file_pfx"`                              //이미지파일프리픽스
	SaleNftCrdRegId      string `json:"sl_nft_card_reg_id" gorm:"column:sale_nft_crd_reg_id"`                   //판매NFT카드등록ID
	BlkchnDvCd           string `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                         //블록체인구분코드
	SmctrtAddr           string `json:"smartcontract_address" gorm:"column:smctrt_addr"`                        //스마트컨트랙트주소
	CartNftKindRegId     string `json:"cartl_nft_kind_reg_id" gorm:"column:cart_nft_kind_reg_id"`               //카르텔NFT종류등록ID
	CartNftCtgrRegId     string `json:"cartl_nft_catgy_reg_id" gorm:"column:cart_nft_ctgr_reg_id"`              //카르텔NFT카테고리등록ID
	CartNftCtgrRefnValue string `json:"cartl_nft_catgy_reference_value" gorm:"column:cart_nft_ctgr_refn_value"` //카르텔NFT카테고리참조값
	CartRegId            string `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                 //카르텔등록ID
}

// TableName : maf_crd_ming_info
func (MafCrdMingInfo) TableName() string {
	return "maf_crd_ming_info"
}

// MafCrdMingCtgr : 마피아카드민팅카테고리
type MafCrdMingCtgr struct {
	CartNftKindRegId string    `json:"cartl_nft_kind_reg_id" gorm:"column:cart_nft_kind_reg_id"`  //카르텔NFT종류등록ID
	CartNftCtgrRegId string    `json:"cartl_nft_catgy_reg_id" gorm:"column:cart_nft_ctgr_reg_id"` //카르텔NFT카테고리등록ID
	RegSeq           int64     `json:"reg_seq" gorm:"column:reg_seq"`                             //등록SEQ
	ImgPath          string    `json:"img_path" gorm:"column:img_path"`                           //이미지경로
	JsonPath         string    `json:"json_path" gorm:"column:json_path"`                         //json경로
	CpltYn           string    `json:"compl_fg" gorm:"column:cplt_yn"`                            //완료여부
	Moddt            time.Time `json:"moddate" gorm:"column:moddt"`                               //수정일
	CrdNm            string    `json:"card_name" gorm:"column:crd_nm"`                            //카드명
	CrdDestn         string    `json:"card_desctn" gorm:"column:crd_destn"`                       //카드설명
}

// TableName : maf_crd_ming_ctgr
func (MafCrdMingCtgr) TableName() string {
	return "maf_crd_ming_ctgr"
}

// SaleDcInfo : 판매할인정보
type SaleDcInfo struct {
	SaleNftCrdRegId string         `json:"sl_nft_card_reg_id" gorm:"primary_key; column:sale_nft_crd_reg_id"` //판매NFT카드등록ID
	RegSeq          int64          `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                        //등록SEQ
	SaleDcDvCd      string         `json:"sl_dc_div_code" gorm:"column:sale_dc_dv_cd"`                        //판매할인구분코드
	SaleDcNm        string         `json:"sl_dc_name" gorm:"column:sale_dc_nm"`                               //판매할인명
	SaleDcStCd      string         `json:"sl_dc_state_code" gorm:"column:sale_dc_st_cd"`                      //판매할인상태코드
	Regdt           time.Time      `json:"registdate" gorm:"column:regdt"`                                    //등록일
	Regr            string         `json:"regusr" gorm:"column:regr"`                                         //등록자
	Moddt           sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                       //수정일
	Modifr          sql.NullString `json:"modusr" gorm:"column:modifr"`                                       //수정자
}

// TableName : sale_dc_info
func (SaleDcInfo) TableName() string {
	return "sale_dc_info"
}

// SalePriceDcInfo : 판매가격할인정보
type SalePriceDcInfo struct {
	SaleNftCrdRegId string          `json:"sl_nft_card_reg_id" gorm:"primary_key; column:sale_nft_crd_reg_id"` //판매NFT카드등록ID
	RegSeq          int64           `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                        //등록SEQ
	BlkchnDvCd      string          `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"`       //블록체인구분코드
	CoinTknCd       string          `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`            //코인토큰코드
	LegtDvCd        string          `json:"leglter_div_code" gorm:"primary_key; column:legt_dv_cd"`            //법정화폐구분코드
	DcSaleStrdt     time.Time       `json:"dc_sl_startdt" gorm:"column:dc_sale_strdt"`                         //할인판매시작일
	DcSaleEnddt     time.Time       `json:"dc_sl_enddate" gorm:"column:dc_sale_enddt"`                         //할인판매종료일
	SaleDcrt        decimal.Decimal `json:"sl_dicntrate" gorm:"column:sale_dcrt"`                              //판매할인율
	Regdt           time.Time       `json:"registdate" gorm:"column:regdt"`                                    //등록일
	Regr            string          `json:"regusr" gorm:"column:regr"`                                         //등록자
	Moddt           sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                       //수정일
	Modifr          sql.NullString  `json:"modusr" gorm:"column:modifr"`                                       //수정자
}

// TableName : sale_price_dc_info
func (SalePriceDcInfo) TableName() string {
	return "sale_price_dc_info"
}

// CartCtgrSaleInfo : 카르텔카테고리판매정보
type CartCtgrSaleInfo struct {
	SaleNftCrdRegId  string         `json:"sl_nft_card_reg_id" gorm:"primary_key; column:sale_nft_crd_reg_id"`      //판매NFT카드등록ID
	CartNftCtgrRegId string         `json:"cartl_nft_catgy_reg_id" gorm:"primary_key; column:cart_nft_ctgr_reg_id"` //카르텔NFT카테고리등록ID
	SaleQnt          int64          `json:"sl_quantity" gorm:"column:sale_qnt"`                                     //판매수량
	SaleCpltQnt      int64          `json:"sl_compl_quantity" gorm:"column:sale_cplt_qnt"`                          //판매완료수량
	CaovQnt          int64          `json:"carovr_quantity" gorm:"column:caov_qnt"`                                 //이월수량
	Regdt            time.Time      `json:"registdate" gorm:"column:regdt"`                                         //등록일
	Regr             string         `json:"regusr" gorm:"column:regr"`                                              //등록자
	Moddt            sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                            //수정일
	Modifr           sql.NullString `json:"modusr" gorm:"column:modifr"`                                            //수정자
}

// TableName : cart_ctgr_sale_info
func (CartCtgrSaleInfo) TableName() string {
	return "cart_ctgr_sale_info"
}

// SaleLegtPriceInfo : 판매법정화폐가격정보
type SaleLegtPriceInfo struct {
	SaleNftCrdRegId string         `json:"sl_nft_card_reg_id" gorm:"primary_key; column:sale_nft_crd_reg_id"` //판매NFT카드등록ID
	RegSeq          int64          `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                        //등록SEQ
	LegtDvCd        string         `json:"leglter_div_code" gorm:"primary_key; column:legt_dv_cd"`            //법정화폐구분코드
	SaleStrdt       time.Time      `json:"sl_startdt" gorm:"column:sale_strdt"`                               //판매시작일
	SaleEnddt       time.Time      `json:"sl_enddate" gorm:"column:sale_enddt"`                               //판매종료일
	SalePrice       int64          `json:"sl_price" gorm:"column:sale_price"`                                 //판매가격
	Regdt           time.Time      `json:"registdate" gorm:"column:regdt"`                                    //등록일
	Regr            string         `json:"regusr" gorm:"column:regr"`                                         //등록자
	Moddt           sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                       //수정일
	Modifr          sql.NullString `json:"modusr" gorm:"column:modifr"`                                       //수정자
}

// TableName : sale_legt_price_info
func (SaleLegtPriceInfo) TableName() string {
	return "sale_legt_price_info"
}

// SaleLegtPriceDcInfo : 판매법정화폐가격할인정보
type SaleLegtPriceDcInfo struct {
	SaleNftCrdRegId string         `json:"sl_nft_card_reg_id" gorm:"primary_key; column:sale_nft_crd_reg_id"` //판매NFT카드등록ID
	RegSeq          int64          `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                        //등록SEQ
	LegtDvCd        string         `json:"leglter_div_code" gorm:"primary_key; column:legt_dv_cd"`            //법정화폐구분코드
	DcStrdt         time.Time      `json:"dc_startdt" gorm:"column:dc_strdt"`                                 //할인시작일
	DcEnddt         time.Time      `json:"dc_enddate" gorm:"column:dc_enddt"`                                 //할인종료일
	Dcrt            int64          `json:"dicntrate" gorm:"column:dcrt"`                                      //할인율
	Regdt           time.Time      `json:"registdate" gorm:"column:regdt"`                                    //등록일
	Regr            string         `json:"regusr" gorm:"column:regr"`                                         //등록자
	Moddt           sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                       //수정일
	Modifr          sql.NullString `json:"modusr" gorm:"column:modifr"`                                       //수정자
}

// TableName : sale_legt_price_dc_info
func (SaleLegtPriceDcInfo) TableName() string {
	return "sale_legt_price_dc_info"
}

// SaleRsvMmb : 판매예약회원
type SaleRsvMmb struct {
	SaleNftCrdRegId string    `json:"sl_nft_card_reg_id" gorm:"column:sale_nft_crd_reg_id"` //판매NFT카드등록ID
	MmbRegId        string    `json:"member_reg_id" gorm:"column:mmb_reg_id"`               //회원등록ID
	Regdt           time.Time `json:"registdate" gorm:"column:regdt"`                       //등록일
}

// TableName : sale_rsv_mmb
func (SaleRsvMmb) TableName() string {
	return "sale_rsv_mmb"
}

// SaleRsvMmbFileUpld : 판매예약회원파일업로드
type SaleRsvMmbFileUpld struct {
	AdmnRegId             string    `json:"admin_reg_id" gorm:"primary_key; column:admn_reg_id"`                             //관리자등록ID
	RegSeq                int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                                      //등록SEQ
	SaleNftCrdRegId       string    `json:"sl_nft_card_reg_id" gorm:"column:sale_nft_crd_reg_id"`                            //판매NFT카드등록ID
	MmbRegId              string    `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                          //회원등록ID
	SaleRsvMmbFileRegStCd string    `json:"sl_reserve_member_file_reg_state_code" gorm:"column:sale_rsv_mmb_file_reg_st_cd"` //판매예약회원파일등록상태코드
	Regdt                 time.Time `json:"registdate" gorm:"column:regdt"`                                                  //등록일
}

// TableName : sale_rsv_mmb_file_upld
func (SaleRsvMmbFileUpld) TableName() string {
	return "sale_rsv_mmb_file_upld"
}

// StkPlcy : 스테이킹정책
type StkPlcy struct {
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

// TableName : stk_plcy
func (StkPlcy) TableName() string {
	return "stk_plcy"
}

// StkRwrdPlcy : 스테이킹보상정책
type StkRwrdPlcy struct {
	BlkchnDvCd  string          `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"`   //블록체인구분코드
	CoinTknCd   string          `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`        //코인토큰코드
	NftCrdGrdCd string          `json:"nft_card_grade_code" gorm:"primary_key; column:nft_crd_grd_cd"` //NFT카드등급코드
	RegSeq      int64           `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                    //등록SEQ
	HallStrdt   time.Time       `json:"halflf_startdt" gorm:"column:hall_strdt"`                       //반감기시작일
	HallEnddt   time.Time       `json:"halflf_enddate" gorm:"column:hall_enddt"`                       //반감기종료일
	RwrdCoinQnt decimal.Decimal `json:"reward_coin_quantity" gorm:"column:rwrd_coin_qnt"`              //보상코인수량
	Regdt       time.Time       `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr        string          `json:"regusr" gorm:"column:regr"`                                     //등록자
	Moddt       sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                   //수정일
	Modifr      sql.NullString  `json:"modusr" gorm:"column:modifr"`                                   //수정자
}

// TableName : stk_rwrd_plcy
func (StkRwrdPlcy) TableName() string {
	return "stk_rwrd_plcy"
}

// // CartStkPlcy : 카르텔스테이킹정책
// type CartStkPlcy struct {
// 	CartRegId      string          `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                       //카르텔등록ID
// 	BlkchnDvCd     string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`               //블록체인구분코드
// 	CoinTknCd      string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                    //코인토큰코드
// 	SmctrtRegId    string          `json:"smartcontract_reg_id" gorm:"column:smctrt_reg_id"`             //스마트컨트랙트등록ID
// 	RwrdLimtYn     string          `json:"reward_limit_fg" gorm:"column:rwrd_limt_yn"`                   //보상제한여부
// 	MaxRwrdCoinQnt decimal.Decimal `json:"maximum_reward_coin_quantity" gorm:"column:max_rwrd_coin_qnt"` //최대보상코인수량
// 	CurRwrdCoinQnt decimal.Decimal `json:"current_reward_coin_quantity" gorm:"column:cur_rwrd_coin_qnt"` //현재보상코인수량
// 	Regdt          time.Time       `json:"registdate" gorm:"column:regdt"`                               //등록일
// 	Regr           string          `json:"regusr" gorm:"column:regr"`                                    //등록자
// 	Moddt          sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                  //수정일
// 	Modifr         sql.NullString  `json:"modusr" gorm:"column:modifr"`                                  //수정자
// }

// // TableName : cart_stk_plcy
// func (CartStkPlcy) TableName() string {
// 	return "cart_stk_plcy"
// }

// // CartStkRwrdPlcy : 카르텔스테이킹보상정책
// type CartStkRwrdPlcy struct {
// 	CartRegId        string          `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                   //카르텔등록ID
// 	BlkchnDvCd       string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`           //블록체인구분코드
// 	CoinTknCd        string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                //코인토큰코드
// 	CartNftKindRegId string          `json:"cartl_nft_kind_reg_id" gorm:"column:cart_nft_kind_reg_id"` //카르텔NFT종류등록ID
// 	RegSeq           int64           `json:"reg_seq" gorm:"column:reg_seq"`                            //등록SEQ
// 	HallStrdt        time.Time       `json:"halflf_startdt" gorm:"column:hall_strdt"`                  //반감기시작일
// 	HallEnddt        time.Time       `json:"halflf_enddate" gorm:"column:hall_enddt"`                  //반감기종료일
// 	RwrdCoinQnt      decimal.Decimal `json:"reward_coin_quantity" gorm:"column:rwrd_coin_qnt"`         //보상코인수량
// 	Regdt            time.Time       `json:"registdate" gorm:"column:regdt"`                           //등록일
// 	Regr             string          `json:"regusr" gorm:"column:regr"`                                //등록자
// 	Moddt            sql.NullTime    `json:"moddate" gorm:"column:moddt"`                              //수정일
// 	Modifr           sql.NullString  `json:"modusr" gorm:"column:modifr"`                              //수정자
// }

// // TableName : cart_stk_rwrd_plcy
// func (CartStkRwrdPlcy) TableName() string {
// 	return "cart_stk_rwrd_plcy"
// }

// // MmbCartNftStkHist : 회원카르텔NFT스테이킹이력
// type MmbCartNftStkHist struct {
// 	MmbRegId     string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`           //회원등록ID
// 	CartNftRegId string         `json:"cartl_nft_reg_id" gorm:"column:cart_nft_reg_id"`   //카르텔NFT등록ID
// 	RegSeq       int64          `json:"reg_seq" gorm:"column:reg_seq"`                    //등록SEQ
// 	NftStkStCd   string         `json:"nft_stakg_state_code" gorm:"column:nft_stk_st_cd"` //NFT스테이킹상태코드
// 	StkRegdt     time.Time      `json:"stakg_registdate" gorm:"column:stk_regdt"`         //스테이킹등록일
// 	StkReledt    time.Time      `json:"stakg_relesdate" gorm:"column:stk_reledt"`         //스테이킹해제일
// 	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                   //등록일
// 	Regr         string         `json:"regusr" gorm:"column:regr"`                        //등록자
// 	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                      //수정일
// 	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                      //수정자
// }

// // TableName : mmb_cart_nft_stk_hist
// func (MmbCartNftStkHist) TableName() string {
// 	return "mmb_cart_nft_stk_hist"
// }

// // MmbNftStkRwrd : 회원NFT스테이킹보상
// type MmbNftStkRwrd struct {
// 	MmbRegId       string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                     //회원등록ID
// 	NftCrdRegId    string          `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`               //NFT카드등록ID
// 	RwrdRegId      string          `json:"reward_reg_id" gorm:"column:rwrd_reg_id"`                    //보상등록ID
// 	StkRwrdStCd    string          `json:"stakg_reward_state_code" gorm:"column:stk_rwrd_st_cd"`       //스테이킹보상상태코드
// 	NftTknId       int64           `json:"nft_token_id" gorm:"column:nft_tkn_id"`                      //NFT토큰ID
// 	RwrdBlkchnDvCd string          `json:"reward_blockchain_div_code" gorm:"column:rwrd_blkchn_dv_cd"` //보상블록체인구분코드
// 	RwrdCoinTknCd  string          `json:"reward_coin_token_code" gorm:"column:rwrd_coin_tkn_cd"`      //보상코인토큰코드
// 	RwrdCoinQnt    decimal.Decimal `json:"reward_coin_quantity" gorm:"column:rwrd_coin_qnt"`           //보상코인수량
// 	RwrdWltAddr    string          `json:"reward_wallet_address" gorm:"column:rwrd_wlt_addr"`          //보상지갑주소
// 	Regdt          time.Time       `json:"registdate" gorm:"column:regdt"`                             //등록일
// 	Regr           string          `json:"regusr" gorm:"column:regr"`                                  //등록자
// 	PaymReqdt      time.Time       `json:"pmt_requestdate" gorm:"column:paym_reqdt"`                   //지급요청일
// 	PaymCpldt      sql.NullTime    `json:"pmt_compdt" gorm:"column:paym_cpldt"`                        //지급완료일
// 	PaymChgdt      sql.NullTime    `json:"pmt_chgdate" gorm:"column:paym_chgdt"`                       //지급변경일
// }

// // TableName : mmb_nft_stk_rwrd
// func (MmbNftStkRwrd) TableName() string {
// 	return "mmb_nft_stk_rwrd"
// }

// UninCrdImgJobStat : 유니온카드이미지작업현황
type UninCrdImgJobStat struct {
	NftCrdGrdCd string    `json:"nft_card_grade_code" gorm:"primary_key; column:nft_crd_grd_cd"` //NFT카드등급코드
	JobTotQnt   int64     `json:"job_tot_quantity" gorm:"column:job_tot_qnt"`                    //작업총수량
	JobCurQnt   int64     `json:"job_current_quantity" gorm:"column:job_cur_qnt"`                //작업현재수량
	Moddt       time.Time `json:"moddate" gorm:"column:moddt"`                                   //수정일
}

// TableName : unin_crd_img_job_stat
func (UninCrdImgJobStat) TableName() string {
	return "unin_crd_img_job_stat"
}

// UninCrdImgCtgr : 유니온카드이미지카테고리
type UninCrdImgCtgr struct {
	NftCrdGrdCd string `json:"nft_card_grade_code" gorm:"primary_key; column:nft_crd_grd_cd"` //NFT카드등급코드
	CtgrNm      string `json:"catgy_name" gorm:"primary_key; column:ctgr_nm"`                 //카테고리명
	LyrNo       int64  `json:"layer_number" gorm:"column:lyr_no"`                             //레이어번호
}

// TableName : unin_crd_img_ctgr
func (UninCrdImgCtgr) TableName() string {
	return "unin_crd_img_ctgr"
}

// UninCrdImgFile : 유니온카드이미지파일
type UninCrdImgFile struct {
	NftCrdGrdCd string `json:"nft_card_grade_code" gorm:"primary_key; column:nft_crd_grd_cd"` //NFT카드등급코드
	CtgrNm      string `json:"catgy_name" gorm:"primary_key; column:ctgr_nm"`                 //카테고리명
	FileNm      string `json:"file_name" gorm:"primary_key; column:file_nm"`                  //파일명
	FilePath    string `json:"file_path" gorm:"column:file_path"`                             //파일경로
}

// TableName : unin_crd_img_file
func (UninCrdImgFile) TableName() string {
	return "unin_crd_img_file"
}

// UninCrdJobNftInfo : 유니온카드작업NFT정보
type UninCrdJobNftInfo struct {
	NftCrdRegId   string       `json:"nft_card_reg_id" gorm:"primary_key; column:nft_crd_reg_id"` //NFT카드등록ID
	ChgBefImgPath string       `json:"chg_before_img_path" gorm:"column:chg_bef_img_path"`        //변경전이미지경로
	ChgAfImgPath  string       `json:"chg_after_img_path" gorm:"column:chg_af_img_path"`          //변경후이미지경로
	ImgHash       string       `json:"img_hsh" gorm:"column:img_hash"`                            //이미지해시
	RflcYn        string       `json:"reflection_fg" gorm:"column:rflc_yn"`                       //반영여부
	Regdt         time.Time    `json:"registdate" gorm:"column:regdt"`                            //등록일
	Moddt         sql.NullTime `json:"moddate" gorm:"column:moddt"`                               //수정일
}

// TableName : unin_crd_job_nft_info
func (UninCrdJobNftInfo) TableName() string {
	return "unin_crd_job_nft_info"
}

// CartNftMingInfo : 카르텔NFT민팅정보
type CartNftMingInfo struct {
	CartNftMingRegId    string         `json:"cartl_nft_mintg_reg_id" gorm:"primary_key; column:cart_nft_ming_reg_id"` //카르텔NFT민팅등록ID
	CartRegId           string         `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                 //카르텔등록ID
	CartNftKindRegId    string         `json:"cartl_nft_kind_reg_id" gorm:"column:cart_nft_kind_reg_id"`               //카르텔NFT종류등록ID
	CartNftCtgrRegId    string         `json:"cartl_nft_catgy_reg_id" gorm:"column:cart_nft_ctgr_reg_id"`              //카르텔NFT카테고리등록ID
	SmctrtRegId         string         `json:"smartcontract_reg_id" gorm:"column:smctrt_reg_id"`                       //스마트컨트랙트등록ID
	CartNftMingNo       string         `json:"cartl_nft_mintg_number" gorm:"column:cart_nft_ming_no"`                  //카르텔NFT민팅번호
	CartNftMingNm       string         `json:"cartl_nft_mintg_name" gorm:"column:cart_nft_ming_nm"`                    //카르텔NFT민팅명
	CartNftMingDestn    string         `json:"cartl_nft_mintg_desctn" gorm:"column:cart_nft_ming_destn"`               //카르텔NFT민팅설명
	BlkchnDvCd          string         `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                         //블록체인구분코드
	CartNftMingStCd     string         `json:"cartl_nft_mintg_state_code" gorm:"column:cart_nft_ming_st_cd"`           //카르텔NFT민팅상태코드
	NftMingDvCd         string         `json:"nft_mintg_div_code" gorm:"column:nft_ming_dv_cd"`                        //NFT민팅구분코드
	NftFileCreDvCd      string         `json:"nft_file_creation_div_code" gorm:"column:nft_file_cre_dv_cd"`            //NFT파일생성구분코드
	NftFileStogDvCd     string         `json:"nft_file_stoge_div_code" gorm:"column:nft_file_stog_dv_cd"`              //NFT파일저장소구분코드
	NftFileWdthLen      string         `json:"nft_file_width_length" gorm:"column:nft_file_wdth_len"`                  //NFT파일가로길이
	NftFileVrtnLen      string         `json:"nft_file_verticalness_length" gorm:"column:nft_file_vrtn_len"`           //NFT파일세로길이
	TotMingCunt         int64          `json:"tot_mintg_count" gorm:"column:tot_ming_cunt"`                            //총민팅개수
	MingCpltCunt        int64          `json:"mintg_compl_count" gorm:"column:ming_cplt_cunt"`                         //민팅완료개수
	CartNftMingJsnNm    string         `json:"cartl_nft_mintg_json_name" gorm:"column:cart_nft_ming_jsn_nm"`           //카르텔NFT민팅JSON명
	CartNftMingJsnDestn string         `json:"cartl_nft_mintg_json_desctn" gorm:"column:cart_nft_ming_jsn_destn"`      //카르텔NFT민팅JSON설명
	Regdt               time.Time      `json:"registdate" gorm:"column:regdt"`                                         // 등록일
	Regr                string         `json:"regusr" gorm:"column:regr"`                                              // 등록자
	Moddt               sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                            // 수정일
	Modifr              sql.NullString `json:"modusr" gorm:"column:modifr"`                                            // 수정자
}

// TableName : cart_nft_ming_info
func (CartNftMingInfo) TableName() string {
	return "cart_nft_ming_info"
}

// CartMingNftItemCmbnSettp : 카르텔민팅NFT아이템조합설정
type CartMingNftItemCmbnSettp struct {
	CartNftMingRegId     string          `json:"cartl_nft_mintg_reg_id" gorm:"primary_key; column:cart_nft_ming_reg_id"`                 //카르텔NFT민팅등록ID
	CartNftItemCmbnRegId string          `json:"cartl_nft_item_combination_reg_id" gorm:"primary_key; column:cart_nft_item_cmbn_reg_id"` //카르텔NFT아이템조합등록ID
	Prbt                 decimal.Decimal `json:"probability" gorm:"column:prbt"`                                                         //확률
	Regdt                time.Time       `json:"registdate" gorm:"column:regdt"`                                                         // 등록일
	Regr                 string          `json:"regusr" gorm:"column:regr"`                                                              // 등록자
}

// TableName : cart_ming_nft_item_cmbn_settp
func (CartMingNftItemCmbnSettp) TableName() string {
	return "cart_ming_nft_item_cmbn_settp"
}

// CartNftItemCmbnInfo : 카르텔NFT아이템조합정보
type CartNftItemCmbnInfo struct {
	CartNftItemCmbnRegId string         `json:"cartl_nft_item_combination_reg_id" gorm:"column:cart_nft_item_cmbn_reg_id"`    //카르텔NFT아이템조합등록ID
	CartNftMingRegId     string         `json:"cartl_nft_mintg_reg_id" gorm:"column:cart_nft_ming_reg_id"`                    //카르텔NFT민팅등록ID
	CartNftItemCmbnNm    string         `json:"cartl_nft_item_combination_name" gorm:"column:cart_nft_item_cmbn_nm"`          //카르텔NFT아이템조합명
	CartNftItemCmbnStCd  string         `json:"cartl_nft_item_combination_state_code" gorm:"column:cart_nft_item_cmbn_st_cd"` //카르텔NFT아이템조합상태코드
	CartNftItemCmbnNo    string         `json:"cartl_nft_item_combination_number" gorm:"column:cart_nft_item_cmbn_no"`        //카르텔NFT아이템조합번호
	CartNftItemCmbnDvCd  string         `json:"cartl_nft_item_combination_div_code" gorm:"column:cart_nft_item_cmbn_dv_cd"`   //카르텔NFT아이템조합구분코드
	Regdt                time.Time      `json:"registdate" gorm:"column:regdt"`                                               // 등록일
	Regr                 string         `json:"regusr" gorm:"column:regr"`                                                    // 등록자
	Moddt                sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                                  // 수정일
	Modifr               sql.NullString `json:"modusr" gorm:"column:modifr"`                                                  // 수정자
}

// TableName : cart_nft_item_cmbn_info
func (CartNftItemCmbnInfo) TableName() string {
	return "cart_nft_item_cmbn_info"
}

// CartNftMingCmbnCnntInfo : 카르텔NFT민팅조합연결정보
type CartNftMingCmbnCnntInfo struct {
	CartNftItemCmbnRegId string          `json:"cartl_nft_item_combination_reg_id" gorm:"primary_key; column:cart_nft_item_cmbn_reg_id"` //카르텔NFT아이템조합등록ID
	CartNftMingCtgrRegId string          `json:"cartl_nft_mintg_catgy_reg_id" gorm:"primary_key; column:cart_nft_ming_ctgr_reg_id"`      //카르텔NFT민팅카테고리등록ID
	Prbt                 decimal.Decimal `json:"probability" gorm:"column:prbt"`                                                         //확률
	Regdt                time.Time       `json:"registdate" gorm:"column:regdt"`                                                         // 등록일
	Regr                 string          `json:"regusr" gorm:"column:regr"`                                                              // 등록자
}

// TableName : cart_nft_ming_cmbn_cnnt_info
func (CartNftMingCmbnCnntInfo) TableName() string {
	return "cart_nft_ming_cmbn_cnnt_info"
}

// CartNftMingCtgrInfo : 카르텔NFT민팅카테고리정보
type CartNftMingCtgrInfo struct {
	CartNftMingCtgrRegId string         `json:"cartl_nft_mintg_catgy_reg_id" gorm:"primary_key; column:cart_nft_ming_ctgr_reg_id"` //카르텔NFT민팅카테고리등록ID
	CartNftMingRegId     string         `json:"cartl_nft_mintg_reg_id" gorm:"column:cart_nft_ming_reg_id"`                         //카르텔NFT민팅등록ID
	MingCtgrNo           string         `json:"mintg_catgy_number" gorm:"column:ming_ctgr_no"`                                     //민팅카테고리번호
	MingCtgrNm           string         `json:"mintg_catgy_name" gorm:"column:ming_ctgr_nm"`                                       //민팅카테고리명
	MingCtgrStCd         string         `json:"mintg_catgy_state_code" gorm:"column:ming_ctgr_st_cd"`                              //민팅카테고리상태코드
	MingCtgrEngNm        string         `json:"mintg_catgy_eng_name" gorm:"column:ming_ctgr_eng_nm"`                               //민팅카테고리영문명
	MingCtgrRcgnValue    string         `json:"mintg_catgy_recognition_value" gorm:"column:ming_ctgr_rcgn_value"`                  //민팅카테고리식별값
	SrtSeq               string         `json:"sort_seqen" gorm:"column:srt_seq"`                                                  //정렬순서
	Regdt                time.Time      `json:"registdate" gorm:"column:regdt"`                                                    // 등록일
	Regr                 string         `json:"regusr" gorm:"column:regr"`                                                         // 등록자
	Moddt                sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                                       // 수정일
	Modifr               sql.NullString `json:"modusr" gorm:"column:modifr"`                                                       // 수정자
}

// TableName : cart_nft_ming_ctgr_info
func (CartNftMingCtgrInfo) TableName() string {
	return "cart_nft_ming_ctgr_info"
}

// CartNftMingCtgrItemCnntInfo : 카르텔NFT민팅카테고리아이템연결정보
type CartNftMingCtgrItemCnntInfo struct {
	CartNftMingCtgrRegId string          `json:"cartl_nft_mintg_catgy_reg_id" gorm:"primary_key; column:cart_nft_ming_ctgr_reg_id"` //카르텔NFT민팅카테고리등록ID
	CartNftItemRegId     string          `json:"cartl_nft_item_reg_id" gorm:"primary_key; column:cart_nft_item_reg_id"`             //카르텔NFT아이템등록ID
	Prbt                 decimal.Decimal `json:"probability" gorm:"column:prbt"`                                                    //확률
	Regdt                time.Time       `json:"registdate" gorm:"column:regdt"`                                                    // 등록일
	Regr                 string          `json:"regusr" gorm:"column:regr"`                                                         // 등록자
}

// TableName : cart_nft_ming_ctgr_item_cnnt_info
func (CartNftMingCtgrItemCnntInfo) TableName() string {
	return "cart_nft_ming_ctgr_item_cnnt_info"
}

// CartNftItemInfo : 카르텔NFT아이템정보
type CartNftItemInfo struct {
	CartNftItemRegId     string         `json:"cartl_nft_item_reg_id" gorm:"primary_key; column:cart_nft_item_reg_id"`   //카르텔NFT아이템등록ID
	CartNftMingRegId     string         `json:"cartl_nft_mintg_reg_id" gorm:"column:cart_nft_ming_reg_id"`               //카르텔NFT민팅등록ID
	CartNftItemNo        string         `json:"cartl_nft_item_number" gorm:"column:cart_nft_item_no"`                    //카르텔NFT아이템번호
	CartNftItemNm        string         `json:"cartl_nft_item_name" gorm:"column:cart_nft_item_nm"`                      //카르텔NFT아이템명
	CartNftItemDestn     string         `json:"cartl_nft_item_desctn" gorm:"column:cart_nft_item_destn"`                 //카르텔NFT아이템설명
	CartNftItemStCd      string         `json:"cartl_nft_item_state_code" gorm:"column:cart_nft_item_st_cd"`             //카르텔NFT아이템상태코드
	CartNftItemEngNm     string         `json:"cartl_nft_item_eng_name" gorm:"column:cart_nft_item_eng_nm"`              //카르텔NFT아이템영문명
	CartNftItemRcgnValue string         `json:"cartl_nft_item_recognition_value" gorm:"column:cart_nft_item_rcgn_value"` //카르텔NFT아이템식별값
	SrtSeq               string         `json:"sort_seqen" gorm:"column:srt_seq"`                                        //정렬순서
	Regdt                time.Time      `json:"registdate" gorm:"column:regdt"`                                          // 등록일
	Regr                 string         `json:"regusr" gorm:"column:regr"`                                               // 등록자
	Moddt                sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                             // 수정일
	Modifr               sql.NullString `json:"modusr" gorm:"column:modifr"`                                             // 수정자
}

// TableName : cart_nft_item_info
func (CartNftItemInfo) TableName() string {
	return "cart_nft_item_info"
}

// CartNftItemImgInfo : 카르텔NFT아이템이미지정보
type CartNftItemImgInfo struct {
	CartNftItemRegId string         `json:"cartl_nft_item_reg_id" gorm:"primary_key; column:cart_nft_item_reg_id"` //카르텔NFT아이템등록ID
	ImgResolCd       string         `json:"img_resolu_code" gorm:"column:img_resol_cd"`                            //이미지해상도코드
	ImgNm            string         `json:"img_name" gorm:"column:img_nm"`                                         //이미지명
	ImgLogicPath     string         `json:"img_logic_path" gorm:"column:img_logic_path"`                           //이미지논리경로
	ImgPhycPath      string         `json:"img_physl_path" gorm:"column:img_phyc_path"`                            //이미지물리경로
	Regdt            time.Time      `json:"registdate" gorm:"column:regdt"`                                        // 등록일
	Regr             string         `json:"regusr" gorm:"column:regr"`                                             // 등록자
	Moddt            sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                           // 수정일
	Modifr           sql.NullString `json:"modusr" gorm:"column:modifr"`                                           // 수정자
}

// TableName : cart_nft_item_img_info
func (CartNftItemImgInfo) TableName() string {
	return "cart_nft_item_img_info"
}

// CartMingNftItemCmbnSettpPrbt : 카르텔민팅NFT아이템조합설정확률
type CartMingNftItemCmbnSettpPrbt struct {
	CartNftMingRegId     string    `json:"cartl_nft_mintg_reg_id" gorm:"primary_key; column:cart_nft_ming_reg_id"`                 //카르텔NFT민팅등록ID
	CartNftItemCmbnRegId string    `json:"cartl_nft_item_combination_reg_id" gorm:"primary_key; column:cart_nft_item_cmbn_reg_id"` //카르텔NFT아이템조합등록ID
	RegSeq               int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                                             //등록SEQ
	Regdt                time.Time `json:"registdate" gorm:"column:regdt"`                                                         // 등록일
	Regr                 string    `json:"regusr" gorm:"column:regr"`                                                              // 등록자
}

// TableName : cart_ming_nft_item_cmbn_settp_prbt
func (CartMingNftItemCmbnSettpPrbt) TableName() string {
	return "cart_ming_nft_item_cmbn_settp_prbt"
}

// CartNftMingCmbnCnntInfoPrbt : 카르텔NFT민팅조합연결정보확률
type CartNftMingCmbnCnntInfoPrbt struct {
	CartNftItemCmbnRegId string    `json:"cartl_nft_item_combination_reg_id" gorm:"primary_key; column:cart_nft_item_cmbn_reg_id"` //카르텔NFT아이템조합등록ID
	CartNftMingCtgrRegId string    `json:"cartl_nft_mintg_catgy_reg_id" gorm:"primary_key; column:cart_nft_ming_ctgr_reg_id"`      //카르텔NFT민팅카테고리등록ID
	RegSeq               int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                                             //등록SEQ
	Regdt                time.Time `json:"registdate" gorm:"column:regdt"`                                                         // 등록일
	Regr                 string    `json:"regusr" gorm:"column:regr"`                                                              // 등록자
}

// TableName : cart_nft_ming_cmbn_cnnt_info_prbt
func (CartNftMingCmbnCnntInfoPrbt) TableName() string {
	return "cart_nft_ming_cmbn_cnnt_info_prbt"
}

// CartNftMingCtgrItemCnntPrbt : 카르텔NFT민팅카테고리아이템연결확률
type CartNftMingCtgrItemCnntPrbt struct {
	CartNftMingCtgrRegId string    `json:"cartl_nft_mintg_catgy_reg_id" gorm:"primary_key; column:cart_nft_ming_ctgr_reg_id"` //카르텔NFT민팅카테고리등록ID
	CartNftItemRegId     string    `json:"cartl_nft_item_reg_id" gorm:"primary_key; column:cart_nft_item_reg_id"`             //카르텔NFT아이템등록ID
	RegSeq               int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                                        //등록SEQ
	Regdt                time.Time `json:"registdate" gorm:"column:regdt"`                                                    // 등록일
	Regr                 string    `json:"regusr" gorm:"column:regr"`                                                         // 등록자
}

// TableName : cart_nft_ming_ctgr_item_cnnt_prbt
func (CartNftMingCtgrItemCnntPrbt) TableName() string {
	return "cart_nft_ming_ctgr_item_cnnt_prbt"
}

// CartNftItemImg : 카르텔NFT아이템이미지 -> 미사용
type CartNftItemImg struct {
	CartNftItemRegId  string         `json:"cartl_nft_item_reg_id" gorm:"primary_key; column:cart_nft_item_reg_id"`   //카르텔NFT아이템등록ID
	CartNftItemImgSeq int64          `json:"cartl_nft_item_img_seq" gorm:"primary_key; column:cart_nft_item_img_seq"` //카르텔NFT아이템이미지SEQ
	ImgNm             string         `json:"img_name" gorm:"column:img_nm"`                                           //이미지명
	ImgLogicPath      string         `json:"img_logic_path" gorm:"column:img_logic_path"`                             //이미지논리경로
	ImgPhycPath       string         `json:"img_physl_path" gorm:"column:img_phyc_path"`                              //이미지물리경로
	Regdt             time.Time      `json:"registdate" gorm:"column:regdt"`                                          // 등록일
	Regr              string         `json:"regusr" gorm:"column:regr"`                                               // 등록자
	Moddt             sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                             // 수정일
	Modifr            sql.NullString `json:"modusr" gorm:"column:modifr"`                                             // 수정자
}

// TableName : cart_nft_item_img
func (CartNftItemImg) TableName() string {
	return "cart_nft_item_img"
}

// CartMingNftPrbtReg : 카르텔민팅NFT확률등록 -> 미사용
type CartMingNftPrbtReg struct {
	CartNftItemRegId string `json:"cartl_nft_item_reg_id" gorm:"column:cart_nft_item_reg_id"` //카르텔NFT아이템등록ID
	CreCnt           int64  `json:"creation_count" gorm:"column:cre_cnt"`                     //생성수
}

// TableName : cart_ming_nft_prbt_reg
func (CartMingNftPrbtReg) TableName() string {
	return "cart_ming_nft_prbt_reg"
}

//// CartNftItemImg : 카르텔NFT아이템이미지 -> 미사용
//type CartNftItemImg struct {
//	CartNftItemRegId  string         `json:"cartl_nft_item_reg_id" gorm:"primary_key; column:cart_nft_item_reg_id"`   //카르텔NFT아이템등록ID
//	CartNftItemImgSeq int64          `json:"cartl_nft_item_img_seq" gorm:"primary_key; column:cart_nft_item_img_seq"` //카르텔NFT아이템이미지SEQ
//	ImgNm             string         `json:"img_name" gorm:"column:img_nm"`                                           //이미지명
//	ImgLogicPath      string         `json:"img_logic_path" gorm:"column:img_logic_path"`                             //이미지논리경로
//	ImgPhycPath       string         `json:"img_physl_path" gorm:"column:img_phyc_path"`                              //이미지물리경로
//	Regdt             time.Time      `json:"registdate" gorm:"column:regdt"`                                          // 등록일
//	Regr              string         `json:"regusr" gorm:"column:regr"`                                               // 등록자
//	Moddt             sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                             // 수정일
//	Modifr            sql.NullString `json:"modusr" gorm:"column:modifr"`                                             // 수정자
//}
//
//// TableName : cart_nft_item_img
//func (CartNftItemImg) TableName() string {
//	return "cart_nft_item_img"
//}

// ExtnMingNftReg : 외부민팅NFT등록 -> 미사용
type ExtnMingNftReg struct {
	CartRegId        string `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                    //카르텔등록ID
	CartNftKindRegId string `json:"cartl_nft_kind_reg_id" gorm:"column:cart_nft_kind_reg_id"`  //카르텔NFT종류등록ID
	CartNftCtgrRegId string `json:"cartl_nft_catgy_reg_id" gorm:"column:cart_nft_ctgr_reg_id"` //카르텔NFT카테고리등록ID
	BizWltRegId      string `json:"biz_wallet_reg_id" gorm:"column:biz_wlt_reg_id"`            //업무지갑등록ID
	SmctrtRegId      string `json:"smartcontract_reg_id" gorm:"column:smctrt_reg_id"`          //스마트컨트랙트등록ID
	TknId            int64  `json:"token_id" gorm:"column:tkn_id"`                             //토큰ID
	TrsnId           string `json:"transaction_id" gorm:"column:trsn_id"`                      //트랜잭션ID
	Url              string `json:"url" gorm:"column:url"`                                     //URL
}

// TableName : extn_ming_nft_reg
func (ExtnMingNftReg) TableName() string {
	return "extn_ming_nft_reg"
}
