package mem

import (
	"bcapi/lib/utility/page"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
)

// MpagMainInfoReq : 마이페이지메인정보요청
type MpagMainInfoReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 마이페이지메인정보회신 - 기본정보
type MyNormalInfo struct {
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          //닉네임
	StMsg            string `json:"state_message" gorm:"column:st_msg"`                   //상태메시지
}

// 마이페이지메인정보회신 - 관심분야목록
type MyCncrnSphrList struct {
	CncrnSphrCd     string `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"` //관심분야코드
	CncrnSphrImgUrl string `json:"concern_sphere_img_url" gorm:"column:img_url"`    //관심분야이미지URL
}

// MpagMainInfoReply : 마이페이지메인정보회신
type MpagMainInfoReply struct {
	MyNormalInfo
	MyCncrnSphrList []MyCncrnSphrList `json:"concern_sphere_list"` //관심분야목록
}

// MpagMmbInfoReq : 마이페이지 회원 정보 요청
type MpagMmbInfoReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 마이페이지회원정보회신 - 기본정보
type BasicInfo struct {
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"`    //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                             //닉네임
	StMsg            string `json:"state_message" gorm:"column:st_msg"`                      //상태메시지
	NotiNotcYn       string `json:"notice_note_fg" gorm:"column:sys_noti_notc_yn"`           //공지알림여부
	StkNotcYn        string `json:"stakg_note_fg" gorm:"column:stk_notc_yn"`                 //스테이킹알림여부
	ActInfoRlseYn    string `json:"activity_info_release_fg" gorm:"column:act_info_rlse_yn"` //활동정보공개여부
	BlkCnt           int64  `json:"blok_member_count" gorm:"blk_cnt"`                        //차단회원수
	GoglOtimpRegYn   string `json:"gogle_otp_reg_fg" gorm:"gogl_otimp_reg_yn"`               //구글OTP등록여부
	CphoneNo         string `json:"mphone_number" gorm:"cphone_no"`                          //휴대폰번호
	CphoneSefCertYn  string `json:"mphone_self_certfc_fg" gorm:"cphone_sef_cert_yn"`         //휴대폰본인인증여부
	CartVotNotcYn    string `json:"cartl_vote_note_fg"`                                      //카르텔투표알림여부
}

// 마이페이지회원정보회신 - 관심분야목록
type CncrnSphrList struct {
	CncrnSphrCd     string `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"` //관심분야코드
	CncrnSphrNm     string `json:"concern_sphere_name" gorm:"column:com_cd_nm"`     //관심분야명
	CncrnSphrImgUrl string `json:"concern_sphere_img_url" gorm:"column:img_url"`    //관심분야이미지url
}

// 마이페이지회원정보회신 - UI설정목록
type UiSettpList struct {
	UiDvCd    string `json:"ui_div_code"`    //UI구분코드
	UiSettpCd string `json:"ui_settup_code"` //UI설정코드
}

// MpagMmbInfoReply: 마이페이지회원정보회신
type MpagMmbInfoReply struct {
	BasicInfo
	CncrnSphrList []CncrnSphrList `json:"concern_sphere_list"` //관심분야목록
	UiSettpList   []UiSettpList   `json:"ui_settup_list"`      //UI설정목록
}

// NftCrdListReq : NFT카드목록요청
type NftCrdListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// NftCrdListReqV110 : NFT카드목록요청V110
type NftCrdListReqV110 struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
	//PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	//Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// NFT카드목록회신 - NFT카드목록
type NftCrdList struct {
	NftCrdNo     string `json:"nft_card_number" gorm:"column:nft_crd_no"`      //nft카드번호
	NftCrdImgUrl string `json:"nft_card_img_url" gorm:"column:img_logic_path"` //nft카드이미지url
}

// NftCrdListReply : NFT카드목록회신
type NftCrdListReply struct {
	NftCrdList []NftCrdList `json:"nft_card_list"` //NFT카드목록
}

// NFT카드목록회신V110 - 보유마피아카드목록
type HoldMafCrdList struct {
	NftCrdNo     string `json:"nft_card_number" gorm:"column:nft_crd_no"`      //NFT카드번호
	NftCrdImgUrl string `json:"nft_card_img_url" gorm:"column:img_logic_path"` //NFT카드이미지URL
	NftCrdDvCd   string `json:"nft_card_div_code" gorm:"column:nft_crd_dv_cd"` //NFT카드구분코드
}

