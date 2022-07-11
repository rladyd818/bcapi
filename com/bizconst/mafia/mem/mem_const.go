package mem

// 공통코드
const (
	MmbGrdCapo     = "MB00700001" //	카포
	MmbGrdGangster = "MB00700002" //	갱스터
	MmbGrdCommon   = "MB00700003" //	시민
)

var (
	// 소셜 인증 공급자의 공통코드와 공급자명
	ProvidersName = map[string]string{
		"MB00400001": "kakao",
		"MB00400002": "apple",
		"MB00400003": "google",
	}
	// 소셜 인증 공급자별 로그인 구분 코드
	ProviderLoginDvCd = map[string]string{
		"kakao":  "MB00200001",
		"apple":  "MB00200002",
		"google": "MB00200003",
	}
	// 소셜 로그인 성공여부의 코드
	StLoginSocial = map[string]string{
		"Y": "MB00300001",
		"N": "MB00300002",
	}
	// 회원상태코드 메시지
	StMsgMmb = map[string]string{
		"":           "비회원",
		"MB00500001": "소셜인증완료",
		"MB00500002": "sms인증완료",
		"MB00500003": "관심분야등록완료",
		"MB00500004": "닉네임등록완료",
		"MB00500005": "핀번호설정완료(회원등록완료)",
		"MB00500006": "회원상태정지",
		"MB00500007": "회원상태탈퇴",
		"MB00500008": "회원상태휴면",
	}
)

// 회원 상태 코드
type Status string

const (
	// 회원상태코드
	Nothing               = Status("")           // 비회원 또는 회원등록완료(핀번호설정마침)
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
