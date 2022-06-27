package cart

// 공통코드
const (
	// NFT 카드구분
	NftCrdDvMafia   = "NF00100001" // NFT 마피아 카드
	NftCrdDvUtility = "NF00100002" // NFT 마피아 유틸리티 카드
	NftCrdDvNormal  = "NF00100003" // NFT 카드

	// NFT 카드등급코드
	NftCrdGrpNothing = "NF00200001" // 등급없음
	NftCrdGrpStar    = "NF00200002" //스타등급카드
	NftCrdGrpA       = "NF00200003" //A등급카드
	NftCrdGrpNormal  = "NF00200004" //일반등급카드

	// NFT 카드상태코드
	NftCrdStRegistration = "NF00300001" //	등록
	NftCrdStPublish      = "NF00300002" //	발행
	NftCrdStSell         = "NF00300003" //	판매
	NftCrdStHold         = "NF00300004" //	보유중
	NftCrdStStaking      = "NF00300005" //	스테이킹중
	NftCrdStDiscard      = "NF00300006" //	폐기
	NftCrdStStop         = "NF00300007" //	거래중지
)