// NFT카드목록회신V110 - 보유카르텔NFT목록
type HoldCartNftList struct {
	CartNftNo         string `json:"cartl_nft_number"`        //카르텔NFT번호
	CartNftImgUrl     string `json:"cartl_nft_img_url"`       //카르텔NFT이미지URL
	CartNftKindImgUrl string `json:"cartl_nft_kind_img_url"`  //카르텔NFT종류이미지URL
	CartNftCtgrImgUrl string `json:"cartl_nft_catgy_img_url"` //카르텔NFT카테고리이미지URL
}

// NftCrdListReplyV110 : NFT카드목록회신V110
type NftCrdListReplyV110 struct {
	HoldMafCrdList  []HoldMafCrdList  `json:"holding_mafi_card_list"` //보유마피아카드목록
	HoldCartNftList []HoldCartNftList `json:"holding_cartl_nft_list"` //보유카르텔NFT목록
}

// 프로필정보 저장요청 - 관심분야목록
type PrCncrnSphrList struct {
	CncrnSphrCd string `json:"concern_sphere_code" binding:"omitempty"` //관심분야코드
}

// ProfInfoSaveReq : 프로필정보 저장요청
type ProfInfoSaveReq struct {
	MmbNo           string            `json:"member_number" binding:"required"`    //회원번호
	NftCrdNo        string            `json:"nft_card_number" binding:"omitempty"` //NFT카드번호
	StMsg           string            `json:"state_message" binding:"omitempty"`   //상태메시지
	PrCncrnSphrList []PrCncrnSphrList `json:"concern_sphere_list"`                 //관심분야목록
}

// ProfInfoSaveReqV110 : 프로필정보 저장요청V110
type ProfInfoSaveReqV110 struct {
	MmbNo           string            `json:"member_number" binding:"required"`  //회원번호
	ImgUrl          string            `json:"img_url" binding:"omitempty"`       //이미지URL
	StMsg           string            `json:"state_message" binding:"omitempty"` //상태메시지
	PrCncrnSphrList []PrCncrnSphrList `json:"concern_sphere_list"`               //관심분야목록
}

// ProfInfoSaveReqV120 : 프로필정보 저장요청V3
type ProfInfoSaveReqV120 struct {
	MmbNo           string            `json:"member_number" binding:"required"`               //회원번호
	ProfImgUpldDvCd string            `json:"profle_img_upload_div_code" binding:"omitempty"` //프로필이미지업로드구분코드
	ImgUrl          string            `json:"img_url" binding:"omitempty"`                    //이미지URL
	StMsg           string            `json:"state_message" binding:"omitempty"`              //상태메시지
	PrCncrnSphrList []PrCncrnSphrList `json:"concern_sphere_list"`                            //관심분야목록
}

// ProfImgDBinfo : ProfInfoSaveReqV3 - 프로필이미지DB정보
type ProfImgDBinfo struct {
	MmbProfImgUrl string // 카르텔프로필이미지URL
}

// 프로필마피아카드설정 요청
type ProfMafCrdSettp struct {
	MmbNo    string `json:"member_number" binding:"required"`    //회원번호
	NftCrdNo string `json:"nft_card_number" binding:"omitempty"` //NFT카드번호
	SettpYn  string `json:"settup_fg" binding:"required"`        //설정여부
}

// FrndListReq : 친구목록정보요청
type FrndListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 친구목록정보회신 - 친구목록
type FrndList struct {
	FrndMmbNo        string `json:"friend_member_number" gorm:"column:mmb_no"`            //친구회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          //닉네임
	StMsg            string `json:"state_message" gorm:"column:st_msg"`                   //상태메시지
	NotcYn           string `json:"note_fg" gorm:"column:notc_yn"`                        //알림여부
}

