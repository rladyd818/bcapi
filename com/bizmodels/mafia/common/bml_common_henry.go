package common

import bmlmafiacart "bcapi/com/bizmodels/mafia/cart"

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
