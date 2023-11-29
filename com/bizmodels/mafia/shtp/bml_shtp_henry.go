package shtp

import (
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	"net/http"
)

// ShtplBrdRegReq SHTP-01-001 숏플 게시판 등록 요청
type ShtplBrdRegReq struct {
	MmbNo     string `json:"member_number" binding:"required"`     //회원번호
	CartNo    string `json:"cartl_number" binding:"required"`      //카르텔번호
	BrdNm     string `json:"board_name" binding:"required"`        //게시판명
	BrdRlseYn string `json:"board_release_fg" binding:"omitempty"` //게시판공개여부
}
type ShtplBrdRegReply struct {
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// ShtplPostRegReq SHTP-02-001 숏플 게시물 등록 요청
type ShtplPostRegReq struct {
	MmbNo             string                                                `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                                `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                                `json:"board_number" binding:"required"`           // 게시판번호
	PostCtt           string                                                `json:"post_contents" binding:"required"`          // 게시물내용
	PostFileList      []bmlmafiacart.PostFileList4ShtplBltnAtclListInqReply `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	StrmVideoFileList []StrmVideoFileList4ShtplPostRegReq                   `json:"stremg_video_file_list" binding:"required"` //스트리밍동영상파일목록
}
type ShtplPostRegReply struct {
	BrdNo             string                                `json:"board_number"`                //게시판번호
	BrdTypCd          string                                `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                                `json:"bulletin_number"`             //게시번호
	StrmVideoFileList []StrmVideoFileList4ShtplPostRegReply `json:"stremg_video_file_list"`      //스트리밍동영상파일목록
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply   `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}
type StrmVideoFileList4ShtplPostRegReq struct {
	StrmVideoFileIdx int64  `json:"stremg_video_file_indexnumber" binding:"required"` //스트리밍동영상파일순번
	StrmVideoFileNm  string `json:"stremg_video_file_name" binding:"required"`        //스트리밍동영상파일명
}
type StrmVideoFileList4ShtplPostRegReply struct {
	StrmVideoFileIdx   int64       `json:"stremg_video_file_indexnumber"` //스트리밍동영상파일순번
	StrmVideoFileUrl   string      `json:"stremg_video_file_url"`         //스트리밍동영상파일url
	StrmVideoUpldHeadr http.Header `json:"stremg_video_upload_header"`    //스트리밍동영상업로드헤더
}

// ShtplPostChgReq SHTP-02-002 숏플 게시물 수정 요청
type ShtplPostChgReq struct {
	MmbNo        string                                                `json:"member_number" binding:"required"`   // 회원번호
	CartNo       string                                                `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo        string                                                `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo       string                                                `json:"bulletin_number" binding:"required"` // 게시번호
	PostCtt      string                                                `json:"post_contents" binding:"required"`   // 게시물내용
	PostFileList []bmlmafiacart.PostFileList4ShtplBltnAtclListInqReply `json:"post_file_list" binding:"omitempty"` // 게시물파일목록
}
type ShtplPostChgReply = ShtplPostRegReply

// ShtplPostDelReq SHTP-02-003 숏플 게시물 삭제 요청
type ShtplPostDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type ShtplPostDelReply struct {
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// ShtplPostComentListInqReq SHTP-03-001 숏플 댓글 목록 조회
type ShtplPostComentListInqReq = bmlmafiacart.PostComentListInqReq
type ShtplPostComentListInqReply struct {
	ComentList        []bmlmafiacart.ComentForPostComentListInq `json:"comment_list"`                //댓글목록
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}
