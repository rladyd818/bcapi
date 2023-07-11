package wlt

// 클레이튼지갑생성 요청
type KlytWltCre struct {
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
}

// 회원지갑목록조회 지갑목록
type WltList struct {
	BlkchnDvCd    string `json:"blockchain_div_code"`   //블록체인구분코드
	BlkchnDvNm    string `json:"blockchain_div_name"`   //블록체인구분명
	WltStCd       string `json:"wallet_state_code"`     //지갑상태코드
	WltStNm       string `json:"wallet_state_name"`     //지갑상태명
	CoinTknCd     string `json:"coin_token_code"`       //코인토큰코드
	CoinTknNm     string `json:"coin_token_name"`       //코인토큰명
	CoinTknImgUrl string `json:"coin_token_img_url"`    //코인토큰이미지url
	HoldCoinQnt   string `json:"holding_coin_quantity"` //보유코인수량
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
	Trmsdt         string `json:"tranmsndt" gorm:"column:trmsdt"`              //전송일
	TrsnId         string `json:"transaction_id" gorm:"column:trsn_id"`        //트랜잭션ID
	TrmsStNm       string `json:"tranmsn_state_name" gorm:"column:trms_st_nm"` //전송상태명
	TrmsDvNm       string `json:"tranmsn_div_name"`                            //전송구분명
	WdrwMmbNick    string `json:"withdrawal_member_nickname"`                  //출금회원닉네임
	WdrwWltAddr    string `json:"withdrawal_wallet_address"`                   //출금지갑주소
	RcvMmbNick     string `json:"receive_member_nickname"`                     //입금회원닉네임
	RcvWltAddr     string `json:"receive_wallet_address"`                      //입금지갑주소
	TrmsCoinNm     string `json:"tranmsn_coin_name"`                           //전송코인명
	TrmsCoinTknQnt string `json:"tranmsn_coin_token_quantity"`                 //전송코인토큰수량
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
	DptwdlList []DptwdlList `json:"deptwidal_list"` //입출금목록
	// bmlcommon.PageInfo              //페이지정보
}

// 지갑출금요청 요청
type WltWdrwReq struct {
	MmbNo           string `json:"member_number" binding:"required"`           //회원번호
	CoinTknCd       string `json:"coin_token_code" binding:"required"`         //코인토큰코드
	RcvWltAddr      string `json:"receive_wallet_address" binding:"required"`  //입금지갑주소
	RcvCoinQnt      string `json:"receive_coin_quantity" binding:"required"`   //입금코인수량
	TrmsComm        string `json:"tranmsn_commis" binding:"required"`          //전송수수료
	Pin_No          string `json:"pinnumber" binding:"required"`               //핀번호
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` //구글OTP인증번호
}

// 지갑출금요청 응답
type WltWdrwReqReply struct {
	TrmsStCd string `json:"tranmsn_state_code"` //전송상태코드
	TrmsStNm string `json:"tranmsn_state_name"` //전송상태명
}

type WdrwWltQnt struct {
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"`       //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`           //코인토큰코드
	WdrwTknQnt string `json:"withdrawal_token_quantity" binding:"required"` //출금토큰수량
}

// 지갑토큰출금요청 요청
type WltTknWdrwReq struct {
	MmbNo           string       `json:"member_number" binding:"required"`                   //회원번호
	CoinTknCd       string       `json:"coin_token_code" binding:"required"`                 //코인토큰코드
	RcvBlkchnDvCd   string       `json:"receive_blockchain_div_code" binding:"required"`     //입금블록체인구분코드
	RcvWltAddr      string       `json:"receive_wallet_address" binding:"required"`          //입금지갑주소
	RcvCoinQnt      string       `json:"receive_coin_quantity" binding:"required"`           //입금코인수량
	TrmsComm        string       `json:"tranmsn_commis" binding:"required"`                  //전송수수료
	Pin_No          string       `json:"pinnumber" binding:"required"`                       //핀번호
	GoglOtimpCertNo string       `json:"gogle_otp_certfc_number" binding:"required"`         //구글OTP인증번호
	WdrwWltQntList  []WdrwWltQnt `json:"withdrawal_wallet_quantity_list" binding:"required"` //출금지갑수량목록
}

// 지갑토큰출금요청 회신
type WltTknWdrwReqReply struct {
	TrmsStCd string `json:"tranmsn_state_code"` //전송상태코드
	TrmsStNm string `json:"tranmsn_state_name"` //전송상태명
}
