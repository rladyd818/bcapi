package mem

// MpagMainInfoReq : 마이페이지 메인 정보 요청
type MpagMainInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	AppVer string `json:"app_version" binding:"required"`   //앱버전
}

// MpagMainInfoReply : 마이페이지 메인 정보 회신
type MpagMainInfoReply struct {
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                                             //닉네임
	StMsg            string `json:"state_message"`                                        //상태메시지
	CncrnSphrList    string `json:"concern_sphere_list"`                                  //관심분야목록
	CncrnSphrImgUrl  string `json:"concern_sphere_img_url"`                               //관심분야이미지URL
	VerInfo          string `json:"version_info"`                                         //버전정보
}

//	MmbInfoReq : 회원 정보 요청
type MmbInfoReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 관심분야목록
type CncrnSphrList struct {
	CncrnSphrCd     string `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`         //관심분야코드
	CncrnSphrNm     string `json:"concern_sphere_name" gorm:"column:cncrn_sphr_nm"`         //관심분야명
	CncrnSphrImgUrl string `json:"concern_sphere_img_url" gorm:"column:cncrn_sphr_img_url"` //관심분야이미지url
}

// 코드목록
type CdList struct {
	ComCd   string `json:"common_code" gorm:"column:com_cd"`         //공통코드
	ComCdNm string `json:"common_code_name" gorm:"column:com_cd_nm"` //공통코드명
}

// 공통코드목록
type ComCdList struct {
	ComCdGrpId string   `json:"common_code_group_id" gorm:"column:com_cd_grp_id"`   //공통코드그룹ID
	ComCdGrpNm string   `json:"common_code_group_name" gorm:"column:com_cd_grp_nm"` //공통코드그룹명
	CdList     []CdList `json:"code_list"`                                          //코드목록
}

// MmbInfoReply: 회원 정보 회신
type MmbInfoReply struct {
	ProfNftCrdImgUrl string          `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string          `json:"nickname" gorm:"column:nick"`                          //닉네임
	StMsg            string          `json:"state_message" gorm:"column:st_msg"`                   //상태메시지
	CncrnSphrList    []CncrnSphrList `json:"concern_sphere_list"`                                  //관심분야목록
	ComCdList        []ComCdList     `json:"common_code_list" `                                    //공통코드목록
}

// NftCrdListInfoReq : NFT카드목록정보요청
type NftCrdListInfoReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     string `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum string `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// NftCrdListInfoReply : NFT카드목록정보회신
type NftCrdListInfoReply struct {
	NftCrdList   string `json:"nft_card_list"`    //NFT카드목록
	NftCrdNo     string `json:"nft_card_number"`  //NFT카드번호
	NftCrdImgUrl string `json:"nft_card_img_url"` //NFT카드이미지URL
	TotRecCnt    string `json:"tot_record_count"` //총레코드수
	TotPageCnt   string `json:"tot_page_count"`   //총페이지수
	Page         string `json:"page"`             //페이지
	BefPage      string `json:"before_page"`      //전페이지
	NextPage     string `json:"next_page"`        //다음페이지
}

// ProfSaveInfoReq : 프로필저장정보요청
type ProfSaveInfoReq struct {
	MmbNo         string `json:"member_number" binding:"required"`        //회원번호
	NftCrdNo      string `json:"nft_card_number" binding:"required"`      //NFT카드번호
	Nick          string `json:"nickname" binding:"required"`             //닉네임
	StMsg         string `json:"state_message" binding:"omitempty"`       //상태메시지
	CncrnSphrInfo string `json:"concern_sphere_info" binding:"omitempty"` //관심분야정보
	CncrnSphrCd   string `json:"concern_sphere_code" binding:"omitempty"` //관심분야코드
}

// FrndListInfoReq : 친구목록정보요청
type FrndListInfoReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     string `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum string `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// FrndListInfoReply : 친구목록정보회신
type FrndListInfoReply struct {
	FrndMmbNo        string `json:"friend_member_number"`    //친구회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	StMsg            string `json:"state_message"`           //상태메시지
	NotcYn           string `청son:"note_fg"`                 //알림여부
}

//// FrndListInfoReply : 공지사항 알림설정/해제 요청
//type FrndListInfoReply struct {
//	FrndMmbNo        string `json:"friend_member_number"`    //친구회원번호
//	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
//	Nick             string `json:"nickname"`                //닉네임
//	StMsg            string `json:"state_message"`           //상태메시지
//	NotcYn           string `json:"note_fg"`                 //알림여부
//}
//
//// FrndListInfoReply : 친구목록정보회신
//type FrndListInfoReply struct {
//	FrndMmbNo        string `json:"friend_member_number"`    //친구회원번호
//	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
//	Nick             string `json:"nickname"`                //닉네임
//	StMsg            string `json:"state_message"`           //상태메시지
//	NotcYn           string `json:"note_fg"`                 //알림여부
//}
