package common

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

// AppVerInfo : 앱버전정보
type AppVerInfo struct {
	MbleOsCd         string         `json:"mobile_opsys_code" gorm:"primary_key; column:mble_os_cd"` // 모바일OS코드
	AppVer           string         `json:"app_version" gorm:"primary_key; column:app_ver"`          // 앱버전
	AppVerStCd       string         `json:"app_version_state_code" gorm:"column:app_ver_st_cd"`      // 앱버전상태코드
	AppExecCd        string         `json:"app_execu_code" gorm:"column:app_exec_cd"`                // 앱실행코드
	UpdateCd         string         `json:"update_code" gorm:"column:update_cd"`                     // 업데이트코드
	LnkCd            string         `json:"lnk_code" gorm:"column:lnk_cd"`                           // 링크코드
	LnkScrnCd        string         `json:"lnk_screen_code" gorm:"column:lnk_scrn_cd"`               // 링크화면코드
	LnkScrnRelayInfo string         `json:"lnk_screen_relay_info" gorm:"column:lnk_scrn_relay_info"` // 링크화면전달정보
	LnkUrl           string         `json:"lnk_url" gorm:"column:lnk_url"`                           // 링크url
	NotcCtt          string         `json:"note_contents" gorm:"column:notc_ctt"`                    // 알림내용
	Regdt            time.Time      `json:"registdate" gorm:"column:regdt"`                          // 등록일
	Regr             string         `json:"regusr" gorm:"column:regr"`                               // 등록자
	Moddt            sql.NullTime   `json:"moddate" gorm:"column:moddt"`                             // 수정일
	Modifr           sql.NullString `json:"modusr" gorm:"column:modifr"`                             // 수정자
}

// TableName : mmb_dvic
func (AppVerInfo) TableName() string {
	return "app_ver_info"
}

func (a *AppVerInfo) InitAppVerInfo() {
	a.MbleOsCd = ""
	a.AppVer = ""
	a.AppVerStCd = ""
	a.AppExecCd = ""
	a.UpdateCd = ""
	a.LnkCd = ""
	a.LnkScrnCd = ""
	a.LnkScrnRelayInfo = ""
	a.LnkUrl = ""
	a.NotcCtt = ""
	a.Regdt = time.Time{}
	a.Regr = ""
	a.Moddt = sql.NullTime{}
	a.Modifr = sql.NullString{}
}

// StplInfo : 약관정보
type StplInfo struct {
	StplRegId         string         `json:"stip_reg_id" gorm:"primary_key; column:stpl_reg_id"`      // 약관등록ID
	StplNo            string         `json:"stip_number" gorm:"column:stpl_no"`                       // 약관번호
	StplCd            string         `json:"stip_code" gorm:"column:stpl_cd"`                         // 약관코드
	StplVer           string         `json:"stip_version" gorm:"column:stpl_ver"`                     // 약관버전
	MdtyYn            string         `json:"mdtry_fg" gorm:"column:mdty_yn"`                          // 필수여부
	StplOffrCd        string         `json:"stip_offer_code" gorm:"column:stpl_offr_cd"`              // 약관제공코드
	SrtSeq            string         `json:"sort_seqen" gorm:"column:srt_seq"`                        // 정렬순서
	StplStCd          string         `json:"stip_state_code" gorm:"column:stpl_st_cd"`                // 약관상태코드
	StplCtt           string         `json:"stip_contents" gorm:"column:stpl_ctt"`                    // 약관내용
	StplFileLogicPath string         `json:"stip_file_logic_path" gorm:"column:stpl_file_logic_path"` // 약관파일논리경로
	StplFilePhycPath  string         `json:"stip_file_physl_path" gorm:"column:stpl_file_phyc_path"`  // 약관파일물리경로
	Regdt             time.Time      `json:"registdate" gorm:"column:regdt"`                          // 등록일
	Regr              string         `json:"regusr" gorm:"column:regr"`                               // 등록자
	Moddt             sql.NullTime   `json:"moddate" gorm:"column:moddt"`                             // 수정일
	Modifr            sql.NullString `json:"modusr" gorm:"column:modifr"`                             // 수정자
}

// TableName : stpl_info
func (StplInfo) TableName() string {
	return "stpl_info"
}

