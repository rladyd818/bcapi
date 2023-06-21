package cart

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

// MmbNtryCart : 회원가입카르텔
type MmbNtryCart struct {
	MmbRegId          string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`             // 회원등록ID
	CartRegId         string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`             // 카르텔등록ID
	CartNtryStCd      string          `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`            // 카르텔가입상태코드
	NtryReqdt         time.Time       `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                      // 가입요청일
	NtryAprdt         *sql.NullTime   `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                         // 가입승인일
	StopStrdt         *sql.NullTime   `json:"stop_startdt" gorm:"column:stop_strdt"`                           // 정지시작일
	StopEnddt         *sql.NullTime   `json:"stop_enddate" gorm:"column:stop_enddt"`                           // 정지종료일
	StopReledt        *sql.NullTime   `json:"stop_relesdate" gorm:"column:stop_reledt"`                        // 정지해제일
	Wtddt             *sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                     // 탈퇴일
	CartAcqsScor      int64           `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`            // 카르텔취득점수
	NotiNotcYn        string          `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                       // 공지글알림여부
	ComentNotcYn      string          `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                    // 댓글알림여부
	CartMmbGrdCd      string          `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"`           // 카르텔회원등급코드
	UndbosAppottStCd  *sql.NullString `json:"undrbos_appoitm_state_code" gorm:"column:undbos_appott_st_cd"`    // 언더보스임명상태코드
	UndbosAuthRegdt   *sql.NullTime   `json:"undrbos_authority_registdate" gorm:"column:undbos_auth_regdt"`    // 언더보스권한등록일
	UndbosAuthDtdissl *sql.NullTime   `json:"undrbos_authority_datedismsal" gorm:"column:undbos_auth_dtdissl"` // 언더보스권한해임일
	UndbosNftCrdRegId *sql.NullString `json:"undrbos_nft_card_reg_id" gorm:"column:undbos_nft_crd_reg_id"`     // 언더보스NFT카드등록ID
	VistTcnt          int64           `json:"visit_times_count" gorm:"column:vist_tcnt"`                       // 방문횟수
	NrstVistdt        *sql.NullTime   `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`                         // 최근방문일
	Moddt             *sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                     // 수정일
	Modifr            *sql.NullString `json:"modusr" gorm:"column:modifr"`                                     // 수정자
}

// TableName : mmb_ntry_cart
func (MmbNtryCart) TableName() string {
	return "mmb_ntry_cart"
}

func (mnc *MmbNtryCart) InitMmbNtryCart() {
	mnc.MmbRegId = ""
	mnc.CartRegId = ""
	mnc.CartNtryStCd = ""
	mnc.NtryReqdt = time.Time{}
	mnc.NtryAprdt = &sql.NullTime{}
	mnc.StopStrdt = &sql.NullTime{}
	mnc.StopEnddt = &sql.NullTime{}
	mnc.StopReledt = &sql.NullTime{}
	mnc.Wtddt = &sql.NullTime{}
	mnc.CartAcqsScor = int64(0)
	mnc.NotiNotcYn = ""
	mnc.NotiNotcYn = ""
	mnc.ComentNotcYn = ""
	mnc.CartMmbGrdCd = ""
	mnc.UndbosAppottStCd = &sql.NullString{}
	mnc.UndbosAuthRegdt = &sql.NullTime{}
	mnc.UndbosAuthDtdissl = &sql.NullTime{}
	mnc.UndbosNftCrdRegId = &sql.NullString{}
	mnc.VistTcnt = int64(0)
	mnc.NrstVistdt = &sql.NullTime{}
	mnc.Moddt = &sql.NullTime{}
	mnc.Modifr = &sql.NullString{}
}

// MmbNtryCartInfo : 회원가입카르텔정보
type MmbNtryCartInfo struct {
	CartRegId       string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`                // 카르텔등록ID
	MmbRegId        string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                // 회원등록ID
	CartMmbGrdRegId string          `json:"cartl_member_grade_reg_id"`                                          // 카르텔회원등급등록ID
	CartNtryStCd    string          `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`               // 카르텔가입상태코드
	NtryReqdt       time.Time       `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                         // 가입요청일
	NtryAprdt       *sql.NullTime   `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                            // 가입승인일
	StopStrdt       *sql.NullTime   `json:"stop_startdt" gorm:"column:stop_strdt"`                              // 정지시작일
	StopEnddt       *sql.NullTime   `json:"stop_enddate" gorm:"column:stop_enddt"`                              // 정지종료일
	StopReledt      *sql.NullTime   `json:"stop_relesdate" gorm:"column:stop_reledt"`                           // 정지해제일
	Wtddt           *sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                        // 탈퇴일
	CartAcqsScor    int64           `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`               // 카르텔취득점수
	NotiNotcYn      string          `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                          // 공지글알림여부
	ComentNotcYn    string          `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                       // 댓글알림여부
	VistTcnt        int64           `json:"visit_times_count" gorm:"column:vist_tcnt"`                          // 방문횟수
	NrstVistdt      *sql.NullTime   `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`                            // 최근방문일
	MmbGrdAgCalcYn  string          `json:"member_grade_again_calculation_fg" gorm:"column:mmb_grd_ag_calc_yn"` // 회원등급재계산여부
	Moddt           *sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                        // 수정일
	Modifr          *sql.NullString `json:"modusr" gorm:"column:modifr"`                                        // 수정자
}

// TableName : mmb_ntry_cart_info
func (MmbNtryCartInfo) TableName() string {
	return "mmb_ntry_cart_info"
}

func (mnci *MmbNtryCartInfo) InitMmbNtryCartInfo() {
	mnci.CartRegId = ""
	mnci.MmbRegId = ""
	mnci.CartMmbGrdRegId = ""
	mnci.CartNtryStCd = ""
	mnci.NtryReqdt = time.Time{}
	mnci.NtryAprdt = &sql.NullTime{}
	mnci.StopStrdt = &sql.NullTime{}
	mnci.StopEnddt = &sql.NullTime{}
	mnci.StopReledt = &sql.NullTime{}
	mnci.Wtddt = &sql.NullTime{}
	mnci.CartAcqsScor = int64(0)
	mnci.NotiNotcYn = ""
	mnci.NotiNotcYn = ""
	mnci.ComentNotcYn = ""
	mnci.VistTcnt = int64(0)
	mnci.NrstVistdt = &sql.NullTime{}
	mnci.Moddt = &sql.NullTime{}
	mnci.Modifr = &sql.NullString{}
}

// MmbCartScorAcqsHist : 회원카르텔점수취득이력
type MmbCartScorAcqsHist struct {
	MmbRegId   string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID
	CartRegId  string    `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"` // 카르텔등록ID
	Acqtdt     time.Time `json:"acqstdate" gorm:"primary_key; column:acqtdt"`         // 취득일
	ScorAcqsCd string    `json:"score_acquisition_code" gorm:"column:scor_acqs_cd"`   // 점수취득코드
	AcqsScor   int64     `json:"acquisition_score" gorm:"column:acqs_scor"`           // 취득점수
}

// TableName : mmb_cart_scor_acqs_hist
func (MmbCartScorAcqsHist) TableName() string {
	return "mmb_cart_scor_acqs_hist"
}

// MmbCartFrndIvtn : 회원카르텔친구초대
type MmbCartFrndIvtn struct {
	MmbRegId        string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`            // 회원등록ID - 초대 받은 회원
	CartRegId       string    `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`            // 카르텔등록ID
	IvtnRegMmbRegId string    `json:"invitation_reg_member_reg_id" gorm:"column:ivtn_reg_mmb_reg_id"` // 초대등록회원등록ID - 카르텔에 초대한 회원
	NrstInvdt       time.Time `json:"nrt_invttdate" gorm:"column:nrst_invdt"`                         // 최근초대일
}

// TableName : mmb_cart_frnd_ivtn
func (MmbCartFrndIvtn) TableName() string {
	return "mmb_cart_frnd_ivtn"
}

func (mcfi *MmbCartFrndIvtn) InitMmbCartFrndIvtn() {
	mcfi.MmbRegId = ""
	mcfi.CartRegId = ""
	mcfi.NrstInvdt = time.Time{}
}

// MmbCartBrdBkmk : 회원카르텔게시판즐겨찾기
type MmbCartBrdBkmk struct {
	MmbRegId     string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`           // 회원등록ID
	CartBrdRegId string    `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` // 카르텔게시판등록ID
	Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                                // 등록일
	Regr         string    `json:"regusr" gorm:"column:regr"`                                     // 등록자
}

// TableName : mmb_cart_brd_bkmk
func (MmbCartBrdBkmk) TableName() string {
	return "mmb_cart_brd_bkmk"
}

// InitMmbCartBrdBkmk : MmbCartBrdBkmk{} 초기화
func (mcbb *MmbCartBrdBkmk) InitMmbCartBrdBkmk() {
	mcbb.MmbRegId = ""
	mcbb.CartBrdRegId = ""
	mcbb.Regdt = time.Time{}
	mcbb.Regr = ""
}

// MmbPostSympty : 회원게시물공감
type MmbPostSympty struct {
	CartPostRegId string    `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` // 카르텔게시물등록ID
	MmbRegId      string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`           // 회원등록ID
	SymptyIconCd  string    `json:"sympaty_icon_code" gorm:"column:sympty_icon_cd"`                // 공감아이콘코드
	Regdt         time.Time `json:"registdate" gorm:"column:regdt"`                                // 등록일
	Regr          string    `json:"regusr" gorm:"column:regr"`                                     // 등록자
}

// TableName : mmb_post_sympty
func (MmbPostSympty) TableName() string {
	return "mmb_post_sympty"
}

func (mps *MmbPostSympty) InitMmbPostSympty() {
	mps.CartPostRegId = ""
	mps.MmbRegId = ""
	mps.SymptyIconCd = ""
	mps.Regdt = time.Time{}
	mps.Regr = ""
}

// MmbPostDcl : 회원게시물신고
type MmbPostDcl struct {
	CartPostRegId string    `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` // 카르텔게시물등록ID
	MmbRegId      string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`           // 회원등록ID
	PostDclRsnCd  string    `json:"post_declaration_reason_code" gorm:"column:post_dcl_rsn_cd"`    // 게시물신고사유코드
	Rptdt         time.Time `json:"reptdate" gorm:"column:rptdt"`                                  // 신고일
}

// TableName : mmb_post_dcl
func (MmbPostDcl) TableName() string {
	return "mmb_post_dcl"
}

