package mafiaapi

import (
	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// ApplyRoutes applies router to gin Router
func ApplyRoutes(r *gin.Engine) {

	arNFTWebAPI := r.Group("/mafiaa")
	{
		MafiaAppAPIApplyRoutes(arNFTWebAPI)
	}

	NFTWebAPI := r.Group("nftwebapi")
	{
		NFTWebAPIApplyRoutes(NFTWebAPI)
	}
}
