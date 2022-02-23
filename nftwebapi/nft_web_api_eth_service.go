package nftwebapi

import (
	bcncommon "bcapi/com/bizconst/common"
	ethsdkservice "bcapi/lib/ethereumsdk/ethsdkservice"
	"bcapi/lib/utility"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gin-gonic/gin"
	"net/http"
)

// 패키지 로드시 초기화
func init() {

}

// keyMake :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func keyMake(c *gin.Context) {

	utility.PrintLog(bcncommon.SystemLogDebug, "ethsdkservice.EthBalanceTest()", ethsdkservice.CreateKeyStore("D:\\work_script\\eth_install\\keystore", "5uper53cr3t"))

	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
	})
}

// getBalance :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func getBalance(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	utility.PrintLog(bcncommon.SystemLogDebug, "ethsdkservice.EthBalanceTest()", ethsdkservice.EthBalanceTest(ethClientList[1]))

	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
	})
}

// ethTransferring :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func ethTransferring(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	utility.PrintLog(bcncommon.SystemLogDebug, "ethsdkservice.EthTransferringTest()", ethsdkservice.EthTransferringTest(ethClientList[1]))

	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
	})
}

// smctrtdistbtn :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func smctrtdistbtn(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	utility.PrintLog(bcncommon.SystemLogDebug, "ethsdkservice.EthSmartcontractDeployTest()", ethsdkservice.EthSmartcontractDeployTest(ethClientList[1]))

	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
	})
}

// smctrtload :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func smctrtload(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	utility.PrintLog(bcncommon.SystemLogDebug, "ethsdkservice.EthSmartcontractLoadTest()", ethsdkservice.EthSmartcontractLoadTest(ethClientList[1]))

	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
	})
}

// smctrtquery :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func smctrtquery(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	utility.PrintLog(bcncommon.SystemLogDebug, "ethsdkservice.EthSmartcontractLoadTest()", ethsdkservice.EthSmartcontractQueryTest(ethClientList[1]))

	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
	})
}

// smctrttx :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func smctrttx(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	utility.PrintLog(bcncommon.SystemLogDebug, "ethsdkservice.EthSmartcontractLoadTest()", ethsdkservice.EthSmartcontractWriteTest(ethClientList[1]))

	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
	})
}
