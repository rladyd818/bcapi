package common

import (
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	"database/sql"
	"time"
)

// MmbNtryCartPostListInqReq COM-02-007	회원 가입 카르텔 게시물 목록 조회
type MmbNtryCartPostListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`         //회원번호
	InqMmbNo   string `json:"inquiry_member_number" binding:"required"` //조회회원번호
	CartNo     string `json:"cartl_number" binding:"required"`          //카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`           //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`            //페이지당출력레코드수
}
type MmbNtryCartPostListInqReply struct {
	PostList []PostListForMmbNtryCartPostListInqReq `json:"post_list"` //게시물목록
}

// MmbNtryCartPostListInqReplyV110 COM-02-007	회원 가입 카르텔 게시물 목록 조회
type MmbNtryCartPostListInqReplyV110 struct {
	PostList          []PostListForMmbNtryCartPostListInqReq `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply    `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// MmbNtryCartPostListInqReplyV120 COM-02-007	회원 가입 카르텔 게시물 목록 조회
type MmbNtryCartPostListInqReplyV120 = bmlmafiacart.BltnAtclListInqReplyV120

// PostListForMmbNtryCartPostListInqReq 게시물목록
type PostListForMmbNtryCartPostListInqReq struct {
	BrdTypCd         string                                     `json:"board_type_code"`         //게시판유형코드
	BrdNo            string                                     `json:"board_number"`            //게시판번호
	BltnNo           string                                     `json:"bulletin_number"`         //게시번호
	MmbNo            string                                     `json:"member_number"`           //회원번호
	BlkMmbYn         string                                     `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string                                     `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string                                     `json:"nickname"`                //닉네임
	Ctt              string                                     `json:"contents"`                //내용
	FileApndYn       string                                     `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string                                     `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64                                      `json:"sympaty_count"`           //공감수
	ComentCnt        int64                                      `json:"comment_count"`           //댓글수
	Regdt            string                                     `json:"registdate"`              //등록일
	PostFileList     []PostFileListForMmbNtryCartPostListInqReq `json:"post_file_list"`          //게시물파일목록
}

// PostFileListForMmbNtryCartPostListInqReq 게시물파일목록
type PostFileListForMmbNtryCartPostListInqReq struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
}

// PostForMmbNtryCartPostListInqReq 게시물
type PostForMmbNtryCartPostListInqReq struct {
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	BrdNo            string `json:"board_number"`            //게시판번호
	BltnNo           string `json:"bulletin_number"`         //게시번호
	MmbNo            string `json:"member_number"`           //회원번호
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	Ctt              string `json:"contents"`                //내용
	FileApndYn       string `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	Regdt            string `json:"registdate"`              //등록일
}

// PostNFilesForMmbNtryCartPostListInqReq 게시물목록
type PostNFilesForMmbNtryCartPostListInqReq struct {
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	BrdNo            string `json:"board_number"`            //게시판번호
	BltnNo           string `json:"bulletin_number"`         //게시번호
	MmbNo            string `json:"member_number"`           //회원번호
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	Ctt              string `json:"contents"`                //내용
	FileApndYn       string `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	Regdt            string `json:"registdate"`              //등록일
	ApndFileDvCd     string `json:"appendix_file_div_code"`  //첨부파일구분코드
	FileUrl          string `json:"file_url"`                //파일URL
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// SysImgListInqReq COM-05-012 시스템 이미지 목록 조회
type SysImgListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`   //회원번호
	SysImgCd   string `json:"system_img_code" binding:"required"` //시스템이미지코드
	ImgResolCd string `json:"img_resolu_code" binding:"required"` //이미지해상도코드
}
type SysImgListInqReply struct {
	SysImgList []SysImg `json:"system_img_list"` //시스템이미지목록
}
type SysImg struct {
	SysImgNo    string `json:"system_img_number"` //시스템이미지번호
	SysImgNm    string `json:"system_img_name"`   //시스템이미지명
	ThumnImgUrl string `json:"thumbnail_img_url"` //썸네일이미지url
	FileNm      string `json:"file_name"`         //파일명
	FileSz      string `json:"file_size"`         //파일크기
	RegIdx      int64  `json:"reg_indexnumber"`   //등록순번
}

// AppVerInfoForSession 웹토큰체크에서 앱 버전정보를 조회하는 구조체 - 회원 디바이스의 앱 버전이 최신버전인지 체크하기 위함
type AppVerInfoForSession struct {
	dbmlmafiacommon.AppVerInfo
	AvNew     int64 // 최신 앱 버전을 정수화한 값 - numeric value of an IP address
	MmbDvicAv int64 // 회원 디바이스의 앱 버전을 정수화한 값 - numeric value of an IP address
}

func (a *AppVerInfoForSession) InitAppVerInfoForSession() {
	a.MbleOsCd = ""
	a.AppVer = ""
	a.AppVerStCd = ""
	a.AppExecCd = ""
	a.UpdateCd = ""
	a.LnkCd = ""
	a.LnkScrnCd = ""
	a.LnkScrnRelayInfo = ""
	a.LnkUrl = ""
	a.NotcCtt = ""
	a.Regdt = time.Time{}
	a.Regr = ""
	a.Moddt = sql.NullTime{}
	a.Modifr = sql.NullString{}
}

type QueryBindMmb struct {
	MmbNo string `form:"member_number" binding:"required"` // 회원번호
}
