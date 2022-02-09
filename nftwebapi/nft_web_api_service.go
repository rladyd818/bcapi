package nftwebapi

import (
	bcncommon "bcapi/com/bizconst/common"
	ethsdkservice "bcapi/lib/ethereumsdk/ethservice"
	"bcapi/lib/utility"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gin-gonic/gin"
	"net/http"
)

// 패키지 로드시 초기화
func init() {

}

// LogListInq : IoT 로그 목록 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func getBalance(c *gin.Context) {

	ethclient := c.MustGet("ethsdk").(*ethclient.Client)

	utility.PrintLog(bcncommon.SystemLogInfo, "ethsdkservice.EthBalanceTest()", ethsdkservice.EthBalanceTest(ethclient))

	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
	})
}
