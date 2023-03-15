package mem

// NickSaveReply_v2 MEM-04-002 닉네임 저장 요청
type NickSaveReply_v2 struct {
	SessTkn      string `json:"session_token"`              //세션토큰
	MmbNo        string `json:"member_number"`              //회원번호
	MmbNtryStMsg string `json:"member_entry_state_message"` //회원가입상태메시지
}

// Pin_NoSaveReply_v2 MEM-04-003 핀번호 저장 요청
type Pin_NoSaveReply_v2 struct {
	SessTkn string `json:"session_token"` //세션토큰
}
