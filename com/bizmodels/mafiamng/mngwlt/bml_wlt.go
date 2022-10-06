package mngwlt

// 회원지갑목록조회 요청
type MmbWltListInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`                        //관리자번호
	MmbNm              string `json:"member_name" binding:"omitempty"`                        //회원명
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
	MmbWltList []MmbWlt `json:"member_wallet_list"` //회원지갑목록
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
