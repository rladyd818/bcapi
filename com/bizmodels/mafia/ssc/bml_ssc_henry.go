package ssc

import (
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"database/sql"
	"time"
)

// SscrpBrdRegReq SSC-01-001 구독 게시판 등록 요청
type SscrpBrdRegReq struct {
	MmbNo                   string `json:"member_number" binding:"required"`                              // 회원번호
	CartNo                  string `json:"cartl_number" binding:"required"`                               // 카르텔번호
	BrdNm                   string `json:"board_name" binding:"required"`                                 // 게시판명
	BrdRlseYn               string `json:"board_release_fg" binding:"required"`                           // 게시판공개여부
	AdminSscrpBrdMgntAuthYn string `json:"admin_subscrp_board_mangement_authority_fg" binding:"required"` // 운영자구독게시판관리권한여부
}
type SscrpBrdRegReply struct {
	BrdNo string `json:"board_number"` // 게시판번호
}

// SscrpBrdChgReq SSC-01-002 구독 게시판 수정 요청
type SscrpBrdChgReq struct {
	MmbNo                   string `json:"member_number" binding:"required"`                              // 회원번호
	CartNo                  string `json:"cartl_number" binding:"required"`                               // 카르텔번호
	BrdNo                   string `json:"board_number" binding:"required"`                               // 게시판번호
	BrdNm                   string `json:"board_name" binding:"required"`                                 // 게시판명
	BrdRlseYn               string `json:"board_release_fg" binding:"required"`                           // 게시판공개여부
	AdminSscrpBrdMgntAuthYn string `json:"admin_subscrp_board_mangement_authority_fg" binding:"required"` // 운영자구독게시판관리권한여부
}
type SscrpBrdChgReply struct {
	BrdNo string `json:"board_number"` // 게시판번호
}

// SscrpBrdDelReq SSC-01-003 구독 게시판 삭제 요청
type SscrpBrdDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  // 게시판번호
}
type SscrpBrdDelReply struct {
}

// PostInquiryReply 게시물 정보조회 응답 통합
type PostInquiryReply struct {
	BrdNo                   string                                    `json:"board_number"`                        // 게시판번호
	BrdTypCd                string                                    `json:"board_type_code"`                     // 게시판유형코드
	BltnNo                  string                                    `json:"bulletin_number"`                     // 게시번호
	PostCtt                 string                                    `json:"post_contents"`                       // 게시물내용
	PostMmbNo               string                                    `json:"post_member_number"`                  // 게시물회원번호
	PostMmbStCd             string                                    `json:"post_member_state_code"`              // 게시회원상태코드
	PostMmbProfNftCrdImgUrl string                                    `json:"post_member_profle_nft_card_img_url"` // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                                    `json:"post_member_nickname"`                // 게시물회원닉네임
	PostRegdt               string                                    `json:"post_registdate"`                     // 게시물등록일
	FileApndYn              string                                    `json:"file_appendix_fg"`                    // 파일첨부여부
	VotYn                   string                                    `json:"vote_fg"`                             // 투표여부
	FileTotCnt              int64                                     `json:"file_tot_count"`                      // 파일총수
	ComentTotCnt            int64                                     `json:"comment_tot_count"`                   // 댓글총수
	ComentWrtgYn            string                                    `json:"comment_writing_fg"`                  // 댓글작성여부
	VotPtcnPpleCnt          int64                                     `json:"vote_participation_people_count"`     // 투표참여인원수
	PostFileList            []bmlmafiacart.PostFileForPostInfoInqV120 `json:"post_file_list"`                      // 게시물파일목록
	VotInfo                 bmlmafiacart.VotInfoForPostInfoInq        `json:"vote_info"`                           // 투표정보
	VotList                 []bmlmafiacart.VotItemForPostInfoInq      `json:"vote_list"`                           // 투표목록
	SymptyList              []bmlmafiacart.SymptyForPostInfoInq       `json:"sympaty_list"`                        // 공감목록
	ComentList              []bmlmafiacart.ComentForPostInfoInq       `json:"comment_list"`
	PostSscrpPlanList       []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list"` // 게시물구독플랜목록                       // 댓글목록

	BdyRlseYn    string `json:"bdy_release_fg"`     // 본문공개여부
	ComentRlseYn string `json:"comment_release_fg"` // 댓글공개여부
}

