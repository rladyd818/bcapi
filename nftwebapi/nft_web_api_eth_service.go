package nftwebapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlethnft "bcapi/lib/ethereumsdk/bizmodels/nft"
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
	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthCreKeyStore(ethClientList[1])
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

	var balanceInqReq bmlethnft.BalanceInqReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&balanceInqReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthBalance(ethClientList[1], balanceInqReq.Addr)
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

	var coinTrmsReq bmlethnft.CoinTrmsReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&coinTrmsReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	txHash, resultFlag, errCd, errMsg := ethsdkservice.EthCoinSend(ethClientList[1], coinTrmsReq.KyDv, coinTrmsReq.Prvkey, coinTrmsReq.TrmsAddr, coinTrmsReq.RecvAddr, coinTrmsReq.TrmsCoin, coinTrmsReq.GasPrice, coinTrmsReq.Gas)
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
func smctrtdistbtn2(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	var smctrtDeployReq bmlethnft.SmctrtDeployReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&smctrtDeployReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	addrHex, trsnHash, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPriceDeploy(ethClientList[1], smctrtDeployReq.Addr)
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

	var smctrtDeployReq bmlethnft.SmctrtDeployReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&smctrtDeployReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	addrHex, trsnHash, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPriceDeploy(ethClientList[1], smctrtDeployReq.Addr)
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

// smctrtload2 :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func smctrtload2(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	var smctrtLoadReq bmlethnft.SmctrtLoadReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&smctrtLoadReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtTest1155Load(ethClientList[1], smctrtLoadReq.Addr)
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

	var smctrtLoadReq bmlethnft.SmctrtLoadReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&smctrtLoadReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPriceLoad(ethClientList[1], smctrtLoadReq.Addr)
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
func smctrtquery2(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	var smctrtPriceInqReq bmlethnft.SmctrtPriceInqReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&smctrtPriceInqReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtTest1155Inq(ethClientList[1], smctrtPriceInqReq.KyDv, smctrtPriceInqReq.SmctrtAddr, smctrtPriceInqReq.Addr, smctrtPriceInqReq.Prvkey)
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

	var smctrtPriceInqReq bmlethnft.SmctrtPriceInqReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&smctrtPriceInqReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPriceInq(ethClientList[1], smctrtPriceInqReq.KyDv, smctrtPriceInqReq.SmctrtAddr, smctrtPriceInqReq.Addr, smctrtPriceInqReq.Prvkey)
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

	var smctrtPriceSaveReq bmlethnft.SmctrtPriceSaveReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&smctrtPriceSaveReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPriceSave(ethClientList[1], smctrtPriceSaveReq.KyDv, smctrtPriceSaveReq.SmctrtAddr, smctrtPriceSaveReq.Addr, smctrtPriceSaveReq.Prvkey, smctrtPriceSaveReq.Price)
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

// smctrttx :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func smctrttx2(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	var smctrtPriceSaveReq bmlethnft.SmctrtPriceSaveReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&smctrtPriceSaveReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtMint(ethClientList[1], smctrtPriceSaveReq.KyDv, smctrtPriceSaveReq.SmctrtAddr, smctrtPriceSaveReq.Addr, smctrtPriceSaveReq.Prvkey, smctrtPriceSaveReq.Price)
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

// smctrttx :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func balanceOf(c *gin.Context) {

	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

	var smctrtPriceSaveReq bmlethnft.SmctrtPriceSaveReq // 요청정보

	// json 요청정보 바인딩
	if err := c.BindJSON(&smctrtPriceSaveReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtBalanceOf(ethClientList[1], smctrtPriceSaveReq.KyDv, smctrtPriceSaveReq.SmctrtAddr, smctrtPriceSaveReq.Addr, smctrtPriceSaveReq.Prvkey, smctrtPriceSaveReq.Price)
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
