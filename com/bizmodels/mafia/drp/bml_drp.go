package drp

// 마피아NFT카드판매정보조회 거래정보목록
type TrscInfoList struct {
	CoinTknCd string `json:"coin_token_code"` //코인토큰코드
	// HoldCoinTknQnt  float64 `json:"holding_coin_token_quantity"`      //보유코인토큰수량
	HoldCoinTknQnt  string `json:"holding_coin_token_quantity"`      //보유코인토큰수량
	TrscCoinQnt     string `json:"transaction_coin_quantity"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity"` //거래수수료코인수량
}

// 마피아NFT카드판매정보조회 판매코인토큰목록
type SaleCoinTknList struct {
	BlkchnDvCd     string `json:"blockchain_div_code"`    //블록체인구분코드
	SaleCoinTknCd  string `json:"sl_coin_token_code"`     //판매코인토큰코드
	SaleCoinTknNm  string `json:"sl_coin_token_name"`     //판매코인토큰명
	SaleCoinTknQnt string `json:"sl_coin_token_quantity"` //판매코인토큰수량
}

// 마피아NFT카드판매정보조회 요청
type MafNftCrdSaleInfoInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 마피아NFT카드판매정보조회 회신
type MafNftCrdSaleInfoInqReply struct {
	NftSaleNo             string            `json:"nft_sl_number"`                   //NFT판매번호
	NftCrdDvCd            string            `json:"nft_card_div_code"`               //NFT카드구분코드
	NftCrdDvNm            string            `json:"nft_card_div_name"`               //NFT카드구분명
	NftCrdGrdCd           string            `json:"nft_card_grade_code"`             //NFT카드등급코드
	NftCrdGrdNm           string            `json:"nft_card_grade_name"`             //NFT카드등급명
	SaleQnt               int64             `json:"sl_quantity"`                     //판매수량
	SaleCpltQnt           int64             `json:"sl_compl_quantity"`               //판매완료수량
	NftNm                 string            `json:"nft_name"`                        //NFT명
	NftDestn              string            `json:"nft_desctn"`                      //NFT설명
	SaleStCd              string            `json:"sl_state_code"`                   //판매상태코드
	SaleStNm              string            `json:"sl_state_name"`                   //판매상태명
	SaleLegtDvCd          string            `json:"sl_leglter_div_code"`             //판매법정화폐구분코드
	SaleLegtPrice         int64             `json:"sl_leglter_price"`                //판매법정화폐가격
	SaleImgUrl            string            `json:"sl_img_url"`                      //판매이미지URL
	DcSaleYn              string            `json:"dc_sl_fg"`                        //할인판매여부
	SaleCoinTknList       []SaleCoinTknInfo `json:"sl_coin_token_list"  gorm:"-"`    //판매코인토큰목록
	PmtMetdSalePrice      int64             `json:"payment_mthd_sl_price"`           //결제수단판매가격
	DcBefPmtMetdSalePrice int64             `json:"dc_before_payment_mthd_sl_price"` //할인전결제수단판매가격
	PmtMetdSalePriceDcrt  int64             `json:"payment_mthd_sl_price_dicntrate"` //결제수단판매가격할인율
}

// 마피아NFT카드구매정보조회 요청
type MafNftCrdPchInfoInqReq struct {
	MmbNo         string `json:"member_number" binding:"required"`       //회원번호
	NftSaleNo     string `json:"nft_sl_number" binding:"required"`       //NFT판매번호
	BlkchnDvCd    string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	SaleCoinTknCd string `json:"sl_coin_token_code" binding:"required"`  //판매코인토큰코드
}

