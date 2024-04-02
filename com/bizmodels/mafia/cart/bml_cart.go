package cart

import (
	"bcapi/lib/utility/page"
	"net/http"
	"strconv"
	"time"
)

// ApvWatgMmbListReq : 승인대기회원목록요청
type ApvWatgMmbListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     // 검색어
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

// 승인대기회원목록회신 : 승인대기카르텔회원목록
type ApvWatgCartMmbList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                    // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"`  // 프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                           // 닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"` // 카르텔회원등급명
}

// ApvWatgMmbListReply : 승인대기회원목록회신
type ApvWatgMmbListReply struct {
	TotMmbCnt          int64                `json:"tot_member_count"`                   // 총회원수
	ApvWatgCartMmbList []ApvWatgCartMmbList `json:"approval_waiting_cartl_member_list"` // 승인대기카르텔회원목록
}

// 승인대기회원목록회신V110 : 승인대기카르텔회원목록V110
type ApvWatgCartMmbListV110 struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                   // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` // 프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          // 닉네임
}

// ApvWatgMmbListReplyV110 : 승인대기회원목록회신
type ApvWatgMmbListReplyV110 struct {
	TotMmbCnt              int64                    `json:"tot_member_count"`                   // 총회원수
	ApvWatgCartMmbListV110 []ApvWatgCartMmbListV110 `json:"approval_waiting_cartl_member_list"` // 승인대기카르텔회원목록
	CartMmbGrdChgInfo      CartMmbGrdInfoInqReply   `json:"cartl_member_grade_chg_info"`        // 카르텔회원등급변경정보
}

// CartMmbListReq : 카르텔회원목록요청
type CartMmbListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     // 검색어
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

// 카르텔회원목록회신 - 카르텔활동회원목록
type CartActMmbList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                    // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"`  // 프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                           // 닉네임
	CartMmbGrdCd     string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` // 카르텔회원등급코드
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:com_cd_nm"`       // 카르텔회원등급명
}

// CartMmbListReply : 카르텔회원목록회신
type CartMmbListReply struct {
	TotMmbCnt      int64            `json:"tot_member_count"`  // 총회원수
	CartActMmbList []CartActMmbList `json:"cartl_member_list"` // 카르텔활동회원목록
}

// 카르텔회원목록회신V110 - 카르텔활동회원목록V110
type CartActMmbListV110 struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                    // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"`  // 프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                           // 닉네임
	CartMmbDvCd      string `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`    // 카르텔회원구분코드
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"` // 카르텔회원등급명
}

// CartMmbListReplyV110 : 카르텔회원목록회신V110
type CartMmbListReplyV110 struct {
	TotMmbCnt          int64                  `json:"tot_member_count"`            // 총회원수
	CartActMmbListV110 []CartActMmbListV110   `json:"cartl_member_list"`           // 카르텔활동회원목록
	CartMmbGrdChgInfo  CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// MmbApvInfoReq : 카르텔회원승인정보요청
type MmbApvInfoReq struct {
	MmbNo    string `json:"member_number" binding:"required"`          // 회원번호
	CartNo   string `json:"cartl_number" binding:"required"`           // 카르텔번호
	ApvMmbNo string `json:"approval_member_number" binding:"required"` // 승인회원번호
}

// MmbApvInfoReply : 카르텔회원승인정보회신
type MmbApvInfoReply struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// CartLevelInfo : 카르텔레벨정보
type CartLevelInfo struct {
	CartLvlCode string // 카르텔레벨코드
	MinVal      int64  // 최소값
	MaxVal      int64  // 최대값
}

// MmbApvDelInfoReq : 카르텔회원승인삭제정보요청
type MmbApvDelInfoReq struct {
	MmbNo    string `json:"member_number" binding:"required"`          // 회원번호
	CartNo   string `json:"cartl_number" binding:"required"`           // 카르텔번호
	ApvMmbNo string `json:"approval_member_number" binding:"required"` // 승인회원번호
}

// MmbApvDelInfoReply : 카르텔회원승인삭제정보회신
type MmbApvDelInfoReply struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// MmbStopInfoReq : 카르텔회원정지정보요청
type MmbStopInfoReq struct {
	MmbNo         string `json:"member_number" binding:"required"`        // 회원번호
	CartNo        string `json:"cartl_number" binding:"required"`         // 카르텔번호
	StopMmbNo     string `json:"stop_member_number" binding:"required"`   // 정지회원번호
	CartStopTrmCd string `json:"cartl_stop_term_code" binding:"required"` // 카르텔정지기간코드
}

// MmbStopInfoReply : 카르텔회원정지정보회신
type MmbStopInfoReply struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// MmbCmplsWtddtInfoReq : 회원강제탈퇴정보요청
type MmbCmplsWtddtInfoReq struct {
	MmbNo      string `json:"member_number" binding:"required"`         // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`          // 카르텔번호
	WtddtMmbNo string `json:"withddt_member_number" binding:"required"` // 탈퇴회원번호
}

// MmbCmplsWtddtInfoReply : 회원강제탈퇴정보회신
type MmbCmplsWtddtInfoReply struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// CartStopMmbListReq : 카르텔정지회원목록요청
type CartStopMmbListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     // 검색어
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

// 카르텔정지회원목록회신 - 카르텔정지회원목록
type CartStopMmbList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                    // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"`  // 프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                           // 닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"` // 카르텔회원등급명
	StopEnddtCnt     int64  `json:"stop_enddate_count" gorm:"column:d_day"`                // 정지종료일수
}

// CartStopMmbListReply : 카르텔정지회원목록회신
type CartStopMmbListReply struct {
	TotMmbCnt         int64                  `json:"tot_member_count"`            // 총회원수
	CartStopMmbList   []CartStopMmbList      `json:"cartl_stop_member_list"`      // 카르텔회원목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// CartMmbStopRlsReq : 카르텔회원정지해제요청
type CartMmbStopRlsReq struct {
	MmbNo    string `json:"member_number" binding:"required"`         // 회원번호
	CartNo   string `json:"cartl_number" binding:"required"`          // 카르텔번호
	RlsMmbNo string `json:"release_member_number" binding:"required"` // 해제회원번호
}

// CartMmbStopRlsReply : 카르텔회원정지해제회신
type CartMmbStopRlsReply struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// CartWtddtInfoReq : 카르텔탈퇴정보요청
type CartWtddtInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}

