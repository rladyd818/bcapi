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
		c.AbortWithStatus(400)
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
		c.AbortWithStatus(400)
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
		c.AbortWithStatus(400)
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
		c.AbortWithStatus(400)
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
		c.AbortWithStatus(400)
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
	var balanceOfForm klaytn_model.BalanceOfForm
	if err := c.BindJSON(&balanceOfForm); err != nil {
		c.AbortWithStatus(400)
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
	var ownerOfForm klaytn_model.OwnerOfForm
	if err := c.BindJSON(&ownerOfForm); err != nil {
		c.AbortWithStatus(400)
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
		c.AbortWithStatus(400)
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
		c.AbortWithStatus(400)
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
