package mem

// 공통코드
const (
	MmbGrdCapo     = "MB00700001" //	카포
	MmbGrdGangster = "MB00700002" //	갱스터
	MmbGrdCommon   = "MB00700003" //	시민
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
