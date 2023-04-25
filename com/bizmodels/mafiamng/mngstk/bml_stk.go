package mngstk

import (
	"bcapi/lib/utility/page"
)

// 유니온카드스테이킹보상인출목록조회 요청
type UninCrdStkRwrdWitdrListInq struct {
	AdmnNo              string `json:"admin_number" binding:"required"`                           //관리자번호
	Nick                string `json:"nickname" binding:"omitempty"`                              //닉네임
	MmbNo               string `json:"member_number" binding:"omitempty"`                         //회원번호
	Eml                 string `json:"email" binding:"omitempty"`                                 //이메일
	CphoneNo            string `json:"mphone_number" binding:"omitempty"`                         //휴대폰번호
	WitdrSrchStrQnt     string `json:"wthdwl_search_start_quantity" binding:"omitempty"`          //인출검색시작수량
	WitdrSrchEndQnt     string `json:"wthdwl_search_end_quantity" binding:"omitempty"`            //인출검색종료수량
	WitdrPosbSrchStrQnt string `json:"wthdwl_possible_search_start_quantity" binding:"omitempty"` //인출가능검색시작수량
	WitdrPosbSrchEndQnt string `json:"wthdwl_possible_search_end_quantity" binding:"omitempty"`   //인출가능검색종료수량
	RwrdSrchStrQnt      string `json:"reward_search_start_quantity" binding:"omitempty"`          //보상검색시작수량
	RwrdSrchEndQnt      string `json:"reward_search_end_quantity" binding:"omitempty"`            //보상검색종료수량
	PageNo              int64  `json:"page_number" binding:"required"`                            //페이지번호
	Pagerecnum          int64  `json:"pagerecnum" binding:"required"`                             //페이지당출력레코드수
}

type StkRwrdWitdr struct {
	Nick         string `json:"nickname"`                 //닉네임
	MmbNo        string `json:"member_number"`            //회원번호
	Eml          string `json:"email"`                    //이메일
	CphoneNo     string `json:"mphone_number"`            //휴대폰번호
	BlkchnDvCd   string `json:"blockchain_div_code"`      //블록체인구분코드
	BlkchnDvNm   string `json:"blockchain_div_name"`      //블록체인구분명
	CoinTknCd    string `json:"coin_token_code"`          //코인토큰코드
	CoinTknNm    string `json:"coin_token_name"`          //코인토큰명
	TotRwrdQnt   string `json:"tot_reward_quantity"`      //총보상수량
	TotWitdrQnt  string `json:"tot_wthdwl_quantity"`      //총인출수량
	WitdrPosbQnt string `json:"wthdwl_possible_quantity"` //인출가능수량
}

// 유니온카드스테이킹보상인출목록조회 회신
type UninCrdStkRwrdWitdrListInqReply struct {
	StkRwrdWitdrList []StkRwrdWitdr       `json:"stakg_reward_wthdwl_list"` //스테이킹보상인출목록
	PageInfo         *page.SimplyPageInfo `json:"page_info"`                //페이지정보
}

// 스테이킹보상이력목록조회 요청
type StkRwrdHistListInq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	PageNo     int64  `json:"page_number" binding:"required"`         //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`          //페이지당출력레코드수
}

type StkRwrdHist struct {
	NftCrdNo       string `json:"nft_card_number"`         //NFT카드번호
	PaymCpldt      string `json:"pmt_compdt"`              //지급완료일
	BlkchnDvNm     string `json:"blockchain_div_name"`     //블록체인구분명
	PaymCoinTknQnt string `json:"pmt_coin_token_quantity"` //지급코인토큰수량
}

// 스테이킹보상이력목록조회 회신
type StkRwrdHistListInqReply struct {
	TotRwrdQnt      string               `json:"tot_reward_quantity"`                //총보상수량
	StkRwrdHistList []StkRwrdHist        `json:"stakg_reward_history_list" gorm:"-"` //스테이킹보상이력목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                          //페이지정보
}

// 스테이킹인출이력목록조회 요청
type StkWitdrHistListInq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	PageNo     int64  `json:"page_number" binding:"required"`         //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`          //페이지당출력레코드수
}

type StkWitdrHist struct {
	WitdrReqdt     string `json:"wthdwl_requestdate"`      //인출요청일
	WitdrCpldt     string `json:"wthdwl_compdt"`           //인출완료일
	WitdrStNm      string `json:"wthdwl_state_name"`       //인출상태명
	BlkchnDvNm     string `json:"blockchain_div_name"`     //블록체인구분명
	PaymCoinTknQnt string `json:"pmt_coin_token_quantity"` //지급코인토큰수량
}

// 스테이킹인출이력목록조회 회신
type StkWitdrHistListInqReply struct {
	TotWitdrQnt      string               `json:"tot_wthdwl_quantity"`       //총인출수량
	StkWitdrHistList []StkWitdrHist       `json:"stakg_wthdwl_history_list"` //스테이킹인출이력목록
	PageInfo         *page.SimplyPageInfo `json:"page_info"`                 //페이지정보
}
