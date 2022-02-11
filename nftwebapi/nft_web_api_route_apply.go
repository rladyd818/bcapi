package nftwebapi

import (
	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// NwfAPIApplyRoutes : applies router to the gin Engine
func NwfAPIApplyRoutes(r *gin.RouterGroup) {

	//hyperledger fabric package test
	rgNFTWeb := r.Group("v1")
	{
		rgNFTWeb.POST("/getbalance", getBalance)           //
		rgNFTWeb.POST("/ethtransferring", ethTransferring) //
	}
}
