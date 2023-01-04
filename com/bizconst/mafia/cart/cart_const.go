package cart

// 공통코드
const (
	// 검색 escape 문자열
	EscStr = "#"

	// YN flag
	FlagY = "Y"
	FlagN = "N"

	// rules : RegId
	PrefixRegIdNoticemttrs = "BD" //공지사항등록ID
	PrefixRegIdCarBrd      = "CB" //카르텔게시판등록ID
	PrefixRegIdPost        = "CC" //카르텔게시물등록ID
	PrefixRegIdComment     = "CM" //댓글등록ID
	PrefixRegIdVot         = "V"  //게시물투표등록ID
	PrefixRegIdVotItem     = "VC" //투포항목등록ID

	SuffixRegIdNoticemttrs = 4 //공지사항등록ID
	SuffixRegIdCarBrd      = 4 //카르텔게시판등록ID
	SuffixRegIdPost        = 4 //카르텔게시물등록ID
	SuffixRegIdComment     = 4 //댓글등록ID
	SuffixRegIdVot         = 5 //게시물투표등록ID
	SuffixRegIdVotItem     = 4 //투포항목등록ID

	// rules : Number
	PrefixString = ""
	SuffixNumber = 20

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

	//언더보스임명상태코드
	UndbosAppott  = "CA00500001" //	언더보스임명
	UndbosDismssl = "CA00500002" //	언더보스해임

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

	// 이용권한의 분류
	AuthTyReg = "reg"          // 등록
	AuthTyInq = "inq"          // 조회
	AuthTyChg = "chg"          // 수정
	AuthTyDel = "del"          // 삭제
	AuthTyMvg = "mvg"          // 이동
	AuthTyAdm = "admn_auth_yn" // 관리자

	// 댓글의 레벨 상수
	TopCommentLevel   = 0 // 게시물의 댓글
	ReplyCommentLevel = 1 // 게시물의 답글(댓글에 대한 답글, 답글에 하위 답글 모두 동일한벨레벨

	VistScor    = "CA00600001" // 방문점수
	PostRegScor = "CA00600002" // 게시글등록점수

	// 시간포맷용
	AM                     = "am"   //오전
	PM                     = "pm"   //오후
	DtSecondDefaultStr     = "00"   //시간의 기본 초
	DtMiliSecondDefaultStr = ".000" //시간의 기본 초
	HourZero               = "0"    //시간의 앞자리 0
	Add12PM                = 12     //오후 12 시간 보정
	TmFmtDivStr            = ":"    //RFC3339 의 시간 포맷에 따른 시간, 분, 초의 구분자
	DtFmtSpaceStr          = " "    // 클라이언트에서 보내주는 일시 포맷의 공백 구분자
	TmLocation             = "Asia/Seoul"

	// 앱으로부터 받은 데이터 포맷
	DBInitTime = "1960-01-01 am:00:00"

	// push
	PushMsgPathDv                     = " > "
	PushMsgSpace                      = " "
	PushMsgNewLine                    = "\n"
	PushMsgNewPostForFriendsTitleTail = "님의 새로운 게시글 알림"
	PushMsgNewPostForFriendsCttMiddle = "님이 "
	PushMsgNewPostForFriendsCttTail   = "으로 글을 작성하였습니다."
	PushMsgNewNoticemttrsTitleTail    = " 공지 알림"
	PushMsgNewNoticemttrsCttMiddle    = "에서 공지가 도착했습니다."
	PushMsgNewComentTitleTail         = " 게시글 댓글 알림"
	PushMsgNewComentCttTail           = "에 댓글을 남겼습니다."
	PushMsgNewSymptyTitleTail         = " 게시글 감정 표현 알림"
	PushMsgNewSymptyCttTail           = "에 감정을 표현했습니다."

	// 알림유형코드
	NotcTyCdMafiaNotc     = "AL00100001" // 마피아 공지 알림
	NotcTyCdFrnd          = "AL00100002" // 친구 알림
	NotcTyCdStkRwrdTrm    = "AL00100003" // 마피아 스테이킹 보상 지급 알림
	NotcTyCdCartIvtn      = "AL00100004" // 카르텔 회원 초대 알림
	NotcTyCdCartJoinApv   = "AL00100005" // 카르텔 회원 가입 승인 알림
	NotcTyCdCartNotc      = "AL00100006" // 카르텔 공지 알림
	NotcTyCdCartNewComent = "AL00100007" // 카르텔 게시글 댓글 알림
	NotcTyCdCartNewSympty = "AL00100008" // 카르텔 게시글 감정 표현 알림
	NotcTyCdCartMmbStStop = "AL00100009" // 카르텔 회원 정지 알림

	// 알림 링크(이동)화면코드
	PushLnkCdNewPostForFriends = "CM00200606" // 친구에게 나의 게시글 작성 알림 링크코드
	PushLnkCdNewJoinCart       = "CM00200600" // 카르텔 가입 승인 알림 링크코드
	PushLnkCdNewNoticemttrs    = "CM00200083" // 카르텔 공지사항 등록 알림 링크코드
	PushLnkCdNewComentAtMyPost = "CM00200606" // 카르텔 게시판 본인 게시글에 댓글 등록 알림 링크코드
	PushLnkCdNewSymptyAtMyPost = "CM00200606" // 카르텔 게시판 게시글에 감정 등록 알림 링크코드
	PushLnkCdMmbStopCart       = "CM00200600" // 카르텔 회원 정지 알림 링크코드

	CdGrpIdPostApndFileDv = "CA010" // 	첨부파일구분 그룹코드
	CdGrpIdSymptyIcon     = "CA011" // 	공감아이콘 그룹코드
	CdGrpIdPostDclRsn     = "CA012" // 	게시물신고사유 그룹코드
	CdGrpIdComentDclRsn   = "CA013" // 	게시물댓글신고사유 그룹코드
	CdGrpIdVotTyp         = "CA014" // 	투표유형 그룹코드
)
