package mngmem

import (
	"bcapi/lib/utility/page"
	"time"
)

// MmbMgntMmbFrndListReq - 회원관리회원친구목록요청
type MmbMgntMmbFrndListReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`               // 관리자번호
	MmbNo          string `json:"member_number" binding:"required"`              // 회원번호
	RegdtSrchStrdt string `json:"registdate_search_startdt" binding:"omitempty"` // 등록일검색시작일
	RegdtSrchEnddt string `json:"registdate_search_enddate" binding:"omitempty"` // 등록일검색종료일
	Nick           string `json:"nickname" binding:"omitempty"`                  // 회원명
	PageNo         int64  `json:"page_number" binding:"required"`                // 페이지번호
	Pagerecnum     int64  `json:"pagerecnum" binding:"required"`                 // 페이지당출력레코드수
}

// 회원관리회원친구목록회신 - 회원친구목록
type MmbFrndList struct {
	MmbNo    string `json:"member_number" gorm:"column:mmb_no"`         // 회원번호
	Nick     string `json:"nickname" gorm:"column:nick"`                // 닉네임
	MmbStNm  string `json:"member_state_name" gorm:"column:mmb_st_nm"`  // 회원상태명
	MmbGrdNm string `json:"member_grade_name" gorm:"column:mmb_grd_nm"` // 회원등급명
	NotcYn   string `json:"note_fg" gorm:"column:notc_yn"`              // 알림여부
	Regdt    string `json:"registdate" gorm:"column:regdt"'`            // 등록일
	Ntrydt   string `json:"entrydate" gorm:"column:ntrydt"`             // 가입일
	Wtddt    string `json:"withddt" gorm:"column:wtddt"`                // 탈퇴일
}

// MmbMgntMmbFrndListReply - 회원관리회원친구목록회신
type MmbMgntMmbFrndListReply struct {
	MmbFrndList []MmbFrndList        `json:"member_friend_list"` // 회원친구목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`          // 페이지정보
}

// MmbMgntBlkFrndListReq - 회원관리차단친구목록요청
type MmbMgntBlkFrndListReq struct {
	AdmnNo            string `json:"admin_number" binding:"required"`                  // 관리자번호
	MmbNo             string `json:"member_number" binding:"required"`                 // 회원번호
	BlkfrddtSrchStrdt string `json:"blokfrenddate_search_startdt" binding:"omitempty"` // 차단일검색시작일
	BlkfrddtSrchEnddt string `json:"blokfrenddate_search_enddate" binding:"omitempty"` // 차단일검색종료일
	Nick              string `json:"nickname" binding:"omitempty"`                     // 회원명
	PageNo            int64  `json:"page_number" binding:"required"`                   // 페이지번호
	Pagerecnum        int64  `json:"pagerecnum" binding:"required"`                    // 페이지당출력레코드수
}

// 회원관리차단친구목록회신 - 차단친구목록
type MmbBlkFrndList struct {
	MmbNo         string `json:"member_number"`            // 회원번호
	Nick          string `json:"nickname"`                 // 닉네임
	MmbStNm       string `json:"member_state_name"`        // 회원상태명
	MmbGrdNm      string `json:"member_grade_name"`        // 회원등급명
	ActInfoRlseYn string `json:"activity_info_release_fg"` // 활동정보공개여부
	Blkfrddt      string `json:"blokfrenddate"`            // 차단일
	Ntrydt        string `json:"entrydate"`                // 가입일
	Wtddt         string `json:"withddt"`                  // 탈퇴일
}

// MmbMgntBlkFrndListReply - 회원관리차단친구목록회신
type MmbMgntBlkFrndListReply struct {
	MmbBlkFrndList []MmbBlkFrndList     `json:"member_blok_friend_list"` // 회원차단친구목록
	PageInfo       *page.SimplyPageInfo `json:"page_info"`               // 페이지정보
}

// MmbMgntCartFrndIvtnListReq - 회원관리카르텔친구초대목록요청
type MmbMgntCartFrndIvtnListReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`              // 관리자번호
	MmbNo          string `json:"member_number" binding:"required"`             // 회원번호
	InvdtSrchStrdt string `json:"invttdate_search_startdt" binding:"omitempty"` // 초대일검색시작일
	InvdtSrchEnddt string `json:"invttdate_search_enddate" binding:"omitempty"` // 초대일검색종료일
	Nick           string `json:"nickname" binding:"omitempty"`                 // 회원명
	PageNo         int64  `json:"page_number" binding:"required"`               // 페이지번호
	Pagerecnum     int64  `json:"pagerecnum" binding:"required"`                // 페이지당출력레코드수
}

// 회원관리카르텔친구초대목록회신 - 카르텔친구초대목록
type CartFrndIvtnList struct {
	MmbNo         string `json:"member_number" gorm:"column:mmb_no"`                      // 회원번호
	CartNm        string `json:"cartl_name" gorm:"column:cart_nm"`                        // 카르텔명
	Nick          string `json:"nickname" gorm:"column:nick"`                             // 닉네임
	MmbStNm       string `json:"member_state_name" gorm:"column:mmb_st_nm"`               // 회원상태명
	MmbGrdNm      string `json:"member_grade_name" gorm:"column:mmb_grd_nm"`              // 회원등급명
	ActInfoRlseYn string `json:"activity_info_release_fg" gorm:"column:act_info_rlse_yn"` // 활동정보공개여부
	Invdt         string `json:"invttdate" gorm:"column:nrst_invdt"`                      // 초대일
	Ntrydt        string `json:"entrydate" gorm:"column:ntrydt"`                          // 가입일
	Wtddt         string `json:"withddt" gorm:"column:wtddt"`                             // 탈퇴일
}

// MmbMgntCartFrndIvtnListReply - 회원관리카르텔친구초대목록회신
type MmbMgntCartFrndIvtnListReply struct {
	CartFrndIvtnList []CartFrndIvtnList   `json:"cartl_friend_invitation_list"` // 카르텔친구초대목록
	PageInfo         *page.SimplyPageInfo `json:"page_info"`                    // 페이지정보
}

// MmbMgntCntnMchryListReq - 회원관리접속기기목록요청
type MmbMgntCntnMchryListReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`  // 관리자번호
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

