package ssc

import (
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
)

// SscrpBrdRegReq SSC-01-001 구독 게시판 등록 요청
type SscrpBrdRegReq struct {
	MmbNo                   string `json:"member_number" binding:"required"`                              //회원번호
	CartNo                  string `json:"cartl_number" binding:"required"`                               //카르텔번호
	BrdNm                   string `json:"board_name" binding:"required"`                                 //게시판명
	BrdRlseYn               string `json:"board_release_fg" binding:"required"`                           //게시판공개여부
	AdminSscrpBrdMgntAuthYn string `json:"admin_subscrp_board_mangement_authority_fg" binding:"required"` //운영자구독게시판관리권한여부
}
type SscrpBrdRegReply struct {
	BrdNo string `json:"board_number"` //게시판번호
}

// SscrpBrdChgReq SSC-01-002 구독 게시판 수정 요청
type SscrpBrdChgReq struct {
	MmbNo                   string `json:"member_number" binding:"required"`                              //회원번호
	CartNo                  string `json:"cartl_number" binding:"required"`                               //카르텔번호
	BrdNo                   string `json:"board_number" binding:"required"`                               //게시판번호
	BrdNm                   string `json:"board_name" binding:"required"`                                 //게시판명
	BrdRlseYn               string `json:"board_release_fg" binding:"required"`                           //게시판공개여부
	AdminSscrpBrdMgntAuthYn string `json:"admin_subscrp_board_mangement_authority_fg" binding:"required"` //운영자구독게시판관리권한여부
}
type SscrpBrdChgReply struct {
	BrdNo string `json:"board_number"` //게시판번호
}

// SscrpBrdDelReq SSC-01-003 구독 게시판 삭제 요청
type SscrpBrdDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  //게시판번호
}
type SscrpBrdDelReply struct {
}

// SscrpPostInfoInqReq "SSC-02-001	구독 게시물 정보 조회"
type SscrpPostInfoInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type SscrpPostInfoInqReply struct {
	BrdNo                   string `json:"board_number"`                        //게시판번호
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

	PostFileList      []bmlmafiacart.PostFileForPostInfoInq     `json:"post_file_list"`         //게시물파일목록
	SymptyList        []bmlmafiacart.SymptyForPostInfoInq       `json:"sympaty_list"`           //공감목록
	ComentList        []bmlmafiacart.ComentForPostInfoInq       `json:"comment_list"`           //댓글목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list"` //게시물구독플랜목록

	BdyRlseYn    string `json:"bdy_release_fg"`     //본문공개여부
	ComentRlseYn string `json:"comment_release_fg"` //댓글공개여부
}
type PostSscrpPlanList4SscrpPostInfoInqReply struct {
	SscrpPlanNo string `json:"subscrp_plan_number"` //구독플랜번호
}
type SscrpPostInfo4SscrpPostInfoInq struct {
	bmlmafiacart.PostInfoForPostInfoInqV110
	VotInfo          bmlmafiacart.VotInfoForPostInfoInq   `json:"vote_info"`                                                    //투표정보
	VotList          []bmlmafiacart.VotItemForPostInfoInq `json:"vote_list"`                                                    //투표목록
	SscrpPostInqYn   string                               `json:"subscrp_post_inquiry_fg" gorm:"column:sscrp_post_inq_yn"`      //구독게시물조회여부
	SscrpComentInqYn string                               `json:"subscrp_comment_inquiry_fg" gorm:"column:sscrp_coment_inq_yn"` //구독댓글조회여부
}

// PostRegistrationReq 게시물 등록 요청
type PostRegistrationReq struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          //회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           //카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           //게시판번호
	PostTitle         string                                    `json:"post_title" binding:"required"`             // 게시물제목
	PostCtt           string                                    `json:"post_contents" binding:"required"`          //게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       //파일첨부여부
	VotYn             string                                    `json:"vote_fg" binding:"required"`                // 투표여부
	VotInfo           bmlmafiacart.VotInfoForPostReg            `json:"vote_info" binding:"omitempty"`             // 투표정보
	VotList           []bmlmafiacart.VotForPostReg              `json:"vote_list" binding:"omitempty"`             // 투표목록
	PostFileList      []bmlmafiacart.PostFileForPostReg         `json:"post_file_list" binding:"omitempty"`        //게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` //게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         //본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     //댓글공개여부
	ComentWrtgYn      string                                    `json:"comment_writing_fg" binding:"required"`     // 댓글작성여부
}
type PostRegistrationReply struct {
	BrdNo    string `json:"board_number"`    //게시판번호
	BrdTypCd string `json:"board_type_code"` //게시판유형코드
	BltnNo   string `json:"bulletin_number"` //게시번호

	DbmlCart                 *dbmlmafiacart.Cart
	DbmlCartBrd              *dbmlmafiacart.CartBrd
	DbmlCartBrdAuthInfo      *dbmlmafiacart.CartBrdAuthInfo
	DbmlCartPost             *dbmlmafiacart.CartPost
	DbmlMmbNtryCartInfo      *dbmlmafiacart.MmbNtryCartInfo
	DbmlMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo
	DbmlCartMmbGrd           *dbmlmafiacart.CartMmbGrd
	DbmlSscrpPlan            *dbmlmafiassc.SscrpPlan
	DbmlSscrpPmtInfo         *dbmlmafiassc.SscrpPmtInfo
}