// FaqInfo : FAQ정보
type FaqInfo struct {
	FaqRegId     string         `json:"faq_reg_id" gorm:"primary_key; column:faq_reg_id"` // FAQ등록ID
	PrtsFaqRegId string         `json:"parents_faq_reg_id" gorm:"column:prts_faq_reg_id"` // 부모FAQ등록ID
	FaqDvCd      string         `json:"faq_div_code" gorm:"column:faq_dv_cd"`             // FAQ구분코드
	FaqNo        int64          `json:"faq_number" gorm:"column:faq_no"`                  // FAQ번호
	PrtsFaqNo    int64          `json:"parents_faq_number" gorm:"column:prts_faq_no"`     // 부모FAQ번호
	Title        string         `json:"title" gorm:"column:title"`                        // 제목
	Ctt          string         `json:"contents" gorm:"column:ctt"`                       // 내용
	SrtSeq       int64          `json:"sort_seqen" gorm:"column:srt_seq"`                 // 정렬순서
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                   // 등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                        // 등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                      // 수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                      // 수정자
}

// TableName : faq_info
func (FaqInfo) TableName() string {
	return "faq_info"
}

// NotiMttr : 공지사항
type NotiMttr struct {
	NotiMttrRegId string         `json:"notice_mttrs_reg_id" gorm:"primary_key; column:noti_mttr_reg_id"` // 공지사항등록ID
	NotiNo        int64          `json:"notice_number" gorm:"column:noti_no"`                             // 공지번호
	NotiTitle     string         `json:"notice_title" gorm:"column:noti_title"`                           // 공지제목
	NotiCtt       string         `json:"notice_contents" gorm:"column:noti_ctt"`                          // 공지내용
	NotiStrdt     time.Time      `json:"notice_startdt" gorm:"column:noti_strdt"`                         // 공지시작일
	NotiEnddt     time.Time      `json:"notice_enddate" gorm:"column:noti_enddt"`                         // 공지종료일
	MainBltnYn    string         `json:"main_bulletin_fg" gorm:"column:main_bltn_yn"`                     // 메인게시여부
	Regdt         time.Time      `json:"registdate" gorm:"column:regdt"`                                  // 등록일
	Regr          string         `json:"regusr" gorm:"column:regr"`                                       // 등록자
	Moddt         sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                     // 수정일
	Modifr        sql.NullString `json:"modusr" gorm:"column:modifr"`                                     // 수정자
}

// TableName : noti_mttr
func (NotiMttr) TableName() string {
	return "noti_mttr"
}

// NotcTmpl : 알림템플릿
type NotcTmpl struct {
	NotcTypCd        string `json:"note_type_code" gorm:"primary_key; column:notc_typ_cd"`   // 알림유형코드
	MbleOsCd         string `json:"mobile_opsys_code" gorm:"column:mble_os_cd"`              // 모바일OS코드
	NotcTmplNm       string `json:"note_template_name" gorm:"column:notc_tmpl_nm"`           // 알림템플릿명
	NotcTmplStCd     string `json:"note_template_state_code" gorm:"column:notc_tmpl_st_cd"`  // 알림템플릿상태코드
	NotcTitle        string `json:"note_title" gorm:"column:notc_title"`                     // 알림제목
	NotcCtt          string `json:"note_contents" gorm:"column:notc_ctt"`                    // 알림내용
	LnkCd            string `json:"lnk_code" gorm:"column:lnk_cd"`                           // 링크코드
	LnkScrnCd        string `json:"lnk_screen_code" gorm:"column:lnk_scrn_cd"`               // 링크화면코드
	LnkScrnRelayInfo string `json:"lnk_screen_relay_info" gorm:"column:lnk_scrn_relay_info"` // 링크화면전달정보
	LnkUrl           string `json:"lnk_url" gorm:"column:lnk_url"`                           // 링크URL
	Regdt            string `json:"registdate" gorm:"column:regdt"`                          // 등록일
	Regr             string `json:"regusr" gorm:"column:regr"`                               // 등록자
	Moddt            string `json:"moddate" gorm:"column:moddt"`                             // 수정일
	Modifr           string `json:"modusr" gorm:"column:modifr"`                             // 수정자
}

