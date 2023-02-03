package mngevt

const (
	// rules : reg id
	PrefixRegIdEvnt = "EV"

	SuffixRegIdEvnt = 4

	// rules : no
	PrefixNoEvnt    = "EV"
	PrefixNoAirDp   = "AD"
	PrefixNoVotEvnt = "VE"
	PrefixNoVotOpto = "OP"

	SuffixNoEvnt    = 18
	SuffixNoAirDp   = 18
	SuffixNoVotEvnt = 18
	SuffixNoVotOpto = 18

	// 이벤트기간검색구분코드
	EvntSrcdyStrdt = "EV00700001" //	시작일
	EvntSrcdyEnddt = "EV00700002" //	종료일

	// 이벤트출력유형코드
	EvntPrnTypNothing = "EV00600001" // 없음
	EvntPrnTypTxt     = "EV00600002" //	텍스트
	EvntPrnTypHtml    = "EV00600003" //	HTML
	EvntPrnTypFile    = "EV00600004" //	FILE

	EvntScrnCdGrp = "CM002" // 이벤트화면 - 링크화면그룹코드

	// 카르텔 상태코드
	CartReg     = "CA00100001" // 등록
	CartUsing   = "CA00100002" // 운영중
	CartSuspend = "CA00100003" // 중단
	CartLockOut = "CA00100004" // 폐쇄
)
