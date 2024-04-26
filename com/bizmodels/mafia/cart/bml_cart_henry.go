package cart

import (
	bmlcommon "bcapi/com/bizmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"database/sql"
	"github.com/shopspring/decimal"
	"net/http"
	"time"
)

// 카르텔 전, 후처리를 위한 구조체
type CartCommonResponse struct {
	// 등급갱신을 위한 정보
	CartNo string `json:"cartl_number"` // 카르텔번호

	// 서비스 반환정보
	Reply        interface{} `json:"reply"`         // 서비스에서 반환된 결과 데이터
	ResultFlag   bool        `json:"result_flag"`   // 서비스에서의 성공여부 반환
	ErrorCode    string      `json:"error_code"`    // 서비스에서 반환된 에러코드
	ErrorMessage string      `json:"error_message"` // 서비스에서 반환된 에러코드의 메시지

	// http response 정보
	ResponseHttpCode int                    `json:"response_http_code"` // Response HTTP code
	ResponseData     map[string]interface{} `json:"response_d"`         // 응답 D
}

func (r *CartCommonResponse) Init() {
	r.CartNo = ""
	r.Reply = nil
	r.ResultFlag = false
	r.ErrorCode = ""
	r.ErrorMessage = ""
	r.ResponseHttpCode = 0
	r.ResponseData = nil
}

// CartNBrd 카르텔, 게시판
type CartNBrd struct {
	CartRegId        string    `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`           // 카르텔등록ID
	CartNo           string    `json:"cartl_number" gorm:"column:cart_no"`                            // 카르텔번호
	CartNm           string    `json:"cartl_name" gorm:"column:cart_nm"`                              // 카르텔명
	CartStCd         string    `json:"cartl_state_code" gorm:"column:cart_st_cd"`                     // 카르텔상태코드
	CartCredt        time.Time `json:"cartl_creatdate" gorm:"column:cart_credt"`                      // 카르텔생성일
	CurMmbCnt        int64     `json:"current_member_count" gorm:"column:cur_mmb_cnt"`                // 현재회원수
	CartDestn        string    `json:"cartl_desctn" gorm:"column:cart_destn"`                         // 카르텔설명
	CncrnSphrCd      string    `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`               // 관심분야코드
	CartLvlCd        string    `json:"cartl_level_code" gorm:"column:cart_lvl_cd"`                    // 카르텔레벨코드
	NtryApvYn        string    `json:"entry_approval_fg" gorm:"column:ntry_apv_yn"`                   // 가입승인여부
	CartBrdRegId     string    `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` // 카르텔게시판등록ID
	BrdTypCd         string    `json:"board_type_code" gorm:"column:brd_typ_cd"`                      // 게시판유형코드
	BrdNo            string    `json:"board_number" gorm:"column:brd_no"`                             // 게시판번호
	BrdNm            string    `json:"board_name" gorm:"column:brd_nm"`                               // 게시판명
	BrdStCd          string    `json:"board_state_code" gorm:"column:brd_st_cd"`                      // 게시판상태코드
	ApndImgFileCnt   int64     `json:"appendix_img_file_count" gorm:"column:apnd_img_file_cnt"`       // 첨부이미지파일수
	ApndVideoFileCnt int64     `json:"appendix_video_file_count" gorm:"column:apnd_video_file_cnt"`   // 첨부동영상파일수
	SrtSeq           int64     `json:"sort_seqen" gorm:"column:srt_seq"`                              // 정렬순서
	RlseYn           string    `json:"release_fg" gorm:"column:rlse_yn"`                              // 공개여부
}

// CartNBrdNPost 카르텔, 게시판, 게시물
type CartNBrdNPost struct {
	CartRegId        string    `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`           // 카르텔등록ID
	CartNo           string    `json:"cartl_number" gorm:"column:cart_no"`                            // 카르텔번호
	CartNm           string    `json:"cartl_name" gorm:"column:cart_nm"`                              // 카르텔명
	CartStCd         string    `json:"cartl_state_code" gorm:"column:cart_st_cd"`                     // 카르텔상태코드
	CartCredt        time.Time `json:"cartl_creatdate" gorm:"column:cart_credt"`                      // 카르텔생성일
	CurMmbCnt        int64     `json:"current_member_count" gorm:"column:cur_mmb_cnt"`                // 현재회원수
	CartDestn        string    `json:"cartl_desctn" gorm:"column:cart_destn"`                         // 카르텔설명
	CncrnSphrCd      string    `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`               // 관심분야코드
	CartLvlCd        string    `json:"cartl_level_code" gorm:"column:cart_lvl_cd"`                    // 카르텔레벨코드
	NtryApvYn        string    `json:"entry_approval_fg" gorm:"column:ntry_apv_yn"`                   // 가입승인여부
	CartBrdRegId     string    `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` // 카르텔게시판등록ID
	BrdTypCd         string    `json:"board_type_code" gorm:"column:brd_typ_cd"`                      // 게시판유형코드
	BrdNo            string    `json:"board_number" gorm:"column:brd_no"`                             // 게시판번호
	BrdNm            string    `json:"board_name" gorm:"column:brd_nm"`                               // 게시판명
	BrdStCd          string    `json:"board_state_code" gorm:"column:brd_st_cd"`                      // 게시판상태코드
	ApndImgFileCnt   int64     `json:"appendix_img_file_count" gorm:"column:apnd_img_file_cnt"`       // 첨부이미지파일수
	ApndVideoFileCnt int64     `json:"appendix_video_file_count" gorm:"column:apnd_video_file_cnt"`   // 첨부동영상파일수
	SrtSeq           int64     `json:"sort_seqen" gorm:"column:srt_seq"`                              // 정렬순서
	RlseYn           string    `json:"release_fg" gorm:"column:rlse_yn"`                              // 공개여부
}

// CartNBrd 게시판 및 회원의 카르텔가입정보
type CartNVotBrd struct {
	CartRegId       string    `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`                    // 카르텔등록ID
	CartNo          string    `json:"cartl_number" gorm:"column:cart_no"`                                     // 카르텔번호
	CartNm          string    `json:"cartl_name" gorm:"column:cart_nm"`                                       // 카르텔명
	CartStCd        string    `json:"cartl_state_code" gorm:"column:cart_st_cd"`                              // 카르텔상태코드
	CartCredt       time.Time `json:"cartl_creatdate" gorm:"column:cart_credt"`                               // 카르텔생성일
	CurMmbCnt       int64     `json:"current_member_count" gorm:"column:cur_mmb_cnt"`                         // 현재회원수
	CartDestn       string    `json:"cartl_desctn" gorm:"column:cart_destn"`                                  // 카르텔설명
	CncrnSphrCd     string    `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`                        // 관심분야코드
	CartLvlCd       string    `json:"cartl_level_code" gorm:"column:cart_lvl_cd"`                             // 카르텔레벨코드
	NtryApvYn       string    `json:"entry_approval_fg" gorm:"column:ntry_apv_yn"`                            // 가입승인여부
	CartVotBrdRegId string    `json:"cartl_vote_board_reg_id" gorm:"primary_key; column:cart_vot_brd_reg_id"` //카르텔투표게시판등록ID
	//CartRegId       string         `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                 //카르텔등록ID
	CartVotBrdNo   string `json:"cartl_vote_board_number" gorm:"column:cart_vot_brd_no"`        //카르텔투표게시판번호
	BrdNm          string `json:"board_name" gorm:"column:brd_nm"`                              //게시판명
	CartVotBrdStCd string `json:"cartl_vote_board_state_code" gorm:"column:cart_vot_brd_st_cd"` //카르텔투표게시판상태코드
	RlseYn         string `json:"release_fg" gorm:"column:rlse_yn"`                             //공개여부
	SrtSeq         int64  `json:"sort_seqen" gorm:"column:srt_seq"`                             //정렬순서
}

// CartNBrdNEnty 게시판 및 회원의 카르텔가입정보
type CartNBrdNEnty struct {
	CartNBrd
	MmbRegId          string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`             // 회원등록ID
	CartNtryStCd      string         `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`            // 카르텔가입상태코드
	NtryReqdt         time.Time      `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                      // 가입요청일
	NtryAprdt         sql.NullTime   `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                         // 가입승인일
	StopStrdt         sql.NullTime   `json:"stop_startdt" gorm:"column:stop_strdt"`                           // 정지시작일
	StopEnddt         sql.NullTime   `json:"stop_enddate" gorm:"column:stop_enddt"`                           // 정지종료일
	StopReledt        sql.NullTime   `json:"stop_relesdate" gorm:"column:stop_reledt"`                        // 정지해제일
	Wtddt             sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                     // 탈퇴일
	CartAcqsScor      int64          `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`            // 카르텔취득점수
	NotiNotcYn        string         `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                       // 공지글알림여부
	ComentNotcYn      string         `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                    // 댓글알림여부
	CartMmbGrdCd      string         `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"`           // 카르텔회원등급코드
	UndbosAppottStCd  sql.NullString `json:"undrbos_appoitm_state_code" gorm:"column:undbos_appott_st_cd"`    // 언더보스임명상태코드
	UndbosAuthRegdt   sql.NullTime   `json:"undrbos_authority_registdate" gorm:"column:undbos_auth_regdt"`    // 언더보스권한등록일
	UndbosAuthDtdissl sql.NullTime   `json:"undrbos_authority_datedismsal" gorm:"column:undbos_auth_dtdissl"` // 언더보스권한해임일
	UndbosNftCrdRegId string         `json:"undrbos_nft_card_reg_id" gorm:"column:undbos_nft_crd_reg_id"`     // 언더보스NFT카드등록ID
	VistTcnt          int64          `json:"visit_times_count" gorm:"column:vist_tcnt"`                       // 방문횟수
	NrstVistdt        sql.NullTime   `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`                         // 최근방문일
	Reg               string         `json:"reg" gorm:"column:reg"`                                           // 등록
	Inq               string         `json:"inquiry" gorm:"column:inq"`                                       // 조회
	Chg               string         `json:"change" gorm:"column:chg"`                                        // 수정
	Del               string         `json:"delete" gorm:"column:del"`                                        // 삭제
	Mvg               string         `json:"moving" gorm:"column:mvg"`                                        // 이동
	AdmnAuthYn        string         `json:"admin_authority_fg" binding:"required"`                           // 관리자권한여부
}

// CartNEnty 게시판 및 회원의 카르텔가입정보
type CartNEnty struct {
	CartRegId   string         `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"` // 카르텔등록ID
	CartNo      string         `json:"cartl_number" gorm:"column:cart_no"`                  // 카르텔번호
	CartNm      string         `json:"cartl_name" gorm:"column:cart_nm"`                    // 카르텔명
	CartStCd    string         `json:"cartl_state_code" gorm:"column:cart_st_cd"`           // 카르텔상태코드
	CartCredt   time.Time      `json:"cartl_creatdate" gorm:"column:cart_credt"`            // 카르텔생성일
	CurMmbCnt   int64          `json:"current_member_count" gorm:"column:cur_mmb_cnt"`      // 현재회원수
	CartDestn   string         `json:"cartl_desctn" gorm:"column:cart_destn"`               // 카르텔설명
	CncrnSphrCd string         `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`     // 관심분야코드
	CartLvlCd   string         `json:"cartl_level_code" gorm:"column:cart_lvl_cd"`          // 카르텔레벨코드
	NtryApvYn   string         `json:"entry_approval_fg" gorm:"column:ntry_apv_yn"`         // 가입승인여부
	NftCrdRegId string         `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`        // NFT카드등록ID
	Regdt       time.Time      `json:"registdate" gorm:"column:regdt"`                      // 등록일
	Regr        string         `json:"regusr" gorm:"column:regr"`                           // 등록자
	Moddt       sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         // 수정일
	Modifr      sql.NullString `json:"modusr" gorm:"column:modifr"`                         // 수정자

	MmbRegId          string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`             // 회원등록ID
	CartNtryStCd      string         `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`            // 카르텔가입상태코드
	NtryReqdt         time.Time      `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                      // 가입요청일
	NtryAprdt         sql.NullTime   `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                         // 가입승인일
	StopStrdt         sql.NullTime   `json:"stop_startdt" gorm:"column:stop_strdt"`                           // 정지시작일
	StopEnddt         sql.NullTime   `json:"stop_enddate" gorm:"column:stop_enddt"`                           // 정지종료일
	StopReledt        sql.NullTime   `json:"stop_relesdate" gorm:"column:stop_reledt"`                        // 정지해제일
	Wtddt             sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                     // 탈퇴일
	CartAcqsScor      int64          `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`            // 카르텔취득점수
	NotiNotcYn        string         `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                       // 공지글알림여부
	ComentNotcYn      string         `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                    // 댓글알림여부
	CartMmbGrdCd      string         `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"`           // 카르텔회원등급코드
	UndbosAppottStCd  sql.NullString `json:"undrbos_appoitm_state_code" gorm:"column:undbos_appott_st_cd"`    // 언더보스임명상태코드
	UndbosAuthRegdt   sql.NullTime   `json:"undrbos_authority_registdate" gorm:"column:undbos_auth_regdt"`    // 언더보스권한등록일
	UndbosAuthDtdissl sql.NullTime   `json:"undrbos_authority_datedismsal" gorm:"column:undbos_auth_dtdissl"` // 언더보스권한해임일
	UndbosNftCrdRegId string         `json:"undrbos_nft_card_reg_id" gorm:"column:undbos_nft_crd_reg_id"`     // 언더보스NFT카드등록ID
	VistTcnt          int64          `json:"visit_times_count" gorm:"column:vist_tcnt"`                       // 방문횟수
	NrstVistdt        sql.NullTime   `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`                         // 최근방문일

	MmbNo    string    `json:"member_number" gorm:"column:mmb_no"`        // 회원번호
	MmbStCd  string    `json:"member_state_code" gorm:"column:mmb_st_cd"` // 회원상태코드
	MmbWtddt time.Time `json:"mmb_withddt" gorm:"column:mmb_wtddt"`       // 탈퇴일

	Reg        string `json:"reg" gorm:"column:reg"`                 // 등록
	Inq        string `json:"inquiry" gorm:"column:inq"`             // 조회
	Chg        string `json:"change" gorm:"column:chg"`              // 수정
	Del        string `json:"delete" gorm:"column:del"`              // 삭제
	Mvg        string `json:"moving" gorm:"column:mvg"`              // 이동
	AdmnAuthYn string `json:"admin_authority_fg" binding:"required"` // 관리자권한여부
}

func (cne *CartNEnty) InitCartNEnty() {
	cne.CartRegId = ""
	cne.CartNo = ""
	cne.CartNm = ""
	cne.CartStCd = ""
	cne.CartCredt = time.Time{}
	cne.CurMmbCnt = int64(0)
	cne.CartDestn = ""
	cne.CncrnSphrCd = ""
	cne.CartLvlCd = ""
	cne.NtryApvYn = ""
	cne.NftCrdRegId = ""
	cne.Regdt = time.Time{}
	cne.Regr = ""
	cne.Moddt = sql.NullTime{}
	cne.Modifr = sql.NullString{}

	cne.MmbRegId = ""
	cne.CartNtryStCd = ""
	cne.NtryReqdt = time.Time{}
	cne.NtryAprdt = sql.NullTime{}
	cne.StopStrdt = sql.NullTime{}
	cne.StopEnddt = sql.NullTime{}
	cne.StopReledt = sql.NullTime{}
	cne.Wtddt = sql.NullTime{}
	cne.CartAcqsScor = int64(0)
	cne.NotiNotcYn = ""
	cne.ComentNotcYn = ""
	cne.CartMmbGrdCd = ""
	cne.UndbosAppottStCd = sql.NullString{}
	cne.UndbosAuthRegdt = sql.NullTime{}
	cne.UndbosAuthDtdissl = sql.NullTime{}
	cne.UndbosNftCrdRegId = ""
	cne.VistTcnt = int64(0)
	cne.NrstVistdt = sql.NullTime{}

	cne.MmbNo = ""
	cne.MmbStCd = ""
	cne.MmbWtddt = time.Time{}

	cne.Reg = ""
	cne.Inq = ""
	cne.Chg = ""
	cne.Del = ""
	cne.Mvg = ""
	cne.AdmnAuthYn = ""
}

// CartNBrdNEntyV110 게시판 및 회원의 카르텔가입정보
type CartNBrdNEntyV110 struct {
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
	AutoRegYn        string `json:"automation_reg_fg" gorm:"column:auto_reg_yn"`                 // 자동등록여부

	//CartRegId       string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`  //카르텔등록ID
	MmbRegId        string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                      //회원등록ID
	CartMmbGrdRegId string       `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` //카르텔회원등급등록ID
	CartNtryStCd    string       `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`                     //카르텔가입상태코드
	NtryReqdt       time.Time    `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                               //가입요청일
	NtryAprdt       sql.NullTime `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                                  //가입승인일
	StopStrdt       sql.NullTime `json:"stop_startdt" gorm:"column:stop_strdt"`                                    //정지시작일
	StopEnddt       sql.NullTime `json:"stop_enddate" gorm:"column:stop_enddt"`                                    //정지종료일
	StopReledt      sql.NullTime `json:"stop_relesdate" gorm:"column:stop_reledt"`                                 //정지해제일
	Wtddt           sql.NullTime `json:"withddt" gorm:"column:wtddt"`                                              //탈퇴일
	CartAcqsScor    int64        `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`                     //카르텔취득점수
	NotiNotcYn      string       `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                                //공지글알림여부
	ComentNotcYn    string       `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                             //댓글알림여부
	VistTcnt        int64        `json:"visit_times_count" gorm:"column:vist_tcnt"`                                //방문횟수
	NrstVistdt      sql.NullTime `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`                                  //최근방문일

	CartMmbDvCd  string `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`      //카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number" gorm:"column:cart_mmb_grd_no"` //카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`   //카르텔회원등급명
	UseYn        string `json:"use_fg" gorm:"column:use_yn"`                             //사용여부
	BaseAuthYn   string `json:"base_authority_fg" gorm:"column:base_auth_yn"`            //기본권한여부
	AuthSeq      int64  `json:"authority_seqen" gorm:"column:auth_seq"`                  //권한순서
	NftHoldQnt   int64  `json:"nft_holding_quantity" gorm:"column:nft_hold_qnt"`         //NFT보유수량
	Scor         int64  `json:"score" gorm:"column:scor"`                                // 점수

	//CartBrdRegId    string       `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"`            //카르텔게시판등록ID
	//CartMmbGrdRegId string       `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` //카르텔회원등급등록ID
	Reg        string `json:"reg" gorm:"column:reg"`                         //등록
	Inq        string `json:"inquiry" gorm:"column:inq"`                     //조회
	Chg        string `json:"change" gorm:"column:chg"`                      //수정
	Del        string `json:"delete" gorm:"column:del"`                      //삭제
	Mvg        string `json:"moving" gorm:"column:mvg"`                      //이동
	AdmnAuthYn string `json:"admin_authority_fg" gorm:"column:admn_auth_yn"` //관리자권한여부

	AdminAppottStCd   string    `json:"admin_appoitm_state_code" gorm:"column:admin_appott_st_cd"`           //운영자임명상태코드
	AdminAuthRegdt    time.Time `json:"admin_authority_registdate" gorm:"column:admin_auth_regdt"`           //운영자권한등록일
	AdminAuthDtdissl  time.Time `json:"admin_authority_datedismsal" gorm:"column:admin_auth_dtdissl"`        //운영자권한해임일
	CartAllAuthYn     string    `json:"cartl_all_authority_fg" gorm:"column:cart_all_auth_yn"`               //카르텔전체권한여부
	CartAdminMgntYn   string    `json:"cartl_admin_mangement_fg" gorm:"column:cart_admin_mgnt_yn"`           //카르텔운영자관리여부
	CartMmbMgntYn     string    `json:"cartl_member_mangement_fg" gorm:"column:cart_mmb_mgnt_yn"`            //카르텔회원관리여부
	CartNotiMttrRegYn string    `json:"cartl_notice_mttrs_reg_fg" gorm:"column:cart_noti_mttr_reg_yn"`       //카르텔공지사항등록여부
	CartBrdCreYn      string    `json:"cartl_board_creation_fg" gorm:"column:cart_brd_cre_yn"`               //카르텔게시판생성여부
	CartMmbGrdMgntYn  string    `json:"cartl_member_grade_mangement_fg" gorm:"column:cart_mmb_grd_mgnt_yn"`  //카르텔회원등급관리여부
	CartSscrpBrdCreYn string    `json:"cartl_subscrp_board_creation_fg" gorm:"column:cart_sscrp_brd_cre_yn"` // 카르텔구독게시판생성여부

	MmbNo    string    `json:"member_number" gorm:"column:mmb_no"` //회원번호
	MmbStCd  string    `json:"member_state_code" gorm:"column:mmb_st_cd"`
	MmbWtddt time.Time `json:"mmb_withddt" gorm:"column:mmb_wtddt"` //탈퇴일

	SscrpPlanRegId string `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	//CartRegId      int64  `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                           //카르텔등록ID
	SscrpPlanNo    string `json:"subscrp_plan_number" gorm:"column:sscrp_plan_no"`        //구독플랜번호
	SscrpPlanNm    string `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`          //구독플랜명
	SscrpPlanDestn string `json:"subscrp_plan_desctn" gorm:"column:sscrp_plan_destn"`     //구독플랜설명
	SscrpPlanLvl   int64  `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`        //구독플랜레벨
	SscrpPlanStCd  string `json:"subscrp_plan_state_code" gorm:"column:sscrp_plan_st_cd"` //구독플랜상태코드
	SscrpMmsCnt    int64  `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`       //구독개월수
	SscrpAmt       int64  `json:"subscrp_amount" gorm:"column:sscrp_amt"`                 //구독금액

	//MmbRegId       string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`              //회원등록ID
	//SscrpPlanRegId string    `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	MmbSscrpStCd   string    `json:"member_subscrp_state_code" gorm:"column:mmb_sscrp_st_cd"` //회원구독상태코드
	Strdt          time.Time `json:"startdt" gorm:"column:strdt"`                             //시작일
	Enddt          time.Time `json:"enddate" gorm:"column:enddt"`                             //종료일
	SscrpPlanChgCd string    `json:"subscrp_plan_chg_code" gorm:"column:sscrp_plan_chg_cd"`   //구독플랜변경코드
}

// CartNEntyV110 게시판 및 회원의 카르텔가입정보
type CartNEntyV110 struct {
	dbmlmafiacart.Cart

	//CartRegId       string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`  //카르텔등록ID
	MmbRegId        string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                      //회원등록ID
	CartMmbGrdRegId string       `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` //카르텔회원등급등록ID
	CartNtryStCd    string       `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`                     //카르텔가입상태코드
	NtryReqdt       time.Time    `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                               //가입요청일
	NtryAprdt       sql.NullTime `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                                  //가입승인일
	StopStrdt       sql.NullTime `json:"stop_startdt" gorm:"column:stop_strdt"`                                    //정지시작일
	StopEnddt       sql.NullTime `json:"stop_enddate" gorm:"column:stop_enddt"`                                    //정지종료일
	StopReledt      sql.NullTime `json:"stop_relesdate" gorm:"column:stop_reledt"`                                 //정지해제일
	Wtddt           sql.NullTime `json:"withddt" gorm:"column:wtddt"`                                              //탈퇴일
	CartAcqsScor    int64        `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`                     //카르텔취득점수
	NotiNotcYn      string       `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                                //공지글알림여부
	ComentNotcYn    string       `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                             //댓글알림여부
	VistTcnt        int64        `json:"visit_times_count" gorm:"column:vist_tcnt"`                                //방문횟수
	NrstVistdt      sql.NullTime `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`                                  //최근방문일

	CartMmbDvCd  string `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`      //카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number" gorm:"column:cart_mmb_grd_no"` //카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`   //카르텔회원등급명
	UseYn        string `json:"use_fg" gorm:"column:use_yn"`                             //사용여부
	BaseAuthYn   string `json:"base_authority_fg" gorm:"column:base_auth_yn"`            //기본권한여부
	AuthSeq      int64  `json:"authority_seqen" gorm:"column:auth_seq"`                  //권한순서
	NftHoldQnt   int64  `json:"nft_holding_quantity" gorm:"column:nft_hold_qnt"`         //NFT보유수량
	Scor         int64  `json:"score" gorm:"column:scor"`                                // 점수

	AdminAppottStCd   string    `json:"admin_appoitm_state_code" gorm:"column:admin_appott_st_cd"`           //운영자임명상태코드
	AdminAuthRegdt    time.Time `json:"admin_authority_registdate" gorm:"column:admin_auth_regdt"`           //운영자권한등록일
	AdminAuthDtdissl  time.Time `json:"admin_authority_datedismsal" gorm:"column:admin_auth_dtdissl"`        //운영자권한해임일
	CartAllAuthYn     string    `json:"cartl_all_authority_fg" gorm:"column:cart_all_auth_yn"`               //카르텔전체권한여부
	CartAdminMgntYn   string    `json:"cartl_admin_mangement_fg" gorm:"column:cart_admin_mgnt_yn"`           //카르텔운영자관리여부
	CartMmbMgntYn     string    `json:"cartl_member_mangement_fg" gorm:"column:cart_mmb_mgnt_yn"`            //카르텔회원관리여부
	CartNotiMttrRegYn string    `json:"cartl_notice_mttrs_reg_fg" gorm:"column:cart_noti_mttr_reg_yn"`       //카르텔공지사항등록여부
	CartBrdCreYn      string    `json:"cartl_board_creation_fg" gorm:"column:cart_brd_cre_yn"`               //카르텔게시판생성여부
	CartMmbGrdMgntYn  string    `json:"cartl_member_grade_mangement_fg" gorm:"column:cart_mmb_grd_mgnt_yn"`  //카르텔회원등급관리여부
	CartSscrpBrdCreYn string    `json:"cartl_subscrp_board_creation_fg" gorm:"column:cart_sscrp_brd_cre_yn"` // 카르텔구독게시판생성여부

	MmbNo    string    `json:"member_number" gorm:"column:mmb_no"`        //회원번호
	MmbStCd  string    `json:"member_state_code" gorm:"column:mmb_st_cd"` //회원상태코드
	MmbWtddt time.Time `json:"mmb_withddt" gorm:"column:mmb_wtddt"`       //탈퇴일

	SscrpPlanRegId string `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	//CartRegId      int64  `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                           //카르텔등록ID
	SscrpPlanNo    string `json:"subscrp_plan_number" gorm:"column:sscrp_plan_no"`        //구독플랜번호
	SscrpPlanNm    string `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`          //구독플랜명
	SscrpPlanDestn string `json:"subscrp_plan_desctn" gorm:"column:sscrp_plan_destn"`     //구독플랜설명
	SscrpPlanLvl   int64  `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`        //구독플랜레벨
	SscrpPlanStCd  string `json:"subscrp_plan_state_code" gorm:"column:sscrp_plan_st_cd"` //구독플랜상태코드
	SscrpMmsCnt    int64  `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`       //구독개월수
	SscrpAmt       int64  `json:"subscrp_amount" gorm:"column:sscrp_amt"`                 //구독금액

	//MmbRegId       string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`              //회원등록ID
	//SscrpPlanRegId string    `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	MmbSscrpStCd   string    `json:"member_subscrp_state_code" gorm:"column:mmb_sscrp_st_cd"` //회원구독상태코드
	Strdt          time.Time `json:"startdt" gorm:"column:strdt"`                             //시작일
	Enddt          time.Time `json:"enddate" gorm:"column:enddt"`                             //종료일
	SscrpPlanChgCd string    `json:"subscrp_plan_chg_code" gorm:"column:sscrp_plan_chg_cd"`   //구독플랜변경코드
}

