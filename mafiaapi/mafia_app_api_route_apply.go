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
		rgAppApiMem.POST("/nftcardlistinquiry", NftCrdListInfoInqReq)               // NFT카드목록조회요청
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
		rgAppApiCart.POST("/cartlregrequest", CartRegReq) // 카르텔 등록 요청

	}

	// 앱 세션 토큰 발행
	rgAppApiTest := r.Group("/test")
	{
		rgAppApiTest.POST("/testappsessiontoken", TestAppSessTknCreReq) // COM-01-001 앱 세션 토큰 요청
	}
}
