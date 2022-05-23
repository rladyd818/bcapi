package nftwebapi

import (
	klaytn_model "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"context"
	"math/big"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/gochain/v3/rpc"
	"github.com/gochain/web3"
)

var (
	PASSWORD = "5uper53cr3t"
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

func CreateAccount(c *gin.Context) {
	var createAccountForm klaytn_model.CreateAccountForm
	if err := c.BindJSON(&createAccountForm); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result":  "cannot bind json",
			"account": "",
		})
		return
	}
	ret, ok := klaytnsdkservice.CreateAccount(PASSWORD, createAccountForm.Nickname)
	if !ok {
		c.JSON(http.StatusOK, gin.H{
			"result":  ret,
			"account": "",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result":  "ok",
		"account": ret,
	})
}

func DeployContract(c *gin.Context) {
	var emptyTx interface{}
	var reqDeployData klaytn_model.DeployContractForm
	if err := c.BindJSON(&reqDeployData); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result":      "cannot bind json",
			"transaction": emptyTx,
		})
		return
	}

	clients := c.MustGet("client").([]web3.Client)
	client := clients[0]

	tx, errMsg := klaytnsdkservice.DeployContract(reqDeployData, client)
	if errMsg != "" {
		c.JSON(http.StatusOK, gin.H{
			"result":      errMsg,
			"transaction": emptyTx,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result":      "ok",
		"transaction": tx,
	})
}

// GetPrice Price컨트랙트의 getPrice함수 호출
func GetPrice(c *gin.Context) {
	var emptyRet int64
	var reqDeployData klaytn_model.CallFuncForm
	if err := c.BindJSON(&reqDeployData); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result": "cannot bind json",
			"data":   emptyRet,
		})
		return
	}

	clients := c.MustGet("client").([]web3.Client)
	client := clients[0]

	ret, errMsg := klaytnsdkservice.GetPrice(reqDeployData, client)
	if errMsg != "" {
		c.JSON(http.StatusOK, gin.H{
			"result": errMsg,
			"data":   emptyRet,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": "ok",
		"data":   ret,
	})
}

// SetPrice Price컨트랙트의 setPrice함수 호출
func SetPrice(c *gin.Context) {
	var emptyTx interface{}
	var reqDeployData klaytn_model.CallFuncForm
	if err := c.BindJSON(&reqDeployData); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result":      "cannot bind json",
			"transaction": emptyTx,
		})
		return
	}

	clients := c.MustGet("client").([]web3.Client)
	client := clients[0]

	tx, errMsg := klaytnsdkservice.SetPrice(reqDeployData, client)
	if errMsg != "" {
		c.JSON(http.StatusOK, gin.H{
			"result":      errMsg,
			"transaction": emptyTx,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result":      "ok",
		"transaction": tx,
	})
}

// Mint Price컨트랙트의 mint함수 호출(erc721)
func Mint(c *gin.Context) {
	var emptyTx interface{}
	var mintForm klaytn_model.MintForm
	if err := c.BindJSON(&mintForm); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result":      "cannot bind json",
			"transaction": emptyTx,
		})
		return
	}

	clients := c.MustGet("client").([]web3.Client)
	client := clients[0]

	tx, errMsg := klaytnsdkservice.Mint(mintForm, client)
	if errMsg != "" {
		c.JSON(http.StatusOK, gin.H{
			"result":      errMsg,
			"transaction": emptyTx,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result":      "ok",
		"transaction": tx,
	})
}

// BalanceOf Price컨트랙트의 balanceOf함수 호출(erc721)
func BalanceOf(c *gin.Context) {
	var emptyRet int64
	var balanceOfForm klaytn_model.BalanceOfForm
	if err := c.BindJSON(&balanceOfForm); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result": "cannot bind json",
			"data":   emptyRet,
		})
		return
	}

	clients := c.MustGet("client").([]web3.Client)
	client := clients[0]

	ret, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, client)
	if errMsg != "" {
		c.JSON(http.StatusOK, gin.H{
			"result": errMsg,
			"data":   ret,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": "ok",
		"price":  ret,
	})
}

