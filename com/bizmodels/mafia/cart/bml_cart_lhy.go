package cart

import (
	bmlcommon "bcapi/com/bizmodels/common"
	"database/sql"
	"time"
)

// CartUndbosTgtrInqReq : 카르텔언더보스대상자조회 요청
type CartUndbosTgtrInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int    `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int    `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// CurUndbosList : 현재언더보스목록
type CurUndbosList struct {
	UndbosMmbNo            string `json:"undrbos_member_number" gorm:"column:undbos_mmb_no"`                         //언더보스회원번호
	UndbosProfNftCrdImgUrl string `json:"undrbos_profle_nft_card_img_url" gorm:"column:undbos_prof_nft_crd_img_url"` //언더보스프로필NFT카드이미지URL
	UndbosNick             string `json:"undrbos_nickname" gorm:"column:undbos_nick"`                                //언더보스닉네임
}

// UndbosTgtrList : 언더보스대상자목록
type UndbosTgtrList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                         //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:prof_nft_crd_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                                //닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`      //카르텔회원등급명
}

// CartUndbosTgtrInqReply : 카르텔언더보스대상자조회 회신
type CartUndbosTgtrInqReply struct {
	CurUndbosList  []CurUndbosList  `json:"current_undrbos_list"`  //현재언더보스정보
	UndbosTgtrList []UndbosTgtrList `json:"undrbos_targeter_list"` //언더보스대상자목록
}

// CartOprTgtrInqReq : 카르텔운영대상자조회 요청
type CartOprTgtrInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int    `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int    `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// CurAdminList : 현재운영자목록
type CurAdminList struct {
	AdminMmbNo            string `json:"admin_member_number" gorm:"column:admin_mmb_no"`                         //운영자회원번호
	AdminProfNftCrdImgUrl string `json:"admin_profle_nft_card_img_url" gorm:"column:admin_prof_nft_crd_img_url"` //운영자프로필NFT카드이미지URL
	AdminNick             string `json:"admin_nickname" gorm:"column:admin_nick"`                                //운영자닉네임
}

// OprTgtrList : 운영대상자목록
type OprTgtrList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                         //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:prof_nft_crd_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                                //닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`      //카르텔회원등급명
}

