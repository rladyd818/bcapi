package cart

// 공통코드
const (
	DBDateTimeFormat           = "%Y-%m-%d %H:%i:%S"
	SscrpPostNeedJoinPlan      = "비공개 구독 게시글 입니다. 구독플랜을 구독하시면 함께 보실 수 있어요."
	BlkPost                    = "차단한 회원의 게시글 입니다. 게시물을 조회하고 싶으시면 게시자를 차단 해제하여야 합니다."
	SscrpPostNeedJoinPlanNCart = "비공개 구독 게시글 입니다. 카르텔 가입 후 구독플랜을 구독하시면 함께 보실 수 있어요."

	// 검색 escape 문자열
	EscStr = "#"

	// YN flag
	FlagY = "Y"
	FlagN = "N"

	// 게시물 수정시 백업 디렉토리명
	BackupDirName = "backup"
	DeleteDirName = "deltarget"

	// 구독게시물 첨부파일 블러의 가우시안 커널 표준 편차
	BlurSigmaSscrpPostFileImage = 10

	// rules : RegId
	PrefixRegIdNoticemttrs     = "BD"  // 공지사항등록ID
	PrefixRegIdCarBrd          = "CB"  // 카르텔게시판등록ID
	PrefixRegIdPost            = "CC"  // 카르텔게시물등록ID
	PrefixRegIdComment         = "CM"  // 댓글등록ID
	PrefixRegIdVot             = "V"   // 게시물투표등록ID
	PrefixRegIdVotItem         = "VC"  // 투포항목등록ID
	PrefixRegIdCartChat        = "CI"  // 카르텔채팅방등록ID
	PrefixRegIdSscrpPlan       = "SD"  // 구독플랜등록ID
	PrefixRegIdCartSposRcvApc  = "SC"  // 카르텔후원입금신청등록ID
	PrefixRegIdCartVotBrd      = "CVB" // 카르텔투표게시판등록ID
	PrefixRegIdCartVot         = "CV"  // 카르텔투표등록ID
	PrefixRegIdCartVotOpto     = "CVO" // 카르텔투표선택지등록ID
	PrefixRegIdSysImg          = "SI"  // 시스템이미지등록ID
	PrefixRegIdCartVotOptoFile = "CVF" // 카르텔투표선택지파일등록ID

	SuffixRegId4               = 4
	SuffixRegIdNoticemttrs     = 4 // 공지사항등록ID
	SuffixRegIdCarBrd          = 4 // 카르텔게시판등록ID
	SuffixRegIdPost            = 4 // 카르텔게시물등록ID
	SuffixRegIdComment         = 4 // 댓글등록ID
	SuffixRegIdVot             = 5 // 게시물투표등록ID
	SuffixRegIdVotItem         = 4 // 투포항목등록ID
	SuffixRegIdCartChat        = 3 // 카르텔채팅방등록ID
	SuffixRegIdCartSposRcvApc  = 4 // 카르텔후원입금신청등록ID
	SuffixRegIdCartVotBrd      = 3 // 카르텔투표게시판등록ID
	SuffixRegIdCartVot         = 4 // 카르텔투표등록ID
	SuffixRegIdCartVotOpto     = 3 // 카르텔투표선택지등록ID
	SuffixRegIdSysImg          = 4 // 시스템이미지등록ID
	SuffixRegIdCartVotOptoFile = 3 // 카르텔투표선택지파일등록ID

	// rules : no
	PrefixString          = ""
	PrefixNoChatRoom      = "CCR"   // 카르텔채팅방번호
	PrefixRcgnIdChatRoom  = "CCR"   // 카르텔채팅방식별ID
	PrefixChatPtcnTkn     = "CCRCT" // 채팅참여토큰
	PrefixChatMmbList     = "CCRML" // 채팅회원목록
	PrefixSscrpPlan       = "SP"    // 구독플랜
	PrefixPintRcvApc      = "PN"    // 포인트입금신청번호
	PrefixCartVotBrd      = "CVB"   // 카르텔 투표 게시판 번호	CVB	17	0
	PrefixCartVot         = "CV"    // 카르텔 투표 번호	CV	18	0
	PrefixCartVotOpto     = "CVO"   // 카르텔 투표 선택지 번호	CVO	17	0
	PrefixSysImg          = "SI"    // 시스템 이미지 번호	SI	18	0
	PrefixCartVotOptoFile = "CVF"   // 카르텔 투표 선택지 파일 번호	CVF	17	0
	PrefixPostFile        = "PFN"   // 게시물 파일 번호	PFN	17	0

	SuffixNumber     = 20
	SuffixNoChatRoom = 17
	SuffixNo18       = 18
	SuffixNo17       = 17

	// 스트리밍 채널 스테이지명
	PrefixIvsChannel = "mafia-channel-"
	PrefixIvsStage   = "mafia-stage-"

	// 카르텔 상태코드
	CartReg     = "CA00100001" // 등록
	CartUsing   = "CA00100002" // 운영중
	CartSuspend = "CA00100003" // 중단
	CartLockOut = "CA00100004" // 폐쇄

	// 카르텔 가입상태코드
	CartNtryStJoinReq    = "CA00300001" // 가입신청
	CartNtryStJoinReview = "CA00300002" // 가입심사중
	CartNtryStJoinReject = "CA00300003" // 가입불가
	CartNtryStJoined     = "CA00300004" // 참여중
	CartNtryStSuspended  = "CA00300005" // 정지
	CartNtryStWithdrawal = "CA00300006" // 탈퇴
	CartNtryStBanned     = "CA00300007" // 강제탈퇴

	// 카르텔 회원등급코드
	CartMmbLvBoss     = "CA00400001" //	보스
	CartMmbLvUnder    = "CA00400002" //	언더보스
	CartMmbLvCapo     = "CA00400003" //	카포
	CartMmbLvGangster = "CA00400004" //	갱스터
	CartMmbLvCommon   = "CA00400005" //	시민

	// 게시판유형코드
	CartBrdTypeNoticemttrs = "CA00700001" // 공지사항
	CartBrdTypeSingleLine  = "CA00700002" // 한줄응원
	CartBrdTypeNormal      = "CA00700003" // 일반
	CartBrdTypeStory       = "CA00700004" // 스토리
	CartBrdTypeSscrp       = "CA00700005" // 구독
	CartBrdTypeShortPle    = "CA00700006" // 숏플
	CartBrdTypeVideo       = "CA00700007" // 비디오
	CartBrdNmTailStory     = " 스토리"

	CartBrdTypesNoticemttrs BrdTypes = CartBrdTypeNoticemttrs // 공지사항
	CartBrdTypesSingleLine  BrdTypes = CartBrdTypeSingleLine  // 한줄응원
	CartBrdTypesNormal      BrdTypes = CartBrdTypeNormal      // 일반
	CartBrdTypesStory       BrdTypes = CartBrdTypeStory       // 스토리
	CartBrdTypesSscrp       BrdTypes = CartBrdTypeSscrp       // 구독
	CartBrdTypesShortPle    BrdTypes = CartBrdTypeShortPle    // 숏플
	CartBrdTypesVideo       BrdTypes = CartBrdTypeVideo       // 비디오

	// 게시판 상태코드
	CartBrdReg     = "CA00800001" // 등록
	CartBrdUsing   = "CA00800002" // 사용
	CartBrdUnused  = "CA00800003" // 미사용
	CartBrdDeleted = "CA00800004" // 삭제

	// 게시판즐겨찾기상태코드
	CartBrdBkmkStN CartBrdBkmkSt = "CA03500001" //	해제
	CartBrdBkmkStY CartBrdBkmkSt = "CA03500002" //	설정

	// 게시물 상태코드
	CartPostConvertingMedia    = "CA00900001" // 변환중
	CartPosting                = "CA00900002" // 게시중
	CartPostDeleted            = "CA00900003" // 삭제
	CartPostFailedConvertMedia = "CA00900004" // 변환실패
	CartPostReged              = "CA00900005" // 등록

	// 미디어컨버터 변환상태 코드
	PostFileVideoTrnfSubmitted   PostFileVideoTrnfSt = "SUBMITTED"         // CreateJob 요청시 작업 상태
	PostFileVideoTrnfInput       PostFileVideoTrnfSt = "INPUT_INFORMATION" // 영상정보 전달 - 프레임 높이 및 너비, 프레임 속도, 코덱 등 입력에 대한 미디어 정보
	PostFileVideoTrnfProgressing PostFileVideoTrnfSt = "PROGRESSING"       // 작업이 SUBMITTED 상태에서 PROGRESSING 상태로 이동할 때 PROGRESSING에 대한 이벤트
	PostFileVideoTrnfUpdate      PostFileVideoTrnfSt = "STATUS_UPDATE"     // 작업 처리를 시작한 후 약 1분 후에 STATUS_UPDATE에 대한 이벤트를 보냅니다. 기본적으로 업데이트는 서비스가 트랜스코딩을 완료하거나 오류가 발생할 때까지 대략 1분마다 전송
	PostFileVideoTrnfComplete    PostFileVideoTrnfSt = "COMPLETE"          // 모든 출력이 오류 없이 Amazon S3에 기록
	PostFileVideoTrnfCanceled    PostFileVideoTrnfSt = "CANCELED"          // 작업 취소
	PostFileVideoTrnfError       PostFileVideoTrnfSt = "ERROR"             // 하나 이상의 출력에 오류가 있는 경우 ERROR
	PostFileVideoTrnfWarning     PostFileVideoTrnfSt = "NEW_WARNING"       // 경고 조건이 발생 - 경고 조건은 작업 실행을 중지하지 않음. 여기에는 제출 대기열 ARN, 작업 ID 및 경고 메시지가 포함됨
	PostFileVideoTrnfHop         PostFileVideoTrnfSt = "QUEUE_HOP"         // 작업이 대기열을 홉할 때 QUEUE_HOP 이벤트. 여기에는 두 대기열 모두에 대한 ARN과 대기열 내 작업 우선순위가 포함

	// 투표상태코드
	VotReg        = "CA01500001" // 등록
	VotInProgress = "CA01500002" // 진행중
	VotEnded      = "CA01500003" //	종료
	VotEndedNm    = "종료"         //	종료

	// 회원투표상태코드
	MmbVotStNotYet   = "CA01800001" //	투표전
	MmbVotStNotYetNm = "투표전"        //	투표전
	MmbVotStVoted    = "CA01800002" //	투표완료

	// 카르텔 맴버 구분 코드
	CartMmbDvMaster = "CA02500001" // 개설자
	CartMmbDvAdmin  = "CA02500002" // 운영자
	CartMmbDvCommon = "CA02500003" // 회원

	// 첨부파일구분코드
	PostApndFileImg    = "CA01000001" // 사진
	PostApndFileVideo  = "CA01000002" // 동영상
	PostApndFileSondsc = "CA01000003" // 사운드
	PostApndFile       = "CA01000004" // 파일

	// 첨부파일구분코드
	ApndFileTypesImg    ApndFileTypes = PostApndFileImg    // 사진
	ApndFileTypesVideo  ApndFileTypes = PostApndFileVideo  // 동영상
	ApndFileTypesSondsc ApndFileTypes = PostApndFileSondsc // 사운드
	ApndFileTypesFile   ApndFileTypes = PostApndFile       // 파일

	// 카르텔 채팅방 상태 코드
	CartChatReg       = "CA02600001" // 등록
	CartChatUsing     = "CA02600002" // 사용중
	CartChatSuspended = "CA02600003" // 사용중지
	CartChatDeleted   = "CA02600004" // 삭제

	// 카르텔 채팅방 구분 코드
	CartChatDvCdOpen = "CA02900001" // 오픈 채팅방
	CartChatDvCdPsnl = "CA02900002" // 개인 채팅방
	CartChatDvCdGrp  = "CA02900003" // 그룹 채팅방

	// 채팅방 사용자 구분 코드
	ChatUsrPrgr = "CA03100001" // 채팅 진행자
	ChatUsrAdmn = "CA03100002" // 채팅 관리자
	ChatUsrGen  = "CA03100003" // 일반 사용자

	// 채팅 메시지 구분 코드
	MsgDvErr            = "CT00100001" // 오류 메시지
	MsgDvToAll          = "CT00100002" // 전체 메시지
	MsgDvToPsnl         = "CT00100003" // 개인 메시지
	MsgDvEnterInfo      = "CT00100004" // 채팅방 입장 정보 메시지
	MsgDvSettpChg       = "CT00100005" // 채팅방 설정 변경 메시지
	MsgDvChatUsrAuthChg = "CT00100006" // 채팅 사용자 권한 변경 메시지
	MsgDvStrmAuthChg    = "CT00100007" // 스트리밍 권한 변경 메시지
	MsgDvRoomEnd        = "CT00100008" // 채팅방 종료 메시지
	MsgDvEnter          = "CT00100009" // 채팅방 입장 메시지
	MsgDvExit           = "CT00100010" // 채팅방 퇴장 메시지
	MsgDvStrmStr        = "CT00100011" // 스트리밍 시작 메시지
	MsgDvStrmEnd        = "CT00100012" // 스트리밍 종료 메시지
	MsgDvCmplsExt       = "CT00100013" // 채팅방 강제 퇴장 메시지

	// 채팅 메시지 액션 코드
	MsgActCd001 = "CT00200001" // 스테이지에 스트림 게시
	MsgActCd002 = "CT00200002" // 채널에 스트림 송출
	MsgActCd003 = "CT00200003" // 채널로부터 스트림 수신
	MsgActCd004 = "CT00200004" // 스트리밍 미사용
	MsgActCd005 = "CT00200005" // 스트리밍 사용
	MsgActCd006 = "CT00200006" // 진행자 권한 상실
	MsgActCd007 = "CT00200007" // 진행자 권한 획득
	MsgActCd008 = "CT00200008" // 스트리밍 송출 가능
	MsgActCd009 = "CT00200009" // 스트리밍 송출 불가능
	MsgActCd010 = "CT00200010" // 진행자 권한
	MsgActCd011 = "CT00200011" // 관리자 권한
	MsgActCd012 = "CT00200012" // 일반 사용자 권한

	// 채팅방참여상태코드
	ChatRoomPtcnStCdIvtn     = "CT00300001"
	ChatRoomPtcnStCdPtcn     = "CT00300002"
	ChatRoomPtcnStCdCmplsExt = "CT00300003"

	// request path
	PathtailMembershrtpledetillistinquiry                       PathTail = "membershrtpledetillistinquiry"                       // MEM-28-003 회원 숏플 상세목록 조회
	PathtailCartlmainunifysearch                                PathTail = "cartlmainunifysearch"                                // CART-01-001	카르텔  메인  통합  검색
	PathtailAllmemberlistsearch                                 PathTail = "allmemberlistsearch"                                 // CART-01-002	전체  회원  목록  검색
	PathtailAllcartllistinquiry                                 PathTail = "allcartllistinquiry"                                 // CART-01-003	전체  카르텔  목록  조회
	PathtailCartlunifysearch                                    PathTail = "cartlunifysearch"                                    // CART-02-001	카르텔  통합  검색
	PathtailCartlmembersearch                                   PathTail = "cartlmembersearch"                                   // CART-02-002	카르텔  회원  검색
	PathtailCartlpostsearch                                     PathTail = "cartlpostsearch"                                     // CART-02-003	카르텔  게시물  검색
	PathtailCartlmaininfoinquiry                                PathTail = "cartlmaininfoinquiry"                                // CART-03-001	카르텔  메인  정보  조회
	PathtailRecomcartllistinquiry                               PathTail = "recomcartllistinquiry"                               // CART-03-002	추천  카르텔  목록  조회
	PathtailShrtplebulletinarticleslistinquiry                  PathTail = "shrtplebulletinarticleslistinquiry"                  // CART-03-004 숏플 게시물 목록 조회
	PathtailCartlinfoinquiry                                    PathTail = "cartlinfoinquiry"                                    // CART-04-001	카르텔  정보  조회
	PathtailBulletinarticleslistinquiry                         PathTail = "bulletinarticleslistinquiry"                         // CART-04-002	게시물  목록  조회
	PathtailCartlmenuinquiry                                    PathTail = "cartlmenuinquiry"                                    // CART-04-003	카르텔  메뉴  조회
	PathtailCartlinvitationmemberlistinquiry                    PathTail = "cartlinvitationmemberlistinquiry"                    // CART-05-001	카르텔  초대  회원  목록  조회
	PathtailPostcommentlistinquiry                              PathTail = "postcommentlistinquiry"                              // CART-15-001	댓글  목록  조회
	PathtailPostcommentinfoinquiry                              PathTail = "postcommentinfoinquiry"                              // CART-15-006	댓글 정보 조회
	PathtailPostsympatyinquiry                                  PathTail = "postsympatyinquiry"                                  // CART-16-002	공감  목록  조회
	PathtailPostinfoinquiry                                     PathTail = "postinfoinquiry"                                     // CART-17-002	게시물  정보  조회
	PathtailPostreg                                             PathTail = "postreg"                                             // CART-17-003	게시물 등록 요청
	PathtailPostchange                                          PathTail = "postchange"                                          // CART-17-004	게시물 수정 요청
	PathtailBoardpostlistinquiry                                PathTail = "boardpostlistinquiry"                                // CART-17-008 게시판 게시물 목록 조회
	Postappendixfiledeleterequest                               PathTail = "postappendixfiledeleterequest"                       // CART-17-010 게시물 첨부파일 삭제 요청
	PathtailNoticemttrsinfoinquiry                              PathTail = "noticemttrsinfoinquiry"                              // CART-19-002	공지사항  정보  조회
	PathtailNoticemttrsreg                                      PathTail = "noticemttrsreg"                                      // CART-19-003	 공지사항 등록 요청
	PathtailNoticemttrschange                                   PathTail = "noticemttrschange"                                   // CART-19-004	 공지사항 수정 요청
	Noticemttrslistinquiry                                      PathTail = "noticemttrslistinquiry"                              // MEM-15-001 공지사항목록조회 요청
	Noticemttrsappendixfiledeleterequest                        PathTail = "noticemttrsappendixfiledeleterequest"                // CART-19-006 공지사항 첨부파일 삭제 요청
	PathtailOnelincheerlistinquiry                              PathTail = "onelincheerlistinquiry"                              // CART-20-001	한줄응원  목록  조회
	PathtailOnelincheerinfoinquiry                              PathTail = "onelincheerinfoinquiry"                              // CART-20-002	한줄응원  정보  조회
	PathtailMemberentrycartlpostlistinquiry                     PathTail = "memberentrycartlpostlistinquiry"                     // COM-02-007 회원 가입 카르텔 게시물 목록 조회
	PathtailSubscrppostinfoinquiry                              PathTail = "subscrppostinfoinquiry"                              // SSC-02-001	구독 게시물 정보 조회
	PathtailSubscrppostreg                                      PathTail = "subscrppostreg"                                      // SSC-02-002	구독 게시물 등록 요청
	PathtailSubscrppostchange                                   PathTail = "subscrppostchange"                                   // SSC-02-003	구독 게시물 수정 요청
	Subscrppostappendixfiledeleterequest                        PathTail = "subscrppostappendixfiledeleterequest"                // SSC-02-006 구독 게시물 첨부파일 삭제 요청
	PathtailSubscrppostcommentlistinquiry                       PathTail = "subscrppostcommentlistinquiry"                       // SSC-03-001	구독 게시물 댓글 목록 조회
	PathtailSubscrppostcommentinfoinquiry                       PathTail = "subscrppostcommentinfoinquiry"                       // SSC-03-002	구독 게시물 댓글 정보 조회
	PathtailCartlvoteboardprogresslistinquiry                   PathTail = "cartlvoteboardprogresslistinquiry"                   // VTG-03-001 카르텔 투표 게시판 진행 목록 조회
	PathtailCartlvoteboardendlistinquiry                        PathTail = "cartlvoteboardendlistinquiry"                        // VTG-03-002 카르텔 투표 게시판 종료 목록 조회
	PathtailCartlvoteinfoinquiry                                PathTail = "cartlvoteinfoinquiry"                                // VTG-03-003 카르텔 투표 정보 조회
	PathtailCartlvotecartlvoteoptiopdetilinfoinquiryinfoinquiry PathTail = "cartlvotecartlvoteoptiopdetilinfoinquiryinfoinquiry" // VTG-03-004 카르텔 투표 선택지 상세 정보 조회
	PathtailMembercartlvoteoptiopchoicereg                      PathTail = "membercartlvoteoptiopchoicereg"                      // VTG-03-005 회원 카르텔 투표 선택지 선택 등록
	PathtailCartlvotecommentlistinquiry                         PathTail = "cartlvotecommentlistinquiry"                         // VTG-03-012 카르텔 투표 댓글 목록 조회
	PathtailCartlvotecommentinfoinquiry                         PathTail = "cartlvotecommentinfoinquiry"                         // VTG-03-013	카르텔 투표 댓글 정보 조회
	PathtailShrtplepostinfoinquiry                              PathTail = "shrtplepostinfoinquiry"                              // SHTP-02-004 숏플 게시물 정보 조회
	PathtailSshrtplepostreg                                     PathTail = "shrtplepostreg"                                      // SHTP-02-001 숏플 게시물 등록 요청
	PathtailShrtplepostchange                                   PathTail = "shrtplepostchange"                                   // SHTP-02-002 숏플 게시물 수정 요청

	// 화면별 이미지 적용
	ImgApplyProfileAtMemberForBoth            ImgApply = ImgSize1    // 공통	회원 프로필 이미지 - Mobile, PC 공통
	ImgApplyProfileAtMmbChkForBoth            ImgApply = ImgSize1    // 공통	사용자 확인 프로필 이미지 - Mobile, PC 공통
	ImgApplyTopBackgroundAtCartHomeForMobile  ImgApply = ImgSize375  // 카르텔홈	상단 배경 이미지 - Mobile
	ImgApplyTopBackgroundAtCartHomeForPc      ImgApply = ImgSize1920 // 카르텔홈	상단 배경 이미지 - PC
	ImgApplyTopBannerAtCartHomeForPc          ImgApply = ImgSize1920 // 홈	상단 홍보 배너 이미지 - PC
	ImgApplyApndAtPostListFileForMobile       ImgApply = ImgSize375  // 카르텔홈	게시물 목록 등록 이미지 - Mobile
	ImgApplyApndAtPostListFileForPc           ImgApply = ImgSize600  // 카르텔홈	게시물 목록 등록 이미지 - PC
	ImgApplyApndAtPostDetailFileForMobile     ImgApply = ImgSize375  // 카르텔홈	게시물 상세 페이지 등록 이미지 - Mobile
	ImgApplyApndAtPostDetailFileForPc         ImgApply = ImgSize600  // 카르텔홈	게시물 상세 페이지 등록 이미지 - PC
	ImgApplyApndAtPostEditThumnbFileForBoth   ImgApply = ImgSize100  // 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
	ImgApplyCartNtryListForMobile             ImgApply = ImgSize60   // 카르텔	가입 카르텔 목록 카르텔 이미지 - Mobile
	ImgApplyCartNtryListForPc                 ImgApply = ImgSize60   // 카르텔	가입 카르텔 목록 카르텔 이미지 - PC
	ImgApplyProfileAtPostListForBoth          ImgApply = ImgSize1    // 카르텔>게시판	게시판 목록 회원 프로필 이미지 - Mobile, PC 공통
	ImgApplyProfileAtPostComentForBoth        ImgApply = ImgSize1    // 카르텔>게시판>상세정보	댓글 작성 회원 프로필 이미지 - Mobile, PC 공통
	ImgApplyProfileAtPostComentForMobile      ImgApply = ImgSize375  // 카르텔>게시판>상세정보	댓글 이미지 - Mobile
	ImgApplyProfileAtPostComentForPc          ImgApply = ImgSize375  // 카르텔>게시판>상세정보	댓글 이미지 - PC
	ImgApplyProfileAtPostSympatyForBoth       ImgApply = ImgSize1    // 카르텔>게시판>좋아요	좋아요 목록 회원 프로필 이미지 - Mobile, PC 공통
	ImgApplyProfileAtCartSearchListForBoth    ImgApply = ImgSize100  // 카르텔검색목록	카르텔 대표 이미지 - Mobile, PC 공통
	ImgApplyProfileAtCartSearchPopupForBoth   ImgApply = ImgSize60   // 카르텔검색팝업	카르텔 대표 이미지 - Mobile, PC 공통 >>>> 현재 UI에서 사용되지 않는 듯함.
	ImgApplyCartVotListMainCoverForBoth       ImgApply = ImgSize335  // 보팅 수정 진행중 리스트 - 메인 커버 이미지
	ImgTypeCartVotOptoImgPreviewForBoth       ImgApply = ImgSize375  // 보팅 수정 - 첨부파일 미리보기 영역
	ImgApplyCartVotOptoApndFilePreviewForBoth ImgApply = ImgSize335  // 보팅 수정 - 첨부파일 미리보기 영역
	ImgApplyCartVotOptoForBoth                ImgApply = ImgSize60   // 보팅 에디트 - 보팅 항목 이미지
	ImgApplyCartVotTopMainCoverForBoth        ImgApply = ImgSize375  // 보팅 수정 - 메인 커버 이미지
	ImgApplyCartVotDetailPopupForBoth         ImgApply = ImgSize335  // 보팅 멤버>진행중 보팅 상세보기 팝업 - 상단 동영상
	ImgApplyCartVotMmbProfileForBoth          ImgApply = ImgSize1    // 보팅 멤버>진행중 보팅 상세보기 팝업 - 보팅 참여자 프로필 이미지
	ImgApplyCartVotDetailSnsForBoth           ImgApply = ImgSize60   // 보팅 상세	보팅 상세 sns 버튼 이미지

	// 이미지 종류
	ImgTypeProfileAtMember            ImgType = "ProfileAtMember"            // 공통	회원 프로필 이미지
	ImgTypeProfileAtMmbChk            ImgType = "ProfileAtMemberCheck"       // 공통	사용자 확인 프로필 이미지
	ImgTypeTopBackgroundAtCartHome    ImgType = "TopBackgroundAtCartHome"    // 카르텔홈	상단 배경 이미지
	ImgTypeApndAtPostListFile         ImgType = "ApndAtPostListFile"         // 카르텔홈	게시물 목록 등록 이미지
	ImgTypeApndAtPostDetailFile       ImgType = "ApndAtPostDetailFile"       // 카르텔	게시물 상세 페이지 등록 이미지
	ImgTypeApndAtPostEditThumnbFile   ImgType = "ApndAtPostEditThumnbFile"   // 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
	ImgTypeCartNtryList               ImgType = "CartNtryList"               // 카르텔	가입 카르텔 목록 카르텔 이미지
	ImgTypeProfileAtPostList          ImgType = "ProfileAtPostList"          // 카르텔>게시판	게시판 목록 회원 프로필 이미지
	ImgTypeProfileAtPostComent        ImgType = "ProfileAtPostComent"        // 카르텔>게시판>상세정보	댓글 작성 회원 프로필 이미지
	ImgTypeProfileAtPostComentImg     ImgType = "ProfileAtPostComentImg"     // 카르텔>게시판>상세정보	댓글 이미지
	ImgTypeProfileAtPostSympaty       ImgType = "ProfileAtPostSympaty "      // 카르텔>게시판>좋아요	좋아요 목록 회원 프로필 이미지
	ImgTypeCartSearchList             ImgType = "CartSearchList "            // 카르텔개설	카르텔 대표 이미지
	ImgTypeCartSearchPopup            ImgType = "CartSearchPopup"            // 카르텔검색	카르텔 대표 이미지 >>>> 현재 UI에서 사용되지 않는 듯함.
	ImgTypeCartVotListMainCover       ImgType = "CartVotListMainCover"       // 카르텔 투표 목록 메인 커버 이미지
	ImgTypeCartVotOptoImgPreview      ImgType = "CartVotOptoIngPreview"      // 카르텔 투표 선택지 첨부파일 미리보기 이미지
	ImgTypeCartVotOptoApndFilePreview ImgType = "CartVotOptoApndFilePreview" // 카르텔 투표 선택지 첨부파일 미리보기 이미지
	ImgTypeCartVotOptoThumn           ImgType = "CartVotVotThumn"            // 카르텔 투표 선택지 썸네일 이미지
	ImgTypeCartVotOptoSysThumn        ImgType = "CartVotOptoSysThumn"        // 카르텔 투표 선택지 SNS 시스템 썸네일 이미지
	ImgTypeCartVotMmbProfile          ImgType = "CartVotVotMmbProfile"       // 카르텔 투표 선택지 선택 회원 프로필 이미지

	// 이미지 해상도
	ImgSize1    = "CM00300001" // 원본
	ImgSize60   = "CM00300060" // 60*60 60 	60	60
	ImgSize100  = "CM00300100" // 100*100 100 	100	100
	ImgSize270  = "CM00300270" // 270*auto 270 	270	auto
	ImgSize335  = "CM00300335" // 335*200 335 	335	200
	ImgSize375  = "CM00300375" // 375*250 370 	375	250
	ImgSize552  = "CM00300552" // 552*400 600 	600	400
	ImgSize600  = "CM00300600" // 600*400 600 	600	400
	ImgSize1920 = "CM00301920" // 1920*30 1920 	1920 300

	// 이미지 해상도
	ImgResolSize1    ImgResol = ImgSize1    // 원본
	ImgResolSize60   ImgResol = ImgSize60   // 60*60 60 	60	60
	ImgResolSize100  ImgResol = ImgSize100  // 100*100 100 	100	100
	ImgResolSize335  ImgResol = ImgSize335  // 335*200 335 	335	200
	ImgResolSize375  ImgResol = ImgSize375  // 375*250 370 	375	250
	ImgResolSize600  ImgResol = ImgSize600  // 600*400 600 	600	400
	ImgResolSize1920 ImgResol = ImgSize1920 // 1920*300 1920 	1920	300

	// 이미지유료구분코드
	ImgSscrpN ImgDv = "CM01200001" //	일반 - 구독하지 않아 블러처리된 이미지
	ImgSscrpY ImgDv = "CM01200002" //	구독 - 구독하여 보여지는 원본 이미지
	ImgCommon ImgDv = ""           //	일반게시물의 이미지

	// 운영자 임명 상태 코드
	AdminAppottStY = "CA00500001"
	AdminAppottStN = "CA00500002"

	// 운영자 관리 권한 분류
	CartMngAuthTyAll         = "all"
	CartMngAuthTyAdmn        = "admn"
	CartMngAuthTyMmb         = "mmb"
	CartMngAuthTyNotiMttr    = "notice"
	CartMngAuthTyBrdCre      = "brdCre"
	CartMngAuthTyMmbGrd      = "mmbGrd"
	CartMngAuthTySscrpBrdCre = "sscrpBrdCre"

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
	AM                     = "am"   // 오전
	PM                     = "pm"   // 오후
	DtSecondDefaultStr     = "00"   // 시간의 기본 초
	DtMiliSecondDefaultStr = ".000" // 시간의 기본 초
	HourZero               = "0"    // 시간의 앞자리 0
	Add12PM                = 12     // 오후 12 시간 보정
	TmFmtDivStr            = ":"    // RFC3339 의 시간 포맷에 따른 시간, 분, 초의 구분자
	DtFmtSpaceStr          = " "    // 클라이언트에서 보내주는 일시 포맷의 공백 구분자
	TmLocation             = "Asia/Seoul"

	// 알림유형코드
	NotcTyCdMafiaNotc       = "AL00100001" // 마피아 공지 알림
	NotcTyCdFrnd            = "AL00100002" // 친구 알림
	NotcTyCdStkRwrdTrm      = "AL00100003" // 마피아 스테이킹 보상 지급 알림
	NotcTyCdCartIvtn        = "AL00100004" // 카르텔 회원 초대 알림
	NotcTyCdCartJoinApv     = "AL00100005" // 카르텔 회원 가입 승인 알림
	NotcTyCdCartNotc        = "AL00100006" // 카르텔 공지 알림
	NotcTyCdCartNewComent   = "AL00100007" // 카르텔 게시글 댓글 알림
	NotcTyCdCartNewSympty   = "AL00100008" // 카르텔 게시글 감정 표현 알림
	NotcTyCdCartMmbStStop   = "AL00100009" // 카르텔 회원 정지 알림
	NotcTyCdCartMmbGrdRnw   = "AL00100010" // 카르텔 맴버 권한 변경 알림
	NotcTyCdCartOpenApcRslt = "AL00100011" // 카르텔 개설 신청 결과 알림
	NotcTyCdSpos            = "AL00100012" // 후원 알림
	NotcTyCdCartVotEnd      = "AL00100017" // 카르텔 투표 종료 알림

	// 그룹코드
	CdGrpIdPostApndFileDv = "CA010" // 	첨부파일구분 그룹코드
	CdGrpIdSymptyIcon     = "CA011" // 	공감아이콘 그룹코드
	CdGrpIdPostDclRsn     = "CA012" // 	게시물신고사유 그룹코드
	CdGrpIdComentDclRsn   = "CA013" // 	게시물댓글신고사유 그룹코드
	CdGrpIdVotTyp         = "CA014" // 	투표유형 그룹코드
	CdGrpCartChat         = "CA026" //  카르텔채팅방 그룹코드

	// 결제	유형 코드    PmtTypCd
	PmtTypCreditCard = "PM00300001" // 신용카드
	PmtTypCoin       = "PM00300002" // 코인
	PmtTypPoint      = "PM00300003" // 포인트
	PmtTypInApp      = "PM00300004" // 인앱

	// 결제 상태 코드    PmtStCd
	PmtStShoppingBasket  = "PM00400001" // 장바구니
	PmtStPaying          = "PM00400002" // 결제중
	PmtStCompletePayment = "PM00400003" // 결제완료
	PmtStRefdReq         = "PM00400004" // 환불요청
	PmtStRefdInProgress  = "PM00400005" // 환불중
	PmtStRefdCplt        = "PM00400006" // 환불완료
	PmtStPmtCan          = "PM00400007" // 결제취소
	PmtStPmtFlr          = "PM00400008" // 결제실패

	// 매도 상태 코드    SllStCd
	SllStOnSale  = "PM00500001" // 매도중
	SllStSoldOut = "PM00500002" // 매도완료

	IsdPmtStShoppingBasket   = "PM00900001" // 장바구니
	IsdPmtStPaying           = "PM00900002" // 결제중
	IsdPmtStIapVrfcCplt      = "PM00900003" // 인앱검증완료
	IsdPmtStPmtCplt          = "PM00900004" // 결제완료
	IsdPmtStRefdReq          = "PM00900005" // 환불요청
	IsdPmtStRefdInProgress   = "PM00900006" // 환불중
	IsdPmtStRefdCplt         = "PM00900007" // 환불완료
	IsdPmtStRefdFlr          = "PM00900008" // 환불실패
	IsdPmtStPmtCanReq        = "PM00900009" // 결제취소요청
	IsdPmtStPmtCanInProgress = "PM00900010" // 결제취소중
	IsdPmtStPmtCan           = "PM00900011" // 결제취소
	IsdPmtStPmtFlr           = "PM00900012" // 결제실패

	// 정산대상코드			SttlTgtCd
	SttlTgtMafiaSystem = "SE00100001" // 마피아시스템
	SttlTgtFounder     = "SE00100002" // 개설자
	SttlTgtOperator    = "SE00100003" // 운영자
	SttlTgtMember      = "SE00100004" // 회원

	// 정산	반영	상태	코드			SttlRflcStCd
	SttlRflcStUnbalanced             = "SE00200001" // 미반
	SttlRflcStNormalSettlement       = "SE00200002" // 정상정산
	SttlRflcStAmountChangeSettlement = "SE00200003" // 금액변경정산

	// 정산	상태	코드				SttlStCd
	SttlStRegistration = "SE00300001" // 등록
	SttlStRunning      = "SE00300002" // 실행중
	SttlStComplete     = "SE00300003" // 완료
	SttlStFailure      = "SE00300004" // 실패

	// 정산	배분율	적용	상태	코드		SttlAptnmrtApclStCd
	SttlAptnmrtApclStRegistration = "SE00400001" // 등록
	SttlAptnmrtApclStApply        = "SE00400002" // 적용
	SttlAptnmrtApclStUnapplied    = "SE00400003" // 미적용

	// 정산	대상	상태	코드			SttlTgtStCd
	SttlTgtStRegistration = "SE00500001" // 등록
	SttlTgtStApply        = "SE00500002" // 적용
	SttlTgtStUnapplied    = "SE00500003" // 미적용

	// 정산	출금	상태	코드			SttlWdrwStCd(미사용)
	SttlWdrwStRequest            = "SE00600001" // 요청
	SttlWdrwStWithdrawalComplete = "SE00600002" // 출금완료
	SttlWdrwStWithdrawalRefusal  = "SE00600003" // 출금거부

	// 입금	상태	코드			RcdStCd
	RcdStCdInApc  = "SE00600001" // 입금 신청 중
	RcdStCdInProc = "SE00600002" // 입금 처리 중
	RcdStCdCplt   = "SE00600003" // 입금 완료
	RcdStCdRej    = "SE00600004" // 입금 거부

	// 구독	플랜	결제	수단	상태	코드	SscrpPlanPmtMetdStCd
	SscrpPlanPmtMetdStRegistration = "SS00100001" // 등록
	SscrpPlanPmtMetdStUse          = "SS00100002" // 사용
	SscrpPlanPmtMetdStUnused       = "SS00100003" // 미사용

	// 구독	플랜	상태	코드			SscrpPlanStCd
	SscrpPlanStRegistration = "SS00200001" // 등록
	SscrpPlanStSale         = "SS00200002" // 판매
	SscrpPlanStUnsold       = "SS00200003" // 미판매

	// 구독	상태	코드				SscrpStCd
	SscrpStSubscribing = "SS00400001" // 구독 중
	SscrpStPitchEnd    = "SS00400002" // 구종 종료

	// 구독	플랜	변경	코드			SscrpPlanChgCd
	SscrpPlanChgNew           = "SS00300001" // 신규
	SscrpPlanChgAgainSscrp    = "SS00300002" // 재구독
	SscrpPlanChgExtension     = "SS00300002" // 기간 연장
	SscrpPlanChgPlanUpgrade   = "SS00300004" // 플랜 업그레이드
	SscrpPlanChgPaymentCancel = "SS00300005" // 결제 취소
	SscrpPlanChgAdminChg      = "SS00300006" // 관리자 변경

	// 카르텔투표게시판상태코드
	CartVotBrdStReg    = "CA03600001" //	등록
	CartVotBrdStUse    = "CA03600002" //	사용
	CartVotBrdStUnused = "CA03600003" //	미사용

	// 카르텔투표상태코드
	CartVotStTmpSv  = "CA03700001" //	임시저장
	CartVotStIng    = "CA03700002" //	진행
	CartVotStHidden = "CA03700003" //	숨김
	CartVotStDelete = "CA03700004" //	삭제
	CartVotStRsv    = "CA03700005" //	예약
	CartVotStEnd    = "CA03700006" //	종료

	// 투표참여율표기코드
	CartVotPrtprtMarkUnitPple   = "CA03800001" //	투표 참여율을 0명으로 표기
	CartVotPrtprtMarkUnitRto    = "CA03800002" //	투표 참여율을 %로 표기
	CartVotPrtprtMarkUnitHidden = "CA03800003" //	투표 참여율을 숨김

	// 선택지첨부파일코드
	OptoApndFilePoto  = "CA03900001" //	사진
	OptoApndFileVideo = "CA03900002" //	동영상
	OptoApndFileUrl   = "CA03900003" //	URL

	// 카르텔투표정렬코드
	CartVotSrtHr   = "CA04000001" //	보팅 시간순
	CartVotSrtNick = "CA04000002" //	보팅 참여자 닉네임순

	// 진행중인 보팅 목록에서의 요청자투표참여불가사유
	CartVotPtcnUablRsnAuth = "참여 권한이 없습니다. 운영자에게 권한을 요청하시기 바랍니다."
	CartVotPtcnAblMsg      = "참여 가능"
	// 종료된 보팅 목록에서의 요청자투표참여완료여부 메시지
	CartVotPtcnInvolvement = "참여완료"

	// 카르텔 투표 그룹 코드
	CartVotMmbListSrtGrpCd = "CA040" // 카르텔 투표 멤버 목록 정렬 그룹 코드

	// 카르텔 첨부파일 변환상태코드
	PostFileStReq            PostFileSt = "CA04100001" // 요청 - 미디어컨버터에 잡 생성 요청
	PostFileStReqFailed      PostFileSt = "CA04100002" // 요청실패 - 미디어컨버터에 잡 생성 실패
	PostFileStConverting     PostFileSt = "CA04100003" // 변환중
	PostFileStConvertFailed  PostFileSt = "CA04100004" // 실패 - 변환할 수 있는 조건이 되지 않는 요건이 있을 경우(사용자 또는 시스템에서의 실수)
	PostFileStConvertError   PostFileSt = "CA04100005" // 오류 - 변환 조건이 모두 충족되었지만, 변환 도중에 오류가 발생
	PostFileStConvertCancel  PostFileSt = "CA04100006" // 취소
	PostFileStConvertSuccess PostFileSt = "CA04100007" // 성공
)

