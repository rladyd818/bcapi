package common

import (
	"time"

	bmlcommon "bcapi/com/bizmodels/common"

	"github.com/gin-gonic/gin"
)

// TestAppSessTknReqInfo : 테스트용 앱세션토큰 요청 정보
type TestAppSessTknReqInfo struct {
	MmbRegId     string `json:"member_reg_id" binding:"required"`             //회원등록ID
	CntnDvCd     string `json:"conn_div_code" binding:"required"`             //접속구분코드
	MmbSocCertCd string `json:"member_social_certfc_code" binding:"required"` //회원소셜인증코드
	Udid         string `json:"uniq_device_id" binding:"required"`            //UDID
	MbleOsCd     string `json:"mobile_opsys_code" binding:"required"`         //모바일OS코드
	OsVer        string `json:"opsys_version" binding:"omitempty"`            //OS버전
	PushId       string `json:"push_id" binding:"required"`                   //PUSHID
	AppVer       string `json:"app_version" binding:"required"`               //앱버전
	CntnIp       string `json:"conn_ip" binding:"required"`                   //접속IP
}

// AppSessTknReqInfo : 앱세션토큰 요청 정보
type AppSessTknReqInfo struct {
	CntnDvCd string `json:"conn_div_code" binding:"required"`     //접속구분코드
	Udid     string `json:"uniq_device_id" binding:"required"`    //UDID
	MbleOsCd string `json:"mobile_opsys_code" binding:"required"` //모바일OS코드
	OsVer    string `json:"opsys_version" binding:"omitempty"`    //OS버전
	PushId   string `json:"push_id" binding:"required"`           //PUSHID
	AppVer   string `json:"app_version" binding:"required"`       //앱버전
	CntnIp   string `json:"conn_ip" binding:"required"`           //접속IP
}

// AppSessTknReplyInfo : 앱세션토큰 회신 정보
type AppSessTknReplyInfo struct {
	SessTkn   string `json:"session_token"`   //세션토큰
	AppExecCd string `json:"app_execu_code"`  //앱실행코드
	UpdateCd  string `json:"update_code"`     //업데이트코드
	LnkCd     string `json:"lnk_code"`        //링크코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
	NotcCtt   string `json:"note_contents"`   //알림내용
	LnkUrl    string `json:"lnk_url"`         //링크URL
}

// RedisTokenInfo : Redis 저장용 키
type RedisTokenInfo struct {
	TokenInfo       string `json:"key"`          //토큰정보
	RsaPrivateKey   string `json:"rsapkey"`      //RSA 개인키
	RsaPublicKey    string `json:"rsapubkey"`    //RSA 공개키
	AppRsaPublicKey string `json:"apprsapubkey"` //앱 RSA 공개키
	SessionAesKey   string `json:"aeskey"`       //AES 대칭키
}

// WebAppTokenInfo : 토큰 정보
// 토큰 구성 : 토큰타입코드[0]+접속구분코드[1]+회원소셜인증코드[2]+회원번호[3]+회원등록ID[4]+회원접속IP[5]+앱UDID[6]+timestamp[7]
// 토큰타입 : Public(B),Private(P),Security(S)
// 접속구분코드 : CM00500001	APP, CM00500002	Web, CM00500003	Mobile Web
// 회원소셜인증코드 :
// 회원번호 :
// 회원등록ID :
// 회원상태코드 : 미인증(STNC,MB00700001),가입완료(STCC, MB00700002),회원탈퇴(STMR, MB00700003),휴면회원(STIM, MB00700004),정지회원(STSM, MB00700005
// 회원접속IP :
// 앱UDID :
// timestamp : application system datetime
type WebAppTokenInfo struct {
	TokenType         string        //토큰타입
	TokenCntnDvCd     string        //접속구분코드
	TokenMmbSocCertCd string        //회원소셜인증코드
	TokenMmbNo        string        //회원번호
	TokenMmbRegID     string        //회원등록ID
	TokenMmbStCd      string        //회원상태코드
	TokenMmbCntnIP    string        //회원접속IP
	TokenUDID         string        //앱UDID
	TokenTimeStamp    string        //timestamp
	TokenTimeGap      time.Duration //time gap
}

// 삭제 예정
type GetAndCheckWebAppTokenInfo struct {
	TokenInfo  WebAppTokenInfo
	TokenCheck bool  // 토큰 체크 결과
	ResultH    gin.H // 결과
}

