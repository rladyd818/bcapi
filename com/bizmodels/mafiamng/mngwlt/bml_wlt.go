package mngwlt

import (
	"bcapi/lib/utility/page"
)

// 회원지갑목록조회 요청
type MmbWltListInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`                        //관리자번호
	MmbNm              string `json:"member_name" binding:"omitempty"`                        //회원명                           //닉네임
	MmbNo              string `json:"member_number" binding:"omitempty"`                      //회원번호
	Eml                string `json:"email" binding:"omitempty"`                              //이메일
	CphoneNo           string `json:"mphone_number" binding:"omitempty"`                      //휴대폰번호
	WltStCd            string `json:"wallet_state_code" binding:"omitempty"`                  //지갑상태코드
	BlkchnDvCd         string `json:"blockchain_div_code" binding:"omitempty"`                //블록체인구분코드
	WltRegdtSrchStrdt  string `json:"wallet_registdate_search_startdt" binding:"omitempty"`   //지갑등록일검색시작일
	WltRegdtSrchEnddt  string `json:"wallet_registdate_search_enddate" binding:"omitempty"`   //지갑등록일검색종료일
	ExtnWdrwTcnt       int64  `json:"external_withdrawal_times_count" binding:"omitempty"`    //외부출금횟수
	ExtnWdrwStCd       string `json:"external_withdrawal_state_code" binding:"omitempty"`     //외부출금상태코드
	HoldCoinSrchStrQnt string `json:"holding_coin_search_start_quantity" binding:"omitempty"` //보유코인검색시작수량
	HoldCoinSrchEndQnt string `json:"holding_coin_search_end_quantity" binding:"omitempty"`   //보유코인검색종료수량
	WltAddr            string `json:"wallet_address" binding:"omitempty"`                     //지갑주소
	PageNo             int64  `json:"page_number" binding:"required"`                         //페이지번호
	Pagerecnum         int64  `json:"pagerecnum" binding:"required"`                          //페이지당출력레코드수
}

type MmbWlt struct {
	MmbNo          string `json:"member_number"`                   //회원번호
	Nick           string `json:"nickname"`                        //닉네임
	MmbStNm        string `json:"member_state_name"`               //회원상태명
	BlkchnDvNm     string `json:"blockchain_div_name"`             //블록체인구분명
	CoinTknCd      string `json:"coin_token_code"`                 //코인토큰코드
	BlkchnDvCd     string `json:"blockchain_div_code"`             //블록체인구분코드
	WltNm          string `json:"wallet_name"`                     //지갑명
	HoldCoinTknQnt string `json:"holding_coin_token_quantity"`     //보유코인토큰수량
	WltStNm        string `json:"wallet_state_name"`               //지갑상태명
	WltAddr        string `json:"wallet_address"`                  //지갑주소
	WltRegdt       string `json:"wallet_registdate"`               //지갑등록일
	ExtnWdrwTcnt   int64  `json:"external_withdrawal_times_count"` //외부출금횟수
	ExtnWdrwStNm   string `json:"external_withdrawal_state_name"`  //외부출금상태명
}

// 회원지갑목록조회 회신
type MmbWltListInqReply struct {
	MmbWltList []MmbWlt             `json:"member_wallet_list"` //회원지갑목록
	PageInfo   *page.SimplyPageInfo `json:"page_info"`          //페이지정보
}

// 회원지갑목록조회 요청 v110
type MmbWltListInq_v2 struct {
	AdmnNo             string `json:"admin_number" binding:"required"`                        //관리자번호
	MmbNm              string `json:"member_name" binding:"omitempty"`                        //회원명                           //닉네임
	MmbNo              string `json:"member_number" binding:"omitempty"`                      //회원번호
	Eml                string `json:"email" binding:"omitempty"`                              //이메일
	CphoneNo           string `json:"mphone_number" binding:"omitempty"`                      //휴대폰번호
	WltStCd            string `json:"wallet_state_code" binding:"omitempty"`                  //지갑상태코드
	BlkchnDvCd         string `json:"blockchain_div_code" binding:"omitempty"`                //블록체인구분코드
	WltRegdtSrchStrdt  string `json:"wallet_registdate_search_startdt" binding:"omitempty"`   //지갑등록일검색시작일
	WltRegdtSrchEnddt  string `json:"wallet_registdate_search_enddate" binding:"omitempty"`   //지갑등록일검색종료일
	HoldCoinSrchStrQnt string `json:"holding_coin_search_start_quantity" binding:"omitempty"` //보유코인검색시작수량
	HoldCoinSrchEndQnt string `json:"holding_coin_search_end_quantity" binding:"omitempty"`   //보유코인검색종료수량
	WltAddr            string `json:"wallet_address" binding:"omitempty"`                     //지갑주소
	PageNo             int64  `json:"page_number" binding:"required"`                         //페이지번호
	Pagerecnum         int64  `json:"pagerecnum" binding:"required"`                          //페이지당출력레코드수
}

type MmbWlt_v2 struct {
	MmbNo          string `json:"member_number"`               //회원번호
	Nick           string `json:"nickname"`                    //닉네임
	MmbStNm        string `json:"member_state_name"`           //회원상태명
	BlkchnDvNm     string `json:"blockchain_div_name"`         //블록체인구분명
	CoinTknCd      string `json:"coin_token_code"`             //코인토큰코드
	BlkchnDvCd     string `json:"blockchain_div_code"`         //블록체인구분코드
	WltNm          string `json:"wallet_name"`                 //지갑명
	HoldCoinTknQnt string `json:"holding_coin_token_quantity"` //보유코인토큰수량
	WltStNm        string `json:"wallet_state_name"`           //지갑상태명
	WltAddr        string `json:"wallet_address"`              //지갑주소
	WltRegdt       string `json:"wallet_registdate"`           //지갑등록일
}

// 회원지갑목록조회 회신
type MmbWltListInqReply_v2 struct {
	MmbWltList []MmbWlt_v2          `json:"member_wallet_list"` //회원지갑목록
	PageInfo   *page.SimplyPageInfo `json:"page_info"`          //페이지정보
}

// 회원지갑상세정보조회 요청
type MmbWltDtlsInfoInq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	WltAddr    string `json:"wallet_address" binding:"required"`      //지갑주소
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
}

// 회원지갑상세정보조회 회신
type MmbWltDtlsInfoInqReply struct {
	MmbNo                string `json:"member_number"`                          //회원번호
	Nick                 string `json:"nickname"`                               //닉네임
	MmbStNm              string `json:"member_state_name"`                      //회원상태명
	Ntrydt               string `json:"entrydate"`                              //가입일
	BlkchnDvNm           string `json:"blockchain_div_name"`                    //블록체인구분명
	BlkchnDvCd           string `json:"blockchain_div_code"`                    //블록체인구분코드
	CoinTknCd            string `json:"coin_token_code"`                        //코인토큰코드
	CoinTknDvNm          string `json:"coin_token_div_name"`                    //코인토큰구분명
	WltNm                string `json:"wallet_name"`                            //지갑명
	WltStCd              string `json:"wallet_state_code"`                      //지갑상태코드
	WltAddr              string `json:"wallet_address"`                         //지갑주소
	HoldCoinTknQnt       string `json:"holding_coin_token_quantity"`            //보유코인토큰수량
	BizWltAddr           string `json:"biz_wallet_address"`                     //업무지갑주소
	BizWltHoldCoinTknQnt string `json:"biz_wallet_holding_coin_token_quantity"` //업무지갑보유코인토큰수량
	ExtnWdrwTcnt         int64  `json:"external_withdrawal_times_count"`        //외부출금횟수
	ExtnWdrwStCd         string `json:"external_withdrawal_state_code"`         //외부출금상태코드
	ExtnWdrwStChgdt      string `json:"external_withdrawal_state_chgdate"`      //외부출금상태변경일
}

// 회원지갑상세정보조회 요청 v110
type MmbWltDtlsInfoInq_v2 struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	WltAddr    string `json:"wallet_address" binding:"required"`      //지갑주소
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
}

// 회원지갑상세정보조회 회신 v110
type MmbWltDtlsInfoInqReply_v2 struct {
	MmbNo                string `json:"member_number"`                          //회원번호
	Nick                 string `json:"nickname"`                               //닉네임
	MmbStNm              string `json:"member_state_name"`                      //회원상태명
	Ntrydt               string `json:"entrydate"`                              //가입일
	BlkchnDvNm           string `json:"blockchain_div_name"`                    //블록체인구분명
	BlkchnDvCd           string `json:"blockchain_div_code"`                    //블록체인구분코드
	CoinTknCd            string `json:"coin_token_code"`                        //코인토큰코드
	CoinTknDvNm          string `json:"coin_token_div_name"`                    //코인토큰구분명
	WltNm                string `json:"wallet_name"`                            //지갑명
	WltStCd              string `json:"wallet_state_code"`                      //지갑상태코드
	WltAddr              string `json:"wallet_address"`                         //지갑주소
	HoldCoinTknQnt       string `json:"holding_coin_token_quantity"`            //보유코인토큰수량
	BizWltAddr           string `json:"biz_wallet_address"`                     //업무지갑주소
	BizWltHoldCoinTknQnt string `json:"biz_wallet_holding_coin_token_quantity"` //업무지갑보유코인토큰수량
}

// 회원지갑정보저장 저장
type MmbWltInfoSave struct {
	AdmnNo       string `json:"admin_number" binding:"required"`                   //관리자번호
	MmbNo        string `json:"member_number" binding:"required"`                  //회원번호
	WltAddr      string `json:"wallet_address" binding:"required"`                 //지갑주소
	WltStCd      string `json:"wallet_state_code" binding:"required"`              //지갑상태코드
	ExtnWdrwStCd string `json:"external_withdrawal_state_code" binding:"required"` //외부출금상태코드
	CoinTknCd    string `json:"coin_token_code" binding:"required"`                //코인토큰코드
	BlkchnDvCd   string `json:"blockchain_div_code" binding:"required"`            //블록체인구분코드
}

// 회원지갑거래목록조회 요청
type MmbWltTrscListInq struct {
	AdmnNo              string `json:"admin_number" binding:"required"`                         //관리자번호
	MmbNo               string `json:"member_number" binding:"required"`                        //회원번호
	BlkchnDvCd          string `json:"blockchain_div_code" binding:"required"`                  //블록체인구분코드
	CoinTknCd           string `json:"coin_token_code" binding:"required"`                      //코인토큰코드
	WltAddr             string `json:"wallet_address" binding:"required"`                       //지갑주소
	TrmsDvSrchInoutDvCd string `json:"tranmsn_div_search_insouts_div_code" binding:"omitempty"` //전송구분검색내외부구분코드
	TrmsDvSrchTrmsDvCd  string `json:"tranmsn_div_search_tranmsn_div_code" binding:"omitempty"` //전송구분검색전송구분코드
	TrmsStCd            string `json:"tranmsn_state_code" binding:"omitempty"`                  //전송상태코드
	WltTrscSrchDvCd     string `json:"wallet_transaction_search_div_code" binding:"omitempty"`  //지갑거래검색구분코드
	Srchw               string `json:"srchtext" binding:"omitempty"`                            //검색어
	TrmsStrdt           string `json:"tranmsn_startdt" binding:"omitempty"`                     //전송시작일
	TrmsEnddt           string `json:"tranmsn_enddate" binding:"omitempty"`                     //전송종료일
	PageNo              int64  `json:"page_number" binding:"required"`                          //페이지번호
	Pagerecnum          int64  `json:"pagerecnum" binding:"required"`                           //페이지당출력레코드수
}

type MmbWltTrsc struct {
	Trmsdt          string `json:"tranmsndt"`                        //전송일
	CoinTknDvNm     string `json:"coin_token_div_name"`              //코인토큰구분명
	TrmsDvNm        string `json:"tranmsn_div_name"`                 //전송구분명
	TrscStNm        string `json:"transaction_state_name"`           //거래상태명
	WdrwNm          string `json:"withdrawal_name"`                  //출금명
	RcvNm           string `json:"receive_name"`                     //입금명
	TrscCoinQnt     string `json:"transaction_coin_quantity"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity"` //거래수수료코인수량
	TrsnId          string `json:"transaction_id"`                   //트랜잭션ID
	TrsnLnkUrl      string `json:"transaction_lnk_url"`              //트랜잭션링크URL
}

