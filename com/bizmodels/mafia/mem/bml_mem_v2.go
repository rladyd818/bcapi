package mem

type NickSaveReply_v2 struct {
	SessTkn string `json:"session_token"` //세션토큰
	MmbNo   string `json:"member_number"` //회원번호
}

type Pin_NoSaveReply_v2 struct {
	SessTkn string `json:"session_token"` //세션토큰
}
