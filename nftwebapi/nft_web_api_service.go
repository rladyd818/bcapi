package nftwebapi

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"net/http"
	//ethsdkservice "bcapi/lib/ethereumsdk/ethservice"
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

	//rpcClient, err := rpc.DialContext(c, "http://3.37.125.54:8545")
	//if err != nil {
	//	utility.PrintLog(bcncommon.SystemLogInfo, "getBalance", err)
	//}
	//ethClient := ethclient.NewClient(rpcClient)
	//defer ethClient.Close()

	//client, err := ethclient.Dial("http://3.37.125.54:8545")
	////client, err := ethclient.Dial("http://116.126.85.25:8545")
	//if err != nil {
	//	utility.PrintLog(bcncommon.SystemLogInfo, "getBalance", err)
	//}
	//defer client.Close()

	//utility.PrintLog(bcncommon.SystemLogInfo, "getBalance->client", err)
	//utility.PrintLog(bcncommon.SystemLogInfo, "getBalance->err", err)
	//
	//account := common.HexToAddress("0x71c7656ec7ab88b098defb751b7401b5f6d8976f")
	//balance, err := client.BalanceAt(context.Background(), account, nil)
	//if err != nil {
	//	utility.PrintLog(bcncommon.SystemLogInfo, "getBalance", err)
	//}
	//fmt.Println(balance) // 25893180161173005034

	//utility.PrintLog(bcncommon.SystemLogInfo, "ethsdkservice.EthBalanceTest()", ethsdkservice.EthBalanceTest())

	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
	})
}
