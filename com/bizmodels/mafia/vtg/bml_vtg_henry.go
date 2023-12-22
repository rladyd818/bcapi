package vtg

import (
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	"database/sql"
	"github.com/shopspring/decimal"
	"time"
)

// 카르텔, 카르텔 투표 게시판, 카르텔 가입, 회원정보, 게시판 관리 권한 등급
type CartNNtryNMmbGrd struct {
	// Cart : 카르텔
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
	//Regdt            time.Time       `json:"registdate" gorm:"column:regdt"`                               // 등록일
	//Regr             string          `json:"regusr" gorm:"column:regr"`                                    // 등록자
	//Moddt            sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                  // 수정일
	//Modifr           sql.NullString  `json:"modusr" gorm:"column:modifr"`                                  // 수정자

	// MmbNtryCartInfo : 회원가입카르텔정보
	//CartRegId       string          `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`                // 카르텔등록ID
	MmbRegId        string        `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`         // 회원등록ID
	CartMmbGrdRegId string        `json:"cartl_member_grade_reg_id" gorm:"column:cart_mmb_grd_reg_id"` //카르텔회원등급등록ID
	CartNtryStCd    string        `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`        // 카르텔가입상태코드
	NtryReqdt       time.Time     `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                  // 가입요청일
	NtryAprdt       *sql.NullTime `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                     // 가입승인일
	StopStrdt       *sql.NullTime `json:"stop_startdt" gorm:"column:stop_strdt"`                       // 정지시작일
	StopEnddt       *sql.NullTime `json:"stop_enddate" gorm:"column:stop_enddt"`                       // 정지종료일
	StopReledt      *sql.NullTime `json:"stop_relesdate" gorm:"column:stop_reledt"`                    // 정지해제일
	//Wtddt           *sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                        // 탈퇴일
	CartWtddt      *sql.NullTime `json:"withddt" gorm:"column:wtddt"`                                        // 탈퇴일
	CartAcqsScor   int64         `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`               // 카르텔취득점수
	NotiNotcYn     string        `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                          // 공지글알림여부
	ComentNotcYn   string        `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                       // 댓글알림여부
	VistTcnt       int64         `json:"visit_times_count" gorm:"column:vist_tcnt"`                          // 방문횟수
	NrstVistdt     *sql.NullTime `json:"nrt_visitdate" gorm:"column:nrst_vistdt"`                            // 최근방문일
	MmbGrdAgCalcYn string        `json:"member_grade_again_calculation_fg" gorm:"column:mmb_grd_ag_calc_yn"` // 회원등급재계산여부
	//Moddt           *sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                        // 수정일
	//Modifr          *sql.NullString `json:"modusr" gorm:"column:modifr"`                                        // 수정자

	// MmbInfo : 회원정보
	//MmbRegId         string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`               // 회원등록ID
	MmbNtryTypCd     string        `json:"member_entry_type_code" gorm:"column:mmb_ntry_typ_cd"`              // 회원가입유형코드
	MmbStCd          string        `json:"member_state_code" gorm:"column:mmb_st_cd"`                         // 회원상태코드
	MmbNo            string        `json:"member_number" gorm:"column:mmb_no"`                                // 회원번호
	Nick             string        `json:"nickname" gorm:"column:nick"`                                       // 닉네임
	StMsg            string        `json:"state_message" gorm:"column:st_msg"`                                // 상태메시지
	KornNm           string        `json:"korean_name" gorm:"column:korn_nm"`                                 // 한글성명
	EngNm            string        `json:"eng_name" gorm:"column:eng_nm"`                                     // 영문성명
	DomfgrDvCd       string        `json:"domtfrgr_div_code" gorm:"column:domfgr_dv_cd"`                      // 내외국인구분코드
	Birthdt          string        `json:"birthday" gorm:"column:birthdt"`                                    // 생년월일
	GndrCd           string        `json:"gendr_code" gorm:"column:gndr_cd"`                                  // 성별코드
	Eml              string        `json:"email" gorm:"column:eml"`                                           // 이메일
	LgnPwd           string        `json:"login_paswd" gorm:"column:lgn_pwd"`                                 // 로그인비밀번호
	CphoneCntyNo     string        `json:"mphone_country_number" gorm:"column:cphone_cnty_no"`                // 휴대폰국가번호
	CphoneNo         string        `json:"mphone_number" gorm:"column:cphone_no"`                             // 휴대폰번호
	Ci               string        `json:"ci" gorm:"column:ci"`                                               // ci
	PinNo            string        `json:"pin_number" gorm:"column:pin_no"`                                   // 핀번호
	MmbGrdCd         string        `json:"member_grade_code" gorm:"column:mmb_grd_cd"`                        // 회원등급코드
	ProfNftCrdRegId  string        `json:"profle_nft_card_reg_id" gorm:"column:prof_nft_crd_reg_id"`          // 프로필NFT카드등록ID
	ActInfoRlseYn    string        `json:"activity_info_release_fg" gorm:"column:act_info_rlse_yn"`           // 활동정보공개여부
	SysNotiNotcYn    string        `json:"system_notice_note_fg" gorm:"column:sys_noti_notc_yn"`              // 시스템공지알림여부
	StkNotcYn        string        `json:"stakg_note_fg" gorm:"column:stk_notc_yn"`                           // 스테이킹알림여부
	SmsCphoneCertDay time.Time     `json:"sms_mphone_certfc_day" gorm:"column:sms_cphone_cert_day"`           // SMS휴대폰인증일
	SmsCphoneNo      string        `json:"sms_mphone_number" gorm:"column:sms_cphone_no"`                     // SMS휴대폰번호
	Ntrydt           time.Time     `json:"entrydate" gorm:"column:ntrydt"`                                    // 가입일
	Wtddt            sql.NullTime  `json:"withddt" gorm:"column:wtddt"`                                       // 탈퇴일
	Inactdt          sql.NullTime  `json:"inatvtdt" gorm:"column:inactdt"`                                    // 휴면일
	GoglOtimpRegYn   string        `json:"gogle_otp_reg_fg" gorm:"column:gogl_otimp_reg_yn"`                  // 구글OTP등록여부
	GoglOtimpKy      string        `json:"gogle_otp_key" gorm:"column:gogl_otimp_ky"`                         // 구글OTP키
	ChgGoglOtimpKy   string        `json:"chg_gogle_otp_key" gorm:"column:chg_gogl_otimp_ky"`                 // 변경구글OTP키
	CphoneSefCertYn  string        `json:"mphone_self_certfc_fg" gorm:"column:cphone_sef_cert_yn; default:N"` // 휴대폰본인인증여부
	CphoneSefCertdt  sql.NullTime  `json:"mphone_self_certfdate" gorm:"column:cphone_sef_certdt"`             // 휴대폰본인인증일
	LgnErrTcnt       sql.NullInt64 `json:"login_error_times_count" gorm:"column:lgn_err_tcnt"`                //로그인오류횟수
	//Moddt            sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                       // 수정일
	//Modifr           sql.NullString `json:"modusr" gorm:"column:modifr"`                                       // 수정자

	// CartMmbGrd : 카르텔회원등급(카르텔투표게시판권한)
	//CartMmbGrdRegId string       `json:"cartl_member_grade_reg_id" gorm:"primary_key; column:cart_mmb_grd_reg_id"` // 카르텔회원등급등록ID
	//CartRegId       string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                   // 카르텔등록ID
	CartMmbDvCd  string `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`      // 카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number" gorm:"column:cart_mmb_grd_no"` // 카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`   // 카르텔회원등급명
	UseYn        string `json:"use_fg" gorm:"column:use_yn"`                             // 사용여부
	BaseAuthYn   string `json:"base_authority_fg" gorm:"column:base_auth_yn"`            // 기본권한여부
	AuthSeq      int64  `json:"authority_seqen" gorm:"column:auth_seq"`                  // 권한순서
	NftHoldQnt   int64  `json:"nft_holding_quantity" gorm:"column:nft_hold_qnt"`         // NFT보유수량
	Scor         int64  `json:"score" gorm:"column:scor"`                                // 점수
	//Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                          // 등록일
	//Regr         string    `json:"regusr" gorm:"column:regr"`                               // 등록자
	//Moddt           sql.NullTime `json:"moddate" gorm:"column:moddt"`                                              // 수정일
	//Modifr          string       `json:"modusr" gorm:"column:modifr"`                                              // 수정자

	// CartVotBrdAuth : 카르텔투표게시판권한
	//CartVotBrdRegId string    `json:"cartl_vote_board_reg_id" gorm:"primary_key; column:cart_vot_brd_reg_id"` //카르텔투표게시판등록ID
	//CartMmbDvCd     string    `json:"cartl_member_div_code" gorm:"primary_key; column:cart_mmb_dv_cd"`        //카르텔회원구분코드
	//Regdt           time.Time `json:"registdate" gorm:"column:regdt"`                                         //등록일
	//Regr            string    `json:"regusr" gorm:"column:regr"`                                              //등록자
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입, 회원정보, 게시판 관리 권한 등급
type CartNVotBrdNNtryNBrdAuth struct {
	CartNNtryNMmbGrd

	// CartVotBrd : 카르텔투표게시판
	CartVotBrdRegId string `json:"cartl_vote_board_reg_id" gorm:"primary_key; column:cart_vot_brd_reg_id"` //카르텔투표게시판등록ID
	//CartRegId       string         `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                 //카르텔등록ID
	CartVotBrdNo   string `json:"cartl_vote_board_number" gorm:"column:cart_vot_brd_no"`        //카르텔투표게시판번호
	BrdNm          string `json:"board_name" gorm:"column:brd_nm"`                              //게시판명
	CartVotBrdStCd string `json:"cartl_vote_board_state_code" gorm:"column:cart_vot_brd_st_cd"` //카르텔투표게시판상태코드
	RlseYn         string `json:"release_fg" gorm:"column:rlse_yn"`                             //공개여부
	SrtSeq         int64  `json:"sort_seqen" gorm:"column:srt_seq"`                             //정렬순서
	//Regdt           time.Time      `json:"registdate" gorm:"column:regdt"`                                         //등록일
	//Regr            string         `json:"regusr" gorm:"column:regr"`                                              //등록자
	//Moddt           sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                            //수정일
	//Modifr          sql.NullString `json:"modusr" gorm:"column:modifr"`                                            //수정자

	// CartVot : 카르텔투표
	CartVotRegId string `json:"cartl_vote_reg_id" gorm:"primary_key; column:cart_vot_reg_id"` //카르텔투표등록ID
	//CartVotBrdRegId string         `json:"cartl_vote_board_reg_id" gorm:"column:cart_vot_brd_reg_id"`    //카르텔투표게시판등록ID
	CartVotNo       string    `json:"cartl_vote_number" gorm:"column:cart_vot_no"`               //카르텔투표번호
	VotTitle        string    `json:"vote_title" gorm:"column:vot_title"`                        //투표제목
	VotCtt          string    `json:"vote_contents" gorm:"column:vot_ctt"`                       //투표내용
	VotStrdt        time.Time `json:"vote_startdt" gorm:"column:vot_strdt"`                      //투표시작일
	VotEnddt        time.Time `json:"vote_enddate" gorm:"column:vot_enddt"`                      //투표종료일
	CartVotStCd     string    `json:"cartl_vote_state_code" gorm:"column:cart_vot_st_cd"`        //카르텔투표상태코드
	VotPtcnCnt      int64     `json:"vote_participation_count" gorm:"column:vot_ptcn_cnt"`       //투표참여수
	PlrtyChoYn      string    `json:"plulity_choice_fg" gorm:"column:plrty_cho_yn"`              //복수선택여부
	ComentWrtgYn    string    `json:"comment_writing_fg" gorm:"column:coment_wrtg_yn"`           //댓글작성여부
	AnnymVotYn      string    `json:"anoyms_vote_fg" gorm:"column:annym_vot_yn"`                 //익명투표여부
	VotPrtprtMarkCd string    `json:"vote_partprate_mark_code" gorm:"column:vot_prtprt_mark_cd"` //투표참여율표기코드
	//Regdt           time.Time      `json:"registdate" gorm:"column:regdt"`                               //등록일
	//Regr            string         `json:"regusr" gorm:"column:regr"`                                    //등록자
	//Moddt           sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                  //수정일
	//Modifr          sql.NullString `json:"modusr" gorm:"column:modifr"`                                  //수정자
}

// 카르텔 투표 조회
type CartNVotNAuth struct {
	CartNVotBrdNNtryNBrdAuth

	// CartVot : 카르텔투표
	CartVotRegId string `json:"cartl_vote_reg_id" gorm:"primary_key; column:cart_vot_reg_id"` //카르텔투표등록ID
	//CartVotBrdRegId string         `json:"cartl_vote_board_reg_id" gorm:"column:cart_vot_brd_reg_id"`    //카르텔투표게시판등록ID
	CartVotNo       string    `json:"cartl_vote_number" gorm:"column:cart_vot_no"`               //카르텔투표번호
	VotTitle        string    `json:"vote_title" gorm:"column:vot_title"`                        //투표제목
	VotCtt          string    `json:"vote_contents" gorm:"column:vot_ctt"`                       //투표내용
	VotStrdt        time.Time `json:"vote_startdt" gorm:"column:vot_strdt"`                      //투표시작일
	VotEnddt        time.Time `json:"vote_enddate" gorm:"column:vot_enddt"`                      //투표종료일
	CartVotStCd     string    `json:"cartl_vote_state_code" gorm:"column:cart_vot_st_cd"`        //카르텔투표상태코드
	VotPtcnCnt      int64     `json:"vote_participation_count" gorm:"column:vot_ptcn_cnt"`       //투표참여수
	PlrtyChoYn      string    `json:"plulity_choice_fg" gorm:"column:plrty_cho_yn"`              //복수선택여부
	ComentWrtgYn    string    `json:"comment_writing_fg" gorm:"column:coment_wrtg_yn"`           //댓글작성여부
	AnnymVotYn      string    `json:"anoyms_vote_fg" gorm:"column:annym_vot_yn"`                 //익명투표여부
	VotPrtprtMarkCd string    `json:"vote_partprate_mark_code" gorm:"column:vot_prtprt_mark_cd"` //투표참여율표기코드
	//Regdt           time.Time      `json:"registdate" gorm:"column:regdt"`                               //등록일
	//Regr            string         `json:"regusr" gorm:"column:regr"`                                    //등록자
	//Moddt           sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                  //수정일
	//Modifr          sql.NullString `json:"modusr" gorm:"column:modifr"`                                  //수정자
}

// CartVotBrdListInqReq : VTG-01-001 카르텔 투표 게시판 목록 조회
type CartVotBrdListInqReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           //회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            //카르텔번호
	VotRlseSettpYn string `json:"vote_release_settup_fg" binding:"omitempty"` //투표공개설정여부
}
type CartVotBrdListInqReply struct {
	MmbGrdCd       string           `json:"member_grade_code"`     //회원등급코드
	CartVotBrdList []CartVotBrdList `json:"cartl_vote_board_list"` //카르텔투표게시판목록
}

