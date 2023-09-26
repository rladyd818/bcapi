package mngcart

import (
	"bcapi/lib/utility/page"
	"github.com/shopspring/decimal"
)

// BosListReq - 보스목록요청
type BosListReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`       //관리자번호
	Nick         string `json:"nickname" binding:"omitempty"`          //닉네임
	NtryTrmStrdt string `json:"entry_term_startdt" binding:"required"` //가입기간시작일
	NtryTrmEnddt string `json:"entry_term_enddate" binding:"required"` //가입기간종료일
	PageNo       int64  `json:"page_number" binding:"required"`        //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`         //페이지당출력레코드수
}

// 보스목록회신 - 보스목록
type BosList struct {
	MmbNo       string `json:"member_number" gorm:"column:mmb_no"`          //회원번호
	Nick        string `json:"nickname" gorm:"column:nick"`                 //닉네임
	MmbStNm     string `json:"member_state_name" gorm:"column:mmb_st_cd"`   //회원상태명
	Ntrydt      string `json:"entrydate" gorm:"column:ntrydt"`              //가입일
	ScrdHoldCnt int    `json:"scard_holding_count" gorm:"column:s_crd_cnt"` //S카드보유수
	AcrdHoldCnt int    `json:"acard_holding_count" gorm:"column:a_crd_cnt"` //A카드보유수
}

// BosListReply - 보스목록회신
type BosListReply struct {
	BosList  []BosList            `json:"boss_list"` //보스목록
	PageInfo *page.SimplyPageInfo `json:"page_info"` //페이지정보
}

// BosDtlsInfoReq - 보스상세정보요청
type BosDtlsInfoReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
}

// BosDtlsInfoReply - 보스상세정보회신
type BosDtlsInfoReply struct {
	MmbNo   string `json:"member_number" gorm:"column:mmb_no"`        //회원번호
	Nick    string `json:"nickname" gorm:"column:nick"`               //닉네임
	MmbStNm string `json:"member_state_name" gorm:"column:mmb_st_cd"` //회원상태명
	Ntrydt  string `json:"entrydate" gorm:"column:ntrydt"`            //가입일
}

// BosCrdDonaReq - 보스카드증여요청
type BosCrdDonaReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	NftCrdNo   string `json:"nft_card_number" binding:"required"`     //NFT카드번호
}

// BosHoldCrdListReq - 보스보유카드목록요청
type BosHoldCrdListReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	PageNo     int64  `json:"page_number" binding:"required"`         //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`          //페이지당출력레코드수
}

// 보스보유카드목록회신 - 보스보유카드목록
type BosHoldCrdList struct {
	NftCrdNo       string `json:"nft_card_number" gorm:"column:nft_crd_no"`                   //NFT카드번호
	NftCrdDvNm     string `json:"nft_card_div_name" gorm:"column:nft_crd_dv_nm"`              //NFT카드구분명
	NftCrdGrdNm    string `json:"nft_card_grade_name" gorm:"column:nft_crd_grd_nm"`           //NFT카드등급명
	NftCrdAfltNm   string `json:"nft_card_affiliate_name" gorm:"column:nft_crd_aflt_nm"`      //NFT카드계열명
	NftCrdNm       string `json:"nft_card_name" gorm:"column:nft_crd_nm"`                     //NFT카드명
	NftCrdStNm     string `json:"nft_card_state_name" gorm:"column:nft_crd_st_nm"`            //NFT카드상태명
	OwnrNm         string `json:"owner_name" gorm:"column:nick"`                              //소유자명
	NftCrdHoldDvNm string `json:"nft_card_holding_div_name" gorm:"column:nft_crd_hold_dv_nm"` //NFT카드보유구분명
	UtltyMontYn    string `json:"utilty_mount_fg" gorm:"column:utlty_crd_mont_yn"`            //유틸리티장착여부
	BlkchnNm       string `json:"blockchain_name" gorm:"column:blkchn_dv_nm"`                 //블록체인명
}