// CartWtddtMmbGrdCd : 카르텔탈퇴회원등급코드
type CartWtddtMmbGrdCd struct {
	CartRegId         string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`          // 카르텔등록ID
	CartNtryStCd      string `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`         // 카르텔가입상태코드
	CartMmbGrdCd      string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"`        // 카르텔회원등급코드
	UndbosAppottStCd  string `json:"undrbos_appoitm_state_code" gorm:"column:undbos_appott_st_cd"` // 언더보스임명상태코드
	UndbosNftCrdRegId string `json:"undrbos_nft_card_reg_id" gorm:"column:undbos_nft_crd_reg_id"`  // 언더보스NFT카드등록ID
}

// CartWtddtMmbInfo : 카르텔탈퇴회원정보
type CartWtddtMmbInfo struct {
	CartRegId       string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`       // 카르텔등록ID
	CartStCd        string `json:"cartl_state_code" gorm:"column:cart_st_cd"`                 // 카르텔상태코드
	CurMmbCnt       int64  `json:"current_member_count" gorm:"column:cur_mmb_cnt"`            // 현재회원수
	CartMmbDvCd     string `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`        // 카르텔회원구분코드
	CartNtryStCd    string `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`      // 카르텔가입상태코드
	AdminAppottStCd string `json:"admin_appoitm_state_code" gorm:"column:admin_appott_st_cd"` // 운영자임명상태코드                        //운영자임명상태코드
}

// CartClseInfoReq : 카르텔폐쇄정보요청
type CartClseInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}

// CartImgDBInfo : 카르텔이미지DB정보 - 카르텔 수정
type CartImgDBInfo struct {
	CartProfImgUrl    string // 카르텔프로필이미지URL
	CartCvrImgUrl     string // 카르텔커버이미지URL
	CartMbleCvrImgUrl string // 카르텔모바일커버이미지URL
}

// CartChgInfoReq : 카르텔수정정보요청
type CartChgInfoReq struct {
	MmbNo             string `json:"member_number" binding:"required"`               // 회원번호
	CartNo            string `json:"cartl_number" binding:"required"`                // 카르텔번호
	CartNm            string `json:"cartl_name" binding:"required"`                  // 카르텔명
	CartDestn         string `json:"cartl_desctn" binding:"required"`                // 카르텔설명
	NtryApvYn         string `json:"entry_approval_fg" binding:"required"`           // 가입승인여부
	CncrnSphrCd       string `json:"concern_sphere_code" binding:"required"`         // 관심분야코드
	CartProfImgUrl    string `json:"cartl_profle_img_url" binding:"omitempty"`       // 카르텔프로필이미지URL
	CartCvrImgUrl     string `json:"cartl_cover_img_url" binding:"omitempty"`        // 카르텔커버이미지URL
	CartMbleCvrImgUrl string `json:"cartl_mobile_cover_img_url" binding:"omitempty"` // 카르텔모바일커버이미지URL
}

// CartNtryApvInfoReq : 카르텔가입승인정보요청
type CartNtryApvInfoReq struct {
	MmbNo     string `json:"member_number" binding:"required"`     // 회원번호
	CartNo    string `json:"cartl_number" binding:"required"`      // 카르텔번호
	NtryApvYn string `json:"entry_approval_fg" binding:"required"` // 가입승인여부
}

// CartNtryApvInfoReply : 카르텔가입승인정보회신
type CartNtryApvInfoReply struct {
	NtryApvChgYn      string `json:"entry_approval_chg_fg"`                   // 가입승인변경여부
	NtryApvChgCnfmMsg string `json:"entry_approval_chg_confirmation_message"` // 가입승인변경확인메시지
}

// CartSettpInfoReq : 카르텔설정정보요청
type CartSettpInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}

// CartSettpInfoReply : 카르텔설정정보회신
type CartSettpInfoReply struct {
	CartImgUrl      string `json:"cartl_img_url" gorm:"column:img_logic_path"`            // 카르텔이미지URL
	CartNm          string `json:"cartl_name" gorm:"column:cart_nm"`                      // 카르텔명
	CartLvlNm       string `json:"cartl_level_name" gorm:"column:com_cd_nm"`              // 카르텔레벨명
	CurMmbCnt       int64  `json:"current_member_count" gorm:"column:cur_mmb_cnt"`        // 현재회원수
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code" gorm:"column:cncrn_sphr_cd"` // 카르텔관심분야코드
	CartDestn       string `json:"cartl_desctn" gorm:"column:cart_destn"`                 // 카르텔설명
	NotiNotcYn      string `json:"notice_note_fg" gorm:"column:noti_notc_yn"`             // 공지글알림여부
	ComentNotcYn    string `json:"comment_note_fg" gorm:"column:coment_notc_yn"`          // 댓글알림여부
	CartMmbGrdCd    string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` // 카르텔회원등급코드
	UndbosMgntYn    string `json:"undrbos_mangement_fg" gorm:"column:undbos_mgnt_yn"`     // 언더보스관리여부
	BrdCreYn        string `json:"board_creation_fg" gorm:"column:brd_cre_yn"`            // 게시판생성여부
	MmbMgntYn       string `json:"member_mangement_fg" gorm:"column:mmb_mgnt_yn"`         // 회원관리여부
}

// 카르텔설정정보회신V110 - 카르텔설정정회신구조체
type CartSettpInfoRepV110 struct {
	CartImgUrl             string `json:"cartl_img_url" gorm:"column:img_logic_path"`                         // 카르텔이미지URL
	CartNm                 string `json:"cartl_name" gorm:"column:cart_nm"`                                   // 카르텔명
	CartLvlNm              string `json:"cartl_level_name" gorm:"column:com_cd_nm"`                           // 카르텔레벨명
	CurMmbCnt              int64  `json:"current_member_count" gorm:"column:cur_mmb_cnt"`                     // 현재회원수
	CartCncrnSphrCd        string `json:"cartl_concern_sphere_code" gorm:"column:cncrn_sphr_cd"`              // 카르텔관심분야코드
	CartDestn              string `json:"cartl_desctn" gorm:"column:cart_destn"`                              // 카르텔설명
	NotiNotcYn             string `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                          // 공지글알림여부
	ComentNotcYn           string `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                       // 댓글알림여부
	CartMmbDvCd            string `json:"cartl_member_div_code"`                                              // 카르텔회원구분코드
	CartMmbGrdNm           string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`              // 카르텔회원등급명
	AdminMgntYn            string `json:"cartl_admin_mangement_fg" gorm:"column:cart_admin_mgnt_yn"`          // 카르텔운영자관리여부
	MmbMgntYn              string `json:"cartl_member_mangement_fg" gorm:"column:cart_mmb_mgnt_yn"`           // 카르텔회원관리여부
	CartNotiMttrRegYn      string `json:"cartl_notice_mttrs_reg_fg" gorm:"column:cart_noti_mttr_reg_yn"`      // 카르텔공지사항등록여부
	BrdCreYn               string `json:"cartl_board_creation_fg" gorm:"column:cart_brd_cre_yn"`              // 카르텔게시판생성여부
	MmbGrdMgntYn           string `json:"cartl_member_grade_mangement_fg" gorm:"column:cart_mmb_grd_mgnt_yn"` // 키르텔회원등급관리여부
	CartMmbGrdInfoInqReply        // 카르텔회원등급변경정보
}

