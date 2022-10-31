package mem

const MafiaDomain = "mafianft.com"

// 공통코드
const (
	RevokeAplUri = "https://appleid.apple.com/auth/revoke"
	// ContentType is the one expected by Apple
	ContentType = "application/x-www-form-urlencoded"
	// UserAgent is required by Apple or the request will fail
	UserAgent = "go-signin-with-apple"
	// AcceptHeader is the content that we are willing to accept
	AcceptHeader = "application/json"

	// 소셜구분코드
	Kko = "MB00400001"
	Apl = "MB00400002"
	Ggl = "MB00400003"

	// 접속구분코드
	CntnDvApp    = "CM00500001"
	CntnDvWeb    = "CM00500002"
	CntnDvMblWeb = "CM00500003"

	MmbGrdCapo     = "MB00700001" //	카포
	MmbGrdGangster = "MB00700002" //	갱스터
	MmbGrdCommon   = "MB00700003" //	시민

	AppleAudOrIss                       string = "https://appleid.apple.com"
	AppleIdTokenVerificationKeyEndpoint string = "https://appleid.apple.com/auth/keys"
	GoogleEndpointProfile               string = "https://www.googleapis.com/oauth2/v2/userinfo"
	KakaoEndpointUser                   string = "https://kapi.kakao.com/v2/user/me"

	// 토큰타입
	TokenTypeB = "b"
	TokenTypeP = "p"

	// 회원상태코드
	Nothing               = ""           //Nothing 비회원
	Socialcertfccompl     = "MB00500001" //socialcertfccompl	소셜인증완료
	Otpcertfccompl        = "MB00500002" //otpcertfccompl	otp인증완료
	Concernsphereregcompl = "MB00500003" //concernsphereregcompl	관심분야등록완료
	Nicknameregcompl      = "MB00500004" //nicknameregcompl	닉네임등록완료
	Pinnumbersettupcompl  = "MB00500005" //pinnumbersettupcompl	핀번호설정완료(회원등록완료)
	Memberstatestop       = "MB00500006" //memberstatestop	회원상태정지
	Memberstatewithddt    = "MB00500007" //memberstatewithddt	회원상태탈퇴
	Memberstateinatvt     = "MB00500008" //memberstateinatvt	회원상태휴면

	CdGrpIdConcernsphere = "CM004" // 관심분야공통코드그룹아이디

	// 디바이스 상태 코드
	DvicStReg    = "AP00400001" //	등록
	DvicStUsing  = "AP00400002" //	사용
	DvicStUnused = "AP00400003" //	미사용

	// 회원가입유형코드
	MmbNtryTpApp   = "MB00800001" //	앱회원가입
	MmbNtryTpMblWb = "MB00800002" //	모바일웹회원가입
	MmbNtryTpPcWb  = "MB00800003" //	웹회원가입

	// 로그인구분코드
	LgnDvAppKko    = "MB00200001" //	APP 카카오 로그인
	LgnDvAppApl    = "MB00200002" //	APP 애플 로그인
	LgnDvAppGgl    = "MB00200003" //	APP 구글 로그인
	LgnDvMblWebKko = "MB00200004" //	모바일웹 카카오 로그인
	LgnDvMblWebApl = "MB00200005" //	모바일웹 애플 로그인
	LgnDvMblWebGgl = "MB00200006" //	모바일웹 구글 로그인
)