// TableName : notc_tmpl
func (NotcTmpl) TableName() string {
	return "notc_tmpl"
}

// MmbGrdInfo : 회원등급정보
type MmbGrdInfo struct {
	MmbGrdCd       string         `json:"member_grade_code" gorm:"primary_key; column:mmb_grd_cd"`   // 회원등급코드
	GrdNm          string         `json:"grade_name" gorm:"column:grd_nm"`                           // 등급명
	UseYn          string         `json:"use_fg" gorm:"column:use_yn"`                               // 사용여부
	SrtSeq         int64          `json:"sort_seqen" gorm:"column:srt_seq"`                          // 정렬순서
	StarCrdHoldCnt int64          `json:"star_card_holding_count" gorm:"column:star_crd_hold_cnt"`   // 스타카드보유수
	ACrdHoldCnt    int64          `json:"a_card_holding_count" gorm:"column:a_crd_hold_cnt"`         // A카드보유수
	GenCrdHoldCnt  int64          `json:"general_card_holding_count" gorm:"column:gen_crd_hold_cnt"` // 일반카드보유수
	Regdt          time.Time      `json:"registdate" gorm:"column:regdt"`                            // 등록일
	Regr           string         `json:"regusr" gorm:"column:regr"`                                 // 등록자
	Moddt          sql.NullTime   `json:"moddate" gorm:"column:moddt"`                               // 수정일
	Modifr         sql.NullString `json:"modusr" gorm:"column:modifr"`                               // 수정자
}

// TableName : mmb_grd_info
func (MmbGrdInfo) TableName() string {
	return "mmb_grd_info"
}

// MmbNotc : 회원알림
type MmbNotc struct {
	MmbRegId     string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID
	NotcRegId    string    `json:"note_reg_id" gorm:"primary_key; column:notc_reg_id"`  // 알림등록ID
	NotcTypCd    string    `json:"note_type_code" gorm:"column:notc_typ_cd"`            // 알림유형코드
	NotcTitle    string    `json:"note_title" gorm:"column:notc_title"`                 // 알림제목
	NotcCtt      string    `json:"note_contents" gorm:"column:notc_ctt"`                // 알림내용
	RelayInfo    string    `json:"relay_info" gorm:"column:relay_info"`                 // 전달정보
	Sndgdt       time.Time `json:"sendiingdate" gorm:"column:sndgdt"`                   // 발송일
	SndgMmbRegId string    `json:"sending_member_reg_id" gorm:"column:sndg_mmb_reg_id"` // 발송회원등록ID
	RdYn         string    `json:"read_fg" gorm:"column:rd_yn; default:N"`              // 읽기여부
}

// TableName : mmb_notc
func (MmbNotc) TableName() string {
	return "mmb_notc"
}
func (mn *MmbNotc) InitMmbNotc() {
	mn.MmbRegId = ""
	mn.NotcRegId = ""
	mn.NotcTypCd = ""
	mn.NotcTitle = ""
	mn.NotcCtt = ""
	mn.RelayInfo = ""
	mn.Sndgdt = time.Time{}
	mn.SndgMmbRegId = ""
}

// BizWlt : 업무지갑
type BizWlt struct {
	BizWltRegId string          `json:"biz_wallet_reg_id" gorm:"primary_key; column:biz_wlt_reg_id"` // 업무지갑등록ID
	BlkchnDvCd  string          `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"` // 블록체인구분코드
	UtlzDvCd    string          `json:"utilization_div_code" gorm:"column:utlz_dv_cd"`               // 이용구분코드
	WltNm       string          `json:"wallet_name" gorm:"column:wlt_nm"`                            // 지갑명
	WltStCd     string          `json:"wallet_state_code" gorm:"column:wlt_st_cd"`                   // 지갑상태코드
	WltAddr     string          `json:"wallet_address" gorm:"column:wlt_addr"`                       // 지갑주소
	WltPsw      string          `json:"wallet_passwd" gorm:"column:wlt_psw"`                         // 지갑암호
	HoldCoinQnt decimal.Decimal `json:"holding_coin_quantity" gorm:"column:hold_coin_qnt"`           // 보유코인수량
	HoldTknQnt  decimal.Decimal `json:"holding_token_quantity" gorm:"column:hold_tkn_qnt"`           // 보유토큰수량
	Regdt       time.Time       `json:"registdate" gorm:"column:regdt"`                              // 등록일
	Regr        string          `json:"regusr" gorm:"column:regr"`                                   // 등록자
	Moddt       sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                 // 수정일
	Modifr      string          `json:"modusr" gorm:"column:modifr"`                                 // 수정자
}