// CartVotBrdList 카르텔투표게시판목록
type CartVotBrdList struct {
	BrdNo            string `json:"board_number"`              //게시판번호
	BrdNm            string `json:"board_name"`                //게시판명
	BrdSrtSeq        int64  `json:"board_sort_seqen"`          //게시판정렬순서
	AdminAuthSettpYn string `json:"admin_authority_settup_fg"` //운영자권한설정여부
	VotRlseSettpYn   string `json:"vote_release_settup_fg"`    //투표공개설정여부
}
type MmbGrdCdNCartVotBrdList struct {
	MmbGrdCd string `json:"member_grade_code"` //회원등급코드
	CartVotBrdList
}

// CartVotBrdRegReq : VTG-01-002 카르텔 투표 게시판 등록
type CartVotBrdRegReq struct {
	MmbNo            string `json:"member_number" binding:"required"`             //회원번호
	CartNo           string `json:"cartl_number" binding:"required"`              //카르텔번호
	CartVotBrdNm     string `json:"cartl_vote_board_name" binding:"required"`     //카르텔투표게시판명
	AdminAuthSettpYn string `json:"admin_authority_settup_fg" binding:"required"` //운영자권한설정여부
	VotRlseSettpYn   string `json:"vote_release_settup_fg" binding:"required"`    //투표공개설정여부
}
type CartVotBrdRegReply struct {
	BrdNo string `json:"board_number"` //게시판번호
}

