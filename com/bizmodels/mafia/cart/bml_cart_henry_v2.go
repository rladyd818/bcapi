package cart

import (
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"database/sql"
	"time"
)

type PageReq struct {
	PageNo     int64 `json:"page_number" binding:"required"` //페이지번호
	Pagerecnum int64 `json:"pagerecnum" binding:"required"`  //페이지당출력레코드수
}

type BrdAuth struct {
	CartMmbGrdNo string `json:"cartl_member_grade_number"` //카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name"`   //카르텔회원등급명
	RegYn        string `json:"reg_fg"`                    //등록여부
	InqYn        string `json:"inquiry_fg"`                //조회여부
	ChgYn        string `json:"change_fg"`                 //수정여부
	DelYn        string `json:"delete_fg"`                 //삭제여부
	MvgYn        string `json:"moving_fg"`                 //이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`        //관리자권한여부
}

type BrdAuthForReply struct {
	CartMmbGrdNo string `json:"cartl_member_grade_number"` //카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name"`   //카르텔회원등급명
	RegYn        string `json:"reg_fg"`                    //등록여부
	InqYn        string `json:"inquiry_fg"`                //조회여부
	ChgYn        string `json:"change_fg"`                 //수정여부
	DelYn        string `json:"delete_fg"`                 //삭제여부
	MvgYn        string `json:"moving_fg"`                 //이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`        //관리자권한여부
}

type BrdAuthForReq struct {
	CartMmbGrdNo string `json:"cartl_member_grade_number"` //카르텔회원등급번호
	RegYn        string `json:"reg_fg"`                    //등록여부
	InqYn        string `json:"inquiry_fg"`                //조회여부
	ChgYn        string `json:"change_fg"`                 //수정여부
	DelYn        string `json:"delete_fg"`                 //삭제여부
	MvgYn        string `json:"moving_fg"`                 //이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`        //관리자권한여부
}

// CartNBrdNEnty_v2 게시판 및 회원의 카르텔가입정보
type CartNBrdNEnty_v2 struct {
	dbmlmafiacart.Cart

	CartBrdRegId string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	//CartRegId        string `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                        //카르텔등록ID
	BrdTypCd         string `json:"board_type_code" gorm:"column:brd_typ_cd"`                    //게시판유형코드
	BrdNo            string `json:"board_number" gorm:"column:brd_no"`                           //게시판번호
	BrdNm            string `json:"board_name" gorm:"column:brd_nm"`                             //게시판명
	BrdStCd          string `json:"board_state_code" gorm:"column:brd_st_cd"`                    //게시판상태코드
	ApndImgFileCnt   int64  `json:"appendix_img_file_count" gorm:"column:apnd_img_file_cnt"`     //첨부이미지파일수
	ApndVideoFileCnt int64  `json:"appendix_video_file_count" gorm:"column:apnd_video_file_cnt"` //첨부동영상파일수
	SrtSeq           int64  `json:"sort_seqen" gorm:"column:srt_seq"`                            //정렬순서
	RlseYn           string `json:"release_fg" gorm:"column:rlse_yn"`                            //공개여부

	//CartRegId       string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`  //카르텔등록ID
	MmbRegId        string        `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`  //회원등록ID
	CartMmbGrdRegId string        `json:"cartl_member_grade_reg_id"`                            //카르텔회원등급등록ID
	CartNtryStCd    string        `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"` //카르텔가입상태코드
	NtryReqdt       time.Time     `json:"entry_requestdate" gorm:"column:ntry_reqdt"`           //가입요청일
	NtryAprdt       *sql.NullTime `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`              //가입승인일
	StopStrdt       *sql.NullTime `json:"stop_startdt" gorm:"column:stop_strdt"`                //정지시작일
	StopEnddt       *sql.NullTime `json:"stop_enddate" gorm:"column:stop_enddt"`                //정지종료일
	StopReledt      *sql.NullTime `json:"stop_relesdate" gorm:"column:stop_reledt"`             //정지해제일
	Wtddt           *sql.NullTime `json:"withddt" gorm:"column:wtddt"`                          //탈퇴일
	CartAcqsScor    int64         `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"` //카르텔취득점수
	NotiNotcYn      string        `json:"notice_note_fg" gorm:"column:noti_notc_yn"`            //공지글알림여부
	ComentNotcYn    string        `json:"comment_note_fg" gorm:"column:coment_notc_yn"`         //댓글알림여부
	VistTcnt        int64         `json:"visit_times_count" gorm:"column:vist_tcnt"`            //방문횟수
	NrstVistdt      *sql.NullTime `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`              //최근방문일

	CartMmbDvCd  string `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`      //카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number" gorm:"column:cart_mmb_grd_no"` //카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`   //카르텔회원등급명
	UseYn        string `json:"use_fg" gorm:"column:use_yn"`                             //사용여부
	BaseAuthYn   string `json:"base_authority_fg" gorm:"column:base_auth_yn"`            //기본권한여부
	AuthSeq      int64  `json:"authority_seqen" gorm:"column:auth_seq"`                  //권한순서
	NftHoldQnt   int64  `json:"nft_holding_quantity" gorm:"column:nft_hold_qnt"`         //NFT보유수량

	//CartBrdRegId    string       `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"`            //카르텔게시판등록ID
	//CartMmbGrdRegId string       `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` //카르텔회원등급등록ID
	Reg        string `json:"reg" gorm:"column:reg"`                         //등록
	Inq        string `json:"inquiry" gorm:"column:inq"`                     //조회
	Chg        string `json:"change" gorm:"column:chg"`                      //수정
	Del        string `json:"delete" gorm:"column:del"`                      //삭제
	Mvg        string `json:"moving" gorm:"column:mvg"`                      //이동
	AdmnAuthYn string `json:"admin_authority_fg" gorm:"column:admn_auth_yn"` //관리자권한여부

	AdminAppottStCd   string    `json:"admin_appoitm_state_code" gorm:"column:admin_appott_st_cd"`          //운영자임명상태코드
	AdminAuthRegdt    time.Time `json:"admin_authority_registdate" gorm:"column:admin_auth_regdt"`          //운영자권한등록일
	AdminAuthDtdissl  time.Time `json:"admin_authority_datedismsal" gorm:"column:admin_auth_dtdissl"`       //운영자권한해임일
	CartAllAuthYn     string    `json:"cartl_all_authority_fg" gorm:"column:cart_all_auth_yn"`              //카르텔전체권한여부
	CartAdminMgntYn   string    `json:"cartl_admin_mangement_fg" gorm:"column:cart_admin_mgnt_yn"`          //카르텔운영자관리여부
	CartMmbMgntYn     string    `json:"cartl_member_mangement_fg" gorm:"column:cart_mmb_mgnt_yn"`           //카르텔회원관리여부
	CartNotiMttrRegYn string    `json:"cartl_notice_mttrs_reg_fg" gorm:"column:cart_noti_mttr_reg_yn"`      //카르텔공지사항등록여부
	CartBrdCreYn      string    `json:"cartl_board_creation_fg" gorm:"column:cart_brd_cre_yn"`              //카르텔게시판생성여부
	CartMmbGrdMgntYn  string    `json:"cartl_member_grade_mangement_fg" gorm:"column:cart_mmb_grd_mgnt_yn"` //카르텔회원등급관리여부

	MmbNo    string    `json:"member_number" gorm:"column:mmb_no"` //회원번호
	MmbStCd  string    `json:"member_state_code" gorm:"column:mmb_st_cd"`
	MmbWtddt time.Time `json:"mmb_withddt" gorm:"column:mmb_wtddt"` //탈퇴일
}