// MmbPostComentDcl : 회원게시물댓글신고
type MmbPostComentDcl struct {
	ComentRegId    string    `json:"comment_reg_id" gorm:"primary_key; column:coment_reg_id"`         // 댓글등록ID
	MmbRegId       string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`             // 회원등록ID
	ComentDclRsnCd string    `json:"comment_declaration_reason_code" gorm:"column:coment_dcl_rsn_cd"` // 댓글신고사유코드
	Rptdt          time.Time `json:"reptdate" gorm:"column:rptdt"`                                    // 신고일
}

// TableName : mmb_post_coment_dcl
func (MmbPostComentDcl) TableName() string {
	return "mmb_post_coment_dcl"
}

// Cart : 카르텔
type Cart struct {
	CartRegId        string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`          // 카르텔등록ID
	CartNo           string          `json:"cartl_number" gorm:"column:cart_no"`                           // 카르텔번호
	CartNm           string          `json:"cartl_name" gorm:"column:cart_nm"`                             // 카르텔명
	CartStCd         string          `json:"cartl_state_code" gorm:"column:cart_st_cd"`                    // 카르텔상태코드
	CartCredt        time.Time       `json:"cartl_creatdate" gorm:"column:cart_credt"`                     // 카르텔생성일
	CurMmbCnt        int64           `json:"current_member_count" gorm:"column:cur_mmb_cnt"`               // 현재회원수
	CartDestn        string          `json:"cartl_desctn" gorm:"column:cart_destn"`                        // 카르텔설명
	CncrnSphrCd      string          `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`              // 관심분야코드
	CartLvlCd        string          `json:"cartl_level_code" gorm:"column:cart_lvl_cd"`                   // 카르텔레벨코드
	NtryApvYn        string          `json:"entry_approval_fg" gorm:"column:ntry_apv_yn"`                  // 가입승인여부
	NftCrdRegId      string          `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`                 // NFT카드등록ID
	CartOpenReqRegId string          `json:"cartl_open_request_reg_id" gorm:"column:cart_open_req_reg_id"` //카르텔개설요청등록ID
	SscrpPlanCommRt  decimal.Decimal `json:"subscrp_plan_commis_rate" gorm:"column:sscrp_plan_comm_rt"`    //구독플랜수수료율
	PintWdrwCommRt   decimal.Decimal `json:"point_withdrawal_commis_rate" gorm:"column:pint_wdrw_comm_rt"` //포인트출금수수료율
	Regdt            time.Time       `json:"registdate" gorm:"column:regdt"`                               // 등록일
	Regr             string          `json:"regusr" gorm:"column:regr"`                                    // 등록자
	Moddt            sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                  // 수정일
	Modifr           sql.NullString  `json:"modusr" gorm:"column:modifr"`                                  // 수정자
}

// TableName : cart
func (Cart) TableName() string {
	return "cart"
}

func (c *Cart) InitCart() {
	c.CartRegId = ""
	c.CartNo = ""
	c.CartNm = ""
	c.CartStCd = ""
	c.CartCredt = time.Time{}
	c.CurMmbCnt = int64(0)
	c.CartDestn = ""
	c.CncrnSphrCd = ""
	c.CartLvlCd = ""
	c.NtryApvYn = ""
	c.NftCrdRegId = ""
	c.Regdt = time.Time{}
	c.Regr = ""
	c.Moddt = sql.NullTime{}
	c.Modifr = sql.NullString{}
}

// CartImg : 카르텔이미지
type CartImg struct {
	CartRegId    string         `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`     // 카르텔등록ID
	ImgResolCd   string         `json:"img_resolu_code" gorm:"primary_key; column:img_resol_cd"` // 이미지해상도코드
	ImgPhycPath  string         `json:"img_physl_path" gorm:"column:img_phyc_path"`              // 이미지물리경로
	ImgLogicPath string         `json:"img_logic_path" gorm:"column:img_logic_path"`             // 이미지논리경로
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                          // 등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                               // 등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                             // 수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                             // 수정자
}

// TableName : cart_img
func (CartImg) TableName() string {
	return "cart_img"
}

// CartBrd : 카르텔게시판
type CartBrd struct {
	CartBrdRegId     string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` // 카르텔게시판등록ID
	CartRegId        string `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                        // 카르텔등록ID
	BrdTypCd         string `json:"board_type_code" gorm:"column:brd_typ_cd"`                      // 게시판유형코드
	BrdNo            string `json:"board_number" gorm:"column:brd_no"`                             // 게시판번호
	BrdNm            string `json:"board_name" gorm:"column:brd_nm"`                               // 게시판명
	BrdStCd          string `json:"board_state_code" gorm:"column:brd_st_cd"`                      // 게시판상태코드
	ApndImgFileCnt   int64  `json:"appendix_img_file_count" gorm:"column:apnd_img_file_cnt"`       // 첨부이미지파일수
	ApndVideoFileCnt int64  `json:"appendix_video_file_count" gorm:"column:apnd_video_file_cnt"`   // 첨부동영상파일수
	SrtSeq           int64  `json:"sort_seqen" gorm:"column:srt_seq"`                              // 정렬순서
	RlseYn           string `json:"release_fg" gorm:"column:rlse_yn"`                              // 공개여부
	AutoRegYn        string `json:"automation_reg_fg" gorm:"column:auto_reg_yn"`                   // 자동등록여부
}

// TableName : cart_brd
func (CartBrd) TableName() string {
	return "cart_brd"
}
func (cb CartBrd) InitCartBrd() {
	cb.CartBrdRegId = ""
	cb.CartRegId = ""
	cb.BrdTypCd = ""
	cb.BrdNo = ""
	cb.BrdNm = ""
	cb.BrdStCd = ""
	cb.ApndImgFileCnt = int64(0)
	cb.ApndVideoFileCnt = int64(0)
	cb.SrtSeq = int64(0)
	cb.RlseYn = ""
	cb.AutoRegYn = ""
}

// CartAuthInfo : 카르텔권한정보
type CartAuthInfo struct {
	MmbRegId      string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID
	CartRegId     string         `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"` // 카르텔등록ID
	AllAuthYn     string         `json:"all_authority_fg" gorm:"column:all_auth_yn"`          // 전체권한여부
	UndbosMgntYn  string         `json:"undrbos_mangement_fg" gorm:"column:undbos_mgnt_yn"`   // 언더보스관리여부
	MmbMgntYn     string         `json:"member_mangement_fg" gorm:"column:mmb_mgnt_yn"`       // 회원관리여부
	NotiMttrRegYn string         `json:"notice_mttrs_reg_fg" gorm:"column:noti_mttr_reg_yn"`  // 공지사항등록여부
	BrdCreYn      string         `json:"board_creation_fg" gorm:"column:brd_cre_yn"`          // 게시판생성여부
	Regdt         time.Time      `json:"registdate" gorm:"column:regdt"`                      // 등록일
	Regr          string         `json:"regusr" gorm:"column:regr"`                           // 등록자
	Moddt         sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         // 수정일
	Modifr        sql.NullString `json:"modusr" gorm:"column:modifr"`                         // 수정자
}

// TableName : cart_auth_info
func (CartAuthInfo) TableName() string {
	return "cart_auth_info"
}

// CartBrdAuth : 카르텔게시판권한
type CartBrdAuth struct {
	CartBrdRegId string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"`      // 카르텔게시판등록ID
	CartMmbGrdCd string `json:"cartl_member_grade_code" gorm:"primary_key; column:cart_mmb_grd_cd"` // 카르텔회원등급코드
	Reg          string `json:"reg" gorm:"column:reg"`                                              // 등록
	Inq          string `json:"inquiry" gorm:"column:inq"`                                          // 조회
	Chg          string `json:"change" gorm:"column:chg"`                                           // 수정
	Del          string `json:"delete" gorm:"column:del"`                                           // 삭제
	Mvg          string `json:"moving" gorm:"column:mvg"`                                           // 이동
	AdmnAuthYn   string `json:"admin_authority_fg" gorm:"column:admn_auth_yn"`                      // 관리자권한여부
}

// InitCartBrdAuth : CartBrdAuth{} 초기화
func (cba *CartBrdAuth) InitCartBrdAuth() {
	cba.CartBrdRegId = ""
	cba.CartMmbGrdCd = ""
	cba.Reg = ""
	cba.Inq = ""
	cba.Chg = ""
	cba.Del = ""
	cba.Mvg = ""
	cba.AdmnAuthYn = ""
}

// TableName : cart_brd_auth
func (CartBrdAuth) TableName() string {
	return "cart_brd_auth"
}

// CartPost : 카르텔게시물
type CartPost struct {
	CartPostRegId     string          `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` // 카르텔게시물등록ID
	CartBrdRegId      string          `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` // 카르텔게시판등록ID
	PrtsCartPostRegId string          `json:"parents_cartl_post_reg_id" gorm:"column:prts_cart_post_reg_id"` // 부모카르텔게시물등록ID
	PostLvl           int64           `json:"post_level" gorm:"column:post_lvl"`                             // 게시물레벨
	MmbRegId          string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                        // 회원등록ID
	BltnNo            string          `json:"bulletin_number" gorm:"column:bltn_no"`                         // 게시번호
	Title             *sql.NullString `json:"title" gorm:"column:title"`                                     // 제목
	Ctt               string          `json:"contents" gorm:"column:ctt"`                                    // 내용
	PostStCd          string          `json:"post_state_code" gorm:"column:post_st_cd"`                      // 게시물상태코드
	FileApndYn        string          `json:"file_appendix_fg" gorm:"column:file_apnd_yn"`                   // 파일첨부여부
	VotYn             string          `json:"vote_fg" gorm:"column:vot_yn"`                                  // 투표여부
	FileTotCnt        int64           `json:"file_tot_count" gorm:"column:file_tot_cnt"`                     // 파일총수
	ComentTotCnt      int64           `json:"comment_tot_count" gorm:"column:coment_tot_cnt"`                // 댓글총수
	ComentWrtgYn      string          `json:"comment_writing_fg" gorm:"column:coment_wrtg_yn"`               // 댓글작성여부
	Regdt             time.Time       `json:"registdate" gorm:"column:regdt"`                                // 등록일
	Regr              string          `json:"regusr" gorm:"column:regr"`                                     // 등록자
	Moddt             sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                   // 수정일
	Modifr            sql.NullString  `json:"modusr" gorm:"column:modifr"`                                   // 수정자
}

// InitCartPost : CartPost{} 초기화
func (cp *CartPost) InitCartPost() {
	cp.CartPostRegId = ""        // 카르텔게시물등록ID
	cp.CartBrdRegId = ""         // 카르텔게시판등록ID
	cp.PrtsCartPostRegId = ""    // 부모카르텔게시물등록ID
	cp.PostLvl = int64(0)        // 게시물레벨
	cp.MmbRegId = ""             // 회원등록ID
	cp.BltnNo = ""               // 게시번호
	cp.Title = &sql.NullString{} // 제목
	cp.Ctt = ""                  // 내용
	cp.PostStCd = ""             // 게시물상태코드
	cp.FileApndYn = ""           // 파일첨부여부
	cp.VotYn = ""                // 투표여부
	cp.FileTotCnt = int64(0)     // 파일총수
	cp.ComentTotCnt = int64(0)   // 댓글총수
	cp.ComentWrtgYn = ""         // 댓글작성여부
	cp.Regdt = time.Time{}       // 등록일
	cp.Regr = ""                 // 등록자
	cp.Moddt = sql.NullTime{}    // 수정일
	cp.Modifr = sql.NullString{} // 수정자
}

// TableName : cart_post
func (CartPost) TableName() string {
	return "cart_post"
}

// PostVot : 게시물투표
type PostVot struct {
	PostVotRegId  string `json:"post_vote_reg_id" gorm:"primary_key; column:post_vot_reg_id"` // 게시물투표등록ID
	CartPostRegId string `json:"cartl_post_reg_id" gorm:"column:cart_post_reg_id"`            // 카르텔게시물등록ID4
	PostVotNo     string `json:"post_vote_number" gorm:"primary_key; column:post_vot_no"`     // 게시물투표번호
	VotTitle      string `json:"vote_title" gorm:"column:vot_title"`                          // 투표제목
	// VotStrdt      time.Time      `json:"vote_startdt" gorm:"column:vot_strdt"`                        //투표시작일
	VotEnddt time.Time      `json:"vote_enddate" gorm:"column:vot_enddt"`    // 투표종료일
	VotTypCd string         `json:"vote_type_code" gorm:"column:vot_typ_cd"` // 투표유형코드
	VotStCd  string         `json:"vote_state_code" gorm:"column:vot_st_cd"` // 투표상태코드
	Regdt    time.Time      `json:"registdate" gorm:"column:regdt"`          // 등록일
	Regr     string         `json:"regusr" gorm:"column:regr"`               // 등록자
	Moddt    sql.NullTime   `json:"moddate" gorm:"column:moddt"`             // 수정일
	Modifr   sql.NullString `json:"modusr" gorm:"column:modifr"`             // 수정자
}

// TableName : post_vot
func (PostVot) TableName() string {
	return "post_vot"
}

