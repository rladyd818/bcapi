package mngnot

import (
	"bcapi/lib/utility"
)

// NotiMttrListReq : 공지사항목록요청
type NotiMttrListReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"` //관리자번호
	Srchw      string `json:"srchtext" binding:"omitempty"`    //검색어
	PageNo     int64  `json:"page_number" binding:"required"`  //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`   //페이지당출력레코드수
}

// 공지사항목록회신 : 공지사항목록
type NotiMttrList struct {
	NotiNo    string `json:"notice_number"`   //공지번호
	NotiTitle string `json:"notice_title"`    //공지제목
	NotiCtt   string `json:"notice_contents"` //공지내용
	Regdt     string `json:"registdate"`      //등록일
	Moddt     string `json:"moddate"`         //수정일
}

// NotiMttrListReply : 공지사항목록회신
type NotiMttrListReply struct {
	NotiMttrList []NotiMttrList          `json:"notice_mttrs_list"` //공지사항목록
	PageInfo     *utility.SimplyPageInfo `json:"page_info"`         //페이지정보
}

// NotiMttrDtlsInfoReq : 공지사항상세정보조회요청
type NotiMttrDtlsInfoReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	NotiNo string `json:"notice_number" binding:"required"` //공지번호
}

// NotiMttrDtlsInfoReply : 공지사항목록회신
type NotiMttrDtlsInfoReply struct {
	NotiNo    string `json:"notice_number"`   //공지번호
	NotiTitle string `json:"notice_title"`    //공지제목
	NotiCtt   string `json:"notice_contents"` //공지내용
	Regdt     string `json:"registdate"`      //등록일
	Moddt     string `json:"moddate"`         //수정일
}

// NotiMttrSaveReq : 공지사항저장요청
type NotiMttrSaveReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`    //관리자번호
	NotiNo    string `json:"notice_number" binding:"omitempty"`  //공지번호
	NotiTitle string `json:"notice_title" binding:"required"`    //공지제목
	NotiCtt   string `json:"notice_contents" binding:"required"` //공지내용
}

// NotiMttrDelReq : 공지사항삭제요청
type NotiMttrDelReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	NotiNo string `json:"notice_number" binding:"required"` //공지번호

}
