package mngevt

import (
	"bcapi/lib/utility/page"
)

// EvntListInqReq W-MNG-EVT-01-001	이벤트 목록 조회
type EvntListInqReq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`             //관리자번호
	Srchw         string `json:"srchtext" binding:"omitempty"`                //검색어
	EvntStCd      string `json:"event_state_code" binding:"omitempty"`        //이벤트상태코드
	EvntSrcdyDvCd string `json:"event_searchday_div_code" binding:"required"` //이벤트검색일구분코드
	EvntSrchStrdt string `json:"event_search_startdt" binding:"required"`     //이벤트검색시작일
	EvntSrchEnddt string `json:"event_search_enddate" binding:"required"`     //이벤트검색종료일
	PageNo        int64  `json:"page_number" binding:"required"`              //페이지번호
	Pagerecnum    int64  `json:"pagerecnum" binding:"required"`               //페이지당출력레코드수
}
type EvntListInqReply struct {
	EvntList []EvntListForEvntListInqReply `json:"event_list"` //이벤트목록
	PageInfo *page.SimplyPageInfo          `json:"page_info"`  //페이지정보
}
type EvntListForEvntListInqReply struct {
	EvntNo    string `json:"event_number"`     //이벤트번호
	EvntTitle string `json:"event_title"`      //이벤트제목
	EvntCdNm  string `json:"event_code_name"`  //이벤트코드명
	EvntTypNm string `json:"event_type_name"`  //이벤트유형명
	EvntStNm  string `json:"event_state_name"` //이벤트상태명
	EvntStrdt string `json:"event_startdt"`    //이벤트시작일
	EvntEnddt string `json:"event_enddate"`    //이벤트종료일
	Regdt     string `json:"registdate"`       //등록일
	Moddt     string `json:"moddate"`          //수정일
}

// EvntDtlsInfoInqReq W-MNG-EVT-01-002	이벤트 상세 정보 조회
type EvntDtlsInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	EvntNo string `json:"event_number" binding:"required"` //이벤트번호
}
type EvntDtlsInfoInqReply struct {
	EvntNo       string `json:"event_number"`          //이벤트번호
	EvntTitle    string `json:"event_title"`           //이벤트제목
	EvntDestn    string `json:"event_desctn"`          //이벤트설명
	EvntCd       string `json:"event_code"`            //이벤트코드
	EvntTypCd    string `json:"event_type_code"`       //이벤트유형코드
	EvntStCd     string `json:"event_state_code"`      //이벤트상태코드
	EvntPrnTypCd string `json:"event_print_type_code"` //이벤트출력유형코드
	EvntPageUrl  string `json:"event_page_url"`        //이벤트페이지URL
	EvntCtt      string `json:"event_contents"`        //이벤트내용
	EvntStrdt    string `json:"event_startdt"`         //이벤트시작일
	EvntEnddt    string `json:"event_enddate"`         //이벤트종료일
	Regdt        string `json:"registdate"`            //등록일
	Moddt        string `json:"moddate"`               //수정일
}

// EvntSaveReq W-MNG-EVT-01-003	이벤트 저장
type EvntSaveReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`          //관리자번호
	EvntNo       string `json:"event_number" binding:"omitempty"`         //이벤트번호
	EvntTitle    string `json:"event_title" binding:"required"`           //이벤트제목
	EvntDestn    string `json:"event_desctn" binding:"required"`          //이벤트설명
	EvntCd       string `json:"event_code" binding:"required"`            //이벤트코드
	EvntTypCd    string `json:"event_type_code" binding:"required"`       //이벤트유형코드
	EvntStCd     string `json:"event_state_code" binding:"required"`      //이벤트상태코드
	EvntPrnTypCd string `json:"event_print_type_code" binding:"required"` //이벤트출력유형코드
	EvntPageUrl  string `json:"event_page_url" binding:"omitempty"`       //이벤트페이지URL
	EvntCtt      string `json:"event_contents" binding:"required"`        //이벤트내용
	EvntStrdt    string `json:"event_startdt" binding:"required"`         //이벤트시작일
	EvntEnddt    string `json:"event_enddate" binding:"required"`         //이벤트종료일
}
type EvntSaveReply struct {
}

