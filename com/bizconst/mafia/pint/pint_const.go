package pint

// 명명규칙
const (
	PrefixRegIdPint        = "PR" // 포인트등록ID
	PrefixRegIdPintChag    = "PC" // 포인트충전등록ID
	PrefixRegIdPintChagPmt = "PS" // 포인트충전결제등록ID
	PrefixRegIdPintAcml    = "PA" // 포인트적립등록ID
	PrefixRegIdPintUse     = "PU" // 포인트사용등록ID
	PrefixRegIdPintWdrwReq = "PW" // 포인트출금요청등록ID

	SuffixRegId4 = 4

	PrefixNoPint        = "PR" // 포인트번호
	PrefixNoPintChag    = "PC" // 포인트충전번호
	PrefixNoPintChagPmt = "CS" // 포인트충전결제번호
	PrefixNoPintAcml    = "PA" // 포인트적립번호
	PrefixNoPintUse     = "PU" // 포인트사용번호
	PrefixNoPintWdrwReq = "PW" // 포인트출금요청번호

	SuffixNo18 = 18
)

// 공통코드그룹
const (
	CdGrpPintAcml = "PT003" // 포인트적립코드
	CdGrpPintUse  = "PT005" // 포인트사용코드

)

// 공통코드
const (
	// 포인트 상태 코드    PintStCd
	PintStRegistration = "PT00100001" // 등록
	PintStUse          = "PT00100002" // 사용
	PintStUnused       = "PT00100003" // 미사용
	PintStStop         = "PT00100004" // 중지

	// 포인트 출금 상태 코드   PintWdrwStCd
	PintWdrwStRequest    = "PT00200001" // 요청
	PintWdrwStInProgress = "PT00200002" // 처리중
	PintWdrwStComplete   = "PT00200003" // 완료
	PintWdrwStRefusal    = "PT00200004" // 거부

	// 포인트적립코드
	PintAcmlCdChag     = "PT00300001"  // 충전
	PintAcmlCdEvnt     = "PT00300002 " // 이벤트
	PintAcmlCdRefd     = "PT00300003"  // 환불
	PintAcmlCdSpos     = "PT00300004"  // 후원
	PintAcmlCdPintExch = "PT00300005"  // 포인트 교환
	PintAcmlCdWdrwRej  = "PT00300006"  // 출금 거부

	// 포인트적립상태코드
	PintAcmlStCdInProgress = "PT00400001" // 적립 중
	PintAcmlStCdCplt       = "PT00400002" // 적립 완료
	PintAcmlStCdFlr        = "PT00400003" // 적립 실패

	// 포인트사용코드
	PintUseCdSscrpPlanPmt = "PT00500001" // 구독 플랜 결제
	PintUseCdSpos         = "PT00500002" // 후원
	PintUseCdEvntPtcn     = "PT00500003" // 이벤트 참여
	PintUseCdSysAdj       = "PT00500004" // 시스템 조정
	PintUseCdChagCan      = "PT00500005" // 충전 취소
	PintUseCdPintExch     = "PT00500006" // 포인트 교환
	PintUseCdSposPintSttl = "PT00500007" // 후원 포인트 정산
	PintUseCdNftPch       = "PT00500008" // NFT 구매

	// 포인트사용상태코드
	PintUseStCdInProgress = "PT00600001" // 사용 중
	PintUseStCdCplt       = "PT00600002" // 사용 완료
	PintUseStCdFlr        = "PT00600003" // 사용 실패

	// 회원보유포인트상태코드
	MmbHoldPintStCdInProgress = "PT00700001" // 사용 중
	MmbHoldPintStCdSpns       = "PT00700002" // 중지

	// 포인트연동구분코드
	PintGearDvCdIsd  = "PT00800001" // 내부
	PintGearDvCdExtn = "PT00800002" // 외부

	// 포인트구분코드
	PintDvCdPy  = "PT00900001" // 유료
	PintDvCdFre = "PT00900002" // 무료
)