// 회원관리접속기기목록회신 - 회원관리접속기기목록
type MmbCntnMchryList struct {
	Udid   string `json:"uniq_device_id"` // UDID
	MbleOs string `json:"mobile_opsys"`   // 모바일OS
	OsVer  string `json:"opsys_version"`  // OS버전
	AppVer string `json:"app_version"`    // 앱버전
	PushId string `json:"push_id"`        // PUSHID
	Regdt  string `json:"registdate"`     // 등록일
	Moddt  string `json:"moddate"`        // 수정일
}

// MmbMgntCntnMchryListReply - 회원관리접속기기목록회신
type MmbMgntCntnMchryListReply struct {
	MmbCntnMchryList []MmbCntnMchryList   `json:"member_conn_machny_list"` // 회원접속기기목록
	PageInfo         *page.SimplyPageInfo `json:"page_info"`               // 페이지정보
}

// MmbMgntCntnMchryDtlsInfoReq - 회원관리접속기기상세정보요청
type MmbMgntCntnMchryDtlsInfoReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`   // 관리자번호
	MmbNo  string `json:"member_number" binding:"required"`  // 회원번호
	Udid   string `json:"uniq_device_id" binding:"required"` // UDID
}

// MmbMgntCntnMchryDtlsInfoReply - 회원관리접속기기상세정보회신
type MmbMgntCntnMchryDtlsInfoReply struct {
	Udid     string `json:"uniq_device_id"`    // UDID
	MbleOs   string `json:"mobile_opsys"`      // 모바일OS
	OsVer    string `json:"opsys_version"`     // OS버전
	DvicStCd string `json:"device_state_code"` // 디바이스상태코드
	AppVer   string `json:"app_version"`       // 앱버전
	PushId   string `json:"push_id"`           // PUSHID
	Regdt    string `json:"registdate"`        // 등록일
	Moddt    string `json:"moddate"`           // 수정일
}

// MmbMgntCntnMchryInfoSaveReq - 회원관리접속기기상세정보저장요청
type MmbMgntCntnMchryInfoSaveReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`      // 관리자번호
	MmbNo    string `json:"member_number" binding:"required"`     // 회원번호
	Udid     string `json:"uniq_device_id" binding:"required"`    // UDID
	DvicStCd string `json:"device_state_code" binding:"required"` // 디바이스상태코드
}

// MmbMgntStplAgrmListReq - 회원관리약관동의목록요청
type MmbMgntStplAgrmListReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`  // 관리자번호
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

// 회원관리약관동의목록회신 - 회원약관동의목록
type MmbStplAgrmList struct {
	AgrmDtm  string `json:"agree_daytime"`        // 동의일시
	DagrmDtm string `json:"disagreement_daytime"` // 철회일시
	AgrmYn   string `json:"agree_fg"`             // 동의여부
	StplNo   string `json:"stip_number"`          // 약관번호
	StplVer  string `json:"stip_version"`         // 약관버전
	MdtyYn   string `json:"mdtry_fg"`             // 필수여부
	StplStNm string `json:"stip_state_name"`      // 약관상태명
}

// MmbMgntStplAgrmListReply - 회원관리약관동의목록회신
type MmbMgntStplAgrmListReply struct {
	MmbStplAgrmList []MmbStplAgrmList    `json:"member_stip_agree_list"` // 회원약관동의목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`              // 페이지정보
}

// 법정화폐결제수단목록조회 요청
type LegtPmtMetdListInq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`  // 관리자번호
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

type LegtPmtMetd struct {
	PmtMetdNo    string `json:"payment_mthd_number"`            // 결제수단번호
	PmtMetdDvNm  string `json:"payment_mthd_div_name"`          // 결제수단구분명
	PmtMetdNm    string `json:"payment_mthd_name"`              // 결제수단명
	PmtMetdStCd  string `json:"payment_mthd_state_code"`        // 결제수단상태코드
	PmtMetdStNm  string `json:"payment_mthd_state_name"`        // 결제수단상태명
	PmtMetdRegNo string `json:"payment_mthd_reg_number"`        // 결제수단등록번호
	RpsPmtMetdYn string `json:"representation_payment_mthd_fg"` // 대표결제수단여부
	Regdt        string `json:"registdate"`                     // 등록일
	Moddt        string `json:"moddate"`                        // 수정일
}

// 법정화폐결제수단목록조회 회신
type LegtPmtMetdListInqReply struct {
	LegtPmtMetdList []LegtPmtMetd        `json:"leglter_payment_mthd_list"` // 법정화폐결제수단목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                 // 페이지정보
}

// 법정화폐결제수단상세정보조회 요청
type LegtPmtMetdDtlsInfoInq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`        // 관리자번호
	PmtMetdNo string `json:"payment_mthd_number" binding:"required"` // 결제수단번호
}