// SscrpPostInfoInqReq "SSC-02-001	구독 게시물 정보 조회"
type SscrpPostInfoInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type SscrpPostInfoInqReply struct {
	BrdNo                   string `json:"board_number"`                        // 게시판번호
	BrdTypCd                string `json:"board_type_code"`                     // 게시판유형코드
	BltnNo                  string `json:"bulletin_number"`                     // 게시번호
	PostCtt                 string `json:"post_contents"`                       // 게시물내용
	PostMmbNo               string `json:"post_member_number"`                  // 게시물회원번호
	PostMmbStCd             string `json:"post_member_state_code"`              // 게시물회원상태코드
	PostMmbProfNftCrdImgUrl string `json:"post_member_profle_nft_card_img_url"` // 게시물회원프로필NFT카드이미지URL
	PostMmbNick             string `json:"post_member_nickname"`                // 게시물회원닉네임
	PostRegdt               string `json:"post_registdate"`                     // 게시물등록일
	FileApndYn              string `json:"file_appendix_fg"`                    // 파일첨부여부
	FileTotCnt              int64  `json:"file_tot_count"`                      // 파일총수
	ComentTotCnt            int64  `json:"comment_tot_count"`                   // 댓글총수
	ComentWrtgYn            string `json:"comment_writing_fg"`                  // 댓글작성여부

	PostFileList      []bmlmafiacart.PostFileForPostInfoInqV120 `json:"post_file_list"`         // 게시물파일목록
	SymptyList        []bmlmafiacart.SymptyForPostInfoInq       `json:"sympaty_list"`           // 공감목록
	ComentList        []bmlmafiacart.ComentForPostInfoInq       `json:"comment_list"`           // 댓글목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list"` // 게시물구독플랜목록

	BdyRlseYn    string `json:"bdy_release_fg"`     // 본문공개여부
	ComentRlseYn string `json:"comment_release_fg"` // 댓글공개여부

	MmbPostSscrpYn                    string                                 `json:"member_post_subscrp_fg"` //회원게시물구독여부
	bmlmafiacart.MmbPostSscrpPlanInfo `json:"member_post_subscrp_plan_info"` //회원게시물구독플랜정보
}
type PostSscrpPlanList4SscrpPostInfoInqReply struct {
	SscrpPlanNo string `json:"subscrp_plan_number"` // 구독플랜번호
}
type SscrpPostInfo4SscrpPostInfoInq struct {
	bmlmafiacart.PostInfoForPostInfoInqV110
	VotInfo          bmlmafiacart.VotInfoForPostInfoInq   `json:"vote_info"`                                                    // 투표정보
	VotList          []bmlmafiacart.VotItemForPostInfoInq `json:"vote_list"`                                                    // 투표목록
	SscrpPostInqYn   string                               `json:"subscrp_post_inquiry_fg" gorm:"column:sscrp_post_inq_yn"`      // 구독게시물조회여부
	SscrpComentInqYn string                               `json:"subscrp_comment_inquiry_fg" gorm:"column:sscrp_coment_inq_yn"` // 구독댓글조회여부
}

// PostRegistrationReq 게시물 등록 요청
type PostRegistrationReq struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           // 게시판번호
	PostTitle         string                                    `json:"post_title" binding:"required"`             // 게시물제목
	PostCtt           string                                    `json:"post_contents" binding:"required"`          // 게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       // 파일첨부여부
	VotYn             string                                    `json:"vote_fg" binding:"required"`                // 투표여부
	VotInfo           bmlmafiacart.VotInfoForPostReg            `json:"vote_info" binding:"omitempty"`             // 투표정보
	VotList           []bmlmafiacart.VotForPostReg              `json:"vote_list" binding:"omitempty"`             // 투표목록
	PostFileList      []bmlmafiacart.PostFileForPostRegV120     `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` // 게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         // 본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     // 댓글공개여부
	ComentWrtgYn      string                                    `json:"comment_writing_fg" binding:"required"`     // 댓글작성여부
}