// PostVotItem : 게시물투표항목
type PostVotItem struct {
	VotItemRegId string       `json:"vote_item_reg_id" gorm:"primary_key; column:vot_item_reg_id"` // 투표항목등록ID
	PostVotRegId string       `json:"post_vote_reg_id" gorm:"column:post_vot_reg_id"`              // 게시물투표등록ID
	VotItemNo    string       `json:"vote_item_number" gorm:"column:vot_item_no"`                  // 투표항목번호
	ItemNm       string       `json:"item_name" gorm:"column:item_nm"`                             // 항목명
	SrtSeq       int64        `json:"sort_seqen" gorm:"column:srt_seq"`                            // 정렬순서
	VotCnt       int64        `json:"vote_count" gorm:"column:vot_cnt"`                            // 투표수
	Regdt        time.Time    `json:"registdate" gorm:"column:regdt"`                              // 등록일
	Moddt        sql.NullTime `json:"moddate" gorm:"column:moddt"`                                 // 수정일
}

// InitPostVotItem : PostVotItem 초기화
func (pvi *PostVotItem) InitPostVotItem() {
	pvi.VotItemRegId = ""
	pvi.PostVotRegId = ""
	pvi.VotItemNo = ""
	pvi.ItemNm = ""
	pvi.SrtSeq = int64(0)
	pvi.VotCnt = int64(0)
	pvi.Regdt = time.Time{}
}

// TableName : post_vot_item
func (PostVotItem) TableName() string {
	return "post_vot_item"
}

// PostVotItemFile : 게시물투표항목파일
type PostVotItemFile struct {
	VotItemRegId  string    `json:"vote_item_reg_id" gorm:"primary_key; column:vot_item_reg_id"` // 투표항목등록ID
	RegSeq        int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                  // 등록SEQ
	ApndFileDvCd  string    `json:"appendix_file_div_code" gorm:"column:apnd_file_dv_cd"`        // 첨부파일구분코드
	FilePhycPath  string    `json:"file_physl_path" gorm:"column:file_phyc_path"`                // 파일물리경로
	FileLogicPath string    `json:"file_logic_path" gorm:"column:file_logic_path"`               // 파일논리경로
	FileNm        string    `json:"file_name" gorm:"column:file_nm"`                             // 파일명
	FileSz        int64     `json:"file_size" gorm:"column:file_sz"`                             // 파일크기
	Regdt         time.Time `json:"registdate" gorm:"column:regdt"`                              // 등록일
	Regr          string    `json:"regusr" gorm:"column:regr"`                                   // 등록자
}

// InitPostVotItemFile : PostVotItemFile 초기화
func (pvif *PostVotItemFile) InitPostVotItemFile() {
	pvif.VotItemRegId = ""
	pvif.RegSeq = int64(0)
	pvif.ApndFileDvCd = ""
	pvif.FilePhycPath = ""
	pvif.FileLogicPath = ""
	pvif.FileNm = ""
	pvif.FileSz = int64(0)
	pvif.Regdt = time.Time{}
	pvif.Regr = ""
}

// TableName : post_vot_item_file
func (PostVotItemFile) TableName() string {
	return "post_vot_item_file"
}

// PostFile : 게시물파일
type PostFile struct {
	CartPostRegId string    `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` // 카르텔게시물등록ID
	RegSeq        int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                    // 등록SEQ
	ApndFileDvCd  string    `json:"appendix_file_div_code" gorm:"column:apnd_file_dv_cd"`          // 첨부파일구분코드
	FilePhycPath  string    `json:"file_physl_path" gorm:"column:file_phyc_path"`                  // 파일물리경로
	FileLogicPath string    `json:"file_logic_path" gorm:"column:file_logic_path"`                 // 파일논리경로
	FileNm        string    `json:"file_name" gorm:"column:file_nm"`                               // 파일명
	FileSz        int64     `json:"file_size" gorm:"column:file_sz"`                               // 파일크기
	Regdt         time.Time `json:"registdate" gorm:"column:regdt"`                                // 등록일
	Regr          string    `json:"regusr" gorm:"column:regr"`                                     // 등록자
}

// InitPostFile : PostFile{} 초기화
func (pf *PostFile) InitPostFile() {
	pf.CartPostRegId = ""
	pf.RegSeq = 0
	pf.ApndFileDvCd = ""
	pf.FilePhycPath = ""
	pf.FileLogicPath = ""
	pf.FileNm = ""
	pf.FileSz = int64(0)
	pf.Regdt = time.Time{}
	pf.Regr = ""
}

// TableName : post_file
func (PostFile) TableName() string {
	return "post_file"
}

// PostComent : 게시물댓글
type PostComent struct {
	ComentRegId     string       `json:"comment_reg_id" gorm:"primary_key; column:coment_reg_id"` // 댓글등록ID
	ComentNo        string       `json:"comment_number" gorm:"primary_key; column:coment_no"`     // 댓글번호
	PrtsComentRegId string       `json:"parents_comment_reg_id" gorm:"column:prts_coment_reg_id"` // 상위댓글등록ID
	CartPostRegId   string       `json:"cartl_post_reg_id" gorm:"column:cart_post_reg_id"`        // 카르텔게시물등록ID
	ComentLvl       int          `json:"comment_level" gorm:"column:coment_lvl"`                  // 댓글레벨
	MmbRegId        string       `json:"member_reg_id" gorm:"column:mmb_reg_id"`                  // 회원등록ID
	Coment          string       `json:"comment" gorm:"column:coment"`                            // 댓글
	ComentImgUrl    string       `json:"comment_img_url" gorm:"column:coment_img_url"`            // 댓글이미지URL
	DelYn           string       `json:"delete_fg" gorm:"column:del_yn"`                          // 삭제여부
	Regdt           time.Time    `json:"registdate" gorm:"column:regdt"`                          // 등록일
	Moddt           sql.NullTime `json:"moddate" gorm:"column:moddt"`                             // 수정일
}

func (pc *PostComent) InitPostComment() {
	pc.ComentRegId = ""
	pc.ComentNo = ""
	pc.PrtsComentRegId = ""
	pc.CartPostRegId = ""
	pc.ComentLvl = -1
	pc.MmbRegId = ""
	pc.Coment = ""
	pc.ComentImgUrl = ""
	pc.DelYn = ""
	pc.Regdt = time.Now()
	pc.Moddt = sql.NullTime{}
}

// TableName : post_coment
func (PostComent) TableName() string {
	return "post_coment"
}

// CartMmbGrdInfo : 카르텔회원등급정보
type CartMmbGrdInfo struct {
	CartMmbGrdCd      string         `json:"cartl_member_grade_code" gorm:"primary_key; column:cart_mmb_grd_cd"`  // 카르텔회원등급코드
	GrdNm             string         `json:"grade_name" gorm:"column:grd_nm"`                                     // 등급명
	UseYn             string         `json:"use_fg" gorm:"column:use_yn"`                                         // 사용여부
	SrtSeq            int64          `json:"sort_seqen" gorm:"column:srt_seq"`                                    // 정렬순서
	UninCrdHoldStrCnt int64          `json:"union_card_holding_start_count" gorm:"column:unin_crd_hold_str_cnt"`  // 유니온카드보유시작수
	UninCrdHoldEndCnt int64          `json:"union_card_holding_end_count" gorm:"column:unin_crd_hold_end_cnt"`    // 유니온카드보유종료수
	ACrdHoldStrCnt    int64          `json:"a_card_holding_start_count" gorm:"column:a_crd_hold_str_cnt"`         // A카드보유시작수
	ACrdHoldEndCnt    int64          `json:"a_card_holding_end_count" gorm:"column:a_crd_hold_end_cnt"`           // A카드보유종료수
	GenCrdHoldStrCnt  int64          `json:"general_card_holding_start_count" gorm:"column:gen_crd_hold_str_cnt"` // 일반카드보유시작수
	GenCrdHoldEndCnt  int64          `json:"general_card_holding_end_count" gorm:"column:gen_crd_hold_end_cnt"`   // 일반카드보유종료수
	Regdt             string         `json:"registdate" gorm:"column:regdt"`                                      // 등록일
	Regr              string         `json:"regusr" gorm:"column:regr"`                                           // 등록자
	Moddt             sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                         // 수정일
	Modifr            sql.NullString `json:"modusr" gorm:"column:modifr"`                                         // 수정자
}

// TableName : cart_mmb_grd_info
func (CartMmbGrdInfo) TableName() string {
	return "cart_mmb_grd_info"
}

// CartBaseBrdAuthSettp : 카르텔기본게시판권한설정
type CartBaseBrdAuthSettp struct {
	BrdTypCd     string `json:"board_type_code" gorm:"primary_key; column:brd_typ_cd"` // 게시판유형코드
	CartMmbGrdCd string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` // 카르텔회원등급코드
	Reg          string `json:"reg" gorm:"column:reg"`                                 // 등록
	Inq          string `json:"inquiry" gorm:"column:inq"`                             // 조회
	Chg          string `json:"change" gorm:"column:chg"`                              // 수정
	Del          string `json:"delete" gorm:"column:del"`                              // 삭제
	Mvg          string `json:"moving" gorm:"column:mvg"`                              // 이동
	AdmnAuthYn   string `json:"admin_authority_fg" gorm:"column:admn_auth_yn"`         // 관리자권한여부
}

// TableName : cart_base_brd_auth_settp
func (CartBaseBrdAuthSettp) TableName() string {
	return "cart_base_brd_auth_settp"
}

// CartBaseBrd : 카르텔기본게시판
type CartBaseBrd struct {
	BrdNm            string       `json:"board_name" gorm:"primary_key; column:brd_nm"`                // 게시판명
	ApndImgFileCnt   int64        `json:"appendix_img_file_count" gorm:"column:apnd_img_file_cnt"`     // 첨부이미지파일수
	ApndVideoFileCnt int64        `json:"appendix_video_file_count" gorm:"column:apnd_video_file_cnt"` // 첨부동영상파일수
	SrtSeq           int64        `json:"sort_seqen" gorm:"column:srt_seq"`                            // 정렬순서
	RlseYn           string       `json:"release_fg" gorm:"column:rlse_yn"`                            // 공개여부
	Regdt            time.Time    `json:"registdate" gorm:"column:regdt"`                              // 등록일
	Regr             string       `json:"regusr" gorm:"column:regr"`                                   // 등록자
	Moddt            sql.NullTime `json:"moddate" gorm:"column:moddt"`                                 // 수정일
	Modifr           string       `json:"modusr" gorm:"column:modifr"`                                 // 수정자
}

// TableName : cart_base_brd
func (CartBaseBrd) TableName() string {
	return "cart_base_brd"
}

// MmbPostVot : 회원게시물투표
type MmbPostVot struct {
	MmbRegId     string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID
	CartRegId    string    `json:"cartl_reg_id" gorm:"column:cart_reg_id"`              // 카르텔등록ID
	PostVotRegId string    `json:"post_vote_reg_id" gorm:"column:post_vot_reg_id"`      // 게시물투표등록ID
	MmbVotStCd   string    `json:"member_vote_state_code" gorm:"column:mmb_vot_st_cd"`  // 회원투표상태코드
	Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                      // 등록일
}

// TableName : mmb_post_vot
func (MmbPostVot) TableName() string {
	return "mmb_post_vot"
}

// RcmdCart : 추천 카르텔
type RcmdCart struct {
	CartRegId string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"` // 카르텔등록ID
	SrtSeq    int64  `json:"sort_seqen" gorm:"column:srt_seq"`                    // 정렬순서
}

// TableName : rcmd_cart
func (RcmdCart) TableName() string {
	return "rcmd_cart"
}

