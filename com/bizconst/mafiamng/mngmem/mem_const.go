package mngmem

const (
	// YN flag
	FlagY = "Y"
	FlagN = "N"

	// date format
	DateFormatForView   = "2006-01-02 15:04:05"
	DateSpecifiersForDb = "%Y-%m-%d %h:%i:%s"

	// blockchain domain names
	KltnMainNetDomain = "https://scope.klaytn.com/"
	KltnTestNetDomain = "https://baobab.scope.klaytn.com/"

	// prefix transaction id
	TrnsIdPrefix = "0x"

	// blockchain explorer path
	BlkchnExplrKltnTnPathPrefix = "tx/"
	BlkchnExplrKltnMnPathSuffix = ""

	// 블록체인 구분 코드
	BlkchnKlaytn   = "BC00100001"
	BlkchnEthereum = "BC00100002"

	// 공통코드그룹
	CdGrpMmbSt          = "MB005" // 회원상태코드
	CdGrpStkSt          = "NF004" // NFT카드스테이킹상태코드
	CdGrpStkHisPrSchDiv = "NF010" // 스테이킹이력기간검색구분코드

	// 스테이킹이력기간검색구분코드
	StkTrmStrdt = "NF01000001"
	StkTrmEnddt = "NF01000002"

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
)

var (
	// blockchain division code to name
	BlkchnCdToNm = map[string]string{
		"BC00100001": "Klaytn",
		"BC00100002": "Ethereum",
	}
)