// CartNEnty_v2 게시판 및 회원의 카르텔가입정보
type CartNEnty_v2 struct {
	dbmlmafiacart.Cart

	//CartRegId       string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`  //카르텔등록ID
	MmbRegId        string        `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`  //회원등록ID
	CartMmbGrdRegId string        `json:"cartl_member_grade_reg_id"`                            //카르텔회원등급등록ID
	CartNtryStCd    string        `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"` //카르텔가입상태코드
	NtryReqdt       time.Time     `json:"entry_requestdate" gorm:"column:ntry_reqdt"`           //가입요청일
	NtryAprdt       *sql.NullTime `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`              //가입승인일
	StopStrdt       *sql.NullTime `json:"stop_startdt" gorm:"column:stop_strdt"`                //정지시작일
	StopEnddt       *sql.NullTime `json:"stop_enddate" gorm:"column:stop_enddt"`                //정지종료일
	StopReledt      *sql.NullTime `json:"stop_relesdate" gorm:"column:stop_reledt"`             //정지해제일
	Wtddt           *sql.NullTime `json:"withddt" gorm:"column:wtddt"`                          //탈퇴일
	CartAcqsScor    int64         `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"` //카르텔취득점수
	NotiNotcYn      string        `json:"notice_note_fg" gorm:"column:noti_notc_yn"`            //공지글알림여부
	ComentNotcYn    string        `json:"comment_note_fg" gorm:"column:coment_notc_yn"`         //댓글알림여부
	VistTcnt        int64         `json:"visit_times_count" gorm:"column:vist_tcnt"`            //방문횟수
	NrstVistdt      *sql.NullTime `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`              //최근방문일

	CartMmbDvCd  string `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`      //카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number" gorm:"column:cart_mmb_grd_no"` //카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`   //카르텔회원등급명
	UseYn        string `json:"use_fg" gorm:"column:use_yn"`                             //사용여부
	BaseAuthYn   string `json:"base_authority_fg" gorm:"column:base_auth_yn"`            //기본권한여부
	AuthSeq      int64  `json:"authority_seqen" gorm:"column:auth_seq"`                  //권한순서
	NftHoldQnt   int64  `json:"nft_holding_quantity" gorm:"column:nft_hold_qnt"`         //NFT보유수량

	//CartBrdRegId    string       `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"`            //카르텔게시판등록ID
	//CartMmbGrdRegId string       `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` //카르텔회원등급등록ID
	Reg        string `json:"reg" gorm:"column:reg"`                         //등록
	Inq        string `json:"inquiry" gorm:"column:inq"`                     //조회
	Chg        string `json:"change" gorm:"column:chg"`                      //수정
	Del        string `json:"delete" gorm:"column:del"`                      //삭제
	Mvg        string `json:"moving" gorm:"column:mvg"`                      //이동
	AdmnAuthYn string `json:"admin_authority_fg" gorm:"column:admn_auth_yn"` //관리자권한여부

	AdminAppottStCd   string    `json:"admin_appoitm_state_code" gorm:"column:admin_appott_st_cd"`          //운영자임명상태코드
	AdminAuthRegdt    time.Time `json:"admin_authority_registdate" gorm:"column:admin_auth_regdt"`          //운영자권한등록일
	AdminAuthDtdissl  time.Time `json:"admin_authority_datedismsal" gorm:"column:admin_auth_dtdissl"`       //운영자권한해임일
	CartAllAuthYn     string    `json:"cartl_all_authority_fg" gorm:"column:cart_all_auth_yn"`              //카르텔전체권한여부
	CartAdminMgntYn   string    `json:"cartl_admin_mangement_fg" gorm:"column:cart_admin_mgnt_yn"`          //카르텔운영자관리여부
	CartMmbMgntYn     string    `json:"cartl_member_mangement_fg" gorm:"column:cart_mmb_mgnt_yn"`           //카르텔회원관리여부
	CartNotiMttrRegYn string    `json:"cartl_notice_mttrs_reg_fg" gorm:"column:cart_noti_mttr_reg_yn"`      //카르텔공지사항등록여부
	CartBrdCreYn      string    `json:"cartl_board_creation_fg" gorm:"column:cart_brd_cre_yn"`              //카르텔게시판생성여부
	CartMmbGrdMgntYn  string    `json:"cartl_member_grade_mangement_fg" gorm:"column:cart_mmb_grd_mgnt_yn"` //카르텔회원등급관리여부

	MmbNo    string    `json:"member_number" gorm:"column:mmb_no"`        //회원번호
	MmbStCd  string    `json:"member_state_code" gorm:"column:mmb_st_cd"` //회원상태코드
	MmbWtddt time.Time `json:"mmb_withddt" gorm:"column:mmb_wtddt"`       //탈퇴일
}

func (ce *CartNEnty_v2) InitCartNEnty_v2() {
	ce.CartRegId = ""
	ce.CartNo = ""
	ce.CartNm = ""
	ce.CartStCd = ""
	ce.CartCredt = time.Time{}
	ce.CurMmbCnt = int64(0)
	ce.CartDestn = ""
	ce.CncrnSphrCd = ""
	ce.CartLvlCd = ""
	ce.NtryApvYn = ""
	ce.NftCrdRegId = ""
	ce.Regdt = time.Time{}
	ce.Regr = ""
	ce.Moddt = sql.NullTime{}
	ce.Modifr = sql.NullString{}

	ce.MmbRegId = ""
	ce.CartMmbGrdRegId = ""
	ce.CartNtryStCd = ""
	ce.NtryReqdt = time.Time{}
	ce.NtryAprdt = &sql.NullTime{}
	ce.StopStrdt = &sql.NullTime{}
	ce.StopEnddt = &sql.NullTime{}
	ce.StopReledt = &sql.NullTime{}
	ce.Wtddt = &sql.NullTime{}
	ce.CartAcqsScor = int64(0)
	ce.NotiNotcYn = ""
	ce.ComentNotcYn = ""
	ce.VistTcnt = int64(0)
	ce.NrstVistdt = &sql.NullTime{}

	ce.Reg = ""
	ce.Inq = ""
	ce.Chg = ""
	ce.Del = ""
	ce.Mvg = ""
	ce.AdmnAuthYn = ""

	ce.MmbNo = ""
	ce.MmbStCd = ""
	ce.MmbWtddt = time.Time{}
}

