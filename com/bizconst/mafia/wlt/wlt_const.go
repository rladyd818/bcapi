package wlt

const (
	// 지갑거래구분코드
	WltTrscDvCdTransfer        = "WL00700001" // 지갑 전송
	WltTrscDvCdBuy             = "WL00700002" // 구매
	WltTrscDvCdStkRwrdAllocate = "WL00700003" // 스테이킹 보상 지급
	WltTrscDvCdAirDrpAllocate  = "WL00700004" // 에어드랍 지급
	WltTrscDvCdPayCancelRepund = "WL00700005" // 결제취소 환불
	WltTrscDvCdAirDrpRetrieve  = "WL00700006" // 에어드랍 회수

	// 지갑이력구분코드
	WltHistDvCdCoinTknSend    = "WL00800001" // 코인/토큰 내/외부 전송
	WltHistDvCdBuy            = "WL00800002" // 구매
	WltHistDvCdNftBuy         = "WL00800003" // NFT 구매
	WltHistDvCdNftWdrw        = "WL00800004" // NFT 출금
	WltHistDvCdStkRwrdWdrw    = "WL00800005" // 스테이킹 보상 인출
	WltHistDvCdAirDrpAllocate = "WL00800006" // 에어드랍 지급
	WltHistDvCdPlanSscrp      = "WL00800007" // 플랜 구독

	// 내외부구분코드
	InoutDvCdIn  = "CM00600001" // 내부
	InoutDvCdOut = "CM00600002" // 외부
)