// OwnerOf Price컨트랙트의 ownerOf함수 호출(erc721)
func OwnerOf(c *gin.Context) {
	var emptyRet string
	var ownerOfForm klaytn_model.OwnerOfForm
	if err := c.BindJSON(&ownerOfForm); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result": "cannot bind json",
			"data":   emptyRet,
		})
		return
	}

	clients := c.MustGet("client").([]web3.Client)
	client := clients[0]

	ret, errMsg := klaytnsdkservice.OwnerOf(ownerOfForm, client)
	if errMsg != "" {
		c.JSON(http.StatusOK, gin.H{
			"result": errMsg,
			"data":   ret,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": "ok",
		"data":   ret,
	})
}

// GetTxByHash klaytn 노드에 eth_getTransactionByHash메서드 요청
func GetTxByHash(c *gin.Context) {
	var emptyTx interface{}
	var reqTxForm klaytn_model.ReqTxForm
	if err := c.BindJSON(&reqTxForm); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result":      "cannot bind json",
			"transaction": emptyTx,
		})
		return
	}

	clients := c.MustGet("client").([]web3.Client)
	client := clients[0]

	blockHash := common.HexToHash(reqTxForm.Hash)
	tx, err := client.GetTransactionByHash(context.Background(), blockHash)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result":      "eth_call error",
			"transaction": emptyTx,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result":      "ok",
		"transaction": tx,
	})
}

// GetAccounts klaytn 노드에 eth_accounts메서드 요청
func GetAccounts(c *gin.Context) {
	var emptyRet []string

	// 기존 web3.Dial로 반환받은 client는 rpc에 직접적인 접근이 불가능하여 다음과같이 처리함
	rClient, err := rpc.Dial("https://api.baobab.klaytn.net:8651")
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result": "cannot bind json",
			"data":   emptyRet,
		})
		return
	}

	var accounts []string
	callError := rClient.CallContext(context.Background(), &accounts, "eth_accounts")
	if callError != nil {
		c.JSON(http.StatusOK, gin.H{
			"result": "eth_call error",
			"data":   emptyRet,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": "ok",
		"data":   accounts,
	})
}

// GetBalance klaytn 노드에 eth_getBalance메서드 요청
func GetBalance(c *gin.Context) {
	var emptyRet string
	var reqGetBalance klaytn_model.ReqGetBalance
	if err := c.BindJSON(&reqGetBalance); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result": "cannot bind json",
			"data":   emptyRet,
		})
		return
	}

	clients := c.MustGet("client").([]web3.Client)
	client := clients[0]

	balance, err := client.GetBalance(context.Background(), reqGetBalance.Account, nil)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result": "eth_call error",
			"data":   emptyRet,
		})
		return
	}

	wei := new(big.Int)
	wei.SetString(balance.String(), 10)
	ret := klaytnsdkutility.ToDecimal(wei, 18).String()

	c.JSON(http.StatusOK, gin.H{
		"result": "ok",
		"data":   ret,
	})
}

// // keyMake :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func keyMake(c *gin.Context) {
// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthCreKeyStore(ethClientList[1])
// 	utility.PrintLog(bcncommon.SystemLogDebug, "keyMake->rtnValue", rtnValue)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "keyMake->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "keyMake->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "keyMake->errMsg", errMsg)

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }

// // getBalance :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func getBalance(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var balanceInqReq bmlethnft.BalanceInqReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&balanceInqReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthBalance(ethClientList[1], balanceInqReq.Addr)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "getBalance->rtnValue", rtnValue)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "getBalance->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "getBalance->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "getBalance->errMsg", errMsg)

// 	// 반환 json 생성
// 	type valueInfoType struct {
// 		RtnValue string `json:"balance"`
// 	}