// 마피아NFT카드구매정보조회 회신
type MafNftCrdPchInfoInqReply struct {
	NftCrdDvCd          string `json:"nft_card_div_code"`                //NFT카드구분코드
	NftCrdDvNm          string `json:"nft_card_div_name"`                //NFT카드구분명
	NftCrdGrdCd         string `json:"nft_card_grade_code"`              //NFT카드등급코드
	NftCrdGrdNm         string `json:"nft_card_grade_name"`              //NFT카드등급명
	SaleQnt             int64  `json:"sl_quantity"`                      //판매수량
	SaleCpltQnt         int64  `json:"sl_compl_quantity"`                //판매완료수량
	NftNm               string `json:"nft_name"`                         //NFT명
	NftDestn            string `json:"nft_desctn"`                       //NFT설명
	SaleStCd            string `json:"sl_state_code"`                    //판매상태코드
	SaleStNm            string `json:"sl_state_name"`                    //판매상태명
	SaleLegtDvCd        string `json:"sl_leglter_div_code"`              //판매법정화폐구분코드
	SaleLegtPrice       int64  `json:"sl_leglter_price"`                 //판매법정화폐가격
	SaleImgUrl          string `json:"sl_img_url"`                       //판매이미지URL
	BlkchnDvCd          string `json:"blockchain_div_code"`              //블록체인구분코드
	SaleCoinTknCd       string `json:"sl_coin_token_code"`               //판매코인토큰코드
	SaleCoinTknNm       string `json:"sl_coin_token_name"`               //판매코인토큰명
	DcBefSaleCoinTknQnt string `json:"dc_before_sl_coin_token_quantity"` //할인전판매코인토큰수량
	Dcrt                int64  `json:"dicntrate"`                        //할인율
	DcSaleYn            string `json:"dc_sl_fg"`                         //할인판매여부
	SaleCoinTknQnt      string `json:"sl_coin_token_quantity"`           //판매코인토큰수량
}

// 마피아NFT카드구매정보조회 요청
type MafNftCrdLegtPchInfoInqReq struct {
	MmbNo     string `json:"member_number" binding:"required"` //회원번호
	NftSaleNo string `json:"nft_sl_number" binding:"required"` //NFT판매번호
}

type PmtMetd struct {
	PmtMetdNm    string `json:"payment_mthd_name"`              //결제수단명
	PmtMetdNo    string `json:"payment_mthd_number"`            //결제수단번호
	PmtMetdRegNo string `json:"payment_mthd_reg_number"`        //결제수단등록번호
	RpsPmtMetdYn string `json:"representation_payment_mthd_fg"` //대표결제수단여부
}

// 마피아NFT카드구매정보조회 회신
type MafNftCrdLegtPchInfoInqReply struct {
	NftCrdDvCd            string    `json:"nft_card_div_code"`               //NFT카드구분코드
	NftCrdDvNm            string    `json:"nft_card_div_name"`               //NFT카드구분명
	NftCrdGrdCd           string    `json:"nft_card_grade_code"`             //NFT카드등급코드
	NftCrdGrdNm           string    `json:"nft_card_grade_name"`             //NFT카드등급명
	SaleQnt               int64     `json:"sl_quantity"`                     //판매수량
	SaleCpltQnt           int64     `json:"sl_compl_quantity"`               //판매완료수량
	NftNm                 string    `json:"nft_name"`                        //NFT명
	NftDestn              string    `json:"nft_desctn"`                      //NFT설명
	SaleStCd              string    `json:"sl_state_code"`                   //판매상태코드
	SaleStNm              string    `json:"sl_state_name"`                   //판매상태명
	SaleLegtDvCd          string    `json:"sl_leglter_div_code"`             //판매법정화폐구분코드
	SaleLegtPrice         int64     `json:"sl_leglter_price"`                //판매법정화폐가격
	SaleImgUrl            string    `json:"sl_img_url"`                      //판매이미지URL
	DcSaleYn              string    `json:"dc_sl_fg"`                        //할인판매여부
	PmtMetdSalePrice      int64     `json:"payment_mthd_sl_price"`           //결제수단판매가격
	DcBefPmtMetdSalePrice int64     `json:"dc_before_payment_mthd_sl_price"` //할인전결제수단판매가격
	PmtMetdSalePriceDcrt  int64     `json:"payment_mthd_sl_price_dicntrate"` //결제수단판매가격할인율
	PmtMetdList           []PmtMetd `json:"payment_mthd_list"  gorm:"-"`     //결제수단목록
}