// BosHoldCrdListReply - 보스보유카드목록회신
type BosHoldCrdListReply struct {
	BosHoldCrdList []BosHoldCrdList     `json:"boss_holding_card_list"` //보스보유카드목록
	PageInfo       *page.SimplyPageInfo `json:"page_info"`              //페이지정보
}

// BosHoldCrdWthdReq - 보스보유카드회수요청
type BosHoldCrdWthdReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	NftCrdNo   string `json:"nft_card_number" binding:"required"`     //NFT카드번호
}

// DonaCrdListReq - 증여카드목록요청
type DonaCrdListReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`            //관리자번호
	BlkchnDvCd   string `json:"blockchain_div_code" binding:"required"`     //블록체인구분코드
	NftCrdDvCd   string `json:"nft_card_div_code" binding:"required"`       //NFT카드구분코드
	NftCrdGrdCd  string `json:"nft_card_grade_code" binding:"required"`     //NFT카드등급코드
	NftCrdAfltCd string `json:"nft_card_affiliate_code" binding:"required"` //NFT카드계열코드
}

// 증여카드목록회신 - 증여카드목록
type DonaCrdList struct {
	NftCrdNo string `json:"nft_card_number"` //NFT카드번호
	NftCrdNm string `json:"nft_card_name"`   //NFT카드명
}

// DonaCrdListReply - 증여카드목록회신
type DonaCrdListReply struct {
	DonaCrdList []DonaCrdList `json:"donation_card_list"` //증여카드목록
}

// RcmdTgtCartListReq - 추천대상카르텔목록요청
type RcmdTgtCartListReq struct {
	CartNm string `json:"cartl_name" binding:"omitempty"` //카르텔명
}

// 추천대상카르텔목록회신 - 추천대상카르텔목록
type RcmdTgtCartList struct {
	CartNo string `json:"cartl_number"` //카르텔번호
	CartNm string `json:"cartl_name"`   //카르텔명
}

// RcmdTgtCartListReply - 추천대상카르텔목록회신
type RcmdTgtCartListReply struct {
	RcmdTgtCartList []RcmdTgtCartList `json:"recom_target_cartl_list"` //추천대상카르텔목록
}

// 추천카르텔목록회신 - 추천카르텔목록
type RcmdCartList struct {
	CartNo string `json:"cartl_number"` //카르텔번호
	CartNm string `json:"cartl_name"`   //카르텔명
}

// RcmdCartListReply - 추천카르텔목록회신
type RcmdCartListReply struct {
	RcmdCartList []RcmdCartList `json:"recom_cartl_list"` //추천카르텔목록
}

// 추천카르텔등록요청정보 - 등록카르텔목록
type RegCartList struct {
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
}

// RcmdCartRegReqInfo - 추천카르텔등록요청정보
type RcmdCartRegReqInfo struct {
	RegCartList []RegCartList `json:"reg_cartl_list" binding:"required"` //등록카르텔목록
}

// 추천카르텔삭제요청정보 - 삭제카르텔목록
type DelCartList struct {
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
}

// RcmdCartDelReqInfo - 추천카르텔삭제요청정보
type RcmdCartDelReqInfo struct {
	DelCartList []DelCartList `json:"delete_cartl_list" binding:"required"` //삭제카르텔목록
}

// ComentDclListReq - 댓글신고목록요청
type ComentDclListReq struct {
	AdmnNo            string `json:"admin_number" binding:"required"`                     //관리자번호
	Srchw             string `json:"srchtext" binding:"omitempty"`                        //검색어
	ComentDclRsnCd    string `json:"comment_declaration_reason_code" binding:"omitempty"` //댓글신고사유코드
	ComentDclStCd     string `json:"comment_declaration_state_code" binding:"omitempty"`  //댓글신고상태코드
	ComentTrmSrchDvCd string `json:"comment_term_search_div_code" binding:"omitempty"`    //댓글기간검색구분코드
	SrchStrdt         string `json:"search_startdt" binding:"omitempty"`                  //검색시작일
	SrchEnddt         string `json:"search_enddate" binding:"omitempty"`                  //검색종료일
	PageNo            int64  `json:"page_number" binding:"required"`                      //페이지번호
	Pagerecnum        int64  `json:"pagerecnum" binding:"required"`                       //페이지당출력레코드수
}

// 댓글신고목록회신 - 댓글신고목록
type ComentDclList struct {
	CartNo       string `json:"cartl_number"`                //카르텔번호
	BrdNo        string `json:"board_number"`                //게시판번호
	ComentDclRsn string `json:"comment_declaration_reason"`  //댓글신고사유
	ComentRptdt  string `json:"comment_reptdate"`            //댓글신고일
	BltnNo       string `json:"bulletin_number"`             //게시번호
	DclMmbNo     string `json:"declaration_member_number"`   //신고회원번호
	DclMmbNick   string `json:"declaration_member_nickname"` //신고회원닉네임
	BltnCtt      string `json:"bulletin_contents"`           //게시내용
	ComentNo     string `json:"comment_number"`              //댓글번호
	ComentCtt    string `json:"comment_contents"`            //댓글내용
	ComentDelYn  string `json:"comment_delete_fg"`           //댓글삭제여부
	DclSt        string `json:"declaration_state"`           //신고상태
}

// ComentDclListReply - 댓글신고목록회신
type ComentDclListReply struct {
	ComentDclList []ComentDclList      `json:"comment_declaration_list"` //댓글신고목록
	PageInfo      *page.SimplyPageInfo `json:"page_info"`                //페이지정보
}

// ComentDclDtlsInfoReq - 댓글신고상세정보요청
type ComentDclDtlsInfoReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`              //관리자번호
	CartNo   string `json:"cartl_number" binding:"required"`              //카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`              //게시판번호
	BltnNo   string `json:"bulletin_number" binding:"required"`           //게시번호
	ComentNo string `json:"comment_number" binding:"required"`            //댓글번호
	DclMmbNo string `json:"declaration_member_number" binding:"required"` //신고회원번호
}

