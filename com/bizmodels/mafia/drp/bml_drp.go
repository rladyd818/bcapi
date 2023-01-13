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
	nftSaleNo       string            `json:"nft_sl_number"`                //NFT판매번호
	NftCrdDvCd      string            `json:"nft_card_div_code"`            //NFT카드구분코드
	NftCrdDvNm      string            `json:"nft_card_div_name"`            //NFT카드구분명
	NftCrdGrdCd     string            `json:"nft_card_grade_code"`          //NFT카드등급코드
	NftCrdGrdNm     string            `json:"nft_card_grade_name"`          //NFT카드등급명
	SaleQnt         int64             `json:"sl_quantity"`                  //판매수량
	SaleCpltQnt     int64             `json:"sl_compl_quantity"`            //판매완료수량
	NftNm           string            `json:"nft_name"`                     //NFT명
	NftDestn        string            `json:"nft_desctn"`                   //NFT설명
	SaleStCd        string            `json:"sl_state_code"`                //판매상태코드
	SaleStNm        string            `json:"sl_state_name"`                //판매상태명
	SaleLegtDvCd    string            `json:"sl_leglter_div_code"`          //판매법정화폐구분코드
	SaleLegtPrice   int64             `json:"sl_leglter_price"`             //판매법정화폐가격
	SaleImgUrl      string            `json:"sl_img_url"`                   //판매이미지URL
	SaleCoinTknList []SaleCoinTknInfo `json:"sl_coin_token_list"  gorm:"-"` //판매코인토큰목록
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
	SaleLegtDvCd   string `json:"sl_leglter_div_code"`    //판매법정화폐구분코드
	SaleLegtPrice  int64  `json:"sl_leglter_price"`       //판매법정화폐가격
	SaleImgUrl     string `json:"sl_img_url"`             //판매이미지URL
	BlkchnDvCd     string `json:"blockchain_div_code"`    //블록체인구분코드
	SaleCoinTknCd  string `json:"sl_coin_token_code"`     //판매코인토큰코드
	SaleCoinTknNm  string `json:"sl_coin_token_name"`     //판매코인토큰명
	SaleCoinTknQnt string `json:"sl_coin_token_quantity"` //판매코인토큰수량
}

// 마피아NFT카드구매요청 요청
type MafNftCrdPchReq struct {
	MmbNo           string `json:"member_number" binding:"required"`                    //회원번호
	Pin_No          string `json:"pinnumber" binding:"required"`                        //핀번호
	CoinTknCd       string `json:"coin_token_code" binding:"required"`                  //코인토큰코드
	TrscCoinQnt     string `json:"transaction_coin_quantity" binding:"required"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity" binding:"required"` //거래수수료코인수량
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"`          //구글OTP인증번호
}

// 마피아NFT카드구매요청 회신
type MafNftCrdPchReqReply struct {
	MafNftCrdNo     string `json:"mafi_nft_card_number"`         //마피아NFT카드번호
	MafNftCrdNm     string `json:"mafi_nft_card_name"`           //마피아NFT카드명
	MafNftCrdDestn  string `json:"mafi_nft_card_desctn"`         //마피아NFT카드설명
	MafNftCrdImgUrl string `json:"mafi_nft_card_img_url"`        //마피아NFT카드이미지URL
	MafNftCrdDvCd   string `json:"mafi_nft_card_div_code"`       //마피아NFT카드구분코드
	MafNftCrdGrdCd  string `json:"mafi_nft_card_grade_code"`     //마피아NFT카드등급코드
	MafNftCrdAfltCd string `json:"mafi_nft_card_affiliate_code"` //마피아NFT카드계열코드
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
	BlkchnDvCd     string `json:"blockchain_div_code"`    //블록체인구분코드
	SaleCoinTknCd  string `json:"sl_coin_token_code"`     //판매코인토큰코드
	SaleCoinTknNm  string `json:"sl_coin_token_name"`     //판매코인토큰명
	SaleCoinTknQnt string `json:"sl_coin_token_quantity"` //판매코인토큰수량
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
