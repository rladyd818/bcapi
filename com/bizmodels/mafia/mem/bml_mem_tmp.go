// 소셜 인증 개발 완료 후 삭제할 파일
package mem

// DelMbrInfoReq 회원 hard 삭제
type DelMbrInfoReq struct {
	MmbRegID        string `json:"mbr_key"`         // 회원등록아이디
	SocialUserEmail string `json:"social_user_eml"` // 회원이메일
	SocialPrvd      string `json:"social_prvd"`     // 소셜공급자명
}
type DelMbrInfoReply struct {
	MmbRegID        string `json:"mbr_key"`         // 회원등록아이디
	SocialUserEmail string `json:"social_user_eml"` // 회원이메일
	SocialPrvd      string `json:"social_prvd"`     // 소셜공급자명
}
