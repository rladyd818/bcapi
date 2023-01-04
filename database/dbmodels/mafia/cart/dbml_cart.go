package cart

import (
	"database/sql"
	"time"
)

// MmbNtryCart : 회원가입카르텔
type MmbNtryCart struct {
	MmbRegId          string          `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`             //회원등록ID
	CartRegId         string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`             //카르텔등록ID
	CartNtryStCd      string          `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`            //카르텔가입상태코드
	NtryReqdt         time.Time       `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                      //가입요청일
	NtryAprdt         *sql.NullTime   `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                         //가입승인일
	StopStrdt         *sql.NullTime   `json:"stop_startdt" gorm:"column:stop_strdt"`                           //정지시작일
	StopEnddt         *sql.NullTime   `json:"stop_enddate" gorm:"column:stop_enddt"`                           //정지종료일
	StopReledt        *sql.NullTime   `json:"stop_relesdate" gorm:"column:stop_reledt"`                        //정지해제일
	Wtddt             *sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                     //탈퇴일
	CartAcqsScor      int64           `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`            //카르텔취득점수
	NotiNotcYn        string          `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                       //공지글알림여부
	ComentNotcYn      string          `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                    //댓글알림여부
	CartMmbGrdCd      string          `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"`           //카르텔회원등급코드
	UndbosAppottStCd  *sql.NullString `json:"undrbos_appoitm_state_code" gorm:"column:undbos_appott_st_cd"`    //언더보스임명상태코드
	UndbosAuthRegdt   *sql.NullTime   `json:"undrbos_authority_registdate" gorm:"column:undbos_auth_regdt"`    //언더보스권한등록일
	UndbosAuthDtdissl *sql.NullTime   `json:"undrbos_authority_datedismsal" gorm:"column:undbos_auth_dtdissl"` //언더보스권한해임일
	UndbosNftCrdRegId *sql.NullString `json:"undrbos_nft_card_reg_id" gorm:"column:undbos_nft_crd_reg_id"`     //언더보스NFT카드등록ID
	VistTcnt          int64           `json:"visit_times_count" gorm:"column:vist_tcnt"`                       //방문횟수
	NrstVistdt        *sql.NullTime   `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`                         //최근방문일
	Moddt             *sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                     //수정일
	Modifr            *sql.NullString `json:"modusr" gorm:"column:modifr"`                                     //수정자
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

// MmbCartScorAcqsHist : 회원카르텔점수취득이력
type MmbCartScorAcqsHist struct {
	MmbRegId   string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	CartRegId  string    `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"` //카르텔등록ID
	Acqtdt     time.Time `json:"acqstdate" gorm:"primary_key; column:acqtdt"`         //취득일
	ScorAcqsCd string    `json:"score_acquisition_code" gorm:"column:scor_acqs_cd"`   //점수취득코드
	AcqsScor   int64     `json:"acquisition_score" gorm:"column:acqs_scor"`           //취득점수
}

// TableName : mmb_cart_scor_acqs_hist
func (MmbCartScorAcqsHist) TableName() string {
	return "mmb_cart_scor_acqs_hist"
}

// MmbCartFrndIvtn : 회원카르텔친구초대
type MmbCartFrndIvtn struct {
	MmbRegId        string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`            //회원등록ID - 초대 받은 회원
	CartRegId       string    `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`            //카르텔등록ID
	IvtnRegMmbRegId string    `json:"invitation_reg_member_reg_id" gorm:"column:ivtn_reg_mmb_reg_id"` //초대등록회원등록ID - 카르텔에 초대한 회원
	NrstInvdt       time.Time `json:"nrt_invttdate" gorm:"column:nrst_invdt"`                         //최근초대일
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
	MmbRegId     string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`           //회원등록ID
	CartBrdRegId string    `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr         string    `json:"regusr" gorm:"column:regr"`                                     //등록자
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
	CartPostRegId string    `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` //카르텔게시물등록ID
	MmbRegId      string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`           //회원등록ID
	SymptyIconCd  string    `json:"sympaty_icon_code" gorm:"column:sympty_icon_cd"`                //공감아이콘코드
	Regdt         time.Time `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr          string    `json:"regusr" gorm:"column:regr"`                                     //등록자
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
	CartPostRegId string    `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` //카르텔게시물등록ID
	MmbRegId      string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`           //회원등록ID
	PostDclRsnCd  string    `json:"post_declaration_reason_code" gorm:"column:post_dcl_rsn_cd"`    //게시물신고사유코드
	Rptdt         time.Time `json:"reptdate" gorm:"column:rptdt"`                                  //신고일
}

// TableName : mmb_post_dcl
func (MmbPostDcl) TableName() string {
	return "mmb_post_dcl"
}

// MmbPostComentDcl : 회원게시물댓글신고
type MmbPostComentDcl struct {
	ComentRegId    string    `json:"comment_reg_id" gorm:"primary_key; column:coment_reg_id"`         //댓글등록ID
	MmbRegId       string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`             //회원등록ID
	ComentDclRsnCd string    `json:"comment_declaration_reason_code" gorm:"column:coment_dcl_rsn_cd"` //댓글신고사유코드
	Rptdt          time.Time `json:"reptdate" gorm:"column:rptdt"`                                    //신고일
}

// TableName : mmb_post_coment_dcl
func (MmbPostComentDcl) TableName() string {
	return "mmb_post_coment_dcl"
}

// Cart : 카르텔
type Cart struct {
	CartRegId   string         `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"` //카르텔등록ID
	CartNo      string         `json:"cartl_number" gorm:"column:cart_no"`                  //카르텔번호
	CartNm      string         `json:"cartl_name" gorm:"column:cart_nm"`                    //카르텔명
	CartStCd    string         `json:"cartl_state_code" gorm:"column:cart_st_cd"`           //카르텔상태코드
	CartCredt   time.Time      `json:"cartl_creatdate" gorm:"column:cart_credt"`            //카르텔생성일
	CurMmbCnt   int64          `json:"current_member_count" gorm:"column:cur_mmb_cnt"`      //현재회원수
	CartDestn   string         `json:"cartl_desctn" gorm:"column:cart_destn"`               //카르텔설명
	CncrnSphrCd string         `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`     //관심분야코드
	CartLvlCd   string         `json:"cartl_level_code" gorm:"column:cart_lvl_cd"`          //카르텔레벨코드
	NtryApvYn   string         `json:"entry_approval_fg" gorm:"column:ntry_apv_yn"`         //가입승인여부
	NftCrdRegId string         `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`        //NFT카드등록ID
	Regdt       time.Time      `json:"registdate" gorm:"column:regdt"`                      //등록일
	Regr        string         `json:"regusr" gorm:"column:regr"`                           //등록자
	Moddt       sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         //수정일
	Modifr      sql.NullString `json:"modusr" gorm:"column:modifr"`                         //수정자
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
	CartRegId    string         `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`     //카르텔등록ID
	ImgResolCd   string         `json:"img_resolu_code" gorm:"primary_key; column:img_resol_cd"` //이미지해상도코드
	ImgPhycPath  string         `json:"img_physl_path" gorm:"column:img_phyc_path"`              //이미지물리경로
	ImgLogicPath string         `json:"img_logic_path" gorm:"column:img_logic_path"`             //이미지논리경로
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                          //등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                               //등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                             //수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                             //수정자
}

// TableName : cart_img
func (CartImg) TableName() string {
	return "cart_img"
}

// CartBrd : 카르텔게시판
type CartBrd struct {
	CartBrdRegId     string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	CartRegId        string `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                        //카르텔등록ID
	BrdTypCd         string `json:"board_type_code" gorm:"column:brd_typ_cd"`                      //게시판유형코드
	BrdNo            string `json:"board_number" gorm:"column:brd_no"`                             //게시판번호
	BrdNm            string `json:"board_name" gorm:"column:brd_nm"`                               //게시판명
	BrdStCd          string `json:"board_state_code" gorm:"column:brd_st_cd"`                      //게시판상태코드
	ApndImgFileCnt   int64  `json:"appendix_img_file_count" gorm:"column:apnd_img_file_cnt"`       //첨부이미지파일수
	ApndVideoFileCnt int64  `json:"appendix_video_file_count" gorm:"column:apnd_video_file_cnt"`   //첨부동영상파일수
	SrtSeq           int64  `json:"sort_seqen" gorm:"column:srt_seq"`                              //정렬순서
	RlseYn           string `json:"release_fg" gorm:"column:rlse_yn"`                              //공개여부
}

// TableName : cart_brd
func (CartBrd) TableName() string {
	return "cart_brd"
}

// CartAuthInfo : 카르텔권한정보
type CartAuthInfo struct {
	MmbRegId      string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	CartRegId     string         `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"` //카르텔등록ID
	AllAuthYn     string         `json:"all_authority_fg" gorm:"column:all_auth_yn"`          //전체권한여부
	UndbosMgntYn  string         `json:"undrbos_mangement_fg" gorm:"column:undbos_mgnt_yn"`   //언더보스관리여부
	MmbMgntYn     string         `json:"member_mangement_fg" gorm:"column:mmb_mgnt_yn"`       //회원관리여부
	NotiMttrRegYn string         `json:"notice_mttrs_reg_fg" gorm:"column:noti_mttr_reg_yn"`  //공지사항등록여부
	BrdCreYn      string         `json:"board_creation_fg" gorm:"column:brd_cre_yn"`          //게시판생성여부
	Regdt         time.Time      `json:"registdate" gorm:"column:regdt"`                      //등록일
	Regr          string         `json:"regusr" gorm:"column:regr"`                           //등록자
	Moddt         sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         //수정일
	Modifr        sql.NullString `json:"modusr" gorm:"column:modifr"`                         //수정자
}

// TableName : cart_auth_info
func (CartAuthInfo) TableName() string {
	return "cart_auth_info"
}

// CartBrdAuth : 카르텔게시판권한
type CartBrdAuth struct {
	CartBrdRegId string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"`      //카르텔게시판등록ID
	CartMmbGrdCd string `json:"cartl_member_grade_code" gorm:"primary_key; column:cart_mmb_grd_cd"` //카르텔회원등급코드
	Reg          string `json:"reg" gorm:"column:reg"`                                              //등록
	Inq          string `json:"inquiry" gorm:"column:inq"`                                          //조회
	Chg          string `json:"change" gorm:"column:chg"`                                           //수정
	Del          string `json:"delete" gorm:"column:del"`                                           //삭제
	Mvg          string `json:"moving" gorm:"column:mvg"`                                           //이동
	AdmnAuthYn   string `json:"admin_authority_fg" gorm:"column:admn_auth_yn"`                      //관리자권한여부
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
	CartPostRegId     string          `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` //카르텔게시물등록ID
	CartBrdRegId      string          `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	PrtsCartPostRegId string          `json:"parents_cartl_post_reg_id" gorm:"column:prts_cart_post_reg_id"` //부모카르텔게시물등록ID
	PostLvl           int64           `json:"post_level" gorm:"column:post_lvl"`                             //게시물레벨
	MmbRegId          string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                        //회원등록ID
	BltnNo            string          `json:"bulletin_number" gorm:"column:bltn_no"`                         //게시번호
	Title             *sql.NullString `json:"title" gorm:"column:title"`                                     //제목
	Ctt               string          `json:"contents" gorm:"column:ctt"`                                    //내용
	PostStCd          string          `json:"post_state_code" gorm:"column:post_st_cd"`                      //게시물상태코드
	FileApndYn        string          `json:"file_appendix_fg" gorm:"column:file_apnd_yn"`                   //파일첨부여부
	VotYn             string          `json:"vote_fg" gorm:"column:vot_yn"`                                  //투표여부
	FileTotCnt        int64           `json:"file_tot_count" gorm:"column:file_tot_cnt"`                     //파일총수
	ComentTotCnt      int64           `json:"comment_tot_count" gorm:"column:coment_tot_cnt"`                //댓글총수
	ComentWrtgYn      string          `json:"comment_writing_fg" gorm:"column:coment_wrtg_yn"`               //댓글작성여부
	Regdt             time.Time       `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr              string          `json:"regusr" gorm:"column:regr"`                                     //등록자
	Moddt             sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                   //수정일
	Modifr            sql.NullString  `json:"modusr" gorm:"column:modifr"`                                   //수정자
}

// InitCartPost : CartPost{} 초기화
func (cp *CartPost) InitCartPost() {
	cp.CartPostRegId = ""        //카르텔게시물등록ID
	cp.CartBrdRegId = ""         //카르텔게시판등록ID
	cp.PrtsCartPostRegId = ""    //부모카르텔게시물등록ID
	cp.PostLvl = int64(0)        //게시물레벨
	cp.MmbRegId = ""             //회원등록ID
	cp.BltnNo = ""               //게시번호
	cp.Title = &sql.NullString{} //제목
	cp.Ctt = ""                  //내용
	cp.PostStCd = ""             //게시물상태코드
	cp.FileApndYn = ""           //파일첨부여부
	cp.VotYn = ""                //투표여부
	cp.FileTotCnt = int64(0)     //파일총수
	cp.ComentTotCnt = int64(0)   //댓글총수
	cp.ComentWrtgYn = ""         //댓글작성여부
	cp.Regdt = time.Time{}       //등록일
	cp.Regr = ""                 //등록자
	cp.Moddt = sql.NullTime{}    //수정일
	cp.Modifr = sql.NullString{} //수정자
}

// TableName : cart_post
func (CartPost) TableName() string {
	return "cart_post"
}

// PostVot : 게시물투표
type PostVot struct {
	PostVotRegId  string `json:"post_vote_reg_id" gorm:"primary_key; column:post_vot_reg_id"` //게시물투표등록ID
	CartPostRegId string `json:"cartl_post_reg_id" gorm:"column:cart_post_reg_id"`            //카르텔게시물등록ID4
	PostVotNo     string `json:"post_vote_number" gorm:"primary_key; column:post_vot_no"`     //게시물투표번호
	VotTitle      string `json:"vote_title" gorm:"column:vot_title"`                          //투표제목
	//VotStrdt      time.Time      `json:"vote_startdt" gorm:"column:vot_strdt"`                        //투표시작일
	VotEnddt time.Time      `json:"vote_enddate" gorm:"column:vot_enddt"`    //투표종료일
	VotTypCd string         `json:"vote_type_code" gorm:"column:vot_typ_cd"` //투표유형코드
	VotStCd  string         `json:"vote_state_code" gorm:"column:vot_st_cd"` //투표상태코드
	Regdt    time.Time      `json:"registdate" gorm:"column:regdt"`          //등록일
	Regr     string         `json:"regusr" gorm:"column:regr"`               //등록자
	Moddt    sql.NullTime   `json:"moddate" gorm:"column:moddt"`             //수정일
	Modifr   sql.NullString `json:"modusr" gorm:"column:modifr"`             //수정자
}

// TableName : post_vot
func (PostVot) TableName() string {
	return "post_vot"
}

// PostVotItem : 게시물투표항목
type PostVotItem struct {
	VotItemRegId string       `json:"vote_item_reg_id" gorm:"primary_key; column:vot_item_reg_id"` //투표항목등록ID
	PostVotRegId string       `json:"post_vote_reg_id" gorm:"column:post_vot_reg_id"`              //게시물투표등록ID
	VotItemNo    string       `json:"vote_item_number" gorm:"column:vot_item_no"`                  //투표항목번호
	ItemNm       string       `json:"item_name" gorm:"column:item_nm"`                             //항목명
	SrtSeq       int64        `json:"sort_seqen" gorm:"column:srt_seq"`                            //정렬순서
	VotCnt       int64        `json:"vote_count" gorm:"column:vot_cnt"`                            //투표수
	Regdt        time.Time    `json:"registdate" gorm:"column:regdt"`                              //등록일
	Moddt        sql.NullTime `json:"moddate" gorm:"column:moddt"`                                 //수정일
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
	VotItemRegId  string    `json:"vote_item_reg_id" gorm:"primary_key; column:vot_item_reg_id"` //투표항목등록ID
	RegSeq        int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                  //등록SEQ
	ApndFileDvCd  string    `json:"appendix_file_div_code" gorm:"column:apnd_file_dv_cd"`        //첨부파일구분코드
	FilePhycPath  string    `json:"file_physl_path" gorm:"column:file_phyc_path"`                //파일물리경로
	FileLogicPath string    `json:"file_logic_path" gorm:"column:file_logic_path"`               //파일논리경로
	FileNm        string    `json:"file_name" gorm:"column:file_nm"`                             //파일명
	FileSz        int64     `json:"file_size" gorm:"column:file_sz"`                             //파일크기
	Regdt         time.Time `json:"registdate" gorm:"column:regdt"`                              //등록일
	Regr          string    `json:"regusr" gorm:"column:regr"`                                   //등록자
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
	CartPostRegId string    `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` //카르텔게시물등록ID
	RegSeq        int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                    //등록SEQ
	ApndFileDvCd  string    `json:"appendix_file_div_code" gorm:"column:apnd_file_dv_cd"`          //첨부파일구분코드
	FilePhycPath  string    `json:"file_physl_path" gorm:"column:file_phyc_path"`                  //파일물리경로
	FileLogicPath string    `json:"file_logic_path" gorm:"column:file_logic_path"`                 //파일논리경로
	FileNm        string    `json:"file_name" gorm:"column:file_nm"`                               //파일명
	FileSz        int64     `json:"file_size" gorm:"column:file_sz"`                               //파일크기
	Regdt         time.Time `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr          string    `json:"regusr" gorm:"column:regr"`                                     //등록자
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
	ComentRegId     string       `json:"comment_reg_id" gorm:"primary_key; column:coment_reg_id"` //댓글등록ID
	ComentNo        string       `json:"comment_number" gorm:"primary_key; column:coment_no"`     //댓글번호
	PrtsComentRegId string       `json:"parents_comment_reg_id" gorm:"column:prts_coment_reg_id"` //상위댓글등록ID
	CartPostRegId   string       `json:"cartl_post_reg_id" gorm:"column:cart_post_reg_id"`        //카르텔게시물등록ID
	ComentLvl       int          `json:"comment_level" gorm:"column:coment_lvl"`                  //댓글레벨
	MmbRegId        string       `json:"member_reg_id" gorm:"column:mmb_reg_id"`                  //회원등록ID
	Coment          string       `json:"comment" gorm:"column:coment"`                            //댓글
	ComentImgUrl    string       `json:"comment_img_url" gorm:"column:coment_img_url"`            //댓글이미지URL
	DelYn           string       `json:"delete_fg" gorm:"column:del_yn"`                          //삭제여부
	Regdt           time.Time    `json:"registdate" gorm:"column:regdt"`                          //등록일
	Moddt           sql.NullTime `json:"moddate" gorm:"column:moddt"`                             //수정일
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
	CartMmbGrdCd      string         `json:"cartl_member_grade_code" gorm:"primary_key; column:cart_mmb_grd_cd"`  //카르텔회원등급코드
	GrdNm             string         `json:"grade_name" gorm:"column:grd_nm"`                                     //등급명
	UseYn             string         `json:"use_fg" gorm:"column:use_yn"`                                         //사용여부
	SrtSeq            int64          `json:"sort_seqen" gorm:"column:srt_seq"`                                    //정렬순서
	UninCrdHoldStrCnt int64          `json:"union_card_holding_start_count" gorm:"column:unin_crd_hold_str_cnt"`  //유니온카드보유시작수
	UninCrdHoldEndCnt int64          `json:"union_card_holding_end_count" gorm:"column:unin_crd_hold_end_cnt"`    //유니온카드보유종료수
	ACrdHoldStrCnt    int64          `json:"a_card_holding_start_count" gorm:"column:a_crd_hold_str_cnt"`         //A카드보유시작수
	ACrdHoldEndCnt    int64          `json:"a_card_holding_end_count" gorm:"column:a_crd_hold_end_cnt"`           //A카드보유종료수
	GenCrdHoldStrCnt  int64          `json:"general_card_holding_start_count" gorm:"column:gen_crd_hold_str_cnt"` //일반카드보유시작수
	GenCrdHoldEndCnt  int64          `json:"general_card_holding_end_count" gorm:"column:gen_crd_hold_end_cnt"`   //일반카드보유종료수
	Regdt             string         `json:"registdate" gorm:"column:regdt"`                                      //등록일
	Regr              string         `json:"regusr" gorm:"column:regr"`                                           //등록자
	Moddt             sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                         //수정일
	Modifr            sql.NullString `json:"modusr" gorm:"column:modifr"`                                         //수정자
}

// TableName : cart_mmb_grd_info
func (CartMmbGrdInfo) TableName() string {
	return "cart_mmb_grd_info"
}

// CartBaseBrdAuthSettp : 카르텔기본게시판권한설정
type CartBaseBrdAuthSettp struct {
	BrdTypCd     string `json:"board_type_code" gorm:"primary_key; column:brd_typ_cd"` //게시판유형코드
	CartMmbGrdCd string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` //카르텔회원등급코드
	Reg          string `json:"reg" gorm:"column:reg"`                                 //등록
	Inq          string `json:"inquiry" gorm:"column:inq"`                             //조회
	Chg          string `json:"change" gorm:"column:chg"`                              //수정
	Del          string `json:"delete" gorm:"column:del"`                              //삭제
	Mvg          string `json:"moving" gorm:"column:mvg"`                              //이동
	AdmnAuthYn   string `json:"admin_authority_fg" gorm:"column:admn_auth_yn"`         //관리자권한여부
}

// TableName : cart_base_brd_auth_settp
func (CartBaseBrdAuthSettp) TableName() string {
	return "cart_base_brd_auth_settp"
}

// CartBaseBrd : 카르텔기본게시판
type CartBaseBrd struct {
	BrdNm            string `json:"board_name" gorm:"primary_key; column:brd_nm"`                //게시판명
	ApndImgFileCnt   int64  `json:"appendix_img_file_count" gorm:"column:apnd_img_file_cnt"`     //첨부이미지파일수
	ApndVideoFileCnt int64  `json:"appendix_video_file_count" gorm:"column:apnd_video_file_cnt"` //첨부동영상파일수
	SrtSeq           int64  `json:"sort_seqen" gorm:"column:srt_seq"`                            //정렬순서
	RlseYn           string `json:"release_fg" gorm:"column:rlse_yn"`                            //공개여부
}

// TableName : cart_base_brd
func (CartBaseBrd) TableName() string {
	return "cart_base_brd"
}

// MmbPostVot : 회원게시물투표
type MmbPostVot struct {
	MmbRegId     string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	CartRegId    string    `json:"cartl_reg_id" gorm:"column:cart_reg_id"`              //카르텔등록ID
	PostVotRegId string    `json:"post_vote_reg_id" gorm:"column:post_vot_reg_id"`      //게시물투표등록ID
	MmbVotStCd   string    `json:"member_vote_state_code" gorm:"column:mmb_vot_st_cd"`  //회원투표상태코드
	Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                      //등록일
}

// TableName : mmb_post_vot
func (MmbPostVot) TableName() string {
	return "mmb_post_vot"
}

// RcmdCart : 추천 카르텔
type RcmdCart struct {
	CartRegId string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"` //카르텔등록ID
	SrtSeq    int64  `json:"sort_seqen" gorm:"column:srt_seq"`                    //정렬순서
}

// TableName : rcmd_cart
func (RcmdCart) TableName() string {
	return "rcmd_cart"
}
