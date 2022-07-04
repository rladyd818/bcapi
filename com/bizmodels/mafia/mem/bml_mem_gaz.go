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

// BsUnBs 보스, 언더보스 상태보기
type BsUnBs struct {
	BsUnBsSt string `gorm:"column:cart_mmb_grd_cd"`
	UnbsSt   string `gorm:"column:undbos_appott_st_cd"`
}

// 마이페이지메인정보회신 - 관심분야목록
type MyCncrnSphrList struct {
	CncrnSphrImgUrl string `json:"concern_sphere_img_url" gorm:"column:img_url"` //관심분야이미지URL
}

// MpagMainInfoReply : 마이페이지 메인 정보 회신
type MpagMainInfoReply struct {
	ProfNftCrdImgUrl string            `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string            `json:"nickname" gorm:"column:nick"'`                         //닉네임
	StMsg            string            `json:"state_message" gorm:"column:st_msg"`                   //상태메시지
	MyCncrnSphrList  []MyCncrnSphrList `json:"concern_sphere_list"`                                  //관심분야목록
	VerInfo          string            `json:"version_info" gorm:"column:app_ver"`                   //버전정보
}

//	MmbInfoReq : 회원 정보 요청
type MmbInfoReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 회원정보회신 - 관심분야목록
type CncrnSphrList struct {
	CncrnSphrCd     string `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"` //관심분야코드
	CncrnSphrNm     string `json:"concern_sphere_name" gorm:"column:com_cd_nm"`     //관심분야명
	CncrnSphrImgUrl string `json:"concern_sphere_img_url" gorm:"column:img_url"`    //관심분야이미지url
}

// MmbInfoReply: 회원 정보 회신
type MmbInfoReply struct {
	ProfNftCrdImgUrl string          `json:"profle_nft_card_img_url"`  //프로필NFT카드이미지URL
	Nick             string          `json:"nickname"`                 //닉네임
	StMsg            string          `json:"state_message"`            //상태메시지
	NotiNotcYn       string          `json:"notice_note_fg"`           //공지알림여부
	StkNotcYn        string          `json:"stakg_note_fg"`            //스테이킹알림여부
	AllComentNotcYn  string          `json:"all_comment_note_fg"`      //전체댓글알림여부
	ActInfoRlseYn    string          `json:"activity_info_release_fg"` //활동정보공개여부
	CncrnSphrList    []CncrnSphrList `json:"concern_sphere_list"`      //관심분야목록
}

// NftCrdListReq : NFT카드목록요청
type NftCrdListReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
	PageInfoReq
}

// NFT카드목록회신 - NFT카드목록
type NftCrdList struct {
	NftCrdNo     string `json:"nft_card_number" gorm:"column:nft_crd_no"`      //nft카드번호
	NftCrdImgUrl string `json:"nft_card_img_url" gorm:"column:img_logic_path"` //nft카드이미지url
}

// NftCrdListReply : NFT카드목록회신
type NftCrdListReply struct {
	NftCrdList []NftCrdList `json:"nft_card_list"` //NFT카드목록
	PageInfo   bmlcommon.PageDtlsInfo
}

// 프로필정보 저장요청 - 관심분야목록
type PrCncrnSphrList struct {
	CncrnSphrCd string `json:"concern_sphere_code" binding:"omitempty"` //관심분야코드
}

// ProfInfoSaveReq : 프로필정보 저장요청
type ProfInfoSaveReq struct {
	MmbNo           string            `json:"member_number" binding:"required"`   //회원번호
	NftCrdNo        string            `json:"nft_card_number" binding:"required"` //NFT카드번호
	Nick            string            `json:"nickname" binding:"required"`        //닉네임
	StMsg           string            `json:"state_message" binding:"omitempty"`  //상태메시지
	PrCncrnSphrList []PrCncrnSphrList `json:"concern_sphere_list"`                //관심분야목록
}

// 친구목록정보회신 - 친구목록
type FrndList struct {
	FrndMmbNo        string `json:"friend_member_number" gorm:"column:mmb_no"`            //친구회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          //닉네임
	StMsg            string `json:"state_message" gorm:"column:st_msg"`                   //상태메시지
	NotcYn           string `json:"note_fg" gorm:"cloumn:notc_yn"`                        //알림여부
}

// FrndListReq : 친구목록정보요청
type FrndListReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
	PageInfoReq
}

// FrndListReply : 친구목록정보회신
type FrndListReply struct {
	FrndList []FrndList `json:"friend_list"` //친구목록
	PageInfo bmlcommon.PageDtlsInfo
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
	BlkMmbList []BlkMmbList `json:"blok_member_list"` //차단회원목록
	PageInfo   bmlcommon.PageDtlsInfo
}

// BlkMmbSettpReq : 차단회원설정요청
type BlkMmbSettpReq struct {
	MmbNo    string `json:"member_number" binding:"required"`      //회원번호
	BlkMmbNo string `json:"blok_member_number" binding:"required"` //차단회원번호
}

// NotiMttrListReq : 공지사항목록요청
type NotiMttrListReq struct {
	PageInfoReq
}

// 공지사항목록회신 : 공지사항목록
type NotiMttrList struct {
	NotiNo    int64  `json:"notice_number" gorm:"column:noti_no"` //공지번호
	NotiTitle string `json:"notice_title" gorm:"column:noti_ctt"` //공지제목
	Regdt     string `json:"registdate" gorm:"column:regdt"`      //등록일
	NewRegYn  string `json:"new_reg_fg" gorm:"column:newNoti"`    //신규등록여부
}