// EvntDelReq W-MNG-EVT-01-004	이벤트 삭제
type EvntDelReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	EvntNo string `json:"event_number" binding:"required"` //이벤트번호
}
type EvntDelReply struct {
}

// EvntScrnListInqReq W-MNG-EVT-02-001	이벤트 화면 목록 조회
type EvntScrnListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	Srchw  string `json:"srchtext" binding:"omitempty"`    //검색어
}
type EvntScrnListInqReply struct {
	ScrnList []ScrnListForEvntScrnListInqReply `json:"screen_list"` //화면목록
}
type ScrnListForEvntScrnListInqReply struct {
	ScrnNm string `json:"screen_name"` //화면명
	ScrnCd string `json:"screen_code"` //화면코드
}

// EvntSettpScrnListInqReq W-MNG-EVT-02-002	이벤트 설정 화면 목록 조회
type EvntSettpScrnListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	EvntNo string `json:"event_number" binding:"required"` //이벤트번호
}
type EvntSettpScrnListInqReply struct {
	SettpScrnList []SettpScrnListForEvntSettpScrnListInqReply `json:"settup_screen_list"` //설정화면목록
}
type SettpScrnListForEvntSettpScrnListInqReply struct {
	ScrnNm string `json:"screen_name"` //화면명
	ScrnCd string `json:"screen_code"` //화면코드
}

// EvntSettpScrnAddReq W-MNG-EVT-02-003	이벤트 설정 화면 추가
type EvntSettpScrnAddReq struct {
	AdmnNo   string                           `json:"admin_number" binding:"required"` //관리자번호
	EvntNo   string                           `json:"event_number" binding:"required"` //이벤트번호
	ScrnList []ScrnListForEvntSettpScrnAddReq `json:"screen_list" binding:"omitempty"` //화면목록
}
type ScrnListForEvntSettpScrnAddReq struct {
	ScrnCd string `json:"screen_code" binding:"required"` //화면코드
}
type EvntSettpScrnAddReply struct {
}

// EvntSettpScrnDelReq W-MNG-EVT-02-004	이벤트 설정 화면 삭제
type EvntSettpScrnDelReq struct {
	AdmnNo   string                           `json:"admin_number" binding:"required"` //관리자번호
	EvntNo   string                           `json:"event_number" binding:"required"` //이벤트번호
	ScrnList []ScrnListForEvntSettpScrnDelReq `json:"screen_list" binding:"omitempty"` //화면목록
}
type ScrnListForEvntSettpScrnDelReq struct {
	ScrnCd string `json:"screen_code" binding:"required"` //화면코드
}
type EvntSettpScrnDelReply struct {
}

// EvntMmbNtryCartListInqReq W-MNG-EVT-03-001	이벤트 회원 가입 카르텔 목록 조회
type EvntMmbNtryCartListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	Srchw  string `json:"srchtext" binding:"omitempty"`    //검색어
}
type EvntMmbNtryCartListInqReply struct {
	CartList []CartListForEvntMmbNtryCartListInqReply `json:"cartl_list"` //카르텔목록
}
type CartListForEvntMmbNtryCartListInqReply struct {
	CartNm string `json:"cartl_name"`   //카르텔명
	CartNo string `json:"cartl_number"` //카르텔번호
}

// EvntMmbNtryCartSettpListInqReq W-MNG-EVT-03-002	이벤트 회원 가입 카르텔 설정 목록 조회
type EvntMmbNtryCartSettpListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	EvntNo string `json:"event_number" binding:"required"` //이벤트번호
}
type EvntMmbNtryCartSettpListInqReply struct {
	CartList []CartListForEvntMmbNtryCartSettpListInqReply `json:"cartl_list"` //카르텔목록
}
type CartListForEvntMmbNtryCartSettpListInqReply struct {
	CartNm string `json:"cartl_name"`   //카르텔명
	CartNo string `json:"cartl_number"` //카르텔번호
}