// CartVotBrdChgReq : VTG-01-003 카르텔 투표 게시판 수정
type CartVotBrdChgReq struct {
	MmbNo            string `json:"member_number" binding:"required"`             //회원번호
	CartNo           string `json:"cartl_number" binding:"required"`              //카르텔번호
	CartVotBrdNo     string `json:"cartl_vote_board_number" binding:"required"`   //카르텔투표게시판번호
	CartVotBrdNm     string `json:"cartl_vote_board_name" binding:"required"`     //카르텔투표게시판명
	AdminAuthSettpYn string `json:"admin_authority_settup_fg" binding:"required"` //운영자권한설정여부
	VotRlseSettpYn   string `json:"vote_release_settup_fg" binding:"required"`    //투표공개설정여부
}
type CartVotBrdChgReply struct {
}

// CartVotBrdDelReq : VTG-01-004 카르텔 투표 게시판 삭제
type CartVotBrdDelReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
}
type CartVotBrdDelReply struct {
}

// CartVotBrdListChgReq : VTG-01-005 카르텔 투표 게시판 목록 변경
type CartVotBrdListChgReq struct {
	MmbNo               string                                `json:"member_number" binding:"required"`                        //회원번호
	CartNo              string                                `json:"cartl_number" binding:"required"`                         //카르텔번호
	CartVotBrdList      []CartVotBrdList4CartVotBrdListChgReq `json:"cartl_vote_board_list" binding:"omitempty"`               //카르텔투표게시판목록
	CartVotDelBrdNoList []string                              `json:"cartl_vote_delete_board_number_list" binding:"omitempty"` //카르텔투표삭제게시판번호목록
}
type CartVotBrdList4CartVotBrdListChgReq struct {
	BrdNo     string `json:"board_number" binding:"required"`     //게시판번호
	BrdSrtSeq int64  `json:"board_sort_seqen" binding:"required"` //게시판정렬순서
}
type CartVotBrdListChgReply struct {
	RqsrCartMmbGrdCd string                                  `json:"requester_cartl_member_grade_code"` //요청자카르텔회원등급코드
	CartVotBrdList   []CartVotBrdList4CartVotBrdListChgReply `json:"cartl_vote_board_list"`             //카르텔투표게시판목록
}
type CartVotBrdList4CartVotBrdListChgReply struct {
	BrdNo            string `json:"board_number"`              //게시판번호
	BrdNm            string `json:"board_name"`                //게시판명
	BrdSrtSeq        int64  `json:"board_sort_seqen"`          //게시판정렬순서
	AdminAuthSettpYn string `json:"admin_authority_settup_fg"` //운영자권한설정여부
	VotRlseSettpYn   string `json:"vote_release_settup_fg"`    //투표공개설정여부
}

// CartVotBrdDtlsInqReq : VTG-01-006 카르텔 투표 게시판 상세 조회
type CartVotBrdDtlsInqReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
}
type CartVotBrdDtlsInqReply struct {
	RqsrCartMmbGrdCd string `json:"requester_cartl_member_grade_code"` //요청자카르텔회원등급코드
	CartVotBrdNm     string `json:"cartl_vote_board_name"`             //카르텔투표게시판명
	AdminAuthSettpYn string `json:"admin_authority_settup_fg"`         //운영자권한설정여부
	VotRlseSettpYn   string `json:"vote_release_settup_fg"`            //투표공개설정여부
}
type CartVotOptoList struct {
	SrtSeq        int64    `json:"sort_seqen" binding:"required"`         //정렬순서
	ImgUrl        string   `json:"img_url" binding:"required"`            //이미지url
	Title         string   `json:"title" binding:"required"`              //제목
	OptoInfoUseYn string   `json:"optiop_info_use_fg" binding:"required"` //선택지정보사용여부
	OptoInfo      OptoInfo `json:"optiop_info" binding:"omitempty"`       //선택지정보
}
type OptoInfo struct {
	Ctt            string        `json:"contents" binding:"required"`                  //내용
	OptoApndFileCd string        `json:"optiop_appendix_file_code" binding:"required"` //선택지첨부파일코드
	ApndUrl        string        `json:"appendix_url" binding:"required"`              //첨부url
	OptoSocList    []OptoSocList `json:"optiop_social_list" binding:"omitempty"`       //선택지소셜목록
}
type OptoSocList struct {
	SrtSeq   int64  `json:"sort_seqen" binding:"required"`           //정렬순서
	SocSysNo int64  `json:"social_system_number" binding:"required"` //소셜시스템번호
	SocUrl   string `json:"social_url" binding:"required"`           //소셜url
}

// CartVotBrdPrgrListInqReq : VTG-03-001 카르텔 투표 게시판 진행 목록 조회
type CartVotBrdPrgrListInqReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	PageNo       int64  `json:"page_number" binding:"required"`             //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`              //페이지당출력레코드수
}
type CartVotBrdPrgrListInqReply struct {
	CartVotBrdMgntPosbYn string           `json:"cartl_vote_board_mangement_possible_fg"` //카르텔투표게시판관리가능여부
	CartVotList          []CartVotIngList `json:"cartl_vote_list"`                        //카르텔투표목록
}

