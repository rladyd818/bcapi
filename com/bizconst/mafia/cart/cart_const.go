package cart

// 공통코드
const (
	// YN flag
	FlagY = "Y"
	FlagN = "N"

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

	// 카르텔 상태코드
	CartReg     = "CA00100001" // 등록
	CartUsing   = "CA00100002" // 운영중
	CartSuspend = "CA00100003" // 중단
	CartLockOut = "CA00100004" // 폐쇄

	// 카르텔 가입상태코드
	CartNtryStJoinReq    = "CA00300001" //가입신청
	CartNtryStJoinReview = "CA00300002" //가입심사중
	CartNtryStJoinReject = "CA00300003" //가입불가
	CartNtryStJoined     = "CA00300004" //참여중
	CartNtryStSuspended  = "CA00300005" //정지
	CartNtryStWithdrawal = "CA00300006" //탈퇴
	CartNtryStBanned     = "CA00300007" //강제탈퇴

	// 카르텔 회원등급코드
	CartMmbLvBoss     = "CA00400001" //	보스
	CartMmbLvUnder    = "CA00400002" //	언더보스
	CartMmbLvCapo     = "CA00400003" //	카포
	CartMmbLvGangster = "CA00400004" //	갱스터
	CartMmbLvCommon   = "CA00400005" //	시민

	// 게시판 유형코드
	CartBrdTypeNoticemttrs = "CA00700001" // 공지사항
	CartBrdTypeSingleLine  = "CA00700002" // 한줄응원
	CartBrdTypeNormal      = "CA00700003" // 일반

	// 게시판 상태코드
	CartBrdReg    = "CA00800001" // 등록
	CartBrdUsing  = "CA00800002" // 사용
	CartBrdUnused = "CA00800003" // 미사용

	// 게시물 상태코드
	CartPostTempSave = "CA00900001" // 임시저장
	CartPosting      = "CA00900002" // 게시중
	CartPostDeleted  = "CA00900003" // 삭제

	// 공감아이콘코드
	SympatyIconSmile  = "CA01100001" // 😊
	SympatyIconCrying = "CA01100002" // 😂

	// 투표상태코드
	VotReg        = "CA01500001" // 등록
	VotInProgress = "CA01500002" // 진행중
	VotEnded      = "CA01500003" //	종료

	// 날짜 형식
	DateLayout = "2006-01-02"
)
