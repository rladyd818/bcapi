package evt

import (
	"database/sql"
	"time"
)

// EvntInfo : 이벤트정보
type EvntInfo struct {
	EvntRegId    string         `json:"event_reg_id" gorm:"primary_key; column:evnt_reg_id"` //이벤트등록ID
	EvntNo       string         `json:"event_number" gorm:"column:evnt_no"`                  //이벤트번호
	EvntTitle    string         `json:"event_title" gorm:"column:evnt_title"`                //이벤트제목
	EvntDestn    string         `json:"event_desctn" gorm:"column:evnt_destn"`               //이벤트설명
	EvntCd       string         `json:"event_code" gorm:"column:evnt_cd"`                    //이벤트코드
	EvntTypCd    string         `json:"event_type_code" gorm:"column:evnt_typ_cd"`           //이벤트유형코드
	EvntStCd     string         `json:"event_state_code" gorm:"column:evnt_st_cd"`           //이벤트상태코드
	EvntStrdt    time.Time      `json:"event_startdt" gorm:"column:evnt_strdt"`              //이벤트시작일
	EvntEnddt    time.Time      `json:"event_enddate" gorm:"column:evnt_enddt"`              //이벤트종료일
	EvntPrnTypCd string         `json:"event_print_type_code" gorm:"column:evnt_prn_typ_cd"` //이벤트출력유형코드
	EvntPageUrl  string         `json:"event_page_url" gorm:"column:evnt_page_url"`          //이벤트페이지URL
	EvntCtt      string         `json:"event_contents" gorm:"column:evnt_ctt"`               //이벤트내용
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                      //등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                           //등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         //수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                         //수정자
}

// TableName : evnt_info
func (EvntInfo) TableName() string {
	return "evnt_info"
}

// AirdpEvnt : 에어드롭이벤트
type AirdpEvnt struct {
	EvntRegId   string         `json:"event_reg_id" gorm:"primary_key; column:evnt_reg_id"` //이벤트등록ID
	RegSeq      int64          `json:"reg_seq" gorm:"primary_key; column:reg_seq"`          //등록SEQ
	AirdpNo     string         `json:"airdrp_number" gorm:"column:airdp_no"`                //에어드롭번호
	BlkchnDvCd  string         `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`      //블록체인구분코드
	CoinTknCd   string         `json:"coin_token_code" gorm:"column:coin_tkn_cd"`           //코인토큰코드
	AirdpQnt    string         `json:"airdrp_quantity" gorm:"column:airdp_qnt"`             //에어드롭수량
	BizWltRegId string         `json:"biz_wallet_reg_id" gorm:"column:biz_wlt_reg_id"`      //업무지갑등록ID
	Regdt       time.Time      `json:"registdate" gorm:"column:regdt"`                      //등록일
	Regr        string         `json:"regusr" gorm:"column:regr"`                           //등록자
	Moddt       sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         //수정일
	Modifr      sql.NullString `json:"modusr" gorm:"column:modifr"`                         //수정자
}

// TableName : airdp_evnt
func (AirdpEvnt) TableName() string {
	return "airdp_evnt"
}

// EvntScrn : 이벤트화면
type EvntScrn struct {
	EvntRegId string    `json:"event_reg_id" gorm:"primary_key; column:evnt_reg_id"`    //이벤트등록ID
	LnkScrnCd string    `json:"lnk_screen_code" gorm:"primary_key; column:lnk_scrn_cd"` //링크화면코드
	Regdt     time.Time `json:"registdate" gorm:"column:regdt"`                         //등록일
	Regr      string    `json:"regusr" gorm:"column:regr"`                              //등록자
}

// TableName : evnt_scrn
func (EvntScrn) TableName() string {
	return "evnt_scrn"
}

func (es *EvntScrn) InitEvntScrn() {
	es.EvntRegId = ""
	es.LnkScrnCd = ""
	es.Regdt = time.Time{}
	es.Regr = ""
}

// CartMmbNtryEvnt : 카르텔회원가입이벤트
type CartMmbNtryEvnt struct {
	EvntRegId string    `json:"event_reg_id" gorm:"primary_key; column:evnt_reg_id"` //이벤트등록ID
	CartRegId string    `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"` //카르텔등록ID
	Regdt     time.Time `json:"registdate" gorm:"column:regdt"`                      //등록일
	Regr      string    `json:"regusr" gorm:"column:regr"`                           //등록자
}

// TableName : cart_mmb_ntry_evnt
func (CartMmbNtryEvnt) TableName() string {
	return "cart_mmb_ntry_evnt"
}