// MmbGrdCd : 회원정보, 회원가입카르텔 테이블의 회원등급코드
type MmbGrdCd struct {
	MmbGrdCd     string `json:"member_grade_code" gorm:"column:mmb_grd_cd"`            //회원등급코드
	CartMmbGrdCd string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` //카르텔회원등급코드
}

// ApndFileRegUrlReqInfo : 첨부파일등록URL요청정보
type ApndFileRegUrlReqInfo struct {
	MmbNo        string `json:"member_number" binding:"required"`          //회원번호
	FileUpldCd   string `json:"file_upload_code" binding:"required"`       //파일업로드코드
	ApndFileDvCd string `json:"appendix_file_div_code" binding:"required"` //첨부파일구분코드
	ApndFileNm   string `json:"appendix_file_name" binding:"required"`     //첨부파일명
}

// ApndFileRegUrlReplyInfo : 첨부파일등록URL회신정보
type ApndFileRegUrlReplyInfo struct {
	FileUrl string `json:"file_url"` //파일URL
}

// 트랜잭션전송수수료조회 요청
type TrsnTrmsCommInq struct {
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"`    //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`        //코인토큰코드
	RcvWltAddr string `json:"receive_wallet_address" binding:"required"` //입금지갑주소
}

// 트랜잭션전송수수료조회 응답
type TrsnTrmsCommInqReply struct {
	TrmsComm string `json:"tranmsn_commis"` //전송수수료
}

//	MmbInfoReq :  회원 정보 요청
type MmbInfoReq struct {
	MmbNo    string `json:"member_number" binding:"required"`         //회원번호
	InqMmbNo string `json:"inquiry_member_number" binding:"required"` //조회회원번호
	CartNo   string `json:"cartl_number" binding:"omitempty"`         //카르텔번호

}

// 회원정보회신 - 관심분야목록
type MmbBasicInfo struct {
	MmbNo         string `json:"member_number" gorm:"column:mmb_no"`                 //회원번호
	ProfNftCrdImg string `json:"profle_nft_card_img" gorm:"column:img_logic_path"`   //프로필NFT카드이미지
	Nick          string `json:"nickname" gorm:"column:nick"`                        //닉네임
	StMsg         string `json:"state_message" gorm:"column:st_msg"`                 //상태메시지
	VstCnt        int64  `json:"visitor_count" gorm:"column:vist_tcnt"`              //방문자수
	WrtgAtclCnt   int64  `json:"writing_articles_count" gorm:"column:cart_post_cnt"` //작성글수
	MmbFrndYn     string `json:"member_friend_fg"`                                   //회원친구여부
	BlkMmbYn      string `json:"blok_member_fg"`                                     //차단회원여부
}

// 회원정보회신 - 관심분야목록
type CncrnSphrList struct {
	CncrnSphrCd     string `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"` //관심분야코드
	CncrnSphrNm     string `json:"concern_sphere_name" gorm:"column:com_cd_nm"`     //관심분야명
	CncrnSphrImgUrl string `json:"concern_sphere_img_url" gorm:"column:img_url"`    //관심분야이미지url
}

// MmbInfoReply : 회원 정보 회신
type MmbInfoReply struct {
	MmbBasicInfo  MmbBasicInfo
	CncrnSphrList []CncrnSphrList `json:"concern_sphere_list"` //관심분야목록
}

// MmbNtryCartListReq : 회원가입카르텔목록요청
type MmbNtryCartListReq struct {
	MmbNo      string `json:"member_number" binding:"required"`         //회원번호
	InqMmbNo   string `json:"inquiry_member_number" binding:"required"` //조회회원번호
	PageNo     int64  `json:"page_number" binding:"required"`           //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`            //페이지당출력레코드수
}

// 회원가입카르텔목록회신 : 카르텔검색결과
type CartSrchRslt struct {
	CartNo     string `json:"cartl_number" gorm:"column:cart_no"`         //카르텔번호
	CartNm     string `json:"cartl_name" gorm:"column:cart_nm"`           //카르텔명
	CartImgUrl string `json:"cartl_img_url" gorm:"column:img_logic_path"` //카르텔이미지URL
}

// MmbNtryCartListReply : 회원가입카르텔목록회신
type MmbNtryCartListReply struct {
	CartSrchRslt []CartSrchRslt         `json:"cartl_search_result"` //카르텔검색결과
	PageInfo     bmlcommon.PageDtlsInfo `json:"page_info"`           //페이지정보
}

// FrndAddInfoReq : 친구추가정보요청
type FrndAddInfoReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        //회원번호
	FrndMmbNo string `json:"friend_member_number" binding:"required"` //친구회원번호
	NotcYn    string `json:"note_fg" binding:"required"`              //알림여부
}

