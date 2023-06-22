package ssc

// SscrpBrdRegReq SSC-01-001 구독 게시판 등록 요청
type SscrpBrdRegReq struct {
	MmbNo                   string `json:"member_number" binding:"required"`                              //회원번호
	CartNo                  string `json:"cartl_number" binding:"required"`                               //카르텔번호
	SscrpBrdNm              string `json:"subscrp_board_name" binding:"required"`                         //구독게시판명
	SscrpBrdRlseYn          string `json:"subscrp_board_release_fg" binding:"required"`                   //구독게시판공개여부
	AdminSscrpBrdMgntAuthYn string `json:"admin_subscrp_board_mangement_authority_fg" binding:"required"` //운영자구독게시판관리권한여부
}
type SscrpBrdRegReply struct {
	SscrpBrdNo string `json:"subscrp_board_number"` //구독게시판번호
}

// SscrpBrdChgReq SSC-01-002 구독 게시판 수정 요청
type SscrpBrdChgReq struct {
	MmbNo                   string `json:"member_number" binding:"required"`                              //회원번호
	CartNo                  string `json:"cartl_number" binding:"required"`                               //카르텔번호
	SscrpBrdNo              string `json:"subscrp_board_number" binding:"required"`                       //구독게시판번호
	SscrpBrdNm              string `json:"subscrp_board_name" binding:"required"`                         //구독게시판명
	SscrpBrdRlseYn          string `json:"subscrp_board_release_fg" binding:"required"`                   //구독게시판공개여부
	AdminSscrpBrdMgntAuthYn string `json:"admin_subscrp_board_mangement_authority_fg" binding:"required"` //운영자구독게시판관리권한여부
}
type SscrpBrdChgReply struct {
	SscrpBrdNo string `json:"subscrp_board_number"` //구독게시판번호
}

// SscrpBrdDelReq SSC-01-003 구독 게시판 삭제 요청
type SscrpBrdDelReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`         //카르텔번호
	SscrpBrdNo string `json:"subscrp_board_number" binding:"required"` //구독게시판번호
}
type SscrpBrdDelReply struct {
}

// SscrpPostInfoInqReq "SSC-02-001	구독 게시물 정보 조회"
type SscrpPostInfoInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`         //카르텔번호
	SscrpBrdNo string `json:"subscrp_board_number" binding:"required"` //구독게시판번호
	BltnNo     string `json:"bulletin_number" binding:"required"`      //게시번호
}
type SscrpPostInfoInqReply struct {
	SscrpBrdNo              string `json:"subscrp_board_number"`                //구독게시판번호
	BrdTypCd                string `json:"board_type_code"`                     //게시판유형코드
	BltnNo                  string `json:"bulletin_number"`                     //게시번호
	PostCtt                 string `json:"post_contents"`                       //게시물내용
	PostMmbNo               string `json:"post_member_number"`                  //게시물회원번호
	PostMmbStCd             string `json:"post_member_state_code"`              //게시물회원상태코드
	PostMmbProfNftCrdImgUrl string `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string `json:"post_registdate"`                     //게시물등록일
	FileApndYn              string `json:"file_appendix_fg"`                    //파일첨부여부
	FileTotCnt              int64  `json:"file_tot_count"`                      //파일총수
	ComentTotCnt            int64  `json:"comment_tot_count"`                   //댓글총수
	ComentWrtgYn            string `json:"comment_writing_fg"`                  //댓글작성여부

	PostFileList      PostFileList4SscrpPostInfoInqReply      `json:"post_file_list"`         //게시물파일목록
	SymptyList        SymptyList4SscrpPostInfoInqReply        `json:"sympaty_list"`           //공감목록
	ComentList        ComentList4SscrpPostInfoInqReply        `json:"comment_list"`           //댓글목록
	PostSscrpPlanList PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list"` //게시물구독플랜목록

	BdyRlseYn    string `json:"bdy_release_fg"`     //본문공개여부
	ComentRlseYn string `json:"comment_release_fg"` //댓글공개여부
}
type PostFileList4SscrpPostInfoInqReply struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code"` //게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url"`               //게시물파일URL
	PostFileNm       string `json:"post_file_name"`              //게시물파일명
}
type SymptyList4SscrpPostInfoInqReply struct {
	SymptyMmbNo               string `json:"sympaty_member_number"`                  //공감회원번호
	SymptyMmbProfNftCrdImgUrl string `json:"sympaty_member_profle_nft_card_img_url"` //공감회원프로필NFT카드이미지URL
	SymptyIconCd              string `json:"sympaty_icon_code"`                      //공감아이콘코드
}
type ComentList4SscrpPostInfoInqReply struct {
	ComentNo                  string `json:"comment_number"`                         //댓글번호
	UprComentNo               string `json:"upper_comment_number"`                   //상위댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  //댓글회원번호
	ComentMmbStCd             string `json:"comment_member_state_code"`              //댓글회원상태코드
	ComentMmbNick             string `json:"comment_member_nickname"`                //댓글회원닉네임
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` //댓글회원프로필NFT카드이미지URL
	ComentLvl                 int64  `json:"comment_level"`                          //댓글레벨
	Coment                    string `json:"comment"`                                //댓글
	ComentImgUrl              string `json:"comment_img_url"`                        //댓글이미지URL
	ComentDelYn               string `json:"comment_delete_fg"`                      //댓글삭제여부
	BlkMmbYn                  string `json:"blok_member_fg"`                         //차단회원여부
	Regdt                     string `json:"registdate"`                             //등록일
}
type PostSscrpPlanList4SscrpPostInfoInqReply struct {
	SscrpPlanNo string `json:"subscrp_plan_number"` //구독플랜번호
}

