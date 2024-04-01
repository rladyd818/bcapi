package cart

// 공통코드
const (

	// 카르텔 상태코드
	CartReg     = "CA00100001" // 등록
	CartUsing   = "CA00100002" // 운영중
	CartSuspend = "CA00100003" // 중단
	CartLockOut = "CA00100004" // 폐쇄

	// 카르텔 레벨 코드
	CartLvlGrp = "CA002"
	CartLvl1   = "CA00200001"
	CartLvl2   = "CA00200002"
	CartLvl3   = "CA00200003"
	CartLvl4   = "CA00200004"
	CartLvl5   = "CA00200005"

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

	// 게시판관리코드
	CartBrdMngSys = "CA04200001" // 시스템 관리
	CartBrdMngUsr = "CA04200002" // 사용자 관리

	// 게시판즐겨찾기상태코드
	CartBrdBkmkStN CartBrdBkmkSt = "CA03500001" //	해제
	CartBrdBkmkStY CartBrdBkmkSt = "CA03500002" //	설정

	// 게시물 상태코드
	CartPostConvertingMedia    = "CA00900001" // 변환중
	CartPosting                = "CA00900002" // 게시중
	CartPostDeleted            = "CA00900003" // 삭제
	CartPostFailedConvertMedia = "CA00900004" // 변환실패
	CartPostReged              = "CA00900005" // 등록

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

	// 운영자 임명 상태 코드
	AdminAppottStY = "CA00500001"
	AdminAppottStN = "CA00500002"

	VistScor    = "CA00600001" // 방문점수
	PostRegScor = "CA00600002" // 게시글등록점수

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

	// 동영상
	PostCatgyMTV     = "CA04300001" //마피아TV
	PostCatgyMTVSers = "CA04300002" //시리즈
	PostCatgyMTVShrt = "CA04300003" //단편
)