// CartNft : 카르텔 nft
type CartNft struct {
	CartNftRegId     string       `json:"cartl_nft_reg_id" gorm:"column:cart_nft_reg_id"`                // 카르텔NFT등록ID
	CartRegId        string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                        // 카르텔등록ID
	CartMingNftRegId string       `json:"cartl_mintg_nft_reg_id" gorm:"column:cart_ming_nft_reg_id"`     // 카르텔민팅NFT등록ID
	CartNftKindRegId string       `json:"cartl_nft_kind_reg_id" gorm:"column:cart_nft_kind_reg_id"`      // 카르텔NFT종류등록ID
	SaleNftCrdRegId  string       `json:"sl_nft_card_reg_id" gorm:"column:sale_nft_crd_reg_id"`          // 판매NFT카드등록ID
	CartNftNo        string       `json:"cartl_nft_number" gorm:"column:cart_nft_no"`                    // 카르텔NFT번호
	CartNftIssNo     string       `json:"cartl_nft_issue_number" gorm:"column:cart_nft_iss_no"`          // 카르텔NFT발행번호
	CartNftIssSeq    int64        `json:"cartl_nft_issue_seq" gorm:"column:cart_nft_iss_seq"`            // 카르텔NFT발행SEQ
	CartNftNm        string       `json:"cartl_nft_name" gorm:"column:cart_nft_nm"`                      // 카르텔NFT명
	CartNftDestn     string       `json:"cartl_nft_desctn" gorm:"column:cart_nft_destn"`                 // 카르텔NFT설명
	CartNftStCd      string       `json:"cartl_nft_state_code" gorm:"column:cart_nft_st_cd"`             // 카르텔NFT상태코드
	BizWltRegId      string       `json:"biz_wallet_reg_id" gorm:"column:biz_wlt_reg_id"`                // 업무지갑등록ID
	BlkchnDvCd       string       `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                // 블록체인구분코드
	SmctrtRegId      string       `json:"smartcontract_reg_id" gorm:"column:smctrt_reg_id"`              // 스마트컨트랙트등록ID
	TrsnId           string       `json:"transaction_id" gorm:"column:trsn_id"`                          // 트랜잭션ID
	NftTknId         int64        `json:"nft_token_id" gorm:"column:nft_tkn_id"`                         // NFT토큰ID
	CurOwnrMmbRegId  string       `json:"current_owner_member_reg_id" gorm:"column:cur_ownr_mmb_reg_id"` // 현재소유자회원등록ID
	CmbnRcgnValue    string       `json:"combination_recognition_value" gorm:"column:cmbn_rcgn_value"`   // 조합식별값
	Regdt            time.Time    `json:"registdate" gorm:"column:regdt"`                                // 등록일
	Regr             string       `json:"regusr" gorm:"column:regr"`                                     // 등록자
	Moddt            sql.NullTime `json:"moddate" gorm:"column:moddt"`                                   // 수정일
	Modifr           string       `json:"modusr" gorm:"column:modifr"`                                   // 수정자
	LrgqRegSeq       int64        `json:"lagq_reg_seq" gorm:"column:lrgq_reg_seq"`                       // 대량등록SEQ
	DupCunt          int64        `json:"duplicate_count" gorm:"column:dup_cunt"`                        // 중복개수
}

// TableName : cart_nft
func (CartNft) TableName() string {
	return "cart_nft"
}

// CartNftCtgr : 카르텔 NFT 카테고리
type CartNftCtgr struct {
	CartNftCtgrRegId     string `json:"cartl_nft_catgy_reg_id" gorm:"column:cart_nft_ctgr_reg_id"`              // 카르텔nft카테고리등록id
	CartRegId            string `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                 // 카르텔등록ID
	PrtsCartNftCtgrRegId string `json:"parents_cartl_nft_catgy_reg_id" gorm:"column:prts_cart_nft_ctgr_reg_id"` // 부모카르텔nft카테고리등록id
	NftCtgrNo            string `json:"nft_catgy_number" gorm:"column:nft_ctgr_no"`                             // nft카테고리번호
	NftCtgrNm            string `json:"nft_catgy_name" gorm:"column:nft_ctgr_nm"`                               // nft카테고리명
	UseYn                string `json:"use_fg" gorm:"column:use_yn"`                                            // 사용여부
	RefnValue            string `json:"reference_value" gorm:"column:refn_value"`                               // 참조값
}

// TableName : cart_nft_ctgr
func (CartNftCtgr) TableName() string {
	return "cart_nft_ctgr"
}

// CartNftCtgrImgFile : 카르텔 NFT 카테고리 이미지 파일
type CartNftCtgrImgFile struct {
	ImgResolCd       string       `json:"img_resolu_code" gorm:"column:img_resol_cd"`                // 이미지해상도코드
	CartNftCtgrRegId string       `json:"cartl_nft_catgy_reg_id" gorm:"column:cart_nft_ctgr_reg_id"` // 카르텔nft카테고리등록id
	FilePhycPath     string       `json:"file_physl_path" gorm:"column:file_phyc_path"`              // 파일물리경로
	FileLogicPath    string       `json:"file_logic_path" gorm:"column:file_logic_path"`             // 파일논리경로
	Regdt            time.Time    `json:"registdate" gorm:"column:regdt"`                            // 등록일
	Regr             string       `json:"regusr" gorm:"column:regr"`                                 // 등록자
	Moddt            sql.NullTime `json:"moddate" gorm:"column:moddt"`                               // 수정일
	Modifr           string       `json:"modusr" gorm:"column:modifr"`                               // 수정자
}

// TableName : cart_nft_ctgr_img_file
func (CartNftCtgrImgFile) TableName() string {
	return "cart_nft_ctgr_img_file"
}

// CartNftCtgrMapp : 카르텔 NFT 카테고리 맵핑
type CartNftCtgrMapp struct {
	CartNftRegId     string    `json:"cartl_nft_reg_id" gorm:"column:cart_nft_reg_id"`            // 카르텔nft등록id
	CartNftCtgrRegId string    `json:"cartl_nft_catgy_reg_id" gorm:"column:cart_nft_ctgr_reg_id"` // 카르텔nft카테고리등록id
	Regdt            time.Time `json:"registdate" gorm:"column:regdt"`                            // 등록일
	Regr             string    `json:"regusr" gorm:"column:regr"`                                 // 등록자                            //수정자
}

// TableName : cart_nft_ctgr_mapp
func (CartNftCtgrMapp) TableName() string {
	return "cart_nft_ctgr_mapp"
}

// CartNftImg : 카르텔 NFT 이미지
type CartNftImg struct {
	CartNftRegId  string       `json:"cartl_nft_reg_id" gorm:"primary_key; column:cart_nft_reg_id"` // 카르텔nft등록ID
	ImgResolCd    string       `json:"img_resolu_code" gorm:"column:img_resol_cd"`                  // 이미지해상도코드
	FilePhycPath  string       `json:"file_physl_path" gorm:"column:file_phyc_path"`                // 파일물리경로
	FileLogicPath string       `json:"file_logic_path" gorm:"column:file_logic_path"`               // 파일논리경로
	Regdt         time.Time    `json:"registdate" gorm:"column:regdt"`                              // 등록일
	Regr          string       `json:"regusr" gorm:"column:regr"`                                   // 등록자
	Moddt         sql.NullTime `json:"moddate" gorm:"column:moddt"`                                 // 수정일
	Modifr        string       `json:"modusr" gorm:"column:modifr"`                                 // 수정자
}

// TableName : cart_nft_img
func (CartNftImg) TableName() string {
	return "cart_nft_img"
}

// CartNftKind : 카르텔 NFT 종류
type CartNftKind struct {
	CartNftKindRegId string       `json:"cartl_nft_kind_reg_id" gorm:"column:cart_nft_kind_reg_id"` // 카르텔nft종류등록ID
	CartRegId        string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                   // 카르텔등록ID
	NftKindNm        string       `json:"nft_kind_name" gorm:"column:nft_kind_nm"`                  // nft종류명
	UseYn            string       `json:"use_fg" gorm:"column:use_yn"`                              // 사용여부
	NftKindNo        string       `json:"nft_kind_number" gorm:"column:nft_kind_no"`                // nft종류번호
	Regdt            time.Time    `json:"registdate" gorm:"column:regdt"`                           // 등록일
	Regr             string       `json:"regusr" gorm:"column:regr"`                                // 등록자
	Moddt            sql.NullTime `json:"moddate" gorm:"column:moddt"`                              // 수정일
	Modifr           string       `json:"modusr" gorm:"column:modifr"`                              // 수정자
}

// TableName : cart_nft_kind
func (CartNftKind) TableName() string {
	return "cart_nft_kind"
}

// CartNftKindImgFile : 카르텔 NFT 종류 이미지 파일
type CartNftKindImgFile struct {
	ImgResolCd       string       `json:"img_resolu_code" gorm:"column:img_resol_cd"`               // 이미지해상도코드
	CartNftKindRegId string       `json:"cartl_nft_kind_reg_id" gorm:"column:cart_nft_kind_reg_id"` // 카르텔nft종류등록id
	FilePhycPath     string       `json:"file_physl_path" gorm:"column:file_phyc_path"`             // 파일물리경로
	FileLogicPath    string       `json:"file_logic_path" gorm:"column:file_logic_path"`            // 파일논리경로
	Regdt            time.Time    `json:"registdate" gorm:"column:regdt"`                           // 등록일
	Regr             string       `json:"regusr" gorm:"column:regr"`                                // 등록자
	Moddt            sql.NullTime `json:"moddate" gorm:"column:moddt"`                              // 수정일
	Modifr           string       `json:"modusr" gorm:"column:modifr"`                              // 수정자
}

// TableName : cart_nft_kind_img_file
func (CartNftKindImgFile) TableName() string {
	return "cart_nft_kind_img_file"
}