// 	valueInfoData := valueInfoType{
// 		RtnValue: rtnValue,
// 	}

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 			bcncommon.CommonResultD:   valueInfoData,
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }

// // ethTransferring :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func ethTransferring(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var coinTrmsReq bmlethnft.CoinTrmsReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&coinTrmsReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	txHash, resultFlag, errCd, errMsg := ethsdkservice.EthCoinSend(ethClientList[1], coinTrmsReq.KyDv, coinTrmsReq.Prvkey, coinTrmsReq.TrmsAddr, coinTrmsReq.RecvAddr, coinTrmsReq.TrmsCoin, coinTrmsReq.GasPrice, coinTrmsReq.Gas)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "ethTransferring->txHash", txHash)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "ethTransferring->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "ethTransferring->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "ethTransferring->errMsg", errMsg)

// 	// 반환 json 생성
// 	type valueInfoType struct {
// 		TrsnHash string `json:"transaction_hsh"`
// 	}

// 	valueInfoData := valueInfoType{
// 		TrsnHash: txHash.String(),
// 	}

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 			bcncommon.CommonResultD:   valueInfoData,
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}

// }

// // smctrtdistbtn :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func smctrtdistbtn2(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var smctrtDeployReq bmlethnft.SmctrtDeployReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&smctrtDeployReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	addrHex, trsnHash, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPriceDeploy(ethClientList[1], smctrtDeployReq.Addr)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->addrHex", addrHex)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->trsnHash", trsnHash)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errMsg", errMsg)

// 	// 반환 json 생성
// 	type valueInfoType struct {
// 		AddrHex  string `json:"address_hex"`
// 		TrsnHash string `json:"transaction_hex"`
// 	}

// 	valueInfoData := valueInfoType{
// 		AddrHex:  addrHex,
// 		TrsnHash: trsnHash,
// 	}

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 			bcncommon.CommonResultD:   valueInfoData,
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }

// // smctrtdistbtn :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func smctrtdistbtn(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var smctrtDeployReq bmlethnft.SmctrtDeployReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&smctrtDeployReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	addrHex, trsnHash, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPriceDeploy(ethClientList[1], smctrtDeployReq.Addr)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->addrHex", addrHex)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->trsnHash", trsnHash)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errMsg", errMsg)

// 	// 반환 json 생성
// 	type valueInfoType struct {
// 		AddrHex  string `json:"address_hex"`
// 		TrsnHash string `json:"transaction_hex"`
// 	}

// 	valueInfoData := valueInfoType{
// 		AddrHex:  addrHex,
// 		TrsnHash: trsnHash,
// 	}

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 			bcncommon.CommonResultD:   valueInfoData,
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }

// // smctrtload2 :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func smctrtload2(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var smctrtLoadReq bmlethnft.SmctrtLoadReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&smctrtLoadReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtTest1155Load(ethClientList[1], smctrtLoadReq.Addr)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtload->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtload->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtload->errMsg", errMsg)

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }

// // smctrtload :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func smctrtload(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var smctrtLoadReq bmlethnft.SmctrtLoadReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&smctrtLoadReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPriceLoad(ethClientList[1], smctrtLoadReq.Addr)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtload->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtload->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtload->errMsg", errMsg)

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }

// // smctrtquery :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func smctrtquery2(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var smctrtPriceInqReq bmlethnft.SmctrtPriceInqReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&smctrtPriceInqReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtTest1155Inq(ethClientList[1], smctrtPriceInqReq.KyDv, smctrtPriceInqReq.SmctrtAddr, smctrtPriceInqReq.Addr, smctrtPriceInqReq.Prvkey)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->rtnValue", rtnValue)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errMsg", errMsg)

// 	// 반환 json 생성
// 	type valueInfoType struct {
// 		RtnValue string `json:"price"`
// 	}

// 	valueInfoData := valueInfoType{
// 		RtnValue: rtnValue,
// 	}

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 			bcncommon.CommonResultD:   valueInfoData,
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }

