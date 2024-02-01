package ssc

const (
	// 판매유형코드
	SscrpPlanMinimumPrice = 3000

	// 파일업로드코드
	FileUploadCdSscrpPlanIconImg = "CM00700023" // 구독플랜아이콘 이미지

	// 이미지해상도코드
	ImgResolCd64 = "CM00300064" // 64*64

	// 회원구독상태코드
	MmbSscrpStCdSscrp    = "SS00400001" // 구독 중
	MmbSscrpStCdNotSscrp = "SS00400002" // 구독 종료

	// 구독플랜결제수단상태코드
	SscrpPlanPmtMetdStCdRegistered = "SS00100001" // 등록
	SscrpPlanPmtMetdStCdUse        = "SS00100002" // 사용
	SscrpPlanPmtMetdStCdNotUse     = "SS00100003" // 미사용

	// 구독플랜상태코드
	SscrpPlanStCdRegistered = "SS00200001" // 등록
	SscrpPlanStCdSale       = "SS00200002" // 판매
	SscrpPlanStCdNotSale    = "SS00200003" // 미판매

	// 구독플랜변경코드
	SscrpPlanChgCdNew            = "SS00300001" // 신규
	SscrpPlanChgCdResscrp        = "SS00300002" // 재구독
	SscrpPlanChgCdExtendDeadline = "SS00300003" // 기간 연장
	SscrpPlanChgCdPlanUpgrd      = "SS00300004" // 플랜 업그레이드
	SscrpPlanChgCdPayCancel      = "SS00300005" // 결제 취소
	SscrpPlanChgCdAdminChg       = "SS00300006" // 관리자 변경

	// 법정화폐구분코드
	LegtPmtDvCdKRW = "BC00800001" // KRW
	LegtPmtDvCdUSD = "BC00800002" // USD

	// 결제수단구분코드
	PmtMetdDvCdPrvt = "PM00100001" // 개인
	PmtMetdDvCdCorp = "PM00100002" // 법인

	// 결제유형코드
	PmtTypCdCreditCrd = "PM00300001" // 신용카드
	PmtTypCdCoin      = "PM00300002" // 코인
	PmtTypCdPint      = "PM00300003" // 포인트
	PmtTypCdInapp     = "PM00300004" // 인앱

	// 할인구분코드
	DcDvCdDailyDeducationDc = "PM00600001" // 일할 차감 할인
	DcDvCdEventDc           = "PM00600002" // 이벤트 할인
	DcDvCdCouponDc          = "PM00600003" // 쿠폰 할인

	// 할인방식코드
	DcMthdCdFlatDc     = "PM00700001" // 정액
	DcMthdCdFlatRateDc = "PM00700002" // 정률

	// 결제상태코드
	PmtStCdInCart         = "PM00400001" // 장바구니
	PmtStCdPaying         = "PM00400002" // 결제중
	PmtStCdPayed          = "PM00400003" // 결제완료
	PmtStCdRepundRequests = "PM00400004" // 환불요청
	PmtStCdRepunding      = "PM00400005" // 환불중
	PmtStCdRepunded       = "PM00400006" // 환불완료
	PmtStCdPayCancel      = "PM00400007" // 결제취소
	PmtStCdPayFailed      = "PM00400008" // 결제실패
	PmtStCdPayCanceling   = "PM00400009" // 결제취소중
)