// ComentDclDtlsInfoReply - 댓글신고상세정보회신
type ComentDclDtlsInfoReply struct {
	ComentDclRsn     string `json:"comment_declaration_reason"`          //댓글신고사유
	ComentRptdt      string `json:"comment_reptdate"`                    //댓글신고일
	ComentDclMmbNick string `json:"comment_declaration_member_nickname"` //댓글신고회원닉네임
	ComentDclSt      string `json:"comment_declaration_state"`           //댓글신고상태
	BltnNo           string `json:"bulletin_number"`                     //게시번호
	BltnRegDtm       string `json:"bulletin_reg_daytime"`                //게시등록일시
	PostSt           string `json:"post_state"`                          //게시물상태
	BrdNm            string `json:"board_name"`                          //게시판명
	BltnMmbNo        string `json:"bulletin_member_number"`              //게시회원번호
	BltnNick         string `json:"bulletin_nickname"`                   //게시닉네임
	BltnMmbSt        string `json:"bulletin_member_state"`               //게시회원상태
	BltnMmbNtrydt    string `json:"bulletin_member_entrydate"`           //게시회원가입일
	ComentNo         string `json:"comment_number"`                      //댓글번호
	ComentRegDtm     string `json:"comment_reg_daytime"`                 //댓글등록일시
	ComentDelYn      string `json:"comment_delete_fg"`                   //댓글삭제여부
	ComentImgUrl     string `json:"comment_img_url"`                     //댓글이미지URL
	ComentMmbNo      string `json:"comment_member_number"`               //댓글회원번호
	ComentNick       string `json:"comment_nickname"`                    //댓글닉네임
	ComentMmbSt      string `json:"comment_member_state"`                //댓글회원상태
	ComentMmbNtrydt  string `json:"comment_member_entrydate"`            //댓글회원가입일
	BltnCtt          string `json:"bulletin_contents"`                   //게시내용
	Coment           string `json:"comment"`                             //댓글
	ComentDclProcCd  string `json:"comment_declaration_process_code"`    //댓글신고처리코드
	CartMmbStopStrdt string `json:"cartl_member_stop_startdt"`           //카르텔회원정지시작일
	CartMmbStopEnddt string `json:"cartl_member_stop_enddate"`           //카르텔회원정지종료일
	ProcCtt          string `json:"process_contents"`                    //처리내용
}