// FrndListReply : 친구목록정보회신
type FrndListReply struct {
	FrndList []FrndList `json:"friend_list"` //친구목록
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

// 공지글알림카르텔목록조회회신 - 공지카르텔목록
type NotiCartList struct {
	CartNo     string `json:"cartl_number" gorm:"column:cart_no"`        //카르텔번호
	CartNm     string `json:"cartl_name" gorm:"column:cart_nm"`          //카르텔명
	NotiNotcYn string `json:"notice_note_fg" gorm:"column:noti_notc_yn"` //공지알림여부
}

// NotiNotcCartListReply : 공지글알림카르텔목록조회회신
type NotiNotcCartListReply struct {
	NotiCartList []NotiCartList `json:"notice_cartl_list"` //카르텔목록
}

// NotiAtclNotcReq : 공지글알림요청
type NotiAtclNotcReq struct {
	MmbNo      string `json:"member_number" binding:"required"`  //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`   //카르텔번호
	NotiNotcYn string `json:"notice_note_fg" binding:"required"` //공지알림여부
}

// ComentNotcCartListReq : 댓글알림카르텔목록요청
type ComentNotcCartListReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 댓글알림카르텔목록회신 : 댓글알림카르텔목록
type ComentCartList struct {
	CartNo       string `json:"cartl_number"`    //카르텔번호
	CartNm       string `json:"cartl_name"`      //카르텔명
	ComentNotcYn string `json:"comment_note_fg"` //댓글알림여부
}

// ComentNotcCartListReply : 댓글알림카르텔목록회신
type ComentNotcCartListReply struct {
	ComentCartList []ComentCartList `json:"comment_cartl_list"` //댓글카르텔목록
}

// ComentNotcReq : 댓글알림요청
type ComentNotcReq struct {
	MmbNo        string `json:"member_number" binding:"required"`   //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`    //카르텔번호
	ComentNotcYn string `json:"comment_note_fg" binding:"required"` //댓글알림여부
}

// ActInfoRlseReq : 활동정보공개요청
type ActInfoRlseReq struct {
	MmbNo         string `json:"member_number" binding:"required"`            //회원번호
	ActInfoRlseYn string `json:"activity_info_release_fg" binding:"required"` //활동정보공개여부
}

// BlkMmbListReq : 차단회원목록요청
type BlkMmbListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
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
}

// BlkMmbSettpReq : 차단회원설정요청
type BlkMmbSettpReq struct {
	MmbNo    string `json:"member_number" binding:"required"`      //회원번호
	BlkMmbNo string `json:"blok_member_number" binding:"required"` //차단회원번호
}

// NotiMttrListReq : 공지사항목록요청
type NotiMttrListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 공지사항목록회신 : 공지사항목록
type NotiMttrList struct {
	NotiNo    string `json:"notice_number"` //공지번호
	NotiTitle string `json:"notice_title"`  //공지제목
	Regdt     string `json:"registdate"`    //등록일
	NewRegYn  string `json:"new_reg_fg"`    //신규등록여부
}

// NotiMttrListReply : 공지사항목록회신
type NotiMttrListReply struct {
	NotiMttrList []NotiMttrList       `json:"notice_mttrs_list"` //공지사항목록
	PageInfo     *page.SimplyPageInfo `json:"page_info"`         //페이지정보
}

// NotiMttrInfoReq : 공지사항정보요청
type NotiMttrInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	NotiNo string `json:"notice_number" binding:"required"` //공지번호
}

// NotiMttrInfoReply : 공지사항정보회신
type NotiMttrInfoReply struct {
	NotiCtt string `json:"notice_contents"` //공지내용
}

// FAQ카테고리목록조회요청 :
type CtgrListReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// FAQ카테고리목록조회회신 : FAQ카테고리목록
type FaqCtgrList struct {
	FaqNo    int64  `json:"faq_number" gorm:"column:faq_no"` //FAQ번호
	FaqTitle string `json:"faq_title" gorm:"column:title"`   //FAQ제목
}

// CtgrListReply : FAQ카테고리목록회신
type CtgrListReply struct {
	FaqCtgrList []FaqCtgrList `json:"faq_catgy_list"` //FAQ카테고리목록
}

// FaqCtgrListReq : FAQ카테고리별FAQ목록요청
type FaqCtgrListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	FaqNo      int64  `json:"faq_number" binding:"required"`    //FAQ번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// FAQ카테고리별FAQ정보회신 : FAQ목록
type FaqList struct {
	FaqNo    int64  `json:"faq_number" gorm:"column:faq_no"` //FAQ번호
	FaqTitle string `json:"faq_title" gorm:"column:title"`   //FAQ제목
}