// 미디어 컨버터 오류
const (
	ErrMediaConverterNothing ErrMediaConverter = ""     //오류 없음
	ErrMediaConverter1010    ErrMediaConverter = "1010" //입력 오류
	ErrMediaConverter1020    ErrMediaConverter = "1020" //비디오 오류
	ErrMediaConverter1021    ErrMediaConverter = "1021" //오디오 오류
	ErrMediaConverter1030    ErrMediaConverter = "1030" //지원되지 않는 코덱
	ErrMediaConverter1040    ErrMediaConverter = "1040" //설정 오류
	ErrMediaConverter1041    ErrMediaConverter = "1041" //가속화 설정 오류
	ErrMediaConverter1042    ErrMediaConverter = "1042" //작업에 가속화된 트랜스코딩을 위한 충분한 처리 능력이 필요하지 않습니다.
	ErrMediaConverter1056    ErrMediaConverter = "1056" //파일 열기 오류
	ErrMediaConverter1060    ErrMediaConverter = "1060" //클리핑 오류
	ErrMediaConverter1075    ErrMediaConverter = "1075" //Demuxer 구문 분석 오류
	ErrMediaConverter1076    ErrMediaConverter = "1076" //소스 읽기 오류
	ErrMediaConverter1080    ErrMediaConverter = "1080" //MXF 출력 오류
	ErrMediaConverter1091    ErrMediaConverter = "1091" //암호화 오류
	ErrMediaConverter1092    ErrMediaConverter = "1092" //오디오 초기화 오류 디코딩
	ErrMediaConverter1401    ErrMediaConverter = "1401" //권한 문제
	ErrMediaConverter1404    ErrMediaConverter = "1404" //파일 열기 오류
	ErrMediaConverter1432    ErrMediaConverter = "1432" //IAM 역할 오류
	ErrMediaConverter1433    ErrMediaConverter = "1433" //IAM 역할 오류
	ErrMediaConverter1434    ErrMediaConverter = "1434" //IAM 역할 오류
	ErrMediaConverter1515    ErrMediaConverter = "1515" //IAM 역할 오류
	ErrMediaConverter1522    ErrMediaConverter = "1522" //Terminated
	ErrMediaConverter1550    ErrMediaConverter = "1550" //가속화 결함
	ErrMediaConverter1999    ErrMediaConverter = "1999" //알 수 없는 오류
	ErrMediaConverter3400    ErrMediaConverter = "3400" //HLS 입력이 요구 사항을 충족하지 않음
	ErrMediaConverter3401    ErrMediaConverter = "3401" //HTTP 파일 액세스가 승인되지 않음
	ErrMediaConverter3403    ErrMediaConverter = "3403" //HTTP 액세스 금지됨
	ErrMediaConverter3404    ErrMediaConverter = "3404" //HTTP 파일을 찾을 수 없음
	ErrMediaConverter3408    ErrMediaConverter = "3408" //HTTP 업로드 오류
	ErrMediaConverter3450    ErrMediaConverter = "3450" //HTTP 서버 오류
	ErrMediaConverter3451    ErrMediaConverter = "3451" //HTTP 서버 연결 오류
	ErrMediaConverter3457    ErrMediaConverter = "3457" //정책에 따라 입력이 허용되지 않음
	ErrMediaConverter3999    ErrMediaConverter = "3999" //HTTP 알 수 없는 오류
)