//// 카르텔 투표 목록 기본정보
//type CartVotBaseList1 struct {
//	CartVotNo   string `json:"cartl_vote_number"`        //카르텔투표번호
//	CartVotStCd string `json:"cartl_vote_state_code"`    //카르텔투표상태코드
//	VotTitle    string `json:"vote_title"`               //투표제목
//	VotCtt      string `json:"vote_contents"`            //투표내용
//	VotStrdt    string `json:"vote_startdt"`             //투표시작일
//	VotEnddt    string `json:"vote_enddate"`             //투표종료일
//	VotPtcnCnt  int64  `json:"vote_participation_count"` //투표참여수
//}

// 카르텔 투표 진행 목록 정보
type CartVotIngList struct {
	CartVotBaseList
	RqsrVotPtcnPosbYn  string `json:"requester_vote_participation_possible_fg"`   //요청자투표참여가능여부
	RqsrVotPtcnUablRsn string `json:"requester_vote_participation_unable_reason"` //요청자투표참여불가사유
	//VotThumnImgList    []VotThumnImgList `json:"vote_thumbnail_img_list"`                    //투표썸네일이미지목록
}

// 카르텔 투표 종료 목록 정보
type CartVotEndList struct {
	CartVotBaseList
	RqsrVotPtcnCpltYn string `json:"requester_vote_participation_compl_fg"` //요청자투표참여완료여부
	RqsrVotPtcnDtm    string `json:"requester_vote_participation_daytime"`  //요청자투표참여일시
	//VotThumnImgList   []VotThumnImgList `json:"vote_thumbnail_img_list"`               //투표썸네일이미지목록
}

//type VotThumnImgList struct {
//	ImgResolCd string `json:"img_resolu_code"` //이미지해상도코드
//	ImgUrl     string `json:"img_url"`         //이미지url
//	FileNm     string `json:"file_name"`       //파일명
//	SrtSeq     int64  `json:"sort_seqen"`      //정렬순서
//}
//type CartVotBrdPrgrListVo struct {
//	CartVotRegId string
//	CartVotBaseList
//	RqsrVotPtcnPosbYn    string `json:"requester_vote_participation_possible_fg"`   //요청자투표참여가능여부
//	RqsrVotPtcnUablRsn   string `json:"requester_vote_participation_unable_reason"` //요청자투표참여불가사유
//	RqsrVotPtcnCpltYn    string `json:"requester_vote_participation_compl_fg"`      //요청자투표참여완료여부
//	RqsrVotPtcnDtm       string `json:"requester_vote_participation_daytime"`       //요청자투표참여일시
//	CartVotBrdMgntPosbYn string `json:"cartl_vote_board_mangement_possible_fg"`     //카르텔투표게시판관리가능여부
//}

// 카르텔 투표 목록 기본정보
type CartVotBaseList struct {
	CartVotNo     string                          `json:"cartl_vote_number"`           //카르텔투표번호
	CartVotStCd   string                          `json:"cartl_vote_state_code"`       //카르텔투표상태코드
	CartVotStCdNm string                          `json:"cartl_vote_state_code_name"`  //카르텔투표상태코드명
	VotOrgImg     VotOrgImg4CartVotInfoInqReply   `json:"vote_original_img" gorm:"-"`  //투표원본이미지
	VotThumnImg   VotThumnImg4CartVotInfoInqReply `json:"vote_thumbnail_img" gorm:"-"` //투표썸네일이미지
	VotTitle      string                          `json:"vote_title"`                  //투표제목
	VotCtt        string                          `json:"vote_contents"`               //투표내용
	VotStrdt      string                          `json:"vote_startdt"`                //투표시작일
	VotEnddt      string                          `json:"vote_enddate"`                //투표종료일
	VotPtcnCnt    int64                           `json:"vote_participation_count"`    //투표참여수
}

// 카르텔 투표 목록 기본정보
type CartVotBaseVo struct {
	CartVotRegId         string `json:"-"`
	CartVotNo            string `json:"cartl_vote_number"`                          //카르텔투표번호
	CartVotStCd          string `json:"cartl_vote_state_code"`                      //카르텔투표상태코드
	CartVotStCdNm        string `json:"cartl_vote_state_code_name"`                 //카르텔투표상태코드명
	ImgResolCd           string `json:"img_resolu_code"`                            //이미지해상도코드
	VotOrgImgUrl         string `json:"vote_original_img_url"`                      //투표원본이미지url
	VotTitle             string `json:"vote_title"`                                 //투표제목
	VotCtt               string `json:"vote_contents"`                              //투표내용
	VotStrdt             string `json:"vote_startdt"`                               //투표시작일
	VotEnddt             string `json:"vote_enddate"`                               //투표종료일
	VotPtcnCnt           int64  `json:"vote_participation_count"`                   //투표참여수
	RqsrAuthGrdNo        string `json:"requester_authority_grade_number"`           //요청자권한등급번호
	RqsrAuthGrdCd        string `json:"requester_authority_grade_code"`             //요청자권한등급코드
	RqsrVotPtcnPosbYn    string `json:"requester_vote_participation_possible_fg"`   //요청자투표참여가능여부
	RqsrVotPtcnUablRsn   string `json:"requester_vote_participation_unable_reason"` //요청자투표참여불가사유
	RqsrVotPtcnStNm      string `json:"requester_vote_participation_state_name"`    //요청자투표참여상태명
	RqsrVotPtcnCpltYn    string `json:"requester_vote_participation_compl_fg"`      //요청자투표참여완료여부
	RqsrVotPtcnDtm       string `json:"requester_vote_participation_daytime"`       //요청자투표참여일시
	CartVotBrdMgntPosbYn string `json:"cartl_vote_board_mangement_possible_fg"`     //카르텔투표게시판관리가능여부
}

// CartVotBrdEndListInqReq : VTG-03-002 카르텔 투표 게시판 종료 목록 조회
type CartVotBrdEndListInqReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	PageNo       int64  `json:"page_number" binding:"required"`             //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`              //페이지당출력레코드수
}
type CartVotBrdEndListInqReply struct {
	CartVotBrdMgntPosbYn string           `json:"cartl_vote_board_mangement_possible_fg"` //카르텔투표게시판관리가능여부
	CartVotList          []CartVotEndList `json:"cartl_vote_list"`                        //카르텔투표목록
}

// CartVotInfoInqReq : VTG-03-003 카르텔 투표 정보 조회
type CartVotInfoInqReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
}

