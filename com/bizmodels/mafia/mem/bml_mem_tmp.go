// 소셜 인증 개발 완료 후 삭제할 파일
package mem

// DelMbrInfoReq 회원 hard 삭제
type DelMbrInfoReq struct {
	MmbRegID        string `json:"mmb_reg_id"`      // 회원등록아이디
	SocialUserEmail string `json:"social_user_eml"` // 회원이메일
	SocialPrvd      string `json:"social_prvd"`     // 소셜공급자명
}
type DelMbrInfoReply struct {
	MmbRegID        string `json:"mmb_reg_id"`      // 회원등록아이디
	SocialUserEmail string `json:"social_user_eml"` // 회원이메일
	SocialPrvd      string `json:"social_prvd"`     // 소셜공급자명
}

type RevokeAppleReq struct {
	MmbRegID     string `json:"mmb_reg_id" binding:"omitempty"`               // 회원등록아이디
	MmbNo        string `json:"member_number" binding:"omitempty"`            //회원번호
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	SocCertCd    string `json:"social_certfc_code" binding:"required"`        //소셜인증코드
}