// 법정화폐결제수단상세정보조회 회신
type LegtPmtMetdDtlsInfoInqReply struct {
	PmtMetdNo    string `json:"payment_mthd_number"`            // 결제수단번호
	PmtMetdDvNm  string `json:"payment_mthd_div_name"`          // 결제수단구분명
	PmtMetdNm    string `json:"payment_mthd_name"`              // 결제수단명
	PmtMetdStCd  string `json:"payment_mthd_state_code"`        // 결제수단상태코드
	PmtMetdStNm  string `json:"payment_mthd_state_name"`        // 결제수단상태명
	PmtMetdRegNo string `json:"payment_mthd_reg_number"`        // 결제수단등록번호
	RpsPmtMetdYn string `json:"representation_payment_mthd_fg"` // 대표결제수단여부
	SrtSeq       int64  `json:"sort_seqen"`                     // 정렬순서
	Regdt        string `json:"registdate"`                     // 등록일
	Moddt        string `json:"moddate"`                        // 수정일
}

// 법정화폐결제내역목록조회 요청
type LegtPmtPtclListInq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`                // 관리자번호
	PmtMetdNo    string `json:"payment_mthd_number" binding:"required"`         // 결제수단번호
	CartNm       string `json:"cartl_name" binding:"omitempty"`                 // 카르텔명
	CartNftNo    string `json:"cartl_nft_number" binding:"omitempty"`           // 카르텔NFT번호
	CartNftNm    string `json:"cartl_nft_name" binding:"omitempty"`             // 카르텔NFT명
	PmtTrmStrDay string `json:"payment_term_start_day" binding:"required"`      // 결제기간시작일
	PmtTrmEndDay string `json:"payment_term_end_day" binding:"required"`        // 결제기간종료일
	NftTknId     string `json:"nft_token_id" binding:"omitempty"`               // NFT토큰ID
	NftTrscNo    string `json:"nft_transaction_number" binding:"omitempty"`     // NFT거래번호
	PgOrdrNo     string `json:"pg_order_number" binding:"omitempty"`            // PG주문번호
	LegtTrsnNo   string `json:"leglter_transaction_number" binding:"omitempty"` // 법정화폐트랜잭션번호
	NftTrscStCd  string `json:"nft_transaction_state_code" binding:"omitempty"` // NFT거래상태코드
	PageNo       int64  `json:"page_number" binding:"required"`                 // 페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`                  // 페이지당출력레코드수
}

type LegtPmtPtcl struct {
	Pmtdt        string `json:"pmtdate"`                         // 결제일
	CartNm       string `json:"cartl_name"`                      // 카르텔명
	CartNftNo    string `json:"cartl_nft_number"`                // 카르텔NFT번호
	CartNftNm    string `json:"cartl_nft_name"`                  // 카르텔NFT명
	NftTknId     string `json:"nft_token_id"`                    // NFT토큰ID
	NftTrscNo    string `json:"nft_transaction_number"`          // NFT거래번호
	TrscAmt      string `json:"transaction_amount"`              // 거래금액
	NftTrscStNm  string `json:"nft_transaction_state_name"`      // NFT거래상태명
	PchCancldt   string `json:"purchase_canceldate"`             // 구매취소일
	LegtPmtApvNo string `json:"leglter_payment_approval_number"` // 법정화폐결제승인번호
	ItlmMmsCnt   string `json:"installment_months_count"`        // 할부개월수
	LegtTrsnNo   string `json:"leglter_transaction_number"`      // 법정화폐트랜잭션번호
	PgTrscNo     string `json:"pg_transaction_number"`           // PG거래번호
	PgOrdrNo     string `json:"pg_order_number"`                 // PG주문번호
}

// 법정화폐결제내역목록조회 회신
type LegtPmtPtclListInqReply struct {
	LegtPmtPtclList []LegtPmtPtcl        `json:"leglter_payment_particulars_list"` // 법정화폐결제내역목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                        // 페이지정보
}

// MmbMgntCartSscrpPlanListReq - 회원관리카르텔구독플랜목록요청
type MmbMgntCartSscrpPlanListReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  // 관리자번호
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}

// 회원관리카르텔구독플랜목록회신 - 회원관리카르텔구독플랜목록
type MmbMgntCartSscrpPlanList struct {
	CartNm         string `json:"cartl_name"`           // 카르텔명
	SscrpPlanNo    string `json:"subscrp_plan_number"`  // 구독플랜번호
	SscrpPlanNm    string `json:"subscrp_plan_name"`    // 구독플랜명
	SscrpMmsCnt    int64  `json:"subscrp_months_count"` // 구독개월수
	SscrpTrm       string `json:"subscrp_term"`         // 구독기간
	SscrpStNm      string `json:"subscrp_state_name"`   // 구독상태명
	SscrpPlanChgDv string `json:"subscrp_plan_chg_div"` // 구독플랜변경구분
	Regdt          string `json:"registdate"`           // 등록일
}

// MmbMgntCartSscrpPlanListReply - 회원관리카르텔구독플랜목록회신
type MmbMgntCartSscrpPlanListReply struct {
	MmbMgntCartSscrpPlanList []MmbMgntCartSscrpPlanList // 회원관리카르텔구독플랜목록
}

// MmbMgntCartSscrpPlanDtlsReq - 회원관리카르텔구독플랜상세요청
type MmbMgntCartSscrpPlanDtlsReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`        // 관리자번호
	MmbNo       string `json:"member_number" binding:"required"`       // 회원번호
	CartNo      string `json:"cartl_number" binding:"required"`        // 카르텔번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` // 구독플랜번호
}