// 마피아NFT카드구매요청 요청
type MafNftCrdPchReq struct {
	MmbNo                  string `json:"member_number" binding:"required"`                        //회원번호
	Pin_No                 string `json:"pinnumber" binding:"required"`                            //핀번호
	GoglOtimpCertNo        string `json:"gogle_otp_certfc_number" binding:"required"`              //구글OTP인증번호
	NftSaleNo              string `json:"nft_sl_number" binding:"required"`                        //NFT판매번호
	TotPchQnt              int64  `json:"tot_purchase_quantity" binding:"required"`                //총구매수량
	CoinTknCd              string `json:"coin_token_code" binding:"required"`                      //코인토큰코드
	TotDcBefSaleCoinTknQnt string `json:"tot_dc_before_sl_coin_token_quantity" binding:"required"` //총할인전판매코인토큰수량
	TotPchCoinTknQnt       string `json:"tot_purchase_coin_token_quantity" binding:"required"`     //총구매코인토큰수량
}

type CartNftPch struct {
	CartNftNo            string `json:"cartl_nft_number"`                       //카르텔NFT번호
	CartNftImgUrl        string `json:"cartl_nft_img_url"`                      //카르텔NFT이미지URL
	CartNftKindNm        string `json:"cartl_nft_kind_name"`                    //카르텔NFT종류명
	CartNftKindImgUrl    string `json:"cartl_nft_kind_img_url"`                 //카르텔NFT종류이미지URL
	CartNftCtgrNm        string `json:"cartl_nft_catgy_name"`                   //카르텔NFT카테고리명
	CartNftCtgrImgUrl    string `json:"cartl_nft_catgy_img_url"`                //카르텔NFT카테고리이미지URL
	CartPchCoinTknCd     string `json:"cartl_purchase_coin_token_code"`         //카르텔구매코인토큰코드
	CartNftPchCoinTknQnt string `json:"cartl_nft_purchase_coin_token_quantity"` //카르텔NFT구매코인토큰수량
}

// 마피아NFT카드구매요청 회신
type MafNftCrdPchReqReply struct {
	TotPchQnt        int64        `json:"tot_purchase_quantity"`            //총구매수량
	PchCoinTknCd     string       `json:"purchase_coin_token_code"`         //구매코인토큰코드
	TotPchCoinTknQnt string       `json:"tot_purchase_coin_token_quantity"` //총구매코인토큰수량
	CartNftPchList   []CartNftPch `json:"cartl_nft_purchase_list"`          //카르텔NFT구매목록
}

// 마피아NFT카드구매요청 요청
type MafNftCrdPchReq_v2 struct {
	MmbNo                  string `json:"member_number" binding:"required"`                        //회원번호
	Pin_No                 string `json:"pinnumber" binding:"required"`                            //핀번호
	NftSaleNo              string `json:"nft_sl_number" binding:"required"`                        //NFT판매번호
	TotPchQnt              int64  `json:"tot_purchase_quantity" binding:"required"`                //총구매수량
	CoinTknCd              string `json:"coin_token_code" binding:"required"`                      //코인토큰코드
	TotDcBefSaleCoinTknQnt string `json:"tot_dc_before_sl_coin_token_quantity" binding:"required"` //총할인전판매코인토큰수량
	TotPchCoinTknQnt       string `json:"tot_purchase_coin_token_quantity" binding:"required"`     //총구매코인토큰수량
}