// PostListVotInfo 게시물목록 투표정보
type PostListVotInfo struct {
	VotYn      string `json:"vote_fg"`                //투표여부
	MmbVotStCd string `json:"member_vote_state_code"` //회원투표상태코드
	MmbVotStNm string `json:"member_vote_state_name"` //회원투표상태명
	VotStCd    string `json:"vote_state_code"`        //투표상태코드
	VotStNm    string `json:"vote_state_name"`        //투표상태명
}

// MmbSumNftQntScor 회원의 카르텔 NFT 보유수량 + 카르텔 점수
type MmbSumNftQntScor struct {
	SumNftScor int64 `json:"-" gorm:"column:sum_nft_scor"`
}

// CartMmbGrdInfo : 카르텔 등급 정보
type CartMmbGrdInfo struct {
	dbmlmafiacart.CartMmbGrd
	CartNo            string `json:"cartl_number"`                                                       //카르텔번호
	SumNftHoldQntScor int64  `json:"sum_nft_holding_quantity_score" gorm:"sum_column:nft_hold_qnt_scor"` //NFT보유수량과 카르텔점수의 합
}

// CartUnfySrchReply_v2 "CART-02-001	카르텔 통합 검색"
type CartUnfySrchReply_v2 struct {
	UsrSrchRslt       []UsrSrchRsltForCartUnfySrch         `json:"user_search_result"`          //사용자검색결과
	CartPostSrchRslt  []CartPostSrchRsltForCartUnfySrch_v2 `json:"cartl_post_search_result"`    //카르텔게시물검색결과
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply               `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

//CartPostSrchRsltForCartUnfySrch_v2 카르텔게시물검색결과
type CartPostSrchRsltForCartUnfySrch_v2 struct {
	BrdNo            string                    `json:"board_number"`            //게시판번호
	BrdTypCd         string                    `json:"board_type_code"`         //게시판유형코드
	PostMmbNo        string                    `json:"post_member_number"`      //게시물회원번호
	ProfNftCrdImgUrl string                    `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string                    `json:"nickname"`                //닉네임
	BlkMmbYn         string                    `json:"blok_member_fg"`          //차단회원여부
	BltnNo           string                    `json:"bulletin_number"`         //게시번호
	PostMmbStCd      string                    `json:"post_member_state_code"`  //게시물회원상태코드
	Ctt              string                    `json:"contents"`                //내용
	SymptyCnt        int64                     `json:"sympaty_count"`           //공감수
	ComentCnt        int64                     `json:"comment_count"`           //댓글수
	SymptyIconCd     string                    `json:"sympaty_icon_code"`       //공감아이콘코드
	Regdt            string                    `json:"registdate"`              //등록일
	PostListVotInfo                            //카르텔게시물투표정보
	PostFileList     []PostFileForCartUnfySrch `json:"post_file_list"` //게시물파일목록
}

// CartPostNFileForCartUnfySrch_v2 카르텔 게시물과 첨부파일
type CartPostNFileForCartUnfySrch_v2 struct {
	CartPostRegId    string //게시물 등록아이디
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	BrdNo            string `json:"board_number"`            //게시판번호
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	BltnNo           string `json:"bulletin_number"`         //게시번호
	PostMmbNo        string `json:"post_member_number"`      //게시회원번호
	PostMmbStCd      string `json:"post_member_state_code"`  //게시회원상태코드
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	Ctt              string `json:"contents"`                //내용
	FileApndYn       string `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	Regdt            string `json:"registdate"`              //등록일
	PostListVotInfo         //카르텔게시물투표정보
	ApndFileDvCd     string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl          string `json:"file_url"`               //파일URL
	BlockDate        string // 회원 차단일
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// CartMmbSrchReply_v2 "CART-02-002	카르텔 회원 검색"
type CartMmbSrchReply_v2 struct {
	MmbList           []MmbForCartMmbSrch_v2 `json:"member_list"`                 //회원목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// MmbForCartMmbSrch_v2 회원목록
type MmbForCartMmbSrch_v2 struct {
	MmbNo            string `json:"member_number"`             //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"`   //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                  //닉네임
	CartMmbGrdNo     string `json:"cartl_member_grade_number"` //카르텔회원등급번호
	CartMmbGrdNm     string `json:"cartl_member_grade_name"`   //카르텔회원등급명
}

// CartPostSrchReply_v2 "CART-02-003	카르텔 게시물 검색"
type CartPostSrchReply_v2 struct {
	PostList          []PostForCartPostSrch_v2 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply   `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostForCartPostSrch_v2 게시물목록
type PostForCartPostSrch_v2 struct {
	BrdTypCd         string                    `json:"board_type_code"`         //게시판유형코드
	BrdNo            string                    `json:"board_number"`            //게시판번호
	BltnNo           string                    `json:"bulletin_number"`         //게시번호
	MmbNo            string                    `json:"member_number"`           //회원번호
	MmbStCd          string                    `json:"member_state_code"`       //회원상태코드
	BlkMmbYn         string                    `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string                    `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string                    `json:"nickname"`                //닉네임
	Ctt              string                    `json:"contents"`                //내용
	SymptyIconCd     string                    `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64                     `json:"sympaty_count"`           //공감수
	ComentCnt        int64                     `json:"comment_count"`           //댓글수
	Regdt            string                    `json:"registdate"`              //등록일
	PostListVotInfo                            //카르텔게시물투표정보
	PostFileList     []PostFileForCartPostSrch `json:"post_file_list"` //게시물파일목록
}

