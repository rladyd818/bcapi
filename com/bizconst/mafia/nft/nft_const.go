package nft

const (
	// NFT카드상태코드
	NftCrdStCdRegistered   = "NF00300001" // 등록
	NftCrdStCdMintRequest  = "NF00300002" // 민팅요청
	NftCrdStCdSale         = "NF00300003" // 판매
	NftCrdStCdHeld         = "NF00300004" // 보유중
	NftCrdStCdStaking      = "NF00300005" // 스테이킹중
	NftCrdStCdDisposal     = "NF00300006" // 폐기
	NftCrdStCdTradeStopped = "NF00300007" // 거래중지
	NftCrdStCdMinting      = "NF00300008" // 민팅중
	NftCrdStCdMinted       = "NF00300009" // 민팅완료
	NftCrdStCdMintFailed   = "NF00300010" // 민팅실패
	NftCrdStCdWdrwing      = "NF00300011" // 출금중
	NftCrdStCdWdrwn        = "NF00300012" // 출금완료
	NftCrdStCdDisposing    = "NF00300013" // 폐기중
	NftCrdStCdDisposed     = "NF00300014" // 폐기완료

	// 선물거래상태코드
	GftTrscStCdGiftInProgress = "NF00600001" // 선물중
	GftTrscStCdCompleted      = "NF00600002" // 완료
	GftTrscStCdFailed         = "NF00600003" // 실패

	// NFT거래상태코드
	NftTrscStCdInCart                 = "NF00700001" // 장바구니
	NftTrscStCdPaying                 = "NF00700002" // 결재중
	NftTrscStCdPayed                  = "NF00700003" // 결재완료
	NftTrscStCdPurchasing             = "NF00700004" // 구매처리중
	NftTrscStCdPurchaseFailed         = "NF00700005" // 구매실패
	NftTrscStCdPurchased              = "NF00700006" // 구매완료
	NftTrscStCdOwnrshipTransferring   = "NF00700007" // 소유권이전중
	NftTrscStCdOwnrshipTransferred    = "NF00700008" // 소유권이전완료
	NftTrscStCdDisposed               = "NF00700009" // 폐기완료
	NftTrscStCdDisposing              = "NF00700010" // 폐기중
	NftTrscStCdDisposalFailed         = "NF00700011" // 폐기실패
	NftTrscStCdOwnrshipTransferFailed = "NF00700012" // 소유권이전실패
	NftTrscStCdRecall                 = "NF00700013" // 회수
	NftTrscStCdPurchaseCancel         = "NF00700014" // 구매취소

	// 거래구분코드
	TrscDvCdBuy                  = "NF00800001" // 구매
	TrscDvCdOwnrshipTransfer     = "NF00800002" // 소유권 이전
	TrscDvCdUnderBossDesignation = "NF00800003" // 언더보스임명
	TrscDvCdUnderBossTermination = "NF00800004" // 언더보스해임
	TrscDvCdCartWithdrawal       = "NF00800005" // 카르텔탈퇴
	TrscDvCdMemberWithdrawal     = "NF00800006" // 회원탈퇴
	TrscDvCdRecall               = "NF00800007" // 회수
	TrscDvCdSwapRecall           = "NF00800008" // 스왑 회수
	TrscDvCdSwap                 = "NF00800009" // 스왑

	// NFT카드보유구분코드
	NftCrdHoldDvCdNftCrdBuy            = "NF00900001" // NFT카드구매
	NftCrdHoldDvCdGift                 = "NF00900002" // 선물
	NftCrdHoldDvCdUnderBossdesignation = "NF00900003" // 언더보스임명 지급
	NftCrdHoldDvCdUnderBosstermination = "NF00900004" // 언더보스해임회수
	NftCrdHoldDvCdBossGift             = "NF00900005" // 보스증여
	NftCrdHoldDvCdAirDrop              = "NF00900006" // 에어드랍

	// 외부NFT카드상태코드
	ExtnNftStCdDiposited   = "NF01800001" // 입금완료
	ExtnNftStCdWdrwRequest = "NF01800002" // 출금요청
	ExtnNftStCdWdrwing     = "NF01800003" // 출금중
	ExtnNftStCdWdrwn       = "NF01800004" // 출금완료

	// 결제수단코드
	PmtMetdCdCoinTkn    = "PM01000001" // 가상화폐
	PmtMetdCdPint       = "PM01000002" // 포인트
	PmtMetdCdCreditCard = "PM01000003" // 신용카드
)
