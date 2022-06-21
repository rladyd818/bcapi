package mafiaapi

import (
	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// MafiaAppAPIApplyRoutes : app api applies router to the gin Engine
func MafiaAppAPIApplyRoutes(r *gin.RouterGroup) {

	// 앱 세션 토큰 발행
	rgAppApib := r.Group("/b")
	{
		rgAppApib.POST("/appsessiontoken", AppSessTknCreReq) // COM-01-001 앱 세션 토큰 요청
	}

	// 공통
	rgAppApiCom := r.Group("/com")
	{
		rgAppApiCom.POST("/commoncodeinquiry", ComCdInqReq) // COM-05-001 공통코드조회 요청
	}

	// 회원
	rgAppApiMem := r.Group("/mem")
	{
		// 회원가입
		rgAppApiMem.POST("/memberstiplist", reqMembersTipList)                                   // MEM-01-001 회원 약관 목록 조회
		rgAppApiMem.POST("/socialcertfc", reqSocialCertfc)                                       // MEM-02-001 소셜 인증 요청
		rgAppApiMem.POST("/smsselfcertfcinfo", reqSmsSelfCertfcInfo)                             // MEM-03-001 SMS 본인인증 정보 요청
		rgAppApiMem.POST("/smsselfcertfcresultconfirmation", reqSmsSelfCertfcResultConfirmation) // MEM-03-003 SMS 본인인증 결과 확인 요청
		rgAppApiMem.POST("/concernspheresave", reqConcernSphereSave)                             // MEM-04-001 관심분야 저장 요청
		rgAppApiMem.POST("/nicknamesave", reqNicknameSave)                                       // MEM-04-002 닉네임 저장 요청
		rgAppApiMem.POST("/pinnumbersave", reqPinNumberSave)                                     // MEM-04-003 핀번호 저장 요청
		rgAppApiMem.POST("/loginsocialcertfc", reqLoginSocialCertfc)                             // MEM-05-001 로그인 소셜 인증 요청
		rgAppApiMem.POST("/loginpinnumberconfirmation", reqLoginPinNumberConfirmation)           // MEM-05-002 로그인 핀번호 확인 요청

		// 마이페이지
		rgAppApiMem.POST("/mypagmaininfoinquiry", MpagMainInfoInqReq)               // 마이페이지메인정보조회요청
		rgAppApiMem.POST("/memberinfoinquiry", MmbInfoInqReq)                       // 회원정보조회요청
		rgAppApiMem.POST("/nftcardlistinquiry", NftCrdListInqReq)                   // NFT카드목록조회요청
		rgAppApiMem.POST("/profleinfosave", ProfInfoSaveReq)                        // 프로필정보저장요청
		rgAppApiMem.POST("/friendlistinquiry", FrndListInqReq)                      // 친구목록조회요청
		rgAppApiMem.POST("/noticemttrsnotesettuprequest", NotiMttrNotcSettpReq)     // 공지사항알림설정/해제 요청
		rgAppApiMem.POST("/stakgparticularsnotesettuprequest", StkPtclNotcSettpReq) // 스테이킹내역알림설정/해제 요청
		rgAppApiMem.POST("/noticenotecartllistinquiry", NotiNotcCartListInqReq)     // 공지글알림카르텔목록조회 요청
		rgAppApiMem.POST("/cartlnoticenotesettuprequest", NotiAtclNotcSettpReq)     // 공지글알림설정/해제 요청
		rgAppApiMem.POST("/commentnotesettuprequest", ComentNotcSettpReq)           // 댓글알림설정/해제 요청
		rgAppApiMem.POST("/activityinforeleasesettuprequest", ActInfoRlseSettpReq)  // 활동정보공개설정/해제 요청
		rgAppApiMem.POST("/blokmemberlistinquiry", BlkMmbListInqReq)                // 차단회원목록조회 요청
		rgAppApiMem.POST("/blokmemberreleasesettuprequest", BlkMmbSettpReq)         // 차단회원설정/해제 요청
		rgAppApiMem.POST("/noticemttrslistinquiry", NotiMttrListInqReq)             // 공지사항목록조회 요청
		rgAppApiMem.POST("/noticemttrsinfoinquiry", NotiMttrInfoInqReq)             // 공지사항정보조회 요청
		rgAppApiMem.POST("/catgylistinquiry", CtgrListInqReq)                       // 카테고리목록조회 요청
		rgAppApiMem.POST("/faqcatgylistinquiry", FaqCtgrListInqReq)                 // 카테고리별FAQ목록조회 요청
		rgAppApiMem.POST("/faqcatgyinfoinquiry", FaqCtgrInfoInqReq)                 // 카테고리별FAQ정보조회 요청

	}

	// 지갑
	rgAppApiWlt := r.Group("/wlt")
	{
		rgAppApiWlt.POST("/klaytnaddressinfoinquiry", KlytAddrInfoInqReq) // klaytn 주소 정보 조회
		rgAppApiWlt.POST("/walletcreation", KlytWltCreReq)
		rgAppApiWlt.POST("/memberwalletlistinquiry", MmbWltListInqReq)
		rgAppApiWlt.POST("/memberwalletdeptwidallistinquiry", MmbWltDptwdlListInqReq)
	}

	// NFT
	rgAppApiNft := r.Group("/nft")
	{
		rgAppApiNft.POST("/klaytnmafinftdetilinfoinquiry", KlytMafNftDtlsInfoInqReq) // klaytn 마피아 NFT 상세 정보 조회
		rgAppApiNft.POST("/giftlistinquiry", GftListInqReq)
		rgAppApiNft.POST("/nfttransactionlistinquiry", NftTrscListInqReq)
		rgAppApiNft.POST("/klaytnutiltynftinfoinquiry", KlytUtltyNftDtlsInfoInqReq)
		rgAppApiNft.POST("/nftmaininfoinquiry", NftMainInfoInqReq)
		rgAppApiNft.POST("/memberutiltynftcardlistinquiry", MmbUtltyNftCrdListInqReq)
		rgAppApiNft.POST("/memberutiltynftcardreg", MmbUtltyNftCrdRegReq)
		rgAppApiNft.POST("/giftrequest", KlytGftReq)
	}

	// 카르텔
	rgAppApiCart := r.Group("/cart")
	{
		// 카르텔 개설
		rgAppApiCart.POST("/bosslistinquiry", reqBossListInquiry)                   // 보스 목록 조회
		rgAppApiCart.POST("/cartlconcernlistinquiry", reqCartlConcernListInquiry)   // 카르텔 관심사 목록 조회
		rgAppApiCart.POST("/cartlregrequest", CartRegReq)                           // 카르텔 등록 요청
		rgAppApiCart.POST("/cartlopenapprovalprocess", reqCartlOpenApprovalProcess) // 카르텔 개설 승인 처리

		// 카르텔 메인
		rgAppApiCart.POST("/cartlmaininfoinquiry", reqCartlMainInfoInquiry)   // 카르텔 메인 정보 조회
		rgAppApiCart.POST("/recomcartllistinquiry", reqRecomCartlListInquiry) // 추천 카르텔 목록 조회
		rgAppApiCart.POST("/cartlmainentryrequest", reqCartlMainEntryRequest) // 카르텔 가입 요청

		// 카르텔 정보
		rgAppApiCart.POST("/cartlinfoinquiry", reqCartlInfoInquiry)                               // 카르텔 정보 조회
		rgAppApiCart.POST("/postlistinquiry", reqPostListInquiry)                                 // 게시글 목록 조회
		rgAppApiCart.POST("/commentlistinquiry", reqCommentListInquiry)                           // 댓글 목록 조회
		rgAppApiCart.POST("/cartlmenuinquiry", reqCartlMenuInquiry)                               // 카르텔 메뉴 조회
		rgAppApiCart.POST("/cartlmenubookmarkregrequest", reqCartlMenuBookmarkRegRequest)         // 카르텔 메뉴 즐겨찾기 등록 요청
		rgAppApiCart.POST("/cartlmenubookmarkreleaserequest", reqCartlMenuBookmarkReleaseRequest) // 카르텔 메뉴 즐겨찾기 해제 요청

		// 카르텔 상세 메인 검색
		rgAppApiCart.POST("/cartldetilmainsearchinfoinquiry", reqCartlDetilMainSearchInfoInquiry) // 카르텔 상세 메인 검색 정보 조회
		rgAppApiCart.POST("/postsearchlistinquiry", reqPostSearchListInquiry)                     // 게시글 검색 목록 조회

		rgAppApiCart.POST("/cartlentryrequest", reqCartlEntryRequest) // 카르텔 가입 요청

		// 카르텔 맴버 초대
		rgAppApiCart.POST("/cartlinvitationmemberlistinquiry", reqCartlInvitationMemberListInquiry) // 카르텔 초대 맴버 목록 조회
		rgAppApiCart.POST("/cartlinvitationrequest", reqCartlInvitationRequest)                     // 카르텔 초대 요청

		/*
			// 카르텔 설정
			// 활동정보 공개 설정/해제 요청

			// 카르텔 알림
			// 공지글 알림 설정
			// 댓글 알림

			// 카르텔 맴버 보기
			// 카르텔 맴버 검색 목록 조회

			// 카르텔 탈퇴
			// 카르텔 탈퇴 요청

			// 카르텔 폐쇄
			// 카르텔 폐쇄 요청

			// 카르텔 언더보스 관리
			// 카르텔 언더보스 정보 조회
			// 카르텔 언더보스 대상자 목록 조회
			// 카르텔 언더보스 권한 정책 조회
			// 카르텔 언더보스 등록 요청
			// 카르텔 언더보스 해임 요청
		*/

		// 카르텔 게시판 관리
		rgAppApiCart.POST("/boardlistinquiry", reqCartlBoardListInquiry) // 카르텔 게시판 목록 조회
		// 카르텔 게시판 등록
		rgAppApiCart.POST("/boardauthoritylistinquiry", reqCartlBoardAuthorityListInquiry) // 카르텔 게시판 권한 목록 조회
		rgAppApiCart.POST("/boardregrequest", reqCartlBoardRegRequest)                     // 카르텔 게시판 등록 요청
		rgAppApiCart.POST("/boardchangerequest", reqCartlBoardChangeRequest)               // 카르텔 게시판 수정 오청
		rgAppApiCart.POST("/boarddeleterequest", reqCartlBoardDeleteRequest)               // 카르텔 게시판 삭제 요청
	}

	// 공지사항
	rgAppApiNotice := r.Group("/notice")
	{
		rgAppApiNotice.POST("/noticemttrsinfoinquiry", reqNoticemttrsInfoInquiry)                             // 정보 조회
		rgAppApiNotice.POST("/noticemttrscommentlistinquiry", reqNoticemttrsCommentListInquiry)               // 댓글 목록 조회
		rgAppApiNotice.POST("/noticemttrsregrequest", reqNoticemttrsRegRequest)                               // 등록 요청
		rgAppApiNotice.POST("/noticemttrschangerequest", reqNoticemttrsChangeRequest)                         // 수정 요청
		rgAppApiNotice.POST("/noticemttrsdeleterequest", reqNoticemttrsDeleteRequest)                         // 삭제 요청
		rgAppApiNotice.POST("/noticemttrscommentregrequest", reqNoticemttrsCommentRegRequest)                 // 댓글 등록 요청
		rgAppApiNotice.POST("/noticemttrscommentchangerequest", reqNoticemttrsCommentChangeRequest)           // 댓글 수정 요청
		rgAppApiNotice.POST("/noticemttrscommentdeleterequest", reqNoticemttrsCommentDeleteRequest)           // 댓글 삭제 요청
		rgAppApiNotice.POST("/noticemttrsvoteinforegrequest", reqNoticemttrsVoteInfoRegRequest)               // 투표 정보 등록 요청
		rgAppApiNotice.POST("/noticemttrsvoteinfochangerequest", reqNoticemttrsVoteInfoChangeRequest)         // 투표 정보 수정 요청
		rgAppApiNotice.POST("/noticemttrsvoteiteminfochangerequest", reqNoticemttrsVoteItemInfoChangeRequest) // 투표 항목 정보 수정 요청
		rgAppApiNotice.POST("/noticemttrsvoteinfodeleterequest", reqNoticemttrsVoteInfoDeleteRequest)         // 투표 정보 삭제 요청
		rgAppApiNotice.POST("/noticemttrsvoteinfoinquiry", reqNoticemttrsVoteInfoInquiry)                     // 투표 정보 조회
		rgAppApiNotice.POST("/noticemttrssympatyregrequest", reqNoticemttrsSympatyRegRequest)                 // 공감 등록 요청
		rgAppApiNotice.POST("/noticemttrssympatydeleterequest", reqNoticemttrsSympatyDeleteRequest)           // 공감 삭제 요청
		rgAppApiNotice.POST("/noticemttrssympatylistinquiry", reqNoticemttrsSympatyListInquiry)               // 공감 목록 조회
	}

	// 게시판
	rgAppApiBoard := r.Group("/board")
	{
		rgAppApiBoard.POST("/boardinfoinquiry", reqBoardInfoInquiry)                                                 // 정보 조회
		rgAppApiBoard.POST("/boardcommentlistinquiry", reqBoardCommentListInquiry)                                   // 댓글 목록 조회
		rgAppApiBoard.POST("/boardtypeinfoinquiry", reqBoardTypeInfoInquiry)                                         // 유형 정보 조회
		rgAppApiBoard.POST("/boardregrequest", reqBoardRegRequest)                                                   // 등록 요청
		rgAppApiBoard.POST("/boardchangerequest", reqBoardChangeRequest)                                             // 수정 요청
		rgAppApiBoard.POST("/boarddeleterequest", reqBoardDeleteRequest)                                             // 삭제 요청
		rgAppApiBoard.POST("/boardcommentregrequest", reqBoardCommentRegRequest)                                     // 댓글 등록 요청
		rgAppApiBoard.POST("/boardcommentchangerequest", reqBoardCommentChangeRequest)                               // 댓글 수정 요청
		rgAppApiBoard.POST("/boardcommentdeleterequest", reqBoardCommentDeleteRequest)                               // 댓글 삭제 요청
		rgAppApiBoard.POST("/boardcommentdeclarationreasonlistinquiry", reqBoardCommentDeclarationReasonListInquiry) // 댓글 신고 사유 목록 조회
		rgAppApiBoard.POST("/boardcommentdeclarationrequest", reqBoardCommentDeclarationRequest)                     // 댓글 신고 요청
		rgAppApiBoard.POST("/boardvoteinforegrequest", reqBoardVoteInfoRegRequest)                                   // 투표 정보 등록 요청
		rgAppApiBoard.POST("/boardvoteinfochangerequest", reqBoardVoteInfoChangeRequest)                             // 투표 정보 수정 요청
		rgAppApiBoard.POST("/boardvoteiteminfochangerequest", reqBoardVoteItemInfoChangeRequest)                     // 투표 항목 정보 수정 요청
		rgAppApiBoard.POST("/boardvoteinfodeleterequest", reqBoardVoteInfoDeleteRequest)                             // 투표 정보 삭제 요청
		rgAppApiBoard.POST("/boardvoteinfoinquiry", reqBoardVoteInfoInquiry)                                         // 투표 정보 조회
		rgAppApiBoard.POST("/boardsympatyregrequest", reqBoardSympatyRegRequest)                                     // 공감 등록 요청
		rgAppApiBoard.POST("/boardsympatydeleterequest", reqBoardSympatyDeleteRequest)                               // 공감 삭제 요청
		rgAppApiBoard.POST("/boardsympatylistinquiry", reqBoardSympatyListInquiry)                                   // 공감 목록 조회
	}

	// 앱 세션 토큰 발행
	rgAppApiTest := r.Group("/test")
	{
		rgAppApiTest.POST("/testappsessiontoken", TestAppSessTknCreReq) // COM-01-001 앱 세션 토큰 요청
	}
}