// TableName : biz_wlt
func (BizWlt) TableName() string {
	return "biz_wlt"
}

// BizWltTkn : 업무지갑토큰
type BizWltTkn struct {
	BizWltRegId string          `json:"biz_wallet_reg_id" gorm:"primary_key; column:biz_wlt_reg_id"` // 업무지갑등록ID
	CoinTknCd   string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                   // 코인토큰코드
	UseYn       string          `json:"use_fg" gorm:"column:use_yn"`                                 // 사용여부
	HoldTknQnt  decimal.Decimal `json:"holding_token_quantity" gorm:"column:hold_tkn_qnt"`           // 보유토큰수량
	Regdt       time.Time       `json:"registdate" gorm:"column:regdt"`                              // 등록일
	Regr        string          `json:"regusr" gorm:"column:regr"`                                   // 등록자
	Moddt       sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                 // 수정일
	Modifr      string          `json:"modusr" gorm:"column:modifr"`                                 // 수정자
}

// TableName : biz_wlt_tkn
func (BizWltTkn) TableName() string {
	return "biz_wlt_tkn"
}

// CoinMrkpInfo : 코인시세정보
type CoinMrkpInfo struct {
	BlkchnDvCd string `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"` // 블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`      // 코인토큰코드
	LegtDvCd   string `json:"leglter_div_code" gorm:"primary_key; column:legt_dv_cd"`      // 법정화폐구분코드
	CoinTknQnt string `json:"coin_token_quantity" gorm:"column:coin_tkn_qnt"`              // 코인토큰수량
	Moddt      string `json:"moddate" gorm:"column:moddt"`                                 // 수정일
}

// TableName : coin_markp_info
func (CoinMrkpInfo) TableName() string {
	return "coin_markp_info"
}

// LgnMainSettp : 로그인메인설정
type LgnMainSettp struct {
	CntnDvCd  string    `json:"conn_div_code" gorm:"column:cntn_dv_cd"`    // 접속구분코드
	LnkScrnCd string    `json:"lnk_screen_code" gorm:"column:lnk_scrn_cd"` // 링크화면코드
	Regdt     time.Time `json:"registdate" gorm:"column:regdt"`            // 등록일
	Regr      string    `json:"regusr" gorm:"column:regr"`                 // 등록자
	Moddt     time.Time `json:"moddate" gorm:"column:moddt"`               // 수정일
	Modifr    string    `json:"modusr" gorm:"column:modifr"`               // 수정자
}

// TableName : lgn_main_settp
func (LgnMainSettp) TableName() string {
	return "lgn_main_settp"
}

// CoopcoNftCrdIssuReqHist : 제휴사NFT카드발급요청이력
type CoopcoNftCrdIssuReqHist struct {
	Reqdt           time.Time `json:"requestdate" gorm:"column:reqdt"`                           // 요청일
	ReqNo           string    `json:"request_number" gorm:"column:req_no"`                       // 요청번호
	CoopcoNo        string    `json:"copncom_number" gorm:"column:coopco_no"`                    // 제휴사번호
	MmbNo           string    `json:"member_number" gorm:"column:mmb_no"`                        // 회원번호
	CphoneNo        string    `json:"mphone_number" gorm:"column:cphone_no"`                     // 휴대폰번호
	NftCrdGrdCd     string    `json:"nft_card_grade_code" gorm:"column:nft_crd_grd_cd"`          // NFT카드등급코드
	CertTkn         string    `json:"certfc_token" gorm:"column:cert_tkn"`                       // 인증토큰
	CoopcoRcgnValue string    `json:"copncom_recognition_value" gorm:"column:coopco_rcgn_value"` // 제휴사식별값
	NftCrdRegId     string    `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`              // NFT카드등록ID
}

// TableName : coopco_nft_crd_issu_req_hist
func (CoopcoNftCrdIssuReqHist) TableName() string {
	return "coopco_nft_crd_issu_req_hist"
}