// // smctrtquery :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func smctrtquery(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var smctrtPriceInqReq bmlethnft.SmctrtPriceInqReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&smctrtPriceInqReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPriceInq(ethClientList[1], smctrtPriceInqReq.KyDv, smctrtPriceInqReq.SmctrtAddr, smctrtPriceInqReq.Addr, smctrtPriceInqReq.Prvkey)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->rtnValue", rtnValue)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errMsg", errMsg)

// 	// 반환 json 생성
// 	type valueInfoType struct {
// 		RtnValue string `json:"price"`
// 	}

// 	valueInfoData := valueInfoType{
// 		RtnValue: rtnValue,
// 	}

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 			bcncommon.CommonResultD:   valueInfoData,
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }

// // smctrttx :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func smctrttx(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var smctrtPriceSaveReq bmlethnft.SmctrtPriceSaveReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&smctrtPriceSaveReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtPriceSave(ethClientList[1], smctrtPriceSaveReq.KyDv, smctrtPriceSaveReq.SmctrtAddr, smctrtPriceSaveReq.Addr, smctrtPriceSaveReq.Prvkey, smctrtPriceSaveReq.Price)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->rtnValue", rtnValue)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errMsg", errMsg)

// 	// 반환 json 생성
// 	type valueInfoType struct {
// 		RtnValue string `json:"transaction"`
// 	}

// 	valueInfoData := valueInfoType{
// 		RtnValue: rtnValue,
// 	}

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 			bcncommon.CommonResultD:   valueInfoData,
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }

// // smctrttx :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func smctrttx2(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var smctrtPriceSaveReq bmlethnft.SmctrtPriceSaveReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&smctrtPriceSaveReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtMint(ethClientList[1], smctrtPriceSaveReq.KyDv, smctrtPriceSaveReq.SmctrtAddr, smctrtPriceSaveReq.Addr, smctrtPriceSaveReq.Prvkey, smctrtPriceSaveReq.Price)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->rtnValue", rtnValue)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errMsg", errMsg)

// 	// 반환 json 생성
// 	type valueInfoType struct {
// 		RtnValue string `json:"transaction"`
// 	}

// 	valueInfoData := valueInfoType{
// 		RtnValue: rtnValue,
// 	}

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 			bcncommon.CommonResultD:   valueInfoData,
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }

// // smctrttx :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param
// // @Success 200 {object}
// // @Failure 400 {string}
// // @Router
// func balanceOf(c *gin.Context) {

// 	ethClientList := c.MustGet("ethsdk").([]*ethclient.Client)

// 	var smctrtPriceSaveReq bmlethnft.SmctrtPriceSaveReq // 요청정보

// 	// json 요청정보 바인딩
// 	if err := c.BindJSON(&smctrtPriceSaveReq); err != nil {
// 		// 회신
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	rtnValue, resultFlag, errCd, errMsg := ethsdkservice.EthSmctrtBalanceOf(ethClientList[1], smctrtPriceSaveReq.KyDv, smctrtPriceSaveReq.SmctrtAddr, smctrtPriceSaveReq.Addr, smctrtPriceSaveReq.Prvkey, smctrtPriceSaveReq.Price)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->rtnValue", rtnValue)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->resultFlag", resultFlag)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errCd", errCd)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "smctrtdistbtn->errMsg", errMsg)

// 	// 반환 json 생성
// 	type valueInfoType struct {
// 		RtnValue string `json:"transaction"`
// 	}

// 	valueInfoData := valueInfoType{
// 		RtnValue: rtnValue,
// 	}

// 	// 정상 처리 및 오류 정보 회신
// 	if resultFlag {
// 		// 정상 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 			bcncommon.CommonResultD:   valueInfoData,
// 		})
// 		return
// 	} else {
// 		// 오류 회신
// 		c.JSON(http.StatusOK, gin.H{
// 			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 		})
// 		return
// 	}
// }
