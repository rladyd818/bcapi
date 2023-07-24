package spo

// SposReq 후원 요청
type SposReq struct {
	MmbNo    string `json:"member_number" binding:"required"`               // 회원번호
	CartNo   string `json:"cartl_number" binding:"required"`                // 카르텔번호
	SposPint int64  `json:"spnsh_point" binding:"required,min=1,max=50000"` // 후원포인트
	SposMsg  string `json:"spnsh_message" binding:"omitempty,max=2000"`     // 후원메시지
	Pin_No   string `json:"pinnumber" binding:"required"`                   // 핀번호
}

// SposReply
type SposReply struct {
	Nick     string `json:"nickname"`    // 닉네임
	CartNm   string `json:"cartl_name"`  // 카르텔명
	SposPint string `json:"spnsh_point"` // 후원포인트
}