// ComentDclSaveReqInfo - 댓글신고저장요청정보
type ComentDclSaveReqInfo struct {
	AdmnNo           string `json:"admin_number" binding:"required"`                     //관리자번호
	CartNo           string `json:"cartl_number" binding:"required"`                     //카르텔번호
	BrdNo            string `json:"board_number" binding:"required"`                     //게시판번호
	BltnNo           string `json:"bulletin_number" binding:"required"`                  //게시번호
	ComentNo         string `json:"comment_number" binding:"required"`                   //댓글번호
	DclMmbNo         string `json:"declaration_member_number" binding:"required"`        //신고회원번호
	ComentDclProcCd  string `json:"comment_declaration_process_code" binding:"required"` //댓글신고처리코드
	CartMmbStopStrdt string `json:"cartl_member_stop_startdt" binding:"omitempty"`       //카르텔회원정지시작일
	CartMmbStopEnddt string `json:"cartl_member_stop_enddate" binding:"omitempty"`       //카르텔회원정지종료일
	ProcCtt          string `json:"process_contents" binding:"required"`                 //처리내용
}

// CartRegReq : 카르텔등록요청
type CartRegReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo       string `json:"member_number" binding:"required"`       //회원번호
	CartNm      string `json:"cartl_name" binding:"required"`          //카르텔명
	CartDestn   string `json:"cartl_desctn" binding:"required"`        //카르텔설명
	NtryApvYn   string `json:"entry_approval_fg" binding:"required"`   //가입승인여부
	CncrnSphrCd string `json:"concern_sphere_code" binding:"required"` //관심분야코드
	CartImgUrl  string `json:"cartl_img_url" binding:"omitempty"`      //카르텔이미지URL
}

// CartRegReply : 카르텔등록회신
type CartRegReply struct {
	CartNo string `json:"cartl_number"` //카르텔번호
}

// NewCartNoInfo : 신규 CART NO
type NewCartNoInfo struct {
	NewCartNo string `json:"max_cartl_number" gorm:"column:cart_no"` //카르텔번호
}

// PostDclListReq - 게시물신고목록요청
type PostDclListReq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                  //관리자번호
	Srchw           string `json:"srchtext" binding:"omitempty"`                     //검색어
	PostDclRsnCd    string `json:"post_declaration_reason_code" binding:"omitempty"` //게시물신고사유코드
	PostDclStCd     string `json:"post_declaration_state_code" binding:"omitempty"`  //게시물신고상태코드
	PostTrmSrchDvCd string `json:"post_term_search_div_code" binding:"omitempty"`    //게시물기간검색구분코드
	SrchStrdt       string `json:"search_startdt" binding:"omitempty"`               //검색시작일
	SrchEnddt       string `json:"search_enddate" binding:"omitempty"`               //검색종료일
	PageNo          int64  `json:"page_number" binding:"required"`                   //페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                    //페이지당출력레코드수
}

// PostDclListReply - 게시물신고목록회신
type PostDclListReply struct {
	PostDclList []PostDclList        `json:"post_declaration_list"` //게시물신고목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`             //페이지정보
}

// PostDclList - 게시물신고목록
type PostDclList struct {
	CartNo     string `json:"cartl_number"`                //카르텔번호
	BrdNo      string `json:"board_number"`                //게시판번호
	PostDclRsn string `json:"post_declaration_reason"`     //게시물신고사유
	PostRptdt  string `json:"post_reptdate"`               //게시물신고일
	BltnNo     string `json:"bulletin_number"`             //게시번호
	DclMmbNo   string `json:"declaration_member_number"`   //신고회원번호
	DclMmbNick string `json:"declaration_member_nickname"` //신고회원닉네임
	BltnCtt    string `json:"bulletin_contents"`           //게시내용
	PostSt     string `json:"post_state"`                  //게시물상태
	DclSt      string `json:"declaration_state"`           //신고상태
}