// SscrpPostRegReq "SSC-02-002	구독 게시물 등록 요청"
type SscrpPostRegReq struct {
	MmbNo             string                                  `json:"member_number" binding:"required"`          //회원번호
	CartNo            string                                  `json:"cartl_number" binding:"required"`           //카르텔번호
	BrdNo             string                                  `json:"board_number" binding:"required"`           //게시판번호
	PostCtt           string                                  `json:"post_contents" binding:"required"`          //게시물내용
	FileApndYn        string                                  `json:"file_appendix_fg" binding:"required"`       //파일첨부여부
	PostFileList      PostFileList4SscrpPostRegReq            `json:"post_file_list" binding:"omitempty"`        //게시물파일목록
	PostSscrpPlanList PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` //게시물구독플랜목록
	BdyRlseYn         string                                  `json:"bdy_release_fg" binding:"required"`         //본문공개여부
	ComentRlseYn      string                                  `json:"comment_release_fg" binding:"required"`     //댓글공개여부
}
type SscrpPostRegReply struct {
	BrdNo    string `json:"board_number"`    //게시판번호
	BrdTypCd string `json:"board_type_code"` //게시판유형코드
	BltnNo   string `json:"bulletin_number"` //게시번호
}
type PostFileList4SscrpPostRegReq struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code" binding:"required"` //게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url" binding:"required"`               //게시물파일URL
}
type PostSscrpPlanList4SscrpPostRegReq struct {
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` //구독플랜번호
}

// SscrpPostChgReq "SSC-02-003	구독 게시물 수정 요청"
type SscrpPostChgReq struct {
	MmbNo             string                                  `json:"member_number" binding:"required"`          //회원번호
	CartNo            string                                  `json:"cartl_number" binding:"required"`           //카르텔번호
	BrdNo             string                                  `json:"board_number" binding:"required"`           //게시판번호
	BltnNo            string                                  `json:"bulletin_number" binding:"required"`        //게시번호
	PostCtt           string                                  `json:"post_contents" binding:"required"`          //게시물내용
	FileApndYn        string                                  `json:"file_appendix_fg" binding:"required"`       //파일첨부여부
	PostFileList      PostFileList4SscrpPostRegReq            `json:"post_file_list" binding:"omitempty"`        //게시물파일목록
	PostSscrpPlanList PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` //게시물구독플랜목록
	BdyRlseYn         string                                  `json:"bdy_release_fg" binding:"required"`         //본문공개여부
	ComentRlseYn      string                                  `json:"comment_release_fg" binding:"required"`     //댓글공개여부
}
type SscrpPostChgReply struct {
	BrdNo    string `json:"board_number"`    //게시판번호
	BrdTypCd string `json:"board_type_code"` //게시판유형코드
	BltnNo   string `json:"bulletin_number"` //게시번호
}

// SscrpPostDelReq "SSC-02-004	구독 게시물 삭제 요청"
type SscrpPostDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type SscrpPostDelReply struct {
}

