package common

import "time"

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
// 토큰타입 : Public(B),Private(P),Security(S)
type WebAppTokenInfo struct {
	TokenType          string        //토큰타입
	TokenCntnDvCd      string        //접속구분코드
	TokenMmbSocCertCd  string        //회원소셜인증코드
	TokenMmbNo         string        //회원번호
	TokenMmbRegID      string        //회원등록ID
	TokenMmbStCd       string        //회원상태코드
	TokenMmbCntnIP     string        //회원접속IP
	TokenAplFprnt      string        //어플리케이션 지문 : 앱UDID, 웹브라우져지문등
	TokenTimeStamp     string        //timestamp
	TokenTimeGap       time.Duration //time gap
	TokenSessionAESKey string        //세션AES대칭키
}

// SrchReqInfo : 검색요청정보
type SrchReqInfo struct {
	Srchw string `json:"srchtext" binding:"required"` //검색어
}

// SrchReplyInfo : 검색회신정보
type SrchReplyInfo struct {
	UsrSrchRslt      string `json:"user_search_result"`      //사용자검색결과
	MmbNo            string `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	CartSrchRslt     string `json:"cartl_search_result"`     //카르텔검색결과
	CartNo           string `json:"cartl_number"`            //카르텔번호
	CartNm           string `json:"cartl_name"`              //카르텔명
	CartImgUrl       string `json:"cartl_img_url"`           //카르텔이미지URL
	AllAtclCnt       string `json:"all_articles_count"`      //전체글수
	NpotCnt          string `json:"nwpost_count"`            //새글수
}

// MmbListInqReqInfo : 회원목록조회요청정보
type MmbListInqReqInfo struct {
	PageNo     string `json:"page_number" binding:"required"` //페이지번호
	Pagerecnum string `json:"pagerecnum" binding:"required"`  //페이지당출력레코드수
}

// MmbListInqReplyInfo : 회원목록조회회신정보
type MmbListInqReplyInfo struct {
	MmbNo            string `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	PageInfo         string `json:"page_info"`               //페이지정보
	TotRecCnt        string `json:"tot_record_count"`        //총레코드수
	TotPageCnt       string `json:"tot_page_count"`          //총페이지수
	Page             string `json:"page"`                    //페이지
	BefPage          string `json:"before_page"`             //전페이지
	NextPage         string `json:"next_page"`               //다음페이지
}

// CartSrchListReqInfo : 카르텔검색목록요청정보
type CartSrchListReqInfo struct {
	Srchw      string `json:"srchtext" binding:"required"`    //검색어
	PageNo     string `json:"page_number" binding:"required"` //페이지번호
	Pagerecnum string `json:"pagerecnum" binding:"required"`  //페이지당출력레코드수
}

// CartSrchListReplyInfo : 카르텔검색목록회신정보
type CartSrchListReplyInfo struct {
	CartNo     string `json:"cartl_number"`       //카르텔번호
	CartNm     string `json:"cartl_name"`         //카르텔명
	CartImgUrl string `json:"cartl_img_url"`      //카르텔이미지URL
	AllAtclCnt string `json:"all_articles_count"` //전체글수
	NpotCnt    string `json:"nwpost_count"`       //새글수
	TotRecCnt  string `json:"tot_record_count"`   //총레코드수
	TotPageCnt string `json:"tot_page_count"`     //총페이지수
	Page       string `json:"page"`               //페이지
	BefPage    string `json:"before_page"`        //전페이지
	NextPage   string `json:"next_page"`          //다음페이지
}

// MmbInfoReq : 회원정보요청
type MmbInfoReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// MmbInfoReply : 회원정보회신
type MmbInfoReply struct {
	MmbNo           string `json:"member_number"`          //회원번호
	ProfNftCrdImg   string `json:"profle_nft_card_img"`    //프로필NFT카드이미지
	Nick            string `json:"nickname"`               //닉네임
	StMsg           string `json:"state_message"`          //상태메시지
	VstrCnt         string `json:"visitor_count"`          //방문자수
	WrtgAtclCnt     string `json:"writing_articles_count"` //작성글수
	CncrnSphrList   string `json:"concern_sphere_list"`    //관심분야목록
	CncrnSphrImgUrl string `json:"concern_sphere_img_url"` //관심분야이미지URL
}

// MmbNtryCartListReq : 회원가입카르텔목록요청
type MmbNtryCartListReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// MmbNtryCartListReply : 회원가입카르텔목록회신
type MmbNtryCartListReply struct {
	CartSrchRslt string `json:"cartl_search_result"` //카르텔검색결과
	CartNo       string `json:"cartl_number"`        //카르텔번호
	CartNm       string `json:"cartl_name"`          //카르텔명
	CartImgUrl   string `json:"cartl_img_url"`       //카르텔이미지URL
}

// FrndAddReq : 친구추가요청
type FrndAddReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        //회원번호
	FrndMmbNo string `json:"friend_member_number" binding:"required"` //친구회원번호
}

// FrndDelReq : 친구삭제요청
type FrndDelReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        //회원번호
	FrndMmbNo string `json:"friend_member_number" binding:"required"` //친구회원번호

}

// FrndBlkReq : 친구차단요청
type FrndBlkReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        //회원번호
	FrndMmbNo string `json:"friend_member_number" binding:"required"` //친구회원번호

}
