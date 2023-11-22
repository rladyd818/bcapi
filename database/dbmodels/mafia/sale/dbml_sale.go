package sale

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

// CartNftSaleInfo :카르텔NFT판매정보
type CartNftSaleInfo struct {
	CartNftSaleRegId string          `json:"cartl_nft_sl_reg_id" gorm:"primary_key; column:cart_nft_sale_reg_id"` //카르텔NFT판매등록ID
	CartRegId        string          `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                              //카르텔등록ID
	CartNftSaleNo    string          `json:"cartl_nft_sl_number" gorm:"column:cart_nft_sale_no"`                  //카르텔NFT판매번호
	SaleNm           string          `json:"sl_name" gorm:"column:sale_nm"`                                       //판매명
	SaleTypCd        string          `json:"sl_type_code" gorm:"column:sale_typ_cd"`                              //판매유형코드
	SaleStCd         string          `json:"sl_state_code" gorm:"column:sale_st_cd"`                              //판매상태코드
	SaleStrdt        time.Time       `json:"sl_startdt" gorm:"column:sale_strdt"`                                 //판매시작일
	SaleEnddt        time.Time       `json:"sl_enddate" gorm:"column:sale_enddt"`                                 //판매종료일
	SaleGud          string          `json:"sl_guide" gorm:"column:sale_gud"`                                     //판매안내
	DcSaleYn         string          `json:"dc_sl_fg" gorm:"column:dc_sale_yn"`                                   //할인판매여부
	SaleQnt          int64           `json:"sl_quantity" gorm:"column:sale_qnt"`                                  //판매수량
	SaleCpltQnt      int64           `json:"sl_compl_quantity" gorm:"column:sale_cplt_qnt"`                       //판매완료수량
	SrtSeq           int64           `json:"sort_seqen" gorm:"column:srt_seq"`                                    //정렬순서
	RoytPaymRto      decimal.Decimal `json:"royaty_pmt_ratio" gorm:"column:royt_paym_rto"`                        //로열티지급비율
	RoytPaymMnyCd    string          `json:"royaty_pmt_money_code" gorm:"column:royt_paym_mny_cd"`                //로열티지급화폐코드
	NotcTrmsYn       string          `json:"note_tranmsn_fg" gorm:"column:notc_trms_yn"`                          //알림전송여부
	NotcTrmsStCd     string          `json:"note_tranmsn_state_code" gorm:"column:notc_trms_st_cd"`               //알림전송상태코드
	Regdt            time.Time       `json:"registdate" gorm:"column:regdt"`                                      //등록일
	Regr             string          `json:"regusr" gorm:"column:regr"`                                           //등록자
	Moddt            sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                         //수정일
	Modifr           string          `json:"modusr" gorm:"column:modifr"`                                         //수정자
}

// TableName : cart_nft_sale_info
func (CartNftSaleInfo) TableName() string {
	return "cart_nft_sale_info"
}

// CartNftSalePriceInfo : 카르텔NFT판매가격정보
type CartNftSalePriceInfo struct {
	CartNftSalePriceRegId string          `json:"cartl_nft_sl_price_reg_id" gorm:"column:cart_nft_sale_price_reg_id"` //카르텔NFT판매가격등록ID
	CartNftSalePriceNo    string          `json:"cartl_nft_sl_price_number" gorm:"column:cart_nft_sale_price_no"`     //카르텔NFT판매가격번호
	CartNftSaleRegId      string          `json:"cartl_nft_sl_reg_id" gorm:"column:cart_nft_sale_reg_id"`             //카르텔NFT판매등록ID
	PmtMetdCd             string          `json:"payment_mthd_code" gorm:"column:pmt_metd_cd"`                        //결제수단코드
	PmtMnyCd              string          `json:"payment_money_code" gorm:"column:pmt_mny_cd"`                        //결제화폐코드
	PriceApclStCd         string          `json:"price_apply_state_code" gorm:"column:price_apcl_st_cd"`              //가격적용상태코드
	ApclStrdt             time.Time       `json:"apply_startdt" gorm:"column:apcl_strdt"`                             //적용시작일
	ApclEnddt             time.Time       `json:"apply_enddate" gorm:"column:apcl_enddt"`                             //적용종료일
	SalePrice             decimal.Decimal `json:"sl_price" gorm:"column:sale_price"`                                  //판매가격수량
	SrtSeq                int64           `json:"sort_seqen" gorm:"column:srt_seq"`                                   //정렬순서
	RpsSalePriceYn        string          `json:"representation_sl_price_fg" gorm:"column:rps_sale_price_yn"`         //대표판매가격여부
	SalePriceCalcCd       string          `json:"sl_price_calculation_code" gorm:"column:sale_price_calc_cd"`         //판매가격계산코드
	BascPmtMnyCd          string          `json:"basic_payment_money_code" gorm:"column:basc_pmt_mny_cd"`             //기준결제화폐코드
	BascPmtMnyPrice       int64           `json:"basic_payment_money_price" gorm:"column:basc_pmt_mny_price"`         //기준결제화폐가격
	AndidIapPriceId       string          `json:"android_inapp_price_id" gorm:"column:andid_iap_price_id"`            //안드로이드인앱가격ID
	IosIapPriceId         string          `json:"ios_inapp_price_id" gorm:"column:ios_iap_price_id"`                  //iOS인앱가격ID
	Regdt                 time.Time       `json:"registdate" gorm:"column:regdt"`                                     //등록일
	Regr                  string          `json:"regusr" gorm:"column:regr"`                                          //등록자
	Moddt                 sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                        //수정일
	Modifr                string          `json:"modusr" gorm:"column:modifr"`                                        //수정자
}

// TableName : cart_nft_sale_price_info
func (CartNftSalePriceInfo) TableName() string {
	return "cart_nft_sale_price_info"
}

// CartNftSalePriceXpsSettp : 카르텔NFT판매가격노출설정
type CartNftSalePriceXpsSettp struct {
	CartNftSalePriceRegId string    `json:"cartl_nft_sl_price_reg_id" gorm:"primary_key; column:cart_nft_sale_price_reg_id"` //카르텔NFT판매가격등록ID
	PriceXpsDvCd          string    `json:"price_exposure_div_code" gorm:"primary_key; column:price_xps_dv_cd"`              //가격노출구분코드
	Regdt                 time.Time `json:"registdate" gorm:"column:regdt"`                                                  //등록일
	Regr                  string    `json:"regusr" gorm:"column:regr"`                                                       //등록자
}

// TableName : cart_nft_sale_price_xps_settp
func (CartNftSalePriceXpsSettp) TableName() string {
	return "cart_nft_sale_price_xps_settp"
}

// CartNftSalePriceChgHistInfo : 카르텔NFT판매가격변경이력정보
type CartNftSalePriceChgHistInfo struct {
	ChgDay                time.Time       `json:"chg_day" gorm:"primary_key; column:chgday"`                                       //변경일
	CartNftSalePriceRegId string          `json:"cartl_nft_sl_price_reg_id" gorm:"primary_key; column:cart_nft_sale_price_reg_id"` //카르텔NFT판매가격등록ID
	CartNftSalePriceNo    string          `json:"cartl_nft_sl_price_number" gorm:"column:cart_nft_sale_price_no"`                  //카르텔NFT판매가격번호
	CartNftSaleRegId      string          `json:"cartl_nft_sl_reg_id" gorm:"column:cart_nft_sale_reg_id"`                          //카르텔NFT판매등록ID
	PmtMetdCd             string          `json:"payment_mthd_code" gorm:"column:pmt_metd_cd"`                                     //결제수단코드
	PmtMnyCd              string          `json:"payment_money_code" gorm:"column:pmt_mny_cd"`                                     //결제화폐코드
	PriceApclStCd         string          `json:"price_apply_state_code" gorm:"column:price_apcl_st_cd"`                           //가격적용상태코드
	ApclStrdt             time.Time       `json:"apply_startdt" gorm:"column:apcl_strdt"`                                          //적용시작일
	ApclEnddt             time.Time       `json:"apply_enddate" gorm:"column:apcl_enddt"`                                          //적용종료일
	SalePrice             decimal.Decimal `json:"sl_price" gorm:"column:sale_price"`                                               //판매가격
	SrtSeq                int64           `json:"sort_seqen" gorm:"column:srt_seq"`                                                //정렬순서
	RpsSalePriceYn        string          `json:"representation_sl_price_fg" gorm:"column:rps_sale_price_yn"`                      //대표판매가격여부
	SalePriceCalcCd       string          `json:"sl_price_calculation_code" gorm:"column:sale_price_calc_cd"`                      //판매가격계산코드
	BascPmtMnyCd          string          `json:"basic_payment_money_code" gorm:"column:basc_pmt_mny_cd"`                          //기준결제화폐코드
	BascPmtMnyPrice       int64           `json:"basic_payment_money_price" gorm:"column:basc_pmt_mny_price"`                      //기준결제화폐가격
	AndidIapPriceId       string          `json:"android_inapp_price_id" gorm:"column:andid_iap_price_id"`                         //안드로이드인앱가격ID
	IosIapPriceId         string          `json:"ios_inapp_price_id" gorm:"column:ios_iap_price_id"`                               //iOS인앱가격ID
	Regdt                 time.Time       `json:"registdate" gorm:"column:regdt"`                                                  //등록일
	Regr                  string          `json:"regusr" gorm:"column:regr"`                                                       //등록자
	Moddt                 sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                                     //수정일
	Modifr                string          `json:"modusr" gorm:"column:modifr"`                                                     //수정자
}

// TableName : cart_nft_sale_price_chg_hist_info
func (CartNftSalePriceChgHistInfo) TableName() string {
	return "cart_nft_sale_price_chg_hist_info"
}

// CartNftSaleNftSettp : 카르텔NFT판매NFT설정
type CartNftSaleNftSettp struct {
	CartNftRegId     string    `json:"cartl_nft_reg_id" gorm:"primary_key; column:cart_nft_reg_id"`         //카르텔NFT등록ID
	CartNftSaleRegId string    `json:"cartl_nft_sl_reg_id" gorm:"primary_key; column:cart_nft_sale_reg_id"` //카르텔NFT판매등록ID
	Regdt            time.Time `json:"registdate" gorm:"column:regdt"`                                      //등록일
	Regr             string    `json:"regusr" gorm:"column:regr"`                                           //등록자
}

// TableName : cart_nft_sale_nft_settp
func (CartNftSaleNftSettp) TableName() string {
	return "cart_nft_sale_nft_settp"
}

// CartNftSaleImg : 카르텔NFT판매이미지
type CartNftSaleImg struct {
	CartNftSaleRegId string       `json:"cartl_nft_sl_reg_id" gorm:"column:cart_nft_sale_reg_id"`             //카르텔NFT판매등록ID
	CartNftXpsPsnCd  string       `json:"cartl_nft_exposure_position_code" gorm:"column:cart_nft_xps_psn_cd"` //카르텔NFT노출위치코드
	ImgResolCd       string       `json:"img_resolu_code" gorm:"column:img_resol_cd"`                         //이미지해상도코드
	RegSeq           int64        `json:"reg_seq" gorm:"column:reg_seq"`                                      //등록SEQ
	CartNftSaleImgNo string       `json:"cartl_nft_sl_img_number" gorm:"column:cart_nft_sale_img_no"`         //카르텔NFT판매이미지번호
	FilePhycPath     string       `json:"file_physl_path" gorm:"column:file_phyc_path"`                       //파일물리경로
	FileLogicPath    string       `json:"file_logic_path" gorm:"column:file_logic_path"`                      //파일논리경로
	Regdt            time.Time    `json:"registdate" gorm:"column:regdt"`                                     //등록일
	Regr             string       `json:"regusr" gorm:"column:regr"`                                          //등록자
	Moddt            sql.NullTime `json:"moddate" gorm:"column:moddt"`                                        //수정일
	Modifr           string       `json:"modusr" gorm:"column:modifr"`                                        //수정자
}

// TableName : cart_nft_sale_img
func (CartNftSaleImg) TableName() string {
	return "cart_nft_sale_img"
}

// PmtMnyGearInfo : 결제화폐연동정보
type PmtMnyGearInfo struct {
	PmtMnyCd   string    `json:"payment_money_code" gorm:"column:pmt_mny_cd"`    //결제화폐코드
	CoinTknCd  string    `json:"coin_token_code" gorm:"column:coin_tkn_cd"`      //코인토큰코드
	BlkchnDvCd string    `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"` //블록체인구분코드
	Regdt      time.Time `json:"registdate" gorm:"column:regdt"`                 //등록일
	Regr       string    `json:"regusr" gorm:"column:regr"`                      //등록자
	Moddt      time.Time `json:"moddate" gorm:"column:moddt"`                    //수정일
	Modifr     string    `json:"modusr" gorm:"column:modifr"`                    //수정자
}