// CartNftTrscInfo : 카르텔 NFT 거래 정보
type CartNftTrscInfo struct {
	CartNftTrscRegId     string          `json:"cartl_nft_transaction_reg_id" gorm:"primary_key; column:cart_nft_trsc_reg_id"` // 카르텔nft거래등록id
	CartNftRegId         string          `json:"cartl_nft_reg_id" gorm:"column:cart_nft_reg_id"`                               // 카르텔nft등록id
	InoutDvCd            string          `json:"insouts_div_code" gorm:"column:inout_dv_cd"`                                   // 내외부구분코드
	TrscDvCd             string          `json:"transaction_div_code" gorm:"column:trsc_dv_cd"`                                // 거래구분코드
	TnsfMmbRegId         string          `json:"transfer_member_reg_id" gorm:"column:tnsf_mmb_reg_id"`                         // 양도회원등록id
	TnsfWltAddr          string          `json:"transfer_wallet_address" gorm:"column:tnsf_wlt_addr"`                          // 양도지갑주소
	UdtkMmbRegId         string          `json:"undertake_member_reg_id" gorm:"column:udtk_mmb_reg_id"`                        // 양수회원등록id
	UdtkWltAddr          string          `json:"undertake_wallet_address" gorm:"column:udtk_wlt_addr"`                         // 양수지갑주소
	Trddy                time.Time       `json:"trdigday" gorm:"column:trddy"`                                                 // 거래일
	TrscCpldt            sql.NullTime    `json:"transaction_compdt" gorm:"column:trsc_cpldt"`                                  // 거래완료일
	NftTrscStCd          string          `json:"nft_transaction_state_code" gorm:"column:nft_trsc_st_cd"`                      // nft거래상태코드
	TrscBlkchnDvCd       string          `json:"transaction_blockchain_div_code" gorm:"column:trsc_blkchn_dv_cd"`              // 거래블록체인구분코드
	TrscCoinTknCd        string          `json:"transaction_coin_token_code" gorm:"column:trsc_coin_tkn_cd"`                   // 거래코인토큰코드
	TrscCoinQnt          decimal.Decimal `json:"transaction_coin_quantity" gorm:"column:trsc_coin_qnt"`                        // 거래코인수량
	TrscCommCoinQnt      decimal.Decimal `json:"transaction_commis_coin_quantity" gorm:"column:trsc_comm_coin_qnt"`            // 거래수수료코인수량
	TrscAmt              int64           `json:"transaction_amount" gorm:"column:trsc_amt"`                                    // 거래금액
	NftTknId             int64           `json:"nft_token_id" gorm:"column:nft_tkn_id"`                                        // nft토큰id
	PchTrsnId            string          `json:"purchase_transaction_id" gorm:"column:pch_trsn_id"`                            // 구매트랜잭션id
	NftPmtTypCd          string          `json:"nft_payment_type_code" gorm:"column:nft_pmt_typ_cd"`                           // NFT결제유형코드
	PmtMetdRegId         string          `json:"payment_mthd_reg_id" gorm:"column:pmt_metd_reg_id"`                            // 결제수단등록ID
	NftTrscNo            string          `json:"nft_transaction_number" gorm:"column:nft_trsc_no"`                             // NFT거래번호
	LegtPmtApvNo         string          `json:"leglter_payment_approval_number" gorm:"column:legt_pmt_apv_no"`                // 법정화폐결제승인번호
	ItlmMmsCnt           int64           `json:"installment_months_count" gorm:"column:itlm_mms_cnt"`                          // 할부개월수
	CartNftSaleRegId     string          `json:"cartl_nft_sl_reg_id" gorm:"column:cart_nft_sale_reg_id"`                       // 카르텔NFT판매등록ID
	LegtTrsnNo           string          `json:"leglter_transaction_number" gorm:"column:legt_trsn_no"`                        // 법정화폐트랜잭션번호
	PgTrscNo             string          `json:"pg_transaction_number" gorm:"column:pg_trsc_no"`                               // PG거래번호
	PgOrdrNo             string          `json:"pg_order_number" gorm:"column:pg_ordr_no"`                                     // PG주문번호
	PlfrmTrmsComm        decimal.Decimal `json:"platform_tranmsn_commis" gorm:"column:plfrm_trms_comm"`                        // 플랫폼전송수수료
	Cancldt              sql.NullTime    `json:"canceldate" gorm:"column:cancldt"`                                             //취소일
	LegtCanTrsnNo        string          `json:"leglter_ccl_transaction_number" gorm:"column:legt_can_trsn_no"`                //법정화폐취소트랜잭션번호
	PrtsCartNftTrscRegId string          `json:"parents_cartl_nft_transaction_reg_id" gorm:"column:prts_cart_nft_trsc_reg_id"` //부모카르텔NFT거래등록ID
}

// TableName : cart_nft_trsc_info
func (CartNftTrscInfo) TableName() string {
	return "cart_nft_trsc_info"
}

// MmbPostComentDclProc : 회원 게시물 댓글 신고 처리
type MmbPostComentDclProc struct {
	ComentRegId     string    `json:"comment_reg_id" gorm:"column:coment_reg_id"`                        // 댓글등록ID
	MmbRegId        string    `json:"member_reg_id" gorm:"column:mmb_reg_id"`                            // 회원등록ID
	RegSeq          int64     `json:"reg_seqen" gorm:"column:reg_seq"`                                   // 등록순서
	ProcCtt         string    `json:"process_contents" gorm:"column:proc_ctt"`                           // 처리내용
	ComentDclProcCd string    `json:"comment_declaration_process_code" gorm:"column:coment_dcl_proc_cd"` // 댓글신고처리코드
	ProcDay         time.Time `json:"process_day" gorm:"column:proc_day"`                                // 처리일
	Dspsr           string    `json:"disposer" gorm:"column:dspsr"`                                      // 처리자
}

// TableName : MmbPostComentDclProc
func (MmbPostComentDclProc) TableName() string {
	return "mmb_post_coment_dcl_proc"
}

// CartBaseBrdAuthSettpInfo : 카르텔기본게시판권한설정정보
type CartBaseBrdAuthSettpInfo struct {
	BrdTypCd    string       `json:"board_type_code" gorm:"primary_key; column:brd_typ_cd"` // 게시판유형코드
	RegSeq      string       `json:"reg_seq" gorm:"primary_key; column:reg_seq"`            // 등록SEQ
	CartMmbDvCd string       `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`    // 카르텔회원구분코드
	Reg         string       `json:"reg" gorm:"column:reg"`                                 // 등록
	Inq         string       `json:"inquiry" gorm:"column:inq"`                             // 조회
	Chg         string       `json:"change" gorm:"column:chg"`                              // 수정
	Del         string       `json:"delete" gorm:"column:del"`                              // 삭제
	Mvg         string       `json:"moving" gorm:"column:mvg"`                              // 이동
	AdmnAuthYn  string       `json:"admin_authority_fg" gorm:"column:admn_auth_yn"`         // 관리자권한여부
	Regdt       time.Time    `json:"registdate" gorm:"column:regdt"`                        // 등록일
	Regr        string       `json:"regusr" gorm:"column:regr"`                             // 등록자
	Moddt       sql.NullTime `json:"moddate" gorm:"column:moddt"`                           // 수정일
	Modifr      string       `json:"modusr" gorm:"column:modifr"`                           // 수정자
}

// TableName : cart_base_brd_auth_settp_info
func (CartBaseBrdAuthSettpInfo) TableName() string {
	return "cart_base_brd_auth_settp_info"
}

// CartBaseMmbDvInfo : 카르텔기본회원구분정보
type CartBaseMmbDvInfo struct {
	CartMmbDvCd  string       `json:"cartl_member_div_code" gorm:"primary_key; column:cart_mmb_dv_cd"`    // 카르텔회원구분코드
	CartMmbGrdNm string       `json:"cartl_member_grade_name" gorm:"primary_key; column:cart_mmb_grd_nm"` // 카르텔회원등급명
	AuthSeq      int64        `json:"authority_seqen" gorm:"column:auth_seq"`                             // 권한순서
	Regdt        time.Time    `json:"registdate" gorm:"column:regdt"`                                     // 등록일
	Regr         string       `json:"regusr" gorm:"column:regr"`                                          // 등록자
	Moddt        sql.NullTime `json:"moddate" gorm:"column:moddt"`                                        // 수정일
	Modifr       string       `json:"modusr" gorm:"column:modifr"`                                        // 수정자
}

// TableName : cart_base_mmb_dv_info
func (CartBaseMmbDvInfo) TableName() string {
	return "cart_base_mmb_dv_info"
}

// CartBrdAuthInfo : 카르텔게시판권한정보
type CartBrdAuthInfo struct {
	CartBrdRegId    string       `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"`            // 카르텔게시판등록ID
	CartMmbGrdRegId string       `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` // 카르텔회원등급등록ID
	Reg             string       `json:"reg" gorm:"column:reg"`                                                    // 등록
	Inq             string       `json:"inquiry" gorm:"column:inq"`                                                // 조회
	Chg             string       `json:"change" gorm:"column:chg"`                                                 // 수정
	Del             string       `json:"delete" gorm:"column:del"`                                                 // 삭제
	Mvg             string       `json:"moving" gorm:"column:mvg"`                                                 // 이동
	AdmnAuthYn      string       `json:"admin_authority_fg" gorm:"column:admn_auth_yn"`                            // 관리자권한여부
	Regdt           time.Time    `json:"registdate" gorm:"column:regdt"`                                           // 등록일
	Regr            string       `json:"regusr" gorm:"column:regr"`                                                // 등록자
	Moddt           sql.NullTime `json:"moddate" gorm:"column:moddt"`                                              // 수정일
	Modifr          string       `json:"modusr" gorm:"column:modifr"`                                              // 수정자
}

// TableName : cart_brd_auth_info
func (CartBrdAuthInfo) TableName() string {
	return "cart_brd_auth_info"
}

func (i CartBrdAuthInfo) InitCartBrdAuthInfo() {
	i.CartBrdRegId = ""
	i.CartMmbGrdRegId = ""
	i.Reg = ""
	i.Inq = ""
	i.Chg = ""
	i.Del = ""
	i.Mvg = ""
	i.AdmnAuthYn = ""
	i.Regdt = time.Time{}
	i.Regr = ""
	i.Moddt = sql.NullTime{}
	i.Modifr = ""
}

// CartMmbGrd : 카르텔회원등급
type CartMmbGrd struct {
	CartMmbGrdRegId string       `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` // 카르텔회원등급등록ID
	CartRegId       string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                   // 카르텔등록ID
	CartMmbDvCd     string       `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`                       // 카르텔회원구분코드
	CartMmbGrdNo    string       `json:"cartl_member_grade_number" gorm:"column:cart_mmb_grd_no"`                  // 카르텔회원등급번호
	CartMmbGrdNm    string       `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`                    // 카르텔회원등급명
	UseYn           string       `json:"use_fg" gorm:"column:use_yn"`                                              // 사용여부
	BaseAuthYn      string       `json:"base_authority_fg" gorm:"column:base_auth_yn"`                             // 기본권한여부
	AuthSeq         int64        `json:"authority_seqen" gorm:"column:auth_seq"`                                   // 권한순서
	NftHoldQnt      int64        `json:"nft_holding_quantity" gorm:"column:nft_hold_qnt"`                          // NFT보유수량
	Scor            int64        `json:"score" gorm:"column:scor"`                                                 // 점수
	Regdt           time.Time    `json:"registdate" gorm:"column:regdt"`                                           // 등록일
	Regr            string       `json:"regusr" gorm:"column:regr"`                                                // 등록자
	Moddt           sql.NullTime `json:"moddate" gorm:"column:moddt"`                                              // 수정일
	Modifr          string       `json:"modusr" gorm:"column:modifr"`                                              // 수정자
}

// TableName : cart_mmb_grd
func (CartMmbGrd) TableName() string {
	return "cart_mmb_grd"
}
func (c CartMmbGrd) InitCartMmbGrd() CartMmbGrd {
	c.CartMmbGrdRegId = ""
	c.CartRegId = ""
	c.CartMmbDvCd = ""
	c.CartMmbGrdNo = ""
	c.CartMmbGrdNm = ""
	c.UseYn = ""
	c.BaseAuthYn = ""
	c.AuthSeq = int64(0)
	c.NftHoldQnt = int64(0)
	c.Scor = int64(0)
	c.Regdt = time.Time{}
	c.Regr = ""
	c.Moddt = sql.NullTime{}
	c.Modifr = ""

	return c
}

// MmbNtryCartAdminInfo : 회원가입카르텔운영자정보
type MmbNtryCartAdminInfo struct {
	CartRegId         string       `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`                // 카르텔등록ID
	MmbRegId          string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                // 회원등록ID
	AdminAppottStCd   string       `json:"admin_appoitm_state_code" gorm:"column:admin_appott_st_cd"`          // 운영자임명상태코드
	AdminAuthRegdt    time.Time    `json:"admin_authority_registdate" gorm:"column:admin_auth_regdt"`          // 운영자권한등록일
	AdminAuthDtdissl  time.Time    `json:"admin_authority_datedismsal" gorm:"column:admin_auth_dtdissl"`       // 운영자권한해임일
	CartAllAuthYn     string       `json:"cartl_all_authority_fg" gorm:"column:cart_all_auth_yn"`              // 카르텔전체권한여부
	CartAdminMgntYn   string       `json:"cartl_admin_mangement_fg" gorm:"column:cart_admin_mgnt_yn"`          // 카르텔운영자관리여부
	CartMmbMgntYn     string       `json:"cartl_member_mangement_fg" gorm:"column:cart_mmb_mgnt_yn"`           // 카르텔회원관리여부
	CartNotiMttrRegYn string       `json:"cartl_notice_mttrs_reg_fg" gorm:"column:cart_noti_mttr_reg_yn"`      // 카르텔공지사항등록여부
	CartBrdCreYn      string       `json:"cartl_board_creation_fg" gorm:"column:cart_brd_cre_yn"`              // 카르텔게시판생성여부
	CartMmbGrdMgntYn  string       `json:"cartl_member_grade_mangement_fg" gorm:"column:cart_mmb_grd_mgnt_yn"` // 카르텔회원등급관리여부
	Regdt             time.Time    `json:"registdate" gorm:"column:regdt"`                                     // 등록일
	Regr              string       `json:"regusr" gorm:"column:regr"`                                          // 등록자
	Moddt             sql.NullTime `json:"moddate" gorm:"column:moddt"`                                        // 수정일
	Modifr            string       `json:"modusr" gorm:"column:modifr"`                                        // 수정자
}