// NotiMttrListReply : 공지사항목록회신
type NotiMttrListReply struct {
	NotiMttrList []NotiMttrList `json:"notice_mttrs_list"` //공지사항목록
	PageInfo     bmlcommon.PageDtlsInfo
}

// NotiMttrInfoReq : 공지사항정보요청
type NotiMttrInfoReq struct {
	NotiNo int64 `json:"notice_number" binding:"required"` //공지번호
}

// NotiMttrInfoReply : 공지사항정보회신
type NotiMttrInfoReply struct {
	NotiCtt string `json:"notice_contents"` //공지내용
}

// FAQ카테고리목록회신 : FAQ카테고리목록
type FaqCtgrList struct {
	FaqNo    int64  `json:"faq_number" gorm:"column:faq_no"` //FAQ번호
	FaqTitle string `json:"faq_title" gorm:"column:title"`   //FAQ제목
}

// CtgrListReply : FAQ카테고리목록회신 - 요청없음
type CtgrListReply struct {
	FaqCtgrList []FaqCtgrList `json:"faq_catgy_list"` //FAQ카테고리목록
}

// FaqCtgrListReq : FAQ카테고리별FAQ목록요청
type FaqCtgrListReq struct {
	FaqNo int64 `json:"faq_number" binding:"required"` //FAQ번호
}

// FAQ카테고리별FAQ정보회신 : FAQ목록
type FaqList struct {
	FaqNo    int64  `json:"faq_number" gorm:"column:faq_no"` //FAQ번호
	FaqTitle string `json:"faq_title" gorm:"column:title"`   //FAQ제목
}

// FaqCtgrListReply : FAQ카테고리별FAQ목록회신
type FaqCtgrListReply struct {
	FaqList []FaqList `json:"faq_list"` //FAQ목록
}

// FaqCtgrInfoReq : FAQ카테고리별FAQ정보요청
type FaqCtgrInfoReq struct {
	FaqNo int64 `json:"faq_number" binding:"required"` //FAQ번호
}

// FaqCtgrInfoReply : FAQ카테고리별FAQ정보회신
type FaqCtgrInfoReply struct {
	FaqCtt string `json:"faq_contents" gorm:"column:ctt"` //FAQ내용
}

// ApvWatgMmbListReq : 승인대기회원목록요청
type ApvWatgMmbListReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo int64  `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     //검색어
	PageInfoReq
}

// 승인대기회원목록회신 : 승인대기회원목록
type ApvWatgCartMmbList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                   //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          //닉네임
	StMsg            string `json:"state_message" gorm:"column:st_msg"`                   //상태메시지
}

// ApvWatgMmbListReply : 승인대기회원목록회신
type ApvWatgMmbListReply struct {
	ApvWatgCartMmbList []ApvWatgCartMmbList `json:"approval_waiting_cartl_member_list"` //승인대기카르텔회원목록
	PageInfo           bmlcommon.PageDtlsInfo
}

// CartMmbListReq : 카르텔회원목록요청
type CartMmbListReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo int64  `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw  string `json:"srchtext" binding:"omitempty"`     //검색어
	PageInfoReq
}

// 카르텔회원목록회신 - 카르텔회원목록
type CartMmblist struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                   //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          //닉네임
	StMsg            string `json:"state_message" gorm:"column:st_msg"`                   //상태메시지
	CartNtryStCd     string `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"` //카르텔가입상태코드
}

// CartMmbListReply : 카르텔회원목록회신
type CartMmbListReply struct {
	CartMmbList []CartMmblist `json:"cartl_member_list"` //카르텔회원목록
	PageInfo    bmlcommon.PageDtlsInfo
}

// MmbApvInfoReq : 회원승인정보요청
type MmbApvInfoReq struct {
	MmbNo    string `json:"member_number" binding:"required"`          //회원번호
	CartNo   int64  `json:"cartl_number" binding:"required"`           //카르텔번호
	ApvMmbNo string `json:"approval_member_number" binding:"required"` //승인회원번호
}

// MmbApvDelInfoReq : 회원승인삭제정보요청
type MmbApvDelInfoReq struct {
	MmbNo    string `json:"member_number" binding:"required"`          //회원번호
	CartNo   int64  `json:"cartl_number" binding:"required"`           //카르텔번호
	ApvMmbNo string `json:"approval_member_number" binding:"required"` //승인회원번호
}

// MmbStopInfoReq : 회원정지정보요청
type MmbStopInfoReq struct {
	MmbNo     string `json:"member_number" binding:"required"`      //회원번호
	CartNo    int64  `json:"cartl_number" binding:"required"`       //카르텔번호
	StopMmbNo string `json:"stop_member_number" binding:"required"` //정지회원번호
}

// MmbCmplsWtddtInfoReq : 회원강제탈퇴정보요청
type MmbCmplsWtddtInfoReq struct {
	MmbNo      string `json:"member_number" binding:"required"`         //회원번호
	CartNo     int64  `json:"cartl_number" binding:"required"`          //카르텔번호
	WtddtMmbNo string `json:"withddt_member_number" binding:"required"` //탈퇴회원번호
}