// PostDclDtlsInfoReq - 게시물신고상세정보요청
type PostDclDtlsInfoReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`              //관리자번호
	CartNo   string `json:"cartl_number" binding:"required"`              //카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`              //게시판번호
	BltnNo   string `json:"bulletin_number" binding:"required"`           //게시번호
	DclMmbNo string `json:"declaration_member_number" binding:"required"` //신고회원번호
}

// PostDclDtlsInfoReply - 게시물신고상세정보회신
type PostDclDtlsInfoReply struct {
	PostDclRsn       string   `json:"post_declaration_reason"`          //게시물신고사유
	PostRptdt        string   `json:"post_reptdate"`                    //게시물신고일
	PostDclMmbNick   string   `json:"post_declaration_member_nickname"` //게시물신고회원닉네임
	PostDclSt        string   `json:"post_declaration_state"`           //게시물신고상태
	BltnNo           string   `json:"bulletin_number"`                  //게시번호
	BltnRegDtm       string   `json:"bulletin_reg_daytime"`             //게시등록일시
	PostSt           string   `json:"post_state"`                       //게시물상태
	BrdNm            string   `json:"board_name"`                       //게시판명
	BltnMmbNo        string   `json:"bulletin_member_number"`           //게시회원번호
	BltnNick         string   `json:"bulletin_nickname"`                //게시닉네임
	BltnMmbSt        string   `json:"bulletin_member_state"`            //게시회원상태
	BltnMmbNtrydt    string   `json:"bulletin_member_entrydate"`        //게시회원가입일
	BltnCtt          string   `json:"bulletin_contents"`                //게시내용
	PostDclProcCd    string   `json:"post_declaration_process_code"`    //게시물신고처리코드
	CartMmbStopStrdt string   `json:"cartl_member_stop_startdt"`        //카르텔회원정지시작일
	CartMmbStopEnddt string   `json:"cartl_member_stop_enddate"`        //카르텔회원정지종료일
	ProcCtt          string   `json:"process_contents"`                 //처리내용
	PostFile         PostFile `json:"post_file" gorm:"-"`               //게시물파일
}

// PostFile - 게시물파일
type PostFile struct {
	ImgFileUrl    []string `json:"img_file_url"`     //이미지파일URL
	VideoFileUrl  []string `json:"video_file_url"`   //동영상파일URL
	SondscFileUrl []string `json:"soudsrc_file_url"` //음원파일URL
}

// CdAndPath - 게시물 첨부파일조회용 구조체
type DvCdAndPath struct {
	DvCd string
	Path string
}

// PostDclSaveReq - 게시물신고처리저장요청
type PostDclSaveReq struct {
	AdmnNo           string `json:"admin_number" binding:"required"`                   //관리자번호
	CartNo           string `json:"cartl_number" binding:"required"`                   //카르텔번호
	BrdNo            string `json:"board_number" binding:"required"`                   //게시판번호
	BltnNo           string `json:"bulletin_number" binding:"required"`                //게시번호
	PostDclMmbNo     string `json:"post_declaration_member_number" binding:"required"` //게시물신고회원번호
	PostDclProcCd    string `json:"post_declaration_process_code" binding:"required"`  //게시물신고처리코드
	CartMmbStopStrdt string `json:"cartl_member_stop_startdt" binding:"omitempty"`     //카르텔회원정지시작일
	CartMmbStopEnddt string `json:"cartl_member_stop_enddate" binding:"omitempty"`     //카르텔회원정지종료일
	ProcCtt          string `json:"process_contents" binding:"required"`               //처리내용
}

