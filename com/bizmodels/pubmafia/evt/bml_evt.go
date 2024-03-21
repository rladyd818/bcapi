package evt

// EvntInqReqInfo: COM-05-007 이벤트 정보 조회
type EvntInqReqInfo struct {
	EvntCd    string `json:"event_code"`      //이벤트코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
}

// ExtnEvntInqReqInfo: COM-05-010 외부 이벤트 정보 조회 onus용
type ExtnEvntInqReqInfo struct {
	EvntNo string `json:"event_number" binding:"required"` //이벤트번호
}
