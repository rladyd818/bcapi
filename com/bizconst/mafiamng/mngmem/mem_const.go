package mngmem

const (
	// 검색 escape 문자열
	EscStr = "#"

	// YN flag
	FlagY = "Y"
	FlagN = "N"

	// date format
	DateSpecifiersYMDHIS = "%Y-%m-%d %H:%i:%s"
	DateSpecifiersYMD    = "%Y-%m-%d"

	// 회원일자검색구분코드
	MmbDtSrchDvNtrydt  = "MB00900001" // 가입일
	MmbDtSrchDvWtddt   = "MB00900002" // 탈퇴일
	MmbDtSrchDvInactdt = "MB00900003" // 휴면일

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

	// 코인토큰코드
	CoinTknEth    = "BC00200001"
	CoinTknKlaytn = "BC00200002"
	CoinTknMafi   = "BC00200003"

	// 공통코드그룹
	CdGrpMmbSt          = "MB005" // 회원상태코드
	CdGrpStkSt          = "NF004" // NFT카드스테이킹상태코드
	CdGrpStkHisPrSchDiv = "NF010" // 스테이킹이력기간검색구분코드
	CdGrpInoutDv        = "CM006" //내외부구분코드
	CdGrpTrDv           = "WL002" //전송구분코드
	CdGrpTrSt           = "WL003" //전송상태코드

	// 스테이킹이력기간검색구분코드
	StkTrmStrdt = "NF01000001"
	StkTrmEnddt = "NF01000002"

	// 회원상태코드
	Nothing               = ""           //Nothing 비회원
	Socialcertfccompl     = "MB00500001" //socialcertfccompl	소셜인증완료
	Smscompl              = "MB00500002" //otpcertfccompl	휴대폰인증완료
	Concernsphereregcompl = "MB00500003" //concernsphereregcompl	관심분야등록완료
	Pinnumbersettupcompl  = "MB00500004" //nicknameregcompl	닉네임등록완료
	Nicknameregcompl      = "MB00500005" //pinnumbersettupcompl	핀번호설정완료(회원등록완료)
	Memberstatestop       = "MB00500006" //memberstatestop	회원상태정지
	Memberstatewithddt    = "MB00500007" //memberstatewithddt	회원상태탈퇴
	Memberstateinatvt     = "MB00500008" //memberstateinatvt	회원상태휴면

	// v2 회원가입절차 중 확인하는 회원상태코드
	Step1Compl   = Socialcertfccompl
	Step2Compl   = Smscompl
	Step3Compl   = Pinnumbersettupcompl
	Step4Compl   = Concernsphereregcompl
	StepAllCompl = Nicknameregcompl

	// 기간검색구분코드
	SrchDvPeriodRegdt = "CM00900001" //등록일
	SrchDvPeriodModdt = "CM00900002" //수정일

	// 지갑거래검색구분코드
	SrchDvWltTrscWdrwMmb = "WL00400001" //출금자명
	SrchDvWltTrscRcvMmb  = "WL00400002" //입금자명

	// 게시물 상태코드
	CartPostTempSave = "CA00900001" // 임시저장
	CartPosting      = "CA00900002" // 게시중
	CartPostDeleted  = "CA00900003" // 삭제

	// 게시판 유형코드
	CartBrdTypeNoticemttrs = "CA00700001" // 공지사항
	CartBrdTypeSingleLine  = "CA00700002" // 한줄응원
	CartBrdTypeNormal      = "CA00700003" // 일반
)
