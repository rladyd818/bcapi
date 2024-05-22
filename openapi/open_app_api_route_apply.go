package openapi

import (
	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// OpenAppAPIApplyRoutes : app open api applies router to the gin Engin
func OpenAppAPIApplyRoutes(r *gin.RouterGroup) {

	// 로그인
	rgAppApiLogin := r.Group("/login")
	{
		rgAppApiLogin.GET("/:provider/callback/:version", socLgnClb) // COM-05-001 공통코드조회 요청
	}

	// 회원가입
	rgAppApiJoin := r.Group("/join")
	{
		rgAppApiJoin.GET("/:provider/callback/:version", socJnClb)
	}
}