// TableName : pmt_mny_gear_info
func (PmtMnyGearInfo) TableName() string {
	return "pmt_mny_gear_info"
}

// CartNftSaleDcInfo : 카르텔NFT판매할인정보
type CartNftSaleDcInfo struct {
	CartNftSalePriceRegId string          `json:"cartl_nft_sl_price_reg_id" gorm:"column:cart_nft_sale_price_reg_id"` //카르텔NFT판매가격등록ID
	RegSeq                int64           `json:"reg_seq" gorm:"column:reg_seq"`                                      //등록SEQ
	SaleDcNo              string          `json:"sl_dc_number" gorm:"column:sale_dc_no"`                              //판매할인번호
	DcTypCd               string          `json:"dc_type_code" gorm:"column:dc_typ_cd"`                               //할인유형코드
	DcNm                  string          `json:"dc_name" gorm:"column:dc_nm"`                                        //할인명
	DcStCd                string          `json:"dc_state_code" gorm:"column:dc_st_cd"`                               //할인상태코드
	DcStrdt               time.Time       `json:"dc_startdt" gorm:"column:dc_strdt"`                                  //할인시작일
	DcEnddt               time.Time       `json:"dc_enddate" gorm:"column:dc_enddt"`                                  //할인종료일
	DcMthdCd              string          `json:"dc_method_code" gorm:"column:dc_mthd_cd"`                            //할인방식코드
	DcAmt                 decimal.Decimal `json:"dc_amount" gorm:"column:dc_amt"`                                     //할인액
	DcRt                  decimal.Decimal `json:"dc_rate" gorm:"column:dcrt"`                                         //할인율
	Regdt                 time.Time       `json:"registdate" gorm:"column:regdt"`                                     //등록일
	Regr                  string          `json:"regusr" gorm:"column:regr"`                                          //등록자
	Moddt                 sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                        //수정일
	Modifr                string          `json:"modusr" gorm:"column:modifr"`                                        //수정자
}