//	type CartVotInfoInqReply1 struct {
//		CartVotStCd             string                                       `json:"cartl_vote_state_code"`                                                 //카르텔투표상태코드
//		VotOrgImgUrl            string                                       `json:"vote_original_img_url"`                                                 //투표원본이미지url
//		VotThumnImgList         []VotThumnImgList                            `json:"vote_thumbnail_img_list"`                                               //투표썸네일이미지목록
//		VotTitle                string                                       `json:"vote_title"`                                                            //투표제목
//		VotCtt                  string                                       `json:"vote_contents"`                                                         //투표내용
//		VotStrdt                string                                       `json:"vote_startdt"`                                                          //투표시작일
//		VotEnddt                string                                       `json:"vote_enddate"`                                                          //투표종료일
//		VotPtcnPosbAuthGrdList  []VotPtcnPosbAuthGrdList4CartVotInfoInqReply `json:"vote_participation_possible_authority_grade_list" binding:"omitempty"`  //투표참여가능권한등급목록
//		NftHoldMmbVotPtcnAuthYn string                                       `json:"nft_holding_member_vote_participation_authority_fg" binding:"required"` //nft보유멤버투표참여권한여부
//		PlrtyChoPosbSettpYn     string                                       `json:"plulity_choice_possible_settup_fg" binding:"required"`                  //복수선택가능설정여부
//		ComentWrtgPosbSettpYn   string                                       `json:"comment_writing_possible_settup_fg" binding:"required"`                 //댓글작성가능설정여부
//		AnnymVotPosbSettpYn     string                                       `json:"anoyms_vote_possible_settup_fg" binding:"required"`                     //익명투표가능설정여부
//		VotPrtprtMarkCd         string                                       `json:"vote_partprate_mark_code" binding:"required"`                           //투표참여율표기코드
//		VotPtcnCnt              int64                                        `json:"vote_participation_count" binding:"required"`                           //투표참여수
//		RqsrAuthGrdNo           string                                       `json:"requester_authority_grade_number"`                                      //요청자권한등급번호
//		RqsrAuthGrdCd           string                                       `json:"requester_authority_grade_code"`                                        //요청자권한등급코드
//		RqsrVotPtcnGrdUablYn    string                                       `json:"requester_vote_participation_grade_unable_fg"`                          //요청자투표참여등급불가여부
//		RqsrVotPtcnCpltYn       string                                       `json:"requester_vote_participation_compl_fg"`                                 //요청자투표참여완료여부
//		RqsrNftHoldYn           string                                       `json:"requester_nft_holding_fg"`                                              //요청자nft보유여부
//		CartVotOptoList         []CartVotOptoList4CartVotInfoInqReply        `json:"cartl_vote_optiop_list"`                                                //카르텔투표선택지목록
//		ComentList              []ComentList                                 `json:"comment_list"`                                                          //댓글목록
//	}
//
//	type VotPtcnPosbAuthGrdList4CartVotInfoInqReply struct {
//		CartMmbDvCd  string `json:"cartl_member_div_code" binding:"required"`     //카르텔회원구분코드
//		CartMmbGrdNo string `json:"cartl_member_grade_number" binding:"required"` //카르텔회원등급번호
//		CartMmbGrdNm string `json:"cartl_member_grade_name" binding:"required"`   //카르텔회원등급명
//	}
//
//	type CartVotOpto struct {
//		CartVotOptoRegId string `json:"-"`
//		CartVotOptoNo    string `json:"cartl_vote_optiop_number"`   //카르텔투표선택지번호
//		SrtSeq           int64  `json:"sort_seqen"`                 //정렬순서
//		OrgImgUrl        string `json:"original_img_url"`           //원본이미지url
//		Title            string `json:"title"`                      //제목
//		OptoPrtprt       string `json:"optiop_partprate"`           //선택지참여율
//		RqsrOptoChoYn    string `json:"requester_optiop_choice_fg"` //요청자선택지선택여부
//		OptoInfoUseYn    string `json:"optiop_info_use_fg"`         //선택지정보사용여부
//	}
//
//	type CartVotOptoList4CartVotInfoInqReply struct {
//		CartVotOpto
//		ThumnImgList []ThumnImgList `json:"thumbnail_img_list"` //썸네일이미지목록
//	}
//
//	type ThumnImgList struct {
//		ImgResolCd string `json:"img_resolu_code"` //이미지해상도코드
//		ImgUrl     string `json:"img_url"`         //이미지url
//		FileNm     string `json:"file_name"`       //파일명
//		SrtSeq     int64  `json:"sort_seqen"`      //정렬순서
//	}
//
//	type CartVotBaseInfo struct {
//		CartVotRegId          string `json:"-"`
//		CartVotStCd           string `json:"cartl_vote_state_code"`                                 //카르텔투표상태코드
//		VotTitle              string `json:"vote_title"`                                            //투표제목
//		VotCtt                string `json:"vote_contents"`                                         //투표내용
//		VotStrdt              string `json:"vote_startdt"`                                          //투표시작일
//		VotEnddt              string `json:"vote_enddate"`                                          //투표종료일
//		PlrtyChoPosbSettpYn   string `json:"plulity_choice_possible_settup_fg" binding:"required"`  //복수선택가능설정여부
//		ComentWrtgPosbSettpYn string `json:"comment_writing_possible_settup_fg" binding:"required"` //댓글작성가능설정여부
//		AnnymVotPosbSettpYn   string `json:"anoyms_vote_possible_settup_fg" binding:"required"`     //익명투표가능설정여부
//		VotPrtprtMarkCd       string `json:"vote_partprate_mark_code" binding:"required"`           //투표참여율표기코드
//		VotPtcnCnt            int64  `json:"vote_participation_count" binding:"required"`           //투표참여수
//	}
//
//	type CartVotBaseNAuthInfo struct {
//		CartVotBaseInfo
//		RqsrAuthGrdNo        string `json:"requester_authority_grade_number"`             //요청자권한등급번호
//		RqsrAuthGrdCd        string `json:"requester_authority_grade_code"`               //요청자권한등급코드
//		RqsrVotPtcnGrdUablYn string `json:"requester_vote_participation_grade_unable_fg"` //요청자투표참여등급불가여부
//		RqsrVotPtcnCpltYn    string `json:"requester_vote_participation_compl_fg"`        //요청자투표참여완료여부
//		RqsrNftHoldYn        string `json:"requester_nft_holding_fg"`                     //요청자nft보유여부
//	}
type ComentList = bmlmafiacart.ComentForOnlneCherInfoInq

// ///////////////////
type CartVotInfoInqReply struct {
	CartVotBaseInfo        CartVotBaseInfo4CartVotInfoInqReply          `json:"cartl_vote_base_info"`                             //카르텔투표기본정보
	VotOrgImg              VotOrgImg4CartVotInfoInqReply                `json:"vote_original_img"`                                //투표원본이미지
	VotThumnImg            VotThumnImg4CartVotInfoInqReply              `json:"vote_thumbnail_img"`                               //투표썸네일이미지
	VotPtcnPosbAuthGrdList []VotPtcnPosbAuthGrdList4CartVotInfoInqReply `json:"vote_participation_possible_authority_grade_list"` //투표참여가능권한등급목록\
	CartVotOptoList        []CartVotOptoList4CartVotInfoInqReply        `json:"cartl_vote_optiop_list"`                           //카르텔투표선택지목록

	RqsrAuthGrdNo        string `json:"requester_authority_grade_number"`             //요청자권한등급번호
	RqsrAuthGrdCd        string `json:"requester_authority_grade_code"`               //요청자권한등급코드
	RqsrVotPtcnGrdUablYn string `json:"requester_vote_participation_grade_unable_fg"` //요청자투표참여등급불가여부
	RqsrVotPtcnCpltYn    string `json:"requester_vote_participation_compl_fg"`        //요청자투표참여완료여부
	RqsrNftHoldYn        string `json:"requester_nft_holding_fg"`                     //요청자nft보유여부

	ComentList []ComentList `json:"comment_list"` //댓글목록
}