type CartNftPch_v2 struct {
	CartNftNo            string `json:"cartl_nft_number"`                       //카르텔NFT번호
	CartNftImgUrl        string `json:"cartl_nft_img_url"`                      //카르텔NFT이미지URL
	CartNftKindNm        string `json:"cartl_nft_kind_name"`                    //카르텔NFT종류명
	CartNftKindImgUrl    string `json:"cartl_nft_kind_img_url"`                 //카르텔NFT종류이미지URL
	CartNftCtgrNm        string `json:"cartl_nft_catgy_name"`                   //카르텔NFT카테고리명
	CartNftCtgrImgUrl    string `json:"cartl_nft_catgy_img_url"`                //카르텔NFT카테고리이미지URL
	CartPchCoinTknCd     string `json:"cartl_purchase_coin_token_code"`         //카르텔구매코인토큰코드
	CartNftPchCoinTknQnt string `json:"cartl_nft_purchase_coin_token_quantity"` //카르텔NFT구매코인토큰수량
}

// 마피아NFT카드구매요청 회신
type MafNftCrdPchReqReply_v2 struct {
	TotPchQnt        int64           `json:"tot_purchase_quantity"`            //총구매수량
	PchCoinTknCd     string          `json:"purchase_coin_token_code"`         //구매코인토큰코드
	TotPchCoinTknQnt string          `json:"tot_purchase_coin_token_quantity"` //총구매코인토큰수량
	CartNftPchList   []CartNftPch_v2 `json:"cartl_nft_purchase_list"`          //카르텔NFT구매목록
}

// 마피아NFT카드법정화폐구매 요청
type MafNftCrdLegtPch struct {
	MmbNo                 string `json:"member_number" binding:"required"`                       //회원번호
	Pin_No                string `json:"pinnumber" binding:"required"`                           //핀번호
	GoglOtimpCertNo       string `json:"gogle_otp_certfc_number" binding:"required"`             //구글OTP인증번호
	NftSaleNo             string `json:"nft_sl_number" binding:"required"`                       //NFT판매번호
	PmtMetdNo             string `json:"payment_mthd_number" binding:"required"`                 //결제수단번호
	TotPchQnt             int64  `json:"tot_purchase_quantity" binding:"required"`               //총구매수량
	TotPmtMetdPchPrice    int64  `json:"tot_payment_mthd_purchase_price" binding:"required"`     //총결제수단구매가격
	TotVatPmtMetdPchPrice int64  `json:"tot_vat_payment_mthd_purchase_price" binding:"required"` //총VAT결제수단구매가격
}

type CartNftLegtPch struct {
	CartNftNo              string `json:"cartl_nft_number"`                      //카르텔NFT번호
	CartNftImgUrl          string `json:"cartl_nft_img_url"`                     //카르텔NFT이미지URL
	CartNftKindNm          string `json:"cartl_nft_kind_name"`                   //카르텔NFT종류명
	CartNftKindImgUrl      string `json:"cartl_nft_kind_img_url"`                //카르텔NFT종류이미지URL
	CartNftCtgrNm          string `json:"cartl_nft_catgy_name"`                  //카르텔NFT카테고리명
	CartNftCtgrImgUrl      string `json:"cartl_nft_catgy_img_url"`               //카르텔NFT카테고리이미지URL
	CartNftPmtMetdPchPrice int64  `json:"cartl_nft_payment_mthd_purchase_price"` //카르텔NFT결제수단구매가격
}

// 마피아NFT카드법정화폐구매 회신
type MafNftCrdLegtPchReply struct {
	TotPchQnt          int64            `json:"tot_purchase_quantity"`           //총구매수량
	TotPmtMetdPchPrice string           `json:"tot_payment_mthd_purchase_price"` //총결제수단구매가격
	CartNftPchList     []CartNftLegtPch `json:"cartl_nft_purchase_list"`
}

// 마피아NFT카드법정화폐구매 요청
type MafNftCrdLegtPch_v2 struct {
	MmbNo                 string `json:"member_number" binding:"required"`                       //회원번호
	Pin_No                string `json:"pinnumber" binding:"required"`                           //핀번호
	NftSaleNo             string `json:"nft_sl_number" binding:"required"`                       //NFT판매번호
	PmtMetdNo             string `json:"payment_mthd_number" binding:"required"`                 //결제수단번호
	TotPchQnt             int64  `json:"tot_purchase_quantity" binding:"required"`               //총구매수량
	TotPmtMetdPchPrice    int64  `json:"tot_payment_mthd_purchase_price" binding:"required"`     //총결제수단구매가격
	TotVatPmtMetdPchPrice int64  `json:"tot_vat_payment_mthd_purchase_price" binding:"required"` //총VAT결제수단구매가격
}

