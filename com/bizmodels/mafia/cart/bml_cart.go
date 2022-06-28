package cart

import bmlcommon "bcapi/com/bizmodels/common"

// CartRegReq : 카르텔등록요청
type CartRegReq struct {
	MmbNo        string `json:"member_number" binding:"required"`          //회원번호
	CartNm       string `json:"cartl_name" binding:"required"`             //카르텔명
	CartDestn    string `json:"cartl_desctn" binding:"required"`           //카르텔설명
	NtryApvYn    string `json:"entry_approval_fg" binding:"required"`      //가입승인여부
	CncrnSphrCd  string `json:"concern_sphere_code" binding:"required"`    //관심분야코드
	CartTmpRegId string `json:"cartl_temporary_reg_id" binding:"required"` //카르텔임시등록ID
}

// MaxCartNoInfo : MAX CART NO
type MaxCartNoInfo struct {
	MaxCartNo string `json:"max_cartl_number" gorm:"column:cart_no"` //카르텔번호
}

// BossListInquiryReq 보스 목록 조회
type BossListInquiryReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type BossListInquiryReply struct {
	BosList  []BossInfo             `json:"boss_list"` //보스목록
	PageInfo bmlcommon.PageDtlsInfo `json:"page_info"` //페이지정보
}
type BossInfo struct {
	MmbNo string `json:"member_number"` //회원번호
	MmbNm string `json:"member_name"`   //회원명
}

// CartlConcernListInquiryReq 카르텔 관심사 목록 조회
type CartlConcernListInquiryReq struct {
}
type CartlConcernListInquiryReply struct {
}

// CartlOpenApprovalProcessReq 카르텔 개설 승인 처리
type CartlOpenApprovalProcessReq struct {
}
type CartlOpenApprovalProcessReply struct {
}

// CartlMainInfoInquiryReq 카르텔 메인 정보 조회
type CartlMainInfoInquiryReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartlMainInfoInquiryReply struct {
	RcmdCartSummaryList []RcmdCartSummaryList `json:"recom_cartl_list"`  //추천카르텔목록
	MmbCartList         []MmbCartList         `json:"member_cartl_list"` //회원카르텔목록
}
type RcmdCartSummaryList struct {
	CartNo     string `json:"cartl_number"`  //카르텔번호
	CartImgUrl string `json:"cartl_img_url"` //카르텔이미지URL
	CartNm     string `json:"cartl_name"`    //카르텔명
}
type MmbCartList struct {
	RcmdCartSummaryList
	CartNtryStCd string `json:"cartl_entry_state_code"` //카르텔가입상태코드
	CartNtryStNm string `json:"cartl_entry_state_name"` //카르텔가입상태명
}

// RecomCartlListInquiryReq 추천 카르텔 목록 조회
type RecomCartlListInquiryReq struct {
	CartlMainInfoInquiryReq
	bmlcommon.PageInfoReq
}
type RecomCartlListInquiryReply struct {
	RcmdCartList           `json:"recom_cartl_list"` //추천카르텔목록
	bmlcommon.PageDtlsInfo `json:"page_info"`        //페이지정보
}
type RcmdCartList struct {
	RcmdCartSummaryList
	AllAtclCnt string `json:"all_articles_count"` //전체글수
	NpotCnt    string `json:"nwpost_count"`       //새글수
	NtryApvYn  string `json:"entry_approval_fg"`  //가입승인여부
}

// CartlMainEntryRequestReq 카르텔 가입 요청
type CartlMainEntryRequestReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}
type CartlMainEntryRequestReply struct {
	NtryApvYn string `json:"entry_approval_fg"` //가입승인여부
}

// CartlInfoInquiryReq 카르텔 정보 조회
type CartlInfoInquiryReq struct {
	CartlMainEntryRequestReq
}
type CartlInfoInquiryReply struct {
	NotiMttrList []NotiMttrList `json:"notice_mttrs_list" binding:"omitempty"` //공지사항목록
	PostList     []PostList     `json:"post_list" binding:"omitempty"`         //게시물목록
}

// NotiMttrList 공지사항목록
type NotiMttrList struct {
	MmbImgUrl    string         `json:"member_img_url" binding:"required"`  //회원이미지URL
	BltnNo       string         `json:"bulletin_number" binding:"required"` //게시번호
	Title        string         `json:"title" binding:"required"`           //제목
	PostFileList []PostFileList `json:"post_file_list" binding:"omitempty"` //게시물파일목록
}

// PostList 게시물목록
type PostList struct {
	BltnNo       string         `json:"bulletin_number" binding:"required"` //게시번호
	Title        string         `json:"title" binding:"required"`           //제목
	SymptyCnt    string         `json:"sympaty_count" binding:"required"`   //공감수
	ComentCnt    string         `json:"comment_count" binding:"required"`   //댓글수
	Regdt        string         `json:"registdate" binding:"required"`      //등록일
	PostFileList []PostFileList `json:"post_file_list" binding:"omitempty"` //게시물파일목록
}