// CartOpenReqListReqInfo - 카르텔개설요청목록요청정보
type CartOpenReqListReqInfo struct {
	AdmnNo       string `json:"admin_number" binding:"required"`          //관리자번호
	Nick         string `json:"nickname" binding:"omitempty"`             //닉네임
	MmbNo        string `json:"member_number" binding:"omitempty"`        //회원번호
	CphoneNo     string `json:"mphone_number" binding:"omitempty"`        //휴대폰번호
	OpenReqStrdt string `json:"open_request_startdt" binding:"omitempty"` //개설요청시작일
	OpenReqEnddt string `json:"open_request_enddate" binding:"omitempty"` //개설요청종료일
	Eml          string `json:"email" binding:"omitempty"`                //이메일
	PageNo       int64  `json:"page_number" binding:"required"`           //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`            //페이지당출력레코드수
}

// 카르텔개설요청목록회신 - 카르텔개설요청목록
type CartOpenReqList struct {
	ReqNo       string `json:"request_number" gorm:"column:req_no"`             //요청번호
	OpenReqdt   string `json:"open_requestdate" gorm:"column:open_reqdt"`       //개설요청일
	RqsrNick    string `json:"requester_nickname" gorm:"column:rqsr_nick"`      //요청자닉네임
	CartNm      string `json:"cartl_name" gorm:"column:cart_nm"`                //카르텔명
	ReqSt       string `json:"request_state" gorm:"column:req_st"`              //요청상태
	ReqStCd     string `json:"request_state_code" gorm:"column:req_st_cd"`      //요청상태코드
	CncrnSphrNm string `json:"concern_sphere_name" gorm:"column:cncrn_sphr_nm"` //관심분야명
	NtryApvYn   string `json:"entry_approval_fg" gorm:"column:ntry_apv_yn"`     //가입승인여부
	Regdt       string `json:"registdate" gorm:"column:regdt"`                  //등록일
}

// CartOpenReqListReply - 카르텔개설요청목록회신
type CartOpenReqListReply struct {
	CartOpenReqList []CartOpenReqList    `json:"cartl_open_request_list"` //카르텔개설요청목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`               //페이지정보
}