// 회원지갑거래목록조회 회신
type MmbWltTrscListInqReply struct {
	MmbWltTrscList []MmbWltTrsc         `json:"member_wallet_transaction_list"` //회원지갑거래목록
	PageInfo       *page.SimplyPageInfo `json:"page_info"`                      //페이지정보
}

// 회원지갑외부출금지갑목록조회 요청
type MmbWltExtnWdrwWltListInq struct {
	AdmnNo           string `json:"admin_number" binding:"required"`                            //관리자번호
	MmbNo            string `json:"member_number" binding:"required"`                           //회원번호
	BlkchnDvCd       string `json:"blockchain_div_code" binding:"required"`                     //블록체인구분코드
	CoinTknCd        string `json:"coin_token_code" binding:"required"`                         //코인토큰코드
	ExtnWdrwWltAddr  string `json:"external_withdrawal_wallet_address" binding:"omitempty"`     //외부출금지갑주소
	ExtnWdrwProcStCd string `json:"external_withdrawal_process_state_code" binding:"omitempty"` //외부출금처리상태코드
	PageNo           int64  `json:"page_number" binding:"required"`                             //페이지번호
	Pagerecnum       int64  `json:"pagerecnum" binding:"required"`                              //페이지당출력레코드수
}

type ExtnWdrwWlt struct {
	ExtnWdrwWltAddr string `json:"external_withdrawal_wallet_address"` //외부출금지갑주소
	ExtnWdrwStNm    string `json:"external_withdrawal_state_name"`     //외부출금상태명
	ExtnWdrwTcnt    string `json:"external_withdrawal_times_count"`    //외부출금횟수
	Regdt           string `json:"registdate"`                         //등록일
	Regr            string `json:"regusr"`                             //등록자
	Moddt           string `json:"moddate"`                            //수정일
	Modifr          string `json:"modusr"`                             //수정자
}