// CartSettpInfoReplyV110 : 카르텔설정정보회신V110
type CartSettpInfoReplyV110 struct {
	CartImgUrl        string                 `json:"cartl_img_url" gorm:"column:img_logic_path"`                         // 카르텔이미지URL
	CartNm            string                 `json:"cartl_name" gorm:"column:cart_nm"`                                   // 카르텔명
	CartLvlNm         string                 `json:"cartl_level_name" gorm:"column:com_cd_nm"`                           // 카르텔레벨명
	CurMmbCnt         int64                  `json:"current_member_count" gorm:"column:cur_mmb_cnt"`                     // 현재회원수
	CartCncrnSphrCd   string                 `json:"cartl_concern_sphere_code" gorm:"column:cncrn_sphr_cd"`              // 카르텔관심분야코드
	CartDestn         string                 `json:"cartl_desctn" gorm:"column:cart_destn"`                              // 카르텔설명
	NotiNotcYn        string                 `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                          // 공지글알림여부
	ComentNotcYn      string                 `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                       // 댓글알림여부
	CartMmbDvCd       string                 `json:"cartl_member_div_code"`                                              // 카르텔회원구분코드
	CartMmbGrdNm      string                 `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"`              // 카르텔회원등급명
	AdminMgntYn       string                 `json:"cartl_admin_mangement_fg" gorm:"column:cart_admin_mgnt_yn"`          // 카르텔운영자관리여부
	MmbMgntYn         string                 `json:"cartl_member_mangement_fg" gorm:"column:cart_mmb_mgnt_yn"`           // 카르텔회원관리여부
	CartNotiMttrRegYn string                 `json:"cartl_notice_mttrs_reg_fg" gorm:"column:cart_noti_mttr_reg_yn"`      // 카르텔공지사항등록여부
	BrdCreYn          string                 `json:"cartl_board_creation_fg" gorm:"column:cart_brd_cre_yn"`              // 카르텔게시판생성여부
	MmbGrdMgntYn      string                 `json:"cartl_member_grade_mangement_fg" gorm:"column:cart_mmb_grd_mgnt_yn"` // 키르텔회원등급관리여부
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"`                                        // 카르텔회원등급변경정보
}

// CartAllMmbSrchInfoReq : 카르텔전체회원검색정보요청
type CartAllMmbSrchInfoReq struct {
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     // 검색어
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

// 카르텔전체회원검색회신 - 카르텔회원목록
type CartMmbList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                   // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` // 프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          // 닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:com_cd_nm"`      // 카르텔회원등급명
}

// CartAllMmbSrchReply : 카르텔전체회원검색회신
type CartAllMmbSrchReply struct {
	CartMmbList       []CartMmbList          `json:"cartl_member_list"`           // 카르텔회원목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// 카르텔전체회원검색회신V110 - 카르텔회원목록V110
type CartMmbListV110 struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                    // 회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"`  // 프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                           // 닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:cart_mmb_grd_nm"` // 카르텔회원등급명
}

// CartAllMmbSrchReplyV110 : 카르텔전체회원검색회신V110
type CartAllMmbSrchReplyV110 struct {
	CartMmbListV110   []CartMmbListV110      `json:"cartl_member_list"`           // 카르텔회원목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// CartNotcInqInfoReq : 카르텔알림조회정보요청
type CartNotcInqInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}

// CartNotcInqInfoReply : 카르텔알림조회정보회신
type CartNotcInqInfoReply struct {
	CartNm       string `json:"cartl_name" gorm:"column:cart_nm"`             // 카르텔명
	NotiNotcYn   string `json:"notice_note_fg" gorm:"column:noti_notc_yn"`    // 공지알림여부
	ComentNotcYn string `json:"comment_note_fg" gorm:"column:coment_notc_yn"` // 댓글알림여부
}

// CartNotcInqInfoReplyV110 : 카르텔알림조회정보회신V110
type CartNotcInqInfoReplyV110 struct {
	CartNm            string                 `json:"cartl_name" gorm:"column:cart_nm"`             // 카르텔명
	NotiNotcYn        string                 `json:"notice_note_fg" gorm:"column:noti_notc_yn"`    // 공지알림여부
	ComentNotcYn      string                 `json:"comment_note_fg" gorm:"column:coment_notc_yn"` // 댓글알림여부
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"`                  // 카르텔회원등급변경정보
}

// 카르텔알림조회정보회신 - 회신 구조체
type CartNotcInqInfoRepV110 struct {
	CartNm                 string `json:"cartl_name" gorm:"column:cart_nm"`             // 카르텔명
	NotiNotcYn             string `json:"notice_note_fg" gorm:"column:noti_notc_yn"`    // 공지알림여부
	ComentNotcYn           string `json:"comment_note_fg" gorm:"column:coment_notc_yn"` // 댓글알림여부
	CartMmbGrdInfoInqReply        // 카르텔회원등급변경정보
}