// FaqCtgrListReply : FAQ카테고리별FAQ목록회신
type FaqCtgrListReply struct {
	FaqList  []FaqList            `json:"faq_list"`  //FAQ목록
	PageInfo *page.SimplyPageInfo `json:"page_info"` //페이지정보
}

// FaqCtgrInfoReq : FAQ카테고리별FAQ정보요청
type FaqCtgrInfoReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
	FaqNo int64  `json:"faq_number" binding:"required"`    //FAQ번호
}

// FaqCtgrInfoReply : FAQ카테고리별FAQ정보회신
type FaqCtgrInfoReply struct {
	FaqCtt string `json:"faq_contents" gorm:"column:ctt"` //FAQ내용
}

// LgoutReqInfo : 로그아웃요청정보
type LgoutReqInfo struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// WtddtReqInfo : 탈퇴요청정보
type WtddtReqInfo struct {
	MmbNo        string `json:"member_number" binding:"required"`              //회원번호
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"omitempty"` //회원소셜인증코드
	SocCertCd    string `json:"social_certfc_code" binding:"omitempty"`        //소셜인증코드
}

// WtddtMmbNtryCartInfo : 탈퇴회원가입카르텔정보
type WtddtMmbNtryCartInfos struct {
	CartRegId         string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`          //카르텔등록ID
	CartNo            string `json:"cartl_number" gorm:"column:cart_no"`                           //카르텔번호
	CartMmbGrdCd      string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"`        //카르텔회원등급코드
	UndbosAppottStCd  string `json:"undrbos_appoitm_state_code" gorm:"column:undbos_appott_st_cd"` //언더보스임명상태코드
	UndbosNftCrdRegId string `json:"undrbos_nft_card_reg_id" gorm:"column:undbos_nft_crd_reg_id"`  //언더보스NFT카드등록ID
}

// WtddtMmbNtryCartInfoV110 : 탈퇴회원가입카르텔정보V110
type WtddtMmbNtryCartInfosV110 struct {
	CartRegId       string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`       //카르텔등록ID
	CartNo          string `json:"cartl_number" gorm:"column:cart_no"`                        //카르텔번호
	CartMmbDvCd     string `json:"cartl_member_div_code" gorm:"column:cart_mmb_dv_cd"`        //카르텔회원구분코드
	AdminAppottStCd string `json:"admin_appoitm_state_code" gorm:"column:admin_appott_st_cd"` //언더보스임명상태코드
}

// MmbNotcListReq : 회원알림목록요청
type MmbNotcListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 회원알림목록회신 - 회원알림목록
type MmbNotcList struct {
	NotcTypCd               string `json:"note_type_code" gorm:"column:notc_typ_cd"`                                           //알림유형코드
	NotcTypNm               string `json:"note_type_name" gorm:"column:notc_typ_nm"`                                           //알림유형명
	NotcTitle               string `json:"note_title" gorm:"column:notc_title"`                                                //알림제목
	NotcCtt                 string `json:"note_contents" gorm:"column:notc_ctt"`                                               //알림내용
	RelayInfo               string `json:"relay_info" gorm:"column:relay_info"`                                                //전달정보
	Sndgdt                  string `json:"sendiingdate" gorm:"column:sndgdt"`                                                  //발송일
	SndgMmbNo               string `json:"sending_member_number" gorm:"column:snd_mmb_no"`                                     //발송회원번호
	SndgMmbNick             string `json:"sending_member_nickname" gorm:"column:snd_mmb_nick"`                                 //발송회원닉네임
	SndgMmbProfNftCrdImgUrl string `json:"sending_member_profle_nft_card_img_url" gorm:"column:snd_mmb_prof_nft_card_img_url"` //발송회원프로필NFT카드이미지URL
}

// MmbNotcListReply : 회원알림목록회신
type MmbNotcListReply struct {
	MmbNotcList []MmbNotcList        `json:"member_note_list"` //회원알림목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`        //페이지정보
}

