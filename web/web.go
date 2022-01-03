package web

import (
	webapp "bcapi/web/webapp"

	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// ApplyRoutes applies router to gin Router
func ApplyRoutes(r *gin.Engine) {
	gpWebMain := r.Group("/")
	{
		gpWebMain.GET("/", webapp.WebMain)
		//webApp.WebApplyRoutes(gpWebMain)
	}
}