// CartNftSaleDcChgHistInfo : 카르텔NFT판매할인변경이력정보
type CartNftSaleDcChgHistInfo struct {
	Chgdt                 time.Time       `json:"chgdate" gorm:"column:chgdt"`                                                     //변경일
	CartNftSalePriceRegId string          `json:"cartl_nft_sl_price_reg_id" gorm:"primary_key; column:cart_nft_sale_price_reg_id"` //카르텔NFT판매가격등록ID
	RegSeq                int64           `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                                      //등록SEQ
	SaleDcNo              string          `json:"sl_dc_number" gorm:"column:sale_dc_no"`                                           //판매할인번호
	DcTypCd               string          `json:"dc_type_code" gorm:"column:dc_typ_cd"`                                            //할인유형코드
	DcNm                  string          `json:"dc_name" gorm:"column:dc_nm"`                                                     //할인명
	DcStCd                string          `json:"dc_state_code" gorm:"column:dc_st_cd"`                                            //할인상태코드
	DcStrdt               time.Time       `json:"dc_startdt" gorm:"column:dc_strdt"`                                               //할인시작일
	DcEnddt               time.Time       `json:"dc_enddate" gorm:"column:dc_enddt"`                                               //할인종료일
	DcMthdCd              string          `json:"dc_method_code" gorm:"column:dc_mthd_cd"`                                         //할인방식코드
	DcAmt                 decimal.Decimal `json:"dc_amount" gorm:"column:dc_amt"`                                                  //할인액
	DcRt                  decimal.Decimal `json:"dc_rate" gorm:"column:dc_rt"`                                                     //할인율
	Regdt                 time.Time       `json:"registdate" gorm:"column:regdt"`                                                  //등록일
	Regr                  string          `json:"regusr" gorm:"column:regr"`                                                       //등록자
	Moddt                 sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                                     //수정일
	Modifr                string          `json:"modusr" gorm:"column:modifr"`                                                     //수정자
}

// TableName : cart_nft_sale_dc_chg_hist_info
func (CartNftSaleDcChgHistInfo) TableName() string {
	return "cart_nft_sale_dc_chg_hist_info"
}
