package cart

// 공통코드
const (
	// YN flag
	FlagY = "Y"
	FlagN = "N"

	// rules : RegId
	PrefixRegIdNoticemttrs = "BD" //공지사항등록ID
	PrefixRegIdCart        = "C"  //카르텔등록ID
	PrefixRegIdCarBrd      = "CB" //카르텔게시판등록ID
	PrefixRegIdPost        = "CC" //카르텔게시물등록ID
	PrefixRegIdComment     = "CM" //댓글등록ID
	PrefixRegIdVot         = "V"  //게시물투표등록ID
	PrefixRegIdVotItem     = "VC" //투포항목등록ID

	SuffixRegIdNoticemttrs = 4 //공지사항등록ID
	SuffixRegIdCart        = 5 //카르텔등록ID
	SuffixRegIdCarBrd      = 4 //카르텔게시판등록ID
	SuffixRegIdPost        = 4 //카르텔게시물등록ID
	SuffixRegIdComment     = 4 //댓글등록ID
	SuffixRegIdVot         = 5 //게시물투표등록ID
	SuffixRegIdVotItem     = 4 //투포항목등록ID

	// rules : Number
	PrefixNumber = ""
	SuffixNumber = 17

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

	// 이미지 해상도
	ImgSize1 = "CM00300001" // 100*200
	ImgSize2 = "CM00300002" // 250*300

	// 날짜 형식
	DateLayout = "2006-01-02"

	// 이용권한의 분류
	AuthTyReg = "reg"          // 등록
	AuthTyInq = "inq"          // 조회
	AuthTyChg = "chg"          // 수정
	AuthTyDel = "del"          // 삭제
	AuthTyMvg = "mvg"          // 이동
	AuthTyAdm = "admn_auth_yn" // 관리자
)

var (
	// AuthMatrix 권한 매트릭스 - 게시판이 아직 생성이 안되었을 때 주로 사용. DB는 게시판이 생성된 후 그 게시판등록아이디로 권한 테이블 조회가 가능하기 때문
	AuthMatrix = map[string]map[string]map[string]string{
		CartBrdTypeNoticemttrs: { // 공지사항
			CartMmbLvBoss: { // 보스
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagN, AuthTyAdm: FlagY,
			},
			CartMmbLvUnder: { // 언더보스
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagN, AuthTyAdm: FlagY,
			},
			CartMmbLvCapo: { // 카포
				AuthTyReg: FlagN, AuthTyInq: FlagN, AuthTyChg: FlagN, AuthTyDel: FlagN, AuthTyMvg: FlagN, AuthTyAdm: FlagN,
			},
			CartMmbLvGangster: { // 갱스터
				AuthTyReg: FlagN, AuthTyInq: FlagN, AuthTyChg: FlagN, AuthTyDel: FlagN, AuthTyMvg: FlagN, AuthTyAdm: FlagN,
			},
			CartMmbLvCommon: { // 시민
				AuthTyReg: FlagN, AuthTyInq: FlagN, AuthTyChg: FlagN, AuthTyDel: FlagN, AuthTyMvg: FlagN, AuthTyAdm: FlagN,
			},
		},
		CartBrdTypeSingleLine: { // 한줄응원
			CartMmbLvBoss: { // 보스
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagN, AuthTyAdm: FlagY,
			},
			CartMmbLvUnder: { // 언더보스
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagN, AuthTyAdm: FlagY,
			},
			CartMmbLvCapo: { // 카포
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagN, AuthTyAdm: FlagN,
			},
			CartMmbLvGangster: { // 갱스터
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagN, AuthTyAdm: FlagN,
			},
			CartMmbLvCommon: { // 시민
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagN, AuthTyAdm: FlagN,
			},
		},
		CartBrdTypeNormal: { // 일반게시판(기본생성 게시판 포함)
			CartMmbLvBoss: { // 보스
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagY, AuthTyAdm: FlagY,
			},
			CartMmbLvUnder: { // 언더보스
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagY, AuthTyAdm: FlagY,
			},
			CartMmbLvCapo: { // 카포
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagN, AuthTyAdm: FlagN,
			},
			CartMmbLvGangster: { // 갱스터
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagN, AuthTyAdm: FlagN,
			},
			CartMmbLvCommon: { // 시민
				AuthTyReg: FlagY, AuthTyInq: FlagY, AuthTyChg: FlagY, AuthTyDel: FlagY, AuthTyMvg: FlagN, AuthTyAdm: FlagN,
			},
		},
	}
)