// CartMmbGrdListReq : 카르텔회원등급목록요청
type CartMmbGrdListReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}

// 카르텔회원등급목록회신 : 카르텔회원등급목록
type CartMmbGrdList struct {
	CartMmbDvCd  string `json:"cartl_member_div_code"`     // 카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number"` // 카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name"`   // 카르텔회원등급명
	UseYn        string `json:"use_fg"`                    // 사용여부
	BaseAuthYn   string `json:"base_authority_fg"`         // 기본권한여부
	NftHoldQnt   int64  `json:"nft_holding_quantity"`      // NFT보유수량
	Scor         int64  `json:"score"`                     // 점수
}

// CartMmbGrdListReply : 카르텔회원등급목록회신
type CartMmbGrdListReply struct {
	CartMmbGrdList    []CartMmbGrdList       `json:"cartl_member_grade_list"`     // 카르텔회원등급목록
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// 카르텔회원등급저장요청정보 : 카르텔회원등급저장목록
type CartMmbGrdSaveList struct {
	CartMmbDvCd  string `json:"cartl_member_div_code" binding:"required"`      // 카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number" binding:"omitempty"` // 카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name" binding:"required"`    // 카르텔회원등급명
	UseYn        string `json:"use_fg" binding:"required"`                     // 사용여부
	BaseAuthYn   string `json:"base_authority_fg" binding:"required"`          // 기본권한여부
	NftHoldQnt   int64  `json:"nft_holding_quantity" binding:"omitempty"`      // NFT보유수량
	Scor         int64  `json:"score" binding:"omitempty"`                     // 점수
}

// CartMmbGrdSaveReqInfo : 카르텔회원등급저장요청정보
type CartMmbGrdSaveReqInfo struct {
	MmbNo              string               `json:"member_number" binding:"required"` // 회원번호
	CartNo             string               `json:"cartl_number" binding:"required"`  // 카르텔번호
	CartMmbGrdSaveList []CartMmbGrdSaveList `json:"cartl_member_grade_save_list"`     // 카르텔회원등급저장목록
}

// CartMmbGrdSaveReplyInfo : 카르텔회원등급저장회신정보
type CartMmbGrdSaveReplyInfo struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// CartMmbGrdDelReqInfo : 카르텔회원등급삭제요청정보
type CartMmbGrdDelReqInfo struct {
	MmbNo        string `json:"member_number" binding:"required"`             // 회원번호
	CartNo       string `json:"cartl_number" binding:"required"`              // 카르텔번호
	CartMmbDvCd  string `json:"cartl_member_div_code" binding:"omitempty"`    // 카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number" binding:"required"` // 카르텔회원등급번호
	UseYn        string `json:"use_fg" binding:"omitempty"`                   // 사용여부
}

// CartMmbGrdDelReplyInfo : 카르텔회원등급삭제회신정보
type CartMmbGrdDelReplyInfo struct {
	CartMmbGrdChgInfo CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// CartChatRoomOpenReq : 카르텔채팅방개설요청
type CartChatRoomOpenReq struct {
	MmbNo             string    `json:"member_number" binding:"required"`             // 회원번호
	CartNo            string    `json:"cartl_number" binding:"required"`              // 카르텔번호
	CartChatRoomNm    string    `json:"cartl_chttg_room_name" binding:"required"`     // 카르텔채팅방명
	CartChatRoomDestn string    `json:"cartl_chttg_room_desctn" binding:"omitempty"`  // 카르텔채팅방설명
	CartChatRoomDvCd  string    `json:"cartl_chttg_room_div_code" binding:"required"` // 카르텔채팅방구분코드
	StrmYn            string    `json:"stremg_fg" binding:"required"`                 // 스트리밍여부
	CartChatImgUrl    string    `json:"cartl_chttg_img_url" binding:"omitempty"`      // 카르텔채팅이미지URL
	IvtnMmbList       []IvtnMmb `json:"invitation_member_list" binding:"omitempty"`   // 초대회원목록
}

type IvtnMmb struct {
	IvtnMmbNo string `json:"invitation_member_number"` // 초대회원번호
}

// CartChatRoomOpenReply : 카르텔채팅방개설회신
type CartChatRoomOpenReply struct {
	CartChatRoomNo string `json:"cartl_chttg_room_number"` // 카르텔채팅방번호
}

// CartChatRoomInfoInqReq : 카르텔채팅방정보조회요청
type CartChatRoomInfoInqReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           // 회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            // 카르텔번호
	CartChatRoomNo string `json:"cartl_chttg_room_number" binding:"required"` // 카르텔채팅방번호
}

// CartChatRoomInfoInqReply : 카르텔채팅방정보조회회신
type CartChatRoomInfoInqReply struct {
	CartChatRoomNm      string `json:"cartl_chttg_room_name"`               // 카르텔채팅방명
	CartChatRoomDestn   string `json:"cartl_chttg_room_desctn"`             // 카르텔채팅방설명
	CartChatRoomDvCd    string `json:"cartl_chttg_room_div_code"`           // 카르텔채팅방구분코드
	CartChatRoomStCd    string `json:"cartl_chttg_room_state_code"`         // 카르텔채팅방상태코드
	CartChatRoomStNm    string `json:"cartl_chttg_room_state_name"`         // 카르텔채팅방상태명
	CartChatImgUrl      string `json:"cartl_chttg_img_url"`                 // 카르텔채팅이미지URL
	ChatRoomPrgrMmbNo   string `json:"chttg_room_progress_member_number"`   // 채팅방진행회원번호
	ChatRoomPrgrMmbNick string `json:"chttg_room_progress_member_nickname"` // 채팅방진행회원닉네임
	ProfNftCrdImgUrl    string `json:"profle_nft_card_img_url"`             // 프로필NFT카드이미지URL
	StrmYn              string `json:"stremg_fg"`                           // 스트리밍여부
	PtcnMmbCnt          int64  `json:"participation_member_count"`          // 참여회원수
}

// CartChatRoomInfoChgReq : 카르텔채팅방정보수정요청
type CartChatRoomInfoChgReq struct {
	MmbNo             string `json:"member_number" binding:"required"`               // 회원번호
	CartNo            string `json:"cartl_number" binding:"required"`                // 카르텔번호
	CartChatRoomNo    string `json:"cartl_chttg_room_number" binding:"required"`     // 카르텔채팅방번호
	CartChatRoomNm    string `json:"cartl_chttg_room_name" binding:"required"`       // 카르텔채팅방명
	CartChatRoomDestn string `json:"cartl_chttg_room_desctn" binding:"omitempty"`    // 카르텔채팅방설명
	CartChatRoomStCd  string `json:"cartl_chttg_room_state_code" binding:"required"` // 카르텔채팅방상태코드
	StrmYn            string `json:"stremg_fg" binding:"required"`                   // 스트리밍여부
	CartChatImgUrl    string `json:"cartl_chttg_img_url" binding:"omitempty"`        // 카르텔채팅이미지URL
}

// CartChatRoomListInqReq : 카르텔채팅방목록조회요청
type CartChatRoomListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"` // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  // 카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`   // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    // 페이지당출력레코드수
}

