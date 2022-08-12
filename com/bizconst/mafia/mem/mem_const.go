package mem

// 공통코드
const (
	MmbGrdCapo     = "MB00700001" //	카포
	MmbGrdGangster = "MB00700002" //	갱스터
	MmbGrdCommon   = "MB00700003" //	시민
)

const (
	AppleAudOrIss                       string = "https://appleid.apple.com"
	AppleIdTokenVerificationKeyEndpoint string = "https://appleid.apple.com/auth/keys"
	GoogleEndpointProfile               string = "https://www.googleapis.com/oauth2/v2/userinfo"
	KakaoEndpointUser                   string = "https://kapi.kakao.com/v2/user/me"
)

// 회원 상태 코드
type Status string

const (
	// 회원상태코드
	Nothing               = Status("")           //Nothing 비회원
	Socialcertfccompl     = Status("MB00500001") //socialcertfccompl	소셜인증완료
	Smscertfccompl        = Status("MB00500002") //smscertfccompl	sms인증완료
	Concernsphereregcompl = Status("MB00500003") //concernsphereregcompl	관심분야등록완료
	Nicknameregcompl      = Status("MB00500004") //nicknameregcompl	닉네임등록완료
	Pinnumbersettupcompl  = Status("MB00500005") //pinnumbersettupcompl	핀번호설정완료(회원등록완료)
	Memberstatestop       = Status("MB00500006") //memberstatestop	회원상태정지
	Memberstatewithddt    = Status("MB00500007") //memberstatewithddt	회원상태탈퇴
	Memberstateinatvt     = Status("MB00500008") //memberstateinatvt	회원상태휴면

	// 토큰타입
	TokenTypeB = "b"
	TokenTypeP = "p"
)

// 오류코드
const (

	// 마이페이지 오류
	E000700001    = "E000700001"
	E000700001Msg = "회원정보를 가져오는 중에 오류가 발생했습니다."
	E000700002    = "E000700002"
	E000700002Msg = "카드목록을 가져오는 중에 오류가 발생했습니다."
	E000700003    = "E000700003"
	E000700003Msg = "프로필 업데이트 중에 오류가 발생했습니다."
	E000700004    = "E000700004"
	E000700004Msg = "친구목록을 가져오는 중에 오류가 발생했습니다."
	E000700005    = "E000700005"
	E000700005Msg = "요청이 올바르지 않습니다."
	E000700006    = "E000700006"
	E000700006Msg = "알람 설정중 오류가 발생했습니다."
	E000700007    = "E000700007"
	E000700007Msg = "카르텔 목록을 가져오는 중에 오류가 발생했습니다."
	E000700008    = "E000700008"
	E000700008Msg = "차단한 회원 목록을 가져오는 중에 오류가 발생했습니다"
	E000700009    = "E000700009"
	E000700009Msg = "해당 회원을 차단하는 도중 오류가 발생했습니다."
	E000700010    = "E000700010"
	E000700010Msg = "공지사항을 불러오는 중에 오류가 발생했습니다."
	E000700011    = "E000700011"
	E000700011Msg = "FAQ 목록을 가져오는 중에 오류가 발생했습니다."
	E000700012    = "E000700012"
	E000700012Msg = "해당 내용을 불러오는 중 오류가 발생했습니다."
)
