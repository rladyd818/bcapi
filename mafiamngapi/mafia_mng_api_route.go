package mafiamngapi

import (
	bcncommon "bcapi/com/bizconst/common"
	"github.com/gin-gonic/gin"
	"strings"
)

// 패키지 로드시 초기화
func init() {

}

// ApplyRoutes applies router to gin Router
func ApplyRoutes(r *gin.Engine) {

	arMafiaMngAPI := r.Group("/mafiama")
	{
		MafiaMngAPIApplyRoutes(arMafiaMngAPI)

		//// 인증 관련 디버깅용 코드
		if strings.Compare(useConfig.SystemMode, bcncommon.SystemModeReal) != 0 {
			MafiaMngAPIApplyRoutesTmp(arMafiaMngAPI)
		}
	}

}