// CartChatRoomListInqReply : 카르텔채팅방목록조회회신
type CartChatRoomListInqReply struct {
	CartChatRoomList []*CartChatRoomInfo  `json:"cartl_chttg_room_list"` // 카르텔채팅방목록
	PageInfo         *page.SimplyPageInfo `json:"page_info"`             // 페이지정보

}

// CartChatRoomInfo : 카르텔채팅방정보
type CartChatRoomInfo struct {
	CartChatRoomNo    string `json:"cartl_chttg_room_number"`     // 카르텔채팅방번호
	CartChatRoomNm    string `json:"cartl_chttg_room_name"`       // 카르텔채팅방명
	CartChatRoomDestn string `json:"cartl_chttg_room_desctn"`     // 카르텔채팅방설명
	CartChatRoomStCd  string `json:"cartl_chttg_room_state_code"` // 카르텔채팅방상태코드
	CartChatRoomStNm  string `json:"cartl_chttg_room_state_name"` // 카르텔채팅방상태명
	CartChatRoomDvCd  string `json:"cartl_chttg_room_div_code"`   // 카르텔채팅방구분코드
	CartChatImgUrl    string `json:"cartl_chttg_img_url"`         // 카르텔채팅이미지URL
	StrmYn            string `json:"stremg_fg"`                   // 스트리밍여부
	PtcnMmbCnt        int64  `json:"participation_member_count"`  // 참여회원수
}

// CartChatRoomPtcnReq : 카르텔채팅방참여요청
type CartChatRoomPtcnReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           // 회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            // 카르텔번호
	CartChatRoomNo string `json:"cartl_chttg_room_number" binding:"required"` // 카르텔채팅방번호
}

// CartChatRoomPtcnReply : 카르텔채팅방참여회신
type CartChatRoomPtcnReply struct {
	ChatPtcnTkn      string `json:"chttg_participation_token"` // 채팅참여토큰
	ChatCntnUrl      string `json:"chttg_conn_url"`            // 채팅접속URL
	CartChatRoomDvCd string `json:"cartl_chttg_room_div_code"` // 카르텔채팅방구분코드
	ChatRoomUsrDvCd  string `json:"chttg_room_user_div_code"`  // 채팅방사용자구분코드
	StrmYn           string `json:"stremg_fg"`                 // 스트리밍여부
}

// StrmAuthChgReq : 스트리밍권한변경요청
type StrmAuthChgReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           // 회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            // 카르텔번호
	CartChatRoomNo string `json:"cartl_chttg_room_number" binding:"required"` // 카르텔채팅방번호
	ChgMmbNo       string `json:"chg_member_number" binding:"required"`       // 변경회원번호
	StrmAuthYn     string `json:"stremg_authority_fg" binding:"required"`     // 스트리밍권한여부
}

// ChatUsrAuthChgReq : 채팅사용자권한변경요청
type ChatUsrAuthChgReq struct {
	MmbNo           string `json:"member_number" binding:"required"`            // 회원번호
	CartNo          string `json:"cartl_number" binding:"required"`             // 카르텔번호
	CartChatRoomNo  string `json:"cartl_chttg_room_number" binding:"required"`  // 카르텔채팅방번호
	ChgMmbNo        string `json:"chg_member_number" binding:"required"`        // 변경회원번호
	ChatRoomUsrDvCd string `json:"chttg_room_user_div_code" binding:"required"` // 채팅방사용자구분코드
}

// CartChatRoomIvtnReq : 카르텔채팅방초대요청
type CartChatRoomIvtnReq struct {
	MmbNo          string    `json:"member_number" binding:"required"`           // 회원번호
	CartNo         string    `json:"cartl_number" binding:"required"`            // 카르텔번호
	CartChatRoomNo string    `json:"cartl_chttg_room_number" binding:"required"` // 카르텔채팅방번호
	IvtnMmbList    []IvtnMmb `json:"invitation_member_list" binding:"required"`  // 초대회원목록
}

// CartChatRoomEndReq : 카르텔채팅방종료요청
type CartChatRoomEndReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           // 회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            // 카르텔번호
	CartChatRoomNo string `json:"cartl_chttg_room_number" binding:"required"` // 카르텔채팅방번호
}

// CartChatRoomExitReq : 카르텔채팅방퇴장요청
type CartChatRoomExitReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           // 회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            // 카르텔번호
	CartChatRoomNo string `json:"cartl_chttg_room_number" binding:"required"` // 카르텔채팅방번호
}

// StrmStrReq : 스트리밍시작요청
type StrmStrReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           // 회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            // 카르텔번호
	CartChatRoomNo string `json:"cartl_chttg_room_number" binding:"required"` // 카르텔채팅방번호
}

// StrmEndReq : 스트리밍종료요청
type StrmEndReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           // 회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            // 카르텔번호
	CartChatRoomNo string `json:"cartl_chttg_room_number" binding:"required"` // 카르텔채팅방번호
}

// ChatPtcnMmbCmplsExtReq : 채팅참여회원강제퇴장 요청
type ChatPtcnMmbCmplsExtReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           // 회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            // 카르텔번호
	CartChatRoomNo string `json:"cartl_chttg_room_number" binding:"required"` // 카르텔채팅방번호
	ExtMmbNo       string `json:"exit_member_number" binding:"required"`      // 퇴장회원번호
}

