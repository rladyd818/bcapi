package mafiaapi

import (
	"bcapi/com/authservice"
	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// MafiaAppAPIApplyRoutes : app api applies router to the gin Engine
func MafiaAppAPIApplyRoutes(r *gin.RouterGroup) {

	// 회원 가입
	rgAppApib := r.Group("b")
	{
		rgAppApib.POST("/appsessiontoken", AppSessTkn) // COM-01-001 앱 세션 토큰 요청
	}

	// 로그인, 인증
	// TODO 용어사전형식으로 변경, 설계된 API에 맞춰서 재작
	rgAuthAPIs := r.Group("/auth")
	{
		rgAuthAPIs.GET("/:provider/callback", authservice.CallbackAuth)
		rgAuthAPIs.GET("/logout/:provider", authservice.Logout)
		rgAuthAPIs.GET("/:provider", authservice.CompleteUserAuth)
		rgAuthAPIs.GET("/test", func(c *gin.Context) {
			authservice.ReqAuth(c.Writer, &authservice.ProviderIndex{Providers: authservice.ProvidersKeyArray, ProvidersMap: authservice.ProvidersStringMap})
		})
	}

	// 회원약관 조회
	rgJoinAPI := r.Group("mem")
	{
		rgJoinAPI.POST("socialcertfc", getListSocialCert)
	}

	//
	//// 회원 로그인
	//rgAppApi := r.Group("")
	//{
	//	rgAppApi.POST("/test", test) // 키스토어 및 키 생성
	//}
	//
	//// 회원 마이페이지
	//rgAppApi := r.Group("")
	//{
	//	rgAppApi.POST("/test", test) // 키스토어 및 키 생성
	//}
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
