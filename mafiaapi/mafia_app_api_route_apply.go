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

	//
	//// 회원 로그인
	//rgAppApi := r.Group("")
	//{
	//	rgAppApi.POST("/test", test) // 키스토어 및 키 생성
	//}
	//
	// 회원 마이페이지
	rgAppApi := r.Group("mem")
	{
		rgAppApi.POST("/memberinfoinquiry", MpagMainInfoInqReq) // 마이페이지메인정보조회요청
		rgAppApi.POST("/memberinfoinquiry", MmbInfoInqReq)      // 회원정보조회요청
		rgAppApi.POST("/memberinfoinquiry", MmbInfoInqReq)      // NFT카드목록조회
		rgAppApi.POST("/memberinfoinquiry", MmbInfoInqReq)      // 프로필정보저장요청
		rgAppApi.POST("/memberinfoinquiry", MmbInfoInqReq)      // 프로필정보저장요청
		rgAppApi.POST("/memberinfoinquiry", MmbInfoInqReq)      // 프로필정보저장요청
		rgAppApi.POST("/memberinfoinquiry", MmbInfoInqReq)      // 프로필정보저장요청
		rgAppApi.POST("/memberinfoinquiry", MmbInfoInqReq)      // 프로필정보저장요청
		rgAppApi.POST("/memberinfoinquiry", MmbInfoInqReq)      // 프로필정보저장요청
	}
	//
	//// 지갑
	//rgAppApi := r.Group("")
	//{
	//	rgAppApi.POST("/test", test) // 키스토어 및 키 생성
	//}
	//
	//// NFT 카드
	//rgAppApi := r.Group("")
	//{
	//	rgAppApi.POST("/test", test) // 키스토어 및 키 생성
	//}
	//
	//// 스테이킹
	//rgAppApi := r.Group("")
	//{
	//	rgAppApi.POST("/test", test) // 키스토어 및 키 생성
	//}
	//
	//// DROPS
	//rgAppApi := r.Group("")
	//{
	//	rgAppApi.POST("/test", test) // 키스토어 및 키 생성
	//}
	//
	//// 카르텔
	//rgAppApi := r.Group("")
	//{
	//	rgAppApi.POST("/test", test) // 키스토어 및 키 생성
	//}
	//
	//// 카르텔 설정
	//rgAppApi := r.Group("")
	//{
	//	rgAppApi.POST("/test", test) // 키스토어 및 키 생성
	//}
	//
	//// 카르텔 통계
	//rgAppApi := r.Group("")
	//{
	//	rgAppApi.POST("/test", test) // 키스토어 및 키 생성
	//}

	//// 테스트
	//rgAppApiTest := r.Group("test")
	//{
	//	rgAppApiTest.POST("/create_acc", CreateAccount) // 키스토어 및 키 생성
	//	// rgAppApiWallet.POST("/deploy", DeployContract)		// 컨트랙트 배포 - 현재 사용 불가
	//
	//	/* 컨트랙트의 callmsg류의 함수 호출 (트랜잭션 발생x) */
	//	rgAppApiTest.POST("/get_price", GetPrice) // 컨트랙트 getPrice호출
	//	rgAppApiTest.POST("/set_price", SetPrice) // 컨트랙트 setPrice호출
	//
	//	/* 컨트랙트의 트랜잭션이 발생하는 함수 호출 */
	//	rgAppApiTest.POST("/mint", Mint)            // 토큰 mint
	//	rgAppApiTest.POST("/balance_of", BalanceOf) // 사용자가 가진 모든 토큰 개수
	//	rgAppApiTest.POST("/owner_of", OwnerOf)     // 토큰id에 해당하는 토큰의 소유권자 확인
	//
	//	/* klaytn 네트워크의 callmsg류의 함수 호출 (트랜잭션 발생x) */
	//	rgAppApiTest.POST("/get_transaction", GetTxByHash) // eth_getTransactionByHash
	//	rgAppApiTest.POST("/get_accounts", GetAccounts)    // eth_accounts
	//	rgAppApiTest.POST("/get_balance", GetBalance)      // eth_getBalance
	//}
}

// NFTWebAPIApplyRoutes : NFT web api applies router to the gin Engine
func NFTWebAPIApplyRoutes(r *gin.RouterGroup) {

	// 지갑 관련
	wltAPI := r.Group("wlt")
	{
		wltAPI.POST("/klaytnaddressinfoinquiry", KlytAddrInfoInqReq) // klaytn 주소 정보 조회
	}

	// NFT 관련
	nftAPI := r.Group("nft")
	{
		nftAPI.POST("/klaytnmafinftdetilinfoinquiry", KlaytnmafinftdetilinfoinquiryReq) // klaytn 마피아 NFT 상세 정보 조회
		nftAPI.POST("/giftlistinquiry", GiftlistinquiryReq)
		nftAPI.POST("/nfttransactionlistinquiry", NfttransactionlistinquiryReq)
		nftAPI.POST("/klaytnutiltynftinfoinquiry", KlaytnutiltynftinfoinquiryReq)
		nftAPI.POST("/nftmaininfoinquiry", NftmaininfoinquiryReq)
	}

	// 로그인, 인증
	rgAthctnAPIs := r.Group("/mem")
	{
		// 통합 로그인 api 들 - 테스트용
		rgAthctnAPIs.POST("/:provider/callback", calbkAthtcn)
		rgAthctnAPIs.POST("/logout/:provider", lgout)
		rgAthctnAPIs.POST("/:provider", cmpltUsrAthtcn)
		rgAthctnAPIs.GET("/:provider/callback", calbkAthtcn)
		rgAthctnAPIs.GET("/logout/:provider", lgout)
		rgAthctnAPIs.GET("/:provider", cmpltUsrAthtcn)
		rgAthctnAPIs.GET("/test", reqAuth)

		// 소셜 인증 요청
		rgAthctnAPIs.POST("/socialcertfc", reqSocialCertfc)
		rgAthctnAPIs.POST("/loginsocialcertfc", reqSocialCertfc)

		// 약관목록조회
		rgAthctnAPIs.POST("/memberstiplist", getListSocCert)
	}

}