// MmbMgntCartSscrpPlanDtlsReply - 회원관리카르텔구독플랜상세회신
type MmbMgntCartSscrpPlanDtlsReply struct {
	SscrpPlanNo    string `json:"subscrp_plan_number"`    // 구독플랜번호
	CartNm         string `json:"cartl_name"`             // 카르텔명
	SscrpPlanNm    string `json:"subscrp_plan_name"`      // 구독플랜명
	SscrpMmsCnt    int64  `json:"subscrp_months_count"`   // 구독개월수
	SscrpTrm       string `json:"subscrp_term"`           // 구독기간
	SscrpPmtAmt    string `json:"subscrp_payment_amount"` // 구독결제금액
	SscrpStCd      string `json:"subscrp_state_code"`     // 구독상태코드
	SscrpPlanChgDv string `json:"subscrp_plan_chg_div"`   // 구독플랜변경구분
	SscrpPlanLvl   int64  `json:"subscrp_plan_level"`     // 구독플랜레벨
	Regdt          string `json:"registdate"`             // 등록일
	Moddt          string `json:"moddate"`                // 수정일
}

// MmbMgntCartSscrpPlanSaveReq - 회원관리카르텔구독플랜저장요청
type MmbMgntCartSscrpPlanSaveReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`        // 관리자번호
	MmbNo       string `json:"member_number" binding:"required"`       // 회원번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` // 구독플랜번호
	SscrpStrDay string `json:"subscrp_start_day" binding:"required"`   // 구독시작일
	SscrpEndDay string `json:"subscrp_end_day" binding:"required"`     // 구독종료일
	SscrpStCd   string `json:"subscrp_state_code" binding:"required"`  // 구독상태코드
}

// SscrpPmtBInfo - 구독결제DB정보
type SscrpPmtBInfo struct {
	MmbRegId       string    `json:"member_reg_id"`         //회원등록ID
	SscrpPlanChgCd string    `json:"subscrp_plan_chg_code"` //구독플랜변경코드
	SscrpPlanRegId string    `json:"subscrp_plan_reg_id"`   //구독플랜등록ID
	SscrpPlanNm    string    `json:"subscrp_plan_name"`     //구독플랜명
	SscrpPlanLvl   int64     `json:"subscrp_plan_level"`    //구독플랜레벨
	SscrpMmsCnt    int64     `json:"subscrp_months_count"`  //구독개월수
	SscrpAmt       int64     `json:"subscrp_amount"`        //구독금액
	SscrpStrdt     time.Time `json:"subscrp_startdt"`       //구독시작일
	SscrpEnddt     time.Time `json:"subscrp_enddate"`       //구독종료일
}

// MmbMgntCartSscrpPlanPmtPtclReq - 회원관리카르텔구독플랜결제내역요청
type MmbMgntCartSscrpPlanPmtPtclReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`        // 관리자번호
	MmbNo       string `json:"member_number" binding:"required"`       // 회원번호
	CartNo      string `json:"cartl_number" binding:"required"`        // 카르텔번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` // 구독플랜번호
	PageNo      int64  `json:"page_number" binding:"required"`         // 페이지번호
	Pagerecnum  int64  `json:"pagerecnum" binding:"required"`          // 페이지당출력레코드수
}

// 회원관리카르텔구독플랜결제내역회신 - 개수정보
type CountInfo struct {
	AllNumcas int64 `json:"all_numcase"` //전체건수
}

// 회원관리카르텔구독플랜결제내역회신 - 카르텔구독플랜결제내역목록
type CartSscrpPlanPmtPtclList struct {
	Pmtdt       string `json:"pmtdate"`              // 결제일
	PmtNo       string `json:"payment_number"`       // 결제번호
	SscrpTrm    string `json:"subscrp_term"`         // 구독기간
	SscrpMmsCnt int64  `json:"subscrp_months_count"` // 구독개월수
	SscrpAmt    int64  `json:"subscrp_amount"`       // 구독금액
	TotDcAmt    int64  `json:"tot_dc_amount"`        // 총할인금액
	PmtAmt      int64  `json:"payment_amount"`       // 결제금액
	PmtTypCd    string `json:"payment_type_code"`    // 결제유형코드
	PmtStNm     string `json:"payment_state_name"`   // 결제상태명
}

// MmbMgntCartSscrpPlanPmtPtclReply - 회원관리카르텔구독플랜결제내역회신
type MmbMgntCartSscrpPlanPmtPtclReply struct {
	CountInfo
	CartSscrpPlanPmtPtclList []CartSscrpPlanPmtPtclList `json:"cartl_subscrp_plan_payment_particulars_list"` // 카르텔구독플랜결제내역목록
	PageInfo                 *page.SimplyPageInfo       `json:"page_info"`                                   // 페이지정보
}

// MmbMgntCartSscrpPlanPmtInfoReq - 회원관리카르텔구독플랜결제정보요청
type MmbMgntCartSscrpPlanPmtInfoReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`   // 관리자번호
	MmbNo  string `json:"member_number" binding:"required"`  // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`   // 카르텔번호
	PmtNo  string `json:"payment_number" binding:"required"` // 결제번호
}

