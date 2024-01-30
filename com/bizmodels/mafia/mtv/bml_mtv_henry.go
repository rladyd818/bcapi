package mtv

import (
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
)

// VideoSersInfoListInqReq MTV-01-001 동영상 게시판 시리즈 단편 목록 조회
type VideoSersInfoListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  //게시판번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     //검색어
	bmlcommon.PageInfoReq
}
type VideoSersInfoListInqReply struct {
	PostList          []bmlmafiacart.PostForCartInfoInqV120 `json:"post_list"`                   //시리즈목록
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply   `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// VideoShrtEpsodListInqReq MTV-01-002 동영상 단편 에피소드 목록 조회
type VideoShrtEpsodListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  //게시판번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     //검색어
	bmlcommon.PageInfoReq
}
type VideoShrtEpsodListInqReply = VideoSersInfoListInqReply

// VideoSersInfoEpsodListInqReq MTV-01-003 동영상 시리즈 정보 에피소드 목록 조회
type VideoSersInfoEpsodListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`        //게시판번호
	PrtsPostNo string `json:"parents_post_number" binding:"required"` //부모게시물번호
	PostLvl    int64  `json:"post_level" binding:"required"`          //게시물레벨
	bmlcommon.PageInfoReq
}
type VideoSersInfoEpsodListInqReply struct {
	PrtsPostInfo []bmlmafiacart.PostForCartInfoInqV120 `json:"parents_post_info"` //부모게시물정보
	VideoSersInfoListInqReply
}

// VideoEpsodSeqChgReq MTV-01-004 동영상 에피소드 순서변경
type VideoEpsodSeqChgReq struct {
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`        //게시판번호
	PrtsPostNo string `json:"parents_post_number" binding:"required"` //부모게시물번호
	BltnNo     string `json:"bulletin_number" binding:"required"`     //게시번호
	CurEpsodNo string `json:"current_epsd_number" binding:"required"` //현재에피소드번호
	ChgEpsodNo string `json:"chg_epsd_number" binding:"required"`     //변경에피소드번호
	bmlcommon.PageInfoReq
}
type VideoEpsodSeqChgReply = VideoSersInfoListInqReply

// VideoSersEpsodShrtListInqReq MTV-01-005 동영상 시리즈 에피소드 단편 목록 조회
type VideoSersEpsodShrtListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`         //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`         //게시판번호
	PrtsPostNo string `json:"parents_post_number" binding:"omitempty"` //부모게시물번호
	CtgrCd     string `json:"catgy_code" binding:"required"`           //카테고리코드
	bmlcommon.PageInfoReq
}
type VideoSersEpsodShrtListInqReply = VideoSersInfoListInqReply

// VideoPostInfoInqReq MTV-01-006 동영상 게시물 정보 조회
type VideoPostInfoInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type VideoPostInfoInqReply struct {
	BrdNo                   string                                    `json:"board_number"`                        //게시판번호
	BrdTypCd                string                                    `json:"board_type_code"`                     //게시판유형코드
	BltnNo                  string                                    `json:"bulletin_number"`                     //게시번호
	PrtsPostNo              string                                    `json:"parents_post_number"`                 //부모게시물번호
	PostLvl                 int64                                     `json:"post_level"`                          //게시물레벨
	CtgrCd                  string                                    `json:"catgy_code"`                          //카테고리코드
	SrtSeq                  int64                                     `json:"sort_seqen"`                          //정렬순서
	PostTitle               string                                    `json:"post_title"`                          //게시물제목
	PostCtt                 string                                    `json:"post_contents"`                       //게시물내용
	PostMmbNo               string                                    `json:"post_member_number"`                  //게시물회원번호
	PostMmbStCd             string                                    `json:"post_member_state_code"`              //게시물회원상태코드
	PostMmbProfNftCrdImgUrl string                                    `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                                    `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string                                    `json:"post_registdate"`                     //게시물등록일
	FileApndYn              string                                    `json:"file_appendix_fg"`                    //파일첨부여부
	FileTotCnt              int64                                     `json:"file_tot_count"`                      //파일총수
	ComentTotCnt            int64                                     `json:"comment_tot_count"`                   //댓글총수
	ComentWrtgYn            string                                    `json:"comment_writing_fg"`                  //댓글작성여부
	PostFileList            []bmlmafiacart.PostFileForPostInfoInqV120 `json:"post_file_list"`                      // 게시물파일목록
	SymptyList              []bmlmafiacart.SymptyForPostInfoInq       `json:"sympaty_list"`                        // 공감목록
	ComentList              []bmlmafiacart.ComentForPostInfoInq       `json:"comment_list"`                        // 댓글목록
	CartMmbGrdChgInfo       bmlmafiacart.CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"`         //카르텔회원등급변경정보
}

