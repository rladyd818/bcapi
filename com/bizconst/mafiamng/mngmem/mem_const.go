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
	CdGrpInoutDv        = "CM006" // 내외부구분코드
	CdGrpTrDv           = "WL002" // 전송구분코드
	CdGrpTrSt           = "WL003" // 전송상태코드

	// 스테이킹이력기간검색구분코드
	StkTrmStrdt = "NF01000001"
	StkTrmEnddt = "NF01000002"

	// 소셜구분코드
	Kko = "MB00400001"
	Apl = "MB00400002"
	Ggl = "MB00400003"

	// 접속구분코드
	CntnDvApp    = "CM00500001"
	CntnDvWeb    = "CM00500002"
	CntnDvMblWeb = "CM00500003"

	// 회원상태코드
	Nothing               = ""           // Nothing 비회원
	Socialcertfccompl     = "MB00500001" // socialcertfccompl	소셜인증완료
	Smscompl              = "MB00500002" // otpcertfccompl	휴대폰인증완료
	Concernsphereregcompl = "MB00500003" // concernsphereregcompl	관심분야등록완료
	Pinnumbersettupcompl  = "MB00500004" // nicknameregcompl	닉네임등록완료
	Nicknameregcompl      = "MB00500005" // pinnumbersettupcompl	핀번호설정완료(회원등록완료)
	Memberstatestop       = "MB00500006" // memberstatestop	회원상태정지
	Memberstatewithddt    = "MB00500007" // memberstatewithddt	회원상태탈퇴
	Memberstateinatvt     = "MB00500008" // memberstateinatvt	회원상태휴면

	// v2 회원가입절차 중 확인하는 회원상태코드
	Step1Compl   = Socialcertfccompl
	Step2Compl   = Smscompl
	Step3Compl   = Pinnumbersettupcompl
	Step4Compl   = Concernsphereregcompl
	StepAllCompl = Nicknameregcompl

	CdGrpIdConcernsphere = "CM004" // 관심분야공통코드그룹아이디

	// 디바이스 상태 코드
	DvicStReg    = "AP00400001" //	등록
	DvicStUsing  = "AP00400002" //	사용
	DvicStUnused = "AP00400003" //	미사용

	// 회원가입유형코드
	MmbNtryTpApp   = "MB00800001" //	앱회원가입
	MmbNtryTpMblWb = "MB00800002" //	모바일웹회원가입
	MmbNtryTpPcWb  = "MB00800003" //	웹회원가입

	// 모바일OS코드
	MblOsAnd = "AP00100001" //	Android
	MblOsApl = "AP00100002" //	iOS

	// 로그인구분코드
	LgnDvAppKko    = "MB00200001" //	APP 카카오 로그인
	LgnDvAppApl    = "MB00200002" //	APP 애플 로그인
	LgnDvAppGgl    = "MB00200003" //	APP 구글 로그인
	LgnDvMblWebKko = "MB00200004" //	모바일웹 카카오 로그인
	LgnDvMblWebApl = "MB00200005" //	모바일웹 애플 로그인
	LgnDvMblWebGgl = "MB00200006" //	모바일웹 구글 로그인

	// NFT카드상태코드
	NftCrdStReg                 = "NF00300001" // 등록
	NftCrdStPublished           = "NF00300002" // 발행완료
	NftCrdStSold                = "NF00300003" // 판매
	NftCrdStHolding             = "NF00300004" // 보유중
	NftCrdStStaking             = "NF00300005" // 스테이킹중
	NftCrdStAbrogation          = "NF00300006" // 폐기
	NftCrdStStopTrading         = "NF00300007" // 거래중지
	NftCrdStPublishing          = "NF00300008" // 발행중
	NftCrdStMintingComplete     = "NF00300009" //	민팅완료
	NftCrdStMintingFailure      = "NF00300010" //	민팅실패
	NftCrdStWithdrawal          = "NF00300011" //	출금중
	NftCrdStWithdrawalCompleted = "NF00300012" //	출금완료
	NftCrdStAbrogating          = "NF00300013" //	폐기중
	NftCrdStAbrogated           = "NF00300014" //	폐기완료

	// NFT카드구분코드
	NftCrdGrdS   = "NF00100001" // S카드
	NftCrdGrdA   = "NF00100002" // A카드
	NftCrdGrdG   = "NF00100003" // 일반 카드
	NftCrdGrdUtl = "NF00100004" // 유틸리티 카드
	NftCrdGrdUno = "NF00100005" // 유니온 카드
	NftCrdGrdNft = "NF00100006" // NFT 카드

	// NFT카드보유구분코드
	NftOwnDvPurchase                 = "NF00900001" // NFT카드구매'
	NftOwnDvGift                     = "NF00900002" // 선물'
	NftOwnDvUndbossAppmt             = "NF00900003" // 언더보스임명'
	NftOwnDvUndbossDismissalWithdraw = "NF00900004" // 언더보스해임회수'

	// 내외부구분코드
	TxIn  = "CM00600001" //	내부
	TxOut = "CM00600002" //	외부

	// 거래구분코드
	TxDvPurchase         = "NF00800001" //	구매
	TxDvTransOwner       = "NF00800002" //	소유권 이전
	TxDvUndbossAppmt     = "NF00800003" //	언더보스임명
	TxDvUndbossDismissal = "NF00800004" //	언더보스해임
	TxDvCartWithdrawal   = "NF00800005" //	카르텔탈퇴
	TxDvMemberWithdrawal = "NF00800006" //	회원탈퇴
	TxDvWthd             = "NF00800007" //	회수
	TxDvSwpWthd          = "NF00800008" //	스왑 회수
	TxDvSwp              = "NF00800009" //	스왑

	// NFT 거래 상태 코드
	NftTxStBasket              = "NF00700001" //	장바구니
	NftTxStPaying              = "NF00700002" //	결재중 : 법정화폐 기준 코인 전송 처리 중
	NftTxStPaymentCompleted    = "NF00700003" //	결재완료 : 법정화폐 기준 코인 전송 완료
	NftTxStPurchasingProgress  = "NF00700004" //	구매처리중 : 블록체인 처리 중
	NftTxStPurchaseFailure     = "NF00700005" //	구매실패 : 블록체인 처리 실패
	NftTxStHolding             = "NF00700006" //	보유중 : 블록체인까지 처리 완료
	NftTxStBeingTransOwner     = "NF00700007" //	소유권이전중 : 양수자 결재 및 구매 처리
	NftTxStTransOwnerCompleted = "NF00700008" //	소유권이전완료 : 양수자 보유중시 완료
	NftTxStAbrogation          = "NF00700009" //	폐기 : NFT 버닝

	// 파일업로드코드
	FileUploadNftCrd          = "CM00700001" // NFT카드이미지
	FileUploadCartImg         = "CM00700002" // 카르텔이미지
	FileUploadPostFile        = "CM00700003" // 게시물파일
	FileUploadVotImg          = "CM00700004" // 투표이미지
	FileUploadFileUpload      = "CM00700005" // 댓글이미지
	FileUpload                = "CM00700006" // 감동이미지
	FileUploadOtp             = "CM00700007" //	OTP이미지
	FileUploadSaleNftCrdImg   = "CM00700008" // 판매NFT카드이미지
	FileUploadSysImg          = "CM00700009" // 시스템이미지
	FileUploadEvntImg         = "CM00700010" // 이벤트이미지
	FileUploadCartNftKindImg  = "CM00700011" // 카르텔NFT종류이미지
	FileUploadCartNftCtgrImg  = "CM00700012" // 카르텔NFT카테고리이미지
	FileUploadCartNftImg      = "CM00700013" // 카르텔NFT이미지
	FileUploadMmbProfImg      = "CM00700014" // 회원프로필이미지
	FileUploadUpldFile        = "CM00700015" // 임시업로드파일드
	FileUploadCartChatRoomImg = "CM00700016" // 카르텔채팅방이미지

	// 기간검색구분코드
	SrchDvPeriodRegdt = "CM00900001" // 등록일
	SrchDvPeriodModdt = "CM00900002" // 수정일

	// 지갑거래검색구분코드
	SrchDvWltTrscWdrwMmb = "WL00400001" // 출금자명
	SrchDvWltTrscRcvMmb  = "WL00400002" // 입금자명

	// 게시물 상태코드
	CartPostTempSave            = "CA00900001" // 변환중
	CartPosting                 = "CA00900002" // 게시중
	CartPostDeleted             = "CA00900003" // 삭제
	CartPostFailConvertShortPle = "CA00900004" // 변환실패

	// 게시판 유형코드
	CartBrdTypeNoticemttrs = "CA00700001" // 공지사항
	CartBrdTypeSingleLine  = "CA00700002" // 한줄응원
	CartBrdTypeNormal      = "CA00700003" // 일반

	// sms api
	SmsSendCPhoCountry = "+82"
	SmsSendCPoNo       = "+8216610447"
	// SmsSendMsg         = "[MAFIA] This is the mobile phone verification number when registering as a member. Valid time is 3 minutes. verification number is "
	SmsSendMsg = "초기화된 비밀번호는 "
)