// TableName : mmb_ntry_cart_admin_info
func (MmbNtryCartAdminInfo) TableName() string {
	return "mmb_ntry_cart_admin_info"
}

// CartNftGftTrscInfo : 카르텔NFT선물거래정보
type CartNftGftTrscInfo struct {
	CartNftGftTrscRegId string    `json:"cartl_nft_gift_transaction_reg_id" gorm:"column:cart_nft_gft_trsc_reg_id"` // 카르텔NFT선물거래등록ID
	CartNftRegId        string    `json:"cartl_nft_reg_id" gorm:"column:cart_nft_reg_id"`                           // 카르텔NFT등록ID
	CartNftGftTrscNo    string    `json:"cartl_nft_gift_transaction_number" gorm:"column:cart_nft_gft_trsc_no"`     // 카르텔NFT선물거래번호
	TnsfMmbRegId        string    `json:"transfer_member_reg_id" gorm:"column:tnsf_mmb_reg_id"`                     // 양도회원등록ID
	UdtkMmbRegId        string    `json:"undertake_member_reg_id" gorm:"column:udtk_mmb_reg_id"`                    // 양수회원등록ID
	GftTrddy            time.Time `json:"gift_trdigday" gorm:"column:gft_trddy"`                                    // 선물거래일
	GftTrscStCd         string    `json:"gift_transaction_state_code" gorm:"column:gft_trsc_st_cd"`                 // 선물거래일상태코드
	NftTknId            int64     `json:"nft_token_id" gorm:"column:nft_tkn_id"`                                    // NFT토큰ID
}

// TableName : cart_nft_gft_trsc_info
func (CartNftGftTrscInfo) TableName() string {
	return "cart_nft_gft_trsc_info"
}

// CartChat : 카르텔채팅
type CartChat struct {
	CartChatRoomRegId    string         `json:"cartl_chttg_room_reg_id" gorm:"primary_key; column:cart_chat_room_reg_id"`  // 카르텔채팅방등록ID
	CartRegId            string         `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                    // 카르텔등록ID
	CartChatRoomNo       string         `json:"cartl_chttg_room_number" gorm:"column:cart_chat_room_no"`                   // 카르텔채팅방번호
	CartChatRoomNm       string         `json:"cartl_chttg_room_name" gorm:"column:cart_chat_room_nm"`                     // 카르텔채팅방명
	CartChatRoomStCd     string         `json:"cartl_chttg_room_state_code" gorm:"column:cart_chat_room_st_cd"`            // 카르텔채팅방상태코드
	CartChatRoomDvCd     string         `json:"cartl_chttg_room_div_code" gorm:"column:cart_chat_room_dv_cd"`              // 카르텔채팅방구분코드
	CartChatRoomDestn    string         `json:"cartl_chttg_room_desctn" gorm:"column:cart_chat_room_destn"`                // 카르텔채팅방설명
	CartChatRoomRcgnId   string         `json:"cartl_chttg_room_recognition_id" gorm:"column:cart_chat_room_rcgn_id"`      // 카르텔채팅방식별ID
	ChatRoomPrgrMmbRegId string         `json:"chttg_room_progress_member_reg_id" gorm:"column:chat_room_prgr_mmb_reg_id"` // 채팅방진행회원등록ID
	StrmYn               string         `json:"stremg_fg" gorm:"column:strm_yn"`                                           // 스트리밍여부
	SrtSeq               int64          `json:"sort_seqen" gorm:"column:srt_seq"`                                          // 정렬순서
	Regdt                time.Time      `json:"registdate" gorm:"column:regdt"`                                            // 등록일
	Regr                 string         `json:"regusr" gorm:"column:regr"`                                                 // 등록자
	Moddt                sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                               // 수정일
	Modifr               sql.NullString `json:"modusr" gorm:"column:modifr"`                                               // 수정자
}

// TableName : cart_chat
func (CartChat) TableName() string {
	return "cart_chat"
}

// CartChatImg : 카르텔채팅이미지
type CartChatImg struct {
	CartChatRoomRegId string         `json:"cartl_chttg_room_reg_id" gorm:"primary_key; column:cart_chat_room_reg_id"` // 카르텔채팅방등록ID
	ImgResolCd        string         `json:"img_resolu_code" gorm:"primary_key; column:img_resol_cd"`                  // 이미지해상도코드
	ImgPhycPath       string         `json:"img_physl_path" gorm:"column:img_phyc_path"`                               // 이미지물리경로
	ImgLogicPath      string         `json:"img_logic_path" gorm:"column:img_logic_path"`                              // 이미지논리경로
	Regdt             time.Time      `json:"registdate" gorm:"column:regdt"`                                           // 등록일
	Regr              string         `json:"regusr" gorm:"column:regr"`                                                // 등록자
	Moddt             sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                              // 수정일
	Modifr            sql.NullString `json:"modusr" gorm:"column:modifr"`                                              // 수정자
}

// TableName : cart_chat_img
func (CartChatImg) TableName() string {
	return "cart_chat_img"
}

type CartChatUsr struct {
	CartChatRoomRegId string       `json:"cartl_chttg_room_reg_id" gorm:"primary_key; column:cart_chat_room_reg_id"` // 카르텔채팅방등록ID
	MmbRegId          string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                      // 회원등록ID
	ChatRoomUsrDvCd   string       `json:"chttg_room_user_div_code" gorm:"column:chat_room_usr_dv_cd"`               // 채팅방사용자구분코드
	PtcnReqDtm        sql.NullTime `json:"participation_request_daytime" gorm:"column:ptcn_req_dtm"`                 // 참여요청일시
	PtcnDtm           sql.NullTime `json:"participation_daytime" gorm:"column:ptcn_dtm"`                             // 참여일시
	ChatPtcnTkn       string       `json:"chttg_participation_token" gorm:"column:chat_ptcn_tkn"`                    // 채팅참여토큰
}

// TableName : cart_chat_usr
func (CartChatUsr) TableName() string {
	return "cart_chat_usr"
}

// CartSmctrtInfo : 카르텔스마트컨트랙트정보
type CartSmctrtInfo struct {
	CartRegId    string       `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`           // 카르텔등록ID
	SmctrtRegId  string       `json:"smartcontract_reg_id" gorm:"primary_key; column:smctrt_reg_id"` // 스마트컨트랙트등록ID
	SmctrtNo     string       `json:"smartcontract_number" gorm:"column:smctrt_no"`                  // 스마트컨트랙트번호
	BlkchnDvCd   string       `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                // 블록체인구분코드
	CartSmctrtCd string       `json:"cartl_smartcontract_code" gorm:"column:cart_smctrt_cd"`         // 카르텔스마트컨트랙트코드
	SmctrtNm     string       `json:"smartcontract_name" gorm:"column:smctrt_nm"`                    // 스마트컨트랙트명
	SmctrtStCd   string       `json:"smartcontract_state_code" gorm:"column:smctrt_st_cd"`           // 스마트컨트랙트상태코드
	TrsnId       string       `json:"transaction_id" gorm:"column:trsn_id"`                          // 트랜잭션ID
	SmctrtAddr   string       `json:"smartcontract_address" gorm:"column:smctrt_addr"`               // 스마트컨트랙트주소
	AbiFilePath  string       `json:"abi_file_path" gorm:"column:abi_file_path"`                     // abi파일경로
	Regdt        time.Time    `json:"registdate" gorm:"column:regdt"`                                // 등록일
	Regr         string       `json:"regusr" gorm:"column:regr"`                                     // 등록자
	Moddt        sql.NullTime `json:"moddate" gorm:"column:moddt"`                                   // 수정일
	Modifr       string       `json:"modusr" gorm:"column:modifr"`                                   // 수정자
}

// TableName : cart_smctrt_info
func (CartSmctrtInfo) TableName() string {
	return "cart_smctrt_info"
}

// CartOpenReq : 카르텔개설요청
type CartOpenReq struct {
	CartOpenReqRegId       string          `json:"cartl_open_request_reg_id" gorm:"primary_key; column:cart_open_req_reg_id"` //카르텔개설요청등록ID
	CartOpenReqNo          string          `json:"cartl_open_request_number" gorm:"column:cart_open_req_no"`                  //카르텔개설요청번호
	CartNm                 string          `json:"cartl_name" gorm:"column:cart_nm"`                                          //카르텔명
	CartOpenReqStCd        string          `json:"cartl_open_request_state_code" gorm:"column:cart_open_req_st_cd"`           //카르텔개설요청상태코드
	CartOpenReqdt          time.Time       `json:"cartl_open_requestdate" gorm:"column:cart_open_reqdt"`                      //카르텔개설요청일
	CartDestn              string          `json:"cartl_desctn" gorm:"column:cart_destn"`                                     //카르텔설명
	CncrnSphrCd            string          `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`                           //관심분야코드
	NtryApvYn              string          `json:"entry_approval_fg" gorm:"column:ntry_apv_yn"`                               //가입승인여부
	CartImgFilePath        string          `json:"cartl_img_file_path" gorm:"column:cart_img_file_path"`                      //카르텔이미지파일경로
	OpenReqReply           string          `json:"open_request_reply" gorm:"column:open_req_reply"`                           //개설요청회신
	MmbRegId               string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                    //회원등록ID
	CartProfImgFilePath    string          `json:"cartl_profle_img_file_path" gorm:"column:cart_prof_img_file_path"`          //카르텔프로필이미지파일경로
	CartCvrImgFilePath     string          `json:"cartl_cver_img_file_path" gorm:"column:cart_cvr_img_file_path"`             //카르텔커버이미지파일경로
	CartMbleCvrImgFilePath string          `json:"cartl_mobile_cver_img_file_path" gorm:"column:cart_mble_cvr_img_file_path"` //카르텔모바일커버이미지파일경로
	SocUrl                 string          `json:"social_url" gorm:"column:soc_url"`                                          //소셜URL
	SscrpPlanCommRt        decimal.Decimal `json:"subscrp_plan_commis_rate" gorm:"column:sscrp_plan_comm_rt"`                 //구독플랜수수료율
	PintWdrwCommRt         decimal.Decimal `json:"point_withdrawal_commis_rate" gorm:"column:pint_wdrw_comm_rt"`              //포인트출금수수료율
	Regdt                  time.Time       `json:"registdate" gorm:"column:regdt"`                                            // 등록일
	Regr                   string          `json:"regusr" gorm:"column:regr"`                                                 // 등록자
	Moddt                  sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                               // 수정일
	Modifr                 string          `json:"modusr" gorm:"column:modifr"`                                               // 수정자
}

// TableName : cart_open_req
func (CartOpenReq) TableName() string {
	return "cart_open_req"
}

// CartOpenSocInfo : 카르텔개설소셜정보
type CartOpenSocInfo struct {
	CartOpenReqRegId string    `json:"cartl_open_request_reg_id" gorm:"primary_key; column:cart_open_req_reg_id"` //카르텔개설요청등록ID
	RegSeq           int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                                //등록SEQ
	SocUrl           string    `json:"social_url" gorm:"column:soc_url"`                                          //소셜URL
	Regdt            time.Time `json:"registdate" gorm:"column:regdt"`                                            //등록일
	Regr             string    `json:"regusr" gorm:"column:regr"`                                                 //등록자
}

