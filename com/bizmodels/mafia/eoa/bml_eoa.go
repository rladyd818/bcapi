package eoa

// UninCrdMmbTrmsReqInfo : 유니온카드회원전송 요청 정보
type UninCrdMmbTrmsReqInfo struct {
	CoopcoNo        string `json:"copncom_number"`            //제휴사번호
	CertTkn         string `json:"certfc_token"`              //인증토큰
	MmbNo           string `json:"member_number"`             //회원번호
	CphoneNo        string `json:"mphone_number"`             //휴대폰번호
	NftCrdGrdCd     string `json:"nft_card_grade_code"`       //NFT카드등급코드
	CoopcoRcgnValue string `json:"copncom_recognition_value"` //제휴사식별값
}

// CoopcoMmbCntnHr : 제휴사회원접속시간
type CoopcoMmbCntnHr struct {
	CntnHr string `json:"conn_hour"` //접속시간
}

// CoopcoMmbNftTrmsLog : 제휴사회원NFT전송로그
type CoopcoMmbNftTrmsLog struct {
	MmbNo       string `json:"member_number"`       //회원번호
	NftCrdGrdCd string `json:"nft_card_grade_code"` //NFT카드등급코드
	TrmsLogHr   string `json:"conn_hour"`           //전송로그시간
}
