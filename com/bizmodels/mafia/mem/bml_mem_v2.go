package mem

// NickSaveReq_v2 MEM-04-002 닉네임 저장 요청
type NickSaveReq_v2 struct {
	Nick  string `json:"nickname" binding:"required"`      //닉네임
	StMsg string `json:"state_message" binding:"required"` //상태메시지
	Eml   string `json:"email" binding:"omitempty"`        //이메일
}
type NickSaveReply_v2 struct {
	SessTkn string `json:"session_token"` //세션토큰
	MmbNo   string `json:"member_number"` //회원번호
}

// Pin_NoSaveReply_v2 MEM-04-003 핀번호 저장 요청
type Pin_NoSaveReply_v2 struct {
	SessTkn string `json:"session_token"` //세션토큰
}