// 회원지갑외부출금지갑목록조회 회신
type MmbWltExtnWdrwWltListInqReply struct {
	ExtnWdrwWltList []ExtnWdrwWlt        `json:"external_withdrawal_wallet_list"` //외부출금지갑목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                       //페이지정보
}

// 회원지갑입출금목록조회 요청
type MmbWltDptwdlListInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`                            //관리자번호
	MmbNm              string `json:"member_name" binding:"omitempty"`                            //회원명
	MmbNo              string `json:"member_number" binding:"omitempty"`                          //회원번호
	Eml                string `json:"email" binding:"omitempty"`                                  //이메일
	CphoneNo           string `json:"mphone_number" binding:"omitempty"`                          //휴대폰번호
	TrscStCd           string `json:"transaction_state_code" binding:"omitempty"`                 //거래상태코드
	BlkchnDvCd         string `json:"blockchain_div_code" binding:"omitempty"`                    //블록체인구분코드
	DptwdlDtSrchDvCd   string `json:"deptwidal_date_search_div_code" binding:"omitempty"`         //입출금일자검색구분코드
	DptwdlDtSrchStrdt  string `json:"deptwidal_date_search_startdt" binding:"omitempty"`          //입출금일자검색시작일
	DptwdlDtSrchEnddt  string `json:"deptwidal_date_search_enddate" binding:"omitempty"`          //입출금일자검색종료일
	ExtnWdrwTcnt       string `json:"external_withdrawal_times_count" binding:"omitempty"`        //외부출금횟수
	ExtnWdrwStCd       string `json:"external_withdrawal_state_code" binding:"omitempty"`         //외부출금상태코드
	TrmsDvCd           string `json:"tranmsn_div_code" binding:"omitempty"`                       //전송구분코드
	WltAddr            string `json:"wallet_address" binding:"omitempty"`                         //지갑주소
	TrscCoinSrchStrQnt string `json:"transaction_coin_search_start_quantity" binding:"omitempty"` //거래코인검색시작수량
	TrscCoinSrchEndQnt string `json:"transaction_coin_search_end_quantity" binding:"omitempty"`   //거래코인검색종료수량
	TrsnId             string `json:"transaction_id" binding:"omitempty"`                         //트랜잭션ID
	PageNo             int64  `json:"page_number" binding:"required"`                             //페이지번호
	Pagerecnum         int64  `json:"pagerecnum" binding:"required"`                              //페이지당출력레코드수
}

type MmbWltDptwd struct {
	TrmsReqdt       string `json:"tranmsn_requestdate"`              //전송요청일
	Trmsdt          string `json:"tranmsndt"`                        //전송일
	ExtnWdrwTcnt    int64  `json:"external_withdrawal_times_count"`  //외부출금횟수
	ExtnWdrwStNm    string `json:"external_withdrawal_state_name"`   //외부출금상태명
	BlkchnDvNm      string `json:"blockchain_div_name"`              //블록체인구분명
	TrmsDvNm        string `json:"tranmsn_div_name"`                 //전송구분명
	TrscStNm        string `json:"transaction_state_name"`           //거래상태명
	WdrwNm          string `json:"withdrawal_name"`                  //출금명
	RcvNm           string `json:"receive_name"`                     //입금명
	TrscCoinQnt     string `json:"transaction_coin_quantity"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity"` //거래수수료코인수량
	TrsnId          string `json:"transaction_id"`                   //트랜잭션ID
	MmbNo           string `json:"member_number"`                    //회원번호
	WltTrscNo       string `json:"wallet_transaction_number"`        //지갑거래번호
	WltAddr         string `json:"wallet_address"`                   //지갑주소
}