// 카르텔투표기본정보회신 : 카르텔투표기본정보
type CartVotBaseInfo4CartVotInfoInqReply struct {
	CartVotNo   string `json:"cartl_vote_number"`     //카르텔투표번호
	VotTitle    string `json:"vote_title"`            //투표제목
	VotCtt      string `json:"vote_contents"`         //투표내용
	VotStrdt    string `json:"vote_startdt"`          //투표시작일
	VotEnddt    string `json:"vote_enddate"`          //투표종료일
	CartVotStCd string `json:"cartl_vote_state_code"` //카르텔투표상태코드
	//NftHoldMmbVotPtcnAuthYn string `json:"nft_holding_member_vote_participation_authority_fg"` //nft보유멤버투표참여권한여부
	PlrtyChoYn      string `json:"plulity_choice_fg"`                           //복수선택여부
	ComentWrtgYn    string `json:"comment_writing_fg"`                          //댓글작성여부
	AnnymVotYn      string `json:"anoyms_vote_fg"`                              //익명투표여부
	VotPrtprtMarkCd string `json:"vote_partprate_mark_code"`                    //투표참여율표기코드
	VotPtcnCnt      int64  `json:"vote_participation_count" binding:"required"` //투표참여수
}

// 카르텔투표기본정보회신 : 카르텔투표기본정보
type CartVotBaseInfoVo struct {
	CartVotRegId string `json:"-"`
	CartVotNo    string `json:"cartl_vote_number"`     //카르텔투표번호
	VotTitle     string `json:"vote_title"`            //투표제목
	VotCtt       string `json:"vote_contents"`         //투표내용
	VotStrdt     string `json:"vote_startdt"`          //투표시작일
	VotEnddt     string `json:"vote_enddate"`          //투표종료일
	CartVotStCd  string `json:"cartl_vote_state_code"` //카르텔투표상태코드
	//NftHoldMmbVotPtcnAuthYn string `json:"nft_holding_member_vote_participation_authority_fg"` //nft보유멤버투표참여권한여부
	PlrtyChoYn           string `json:"plulity_choice_fg"`                            //복수선택여부
	ComentWrtgYn         string `json:"comment_writing_fg"`                           //댓글작성여부
	AnnymVotYn           string `json:"anoyms_vote_fg"`                               //익명투표여부
	VotPrtprtMarkCd      string `json:"vote_partprate_mark_code"`                     //투표참여율표기코드
	VotPtcnCnt           int64  `json:"vote_participation_count" binding:"required"`  //투표참여수
	RqsrAuthGrdNo        string `json:"requester_authority_grade_number"`             //요청자권한등급번호
	RqsrAuthGrdCd        string `json:"requester_authority_grade_code"`               //요청자권한등급코드
	RqsrVotPtcnGrdUablYn string `json:"requester_vote_participation_grade_unable_fg"` //요청자투표참여등급불가여부 :
	RqsrVotPtcnCpltYn    string `json:"requester_vote_participation_compl_fg"`        //요청자투표참여완료여부
	RqsrNftHoldYn        string `json:"requester_nft_holding_fg"`                     //요청자nft보유여부
	ImgResolCd           string `json:"img_resolu_code"`                              //이미지해상도코드
	VotOrgImgUrl         string `json:"vote_original_img_url"`                        //투표원본이미지url
}

// 카르텔투표기본정보회신 : 투표참여권한등급목록
type VotPtcnPosbAuthGrdList4CartVotInfoInqReply struct {
	VotPtcnPosbYn string `json:"vote_participation_possible_fg"`           //투표참여가능여부
	CartMmbGrdNm  string `json:"cartl_member_grade_name"`                  //카르텔회원등급명
	CartMmbGrdNo  string `json:"cartl_member_grade_number"`                //카르텔회원등급번호
	CartMmbDvCd   string `json:"cartl_member_div_code" binding:"required"` //카르텔회원구분코드
}

// 투표썸네일이지url : 투표썸네일이미지분할목록
type VotThumnImgPatList4CartVotInfoInqReply struct {
	VotThumnImgIdx string `json:"vote_thumbnail_img_indexnumber"` //투표썸네일이미지순번
	VotThumnImgUrl string `json:"vote_thumbnail_img_url"`         //투표썸네일이미지url
}

// 카르텔투표기본정보회신 : 투표썸네일이미지url
type VotOrgImg4CartVotInfoInqReply struct {
	ImgResolCd   string `json:"img_resolu_code"`       //이미지해상도코드
	VotOrgImgUrl string `json:"vote_original_img_url"` //투표원본이미지url
}

// 카르텔투표기본정보회신 : 투표썸네일이미지url
type VotThumnImgVo struct {
	ImgResolCd     string `json:"img_resolu_code"`                //이미지해상도코드
	ImgPatCnt      int64  `json:"img_partial_count"`              //이미지분할수
	VotThumnImgIdx string `json:"vote_thumbnail_img_indexnumber"` //투표썸네일이미지순번
	VotThumnImgUrl string `json:"vote_thumbnail_img_url"`         //투표썸네일이미지url
}

// 카르텔투표기본정보회신 : 투표썸네일이미지url
type VotThumnImg4CartVotInfoInqReply struct {
	ImgResolCd         string                                   `json:"img_resolu_code"`                 //이미지해상도코드
	ImgPatCnt          int64                                    `json:"img_partial_count"`               //이미지분할수
	VotThumnImgPatList []VotThumnImgPatList4CartVotInfoInqReply `json:"vote_thumbnail_img_partial_list"` //투표썸네일이미지분할목록
}

// 카르텔투표선택지목록 :선택지원본이미지
type OptoOrgImg4CartVotInfoInqReply struct {
	ImgResolCd    string `json:"img_resolu_code"`                                 //이미지해상도코드
	OptoOrgImgUrl string `json:"optiop_original_img_url" gorm:"opto_org_img_url"` //선택지원본이미지url
}

// 투표선택지이미지 : 선택지썸네일이미지분할목록
type OptoThumnImgPatList4CartVotInfoInqReply struct {
	OptoImgIdx      string `json:"optiop_img_indexnumber"`   //선택지이미지순번
	OptoThumnImgUrl string `json:"optiop_thumbnail_img_url"` //선택지썸네일이미지url
}

// 카르텔투표선택지목록 :선택지썸네일이미지
type OptoThumnImg4CartVotInfoInqReply struct {
	ImgResolCd          string                                    `json:"img_resolu_code"`         //이미지해상도코드
	ImgPatCnt           int64                                     `json:"img_partial_count"`       //이미지분할수
	OptoThumnImgPatList []OptoThumnImgPatList4CartVotInfoInqReply `json:"optiop_img_partial_list"` //선택지썸네일이미지분할목록
}

// 카르텔투표선택지목록회신 : 카르텔투표선택지관리목록
type CartVotOptoList4CartVotInfoInqReply struct {
	CartVotOptoNo string                           `json:"cartl_vote_optiop_number" gorm:"column:cart_vot_opto_no"` //카르텔투표선택지번호
	OptoTitle     string                           `json:"optiop_title" gorm:"column:opto_title"`                   //선택지제목
	SrtSeq        int64                            `json:"sort_seqen" gorm:"column:srt_seq"`                        //정렬순서
	OptoOrgImg    OptoOrgImg4CartVotInfoInqReply   `json:"optiop_original_img" gorm:"-"`                            //선택지원본이미지
	OptoThumnImg  OptoThumnImg4CartVotInfoInqReply `json:"optiop_thumbnail_img" gorm:"-"`                           //선택지썸네일이미지

	OptoPrtprt    string `json:"optiop_partprate"`           //선택지참여율
	OptoVotCnt    int64  `json:"optiop_vote_count"`          //선택지투표수
	OptoRank      int64  `json:"optiop_rank"`                //선택지순위
	RqsrOptoChoYn string `json:"requester_optiop_choice_fg"` //요청자선택지선택여부
	OptoInfoUseYn string `json:"optiop_info_use_fg"`         //선택지정보사용여부
}