// PostRegistrationReqV130 게시물 등록 요청
type PostRegistrationReqV130 struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           // 게시판번호
	PrtsPostNo        string                                    `json:"parents_post_number" binding:"omitempty"`   //부모게시물번호
	PostLvl           int64                                     `json:"post_level" binding:"required"`             //게시물레벨
	CtgrCd            string                                    `json:"catgy_code" binding:"required"`             //카테고리코드
	PostTitle         string                                    `json:"post_title" binding:"required"`             // 게시물제목
	PostCtt           string                                    `json:"post_contents" binding:"required"`          // 게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       // 파일첨부여부
	VotYn             string                                    `json:"vote_fg" binding:"required"`                // 투표여부
	VotInfo           bmlmafiacart.VotInfoForPostReg            `json:"vote_info" binding:"omitempty"`             // 투표정보
	VotList           []bmlmafiacart.VotForPostReg              `json:"vote_list" binding:"omitempty"`             // 투표목록
	PostFileList      []bmlmafiacart.PostFileForPostRegV130     `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` // 게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         // 본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     // 댓글공개여부
	ComentWrtgYn      string                                    `json:"comment_writing_fg" binding:"required"`     // 댓글작성여부
}
type PostRegistrationReply struct {
	BrdNo    string `json:"board_number"`    // 게시판번호
	BrdTypCd string `json:"board_type_code"` // 게시판유형코드
	BltnNo   string `json:"bulletin_number"` // 게시번호

	DbmlCart                 *dbmlmafiacart.Cart
	DbmlCartBrd              *dbmlmafiacart.CartBrd
	DbmlCartBrdAuthInfo      *dbmlmafiacart.CartBrdAuthInfo
	DbmlCartPost             *dbmlmafiacart.CartPost
	DbmlMmbNtryCartInfo      *dbmlmafiacart.MmbNtryCartInfo
	DbmlMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo
	DbmlCartMmbGrd           *dbmlmafiacart.CartMmbGrd
	DbmlSscrpPlan            *dbmlmafiassc.SscrpPlan
	DbmlMmbSscrpPlan         *dbmlmafiassc.MmbSscrpPlan
}
type PostRegistrationForStreamingReply struct {
	BrdNo             string                                             `json:"board_number"`           // 게시판번호
	BrdTypCd          string                                             `json:"board_type_code"`        // 게시판유형코드
	BltnNo            string                                             `json:"bulletin_number"`        // 게시번호
	PrtsPostNo        string                                             `json:"parents_post_number"`    //부모게시물번호
	PostLvl           int64                                              `json:"post_level"`             //게시물레벨
	CtgrCd            string                                             `json:"catgy_code"`             //카테고리코드
	SrtSeq            int64                                              `json:"sort_seqen"`             //정렬순서
	StrmVideoFileList []bmlmafiacart.StrmVideoFileList4ShtplPostRegReply `json:"stremg_video_file_list"` // 스트리밍동영상파일목록

	DbmlCart                 *dbmlmafiacart.Cart
	DbmlCartBrd              *dbmlmafiacart.CartBrd
	DbmlCartBrdAuthInfo      *dbmlmafiacart.CartBrdAuthInfo
	DbmlCartPost             *dbmlmafiacart.CartPost
	DbmlMmbNtryCartInfo      *dbmlmafiacart.MmbNtryCartInfo
	DbmlMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo
	DbmlCartMmbGrd           *dbmlmafiacart.CartMmbGrd
	DbmlSscrpPlan            *dbmlmafiassc.SscrpPlan
	DbmlMmbSscrpPlan         *dbmlmafiassc.MmbSscrpPlan
}

