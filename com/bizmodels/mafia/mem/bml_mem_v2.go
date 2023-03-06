package mem

type NickSaveReply_v2 struct {
	SessTkn      string `json:"session_token"`              //세션토큰
	MmbNo        string `json:"member_number"`              //회원번호
	MmbNtryStMsg string `json:"member_entry_state_message"` //회원가입상태메시지
}

type Pin_NoSaveReply_v2 struct {
	SessTkn string `json:"session_token"` //세션토큰
}