// ChatPtcnMmbListInqReq : 채팅참여회원목록조회 요청
type ChatPtcnMmbListInqReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           // 회원번호
	CartNo         string `json:"cartl_number" binding:"required"`            // 카르텔번호
	CartChatRoomNo string `json:"cartl_chttg_room_number" binding:"required"` // 카르텔채팅방번호
	Srchw          string `json:"srchtext" binding:"omitempty"`               // 검색어
}

// ChatPtcnMmbListInqReply : 채팅참여회원목록조회 회신
type ChatPtcnMmbListInqReply struct {
	PtcnMmbList []PtcnMmbInfo `json:"participation_member_list"` // 참여회원목록
}

// PtcnMmbInfo : 참여회원정보
type PtcnMmbInfo struct {
	MmbNo            string `json:"member_number"`           // 회원번호
	Nick             string `json:"nickname"`                // 닉네임
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` // 프로필NFT카드이미지URL
	CartMmbDvCd      string `json:"cartl_member_div_code"`   // 카르텔회원구분코드
	CartMmbGrdNm     string `json:"cartl_member_grade_name"` // 카르텔회원등급명
}

// RedisCartChat : Redis 카르텔 채팅방
type RedisCartChat struct {
	CartNo         string            `json:"cartl_number"`              // 카르텔번호
	CartChatRoomNo string            `json:"cartl_chttg_room_number"`   // 카르텔채팅방번호
	StrmYn         string            `json:"stremg_fg"`                 // 스트리밍여부
	StrmSt         string            `json:"stremg_state"`              // 스트리밍상태
	StrmKy         string            `json:"stremg_key"`                // 스트리밍키
	StrmKyRcgnId   string            `json:"stremg_key_recognition_id"` // 스트리밍키식별ID
	StrmUrl        string            `json:"stremg_url"`                // 스트리밍URL
	StrmRecvUrl    string            `json:"stremg_receive_url"`        // 스트리밍수신URL
	ChnlRcgnId     string            `json:"channel_recognition_id"`    // 채널식별ID
	StageRcgnId    string            `json:"stage_recognition_id"`      // 스테이지식별ID
	StagePtcnList  map[string]string `json:"stage_participation_list"`  // 스테이지참여목록
	IssTm          time.Time         `json:"issue_time"`                // 발행시각
}

// RedisChatPtcnTkn : Redis 채팅 참여 토큰
type RedisChatPtcnTkn struct {
	CartNo           string    `json:"cartl_number"`             // 카르텔번호
	CartChatRoomNo   string    `json:"cartl_chttg_room_number"`  // 카르텔채팅방번호
	Nick             string    `json:"nickname"`                 // 닉네임
	MmbNo            string    `json:"member_number"`            // 회원번호
	MmbRegId         string    `json:"member_reg_id"`            // 회원등록ID
	ProfNftCrdImgUrl string    `json:"profle_nft_card_img_url"`  // 프로필NFT카드이미지URL
	ChatRoomUsrDvCd  string    `json:"chttg_room_user_div_code"` // 채팅방사용자구분코드
	CartMmbDvCd      string    `json:"cartl_member_div_code"`    // 카르텔회원구분코드
	CartMmbGrdNm     string    `json:"cartl_member_grade_name" ` // 카르텔회원등급명
	IssTm            time.Time `json:"issue_time"`               // 발행시각
}

// ChatMsg : 채팅방에 사용되는 메시지
type ChatMsg struct {
	Command        string   `json:"cmm"`
	MsgType        string   `json:"mt"`
	ActionCd       []string `json:"ac"`
	ErrCd          string   `json:"ec"`
	ErrMsg         string   `json:"emsg"`
	CartChatRoomNm string   `json:"ccrn"`
	CartChatImgUrl string   `json:"cciurl"`
	TrmsMmbNo      string   `json:"sno"`
	TrmsMmbNick    string   `json:"snick"`
	RecvMmbNo      string   `json:"rno"`
	RecvMmbNick    string   `json:"rnick"`
	Ctt            string   `json:"ctt"`
	Urls           []string `json:"urls"`
	StrmKy         string   `json:"sk"`
	StrmUrl        string   `json:"surl"`
	StrmRecvUrl    string   `json:"srurl"`
	StrmRecvTkn    string   `json:"srt"`
	StagePtcnTkn   string   `json:"spt"`
}

// SscrpPlanSscrpMmbListReq : 구독플랜구독멤버목록요청
type SscrpPlanSscrpMmbListReq struct {
	MmbNo       string `json:"member_number" binding:"required"`        // 회원번호
	CartNo      string `json:"cartl_number" binding:"required"`         // 카르텔번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"omitempty"` // 구독플랜번호
	Nick        string `json:"nickname" binding:"omitempty"`            // 닉네임
}

// 구독플랜구독멤버목록회신 : 구독멤버목록
type SscrpMmbList struct {
	SscrpMmbNo      string `json:"subscrp_member_number"` // 구독회원번호
	Nick            string `json:"nickname"`              // 닉네임
	SscrpPlanNm     string `json:"subscrp_plan_name"`     // 구독플랜명
	SscrpEnddt      string `json:"subscrp_enddate"`       // 구독종료일
	ProfImgFilePath string `json:"profle_img_file_path"`  // 프로필이미지파일경로
}

// SscrpPlanSscrpMmbListReply : 구독플랜구독멤버목록회신
type SscrpPlanSscrpMmbListReply struct {
	TotSscrpMmbCnt int64          `json:"tot_subscrp_member_count"` // 총구독멤버수
	SscrpMmbList   []SscrpMmbList `json:"subscrp_member_list"`      // 구독멤버목록
}

// SscrpPlanSscrpEndMmbListReq : 구독플랜구독종료멤버목록요청
type SscrpPlanSscrpEndMmbListReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	Nick   string `json:"nickname" binding:"omitempty"`     // 닉네임
}

