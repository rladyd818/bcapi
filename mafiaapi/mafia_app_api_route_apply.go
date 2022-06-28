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
		rgAppApiMem.POST("/memberstiplist", membersTipListReq)                                   // MEM-01-001 회원 약관 목록 조회
		rgAppApiMem.POST("/socialcertfc", socialCertfcReq)                                       // MEM-02-001 소셜 인증 요청
		rgAppApiMem.POST("/smsselfcertfcinfo", smsSelfCertfcInfoReq)                             // MEM-03-001 SMS 본인인증 정보 요청
		rgAppApiMem.POST("/smsselfcertfcresultconfirmation", smsSelfCertfcResultConfirmationReq) // MEM-03-003 SMS 본인인증 결과 확인 요청
		rgAppApiMem.POST("/concernspheresave", concernSphereSaveReq)                             // MEM-04-001 관심분야 저장 요청
		rgAppApiMem.POST("/nicknamesave", nicknameSaveReq)                                       // MEM-04-002 닉네임 저장 요청
		rgAppApiMem.POST("/pinnumbersave", pinNumberSaveReq)                                     // MEM-04-003 핀번호 저장 요청
		rgAppApiMem.POST("/loginsocialcertfc", loginSocialCertfcReq)                             // MEM-05-001 로그인 소셜 인증 요청
		rgAppApiMem.POST("/loginpinnumberconfirmation", loginPinNumberConfirmationReq)           // MEM-05-002 로그인 핀번호 확인 요청

		// 마이페이지
		rgAppApiMem.POST("/mypagmaininfoinquiry", MpagMainInfoInqReq) // 마이페이지메인정보조회요청

		// 프로필 변경
		rgAppApiMem.POST("/memberinfoinquiry", MmbInfoInqReq)     // 회원정보조회요청
		rgAppApiMem.POST("/nftcardlistinquiry", NftCrdListInqReq) // NFT카드목록조회요청
		rgAppApiMem.POST("/profleinfosave", ProfInfoSaveReq)      // 프로필정보저장요청

		// 친구
		rgAppApiMem.POST("/friendlistinquiry", FrndListInqReq) // 친구목록조회요청

		// 공지사항 알림
		rgAppApiMem.POST("/noticemttrsnotesettuprequest", NotiMttrNotcSettpReq) // 공지사항알림설정/해제 요청

		// 스테이킹 내역 알림
		rgAppApiMem.POST("/stakgparticularsnotesettuprequest", StkPtclNotcSettpReq) // 스테이킹내역알림설정/해제 요청

		// 공지글 알림
		rgAppApiMem.POST("/noticenotecartllistinquiry", NotiNotcCartListInqReq) // 공지글알림카르텔목록조회 요청
		rgAppApiMem.POST("/cartlnoticenotesettuprequest", NotiAtclNotcSettpReq) // 공지글알림설정/해제 요청

		// 댓글 알림
		rgAppApiMem.POST("/commentnotesettuprequest", ComentNotcSettpReq) // 댓글알림설정/해제 요청

		// 활동정보 공개
		rgAppApiMem.POST("/activityinforeleasesettuprequest", ActInfoRlseSettpReq) // 활동정보공개설정/해제 요청

		// 차단된 회원
		rgAppApiMem.POST("/blokmemberlistinquiry", BlkMmbListInqReq)        // 차단회원목록조회 요청
		rgAppApiMem.POST("/blokmemberreleasesettuprequest", BlkMmbSettpReq) // 차단회원설정/해제 요청

		// 공지 사항
		rgAppApiMem.POST("/noticemttrslistinquiry", NotiMttrListInqReq) // 공지사항목록조회 요청
		rgAppApiMem.POST("/noticemttrsinfoinquiry", NotiMttrInfoInqReq) // 공지사항정보조회 요청

		// FAQ
		rgAppApiMem.POST("/faqcatgylistinquiry", CtgrListInqReq) // 카테고리목록조회 요청
		rgAppApiMem.POST("/faqlistinquiry", FaqCtgrListInqReq)   // FAQ카테고리별FAQ목록조회 요청
		rgAppApiMem.POST("/faqinfoinquiry", FaqCtgrInfoInqReq)   // FAQ카테고리별FAQ정보조회 요청

		// 회원 핀 번호 변경
		rgAppApiMem.POST("/smsselfcertfcinfo", SmsSefCertInfoReq) // SMS 본인인증 정보 요청
		//rgAppApiMem.POST("/smsselfcertfcinfo", SmsSefCertInfoReq)  // SMS 본인인증 결과 통보
		rgAppApiMem.POST("/smsselfcertfcresultconfirmation", SmsSefCertRsltCnfmReq) // SMS 본인인증 결과 확인 요청
		rgAppApiMem.POST("/pinnumbersave", PinNoSaveReq)                            // 핀 번호 저장
		//rgAppApiMem.POST("/smsselfcertfcinfo", SmsSefCertInfoReq)                // 회원 로그아웃
		//rgAppApiMem.POST("/smsselfcertfcinfo", SmsSefCertInfoReq)                // 회원 탈퇴
	}

	// 지갑
	rgAppApiWlt := r.Group("/wlt")
	{
		rgAppApiWlt.POST("/klaytnaddressinfoinquiry", KlytAddrInfoInqReq) // klaytn 주소 정보 조회
		rgAppApiWlt.POST("/walletcreation", KlytWltCreReq)
		rgAppApiWlt.POST("/memberwalletlistinquiry", MmbWltListInqReq)
		rgAppApiWlt.POST("/memberwalletdeptwidallistinquiry", MmbWltDptwdlListInqReq)
		rgAppApiWlt.POST("/walletwithdrawalrequest", KlytWltWdrwReq)
		// rgAppApiWlt.POST("estimategas", EstimateGas)
		rgAppApiWlt.POST("/mafinftcardslinfoinquiry", MafNftCrdSaleInfoInqReq)
		rgAppApiWlt.POST("/mafinftcardpurchaserequest", KlytMafNftCrdPchReq)
		rgAppApiWlt.POST("/utiltynftcardslinfoinquiry", UtltyNftCrdSaleInfoInqReq)
		rgAppApiWlt.POST("/utiltynftcardpurchaserequest", KlytUtltyNftCrdPchReq)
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
		rgAppApiCart.POST("/bosslistinquiry", bossListInquiryReq)                   // 보스 목록 조회
		rgAppApiCart.POST("/cartlconcernlistinquiry", cartlConcernListInquiryReq)   // 카르텔 관심사 목록 조회
		rgAppApiCart.POST("/cartlregrequest", CartRegReq)                           // 카르텔 등록 요청
		rgAppApiCart.POST("/cartlopenapprovalprocess", cartlOpenApprovalProcessReq) // 카르텔 개설 승인 처리

		// 카르텔 메인
		rgAppApiCart.POST("/cartlmaininfoinquiry", cartlMainInfoInquiryReq)   // 카르텔 메인 정보 조회
		rgAppApiCart.POST("/recomcartllistinquiry", recomCartlListInquiryReq) // 추천 카르텔 목록 조회
		rgAppApiCart.POST("/cartlmainentryrequest", cartlMainEntryRequestReq) // 카르텔 가입 요청

		// 카르텔 정보
		rgAppApiCart.POST("/cartlinfoinquiry", cartlInfoInquiryReq)                               // 카르텔 정보 조회
		rgAppApiCart.POST("/postlistinquiry", postListInquiryReq)                                 // 게시글 목록 조회
		rgAppApiCart.POST("/commentlistinquiry", commentListInquiryReq)                           // 댓글 목록 조회
		rgAppApiCart.POST("/cartlmenuinquiry", cartlMenuInquiryReq)                               // 카르텔 메뉴 조회
		rgAppApiCart.POST("/cartlmenubookmarkregrequest", cartlMenuBookmarkRegRequestReq)         // 카르텔 메뉴 즐겨찾기 등록 요청
		rgAppApiCart.POST("/cartlmenubookmarkreleaserequest", cartlMenuBookmarkReleaseRequestReq) // 카르텔 메뉴 즐겨찾기 해제 요청

		// 카르텔 상세 메인 검색
		rgAppApiCart.POST("/cartldetilmainsearchinfoinquiry", cartlDetilMainSearchInfoInquiryReq) // 카르텔 상세 메인 검색 정보 조회
		rgAppApiCart.POST("/postsearchlistinquiry", postSearchListInquiryReq)                     // 게시글 검색 목록 조회

		rgAppApiCart.POST("/cartlentryrequest", cartlEntryRequestReq) // 카르텔 가입 요청

		// 카르텔 맴버 초대
		rgAppApiCart.POST("/cartlinvitationmemberlistinquiry", cartlInvitationMemberListInquiryReq) // 카르텔 초대 맴버 목록 조회
		rgAppApiCart.POST("/cartlinvitationrequest", cartlInvitationRequestReq)                     // 카르텔 초대 요청

		// 카르텔 설정

		// 카르텔 알림
		//rgAppApiCart.POST("") // 공지글 알림 설정
		//rgAppApiCart.POST("") // 댓글 알림
		//
		//// 카르텔 맴버 보기
		//rgAppApiCart.POST("") // 카르텔 맴버 검색 목록 조회
		//
		//// 카르텔 탈퇴
		//rgAppApiCart.POST("") // 카르텔 탈퇴 요청
		//
		//// 카르텔 폐쇄
		//rgAppApiCart.POST("") // 카르텔 폐쇄 요청
		//
		//// 카르텔 언더보스 관리
		//rgAppApiCart.POST("") // 카르텔 언더보스 정보 조회
		//rgAppApiCart.POST("") // 카르텔 언더보스 대상자 목록 조회
		//rgAppApiCart.POST("") // 카르텔 언더보스 권한 정책 조회
		//rgAppApiCart.POST("") // 카르텔 언더보스 등록 요청
		//rgAppApiCart.POST("") // 카르텔 언더보스 해임 요청

		// 카르텔 게시판 관리
		rgAppApiCart.POST("/boardlistinquiry", cartlBoardListInquiryReq) // 카르텔 게시판 목록 조회
		// 카르텔 게시판 등록
		rgAppApiCart.POST("/boardauthoritylistinquiry", cartlBoardAuthorityListInquiryReq) // 카르텔 게시판 권한 목록 조회
		rgAppApiCart.POST("/boardregrequest", cartlBoardRegRequestReq)                     // 카르텔 게시판 등록 요청
		rgAppApiCart.POST("/boardchangerequest", cartlBoardChangeRequestReq)               // 카르텔 게시판 수정 오청
		rgAppApiCart.POST("/boarddeleterequest", cartlBoardDeleteRequestReq)               // 카르텔 게시판 삭제 요청

	}

	// 공지사항
	rgAppApiNotice := r.Group("/notice")
	{
		rgAppApiNotice.POST("/noticemttrsinfoinquiry", noticemttrsInfoInquiryReq)                             // 정보 조회
		rgAppApiNotice.POST("/noticemttrscommentlistinquiry", noticemttrsCommentListInquiryReq)               // 댓글 목록 조회
		rgAppApiNotice.POST("/noticemttrsregrequest", noticemttrsRegRequestReq)                               // 등록 요청
		rgAppApiNotice.POST("/noticemttrschangerequest", noticemttrsChangeRequestReq)                         // 수정 요청
		rgAppApiNotice.POST("/noticemttrsdeleterequest", reqNoticemttrsDeleteRequest)                         // 삭제 요청
		rgAppApiNotice.POST("/noticemttrscommentregrequest", noticemttrsCommentRegRequestReq)                 // 댓글 등록 요청
		rgAppApiNotice.POST("/noticemttrscommentchangerequest", noticemttrsCommentChangeRequestReq)           // 댓글 수정 요청
		rgAppApiNotice.POST("/noticemttrscommentdeleterequest", noticemttrsCommentDeleteRequestReq)           // 댓글 삭제 요청
		rgAppApiNotice.POST("/noticemttrsvoteinforegrequest", noticemttrsVoteInfoRegRequestReq)               // 투표 정보 등록 요청
		rgAppApiNotice.POST("/noticemttrsvoteinfochangerequest", noticemttrsVoteInfoChangeRequestReq)         // 투표 정보 수정 요청
		rgAppApiNotice.POST("/noticemttrsvoteiteminfochangerequest", noticemttrsVoteItemInfoChangeRequestReq) // 투표 항목 정보 수정 요청
		rgAppApiNotice.POST("/noticemttrsvoteinfodeleterequest", noticemttrsVoteInfoDeleteRequestReq)         // 투표 정보 삭제 요청
		rgAppApiNotice.POST("/noticemttrsvoteinfoinquiry", noticemttrsVoteInfoInquiryReq)                     // 투표 정보 조회
		rgAppApiNotice.POST("/noticemttrssympatyregrequest", noticemttrsSympatyRegRequestReq)                 // 공감 등록 요청
		rgAppApiNotice.POST("/noticemttrssympatydeleterequest", noticemttrsSympatyDeleteRequestReq)           // 공감 삭제 요청
		rgAppApiNotice.POST("/noticemttrssympatylistinquiry", noticemttrsSympatyListInquiryReq)               // 공감 목록 조회
	}

	// 게시판
	rgAppApiBoard := r.Group("/board")
	{
		rgAppApiBoard.POST("/boardinfoinquiry", boardInfoInquiryReq)                                                 // 정보 조회
		rgAppApiBoard.POST("/boardcommentlistinquiry", boardCommentListInquiryReq)                                   // 댓글 목록 조회
		rgAppApiBoard.POST("/boardtypeinfoinquiry", boardTypeInfoInquiryReq)                                         // 유형 정보 조회
		rgAppApiBoard.POST("/boardregrequest", boardRegRequestReq)                                                   // 등록 요청
		rgAppApiBoard.POST("/boardchangerequest", boardChangeRequestReq)                                             // 수정 요청
		rgAppApiBoard.POST("/boarddeleterequest", boardDeleteRequestReq)                                             // 삭제 요청
		rgAppApiBoard.POST("/boardcommentregrequest", boardCommentRegRequestReq)                                     // 댓글 등록 요청
		rgAppApiBoard.POST("/boardcommentchangerequest", boardCommentChangeRequestReq)                               // 댓글 수정 요청
		rgAppApiBoard.POST("/boardcommentdeleterequest", boardCommentDeleteRequestReq)                               // 댓글 삭제 요청
		rgAppApiBoard.POST("/boardcommentdeclarationreasonlistinquiry", boardCommentDeclarationReasonListInquiryReq) // 댓글 신고 사유 목록 조회
		rgAppApiBoard.POST("/boardcommentdeclarationrequest", boardCommentDeclarationRequestReq)                     // 댓글 신고 요청
		rgAppApiBoard.POST("/boardvoteinforegrequest", boardVoteInfoRegRequestReq)                                   // 투표 정보 등록 요청
		rgAppApiBoard.POST("/boardvoteinfochangerequest", boardVoteInfoChangeRequestReq)                             // 투표 정보 수정 요청
		rgAppApiBoard.POST("/boardvoteiteminfochangerequest", boardVoteItemInfoChangeRequestReq)                     // 투표 항목 정보 수정 요청
		rgAppApiBoard.POST("/boardvoteinfodeleterequest", boardVoteInfoDeleteRequestReq)                             // 투표 정보 삭제 요청
		rgAppApiBoard.POST("/boardvoteinfoinquiry", boardVoteInfoInquiryReq)                                         // 투표 정보 조회
		rgAppApiBoard.POST("/boardsympatyregrequest", reqBoardSympatyRegRequest)                                     // 공감 등록 요청
		rgAppApiBoard.POST("/boardsympatydeleterequest", boardSympatyDeleteRequestReq)                               // 공감 삭제 요청
		rgAppApiBoard.POST("/boardsympatylistinquiry", boardSympatyListInquiryReq)                                   // 공감 목록 조회
	}

	// 앱 세션 토큰 발행
	rgAppApiTest := r.Group("/test")
	{
		rgAppApiTest.POST("/testappsessiontoken", TestAppSessTknCreReq) // COM-01-001 앱 세션 토큰 요청
	}
}
