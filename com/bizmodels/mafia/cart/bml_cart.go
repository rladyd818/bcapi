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

// ReqBossListInquiry
//---------------------------------------------------------------
// 보스 목록 조회
//---------------------------------------------------------------
type ReqBossListInquiry struct {
}
type ResBossListInquiry struct {
}

// ReqCartlConcernListInquiry
//---------------------------------------------------------------
// 카르텔 관심사 목록 조회
//---------------------------------------------------------------
type ReqCartlConcernListInquiry struct {
}
type ResCartlConcernListInquiry struct {
}

// ReqCartlOpenApprovalProcess
//---------------------------------------------------------------
// 카르텔 개설 승인 처리
//---------------------------------------------------------------
type ReqCartlOpenApprovalProcess struct {
}
type ResCartlOpenApprovalProcess struct {
}

// ReqCartlMainInfoInquiry
//---------------------------------------------------------------
// 카르텔 메인 정보 조회
//---------------------------------------------------------------
type ReqCartlMainInfoInquiry struct {
}
type ResCartlMainInfoInquiry struct {
}

// ReqRecomCartlListInquiry
//---------------------------------------------------------------
// 추천 카르텔 목록 조회
//---------------------------------------------------------------
type ReqRecomCartlListInquiry struct {
}
type ResRecomCartlListInquiry struct {
}

// ReqCartlMainEntryRequest
//---------------------------------------------------------------
// 카르텔 가입 요청
//---------------------------------------------------------------
type ReqCartlMainEntryRequest struct {
}
type ResCartlMainEntryRequest struct {
}

// ReqCartlInfoInquiry
//---------------------------------------------------------------
// 카르텔 정보 조회
//---------------------------------------------------------------
type ReqCartlInfoInquiry struct {
}
type ResCartlInfoInquiry struct {
}

// ReqPostListInquiry
//---------------------------------------------------------------
// 게시글 목록 조회
//---------------------------------------------------------------
type ReqPostListInquiry struct {
}
type ResPostListInquiry struct {
}

// ReqCommentListInquiry
//---------------------------------------------------------------
// 댓글 목록 조회
//---------------------------------------------------------------
type ReqCommentListInquiry struct {
}
type ResCommentListInquiry struct {
}

// ReqCartlMenuInquiry
//---------------------------------------------------------------
// 카르텔 메뉴 조회
//---------------------------------------------------------------
type ReqCartlMenuInquiry struct {
}
type ResCartlMenuInquiry struct {
}

// ReqCartlMenuBookmarkRegRequest
//---------------------------------------------------------------
// 카르텔 메뉴 즐겨찾기 등록 요청
//---------------------------------------------------------------
type ReqCartlMenuBookmarkRegRequest struct {
}
type ResCartlMenuBookmarkRegRequest struct {
}

// ReqCartlMenuBookmarkReleaseRequest
//---------------------------------------------------------------
// 카르텔 메뉴 즐겨찾기 해제 요청
//---------------------------------------------------------------
type ReqCartlMenuBookmarkReleaseRequest struct {
}
type ResCartlMenuBookmarkReleaseRequest struct {
}

// ReqCartlDetilMainSearchInfoInquiry
//---------------------------------------------------------------
// 카르텔 상세 메인 검색 정보 조회
//---------------------------------------------------------------
type ReqCartlDetilMainSearchInfoInquiry struct {
}
type ResCartlDetilMainSearchInfoInquiry struct {
}

// ReqPostSearchListInquiry
//---------------------------------------------------------------
// 게시글 검색 목록 조회
//---------------------------------------------------------------
type ReqPostSearchListInquiry struct {
}
type ResPostSearchListInquiry struct {
}

// ReqCartlEntryRequest
//---------------------------------------------------------------
// 카르텔 가입 요청
//---------------------------------------------------------------
type ReqCartlEntryRequest struct {
}
type ResCartlEntryRequest struct {
}

// ReqCartlInvitationMemberListInquiry
//---------------------------------------------------------------
// 카르텔 초대 맴버 목록 조회
//---------------------------------------------------------------
type ReqCartlInvitationMemberListInquiry struct {
}
type ResCartlInvitationMemberListInquiry struct {
}

// ReqCartlInvitationRequest
//---------------------------------------------------------------
// 카르텔 초대 요청
//---------------------------------------------------------------
type ReqCartlInvitationRequest struct {
}
type ResCartlInvitationRequest struct {
}

// ReqCartlBoardListInquiry
//---------------------------------------------------------------
// 카르텔 게시판 목록 조회
//---------------------------------------------------------------
type ReqCartlBoardListInquiry struct {
}
type ResCartlBoardListInquiry struct {
}

// ReqCartlBoardAuthorityListInquiry
//---------------------------------------------------------------
// 카르텔 게시판 권한 목록 조회
//---------------------------------------------------------------
type ReqCartlBoardAuthorityListInquiry struct {
}
type ResCartlBoardAuthorityListInquiry struct {
}

// ReqCartlBoardRegRequest
//---------------------------------------------------------------
// 카르텔 게시판 등록 요청
//---------------------------------------------------------------
type ReqCartlBoardRegRequest struct {
}
type ResCartlBoardRegRequest struct {
}

// ReqCartlBoardChangeRequest
//---------------------------------------------------------------
// 카르텔 게시판 수정 오청
//---------------------------------------------------------------
type ReqCartlBoardChangeRequest struct {
}
type ResCartlBoardChangeRequest struct {
}

// ReqCartlBoardDeleteRequest
//---------------------------------------------------------------
// 카르텔 게시판 삭제 요청
//---------------------------------------------------------------
type ReqCartlBoardDeleteRequest struct {
}
type ResCartlBoardDeleteRequest struct {
}
