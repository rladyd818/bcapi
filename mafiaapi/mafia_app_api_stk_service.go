package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiastk "bcapi/com/bizmodels/mafia/stk"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"net/http"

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
func stkfunctionname(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "errMsg", errMsg)

	// 세션토큰 체크
	if !tokenCheck {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}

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

// function name : KlytStkReq
// @Summary : klaytn 스테이킹 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func KlytStkReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.KlytStkReq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		client := c.MustGet("client").(web3.Client)

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiaservice.KlytStkReqJob(db, reqInfo.D.(*bmlmafiastk.KlytStkReq), mmbInfo, client)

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

// function name : KlytStkRlsReq
// @Summary : klaytn 스테이킹 해제
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func KlytStkRlsReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.KlytStkRls)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		client := c.MustGet("client").(web3.Client)

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiaservice.KlytStkRlsReqInfo(db, reqInfo.D.(*bmlmafiastk.KlytStkRls), mmbInfo, client)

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

// function name : StkMainInfoInqReq
// @Summary : 스테이킹 메인 정보 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func StkMainInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	client := c.MustGet("client").(web3.Client)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.StkMainInfoInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiaservice.StkMainInfoInqReqInfo(db, reqInfo.D.(*bmlmafiastk.StkMainInfoInq), mmbInfo, client)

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
	case bcncommon.V110:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.StkMainInfoInq_v2)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiaservice.StkMainInfoInqReqInfo_v2(db, reqInfo.D.(*bmlmafiastk.StkMainInfoInq_v2), mmbInfo, client)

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

// function name : StkNftListInq
// @Summary : 스테이킹 NFT 목록 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func StkNftListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.StkNftListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiaservice.StkNftListInqReqInfo(db, reqInfo.D.(*bmlmafiastk.StkNftListInq), mmbInfo)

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

// function name : StkHistListInqReq
// @Summary : 스테이킹 이력 목록 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func StkHistListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.StkHistListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiaservice.StkHistListInqReqInfo(db, reqInfo.D.(*bmlmafiastk.StkHistListInq), mmbInfo)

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
	case bcncommon.V110:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.StkHistListInq_v2)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiaservice.StkHistListInqReqInfo_v2(db, reqInfo.D.(*bmlmafiastk.StkHistListInq_v2), mmbInfo)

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

// function name : StkRwrdWitdrInfoInqReq
// @Summary : 스테이킹 보상 인출 정보 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func StkRwrdWitdrInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.StkRwrdWitdrInfoReq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiaservice.StkRwrdWitdrInfoInq(db, reqInfo.D.(*bmlmafiastk.StkRwrdWitdrInfoReq), mmbInfo)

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

// function name : StkRwrdWitdrReq
// @Summary : 스테이킹 보상 인출 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func StkRwrdWitdrReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.StkRwrdWitdrReqInfo)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiaservice.StkRwrdWitdr(db, reqInfo.D.(*bmlmafiastk.StkRwrdWitdrReqInfo), mmbInfo)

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

// function name : StkRwrdWitdrPtclInqReq
// @Summary : 스테이킹 보상 인출 내역 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func StkRwrdWitdrPtclInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.StkRwrdWitdrPtclReq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiaservice.StkRwrdWitdrPtclInq(db, reqInfo.D.(*bmlmafiastk.StkRwrdWitdrPtclReq), mmbInfo)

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

// CartNftStkReq : 카르텔 NFT 스테이킹 요청
// @Summary : 카르텔 NFT 스테이킹 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNftStkReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.CartNftStkReq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiaservice.CartNftStkReqJob(db, reqInfo.D.(*bmlmafiastk.CartNftStkReq), mmbInfo)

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

// CartNftStkRls : 카르텔 NFT 스테이킹 해제 요청
// @Summary : 카르텔 NFT 스테이킹 해제 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNftStkRlsReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.CartNftStkRls)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiaservice.CartNftStkRlsReqInfo(db, reqInfo.D.(*bmlmafiastk.CartNftStkRls), mmbInfo)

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

// function name : CartNftStkPtclListInq
// @Summary : 카르텔 NFT 스테이킹 내역 목록 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNftStkPtclListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.CartNftStkPtclListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiaservice.CartNftStkHistListInqReqInfo(db, reqInfo.D.(*bmlmafiastk.CartNftStkPtclListInq), mmbInfo)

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

// // CartNftStkMainInfoInqReq : 카르텔 NFT 스테이킹 메인 정보 조회 요청
// // @Summary : 카르텔 NFT 스테이킹 메인 정보 조회 요청
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param mmb_no body string  true "mafia member number"
// // @Success 200 {object} object "응답"
// // @Failure 400 {string} string "http status 400"
// func CartNftStkMainInfoInqReq(c *gin.Context) {
// 	db := c.MustGet("db").(*gorm.DB)
// 	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

// 	// API 버전 1.0.0 처리
// 	switch c.Request.Header.Get(bcncommon.HeaderV) {
// 	case bcncommon.V100:

// 		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiastk.CartNftStkMainInfoInq)}

// 		if err := c.BindJSON(&reqInfo); err != nil {
// 			c.AbortWithStatus(400)
// 			return
// 		}

// 		resultFlag, errCd, errMsg, ret := bizmafiaservice.CartNftStkMainInfoInqReqInfo(db, reqInfo.D.(*bmlmafiastk.CartNftStkMainInfoInq), mmbInfo)

// 		// 정상 처리 및 오류 정보 회신
// 		if resultFlag {
// 			// 정상 회신
// 			c.JSON(http.StatusOK, gin.H{
// 				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 				bcncommon.CommonResultD:   ret,
// 			})
// 			return
// 		} else {
// 			// 오류 회신
// 			c.JSON(http.StatusOK, gin.H{
// 				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 			})
// 			return
// 		}
// 	}
// }