// SscrpPostRegReq "SSC-02-002	구독 게시물 등록 요청"
type SscrpPostRegReq struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           // 게시판번호
	PostCtt           string                                    `json:"post_contents" binding:"required"`          // 게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       // 파일첨부여부
	PostFileList      []bmlmafiacart.PostFileForPostRegV120     `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` // 게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         // 본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     // 댓글공개여부
}
type SscrpPostRegReqV110 struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           // 게시판번호
	PostCtt           string                                    `json:"post_contents" binding:"required"`          // 게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       // 파일첨부여부
	PostFileList      []bmlmafiacart.PostFileForPostRegV130     `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` // 게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         // 본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     // 댓글공개여부
}
type SscrpPostRegReply struct {
	BrdNo    string `json:"board_number"`    // 게시판번호
	BrdTypCd string `json:"board_type_code"` // 게시판유형코드
	BltnNo   string `json:"bulletin_number"` // 게시번호
}
type SscrpPostRegReplyV110 struct {
	BrdNo             string                                             `json:"board_number"`           // 게시판번호
	BrdTypCd          string                                             `json:"board_type_code"`        // 게시판유형코드
	BltnNo            string                                             `json:"bulletin_number"`        // 게시번호
	StrmVideoFileList []bmlmafiacart.StrmVideoFileList4ShtplPostRegReply `json:"stremg_video_file_list"` // 스트리밍동영상파일목록
}
type PostSscrpPlanList4SscrpPostRegReq struct {
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` // 구독플랜번호
}

// PostEditReq 게시물 수정 요청
type PostEditReq struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           // 게시판번호
	BltnNo            string                                    `json:"bulletin_number" binding:"required"`        // 게시번호
	PostTitle         string                                    `json:"post_title" binding:"required"`             // 게시물제목
	PostCtt           string                                    `json:"post_contents" binding:"required"`          // 게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       // 파일첨부여부
	PostFileList      []bmlmafiacart.PostFileForPostChgV120     `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` // 게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         // 본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     // 댓글공개여부
	ComentWrtgYn      string                                    `json:"comment_writing_fg" binding:"required"`     // 댓글작성여부
}

// PostEditReq 게시물 수정 요청
type PostEditReqV130 struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           // 게시판번호
	BltnNo            string                                    `json:"bulletin_number" binding:"required"`        // 게시번호
	PostTitle         string                                    `json:"post_title" binding:"required"`             // 게시물제목
	PostCtt           string                                    `json:"post_contents" binding:"required"`          // 게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       // 파일첨부여부
	PostFileList      []bmlmafiacart.PostFileForPostChgV130     `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` // 게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         // 본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     // 댓글공개여부
	ComentWrtgYn      string                                    `json:"comment_writing_fg" binding:"required"`     // 댓글작성여부
}
type PostEditReply struct {
	BrdNo    string `json:"board_number"`    // 게시판번호
	BrdTypCd string `json:"board_type_code"` // 게시판유형코드
	BltnNo   string `json:"bulletin_number"` // 게시번호

	IsMovedFiles bool

	DbmlCart                 *dbmlmafiacart.Cart
	DbmlCartBrd              *dbmlmafiacart.CartBrd
	DbmlCartBrdAuthInfo      *dbmlmafiacart.CartBrdAuthInfo
	DbmlCartPost             *dbmlmafiacart.CartPost
	DbmlMmbNtryCartInfo      *dbmlmafiacart.MmbNtryCartInfo
	DbmlMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo
	DbmlCartMmbGrd           *dbmlmafiacart.CartMmbGrd
	DbmlSscrpPlan            *dbmlmafiassc.SscrpPlan
	DbmlMmbSscrpPlan         *dbmlmafiassc.MmbSscrpPlan
}
type PostEditForStreamingReply struct {
	BrdNo             string                                             `json:"board_number"`           // 게시판번호
	BrdTypCd          string                                             `json:"board_type_code"`        // 게시판유형코드
	BltnNo            string                                             `json:"bulletin_number"`        // 게시번호
	PrtsPostNo        string                                             `json:"parents_post_number"`    //부모게시물번호
	PostLvl           int64                                              `json:"post_level"`             //게시물레벨
	CtgrCd            string                                             `json:"catgy_code"`             //카테고리코드
	SrtSeq            int64                                              `json:"sort_seqen"`             //정렬순서
	StrmVideoFileList []bmlmafiacart.StrmVideoFileList4ShtplPostRegReply `json:"stremg_video_file_list"` // 스트리밍동영상파일목록

	IsMovedFiles bool

	DbmlCart                 *dbmlmafiacart.Cart
	DbmlCartBrd              *dbmlmafiacart.CartBrd
	DbmlCartBrdAuthInfo      *dbmlmafiacart.CartBrdAuthInfo
	DbmlCartPost             *dbmlmafiacart.CartPost
	DbmlMmbNtryCartInfo      *dbmlmafiacart.MmbNtryCartInfo
	DbmlMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo
	DbmlCartMmbGrd           *dbmlmafiacart.CartMmbGrd
	DbmlSscrpPlan            *dbmlmafiassc.SscrpPlan
	DbmlMmbSscrpPlan         *dbmlmafiassc.MmbSscrpPlan
}

// SscrpPostChgReq "SSC-02-003	구독 게시물 수정 요청"
type SscrpPostChgReq struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           // 게시판번호
	BltnNo            string                                    `json:"bulletin_number" binding:"required"`        // 게시번호
	PostCtt           string                                    `json:"post_contents" binding:"required"`          // 게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       // 파일첨부여부
	PostFileList      []bmlmafiacart.PostFileForPostChgV120     `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` // 게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         // 본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     // 댓글공개여부
}
type SscrpPostChgReqV110 struct {
	MmbNo             string                                    `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                    `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                    `json:"board_number" binding:"required"`           // 게시판번호
	BltnNo            string                                    `json:"bulletin_number" binding:"required"`        // 게시번호
	PostCtt           string                                    `json:"post_contents" binding:"required"`          // 게시물내용
	FileApndYn        string                                    `json:"file_appendix_fg" binding:"required"`       // 파일첨부여부
	PostFileList      []bmlmafiacart.PostFileForPostChgV130     `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	PostSscrpPlanList []PostSscrpPlanList4SscrpPostInfoInqReply `json:"post_subscrp_plan_list" binding:"required"` // 게시물구독플랜목록
	BdyRlseYn         string                                    `json:"bdy_release_fg" binding:"required"`         // 본문공개여부
	ComentRlseYn      string                                    `json:"comment_release_fg" binding:"required"`     // 댓글공개여부
}
type SscrpPostChgReply struct {
	BrdNo    string `json:"board_number"`    // 게시판번호
	BrdTypCd string `json:"board_type_code"` // 게시판유형코드
	BltnNo   string `json:"bulletin_number"` // 게시번호
}
type SscrpPostChgReplyV110 struct {
	BrdNo             string                                             `json:"board_number"`           // 게시판번호
	BrdTypCd          string                                             `json:"board_type_code"`        // 게시판유형코드
	BltnNo            string                                             `json:"bulletin_number"`        // 게시번호
	StrmVideoFileList []bmlmafiacart.StrmVideoFileList4ShtplPostRegReply `json:"stremg_video_file_list"` // 스트리밍동영상파일목록
}

