package mafiaapi

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	"github.com/gin-gonic/gin"
	"strings"
)

// 패키지 로드시 초기화
func init() {

}

// ApplyRoutes applies router to gin Router
func ApplyRoutes(r *gin.Engine) {

	// @BasePath /mafiaa
	arMafiaAppAPI := r.Group("/mafiaa")
	{
		MafiaAppAPIApplyRoutes(arMafiaAppAPI)

		// 회원인증 관련 디버깅용 코드
		if strings.Compare(app.GetConfig().SystemMode, bcncommon.SystemModeDev) == 0 ||
			strings.Compare(app.GetConfig().SystemMode, bcncommon.SystemModeLocal) == 0 {
			MafiaAppAPIApplyRoutesTmp(arMafiaAppAPI)
		}

	}

	// @Public BasePath /mafiaapub
	arMafiaAppPublicAPI := r.Group("/mafiaapub")
	{
		MafiaAppPublicAPIApplyRoutes(arMafiaAppPublicAPI)
	}

}