// PostNFileForCartPostSrch_v2 게시물과 파일
type PostNFileForCartPostSrch_v2 struct {
	CartPostRegId    string
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	BrdNo            string `json:"board_number"`            //게시판번호
	BltnNo           string `json:"bulletin_number"`         //게시번호
	MmbNo            string `json:"member_number"`           //회원번호
	MmbStCd          string `json:"member_state_code"`       //회원상태코드
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	Ctt              string `json:"contents"`                //내용
	FileApndYn       string `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	Regdt            string `json:"registdate"`              //등록일
	PostListVotInfo         //카르텔게시물투표정보
	ApndFileDvCd     string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl          string `json:"file_url"`               //파일URL
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// CartMainInfoInqReq_v2 "CART-03-001	카르텔 메인 정보 조회"
type CartMainInfoInqReq_v2 struct {
	MmbNo            string  `json:"member_number" binding:"required"` //회원번호
	CartListPage     PageReq `json:"cartl_list_page"`                  //카르텔목록페이지
	NrstPostListPage PageReq `json:"nrt_post_list_page"`               //최근게시물목록페이지
}
type CartMainInfoInqReply_v2 struct {
	RcmdCartList         []RcmdCartForCartMainInfoInq         `json:"recom_cartl_list"`          //추천카르텔목록
	MmbCartList          []MmbCartForCartMainInfoInq          `json:"member_cartl_list"`         //회원카르텔목록
	NtryCartNrstPostList []NtryCartNrstPostForCartMainInfoInq `json:"entry_cartl_nrt_post_list"` //가입카르텔최근게시물목록
}

// NtryCartNrstPostForCartMainInfoInq 가입 카르텔 최근 게시물
type NtryCartNrstPostForCartMainInfoInq struct {
	CartNo           string                    `json:"cartl_number"`            //카르텔번호
	CartNm           string                    `json:"cartl_name"`              //카르텔명
	BrdTypCd         string                    `json:"board_type_code"`         //게시판유형코드
	BrdNo            string                    `json:"board_number"`            //게시판번호
	BrdNm            string                    `json:"board_name"`              //게시판명
	BltnNo           string                    `json:"bulletin_number"`         //게시번호
	MmbNo            string                    `json:"member_number"`           //회원번호
	MmbStCd          string                    `json:"member_state_code"`       //회원상태코드
	BlkMmbYn         string                    `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string                    `json:"profle_nft_card_img_url"` //프로필nft카드이미지url
	Nick             string                    `json:"nickname"`                //닉네임
	Ctt              string                    `json:"contents"`                //내용
	FileApndYn       string                    `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string                    `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64                     `json:"sympaty_count"`           //공감수
	ComentCnt        int64                     `json:"comment_count"`           //댓글수
	Regdt            string                    `json:"registdate"`              //등록일
	PostListVotInfo                            //카르텔게시물투표정보
	PostFileList     []PostFileForCartPostSrch `json:"post_file_list"` //게시물파일목록
}