type CartNftLegtPch_v2 struct {
	CartNftNo              string `json:"cartl_nft_number"`                      //카르텔NFT번호
	CartNftImgUrl          string `json:"cartl_nft_img_url"`                     //카르텔NFT이미지URL
	CartNftKindNm          string `json:"cartl_nft_kind_name"`                   //카르텔NFT종류명
	CartNftKindImgUrl      string `json:"cartl_nft_kind_img_url"`                //카르텔NFT종류이미지URL
	CartNftCtgrNm          string `json:"cartl_nft_catgy_name"`                  //카르텔NFT카테고리명
	CartNftCtgrImgUrl      string `json:"cartl_nft_catgy_img_url"`               //카르텔NFT카테고리이미지URL
	CartNftPmtMetdPchPrice int64  `json:"cartl_nft_payment_mthd_purchase_price"` //카르텔NFT결제수단구매가격
}

// 마피아NFT카드법정화폐구매 회신
type MafNftCrdLegtPchReply_v2 struct {
	TotPchQnt          int64               `json:"tot_purchase_quantity"`           //총구매수량
	TotPmtMetdPchPrice string              `json:"tot_payment_mthd_purchase_price"` //총결제수단구매가격
	CartNftPchList     []CartNftLegtPch_v2 `json:"cartl_nft_purchase_list"`
}

// 유틸리티NFT카드판매정보조회 요청
type UtltyNftCrdSaleInfoInq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 유틸리티NFT카드판매정보조회 회신
type UtltyNftCrdSaleInfoInqReply struct {
	TrscInfoList []TrscInfoList `json:"transaction_info_list"` //거래정보목록
}

// Klaytn유틸리티NFT카드구매요청 요청
type KlytUtltyNftCrdPchReq struct {
	MmbNo           string `json:"member_number" binding:"required"`                    //회원번호
	Pin_No          string `json:"pinnumber" binding:"required"`                        //핀번호
	CoinTknCd       string `json:"coin_token_code" binding:"required"`                  //코인토큰코드
	TrscCoinQnt     string `json:"transaction_coin_quantity" binding:"required"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity" binding:"required"` //거래수수료코인수량
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"`          //구글OTP인증번호
}

// Klaytn유틸리티NFT카드구매요청 회신
type KlytUtltyNftCrdPchReqReply struct {
	UtltyNftCrdNo     string `json:"utilty_nft_card_number"`         //유틸리티NFT카드번호
	UtltyNftCrdNm     string `json:"utilty_nft_card_name"`           //유틸리티NFT카드명
	UtltyNftCrdDestn  string `json:"utilty_nft_card_desctn"`         //유틸리티NFT카드설명
	UtltyNftCrdImgUrl string `json:"utilty_nft_card_img_url"`        //유틸리티NFT카드이미지URL
	UtltyNftCrdDvCd   string `json:"utilty_nft_card_div_code"`       //유틸리티NFT카드구분코드
	UtltyNftCrdGrdCd  string `json:"utilty_nft_card_grade_code"`     //유틸리티NFT카드등급코드
	UtltyNftCrdAfltCd string `json:"utilty_nft_card_affiliate_code"` //유틸리티NFT카드계열코드
}

// 판매NFT카드목록조회 요청
type SaleNftCrdListInq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

