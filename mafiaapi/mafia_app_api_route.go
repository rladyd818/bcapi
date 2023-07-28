package mafiaapi

import (
	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// ApplyRoutes applies router to gin Router
func ApplyRoutes(r *gin.Engine) {

	// @title Bcapi
	// @version 1.0
	// @description This is a Mafia server.
	// @termsOfService http://swagger.io/terms/

	// @contact.name API Support
	// @contact.url http://www.swagger.io/support
	// @contact.email support@swagger.io

	// @license.name Apache 2.0
	// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

	// @host petstore.swagger.io
	// @BasePath /mafiaa
	arMafiaAppAPI := r.Group("/mafiaa")
	{
		MafiaAppAPIApplyRoutes(arMafiaAppAPI)

		//// 회원인증 관련 디버깅용 코드
		//if strings.Compare(useConfig.SystemMode, bcncommon.SystemModeReal) != 0 {
		//	MafiaAppAPIApplyRoutesTmp(arMafiaAppAPI)
		//}

	}

}
