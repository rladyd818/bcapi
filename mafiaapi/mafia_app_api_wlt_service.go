package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"net/http"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gin-gonic/gin"
	"github.com/gochain/web3"
	"gorm.io/gorm"
)

func init() {
}

// function name :
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func wltfunctionname(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.DummyFunction()

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// function name : KlytWltCreReq
// @Summary : Klaytn 지갑 생성
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func KlytWltCreReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiawlt.KlytWltCre)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiaservice.KlytWltCreReqInfo(db, reqInfo.D.(*bmlmafiawlt.KlytWltCre), mmbInfo)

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// function name : MmbWltListInqReq
// @Summary : 회원 지갑 목록 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiawlt.MmbWltListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		client := c.MustGet("client").(web3.Client)

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiaservice.MmbWltListInqReqInfo(db, reqInfo.D.(*bmlmafiawlt.MmbWltListInq), mmbInfo, client)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// function name : MmbWltDptwdlListInqReq
// @Summary : 회원 지갑 입출금 목록 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltDptwdlListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiawlt.MmbWltDptwdlListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiaservice.MmbWltDptwdlListInqReqInfo(db, mmbInfo, reqInfo.D.(*bmlmafiawlt.MmbWltDptwdlListInq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// function name : WltWdrwReq
// @Summary : 지갑 출금 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func WltWdrwReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiawlt.WltWdrwReq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		client := c.MustGet("client").(web3.Client)
		ethsdk := c.MustGet("ethsdk").(*ethclient.Client)
		polygon := c.MustGet("polygon").(web3.Client)

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		wdrwReqInfo, ok := reqInfo.D.(*bmlmafiawlt.WltWdrwReq)
		if !ok {
			c.AbortWithStatus(400)
			return
		}

		var (
			resultFlag    bool
			errCd, errMsg string
			ret           bmlmafiawlt.WltWdrwReqReply
		)

		switch wdrwReqInfo.CoinTknCd {
		case bcnmafiacommon.CoinTknEth:
			resultFlag, errCd, errMsg, ret = bizmafiaservice.EthWdrw(db, wdrwReqInfo, mmbInfo, ethsdk)

		case bcnmafiacommon.CoinTknKlay:
			resultFlag, errCd, errMsg, ret = bizmafiaservice.KlayWdrw(db, wdrwReqInfo, mmbInfo, client)

		case bcnmafiacommon.CoinTknKlayMafi:
			resultFlag, errCd, errMsg, ret = bizmafiaservice.KlayMafiWdrw(db, wdrwReqInfo, mmbInfo, client)

		case bcnmafiacommon.CoinTknEthReap:
			resultFlag, errCd, errMsg, ret = bizmafiaservice.EthReapWdrw(db, wdrwReqInfo, mmbInfo, ethsdk)

		case bcnmafiacommon.CoinTknMatic:
			resultFlag, errCd, errMsg, ret = bizmafiaservice.PolygonWdrw(db, wdrwReqInfo, mmbInfo, polygon)

		}

		// resultFlag, errCd, errMsg, ret := bizmafiaservice.KlytWltWdrwReqJob(db, reqInfo.D.(*bmlmafiawlt.KlytWltWdrwReq), mmbInfo, client, ethsdk)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