// MmbMgntCartSscrpPlanPmtInfoReply - 회원관리카르텔구독플랜결제정보회신
type MmbMgntCartSscrpPlanPmtInfoReply struct {
	Pmtdt          string `json:"pmtdate"`                 // 결제일
	PmtNo          string `json:"payment_number"`          // 결제번호
	SscrpTrm       string `json:"subscrp_term"`            // 구독기간
	SscrpPlanNm    string `json:"subscrp_plan_name"`       // 구독플랜명
	SscrpMmsCnt    string `json:"subscrp_months_count"`    // 구독개월수
	PmtTyp         string `json:"payment_type"`            // 결제유형
	SscrpPlanChgDv string `json:"subscrp_plan_chg_div"`    // 구독플랜변경구분
	PmtStNm        string `json:"payment_state_name"`      // 결제상태명
	SscrpAmt       int64  `json:"subscrp_amount"`          // 구독금액
	TotDcAmt       int64  `json:"tot_dc_amount"`           // 총할인금액
	DcAfPmtAmt     int64  `json:"dc_after_payment_amount"` // 할인후결제금액
	Vat            int64  `json:"vat"`                     // vat
	LstPmtAmt      int64  `json:"last_payment_amount"`     // 최종결제금액
	SttlPmtAmt     string `json:"settle_payment_amount"`   // 정산결제금액
}

// MmbMgntCartSscrpPlanPmtDcReq - 회원관리카르텔구독플랜결제할인요청
type MmbMgntCartSscrpPlanPmtDcReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`   // 관리자번호
	MmbNo  string `json:"member_number" binding:"required"`  // 회원번호
	PmtNo  string `json:"payment_number" binding:"required"` // 결제번호
}

// MmbMgntCartSscrpPlanPmtDcReply - 회원관리카르텔구독플랜결제할인회신
type MmbMgntCartSscrpPlanPmtDcReply struct {
	DcDvCdNm   string `json:"dc_div_code_name"`    // 할인구분코드명
	DcMthdCdNm string `json:"dc_method_code_name"` // 할인방식코드명
	DcTgtAmt   int64  `json:"dc_target_amount"`    // 할인대상금액
	CotrtDcrt  string `json:"conttrate_dicntrate"` // 정율할인율
	FltrtDcAmt int64  `json:"flatrate_dc_amount"`  // 정액할인금액
	DcAmt      int64  `json:"dc_amount"`           // 할인금액
	Regdt      string `json:"registdate"`          // 등록일
	TotDcAmt   int64  `json:"tot_dc_amount"`       // 총할인금액
}

// MmbMgntCartSscrpPlanPmtCalcReq - 회원관리카르텔구독플랜결제계산요청
type MmbMgntCartSscrpPlanPmtCalcReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`   // 관리자번호
	MmbNo  string `json:"member_number" binding:"required"`  // 회원번호
	PmtNo  string `json:"payment_number" binding:"required"` // 결제번호
}

// 회원관리카르텔구독플랜결제계산회신 - 카르텔구독플랜결제계산목록
type CartSscrpPlanPmtCalcList struct {
	SscrpPlanNm     string `json:"subscrp_plan_name"`        // 구독플랜명
	SscrpAmt        string `json:"subscrp_amount"`           // 구독금액
	SscrpdtCnt      string `json:"subscrpdate_count"`        // 구독일수
	OpdycAmt        int64  `json:"opdaycalc_amount"`         // 일할금액
	RematSscrpdtCnt int64  `json:"remant_subscrpdate_count"` // 남은구독일수
	RematSscrpAmt   int64  `json:"remant_subscrp_amount"`    // 남은구독금액
	SscrpPmtAmt     int64  `json:"subscrp_payment_amount"`   // 구독결제금액
	Regdt           string `json:"registdate"`               // 등록일
}

// MmbMgntCartSscrpPlanPmtCalcReply - 회원관리카르텔구독플랜결제계산회신
type MmbMgntCartSscrpPlanPmtCalcReply struct {
	CartSscrpPlanPmtCalcList []CartSscrpPlanPmtCalcList `json:"cartl_subscrp_plan_payment_calculation_list"` // 카르텔구독플랜결제계산목록
}

// SscrpPlanCoinPmtReq - 구독플랜코인결제요청
type SscrpPlanCoinPmtReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`   // 관리자번호
	MmbNo  string `json:"member_number" binding:"required"`  // 회원번호
	PmtNo  string `json:"payment_number" binding:"required"` // 결제번호
}

// SscrpPlanCoinPmtReply - 구독플랜코인결제회신
type SscrpPlanCoinPmtReply struct {
	BlkchnDvCd  string `json:"blockchain_div_code"` // 블록체인구분코드
	CoinTknCd   string `json:"coin_token_code"`     // 코인토큰코드
	CoinQnt     string `json:"coin_quantity"`       // 코인수량
	SllCoinMrkp string `json:"sell_coin_markp"`     // 매도코인시세
	SllPmtAmt   string `json:"sell_payment_amount"` // 매도결제금액
	SllKy       string `json:"sell_key"`            // 매도키
	SllSt       string `json:"sell_state"`          // 매도상태
}

// SscrpPlanLegtPmtReq - 구독플랜법정화폐결제요청
type SscrpPlanLegtPmtReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`   // 관리자번호
	MmbNo  string `json:"member_number" binding:"required"`  // 회원번호
	PmtNo  string `json:"payment_number" binding:"required"` // 결제번호
}

// SscrpPlanLegtPmtReply - 구독플랜법정화폐결제회신
type SscrpPlanLegtPmtReply struct {
	PmtMetdNo    string `json:"payment_mthd_number"`      // 결제수단번호
	PmtMetdDvCd  string `json:"payment_mthd_div_code"`    // 결제수단구분코드
	PmtMetdNm    string `json:"payment_mthd_name"`        // 결제수단명
	PmtMetdRegNo string `json:"payment_mthd_reg_number"`  // 결제수단등록번호
	PmtApvNo     string `json:"payment_approval_number"`  // 결제승인번호
	ItlmMmsCnt   int64  `json:"installment_months_count"` // 할부개월수
	TxNo         string `json:"trx_number"`               // Tx번호
	PgTrscNo     string `json:"pg_transaction_number"`    // PG거래번호
	PgOrdrNo     string `json:"pg_order_number"`          // PG주문번호
	PmtCancldt   string `json:"payment_canceldate"`       // 결제취소일
	PmtCanTxNo   string `json:"payment_ccl_trx_number"`   // 결제취소tx번호
}

