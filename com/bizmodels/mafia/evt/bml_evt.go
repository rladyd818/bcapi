package evt

// 이벤트조회요청정보
type EvntInqReqInfo struct {
	MmbRegId  string `json:"member_reg_id"`   //회원등록ID
	EvntCd    string `json:"event_code"`      //이벤트코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
}

// 이벤트조회회신정보
type EvntInqReplyInfo struct {
	EvntInfo EvntInfo `json:"event_info"` //이벤트정보
}

// 이벤트정보
type EvntInfo struct {
	EvntPrnTypCd        string                `json:"event_print_type_code"`         //이벤트출력유형코드
	EvntPageUrl         string                `json:"event_page_url"`                //이벤트페이지URL
	EvntCtt             string                `json:"event_contents"`                //이벤트내용
	AirdpEvntList       []AirdpEvntInfo       `json:"airdrp_event_list"`             //에어드롭이벤트목록
	CartMmbNtryEvntList []CartMmbNtryEvntInfo `json:"cartl_member_entry_event_list"` //카르텔회원가입이벤트목록
	VotEvntInfo         VotEvntInfo           `json:"vote_event_info"`               //투표이벤트정보
}

// 에어드롭이벤트정보
type AirdpEvntInfo struct {
	AirdpNo    string `json:"airdrp_number" gorm:"column:airdp_no"`           //에어드롭번호
	BlkchnDvCd string `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" gorm:"column:coin_tkn_cd"`      //코인토큰코드
	CoinTknNm  string `json:"coin_token_name" gorm:"column:coin_tkn_nm"`      //코인토큰명
	AirdpQnt   int64  `json:"airdrp_quantity" gorm:"column:airdp_qnt"`        //에어드롭수량
}

// 카르텔회원가입이벤트정보
type CartMmbNtryEvntInfo struct {
	CartNo string `json:"cartl_number" gorm:"column:cart_no"` //카르텔번호
	CartNm string `json:"cartl_name" gorm:"column:cart_nm"`   //카르텔명
}

// 투표이벤트정보임시
type VotEvntInfoTmp struct {
	VotEvntNo        string `json:"vote_event_number" gorm:"column:vot_evnt_no"`                    //투표이벤트번호
	VotEvntTypCd     string `json:"vote_event_type_code" gorm:"column:vot_evnt_typ_cd"`             //투표이벤트유형코드
	VotEvntOptoTypCd string `json:"vote_event_optiop_type_code" gorm:"column:vot_evnt_opto_typ_cd"` //투표이벤트선택지유형코드
	VotEvntItemCnt   int64  `json:"vote_event_item_count" gorm:"column:vot_evnt_item_cnt"`          //투표이벤트항목수
}

// 투표이벤트정보
type VotEvntInfo struct {
	VotEvntNo        string            `json:"vote_event_number" gorm:"column:vot_evnt_no"`                    //투표이벤트번호
	VotEvntTypCd     string            `json:"vote_event_type_code" gorm:"column:vot_evnt_typ_cd"`             //투표이벤트유형코드
	VotEvntOptoTypCd string            `json:"vote_event_optiop_type_code" gorm:"column:vot_evnt_opto_typ_cd"` //투표이벤트선택지유형코드
	VotEvntItemCnt   int64             `json:"vote_event_item_count" gorm:"column:vot_evnt_item_cnt"`          //투표이벤트항목수
	VotEvntOptoList  []VotEvntOptoInfo `json:"vote_event_optiop_list"`                                         //투표선택지목록
}

// 투표이벤트선택지정보
type VotEvntOptoInfo struct {
	OptoNo    string `json:"optiop_number" gorm:"column:opto_no"`        //선택지번호
	ItemNm    string `json:"item_name" gorm:"column:item_nm"`            //항목명
	RcgnValue string `json:"recognition_value" gorm:"column:rcgn_value"` //식별값
}

// 이벤트처리요청정보
type EvntProcReqInfo struct {
	MmbRegId string `json:"member_reg_id"` //회원등록ID
	EvntCd   string `json:"event_code"`    //이벤트코드
}

