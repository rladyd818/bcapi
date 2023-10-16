package sale

const (
	// 판매유형코드
	SaleTypCdLaunchpad = "SA00100001" // 런치패드

	// 판매상태코드
	SaleStCdReg        = "SA00200001" // 등록
	SaleStCdSaleSche   = "SA00200002" // 판매 예정
	SaleStCdInProgress = "SA00200003" // 판매 중
	SaleStCdSaleEnd    = "SA00200004" // 판매 종료
	SaleStCdSoldOut    = "SA00200005" // SOLD OUT
	SaleStCdDel        = "SA00200006" // 삭제

	// 카르텔 NFT 노출 위치 코드
	CartNftXpsPsnCdLaunchPadMbleItrd1 = "SA00300001" // 런치패드 모바일 소개 1
	CartNftXpsPsnCdLaunchPadMbleItrd2 = "SA00300002" // 런치패드 모바일 소개 2
	CartNftXpsPsnCdLaunchPadPcItrd1   = "SA00300003" // 런치패드 PC 소개 1
	CartNftXpsPsnCdLaunchPadPcItrd2   = "SA00300004" // 런치패드 PC 소개 2

	// 로열티지급화폐코드
	RoytPaymMnyCd = "SA00400001" // MAF

	// 가격적용상태코드
	PriceApclStCdReg     = "SA00500001" // 등록
	PriceApclStCdApcl    = "SA00500002" // 적용중
	PriceApclStCdNonApcl = "SA00500003" // 미적용
	PriceApclStCdDel     = "SA00500004" // 삭제

	// 할인유형코드
	DcTypCdPriceDc = "SA00600001" // 가격할인
	DcTypCdCpnDc   = "SA00600002" // 쿠폰할인

	// 할인상태코드
	DcStCdReg     = "SA00700001" // 등록
	DcStCdApcl    = "SA00700002" // 적용
	DcStCdNonApcl = "SA00700003" // 미적용
	DcStCdDel     = "SA00700004" // 삭제

	// 판매가격계산코드
	SalePriceCalcCdDstnPrice = "SA00800001" // 지정가격
	SalePriceCalcCdMrkpPrice = "SA00800002" // 시세가격

	// 가격노출구분코드
	PriceXpsDvCdWeb    = "SA01000001" // PC/Mobile Web
	PriceXpsDvCdAndApp = "SA01000002" // Android APP
	PriceXpsDvCdIosApp = "SA01000003" // iOS APP
)
