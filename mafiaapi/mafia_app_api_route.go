package mafiaapi

import (
	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// ApplyRoutes applies router to gin Router
func ApplyRoutes(r *gin.Engine) {

	arMafiaAppAPI := r.Group("/mafiaa")
	{
		MafiaAppAPIApplyRoutes(arMafiaAppAPI)
		MafiaAppAPIApplyRoutesTmp(arMafiaAppAPI) // 인증코드 받아오는 API로써 소셜 인증 개발 완료 후 삭제할 코드
	}

	NFTWebAPI := r.Group("nftwebapi")
	{
		NFTWebAPIApplyRoutes(NFTWebAPI)
	}
}