type CartNEntryNBrdNPost struct {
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
	CartOpenReqRegId string          `json:"cartl_open_request_reg_id" gorm:"column:cart_open_req_reg_id"` // 카르텔개설요청등록ID
	SscrpPlanCommRt  decimal.Decimal `json:"subscrp_plan_commis_rate" gorm:"column:sscrp_plan_comm_rt"`    // 구독플랜수수료율
	PintWdrwCommRt   decimal.Decimal `json:"point_withdrawal_commis_rate" gorm:"column:pint_wdrw_comm_rt"` // 포인트출금수수료율
	Regdt            time.Time       `json:"registdate" gorm:"column:regdt"`                               // 등록일
	Regr             string          `json:"regusr" gorm:"column:regr"`                                    // 등록자
	Moddt            sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                  // 수정일
	Modifr           sql.NullString  `json:"modusr" gorm:"column:modifr"`                                  // 수정자

	//CartRegId       string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`                // 카르텔등록ID
	MmbRegId        string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                // 회원등록ID
	CartMmbGrdRegId string         `json:"cartl_member_grade_reg_id" gorm:"column:cart_mmb_grd_reg_id"`        //카르텔회원등급등록ID
	CartNtryStCd    string         `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`               //카르텔가입상태코드
	NtryReqdt       time.Time      `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                         // 가입요청일
	NtryAprdt       sql.NullTime   `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                            // 가입승인일
	StopStrdt       sql.NullTime   `json:"stop_startdt" gorm:"column:stop_strdt"`                              // 정지시작일
	StopEnddt       sql.NullTime   `json:"stop_enddate" gorm:"column:stop_enddt"`                              // 정지종료일
	StopReledt      sql.NullTime   `json:"stop_relesdate" gorm:"column:stop_reledt"`                           // 정지해제일
	Wtddt           sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                        // 탈퇴일
	CartAcqsScor    int64          `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`               // 카르텔취득점수
	NotiNotcYn      string         `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                          // 공지글알림여부
	ComentNotcYn    string         `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                       // 댓글알림여부
	VistTcnt        int64          `json:"visit_times_count" gorm:"column:vist_tcnt"`                          // 방문횟수
	NrstVistdt      sql.NullTime   `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`                            // 최근방문일
	MmbGrdAgCalcYn  string         `json:"member_grade_again_calculation_fg" gorm:"column:mmb_grd_ag_calc_yn"` // 회원등급재계산여부
	ModdtMnci       sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                        // 수정일
	ModifrMnci      sql.NullString `json:"modusr" gorm:"column:modifr"`                                        // 수정자

	//CartRegId         string       `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`                 // 카르텔등록ID
	//MmbRegId          string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                 // 회원등록ID
	AdminAppottStCd   string       `json:"admin_appoitm_state_code" gorm:"column:admin_appott_st_cd"`           // 운영자임명상태코드
	AdminAuthRegdt    time.Time    `json:"admin_authority_registdate" gorm:"column:admin_auth_regdt"`           // 운영자권한등록일
	AdminAuthDtdissl  time.Time    `json:"admin_authority_datedismsal" gorm:"column:admin_auth_dtdissl"`        // 운영자권한해임일
	CartAllAuthYn     string       `json:"cartl_all_authority_fg" gorm:"column:cart_all_auth_yn"`               // 카르텔전체권한여부
	CartAdminMgntYn   string       `json:"cartl_admin_mangement_fg" gorm:"column:cart_admin_mgnt_yn"`           // 카르텔운영자관리여부
	CartMmbMgntYn     string       `json:"cartl_member_mangement_fg" gorm:"column:cart_mmb_mgnt_yn"`            // 카르텔회원관리여부
	CartNotiMttrRegYn string       `json:"cartl_notice_mttrs_reg_fg" gorm:"column:cart_noti_mttr_reg_yn"`       // 카르텔공지사항등록여부
	CartBrdCreYn      string       `json:"cartl_board_creation_fg" gorm:"column:cart_brd_cre_yn"`               // 카르텔게시판생성여부
	CartMmbGrdMgntYn  string       `json:"cartl_member_grade_mangement_fg" gorm:"column:cart_mmb_grd_mgnt_yn"`  // 카르텔회원등급관리여부
	CartSscrpBrdCreYn string       `json:"cartl_subscrp_board_creation_fg" gorm:"column:cart_sscrp_brd_cre_yn"` // 카르텔구독게시판생성여부
	RegdtMncai        time.Time    `json:"registdate" gorm:"column:regdt"`                                      // 등록일
	RegrMncai         string       `json:"regusr" gorm:"column:regr"`                                           // 등록자
	ModdtMncai        sql.NullTime `json:"moddate" gorm:"column:moddt"`                                         // 수정일
	ModifrMncai       string       `json:"modusr" gorm:"column:modifr"`                                         // 수정자

	//CartMmbGrdRegId string `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` // 카르텔회원등급등록ID
	//CartRegId       string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                   // 카르텔등록ID
	CartMmbDvCd  string       `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`      // 카르텔회원구분코드
	CartMmbGrdNo string       `json:"cartl_member_grade_number" gorm:"column:cart_mmb_grd_no"` // 카르텔회원등급번호
	CartMmbGrdNm string       `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`   // 카르텔회원등급명
	UseYn        string       `json:"use_fg" gorm:"column:use_yn"`                             // 사용여부
	BaseAuthYn   string       `json:"base_authority_fg" gorm:"column:base_auth_yn"`            // 기본권한여부
	AuthSeq      int64        `json:"authority_seqen" gorm:"column:auth_seq"`                  // 권한순서
	NftHoldQnt   int64        `json:"nft_holding_quantity" gorm:"column:nft_hold_qnt"`         // NFT보유수량
	Scor         int64        `json:"score" gorm:"column:scor"`                                // 점수
	RegdtCmg     time.Time    `json:"registdate" gorm:"column:regdt"`                          // 등록일
	RegrCmg      string       `json:"regusr" gorm:"column:regr"`                               // 등록자
	ModdtCmg     sql.NullTime `json:"moddate" gorm:"column:moddt"`                             // 수정일
	ModifrCmg    string       `json:"modusr" gorm:"column:modifr"`                             // 수정자

	CartBrdRegId string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` // 카르텔게시판등록ID
	//CartRegId        string `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                        // 카르텔등록ID
	BrdTypCd         string `json:"board_type_code" gorm:"column:brd_typ_cd"`                    // 게시판유형코드
	BrdNo            string `json:"board_number" gorm:"column:brd_no"`                           // 게시판번호
	BrdNm            string `json:"board_name" gorm:"column:brd_nm"`                             // 게시판명
	BrdStCd          string `json:"board_state_code" gorm:"column:brd_st_cd"`                    // 게시판상태코드
	ApndImgFileCnt   int64  `json:"appendix_img_file_count" gorm:"column:apnd_img_file_cnt"`     // 첨부이미지파일수
	ApndVideoFileCnt int64  `json:"appendix_video_file_count" gorm:"column:apnd_video_file_cnt"` // 첨부동영상파일수
	SrtSeq           int64  `json:"sort_seqen" gorm:"column:srt_seq"`                            // 정렬순서
	RlseYn           string `json:"release_fg" gorm:"column:rlse_yn"`                            // 공개여부
	AutoRegYn        string `json:"automation_reg_fg" gorm:"column:auto_reg_yn"`                 // 자동등록여부

	//CartBrdRegId    string       `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"`            // 카르텔게시판등록ID
	//CartMmbGrdRegId string       `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` // 카르텔회원등급등록ID
	Reg        string       `json:"reg" gorm:"column:reg"`                         // 등록
	Inq        string       `json:"inquiry" gorm:"column:inq"`                     // 조회
	Chg        string       `json:"change" gorm:"column:chg"`                      // 수정
	Del        string       `json:"delete" gorm:"column:del"`                      // 삭제
	Mvg        string       `json:"moving" gorm:"column:mvg"`                      // 이동
	AdmnAuthYn string       `json:"admin_authority_fg" gorm:"column:admn_auth_yn"` // 관리자권한여부
	RegdtCbai  time.Time    `json:"registdate" gorm:"column:regdt"`                // 등록일
	RegrCbai   string       `json:"regusr" gorm:"column:regr"`                     // 등록자
	ModdtCbai  sql.NullTime `json:"moddate" gorm:"column:moddt"`                   // 수정일
	ModifrCbai string       `json:"modusr" gorm:"column:modifr"`                   // 수정자

	CartPostRegId string `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` // 카르텔게시물등록ID
	//CartBrdRegId      string         `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` // 카르텔게시판등록ID
	PrtsCartPostRegId string         `json:"parents_cartl_post_reg_id" gorm:"column:prts_cart_post_reg_id"` // 부모카르텔게시물등록ID
	PostLvl           int64          `json:"post_level" gorm:"column:post_lvl"`                             // 게시물레벨
	MmbRegIdCp        string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                        // 회원등록ID
	BltnNo            string         `json:"bulletin_number" gorm:"column:bltn_no"`                         // 게시번호
	Title             sql.NullString `json:"title" gorm:"column:title"`                                     // 제목
	Ctt               string         `json:"contents" gorm:"column:ctt"`                                    // 내용
	PostStCd          string         `json:"post_state_code" gorm:"column:post_st_cd"`                      // 게시물상태코드
	FileApndYn        string         `json:"file_appendix_fg" gorm:"column:file_apnd_yn"`                   // 파일첨부여부
	VotYn             string         `json:"vote_fg" gorm:"column:vot_yn"`                                  // 투표여부
	FileTotCnt        sql.NullInt64  `json:"file_tot_count" gorm:"column:file_tot_cnt"`                     // 파일총수
	ComentTotCnt      int64          `json:"comment_tot_count" gorm:"column:coment_tot_cnt"`                // 댓글총수
	ComentWrtgYn      string         `json:"comment_writing_fg" gorm:"column:coment_wrtg_yn"`               // 댓글작성여부
	SscrpPostInqYn    string         `json:"subscrp_post_inquiry_fg" gorm:"column:sscrp_post_inq_yn"`       //구독게시물조회여부
	SscrpComentInqYn  string         `json:"subscrp_comment_inquiry_fg" gorm:"column:sscrp_coment_inq_yn"`  //구독댓글조회여부
	PostRpsCtgrCd     string         `json:"post_representation_catgy_code" gorm:"column:post_rps_ctgr_cd"` //게시물대표카테고리코드
	SrtSeqCp          int64          `json:"sort_seqen" gorm:"column:srt_seq"`                              //정렬순서
	InqCnt            int64          `json:"inquiry_count" gorm:"column:inq_cnt"`                           //조회수
	RegdtCp           time.Time      `json:"registdate" gorm:"column:regdt"`                                // 등록일
	RegrCp            string         `json:"regusr" gorm:"column:regr"`                                     // 등록자
	ModdtCp           sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                   // 수정일
	ModifrCp          sql.NullString `json:"modusr" gorm:"column:modifr"`                                   // 수정자

	MmbRegIdMicp     string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`               // 회원등록ID
	MmbNtryTypCd     string         `json:"member_entry_type_code" gorm:"column:mmb_ntry_typ_cd"`              // 회원가입유형코드
	MmbStCd          string         `json:"member_state_code" gorm:"column:mmb_st_cd"`                         // 회원상태코드
	MmbNo            string         `json:"member_number" gorm:"column:mmb_no"`                                // 회원번호
	Nick             string         `json:"nickname" gorm:"column:nick"`                                       // 닉네임
	StMsg            string         `json:"state_message" gorm:"column:st_msg"`                                // 상태메시지
	KornNm           string         `json:"korean_name" gorm:"column:korn_nm"`                                 // 한글성명
	EngNm            string         `json:"eng_name" gorm:"column:eng_nm"`                                     // 영문성명
	DomfgrDvCd       string         `json:"domtfrgr_div_code" gorm:"column:domfgr_dv_cd"`                      // 내외국인구분코드
	Birthdt          string         `json:"birthday" gorm:"column:birthdt"`                                    // 생년월일
	GndrCd           string         `json:"gendr_code" gorm:"column:gndr_cd"`                                  // 성별코드
	Eml              string         `json:"email" gorm:"column:eml"`                                           // 이메일
	LgnPwd           string         `json:"login_paswd" gorm:"column:lgn_pwd"`                                 // 로그인비밀번호
	CphoneCntyNo     string         `json:"mphone_country_number" gorm:"column:cphone_cnty_no"`                // 휴대폰국가번호
	CphoneNo         string         `json:"mphone_number" gorm:"column:cphone_no"`                             // 휴대폰번호
	Ci               string         `json:"ci" gorm:"column:ci"`                                               // ci
	PinNo            string         `json:"pin_number" gorm:"column:pin_no"`                                   // 핀번호
	MmbGrdCd         string         `json:"member_grade_code" gorm:"column:mmb_grd_cd"`                        // 회원등급코드
	ProfNftCrdRegId  string         `json:"profle_nft_card_reg_id" gorm:"column:prof_nft_crd_reg_id"`          // 프로필NFT카드등록ID
	ActInfoRlseYn    string         `json:"activity_info_release_fg" gorm:"column:act_info_rlse_yn"`           // 활동정보공개여부
	SysNotiNotcYn    string         `json:"system_notice_note_fg" gorm:"column:sys_noti_notc_yn"`              // 시스템공지알림여부
	StkNotcYn        string         `json:"stakg_note_fg" gorm:"column:stk_notc_yn"`                           // 스테이킹알림여부
	SmsCphoneCertDay time.Time      `json:"sms_mphone_certfc_day" gorm:"column:sms_cphone_cert_day"`           // SMS휴대폰인증일
	SmsCphoneNo      string         `json:"sms_mphone_number" gorm:"column:sms_cphone_no"`                     // SMS휴대폰번호
	Ntrydt           time.Time      `json:"entrydate" gorm:"column:ntrydt"`                                    // 가입일
	WtddtMicp        sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                       // 탈퇴일
	Inactdt          sql.NullTime   `json:"inatvtdt" gorm:"column:inactdt"`                                    // 휴면일
	GoglOtimpRegYn   string         `json:"gogle_otp_reg_fg" gorm:"column:gogl_otimp_reg_yn"`                  // 구글OTP등록여부
	GoglOtimpKy      string         `json:"gogle_otp_key" gorm:"column:gogl_otimp_ky"`                         // 구글OTP키
	ChgGoglOtimpKy   string         `json:"chg_gogle_otp_key" gorm:"column:chg_gogl_otimp_ky"`                 // 변경구글OTP키
	CphoneSefCertYn  string         `json:"mphone_self_certfc_fg" gorm:"column:cphone_sef_cert_yn; default:N"` // 휴대폰본인인증여부
	CphoneSefCertdt  sql.NullTime   `json:"mphone_self_certfdate" gorm:"column:cphone_sef_certdt"`             // 휴대폰본인인증일
	LgnErrTcnt       sql.NullInt64  `json:"login_error_times_count" gorm:"column:lgn_err_tcnt"`                //로그인오류횟수
	ModdtMicp        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                       // 수정일
	ModifrMicp       sql.NullString `json:"modusr" gorm:"column:modifr"`                                       // 수정자

	//MmbRegId    string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID - 차단을 요청한 회원
	BlkMmbRegId string    `json:"blok_member_reg_id" gorm:"column:blk_mmb_reg_id"` // 차단회원등록ID - 차단된 회원
	Blkfrddt    time.Time `json:"blokfrenddate" gorm:"column:blkfrddt"`            // 차단일

	SscrpPlanRegId string `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	//CartRegId      string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                           //카르텔등록ID
	SscrpPlanNo    string       `json:"subscrp_plan_number" gorm:"column:sscrp_plan_no"`        //구독플랜번호
	SscrpPlanNm    string       `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`          //구독플랜명
	SscrpPlanDestn string       `json:"subscrp_plan_desctn" gorm:"column:sscrp_plan_destn"`     //구독플랜설명
	SscrpPlanLvl   int64        `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`        //구독플랜레벨
	SscrpPlanStCd  string       `json:"subscrp_plan_state_code" gorm:"column:sscrp_plan_st_cd"` //구독플랜상태코드
	SscrpMmsCnt    int64        `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`       //구독개월수
	SscrpAmt       int64        `json:"subscrp_amount" gorm:"column:sscrp_amt"`                 //구독금액
	RegdtSp        time.Time    `json:"registdate" gorm:"column:regdt"`                         // 등록일
	RegrSp         string       `json:"regusr" gorm:"column:regr"`                              // 등록자
	ModdtSp        sql.NullTime `json:"moddate" gorm:"column:moddt"`                            // 수정일
	ModifrSp       string       `json:"modusr" gorm:"column:modifr"`                            // 수정자

	//MmbRegId       string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`              //회원등록ID
	//SscrpPlanRegId string       `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	MmbSscrpStCd   string       `json:"member_subscrp_state_code" gorm:"column:mmb_sscrp_st_cd"` //회원구독상태코드
	Strdt          time.Time    `json:"startdt" gorm:"column:strdt"`                             //시작일
	Enddt          time.Time    `json:"enddate" gorm:"column:enddt"`                             //종료일
	SscrpPlanChgCd string       `json:"subscrp_plan_chg_code" gorm:"column:sscrp_plan_chg_cd"`   //구독플랜변경코드
	RegdtMsp       time.Time    `json:"registdate" gorm:"column:regdt"`                          //등록일
	RegrMsp        string       `json:"regusr" gorm:"column:regr"`                               //등록자
	ModdtMsp       sql.NullTime `json:"moddate" gorm:"column:moddt"`                             // 수정일
	ModifrMsp      string       `json:"modusr" gorm:"column:modifr"`                             // 수정자
}

type PageReq = bmlcommon.PageInfoReq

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

// PostListVotInfo 게시물목록 투표정보
type PostListVotInfo struct {
	VotYn      string `json:"vote_fg"`                //투표여부
	MmbVotStCd string `json:"member_vote_state_code"` //회원투표상태코드
	MmbVotStNm string `json:"member_vote_state_name"` //회원투표상태명
	VotStCd    string `json:"vote_state_code"`        //투표상태코드
	VotStNm    string `json:"vote_state_name"`        //투표상태명
}

// MmbGrd 회원의 카르텔회원등급
type MmbGrd struct {
	MmbGrdCd string `gorm:"column:cart_mmb_grd_cd"`
	UnbsSt   string `gorm:"column:undbos_appott_st_cd"`
}

// CartMmbGrd 회원의 카르텔회원등급 V2
type CartMmbGrd struct {
	MmbGrdDvCd string `gorm:"column:cart_mmb_dv_cd"`
	AdminStCd  string `gorm:"column:admin_appott_st_cd"`
}

// 회원관리여부
type MmbMgnt struct {
	MmbMgntYn string `gorm:"column:mmb_mgnt_yn"`
}

// CartRegReq : 카르텔등록요청
type CartRegReq struct {
	MmbNo       string `json:"member_number" binding:"required"`       // 회원번호
	CartNm      string `json:"cartl_name" binding:"required"`          // 카르텔명
	CartDestn   string `json:"cartl_desctn" binding:"required"`        // 카르텔설명
	NtryApvYn   string `json:"entry_approval_fg" binding:"required"`   // 가입승인여부
	CncrnSphrCd string `json:"concern_sphere_code" binding:"required"` // 관심분야코드
	CartImgUrl  string `json:"cartl_img_url" binding:"required"`       // 카르텔이미지URL
}

// CartRegReply : 카르텔등록회신
type CartRegReply struct {
	CartNo string `json:"cartl_number"` // 카르텔번호
}

// NewCartNoInfo : 신규 CART NO
type NewCartNoInfo struct {
	NewCartNo string `json:"max_cartl_number" gorm:"column:cart_no"` // 카르텔번호
}

// CartMainUnfySrchReq "CART-01-001	카르텔 메인 통합 검색"
type CartMainUnfySrchReq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
	Srchw string `json:"srchtext" binding:"omitempty"`     // 검색어
}

// UnfyCartSrchReply : 통합카르텔검색회신
type UnfyCartSrchReply struct {
	CartSrchRslt []CartSrchRsltForCartMainUnfySrch `json:"cartl_search_result"` // 카르텔검색결과
}

type CartMainUnfySrchReply struct {
	UsrSrchRslt  []UsrSrchRsltForCartMainUnfySrch  `json:"user_search_result"`  // 사용자검색결과
	CartSrchRslt []CartSrchRsltForCartMainUnfySrch `json:"cartl_search_result"` // 카르텔검색결과
}
type CartMainUnfySrchReplyV120 struct {
	UsrSrchRslt  []UsrSrchRsltForCartMainUnfySrch      `json:"user_search_result"`  // 사용자검색결과
	CartSrchRslt []CartSrchRsltForCartMainUnfySrchV120 `json:"cartl_search_result"` // 카르텔검색결과
}

// UsrSrchRslt 사용자검색결과
type UsrSrchRsltForCartMainUnfySrch struct {
	MmbNo            string `json:"member_number"`           // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                // 닉네임
}

// CartSrchRslt 카르텔검색결과
type CartSrchRsltForCartMainUnfySrch struct {
	CartNo       string `json:"cartl_number"`           // 카르텔번호
	CartNm       string `json:"cartl_name"`             // 카르텔명
	CartImgUrl   string `json:"cartl_img_url"`          // 카르텔이미지URL
	AllAtclCnt   int64  `json:"all_articles_count"`     // 전체글수
	NpotCnt      int64  `json:"nwpost_count"`           // 새글수
	CartNtryStCd string `json:"cartl_entry_state_code"` // 카르텔가입상태코드
}

// CartSrchRslt 카르텔검색결과
type CartSrchRsltForCartMainUnfySrchV120 struct {
	CartNo          string               `json:"cartl_number"`                   // 카르텔번호
	CartNm          string               `json:"cartl_name"`                     // 카르텔명
	CartImgUrl      string               `json:"cartl_img_url"`                  // 카르텔이미지URL
	AllAtclCnt      int64                `json:"all_articles_count"`             // 전체글수
	NpotCnt         int64                `json:"nwpost_count"`                   // 새글수
	CartNtryStCd    string               `json:"cartl_entry_state_code"`         // 카르텔가입상태코드
	MmbCartSscrpYn  string               `json:"member_cartl_subscrp_fg"`        //회원카르텔구독여부
	MySscrpPlanInfo MmbCartSscrpPlanInfo `json:"member_cartl_subscrp_plan_info"` //회원카르텔구독플랜정보
}

// CartSrchRslt 카르텔검색결과
type CartsForCartMainUnfySrchV120 struct {
	CartNo               string                                  `json:"cartl_number"`            // 카르텔번호
	CartNm               string                                  `json:"cartl_name"`              // 카르텔명
	CartImgUrl           string                                  `json:"cartl_img_url"`           // 카르텔이미지URL
	AllAtclCnt           int64                                   `json:"all_articles_count"`      // 전체글수
	NpotCnt              int64                                   `json:"nwpost_count"`            // 새글수
	CartNtryStCd         string                                  `json:"cartl_entry_state_code"`  // 카르텔가입상태코드
	MmbCartSscrpYn       string                                  `json:"member_cartl_subscrp_fg"` //회원카르텔구독여부
	MmbCartSscrpPlanInfo `json:"member_cartl_subscrp_plan_info"` //회원카르텔구독플랜정보
}

// CartSrchRslt 카르텔검색결과
type CartsForCartMainUnfySrchV200 struct {
	CartNo               string                                  `json:"cartl_number"`              // 카르텔번호
	CartNm               string                                  `json:"cartl_name"`                // 카르텔명
	CartCncrnSphrCd      string                                  `json:"cartl_concern_sphere_code"` //카르텔관심분야코드
	CartCncrnSphrNm      string                                  `json:"cartl_concern_sphere_name"` //카르텔관심분야명
	CartDestn            string                                  `json:"cartl_desctn"`              //카르텔설명
	CartImgUrl           string                                  `json:"cartl_img_url"`             // 카르텔이미지URL
	CurMmbCnt            int64                                   `json:"current_member_count"`      //현재회원수
	Regdt                string                                  `json:"registdate"`                //등록일
	AllAtclCnt           int64                                   `json:"all_articles_count"`        // 전체글수
	NpotCnt              int64                                   `json:"nwpost_count"`              // 새글수
	CartNtryStCd         string                                  `json:"cartl_entry_state_code"`    // 카르텔가입상태코드
	MmbCartSscrpYn       string                                  `json:"member_cartl_subscrp_fg"`   //회원카르텔구독여부
	MmbCartSscrpPlanInfo `json:"member_cartl_subscrp_plan_info"` //회원카르텔구독플랜정보
}

// AllMmbListSrchReq "CART-01-002	전체 회원 목록 검색"
type AllMmbListSrchReq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
	Srchw string `json:"srchtext" binding:"omitempty"`     // 검색어
	bmlcommon.PageInfoReq
}
type AllMmbListSrchReply struct {
	MmbList []MmbForAllMmbListSrch `json:"member_list"` // 회원목록
}

// MmbForAllMmbListSrch 회원목록
type MmbForAllMmbListSrch struct {
	MmbNo            string `json:"member_number"`           // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                // 닉네임
}

// AllCartListInqReq "CART-01-003	전체 카르텔 목록 조회"
type AllCartListInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
	Srchw string `json:"srchtext" binding:"omitempty"`     // 검색어
	bmlcommon.PageInfoReq
}
type AllCartListInqReqV200 struct {
	MmbNo       string `json:"member_number" binding:"required"`        // 회원번호
	CncrnSphrCd string `json:"concern_sphere_code" binding:"omitempty"` //관심분야코드
	Srchw       string `json:"srchtext" binding:"omitempty"`            // 검색어
	bmlcommon.PageInfoReq
}
type AllCartListInqReply struct {
	CartList []CartForAllCartListInq `json:"cartl_list"` // 카르텔목록
}

type AllCartListInqReplyV120 struct {
	CartList []CartForAllCartListInqV120 `json:"cartl_list"` // 카르텔목록
}

type AllCartListInqReplyV200 struct {
	CartCnt  int64                       `json:"cartl_count"` //카르텔수
	CartList []CartForAllCartListInqV200 `json:"cartl_list"`  // 카르텔목록
}

// CartForAllCartListInq 카르텔목록
type CartForAllCartListInq struct {
	CartNo       string `json:"cartl_number"`           // 카르텔번호
	CartNm       string `json:"cartl_name"`             // 카르텔명
	CartImgUrl   string `json:"cartl_img_url"`          // 카르텔이미지URL
	AllAtclCnt   int64  `json:"all_articles_count"`     // 전체글수
	NpotCnt      int64  `json:"nwpost_count"`           // 새글수
	CartNtryStCd string `json:"cartl_entry_state_code"` // 카르텔가입상태코드
}

// CartForAllCartListInqV120 카르텔목록
type CartForAllCartListInqV120 struct {
	CartNo          string               `json:"cartl_number"`                   // 카르텔번호
	CartNm          string               `json:"cartl_name"`                     // 카르텔명
	CartImgUrl      string               `json:"cartl_img_url"`                  // 카르텔이미지URL
	AllAtclCnt      int64                `json:"all_articles_count"`             // 전체글수
	NpotCnt         int64                `json:"nwpost_count"`                   // 새글수
	CartNtryStCd    string               `json:"cartl_entry_state_code"`         // 카르텔가입상태코드
	MmbCartSscrpYn  string               `json:"member_cartl_subscrp_fg"`        //회원카르텔구독여부
	MySscrpPlanInfo MmbCartSscrpPlanInfo `json:"member_cartl_subscrp_plan_info"` //회원카르텔구독플랜정보
}

// CartForAllCartListInqV200 카르텔목록
type CartForAllCartListInqV200 struct {
	CartNo          string               `json:"cartl_number"`                   // 카르텔번호
	CartNm          string               `json:"cartl_name"`                     // 카르텔명
	CartCncrnSphrCd string               `json:"cartl_concern_sphere_code"`      //카르텔관심분야코드
	CartCncrnSphrNm string               `json:"cartl_concern_sphere_name"`      //카르텔관심분야명
	CartDestn       string               `json:"cartl_desctn"`                   //카르텔설명
	CartImgUrl      string               `json:"cartl_img_url"`                  // 카르텔이미지URL
	CurMmbCnt       int64                `json:"current_member_count"`           //현재회원수
	Regdt           string               `json:"registdate"`                     //등록일
	AllAtclCnt      int64                `json:"all_articles_count"`             // 전체글수
	NpotCnt         int64                `json:"nwpost_count"`                   // 새글수
	CartNtryStCd    string               `json:"cartl_entry_state_code"`         // 카르텔가입상태코드
	MmbCartSscrpYn  string               `json:"member_cartl_subscrp_fg"`        //회원카르텔구독여부
	MySscrpPlanInfo MmbCartSscrpPlanInfo `json:"member_cartl_subscrp_plan_info"` //회원카르텔구독플랜정보
}

// AllCartPostListInqReq CART-01-004 전체 카르텔 게시물 목록 조회
type AllCartPostListInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
	Srchw string `json:"srchtext" binding:"omitempty"`     // 검색어
	bmlcommon.PageInfoReq
}
type AllCartPostListInqReqReply struct {
	NtryCartNrstPostList []NtryCartNrstPostForCartMainInfoInqV120 `json:"entry_cartl_nrt_post_list"` //가입카르텔최근게시물목록
}

// CartUnfySrchReq "CART-02-001	카르텔 통합 검색"
type CartUnfySrchReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     // 검색어
}
type CartUnfySrchReply struct {
	UsrSrchRslt      []UsrSrchRsltForCartUnfySrch      `json:"user_search_result"`       // 사용자검색결과
	CartPostSrchRslt []CartPostSrchRsltForCartUnfySrch `json:"cartl_post_search_result"` // 카르텔게시물검색결과
}

