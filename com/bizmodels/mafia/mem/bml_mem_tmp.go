// 소셜 인증 개발 완료 후 삭제할 파일
package mem

import (
	bmlcommon "bcapi/com/bizmodels/mafia/common"
	"database/sql"
	"time"
)

// SocCertFakeReq MEM-02-001 소셜 인증 요청
type SocCertFakeReq struct {
	SocialUserEmail string `json:"social_user_eml"`
	SocialPrvd      string `json:"social_prvd"`
}

// NonStopLoginReq
type NonStopLoginReq struct {
	CntnDvCd string `json:"conn_div_code" binding:"omitempty"`     // 접속구분코드
	Udid     string `json:"uniq_device_id" binding:"omitempty"`    // UDID
	MbleOsCd string `json:"mobile_opsys_code" binding:"omitempty"` // 모바일OS코드
	OsVer    string `json:"opsys_version" binding:"omitempty"`     // OS버전
	PushId   string `json:"push_id" binding:"omitempty"`           // PUSHID
	AppVer   string `json:"app_version" binding:"omitempty"`       // 앱버전
	CntnIp   string `json:"conn_ip" binding:"omitempty"`           // 접속IP

	MmbRegID        string `json:"mmb_reg_id"`    // 회원등록아이디
	MmbNo           string `json:"member_number"` //회원번호
	SocialUserEmail string `json:"social_user_eml"`
	SocialPrvd      string `json:"social_prvd"`
}

// LgnSocCertFakeReq MEM-05-001 로그인 소셜 인증 요청
type LgnSocCertFakeReq struct {
	LgnMmbRegID     string `json:"login_mmb_reg_id"`    // 회원등록아이디
	LgnMmbNo        string `json:"login_member_number"` //회원번호
	SocialUserEmail string `json:"social_user_eml"`
	SocialPrvd      string `json:"social_prvd"`
}

type CheckTokenReq struct {
	Token string `json:"token"`
}

type CheckTokenReply struct {
	WebAppTokenInfo bmlcommon.WebAppTokenInfo
	RedisTokenInfo  bmlcommon.RedisTokenInfo
}

type ChangeSessionExpireTimeReq struct {
	AppExpireTimeHours        string `json:"app_expire_time_hours"`
	WebExpireTimeHours        string `json:"web_expire_time_hours"`
	MblExpireTimeHours        string `json:"mobile_expire_time_hours"`
	ExpireTimeDurationOfToken string `json:"expire_time_duration_token"`
}
type ChangeSessionExpireTimeReply struct {
	AppExpireTimeHours        string `json:"app_expire_time_hours"`
	WebExpireTimeHours        string `json:"web_expire_time_hours"`
	MblExpireTimeHours        string `json:"mobile_expire_time_hours"`
	ExpireTimeDurationOfToken string `json:"expire_time_duration_token"`
}

// JoinForceToTheMafiaOfficialReq 마피아 카르텔 미가입자 강제가입
type JoinForceToTheMafiaOfficialReq struct{}
type JoinForceToTheMafiaOfficialReply struct {
	MmbInfoForDel
}

// DelMbrInfoReq 회원 hard 삭제
type DelMbrInfoReq struct {
	MmbRegID        string `json:"mmb_reg_id"`      // 회원등록아이디
	SocialUserEmail string `json:"social_user_eml"` // 회원이메일
	SocialPrvd      string `json:"social_prvd"`     // 소셜공급자명
}
type DelMbrInfoReply struct {
	MmbRegID        string `json:"mmb_reg_id"`      // 회원등록아이디
	SocialUserEmail string `json:"social_user_eml"` // 회원이메일
	SocialPrvd      string `json:"social_prvd"`     // 소셜공급자명
}

type RevokeAppleReq struct {
	MmbRegID     string `json:"mmb_reg_id" binding:"omitempty"`               // 회원등록아이디
	MmbNo        string `json:"member_number" binding:"omitempty"`            //회원번호
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	SocCertCd    string `json:"social_certfc_code" binding:"required"`        //소셜인증코드
}

