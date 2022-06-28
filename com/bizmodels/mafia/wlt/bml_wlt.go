package wlt

import (
	bmlcommon "bcapi/com/bizmodels/common"
)

// 클레이튼주소정보조회 요청
type KlytAddrInfoInq struct {
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
}

// 클레이튼주소정보조회 응답
type KlytAddrInfoInqReply struct {
	WltAddr string `json:"wallet_address"` //지갑주소
}

// 클레이튼지갑생성 요청
type KlytWltCre struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 회원지갑목록조회 지갑목록
type WltList struct {
	CoinTknCd     string `json:"coin_token_code"`       //코인토큰코드
	CoinTknNm     string `json:"coin_token_name"`       //코인토큰명
	CoinTknImgUrl string `json:"coin_token_img_url"`    //코인토큰이미지url
	HoldCoinQnt   int64  `json:"holding_coin_quantity"` //보유코인수량
}

// 회원지갑목록조회 요청
type MmbWltListInq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 회원지갑목록조회 응답
type MmbWltListInqReply struct {
	WltList []WltList `json:"wallet_list"` //지갑목록
}

// 입출금목록
type DptwdlList struct {
	Trmsdt   string `json:"tranmsndt" gorm:"column:trmsdt"`              //전송일
	TrsnId   string `json:"transaction_id" gorm:"column:trsn_id"`        //트랜잭션ID
	TrmsStNm string `json:"tranmsn_state_name" gorm:"column:trms_st_nm"` //전송상태명
}

// 회원지갑입출금목록조회 요청
type MmbWltDptwdlListInq struct {
	MmbNo      string `json:"member_number" binding:"required"`   //회원번호
	CoinTknCd  string `json:"coin_token_code" binding:"required"` //코인토큰코드
	PageNo     int64  `json:"page_number" binding:"required"`     //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`      //페이지당출력레코드수
}

// 회원지갑입출금목록조회 응답
type MmbWltDptwdlListInqReply struct {
	DptwdlList []DptwdlList           `json:"deptwidal_list"` //입출금목록
	PageInfo   bmlcommon.PageDtlsInfo `json:"page_info"`      //페이지정보
}

// 클레이튼지갑출금요청 요청
type KlytWltWdrwReq struct {
	MmbNo      string `json:"member_number" binding:"required"`          //회원번호
	CoinTknCd  string `json:"coin_token_code" binding:"required"`        //코인토큰코드
	RcvWltAddr string `json:"receive_wallet_address" binding:"required"` //입금지갑주소
	RcvCoinQnt string `json:"receive_coin_quantity" binding:"required"`  //입금코인수량
	TrmsComm   string `json:"tranmsn_commis" binding:"required"`         //전송수수료
	Pin_No     int64  `json:"pinnumber" binding:"required"`              //핀번호
}

// 클레이튼지갑출금요청 응답
type KlytWltWdrwReqReply struct {
	TrmsStCd string `json:"tranmsn_state_code"` //전송상태코드
	TrmsStNm string `json:"tranmsn_state_name"` //전송상태명
}

// 마피아NFT카드판매정보조회 거래정보목록
type TrscInfoList struct {
	CoinTknCd string `json:"coin_token_code"` //코인토큰코드
	// HoldCoinTknQnt  float64 `json:"holding_coin_token_quantity"`      //보유코인토큰수량
	HoldCoinTknQnt  string `json:"holding_coin_token_quantity"`      //보유코인토큰수량
	TrscCoinQnt     int64  `json:"transaction_coin_quantity"`        //거래코인수량
	TrscCommCoinQnt int64  `json:"transaction_commis_coin_quantity"` //거래수수료코인수량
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
	Pin_No          int64  `json:"pinnumber" binding:"required"`                        //핀번호
	CoinTknCd       string `json:"coin_token_code" binding:"required"`                  //코인토큰코드
	TrscCoinQnt     string `json:"transaction_coin_quantity" binding:"required"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity" binding:"required"` //거래수수료코인수량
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
	Pin_No          int64  `json:"pinnumber" binding:"required"`                        //핀번호
	CoinTknCd       string `json:"coin_token_code" binding:"required"`                  //코인토큰코드
	TrscCoinQnt     string `json:"transaction_coin_quantity" binding:"required"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity" binding:"required"` //거래수수료코인수량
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