// EvntMmbNtryCartAddReq W-MNG-EVT-03-003	이벤트 회원 가입 카르텔 추가
type EvntMmbNtryCartAddReq struct {
	AdmnNo   string                             `json:"admin_number" binding:"required"` //관리자번호
	EvntNo   string                             `json:"event_number" binding:"required"` //이벤트번호
	CartList []CartListForEvntMmbNtryCartAddReq `json:"cartl_list" binding:"omitempty"`  //카르텔목록
}
type CartListForEvntMmbNtryCartAddReq struct {
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
}
type EvntMmbNtryCartAddReply struct {
}

// EvntMmbNtryCartDelReq W-MNG-EVT-03-004	이벤트 회원 가입 카르텔 삭제
type EvntMmbNtryCartDelReq struct {
	AdmnNo   string                             `json:"admin_number" binding:"required"` //관리자번호
	EvntNo   string                             `json:"event_number" binding:"required"` //이벤트번호
	CartList []CartListForEvntMmbNtryCartDelReq `json:"cartl_list" binding:"omitempty"`  //카르텔목록
}
type CartListForEvntMmbNtryCartDelReq struct {
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
}
type EvntMmbNtryCartDelReply struct {
}

// EvntAirdpListInqReq W-MNG-EVT-04-001	이벤트 에어드롭 목록 조회
type EvntAirdpListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"` //관리자번호
	EvntNo     string `json:"event_number" binding:"required"` //이벤트번호
	PageNo     int64  `json:"page_number" binding:"required"`  //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`   //페이지당출력레코드수
}
type EvntAirdpListInqReply struct {
	AirdpList []AirdpListForEvntAirdpListInqReply `json:"airdrp_list"` //에어드롭목록
	PageInfo  *page.SimplyPageInfo                `json:"page_info"`   //페이지정보
}
type AirdpListForEvntAirdpListInqReply struct {
	AirdpNo    string `json:"airdrp_number"`       //에어드롭번호
	BlkchnDvNm string `json:"blockchain_div_name"` //블록체인구분명
	CoinTknNm  string `json:"coin_token_name"`     //코인토큰명
	AirdpQnt   string `json:"airdrp_quantity"`     //에어드롭수량
	Regdt      string `json:"registdate"`          //등록일
	Moddt      string `json:"moddate"`             //수정일
}

// EvntAirdpSettpInfoInqReq W-MNG-EVT-04-002	이벤트 에어드롭 설정 정보 조회
type EvntAirdpSettpInfoInqReq struct {
	AdmnNo  string `json:"admin_number" binding:"required"`  //관리자번호
	EvntNo  string `json:"event_number" binding:"required"`  //이벤트번호
	AirdpNo string `json:"airdrp_number" binding:"required"` //에어드롭번호
}
type EvntAirdpSettpInfoInqReply struct {
	AirdpNo    string `json:"airdrp_number"`       //에어드롭번호
	BlkchnDvCd string `json:"blockchain_div_code"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code"`     //코인토큰코드
	AirdpQnt   string `json:"airdrp_quantity"`     //에어드롭수량
	BizWltNm   string `json:"biz_wallet_name"`     //업무지갑명
	Regdt      string `json:"registdate"`          //등록일
	Moddt      string `json:"moddate"`             //수정일
}

// EvntAirdpSettpSaveReq W-MNG-EVT-04-003	이벤트 에어드롭 설정 저장
type EvntAirdpSettpSaveReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	EvntNo     string `json:"event_number" binding:"required"`        //이벤트번호
	AirdpNo    string `json:"airdrp_number" binding:"omitempty"`      //에어드롭번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	AirdpQnt   string `json:"airdrp_quantity" binding:"required"`     //에어드롭수량
}
type EvntAirdpSettpSaveReply struct {
}

