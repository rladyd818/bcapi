package drp

// 마피아NFT카드판매정보조회 거래정보목록
type TrscInfoList struct {
	CoinTknCd string `json:"coin_token_code"` //코인토큰코드
	// HoldCoinTknQnt  float64 `json:"holding_coin_token_quantity"`      //보유코인토큰수량
	HoldCoinTknQnt  string `json:"holding_coin_token_quantity"`      //보유코인토큰수량
	TrscCoinQnt     string `json:"transaction_coin_quantity"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity"` //거래수수료코인수량
}

// 마피아NFT카드판매정보조회 요청
type MafNftCrdSaleInfoInq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 마피아NFT카드판매정보조회 요청
type MafNftCrdSaleInfoInqReply struct {
	TrscInfoList []TrscInfoList `json:"transaction_info_list"` //거래정보목록
}

// 마피아NFT카드구매요청 요청
type KlytMafNftCrdPchReq struct {
	MmbNo           string `json:"member_number" binding:"required"`                    //회원번호
	Pin_No          string `json:"pinnumber" binding:"required"`                        //핀번호
	CoinTknCd       string `json:"coin_token_code" binding:"required"`                  //코인토큰코드
	TrscCoinQnt     string `json:"transaction_coin_quantity" binding:"required"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity" binding:"required"` //거래수수료코인수량
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"`          //구글OTP인증번호
}

// 마피아NFT카드구매요청 회신
type KlytMafNftCrdPchReqReply struct {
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