// VotEvnt : 투표이벤트
type VotEvnt struct {
	EvntRegId        string         `json:"event_reg_id" gorm:"primary_key; column:evnt_reg_id"`            //이벤트등록ID
	VotEvntNo        string         `json:"vote_event_number" gorm:"column:vot_evnt_no"`                    //투표이벤트번호
	VotEvntTypCd     string         `json:"vote_event_type_code" gorm:"column:vot_evnt_typ_cd"`             //투표이벤트유형코드
	VotEvntOptoTypCd string         `json:"vote_event_optiop_type_code" gorm:"column:vot_evnt_opto_typ_cd"` //투표이벤트선택지유형코드
	VotEvntItemCnt   int64          `json:"vote_event_item_count" gorm:"column:vot_evnt_item_cnt"`          //투표이벤트항목수
	Regdt            time.Time      `json:"registdate" gorm:"column:regdt"`                                 //등록일
	Regr             string         `json:"regusr" gorm:"column:regr"`                                      //등록자
	Moddt            sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                    //수정일
	Modifr           sql.NullString `json:"modusr" gorm:"column:modifr"`                                    //수정자
}

// TableName : vot_evnt
func (VotEvnt) TableName() string {
	return "vot_evnt"
}

// VotEvntOpto : 투표이벤트선택지 onus용 추가 다시
type VotEvntOpto struct {
	EvntRegId string         `json:"event_reg_id" gorm:"primary_key; column:evnt_reg_id"` //이벤트등록ID
	RegSeq    int64          `json:"reg_seq" gorm:"primary_key; column:reg_seq"`          //등록SEQ
	OptoNo    string         `json:"optiop_number" gorm:"column:opto_no"`                 //선택지번호
	ItemNm    string         `json:"item_name" gorm:"column:item_nm"`                     //항목명
	RcgnValue string         `json:"recognition_value" gorm:"column:rcgn_value"`          //식별값
	SrtSeq    int64          `json:"sort_seqen" gorm:"column:srt_seq"`                    //정렬순서
	VotCnt    int64          `json:"vote_count" gorm:"column:vot_cnt"`                    //투표수 추가
	Regdt     time.Time      `json:"registdate" gorm:"column:regdt"`                      //등록일
	Regr      string         `json:"regusr" gorm:"column:regr"`                           //등록자
	Moddt     sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         //수정일
	Modifr    sql.NullString `json:"modusr" gorm:"column:modifr"`                         //수정자
}

// TableName : vot_evnt_opto
func (VotEvntOpto) TableName() string {
	return "vot_evnt_opto"
}

func (veo *VotEvntOpto) InitVotEvntOpto() {
	veo.EvntRegId = ""
	veo.RegSeq = 0
	veo.OptoNo = ""
	veo.ItemNm = ""
	veo.RcgnValue = ""
	veo.SrtSeq = 0
	veo.Regdt = time.Time{}
	veo.Regr = ""
	veo.Moddt = sql.NullTime{}
	veo.Modifr = sql.NullString{}
}

// MmbVotEvntPtcnRslt : 회원투표이벤트참여결과
type MmbVotEvntPtcnRslt struct {
	MmbRegId    string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	EvntRegId   string    `json:"event_reg_id" gorm:"primary_key; column:evnt_reg_id"` //이벤트등록ID
	RegSeq      int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`          //등록SEQ
	Votday      time.Time `json:"votgday" gorm:"column:votday"`                        //투표일
	VotChoValue string    `json:"vote_choice_value" gorm:"column:vot_cho_value"`       //투표선택값
}

// TableName : mmb_vot_evnt_ptcn_rslt
func (MmbVotEvntPtcnRslt) TableName() string {
	return "mmb_vot_evnt_ptcn_rslt"
}

// MmbEvntPtcnInfo : 회원이벤트참여정보
type MmbEvntPtcnInfo struct {
	MmbRegId  string    `json:"member_reg_id" gorm:"column:mmb_reg_id"` //회원등록ID
	EvntRegId string    `json:"event_reg_id" gorm:"column:evnt_reg_id"` //이벤트등록ID
	Regdt     time.Time `json:"registdate" gorm:"column:regdt"`         //등록일
}

// TableName : mmb_evnt_ptcn_info
func (MmbEvntPtcnInfo) TableName() string {
	return "mmb_evnt_ptcn_info"
}

//// Test : 구조체명
//type Test struct {
//	Regdt  time.Time      `json:"registdate" gorm:"column:regdt"` //등록일
//	Regr   string         `json:"regusr" gorm:"column:regr"`      //등록자
//	Moddt  sql.NullTime   `json:"moddate" gorm:"column:moddt"`    //수정일
//	Modifr sql.NullString `json:"modusr" gorm:"column:modifr"`    //수정자
//}
//
//// TableName : test_table
//func (Test) TableName() string {
//	return "test_table"
//}