// 회원지갑입출금목록조회 회신
type MmbWltDptwdlListInqReply struct {
	MmbWltDptwdlList []MmbWltDptwd        `json:"member_wallet_deptwidal_list"` //회원지갑입출금목록
	PageInfo         *page.SimplyPageInfo `json:"page_info"`                    //페이지정보
}

// 회원지갑입출금상세정보조회 요청
type MmbWltDptwdlDtlsInfoInq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`              //관리자번호
	MmbNo     string `json:"member_number" binding:"required"`             //회원번호
	WltTrscNo string `json:"wallet_transaction_number" binding:"required"` //지갑거래번호
	WltAddr   string `json:"wallet_address" binding:"required"`            //지갑주소
}

// 회원지갑입출금상세정보조회 회신
type MmbWltDptwdlDtlsInfoInqReply struct {
	ExtnWdrwTcnt    int64  `json:"external_withdrawal_times_count"`  //외부출금횟수
	ExtnWdrwStNm    string `json:"external_withdrawal_state_name"`   //외부출금상태명
	BlkchnDvNm      string `json:"blockchain_div_name"`              //블록체인구분명
	TrmsDvNm        string `json:"tranmsn_div_name"`                 //전송구분명
	TrscStNm        string `json:"transaction_state_name"`           //거래상태명
	TrscCoinQnt     string `json:"transaction_coin_quantity"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity"` //거래수수료코인수량
	HoldCoinTknQnt  string `json:"holding_coin_token_quantity"`      //보유코인토큰수량
	WdrwWltAddr     string `json:"withdrawal_wallet_address"`        //출금지갑주소
	WdrwWltNm       string `json:"withdrawal_wallet_name"`           //출금지갑명
	WdrwMmbNm       string `json:"withdrawal_member_name"`           //출금회원명
	RcvWltAddr      string `json:"receive_wallet_address"`           //입금지갑주소
	RcvWltNm        string `json:"receive_wallet_name"`              //입금지갑명
	RcvMmbNm        string `json:"receive_member_name"`              //입금회원명
	TrsnId          string `json:"transaction_id"`                   //트랜잭션ID
}

// 회원지갑입출금출금처리 요청
type MmbWltDptwdlWdrwProc struct {
	AdmnNo    string `json:"admin_number" binding:"required"`              //관리자번호
	MmbNo     string `json:"member_number" binding:"required"`             //회원번호
	WltTrscNo string `json:"wallet_transaction_number" binding:"required"` //지갑거래번호
	WltAddr   string `json:"wallet_address" binding:"required"`            //지갑주소
}

// 회원지갑입출금출금취소 요청
type MmbWltDptwdlWdrwCan struct {
	AdmnNo    string `json:"admin_number" binding:"required"`              //관리자번호
	MmbNo     string `json:"member_number" binding:"required"`             //회원번호
	WltTrscNo string `json:"wallet_transaction_number" binding:"required"` //지갑거래번호
	WltAddr   string `json:"wallet_address" binding:"required"`            //지갑주소
}