// SscrpPlanPintPmtReq - 구독플랜포인트결제요청
type SscrpPlanPintPmtReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`   // 관리자번호
	MmbNo  string `json:"member_number" binding:"required"`  // 회원번호
	PmtNo  string `json:"payment_number" binding:"required"` // 결제번호
}

// SscrpPlanPintPmtReply - 구독플랜포인트결제회신
type SscrpPlanPintPmtReply struct {
	PintNm     string `json:"point_name"`                // 포인트명
	PmtPint    string `json:"payment_point"`             // 결제포인트
	LegtCvsAmt string `json:"leglter_conversion_amount"` // 법정화폐환산금액
}

// MmbMgntCartSscrpPlanChgPtclReq - 회원관리카르텔구독플랜변경내역요청
type MmbMgntCartSscrpPlanChgPtclReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo       string `json:"member_number" binding:"required"`       //회원번호
	CartNo      string `json:"cartl_number" binding:"required"`        //카르텔번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` //구독플랜번호
	PageNo      int64  `json:"page_number" binding:"required"`         //페이지번호
	Pagerecnum  int64  `json:"pagerecnum" binding:"required"`          //페이지당출력레코드수
}

// 회원관리카르텔구독플랜변경내역회신 - 카르텔구독플랜변경내역목록
type CartSscrpPlanChgPtclList struct {
	SscrpPlanChgHistNo string `json:"subscrp_plan_chg_history_number"` //구독플랜변경이력번호
	CartNm             string `json:"cartl_name"`                      //카르텔명
	SscrpPlanNm        string `json:"subscrp_plan_name"`               //구독플랜명
	SscrpMmsCnt        int64  `json:"subscrp_months_count"`            //구독개월수
	SscrpTrm           string `json:"subscrp_term"`                    //구독기간
	SscrpAmt           int64  `json:"subscrp_amount"`                  //구독금액
	SscrpSt            string `json:"subscrp_state"`                   //구독상태
	SscrpPlanChgDv     string `json:"subscrp_plan_chg_div"`            //구독플랜변경구분
	Regdt              string `json:"registdate"`                      //등록일
}

// MmbMgntCartSscrpPlanChgPtclReply - 회원관리카르텔구독플랜변경내역회신
type MmbMgntCartSscrpPlanChgPtclReply struct {
	CartSscrpPlanChgPtclList []CartSscrpPlanChgPtclList `json:"cartl_subscrp_plan_chg_particulars_list"` //카르텔구독플랜변경내역목록
	PageInfo                 *page.SimplyPageInfo       `json:"page_info"`                               // 페이지정보
}

// MmbMgntCartSscrpPlanChgInfoReq - 회원관리카르텔구독플랜변경정보요청
type MmbMgntCartSscrpPlanChgInfoReq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`                    //관리자번호
	MmbNo              string `json:"member_number" binding:"required"`                   //회원번호
	CartNo             string `json:"cartl_number" binding:"required"`                    //카르텔번호
	SscrpPlanChgHistNo string `json:"subscrp_plan_chg_history_number" binding:"required"` //구독플랜변경이력번호
}

// MmbMgntCartSscrpPlanChgInfoReply - 회원관리카르텔구독플랜변경정보회신
type MmbMgntCartSscrpPlanChgInfoReply struct {
	SscrpPlanNo    string `json:"subscrp_plan_number"`  //구독플랜번호
	CartNm         string `json:"cartl_name"`           //카르텔명
	SscrpPlanNm    string `json:"subscrp_plan_name"`    //구독플랜명
	SscrpMmsCnt    int64  `json:"subscrp_months_count"` //구독개월수
	SscrpTrm       string `json:"subscrp_term"`         //구독기간
	SscrpAmt       int64  `json:"subscrp_amount"`       //구독금액
	SscrpSt        string `json:"subscrp_state"`        //구독상태
	SscrpPlanChgDv string `json:"subscrp_plan_chg_div"` //구독플랜변경구분
	SscrpPlanLvl   int64  `json:"subscrp_plan_level"`   //구독플랜레벨
}

// MmbPintInfoInqReq - 회원포인트정보조회 요청
type MmbPintInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  // 관리자번호
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
}

// MmbPintInfoInqReply - 회원포인트정보조회 회신
type MmbPintInfoInqReply struct {
	PintNm       string `json:"point_name"`               // 포인트명
	HoldPint     string `json:"holding_point"`            // 보유포인트
	HoldPintStCd string `json:"holding_point_state_code"` // 보유포인트상태코드
}

// MmbPintChgReq - 회원포인트수정 요청
type MmbPintChgReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`             // 관리자번호
	MmbNo        string `json:"member_number" binding:"required"`            // 회원번호
	HoldPintStCd string `json:"holding_point_state_code" binding:"required"` // 보유포인트상태코드
}

