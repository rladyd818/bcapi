package mem

// MmbStplListReply : 회원약관목록회신
type MmbStplListReply struct {
	StplList    string `json:"stip_list"`       //약관목록
	StplNo      string `json:"stip_number"`     //약관번호
	StplNm      string `json:"stip_name"`       //약관명
	MdtyYn      string `json:"mdtry_fg"`        //필수여부
	StplOffrCd  string `json:"stip_offer_code"` //약관제공코드
	StplCtt     string `json:"stip_contents"`   //약관내용
	StplFileUrl string `json:"stip_file_url"`   //약관파일URL
}

// SocCertReqInfo : 소셜인증요청정보
type SocCertReqInfo struct {
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	SocCertCd    string `json:"social_certfc_code" binding:"required"`        //소셜인증코드
}

// SocCertReplyInfo : 소셜인증회신정보
type SocCertReplyInfo struct {
	SessTkn      string `json:"session_token"`              //세션토큰
	MmbStCd      string `json:"member_state_code"`          //회원상태코드
	MmbNtryStMsg string `json:"member_entry_state_message"` //회원가입상태메시지
}

// ProfInfoSaveReq : 프로필정보저장요청
type ProfInfoSaveReq struct {
	MmbNo         string `json:"member_number" binding:"required"`       //회원번호
	NftCrdNo      string `json:"nft_card_number" binding:"required"`     //NFT카드번호
	Nick          string `json:"nickname" binding:"required"`            //닉네임
	StMsg         string `json:"state_message" binding:"omitempty"`      //상태메시지
	CncrnSphrInfo string `json:"concern_sphere_info" binding:"required"` //관심분야정보
	CncrnSphrCd   string `json:"concern_sphere_code" binding:"required"` //관심분야코드
}