// TableName : cart_open_soc_info
func (CartOpenSocInfo) TableName() string {
	return "cart_open_soc_info"
}

// SscrpPlanBascInfo : 구독플랜기준정보
type SscrpPlanBascInfo struct {
	SscrpPlanNm    string       `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`          //구독플랜명
	SscrpPlanDestn string       `json:"subscrp_plan_desctn" gorm:"column:sscrp_plan_destn"`     //구독플랜설명
	SscrpPlanLvl   int64        `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`        //구독플랜레벨
	SscrpPlanStCd  string       `json:"subscrp_plan_state_code" gorm:"column:sscrp_plan_st_cd"` //구독플랜상태코드
	SscrpMmsCnt    int64        `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`       //구독개월수
	SscrpAmt       int64        `json:"subscrp_amount" gorm:"column:sscrp_amt"`                 //구독금액
	Regdt          time.Time    `json:"registdate" gorm:"column:regdt"`                         // 등록일
	Regr           string       `json:"regusr" gorm:"column:regr"`                              // 등록자
	Moddt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                            // 수정일
	Modifr         string       `json:"modusr" gorm:"column:modifr"`                            // 수정자
}

// TableName : sscrp_plan_basc_info
func (SscrpPlanBascInfo) TableName() string {
	return "sscrp_plan_basc_info"
}

// SscrpPlan : 구독플랜
type SscrpPlan struct {
	SscrpPlanRegId string       `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	CartRegId      int64        `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                           //카르텔등록ID
	SscrpPlanNo    string       `json:"subscrp_plan_number" gorm:"column:sscrp_plan_no"`                  //구독플랜번호
	SscrpPlanNm    string       `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`                    //구독플랜명
	SscrpPlanDestn string       `json:"subscrp_plan_desctn" gorm:"column:sscrp_plan_destn"`               //구독플랜설명
	SscrpPlanLvl   int64        `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`                  //구독플랜레벨
	SscrpPlanStCd  string       `json:"subscrp_plan_state_code" gorm:"column:sscrp_plan_st_cd"`           //구독플랜상태코드
	SscrpMmsCnt    int64        `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`                 //구독개월수
	SscrpAmt       int64        `json:"subscrp_amount" gorm:"column:sscrp_amt"`                           //구독금액
	Regdt          time.Time    `json:"registdate" gorm:"column:regdt"`                                   // 등록일
	Regr           string       `json:"regusr" gorm:"column:regr"`                                        // 등록자
	Moddt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                                      // 수정일
	Modifr         string       `json:"modusr" gorm:"column:modifr"`                                      // 수정자
}

// TableName : sscrp_plan
func (SscrpPlan) TableName() string {
	return "sscrp_plan"
}

