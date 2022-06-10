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
	}

	NFTWebAPI := r.Group("nftwebapi")
	{
		NFTWebAPIApplyRoutes(NFTWebAPI)
	}
}
