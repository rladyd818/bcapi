package mem

const MafiaDomain = "mafianft.com"

type CntnDv string

// 공통코드
const (
	RevokeAplUri = "https://appleid.apple.com/auth/revoke"
	// ContentType is the one expected by Apple
	ContentType = "application/x-www-form-urlencoded"
	// UserAgent is required by Apple or the request will fail
	UserAgent = "go-signin-with-apple"
	// AcceptHeader is the content that we are willing to accept
	AcceptHeader = "application/json"
	// TokenTypeHint A hint about the type of the token submitted for revocation. Use refresh_token or access_token.
	TokenTypeHint = "access_token"

	// sms api
	SmsSendCPhoCountry = "+82"
	SmsSendCPoNo       = "+8216610447"
	// SmsSendMsg         = "[MAFIA] This is the mobile phone verification number when registering as a member. Valid time is 3 minutes. verification number is "
	SmsSendMsg = "[MAFIA] Valid time is 3 minutes. The verification number is "

	// 로그인상태코드
	LgnStSucceed       LgnStCd = "MB00300001" //	로그인성공
	LgnStFailed        LgnStCd = "MB00300002" //	소셜인증오류
	LgnStPinCertFailed LgnStCd = "MB00300003" //	핀번호인증오류

	// 소셜구분코드
	Kko = "MB00400001"
	Apl = "MB00400002"
	Ggl = "MB00400003"

	// 앱버전상태코드
	AppVerStReg    = "AP00200001" //	등록
	AppVerStUse    = "AP00200002" //	사용
	AppVerStUnused = "AP00200003" //	미사용

	// 앱실행코드
	AppExecSteady       = "AP00500001" //	정상실행
	AppExecRunAfterNoti = "AP00500002" //	공지후 실행
	AppExecEndAfterNoti = "AP00500003" //	공지후 종료
	AppExecNot          = "AP00500005" //	실행불가

	// 업데이트코드
	AppUdtNone      = "AP00300001" //	없음
	AppUdtRecommend = "AP00300002" //	선택업데이트
	AppUdtMust      = "AP00300003" //	강제업데이트

	// 접속구분코드
	CntnDvApp    = "CM00500001"
	CntnDvWeb    = "CM00500002"
	CntnDvMblWeb = "CM00500003"

	// 접속구분코드 - 세션만료시간 확인을 위한 상수
	SessionCntnDvApp    CntnDv = CntnDvApp
	SessionCntnDvWeb    CntnDv = CntnDvWeb
	SessionCntnDvMblWeb CntnDv = CntnDvMblWeb

	// 블록체인 구분 코드
	BlkchnDvGrp    = "BC001"
	BlkchnKlaytn   = "BC00100001"
	BlkchnEthereum = "BC00100002"
	BlkchnPolygon  = "BC00100003"

	MmbGrdCapo     = "MB00700001" //	카포
	MmbGrdGangster = "MB00700002" //	갱스터
	MmbGrdCommon   = "MB00700003" //	시민

	AppleAudOrIss                       string = "https://appleid.apple.com"
	AppleIdTokenVerificationKeyEndpoint string = "https://appleid.apple.com/auth/keys"
	GoogleEndpointProfile               string = "https://www.googleapis.com/oauth2/v2/userinfo"
	KakaoEndpointUser                   string = "https://kapi.kakao.com/v2/user/me"

	// 토큰타입
	TokenTypeB = "b" // 인가 전 서비스 이용을 위한 인증용 토큰임. 회원 정보는 없어야 하는 API 에서만 사용됨.
	TokenTypeP = "p" // 서비스 이용을 위한 API 사용 인가된 토큰
	TokenTypeS = "s" // 핀토큰
	TokenTypeC = "c" // 핀세션토큰
	TokenTypeT = "t" // p토큰 발급 전까지 회원가입 또는 로그인 절차 중간에 사용되는 토큰

	// 회원상태코드
	Nothing               = ""           // Nothing 비회원
	Socialcertfccompl     = "MB00500001" // socialcertfccompl	소셜인증완료
	Smscompl              = "MB00500002" // otpcertfccompl	휴대폰인증완료
	Concernsphereregcompl = "MB00500003" // concernsphereregcompl	관심분야등록완료
	Nicknameregcompl      = "MB00500004" // nicknameregcompl	닉네임등록완료
	Pinnumbersettupcompl  = "MB00500005" // pinnumbersettupcompl	핀번호설정완료
	Memberstatestop       = "MB00500006" // memberstatestop	회원상태정지
	Memberstatewithddt    = "MB00500007" // memberstatewithddt	회원상태탈퇴
	Memberstateinatvt     = "MB00500008" // memberstateinatvt	회원상태휴면

	v2Socialcertfccompl     = "MB00500001" // socialcertfccompl	소셜인증완료
	v2Smscompl              = "MB00500002" // otpcertfccompl	휴대폰인증완료
	v2Pinnumbersettupcompl  = "MB00500003" // pinnumbersettupcompl	핀번호설정완료
	v2Concernsphereregcompl = "MB00500004" // concernsphereregcompl	관심분야등록완료
	v2Nicknameregcompl      = "MB00500005" // nicknameregcompl	닉네임등록완료

	// v2 회원가입절차 중 확인하는 회원상태코드
	Step1Compl   = v2Socialcertfccompl
	Step2Compl   = v2Smscompl
	Step3Compl   = v2Pinnumbersettupcompl
	Step4Compl   = v2Concernsphereregcompl
	StepAllCompl = v2Nicknameregcompl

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
	LgnDvApp   = "MB00200001" //	APP 로그인
	LgnDvMblWb = "MB00200002" //	모바일웹 로그인
	LgnDvPcWb  = "MB00200003" //	웹 로그인

	// 회원 UI 설정구분코드그룹
	MmbUiSettpCdGrpId = "CA030"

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
	FileUploadUpldFile        = "CM00700015" // 임시업로드파일
	FileUploadCartChatRoomImg = "CM00700016" // 카르텔채팅방이미지
	FileUploadCartVotImg      = "CM00700027" // 카르텔투표이미지
)

type LgnStCd string