// CartUnfySrchReplyV110 "CART-02-001	카르텔 통합 검색"
type CartUnfySrchReplyV110 struct {
	UsrSrchRslt       []UsrSrchRsltForCartUnfySrch          `json:"user_search_result"`          //사용자검색결과
	CartPostSrchRslt  []CartPostSrchRsltForCartUnfySrchV110 `json:"cartl_post_search_result"`    //카르텔게시물검색결과
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply                `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}
type CartUnfySrchReplyV120 struct {
	UsrSrchRslt       []UsrSrchRsltForCartUnfySrch          `json:"user_search_result"`          //사용자검색결과
	CartPostSrchRslt  []CartPostSrchRsltForCartUnfySrchV120 `json:"cartl_post_search_result"`    //카르텔게시물검색결과
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply                `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// UsrSrchRsltForCartUnfySrch 사용자검색결과
type UsrSrchRsltForCartUnfySrch struct {
	MmbNo            string `json:"member_number"`           // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                // 닉네임
}

// CartPostSrchRsltForCartUnfySrch 카르텔게시물검색결과
type CartPostSrchRsltForCartUnfySrch struct {
	BrdNo            string                    `json:"board_number"`            // 게시판번호
	BrdTypCd         string                    `json:"board_type_code"`         // 게시판유형코드
	PostMmbNo        string                    `json:"post_member_number"`      // 게시물회원번호
	ProfNftCrdImgUrl string                    `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Nick             string                    `json:"nickname"`                // 닉네임
	BlkMmbYn         string                    `json:"blok_member_fg"`          // 차단회원여부
	BltnNo           string                    `json:"bulletin_number"`         // 게시번호
	PostMmbStCd      string                    `json:"post_member_state_code"`  // 게시물회원상태코드
	Ctt              string                    `json:"contents"`                // 내용
	SymptyCnt        int64                     `json:"sympaty_count"`           // 공감수
	ComentCnt        int64                     `json:"comment_count"`           // 댓글수
	SymptyIconCd     string                    `json:"sympaty_icon_code"`       // 공감아이콘코드
	Regdt            string                    `json:"registdate"`              // 등록일
	VotYn            string                    `json:"vote_fg"`                 // 투표여부
	PostFileList     []PostFileForCartUnfySrch `json:"post_file_list"`          // 게시물파일목록
}

// CartPostSrchRsltForCartUnfySrchV110 카르텔게시물검색결과
type CartPostSrchRsltForCartUnfySrchV110 struct {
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

// CartPostSrchRsltForCartUnfySrchV120 카르텔게시물검색결과
type CartPostSrchRsltForCartUnfySrchV120 struct {
	BrdNo            string                       `json:"board_number"`            //게시판번호
	BrdTypCd         string                       `json:"board_type_code"`         //게시판유형코드
	PostMmbNo        string                       `json:"post_member_number"`      //게시물회원번호
	ProfNftCrdImgUrl string                       `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string                       `json:"nickname"`                //닉네임
	BlkMmbYn         string                       `json:"blok_member_fg"`          //차단회원여부
	BltnNo           string                       `json:"bulletin_number"`         //게시번호
	PostMmbStCd      string                       `json:"post_member_state_code"`  //게시물회원상태코드
	Ctt              string                       `json:"contents"`                //내용
	SymptyCnt        int64                        `json:"sympaty_count"`           //공감수
	ComentCnt        int64                        `json:"comment_count"`           //댓글수
	SymptyIconCd     string                       `json:"sympaty_icon_code"`       //공감아이콘코드
	BdyRlseYn        string                       `json:"bdy_release_fg"`          // 본문공개여부
	ComentRlseYn     string                       `json:"comment_release_fg"`      // 댓글공개여부
	Regdt            time.Time                    `json:"registdate"`              //등록일
	PostListVotInfo                               //카르텔게시물투표정보
	PostFileList     []PostFileForPostInfoInqV120 `json:"post_file_list"`                //게시물파일목록
	MmbPostSscrpYn   string                       `json:"member_post_subscrp_fg"`        //회원게시물구독여부
	MySscrpPlanInfo  MmbPostSscrpPlanInfo         `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

func (c *CartPostSrchRsltForCartUnfySrchV120) InitCartPostSrchRsltForCartUnfySrchV120() {
	c.BrdNo = ""
	c.BrdTypCd = ""
	c.PostMmbNo = ""
	c.ProfNftCrdImgUrl = ""
	c.Nick = ""
	c.BlkMmbYn = ""
	c.BltnNo = ""
	c.PostMmbStCd = ""
	c.Ctt = ""
	c.SymptyCnt = int64(0)
	c.ComentCnt = int64(0)
	c.SymptyIconCd = ""
	c.Regdt = time.Time{}
	c.VotYn = ""
	c.MmbVotStCd = ""
	c.MmbVotStNm = ""
	c.VotStCd = ""
	c.VotStNm = ""
	c.PostFileList = make([]PostFileForPostInfoInqV120, 0)
	c.MmbPostSscrpYn = ""
	c.MySscrpPlanInfo = *new(MmbPostSscrpPlanInfo)
}

// PostFileForCartUnfySrch 게시물파일목록
type PostFileForCartUnfySrch struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` // 첨부파일구분코드
	FileUrl      string `json:"file_url"`               // 파일URL
}

// CartPostNFileForCartUnfySrch 카르텔 게시물과 첨부파일
type CartPostNFileForCartUnfySrch struct {
	CartPostRegId    string // 게시물 등록아이디
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                // 닉네임
	BrdNo            string `json:"board_number"`            // 게시판번호
	BrdTypCd         string `json:"board_type_code"`         // 게시판유형코드
	BltnNo           string `json:"bulletin_number"`         // 게시번호
	PostMmbNo        string `json:"post_member_number"`      // 게시회원번호
	PostMmbStCd      string `json:"post_member_state_code"`  // 게시회원상태코드
	BlkMmbYn         string `json:"blok_member_fg"`          // 차단회원여부
	Ctt              string `json:"contents"`                // 내용
	FileApndYn       string `json:"file_appendix_fg"`        // 파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       // 공감아이콘코드
	ComentCnt        int64  `json:"comment_count"`           // 댓글수
	SymptyCnt        int64  `json:"sympaty_count"`           // 공감수
	Regdt            string `json:"registdate"`              // 등록일
	VotYn            string `json:"vote_fg"`                 // 투표여부
	ApndFileDvCd     string `json:"appendix_file_div_code"`  // 첨부파일구분코드
	FileUrl          string `json:"file_url"`                // 파일URL
	BlockDate        string // 회원 차단일
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// CartPostNFileForCartUnfySrchV110 카르텔 게시물과 첨부파일
type CartPostNFileForCartUnfySrchV110 struct {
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

// CartPostNFileForCartUnfySrchV120 카르텔 게시물과 첨부파일
type CartPostNFileForCartUnfySrchV120 struct {
	CartPostRegId    string    //게시물 등록아이디
	ProfNftCrdImgUrl string    `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string    `json:"nickname"`                //닉네임
	BrdNo            string    `json:"board_number"`            //게시판번호
	BrdTypCd         string    `json:"board_type_code"`         //게시판유형코드
	BltnNo           string    `json:"bulletin_number"`         //게시번호
	PostMmbNo        string    `json:"post_member_number"`      //게시회원번호
	PostMmbStCd      string    `json:"post_member_state_code"`  //게시회원상태코드
	BlkMmbYn         string    `json:"blok_member_fg"`          //차단회원여부
	Ctt              string    `json:"contents"`                //내용
	FileApndYn       string    `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string    `json:"sympaty_icon_code"`       //공감아이콘코드
	ComentCnt        int64     `json:"comment_count"`           //댓글수
	SymptyCnt        int64     `json:"sympaty_count"`           //공감수
	BdyRlseYn        string    `json:"bdy_release_fg"`          // 본문공개여부
	ComentRlseYn     string    `json:"comment_release_fg"`      // 댓글공개여부
	Regdt            time.Time `json:"registdate"`              //등록일
	PostListVotInfo            //카르텔게시물투표정보
	BlockDate        string    // 회원 차단일
	//ApndFileDvCd         string                                 `json:"appendix_file_div_code"` //첨부파일구분코드
	//FileUrl              string                                 `json:"file_url"`               //파일URL
	//FileTotal            int                                    // 파일의 총 개수
	//FileSeq              int                                    // 파일 순번
	AdminAuthYn          string                                 // 운영자권한여부
	MmbPostSscrpYn       string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	MmbPostSscrpPlanInfo `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// CartMmbSrchReq "CART-02-002	카르텔 회원 검색"
type CartMmbSrchReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     // 검색어
	bmlcommon.PageInfoReq
}
type CartMmbSrchReply struct {
	MmbList []MmbForCartMmbSrch `json:"member_list"` // 회원목록
}

// CartMmbSrchReplyV110 "CART-02-002	카르텔 회원 검색"
type CartMmbSrchReplyV110 struct {
	MmbList           []MmbForCartMmbSrchV110 `json:"member_list"`                 //회원목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply  `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// MmbForCartMmbSrch 회원목록
type MmbForCartMmbSrch struct {
	MmbNo            string `json:"member_number"`           // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                // 닉네임
	CartMmbGrdCd     string `json:"cartl_member_grade_code"` // 카르텔회원등급코드
	CartMmbGrdNm     string `json:"cartl_member_grade_name"` // 카르텔회원등급명
}

// MmbForCartMmbSrchV110 회원목록
type MmbForCartMmbSrchV110 struct {
	MmbNo            string `json:"member_number"`             //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"`   //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                  //닉네임
	CartMmbGrdNo     string `json:"cartl_member_grade_number"` //카르텔회원등급번호
	CartMmbGrdNm     string `json:"cartl_member_grade_name"`   //카르텔회원등급명
}

// CartPostSrchReq "CART-02-003	카르텔 게시물 검색"
type CartPostSrchReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     // 검색어
	bmlcommon.PageInfoReq
}
type CartPostSrchReply struct {
	PostList []PostForCartPostSrch `json:"post_list"` // 게시물목록
}

// CartPostSrchReplyV110 "CART-02-003	카르텔 게시물 검색"
type CartPostSrchReplyV110 struct {
	PostList          []PostForCartPostSrchV110 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply    `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}
type CartPostSrchReplyV120 struct {
	PostList          []PostForCartPostSrchV120 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply    `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostForCartPostSrch 게시물목록
type PostForCartPostSrch struct {
	BrdTypCd         string                    `json:"board_type_code"`         // 게시판유형코드
	BrdNo            string                    `json:"board_number"`            // 게시판번호
	BltnNo           string                    `json:"bulletin_number"`         // 게시번호
	MmbNo            string                    `json:"member_number"`           // 회원번호
	MmbStCd          string                    `json:"member_state_code"`       // 회원상태코드
	BlkMmbYn         string                    `json:"blok_member_fg"`          // 차단회원여부
	ProfNftCrdImgUrl string                    `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Nick             string                    `json:"nickname"`                // 닉네임
	Ctt              string                    `json:"contents"`                // 내용
	SymptyIconCd     string                    `json:"sympaty_icon_code"`       // 공감아이콘코드
	SymptyCnt        int64                     `json:"sympaty_count"`           // 공감수
	ComentCnt        int64                     `json:"comment_count"`           // 댓글수
	Regdt            string                    `json:"registdate"`              // 등록일
	VotYn            string                    `json:"vote_fg"`                 // 투표여부
	PostFileList     []PostFileForCartPostSrch `json:"post_file_list"`          // 게시물파일목록
}

// PostForCartPostSrchV110 게시물목록
type PostForCartPostSrchV110 struct {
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

// PostForCartPostSrchV120 게시물목록
type PostForCartPostSrchV120 struct {
	BrdTypCd         string                       `json:"board_type_code"`         //게시판유형코드
	BrdNo            string                       `json:"board_number"`            //게시판번호
	BltnNo           string                       `json:"bulletin_number"`         //게시번호
	MmbNo            string                       `json:"member_number"`           //회원번호
	MmbStCd          string                       `json:"member_state_code"`       //회원상태코드
	BlkMmbYn         string                       `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string                       `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string                       `json:"nickname"`                //닉네임
	Ctt              string                       `json:"contents"`                //내용
	SymptyIconCd     string                       `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64                        `json:"sympaty_count"`           //공감수
	ComentCnt        int64                        `json:"comment_count"`           //댓글수
	Regdt            string                       `json:"registdate"`              //등록일
	BdyRlseYn        string                       `json:"bdy_release_fg"`          // 본문공개여부
	ComentRlseYn     string                       `json:"comment_release_fg"`      // 댓글공개여부
	PostListVotInfo                               //카르텔게시물투표정보
	PostFileList     []PostFileForPostInfoInqV120 `json:"post_file_list"`                //게시물파일목록
	MmbPostSscrpYn   string                       `json:"member_post_subscrp_fg"`        //회원게시물구독여부
	MySscrpPlanInfo  MmbPostSscrpPlanInfo         `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// PostFileForCartPostSrch 게시물파일목록
type PostFileForCartPostSrch struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` // 첨부파일구분코드
	FileUrl      string `json:"file_url"`               // 파일URL
}

// PostNFileForCartPostSrch 게시물과 파일
type PostNFileForCartPostSrch struct {
	CartPostRegId    string
	BrdTypCd         string `json:"board_type_code"`         // 게시판유형코드
	BrdNo            string `json:"board_number"`            // 게시판번호
	BltnNo           string `json:"bulletin_number"`         // 게시번호
	MmbNo            string `json:"member_number"`           // 회원번호
	MmbStCd          string `json:"member_state_code"`       // 회원상태코드
	BlkMmbYn         string `json:"blok_member_fg"`          // 차단회원여부
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                // 닉네임
	Ctt              string `json:"contents"`                // 내용
	FileApndYn       string `json:"file_appendix_fg"`        // 파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       // 공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           // 공감수
	ComentCnt        int64  `json:"comment_count"`           // 댓글수
	Regdt            string `json:"registdate"`              // 등록일
	VotYn            string `json:"vote_fg"`                 // 투표여부
	ApndFileDvCd     string `json:"appendix_file_div_code"`  // 첨부파일구분코드
	FileUrl          string `json:"file_url"`                // 파일URL
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// PostNFileForCartPostSrchV110 게시물과 파일
type PostNFileForCartPostSrchV110 struct {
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

// PostNFileForCartPostSrchV120 게시물과 파일
type PostNFileForCartPostSrchV120 struct {
	CartPostRegId        string
	BrdTypCd             string                                 `json:"board_type_code"`         //게시판유형코드
	BrdNo                string                                 `json:"board_number"`            //게시판번호
	BltnNo               string                                 `json:"bulletin_number"`         //게시번호
	MmbNo                string                                 `json:"member_number"`           //회원번호
	MmbStCd              string                                 `json:"member_state_code"`       //회원상태코드
	BlkMmbYn             string                                 `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl     string                                 `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick                 string                                 `json:"nickname"`                //닉네임
	Ctt                  string                                 `json:"contents"`                //내용
	FileApndYn           string                                 `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd         string                                 `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt            int64                                  `json:"sympaty_count"`           //공감수
	ComentCnt            int64                                  `json:"comment_count"`           //댓글수
	Regdt                string                                 `json:"registdate"`              //등록일
	BdyRlseYn            string                                 `json:"bdy_release_fg"`          // 본문공개여부
	ComentRlseYn         string                                 `json:"comment_release_fg"`      // 댓글공개여부
	AdminAuthYn          string                                 // 운영자권한여부
	PostListVotInfo                                             //카르텔게시물투표정보
	MmbPostSscrpYn       string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	MmbPostSscrpPlanInfo `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// CartMainInfoInqReq "CART-03-001	카르텔 메인 정보 조회"
type CartMainInfoInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
	bmlcommon.PageInfoReq
}
type CartMainInfoInqReply struct {
	RcmdCartList   []RcmdCartForCartMainInfoInq `json:"recom_cartl_list"`       // 추천카르텔목록
	MmbCartList    []MmbCartForCartMainInfoInq  `json:"member_cartl_list"`      // 회원카르텔목록
	CartOpenPosbYn string                       `json:"cartl_open_possible_fg"` // 카르텔개설가능여부
}

// CartMainInfoInqReqV110 "CART-03-001	카르텔 메인 정보 조회"
type CartMainInfoInqReqV110 struct {
	MmbNo            string  `json:"member_number" binding:"required"` //회원번호
	CartListPage     PageReq `json:"cartl_list_page"`                  //카르텔목록페이지
	NrstPostListPage PageReq `json:"nrt_post_list_page"`               //최근게시물목록페이지
}
type CartMainInfoInqReplyV110 struct {
	RcmdCartList         []RcmdCartForCartMainInfoInq         `json:"recom_cartl_list"`          //추천카르텔목록
	MmbCartList          []MmbCartForCartMainInfoInq          `json:"member_cartl_list"`         //회원카르텔목록
	NtryCartNrstPostList []NtryCartNrstPostForCartMainInfoInq `json:"entry_cartl_nrt_post_list"` //가입카르텔최근게시물목록
}
type CartMainInfoInqReplyV120 struct {
	RcmdCartList         []RcmdCartForCartMainInfoInq             `json:"recom_cartl_list"`          //추천카르텔목록
	MmbCartList          []MmbCartForCartMainInfoInqV120          `json:"member_cartl_list"`         //회원카르텔목록
	NtryCartNrstPostList []NtryCartNrstPostForCartMainInfoInqV120 `json:"entry_cartl_nrt_post_list"` //가입카르텔최근게시물목록
}

// RcmdCartForCartMainInfoInq 추천카르텔목록
type RcmdCartForCartMainInfoInq struct {
	CartNo     string `json:"cartl_number"`  // 카르텔번호
	CartImgUrl string `json:"cartl_img_url"` // 카르텔이미지URL
	CartNm     string `json:"cartl_name"`    // 카르텔명
}

// MmbCartForCartMainInfoInq 회원카르텔목록
type MmbCartForCartMainInfoInq struct {
	CartNo       string `json:"cartl_number"`           // 카르텔번호
	CartImgUrl   string `json:"cartl_img_url"`          // 카르텔이미지URL
	CartNm       string `json:"cartl_name"`             // 카르텔명
	CartNtryStCd string `json:"cartl_entry_state_code"` // 카르텔가입상태코드
	CartNtryStNm string `json:"cartl_entry_state_name"` // 카르텔가입상태명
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

// MmbCartForCartMainInfoInqV120 회원카르텔목록
type MmbCartForCartMainInfoInqV120 struct {
	CartNo               string               `json:"cartl_number"`                   // 카르텔번호
	CartImgUrl           string               `json:"cartl_img_url"`                  // 카르텔이미지URL
	CartNm               string               `json:"cartl_name"`                     // 카르텔명
	CartNtryStCd         string               `json:"cartl_entry_state_code"`         // 카르텔가입상태코드
	CartNtryStNm         string               `json:"cartl_entry_state_name"`         // 카르텔가입상태명
	MmbCartSscrpYn       string               `json:"member_cartl_subscrp_fg"`        //회원카르텔구독여부
	MmbCartSscrpPlanInfo MmbCartSscrpPlanInfo `json:"member_cartl_subscrp_plan_info"` //회원카르텔구독플랜정보
}

// MmbCartNPlanForCartMainInfoInqV120 회원카르텔목록과 플랜
type MmbCartNPlanForCartMainInfoInqV120 struct {
	CartNo         string    `json:"cartl_number"`              // 카르텔번호
	CartImgUrl     string    `json:"cartl_img_url"`             // 카르텔이미지URL
	CartNm         string    `json:"cartl_name"`                // 카르텔명
	CartNtryStCd   string    `json:"cartl_entry_state_code"`    // 카르텔가입상태코드
	CartNtryStNm   string    `json:"cartl_entry_state_name"`    // 카르텔가입상태명
	MmbCartSscrpYn string    `json:"member_cartl_subscrp_fg"`   //회원카르텔구독여부
	SscrpPlanNo    string    `json:"subscrp_plan_number"`       //구독플랜번호
	SscrpPlanNm    string    `json:"subscrp_plan_name"`         //구독플랜명
	SscrpPlanLvl   int64     `json:"subscrp_plan_level"`        //구독플랜레벨
	SscrpPlanStCd  string    `json:"subscrp_plan_state_code"`   //구독플랜상태코드
	MmbSscrpStCd   string    `json:"member_subscrp_state_code"` //회원구독상태코드
	MmbSscrpStrdt  time.Time `json:"member_subscrp_startdt"`    //회원구독시작일
	MmbSscrpEnddt  time.Time `json:"member_subscrp_enddate"`    //회원구독종료일
	//MmbCartSscrpPlanInfo `json:"member_cartl_subscrp_plan_info"` //회원카르텔구독플랜정보
}

// NtryCartNrstPostForCartMainInfoInqV120 가입 카르텔 최근 게시물
type NtryCartNrstPostForCartMainInfoInqV120 struct {
	CartNo               string                       `json:"cartl_number"`            //카르텔번호
	CartNm               string                       `json:"cartl_name"`              //카르텔명
	BrdTypCd             string                       `json:"board_type_code"`         //게시판유형코드
	BrdNo                string                       `json:"board_number"`            //게시판번호
	BrdNm                string                       `json:"board_name"`              //게시판명
	BltnNo               string                       `json:"bulletin_number"`         //게시번호
	MmbNo                string                       `json:"member_number"`           //회원번호
	MmbStCd              string                       `json:"member_state_code"`       //회원상태코드
	BlkMmbYn             string                       `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl     string                       `json:"profle_nft_card_img_url"` //프로필nft카드이미지url
	Nick                 string                       `json:"nickname"`                //닉네임
	Ctt                  string                       `json:"contents"`                //내용
	FileApndYn           string                       `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd         string                       `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt            int64                        `json:"sympaty_count"`           //공감수
	ComentCnt            int64                        `json:"comment_count"`           //댓글수
	Regdt                string                       `json:"registdate"`              //등록일
	BdyRlseYn            string                       `json:"bdy_release_fg"`          // 본문공개여부
	ComentRlseYn         string                       `json:"comment_release_fg"`      // 댓글공개여부
	PostListVotInfo                                   //카르텔게시물투표정보
	PostFileList         []PostFileForPostInfoInqV120 `json:"post_file_list"`                //게시물파일목록
	MmbPostSscrpYn       string                       `json:"member_post_subscrp_fg"`        //회원게시물구독여부
	MmbPostSscrpPlanInfo MmbPostSscrpPlanInfo         `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// NtryCartNrstPost 가입 카르텔 최근 게시물
type NtryCartNrstPost struct {
	CartRegId            string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`           //카르텔등록ID
	CartNo               string `json:"cartl_number"`                                                  //카르텔번호
	CartNm               string `json:"cartl_name"`                                                    //카르텔명
	CartBrdRegId         string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	BrdTypCd             string `json:"board_type_code"`                                               //게시판유형코드
	BrdNo                string `json:"board_number"`                                                  //게시판번호
	BrdNm                string `json:"board_name"`                                                    //게시판명
	CartPostRegId        string
	BltnNo               string                                 `json:"bulletin_number"`         //게시번호
	MmbNo                string                                 `json:"member_number"`           //회원번호
	MmbStCd              string                                 `json:"member_state_code"`       //회원상태코드
	BlkMmbYn             string                                 `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl     string                                 `json:"profle_nft_card_img_url"` //프로필nft카드이미지url
	Nick                 string                                 `json:"nickname"`                //닉네임
	Ctt                  string                                 `json:"contents"`                //내용
	FileApndYn           string                                 `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd         string                                 `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt            int64                                  `json:"sympaty_count"`           //공감수
	ComentCnt            int64                                  `json:"comment_count"`           //댓글수
	Regdt                string                                 `json:"registdate"`              //등록일
	PostListVotInfo                                             //카르텔게시물투표정보
	ApndFileDvCd         string                                 `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl              string                                 `json:"file_url"`               //파일URL
	FileTotal            int                                    // 파일의 총 개수
	FileSeq              int                                    // 파일 순번
	MmbPostSscrpYn       string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	MmbPostSscrpPlanInfo `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// NtryCartNrstPostV120 가입 카르텔 최근 게시물
type NtryCartNrstPostV120 struct {
	CartRegId            string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`           //카르텔등록ID
	CartNo               string `json:"cartl_number"`                                                  //카르텔번호
	CartNm               string `json:"cartl_name"`                                                    //카르텔명
	CartBrdRegId         string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	BrdTypCd             string `json:"board_type_code"`                                               //게시판유형코드
	BrdNo                string `json:"board_number"`                                                  //게시판번호
	BrdNm                string `json:"board_name"`                                                    //게시판명
	CartPostRegId        string
	BltnNo               string                                 `json:"bulletin_number"`         //게시번호
	MmbNo                string                                 `json:"member_number"`           //회원번호
	MmbStCd              string                                 `json:"member_state_code"`       //회원상태코드
	BlkMmbYn             string                                 `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl     string                                 `json:"profle_nft_card_img_url"` //프로필nft카드이미지url
	Nick                 string                                 `json:"nickname"`                //닉네임
	Ctt                  string                                 `json:"contents"`                //내용
	FileApndYn           string                                 `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd         string                                 `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt            int64                                  `json:"sympaty_count"`           //공감수
	ComentCnt            int64                                  `json:"comment_count"`           //댓글수
	Regdt                string                                 `json:"registdate"`              //등록일
	PostListVotInfo                                             //카르텔게시물투표정보
	BdyRlseYn            string                                 `json:"bdy_release_fg"`     // 본문공개여부
	ComentRlseYn         string                                 `json:"comment_release_fg"` // 댓글공개여부
	AdminAuthYn          string                                 // 운영자관리여부
	MmbPostSscrpYn       string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	MmbPostSscrpPlanInfo `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// NtryMmbCartNrstPostV120 가입 카르텔 최근 게시물
type NtryMmbCartNrstPostV120 struct {
	CartRegId     string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`           //카르텔등록ID
	CartNo        string `json:"cartl_number"`                                                  //카르텔번호
	CartNm        string `json:"cartl_name"`                                                    //카르텔명
	CartBrdRegId  string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	BrdTypCd      string `json:"board_type_code"`                                               //게시판유형코드
	BrdNo         string `json:"board_number"`                                                  //게시판번호
	BrdNm         string `json:"board_name"`                                                    //게시판명
	CartPostRegId string
	BltnNo        string `json:"bulletin_number"` //게시번호

	PostMmbNo   string `json:"post_member_number"`     //게시회원번호
	PostMmbStCd string `json:"post_member_state_code"` //게시회원상태코드
	PostMmbNick string `json:"post_member_nickname"`   //게시물회원닉네임

	BlkMmbYn             string                                 `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl     string                                 `json:"profle_nft_card_img_url"` //프로필nft카드이미지url
	Title                string                                 `json:"title"`                   // 제목
	Ctt                  string                                 `json:"contents"`                //내용
	FileApndYn           string                                 `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd         string                                 `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt            int64                                  `json:"sympaty_count"`           //공감수
	ComentCnt            int64                                  `json:"comment_count"`           //댓글수
	Regdt                string                                 `json:"registdate"`              //등록일
	PostListVotInfo                                             //카르텔게시물투표정보
	BdyRlseYn            string                                 `json:"bdy_release_fg"`     // 본문공개여부
	ComentRlseYn         string                                 `json:"comment_release_fg"` // 댓글공개여부
	AdminAuthYn          string                                 // 운영자여부
	MmbPostSscrpYn       string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	MmbPostSscrpPlanInfo `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// NtryMmbCartNrstPostV122 가입 카르텔 최근 게시물
type NtryMmbCartNrstPostV122 struct {
	CartRegId     string
	CartPostRegId string

	CartNo       string `json:"cartl_number"`                                                  //카르텔번호
	CartNm       string `json:"cartl_name"`                                                    //카르텔명
	CartBrdRegId string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	BrdTypCd     string `json:"board_type_code"`                                               //게시판유형코드
	BrdNo        string `json:"board_number"`                                                  //게시판번호
	BrdNm        string `json:"board_name"`                                                    //게시판명
	BltnNo       string `json:"bulletin_number"`                                               //게시번호
	NewBltnYn    string `json:"new_bulletin_fg"`                                               //신규게시여부
	PostMmbNo    string `json:"post_member_number"`                                            //게시회원번호
	PostMmbStCd  string `json:"post_member_state_code"`                                        //게시회원상태코드
	PostMmbNick  string `json:"post_member_nickname"`                                          //게시물회원닉네임

	BlkMmbYn             string                                 `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl     string                                 `json:"profle_nft_card_img_url"` //프로필nft카드이미지url
	Ctt                  string                                 `json:"contents"`                //내용
	FileApndYn           string                                 `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd         string                                 `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt            int64                                  `json:"sympaty_count"`           //공감수
	ComentCnt            int64                                  `json:"comment_count"`           //댓글수
	Regdt                string                                 `json:"registdate"`              //등록일
	PostListVotInfo                                             //카르텔게시물투표정보
	BdyRlseYn            string                                 `json:"bdy_release_fg"`     // 본문공개여부
	ComentRlseYn         string                                 `json:"comment_release_fg"` // 댓글공개여부
	AdminAuthYn          string                                 // 운영자여부
	MmbPostSscrpYn       string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	MmbPostSscrpPlanInfo `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// RcmdCartListInqReq "CART-03-002	추천 카르텔 목록 조회"
type RcmdCartListInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
	bmlcommon.PageInfoReq
}
type RcmdCartListInqReply struct {
	RcmdCartList []RcmdCartForRcmdCartListInq `json:"recom_cartl_list"` // 추천카르텔목록
}

// RcmdCartListInqReplyV110 "CART-03-002	추천 카르텔 목록 조회"
type RcmdCartListInqReplyV110 struct {
	RcmdCartList []RcmdCartForRcmdCartListInq `json:"recom_cartl_list"` //추천카르텔목록
}

// RcmdCartForRcmdCartListInq 추천카르텔목록
type RcmdCartForRcmdCartListInq struct {
	CartNo       string `json:"cartl_number"`           // 카르텔번호
	CartImgUrl   string `json:"cartl_img_url"`          // 카르텔이미지URL
	CartNm       string `json:"cartl_name"`             // 카르텔명
	CartNtryStCd string `json:"cartl_entry_state_code"` // 카르텔가입상태코드
	CartNtryStNm string `json:"cartl_entry_state_name"` // 카르텔가입상태명
	AllAtclCnt   int64  `json:"all_articles_count"`     // 전체글수
	NpotCnt      int64  `json:"nwpost_count"`           // 새글수
	NtryApvYn    string `json:"entry_approval_fg"`      // 가입승인여부
}

// RcmdCartListReqInfo 추천카르텔목록요청정보
type RcmdCartListReqInfo struct {
	PageNo     int64 `json:"page_number" binding:"required"` // 페이지번호
	Pagerecnum int64 `json:"pagerecnum" binding:"required"`  // 페이지당출력레코드수
}

// CartNtryReqReq "CART-03-003	카르텔 가입 요청"
type CartNtryReqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}
type CartNtryReqReply struct {
	NtryApvYn string `json:"entry_approval_fg"` // 가입승인여부
}

// ShtplBltnAtclListInqReq CART-03-004 숏플 게시물 목록 조회
type ShtplBltnAtclListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"omitempty"` // 카르텔번호
	bmlcommon.PageInfoReq
}
type ShtplBltnAtclListInqReply struct {
	PostList []PostList4ShtplBltnAtclListInqReply `json:"post_list"` //게시물목록
}

// MainVideoSersInfoListInqReq CART-03-005 메인 동영상 시리즈 정보 목록 조회, CART-03-006 메인 동영상 단편 에피소드 목록 조회
type MainVideoSersInfoListInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
	Srchw string `json:"srchtext" binding:"omitempty"`     //검색어
	bmlcommon.PageInfoReq
}
type MainVideoSersInfoListInqReply struct {
	PostList []PostListForMainVideoSersInfoListInqReply `json:"post_list"` //게시물목록
}

type PostListForMainVideoSersInfoListInqReply struct {
	CartNo string `json:"cartl_number"` //카르텔번호
	CartNm string `json:"cartl_name"`   // 카르텔명
	PostForCartInfoInqV120
	PostLvl int64  `json:"post_level"`    //게시물레벨
	CtgrCd  string `json:"catgy_code"`    //카테고리코드
	SrtSeq  int64  `json:"sort_seqen"`    //정렬순서
	InqCnt  int64  `json:"inquiry_count"` //조회수
}

// MainVideoEpsodShrtListInqReq CART-03-007 메인 동영상 에피소드 단편 목록 조회
type MainVideoEpsodShrtListInqReq struct {
	MmbNo   string `json:"member_number" binding:"required"` //회원번호
	CtgrCd  string `json:"catgy_code" binding:"omitempty"`   //카테고리코드
	PostLvl int64  `json:"post_level" binding:"omitempty"`   //게시물레벨
	Srchw   string `json:"srchtext" binding:"omitempty"`     //검색어
	bmlcommon.PageInfoReq
}
type MainVideoEpsodShrtListInqReply struct {
	PostList []PrtsPostNPost `json:"post_list"` //게시물목록
}
type PrtsPostNPost struct {
	PostListForMainVideoSersInfoListInqReply
	PostList []PostListForMainVideoSersInfoListInqReply `json:"post_list"` //게시물목록
}

type PostList4ShtplBltnAtclListInqReply struct {
	CartNo           string `json:"cartl_number"`            //카르텔번호
	CartNm           string `json:"cartl_name"`              // 카르텔명
	BrdNo            string `json:"board_number"`            //게시판번호
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	PostMmbNo        string `json:"post_member_number"`      //게시물회원번호
	PostMmbStCd      string `json:"post_member_state_code"`  //게시물회원상태코드
	PostMmbNick      string `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	BltnNo           string `json:"bulletin_number"`         //게시번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Ctt              string `json:"contents"`                //내용
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	Regdt            string `json:"registdate"`              //등록일

	PostFileList []PostFileList4ShtplBltnAtclListInqReply `json:"post_file_list"` //게시물파일목록
}
type PostFileList4ShtplBltnAtclListInqReply struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code"`       //게시물첨부파일구분코드
	PostApndFileIdx  int64  `json:"post_appendix_file_indexnumber"`    // 게시물첨부파일순번
	PostFileUrl      string `json:"post_file_url" binding:"omitempty"` // 게시물파일URL
}

// PostNFile4ShtplBltnAtclListInqReply 게시물 목록
type PostNFile4ShtplBltnAtclListInqReply struct {
	PostRegId        string
	CartNo           string `json:"cartl_number"`            //카르텔번호
	CartNm           string `json:"cartl_name"`              // 카르텔명
	BrdNo            string `json:"board_number"`            //게시판번호
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	BltnNo           string `json:"bulletin_number"`         //게시번호
	PostMmbNo        string `json:"post_member_number"`      //게시회원번호
	PostMmbStCd      string `json:"post_member_state_code"`  //게시회원상태코드
	PostMmbNick      string `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Ctt              string `json:"contents"`                //내용
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	Regdt            string `json:"registdate"`              //등록일
	//PostListVotInfo        //카르텔게시물투표정보
	//FileApndYn      string `json:"file_appendix_fg"`       //파일첨부여부
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	RegSeq       int64  `json:"reg_seq"`                // 등록SEQ
	FileUrl      string `json:"file_url"`               //파일URL
	FileTotal    int    // 파일의 총 개수
	FileSeq      int    // 파일 순번
}
type ShtplBltnAtclListInqReplyV110 struct {
	PostList []PostList4ShtplBltnAtclListInqReplyV110 `json:"post_list"` //게시물목록
}

type PostList4ShtplBltnAtclListInqReplyV110 struct {
	CartNo           string `json:"cartl_number"`            //카르텔번호
	CartNm           string `json:"cartl_name"`              // 카르텔명
	BrdNo            string `json:"board_number"`            //게시판번호
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	PostMmbNo        string `json:"post_member_number"`      //게시물회원번호
	PostMmbStCd      string `json:"post_member_state_code"`  //게시물회원상태코드
	PostMmbNick      string `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	BltnNo           string `json:"bulletin_number"`         //게시번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Title            string `json:"title"`                   // 제목
	Ctt              string `json:"contents"`                //내용
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	Regdt            string `json:"registdate"`              //등록일

	PostFileList []PostFileForPostInfoInqV120 `json:"post_file_list"` //게시물파일목록
}
type PostFileList4ShtplBltnAtclListInqReplyV110 struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code"`       //게시물첨부파일구분코드
	PostApndFileIdx  int64  `json:"post_appendix_file_indexnumber"`    // 게시물첨부파일순번
	PostFileUrl      string `json:"post_file_url" binding:"omitempty"` // 게시물파일URL
}

// PostNFile4ShtplBltnAtclListInqReplyV110 게시물 목록
type PostNFile4ShtplBltnAtclListInqReplyV110 struct {
	CartPostRegId    string
	CartNo           string `json:"cartl_number"`            //카르텔번호
	CartNm           string `json:"cartl_name"`              // 카르텔명
	BrdNo            string `json:"board_number"`            //게시판번호
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	PostMmbNo        string `json:"post_member_number"`      //게시물회원번호
	PostMmbStCd      string `json:"post_member_state_code"`  //게시물회원상태코드
	PostMmbNick      string `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	BltnNo           string `json:"bulletin_number"`         //게시번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Title            string `json:"title"`                   // 제목
	Ctt              string `json:"contents"`                //내용
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	Regdt            string `json:"registdate"`              //등록일
	FileApndYn       string `json:"file_appendix_fg"`        // 파일첨부여부
}

// CART-03-008 회원 카르텔 목록 조회
type MmbCartListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

type MmbCartListInqReply struct {
	MmbCartList []MmbCartForCartMainInfoInqV120 `json:"member_cartl_list"` //회원카르텔목록
}

// CartInfoInqReq "CART-04-001	카르텔 정보 조회"
type CartInfoInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}
type CartInfoInqReply struct {
	CartInfoForCartInfoInq
	NotiMttrList []NotiMttrForCartInfoInq `json:"notice_mttrs_list"` // 공지사항목록
	PostList     []PostForCartInfoInq     `json:"post_list"`         // 게시물목록
}

// CartInfoInqReplyV110 "CART-04-001	카르텔 정보 조회"
type CartInfoInqReplyV110 struct {
	CartInfoForCartInfoInqV110
	NotiMttrList      []NotiMttrForCartInfoInqV110 `json:"notice_mttrs_list"`           //공지사항목록
	PostList          []PostForCartInfoInqV110     `json:"post_list"`                   //게시물목록
	CartChatRoomList  []CartChatRoom               `json:"cartl_chttg_room_list"`       //카르텔채팅방목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartInfoInqReplyV120 "CART-04-001	카르텔 정보 조회"
type CartInfoInqReplyV120 struct {
	CartInfoForCartInfoInqV110
	CartSscrpPlanNtryPosbYn string                       `json:"cartl_subscrp_plan_entry_possible_fg"`     //카르텔구독플랜가입가능여부
	MmbCartSscrpYn          string                       `json:"member_cartl_subscrp_fg"`                  //회원카르텔구독여부
	MmbCartSscrpRmndDayCnt  int64                        `json:"member_cartl_subscrp_remainder_day_count"` //회원카르텔구독잔여일수
	MySscrpPlanInfo         MmbCartSscrpPlanInfo         `json:"member_cartl_subscrp_plan_info"`           //회원카르텔구독플랜정보
	NotiMttrList            []NotiMttrForCartInfoInqV110 `json:"notice_mttrs_list"`                        //공지사항목록
	PostList                []PostForCartInfoInqV120     `json:"post_list"`                                //게시물목록
	CartChatRoomList        []CartChatRoom               `json:"cartl_chttg_room_list"`                    //카르텔채팅방목록
	CartMmbGrdChgInfo       CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"`              //카르텔회원등급변경정보
}

// CartInfoInqReqV121 "CART-04-001	카르텔 정보 조회"
type CartInfoInqReqV121 struct {
	CartInfoInqReq
	NotiMttrListPage PageReq `json:"notice_mttrs_list_page" binding:"omitempty"` //공지사항목록페이지
	PostListPage     PageReq `json:"post_list_page" binding:"omitempty"`         //게시물목록페이지
}

// CartInfoInqReplyV122 "CART-04-001	카르텔 정보 조회"
type CartInfoInqReplyV122 struct {
	CartInfoForCartInfoInqV110
	CartSscrpPlanNtryPosbYn string                       `json:"cartl_subscrp_plan_entry_possible_fg"`     //카르텔구독플랜가입가능여부
	MmbCartSscrpYn          string                       `json:"member_cartl_subscrp_fg"`                  //회원카르텔구독여부
	MmbCartSscrpRmndDayCnt  int64                        `json:"member_cartl_subscrp_remainder_day_count"` //회원카르텔구독잔여일수
	MySscrpPlanInfo         MmbCartSscrpPlanInfo         `json:"member_cartl_subscrp_plan_info"`           //회원카르텔구독플랜정보
	NotiMttrActvYn          string                       `json:"notice_mttrs_actvtn_fg"`                   //공지사항활성여부
	NewRegNotiMttrCnt       int64                        `json:"new_reg_notice_mttrs_count"`               //신규등록공지사항수
	NotiMttrList            []NotiMttrForCartInfoInqV122 `json:"notice_mttrs_list"`                        //공지사항목록
	NewRegPostCnt           int64                        `json:"new_reg_post_count"`                       //신규등록게시물수
	PostList                []PostForCartInfoInqV122     `json:"post_list"`                                //게시물목록
	CartChatRoomList        []CartChatRoom               `json:"cartl_chttg_room_list"`                    //카르텔채팅방목록
	CartMmbGrdChgInfo       CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"`              //카르텔회원등급변경정보
}

// MmbCartSscrpPlanInfo 회원구독플랜정보
type MmbCartSscrpPlanInfo struct {
	SscrpPlanNo   string    `json:"subscrp_plan_number"`       //구독플랜번호
	SscrpPlanNm   string    `json:"subscrp_plan_name"`         //구독플랜명
	SscrpPlanLvl  int64     `json:"subscrp_plan_level"`        //구독플랜레벨
	SscrpPlanStCd string    `json:"subscrp_plan_state_code"`   //구독플랜상태코드
	MmbSscrpStCd  string    `json:"member_subscrp_state_code"` //회원구독상태코드
	MmbSscrpStrdt time.Time `json:"member_subscrp_startdt"`    //회원구독시작일
	MmbSscrpEnddt time.Time `json:"member_subscrp_enddate"`    //회원구독종료일
}

func (m *MmbCartSscrpPlanInfo) Init() {
	m.SscrpPlanNo = ""
	m.SscrpPlanNm = ""
	m.SscrpPlanLvl = 0
	m.SscrpPlanStCd = ""
	m.MmbSscrpStCd = ""
	m.MmbSscrpStrdt = time.Time{}
	m.MmbSscrpEnddt = time.Time{}
}

// MmbPostSscrpPlanInfo 회원게시물구독플랜정보
type MmbPostSscrpPlanInfo = MmbCartSscrpPlanInfo

// CartInfoForCartInfoInq 카르텔 정보
type CartInfoForCartInfoInq struct {
	CartNm          string `json:"cartl_name"`                // 카르텔명
	CartDestn       string `json:"cartl_desctn"`              // 카르텔설명
	CartNtryStCd    string `json:"cartl_entry_state_code"`    // 카르텔가입상태코드
	CartNtryStNm    string `json:"cartl_entry_state_name"`    // 카르텔가입상태명
	CartLvlNm       string `json:"cartl_level_name"`          // 카르텔레벨명
	CurMmbCnt       string `json:"current_member_count"`      // 현재회원수
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code"` // 카르텔관심분야코드
	CartWebImgUrl   string `json:"cartl_web_img_url"`         // 카르텔웹이미지URL
	CartMbleImgUrl  string `json:"cartl_mobile_img_url"`      // 카르텔모바일이미지URL
	CartProfImgUrl  string `json:"cartl_profle_img_url"`      // 카르텔프로필이미지URL
	NtryApvYn       string `json:"entry_approval_fg"`         // 가입승인여부
}

// CartInfoForCartInfoInqV110 카르텔 정보
type CartInfoForCartInfoInqV110 struct {
	CartNm          string `json:"cartl_name"`                // 카르텔명
	CartDestn       string `json:"cartl_desctn"`              // 카르텔설명
	CartNtryStCd    string `json:"cartl_entry_state_code"`    // 카르텔가입상태코드
	CartNtryStNm    string `json:"cartl_entry_state_name"`    // 카르텔가입상태명
	CartLvlNm       string `json:"cartl_level_name"`          // 카르텔레벨명
	CurMmbCnt       string `json:"current_member_count"`      // 현재회원수
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code"` // 카르텔관심분야코드
	CartWebImgUrl   string `json:"cartl_web_img_url"`         // 카르텔웹이미지URL
	CartMbleImgUrl  string `json:"cartl_mobile_img_url"`      // 카르텔모바일이미지URL
	CartProfImgUrl  string `json:"cartl_profle_img_url"`      // 카르텔프로필이미지URL
	NtryApvYn       string `json:"entry_approval_fg"`         // 가입승인여부
}

// CartInfoForCartInfoNChatRoomInqV110 카르텔 정보
type CartInfoForCartInfoNChatRoomInqV110 struct {
	CartNm          string `json:"cartl_name"`                // 카르텔명
	CartDestn       string `json:"cartl_desctn"`              // 카르텔설명
	CartNtryStCd    string `json:"cartl_entry_state_code"`    // 카르텔가입상태코드
	CartNtryStNm    string `json:"cartl_entry_state_name"`    // 카르텔가입상태명
	CartLvlNm       string `json:"cartl_level_name"`          // 카르텔레벨명
	CurMmbCnt       string `json:"current_member_count"`      // 현재회원수
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code"` // 카르텔관심분야코드
	CartWebImgUrl   string `json:"cartl_web_img_url"`         // 카르텔웹이미지URL
	CartMbleImgUrl  string `json:"cartl_mobile_img_url"`      // 카르텔모바일이미지URL
	CartProfImgUrl  string `json:"cartl_profle_img_url"`      // 카르텔프로필이미지URL
	NtryApvYn       string `json:"entry_approval_fg"`         // 가입승인여부
	CartChatRoomNo  string `json:"cartl_chttg_room_number"`   //카르텔채팅방번호
}

// CartInfoForCartInfoNChatRoomInqV120 카르텔 정보
type CartInfoForCartInfoNChatRoomInqV120 struct {
	CartNm          string               `json:"cartl_name"`                     // 카르텔명
	CartDestn       string               `json:"cartl_desctn"`                   // 카르텔설명
	CartNtryStCd    string               `json:"cartl_entry_state_code"`         // 카르텔가입상태코드
	CartNtryStNm    string               `json:"cartl_entry_state_name"`         // 카르텔가입상태명
	CartLvlNm       string               `json:"cartl_level_name"`               // 카르텔레벨명
	CurMmbCnt       string               `json:"current_member_count"`           // 현재회원수
	CartCncrnSphrCd string               `json:"cartl_concern_sphere_code"`      // 카르텔관심분야코드
	CartWebImgUrl   string               `json:"cartl_web_img_url"`              // 카르텔웹이미지URL
	CartMbleImgUrl  string               `json:"cartl_mobile_img_url"`           // 카르텔모바일이미지URL
	CartProfImgUrl  string               `json:"cartl_profle_img_url"`           // 카르텔프로필이미지URL
	NtryApvYn       string               `json:"entry_approval_fg"`              // 가입승인여부
	CartChatRoomNo  string               `json:"cartl_chttg_room_number"`        //카르텔채팅방번호
	MmbCartSscrpYn  string               `json:"member_cartl_subscrp_fg"`        //회원카르텔구독여부
	MySscrpPlanInfo MmbCartSscrpPlanInfo `json:"member_cartl_subscrp_plan_info"` //회원카르텔구독플랜정보
}

// CartInfoForCartInfoNPlanNChatRoomInqV120 카르텔 정보
type CartInfoForCartInfoNPlanNChatRoomInqV120 struct {
	CartNm                  string                                  `json:"cartl_name"`                               // 카르텔명
	CartDestn               string                                  `json:"cartl_desctn"`                             // 카르텔설명
	CartNtryStCd            string                                  `json:"cartl_entry_state_code"`                   // 카르텔가입상태코드
	CartNtryStNm            string                                  `json:"cartl_entry_state_name"`                   // 카르텔가입상태명
	CartLvlNm               string                                  `json:"cartl_level_name"`                         // 카르텔레벨명
	CurMmbCnt               string                                  `json:"current_member_count"`                     // 현재회원수
	CartCncrnSphrCd         string                                  `json:"cartl_concern_sphere_code"`                // 카르텔관심분야코드
	CartWebImgUrl           string                                  `json:"cartl_web_img_url"`                        // 카르텔웹이미지URL
	CartMbleImgUrl          string                                  `json:"cartl_mobile_img_url"`                     // 카르텔모바일이미지URL
	CartProfImgUrl          string                                  `json:"cartl_profle_img_url"`                     // 카르텔프로필이미지URL
	NtryApvYn               string                                  `json:"entry_approval_fg"`                        // 가입승인여부
	CartChatRoomNo          string                                  `json:"cartl_chttg_room_number"`                  //카르텔채팅방번호
	CartSscrpPlanNtryPosbYn string                                  `json:"cartl_subscrp_plan_entry_possible_fg"`     //카르텔구독플랜가입가능여부
	MmbCartSscrpYn          string                                  `json:"member_cartl_subscrp_fg"`                  //회원카르텔구독여부
	MmbCartSscrpRmndDayCnt  int64                                   `json:"member_cartl_subscrp_remainder_day_count"` //회원카르텔구독잔여일수
	MmbCartSscrpPlanInfo    `json:"member_cartl_subscrp_plan_info"` //회원카르텔구독플랜정보
}

// NotiMttrForCartInfoInq 공지사항목록
type NotiMttrForCartInfoInq struct {
	BrdTypCd      string `json:"board_type_code"`         // 게시판유형코드
	BrdNo         string `json:"board_number"`            // 게시판번호
	BltnNo        string `json:"bulletin_number"`         // 게시번호
	PostMmbNo     string `json:"post_member_number"`      // 게시회원번호
	PostMmbNick   string `json:"post_member_nickname"`    // 게시물회원닉네임
	PostTitle     string `json:"post_title"`              // 게시물제목
	NewPostYn     string `json:"new_post_fg"`             // 신규게시물여부
	NotiMttrRegdt string `json:"notice_mttrs_registdate"` // 공지사항등록일
	VotYn         string `json:"vote_fg"`                 // 투표여부
}

// NotiMttrForCartInfoInqV110 공지사항목록
type NotiMttrForCartInfoInqV110 struct {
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

// NotiMttrForCartInfoInqV110 공지사항목록
type NotiMttrForCartInfoInqV122 struct {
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

// PostForCartInfoInq 게시물목록
type PostForCartInfoInq struct {
	BrdTypCd         string                   `json:"board_type_code"`         // 게시판유형코드
	BrdNo            string                   `json:"board_number"`            // 게시판번호
	BltnNo           string                   `json:"bulletin_number"`         // 게시번호
	PostMmbNo        string                   `json:"post_member_number"`      // 게시회원번호
	PostMmbStCd      string                   `json:"post_member_state_code"`  // 게시회원상태코드
	PostMmbNick      string                   `json:"post_member_nickname"`    // 게시물회원닉네임
	BlkMmbYn         string                   `json:"blok_member_fg"`          // 차단회원여부
	ProfNftCrdImgUrl string                   `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Ctt              string                   `json:"contents"`                // 내용
	SymptyIconCd     string                   `json:"sympaty_icon_code"`       // 공감아이콘코드
	SymptyCnt        int64                    `json:"sympaty_count"`           // 공감수
	ComentCnt        int64                    `json:"comment_count"`           // 댓글수
	Regdt            string                   `json:"registdate"`              // 등록일
	VotYn            string                   `json:"vote_fg"`                 // 투표여부
	PostFileList     []PostFileForCartInfoInq `json:"post_file_list"`          // 게시물파일목록
}

// PostForCartInfoInqV110 게시물목록
type PostForCartInfoInqV110 struct {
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

// PostForCartInfoInqV120 게시물목록
type PostForCartInfoInqV120 struct {
	BrdTypCd         string                       `json:"board_type_code"`         //게시판유형코드
	BrdNo            string                       `json:"board_number"`            //게시판번호
	BltnNo           string                       `json:"bulletin_number"`         //게시번호
	PostMmbNo        string                       `json:"post_member_number"`      //게시회원번호
	PostMmbStCd      string                       `json:"post_member_state_code"`  //게시회원상태코드
	PostMmbNick      string                       `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string                       `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string                       `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Title            string                       `json:"title"`                   // 제목
	Ctt              string                       `json:"contents"`                //내용
	SymptyIconCd     string                       `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64                        `json:"sympaty_count"`           //공감수
	ComentCnt        int64                        `json:"comment_count"`           //댓글수
	BdyRlseYn        string                       `json:"bdy_release_fg"`          // 본문공개여부
	ComentRlseYn     string                       `json:"comment_release_fg"`      // 댓글공개여부
	Regdt            string                       `json:"registdate"`              //등록일
	PostListVotInfo                               //카르텔게시물투표정보
	PostFileList     []PostFileForPostInfoInqV120 `json:"post_file_list"`                //게시물파일목록
	MmbPostSscrpYn   string                       `json:"member_post_subscrp_fg"`        //회원게시물구독여부
	MySscrpPlanInfo  MmbPostSscrpPlanInfo         `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

func (p *PostForCartInfoInqV120) Init() {
	p.BrdTypCd = ""
	p.BrdNo = ""
	p.BltnNo = ""
	p.PostMmbNo = ""
	p.PostMmbStCd = ""
	p.PostMmbNick = ""
	p.BlkMmbYn = ""
	p.ProfNftCrdImgUrl = ""
	p.Title = ""
	p.Ctt = ""
	p.SymptyIconCd = ""
	p.SymptyCnt = 0
	p.ComentCnt = 0
	p.BdyRlseYn = ""
	p.ComentRlseYn = ""
	p.Regdt = ""
	p.VotYn = ""
	p.MmbVotStCd = ""
	p.MmbVotStNm = ""
	p.VotStCd = ""
	p.VotStNm = ""
	p.PostFileList = make([]PostFileForPostInfoInqV120, 0)
	p.MmbPostSscrpYn = ""
	p.MySscrpPlanInfo.Init()
}

// PostForCartInfoInqV122 게시물목록
type PostForCartInfoInqV122 struct {
	NewBltnYn        string                       `json:"new_bulletin_fg"`         //신규게시여부
	BrdTypCd         string                       `json:"board_type_code"`         //게시판유형코드
	BrdNo            string                       `json:"board_number"`            //게시판번호
	BltnNo           string                       `json:"bulletin_number"`         //게시번호
	PostMmbNo        string                       `json:"post_member_number"`      //게시회원번호
	PostMmbStCd      string                       `json:"post_member_state_code"`  //게시회원상태코드
	PostMmbNick      string                       `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string                       `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string                       `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Ctt              string                       `json:"contents"`                //내용
	SymptyIconCd     string                       `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64                        `json:"sympaty_count"`           //공감수
	ComentCnt        int64                        `json:"comment_count"`           //댓글수
	BdyRlseYn        string                       `json:"bdy_release_fg"`          // 본문공개여부
	ComentRlseYn     string                       `json:"comment_release_fg"`      // 댓글공개여부
	Regdt            string                       `json:"registdate"`              //등록일
	PostListVotInfo                               //카르텔게시물투표정보
	PostFileList     []PostFileForPostInfoInqV120 `json:"post_file_list"`                //게시물파일목록
	MmbPostSscrpYn   string                       `json:"member_post_subscrp_fg"`        //회원게시물구독여부
	MySscrpPlanInfo  MmbPostSscrpPlanInfo         `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

func (p PostForCartInfoInqV120) InitPostForCartInfoInqV120() {
	p.BrdTypCd = ""
	p.BrdNo = ""
	p.BltnNo = ""
	p.PostMmbNo = ""
	p.PostMmbStCd = ""
	p.PostMmbNick = ""
	p.BlkMmbYn = ""
	p.ProfNftCrdImgUrl = ""
	p.Ctt = ""
	p.SymptyIconCd = ""
	p.SymptyCnt = int64(0)
	p.ComentCnt = int64(0)
	p.Regdt = ""
	p.PostListVotInfo = PostListVotInfo{}
	p.PostFileList = []PostFileForPostInfoInqV120{}
	p.MmbPostSscrpYn = ""
	p.MySscrpPlanInfo = MmbPostSscrpPlanInfo{}
}

// PostFileForCartInfoInq 게시물파일목록
type PostFileForCartInfoInq struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` // 첨부파일구분코드
	FileUrl      string `json:"file_url"`               // 파일URL
}

// PostNFilesForCartInfoInq 게시물과 첨부파일 목록
type PostNFilesForCartInfoInq struct {
	BrdTypCd         string `json:"board_type_code"`         // 게시판유형코드
	BrdNo            string `json:"board_number"`            // 게시판번호
	BltnNo           string `json:"bulletin_number"`         // 게시번호
	PostMmbNo        string `json:"post_member_number"`      // 게시회원번호
	PostMmbStCd      string `json:"post_member_state_code"`  // 게시회원상태코드
	PostMmbNick      string `json:"post_member_nickname"`    // 게시물회원닉네임
	BlkMmbYn         string `json:"blok_member_fg"`          // 차단회원여부
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Ctt              string `json:"contents"`                // 내용
	FileApndYn       string `json:"file_appendix_fg"`        // 파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       // 공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           // 공감수
	ComentCnt        int64  `json:"comment_count"`           // 댓글수
	Regdt            string `json:"registdate"`              // 등록일
	VotYn            string `json:"vote_fg"`                 // 투표여부
	ApndFileDvCd     string `json:"appendix_file_div_code"`  // 첨부파일구분코드
	FileUrl          string `json:"file_url"`                // 파일URL
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// PostNFilesForCartInfoInqV110 게시물과 첨부파일 목록
type PostNFilesForCartInfoInqV110 struct {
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

// PostNFilesForCartInfoInqV120 게시물과 첨부파일 목록
type PostNFilesForCartInfoInqV120 struct {
	BrdTypCd             string                                 `json:"board_type_code"`         //게시판유형코드
	BrdNo                string                                 `json:"board_number"`            //게시판번호
	BltnNo               string                                 `json:"bulletin_number"`         //게시번호
	PostMmbNo            string                                 `json:"post_member_number"`      //게시회원번호
	PostMmbStCd          string                                 `json:"post_member_state_code"`  //게시회원상태코드
	PostMmbNick          string                                 `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn             string                                 `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl     string                                 `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Ctt                  string                                 `json:"contents"`                //내용
	FileApndYn           string                                 `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd         string                                 `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt            int64                                  `json:"sympaty_count"`           //공감수
	ComentCnt            int64                                  `json:"comment_count"`           //댓글수
	Regdt                string                                 `json:"registdate"`              //등록일
	PostListVotInfo                                             //카르텔게시물투표정보
	MmbPostSscrpYn       string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	MmbPostSscrpPlanInfo `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// CartChatRoom
type CartChatRoom struct {
	CartChatRoomNo string `json:"cartl_chttg_room_number"` //카르텔채팅방번호
}

// BltnAtclListInqReq "CART-04-002	게시물 목록 조회"
type BltnAtclListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	bmlcommon.PageInfoReq
}
type BltnAtclListInqReply struct {
	PostList []PostForBltnAtclListInq `json:"post_list"` // 게시물목록
}

// BltnAtclListInqReplyV120 "CART-04-002	게시물 목록 조회"
type BltnAtclListInqReplyV120 struct {
	PostList          []PostForBltnAtclListInqV120 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostForBltnAtclListInq 게시물목록
type PostForBltnAtclListInq struct {
	BrdNo        string                       `json:"board_number"`           // 게시판번호
	BrdTypCd     string                       `json:"board_type_code"`        // 게시판유형코드
	BltnNo       string                       `json:"bulletin_number"`        // 게시번호
	PostMmbNo    string                       `json:"post_member_number"`     // 게시회원번호
	PostMmbStCd  string                       `json:"post_member_state_code"` // 게시회원상태코드
	PostMmbNick  string                       `json:"post_member_nickname"`   // 게시물회원닉네임
	BlkMmbYn     string                       `json:"blok_member_fg"`         // 차단회원여부
	Ctt          string                       `json:"contents"`               // 내용
	SymptyIconCd string                       `json:"sympaty_icon_code"`      // 공감아이콘코드
	SymptyCnt    int64                        `json:"sympaty_count"`          // 공감수
	ComentCnt    int64                        `json:"comment_count"`          // 댓글수
	Regdt        string                       `json:"registdate"`             // 등록일
	VotYn        string                       `json:"vote_fg"`                // 투표여부
	PostFileList []PostFileForBltnAtclListInq `json:"post_file_list"`
}

// PostNFileForBltnAtclListInq 게시물 목록
type PostNFileForBltnAtclListInq struct {
	PostRegId    string
	BrdNo        string `json:"board_number"`           // 게시판번호
	BrdTypCd     string `json:"board_type_code"`        // 게시판유형코드
	BltnNo       string `json:"bulletin_number"`        // 게시번호
	PostMmbNo    string `json:"post_member_number"`     // 게시회원번호
	PostMmbStCd  string `json:"post_member_state_code"` // 게시회원상태코드
	PostMmbNick  string `json:"post_member_nickname"`   // 게시물회원닉네임
	BlkMmbYn     string `json:"blok_member_fg"`         // 차단회원여부
	Ctt          string `json:"contents"`               // 내용
	SymptyIconCd string `json:"sympaty_icon_code"`      // 공감아이콘코드
	SymptyCnt    int64  `json:"sympaty_count"`          // 공감수
	ComentCnt    int64  `json:"comment_count"`          // 댓글수
	Regdt        string `json:"registdate"`             // 등록일
	VotYn        string `json:"vote_fg"`                // 투표여부
	FileApndYn   string `json:"file_appendix_fg"`       // 파일첨부여부
	ApndFileDvCd string `json:"appendix_file_div_code"` // 첨부파일구분코드
	FileUrl      string `json:"file_url"`               // 파일URL
	FileTotal    int    // 파일의 총 개수
	FileSeq      int    // 파일 순번
}

// PostFileForBltnAtclListInq 게시물파일목록
type PostFileForBltnAtclListInq struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` // 첨부파일구분코드
	FileUrl      string `json:"file_url"`               // 파일URL
}

// PostForBltnAtclListInqV110 게시물목록
type PostForBltnAtclListInqV110 struct {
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
type PostForBltnAtclListInqV120 struct {
	BrdNo            string                       `json:"board_number"`            //게시판번호
	BrdTypCd         string                       `json:"board_type_code"`         //게시판유형코드
	BltnNo           string                       `json:"bulletin_number"`         //게시번호
	ProfNftCrdImgUrl string                       `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	NewBltnYn        string                       `json:"new_bulletin_fg"`         //신규게시여부
	PostMmbNo        string                       `json:"post_member_number"`      //게시회원번호
	PostMmbStCd      string                       `json:"post_member_state_code"`  //게시회원상태코드
	PostMmbNick      string                       `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn         string                       `json:"blok_member_fg"`          //차단회원여부
	Title            string                       `json:"title"`                   // 제목
	Ctt              string                       `json:"contents"`                //내용
	SymptyIconCd     string                       `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64                        `json:"sympaty_count"`           //공감수
	ComentCnt        int64                        `json:"comment_count"`           //댓글수
	Regdt            string                       `json:"registdate"`              //등록일
	PostListVotInfo                               //카르텔게시물투표정보
	PostFileList     []PostFileForPostInfoInqV120 `json:"post_file_list"`
	MmbPostSscrpYn   string                       `json:"member_post_subscrp_fg"`        //회원게시물구독여부
	MySscrpPlanInfo  MmbPostSscrpPlanInfo         `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
	BdyRlseYn        string                       `json:"bdy_release_fg"`                // 본문공개여부
	ComentRlseYn     string                       `json:"comment_release_fg"`            // 댓글공개여부
}

// PostNFileForBltnAtclListInqV110 게시물 목록
type PostNFileForBltnAtclListInqV110 struct {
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

// PostNFileForBltnAtclListInqV120 게시물 목록
type PostNFileForBltnAtclListInqV120 struct {
	CartPostRegId        string
	BrdNo                string                                 `json:"board_number"`            //게시판번호
	BrdTypCd             string                                 `json:"board_type_code"`         //게시판유형코드
	BltnNo               string                                 `json:"bulletin_number"`         //게시번호
	ProfNftCrdImgUrl     string                                 `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	NewBltnYn            string                                 `json:"new_bulletin_fg"`         //신규게시여부
	PostMmbNo            string                                 `json:"post_member_number"`      //게시회원번호
	PostMmbStCd          string                                 `json:"post_member_state_code"`  //게시회원상태코드
	PostMmbNick          string                                 `json:"post_member_nickname"`    //게시물회원닉네임
	BlkMmbYn             string                                 `json:"blok_member_fg"`          //차단회원여부
	Title                string                                 `json:"title"`                   // 제목
	Ctt                  string                                 `json:"contents"`                //내용
	SymptyIconCd         string                                 `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt            int64                                  `json:"sympaty_count"`           //공감수
	ComentCnt            int64                                  `json:"comment_count"`           //댓글수
	Regdt                string                                 `json:"registdate"`              //등록일
	BdyRlseYn            string                                 `json:"bdy_release_fg"`          // 본문공개여부
	ComentRlseYn         string                                 `json:"comment_release_fg"`      // 댓글공개여부
	PostListVotInfo                                             //카르텔게시물투표정보
	FileApndYn           string                                 `json:"file_appendix_fg"` //파일첨부여부
	AdminAuthYn          string                                 // 운영자 여부
	MmbPostSscrpYn       string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	MmbPostSscrpPlanInfo `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// CartMenuInqReq "CART-04-003	카르텔 메뉴 조회"
type CartMenuInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}
type CartMenuInqReply struct {
	ProfNftCrdImgUrl string                   `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Nick             string                   `json:"nickname"`                // 닉네임
	CartMmbGrdCd     string                   `json:"cartl_member_grade_code"` // 카르텔회원등급코드
	CartMmbGrdNm     string                   `json:"cartl_member_grade_name"` // 카르텔회원등급명
	BrdList          []BrdNAuthForCartMenuInq `json:"board_list"`              // 게시판목록
}

// CartMenuInqReplyV110 "CART-04-003	카르텔 메뉴 조회"
type CartMenuInqReplyV110 struct {
	ProfNftCrdImgUrl  string                       `json:"profle_nft_card_img_url"`     //프로필NFT카드이미지URL
	Nick              string                       `json:"nickname"`                    //닉네임
	CartMmbGrdNo      string                       `json:"cartl_member_grade_number"`   //카르텔회원등급번호
	CartMmbGrdNm      string                       `json:"cartl_member_grade_name"`     //카르텔회원등급명
	BrdList           []BrdNAuthForCartMenuInqV110 `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}
type CartMenuInqReplyV120 struct {
	ProfNftCrdImgUrl  string                       `json:"profle_nft_card_img_url"`     //프로필NFT카드이미지URL
	Nick              string                       `json:"nickname"`                    //닉네임
	CartMmbGrdNo      string                       `json:"cartl_member_grade_number"`   //카르텔회원등급번호
	CartMmbGrdNm      string                       `json:"cartl_member_grade_name"`     //카르텔회원등급명
	BrdList           []BrdNAuthForCartMenuInqV120 `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// ProfileForCartMenuInq 프로필 정보
type ProfileForCartMenuInq struct {
	CartNtryStCd     string `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"` // 카르텔가입상태코드
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"`                              // 프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                                             // 닉네임
	CartMmbGrdCd     string `json:"cartl_member_grade_code"`                              // 카르텔회원등급코드
	CartMmbGrdNm     string `json:"cartl_member_grade_name"`                              // 카르텔회원등급명
}

// BrdNAuthForCartMenuInq 게시판목록
type BrdNAuthForCartMenuInq struct {
	BrdNo     string                `json:"board_number"`      // 게시판번호
	BrdTypCd  string                `json:"board_type_code"`   // 게시판유형코드
	BrdNm     string                `json:"board_name"`        // 게시판명
	BrdBkmkYn string                `json:"board_bookmark_fg"` // 게시판즐겨찾기여부
	BrdAuth   BrdAuthForCartMenuInq `json:"board_authority"`   // 게시판권한
}

// BrdInfoForCartMenuInq 게시판목록
type BrdInfoForCartMenuInq struct {
	BrdNo        string `json:"board_number"`            // 게시판번호
	BrdTypCd     string `json:"board_type_code"`         // 게시판유형코드
	BrdNm        string `json:"board_name"`              // 게시판명
	BrdBkmkYn    string `json:"board_bookmark_fg"`       // 게시판즐겨찾기여부
	CartMmbGrdCd string `json:"cartl_member_grade_code"` // 카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                  // 등록여부
	InqYn        string `json:"inquiry_fg"`              // 조회여부
	ChgYn        string `json:"change_fg"`               // 수정여부
	DelYn        string `json:"delete_fg"`               // 삭제여부
	MvgYn        string `json:"moving_fg"`               // 이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`      // 관리자권한여부
}

// BrdAuthForCartMenuInq 게시판권한
type BrdAuthForCartMenuInq struct {
	CartMmbGrdCd string `json:"cartl_member_grade_code"` // 카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                  // 등록여부
	InqYn        string `json:"inquiry_fg"`              // 조회여부
	ChgYn        string `json:"change_fg"`               // 수정여부
	DelYn        string `json:"delete_fg"`               // 삭제여부
	MvgYn        string `json:"moving_fg"`               // 이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`      // 관리자권한여부
}

// BrdNAuthForCartMenuInqV110 게시판목록
type BrdNAuthForCartMenuInqV110 struct {
	BrdNo     string                    `json:"board_number"`      //게시판번호
	BrdTypCd  string                    `json:"board_type_code"`   //게시판유형코드
	BrdStCd   string                    `json:"board_state_code"`  //게시판상태코드
	BrdNm     string                    `json:"board_name"`        //게시판명
	BrdBkmkYn string                    `json:"board_bookmark_fg"` //게시판즐겨찾기여부
	BrdAuth   BrdAuthForCartMenuInqV110 `json:"board_authority"`   //게시판권한
}
type BrdNAuthForCartMenuInqV120 struct {
	BrdNo     string                    `json:"board_number"`      //게시판번호
	BrdSrtSeq int64                     `json:"board_sort_seqen"`  //게시판정렬순서
	BrdTypCd  string                    `json:"board_type_code"`   //게시판유형코드
	BrdStCd   string                    `json:"board_state_code"`  //게시판상태코드
	BrdNm     string                    `json:"board_name"`        //게시판명
	BrdRlseYn string                    `json:"board_release_fg"`  //게시판공개여부
	BrdBkmkYn string                    `json:"board_bookmark_fg"` //게시판즐겨찾기여부
	BrdAuth   BrdAuthForCartMenuInqV110 `json:"board_authority"`   //게시판권한
}

// BrdInfoForCartMenuInqV110 게시판목록
type BrdInfoForCartMenuInqV110 struct {
	BrdNo        string `json:"board_number"`              //게시판번호
	BrdTypCd     string `json:"board_type_code"`           //게시판유형코드
	BrdStCd      string `json:"board_state_code"`          //게시판상태코드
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

// BrdInfoForCartMenuInqV110 게시판목록
type BrdInfoForCartMenuInqV120 struct {
	BrdNo        string `json:"board_number"`              //게시판번호
	BrdSrtSeq    int64  `json:"board_sort_seqen"`          //게시판정렬순서
	BrdTypCd     string `json:"board_type_code"`           //게시판유형코드
	BrdStCd      string `json:"board_state_code"`          //게시판상태코드
	BrdNm        string `json:"board_name"`                //게시판명
	BrdRlseYn    string `json:"board_release_fg"`          //게시판공개여부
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

// ProfileForCartMenuInqV110 프로필 정보
type ProfileForCartMenuInqV110 struct {
	CartNtryStCd     string `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"` //카르텔가입상태코드
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"`                              //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                                             //닉네임
	CartMmbGrdRegId  string `json:"cartl_member_grade_reg_id"`                            //카르텔회원등급등록ID
	CartMmbGrdNo     string `json:"cartl_member_grade_number"`                            //카르텔회원등급번호
	CartMmbGrdNm     string `json:"cartl_member_grade_name"`                              //카르텔회원등급명
}

// BrdAuthForCartMenuInqV110 게시판권한
type BrdAuthForCartMenuInqV110 = BrdAuthForReply

// CartMenuBkmkRegReq "CART-04-004	카르텔 메뉴 즐겨찾기 등록/해제 요청"
type CartMenuBkmkRegReq struct {
	MmbNo     string `json:"member_number" binding:"required"`     // 회원번호
	CartNo    string `json:"cartl_number" binding:"required"`      // 카르텔번호
	BrdNo     string `json:"board_number" binding:"required"`      // 게시판번호
	BrdBkmkYn string `json:"board_bookmark_fg" binding:"required"` // 게시판즐겨찾기여부
}
type CartMenuBkmkRegReply struct {
	// 응답 데이터가 없음
}

// CartMenuBkmkRegReplyV110 "CART-04-004	카르텔 메뉴 즐겨찾기 등록/해제 요청"
type CartMenuBkmkRegReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdTypCbyCartMenuInqReq CART-04-005 게시판 유형별 카르텔 메뉴 조회
type BrdTypCbyCartMenuInqReq struct {
	MmbNo        string       `json:"member_number" binding:"required"`         //회원번호
	CartNo       string       `json:"cartl_number" binding:"required"`          //카르텔번호
	BrdTypCdList []BrdTypList `json:"board_type_code_list" binding:"omitempty"` //게시판유형코드목록
}
type BrdTypCbyCartMenuInqReply struct {
	BrdList           []BrdNAuthForCartMenuInqV120 `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}
type BrdTypList struct {
	BrdTypCd string `json:"board_type_code" binding:"required"` //게시판유형코드
	InqLim   int64  `json:"inquiry_limit" binding:"required"`   //조회한도
	SrtTrcn  string `json:"sort_condition" binding:"required"`  //정렬조건
}

// CartIvtnMmbListInqReq "CART-05-001	 카르텔 초대 회원 목록 조회"
type CartIvtnMmbListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     // 검색어
	bmlcommon.PageInfoReq
}
type CartIvtnMmbListInqReply struct {
	AllListCnt  string                     `json:"all_list_count"`    // 전체목록수
	FrndListCnt string                     `json:"friend_list_count"` // 친구목록수
	MmbListCnt  string                     `json:"member_list_count"` // 회원목록수
	MmbList     []MmbForCartIvtnMmbListInq `json:"member_list"`       // 회원목록
}

// CartIvtnMmbListInqReplyV110 "CART-05-001	 카르텔 초대 회원 목록 조회"
type CartIvtnMmbListInqReplyV110 struct {
	AllListCnt        string                     `json:"all_list_count"`              //전체목록수
	FrndListCnt       string                     `json:"friend_list_count"`           //친구목록수
	MmbListCnt        string                     `json:"member_list_count"`           //회원목록수
	MmbList           []MmbForCartIvtnMmbListInq `json:"member_list"`                 //회원목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply     `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// MmbForCartIvtnMmbListInq 회원목록
type MmbForCartIvtnMmbListInq struct {
	MmbNo            string `json:"member_number"`           // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                // 닉네임
	FrndYn           string `json:"friend_fg"`               // 친구여부
	IvtnPosbYn       string `json:"invitation_possible_fg"`  // 초대가능여부
}

// CartIvtnReqReq "CART-05-002	 카르텔 초대 요청"
type CartIvtnReqReq struct {
	MmbNo     string `json:"member_number" binding:"required"`            // 회원번호
	CartNo    string `json:"cartl_number" binding:"required"`             // 카르텔번호
	IvtnMmbNo string `json:"invitation_member_number" binding:"required"` // 초대회원번호
}
type CartIvtnReqReply struct {
	// nothing
}

// CartIvtnReqReplyV110 "CART-05-002	 카르텔 초대 요청"
type CartIvtnReqReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdListInqReq "CART-10-001	게시판 목록 조회"
type BrdListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	bmlcommon.PageInfoReq
}
type BrdListInqReply struct {
	BrdList []BrdNAuthForBrdListInq `json:"board_list"` // 게시판목록
}

// BrdListInqReplyV110 "CART-10-001	게시판 목록 조회"
type BrdListInqReplyV110 struct {
	BrdList           []BrdNAuthForBrdListInqV110 `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply      `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdForBrdListInq 게시판목록
type BrdForBrdListInq struct {
	BrdNo        string `json:"board_number"`            // 게시판번호
	BrdTypCd     string `json:"board_type_code"`         // 게시판유형코드
	BrdTypNm     string `json:"board_type_name"`         // 게시판유형명
	BrdNm        string `json:"board_name"`              // 게시판명
	CartMmbGrdCd string `json:"cartl_member_grade_code"` // 카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                  // 등록여부
	InqYn        string `json:"inquiry_fg"`              // 조회여부
	ChgYn        string `json:"change_fg"`               // 수정여부
	DelYn        string `json:"delete_fg"`               // 삭제여부
	MvgYn        string `json:"moving_fg"`               // 이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`      // 관리자권한여부
}

// BrdNAuthForBrdListInq 게시판목록
type BrdNAuthForBrdListInq struct {
	BrdNo    string               `json:"board_number"`    // 게시판번호
	BrdTypCd string               `json:"board_type_code"` // 게시판유형코드
	BrdTypNm string               `json:"board_type_name"` // 게시판유형명
	BrdNm    string               `json:"board_name"`      // 게시판명
	BrdAuth  BrdAuthForBrdListInq `json:"board_authority"` // 게시판권한
}

// BrdAuthForBrdListInq 게시판권한
type BrdAuthForBrdListInq struct {
	CartMmbGrdCd string `json:"cartl_member_grade_code"` // 카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                  // 등록여부
	InqYn        string `json:"inquiry_fg"`              // 조회여부
	ChgYn        string `json:"change_fg"`               // 수정여부
	DelYn        string `json:"delete_fg"`               // 삭제여부
	MvgYn        string `json:"moving_fg"`               // 이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`      // 관리자권한여부
}

// BrdForBrdListInqV110 게시판목록
type BrdForBrdListInqV110 struct {
	BrdNo        string `json:"board_number"`              //게시판번호
	BrdTypCd     string `json:"board_type_code"`           //게시판유형코드
	BrdTypNm     string `json:"board_type_name"`           //게시판유형명
	BrdStCd      string `json:"board_state_code"`          //게시판상태코드
	BrdStNm      string `json:"board_state_name"`          //게시판상태명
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

// BrdNAuthForBrdListInqV110 게시판목록
type BrdNAuthForBrdListInqV110 struct {
	BrdNo    string                   `json:"board_number"`     //게시판번호
	BrdTypCd string                   `json:"board_type_code"`  //게시판유형코드
	BrdTypNm string                   `json:"board_type_name"`  //게시판유형명
	BrdStCd  string                   `json:"board_state_code"` //게시판상태코드
	BrdStNm  string                   `json:"board_state_name"` //게시판상태명
	BrdNm    string                   `json:"board_name"`       //게시판명
	BrdAuth  BrdAuthForBrdListInqV110 `json:"board_authority"`  //게시판권한
}

// BrdAuthForBrdListInqV110 게시판권한
type BrdAuthForBrdListInqV110 = BrdAuthForReply

// BrdListInqReplyV120 "CART-10-001	게시판 목록 조회"
type BrdListInqReplyV120 struct {
	BrdList           []BrdNAuthForBrdListInqV120 `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply      `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdForBrdListInqV120 게시판목록
type BrdForBrdListInqV120 struct {
	BrdNo                    string `json:"board_number"`                            //게시판번호
	BrdTypCd                 string `json:"board_type_code"`                         //게시판유형코드
	BrdTypNm                 string `json:"board_type_name"`                         //게시판유형명
	BrdStCd                  string `json:"board_state_code"`                        //게시판상태코드
	BrdStNm                  string `json:"board_state_name"`                        //게시판상태명
	BrdNm                    string `json:"board_name"`                              //게시판명
	BrdRlseYn                string `json:"board_release_fg"`                        //게시판공개여부
	SscrpBrdAdminAuthSettpYn string `json:"subscrp_board_admin_authority_settup_fg"` //구독게시판운영자권한설정여부
	CartMmbGrdNo             string `json:"cartl_member_grade_number"`               //카르텔회원등급번호
	CartMmbGrdNm             string `json:"cartl_member_grade_name"`                 //카르텔회원등급명
	RegYn                    string `json:"reg_fg"`                                  //등록여부
	InqYn                    string `json:"inquiry_fg"`                              //조회여부
	ChgYn                    string `json:"change_fg"`                               //수정여부
	DelYn                    string `json:"delete_fg"`                               //삭제여부
	MvgYn                    string `json:"moving_fg"`                               //이동여부
	AdmnAuthYn               string `json:"admin_authority_fg"`                      //관리자권한여부
}

// BrdNAuthForBrdListInqV120 게시판목록
type BrdNAuthForBrdListInqV120 struct {
	BrdNo                    string                   `json:"board_number"`                            //게시판번호
	BrdTypCd                 string                   `json:"board_type_code"`                         //게시판유형코드
	BrdTypNm                 string                   `json:"board_type_name"`                         //게시판유형명
	BrdStCd                  string                   `json:"board_state_code"`                        //게시판상태코드
	BrdStNm                  string                   `json:"board_state_name"`                        //게시판상태명
	BrdNm                    string                   `json:"board_name"`                              //게시판명
	BrdRlseYn                string                   `json:"board_release_fg"`                        //게시판공개여부
	SscrpBrdAdminAuthSettpYn string                   `json:"subscrp_board_admin_authority_settup_fg"` //구독게시판운영자권한설정여부
	BrdAuth                  BrdAuthForBrdListInqV110 `json:"board_authority"`                         //게시판권한
}

// BrdRegReq "CART-10-002	게시판 등록 요청"
type BrdRegReq struct {
	MmbNo     string             `json:"member_number" binding:"required"`    // 회원번호
	CartNo    string             `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNm     string             `json:"board_name" binding:"required"`       // 게시판명
	BrdRlseYn string             `json:"board_release_fg" binding:"required"` // 게시판공개여부
	BrdAuth   []BrdAuthForBrdReg `json:"board_authority" binding:"omitempty"` // 게시판권한
}
type BrdRegReply struct {
	// nothing
}

// BrdRegReqV110 "CART-10-002	게시판 등록 요청"
type BrdRegReqV110 struct {
	MmbNo     string                 `json:"member_number" binding:"required"`    //회원번호
	CartNo    string                 `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdTypCd  string                 `json:"board_type_code" binding:"omitempty"` //게시판유형코드
	BrdNm     string                 `json:"board_name" binding:"required"`       //게시판명
	BrdRlseYn string                 `json:"board_release_fg" binding:"required"` //게시판공개여부
	BrdAuth   []BrdAuthForBrdRegV110 `json:"board_authority" binding:"omitempty"` //게시판권한
}
type BrdRegReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdAuthForBrdReg 게시판권한
type BrdAuthForBrdReg struct {
	CartMmbGrdCd string `json:"cartl_member_grade_code" binding:"required"` // 카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                                     // 등록여부
	InqYn        string `json:"inquiry_fg"`                                 // 조회여부
	ChgYn        string `json:"change_fg"`                                  // 수정여부
	DelYn        string `json:"delete_fg"`                                  // 삭제여부
	MvgYn        string `json:"moving_fg"`                                  // 이동여부
	AdmnAuthYn   string `json:"admin_authority_fg" binding:"required"`      // 관리자권한여부
}

func (ba *BrdAuthForBrdReg) InitBrdAuthForBrdReg() {
	ba.CartMmbGrdCd = ""
	ba.RegYn = ""
	ba.InqYn = ""
	ba.ChgYn = ""
	ba.DelYn = ""
	ba.MvgYn = ""
	ba.AdmnAuthYn = ""
}

// BrdAuthForBrdRegV110 게시판권한
type BrdAuthForBrdRegV110 = BrdAuthForReq

func (ba *BrdAuthForBrdRegV110) InitBrdAuthForBrdRegV110() {
	ba.CartMmbGrdNo = ""
	ba.RegYn = ""
	ba.InqYn = ""
	ba.ChgYn = ""
	ba.DelYn = ""
	ba.MvgYn = ""
	ba.AdmnAuthYn = ""
}

// BrdChgReq "CART-10-003	게시판 수정 요청"
type BrdChgReq struct {
	MmbNo     string             `json:"member_number" binding:"required"`    // 회원번호
	CartNo    string             `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNo     string             `json:"board_number" binding:"required"`     // 게시판번호
	BrdNm     string             `json:"board_name" binding:"required"`       // 게시판명
	BrdRlseYn string             `json:"board_release_fg" binding:"required"` // 게시판공개여부
	BrdAuth   []BrdAuthForBrdChg `json:"board_authority" binding:"omitempty"` // 게시판권한
}
type BrdChgReply struct {
	// nothing
}

// BrdChgReqV110 "CART-10-003	게시판 수정 요청"
type BrdChgReqV110 struct {
	MmbNo     string                 `json:"member_number" binding:"required"`    //회원번호
	CartNo    string                 `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNo     string                 `json:"board_number" binding:"required"`     //게시판번호
	BrdNm     string                 `json:"board_name" binding:"required"`       //게시판명
	BrdRlseYn string                 `json:"board_release_fg" binding:"required"` //게시판공개여부
	BrdAuth   []BrdAuthForBrdChgV110 `json:"board_authority" binding:"omitempty"` //게시판권한
}
type BrdChgReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartBrdAuthInfoForBrdChg
type CartBrdAuthInfoForBrdChg struct {
	CartBrdRegId    string       `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"`            // 카르텔게시판등록ID
	CartMmbGrdRegId string       `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` // 카르텔회원등급등록ID
	CartMmbGrdNo    string       `json:"cartl_member_grade_number" gorm:"column:cart_mmb_grd_no"`                  // 카르텔회원등급번호
	CartMmbDvCd     string       `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`                       // 카르텔회원구분코드
	CartMmbGrdNm    string       `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`                    // 카르텔회원등급명
	AuthSeq         int64        `json:"authority_seqen" gorm:"column:auth_seq"`                                   // 권한순서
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

// BrdAuthForBrdChg 게시판권한
type BrdAuthForBrdChg struct {
	CartMmbGrdCd string `json:"cartl_member_grade_code" binding:"omitempty"` // 카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                                      // 등록여부
	InqYn        string `json:"inquiry_fg"`                                  // 조회여부
	ChgYn        string `json:"change_fg"`                                   // 수정여부
	DelYn        string `json:"delete_fg"`                                   // 삭제여부
	MvgYn        string `json:"moving_fg"`                                   // 이동여부
	AdmnAuthYn   string `json:"admin_authority_fg" binding:"omitempty"`      // 관리자권한여부
}

// BrdAuthForBrdChgV110 게시판권한
type BrdAuthForBrdChgV110 = BrdAuthForReq

// BrdDelReq "CART-10-004	게시판 삭제 요청"
type BrdDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  // 게시판번호
}
type BrdDelReply struct {
	// nothing
}

// BrdDelReplyV110 "CART-10-004	게시판 삭제 요청"
type BrdDelReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdAuthPlcyInqReq "CART-10-005	게시판 권한 정책 조회"
type BrdAuthPlcyInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  // 게시판번호
}
type BrdAuthPlcyInqReply struct {
	BrdAuth []BrdAuthForBrdAuthPlcyInq `json:"board_authority"` // 게시판권한
}

// BrdAuthPlcyInqReplyV110 "CART-10-005	게시판 권한 정책 조회"
type BrdAuthPlcyInqReplyV110 struct {
	BrdAuths          []BrdAuthForBrdAuthPlcyInqV110 `json:"board_authority"`             //게시판권한
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply         `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

type BrdAuthForBrdAuthPlcyInq struct {
	CartMmbGrdCd string `json:"cartl_member_grade_code" binding:"required"` // 카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                                     // 등록여부
	InqYn        string `json:"inquiry_fg"`                                 // 조회여부
	ChgYn        string `json:"change_fg"`                                  // 수정여부
	DelYn        string `json:"delete_fg"`                                  // 삭제여부
	MvgYn        string `json:"moving_fg"`                                  // 이동여부
	AdmnAuthYn   string `json:"admin_authority_fg" binding:"required"`      // 관리자권한여부
}

type BrdAuthForBrdAuthPlcyInqV110 struct {
	CartMmbDvCd string `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"` //카르텔회원구분코드
	BaseAuthYn  string `json:"base_authority_fg" gorm:"column:base_auth_yn"`       //기본권한여부
	RowNum      int64  `json:"row_number"`                                         //순번
	BrdAuthForReply
}

// BrdListIdxChgReq "CART-10-006 게시판	목록	순번	수정	요청"
type BrdListIdxChgReq struct {
	MmbNo   string                       `json:"member_number" binding:"required"` // 회원번호
	CartNo  string                       `json:"cartl_number" binding:"required"`  // 카르텔번호
	BrdList []BrdListForBrdListIdxChgReq `json:"board_list" binding:"required"`    // 게시판목록
}
type BrdListIdxChgReply struct {
	CartNo  string                         `json:"cartl_number"` // 카르텔번호
	BrdList []BrdListForBrdListIdxChgReply `json:"board_list"`   // 게시판목록
}

// BrdListIdxChgReplyV110 "CART-10-006 게시판	목록	순번	수정	요청"
type BrdListIdxChgReplyV110 struct {
	CartNo            string                         `json:"cartl_number"`                //카르텔번호
	BrdList           []BrdListForBrdListIdxChgReply `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply         `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

type BrdListForBrdListIdxChgReq struct {
	BrdNo  string `json:"board_number" binding:"required"` // 게시판번호
	SrtSeq int64  `json:"sort_seqen" binding:"required"`   // 정렬순서
}

type BrdListForBrdListIdxChgReply struct {
	BrdNo    string `json:"board_number"`    // 게시판번호
	BrdNm    string `json:"board_name"`      // 게시판명
	BrdTypCd string `json:"board_type_code"` // 게시판유형코드
	SrtSeq   int64  `json:"sort_seqen"`      // 정렬순서
}

// BrdActvStSettpReqInfo 게시판활성상태설정요청정보
type BrdActvStSettpReqInfo struct {
	MmbNo    string `json:"member_number" binding:"required"`    // 회원번호
	CartNo   string `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`     // 게시판번호
	BrdTypCd string `json:"board_type_code" binding:"required"`  // 게시판유형코드
	BrdStCd  string `json:"board_state_code" binding:"required"` // 게시판상태코드
}

// PostComentListInqReq "CART-15-001	댓글 목록 조회"
type PostComentListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
	bmlcommon.PageInfoReq
}
type PostComentListInqReply struct {
	ComentList []ComentForPostComentListInq `json:"comment_list"` // 댓글목록
}

// PostComentListInqReplyV110 "CART-15-001	댓글 목록 조회"
type PostComentListInqReplyV110 struct {
	ComentList        []ComentForPostComentListInq `json:"comment_list"`                //댓글목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// ComentForPostComentListInq 댓글목록
type ComentForPostComentListInq struct {
	ComentNo                  string `json:"comment_number"`                         // 댓글번호
	UprComentNo               string `json:"upper_comment_number"`                   // 상위댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  // 댓글회원번호
	ComentMmbStCd             string `json:"comment_member_state_code"`              // 댓글회원상태코드
	ComentMmbNick             string `json:"comment_member_nickname"`                // 댓글회원닉네임
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` // 댓글회원프로필NFT카드이미지URL
	ComentLvl                 int64  `json:"comment_level"`                          // 댓글레벨
	Coment                    string `json:"comment"`                                // 댓글
	ComentImgUrl              string `json:"comment_img_url"`                        // 댓글이미지URL
	ComentDelYn               string `json:"comment_delete_fg"`                      // 댓글삭제여부
	BlkMmbYn                  string `json:"blok_member_fg"`                         // 차단회원여부
	Regdt                     string `json:"registdate"`                             // 등록일
}

// PostComentRegReq "CART-15-002	댓글 등록 요청"
type PostComentRegReq struct {
	MmbNo        string `json:"member_number" binding:"required"`         // 회원번호
	CartNo       string `json:"cartl_number" binding:"required"`          // 카르텔번호
	BrdNo        string `json:"board_number" binding:"required"`          // 게시판번호
	BltnNo       string `json:"bulletin_number" binding:"required"`       // 게시번호
	UprComentNo  string `json:"upper_comment_number" binding:"omitempty"` // 상위댓글번호
	Coment       string `json:"comment" binding:"required"`               // 댓글
	ComentImgUrl string `json:"comment_img_url" binding:"omitempty"`      // 댓글이미지URL
}
type PostComentRegReply struct {
	ComentNo string `json:"comment_number"` // 댓글번호
}

// PostComentRegReplyV110 "CART-15-002	댓글 등록 요청"
type PostComentRegReplyV110 struct {
	ComentNo          string                 `json:"comment_number"`              //댓글번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

type PostNBlk struct {
	CartPostRegId     string         `json:"cartl_post_reg_id"`                                    // 카르텔게시물등록ID
	CartBrdRegId      string         `json:"cartl_board_reg_id"`                                   // 카르텔게시판등록ID
	CartNm            string         `json:"cartl_name" gorm:"column:cart_nm"`                     // 카르텔명
	BrdNo             string         `json:"board_number"`                                         // 게시판번호
	BrdTypCd          string         `json:"board_type_code"`                                      // 게시판유형코드
	BrdNm             string         `json:"board_name" gorm:"column:brd_nm"`                      // 게시판명
	PrtsCartPostRegId string         `json:"parents_cartl_post_reg_id"`                            // 부모카르텔게시물등록ID
	PostLvl           int64          `json:"post_level"`                                           // 게시물레벨
	MmbRegId          string         `json:"member_reg_id"`                                        // 회원등록ID
	CartNtryStCd      string         `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"` // 카르텔가입상태코드
	BltnNo            string         `json:"bulletin_number"`                                      // 게시번호
	Title             string         `json:"title"`                                                // 제목
	Ctt               string         `json:"contents"`                                             // 내용
	PostStCd          string         `json:"post_state_code"`                                      // 게시물상태코드
	FileApndYn        string         `json:"file_appendix_fg"`                                     // 파일첨부여부
	VotYn             string         `json:"vote_fg"`                                              // 투표여부
	FileTotCnt        int64          `json:"file_tot_count"`                                       // 파일총수
	ComentTotCnt      int64          `json:"comment_tot_count"`                                    // 댓글총수
	ComentWrtgYn      string         `json:"comment_writing_fg"`                                   // 댓글작성여부
	Regdt             time.Time      `json:"registdate"`                                           // 등록일
	Regr              string         `json:"regusr"`                                               // 등록자
	Moddt             sql.NullTime   `json:"moddate"`                                              // 수정일
	Modifr            sql.NullString `json:"modusr"`                                               // 수정자
	BlkMmbRegId       string         `json:"blok_member_reg_id"`                                   // 차단회원등록ID
	Blkfrddt          time.Time      `json:"blokfrenddate"`                                        // 차단일
}

// PostComentChgReq "CART-15-003	댓글 수정 요청"
type PostComentChgReq struct {
	MmbNo        string `json:"member_number" binding:"required"`    // 회원번호
	CartNo       string `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNo        string `json:"board_number" binding:"required"`     // 게시판번호
	BltnNo       string `json:"bulletin_number" binding:"required"`  // 게시번호
	ComentNo     string `json:"comment_number" binding:"required"`   // 댓글번호
	Coment       string `json:"comment" binding:"required"`          // 댓글
	ComentImgUrl string `json:"comment_img_url" binding:"omitempty"` // 댓글이미지URL
}
type PostComentChgReply struct {
	// nothing
}

// PostComentChgReplyV110 "CART-15-003	댓글 수정 요청"
type PostComentChgReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostComentDelReq "CART-15-004	댓글 삭제 요청"
type PostComentDelReq struct {
	MmbNo    string `json:"member_number" binding:"required"`   // 회원번호
	CartNo   string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo   string `json:"bulletin_number" binding:"required"` // 게시번호
	ComentNo string `json:"comment_number" binding:"required"`  // 댓글번호
}
type PostComentDelReply struct {
	// nothing
}

// PostComentDelReplyV110 "CART-15-004	댓글 삭제 요청"
type PostComentDelReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

type CommentInfoForPostComentDel struct {
	dbmlmafiacart.PostComent
	ReqrCartMmbGrdCd string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` // 삭제 요청자의 카르텔회원등급코드 - 보스, 언더보스 확인용
}

// PostComentDclReq "CART-15-005	댓글 신고 요청"
type PostComentDclReq struct {
	MmbNo          string `json:"member_number" binding:"required"`                   // 회원번호
	CartNo         string `json:"cartl_number" binding:"required"`                    // 카르텔번호
	BrdNo          string `json:"board_number" binding:"required"`                    // 게시판번호
	BltnNo         string `json:"bulletin_number" binding:"required"`                 // 게시번호
	ComentNo       string `json:"comment_number" binding:"required"`                  // 댓글번호
	ComentDclRsnCd string `json:"comment_declaration_reason_code" binding:"required"` // 댓글신고사유코드
}
type PostComentDclReply struct {
	// nothing
}

// PostComentDclReplyV110 "CART-15-005	댓글 신고 요청"
type PostComentDclReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostComentInfoInqReq CART-15-006	댓글 정보 조회
type PostComentInfoInqReq struct {
	MmbNo    string `json:"member_number" binding:"required"`   // 회원번호
	CartNo   string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo   string `json:"bulletin_number" binding:"required"` // 게시번호
	ComentNo string `json:"comment_number" binding:"required"`  // 댓글번호
}
type PostComentInfoInqReply struct {
	ComentNo                  string `json:"comment_number"`                         // 댓글번호
	UprComentNo               string `json:"upper_comment_number"`                   // 상위댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  // 댓글회원번호
	ComentMmbStCd             string `json:"comment_member_state_code"`              // 댓글회원상태코드
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` // 댓글회원프로필NFT카드이미지URL
	ComentMmbNick             string `json:"comment_member_nickname"`                // 댓글회원닉네임
	ComentLvl                 int64  `json:"comment_level"`                          // 댓글레벨
	Coment                    string `json:"comment"`                                // 댓글
	ComentImgUrl              string `json:"comment_img_url"`                        // 댓글이미지URL
	ComentDelYn               string `json:"comment_delete_fg"`                      // 댓글삭제여부
	BlkMmbYn                  string `json:"blok_member_fg"`                         // 차단회원여부
	Regdt                     string `json:"registdate"`                             // 등록일
}

// PostComentInfoInqReplyV110 CART-15-006	댓글 정보 조회
type PostComentInfoInqReplyV110 struct {
	PostComentInfoForPostComentInfoInq
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

type PostComentInfoForPostComentInfoInq struct {
	ComentNo                  string `json:"comment_number"`                         //댓글번호
	UprComentNo               string `json:"upper_comment_number"`                   //상위댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  //댓글회원번호
	ComentMmbStCd             string `json:"comment_member_state_code"`              //댓글회원상태코드
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` //댓글회원프로필NFT카드이미지URL
	ComentMmbNick             string `json:"comment_member_nickname"`                //댓글회원닉네임
	ComentLvl                 int64  `json:"comment_level"`                          //댓글레벨
	Coment                    string `json:"comment"`                                //댓글
	ComentImgUrl              string `json:"comment_img_url"`                        //댓글이미지URL
	ComentDelYn               string `json:"comment_delete_fg"`                      //댓글삭제여부
	BlkMmbYn                  string `json:"blok_member_fg"`                         //차단회원여부
	Regdt                     string `json:"registdate"`                             //등록일
}

// PostSymptyRegChgReq "CART-16-001	공감 등록/수정 요청"
type PostSymptyRegChgReq struct {
	MmbNo        string `json:"member_number" binding:"required"`     // 회원번호
	CartNo       string `json:"cartl_number" binding:"required"`      // 카르텔번호
	BrdNo        string `json:"board_number" binding:"required"`      // 게시판번호
	BltnNo       string `json:"bulletin_number" binding:"required"`   // 게시번호
	SymptyIconCd string `json:"sympaty_icon_code" binding:"required"` // 공감아이콘코드
}
type PostSymptyRegChgReply struct {
	// nothing
}

// PostSymptyRegChgReplyV110 "CART-16-001	공감 등록/수정 요청"
type PostSymptyRegChgReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostSymptyInqReq "CART-16-002	공감 목록 조회"
type PostSymptyInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type PostSymptyInqReply struct {
	SymptyList []SymptyForPostSymptyInq `json:"sympaty_list"` // 공감목록
}

// PostSymptyInqReplyV110 "CART-16-002	공감 목록 조회"
type PostSymptyInqReplyV110 struct {
	SymptyList        []SymptyForPostSymptyInq `json:"sympaty_list"`                //공감목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply   `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// SymptyForPostSymptyInq 공감목록
type SymptyForPostSymptyInq struct {
	MmbNo               string `json:"member_number"`                  // 회원번호
	MmbProfNftCrdImgUrl string `json:"member_profle_nft_card_img_url"` // 회원프로필NFT카드이미지URL
	Nick                string `json:"nickname"`                       // 닉네임
	SymptyIconCd        string `json:"sympaty_icon_code"`              // 공감아이콘코드
}

// RegBrdInqReq "CART-17-001	등록용 게시판 목록 조회"
type RegBrdInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}
type RegBrdInqReply struct {
	BrdList []BrdForRegBrdInq `json:"board_list"` // 게시판목록
}

// RegBrdInqReplyV110 "CART-17-001	등록용 게시판 목록 조회"
type RegBrdInqReplyV110 struct {
	BrdList           []BrdForRegBrdInq      `json:"board_list"`                  //게시판목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// BrdForRegBrdInq 게시판목록
type BrdForRegBrdInq struct {
	BrdNo     string `json:"board_number"`      // 게시판번호
	BrdTypCd  string `json:"board_type_code"`   // 게시판유형코드
	BrdNm     string `json:"board_name"`        // 게시판명
	BrdBkmkYn string `json:"board_bookmark_fg"` // 게시판즐겨찾기여부
}

// PostInfoInqReq "CART-17-002	게시물 정보 조회"
type PostInfoInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type PostInfoInqReply struct {
	BrdNo                   string                   `json:"board_number"`                        // 게시판번호
	BrdTypCd                string                   `json:"board_type_code"`                     // 게시판유형코드
	BltnNo                  string                   `json:"bulletin_number"`                     // 게시번호
	PostCtt                 string                   `json:"post_contents"`                       // 게시물내용
	PostMmbNo               string                   `json:"post_member_number"`                  // 게시물회원번호
	PostMmbStCd             string                   `json:"post_member_state_code"`              // 게시회원상태코드
	PostMmbProfNftCrdImgUrl string                   `json:"post_member_profle_nft_card_img_url"` // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                   `json:"post_member_nickname"`                // 게시물회원닉네임
	PostRegdt               string                   `json:"post_registdate"`                     // 게시물등록일
	FileApndYn              string                   `json:"file_appendix_fg"`                    // 파일첨부여부
	VotYn                   string                   `json:"vote_fg"`                             // 투표여부
	FileTotCnt              int64                    `json:"file_tot_count"`                      // 파일총수
	ComentTotCnt            int64                    `json:"comment_tot_count"`                   // 댓글총수
	ComentWrtgYn            string                   `json:"comment_writing_fg"`                  // 댓글작성여부
	VotPtcnPpleCnt          int64                    `json:"vote_participation_people_count"`     // 투표참여인원수
	PostFileList            []PostFileForPostInfoInq `json:"post_file_list"`                      // 게시물파일목록
	VotInfo                 VotInfoForPostInfoInq    `json:"vote_info"`                           // 투표정보
	VotList                 []VotItemForPostInfoInq  `json:"vote_list"`                           // 투표목록
	SymptyList              []SymptyForPostInfoInq   `json:"sympaty_list"`                        // 공감목록
	ComentList              []ComentForPostInfoInq   `json:"comment_list"`                        // 댓글목록
}
type PostInfoForPostInfoInq struct {
	CartPostRegId           string
	CartPostStCd            string
	BrdNo                   string `json:"board_number"`                        // 게시판번호
	BrdTypCd                string `json:"board_type_code"`                     // 게시판유형코드
	BltnNo                  string `json:"bulletin_number"`                     // 게시번호
	PostCtt                 string `json:"post_contents"`                       // 게시물내용
	PostMmbNo               string `json:"post_member_number"`                  // 게시물회원번호
	PostMmbStCd             string `json:"post_member_state_code"`              // 게시회원상태코드
	PostMmbProfNftCrdImgUrl string `json:"post_member_profle_nft_card_img_url"` // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string `json:"post_member_nickname"`                // 게시물회원닉네임
	PostRegdt               string `json:"post_registdate"`                     // 게시물등록일
	FileApndYn              string `json:"file_appendix_fg"`                    // 파일첨부여부
	VotYn                   string `json:"vote_fg"`                             // 투표여부
	FileTotCnt              int64  `json:"file_tot_count"`                      // 파일총수
	ComentTotCnt            int64  `json:"comment_tot_count"`                   // 댓글총수
	ComentWrtgYn            string `json:"comment_writing_fg"`                  // 댓글작성여부
	BlkMmbYn                string `json:"blok_member_fg"`                      // 차단회원여부
	VotPtcnPpleCnt          int64  `json:"vote_participation_people_count"`     // 투표참여인원수
}

// PostInfoInqReplyV110 "CART-17-002	게시물 정보 조회"
type PostInfoInqReplyV110 struct {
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
type PostInfoForPostInfoInqV110 struct {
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

// PostInfoInqReplyV120 "CART-17-002	게시물 정보 조회"
type PostInfoInqReplyV120 struct {
	BrdNo                   string                       `json:"board_number"`                        // 게시판번호
	BrdTypCd                string                       `json:"board_type_code"`                     // 게시판유형코드
	BltnNo                  string                       `json:"bulletin_number"`                     // 게시번호
	PostTitle               string                       `json:"post_title"`                          //게시물제목
	PostCtt                 string                       `json:"post_contents"`                       // 게시물내용
	PostMmbNo               string                       `json:"post_member_number"`                  // 게시물회원번호
	PostMmbStCd             string                       `json:"post_member_state_code"`              // 게시회원상태코드
	PostMmbProfNftCrdImgUrl string                       `json:"post_member_profle_nft_card_img_url"` // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                       `json:"post_member_nickname"`                // 게시물회원닉네임
	PostRegdt               string                       `json:"post_registdate"`                     // 게시물등록일
	FileApndYn              string                       `json:"file_appendix_fg"`                    // 파일첨부여부
	VotYn                   string                       `json:"vote_fg"`                             // 투표여부
	FileTotCnt              int64                        `json:"file_tot_count"`                      // 파일총수
	ComentTotCnt            int64                        `json:"comment_tot_count"`                   // 댓글총수
	ComentWrtgYn            string                       `json:"comment_writing_fg"`                  // 댓글작성여부
	VotPtcnPpleCnt          int64                        `json:"vote_participation_people_count"`     // 투표참여인원수
	PostFileList            []PostFileForPostInfoInqV120 `json:"post_file_list"`                      // 게시물파일목록
	VotInfo                 VotInfoForPostInfoInq        `json:"vote_info"`                           // 투표정보
	VotList                 []VotItemForPostInfoInq      `json:"vote_list"`                           // 투표목록
	SymptyList              []SymptyForPostInfoInq       `json:"sympaty_list"`                        // 공감목록
	ComentList              []ComentForPostInfoInq       `json:"comment_list"`                        // 댓글목록
	CartMmbGrdChgInfo       CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"`         //카르텔회원등급변경정보
}
type PostInfoForPostInfoInqV120 struct {
	CartPostRegId           string
	CartPostStCd            string
	BrdNo                   string                                 `json:"board_number"`                        // 게시판번호
	BrdTypCd                string                                 `json:"board_type_code"`                     // 게시판유형코드
	BltnNo                  string                                 `json:"bulletin_number"`                     // 게시번호
	PrtsPostNo              string                                 `json:"parents_post_number"`                 //부모게시물번호
	PostLvl                 int64                                  `json:"post_level"`                          //게시물레벨
	CtgrCd                  string                                 `json:"catgy_code"`                          //카테고리코드
	SrtSeq                  int64                                  `json:"sort_seqen"`                          //정렬순서
	PostTitle               string                                 `json:"post_title"`                          //게시물제목
	PostCtt                 string                                 `json:"post_contents"`                       // 게시물내용
	PostMmbNo               string                                 `json:"post_member_number"`                  // 게시물회원번호
	PostMmbStCd             string                                 `json:"post_member_state_code"`              // 게시회원상태코드
	PostMmbProfNftCrdImgUrl string                                 `json:"post_member_profle_nft_card_img_url"` // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                                 `json:"post_member_nickname"`                // 게시물회원닉네임
	PostRegdt               string                                 `json:"post_registdate"`                     // 게시물등록일
	FileApndYn              string                                 `json:"file_appendix_fg"`                    // 파일첨부여부
	PostListVotInfo                                                // 카르텔게시물투표정보
	FileTotCnt              int64                                  `json:"file_tot_count"`                  // 파일총수
	ComentTotCnt            int64                                  `json:"comment_tot_count"`               // 댓글총수
	SymptyIconCd            string                                 `json:"sympaty_icon_code"`               //공감아이콘코드
	SymptyCnt               int64                                  `json:"sympaty_count"`                   //공감수
	Regdt                   string                                 `json:"registdate"`                      //등록일
	ComentWrtgYn            string                                 `json:"comment_writing_fg"`              // 댓글작성여부
	BlkMmbYn                string                                 `json:"blok_member_fg"`                  // 차단회원여부
	VotPtcnPpleCnt          int64                                  `json:"vote_participation_people_count"` // 투표참여인원수
	BdyRlseYn               string                                 `json:"bdy_release_fg"`                  // 본문공개여부
	ComentRlseYn            string                                 `json:"comment_release_fg"`              // 댓글공개여부
	AdminAuthYn             string                                 // 댓글공개여부
	MmbPostSscrpYn          string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	MmbPostSscrpPlanInfo    `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}

// PostFileForPostInfoInq 게시물파일목록
type PostFileForPostInfoInq struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code"` // 게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url"`               // 게시물파일URL
	PostFileNm       string `json:"post_file_name"`              // 게시물파일명
}

// PostFileForPostInfoInqV120 게시물파일목록
type PostFileForPostInfoInqV120 struct {
	PostApndFilesForPostInfoInq
	CttMetaData         CttMetaData                         `json:"contents_meta_data" binding:"required"` //콘텐츠메타데이터
	PostApndFilePatList []PostApndFilePatListForPostInfoInq `json:"post_appendix_file_partial_list"`       //게시물첨부파일분할목록
}

func (p *PostFileForPostInfoInqV120) InitPostFileForPostInfoInqV120() {
	p.PostApndFileDvCd = ""
	p.PostApndFileImgResolCd = ""
	p.PostApndFileImgPyDvCd = ""
	p.PostApndFileTrnfInfo.TrnfStCd = ""
	p.PostApndFileTrnfInfo.TrnfErrCd = ""
	p.PostApndFileTrnfInfo.TrnfErrMsg = ""
	p.PostApndFileIdx = 0
	p.PostApndFilePatCnt = 0
	p.PostApndFileOrgUrl = ""
	p.CttMetaData.Init()
	p.PostApndFilePatList = make([]PostApndFilePatListForPostInfoInq, 0)
}

func (p *PostApndFilePatListForPostInfoInq) InitPostApndFilePatListForPostInfoInq() {
	p.ApndFilePatIdx = 0
	p.ApndFileUrl = ""
	p.ApndFileNm = ""
}

type PostApndFilePatListForPostInfoInq struct {
	ApndFilePatIdx int64  `json:"appendix_file_partial_indexnumber"` // 첨부파일분할순번
	ApndFileUrl    string `json:"appendix_file_url"`                 // 첨부파일URL
	ApndFileNm     string `json:"appendix_file_name"`                // 첨부파일명
}

type PostApndFilesForPostInfoInq struct {
	PostApndFileDvCd       string               `json:"post_appendix_file_div_code"`         // 게시물첨부파일구분코드
	PostApndFileImgResolCd string               `json:"post_appendix_file_img_resolu_code"`  // 게시물첨부파일이미지해상도코드
	PostApndFileImgPyDvCd  string               `json:"post_appendix_file_img_pay_div_code"` // 게시물첨부파일이미지유료구분코드
	PostApndFileTrnfInfo   PostApndFileTrnfInfo `json:"post_appendix_file_transform_info"`   //게시물첨부파일변환정보
	PostApndFileIdx        int64                `json:"post_appendix_file_indexnumber"`      // 게시물첨부파일순번
	PostApndFilePatCnt     int64                `json:"post_appendix_file_partial_count"`    // 게시물첨부파일분할수
	PostApndFileOrgUrl     string               `json:"post_appendix_file_org_url"`          // 게시물 원본 url - 임시
	PostApndFileThumnUrl   string               `json:"post_appendix_file_thumbnail_url"`    //게시물첨부파일썸네일url
}

type PostApndFileTrnfInfo struct {
	TrnfStCd   string `json:"transform_state_code"`    //변환상태코드
	TrnfErrCd  string `json:"transform_error_code"`    //변환오류코드
	TrnfErrMsg string `json:"transform_error_message"` //변환오류메시지
}

type PostApndFilesForPostDetailInfoInq struct {
	PostApndFileDvCd       string `json:"post_appendix_file_div_code"`         // 게시물첨부파일구분코드
	PostApndFileImgResolCd string `json:"post_appendix_file_img_resolu_code"`  // 게시물첨부파일이미지해상도코드
	PostApndFileImgPyDvCd  string `json:"post_appendix_file_img_pay_div_code"` // 게시물첨부파일이미지유료구분코드
	TrnfStCd               string `json:"transform_state_code"`                //변환상태코드
	TrnfErrCd              string `json:"transform_error_code"`                //변환오류코드
	TrnfErrMsg             string `json:"transform_error_message"`             //변환오류메시지
	PostApndFileIdx        int64  `json:"post_appendix_file_indexnumber"`      // 게시물첨부파일순번
	PostApndFilePatCnt     int64  `json:"post_appendix_file_partial_count"`    // 게시물첨부파일분할수
	PostApndFileOrgUrl     string `json:"post_appendix_file_org_url"`          // 게시물 원본 url - 임시
	PostApndFileThumnUrl   string `json:"post_appendix_file_thumbnail_url"`    //게시물첨부파일썸네일url
}

// VotInfoForPostInfoInq 투표정보
type VotInfoForPostInfoInq struct {
	PostVotNo string `json:"post_vote_number" binding:"required"` // 게시물투표번호
	VotTitle  string `json:"vote_title"`                          // 투표제목
	VotEndDtm string `json:"vote_end_daytime"`                    // 투표종료일시
	VotTypCd  string `json:"vote_type_code"`                      // 투표유형코드
	VotCpltYn string `json:"vote_compl_fg"`                       // 투표완료여부
}

// VotItemForPostInfoInq 투표목록
type VotItemForPostInfoInq struct {
	VotItemNo string `json:"vote_item_number"` // 투표항목번호
	VotItemNm string `json:"vote_item_name"`   // 투표항목명
	VotCnt    int64  `json:"vote_count"`       // 투표수
	VotImgUrl string `json:"vote_img_url"`     // 투표이미지URL
}

// VotNItemForPostInfoInq 투표정보 및 투표항목
type VotNItemForPostInfoInq struct {
	PostVotRegId  string `json:"post_vote_reg_id" gorm:"primary_key; column:post_vot_reg_id"` // 게시물투표등록ID
	CartPostRegId string `json:"cartl_post_reg_id" gorm:"column:cart_post_reg_id"`            // 카르텔게시물등록ID
	PostVotNo     string `json:"post_vote_number" binding:"required"`                         // 게시물투표번호
	VotTitle      string `json:"vote_title"`                                                  // 투표제목
	VotEndDtm     string `json:"vote_end_daytime"`                                            // 투표종료일시
	VotTypCd      string `json:"vote_type_code"`                                              // 투표유형코드
	VotStCd       string `json:"vote_state_code" gorm:"column:vot_st_cd"`                     // 투표상태코드
	VotCpltYn     string `json:"vote_compl_fg"`                                               // 투표완료여부
	VotItemNo     string `json:"vote_item_number"`                                            // 투표항목번호
	VotItemNm     string `json:"vote_item_name"`                                              // 투표항목명
	VotCnt        int64  `json:"vote_count"`                                                  // 투표수
	VotImgUrl     string `json:"vote_img_url"`                                                // 투표이미지URL
}

// SymptyForPostInfoInq 공감목록
type SymptyForPostInfoInq struct {
	SymptyMmbNo               string `json:"sympaty_member_number"`                  // 공감회원번호
	SymptyMmbProfNftCrdImgUrl string `json:"sympaty_member_profle_nft_card_img_url"` // 공감회원프로필NFT카드이미지URL
	SymptyIconCd              string `json:"sympaty_icon_code"`                      // 공감아이콘코드
}

// ComentForPostInfoInq 댓글목록
type ComentForPostInfoInq struct {
	ComentNo                  string `json:"comment_number"`                         // 댓글번호
	UprComentNo               string `json:"upper_comment_number"`                   // 상위댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  // 댓글회원번호
	ComentMmbStCd             string `json:"comment_member_state_code"`              // 댓글회원상태코드
	ComentMmbNick             string `json:"comment_member_nickname"`                // 댓글회원닉네임
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` // 댓글회원프로필NFT카드이미지URL
	ComentLvl                 int64  `json:"comment_level"`                          // 댓글레벨
	Coment                    string `json:"comment"`                                // 댓글
	ComentImgUrl              string `json:"comment_img_url"`                        // 댓글이미지URL
	ComentDelYn               string `json:"comment_delete_fg"`                      // 댓글삭제여부
	BlkMmbYn                  string `json:"blok_member_fg"`                         // 차단회원여부
	Regdt                     string `json:"registdate"`                             // 등록일
}

// PostRegReq "CART-17-003	게시물 등록 요청"
type PostRegReq struct {
	MmbNo        string               `json:"member_number" binding:"required"`    // 회원번호
	CartNo       string               `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNo        string               `json:"board_number" binding:"required"`     // 게시판번호
	PostCtt      string               `json:"post_contents" binding:"required"`    // 게시물내용
	FileApndYn   string               `json:"file_appendix_fg" binding:"required"` // 파일첨부여부
	VotYn        string               `json:"vote_fg" binding:"required"`          // 투표여부
	PostFileList []PostFileForPostReg `json:"post_file_list" binding:"omitempty"`  // 게시물파일목록
	VotInfo      VotInfoForPostReg    `json:"vote_info" binding:"omitempty"`       // 투표정보
	VotList      []VotForPostReg      `json:"vote_list" binding:"omitempty"`       // 투표목록
}

// PostRegReqV120 "CART-17-003	게시물 등록 요청"
type PostRegReqV120 struct {
	MmbNo        string                   `json:"member_number" binding:"required"`    // 회원번호
	CartNo       string                   `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNo        string                   `json:"board_number" binding:"required"`     // 게시판번호
	PostCtt      string                   `json:"post_contents" binding:"required"`    // 게시물내용
	FileApndYn   string                   `json:"file_appendix_fg" binding:"required"` // 파일첨부여부
	VotYn        string                   `json:"vote_fg" binding:"required"`          // 투표여부
	PostFileList []PostFileForPostRegV120 `json:"post_file_list" binding:"omitempty"`  // 게시물파일목록
	VotInfo      VotInfoForPostReg        `json:"vote_info" binding:"omitempty"`       // 투표정보
	VotList      []VotForPostReg          `json:"vote_list" binding:"omitempty"`       // 투표목록
}

// PostRegReqV130 "CART-17-003	게시물 등록 요청"
type PostRegReqV130 struct {
	MmbNo        string                   `json:"member_number" binding:"required"`    // 회원번호
	CartNo       string                   `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNo        string                   `json:"board_number" binding:"required"`     // 게시판번호
	PostTitle    string                   `json:"post_title" binding:"omitempty"`      //게시물제목
	PostCtt      string                   `json:"post_contents" binding:"required"`    // 게시물내용
	FileApndYn   string                   `json:"file_appendix_fg" binding:"required"` // 파일첨부여부
	VotYn        string                   `json:"vote_fg" binding:"required"`          // 투표여부
	PostFileList []PostFileForPostRegV130 `json:"post_file_list" binding:"omitempty"`  // 게시물파일목록
	VotInfo      VotInfoForPostReg        `json:"vote_info" binding:"omitempty"`       // 투표정보
	VotList      []VotForPostReg          `json:"vote_list" binding:"omitempty"`       // 투표목록
}

// PostRegReqV131 "CART-17-003	게시물 등록 요청"
type PostRegReqV131 struct {
	MmbNo        string                   `json:"member_number" binding:"required"`    // 회원번호
	CartNo       string                   `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNo        string                   `json:"board_number" binding:"required"`     // 게시판번호
	PostTitle    string                   `json:"post_title" binding:"omitempty"`      //게시물제목
	PostCtt      string                   `json:"post_contents" binding:"required"`    // 게시물내용
	FileApndYn   string                   `json:"file_appendix_fg" binding:"required"` // 파일첨부여부
	VotYn        string                   `json:"vote_fg" binding:"required"`          // 투표여부
	PostFileList []PostFileForPostRegV130 `json:"post_file_list" binding:"omitempty"`  // 게시물파일목록
	VotInfo      VotInfoForPostRegV131    `json:"vote_info" binding:"omitempty"`       // 투표정보
	VotList      []VotForPostReg          `json:"vote_list" binding:"omitempty"`       // 투표목록
}
type PostRegReply struct {
	BrdNo    string `json:"board_number"`    // 게시판번호
	BrdTypCd string `json:"board_type_code"` // 게시판유형코드
	BltnNo   string `json:"bulletin_number"` // 게시번호
}
type StrmVideoFileList4ShtplPostRegReply struct {
	StrmVideoFileIdx   int64       `json:"stremg_video_file_indexnumber"` // 스트리밍동영상파일순번
	StrmVideoFileUrl   string      `json:"stremg_video_file_url"`         // 스트리밍동영상파일url
	StrmVideoUpldHeadr http.Header `json:"stremg_video_upload_header"`    // 스트리밍동영상업로드헤더
}

// PostRegReplyV110 "CART-17-003	게시물 등록 요청"
type PostRegReplyV110 struct {
	BrdNo             string                 `json:"board_number"`                //게시판번호
	BrdTypCd          string                 `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostRegReplyV130 "CART-17-003	게시물 등록 요청"
type PostRegReplyV130 struct {
	BrdNo             string                                `json:"board_number"`                //게시판번호
	BrdTypCd          string                                `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                                `json:"bulletin_number"`             //게시번호
	StrmVideoFileList []StrmVideoFileList4ShtplPostRegReply `json:"stremg_video_file_list"`      // 스트리밍동영상파일목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply                `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostFileForPostReg 게시물파일목록
type PostFileForPostReg struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code" binding:"omitempty"` // 게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url" binding:"omitempty"`               // 게시물파일URL
}

// PostFileForPostRegV120 게시물파일목록
type PostFileForPostRegV120 struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code" binding:"omitempty"` // 게시물첨부파일구분코드
	PostApndFileIdx  int64  `json:"post_appendix_file_indexnumber"`                  //게시물첨부파일순번
	PostFileUrl      string `json:"post_file_url" binding:"omitempty"`               // 게시물파일URL
}

// PostFileForPostRegV130 게시물파일목록
type PostFileForPostRegV130 struct {
	PostApndFileDvCd string      `json:"post_appendix_file_div_code" binding:"omitempty"` // 게시물첨부파일구분코드
	PostApndFileIdx  int64       `json:"post_appendix_file_indexnumber"`                  //게시물첨부파일순번
	PostFileUrl      string      `json:"post_file_url" binding:"omitempty"`               // 게시물파일URL
	CttMetaData      CttMetaData `json:"contents_meta_data" binding:"required"`           //콘텐츠메타데이터
}
type CttMetaData struct {
	CttType         string `json:"contents_type" binding:"required"`                        //콘텐츠타입
	CttOrgResolWdth int64  `json:"contents_original_resolu_width" binding:"omitempty"`      //콘텐츠원본해상도너비
	CttOrgResolHght int64  `json:"contents_original_resolu_height" binding:"omitempty"`     //콘텐츠원본해상도높이
	CttOrgRllgDrct  int64  `json:"contents_original_rolling_direction" binding:"omitempty"` //콘텐츠원본회전방향
	CttLenSec       string `json:"contents_length_seconds" binding:"omitempty"`             //콘텐츠길이초
}

func (c *CttMetaData) Init() {
	c.CttType = ""
	c.CttOrgResolWdth = 0
	c.CttOrgResolHght = 0
	c.CttOrgRllgDrct = 0
	c.CttLenSec = ""
}

// 스트리밍 영상의 AWS 태그 정보
/*
CartNo	1906842581557046f63a
BrdNo	191224c37d0000000000
TrnfFilePath	https://devstrm.mafinft.com/1906842581557046f63a/191224c37d0000000000/09358460877078163740/ZHViYWlkb3dudG93bl80ay5tcDQ=20231226233325.m3u8
BrdTypCd	CA00700006
VideoHght	2160
VideoWdth	3840
PostFileNo	PFN56647751015232405
BltnNo	09358460877078163740
*/
type VideoObjectTagsOutput struct {
	CartNo          string `json:"CartNo"`
	BrdNo           string `json:"BrdNo"`
	TrnfFilePath    string `json:"TrnfFilePath"`
	BrdTypCd        string `json:"BrdTypCd"`
	CttType         string `json:"contents_type" binding:"required"`                        //콘텐츠타입
	CttOrgResolWdth int64  `json:"VideoHght" binding:"omitempty"`                           //콘텐츠원본해상도너비
	CttOrgResolHght int64  `json:"VideoWdth" binding:"omitempty"`                           //콘텐츠원본해상도높이
	CttOrgRllgDrct  int64  `json:"contents_original_rolling_direction" binding:"omitempty"` //콘텐츠원본회전방향
	CttLenSec       string `json:"contents_length_seconds" binding:"omitempty"`             //콘텐츠길이초
	PostFileNo      string `json:"PostFileNo"`
	BltnNo          string `json:"BltnNo"`
}

// VotInfoForPostReg 투표정보
type VotInfoForPostReg struct {
	VotTitle string `json:"vote_title" binding:"omitempty"`     // 투표제목
	VotEnddt string `json:"vote_enddate" binding:"omitempty"`   // 투표종료일
	VotTypCd string `json:"vote_type_code" binding:"omitempty"` // 투표유형코드
}

// VotInfoForPostRegV131 투표정보
type VotInfoForPostRegV131 struct {
	VotTitle string    `json:"vote_title" binding:"omitempty"`     // 투표제목
	VotEnddt time.Time `json:"vote_enddate" binding:"omitempty"`   // 투표종료일
	VotTypCd string    `json:"vote_type_code" binding:"omitempty"` // 투표유형코드
}

// VotForPostReg 투표목록
type VotForPostReg struct {
	VotItemNm string `json:"vote_item_name" binding:"omitempty"` // 투표항목명
	VotImgUrl string `json:"vote_img_url" binding:"omitempty"`   // 투표이미지URL
}

// PostChgReq "CART-17-004	게시물 수정 요청"
type PostChgReq struct {
	MmbNo        string               `json:"member_number" binding:"required"`    // 회원번호
	CartNo       string               `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNo        string               `json:"board_number" binding:"required"`     // 게시판번호
	BltnNo       string               `json:"bulletin_number" binding:"required"`  // 게시번호
	PostCtt      string               `json:"post_contents" binding:"required"`    // 게시물내용
	FileApndYn   string               `json:"file_appendix_fg" binding:"required"` // 파일첨부여부
	PostFileList []PostFileForPostChg `json:"post_file_list" binding:"omitempty"`  // 게시물파일목록
}
type PostChgReply struct {
	BrdNo    string `json:"board_number"`    // 게시판번호
	BrdTypCd string `json:"board_type_code"` // 게시판유형코드
	BltnNo   string `json:"bulletin_number"` // 게시번호
}

// PostChgReqV120 "CART-17-004	게시물 수정 요청"
type PostChgReqV120 struct {
	MmbNo        string                   `json:"member_number" binding:"required"`    // 회원번호
	CartNo       string                   `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNo        string                   `json:"board_number" binding:"required"`     // 게시판번호
	BltnNo       string                   `json:"bulletin_number" binding:"required"`  // 게시번호
	PostCtt      string                   `json:"post_contents" binding:"required"`    // 게시물내용
	FileApndYn   string                   `json:"file_appendix_fg" binding:"required"` // 파일첨부여부
	PostFileList []PostFileForPostChgV120 `json:"post_file_list" binding:"omitempty"`  // 게시물파일목록
}

// PostChgReqV130 "CART-17-004	게시물 수정 요청"
type PostChgReqV130 struct {
	MmbNo        string                   `json:"member_number" binding:"required"`    // 회원번호
	CartNo       string                   `json:"cartl_number" binding:"required"`     // 카르텔번호
	BrdNo        string                   `json:"board_number" binding:"required"`     // 게시판번호
	BltnNo       string                   `json:"bulletin_number" binding:"required"`  // 게시번호
	PostTitle    string                   `json:"post_title" binding:"omitempty"`      //게시물제목
	PostCtt      string                   `json:"post_contents" binding:"required"`    // 게시물내용
	FileApndYn   string                   `json:"file_appendix_fg" binding:"required"` // 파일첨부여부
	PostFileList []PostFileForPostChgV130 `json:"post_file_list" binding:"omitempty"`  // 게시물파일목록
}

// PostChgReplyV110 "CART-17-004	게시물 수정 요청"
type PostChgReplyV110 struct {
	BrdNo             string                 `json:"board_number"`                //게시판번호
	BrdTypCd          string                 `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostChgReplyV130 "CART-17-004	게시물 수정 요청"
type PostChgReplyV130 struct {
	BrdNo             string                                `json:"board_number"`                //게시판번호
	BrdTypCd          string                                `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                                `json:"bulletin_number"`             //게시번호
	StrmVideoFileList []StrmVideoFileList4ShtplPostRegReply `json:"stremg_video_file_list"`      // 스트리밍동영상파일목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply                `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// DBPostFileForPostChg s3 파일 처리를 위한 객체
type DBPostFileForPostChg struct {
	Action             string                 // 파일처리 액션 (file.FilAction)
	PostFileForPostChg PostFileForPostChg     // 파일의 요청정보 - 동일한 첨부파일이 있다면 PostFile과 동일 정보임
	PostFile           dbmlmafiacart.PostFile // 기존 첨부파일 - 요청정보의 첨부파일과 동일한 파일이라면 PostFileForPostChg과 동일 정보임
}

// PostFileForPostChg //게시물파일목록
type PostFileForPostChg struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code" binding:"omitempty"` // 게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url" binding:"omitempty"`               // 게시물파일URL
}

// PostFileForPostChgV120 //게시물파일목록
type PostFileForPostChgV120 struct {
	PostApndFileDvCd      string `json:"post_appendix_file_div_code" binding:"omitempty"` // 게시물첨부파일구분코드
	PostApndFileChgBefIdx int64  `json:"post_appendix_file_change_before_indexnumber"`    //게시물첨부파일수정전순번
	PostApndFileIdx       int64  `json:"post_appendix_file_indexnumber"`                  //게시물첨부파일순번
	PostFileUrl           string `json:"post_file_url" binding:"omitempty"`               // 게시물파일URL
}

func (p *PostFileForPostChgV120) Init() {
	p.PostApndFileDvCd = ""
	p.PostApndFileChgBefIdx = 0
	p.PostApndFileIdx = 0
	p.PostFileUrl = ""
}

// PostFileForPostChgV130 //게시물파일목록
type PostFileForPostChgV130 struct {
	PostApndFileDvCd      string      `json:"post_appendix_file_div_code" binding:"omitempty"` // 게시물첨부파일구분코드
	PostApndFileChgBefIdx int64       `json:"post_appendix_file_change_before_indexnumber"`    //게시물첨부파일수정전순번
	PostApndFileIdx       int64       `json:"post_appendix_file_indexnumber"`                  //게시물첨부파일순번
	PostFileUrl           string      `json:"post_file_url" binding:"omitempty"`               // 게시물파일URL
	CttMetaData           CttMetaData `json:"contents_meta_data" binding:"required"`           //콘텐츠메타데이터
}

func (p *PostFileForPostChgV130) Init() {
	p.PostApndFileDvCd = ""
	p.PostApndFileChgBefIdx = 0
	p.PostApndFileIdx = 0
	p.PostFileUrl = ""
	p.CttMetaData.CttType = ""
	p.CttMetaData.CttOrgResolWdth = 0
	p.CttMetaData.CttOrgResolHght = 0
	p.CttMetaData.CttLenSec = ""
	p.CttMetaData.CttOrgRllgDrct = 0
}

// VotInfoForPostChg 투표정보
type VotInfoForPostChg struct {
	PostVotNo string `json:"post_vote_number" binding:"omitempty"` // 게시물투표번호
	VotTitle  string `json:"vote_title" binding:"omitempty"`       // 투표제목
	VotEnddt  string `json:"vote_enddate" binding:"omitempty"`     // 투표종료일
	VotTypCd  string `json:"vote_type_code" binding:"omitempty"`   // 투표유형코드
}

// VotForPostChg 투표
type VotForPostChg struct {
	VotItemNm string `json:"vote_item_name" binding:"omitempty"` // 투표항목명
	VotImgUrl string `json:"vote_img_url" binding:"omitempty"`   // 투표이미지URL
}

// PostDelReq "CART-17-005	게시물 삭제 요청"
type PostDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type PostDelReply struct {
	// nothing
}

// PostDelReplyV110 "CART-17-005	게시물 삭제 요청"
type PostDelReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostMvgReq "CART-17-006	게시물 이동 요청"
type PostMvgReq struct {
	MmbNo    string `json:"member_number" binding:"required"`       // 회원번호
	CartNo   string `json:"cartl_number" binding:"required"`        // 카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`        // 게시판번호
	BltnNo   string `json:"bulletin_number" binding:"required"`     // 게시번호
	MvgBrdNo string `json:"moving_board_number" binding:"required"` // 이동게시판번호
}
type PostMvgReply struct {
	MvgBrdNo    string `json:"moving_board_number"`    // 이동게시판번호
	MvgBrdTypCd string `json:"moving_board_type_code"` // 이동게시판유형코드
	BltnNo      string `json:"bulletin_number"`        // 게시번호
}

// PostMvgReplyV110 "CART-17-006	게시물 이동 요청"
type PostMvgReplyV110 struct {
	Post4PostMvgReplyV110
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}
type Post4PostMvgReplyV110 struct {
	MvgBrdNo    string `json:"moving_board_number"`    //이동게시판번호
	MvgBrdTypCd string `json:"moving_board_type_code"` //이동게시판유형코드
	BltnNo      string `json:"bulletin_number"`        //게시번호
}

// RegIdsForPostMvg 게시물 이동에 필요한 각종 등록아이디들
type RegIdsForPostMvg struct {
	CartRegId     string
	CartBrdRegId  string
	CartPostRegId string
	CartPostStCd  string
	MvgBrdRegId   string
}

// BrdInfoInqReq CART-17-007 게시판 정보 조회
type BrdInfoInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  // 게시판번호
}
type BrdInfoInqReply struct {
	BrdTypCd string               `json:"board_type_code"`  // 게시판유형코드
	BrdTypNm string               `json:"board_type_name"`  // 게시판유형명
	BrdNm    string               `json:"board_name"`       // 게시판명
	BrdStCd  string               `json:"board_state_code"` // 게시판상태코드
	BrdStNm  string               `json:"board_state_name"` // 게시판상태명
	RlseYn   string               `json:"release_fg"`       // 공개여부
	BrdAuth  BrdAuthForBrdInfoInq `json:"board_authority"`  // 게시판권한
}

// BrdInfoInqReplyV110 CART-17-007 게시판 정보 조회
type BrdInfoInqReplyV110 struct {
	BrdTypCd          string                   `json:"board_type_code"`             //게시판유형코드
	BrdTypNm          string                   `json:"board_type_name"`             //게시판유형명
	BrdNm             string                   `json:"board_name"`                  //게시판명
	BrdStCd           string                   `json:"board_state_code"`            //게시판상태코드
	BrdStNm           string                   `json:"board_state_name"`            //게시판상태명
	RlseYn            string                   `json:"release_fg"`                  //공개여부
	BrdAuth           BrdAuthForBrdInfoInqV110 `json:"board_authority"`             //게시판권한
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply   `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}
type BrdForBrdInfoInq struct {
	BrdTypCd string `json:"board_type_code"`  // 게시판유형코드
	BrdTypNm string `json:"board_type_name"`  // 게시판유형명
	BrdNm    string `json:"board_name"`       // 게시판명
	BrdStCd  string `json:"board_state_code"` // 게시판상태코드
	BrdStNm  string `json:"board_state_name"` // 게시판상태명
	RlseYn   string `json:"release_fg"`       // 공개여부
}

// BrdAuthForBrdInfoInq 게시판권한
type BrdAuthForBrdInfoInq struct {
	CartMmbGrdCd string `json:"cartl_member_grade_code"` // 카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                  // 등록여부
	InqYn        string `json:"inquiry_fg"`              // 조회여부
	ChgYn        string `json:"change_fg"`               // 수정여부
	DelYn        string `json:"delete_fg"`               // 삭제여부
	MvgYn        string `json:"moving_fg"`               // 이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`      // 관리자권한여부
}

// BrdAuthForBrdInfoInqV110 게시판권한
type BrdAuthForBrdInfoInqV110 = BrdAuthForReply

// BrdPostListInqReq CART-17-008 게시판 게시물 목록 조회
type BrdPostListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  // 게시판번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     // 검색어
	bmlcommon.PageInfoReq
}
type BrdPostListInqReply struct {
	PostList []PostForBrdPostListInq `json:"post_list"` // 게시물목록
}

// BrdPostListInqReplyV110 CART-17-008 게시판 게시물 목록 조회
type BrdPostListInqReplyV110 struct {
	PostList          []PostForBrdPostListInqV110 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply      `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostForBrdPostListInq 게시물목록
type PostForBrdPostListInq struct {
	BrdNo            string                      `json:"board_number"`            // 게시판번호
	BrdTypCd         string                      `json:"board_type_code"`         // 게시판유형코드
	BltnNo           string                      `json:"bulletin_number"`         // 게시번호
	PostMmbNo        string                      `json:"post_member_number"`      // 게시회원번호
	PostMmbStCd      string                      `json:"post_member_state_code"`  // 게시회원상태코드
	PostMmbNick      string                      `json:"post_member_nickname"`    // 게시물회원닉네임
	BlkMmbYn         string                      `json:"blok_member_fg"`          // 차단회원여부
	Ctt              string                      `json:"contents"`                // 내용
	ProfNftCrdImgUrl string                      `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	SymptyIconCd     string                      `json:"sympaty_icon_code"`       // 공감아이콘코드
	SymptyCnt        int64                       `json:"sympaty_count"`           // 공감수
	ComentCnt        int64                       `json:"comment_count"`           // 댓글수
	Regdt            string                      `json:"registdate"`              // 등록일
	VotYn            string                      `json:"vote_fg"`                 // 투표여부
	PostFileList     []PostFileForBrdPostListInq `json:"post_file_list"`
}

// PostNFileForBrdPostListInq 게시물 목록
type PostNFileForBrdPostListInq struct {
	PostRegId        string
	BrdNo            string `json:"board_number"`            // 게시판번호
	BrdTypCd         string `json:"board_type_code"`         // 게시판유형코드
	BltnNo           string `json:"bulletin_number"`         // 게시번호
	PostMmbNo        string `json:"post_member_number"`      // 게시회원번호
	PostMmbStCd      string `json:"post_member_state_code"`  // 게시회원상태코드
	PostMmbNick      string `json:"post_member_nickname"`    // 게시물회원닉네임
	BlkMmbYn         string `json:"blok_member_fg"`          // 차단회원여부
	Ctt              string `json:"contents"`                // 내용
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	SymptyIconCd     string `json:"sympaty_icon_code"`       // 공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           // 공감수
	ComentCnt        int64  `json:"comment_count"`           // 댓글수
	FileApndYn       string `json:"file_appendix_fg"`        // 파일첨부여부
	Regdt            string `json:"registdate"`              // 등록일
	VotYn            string `json:"vote_fg"`                 // 투표여부
	ApndFileDvCd     string `json:"appendix_file_div_code"`  // 첨부파일구분코드
	FileUrl          string `json:"file_url"`                // 파일URL
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// PostFileForBrdPostListInq 게시물파일목록
type PostFileForBrdPostListInq struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` // 첨부파일구분코드
	FileUrl      string `json:"file_url"`               // 파일URL
}

// PostForBrdPostListInqV110 게시물목록
type PostForBrdPostListInqV110 struct {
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

// PostNFileForBrdPostListInqV110 게시물 목록
type PostNFileForBrdPostListInqV110 struct {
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

// BrdPostListInqReplyV120 CART-17-008 게시판 게시물 목록 조회
type BrdPostListInqReplyV120 struct {
	PostList          []PostForCartInfoInqV120 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply   `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostDclReq "CART-17-009	게시물 신고 요청"
type PostDclReq struct {
	MmbNo        string `json:"member_number" binding:"required"`                // 회원번호
	CartNo       string `json:"cartl_number" binding:"required"`                 // 카르텔번호
	BrdNo        string `json:"board_number" binding:"required"`                 // 게시판번호
	BltnNo       string `json:"bulletin_number" binding:"required"`              // 게시번호
	PostDclRsnCd string `json:"post_declaration_reason_code" binding:"required"` // 게시물신고사유코드
}
type PostDclReply struct {
	// nothing
}

// PostDclReplyV110 "CART-17-009	게시물 신고 요청"
type PostDclReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostApndFileDelReq CART-17-010 게시물 첨부파일 삭제 요청
type PostApndFileDelReq struct {
	MmbNo           string `json:"member_number" binding:"required"`                  //회원번호
	CartNo          string `json:"cartl_number" binding:"required"`                   //카르텔번호
	BrdNo           string `json:"board_number" binding:"required"`                   //게시판번호
	BltnNo          string `json:"bulletin_number" binding:"required"`                //게시번호
	PostApndFileIdx int64  `json:"post_appendix_file_indexnumber" binding:"required"` //게시물첨부파일순번
}
type PostApndFileDelReply = PostInfoInqReply

// CartNotiMttrListInqReq "CART-19-001	공지사항 목록 조회"
type CartNotiMttrListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     // 검색어
	bmlcommon.PageInfoReq
}
type CartNotiMttrListInqReply struct {
	PostList []PostForCartNotiMttrListInq `json:"post_list"` // 게시물목록
}

// CartNotiMttrListInqReplyV110 "CART-19-001	공지사항 목록 조회"
type CartNotiMttrListInqReplyV110 struct {
	PostList          []PostForCartNotiMttrListInqV110 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply           `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartNotiMttrListInqReplyV120 "CART-19-001	공지사항 목록 조회"
type CartNotiMttrListInqReplyV120 struct {
	PostList          []PostForCartNotiMttrListInqV120 `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply           `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostForCartNotiMttrListInq 게시물목록
type PostForCartNotiMttrListInq struct {
	BrdNo        string                           `json:"board_number"`       // 게시판번호
	BrdTypCd     string                           `json:"board_type_code"`    // 게시판유형코드
	BltnNo       string                           `json:"bulletin_number"`    // 게시번호
	PostMmbNo    string                           `json:"post_member_number"` // 게시회원번호
	PostTitle    string                           `json:"post_title"`         // 게시물제목
	PostCtt      string                           `json:"post_contents"`      // 게시물내용
	ComentCnt    int64                            `json:"comment_count"`      // 댓글수
	Regdt        string                           `json:"registdate"`         // 등록일
	VotYn        string                           `json:"vote_fg"`            // 투표여부
	PostFileList []PostFileForCartNotiMttrListInq `json:"post_file_list"`     // 게시물파일목록
	BrdAuth      BrdAuthForCartNotiMttrListInq    `json:"board_authority"`    // 게시판권한
}

// PostFileForCartNotiMttrListInq 게시물파일목록
type PostFileForCartNotiMttrListInq struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` // 첨부파일구분코드
	FileUrl      string `json:"file_url"`               // 파일URL
}

// PostNFileForCartNotiMttrListInq 게시물과 파일
type PostNFileForCartNotiMttrListInq struct {
	CartPostRegId string
	BrdNo         string `json:"board_number"`       // 게시판번호
	BrdTypCd      string `json:"board_type_code"`    // 게시판유형코드
	BltnNo        string `json:"bulletin_number"`    // 게시번호
	PostMmbNo     string `json:"post_member_number"` // 게시회원번호
	PostTitle     string `json:"post_title"`         // 게시물제목
	PostCtt       string `json:"post_contents"`      // 게시물내용
	FileApndYn    string `json:"file_appendix_fg"`   // 파일첨부여부
	ComentCnt     int64  `json:"comment_count"`      // 댓글수
	Regdt         string `json:"registdate"`         // 등록일
	VotYn         string `json:"vote_fg"`            // 투표여부
	BrdAuthForCartNotiMttrListInq
	ApndFileDvCd string `json:"appendix_file_div_code"` // 첨부파일구분코드
	FileUrl      string `json:"file_url"`               // 파일URL
	FileTotal    int    // 파일의 총 개수
	FileSeq      int    // 파일 순번
}

type BrdAuthForCartNotiMttrListInq struct {
	CartMmbGrdCd string `json:"cartl_member_grade_code"` // 카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                  // 등록여부
	InqYn        string `json:"inquiry_fg"`              // 조회여부
	ChgYn        string `json:"change_fg"`               // 수정여부
	DelYn        string `json:"delete_fg"`               // 삭제여부
	MvgYn        string `json:"moving_fg"`               // 이동여부
	AdmnAuthYn   string `json:"admin_authority_fg"`      // 관리자권한여부
}

// PostForCartNotiMttrListInqV110 게시물목록
type PostForCartNotiMttrListInqV110 struct {
	BrdNo           string                            `json:"board_number"`       //게시판번호
	BrdTypCd        string                            `json:"board_type_code"`    //게시판유형코드
	BltnNo          string                            `json:"bulletin_number"`    //게시번호
	PostMmbNo       string                            `json:"post_member_number"` //게시회원번호
	PostTitle       string                            `json:"post_title"`         //게시물제목
	PostCtt         string                            `json:"post_contents"`      //게시물내용
	ComentCnt       int64                             `json:"comment_count"`      //댓글수
	Regdt           string                            `json:"registdate"`         //등록일
	PostListVotInfo                                   //카르텔게시물투표정보
	PostFileList    []PostFileForCartNotiMttrListInq  `json:"post_file_list"`  //게시물파일목록
	BrdAuth         BrdAuthForCartNotiMttrListInqV110 `json:"board_authority"` //게시판권한
}

// PostForCartNotiMttrListInqV120 게시물목록
type PostForCartNotiMttrListInqV120 struct {
	BrdNo           string                            `json:"board_number"`       //게시판번호
	BrdTypCd        string                            `json:"board_type_code"`    //게시판유형코드
	BltnNo          string                            `json:"bulletin_number"`    //게시번호
	PostMmbNo       string                            `json:"post_member_number"` //게시회원번호
	PostTitle       string                            `json:"post_title"`         //게시물제목
	PostCtt         string                            `json:"post_contents"`      //게시물내용
	ComentCnt       int64                             `json:"comment_count"`      //댓글수
	Regdt           string                            `json:"registdate"`         //등록일
	PostListVotInfo                                   //카르텔게시물투표정보
	PostFileList    []PostFileForPostInfoInqV120      `json:"post_file_list"`  //게시물파일목록
	BrdAuth         BrdAuthForCartNotiMttrListInqV110 `json:"board_authority"` //게시판권한
}

// PostNFileForCartNotiMttrListInqV110 게시물과 파일
type PostNFileForCartNotiMttrListInqV110 struct {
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
	BrdAuthForCartNotiMttrListInqV110
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
	FileTotal    int    // 파일의 총 개수
	FileSeq      int    // 파일 순번
}

// PostNFileForCartNotiMttrListInqV120 게시물과 파일
type PostNFileForCartNotiMttrListInqV120 struct {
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
	BrdAuthForCartNotiMttrListInqV110
}

type BrdAuthForCartNotiMttrListInqV110 = BrdAuthForReply

// CartNotiMttrInfoInqReq "CART-19-002	 공지사항 정보 조회"
type CartNotiMttrInfoInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type CartNotiMttrInfoInqReply struct {
	BrdNo                   string                           `json:"board_number"`                        // 게시판번호
	BrdTypCd                string                           `json:"board_type_code"`                     // 게시판유형코드
	BltnNo                  string                           `json:"bulletin_number"`                     // 게시번호
	PostTitle               string                           `json:"post_title"`                          // 게시물제목
	PostCtt                 string                           `json:"post_contents"`                       // 게시물내용
	PostMmbNo               string                           `json:"post_member_number"`                  // 게시물회원번호
	PostMmbProfNftCrdImgUrl string                           `json:"post_member_profle_nft_card_img_url"` // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                           `json:"post_member_nickname"`                // 게시물회원닉네임
	PostRegdt               string                           `json:"post_registdate"`                     // 게시물등록일
	FileApndYn              string                           `json:"file_appendix_fg"`                    // 파일첨부여부
	VotYn                   string                           `json:"vote_fg"`                             // 투표여부
	FileTotCnt              int64                            `json:"file_tot_count"`                      // 파일총수
	ComentTotCnt            int64                            `json:"comment_tot_count"`                   // 댓글총수
	ComentWrtgYn            string                           `json:"comment_writing_fg"`                  // 댓글작성여부
	VotPtcnPpleCnt          int64                            `json:"vote_participation_people_count"`     // 투표참여인원수
	PostFileList            []PostFileForCartNotiMttrInfoInq `json:"post_file_list"`                      // 게시물파일목록
	VotInfo                 VotInfoForCartNotiMttrInfoInq    `json:"vote_info"`                           // 투표정보
	VotList                 []VotForCartNotiMttrInfoInq      `json:"vote_list"`                           // 투표목록
	SymptyList              []SymptyForCartNotiMttrInfoInq   `json:"sympaty_list"`                        // 공감목록
	ComentList              []ComentForCartNotiMttrInfoInq   `json:"comment_list"`                        // 댓글목록
}
type NoticemttrsInfoForCartNotiMttrInfoInq struct {
	CartPostRegId           string
	CartPostStCd            string
	BrdNo                   string `json:"board_number"`                             // 게시판번호
	BrdTypCd                string `json:"board_type_code"`                          // 게시판유형코드
	BrdStCd                 string `json:"board_state_code" gorm:"column:brd_st_cd"` // 게시판상태코드
	BltnNo                  string `json:"bulletin_number"`                          // 게시번호
	PostTitle               string `json:"post_title"`                               // 게시물제목
	PostCtt                 string `json:"post_contents"`                            // 게시물내용
	PostMmbNo               string `json:"post_member_number"`                       // 게시물회원번호
	PostMmbProfNftCrdImgUrl string `json:"post_member_profle_nft_card_img_url"`      // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string `json:"post_member_nickname"`                     // 게시물회원닉네임
	PostRegdt               string `json:"post_registdate"`                          // 게시물등록일
	FileApndYn              string `json:"file_appendix_fg"`                         // 파일첨부여부
	VotYn                   string `json:"vote_fg"`                                  // 투표여부
	FileTotCnt              int64  `json:"file_tot_count"`                           // 파일총수
	ComentTotCnt            int64  `json:"comment_tot_count"`                        // 댓글총수
	ComentWrtgYn            string `json:"comment_writing_fg"`                       // 댓글작성여부
	VotPtcnPpleCnt          int64  `json:"vote_participation_people_count"`          // 투표참여인원수
}

// CartNotiMttrInfoInqReplyV110 "CART-19-002	 공지사항 정보 조회"
type CartNotiMttrInfoInqReplyV110 struct {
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
type NoticemttrsInfoForCartNotiMttrInfoInqV110 struct {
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

// PostFileForCartNotiMttrInfoInq 게시물파일목록
type PostFileForCartNotiMttrInfoInq struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code"` // 게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url"`               // 게시물파일URL
	PostFileNm       string `json:"post_file_name"`              // 게시물파일명
}

// VotInfoForCartNotiMttrInfoInq 투표정보
type VotInfoForCartNotiMttrInfoInq struct {
	PostVotNo string `json:"post_vote_number" binding:"required"` // 게시물투표번호
	VotTitle  string `json:"vote_title"`                          // 투표제목
	VotEndDtm string `json:"vote_end_daytime"`                    // 투표종료일시
	VotTypCd  string `json:"vote_type_code"`                      // 투표유형코드
	VotCpltYn string `json:"vote_compl_fg"`                       // 투표완료여부
}

// VotForCartNotiMttrInfoInq 투표목록
type VotForCartNotiMttrInfoInq struct {
	VotItemNo string `json:"vote_item_number"` // 투표항목번호
	VotItemNm string `json:"vote_item_name"`   // 투표항목명
	VotCnt    int64  `json:"vote_count"`       // 투표수
	VotImgUrl string `json:"vote_img_url"`     // 투표이미지URL
}

type VotNItemForCartNotiMttrInfoInq struct {
	PostVotRegId  string `json:"post_vote_reg_id" gorm:"primary_key; column:post_vot_reg_id"` // 게시물투표등록ID
	CartPostRegId string `json:"cartl_post_reg_id" gorm:"column:cart_post_reg_id"`            // 카르텔게시물등록ID
	PostVotNo     string `json:"post_vote_number" binding:"required"`                         // 게시물투표번호
	VotTitle      string `json:"vote_title"`                                                  // 투표제목
	VotEndDtm     string `json:"vote_end_daytime"`                                            // 투표종료일시
	VotTypCd      string `json:"vote_type_code"`                                              // 투표유형코드
	VotStCd       string `json:"vote_state_code" gorm:"column:vot_st_cd"`                     // 투표상태코드
	VotCpltYn     string `json:"vote_compl_fg"`                                               // 투표완료여부
	VotItemNo     string `json:"vote_item_number"`                                            // 투표항목번호
	VotItemNm     string `json:"vote_item_name"`                                              // 투표항목명
	VotCnt        int64  `json:"vote_count"`                                                  // 투표수
	VotImgUrl     string `json:"vote_img_url"`                                                // 투표이미지URL
}

// SymptyForCartNotiMttrInfoInq 공감목록
type SymptyForCartNotiMttrInfoInq struct {
	SymptyMmbNo               string `json:"sympaty_member_number"`                  // 공감회원번호
	SymptyMmbProfNftCrdImgUrl string `json:"sympaty_member_profle_nft_card_img_url"` // 공감회원프로필NFT카드이미지URL
	SymptyIconCd              string `json:"sympaty_icon_code"`                      // 공감아이콘코드
}

// ComentForCartNotiMttrInfoInq 댓글목록
type ComentForCartNotiMttrInfoInq struct {
	ComentNo                  string `json:"comment_number"`                         // 댓글번호
	UprComentNo               string `json:"upper_comment_number"`                   // 상위댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  // 댓글회원번호
	ComentMmbStCd             string `json:"comment_member_state_code"`              // 댓글회원상태코드
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` // 댓글회원프로필NFT카드이미지URL
	ComentLvl                 int64  `json:"comment_level"`                          // 댓글레벨
	Coment                    string `json:"comment"`                                // 댓글
	ComentImgUrl              string `json:"comment_img_url"`                        // 댓글이미지URL
	ComentDelYn               string `json:"comment_delete_fg"`                      // 댓글삭제여부
	BlkMmbYn                  string `json:"blok_member_fg"`                         // 차단회원여부
	Regdt                     string `json:"registdate"`                             // 등록일
}

// CartNotiMttrInfoInqReplyV120 "CART-19-002	 공지사항 정보 조회"
type CartNotiMttrInfoInqReplyV120 struct {
	BrdNo                   string                       `json:"board_number"`                        //게시판번호
	BrdTypCd                string                       `json:"board_type_code"`                     //게시판유형코드
	BltnNo                  string                       `json:"bulletin_number"`                     //게시번호
	PostTitle               string                       `json:"post_title"`                          //게시물제목
	PostCtt                 string                       `json:"post_contents"`                       //게시물내용
	PostMmbNo               string                       `json:"post_member_number"`                  //게시물회원번호
	PostMmbProfNftCrdImgUrl string                       `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                       `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string                       `json:"post_registdate"`                     //게시물등록일
	FileApndYn              string                       `json:"file_appendix_fg"`                    //파일첨부여부
	PostListVotInfo                                      //카르텔게시물투표정보
	FileTotCnt              int64                        `json:"file_tot_count"`                  //파일총수
	ComentTotCnt            int64                        `json:"comment_tot_count"`               //댓글총수
	ComentWrtgYn            string                       `json:"comment_writing_fg"`              //댓글작성여부
	VotPtcnPpleCnt          int64                        `json:"vote_participation_people_count"` //투표참여인원수
	PostFileList            []PostFileForPostInfoInqV120 `json:"post_file_list"`                  //게시물파일목록
	VotInfo                 VotInfoForPostInfoInq        `json:"vote_info"`                       //투표정보
	VotList                 []VotItemForPostInfoInq      `json:"vote_list"`                       //투표목록
	SymptyList              []SymptyForPostInfoInq       `json:"sympaty_list"`                    //공감목록
	ComentList              []ComentForPostInfoInq       `json:"comment_list"`                    //댓글목록
	CartMmbGrdChgInfo       CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"`     //카르텔회원등급변경정보
}

// CartNotiMttrRegReq "CART-19-003	 공지사항 등록 요청"
type CartNotiMttrRegReq struct {
	MmbNo        string               `json:"member_number" binding:"required"`      // 회원번호
	CartNo       string               `json:"cartl_number" binding:"required"`       // 카르텔번호
	BrdNo        string               `json:"board_number" binding:"required"`       // 게시판번호
	PostTitle    string               `json:"post_title" binding:"required"`         // 게시물제목
	PostCtt      string               `json:"post_contents" binding:"required"`      // 게시물내용
	FileApndYn   string               `json:"file_appendix_fg" binding:"required"`   // 파일첨부여부
	VotYn        string               `json:"vote_fg" binding:"required"`            // 투표여부
	ComentWrtgYn string               `json:"comment_writing_fg" binding:"required"` // 댓글작성여부
	PostFileList []PostFileForPostReg `json:"post_file_list" binding:"omitempty"`    // 게시물파일목록
	VotInfo      VotInfoForPostReg    `json:"vote_info" binding:"omitempty"`         // 투표정보
	VotList      []VotForPostReg      `json:"vote_list" binding:"omitempty"`         // 투표목록
}

// CartNotiMttrRegReqV120 "CART-19-003	 공지사항 등록 요청"
type CartNotiMttrRegReqV120 struct {
	MmbNo        string                   `json:"member_number" binding:"required"`      // 회원번호
	CartNo       string                   `json:"cartl_number" binding:"required"`       // 카르텔번호
	BrdNo        string                   `json:"board_number" binding:"required"`       // 게시판번호
	PostTitle    string                   `json:"post_title" binding:"required"`         // 게시물제목
	PostCtt      string                   `json:"post_contents" binding:"required"`      // 게시물내용
	FileApndYn   string                   `json:"file_appendix_fg" binding:"required"`   // 파일첨부여부
	VotYn        string                   `json:"vote_fg" binding:"required"`            // 투표여부
	ComentWrtgYn string                   `json:"comment_writing_fg" binding:"required"` // 댓글작성여부
	PostFileList []PostFileForPostRegV120 `json:"post_file_list" binding:"omitempty"`    // 게시물파일목록
	VotInfo      VotInfoForPostReg        `json:"vote_info" binding:"omitempty"`         // 투표정보
	VotList      []VotForPostReg          `json:"vote_list" binding:"omitempty"`         // 투표목록
}

// CartNotiMttrRegReqV130 "CART-19-003	 공지사항 등록 요청"
type CartNotiMttrRegReqV130 struct {
	MmbNo        string                   `json:"member_number" binding:"required"`      // 회원번호
	CartNo       string                   `json:"cartl_number" binding:"required"`       // 카르텔번호
	BrdNo        string                   `json:"board_number" binding:"required"`       // 게시판번호
	PostTitle    string                   `json:"post_title" binding:"required"`         // 게시물제목
	PostCtt      string                   `json:"post_contents" binding:"required"`      // 게시물내용
	FileApndYn   string                   `json:"file_appendix_fg" binding:"required"`   // 파일첨부여부
	VotYn        string                   `json:"vote_fg" binding:"required"`            // 투표여부
	ComentWrtgYn string                   `json:"comment_writing_fg" binding:"required"` // 댓글작성여부
	PostFileList []PostFileForPostRegV130 `json:"post_file_list" binding:"omitempty"`    // 게시물파일목록
	VotInfo      VotInfoForPostReg        `json:"vote_info" binding:"omitempty"`         // 투표정보
	VotList      []VotForPostReg          `json:"vote_list" binding:"omitempty"`         // 투표목록
}
type CartNotiMttrRegReply struct {
	BltnNo string `json:"bulletin_number"` // 게시번호
}

// CartNotiMttrRegReplyV110 "CART-19-003	 공지사항 등록 요청"
type CartNotiMttrRegReplyV110 struct {
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartNotiMttrRegReplyV130 "CART-19-003	 공지사항 등록 요청"
type CartNotiMttrRegReplyV130 struct {
	BrdNo             string                                `json:"board_number"`                // 게시판번호
	BrdTypCd          string                                `json:"board_type_code"`             // 게시판유형코드
	BltnNo            string                                `json:"bulletin_number"`             // 게시번호
	StrmVideoFileList []StrmVideoFileList4ShtplPostRegReply `json:"stremg_video_file_list"`      // 스트리밍동영상파일목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply                `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostFileForCartNotiMttrReg 게시물파일목록
type PostFileForCartNotiMttrReg struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code" binding:"omitempty"` // 게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url" binding:"omitempty"`               // 게시물파일URL
}

// VotInfoForCartNotiMttrReg 투표정보
type VotInfoForCartNotiMttrReg struct {
	VotTitle string `json:"vote_title" binding:"omitempty"`     // 투표제목
	VotEnddt string `json:"vote_enddate" binding:"omitempty"`   // 투표종료일
	VotTypCd string `json:"vote_type_code" binding:"omitempty"` // 투표유형코드
}

// VotForCartNotiMttrReg 투표목록
type VotForCartNotiMttrReg struct {
	VotItemNm string `json:"vote_item_name" binding:"omitempty"` // 투표항목명
	VotImgUrl string `json:"vote_img_url" binding:"omitempty"`   // 투표이미지URL
}

// CartNotiMttrChgReq "CART-19-004	 공지사항 수정 요청"
type CartNotiMttrChgReq struct {
	MmbNo        string               `json:"member_number" binding:"required"`      // 회원번호
	CartNo       string               `json:"cartl_number" binding:"required"`       // 카르텔번호
	BrdNo        string               `json:"board_number" binding:"required"`       // 게시판번호
	BltnNo       string               `json:"bulletin_number" binding:"required"`    // 게시번호
	PostTitle    string               `json:"post_title" binding:"required"`         // 게시물제목
	PostCtt      string               `json:"post_contents" binding:"required"`      // 게시물내용
	FileApndYn   string               `json:"file_appendix_fg" binding:"required"`   // 파일첨부여부
	ComentWrtgYn string               `json:"comment_writing_fg" binding:"required"` // 댓글작성여부
	PostFileList []PostFileForPostChg `json:"post_file_list" binding:"omitempty"`    // 게시물파일목록
}

// CartNotiMttrChgReqV120 "CART-19-004	 공지사항 수정 요청"
type CartNotiMttrChgReqV120 struct {
	MmbNo        string                   `json:"member_number" binding:"required"`      // 회원번호
	CartNo       string                   `json:"cartl_number" binding:"required"`       // 카르텔번호
	BrdNo        string                   `json:"board_number" binding:"required"`       // 게시판번호
	BltnNo       string                   `json:"bulletin_number" binding:"required"`    // 게시번호
	PostTitle    string                   `json:"post_title" binding:"required"`         // 게시물제목
	PostCtt      string                   `json:"post_contents" binding:"required"`      // 게시물내용
	FileApndYn   string                   `json:"file_appendix_fg" binding:"required"`   // 파일첨부여부
	ComentWrtgYn string                   `json:"comment_writing_fg" binding:"required"` // 댓글작성여부
	PostFileList []PostFileForPostChgV120 `json:"post_file_list" binding:"omitempty"`    // 게시물파일목록
}

// CartNotiMttrChgReqV130 "CART-19-004	 공지사항 수정 요청"
type CartNotiMttrChgReqV130 struct {
	MmbNo        string                   `json:"member_number" binding:"required"`      // 회원번호
	CartNo       string                   `json:"cartl_number" binding:"required"`       // 카르텔번호
	BrdNo        string                   `json:"board_number" binding:"required"`       // 게시판번호
	BltnNo       string                   `json:"bulletin_number" binding:"required"`    // 게시번호
	PostTitle    string                   `json:"post_title" binding:"required"`         // 게시물제목
	PostCtt      string                   `json:"post_contents" binding:"required"`      // 게시물내용
	FileApndYn   string                   `json:"file_appendix_fg" binding:"required"`   // 파일첨부여부
	ComentWrtgYn string                   `json:"comment_writing_fg" binding:"required"` // 댓글작성여부
	PostFileList []PostFileForPostChgV130 `json:"post_file_list" binding:"omitempty"`    // 게시물파일목록
}
type CartNotiMttrChgReply struct {
	BrdNo    string `json:"board_number"`    // 게시판번호
	BrdTypCd string `json:"board_type_code"` // 게시판유형코드
	BltnNo   string `json:"bulletin_number"` // 게시번호
}

// CartNotiMttrChgReplyV110 "CART-19-004	 공지사항 수정 요청"
type CartNotiMttrChgReplyV110 struct {
	BrdNo             string                 `json:"board_number"`                //게시판번호
	BrdTypCd          string                 `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartNotiMttrChgReplyV130 "CART-19-004	 공지사항 수정 요청"
type CartNotiMttrChgReplyV130 struct {
	BrdNo             string                                `json:"board_number"`                //게시판번호
	BrdTypCd          string                                `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                                `json:"bulletin_number"`             //게시번호
	StrmVideoFileList []StrmVideoFileList4ShtplPostRegReply `json:"stremg_video_file_list"`      // 스트리밍동영상파일목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply                `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// VotInfoForCartNotiMttrChg 투표정보
type VotInfoForCartNotiMttrChg struct {
	PostVotNo string `json:"post_vote_number" binding:"omitempty"` // 게시물투표번호
	VotTitle  string `json:"vote_title" binding:"omitempty"`       // 투표제목
	VotEnddt  string `json:"vote_enddate" binding:"omitempty"`     // 투표종료일
	VotTypCd  string `json:"vote_type_code" binding:"omitempty"`   // 투표유형코드
}

// VotForCartNotiMttrChg 투표목록
type VotForCartNotiMttrChg struct {
	VotItemNm string `json:"vote_item_name" binding:"omitempty"` // 투표항목명
	VotImgUrl string `json:"vote_img_url" binding:"omitempty"`   // 투표이미지URL
}

// CartNotiMttrDelReq "CART-19-005	 공지사항 삭제 요청"
type CartNotiMttrDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type CartNotiMttrDelReply struct {
	// nothing
}

// CartNotiMttrDelReplyV110 "CART-19-005	 공지사항 삭제 요청"
type CartNotiMttrDelReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// NotiMttrApndFileDelReq CART-19-006 공지사항 첨부파일 삭제 요청
type NotiMttrApndFileDelReq = PostApndFileDelReq
type NotiMttrApndFileDelReply = CartNotiMttrInfoInqReply

// OnlneCherListInqReq "CART-20-001	한줄응원 목록 조회"
type OnlneCherListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     // 검색어
	bmlcommon.PageInfoReq
}
type OnlneCherListInqReply struct {
	PostList []PostForOnlneCherListInq `json:"post_list"` // 게시물목록
}

// OnlneCherListInqReplyV110 "CART-20-001	한줄응원 목록 조회"
type OnlneCherListInqReplyV110 struct {
	PostList          []PostForOnlneCherListInq `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply    `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostForOnlneCherListInq 게시물목록
type PostForOnlneCherListInq struct {
	BrdNo                   string `json:"board_number"`                        // 게시판번호
	BrdTypCd                string `json:"board_type_code"`                     // 게시판유형코드
	BltnNo                  string `json:"bulletin_number"`                     // 게시번호
	PostMmbNo               string `json:"post_member_number"`                  // 게시물회원번호
	PostMmbStCd             string `json:"post_member_state_code"`              // 게시회원상태코드
	PostMmbProfNftCrdImgUrl string `json:"post_member_profle_nft_card_img_url"` // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string `json:"post_member_nickname"`                // 게시물회원닉네임
	PostCtt                 string `json:"post_contents"`                       // 게시물내용
	SymptyIconCd            string `json:"sympaty_icon_code"`                   // 공감아이콘코드
	SymptyCnt               int64  `json:"sympaty_count"`                       // 공감수
	ComentCnt               int64  `json:"comment_count"`                       // 댓글수
	BlkMmbYn                string `json:"blok_member_fg"`                      // 차단회원여부
	Regdt                   string `json:"registdate"`                          // 등록일
}

// OnlneCherInfoInqReq "CART-20-002	한줄응원 정보 조회"
type OnlneCherInfoInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type OnlneCherInfoInqReply struct {
	BrdNo                   string                      `json:"board_number"`                        // 게시판번호
	BrdTypCd                string                      `json:"board_type_code"`                     // 게시판유형코드
	BltnNo                  string                      `json:"bulletin_number"`                     // 게시번호
	PostCtt                 string                      `json:"post_contents"`                       // 게시물내용
	PostMmbNo               string                      `json:"post_member_number"`                  // 게시물회원번호
	PostMmbStCd             string                      `json:"post_member_state_code"`              // 게시회원상태코드
	PostMmbProfNftCrdImgUrl string                      `json:"post_member_profle_nft_card_img_url"` // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                      `json:"post_member_nickname"`                // 게시물회원닉네임
	PostRegdt               string                      `json:"post_registdate"`                     // 게시물등록일
	ComentTotCnt            int64                       `json:"comment_tot_count"`                   // 댓글총수
	SymptyList              []SymptyForOnlneCherInfoInq `json:"sympaty_list"`                        // 공감목록
	ComentList              []ComentForOnlneCherInfoInq `json:"comment_list"`                        // 댓글목록
}

// OnlneCherInfoInqReplyV110 "CART-20-002	한줄응원 정보 조회"
type OnlneCherInfoInqReplyV110 struct {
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

type OnlneCherInfoForOnlneCherInfoInq struct {
	CartPostRegId           string // 게시물 등록아이디
	CartPostStCd            string
	BrdNo                   string `json:"board_number"`                        // 게시판번호
	BrdTypCd                string `json:"board_type_code"`                     // 게시판유형코드
	BltnNo                  string `json:"bulletin_number"`                     // 게시번호
	PostCtt                 string `json:"post_contents"`                       // 게시물내용
	PostMmbNo               string `json:"post_member_number"`                  // 게시물회원번호
	PostMmbStCd             string `json:"post_member_state_code"`              // 게시회원상태코드
	PostMmbProfNftCrdImgUrl string `json:"post_member_profle_nft_card_img_url"` // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string `json:"post_member_nickname"`                // 게시물회원닉네임
	PostRegdt               string `json:"post_registdate"`                     // 게시물등록일
	ComentTotCnt            int64  `json:"comment_tot_count"`                   // 댓글총수
	BlkMmbYn                string `json:"blok_member_fg"`                      // 차단회원여부
}

// SymptyForOnlneCherInfoInq 공감목록
type SymptyForOnlneCherInfoInq struct {
	SymptyMmbNo               string `json:"sympaty_member_number"`                  // 공감회원번호
	SymptyMmbProfNftCrdImgUrl string `json:"sympaty_member_profle_nft_card_img_url"` // 공감회원프로필NFT카드이미지URL
	SymptyIconCd              string `json:"sympaty_icon_code"`                      // 공감아이콘코드
}

// ComentForOnlneCherInfoInq 댓글목록
type ComentForOnlneCherInfoInq struct {
	ComentNo                  string `json:"comment_number"`                         // 댓글번호
	UprComentNo               string `json:"upper_comment_number"`                   // 상위댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  // 댓글회원번호
	ComentMmbStCd             string `json:"comment_member_state_code"`              // 댓글회원상태코드
	ComentMmbNick             string `json:"comment_member_nickname"`                // 댓글회원닉네임
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` // 댓글회원프로필NFT카드이미지URL
	ComentLvl                 int64  `json:"comment_level"`                          // 댓글레벨
	Coment                    string `json:"comment"`                                // 댓글
	ComentImgUrl              string `json:"comment_img_url"`                        // 댓글이미지URL
	ComentDelYn               string `json:"comment_delete_fg"`                      // 댓글삭제여부
	BlkMmbYn                  string `json:"blok_member_fg"`                         // 차단회원여부
	Regdt                     string `json:"registdate"`                             // 등록일
}

// OnlneCherRegReq "CART-20-003	한줄응원 등록 요청"
type OnlneCherRegReq struct {
	MmbNo   string `json:"member_number" binding:"required"` // 회원번호
	CartNo  string `json:"cartl_number" binding:"required"`  // 카르텔번호
	BrdNo   string `json:"board_number" binding:"required"`  // 게시판번호
	PostCtt string `json:"post_contents" binding:"required"` // 게시물내용
}
type OnlneCherRegReply struct {
	BrdNo    string `json:"board_number"`    // 게시판번호
	BrdTypCd string `json:"board_type_code"` // 게시판유형코드
	BltnNo   string `json:"bulletin_number"` // 게시번호
}

// OnlneCherRegReplyV110 "CART-20-003	한줄응원 등록 요청"
type OnlneCherRegReplyV110 struct {
	BrdNo             string                 `json:"board_number"`                //게시판번호
	BrdTypCd          string                 `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// OnlneCherChgReq "CART-20-004	한줄응원 수정 요청"
type OnlneCherChgReq struct {
	MmbNo   string `json:"member_number" binding:"required"`   // 회원번호
	CartNo  string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo   string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo  string `json:"bulletin_number" binding:"required"` // 게시번호
	PostCtt string `json:"post_contents" binding:"required"`   // 게시물내용
}
type OnlneCherChgReply struct {
	BrdNo    string `json:"board_number"`    // 게시판번호
	BrdTypCd string `json:"board_type_code"` // 게시판유형코드
	BltnNo   string `json:"bulletin_number"` // 게시번호
}

// OnlneCherChgReplyV110 "CART-20-004	한줄응원 수정 요청"
type OnlneCherChgReplyV110 struct {
	BrdNo             string                 `json:"board_number"`                //게시판번호
	BrdTypCd          string                 `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                 `json:"bulletin_number"`             //게시번호
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// OnlneCherDelReq "CART-20-005	한줄응원 삭제 요청"
type OnlneCherDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type OnlneCherDelReply struct {
	// nothing
}

// OnlneCherDelReplyV110 "CART-20-005	한줄응원 삭제 요청"
type OnlneCherDelReplyV110 struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// MmbCartOpenReq : CART-21-004 회원 카르텔 개설 요청
type MmbCartOpenReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type MmbCartOpenReply struct {
	CartNo          string `json:"cartl_number"`                  //카르텔번호
	ChgYn           string `json:"chg_fg"`                        //변경여부
	ChgCartMmbDvCd  string `json:"chg_cartl_member_div_code"`     //카르텔회원구분코드
	ChgCartMmbGrdNo string `json:"chg_cartl_member_grade_number"` //변경카르텔회원등급번호
	ChgCartMmbGrdNm string `json:"chg_cartl_member_grade_name"`   //변경카르텔회원등급명
}

// CartOpenReqInfo : CART-21-005 카르텔 개설
type CartOpenReq struct {
	MmbNo             string `json:"member_number" binding:"required"`               //회원번호
	CartNm            string `json:"cartl_name" binding:"required"`                  //카르텔명
	CartDestn         string `json:"cartl_desctn" binding:"omitempty"`               //카르텔설명
	CartProfImgUrl    string `json:"cartl_profle_img_url" binding:"omitempty"`       //카르텔프로필이미지URL
	CartCvrImgUrl     string `json:"cartl_cover_img_url" binding:"omitempty"`        //카르텔커버이미지URL
	CartMbleCvrImgUrl string `json:"cartl_mobile_cover_img_url" binding:"omitempty"` //카르텔모바일커버이미지URL
	NtryApvYn         string `json:"entry_approval_fg" binding:"required"`           //가입승인여부
	CncrnSphrCd       string `json:"concern_sphere_code" binding:"required"`         //관심분야코드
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

// MmbCartNftQntNScor 회원의 카르텔 NFT 보유수량, 카르텔 점수
type MmbCartNftQntNScor struct {
	CartNftQnt int64 `json:"-" gorm:"column:cartl_nft_qnt"`
	CartScor   int64 `json:"-" gorm:"column:cartl_scor"`
}

// CartMmbGrdInfo : 카르텔 등급 정보
type CartMmbGrdInfo struct {
	dbmlmafiacart.CartMmbGrd
	CartNo string `json:"cartl_number"` //카르텔번호
}

// PubCartSscrpPlanReqInfo : 오픈카르텔구독플랜요청정보
type PubCartSscrpPlanReqInfo struct {
	CartNo string `form:"cartl_number" binding:"required"` //카르텔번호
}