// 구독플랜구독종료멤버목록회신 : 구독종료멤버목록
type SscrpEndMmbList struct {
	SscrpMmbNo      string `json:"subscrp_member_number"` // 구독회원번호
	Nick            string `json:"nickname"`              // 닉네임
	SscrpPlanNm     string `json:"subscrp_plan_name"`     // 구독플랜명
	SscrpEnddt      string `json:"subscrp_enddate"`       // 구독종료일
	ProfImgFilePath string `json:"profle_img_file_path"`  // 프로필이미지파일경로
}

// SscrpPlanSscrpEndMmbListReply : 구독플랜구독종료멤버목록회신
type SscrpPlanSscrpEndMmbListReply struct {
	TotSscrpEndMmbCnt int64             `json:"tot_subscrp_member_count"` // 총구독종료멤버수
	SscrpEndMmbList   []SscrpEndMmbList `json:"subscrp_end_member_list"`  // 구독종료멤버목록
}

// SscrpPlanPmtPtclListReq : 구독플랜결제내역목록요청
type SscrpPlanPmtPtclListReq struct {
	MmbNo      string `json:"member_number" binding:"required"`         // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`          // 카르텔번호
	SscrpMmbNo string `json:"subscrp_member_number" binding:"required"` // 구독회원번호
	SscrpYr    string `json:"subscrp_year" binding:"omitempty"`         // 구독년도
}

// 구독플랜결제내역목록회신 : 결제내역목록
type PmtPtclList struct {
	Nick        string `json:"nickname"`              // 닉네임
	PmtNo       string `json:"payment_number"`        // 결제번호
	SscrpPlanNm string `json:"subscrp_plan_name"`     // 구독플랜명
	PmtMetdNm   string `json:"payment_mthd_name"`     // 결제수단명
	PmtCoinQnt  string `json:"payment_coin_quantity"` // 결제코인수량
	LstPmtAmt   int64  `json:"last_payment_amount"`   // 최종결제금액
	Pmtdt       string `json:"pmtdate"`               // 결제일
}

// SscrpPlanPmtPtclListReply : 구독플랜결제내역목록회신
type SscrpPlanPmtPtclListReply struct {
	PmtPtclList []PmtPtclList `json:"payment_particulars_list"` // 결제내역목록
}

// SscrpPlanPmtDtlsPtclReq : 구독플랜결제상세내역요청
type SscrpPlanPmtDtlsPtclReq struct {
	MmbNo      string `json:"member_number" binding:"required"`         // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`          // 카르텔번호
	SscrpMmbNo string `json:"subscrp_member_number" binding:"required"` // 구독회원번호
	PmtNo      string `json:"payment_number" binding:"required"`        // 결제번호
}

// SscrpPlanPmtDtlsPtclReply : 구독플랜결제상세내역회신
type SscrpPlanPmtDtlsPtclReply struct {
	Nick         string `json:"nickname"`                 // 닉네임
	SscrpPlanNm  string `json:"subscrp_plan_name"`        // 구독플랜명
	PmtNo        string `json:"payment_number"`           // 결제번호
	PmtMetdNm    string `json:"payment_mthd_name"`        // 결제수단명
	PmtMetdRegNo string `json:"payment_mthd_reg_number"`  // 결제수단등록번호
	PmtApvNo     string `json:"payment_approval_number"`  // 결제승인번호
	ItlmMmsCnt   int64  `json:"installment_months_count"` // 할부개월수
	CoinTknCd    string `json:"coin_token_code"`          // 코인토큰코드
	PmtCoinQnt   string `json:"payment_coin_quantity"`    // 결제코인수량
	LstPmtAmt    int64  `json:"last_payment_amount"`      // 최종결제금액
	Pmtdt        string `json:"pmtdate"`                  // 결제일
}

// CartSscrpSttcReqInfo : 카르텔구독통계요청정보
type CartSscrpSttcReqInfo struct {
	MmbNo       string `json:"member_number" binding:"required"`        // 회원번호
	CartNo      string `json:"cartl_number" binding:"required"`         // 카르텔번호
	SrchYyMm    string `json:"search_year_mm" binding:"required"`       // 검색연월
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"omitempty"` // 구독플랜번호
}

// 카르텔구독통계회신 : 누적구독플랜결제정보
type CmltSscrpPlanPmtInfo struct {
	CmltSscrpPlanPmtCnt int64  `json:"accumulation_subscrp_plan_payment_count"` // 누적구독플랜결제수
	CurYyMm             string `json:"current_year_mm"`                         // 현재연월
	CurMmPmtCnt         int64  `json:"current_mm_payment_count"`                // 현재월결제수
}

// 카르텔구독통계회신 : 구독플랜통계목록
type SscrpPlanSttcList struct {
	PmtYr    int64 `json:"payment_year"`     // 결제년도
	PmtMm    int64 `json:"payment_mm"`       // 결제월
	MmPmtCnt int64 `json:"mm_payment_count"` // 월결제수
}

// CartSscrpSttcReply : 카르텔구독통계회신
type CartSscrpSttcReply struct {
	CmltSscrpPlanPmtInfo CmltSscrpPlanPmtInfo `json:"accumulation_subscrp_plan_payment_info" gorm:"column:cmlt_sscrp_plan_pmt_info"` // 누적구독플랜결제정보
	SscrpPlanSttcList    []SscrpPlanSttcList  `json:"subscrp_plan_statistics_list"`                                                  // 구독플랜통계목록
}

// CartSscrpPtclReqInfo : 카르텔구독내역요청정보
type CartSscrpPtclReqInfo struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}

// 카르텔구독내역회신 : 현재구독플랜
type CurSscrpPlan struct {
	PmtSscrpPlanNo     string `json:"payment_subscrp_plan_number"`  // 결제구독플랜번호
	PmtSscrpPlanNm     string `json:"payment_subscrp_plan_name"`    // 결제구독플랜명
	PmtSscrpPlanPrice  string `json:"payment_subscrp_plan_price"`   // 결제구독플랜가격
	PmtSscrpEnddt      string `json:"payment_subscrp_enddate"`      // 결제구독종료일
	PmtSscrpPlanImgUrl string `json:"payment_subscrp_plan_img_url"` // 결제구독플랜이미지URL
}

// 카르텔구독내역회신 : 카르텔회원구독플랜목록
type CartMmbSscrpPlanList struct {
	SscrpPlanNo     string `json:"subscrp_plan_number"`     // 구독플랜번호
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"`    // 구독플랜이미지URL
	SscrpPlanStCd   string `json:"subscrp_plan_state_code"` // 구독플랜상태코드
	SscrpPlanPrice  string `json:"subscrp_plan_price"`      // 구독플랜가격
	SscrpPlanNm     string `json:"subscrp_plan_name"`       // 구독플랜명
	SscrpPtclYn     string `json:"subscrp_particulars_fg"`  // 구독내역유무
}

