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
