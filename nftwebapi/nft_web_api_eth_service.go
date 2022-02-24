package nftwebapi

import (
	bcncommon "bcapi/com/bizconst/common"
	ethsdkservice "bcapi/lib/ethereumsdk/ethsdkservice"
	"bcapi/lib/utility"
	"net/http"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gin-gonic/gin"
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

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthCreKeyStore()
	utility.PrintLog(bcncommon.SystemLogDebug, "keyMake->rtnValue", rtnValue)
	utility.PrintLog(bcncommon.SystemLogDebug, "keyMake->resultFlag", resultFlag)
	utility.PrintLog(bcncommon.SystemLogDebug, "keyMake->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "keyMake->errMsg", errMsg)

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}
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

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthBalance(ethClientList[1], "0xcfcfd738fee9fc42c4231d232bdf3ddf89b97bb9")
	utility.PrintLog(bcncommon.SystemLogDebug, "getBalance->rtnValue", rtnValue)
	utility.PrintLog(bcncommon.SystemLogDebug, "getBalance->resultFlag", resultFlag)
	utility.PrintLog(bcncommon.SystemLogDebug, "getBalance->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "getBalance->errMsg", errMsg)

	// 반환 json 생성
	type valueInfoType struct {
		RtnValue string `json:"balance"`
	}

	valueInfoData := valueInfoType{
		RtnValue: rtnValue,
	}

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			bcncommon.CommonResultD:   valueInfoData,
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}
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

	txHash, resultFlag, errCd, errMsg := ethsdkservice.EthCoinSend(ethClientList[1], "BC00200001", "", "0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9", "0x19149895039895942657491bf6593400ee3e1e7c", 10, 0, 21000)
	utility.PrintLog(bcncommon.SystemLogDebug, "ethTransferring->txHash", txHash)
	utility.PrintLog(bcncommon.SystemLogDebug, "ethTransferring->resultFlag", resultFlag)
	utility.PrintLog(bcncommon.SystemLogDebug, "ethTransferring->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "ethTransferring->errMsg", errMsg)

	// 반환 json 생성
	type valueInfoType struct {
		TrsnHash string `json:"transaction_hsh"`
	}

	valueInfoData := valueInfoType{
		TrsnHash: txHash.String(),
	}

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			bcncommon.CommonResultD:   valueInfoData,
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}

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

	addrHex, trsnHash, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPrcDeploy(ethClientList[1], "0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9")
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->addrHex", addrHex)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->trsnHash", trsnHash)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->resultFlag", resultFlag)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errMsg", errMsg)

	// 반환 json 생성
	type valueInfoType struct {
		AddrHex  string `json:"address_hex"`
		TrsnHash string `json:"transaction_hex"`
	}

	valueInfoData := valueInfoType{
		AddrHex:  addrHex,
		TrsnHash: trsnHash,
	}

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			bcncommon.CommonResultD:   valueInfoData,
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}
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

	resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPrcLoad(ethClientList[1], "0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9")
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtload->resultFlag", resultFlag)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtload->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtload->errMsg", errMsg)

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}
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

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPrcInq(ethClientList[1], "BC00200001", "0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9", "")
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->rtnValue", rtnValue)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->resultFlag", resultFlag)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errMsg", errMsg)

	// 반환 json 생성
	type valueInfoType struct {
		RtnValue string `json:"price"`
	}

	valueInfoData := valueInfoType{
		RtnValue: rtnValue,
	}

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			bcncommon.CommonResultD:   valueInfoData,
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}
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

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPrcSave(ethClientList[1], "BC00200001", "0x964e3bafa74f1be98d4e3d5d7e6341a42503e9d9", "", 700)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->rtnValue", rtnValue)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->resultFlag", resultFlag)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errMsg", errMsg)

	// 반환 json 생성
	type valueInfoType struct {
		RtnValue string `json:"transaction"`
	}

	valueInfoData := valueInfoType{
		RtnValue: rtnValue,
	}

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			bcncommon.CommonResultD:   valueInfoData,
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}
}