// SscrpPostMvgReq "SSC-02-005	구독 게시물 이동 요청"
type SscrpPostMvgReq struct {
	MmbNo         string `json:"member_number" binding:"required"`               //회원번호
	CartNo        string `json:"cartl_number" binding:"required"`                //카르텔번호
	BrdNo         string `json:"board_number" binding:"required"`                //게시판번호
	BltnNo        string `json:"bulletin_number" binding:"required"`             //게시번호
	MvgSscrpBrdNo string `json:"moving_subscrp_board_number" binding:"required"` //이동구독게시판번호
}
type SscrpPostMvgReply struct {
	MvgSscrpBrdNo string `json:"moving_subscrp_board_number"` //이동구독게시판번호
	MvgBrdTypCd   string `json:"moving_board_type_code"`      //이동게시판유형코드
	BltnNo        string `json:"bulletin_number"`             //게시번호
}

// SscrpPostCpyReq "SSC-02-006	구독 게시물 복사 요청"
type SscrpPostCpyReq struct {
	MmbNo         string `json:"member_number" binding:"required"`             //회원번호
	CartNo        string `json:"cartl_number" binding:"required"`              //카르텔번호
	BrdNo         string `json:"board_number" binding:"required"`              //게시판번호
	BltnNo        string `json:"bulletin_number" binding:"required"`           //게시번호
	CpySscrpBrdNo string `json:"copy_subscrp_board_number" binding:"required"` //복사구독게시판번호
}
type SscrpPostCpyReply struct {
	CpySscrpBrdNo string `json:"copy_subscrp_board_number"` //복사구독게시판번호
	CpyBrdTypCd   string `json:"copy_board_type_code"`      //복사게시판유형코드
	BltnNo        string `json:"bulletin_number"`           //게시번호
}

// SscrpBltnatclMvgSscrpBrdListInqReq SSC-02-007 구독 게시글 이동 구독 게시판 목록 조회
type SscrpBltnatclMvgSscrpBrdListInqReq struct {
	MmbNo         string `json:"member_number" binding:"required"`                //회원번호
	CartNo        string `json:"cartl_number" binding:"required"`                 //카르텔번호
	CurSscrpBrdNo string `json:"current_subscrp_board_number" binding:"required"` //현재구독게시판번호
}
type SscrpBltnatclMvgSscrpBrdListInqReply struct {
	SscrpBrdList SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply `json:"subscrp_board_list"` //구독게시판목록
}
type SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply struct {
	SscrpBrdNo     string `json:"subscrp_board_number"`      //구독게시판번호
	SscrpBrdNm     string `json:"subscrp_board_name"`        //구독게시판명
	SscrpBrdTypCd  string `json:"subscrp_board_type_code"`   //구독게시판유형코드
	SscrpBrdBkmkYn string `json:"subscrp_board_bookmark_fg"` //구독게시판즐겨찾기여부
}

// SscrpPostCpySscrpBrdListInqReq SSC-02-008 구독 게시물 복사 구독 게시판 목록 조회
type SscrpPostCpySscrpBrdListInqReq struct {
	MmbNo         string `json:"member_number" binding:"required"`                //회원번호
	CartNo        string `json:"cartl_number" binding:"required"`                 //카르텔번호
	CurSscrpBrdNo string `json:"current_subscrp_board_number" binding:"required"` //현재구독게시판번호
}
type SscrpPostCpySscrpBrdListInqReply struct {
	SscrpBrdList SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply `json:"subscrp_board_list"` //구독게시판목록
}

// SscrpPostComentListInqReq "SSC-03-001	구독 게시물 댓글 목록 조회"
type SscrpPostComentListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`         //카르텔번호
	SscrpBrdNo string `json:"subscrp_board_number" binding:"required"` //구독게시판번호
	BltnNo     string `json:"bulletin_number" binding:"required"`      //게시번호
	PageNo     int64  `json:"page_number" binding:"required"`          //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`           //페이지당출력레코드수
}
type SscrpPostComentListInqReply struct {
	ComentList ComentList4SscrpPostInfoInqReply `json:"comment_list"` //댓글목록
}

// SscrpPostComentInfoInqReq "SSC-03-002	구독 게시물 댓글 정보 조회"
type SscrpPostComentInfoInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`         //카르텔번호
	SscrpBrdNo string `json:"subscrp_board_number" binding:"required"` //구독게시판번호
	BltnNo     string `json:"bulletin_number" binding:"required"`      //게시번호
	ComentNo   string `json:"comment_number" binding:"required"`       //댓글번호
}
type SscrpPostComentInfoInqReply = ComentList4SscrpPostInfoInqReply