// SscrpPostDelReq "SSC-02-004	구독 게시물 삭제 요청"
type SscrpPostDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type SscrpPostDelReply struct {
}

// SscrpPostMvgReq "SSC-02-005	구독 게시물 이동 요청"
type SscrpPostMvgReq struct {
	MmbNo         string `json:"member_number" binding:"required"`               // 회원번호
	CartNo        string `json:"cartl_number" binding:"required"`                // 카르텔번호
	BrdNo         string `json:"board_number" binding:"required"`                // 게시판번호
	BltnNo        string `json:"bulletin_number" binding:"required"`             // 게시번호
	MvgSscrpBrdNo string `json:"moving_subscrp_board_number" binding:"required"` // 이동구독게시판번호
}
type SscrpPostMvgReply struct {
	MvgSscrpBrdNo string `json:"moving_subscrp_board_number"` // 이동구독게시판번호
	MvgBrdTypCd   string `json:"moving_board_type_code"`      // 이동게시판유형코드
	BltnNo        string `json:"bulletin_number"`             // 게시번호
}

// SscrpPostApndFileDelReq SSC-02-006 구독 게시물 첨부파일 삭제 요청
type SscrpPostApndFileDelReq = bmlmafiacart.PostApndFileDelReq
type SscrpPostApndFileDelReply = SscrpPostInfoInqReply

