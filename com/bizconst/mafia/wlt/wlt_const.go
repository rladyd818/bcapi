package wlt

const (
	// 전송상태코드
	TrmsStCdTransmitting        = "WL00300001" // 전송중
	TrmsStCdTransmitted         = "WL00300002" // 전송완료
	TrmsStCdTransmissionFailed  = "WL00300003" // 전송실패
	TrmsStCdTransmissionRequest = "WL00300004" // 전송요청
	TrmsStCdTransmissionCancel  = "WL00300005" // 전송취소

	// 외부출금상태코드
	ExtnWdrwProcStCdSafeWdrw    = "WL00500001" // 안전출금대상
	ExtnWdrwProcStCdDirectWdrw  = "WL00500002" // 바로출금가능
	ExtnWdrwProcStCdWdrwStopped = "WL00500003" // 출금정지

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

	// 이용구분코드
	UtlzDvCdCoin       = "BC00700001" // 코인
	UtlzDvCdTkn        = "BC00700002" // 토큰
	UtlzDvCdNft        = "BC00700003" // NFT
	UtlzDvCdCoinTkn    = "BC00700004" // 코인/토큰
	UtlzDvCdCoinNft    = "BC00700005" // 코인/NFT
	UtlzDvCdTknNft     = "BC00700006" // 토큰/NFT
	UtlzDvCdCoinTknNft = "BC00700007" // 코인/토큰/NFT

)