// 람다에서 발생한 오류로
const (
	ErrJobCreationSuccess ErrStreamingLambda = "" // 작업 생성 성공
	// 작업 생성 오류(lambda-mafia-create-mediaconvert-job)
	ErrJobCreationFindTag   ErrStreamingLambda = "LE00100001" // 객체 태그 조회 오류
	ErrJobCreationMissedTag ErrStreamingLambda = "LE00100002" // 객체 태그 정보 누락
	ErrJobCreationFailed    ErrStreamingLambda = "LE00100003" // MediaConvert 작업 생성 실패

	// 변환 오류(lambda-mafia-observe-mediaconvert-job)
	ErrConvertingInvalidEvent ErrStreamingLambda = "LE00200001" // CloudWatch Event -> MediaConvert Event 컨버팅 오류
	ErrConvertingFindJob      ErrStreamingLambda = "LE00200002" // MediaConvert Job 정보 조회 오류
	ErrConvertingMissedTag    ErrStreamingLambda = "LE00200003" // 작업 태그 정보 누락
	ErrConvertingFailed       ErrStreamingLambda = "LE00200004" // MediaConvert 변환 오류
)

type (
	PathTail            string // request path
	ImgApply            string // 화면별 이미지 적용
	ImgType             string // 이미지 종류
	ImgDv               string // 이미지 유료 구분
	ImgResol            string // 이미지 유료 구분
	BrdTypes            string // 게시판 유형
	ApndFileTypes       string // 첨부파일 유형
	CartBrdBkmkSt       string // 카르텔 게시판 북마크 상태
	CartVotSt           string // 카르텔 투표 상태
	CartVotStIngPeriod  string // 카르텔 투표 기간
	PostFileVideoTrnfSt string // 동영상파일비디오변환 상태
	ErrStreamingLambda  string // 람다 에러
	ErrMediaConverter   string // 미디어컨버터 오류
	PostFileSt          string // 카르텔 첨부파일 변환상태
)

// 동영상
const (
	PostCatgyMTV     = "CA04300001" //마피아TV
	PostCatgyMTVSers = "CA04300002" //시리즈
	PostCatgyMTVShrt = "CA04300003" //단편

)
