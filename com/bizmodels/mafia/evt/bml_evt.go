package evt

// 이벤트조회요청정보
type EvntInqReqInfo struct {
	MmbRegId  string `json:"member_reg_id"`   //회원등록ID
	EvntCd    string `json:"event_code"`      //이벤트코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
}

// 이벤트조회회신정보
type EvntInqReplyInfo struct {
	EvntList evntInfo `json:"event_list"` //이벤트목록
}

// 이벤트정보
type evntInfo struct {
	EvntPrnTypCd        string                `json:"event_print_type_code"`         //이벤트출력유형코드
	EvntPageUrl         string                `json:"event_page_url"`                //이벤트페이지URL
	EvntCtt             string                `json:"event_contents"`                //이벤트내용
	AirdpEvntList       []airdpEvntInfo       `json:"airdrp_event_list"`             //에어드롭이벤트목록
	CartMmbNtryEvntList []cartMmbNtryEvntInfo `json:"cartl_member_entry_event_list"` //카르텔회원가입이벤트목록
	VotEvntInfo         votEvntInfo           `json:"vote_event_info"`               //투표이벤트정보
}

// 에어드롭이벤트정보
type airdpEvntInfo struct {
	AirdpNo    string `json:"airdrp_number"`       //에어드롭번호
	BlkchnDvCd string `json:"blockchain_div_code"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code"`     //코인토큰코드
	CoinTknNm  string `json:"coin_token_name"`     //코인토큰명
	AirdpQnt   string `json:"airdrp_quantity"`     //에어드롭수량
}

// 카르텔회원가입이벤트정보
type cartMmbNtryEvntInfo struct {
	CartNo string `json:"cartl_number"` //카르텔번호
	CartNm string `json:"cartl_name"`   //카르텔명
}

// 투표이벤트정보
type votEvntInfo struct {
	VotEvntNo        string            `json:"vote_event_number"`           //투표이벤트번호
	VotEvntTypCd     string            `json:"vote_event_type_code"`        //투표이벤트유형코드
	VotEvntOptoTypCd string            `json:"vote_event_optiop_type_code"` //투표이벤트선택지유형코드
	VotEvntItemCnt   string            `json:"vote_event_item_count"`       //투표이벤트항목수
	VotEvntOptoList  []votEvntOptoInfo `json:"vote_event_optiop_list"`      //투표이벤트선택지목록
}

// 투표이벤트선택지정보
type votEvntOptoInfo struct {
	OptoNo    string `json:"optiop_number"`     //선택지번호
	ItemNm    string `json:"item_name"`         //항목명
	RcgnValue string `json:"recognition_value"` //식별값
}

// 이벤트처리요청정보
type EvntProcReqInfo struct {
	MmbRegId string `json:"member_reg_id"` //회원등록ID
	EvntCd   string `json:"event_code"`    //이벤트코드
}

// 이벤트처리회신정보
type EvntProcReplyInfo struct {
	AirdpRsltList        []airdpRsltInfo        `json:"airdrp_result_list" binding:"required"`                 //에어드롭결과목록
	CartAutoNtryRsltList []cartAutoNtryRsltInfo `json:"cartl_automation_entry_result_list" binding:"required"` //카르텔자동가입결과목록
}

// 에어드롭결과정보
type airdpRsltInfo struct {
	AirdpNo    string `json:"airdrp_number" binding:"required"`       //에어드롭번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	CoinTknNm  string `json:"coin_token_name" binding:"required"`     //코인토큰명
	AirdpQnt   string `json:"airdrp_quantity" binding:"required"`     //에어드롭수량
}

// 카르텔자동가입결과정보
type cartAutoNtryRsltInfo struct {
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
}

// 투표이벤트처리요청정보
type VotEvntProcReqInfo struct {
	MmbRegId    string        `json:"member_reg_id"`           //회원등록ID
	EvntCd      string        `json:"event_code"`              //이벤트코드
	VotPtcnList []votPtcnInfo `json:"vote_participation_list"` //투표참여목록
}

// 투표참여정보
type votPtcnInfo struct {
	VotOptoNo   string `json:"vote_optiop_number"` //투표선택지번호
	VotChoValue string `json:"vote_choice_value"`  //투표선택값
}
