package nftwebapi

import (
	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// ApplyRoutes applies router to gin Router
func ApplyRoutes(r *gin.Engine) {

	arNFTWebAPI := r.Group("/nftwebapi")
	{
		NftEthAPIApplyRoutes(arNFTWebAPI)
		NftWebAPIApplyRoutes(arNFTWebAPI)
	}

	authServiceAPI := r.Group("/auth")
	{
		OAuth2APIApplyRoutes(authServiceAPI)

	}
}