// MmbSocUrlList : 회원알림목록회신
type MmbSocUrlList struct {
	MmbSocUrl string `json:"member_social_url" binding:"required"` //회원소셜URL
}

// CartOpenReqInfo : 카르텔개설요청정보
type CartOpenReqInfo struct {
	MmbNo             string          `json:"member_number" binding:"required"`               //회원번호
	CartNm            string          `json:"cartl_name" binding:"required"`                  //카르텔명
	CartDestn         string          `json:"cartl_desctn" binding:"omitempty"`               //카르텔설명
	CartProfImgUrl    string          `json:"cartl_profle_img_url" binding:"omitempty"`       //카르텔프로필이미지URL
	CartCvrImgUrl     string          `json:"cartl_cover_img_url" binding:"omitempty"`        //카르텔커버이미지URL
	CartMbleCvrImgUrl string          `json:"cartl_mobile_cover_img_url" binding:"omitempty"` //카르텔모바일커버이미지URL
	NtryApvYn         string          `json:"entry_approval_fg" binding:"required"`           //가입승인여부
	CncrnSphrCd       string          `json:"concern_sphere_code" binding:"required"`         //관심분야코드
	MmbSocUrlList     []MmbSocUrlList `json:"member_social_url_list"`                         //회원소셜URL목록
}

// CartOpenCanReqInfo : 카르텔개설취소요청정보
type CartOpenCanReqInfo struct {
	MmbNo         string `json:"member_number" binding:"required"`             //회원번호
	CartOpenReqNo string `json:"cartl_open_request_number" binding:"required"` //카르텔개설요청번호
}

// CartOpenReqDBInfo : 카르텔개설요청DB정보
type CartOpenReqDBInfo struct {
	CartOpenReqRegId       string `json:"cartl_open_request_reg_id"`        //카르텔개설요청등록ID
	CartNm                 string `json:"cartl_name"`                       //카르텔명
	CncrnSphrCd            string `json:"concern_sphere_code"`              //관심분야코드
	NtryApvYn              string `json:"entry_approval_fg"`                //가입승인여부
	CartDestn              string `json:"cartl_desctn"`                     //카르텔설명
	CartProfImgFilePath    string `json:"cartl_profle_img_file_path"`       //카르텔프로필이미지파일경로
	CartCvrImgFilePath     string `json:"cartl_cover_img_file_path"`        //카르텔커버이미지파일경로
	CartMbleCvrImgFilePath string `json:"cartl_mobile_cover_img_file_path"` //카르텔모바일커버이미지파일경로
	SocUrl                 string `json:"social_url"`                       //소셜URL
	Moddt                  string `json:"moddate"`                          //수정일
	Modifr                 string `json:"modusr"`                           //수정자
}

// CartOpenChgReqInfo : 카르텔개설수정요청정보
type CartOpenChgReqInfo struct {
	MmbNo             string          `json:"member_number" binding:"required"`               //회원번호
	CartOpenReqNo     string          `json:"cartl_open_request_number" binding:"required"`   //카르텔개설요청번호
	CartNm            string          `json:"cartl_name" binding:"required"`                  //카르텔명
	CartDestn         string          `json:"cartl_desctn" binding:"omitempty"`               //카르텔설명
	CartProfImgUrl    string          `json:"cartl_profle_img_url" binding:"omitempty"`       //카르텔프로필이미지URL
	CartCvrImgUrl     string          `json:"cartl_cover_img_url" binding:"omitempty"`        //카르텔커버이미지URL
	CartMbleCvrImgUrl string          `json:"cartl_mobile_cover_img_url" binding:"omitempty"` //카르텔모바일커버이미지URL
	NtryApvYn         string          `json:"entry_approval_fg" binding:"required"`           //가입승인여부
	CncrnSphrCd       string          `json:"concern_sphere_code" binding:"required"`         //관심분야코드
	MmbSocUrlList     []MmbSocUrlList `json:"member_social_url_list"`
}