// CartOprTgtrInqReply : 카르텔운영대상자조회 회신
type CartOprTgtrInqReply struct {
	CurAdminList       []CurAdminList         `json:"current_admin_list"`      //현재운영자목록
	OprTgtrList        []OprTgtrList          `json:"operating_targeter_list"` //운영대상자목록
	bmlcommon.PageInfo                        //페이지정보
	CartMmbGrdChgInfo  CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartUndbosRegReq : 카르텔언더보스등록 요청
type CartUndbosRegReq struct {
	MmbNo       string `json:"member_number" binding:"required"`         //회원번호
	CartNo      string `json:"cartl_number" binding:"required"`          //카르텔번호
	UndbosMmbNo string `json:"undrbos_member_number" binding:"required"` //언더보스회원번호
}

// CartAdminRegReq : 카르텔운영자등록요청
type CartAdminRegReq struct {
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	AdminMmbNo string `json:"admin_member_number" binding:"required"` //운영자회원번호
}

// CartAdminRegReply : 카르텔운영자등록회신
type CartAdminRegReply struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// MmbCartAuthInfo : 회원카르텔권한정보
type MmbCartAuthInfo struct {
	CartRegId        string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`          //카르텔등록ID
	CartMmbGrdCd     string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"`        //카르텔회원등급코드
	UndbosAppottStCd string `json:"undrbos_appoitm_state_code" gorm:"column:undbos_appott_st_cd"` //언더보스임명상태코드
	AllAuthYn        string `json:"all_authority_fg" gorm:"column:all_auth_yn"`                   //전체권한여부
	UndbosMgntYn     string `json:"undrbos_mangement_fg" gorm:"column:undbos_mgnt_yn"`            //언더보스관리여부
	MmbMgntYn        string `json:"member_mangement_fg" gorm:"column:mmb_mgnt_yn"`                //회원관리여부
	NotiMttrRegYn    string `json:"notice_mttrs_reg_fg" gorm:"column:noti_mttr_reg_yn"`           //공지사항등록여부
	BrdCreYn         string `json:"board_creation_fg" gorm:"column:brd_cre_yn"`                   //게시판생성여부
}

// CartAdminAuthInfo : 카르텔운영자권한정보
type CartAdminAuthInfo struct {
	CartRegId         string `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                              //카르텔등록ID
	CartMmbDvCd       string `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`                  //카르텔회원구분코드
	AdminAppottStCd   string `json:"admin_appoitm_state_code" gorm:"column:admin_appott_st_cd"`           //운영자임명상태코드
	CartAllAuthYn     string `json:"cartl_all_authority_fg" gorm:"column:cart_all_auth_yn"`               //카르텔전체권한여부
	CartAdminMgntYn   string `json:"cartl_admin_mangement_fg" gorm:"column:cart_admin_mgnt_yn"`           //카르텔운영자관리여부
	CartMmbMgntYn     string `json:"cartl_member_mangement_fg" gorm:"column:cart_mmb_mgnt_yn"`            //카르텔회원관리여부
	CartNotiMttrRegYn string `json:"cartl_notice_mttrs_reg_fg" gorm:"column:cart_noti_mttr_reg_yn"`       //카르텔공지사항등록여부
	CartBrdCreYn      string `json:"cartl_board_creation_fg" gorm:"column:cart_brd_cre_yn"`               //카르텔게시판생성여부
	CartMmbGrdMgntYn  string `json:"cartl_member_grade_mangement_fg" gorm:"column:cart_mmb_grd_mgnt_yn"`  //카르텔회원등급관리여부
	CartSscrpBrdCreYn string `json:"cartl_subscrp_board_creation_fg" gorm:"column:cart_sscrp_brd_cre_yn"` // 카르텔구독게시판생성여부
}

// CartBosInfo : 카르텔 보스 정보
type CartBosInfo struct {
	MmbRegId string `json:"member_reg_id" gorm:"column:mmb_reg_id"` //회원등록ID
}

// CartUndbosDisslReq : 카르텔언더보스해임 요청
type CartUndbosDisslReq struct {
	MmbNo       string `json:"member_number" binding:"required"`         //회원번호
	CartNo      string `json:"cartl_number" binding:"required"`          //카르텔번호
	UndbosMmbNo string `json:"undrbos_member_number" binding:"required"` //언더보스회원번호
}

// CartAdminDisslReq : 카르텔운영자해임요청
type CartAdminDisslReq struct {
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	AdminMmbNo string `json:"admin_member_number" binding:"required"` //운영자회원번호
}

// CartAdminDisslReply : 카르텔운영자해임회신
type CartAdminDisslReply struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// CartUndbosAuthPlcyInqReq : 카르텔언더보스권한정책조회 요청
type CartUndbosAuthPlcyInqReq struct {
	MmbNo       string `json:"member_number" binding:"required"`         //회원번호
	CartNo      string `json:"cartl_number" binding:"required"`          //카르텔번호
	UndbosMmbNo string `json:"undrbos_member_number" binding:"required"` //언더보스회원번호
}

// CartAdminAuthPlcyInqReq : 카르텔언더보스권한정책조회 요청
type CartAdminAuthPlcyInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	AdminMmbNo string `json:"admin_member_number" binding:"required"` //운영자회원번호
}

// BrdDelAuthList : 게시판삭제권한목록
type BrdDelAuthList struct {
	BrdNo string `json:"board_number"` //게시판번호
	BrdNm string `json:"board_name"`   //게시판명
	DelYn string `json:"delete_fg"`    //삭제여부
}

// CartUndbosAuthPlcyInqReply : 카르텔언더보스권한정책조회 회신
type CartUndbosAuthPlcyInqReply struct {
	AllAuthYn      string         `json:"all_authority_fg"`            //전체권한여부
	UndbosMgntYn   string         `json:"undrbos_mangement_fg"`        //언더보스관리여부
	MmbMgntYn      string         `json:"member_mangement_fg"`         //회원관리여부
	NotiMttrRegYn  string         `json:"notice_mttrs_reg_fg"`         //공지사항등록여부
	BrdCreYn       string         `json:"board_creation_fg"`           //게시판생성여부
	BrdDelAuthList BrdDelAuthList `json:"board_delete_authority_list"` //게시판삭제권한목록
}

// CartAdminAuthPlcyInqReply : 카르텔운영자권한정책조회 회신
type CartAdminAuthPlcyInqReply struct {
	CartAllAuthYn     string                 `json:"cartl_all_authority_fg" gorm:"column:cart_all_auth_yn"`               //카르텔전체권한여부
	CartAdminMgntYn   string                 `json:"cartl_admin_mangement_fg" gorm:"column:cart_admin_mgnt_yn"`           //카르텔운영자관리여부
	CartMmbMgntYn     string                 `json:"cartl_member_mangement_fg" gorm:"column:cart_mmb_mgnt_yn"`            //카르텔회원관리여부
	CartNotiMttrRegYn string                 `json:"cartl_notice_mttrs_reg_fg" gorm:"column:cart_noti_mttr_reg_yn"`       //카르텔공지사항등록여부
	CartBrdCreYn      string                 `json:"cartl_board_creation_fg" gorm:"column:cart_brd_cre_yn"`               //카르텔게시판생성여부
	CartMmbGrdMgntYn  string                 `json:"cartl_member_grade_mangement_fg" gorm:"column:cart_mmb_grd_mgnt_yn"`  //카르텔회원등급관리여부
	CartSscrpBrdCreYn string                 `json:"cartl_subscrp_board_creation_fg" gorm:"column:cart_sscrp_brd_cre_yn"` // 카르텔구독게시판생성여부
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"`                                         //카르텔회원등급변경정보
}

// BrdDelAuthChgList : 게시판삭제권한수정목록
type BrdDelAuthChgList struct {
	BrdNo string `json:"board_number"` //게시판번호
	DelYn string `json:"delete_fg"`    //삭제여부
}

// CartUndbosAuthSaveReq : 카르텔언더보스권한저장 요청
type CartUndbosAuthSaveReq struct {
	MmbNo         string `json:"member_number" binding:"required"`         //회원번호
	CartNo        string `json:"cartl_number" binding:"required"`          //카르텔번호
	UndbosMmbNo   string `json:"undrbos_member_number" binding:"required"` //언더보스회원번호
	AllAuthYn     string `json:"all_authority_fg" binding:"required"`      //전체권한여부
	UndbosMgntYn  string `json:"undrbos_mangement_fg" binding:"required"`  //언더보스관리여부
	MmbMgntYn     string `json:"member_mangement_fg" binding:"required"`   //회원관리여부
	NotiMttrRegYn string `json:"notice_mttrs_reg_fg" binding:"required"`   //공지사항등록여부
	BrdCreYn      string `json:"board_creation_fg" binding:"required"`     //게시판생성여부
}

// CartAdminAuthSaveReq : 카르텔운영자권한저장 요청
type CartAdminAuthSaveReq struct {
	MmbNo             string `json:"member_number" binding:"required"`                   //회원번호
	CartNo            string `json:"cartl_number" binding:"required"`                    //카르텔번호
	AdminMmbNo        string `json:"admin_member_number" binding:"required"`             //운영자스회원번호
	CartAllAuthYn     string `json:"cartl_all_authority_fg" binding:"required"`          //카르텔전체권한여부
	CartAdminMgntYn   string `json:"cartl_admin_mangement_fg" binding:"required"`        //카르텔운영자관리여부
	CartMmbMgntYn     string `json:"cartl_member_mangement_fg" binding:"required"`       //카르텔회원관리여부
	CartNotiMttrRegYn string `json:"cartl_notice_mttrs_reg_fg" binding:"required"`       //카르텔공지사항등록여부
	CartBrdCreYn      string `json:"cartl_board_creation_fg" binding:"required"`         //카르텔게시판생성여부
	CartMmbGrdMgntYn  string `json:"cartl_member_grade_mangement_fg" binding:"required"` //카르텔회원등급관리여부
	CartSscrpBrdCreYn string `json:"cartl_subscrp_board_creation_fg" binding:"required"` //카르텔구독게시판생성여부
}

// CartAdminAuthSaveReply : 카르텔운영자권한저장 회신
type CartAdminAuthSaveReply struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// PostVotReq : 게시물투표 요청
type PostVotReq struct {
	MmbNo       string   `json:"member_number" binding:"required"`    //회원번호
	CartNo      string   `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNo       string   `json:"board_number" binding:"required"`     //게시판번호
	BltnNo      string   `json:"bulletin_number" binding:"required"`  //게시번호
	PostVotNo   string   `json:"post_vote_number" binding:"required"` //게시물투표번호
	VotItemList []string `json:"vote_item_list" binding:"required"`   //투표항목목록
}

type VotItemList struct {
	VotItemNo string `json:"vote_item_number" binding:"required"` //투표항목번호
}

// PostVotAuthInfo : 게시물투표권한정보
type PostVotAuthInfo struct {
	MmbRegId     string `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`         //회원등록ID
	CartRegId    string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`         //카르텔등록ID
	VotItemRegId string `json:"vote_item_reg_id" gorm:"primary_key; column:vot_item_reg_id"` //투표항목등록ID
	PostVotRegId string `json:"post_vote_reg_id" gorm:"column:post_vot_reg_id"`              //게시물투표등록ID
}

// PostVotInfo : 게시물투표정보
type PostVotInfo struct {
	MmbRegId     string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`         //회원등록ID
	CartRegId    string       `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`         //카르텔등록ID
	VotItemRegId string       `json:"vote_item_reg_id" gorm:"primary_key; column:vot_item_reg_id"` //투표항목등록ID
	PostVotRegId string       `json:"post_vote_reg_id" gorm:"column:post_vot_reg_id"`              //게시물투표등록ID
	VotItemNo    string       `json:"vote_item_number" gorm:"column:vot_item_no"`                  //투표항목번호
	ItemNm       string       `json:"item_name" gorm:"column:item_nm"`                             //항목명
	SrtSeq       int64        `json:"sort_seqen" gorm:"column:srt_seq"`                            //정렬순서
	VotCnt       int64        `json:"vote_count" gorm:"column:vot_cnt"`                            //투표수
	Regdt        time.Time    `json:"registdate" gorm:"column:regdt"`                              //등록일
	Moddt        sql.NullTime `json:"moddate" gorm:"column:moddt"`                                 //수정일
}

//// Req : 요청
//type Req struct {
//
//}
//
//// Reply : 회신
//type Reply struct {
//
//}