// 공지사항, 게시물과 그 하위의 첨부파일
type NotiAndPostWithFileList struct {
	brdTypCd     string `json:"brd_typ_cd" binding:"required"`      // 게시판종류
	MmbImgUrl    string `json:"member_img_url" binding:"required"`  //회원이미지URL
	BltnNo       string `json:"bulletin_number" binding:"required"` //게시번호
	Title        string `json:"title" binding:"required"`           //제목
	SymptyCnt    string `json:"sympaty_count" binding:"required"`   //공감수
	ComentCnt    string `json:"comment_count" binding:"required"`   //댓글수
	Regdt        string `json:"registdate" binding:"required"`      //등록일
	PostFileList        //게시물파일목록
}

// PostFileList 게시물파일목록
type PostFileList struct {
	ApndFileDvCd string `json:"appendix_file_div_code" binding:"required"` //첨부파일구분코드
	FileUrl      string `json:"file_url" binding:"required"`               //파일URL
}

// PostListInquiryReq 게시글 목록 조회
type PostListInquiryReq struct {
	CartlMainEntryRequestReq
	bmlcommon.PageInfoReq
}
type PostListInquiryReply struct {
	PostList               `json:"post_list"`      //게시물목록
	PostFileList           `json:"post_file_list"` //게시물파일목록
	bmlcommon.PageDtlsInfo `json:"page_info"`      //페이지정보
}

// CommentListInquiryReq 댓글 목록 조회
type CommentListInquiryReq struct {
	PostListInquiryReq
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type CommentListInquiryReply struct {
	ComentList             `json:"comment_list"` //댓글목록
	bmlcommon.PageDtlsInfo `json:"page_info"`    //페이지정보
}

// ComentList 댓글목록
type ComentList struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
}

// CartlMenuInquiryReq 카르텔 메뉴 조회
type CartlMenuInquiryReq struct {
	CartlMainEntryRequestReq
}
type CartlMenuInquiryReply struct {
	ProfNftCrdImgUrl string              `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string              `json:"nickname"`                //닉네임
	CartMmbGrdNm     string              `json:"cartl_member_grade_name"` //카르텔회원등급명
	BrdList          `json:"board_list"` //게시판목록
}

// BrdList 게시판목록
type BrdList struct {
	BrdNo     string `json:"board_number"`      //게시판번호
	BrdNm     string `json:"board_name"`        //게시판명
	BrdBkmkYn string `json:"board_bookmark_fg"` //게시판즐겨찾기여부
}

// CartlMenuBookmarkRegRequestReq 카르텔 메뉴 즐겨찾기 등록 요청
type CartlMenuBookmarkRegRequestReq struct {
	MmbNo     string `json:"member_number" binding:"required"`     //회원번호
	CartNo    string `json:"cartl_number" binding:"required"`      //카르텔번호
	BrdNo     string `json:"board_number" binding:"required"`      //게시판번호
	BrdBkmkYn string `json:"board_bookmark_fg" binding:"required"` //게시판즐겨찾기여부
}
type CartlMenuBookmarkRegRequestReply struct {
	// 응답 데이터가 없음
}

// CartlMenuBookmarkReleaseRequestReq 카르텔 메뉴 즐겨찾기 해제 요청
type CartlMenuBookmarkReleaseRequestReq struct {
	PostListInquiryReq
}
type CartlMenuBookmarkReleaseRequestReply struct {
	MmbList                `json:"member_list"` //회원목록
	bmlcommon.PageDtlsInfo `json:"page_info"`   //페이지정보
}

// MmbList 회원목록
type MmbList struct {
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	IvtnPosbYn       string `json:"invitation_possible_fg"`  //초대가능여부
}

// CartlDetilMainSearchInfoInquiryReq 카르텔 상세 메인 검색 정보 조회
type CartlDetilMainSearchInfoInquiryReq struct {
}
type CartlDetilMainSearchInfoInquiryReply struct {
}

// PostSearchListInquiryReq 게시글 검색 목록 조회
type PostSearchListInquiryReq struct {
}
type PostSearchListInquiryReply struct {
}

// CartlEntryRequestReq 카르텔 가입 요청
type CartlEntryRequestReq struct {
}
type CartlEntryRequestReply struct {
}

// CartlInvitationMemberListInquiryReq 카르텔 초대 맴버 목록 조회
type CartlInvitationMemberListInquiryReq struct {
}
type CartlInvitationMemberListInquiryReply struct {
}

// CartlInvitationRequestReq 카르텔 초대 요청
type CartlInvitationRequestReq struct {
}
type CartlInvitationRequestReply struct {
}

// CartlBoardListInquiryReq 카르텔 게시판 목록 조회
type CartlBoardListInquiryReq struct {
}
type CartlBoardListInquiryReply struct {
}

// CartlBoardAuthorityListInquiryReq 카르텔 게시판 권한 목록 조회
type CartlBoardAuthorityListInquiryReq struct {
}
type CartlBoardAuthorityListInquiryReply struct {
}

// CartlBoardRegRequestReq 카르텔 게시판 등록 요청
type CartlBoardRegRequestReq struct {
}
type CartlBoardRegRequestReply struct {
}

// CartlBoardChangeRequestReq 카르텔 게시판 수정 오청
type CartlBoardChangeRequestReq struct {
}
type CartlBoardChangeRequestReply struct {
}

// CartlBoardDeleteRequestReq 카르텔 게시판 삭제 요청
type CartlBoardDeleteRequestReq struct {
}
type CartlBoardDeleteRequestReply struct {
}