// CartOpenCnfmListReq : 카르텔개설확인목록요청
type CartOpenCnfmListReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 카르텔개설확인목록회신 : 카르텔개설요청목록
type CartOpenReqList struct {
	CartOpenReqNo     string `json:"cartl_open_request_number"`          //카르텔개설요청번호
	CartNo            string `json:"cartl_number"`                       //카르텔번호
	CartNm            string `json:"cartl_name"`                         //카르텔명
	CartOpenReqdt     string `json:"cartl_open_requestdate"`             //카르텔개설요청일
	OpenReqReply      string `json:"open_request_reply"`                 //개설요청회신
	CartOpenReqStCd   string `json:"cartl_open_request_state_code"`      //카르텔개설요청상태코드
	CartOpenReqStCdNm string `json:"cartl_open_request_state_code_name"` //카르텔개설요청상태코드명
}

// CartOpenCnfmListReply : 카르텔개설확인목록회신
type CartOpenCnfmListReply struct {
	CartOpenReqList []CartOpenReqList `json:"cartl_open_request_list"` //카르텔개설요청목록
}

// CartOpenCnfmDtlsReqInfo: 카르텔개설확인상세요청정보
type CartOpenCnfmDtlsReqInfo struct {
	MmbNo         string `json:"member_number" binding:"required"`             //회원번호
	CartOpenReqNo string `json:"cartl_open_request_number" binding:"required"` //카르텔개설요청번호
}

// CartOpenCnfmDtlsRes: 카르텔개설확인상세회신
type CartOpenCnfmDtlsRes struct {
	CartNm            string `json:"cartl_name"`                                     //카르텔명
	CartProfImgUrl    string `json:"cartl_profle_img_url" binding:"omitempty"`       //카르텔프로필이미지URL
	CartCvrImgUrl     string `json:"cartl_cover_img_url" binding:"omitempty"`        //카르텔커버이미지URL
	CartMbleCvrImgUrl string `json:"cartl_mobile_cover_img_url" binding:"omitempty"` //카르텔모바일커버이미지URL
	CartDestn         string `json:"cartl_desctn"`                                   //카르텔설명
	NtryApvYn         string `json:"entry_approval_fg"`                              //가입승인여부
	CncrnSphrCd       string `json:"concern_sphere_code"`                            //관심분야코드
	CartOpenReqdt     string `json:"cartl_open_requestdate"`                         //카르텔개설요청일
	CartOpenReqStCd   string `json:"cartl_open_request_state_code"`                  //카르텔개설요청상태코드
	CartOpenReqStCdNm string `json:"cartl_open_request_state_code_name"`             //카르텔개설요청상태코드명
	OpenReqReply      string `json:"open_request_reply"`                             //개설요청회신
	CartNo            string `json:"cartl_number"`
}

// CartOpenCnfmDtlsReply: 카르텔개설확인상세회신
type CartOpenCnfmDtlsReply struct {
	CartOpenCnfmDtlsRes CartOpenCnfmDtlsRes
	MmbSocUrlList       []MmbSocUrlList `json:"member_social_url_list"` //회원소셜URL목록
}

// UIColrSettpReqInfo : UI색상설정요청정보
type UIColrSettpReqInfo struct {
	MmbNo     string `json:"member_number" binding:"required"`  //회원번호
	UiDvCd    string `json:"ui_div_code" binding:"required"`    //UI구분코드
	UiSettpCd string `json:"ui_settup_code" binding:"required"` //UI설정코드
}

// RecipientsList : UI색상설정요청정보
type RecipientsList struct {
	Recipient string `json:"recipient" binding:"required"` //수신자
}

// CustomRecipientList : UI색상설정요청정보
type CustomRecipientList struct {
	CustomRecipient string `json:"custom_recipient" binding:"required"` //수신자
}

// CartVotNotcSettpReq : 카르텔투표알림요청
type CartVotNotcSettpReq struct {
	MmbNo         string `json:"member_number" binding:"required"`      //회원번호
	CartVotNotcYn string `json:"cartl_vote_note_fg" binding:"required"` //카르텔투표알림여부
}

// RegShtplCartListReq : 등록숏플카르텔목록요청
type RegShtplCartListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 등록숏플카르텔목록회신 : 등록숏플카르텔목록
type RegShtplCartList struct {
	CartNo       string `json:"cartl_number" binding:"required"`  //카르텔번호
	CartImgUrl   string `json:"cartl_img_url" binding:"required"` //카르텔이미지URL
	CartNm       string `json:"cartl_name" binding:"required"`    //카르텔명
	RegShtplCnt  int64  `json:"reg_shrtple_count"`                //등록숏플수
	BltnShtplCnt int64  `json:"bulletin_shrtple_count"`           //게시숏플수
}