// 카르텔투표선택지목록회신 : 카르텔투표선택지관리목록
type CartVotOptoVoList struct {
	CartVotOptoRegId string `json:"-"`
	CartVotOptoNo    string `json:"cartl_vote_optiop_number" gorm:"column:cart_vot_opto_no"` //카르텔투표선택지번호
	OptoTitle        string `json:"optiop_title" gorm:"column:opto_title"`                   //선택지제목
	SrtSeq           int64  `json:"sort_seqen" gorm:"column:srt_seq"`                        //정렬순서
	ImgResolCd       string `json:"img_resolu_code"`                                         //이미지해상도코드
	OptoOrgImgUrl    string `json:"optiop_original_img_url"`                                 //투표원본이미지url
	OptoPrtprt       string `json:"optiop_partprate"`                                        //선택지참여율
	OptoVotCnt       int64  `json:"optiop_vote_count"`                                       //선택지투표수
	OptoRank         int64  `json:"optiop_rank"`                                             //선택지순위
	RqsrOptoChoYn    string `json:"requester_optiop_choice_fg"`                              //요청자선택지선택여부
	OptoInfoUseYn    string `json:"optiop_info_use_fg"`                                      //선택지정보사용여부
}

// CartVotOptoDtlsInfoInqReq : VTG-03-004 카르텔 투표 선택지 상세 정보 조회
type CartVotOptoDtlsInfoInqReq struct {
	MmbNo                string `json:"member_number" binding:"required"`                              //회원번호
	CartNo               string `json:"cartl_number" binding:"required"`                               //카르텔번호
	CartVotBrdNo         string `json:"cartl_vote_board_number" binding:"required"`                    //카르텔투표게시판번호
	CartVotNo            string `json:"cartl_vote_number" binding:"required"`                          //카르텔투표번호
	CartVotOptoNo        string `json:"cartl_vote_optiop_number" binding:"required"`                   //카르텔투표선택지번호
	OptoPtcnMmbListSrtCd string `json:"optiop_participation_member_list_sort_code" binding:"required"` //선택지참여회원목록정렬코드
	AnnymProcChr         string `json:"anoyms_process_character" binding:"omitempty"`                  //익명처리문자
}

//	type CartVotOptoDtlsInfoInqReply struct {
//		Ctt              string                                    `json:"contents"`                          //내용
//		OptoApndFileCd   string                                    `json:"optiop_appendix_file_code"`         //선택지첨부파일코드
//		ApndUrl          string                                    `json:"appendix_url"`                      //첨부url
//		ApndThumnImgList []ApndThumnImgList                        `json:"appendix_thumbnail_img_list"`       //첨부썸네일이미지목록
//		OptoSocList      []OptoSocList4CartVotOptoDtlsInfoInqReply `json:"optiop_social_list"`                //선택지소셜목록
//		VotPrtprtMarkCd  string                                    `json:"vote_partprate_mark_code"`          //투표참여율표기코드
//		RqsrOptoChoYn    string                                    `json:"requester_optiop_choice_fg"`        //요청자선택지선택여부
//		OptoPrtprt       string                                    `json:"optiop_partprate"`                  //선택지참여율
//		OptoPtcnMmbCnt   int64                                     `json:"optiop_participation_member_count"` //선택지참여회원수
//		OptoPtcnMmbList  []OptoPtcnMmbList                         `json:"optiop_participation_member_list"`  //선택지참여회원목록
//	}
//
//	type CartVotOptoDtlsInfo struct {
//		Ctt             string `json:"contents"`                          //내용
//		OptoApndFileCd  string `json:"optiop_appendix_file_code"`         //선택지첨부파일코드
//		ApndUrl         string `json:"appendix_url"`                      //첨부url
//		VotPrtprtMarkCd string `json:"vote_partprate_mark_code"`          //투표참여율표기코드
//		RqsrOptoChoYn   string `json:"requester_optiop_choice_fg"`        //요청자선택지선택여부
//		OptoPrtprt      string `json:"optiop_partprate"`                  //선택지참여율
//		OptoPtcnMmbCnt  int64  `json:"optiop_participation_member_count"` //선택지참여회원수
//	}
//
//	type ApndThumnImgList struct {
//		ImgResolCd string `json:"img_resolu_code"` //이미지해상도코드
//		ImgUrl     string `json:"img_url"`         //이미지url
//		FileNm     string `json:"file_name"`       //파일명
//		RegSeq     int64  `json:"reg_seqen"`       //등록순서
//	}
//
//	type OptoSocVo struct {
//		SysImgRegId string
//		OptoSoc
//	}
//
//	type OptoSoc struct {
//		SrtSeq          int64  `json:"sort_seqen"`                     //정렬순서
//		SocSysNo        string `json:"social_system_number"`           //소셜시스템번호
//		SocSysNm        string `json:"social_system_name"`             //소셜시스템명
//		SocSysOrgImgUrl string `json:"social_system_original_img_url"` //소셜시스템원본이미지url
//		SocUrl          string `json:"social_url"`                     //소셜url
//	}
//
//	type OptoSocList4CartVotOptoDtlsInfoInqReply struct {
//		OptoSoc
//		//SocSysThumnImgList []ApndThumnImgList `json:"social_system_thumbnail_img_list"` //소셜시스템썸네일이미지목록
//	}
type OptoPtcnMmbList struct {
	MmbNo               string `json:"member_number"`                  //회원번호
	Nick                string `json:"nickname"`                       // 닉네임
	MmbProfNftCrdImgUrl string `json:"member_profle_nft_card_img_url"` //회원프로필NFT카드이미지URL
	MmbGrdNo            string `json:"member_grade_number"`            //회원등급번호
	MmbGrdNm            string `json:"member_grade_name"`              //회원등급명
	VotDtm              string `json:"vote_daytime"`                   //투표일시
}

