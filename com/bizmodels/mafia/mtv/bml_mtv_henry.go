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
	PostList          []PostListForVideoSersInfoListInqReply `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply    `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

type PostListForVideoSersInfoListInqReply struct {
	bmlmafiacart.PostForCartInfoInqV120
	PostLvl int64  `json:"post_level"`    //게시물레벨
	CtgrCd  string `json:"catgy_code"`    //카테고리코드
	SrtSeq  int64  `json:"sort_seqen"`    //정렬순서
	InqCnt  int64  `json:"inquiry_count"` //조회수
}

func (p *PostListForVideoSersInfoListInqReply) Init() {
	p.PostForCartInfoInqV120.Init()
	p.PostLvl = 0
	p.CtgrCd = ""
	p.SrtSeq = 0
	p.InqCnt = 0
}

type PostForVideoSersInfoListInqReply struct {
	CartRegId     string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`           //카르텔등록ID
	CartNo        string `json:"cartl_number"`                                                  //카르텔번호
	CartNm        string `json:"cartl_name"`                                                    //카르텔명
	CartBrdRegId  string `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` //카르텔게시판등록ID
	BrdTypCd      string `json:"board_type_code"`                                               //게시판유형코드
	BrdNo         string `json:"board_number"`                                                  //게시판번호
	BrdNm         string `json:"board_name"`                                                    //게시판명
	CartPostRegId string
	BltnNo        string `json:"bulletin_number"` //게시번호
	PostLvl       int64  `json:"post_level"`      //게시물레벨
	CtgrCd        string `json:"catgy_code"`      //카테고리코드
	SrtSeq        int64  `json:"sort_seqen"`      //정렬순서

	PostMmbNo   string `json:"post_member_number"`     //게시회원번호
	PostMmbStCd string `json:"post_member_state_code"` //게시회원상태코드
	PostMmbNick string `json:"post_member_nickname"`   //게시물회원닉네임

	BlkMmbYn                          string                                 `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl                  string                                 `json:"profle_nft_card_img_url"` //프로필nft카드이미지url
	Title                             string                                 `json:"title"`                   // 제목
	Ctt                               string                                 `json:"contents"`                //내용
	InqCnt                            int64                                  `json:"inquiry_count"`           //조회수
	FileApndYn                        string                                 `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd                      string                                 `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt                         int64                                  `json:"sympaty_count"`           //공감수
	ComentCnt                         int64                                  `json:"comment_count"`           //댓글수
	Regdt                             string                                 `json:"registdate"`              //등록일
	bmlmafiacart.PostListVotInfo                                             //카르텔게시물투표정보
	BdyRlseYn                         string                                 `json:"bdy_release_fg"`     // 본문공개여부
	ComentRlseYn                      string                                 `json:"comment_release_fg"` // 댓글공개여부
	AdminAuthYn                       string                                 // 운영자여부
	MmbPostSscrpYn                    string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	bmlmafiacart.MmbPostSscrpPlanInfo `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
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
	bmlcommon.PageInfoReq
}
type VideoSersInfoEpsodListInqReply struct {
	PrtsPostInfo bmlmafiacart.PostForCartInfoInqV120 `json:"parents_post_info"` //부모게시물정보
	VideoSersInfoListInqReply
}

// VideoEpsodSeqChgReq MTV-01-004 동영상 에피소드 순서변경
type VideoEpsodSeqChgReq struct {
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`        //게시판번호
	PrtsPostNo string `json:"parents_post_number" binding:"required"` //부모게시물번호
	BltnNo     string `json:"bulletin_number" binding:"required"`     //게시번호
	CurSrtSeq  int64  `json:"current_sort_seqen" binding:"required"`  //현재정렬순서
	ChgSrtSeq  int64  `json:"chg_sort_seqen" binding:"required"`      //변경정렬순서
	bmlcommon.PageInfoReq
}
type VideoEpsodSeqChgReqV110 struct {
	MmbNo      string                             `json:"member_number" binding:"required"`       //회원번호
	CartNo     string                             `json:"cartl_number" binding:"required"`        //카르텔번호
	BrdNo      string                             `json:"board_number" binding:"required"`        //게시판번호
	PrtsPostNo string                             `json:"parents_post_number" binding:"required"` //부모게시물번호
	PostList   []PostList4VideoEpsodSeqChgReqV110 `json:"post_list" binding:"required"`           //게시물목록
	bmlcommon.PageInfoReq
}
type VideoEpsodSeqChgReply = VideoSersInfoListInqReply
type PostList4VideoEpsodSeqChgReqV110 struct {
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
	SrtSeq int64  `json:"sort_seqen" binding:"required"`      //정렬순서
}

// VideoSersEpsodShrtListInqReq MTV-01-005 동영상 시리즈 에피소드 단편 목록 조회
type VideoSersEpsodShrtListInqReq struct {
	MmbNo   string `json:"member_number" binding:"required"`    //회원번호
	CartNo  string `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNo   string `json:"board_number" binding:"required"`     //게시판번호
	BltnNo  string `json:"bulletin_number" binding:"omitempty"` //게시번호
	CtgrCd  string `json:"catgy_code" binding:"omitempty"`      //카테고리코드
	PostLvl int64  `json:"post_level" binding:"omitempty"`      //게시물레벨
	Srchw   string `json:"srchtext" binding:"omitempty"`        //검색어
	bmlcommon.PageInfoReq
}
type VideoSersEpsodShrtListInqReply struct {
	PostList          []PrtsPostNPost                     `json:"post_list"`                   //게시물목록
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}
type PrtsPostNPost struct {
	PostListForVideoSersInfoListInqReply
	PostList []PostListForVideoSersInfoListInqReply `json:"post_list"` //게시물목록
}

// VideoPostInfoInqReq MTV-01-006 동영상 게시물 정보 조회
type VideoPostInfoInqReq = bmlmafiacart.PostInfoInqReq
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
	PostLvl      int64                                 `json:"post_level" binding:"omitempty"`          //게시물레벨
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
	BrdNo             string                              `json:"board_number"`                //게시판번호
	BrdTypCd          string                              `json:"board_type_code"`             //게시판유형코드
	BltnNo            string                              `json:"bulletin_number"`             //게시번호
	PrtsPostNo        string                              `json:"parents_post_number"`         //부모게시물번호
	PostLvl           int64                               `json:"post_level"`                  //게시물레벨
	CtgrCd            string                              `json:"catgy_code"`                  //카테고리코드
	SrtSeq            int64                               `json:"sort_seqen"`                  //정렬순서
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` //카르텔회원등급변경정보
}

// VideoPostDelReq MTV-01-010 동영상 게시물 삭제
type VideoPostDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type VideoPostDelReply = bmlmafiacart.PostDelReplyV110

// MgntVideoListInqReq MTV-01-012 관리 동영상 목록 조회
type MgntVideoListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`         //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`         //게시판번호
	PrtsPostNo string `json:"parents_post_number" binding:"omitempty"` //부모게시물번호
	PostLvl    int64  `json:"post_level" binding:"omitempty"`          //게시물레벨
	CtgrCd     string `json:"catgy_code" binding:"required"`           //카테고리코드
	Srchw      string `json:"srchtext" binding:"omitempty"`            //검색어
	bmlcommon.PageInfoReq
}
type MgntVideoListInqReply = VideoSersInfoListInqReply