// FrndDelInfoReq : 친구삭제정보요청
type FrndDelInfoReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        //회원번호
	FrndMmbNo string `json:"friend_member_number" binding:"required"` //친구회원번호
}

// MmbBlkInfoReq : 회원차단정보요청
type MmbBlkInfoReq struct {
	MmbNo    string `json:"member_number" binding:"required"`      //회원번호
	BlkMmbNo string `json:"blok_member_number" binding:"required"` //차단회원번호
}

// FrndNpotNotcReq : 친구새글알림요청
type FrndNpotNotcReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        //회원번호
	FrndMmbNo string `json:"friend_member_number" binding:"required"` //친구회원번호
	NotcYn    string `json:"note_fg" binding:"required"`              //알림여부
}

// PostListForMmbNtryCartPostListInqReq 게시물목록
type PostListForMmbNtryCartPostListInqReq struct {
	BltnNo           string `json:"bulletin_number"`         //게시번호
	MmbNo            string `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	Ctt              string `json:"contents"`                //내용
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	Regdt            string `json:"registdate"`              //등록일
}

// PostFileListForMmbNtryCartPostListInqReq 게시물파일목록
type PostFileListForMmbNtryCartPostListInqReq struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
}

// PushCM00900001 : 마피아 공지 알림
type PushCM00900001 struct {
	NotcTypCd string `json:"note_type_code"`  //알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
	NotiNo    string `json:"notice_number"`   //공지번호
}

// PushCM00900002 : 친구 알림
type PushCM00900002 struct {
	NotcTypCd string `json:"note_type_code"`  //알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
	CartNo    string `json:"cartl_number"`    //카르텔번호
	BrdNo     string `json:"board_number"`    //게시판번호
	BltnNo    string `json:"bulletin_number"` //게시번호
}

// PushCM00900003 : 보상 지급 알림
type PushCM00900003 struct {
	NotcTypCd string `json:"note_type_code"`  //알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
}

// PushCM00900004 : 회원 초대 알림
type PushCM00900004 struct {
	NotcTypCd string `json:"note_type_code"`  //알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
}

// PushCM00900005 : 카르텔 회원 가입 승인 알림
type PushCM00900005 struct {
	NotcTypCd string `json:"note_type_code"`  //알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
}

// PushCM00900006 : 카르텔 공지 사항 등록 알림
type PushCM00900006 struct {
	NotcTypCd string `json:"note_type_code"`  //알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
	CartNo    string `json:"cartl_number"`    //카르텔번호
	BrdNo     string `json:"board_number"`    //게시판번호
	BltnNo    string `json:"bulletin_number"` //게시번호
}

// PushCM00900007 : 카르텔 게시판 본인 게시글에 댓글 등록 알림
type PushCM00900007 struct {
	NotcTypCd string `json:"note_type_code"`  //알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
	CartNo    string `json:"cartl_number"`    //카르텔번호
	BrdNo     string `json:"board_number"`    //게시판번호
	BltnNo    string `json:"bulletin_number"` //게시번호
}

// PushCM00900008 : 카르텔 게시판 게시글에 감정 등록 알림
type PushCM00900008 struct {
	NotcTypCd string `json:"note_type_code"`  //알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
	CartNo    string `json:"cartl_number"`    //카르텔번호
	BrdNo     string `json:"board_number"`    //게시판번호
	BltnNo    string `json:"bulletin_number"` //게시번호
}

// PushCM00900009 : 카르텔 회원 정지 알림
type PushCM00900009 struct {
	NotcTypCd string `json:"note_type_code"`  //알림유형코드
	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
}

// AppVerInfoReq : 앱버전정보요청
type AppVerInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	AppVer string `json:"app_version" binding:"required"`   //앱버전
}

// AppVerInfoReply : 앱버전정보회신
type AppVerInfoReply struct {
	//UpdateCd  string `json:"update_code" gorm:"update_cd"` //업데이트코드
	//VerInfo   string `json:"version_info" gorm:"app_ver"`  //버전정보
	//UpdateUrl string `json:"update_url" gorm:"lnk_url"`    //업데이트URL
	UpdateCd  string `json:"update_code"`    //업데이트코드
	UpdateMsg string `json:"update_message"` //업데이트메시지
	UpdateUrl string `json:"update_url"`     //업데이트URL
}

// NewNoInfo : 신규 번호
type NewNoInfo struct {
	NewNo string `json:"new_number" gorm:"column:new_no"` //신규번호
}

// BizWltCre : 업무지갑생성
type BizWltCre struct {
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
}