// /////////////
type CartVotOptoDtlsInfoInqReply struct {
	CartVotOptoNo    string                                        `json:"cartl_vote_optiop_number"`            //카르텔투표선택지번호
	OptoThumnImg     OptoThumnImg4CartVotInfoInqReply              `json:"optiop_thumbnail_img" gorm:"-"`       //선택지썸네일이미지
	OptoTitle        string                                        `json:"optiop_title"`                        //선택지제목
	OptoCttUseYn     string                                        `json:"optiop_contents_use_fg"`              //선택지내용사용여부
	OptoCtt          string                                        `json:"optiop_contents"`                     //선택지내용
	OptoApndFileCd   string                                        `json:"optiop_appendix_file_code"`           //선택지첨부파일코드
	OptoFileUrl      string                                        `json:"optiop_file_url"`                     //선택지파일url
	OptoFileThumnImg OptoFileThumnImg4CartVotOptoDtlsInfoInqReply  `json:"optiop_file_thumbnail_img" gorm:"-"'` //선택지파일썸네일이미지
	OptoSocInfoList  []OptoSocInfoList4CartVotOptoDtlsInfoInqReply `json:"optiop_social_info_list" gorm:"-"`    //선택지소셜정보목록

	VotPrtprtMarkCd string            `json:"vote_partprate_mark_code"`          //투표참여율표기코드
	RqsrOptoChoYn   string            `json:"requester_optiop_choice_fg"`        //요청자선택지선택여부
	OptoPrtprt      string            `json:"optiop_partprate"`                  //선택지참여율
	OptoPtcnMmbCnt  int64             `json:"optiop_participation_member_count"` //선택지참여회원수
	OptoPtcnMmbList []OptoPtcnMmbList `json:"optiop_participation_member_list"`  //선택지참여회원목록
}
type CartVotOptoDtlsInfoVo struct {
	CartVotOptoNo  string `json:"cartl_vote_optiop_number"`  //카르텔투표선택지번호
	OptoTitle      string `json:"optiop_title"`              //선택지제목
	OptoCttUseYn   string `json:"optiop_contents_use_fg"`    //선택지내용사용여부
	OptoCtt        string `json:"optiop_contents"`           //선택지내용
	OptoApndFileCd string `json:"optiop_appendix_file_code"` //선택지첨부파일코드
	OptoFileUrl    string `json:"optiop_file_url"`           //선택지파일url

	VotPrtprtMarkCd string `json:"vote_partprate_mark_code"`          //투표참여율표기코드
	RqsrOptoChoYn   string `json:"requester_optiop_choice_fg"`        //요청자선택지선택여부
	OptoPrtprt      string `json:"optiop_partprate"`                  //선택지참여율
	OptoPtcnMmbCnt  int64  `json:"optiop_participation_member_count"` //선택지참여회원수
}

// 선택지파일이미지 : 선택지파일이미지분할목록
type OptoFileThumnImgPatList4CartVotOptoDtlsInfoInqReply struct {
	OptoFileThumnImgIdx string `json:"optiop_file_img_indexnumber"`   //선택지파일썸네일이미지순일
	OptoFileThumnImgUrl string `json:"optiop_file_thumbnail_img_url"` //선택지파일썸네일이미지url
}

// 카르텔투표선택지정보회신 :선택지파일썸네일이미지
type OptoFileThumnImg4CartVotOptoDtlsInfoInqReply struct {
	ImgResolCd              string                                                `json:"img_resolu_code"`         //이미지해상도코드
	ImgPatCnt               int64                                                 `json:"img_partial_count"`       //이미지분할수
	OptoFileThumnImgPatList []OptoFileThumnImgPatList4CartVotOptoDtlsInfoInqReply `json:"optiop_img_partial_list"` //선택지파일썸네일이미지분할목록
}

// 카르텔투표선택지정보회신 : 선택지소셜정보목록
type OptoSocInfoList4CartVotOptoDtlsInfoInqReply struct {
	SrtSeq    int64  `json:"sort_seqen"`        //정렬순서
	SysImgUrl string `json:"system_img_url"`    //시스템이미지url
	SysImgNo  string `json:"system_img_number"` //시스템이미지번호
	SysImgNm  string `json:"system_img_name"`   //시스템이미지명
	LnkUrl    string `json:"lnk_url"`           //링크URL
}

// MmbCartVotOptoChoRegReq : VTG-03-005 회원 카르텔 투표 선택지 선택 등록
type MmbCartVotOptoChoRegReq struct {
	MmbNo              string               `json:"member_number" binding:"required"`                     //회원번호
	CartNo             string               `json:"cartl_number" binding:"required"`                      //카르텔번호
	CartVotBrdNo       string               `json:"cartl_vote_board_number" binding:"required"`           //카르텔투표게시판번호
	CartVotNo          string               `json:"cartl_vote_number" binding:"required"`                 //카르텔투표번호
	RqsrVotOptoChoList []RqsrVotOptoChoList `json:"requester_vote_optiop_choice_list" binding:"required"` //회원투표선택지번호선택목록
}
type MmbCartVotOptoChoRegReply struct {
}
type RqsrVotOptoChoList struct {
	OptoNo string `json:"optiop_number" binding:"required"` //선택지번호
}

// CartVotComentRegReq : VTG-03-006 카르텔 투표 댓글 등록
type CartVotComentRegReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
	UprComentNo  string `json:"upper_comment_number" binding:"omitempty"`   //상위댓글번호
	Coment       string `json:"comment" binding:"required"`                 //댓글
	ComentImgUrl string `json:"comment_img_url" binding:"omitempty"`        //댓글이미지URL
}
type CartVotComentRegReply struct {
	ComentNo string `json:"comment_number"` //댓글번호
}

// CartVotComentChgReq : VTG-03-007 카르텔 투표 댓글 수정
type CartVotComentChgReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
	ComentNo     string `json:"comment_number" binding:"required"`          //댓글번호
	Coment       string `json:"comment" binding:"required"`                 //댓글
	ComentImgUrl string `json:"comment_img_url" binding:"omitempty"`        //댓글이미지URL
}
type CartVotComentChgReply struct {
}

// CartVotComentDelReq : VTG-03-008 카르텔 투표 댓글 삭제
type CartVotComentDelReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
	ComentNo     string `json:"comment_number" binding:"required"`          //댓글번호
}
type CartVotComentDelReply struct {
}

// CartVotComentDclReq : VTG-03-009 카르텔 투표 댓글 신고
type CartVotComentDclReq struct {
	MmbNo          string `json:"member_number" binding:"required"`                   //회원번호
	CartNo         string `json:"cartl_number" binding:"required"`                    //카르텔번호
	CartVotBrdNo   string `json:"cartl_vote_board_number" binding:"required"`         //카르텔투표게시판번호
	CartVotNo      string `json:"cartl_vote_number" binding:"required"`               //카르텔투표번호
	ComentNo       string `json:"comment_number" binding:"required"`                  //댓글번호
	ComentDclRsnCd string `json:"comment_declaration_reason_code" binding:"required"` //댓글신고사유코드
}
type CartVotComentDclReply struct {
}

// CartVotMmbListSrtMenuInqReq : VTG-03-010 카르텔 투표 회원 목록 정렬 메뉴 조회
type CartVotMmbListSrtMenuInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotMmbListSrtMenuInqReply struct {
	SrtMenuList []SrtMenuList `json:"sort_menu_list"` //정렬메뉴목록
}
type SrtMenuList struct {
	SrtCd  string `json:"sort_code"`        //정렬코드
	SrtIdx int64  `json:"sort_indexnumber"` //정렬순번
	MenuNm string `json:"menu_name"`        //메뉴명
}

// CartVotComentListInqReq : VTG-03-012 카르텔 투표 댓글 목록 조회
type CartVotComentListInqReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
	PageNo       int64  `json:"page_number" binding:"required"`             //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`              //페이지당출력레코드수
}
type CartVotComentListInqReply struct {
	ComentList []ComentList `json:"comment_list"` //댓글목록
}

// CartVotComentInfoInqReq : VTG-03-013	카르텔 투표 댓글 정보 조회
type CartVotComentInfoInqReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
	ComentNo     string `json:"comment_number" binding:"required"`          //댓글번호
}
type CartVotComentInfoInqReply = ComentList