// CartOpenReqDtlsInfoReq - 카르텔개설요청상세정보요청
type CartOpenReqDtlsInfoReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`   //관리자번호
	ReqNo  string `json:"request_number" binding:"required"` //요청번호
}

// MmbSocUrlList - 회원소셜URL목
type MmbSocUrlList struct {
	MmbSocUrl string `json:"member_social_url"` //회원소셜URL
}

// CartOpenReqDtlsInfo - 카르켈개설요청상세정보
type CartOpenReqDtlsInfo struct {
	ReqNo           string `json:"request_number"`               //요청번호
	CartNm          string `json:"cartl_name"`                   //카르텔명
	RqsrNick        string `json:"requester_nickname"`           //요청자닉네임
	OpenReqdt       string `json:"open_requestdate"`             //개설요청일
	ReqStCd         string `json:"request_state_code"`           //요청상태코드
	CncrnSphrCd     string `json:"concern_sphere_code"`          //관심분야코드
	NtryApvYn       string `json:"entry_approval_fg"`            //가입승인여부
	SscrpPlanCommRt string `json:"subscrp_plan_commis_rate"`     //구독플랜수수료율
	PintWdrwCommRt  string `json:"point_withdrawal_commis_rate"` //포인트출금수수료율
	CartProfImg     string `json:"cartl_profle_img"`             //카르텔프로필이미지
	CartCvrImg      string `json:"cartl_cover_img"`              //카르텔커버이미지
	CartMbleCvrImg  string `json:"cartl_mobile_cover_img"`       //카르텔모바일커버이미지
	CartDestn       string `json:"cartl_desctn"`                 //카르텔설명
	OpenReqReply    string `json:"open_request_reply"`           //개설요청회신
}

// CartOpenReqListReqInfo - 카르텔개설요청상세정보회신
type CartOpenReqDtlsInfoReply struct {
	CartOpenReqDtlsInfo CartOpenReqDtlsInfo
	MmbSocUrlList       []MmbSocUrlList `json:"member_social_url_list"` //회원소셜URL
}

// CartOpenReqSaveReqInfo - 카르텔개설요청저장요청정보
type CartOpenReqSaveReqInfo struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                 //관리자번호
	ReqNo           string `json:"request_number" binding:"required"`               //요청번호
	CartNm          string `json:"cartl_name" binding:"required"`                   //카르텔명
	ReqStCd         string `json:"request_state_code" binding:"required"`           //요청상태코드
	CncrnSphrCd     string `json:"concern_sphere_code" binding:"required"`          //관심분야코드
	NtryApvYn       string `json:"entry_approval_fg" binding:"required"`            //가입승인여부
	SscrpPlanCommRt string `json:"subscrp_plan_commis_rate" binding:"required"`     //구독플랜수수료율
	PintWdrwCommRt  string `json:"point_withdrawal_commis_rate" binding:"required"` //포인트출금수수료율
	CartDestn       string `json:"cartl_desctn" binding:"omitempty"`                //카르텔설명
	OpenReqReply    string `json:"open_request_reply" binding:"omitempty"`          //개설요청회신

}

// CartOpenReqProcReqInfo - 카르텔개설요청처리요청정보
type CartOpenReqProcReqInfo struct {
	AdmnNo       string `json:"admin_number" binding:"required"`        //관리자번호
	ReqNo        string `json:"request_number" binding:"required"`      //요청번호
	ReqStCd      string `json:"request_state_code" binding:"required"`  //요청상태코드
	OpenReqReply string `json:"open_request_reply" binding:"omitempty"` //개설요청회신
}

// CartOpenReqProcDBInfo - 카르텔개설요청처리DB정보
type CartOpenReqProcDBInfo struct {
	CartNm          string          `json:"cartl_name"`                    //카르텔명
	CartDestn       string          `json:"cartl_desctn"`                  //카르텔설명
	CartOpenReqStCd string          `json:"cartl_open_request_state_code"` //카르텔개설요청상태코드
	CncrnSphrCd     string          `json:"concern_sphere_code"`           //관심분야코드
	NtryApvYn       string          `json:"entry_approval_fg"`             //가입승인여부
	SscrpPlanCommRt decimal.Decimal `json:"subscrp_plan_commis_rate"`      //구독플랜수수료율
	PintWdrwCommRt  decimal.Decimal `json:"point_withdrawal_commis_rate"`  //포인트출금수수료율
	CartProfImg     string          `json:"cartl_profle_img"`              //카르텔프로필이미지
	CartCvrImg      string          `json:"cartl_cover_img"`               //카르텔커버이미지
	CartMbleCvrImg  string          `json:"cartl_mobile_cover_img"`        //카르텔모바일커버이미지
	MmbRegId        string          `json:"member_reg_id"`                 //회원등록ID
	RqsrNick        string          `json:"requester_nickname"`            //요청자닉네임
}

// CartOpenNewRegReq - 카르텔개설신규등록요청
type CartOpenNewRegReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`        //관리자번호
	CartNm       string `json:"cartl_name" binding:"required"`          //카르텔명
	ReqStCd      string `json:"request_state_code" binding:"required"`  //요청상태코드
	CncrnSphrCd  string `json:"concern_sphere_code" binding:"required"` //관심분야코드
	NtryApvYn    string `json:"entry_approval_fg" binding:"required"`   //가입승인여부
	CartDestn    string `json:"cartl_desctn" binding:"omitempty"`       //카르텔설명
	OpenReqReply string `json:"open_request_reply" binding:"omitempty"` //개설요청회신
}

// PushMsgAL00100011 : 카르텔 개설 신청 결과 알림
type PushMsgAL00100007 struct {
	CartNm        string `json:"cartl_name"`             //카르텔명
	BrdNm         string `json:"board_name"`             //게시판명
	BltnatclTitle string `json:"bulletinarticles_title"` //게시글제목
	WrtrNick      string `json:"writer_nickname"`        //작성자닉네임
	CartNo        string `json:"cartl_number"`           //카르텔번호
	BrdNo         string `json:"board_number"`           //게시판번호
	BrdTypCd      string `json:"board_type_code"`        //게시판유형코드
	BltnNo        string `json:"bulletin_number"`        //게시번호
}