// SscrpPlanImg : 구독플랜이미지
type SscrpPlanImg struct {
	SscrpPlanRegId string       `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	ImgResolCd     string       `json:"img_resolu_code" gorm:"primary_key; column:img_resol_cd"`          //이미지해상도코드
	ImgPhycPath    string       `json:"img_physl_path" gorm:"column:img_phyc_path"`                       //이미지물리경로
	ImgLogicPath   string       `json:"img_logic_path" gorm:"column:img_logic_path"`                      //이미지논리경로
	Regdt          time.Time    `json:"registdate" gorm:"column:regdt"`                                   // 등록일
	Regr           string       `json:"regusr" gorm:"column:regr"`                                        // 등록자
	Moddt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                                      // 수정일
	Modifr         string       `json:"modusr" gorm:"column:modifr"`                                      // 수정자
}

// TableName : sscrp_plan_img
func (SscrpPlanImg) TableName() string {
	return "sscrp_plan_img"
}

// SscrpPlanChgPtcl : 구독플랜변경내역
type SscrpPlanChgPtcl struct {
	Chgdt          time.Time    `json:"chgdate" gorm:"primary_key; column:chgdt"`                         //변경일
	SscrpPlanRegId string       `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	CartRegId      int64        `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                           //카르텔등록ID
	SscrpPlanNo    string       `json:"subscrp_plan_number" gorm:"column:sscrp_plan_no"`                  //구독플랜번호
	SscrpPlanNm    string       `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`                    //구독플랜명
	SscrpPlanDestn string       `json:"subscrp_plan_desctn" gorm:"column:sscrp_plan_destn"`               //구독플랜설명
	SscrpPlanLvl   int64        `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`                  //구독플랜레벨
	SscrpPlanStCd  string       `json:"subscrp_plan_state_code" gorm:"column:sscrp_plan_st_cd"`           //구독플랜상태코드
	SscrpMmsCnt    int64        `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`                 //구독개월수
	SscrpAmt       int64        `json:"subscrp_amount" gorm:"column:sscrp_amt"`                           //구독금액
	SscrpAmtVat    int64        `json:"subscrp_amount_vat" gorm:"column:sscrp_amt_vat"`                   //구독금액VAT
	Regdt          time.Time    `json:"registdate" gorm:"column:regdt"`                                   // 등록일
	Regr           string       `json:"regusr" gorm:"column:regr"`                                        // 등록자
	Moddt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                                      // 수정일
	Modifr         string       `json:"modusr" gorm:"column:modifr"`                                      // 수정자
}

// TableName : sscrp_plan_chg_ptcl
func (SscrpPlanChgPtcl) TableName() string {
	return "sscrp_plan_chg_ptcl"
}

// PostSscrpPlan : 게시물구독플랜
type PostSscrpPlan struct {
	CartPostRegId  string    `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"`    //카르텔게시물등록ID
	SscrpPlanRegId int64     `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	Regdt          time.Time `json:"registdate" gorm:"column:regdt"`                                   //등록일
	Regr           string    `json:"regusr" gorm:"column:regr"`                                        //등록자
}

// TableName : post_sscrp_plan
func (PostSscrpPlan) TableName() string {
	return "post_sscrp_plan"
}

// MmbSscrpPlan : 회원구독플랜
type MmbSscrpPlan struct {
	MmbRegId       string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`              //회원등록ID
	SscrpPlanRegId string    `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	Strdt          time.Time `json:"startdt" gorm:"column:strdt"`                                      //시작일
	Enddt          time.Time `json:"enddate" gorm:"column:enddt"`                                      //종료일
	Regdt          time.Time `json:"registdate" gorm:"column:regdt"`                                   //등록일
	Regr           string    `json:"regusr" gorm:"column:regr"`                                        //등록자
}

// TableName : mmb_sscrp_plan
func (MmbSscrpPlan) TableName() string {
	return "mmb_sscrp_plan"
}

// MmbSscrpPlanChgHist : 회원구독플랜변경이력
type MmbSscrpPlanChgHist struct {
	Chgdt          time.Time `json:"chgdate" gorm:"column:chgdt"`                                      //변경일
	MmbRegId       string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`              //회원등록ID
	SscrpPlanRegId string    `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	SscrpPlanChgCd string    `json:"subscrp_plan_chg_code" gorm:"column:sscrp_plan_chg_cd"`            //구독플랜변경코드
	Strdt          time.Time `json:"startdt" gorm:"column:strdt"`                                      //시작일
	Enddt          time.Time `json:"enddate" gorm:"column:enddt"`                                      //종료일
	Regdt          time.Time `json:"registdate" gorm:"column:regdt"`                                   //등록일
	Regr           string    `json:"regusr" gorm:"column:regr"`                                        //등록자
}

// TableName : mmb_sscrp_plan_chg_hist
func (MmbSscrpPlanChgHist) TableName() string {
	return "mmb_sscrp_plan_chg_hist"
}

// SscrpPmtInfo : 구독결제정보
type SscrpPmtInfo struct {
	SscrpPmtRegId         string          `json:"subscrp_payment_reg_id" gorm:"primary_key; column:sscrp_pmt_reg_id"`        //구독결제등록ID
	MmbRegId              string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                    //회원등록ID
	SscrpPlanRegId        string          `json:"subscrp_plan_reg_id" gorm:"column:sscrp_plan_reg_id"`                       //구독플랜등록ID
	SscrpPlanNm           string          `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`                             //구독플랜명
	SscrpPlanLvl          int64           `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`                           //구독플랜레벨
	SscrpMmsCnt           int64           `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`                          //구독개월수
	SscrpAmt              int64           `json:"subscrp_amount" gorm:"column:sscrp_amt"`                                    //구독금액
	SscrpAmtAdtx          int64           `json:"subscrp_amount_additional tax" gorm:"column:sscrp_amt_adtx"`                //구독금액부가세
	SscrpStrdt            time.Time       `json:"subscrp_startdt" gorm:"column:sscrp_strdt"`                                 //구독시작일
	SscrpEnddt            time.Time       `json:"subscrp_enddate" gorm:"column:sscrp_enddt"`                                 //구독종료일
	PmtTypCd              string          `json:"payment_type_code" gorm:"column:pmt_typ_cd"`                                //결제유형코드
	PmtNo                 string          `json:"payment_number" gorm:"column:pmt_no"`                                       //결제번호
	Pmtdt                 time.Time       `json:"pmtdate" gorm:"column:pmtdt"`                                               //결제일
	PmtStCd               string          `json:"payment_state_code" gorm:"column:pmt_st_cd"`                                //결제상태코드
	SscrpPlanPmtMetdRegId string          `json:"subscrp_plan_payment_mthd_reg_id" gorm:"column:sscrp_plan_pmt_metd_reg_id"` //구독플랜결제수단등록ID
	BlkchnDvCd            string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                            //블록체인구분코드
	CoinTknCd             string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                                 //코인토큰코드
	CoinQnt               decimal.Decimal `json:"coin_quantity" gorm:"column:coin_qnt"`                                      //코인수량
	PmtMetdRegId          string          `json:"payment_mthd_reg_id" gorm:"column:pmt_metd_reg_id"`                         //결제수단등록ID
	PmtAmt                int64           `json:"payment_amount" gorm:"column:pmt_amt"`                                      //결제금액
	LegtPmtApvNo          string          `json:"leglter_payment_approval_number" gorm:"column:legt_pmt_apv_no"`             //법정화폐결제승인번호
	ItlmMmsCnt            int64           `json:"installment_months_count" gorm:"column:itlm_mms_cnt"`                       //할부개월수
	LegtTrsnNo            string          `json:"leglter_transaction_number" gorm:"column:legt_trsn_no"`                     //법정화폐트랜잭션번호
	PgTrscNo              string          `json:"pg_transaction_number" gorm:"column:pg_trsc_no"`                            //PG거래번호
	PgOrdrNo              string          `json:"pg_order_number" gorm:"column:pg_ordr_no"`                                  //PG주문번호
	PmtCancldt            time.Time       `json:"payment_canceldate" gorm:"column:pmt_cancldt"`                              //결제취소일
	LegtCanTrsnNo         string          `json:"leglter_ccl_transaction_number" gorm:"column:legt_can_trsn_no"`             //법정화폐취소트랜잭션번호
	SllCoinMrkpAmt        decimal.Decimal `json:"sell_coin_markp_amount" gorm:"column:sll_coin_mrkp_amt"`                    //매도코인시세금액
	SllPmtAmt             decimal.Decimal `json:"sell_payment_amount" gorm:"column:sll_pmt_amt"`                             //매도결제금액
	SllKy                 string          `json:"sell_key" gorm:"column:sll_ky"`                                             //매도키
	SllStCd               string          `json:"sell_state_code" gorm:"column:sll_st_cd"`                                   //매도상태코드
	PintUseId             string          `json:"point_use_id" gorm:"column:pint_use_id"`                                    //포인트사용ID
	PmtPint               int64           `json:"payment_point" gorm:"column:pmt_pint"`                                      //결제포인트
	SttlPmtAmt            decimal.Decimal `json:"settle_payment_amount" gorm:"column:sttl_pmt_amt"`                          //정산결제금액
	SscrpPlanCommRt       decimal.Decimal `json:"subscrp_plan_commis_rate" gorm:"column:sscrp_plan_comm_rt"`                 //구독플랜수수료율
	SysSttlAmt            decimal.Decimal `json:"system_settle_amount" gorm:"column:sys_sttl_amt"`                           //시스템정산금액
	CartSttlAmt           decimal.Decimal `json:"cartl_settle_amount" gorm:"column:cart_sttl_amt"`                           //카르텔정산금액
}

// TableName : sscrp_pmt_info
func (SscrpPmtInfo) TableName() string {
	return "sscrp_pmt_info"
}

// SttlSscrpPmtInfo : 정산구독결제정보
type SttlSscrpPmtInfo struct {
	SscrpPmtRegId         string          `json:"subscrp_payment_reg_id" gorm:"primary_key; column:sscrp_pmt_reg_id"`        //구독결제등록ID
	MmbRegId              string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                    //회원등록ID
	SscrpPlanRegId        string          `json:"subscrp_plan_reg_id" gorm:"column:sscrp_plan_reg_id"`                       //구독플랜등록ID
	SscrpPlanNm           string          `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`                             //구독플랜명
	SscrpPlanLvl          int64           `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`                           //구독플랜레벨
	SscrpMmsCnt           int64           `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`                          //구독개월수
	SscrpAmt              int64           `json:"subscrp_amount" gorm:"column:sscrp_amt"`                                    //구독금액
	SscrpAmtAdtx          int64           `json:"subscrp_amount_additional tax" gorm:"column:sscrp_amt_adtx"`                //구독금액부가세
	SscrpStrdt            time.Time       `json:"subscrp_startdt" gorm:"column:sscrp_strdt"`                                 //구독시작일
	SscrpEnddt            time.Time       `json:"subscrp_enddate" gorm:"column:sscrp_enddt"`                                 //구독종료일
	PmtTypCd              string          `json:"payment_type_code" gorm:"column:pmt_typ_cd"`                                //결제유형코드
	PmtNo                 string          `json:"payment_number" gorm:"column:pmt_no"`                                       //결제번호
	Pmtdt                 time.Time       `json:"pmtdate" gorm:"column:pmtdt"`                                               //결제일
	PmtStCd               string          `json:"payment_state_code" gorm:"column:pmt_st_cd"`                                //결제상태코드
	SscrpPlanPmtMetdRegId string          `json:"subscrp_plan_payment_mthd_reg_id" gorm:"column:sscrp_plan_pmt_metd_reg_id"` //구독플랜결제수단등록ID
	BlkchnDvCd            string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                            //블록체인구분코드
	CoinTknCd             string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                                 //코인토큰코드
	CoinQnt               decimal.Decimal `json:"coin_quantity" gorm:"column:coin_qnt"`                                      //코인수량
	PmtMetdRegId          string          `json:"payment_mthd_reg_id" gorm:"column:pmt_metd_reg_id"`                         //결제수단등록ID
	PmtAmt                int64           `json:"payment_amount" gorm:"column:pmt_amt"`                                      //결제금액
	LegtPmtApvNo          string          `json:"leglter_payment_approval_number" gorm:"column:legt_pmt_apv_no"`             //법정화폐결제승인번호
	ItlmMmsCnt            int64           `json:"installment_months_count" gorm:"column:itlm_mms_cnt"`                       //할부개월수
	LegtTrsnNo            string          `json:"leglter_transaction_number" gorm:"column:legt_trsn_no"`                     //법정화폐트랜잭션번호
	PgTrscNo              string          `json:"pg_transaction_number" gorm:"column:pg_trsc_no"`                            //PG거래번호
	PgOrdrNo              string          `json:"pg_order_number" gorm:"column:pg_ordr_no"`                                  //PG주문번호
	PmtCancldt            time.Time       `json:"payment_canceldate" gorm:"column:pmt_cancldt"`                              //결제취소일
	LegtCanTrsnNo         string          `json:"leglter_ccl_transaction_number" gorm:"column:legt_can_trsn_no"`             //법정화폐취소트랜잭션번호
	SllCoinMrkpAmt        decimal.Decimal `json:"sell_coin_markp_amount" gorm:"column:sll_coin_mrkp_amt"`                    //매도코인시세금액
	SllPmtAmt             decimal.Decimal `json:"sell_payment_amount" gorm:"column:sll_pmt_amt"`                             //매도결제금액
	SllKy                 string          `json:"sell_key" gorm:"column:sll_ky"`                                             //매도키
	SllStCd               string          `json:"sell_state_code" gorm:"column:sll_st_cd"`                                   //매도상태코드
	PintUseId             string          `json:"point_use_id" gorm:"column:pint_use_id"`                                    //포인트사용ID
	PmtPint               int64           `json:"payment_point" gorm:"column:pmt_pint"`                                      //결제포인트
	SttlPmtAmt            decimal.Decimal `json:"settle_payment_amount" gorm:"column:sttl_pmt_amt"`                          //정산결제금액
	SscrpPlanCommRt       decimal.Decimal `json:"subscrp_plan_commis_rate" gorm:"column:sscrp_plan_comm_rt"`                 //구독플랜수수료율
	SysSttlAmt            decimal.Decimal `json:"system_settle_amount" gorm:"column:sys_sttl_amt"`                           //시스템정산금액
	CartSttlAmt           decimal.Decimal `json:"cartl_settle_amount" gorm:"column:cart_sttl_amt"`                           //카르텔정산금액
	SttlRflcStCd          string          `json:"settle_reflection_state_code" gorm:"column:sttl_rflc_st_cd"`                //정산반영상태코드
}

// TableName : sttl_sscrp_pmt_info
func (SttlSscrpPmtInfo) TableName() string {
	return "sttl_sscrp_pmt_info"
}

// SttlChgHist : 정산변경이력
type SttlChgHist struct {
	SscrpPmtRegId string       `json:"subscrp_payment_reg_id" gorm:"primary_key; column:sscrp_pmt_reg_id"` //구독결제등록ID
	HistCreDtm    time.Time    `json:"history_creation_daytime" gorm:"primary_key; column:hist_cre_dtm"`   //이력생성일시
	SttlRflcStCd  string       `json:"settle_reflection_state_code" gorm:"column:sttl_rflc_st_cd"`         //정산반영상태코드
	ChgCtt        string       `json:"chg_contents" gorm:"column:chg_ctt"`                                 //변경내용
	Regdt         time.Time    `json:"registdate" gorm:"column:regdt"`                                     // 등록일
	Regr          string       `json:"regusr" gorm:"column:regr"`                                          // 등록자
	Moddt         sql.NullTime `json:"moddate" gorm:"column:moddt"`                                        // 수정일
	Modifr        string       `json:"modusr" gorm:"column:modifr"`                                        // 수정자
}

// TableName : sttl_chg_hist
func (SttlChgHist) TableName() string {
	return "sttl_chg_hist"
}

// SscrpPlanPmtMetdBascInfo : 구독플랜결제수단기준정보
type SscrpPlanPmtMetdBascInfo struct {
	SscrpPlanPmtMetdBascRegId string       `json:"subscrp_plan_payment_mthd_basic_reg_id" gorm:"primary_key; column:sscrp_plan_pmt_metd_basc_reg_id"` //구독플랜결제수단기준등록ID
	PmtMetdNm                 string       `json:"payment_mthd_name" gorm:"column:pmt_metd_nm"`                                                       //결제수단명
	UseYn                     string       `json:"use_fg" gorm:"column:use_yn"`                                                                       //사용여부
	SscrpPlanPmtMetdNo        string       `json:"subscrp_plan_payment_mthd_number" gorm:"column:sscrp_plan_pmt_metd_no"`                             //구독플랜결제수단번호
	PmtTypCd                  string       `json:"payment_type_code" gorm:"column:pmt_typ_cd"`                                                        //결제유형코드
	BlkchnDvCd                string       `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                                                    //블록체인구분코드
	CoinTknCd                 string       `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                                                         //코인토큰코드
	SscrpPlanPmtMetdStCd      string       `json:"subscrp_plan_payment_mthd_state_code" gorm:"column:sscrp_plan_pmt_metd_st_cd"`                      //구독플랜결제수단상태코드
	Regdt                     time.Time    `json:"registdate" gorm:"column:regdt"`                                                                    // 등록일
	Regr                      string       `json:"regusr" gorm:"column:regr"`                                                                         // 등록자
	Moddt                     sql.NullTime `json:"moddate" gorm:"column:moddt"`                                                                       // 수정일
	Modifr                    string       `json:"modusr" gorm:"column:modifr"`                                                                       // 수정자
}

// TableName : sscrp_plan_pmt_metd_basc_info
func (SscrpPlanPmtMetdBascInfo) TableName() string {
	return "sscrp_plan_pmt_metd_basc_info"
}

// SscrpPlanPmtMetdSettpBascInfo : 구독플랜결제수단설정기준정보
type SscrpPlanPmtMetdSettpBascInfo struct {
	SscrpPlanPmtMetdRegId string    `json:"subscrp_plan_payment_mthd_reg_id" gorm:"primary_key; column:sscrp_plan_pmt_metd_reg_id"` //구독플랜결제수단등록ID
	Regdt                 time.Time `json:"registdate" gorm:"column:regdt"`                                                         // 등록일
	Regr                  string    `json:"regusr" gorm:"column:regr"`                                                              // 등록자
}

// TableName : sscrp_plan_pmt_metd_settp_basc_info
func (SscrpPlanPmtMetdSettpBascInfo) TableName() string {
	return "sscrp_plan_pmt_metd_settp_basc_info"
}

// SscrpPlanPmtMetdSettpInfo : 구독플랜결제수단설정정보
type SscrpPlanPmtMetdSettpInfo struct {
	SscrpPlanPmtMetdRegId string       `json:"subscrp_plan_payment_mthd_reg_id" gorm:"primary_key; column:sscrp_plan_pmt_metd_reg_id"` //구독플랜결제수단등록ID
	CartRegId             string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                                 //카르텔등록ID
	SscrpPlanRegId        string       `json:"subscrp_plan_reg_id" gorm:"column:sscrp_plan_reg_id"`                                    //구독플랜등록ID
	PmtMetdNm             string       `json:"payment_mthd_name" gorm:"column:pmt_metd_nm"`                                            //결제수단명
	SscrpPlanPmtMetdNo    string       `json:"subscrp_plan_payment_mthd_number" gorm:"column:sscrp_plan_pmt_metd_no"`                  //구독플랜결제수단번호
	PmtTypCd              string       `json:"payment_type_code" gorm:"column:pmt_typ_cd"`                                             //결제유형코드
	BlkchnDvCd            string       `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                                         //블록체인구분코드
	CoinTknCd             string       `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                                              //코인토큰코드
	SscrpPlanPmtMetdStCd  string       `json:"subscrp_plan_payment_mthd_state_code" gorm:"column:sscrp_plan_pmt_metd_st_cd"`           //구독플랜결제수단상태코드
	Regdt                 time.Time    `json:"registdate" gorm:"column:regdt"`                                                         // 등록일
	Regr                  string       `json:"regusr" gorm:"column:regr"`                                                              // 등록자
	Moddt                 sql.NullTime `json:"moddate" gorm:"column:moddt"`                                                            // 수정일
	Modifr                string       `json:"modusr" gorm:"column:modifr"`                                                            // 수정자
}

// TableName : sscrp_plan_pmt_metd_settp_info
func (SscrpPlanPmtMetdSettpInfo) TableName() string {
	return "sscrp_plan_pmt_metd_settp_info"
}