// CartSscrpPtclReply : 카르텔구독내역회신
type CartSscrpPtclReply struct {
	CurSscrpPlan         CurSscrpPlan           `json:"current_subscrp_plan"`           // 현재구독플랜
	CartMmbSscrpPlanList []CartMmbSscrpPlanList `json:"cartl_member_subscrp_plan_list"` // 카르텔회원구독플랜목록
}

// CartSscrpPlanSscrpPtclReqInfo : 카르텔구독플랜구독내역요청정보
type CartSscrpPlanSscrpPtclReqInfo struct {
	MmbNo       string `json:"member_number" binding:"required"`       // 회원번호
	CartNo      string `json:"cartl_number" binding:"required"`        // 카르텔번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` // 구독플랜번호
	SrchYr      string `json:"search_year" binding:"omitempty"`        // 검색연도
}

// 카르텔구독플랜구독내역회신 : 구독플랜정보
type SscrpPlanInfo struct {
	SscrpPlanNo     string `json:"subscrp_plan_number"`  // 구독플랜번호
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"` // 구독플랜이미지URL
	SscrpPlanNm     string `json:"subscrp_plan_name"`    // 구독플랜명
	SscrpAmt        int64  `json:"subscrp_amount"`       // 구독금액
}

// 카르텔구독플랜구독내역회신 : 구독플랜구독내역목록
type SscrpPlanSscrpPtclList struct {
	SscrpPlanNm string `json:"subscrp_plan_name"`     // 구독플랜명
	PmtMetdNm   string `json:"payment_mthd_name"`     // 결제수단명
	PmtCoinQnt  string `json:"payment_coin_quantity"` // 결제코인수량
	PmtAmt      string `json:"payment_amount"`        // 결제금액
	Pmtdt       string `json:"pmtdate"`               // 결제일
}

// CartSscrpPlanSscrpPtclReply : 카르텔구독플랜구독내역회신
type CartSscrpPlanSscrpPtclReply struct {
	SscrpPlanInfo          SscrpPlanInfo            `json:"subscrp_plan_info"`                     // 구독플랜정보
	SscrpPlanSscrpPtclList []SscrpPlanSscrpPtclList `json:"subscrp_plan_subscrp_particulars_list"` // 구독플랜구독내역목록
}

// SscrpUnfySscrpPtclReqInfo : 구독통합구독내역요청정보
type SscrpUnfySscrpPtclReqInfo struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

// 구독통합구독내역회신 : 구독통합구독내역목록
type SscrpUnfySscrpPtclList struct {
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"` // 구독플랜이미지URL
	CartNo          string `json:"cartl_number"`         // 카르텔번호
	CartNm          string `json:"cartl_name"`           // 카르텔명
	SscrpPlanNm     string `json:"subscrp_plan_name"`    // 구독플랜명
	SscrpEnddt      string `json:"subscrp_enddate"`      // 구독종료일
}

// SscrpUnfySscrpPtclReply : 구독통합구독내역회신
type SscrpUnfySscrpPtclReply struct {
	SscrpUnfySscrpPtclList []SscrpUnfySscrpPtclList `json:"subscrp_unify_subscrp_particulars_list"` // 구독통합구독내역목록
}

// SscrpUnfySscrpEndPtclReqInfo : 구독통합구독종료내역요청정보
type SscrpUnfySscrpEndPtclReqInfo struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

// 구독통합구독종료내역회신 : 구독통합구독종료내역목록
type SscrpUnfySscrpEndPtclList struct {
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"` // 구독플랜이미지URL
	CartNo          string `json:"cartl_number"`         // 카르텔번호
	CartNm          string `json:"cartl_name"`           // 카르텔명
	SscrpPlanNm     string `json:"subscrp_plan_name"`    // 구독플랜명
	SscrpEnddt      string `json:"subscrp_enddate"`      // 구독종료일
}

// SscrpUnfySscrpEndPtclReply : 구독통합구독종료내역회신
type SscrpUnfySscrpEndPtclReply struct {
	SscrpUnfySscrpEndPtclList []SscrpUnfySscrpEndPtclList `json:"subscrp_unify_subscrp_end_particulars_list"` // 구독통합구독종료내역목록
}

// StrmVideoObjectTag : 스트리밍 비디오 객체 태그
type StrmVideoObjectTag struct {
	CartNo       string `json:"cartl_number"`        // 카르텔번호
	BrdNo        string `json:"board_number"`        // 게시판번호
	BrdTypCd     string `json:"board_type_code"`     // 게시판유형코드
	BltnNo       string `json:"bulletin_number"`     // 게시번호
	PostFileNo   string `json:"post_file_number"`    // 게시물파일번호
	TrnfFilePath string `json:"transform_file_path"` // 변환파일경로
	VideoWdth    string `json:"video_width"`         // 동영상너비
	VideoHght    string `json:"video_height"`        // 동영상높이
}

// StrmVideoObjectTag 초기화
func (s *StrmVideoObjectTag) Init() {
	s.CartNo = ""
	s.BrdNo = ""
	s.BrdTypCd = ""
	s.BltnNo = ""
	s.PostFileNo = ""
	s.TrnfFilePath = ""
	s.VideoWdth = ""
	s.VideoHght = ""
}
func (s *StrmVideoObjectTag) SetVideoWidth(w int64) {
	s.VideoWdth = strconv.FormatInt(w, 10)
}
func (s *StrmVideoObjectTag) SetVideoHeight(h int64) {
	s.VideoHght = strconv.FormatInt(h, 10)
}

// PresignedRequestInfo
type PresignedRequestInfo struct {
	UpldUrl string      `json:"upload_url"`       // 업로드URL
	Header  http.Header `json:"presigned_header"` // 헤더
}