// RegShtplCartListReply : 등록숏플카르텔목록회신
type RegShtplCartListReply struct {
	RegShtplCartList []RegShtplCartList   `json:"reg_shrtple_cartl_list"` //등록숏플카르텔목록
	PageInfo         *page.SimplyPageInfo `json:"page_info"`              //페이지정보
}

// RegShtplListReq : 등록숏플목록요청
type RegShtplListReq struct {
	MmbNo      string `json:"member_number" binding:"required"`    //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`     //카르텔번호
	PostStCd   string `json:"post_state_code" binding:"omitempty"` //게시물상태코드
	Srchw      string `json:"srchtext" binding:"omitempty"`        //검색어
	PageNo     int64  `json:"page_number" binding:"required"`      //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`       //페이지당출력레코드수
}

// 등록숏플목록회신 : 등록숏플목록
type RegShtplList struct {
	BrdNo       string `json:"board_number"`    //게시판번호
	BltnNo      string `json:"bulletin_number"` //게시번호
	ShtplImgUrl string `json:"shrtple_img_url"` //숏플이미지URL
	PostStCd    string `json:"post_state_code"` //게시물상태코드
}

// RegShtplListReply : 등록숏플목록회신
type RegShtplListReply struct {
	RegShtplCnt  int64                `json:"reg_shrtple_count"`         //등록숏플수
	BltnShtplCnt int64                `json:"bulletin_shrtple_count"`    //게시숏플수
	RegShtplList []RegShtplList       `json:"reg_shrtple_list" gorm:"-"` //등록숏플목록
	PageInfo     *page.SimplyPageInfo `json:"page_info" gorm:"-"`        //페이지정보
}

// SendEmailReqInfo : 전송이메일요청정보
type SendEmailReqInfo11 struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// SendEmailReqInfo : 전송이메일요청정보
type SendEmailReqInfo struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	Sender     string `json:"sender" binding:"required"`        //발신자
	Recipients string `json:"recipients"`                       //받는사람들
	Subject    string `json:"subject" binding:"required"`
	Text       string `json:"text" binding:"required"`
	Html       string `json:"html" binding:"omitempty"`
}

// SendEmailReply : 전송이메일회신
type SendEmailReply struct {
	ReplyInfo *sesv2.SendEmailOutput `json:"reply_info"` //회신정보
}

// SendEmailReply11 : 대량전송이메일회신
type SendEmailReply11 struct {
	ReplyInfo *sesv2.SendBulkEmailOutput `json:"reply_info"` //회신정보
}

// CreEmlTempReqInfo : 전송이메일요청정보
type CreEmlTempReqInfo struct {
	MmbNo   string `json:"member_number" binding:"required"` //회원번호
	TempNm  string `json:"template_name" binding:"required"` //발신자
	Subject string `json:"subject" binding:"required"`
	Text    string `json:"text" binding:"omitempty"`
	Html    string `json:"html" binding:"required"`
}

// DelEmlTempReqInfo : 삭제이메일템플릿요청정보
type DelEmlTempReqInfo struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	TempNm string `json:"template_name" binding:"required"` //발신자
}

// EmlTempListReqInfo : 이메일템플릿목록요청정
type EmlTempListReqInfo struct {
	MmbNo     string `json:"member_number" binding:"required"` //회원번호
	NextToken string `json:"next_token" binding:"omitempty"`   //발신자
	PageSize  int    `json:"page_size" binding:"required"`
}

// EmlTempCheckReqInfo : 이메일템플릿목록요청정
type EmlTempCheckReqInfo struct {
	MmbNo     string `json:"member_number" binding:"required"`     //회원번호
	EmlTempNm string `json:"eml_template_name" binding:"required"` //회원번호
}

// SendEmailInfo : 수신자이메일정보
type SendEmailInfo struct {
	Nick string `json:"nickname" gorm:"column:nick"` //닉네임
	Eml  string `json:"email" gorm:"column:eml"`     //이메일
}