// PintChagPmtPtclListInqReq - 포인트충전결제내역목록조회 요청
type PintChagPmtPtclListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`  // 관리자번호
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

// PintChagPmtPtclListInqReply - 포인트충전결제내역목록조회 회신
type PintChagPmtPtclListInqReply struct {
	ChagPmtPtclList []ChagPmtPtcl        `json:"charg_payment_particulars_list"` // 충전결제내역목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                      // 페이지정보
}

type ChagPmtPtcl struct {
	ChagPmtNo  string    `json:"charg_payment_number"` // 충전결제번호
	PmtTypCd   string    `json:"payment_type_code"`    // 결제유형코드
	PmtMetdNm  string    `json:"payment_mthd_name"`    // 결제수단명
	MbleOsCd   string    `json:"mobile_opsys_code"`    // 모바일OS코드
	PintNm     string    `json:"point_name"`           // 포인트명
	ChagPint   string    `json:"charg_point"`          // 충전포인트
	PmtStCd    string    `json:"payment_state_code"`   // 결제상태코드
	PmtAmt     string    `json:"payment_amount"`       // 결제금액
	PmtCpldt   time.Time `json:"payment_compdt"`       // 결제완료일
	PmtCancldt time.Time `json:"payment_canceldate"`   // 결제취소일
}

// PintChagPmtDtlsPtclInqReq - 포인트충전결제상세내역조회 요청
type PintChagPmtDtlsPtclInqReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`         // 관리자번호
	MmbNo     string `json:"member_number" binding:"required"`        // 회원번호
	ChagPmtNo string `json:"charg_payment_number" binding:"required"` // 충전결제번호
}

// PintChagPmtDtlsPtclInqReply - 포인트충전결제상세내역조회 회신
type PintChagPmtDtlsPtclInqReply struct {
	ChagPmtNo    string    `json:"charg_payment_number"`           // 충전결제번호
	MbleOsCd     string    `json:"mobile_opsys_code"`              // 모바일OS코드
	PintNm       string    `json:"point_name"`                     // 포인트명
	PmtTypCd     string    `json:"payment_type_code"`              // 결제유형코드
	ItlmMmsCnt   string    `json:"installment_months_count"`       // 할부개월수
	ChagPint     string    `json:"charg_point"`                    // 충전포인트
	PmtMetdNm    string    `json:"payment_mthd_name"`              // 결제수단명
	PmtStCd      string    `json:"payment_state_code"`             // 결제상태코드
	PmtAmt       string    `json:"payment_amount"`                 // 결제금액
	PmtReqdt     time.Time `json:"payment_requestdate"`            // 결제요청일
	PmtCpldt     time.Time `json:"payment_compdt"`                 // 결제완료일
	PmtApvNo     string    `json:"payment_approval_number"`        // 결제승인번호
	TrsnNo       string    `json:"transaction_number"`             // 트랜잭션번호
	PgTrscNo     string    `json:"pg_transaction_number"`          // PG거래번호
	PgOrdrNo     string    `json:"pg_order_number"`                // PG주문번호
	PmtCanTrsnNo string    `json:"payment_ccl_transaction_number"` // 결제취소트랜잭션번호
	PmtCancldt   time.Time `json:"payment_canceldate"`             // 결제취소일
}

// PintChagPmtCanReq - 포인트충전결제취소 요청
type PintChagPmtCanReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`         // 관리자번호
	MmbNo     string `json:"member_number" binding:"required"`        // 회원번호
	ChagPmtNo string `json:"charg_payment_number" binding:"required"` // 충전결제번호
}

// MmbPintAcmlPtclListInqReq - 회원포인트적립내역목록조회 요청
type MmbPintAcmlPtclListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`  // 관리자번호
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

// MmbPintAcmlPtclListInqReply - 회원포인트적립내역목록조회 회신
type MmbPintAcmlPtclListInqReply struct {
	PintAcmlPtclList []PintAcmlPtcl       `json:"point_accumulate_particulars_list"` // 포인트적립내역목록
	PageInfo         *page.SimplyPageInfo `json:"page_info"`                         // 페이지정보
}

type PintAcmlPtcl struct {
	PintAcmlNo   string    `json:"point_accumulate_number"`     // 포인트적립번호
	PintAcmlCd   string    `json:"point_accumulate_code"`       // 포인트적립코드
	PintAcmldt   time.Time `json:"point_accumulatedate"`        // 포인트적립일
	AcmlPint     string    `json:"accumulate_point"`            // 적립포인트
	PintAcmlStCd string    `json:"point_accumulate_state_code"` // 포인트적립상태코드
	RelnKy       string    `json:"relation_key"`                // 관련키
}

// PintAcmlDtlsInfoInqReq - 포인트적립상세정보조회 요청
type PintAcmlDtlsInfoInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`            // 관리자번호
	MmbNo      string `json:"member_number" binding:"required"`           // 회원번호
	PintAcmlNo string `json:"point_accumulate_number" binding:"required"` // 포인트적립번호
	PintAcmlCd string `json:"point_accumulate_code" binding:"required"`   // 포인트적립코드
}

// PintAcmlDtlsInfoInqReply - 포인트적립상세정보조회 회신
type PintAcmlDtlsInfoInqReply struct {
	ChagPmtDtlsInfo *ChagPmtDtlsInfo `json:"charg_payment_detil_info,omitempty"` // 충전결제상세정보
	SposDtlsInfo    *SposDtlsInfo    `json:"spnsh_detil_info,omitempty"`         // 후원상세정보
}

// MmbPintUsePtclListInqReq - 회원포인트사용내역목록조회 요청
type MmbPintUsePtclListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`  // 관리자번호
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

// MmbPintUsePtclListInqReply - 회원포인트사용내역목록조회 회신
type MmbPintUsePtclListInqReply struct {
	PintUsePtclList []PintUsePtcl        `json:"point_use_particulars_list"` // 포인트사용내역목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                  // 페이지정보
}

