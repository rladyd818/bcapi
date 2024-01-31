package mafiaapi

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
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
		if strings.Compare(bmlcommon.GetConfig().SystemMode, bcncommon.SystemModeDev) == 0 ||
			strings.Compare(bmlcommon.GetConfig().SystemMode, bcncommon.SystemModeLocal) == 0 {
			MafiaAppAPIApplyRoutesTmp(arMafiaAppAPI)
		}

	}

}
