package cart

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
}
type BossListInquiryReply struct {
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
}
type CartlMainInfoInquiryReply struct {
}

// RecomCartlListInquiryReq 추천 카르텔 목록 조회
type RecomCartlListInquiryReq struct {
}
type RecomCartlListInquiryReply struct {
}

// CartlMainEntryRequestReq 카르텔 가입 요청
type CartlMainEntryRequestReq struct {
}
type CartlMainEntryRequestReply struct {
}

// CartlInfoInquiryReq 카르텔 정보 조회
type CartlInfoInquiryReq struct {
}
type CartlInfoInquiryReply struct {
}

// PostListInquiryReq 게시글 목록 조회
type PostListInquiryReq struct {
}
type PostListInquiryReply struct {
}

// CommentListInquiryReq 댓글 목록 조회
type CommentListInquiryReq struct {
}
type CommentListInquiryReply struct {
}

// CartlMenuInquiryReq 카르텔 메뉴 조회
type CartlMenuInquiryReq struct {
}
type CartlMenuInquiryReply struct {
}

// CartlMenuBookmarkRegRequestReq 카르텔 메뉴 즐겨찾기 등록 요청
type CartlMenuBookmarkRegRequestReq struct {
}
type CartlMenuBookmarkRegRequestReply struct {
}

// CartlMenuBookmarkReleaseRequestReq 카르텔 메뉴 즐겨찾기 해제 요청
type CartlMenuBookmarkReleaseRequestReq struct {
}
type CartlMenuBookmarkReleaseRequestRes struct {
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