type MmbInfoForDel struct {
	MmbRegId     string `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`     //회원등록ID
	MmbStCd      string `json:"member_state_code" gorm:"column:mmb_st_cd"`               //회원상태코드
	Eml          string `json:"email" gorm:"column:eml"`                                 //이메일
	MmbSocCertCd string `json:"member_social_certfc_code" gorm:"column:mmb_soc_cert_cd"` //회원소셜인증코드
	SocGearKy    string `json:"social_prtl_key" gorm:"column:soc_gear_ky"`               //소셜연동키
	Udid         string `json:"uniq_device_id" gorm:"primary_key; column:udid"`          //UDID
}

type MmbCleanReply struct {
	Soc           []string
	NtryCart      []string
	CartsNo       []string
	CartPostsNo   []string
	CartPostDelNo []string
	PostComentsNo []string
	Sympty        []SymptyInfo
}

type SymptyInfo struct {
	CartPostRegId string
	MmbRegId      string
	SymptyIconCd  string
}

type PanicReq struct {
	MmbNo     string `json:"member_number" binding:"omitempty"` //회원번호
	PanicBool bool   `json:"panic_bool" binding:"required"`     //panic 여부
}

type TestHttpStatusReq struct {
	HttpStatusCode string `json:"http_status_code" binding:"required"` //회원번호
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
	MiMmbRegId  string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`              //회원등록ID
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
	MiMmbRegId      string       `json:"member_reg_id" gorm:"column:mmb_reg_id"`                  //회원등록ID
}

// CartPost : 카르텔게시물
type CartPost struct {
	CartPostRegId     string         `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` //카르텔게시물등록ID
	CartBrdRegId      string         `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	PrtsCartPostRegId string         `json:"parents_cartl_post_reg_id" gorm:"column:prts_cart_post_reg_id"` //부모카르텔게시물등록ID
	PostLvl           int64          `json:"post_level" gorm:"column:post_lvl"`                             //게시물레벨
	MmbRegId          string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                        //회원등록ID
	BltnNo            string         `json:"bulletin_number" gorm:"column:bltn_no"`                         //게시번호
	Title             string         `json:"title" gorm:"column:title"`                                     //제목
	Ctt               string         `json:"contents" gorm:"column:ctt"`                                    //내용
	PostStCd          string         `json:"post_state_code" gorm:"column:post_st_cd"`                      //게시물상태코드
	FileApndYn        string         `json:"file_appendix_fg" gorm:"column:file_apnd_yn"`                   //파일첨부여부
	VotYn             string         `json:"vote_fg" gorm:"column:vot_yn"`                                  //투표여부
	FileTotCnt        int64          `json:"file_tot_count" gorm:"column:file_tot_cnt"`                     //파일총수
	ComentTotCnt      int64          `json:"comment_tot_count" gorm:"column:coment_tot_cnt"`                //댓글총수
	ComentWrtgYn      string         `json:"comment_writing_fg" gorm:"column:coment_wrtg_yn"`               //댓글작성여부
	SscrpPostInqYn    string         `json:"subscrp_post_inquiry_fg" gorm:"column:sscrp_post_inq_yn"`       //구독게시물조회여부
	SscrpComentInqYn  string         `json:"subscrp_comment_inquiry_fg" gorm:"column:sscrp_coment_inq_yn"`  //구독댓글조회여부
	Regdt             time.Time      `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr              string         `json:"regusr" gorm:"column:regr"`                                     //등록자
	Moddt             sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                   //수정일
	Modifr            sql.NullString `json:"modusr" gorm:"column:modifr"`                                   //수정자
	MiMmbRegId        string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                        //회원등록ID
}

type PostNComent struct {
	ComentRegId     string       `json:"comment_reg_id" gorm:"primary_key; column:coment_reg_id"` //댓글등록ID
	ComentNo        string       `json:"comment_number" gorm:"primary_key; column:coment_no"`     //댓글번호
	PrtsComentRegId string       `json:"parents_comment_reg_id" gorm:"column:prts_coment_reg_id"` //상위댓글등록ID
	CartPostRegId   string       `json:"cartl_post_reg_id" gorm:"column:cart_post_reg_id"`        //카르텔게시물등록ID
	ComentLvl       int          `json:"comment_level" gorm:"column:coment_lvl"`                  //댓글레벨
	CMmbRegId       string       `json:"member_reg_id" gorm:"column:mmb_reg_id"`                  //회원등록ID
	Coment          string       `json:"comment" gorm:"column:coment"`                            //댓글
	ComentImgUrl    string       `json:"comment_img_url" gorm:"column:coment_img_url"`            //댓글이미지URL
	DelYn           string       `json:"delete_fg" gorm:"column:del_yn"`                          //삭제여부
	CRegdt          time.Time    `json:"registdate" gorm:"column:regdt"`                          //등록일
	CModdt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                             //수정일

	//CartPostRegId     string         `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` //카르텔게시물등록ID
	CartBrdRegId      string         `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	PrtsCartPostRegId string         `json:"parents_cartl_post_reg_id" gorm:"column:prts_cart_post_reg_id"` //부모카르텔게시물등록ID
	PostLvl           int64          `json:"post_level" gorm:"column:post_lvl"`                             //게시물레벨
	PMmbRegId         string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                        //회원등록ID
	BltnNo            string         `json:"bulletin_number" gorm:"column:bltn_no"`                         //게시번호
	Title             string         `json:"title" gorm:"column:title"`                                     //제목
	Ctt               string         `json:"contents" gorm:"column:ctt"`                                    //내용
	PostStCd          string         `json:"post_state_code" gorm:"column:post_st_cd"`                      //게시물상태코드
	FileApndYn        string         `json:"file_appendix_fg" gorm:"column:file_apnd_yn"`                   //파일첨부여부
	VotYn             string         `json:"vote_fg" gorm:"column:vot_yn"`                                  //투표여부
	FileTotCnt        int64          `json:"file_tot_count" gorm:"column:file_tot_cnt"`                     //파일총수
	ComentTotCnt      int64          `json:"comment_tot_count" gorm:"column:coment_tot_cnt"`                //댓글총수
	ComentWrtgYn      string         `json:"comment_writing_fg" gorm:"column:coment_wrtg_yn"`               //댓글작성여부
	SscrpPostInqYn    string         `json:"subscrp_post_inquiry_fg" gorm:"column:sscrp_post_inq_yn"`       //구독게시물조회여부
	SscrpComentInqYn  string         `json:"subscrp_comment_inquiry_fg" gorm:"column:sscrp_coment_inq_yn"`  //구독댓글조회여부
	PRegdt            time.Time      `json:"registdate" gorm:"column:regdt"`                                //등록일
	PRegr             string         `json:"regusr" gorm:"column:regr"`                                     //등록자
	PModdt            sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                   //수정일
	PModifr           sql.NullString `json:"modusr" gorm:"column:modifr"`                                   //수정자
}

type PostSymptyMmbInfo struct {
	CartPostRegId string    `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` //카르텔게시물등록ID
	MmbRegId      string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`           //회원등록ID
	SymptyIconCd  string    `json:"sympaty_icon_code" gorm:"column:sympty_icon_cd"`                //공감아이콘코드
	Regdt         time.Time `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr          string    `json:"regusr" gorm:"column:regr"`                                     //등록자
	MmbStCd       string    `json:"member_state_code" gorm:"column:mmb_st_cd"`                     //회원상태코드
	MmbNo         string    `json:"member_number" gorm:"column:mmb_no"`                            //회원번호
	Nick          string    `json:"nickname" gorm:"column:nick"`                                   //닉네임
}
