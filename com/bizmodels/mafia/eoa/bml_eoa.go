package eoa

// UninCrdMmbTrmsReqInfo : 유니온카드회원전송 요청 정보
type UninCrdMmbTrmsReqInfo struct {
	CertTkn     string `json:"certfc_token"`        //인증토큰
	MmbNo       string `json:"member_number"`       //회원번호
	CphoneNo    string `json:"mphone_number"`       //휴대폰번호
	NftCrdGrdCd string `json:"nft_card_grade_code"` //NFT카드등급코드
}
