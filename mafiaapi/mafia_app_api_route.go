package mafiaapi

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

	arMafiaAppAPI := r.Group("/mafiaa")
	{
		MafiaAppAPIApplyRoutes(arMafiaAppAPI)

		// 운영에서 제외
		if strings.Compare(useConfig.SystemMode, bcncommon.SystemModeReal) != 0 {
			MafiaAppAPIApplyRoutesTmp(arMafiaAppAPI) // 인증코드 받아오는 API로써 소셜 인증 개발 완료 후 삭제할 코드
		}

	}

}
