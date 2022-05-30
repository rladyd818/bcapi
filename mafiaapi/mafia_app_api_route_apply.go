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
	rgAuthAPIs := r.Group("/auth")
	rgAuthAPIs.GET("/:provider/callback", authservice.CallbackAuth)
	rgAuthAPIs.GET("/logout/:provider", authservice.Logout)
	rgAuthAPIs.GET("/:provider", authservice.CompleteUserAuth)
	rgAuthAPIs.GET("/test", func(c *gin.Context) {
		authservice.ReqAuth(c.Writer, &authservice.ProviderIndex{Providers: authservice.ProvidersKeyArray, ProvidersMap: authservice.ProvidersStringMap})
	})
}