type NftCrdSaleInfo struct {
	NftSaleNo       string            `json:"nft_sl_number"`               //NFT판매번호
	NftCrdDvCd      string            `json:"nft_card_div_code"`           //NFT카드구분코드
	NftCrdDvNm      string            `json:"nft_card_div_name"`           //NFT카드구분명
	NftCrdGrdCd     string            `json:"nft_card_grade_code"`         //NFT카드등급코드
	NftCrdGrdNm     string            `json:"nft_card_grade_name"`         //NFT카드등급명
	SaleQnt         int64             `json:"sl_quantity"`                 //판매수량
	SaleCpltQnt     int64             `json:"sl_compl_quantity"`           //판매완료수량
	NftNm           string            `json:"nft_name"`                    //NFT명
	NftDestn        string            `json:"nft_desctn"`                  //NFT설명
	SaleStCd        string            `json:"sl_state_code"`               //판매상태코드
	SaleStNm        string            `json:"sl_state_name"`               //판매상태명
	SaleLegtDvCd    string            `json:"sl_leglter_div_code"`         //판매법정화폐구분코드
	SaleLegtPrice   int64             `json:"sl_leglter_price"`            //판매법정화폐가격
	SaleImgUrl      string            `json:"sl_img_url"`                  //판매이미지URL
	SaleCoinTknList []SaleCoinTknInfo `json:"sl_coin_token_list" gorm:"-"` //판매코인토큰목록
}

type SaleCoinTknInfo struct {
	BlkchnDvCd          string `json:"blockchain_div_code"`              //블록체인구분코드
	SaleCoinTknCd       string `json:"sl_coin_token_code"`               //판매코인토큰코드
	SaleCoinTknNm       string `json:"sl_coin_token_name"`               //판매코인토큰명
	DcBefSaleCoinTknQnt string `json:"dc_before_sl_coin_token_quantity"` //할인전판매코인토큰수량
	Dcrt                int64  `json:"dicntrate"`                        //할인율
	SaleCoinTknQnt      string `json:"sl_coin_token_quantity"`           //판매코인토큰수량
}

// 판매NFT카드목록조회 회신
type SaleNftCrdListInqReply struct {
	NftCrdSaleList []NftCrdSaleInfo `json:"nft_card_sl_list"` //NFT카드판매목록
}

// 판매NFT카드정보조회 요청
type SaleNftCrdInfoInq struct {
	MmbNo         string `json:"member_number" binding:"required"`       //회원번호
	NftSaleNo     string `json:"nft_sl_number" binding:"required"`       //NFT판매번호
	BlkchnDvCd    string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	SaleCoinTknCd string `json:"sl_coin_token_code" binding:"required"`  //판매코인토큰코드
}

// 판매NFT카드정보조회 회신
type SaleNftCrdInfoInqReply struct {
	NftCrdDvCd     string `json:"nft_card_div_code"`      //NFT카드구분코드
	NftCrdDvNm     string `json:"nft_card_div_name"`      //NFT카드구분명
	NftCrdGrdCd    string `json:"nft_card_grade_code"`    //NFT카드등급코드
	NftCrdGrdNm    string `json:"nft_card_grade_name"`    //NFT카드등급명
	SaleQnt        int64  `json:"sl_quantity"`            //판매수량
	SaleCpltQnt    int64  `json:"sl_compl_quantity"`      //판매완료수량
	NftNm          string `json:"nft_name"`               //NFT명
	NftDestn       string `json:"nft_desctn"`             //NFT설명
	SaleStCd       string `json:"sl_state_code"`          //판매상태코드
	SaleStNm       string `json:"sl_state_name"`          //판매상태명
	BlkchnDvCd     string `json:"blockchain_div_code"`    //블록체인구분코드
	SaleCoinTknCd  string `json:"sl_coin_token_code"`     //판매코인토큰코드
	SaleCoinTknNm  string `json:"sl_coin_token_name"`     //판매코인토큰명
	SaleCoinTknQnt string `json:"sl_coin_token_quantity"` //판매코인토큰수량
	SaleLegtDvCd   string `json:"sl_leglter_div_code"`    //판매법정화폐구분코드
	SaleLegtPrice  int64  `json:"sl_leglter_price"`       //판매법정화폐가격
	SaleImgUrl     string `json:"sl_img_url"`             //판매이미지URL
}