// 외부 이벤트조회요청정보 onus용
type ExtnEvntInqReqInfo struct {
	MmbRegId string `json:"member_reg_id"`                   //회원등록ID
	EvntNo   string `json:"event_number" binding:"required"` //이벤트번호
}

// 외부 이벤트조회회신정보 onus용
type ExtnEvntInqReplyInfo struct {
	EvntInfo ExtnEvntInfo `json:"event_info"` //이벤트정보
}

// 외부 이벤트정보
type ExtnEvntInfo struct {
	VotEvntInfo ExtnVotEvntInfo `json:"vote_event_info"` //투표이벤트정보
}

// 외부 투표이벤트정보
type ExtnVotEvntInfo struct {
	VotEvntNo        string                `json:"vote_event_number" gorm:"column:vot_evnt_no"`                    //투표이벤트번호
	VotEvntTypCd     string                `json:"vote_event_type_code" gorm:"column:vot_evnt_typ_cd"`             //투표이벤트유형코드
	VotEvntOptoTypCd string                `json:"vote_event_optiop_type_code" gorm:"column:vot_evnt_opto_typ_cd"` //투표이벤트선택지유형코드
	VotEvntItemCnt   int64                 `json:"vote_event_item_count" gorm:"column:vot_evnt_item_cnt"`          //투표이벤트항목수
	VotEvntOptoList  []ExtnVotEvntOptoInfo `json:"vote_event_optiop_list"`                                         //투표선택지목록
}

// 외부 투표이벤트선택지정보
type ExtnVotEvntOptoInfo struct {
	OptoNo    string `json:"optiop_number" gorm:"column:opto_no"`        //선택지번호
	ItemNm    string `json:"item_name" gorm:"column:item_nm"`            //항목명
	RcgnValue string `json:"recognition_value" gorm:"column:rcgn_value"` //식별값
	VotRt     int64  `json:"vote_rate"`                                  //투표율
}

//// 이벤트처리회신정보
//type EvntProcReplyInfo struct {
//	AirdpRsltList        []airdpRsltInfo        `json:"airdrp_result_list"`                 //에어드롭결과목록
//	CartAutoNtryRsltList []cartAutoNtryRsltInfo `json:"cartl_automation_entry_result_list"` //카르텔자동가입결과목록
//}
//
//// 에어드롭결과정보
//type airdpRsltInfo struct {
//	AirdpNo    string `json:"airdrp_number"`       //에어드롭번호
//	BlkchnDvCd string `json:"blockchain_div_code"` //블록체인구분코드
//	CoinTknCd  string `json:"coin_token_code"`     //코인토큰코드
//	CoinTknNm  string `json:"coin_token_name"`     //코인토큰명
//	AirdpQnt   string `json:"airdrp_quantity"`     //에어드롭수량
//}
//
//// 카르텔자동가입결과정보
//type cartAutoNtryRsltInfo struct {
//	CartNo string `json:"cartl_number"` //카르텔번호
//}

// 투표이벤트처리요청정보
type VotEvntProcReqInfo struct {
	MmbNo       string        `json:"member_number" binding:"required"` //회원번호
	EvntCd      string        `json:"event_code" binding:"required"`    //이벤트코드
	VotPtcnList []votPtcnInfo `json:"vote_participation_list"`          //투표참여목록
}

// 투표참여정보
type votPtcnInfo struct {
	VotOptoNo   string `json:"vote_optiop_number" binding:"required"` //투표선택지번호
	VotChoValue string `json:"vote_choice_value" binding:"required"`  //투표선택값
}

// 외부투표이벤트처리요청정보 onus용
type ExtnVotEvntProcReqInfo struct {
	MmbNo       string        `json:"member_number" binding:"required"` //회원번호
	EvntNo      string        `json:"event_number" binding:"required"`  //이벤트번호
	VotPtcnList []votPtcnInfo `json:"vote_participation_list"`          //투표참여목록
}