// PostRegistRollbackData 롤백시 IsMovedFiles 참일 때, 이미 최종 목적 디렉토리에 옮겨진 것을 임시 디렉토리로 옮겨야 함. PostDestFilePaths -> PostTempFilePaths
type PostRegistRollbackData struct {
	IsMovedFiles     bool              // 파일이 이동됨. 그러므로 롤백시 참이면 파일을 롤백해야 함.
	FileRollbackDirs map[string]string // 게시물 첨부파일, 투표 첨부파일 등의 롤백시 필요한 원본/목적 디렉토리 목록. 키=임시디렉토리, 값=목적디렉토리
}

// PostEditReq 게시물 등록 요청
type PostEditReq struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          //회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           //카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           //게시판번호
	BltnNo            string                                    `json:"bulletin_number" binding:"required"`        // 게시번호
	PostTitle         string                                    `json:"post_title" binding:"required"`             // 게시물제목
	PostCtt           string                                    `json:"post_contents" binding:"required"`          //게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       //파일첨부여부
	PostFileList      []bmlmafiacart.PostFileForPostChg         `json:"post_file_list" binding:"omitempty"`        //게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` //게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         //본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     //댓글공개여부
	ComentWrtgYn      string                                    `json:"comment_writing_fg" binding:"required"`     // 댓글작성여부
}
type PostEditReply struct {
	BrdNo    string `json:"board_number"`    //게시판번호
	BrdTypCd string `json:"board_type_code"` //게시판유형코드
	BltnNo   string `json:"bulletin_number"` //게시번호

	IsMovedFiles bool

	DbmlCart                 *dbmlmafiacart.Cart
	DbmlCartBrd              *dbmlmafiacart.CartBrd
	DbmlCartBrdAuthInfo      *dbmlmafiacart.CartBrdAuthInfo
	DbmlCartPost             *dbmlmafiacart.CartPost
	DbmlMmbNtryCartInfo      *dbmlmafiacart.MmbNtryCartInfo
	DbmlMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo
	DbmlCartMmbGrd           *dbmlmafiacart.CartMmbGrd
	DbmlSscrpPlan            *dbmlmafiassc.SscrpPlan
	DbmlSscrpPmtInfo         *dbmlmafiassc.SscrpPmtInfo
}

// SscrpPostRegReq "SSC-02-002	구독 게시물 등록 요청"
type SscrpPostRegReq struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          //회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           //카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           //게시판번호
	PostCtt           string                                    `json:"post_contents" binding:"required"`          //게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       //파일첨부여부
	PostFileList      []bmlmafiacart.PostFileForPostReg         `json:"post_file_list" binding:"omitempty"`        //게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` //게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         //본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     //댓글공개여부
}
type SscrpPostRegReply struct {
	BrdNo    string `json:"board_number"`    //게시판번호
	BrdTypCd string `json:"board_type_code"` //게시판유형코드
	BltnNo   string `json:"bulletin_number"` //게시번호
}
type PostSscrpPlanList4SscrpPostRegReq struct {
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` //구독플랜번호
}

// SscrpPostChgReq "SSC-02-003	구독 게시물 수정 요청"
type SscrpPostChgReq struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          //회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           //카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           //게시판번호
	BltnNo            string                                    `json:"bulletin_number" binding:"required"`        //게시번호
	PostCtt           string                                    `json:"post_contents" binding:"required"`          //게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       //파일첨부여부
	PostFileList      []bmlmafiacart.PostFileForPostChg         `json:"post_file_list" binding:"omitempty"`        //게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` //게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         //본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     //댓글공개여부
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
	SscrpBrdList []SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply `json:"subscrp_board_list"` //구독게시판목록
}
type SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply struct {
	BrdNo     string `json:"board_number"`      //게시판번호
	BrdNm     string `json:"board_name"`        //게시판명
	BrdTypCd  string `json:"board_type_code"`   //게시판유형코드
	BrdBkmkYn string `json:"board_bookmark_fg"` //게시판즐겨찾기여부
}

// SscrpPostCpySscrpBrdListInqReq SSC-02-008 구독 게시물 복사 구독 게시판 목록 조회
type SscrpPostCpySscrpBrdListInqReq struct {
	MmbNo         string `json:"member_number" binding:"required"`                //회원번호
	CartNo        string `json:"cartl_number" binding:"required"`                 //카르텔번호
	CurSscrpBrdNo string `json:"current_subscrp_board_number" binding:"required"` //현재구독게시판번호
}
type SscrpPostCpySscrpBrdListInqReply struct {
	SscrpBrdList []SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply `json:"subscrp_board_list"` //구독게시판목록
}

// SscrpPostComentListInqReq "SSC-03-001	구독 게시물 댓글 목록 조회"
type SscrpPostComentListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`   //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo     string `json:"bulletin_number" binding:"required"` //게시번호
	PageNo     int64  `json:"page_number" binding:"required"`     //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`      //페이지당출력레코드수
}
type SscrpPostComentListInqReply struct {
	ComentList []bmlmafiacart.ComentForPostInfoInq `json:"comment_list"` //댓글목록
}

// SscrpPostComentInfoInqReq "SSC-03-002	구독 게시물 댓글 정보 조회"
type SscrpPostComentInfoInqReq struct {
	MmbNo    string `json:"member_number" binding:"required"`   //회원번호
	CartNo   string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo   string `json:"bulletin_number" binding:"required"` //게시번호
	ComentNo string `json:"comment_number" binding:"required"`  //댓글번호
}
type SscrpPostComentInfoInqReply = bmlmafiacart.ComentForPostInfoInq