// 판매NFT카드구매
type SaleNftCrdPch struct {
	MmbNo           string `json:"member_number" binding:"required"`           //회원번호
	Pin_No          string `json:"pinnumber" binding:"required"`               //핀번호
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` //구글OTP인증번호
	NftSaleNo       string `json:"nft_sl_number" binding:"required"`           //NFT판매번호
	PchQnt          string `json:"purchase_quantity" binding:"required"`       //구매수량
	CoinTknCd       string `json:"coin_token_code" binding:"required"`         //코인토큰코드
	CoinTknQnt      string `json:"coin_token_quantity" binding:"required"`     //코인토큰수량
}

type SaleNftCrdPchQuery struct {
	NftCrdDvCd     string `json:"nft_card_div_code"`   //NFT카드구분코드
	NftCrdDvNm     string `json:"nft_card_div_name"`   //NFT카드구분명
	NftCrdGrdCd    string `json:"nft_card_grade_code"` //NFT카드등급코드
	NftCrdGrdNm    string `json:"nft_card_grade_name"` //NFT카드등급명
	SaleQnt        int64  `json:"sl_quantity"`
	SaleCpltQnt    int64  `json:"sl_compl_quantity"`
	NftNm          string `json:"nft_name"`           //NFT명
	NftDestn       string `json:"nft_desctn"`         //NFT설명
	SaleStCd       string `json:"sl_state_code"`      //판매상태코드
	SaleStNm       string `json:"sl_state_name"`      //판매상태명
	SaleCoinTknCd  string `json:"sl_coin_token_code"` //판매코인토큰코드
	SaleCoinTknNm  string `json:"sl_coin_token_name"` //판매코인토큰명
	SaleBlkchnDvCd string
	SaleCoinTknQnt string `json:"sl_coin_token_quantity"` //판매코인토큰수량
	SaleLegtDvCd   string `json:"sl_leglter_div_code"`    //판매법정화폐구분코드
	SaleLegtPrice  int64  `json:"sl_leglter_price"`       //판매법정화폐가격
	SaleImgUrl     string `json:"sl_img_url"`             //판매이미지URL
	CoinTknCd      string `json:"coin_token_code"`        //코인토큰코드
	CoinTknQnt     string `json:"coin_token_quantity"`    //코인토큰수량
}

// 판매NFT카드구매
type SaleNftCrdPchReply struct {
	NftCrdDvCd     string `json:"nft_card_div_code"`      //NFT카드구분코드
	NftCrdDvNm     string `json:"nft_card_div_name"`      //NFT카드구분명
	NftCrdGrdCd    string `json:"nft_card_grade_code"`    //NFT카드등급코드
	NftCrdGrdNm    string `json:"nft_card_grade_name"`    //NFT카드등급명
	NftNm          string `json:"nft_name"`               //NFT명
	NftDestn       string `json:"nft_desctn"`             //NFT설명
	SaleStCd       string `json:"sl_state_code"`          //판매상태코드
	SaleStNm       string `json:"sl_state_name"`          //판매상태명
	SaleCoinTknCd  string `json:"sl_coin_token_code"`     //판매코인토큰코드
	SaleCoinTknNm  string `json:"sl_coin_token_name"`     //판매코인토큰명
	SaleCoinTknQnt string `json:"sl_coin_token_quantity"` //판매코인토큰수량
	SaleLegtDvCd   string `json:"sl_leglter_div_code"`    //판매법정화폐구분코드
	SaleLegtPrice  int64  `json:"sl_leglter_price"`       //판매법정화폐가격
	SaleImgUrl     string `json:"sl_img_url"`             //판매이미지URL
	PchQnt         string `json:"purchase_quantity"`      //구매수량
	CoinTknCd      string `json:"coin_token_code"`        //코인토큰코드
	CoinTknQnt     string `json:"coin_token_quantity"`    //코인토큰수량
}
