package mafiaapi

import (
	"bcapi/com/authservice"
	"github.com/gin-gonic/gin"
)

func AuthAPIApplyRoutes(r *gin.RouterGroup) {
	rgAuthAPIs := r.Group("/auth")
	rgAuthAPIs.GET("/:provider/callback", authservice.CallbackAuth)
	rgAuthAPIs.GET("/logout/:provider", authservice.Logout)
	rgAuthAPIs.GET("/:provider", authservice.CompleteUserAuth)
	rgAuthAPIs.GET("/test", func(c *gin.Context) {
		authservice.ReqAuth(c.Writer, &authservice.ProviderIndex{Providers: authservice.ProvidersKeyArray, ProvidersMap: authservice.ProvidersStringMap})
	})
}
