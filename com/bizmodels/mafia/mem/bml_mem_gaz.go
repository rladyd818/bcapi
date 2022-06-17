package mem

import bmlcommon "bcapi/com/bizmodels/common"

// pagination관련 요청
type PageInfoReq struct {
	PageNo     int64 `json:"page_number" binding:"required"` //페이지번호
	Pagerecnum int64 `json:"pagerecnum" binding:"required"`  //페이지당출력레코드수
}

// MpagMainInfoReq : 마이페이지 메인 정보 요청
type MpagMainInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	AppVer string `json:"app_version" binding:"required"`   //앱버전
}

// MpagMainInfoReply : 마이페이지 메인 정보 회신
type MpagMainInfoReply struct {
	ProfNftCrdImgUrl string          `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string          `json:"nickname"`                                             //닉네임
	StMsg            string          `json:"state_message"`                                        //상태메시지
	CncrnSphrList    []CncrnSphrList `json:"concern_sphere_list"`                                  //관심분야목록
	VerInfo          string          `json:"version_info"`                                         //버전정보
}

//	MmbInfoReq : 회원 정보 요청
type MmbInfoReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// CncrnSphrList - 관심분야목록
type CncrnSphrList struct {
	CncrnSphrCd string `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"` //관심분야코드
	//CncrnSphrNm     string `json:"concern_sphere_name" gorm:"column:cncrn_sphr_nm"`         //관심분야명
	//CncrnSphrImgUrl string `json:"concern_sphere_img_url" gorm:"column:cncrn_sphr_img_url"` //관심분야이미지url
}

// MmbInfoReply: 회원 정보 회신
type MmbInfoReply struct {
	ProfNftCrdImgUrl string          `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string          `json:"nickname"`                //닉네임
	StMsg            string          `json:"state_message"`           //상태메시지
	CncrnSphrList    []CncrnSphrList `json:"concern_sphere_list"`     //관심분야목록
}

// NftCrdListInfoReq : NFT카드목록정보요청
type NftCrdListInfoReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     string `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum string `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

//
type NftCrdList struct {
	NftCrdNo     string `json:"nft_card_number" gorm:"column:nft_crd_no"`       //nft카드번호
	NftCrdImgUrl string `json:"nft_card_img_url" gorm:"column:nft_crd_img_url"` //nft카드이미지url
}

type NftCrdListInfoReply struct {
	NftCrdList []NftCrdList `json:"nft_card_list"` //NFT카드목록
}

// ProfInfoSaveReq : 프로필정보 저장요청
type ProfInfoSaveReq struct {
	MmbNo         string          `json:"member_number" binding:"required"`   //회원번호
	NftCrdNo      string          `json:"nft_card_number" binding:"required"` //NFT카드번호
	Nick          string          `json:"nickname" binding:"required"`        //닉네임
	StMsg         string          `json:"state_message" binding:"omitempty"`  //상태메시지
	CncrnSphrList []CncrnSphrList `json:"concern_sphere_list"`
}

// 친구목록정보회신 - 친구목록
type FrndList struct {
	FrndMmbNo        string `json:"friend_member_number" gorm:"column:mmb_no"`            //친구회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          //닉네임
	StMsg            string `json:"state_message" gorm:"column:st_msg"`                   //상태메시지
	NotcYn           string `json:"note_fg" gorm:"notc_yn"`                               //알림여부
}

// FrndListReq : 친구목록정보요청
type FrndListReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
	PageInfoReq
}

// FrndListReply : 친구목록정보회신
type FrndListReply struct {
	FrndList []FrndList `json:"friend_list"` //친구목록
	bmlcommon.PageInfo
}

// NotiMttrNotcReq : 공지사항 알림 요청
type NotiMttrNotcReq struct {
	MmbNo      string `json:"member_number" binding:"required"`  //회원번호
	NotiNotcYn string `json:"notice_note_fg" binding:"required"` //공지알림여부
}

// StkPtclNotcReq : 스테이킹 알림 요청
type StkPtclNotcReq struct {
	MmbNo     string `json:"member_number" binding:"required"` //회원번호
	StkNotcYn string `json:"stakg_note_fg" binding:"required"` //스테이킹알림여부
}

// NotiNotcCartListReq : 공지글알림카르텔목록 요청
type NotiNotcCartListReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 공지글알림카르텔목록조회회신 - 카르텔목록
type CartList struct {
	CartNo     int64  `json:"cartl_number" gorm:"column:cart_no"`        //카르텔번호
	CartNm     string `json:"cartl_name" gorm:"column:cart_nm"`          //카르텔명
	NotiNotcYn string `json:"notice_note_fg" gorm:"column:noti_notc_yn"` //공지알림여부
}

// NotiNotcCartListReply : 공지글알림카르텔목록조회회신
type NotiNotcCartListReply struct {
	CartList []CartList `json:"cartl_list"` //카르텔목록
}

// NotiAtclNotcReq : 공지글알림요청
type NotiAtclNotcReq struct {
	MmbNo      string `json:"member_number" binding:"required"`  //회원번호
	CartNo     int64  `json:"cartl_number" binding:"required"`   //카르텔번호
	NotiNotcYn string `json:"notice_note_fg" binding:"required"` //공지알림여부
}

// ComentNotcReq : 댓글알림요청
type ComentNotcReq struct {
	MmbNo           string `json:"member_number" binding:"required"`       //회원번호
	AllComentNotcYn string `json:"all_comment_note_fg" binding:"required"` //전체댓글알림여부
}

// ActInfoRlseReq : 활동정보공개요청
type ActInfoRlseReq struct {
	MmbNo         string `json:"member_number" binding:"required"`            //회원번호
	ActInfoRlseYn string `json:"activity_info_release_fg" binding:"required"` //활동정보공개여부
}

// BlkMmbListReq : 차단회원목록요청
type BlkMmbListReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
	PageInfoReq
}

// 차단회원목록회신 : 차단회원목록
type BlkMmbList struct {
	BlkMmbNo         string `json:"blok_member_number" gorm:"column:mmb_no"`              //차단회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필nft카드이미지url
	Nick             string `json:"nickname" gorm:"column:nick"`                          //닉네임
	StMsg            string `json:"state_message" gorm:"column:st_msg"`                   //상태메시지
}

// BlkMmbListReply : 차단회원목록회신
type BlkMmbListReply struct {
	BlkMmbList []BlkMmbList `json:"blok_member_list"`
	bmlcommon.PageInfo
}

// BlkMmbSettpReq : 차단회원설정요청
type BlkMmbSettpReq struct {
	MmbNo    string `json:"member_number" binding:"required"`      //회원번호
	BlkMmbNo string `json:"blok_member_number" binding:"required"` //차단회원번호
}
