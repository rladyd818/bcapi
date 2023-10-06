package vtg

// CartVotBrdListInqReq : VTG-01-001 카르텔 투표 게시판 목록 조회
type CartVotBrdListInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotBrdListInqReply struct {
}

// CartVotBrdRegReq : VTG-01-002 카르텔 투표 게시판 등록 요청
type CartVotBrdRegReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotBrdRegReply struct {
}

// CartVotBrdChgReq : VTG-01-003 카르텔 투표 게시판 수정 요청
type CartVotBrdChgReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotBrdChgReply struct {
}

// CartVotBrdDelReq : VTG-01-004 카르텔 투표 게시판 삭제 요청
type CartVotBrdDelReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotBrdDelReply struct {
}

// CartVotBrdListChgReq : VTG-01-005 카르텔 투표 게시판 목록 변경 요청
type CartVotBrdListChgReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotBrdListChgReply struct {
}

// CartVotBrdDtlsInqReq : VTG-01-006 카르텔 투표 게시판 상세 조회
type CartVotBrdDtlsInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotBrdDtlsInqReply struct {
}

// CartVotBaseInfoTmpSaveReq : VTG-02-001 카르텔 투표 기본 정보 임시 저장 요청
type CartVotBaseInfoTmpSaveReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotBaseInfoTmpSaveReply struct {
}

// CartVotOptoTmpSaveReq : VTG-02-002 카르텔 투표 선택지 임시 저장 요청
type CartVotOptoTmpSaveReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotOptoTmpSaveReply struct {
}

// CartVotRegReq : VTG-02-003 카르텔 투표 등록 요청
type CartVotRegReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotRegReply struct {
}

// CartVotBrdPrgrListInqReq : VTG-03-001 카르텔 투표 게시판 진행 목록 조회
type CartVotBrdPrgrListInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotBrdPrgrListInqReply struct {
}

// CartVotBrdEndListInqReq : VTG-03-002 카르텔 투표 게시판 종료 목록 조회
type CartVotBrdEndListInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotBrdEndListInqReply struct {
}

// CartVotInfoInqReq : VTG-03-003 카르텔 투표 정보 조회
type CartVotInfoInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotInfoInqReply struct {
}

// CartVotOptoDtlsInfoInqReq : VTG-03-004 카르텔 투표 선택지 상세 정보 조회
type CartVotOptoDtlsInfoInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotOptoDtlsInfoInqReply struct {
}

// MmbCartVotOptoChoRegReq : VTG-03-005 회원 카르텔 투표 선택지 선택 등록 요청
type MmbCartVotOptoChoRegReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type MmbCartVotOptoChoRegReply struct {
}

// CartVotComentRegReq : VTG-03-006 카르텔 투표 댓글 등록 요청
type CartVotComentRegReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotComentRegReply struct {
}

// CartVotComentChgReq : VTG-03-007 카르텔 투표 댓글 수정 요청
type CartVotComentChgReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotComentChgReply struct {
}

// CartVotComentDelReq : VTG-03-008 카르텔 투표 댓글 삭제 요청
type CartVotComentDelReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotComentDelReply struct {
}

// CartVotComentDclReq : VTG-03-009 카르텔 투표 댓글 신고 요청
type CartVotComentDclReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotComentDclReply struct {
}

// CartVotMmbListSrtMenuInqReq : VTG-03-010 카르텔 투표 회원 목록 정렬 메뉴 조회
type CartVotMmbListSrtMenuInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotMmbListSrtMenuInqReply struct {
}