type PintUsePtcl struct {
	PintUseNo   string    `json:"point_use_number"`     // 포인트사용번호
	PintUseCd   string    `json:"point_use_code"`       // 포인트사용코드
	PintUsedy   time.Time `json:"point_useday"`         // 포인트사용일
	UsePint     string    `json:"use_point"`            // 사용포인트
	PintUseStCd string    `json:"point_use_state_code"` // 포인트사용상태코드
	RelnKy      string    `json:"relation_key"`         // 관련키
}

// PintUseDtlsInfoInqReq - 포인트사용상세정보조회 요청
type PintUseDtlsInfoInqReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`     // 관리자번호
	MmbNo     string `json:"member_number" binding:"required"`    // 회원번호
	PintUseNo string `json:"point_use_number" binding:"required"` // 포인트사용번호
	PintUseCd string `json:"point_use_code" binding:"required"`   // 포인트사용코드
}

// PintUseDtlsInfoInqReply - 포인트사용상세정보조회 회신
type PintUseDtlsInfoInqReply struct {
	ChagPmtDtlsInfo      *ChagPmtDtlsInfo      `json:"charg_payment_detil_info,omitempty"`        // 충전결제상세정보
	SposDtlsInfo         *SposDtlsInfo         `json:"spnsh_detil_info,omitempty"`                // 후원상세정보
	SscrpPlanPmtDtlsInfo *SscrpPlanPmtDtlsInfo `json:"subscrp_plan_payment_detil_info,omitempty"` // 구독플랜결제상세정보
}

// ChagPmtDtlsInfo 충전결제상세정보
type ChagPmtDtlsInfo struct {
	ChagPmtNo    string    `json:"charg_payment_number"`           // 충전결제번호
	MbleOsCd     string    `json:"mobile_opsys_code"`              // 모바일OS코드
	PintNm       string    `json:"point_name"`                     // 포인트명
	PmtTypCd     string    `json:"payment_type_code"`              // 결제유형코드
	ItlmMmsCnt   string    `json:"installment_months_count"`       // 할부개월수
	ChagPint     string    `json:"charg_point"`                    // 충전포인트
	PmtMetdNm    string    `json:"payment_mthd_name"`              // 결제수단명
	PmtStCd      string    `json:"payment_state_code"`             // 결제상태코드
	PmtAmt       string    `json:"payment_amount"`                 // 결제금액
	PmtReqdt     time.Time `json:"payment_requestdate"`            // 결제요청일
	PmtCpldt     time.Time `json:"payment_compdt"`                 // 결제완료일
	PmtApvNo     string    `json:"payment_approval_number"`        // 결제승인번호
	TrsnNo       string    `json:"transaction_number"`             // 트랜잭션번호
	PmtCancldt   time.Time `json:"payment_canceldate"`             // 결제취소일
	PgTrscNo     string    `json:"pg_transaction_number"`          // PG거래번호
	PgOrdrNo     string    `json:"pg_order_number"`                // PG주문번호
	PmtCanTrsnNo string    `json:"payment_ccl_transaction_number"` // 결제취소트랜잭션번호
}

// SposDtlsInfo 후원상세정보
type SposDtlsInfo struct {
	SposNo          string    `json:"spnsh_number"`               // 후원번호
	SposDay         time.Time `json:"spnsh_day"`                  // 후원일
	CartNm          string    `json:"cartl_name"`                 // 카르텔명
	PintNm          string    `json:"point_name"`                 // 포인트명
	CartOpenMmbNick string    `json:"cartl_open_member_nickname"` // 카르텔개설회원닉네임
	SposPint        string    `json:"spnsh_point"`                // 후원포인트
	SposMsg         string    `json:"spnsh_message"`              // 후원메시지
}

// SscrpPlanPmtDtlsInfo 구독플랜결제상세정보
type SscrpPlanPmtDtlsInfo struct {
	SscrpPlanPmtdt  time.Time `json:"subscrp_plan_pmtdate"`      // 구독플랜결제일
	PmtNo           string    `json:"payment_number"`            // 결제번호
	SscrpTrm        string    `json:"subscrp_term"`              // 구독기간
	SscrpPlanNm     string    `json:"subscrp_plan_name"`         // 구독플랜명
	SscrpMmsCnt     string    `json:"subscrp_months_count"`      // 구독개월수
	SscrpPlanPmtTyp string    `json:"subscrp_plan_payment_type"` // 구독플랜결제유형
	SscrpPlanChgCd  string    `json:"subscrp_plan_chg_code"`     // 구독플랜변경코드
	PmtStCd         string    `json:"payment_state_code"`        // 결제상태코드
	PmtAmt          string    `json:"payment_amount"`            // 결제금액
	TotDcAmt        string    `json:"tot_dc_amount"`             // 총할인금액
	DcAfPmtAmt      string    `json:"dc_after_payment_amount"`   // 할인후결제금액
	Vat             string    `json:"vat"`                       // VAT
	LstPmtAmt       string    `json:"last_payment_amount"`       // 최종결제금액
	SttlPmtAmt      string    `json:"settle_payment_amount"`     // 정산결제금액
	SscrpPlanCommRt string    `json:"subscrp_plan_commis_rate"`  // 구독플랜수수료율
	SysSttlAmt      string    `json:"system_settle_amount"`      // 시스템정산금액
	CartSttlAmt     string    `json:"cartl_settle_amount"`       // 카르텔정산금액
	PmtPint         string    `json:"payment_point"`             // 결제포인트
	CvsAmt          string    `json:"conversion_amount"`         // 환산금액
}