// VideoPostRegReq MTV-01-007 동영상 게시물 등록
type VideoPostRegReq struct {
	MmbNo        string                                `json:"member_number" binding:"required"`        //회원번호
	CartNo       string                                `json:"cartl_number" binding:"required"`         //카르텔번호
	BrdNo        string                                `json:"board_number" binding:"required"`         //게시판번호
	PrtsPostNo   string                                `json:"parents_post_number" binding:"omitempty"` //부모게시물번호
	PostLvl      int64                                 `json:"post_level" binding:"required"`           //게시물레벨
	CtgrCd       string                                `json:"catgy_code" binding:"required"`           //카테고리코드
	PostTitle    string                                `json:"post_title" binding:"omitempty"`          //게시물제목
	PostCtt      string                                `json:"post_contents" binding:"required"`        //게시물내용
	FileApndYn   string                                `json:"file_appendix_fg" binding:"required"`     //파일첨부여부
	PostFileList []bmlmafiacart.PostFileForPostRegV130 `json:"post_file_list" binding:"required"`       //게시물파일목록
}
type VideoPostRegReply struct {
	bmlmafiacart.PostRegReplyV130
	PrtsPostNo string `json:"parents_post_number"` //부모게시물번호
	PostLvl    int64  `json:"post_level"`          //게시물레벨
	CtgrCd     string `json:"catgy_code"`          //카테고리코드
	SrtSeq     int64  `json:"sort_seqen"`          //정렬순서
}

// VideoPostChgReq MTV-01-008 동영상 게시물 수정
type VideoPostChgReq struct {
	MmbNo        string                                `json:"member_number" binding:"required"`    //회원번호
	CartNo       string                                `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNo        string                                `json:"board_number" binding:"required"`     //게시판번호
	BltnNo       string                                `json:"bulletin_number" binding:"required"`  //게시번호
	PostTitle    string                                `json:"post_title" binding:"omitempty"`      //게시물제목
	PostCtt      string                                `json:"post_contents" binding:"required"`    //게시물내용
	FileApndYn   string                                `json:"file_appendix_fg" binding:"required"` //파일첨부여부
	PostFileList []bmlmafiacart.PostFileForPostChgV130 `json:"post_file_list" binding:"required"`   //게시물파일목록
}
type VideoPostChgReply struct {
	bmlmafiacart.PostChgReplyV130
	PrtsPostNo string `json:"parents_post_number"` //부모게시물번호
	PostLvl    int64  `json:"post_level"`          //게시물레벨
	CtgrCd     string `json:"catgy_code"`          //카테고리코드
	SrtSeq     int64  `json:"sort_seqen"`          //정렬순서
}

// VideoEpsodSersMvgReq MTV-01-009 동영상 에피소드 시리즈 이동
type VideoEpsodSersMvgReq struct {
	MmbNo         string `json:"member_number" binding:"required"`               //회원번호
	CartNo        string `json:"cartl_number" binding:"required"`                //카르텔번호
	BrdNo         string `json:"board_number" binding:"required"`                //게시판번호
	BltnNo        string `json:"bulletin_number" binding:"required"`             //게시번호
	CurPrtsPostNo string `json:"current_parents_post_number" binding:"required"` //현재부모게시물번호
	ChgPrtsPostNo string `json:"chg_parents_post_number" binding:"required"`     //변경부모게시물번호
}
type VideoEpsodSersMvgReply struct {
	bmlmafiacart.PostChgReplyV130
	PrtsPostNo string `json:"parents_post_number"` //부모게시물번호
	PostLvl    int64  `json:"post_level"`          //게시물레벨
	CtgrCd     string `json:"catgy_code"`          //카테고리코드
}

// VideoPostDelReq MTV-01-010 동영상 게시물 삭제
type VideoPostDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type VideoPostDelReply = bmlmafiacart.PostDelReplyV110

// VideoPostApndFileDelReq MTV-01-011 동영상 게시물 첨부파일 삭제
type VideoPostApndFileDelReq struct {
	MmbNo           string `json:"member_number" binding:"required"`                  //회원번호
	CartNo          string `json:"cartl_number" binding:"required"`                   //카르텔번호
	BrdNo           string `json:"board_number" binding:"required"`                   //게시판번호
	BltnNo          string `json:"bulletin_number" binding:"required"`                //게시번호
	PostApndFileIdx int64  `json:"post_appendix_file_indexnumber" binding:"required"` //게시물첨부파일순번
}
type VideoPostApndFileDelReply = VideoPostInfoInqReq

// MgntVideoListInqReq MTV-01-012 관리 동영상 목록 조회
type MgntVideoListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`         //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`         //게시판번호
	PrtsPostNo string `json:"parents_post_number" binding:"omitempty"` //부모게시물번호
	PostLvl    int64  `json:"post_level" binding:"required"`           //게시물레벨
	CtgrCd     string `json:"catgy_code" binding:"required"`           //카테고리코드
	Srchw      string `json:"srchtext" binding:"omitempty"`            //검색어
	bmlcommon.PageInfoReq
}
type MgntVideoListInqReply = VideoSersInfoListInqReply