// NtryCartNrstPost 가입 카르텔 최근 게시물
type NtryCartNrstPost struct {
	CartRegId        string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`           //카르텔등록ID
	CartNo           string `json:"cartl_number"`                                                  //카르텔번호
	CartNm           string `json:"cartl_name"`                                                    //카르텔명
	CartBrdRegId     string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	BrdTypCd         string `json:"board_type_code"`                                               //게시판유형코드
	BrdNo            string `json:"board_number"`                                                  //게시판번호
	BrdNm            string `json:"board_name"`                                                    //게시판명
	CartPostRegId    string
	BltnNo           string `json:"bulletin_number"`         //게시번호
	MmbNo            string `json:"member_number"`           //회원번호
	MmbStCd          string `json:"member_state_code"`       //회원상태코드
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필nft카드이미지url
	Nick             string `json:"nickname"`                //닉네임
	Ctt              string `json:"contents"`                //내용
	FileApndYn       string `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	Regdt            string `json:"registdate"`              //등록일
	PostListVotInfo         //카르텔게시물투표정보
	ApndFileDvCd     string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl          string `json:"file_url"`               //파일URL
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// RcmdCartListInqReply_v2 "CART-03-002	추천 카르텔 목록 조회"
type RcmdCartListInqReply_v2 struct {
	RcmdCartList []RcmdCartForRcmdCartListInq `json:"recom_cartl_list"` //추천카르텔목록
}

// CartInfoInqReply_v2 "CART-04-001	카르텔 정보 조회"
type CartInfoInqReply_v2 struct {
	CartInfoForCartInfoInq
	NotiMttrList      []NotiMttrForCartInfoInq_v2 `json:"notice_mttrs_list"`           //공지사항목록
	PostList          []PostForCartInfoInq_v2     `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply      `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// NotiMttrForCartInfoInq_v2 공지사항목록
type NotiMttrForCartInfoInq_v2 struct {
	BrdTypCd        string `json:"board_type_code"`         //게시판유형코드
	BrdNo           string `json:"board_number"`            //게시판번호
	BltnNo          string `json:"bulletin_number"`         //게시번호
	PostMmbNo       string `json:"post_member_number"`      //게시회원번호
	PostMmbNick     string `json:"post_member_nickname"`    //게시물회원닉네임
	PostTitle       string `json:"post_title"`              //게시물제목
	NewPostYn       string `json:"new_post_fg"`             //신규게시물여부
	NotiMttrRegdt   string `json:"notice_mttrs_registdate"` //공지사항등록일
	PostListVotInfo        //카르텔게시물투표정보
}

// PostForCartInfoInq_v2 게시물목록
type PostForCartInfoInq_v2 struct {
	BrdTypCd         string                   `json:"board_type_code"`         //게시판유형코드
	BrdNo            string                   `json:"board_number"`            //게시판번호
	BltnNo           string                   `json:"bulletin_number"`         //게시번호
	PostMmbNo        string                   `json:"post_member_number"`      //게시회원번호
	PostMmbStCd      string                   `json:"post_member_state_code"`  //게시회원상태코드
	PostMmbNick      string                   `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string                   `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string                   `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Ctt              string                   `json:"contents"`                //내용
	SymptyIconCd     string                   `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64                    `json:"sympaty_count"`           //공감수
	ComentCnt        int64                    `json:"comment_count"`           //댓글수
	Regdt            string                   `json:"registdate"`              //등록일
	PostListVotInfo                           //카르텔게시물투표정보
	PostFileList     []PostFileForCartInfoInq `json:"post_file_list"` //게시물파일목록
}

// PostNFilesForCartInfoInq_v2 게시물과 첨부파일 목록
type PostNFilesForCartInfoInq_v2 struct {
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	BrdNo            string `json:"board_number"`            //게시판번호
	BltnNo           string `json:"bulletin_number"`         //게시번호
	PostMmbNo        string `json:"post_member_number"`      //게시회원번호
	PostMmbStCd      string `json:"post_member_state_code"`  //게시회원상태코드
	PostMmbNick      string `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Ctt              string `json:"contents"`                //내용
	FileApndYn       string `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	Regdt            string `json:"registdate"`              //등록일
	PostListVotInfo         //카르텔게시물투표정보
	ApndFileDvCd     string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl          string `json:"file_url"`               //파일URL
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// BltnAtclListInqReply_v2 "CART-04-002	게시물 목록 조회"
type BltnAtclListInqReply_v2 struct {
	PostList          []PostForBltnAtclListInq_v2 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply      `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostForBltnAtclListInq_v2 게시물목록
type PostForBltnAtclListInq_v2 struct {
	BrdNo           string                       `json:"board_number"`           //게시판번호
	BrdTypCd        string                       `json:"board_type_code"`        //게시판유형코드
	BltnNo          string                       `json:"bulletin_number"`        //게시번호
	PostMmbNo       string                       `json:"post_member_number"`     //게시회원번호
	PostMmbStCd     string                       `json:"post_member_state_code"` //게시회원상태코드
	PostMmbNick     string                       `json:"post_member_nickname"`   //게시물회원닉네임
	BlkMmbYn        string                       `json:"blok_member_fg"`         //차단회원여부
	Ctt             string                       `json:"contents"`               //내용
	SymptyIconCd    string                       `json:"sympaty_icon_code"`      //공감아이콘코드
	SymptyCnt       int64                        `json:"sympaty_count"`          //공감수
	ComentCnt       int64                        `json:"comment_count"`          //댓글수
	Regdt           string                       `json:"registdate"`             //등록일
	PostListVotInfo                              //카르텔게시물투표정보
	PostFileList    []PostFileForBltnAtclListInq `json:"post_file_list"`
}

// PostNFileForBltnAtclListInq_v2 게시물 목록
type PostNFileForBltnAtclListInq_v2 struct {
	PostRegId       string
	BrdNo           string `json:"board_number"`           //게시판번호
	BrdTypCd        string `json:"board_type_code"`        //게시판유형코드
	BltnNo          string `json:"bulletin_number"`        //게시번호
	PostMmbNo       string `json:"post_member_number"`     //게시회원번호
	PostMmbStCd     string `json:"post_member_state_code"` //게시회원상태코드
	PostMmbNick     string `json:"post_member_nickname"`   //게시물회원닉네임
	BlkMmbYn        string `json:"blok_member_fg"`         //차단회원여부
	Ctt             string `json:"contents"`               //내용
	SymptyIconCd    string `json:"sympaty_icon_code"`      //공감아이콘코드
	SymptyCnt       int64  `json:"sympaty_count"`          //공감수
	ComentCnt       int64  `json:"comment_count"`          //댓글수
	Regdt           string `json:"registdate"`             //등록일
	PostListVotInfo        //카르텔게시물투표정보
	FileApndYn      string `json:"file_appendix_fg"`       //파일첨부여부
	ApndFileDvCd    string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl         string `json:"file_url"`               //파일URL
	FileTotal       int    // 파일의 총 개수
	FileSeq         int    // 파일 순번
}

// CartMenuInqReply_v2 "CART-04-003	카르텔 메뉴 조회"
type CartMenuInqReply_v2 struct {
	ProfNftCrdImgUrl  string                      `json:"profle_nft_card_img_url"`     //프로필NFT카드이미지URL
	Nick              string                      `json:"nickname"`                    //닉네임
	CartMmbGrdNo      string                      `json:"cartl_member_grade_number"`   //카르텔회원등급번호
	CartMmbGrdNm      string                      `json:"cartl_member_grade_name"`     //카르텔회원등급명
	BrdList           []BrdNAuthForCartMenuInq_v2 `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply      `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdNAuthForCartMenuInq_v2 게시판목록
type BrdNAuthForCartMenuInq_v2 struct {
	BrdNo     string                   `json:"board_number"`      //게시판번호
	BrdTypCd  string                   `json:"board_type_code"`   //게시판유형코드
	BrdNm     string                   `json:"board_name"`        //게시판명
	BrdBkmkYn string                   `json:"board_bookmark_fg"` //게시판즐겨찾기여부
	BrdAuth   BrdAuthForCartMenuInq_v2 `json:"board_authority"`   //게시판권한
}

// BrdInfoForCartMenuInq_v2 게시판목록
type BrdInfoForCartMenuInq_v2 struct {
	BrdNo        string `json:"board_number"`              //게시판번호
	BrdTypCd     string `json:"board_type_code"`           //게시판유형코드
	BrdNm        string `json:"board_name"`                //게시판명
	BrdBkmkYn    string `json:"board_bookmark_fg"`         //게시판즐겨찾기여부
	CartMmbGrdNo string `json:"cartl_member_grade_number"` //카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name"`   //카르텔회원등급명
	RegYn        string `json:"reg_fg"`                    //등록여부
	InqYn        string `json:"inquiry_fg"`                //조회여부
	ChgYn        string `json:"change_fg"`                 //수정여부
	DelYn        string `json:"delete_fg"`                 //삭제여부
	MvgYn        string `json:"moving_fg"`                 //이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`        //관리자권한여부
}

// ProfileForCartMenuInq_v2 프로필 정보
type ProfileForCartMenuInq_v2 struct {
	CartNtryStCd     string `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"` //카르텔가입상태코드
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"`                              //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                                             //닉네임
	CartMmbGrdRegId  string `json:"cartl_member_grade_reg_id"`                            //카르텔회원등급등록ID
	CartMmbGrdNo     string `json:"cartl_member_grade_number"`                            //카르텔회원등급번호
	CartMmbGrdNm     string `json:"cartl_member_grade_name"`                              //카르텔회원등급명
}

// BrdAuthForCartMenuInq_v2 게시판권한
type BrdAuthForCartMenuInq_v2 = BrdAuthForReply

// CartMenuBkmkRegReply_v2 "CART-04-004	카르텔 메뉴 즐겨찾기 등록/해제 요청"
type CartMenuBkmkRegReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartIvtnMmbListInqReply_v2 "CART-05-001	 카르텔 초대 회원 목록 조회"
type CartIvtnMmbListInqReply_v2 struct {
	AllListCnt        string                     `json:"all_list_count"`              //전체목록수
	FrndListCnt       string                     `json:"friend_list_count"`           //친구목록수
	MmbListCnt        string                     `json:"member_list_count"`           //회원목록수
	MmbList           []MmbForCartIvtnMmbListInq `json:"member_list"`                 //회원목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply     `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartIvtnReqReply_v2 "CART-05-002	 카르텔 초대 요청"
type CartIvtnReqReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdListInqReply_v2 "CART-10-001	게시판 목록 조회"
type BrdListInqReply_v2 struct {
	BrdList           []BrdNAuthForBrdListInq_v2 `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply     `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdForBrdListInq_v2 게시판목록
type BrdForBrdListInq_v2 struct {
	BrdNo        string `json:"board_number"`              //게시판번호
	BrdTypCd     string `json:"board_type_code"`           //게시판유형코드
	BrdTypNm     string `json:"board_type_name"`           //게시판유형명
	BrdNm        string `json:"board_name"`                //게시판명
	CartMmbGrdNo string `json:"cartl_member_grade_number"` //카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name"`   //카르텔회원등급명
	RegYn        string `json:"reg_fg"`                    //등록여부
	InqYn        string `json:"inquiry_fg"`                //조회여부
	ChgYn        string `json:"change_fg"`                 //수정여부
	DelYn        string `json:"delete_fg"`                 //삭제여부
	MvgYn        string `json:"moving_fg"`                 //이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`        //관리자권한여부
}

// BrdNAuthForBrdListInq_v2 게시판목록
type BrdNAuthForBrdListInq_v2 struct {
	BrdNo    string                  `json:"board_number"`    //게시판번호
	BrdTypCd string                  `json:"board_type_code"` //게시판유형코드
	BrdTypNm string                  `json:"board_type_name"` //게시판유형명
	BrdNm    string                  `json:"board_name"`      //게시판명
	BrdAuth  BrdAuthForBrdListInq_v2 `json:"board_authority"` //게시판권한
}

// BrdAuthForBrdListInq_v2 게시판권한
type BrdAuthForBrdListInq_v2 = BrdAuthForReply

// BrdRegReq_v2 "CART-10-002	게시판 등록 요청"
type BrdRegReq_v2 struct {
	MmbNo     string                `json:"member_number" binding:"required"`    //회원번호
	CartNo    string                `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNm     string                `json:"board_name" binding:"required"`       //게시판명
	BrdRlseYn string                `json:"board_release_fg" binding:"required"` //게시판공개여부
	BrdAuth   []BrdAuthForBrdReg_v2 `json:"board_authority" binding:"omitempty"` //게시판권한
}
type BrdRegReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdAuthForBrdReg_v2 게시판권한
type BrdAuthForBrdReg_v2 = BrdAuthForReq

func (ba *BrdAuthForBrdReg_v2) InitBrdAuthForBrdReg_v2() {
	ba.CartMmbGrdNo = ""
	ba.RegYn = ""
	ba.InqYn = ""
	ba.ChgYn = ""
	ba.DelYn = ""
	ba.MvgYn = ""
	ba.AdmnAuthYn = ""
}

// BrdChgReq_v2 "CART-10-003	게시판 수정 요청"
type BrdChgReq_v2 struct {
	MmbNo     string                `json:"member_number" binding:"required"`    //회원번호
	CartNo    string                `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNo     string                `json:"board_number" binding:"required"`     //게시판번호
	BrdNm     string                `json:"board_name" binding:"required"`       //게시판명
	BrdRlseYn string                `json:"board_release_fg" binding:"required"` //게시판공개여부
	BrdAuth   []BrdAuthForBrdChg_v2 `json:"board_authority" binding:"omitempty"` //게시판권한
}
type BrdChgReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdAuthForBrdChg_v2 게시판권한
type BrdAuthForBrdChg_v2 = BrdAuthForReq

// BrdDelReply_v2 "CART-10-004	게시판 삭제 요청"
type BrdDelReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdAuthPlcyInqReply_v2 "CART-10-005	게시판 권한 정책 조회"
type BrdAuthPlcyInqReply_v2 struct {
	BrdAuths          []BrdAuthForBrdAuthPlcyInq_v2 `json:"board_authority"`             //게시판권한
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply        `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

type BrdAuthForBrdAuthPlcyInq_v2 = BrdAuthForReply

// BrdListIdxChgReply_v2 "CART-10-006 게시판	목록	순번	수정	요청"
type BrdListIdxChgReply_v2 struct {
	CartNo            string                         `json:"cartl_number"`                //카르텔번호
	BrdList           []BrdListForBrdListIdxChgReply `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply         `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostComentListInqReply_v2 "CART-15-001	댓글 목록 조회"
type PostComentListInqReply_v2 struct {
	ComentList        []ComentForPostComentListInq `json:"comment_list"`                //댓글목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostComentRegReply_v2 "CART-15-002	댓글 등록 요청"
type PostComentRegReply_v2 struct {
	ComentNo          string                 `json:"comment_number"`              //댓글번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostComentChgReply_v2 "CART-15-003	댓글 수정 요청"
type PostComentChgReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostComentDelReply_v2 "CART-15-004	댓글 삭제 요청"
type PostComentDelReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostComentDclReply_v2 "CART-15-005	댓글 신고 요청"
type PostComentDclReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostComentInfoInqReply_v2 CART-15-006	댓글 정보 조회
type PostComentInfoInqReply_v2 struct {
	ComentNo                  string                 `json:"comment_number"`                         //댓글번호
	UprComentNo               string                 `json:"upper_comment_number"`                   //상위댓글번호
	ComentMmbNo               string                 `json:"comment_member_number"`                  //댓글회원번호
	ComentMmbStCd             string                 `json:"comment_member_state_code"`              //댓글회원상태코드
	ComentMmbProfNftCrdImgUrl string                 `json:"comment_member_profle_nft_card_img_url"` //댓글회원프로필NFT카드이미지URL
	ComentMmbNick             string                 `json:"comment_member_nickname"`                //댓글회원닉네임
	ComentLvl                 int64                  `json:"comment_level"`                          //댓글레벨
	Coment                    string                 `json:"comment"`                                //댓글
	ComentImgUrl              string                 `json:"comment_img_url"`                        //댓글이미지URL
	ComentDelYn               string                 `json:"comment_delete_fg"`                      //댓글삭제여부
	BlkMmbYn                  string                 `json:"blok_member_fg"`                         //차단회원여부
	Regdt                     string                 `json:"registdate"`                             //등록일
	CartMmbGrdChgInfo         CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"`            //카르텔회원등급변경정보
}

// PostSymptyRegChgReply_v2 "CART-16-001	공감 등록/수정 요청"
type PostSymptyRegChgReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostSymptyInqReply_v2 "CART-16-002	공감 목록 조회"
type PostSymptyInqReply_v2 struct {
	SymptyList        []SymptyForPostSymptyInq `json:"sympaty_list"`                //공감목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply   `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// RegBrdInqReply_v2 "CART-17-001	등록용 게시판 목록 조회"
type RegBrdInqReply_v2 struct {
	BrdList           []BrdForRegBrdInq      `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostInfoInqReply_v2 "CART-17-002	게시물 정보 조회"
type PostInfoInqReply_v2 struct {
	BrdNo                   string                   `json:"board_number"`                        //게시판번호
	BrdTypCd                string                   `json:"board_type_code"`                     //게시판유형코드
	BltnNo                  string                   `json:"bulletin_number"`                     //게시번호
	PostCtt                 string                   `json:"post_contents"`                       //게시물내용
	PostMmbNo               string                   `json:"post_member_number"`                  //게시물회원번호
	PostMmbStCd             string                   `json:"post_member_state_code"`              //게시회원상태코드
	PostMmbProfNftCrdImgUrl string                   `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                   `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string                   `json:"post_registdate"`                     //게시물등록일
	FileApndYn              string                   `json:"file_appendix_fg"`                    //파일첨부여부
	PostListVotInfo                                  //카르텔게시물투표정보
	FileTotCnt              int64                    `json:"file_tot_count"`                  //파일총수
	ComentTotCnt            int64                    `json:"comment_tot_count"`               //댓글총수
	ComentWrtgYn            string                   `json:"comment_writing_fg"`              //댓글작성여부
	VotPtcnPpleCnt          int64                    `json:"vote_participation_people_count"` //투표참여인원수
	PostFileList            []PostFileForPostInfoInq `json:"post_file_list"`                  //게시물파일목록
	VotInfo                 VotInfoForPostInfoInq    `json:"vote_info"`                       //투표정보
	VotList                 []VotItemForPostInfoInq  `json:"vote_list"`                       //투표목록
	SymptyList              []SymptyForPostInfoInq   `json:"sympaty_list"`                    //공감목록
	ComentList              []ComentForPostInfoInq   `json:"comment_list"`                    //댓글목록
	CartMmbGrdChgInfo       CartMmbGrdInfoInqReply   `json:"cartl_member_grade_chg_info"`     //카르텔회원등급변경정보
}
type PostInfoForPostInfoInq_v2 struct {
	CartPostRegId           string
	CartPostStCd            string
	BrdNo                   string `json:"board_number"`                        //게시판번호
	BrdTypCd                string `json:"board_type_code"`                     //게시판유형코드
	BltnNo                  string `json:"bulletin_number"`                     //게시번호
	PostCtt                 string `json:"post_contents"`                       //게시물내용
	PostMmbNo               string `json:"post_member_number"`                  //게시물회원번호
	PostMmbStCd             string `json:"post_member_state_code"`              //게시회원상태코드
	PostMmbProfNftCrdImgUrl string `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string `json:"post_registdate"`                     //게시물등록일
	FileApndYn              string `json:"file_appendix_fg"`                    //파일첨부여부
	PostListVotInfo                //카르텔게시물투표정보
	FileTotCnt              int64  `json:"file_tot_count"`                  //파일총수
	ComentTotCnt            int64  `json:"comment_tot_count"`               //댓글총수
	ComentWrtgYn            string `json:"comment_writing_fg"`              //댓글작성여부
	BlkMmbYn                string `json:"blok_member_fg"`                  //차단회원여부
	VotPtcnPpleCnt          int64  `json:"vote_participation_people_count"` //투표참여인원수
}

// PostRegReply_v2 "CART-17-003	게시물 등록 요청"
type PostRegReply_v2 struct {
	BrdNo             string                 `json:"board_number"`                //게시판번호
	BrdTypCd          string                 `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostChgReply_v2 "CART-17-004	게시물 수정 요청"
type PostChgReply_v2 struct {
	BrdNo             string                 `json:"board_number"`                //게시판번호
	BrdTypCd          string                 `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostDelReply_v2 "CART-17-005	게시물 삭제 요청"
type PostDelReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostMvgReply_v2 "CART-17-006	게시물 이동 요청"
type PostMvgReply_v2 struct {
	MvgBrdNo          string                 `json:"moving_board_number"`         //이동게시판번호
	MvgBrdTypCd       string                 `json:"moving_board_type_code"`      //이동게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdInfoInqReply_v2 CART-17-007 게시판 정보 조회
type BrdInfoInqReply_v2 struct {
	BrdTypCd          string                  `json:"board_type_code"`             //게시판유형코드
	BrdTypNm          string                  `json:"board_type_name"`             //게시판유형명
	BrdNm             string                  `json:"board_name"`                  //게시판명
	BrdStCd           string                  `json:"board_state_code"`            //게시판상태코드
	BrdStNm           string                  `json:"board_state_name"`            //게시판상태명
	RlseYn            string                  `json:"release_fg"`                  //공개여부
	BrdAuth           BrdAuthForBrdInfoInq_v2 `json:"board_authority"`             //게시판권한
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply  `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdAuthForBrdInfoInq_v2 게시판권한
type BrdAuthForBrdInfoInq_v2 = BrdAuthForReply

// BrdPostListInqReply_v2 CART-17-008 게시판 게시물 목록 조회
type BrdPostListInqReply_v2 struct {
	PostList          []PostForBrdPostListInq_v2 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply     `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostForBrdPostListInq_v2 게시물목록
type PostForBrdPostListInq_v2 struct {
	BrdNo            string                      `json:"board_number"`            //게시판번호
	BrdTypCd         string                      `json:"board_type_code"`         //게시판유형코드
	BltnNo           string                      `json:"bulletin_number"`         //게시번호
	PostMmbNo        string                      `json:"post_member_number"`      //게시회원번호
	PostMmbStCd      string                      `json:"post_member_state_code"`  //게시회원상태코드
	PostMmbNick      string                      `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string                      `json:"blok_member_fg"`          //차단회원여부
	Ctt              string                      `json:"contents"`                //내용
	ProfNftCrdImgUrl string                      `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	SymptyIconCd     string                      `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64                       `json:"sympaty_count"`           //공감수
	ComentCnt        int64                       `json:"comment_count"`           //댓글수
	Regdt            string                      `json:"registdate"`              //등록일
	PostListVotInfo                              //카르텔게시물투표정보
	PostFileList     []PostFileForBrdPostListInq `json:"post_file_list"`
}

// PostNFileForBrdPostListInq_v2 게시물 목록
type PostNFileForBrdPostListInq_v2 struct {
	PostRegId        string
	BrdNo            string `json:"board_number"`            //게시판번호
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	BltnNo           string `json:"bulletin_number"`         //게시번호
	PostMmbNo        string `json:"post_member_number"`      //게시회원번호
	PostMmbStCd      string `json:"post_member_state_code"`  //게시회원상태코드
	PostMmbNick      string `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	Ctt              string `json:"contents"`                //내용
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	FileApndYn       string `json:"file_appendix_fg"`        //파일첨부여부
	Regdt            string `json:"registdate"`              //등록일
	PostListVotInfo         //카르텔게시물투표정보
	ApndFileDvCd     string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl          string `json:"file_url"`               //파일URL
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// PostDclReply_v2 "CART-17-009	게시물 신고 요청"
type PostDclReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartNotiMttrListInqReply_v2 "CART-19-001	공지사항 목록 조회"
type CartNotiMttrListInqReply_v2 struct {
	PostList          []PostForCartNotiMttrListInq_v2 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply          `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostForCartNotiMttrListInq_v2 게시물목록
type PostForCartNotiMttrListInq_v2 struct {
	BrdNo           string                           `json:"board_number"`       //게시판번호
	BrdTypCd        string                           `json:"board_type_code"`    //게시판유형코드
	BltnNo          string                           `json:"bulletin_number"`    //게시번호
	PostMmbNo       string                           `json:"post_member_number"` //게시회원번호
	PostTitle       string                           `json:"post_title"`         //게시물제목
	PostCtt         string                           `json:"post_contents"`      //게시물내용
	ComentCnt       int64                            `json:"comment_count"`      //댓글수
	Regdt           string                           `json:"registdate"`         //등록일
	PostListVotInfo                                  //카르텔게시물투표정보
	PostFileList    []PostFileForCartNotiMttrListInq `json:"post_file_list"`  //게시물파일목록
	BrdAuth         BrdAuthForCartNotiMttrListInq_v2 `json:"board_authority"` //게시판권한
}

// PostNFileForCartNotiMttrListInq_v2 게시물과 파일
type PostNFileForCartNotiMttrListInq_v2 struct {
	CartPostRegId   string
	BrdNo           string `json:"board_number"`       //게시판번호
	BrdTypCd        string `json:"board_type_code"`    //게시판유형코드
	BltnNo          string `json:"bulletin_number"`    //게시번호
	PostMmbNo       string `json:"post_member_number"` //게시회원번호
	PostTitle       string `json:"post_title"`         //게시물제목
	PostCtt         string `json:"post_contents"`      //게시물내용
	FileApndYn      string `json:"file_appendix_fg"`   //파일첨부여부
	ComentCnt       int64  `json:"comment_count"`      //댓글수
	Regdt           string `json:"registdate"`         //등록일
	PostListVotInfo        //카르텔게시물투표정보
	BrdAuthForCartNotiMttrListInq_v2
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
	FileTotal    int    // 파일의 총 개수
	FileSeq      int    // 파일 순번
}

type BrdAuthForCartNotiMttrListInq_v2 = BrdAuthForReply

// CartNotiMttrInfoInqReply_v2 "CART-19-002	 공지사항 정보 조회"
type CartNotiMttrInfoInqReply_v2 struct {
	BrdNo                   string                           `json:"board_number"`                        //게시판번호
	BrdTypCd                string                           `json:"board_type_code"`                     //게시판유형코드
	BltnNo                  string                           `json:"bulletin_number"`                     //게시번호
	PostTitle               string                           `json:"post_title"`                          //게시물제목
	PostCtt                 string                           `json:"post_contents"`                       //게시물내용
	PostMmbNo               string                           `json:"post_member_number"`                  //게시물회원번호
	PostMmbProfNftCrdImgUrl string                           `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                           `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string                           `json:"post_registdate"`                     //게시물등록일
	FileApndYn              string                           `json:"file_appendix_fg"`                    //파일첨부여부
	PostListVotInfo                                          //카르텔게시물투표정보
	FileTotCnt              int64                            `json:"file_tot_count"`                  //파일총수
	ComentTotCnt            int64                            `json:"comment_tot_count"`               //댓글총수
	ComentWrtgYn            string                           `json:"comment_writing_fg"`              //댓글작성여부
	VotPtcnPpleCnt          int64                            `json:"vote_participation_people_count"` //투표참여인원수
	PostFileList            []PostFileForCartNotiMttrInfoInq `json:"post_file_list"`                  //게시물파일목록
	VotInfo                 VotInfoForCartNotiMttrInfoInq    `json:"vote_info"`                       //투표정보
	VotList                 []VotForCartNotiMttrInfoInq      `json:"vote_list"`                       //투표목록
	SymptyList              []SymptyForCartNotiMttrInfoInq   `json:"sympaty_list"`                    //공감목록
	ComentList              []ComentForCartNotiMttrInfoInq   `json:"comment_list"`                    //댓글목록
	CartMmbGrdChgInfo       CartMmbGrdInfoInqReply           `json:"cartl_member_grade_chg_info"`     //카르텔회원등급변경정보
}
type NoticemttrsInfoForCartNotiMttrInfoInq_v2 struct {
	CartPostRegId           string
	CartPostStCd            string
	BrdNo                   string `json:"board_number"`                             //게시판번호
	BrdTypCd                string `json:"board_type_code"`                          //게시판유형코드
	BrdStCd                 string `json:"board_state_code" gorm:"column:brd_st_cd"` //게시판상태코드
	BltnNo                  string `json:"bulletin_number"`                          //게시번호
	PostTitle               string `json:"post_title"`                               //게시물제목
	PostCtt                 string `json:"post_contents"`                            //게시물내용
	PostMmbNo               string `json:"post_member_number"`                       //게시물회원번호
	PostMmbProfNftCrdImgUrl string `json:"post_member_profle_nft_card_img_url"`      //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string `json:"post_member_nickname"`                     //게시물회원닉네임
	PostRegdt               string `json:"post_registdate"`                          //게시물등록일
	FileApndYn              string `json:"file_appendix_fg"`                         //파일첨부여부
	PostListVotInfo                //카르텔게시물투표정보
	FileTotCnt              int64  `json:"file_tot_count"`                  //파일총수
	ComentTotCnt            int64  `json:"comment_tot_count"`               //댓글총수
	ComentWrtgYn            string `json:"comment_writing_fg"`              //댓글작성여부
	VotPtcnPpleCnt          int64  `json:"vote_participation_people_count"` //투표참여인원수
}

// CartNotiMttrRegReply_v2 "CART-19-003	 공지사항 등록 요청"
type CartNotiMttrRegReply_v2 struct {
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartNotiMttrChgReply_v2 "CART-19-004	 공지사항 수정 요청"
type CartNotiMttrChgReply_v2 struct {
	BrdNo             string                 `json:"board_number"`                //게시판번호
	BrdTypCd          string                 `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartNotiMttrDelReply_v2 "CART-19-005	 공지사항 삭제 요청"
type CartNotiMttrDelReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// OnlneCherListInqReply_v2 "CART-20-001	한줄응원 목록 조회"
type OnlneCherListInqReply_v2 struct {
	PostList          []PostForOnlneCherListInq `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply    `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// OnlneCherInfoInqReply_v2 "CART-20-002	한줄응원 정보 조회"
type OnlneCherInfoInqReply_v2 struct {
	BrdNo                   string                      `json:"board_number"`                        //게시판번호
	BrdTypCd                string                      `json:"board_type_code"`                     //게시판유형코드
	BltnNo                  string                      `json:"bulletin_number"`                     //게시번호
	PostCtt                 string                      `json:"post_contents"`                       //게시물내용
	PostMmbNo               string                      `json:"post_member_number"`                  //게시물회원번호
	PostMmbStCd             string                      `json:"post_member_state_code"`              //게시회원상태코드
	PostMmbProfNftCrdImgUrl string                      `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                      `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string                      `json:"post_registdate"`                     //게시물등록일
	ComentTotCnt            int64                       `json:"comment_tot_count"`                   //댓글총수
	SymptyList              []SymptyForOnlneCherInfoInq `json:"sympaty_list"`                        //공감목록
	ComentList              []ComentForOnlneCherInfoInq `json:"comment_list"`                        //댓글목록
	CartMmbGrdChgInfo       CartMmbGrdInfoInqReply      `json:"cartl_member_grade_chg_info"`         //카르텔회원등급변경정보
}

// OnlneCherRegReply_v2 "CART-20-003	한줄응원 등록 요청"
type OnlneCherRegReply_v2 struct {
	BrdNo             string                 `json:"board_number"`                //게시판번호
	BrdTypCd          string                 `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// OnlneCherChgReply_v2 "CART-20-004	한줄응원 수정 요청"
type OnlneCherChgReply_v2 struct {
	BrdNo             string                 `json:"board_number"`                //게시판번호
	BrdTypCd          string                 `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// OnlneCherDelReply_v2 "CART-20-005	한줄응원 삭제 요청"
type OnlneCherDelReply_v2 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartMmbGrdInfoInqReq : CART-25-002	카르텔 회원 등급정보 조회
type CartMmbGrdInfoInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}
type CartMmbGrdInfoInqReply struct {
	ChgYn           string `json:"chg_fg"`                        //변경여부
	ChgCartMmbDvCd  string `json:"chg_cartl_member_div_code"`     //카르텔회원구분코드
	ChgCartMmbGrdNo string `json:"chg_cartl_member_grade_number"` //변경카르텔회원등급번호
	ChgCartMmbGrdNm string `json:"chg_cartl_member_grade_name"`   //변경카르텔회원등급명
}