// SscrpPostApndFileDnldReq "SSC-02-006	구독 게시글 첨부파일 다운로드"
type SscrpPostApndFileDnldReq struct {
	MmbNo        string `form:"member_number" binding:"required"`            // 회원번호
	FileUpldCd   string `form:"file_upload_code" binding:"required"`         // 파일업로드코드
	CartNo       string `form:"cartl_number" binding:"required"`             // 카르텔번호
	BrdNo        string `form:"board_number" binding:"required"`             // 게시판번호
	BltnNo       string `form:"bulletin_number" binding:"required"`          // 게시번호
	ApndFileDvCd string `form:"appendix_file_div_code" binding:"required"`   // 첨부파일구분코드
	ImgResolCd   string `form:"img_resolu_code" binding:"required"`          // 이미지해상도코드
	ImgPyDvCd    string `form:"img_pay_div_code" binding:"required"`         // 이미지유료구분코드
	FilePatIdx   int64  `form:"file_partial_indexnumber" binding:"required"` // 파일분할순번
	ApndFileNm   string `form:"appendix_file_name" binding:"required"`       // 첨부파일명
}

// SscrpBltnatclMvgSscrpBrdListInqReq SSC-02-007 구독 게시글 이동 구독 게시판 목록 조회
type SscrpBltnatclMvgSscrpBrdListInqReq struct {
	MmbNo         string `json:"member_number" binding:"required"`                // 회원번호
	CartNo        string `json:"cartl_number" binding:"required"`                 // 카르텔번호
	CurSscrpBrdNo string `json:"current_subscrp_board_number" binding:"required"` // 현재구독게시판번호
}
type SscrpBltnatclMvgSscrpBrdListInqReply struct {
	SscrpBrdList []SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply `json:"subscrp_board_list"` // 구독게시판목록
}
type SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply struct {
	BrdNo     string `json:"board_number"`      // 게시판번호
	BrdNm     string `json:"board_name"`        // 게시판명
	BrdTypCd  string `json:"board_type_code"`   // 게시판유형코드
	BrdBkmkYn string `json:"board_bookmark_fg"` // 게시판즐겨찾기여부
}

// SscrpPostCpySscrpBrdListInqReq SSC-02-008 구독 게시물 복사 구독 게시판 목록 조회
type SscrpPostCpySscrpBrdListInqReq struct {
	MmbNo         string `json:"member_number" binding:"required"`                // 회원번호
	CartNo        string `json:"cartl_number" binding:"required"`                 // 카르텔번호
	CurSscrpBrdNo string `json:"current_subscrp_board_number" binding:"required"` // 현재구독게시판번호
}
type SscrpPostCpySscrpBrdListInqReply struct {
	SscrpBrdList []SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply `json:"subscrp_board_list"` // 구독게시판목록
}