// EvntAirdpSettpDelReq W-MNG-EVT-04-004	이벤트 에어드롭 설정 삭제
type EvntAirdpSettpDelReq struct {
	AdmnNo  string `json:"admin_number" binding:"required"`  //관리자번호
	EvntNo  string `json:"event_number" binding:"required"`  //이벤트번호
	AirdpNo string `json:"airdrp_number" binding:"required"` //에어드롭번호
}
type EvntAirdpSettpDelReply struct {
}

// EvntVotInfoInqReq W-MNG-EVT-05-001	이벤트 투표 정보 조회
type EvntVotInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	EvntNo string `json:"event_number" binding:"required"` //이벤트번호
}
type EvntVotInfoInqReply struct {
	VotEvntNo    string                     `json:"vote_event_number"`     //투표이벤트번호
	VotEvntTypCd string                     `json:"vote_event_type_code"`  //투표이벤트유형코드
	VotOptoTypCd string                     `json:"vote_optiop_type_code"` //투표선택지유형코드
	ItemCnt      int64                      `json:"item_count"`            //항목수
	Opto         OptoForEvntVotInfoInqReply `json:"optiop"`                //선택지
}
type OptoForEvntVotInfoInqReply struct {
	ItemList []ItemListForEvntVotInfoInqReply `json:"item_list"` //항목목록
}
type ItemListForEvntVotInfoInqReply struct {
	ItemNo    string `json:"item_number"`       //항목번호
	ItemNm    string `json:"item_name"`         //항목명
	RcgnValue string `json:"recognition_value"` //식별값
	SrtSeq    int64  `json:"sort_seqen"`        //정렬순서
}
type EvntVotInfoNOptoListForEvntVotInfoInqReply struct {
	VotEvntNo    string `json:"vote_event_number"`     //투표이벤트번호
	VotEvntTypCd string `json:"vote_event_type_code"`  //투표이벤트유형코드
	VotOptoTypCd string `json:"vote_optiop_type_code"` //투표선택지유형코드
	ItemCnt      int64  `json:"item_count"`            //항목수
	ItemNo       string `json:"item_number"`           //항목번호
	ItemNm       string `json:"item_name"`             //항목명
	RcgnValue    string `json:"recognition_value"`     //식별값
	SrtSeq       int64  `json:"sort_seqen"`            //정렬순서
}

// EvntVotInfoSaveReq W-MNG-EVT-05-002	이벤트 투표 정보 저장
type EvntVotInfoSaveReq struct {
	AdmnNo       string                    `json:"admin_number" binding:"required"`          //관리자번호
	EvntNo       string                    `json:"event_number" binding:"required"`          //이벤트번호
	VotEvntNo    string                    `json:"vote_event_number" binding:"omitempty"`    //투표이벤트번호
	VotEvntTypCd string                    `json:"vote_event_type_code" binding:"required"`  //투표이벤트유형코드
	VotOptoTypCd string                    `json:"vote_optiop_type_code" binding:"required"` //투표선택지유형코드
	ItemCnt      int64                     `json:"item_count" binding:"required"`            //항목수
	Opto         OptoForEvntVotInfoSaveReq `json:"optiop" binding:"required"`                //선택지
}
type OptoForEvntVotInfoSaveReq struct {
	ItemList []ItemListForOptoForEvntVotInfoSaveReq `json:"item_list" binding:"required"` //항목목록
}
type ItemListForOptoForEvntVotInfoSaveReq struct {
	ItemNo    string `json:"item_number" binding:"omitempty"`      //항목번호
	ItemNm    string `json:"item_name" binding:"required"`         //항목명
	RcgnValue string `json:"recognition_value" binding:"required"` //식별값
	SrtSeq    int64  `json:"sort_seqen" binding:"required"`        //정렬순서
}
type EvntVotInfoSaveReply struct {
}

// EvntVotInfoDelReq : W-MNG-EVT-05-003	이벤트 투표 정보 삭제
type EvntVotInfoDelReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`      //관리자번호
	EvntNo    string `json:"event_number" binding:"required"`      //이벤트번호
	VotEvntNo string `json:"vote_event_number" binding:"required"` //투표이벤트번호
}
type EvntVotInfoDelReply struct {
}
