// 소셜 인증 개발 완료 후 삭제할 파일
package mafiaapi

import "github.com/gin-gonic/gin"

func MafiaAppAPIApplyRoutesTmp(r *gin.RouterGroup) {

	// 로그인, 인증
	rgAthctnAPIs := r.Group("/mem")
	{
		// 통합 로그인 api 들 - 테스트용
		rgAthctnAPIs.GET("/:provider/callback1", calbkAthtcn)
		rgAthctnAPIs.GET("/logout/:provider", lgout)
		rgAthctnAPIs.GET("/:provider", cmpltUsrAthtcn)
		// 인증코드를 요청 후 콜백되는 함수
		// 인증코드 및 상태를 반환 - 받은 값으로 소셜인증API에 값을 채워 요청하면 엑세스토큰을 받을 수 있음
		// 콜백시 엑세스 토큰까지 발급 받아버리면 하나의 인증코드로 토큰을 여러번 받아 오류가 발생하기 때문에 토큰은 발급하지 않은 인증코드를 사용하여야 함
		rgAthctnAPIs.GET("/:provider/callback", getAuthCode)
		rgAthctnAPIs.GET("/test", reqAuth)
		rgAthctnAPIs.POST("/delmbr", delMbrReq) // 회원 hard 삭제 - 테스트
	}

}