// SscrpPostApndFileUrlDnldReq "SSC-02-009	구독 게시글 첨부파일 Url 다운로드"
type SscrpPostApndFileUrlDnldReq struct {
	MmbNo        string `form:"member_number" binding:"required"`          // 회원번호
	CartNo       string `form:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo        string `form:"board_number" binding:"required"`           // 게시판번호
	BltnNo       string `form:"bulletin_number" binding:"required"`        // 게시번호
	ApndFileDvCd string `form:"appendix_file_div_code" binding:"required"` // 첨부파일구분코드
	ApndFileUrl  string `form:"appendix_file_url" binding:"required"`      // 첨부파일URL
	ImgPyDvCd    string `form:"img_pay_div_code" binding:"required"`       // 이미지유료구분코드
}

// SscrpPostVideoStrmHeadrReq SSC-02-012 구독 게시물 동영상 스트리밍 헤더 요청
type SscrpPostVideoStrmHeadrReq struct {
	MmbNo           string `json:"member_number" binding:"required"`                  //회원번호
	CartNo          string `json:"cartl_number" binding:"required"`                   //카르텔번호
	BrdNo           string `json:"board_number" binding:"required"`                   //게시판번호
	BltnNo          string `json:"bulletin_number" binding:"required"`                //게시번호
	PostApndFileIdx int64  `json:"post_appendix_file_indexnumber" binding:"required"` //게시물첨부파일순번
}
type SscrpPostVideoStrmHeadrReply struct {
}

// SscrpPostComentListInqReq "SSC-03-001	구독 게시물 댓글 목록 조회"
type SscrpPostComentListInqReq = bmlmafiacart.PostComentListInqReq
type SscrpPostComentListInqReply struct {
	ComentList  []bmlmafiacart.ComentForPostComentListInq `json:"comment_list"`    // 댓글목록
	PostSscrpYn string                                    `json:"post_subscrp_fg"` // 게시물구독여부
}

// SscrpPostComentInfoInqReq "SSC-03-002	구독 게시물 댓글 정보 조회"
// swagger:model SscrpPostComentInfoInqReq
type SscrpPostComentInfoInqReq = bmlmafiacart.PostComentInfoInqReq
type SscrpPostComentInfoInqReply struct {
	bmlmafiacart.PostComentInfoInqReply
	PostSscrpYn string `json:"post_subscrp_fg"` // 게시물구독여부
}

type PostSscrpPlans struct {
	CartPostRegId     string          `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` // 카르텔게시물등록ID
	CartBrdRegId      string          `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"` // 카르텔게시판등록ID
	PrtsCartPostRegId string          `json:"parents_cartl_post_reg_id" gorm:"column:prts_cart_post_reg_id"` // 부모카르텔게시물등록ID
	PostLvl           int64           `json:"post_level" gorm:"column:post_lvl"`                             // 게시물레벨
	MmbRegId          string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                        // 회원등록ID
	BltnNo            string          `json:"bulletin_number" gorm:"column:bltn_no"`                         // 게시번호
	Title             *sql.NullString `json:"title" gorm:"column:title"`                                     // 제목
	Ctt               string          `json:"contents" gorm:"column:ctt"`                                    // 내용
	PostStCd          string          `json:"post_state_code" gorm:"column:post_st_cd"`                      // 게시물상태코드
	FileApndYn        string          `json:"file_appendix_fg" gorm:"column:file_apnd_yn"`                   // 파일첨부여부
	VotYn             string          `json:"vote_fg" gorm:"column:vot_yn"`                                  // 투표여부
	FileTotCnt        int64           `json:"file_tot_count" gorm:"column:file_tot_cnt"`                     // 파일총수
	ComentTotCnt      int64           `json:"comment_tot_count" gorm:"column:coment_tot_cnt"`                // 댓글총수
	ComentWrtgYn      string          `json:"comment_writing_fg" gorm:"column:coment_wrtg_yn"`               // 댓글작성여부
	SscrpPostInqYn    string          `json:"subscrp_post_inquiry_fg" gorm:"column:sscrp_post_inq_yn"`       // 구독게시물조회여부
	SscrpComentInqYn  string          `json:"subscrp_comment_inquiry_fg" gorm:"column:sscrp_coment_inq_yn"`  // 구독댓글조회여부
	Regdt             time.Time       `json:"registdate" gorm:"column:regdt"`                                // 등록일
	Regr              string          `json:"regusr" gorm:"column:regr"`                                     // 등록자
	Moddt             sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                   // 수정일
	Modifr            sql.NullString  `json:"modusr" gorm:"column:modifr"`                                   // 수정자

	// CartPostRegId  string    `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"`    //카르텔게시물등록ID
	SscrpPlanRegId string    `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` // 구독플랜등록ID
	PostPlanRegdt  time.Time `json:"registdate" gorm:"column:regdt"`                                   // 등록일
	PostPlanRegr   string    `json:"regusr" gorm:"column:regr"`                                        // 등록자

	// SscrpPlanRegId string       `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	CartRegId      string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                 // 카르텔등록ID
	SscrpPlanNo    string       `json:"subscrp_plan_number" gorm:"column:sscrp_plan_no"`        // 구독플랜번호
	SscrpPlanNm    string       `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`          // 구독플랜명
	SscrpPlanDestn string       `json:"subscrp_plan_desctn" gorm:"column:sscrp_plan_destn"`     // 구독플랜설명
	SscrpPlanLvl   int64        `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`        // 구독플랜레벨
	SscrpPlanStCd  string       `json:"subscrp_plan_state_code" gorm:"column:sscrp_plan_st_cd"` // 구독플랜상태코드
	SscrpMmsCnt    int64        `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`       // 구독개월수
	SscrpAmt       int64        `json:"subscrp_amount" gorm:"column:sscrp_amt"`                 // 구독금액
	PlanRegdt      time.Time    `json:"registdate" gorm:"column:regdt"`                         // 등록일
	PlanRegr       string       `json:"regusr" gorm:"column:regr"`                              // 등록자
	PlanModdt      sql.NullTime `json:"moddate" gorm:"column:moddt"`                            // 수정일
	PlanModifr     string       `json:"modusr" gorm:"column:modifr"`                            // 수정자
}
