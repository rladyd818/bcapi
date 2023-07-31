package mafiamngapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gochain/web3"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"

	// bmlmafiamem "bcapi/com/bizmodels/mafia/mem"

	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngnft "bcapi/com/bizmodels/mafiamng/mngnft"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"
)

func init() {
}

// MafCrdListInqReq : 마피아 카드 목록 조회 요청
// @Summary : 마피아 카드 목록 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MafCrdListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdListInq))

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

// MafCrdDtlsInfoInqReq : 마피아 카드 상세 정보 조회 요청
// @Summary : 마피아 카드 상세 정보 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdDtlsInfoInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MafCrdDtlsInfoInqReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdDtlsInfoInq))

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

// MafCrdImgDelReq : 마피아 카드 이미지 삭제 요청
// @Summary : 마피아 카드 이미지 삭제 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdImgDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdImgDel)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg := bizmafiamngservice.MafCrdImgDelReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdImgDel))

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

// MafCrdMingReq : 마피아 카드 민팅 요청
// @Summary : 마피아 카드 민팅 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdMingReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdMing)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		client := c.MustGet("client").(web3.Client)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MafCrdMingReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdMing), client)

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

// MafCrdRegReq : 마피아 카드 등록 요청
// @Summary : 마피아 카드 등록 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdReg)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MafCrdRegReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdReg), adminInfo)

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

// MafCrdSaleReq : 마피아 카드 판매 요청
// @Summary : 마피아 카드 판매 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdSaleReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdSale)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.MafCrdSaleReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdSale), adminInfo)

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

// MafCrdRegReq : 마피아 카드 정보 저장 요청
// @Summary : 마피아 카드 정보 저장 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdInfoSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdInfoSave)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		client := c.MustGet("client").(web3.Client)

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.MafCrdInfoSaveReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdInfoSave), adminInfo, client)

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

// MafCrdRegReq : 마피아 카드 삭제 요청
// @Summary : 마피아 카드 삭제 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdDel)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		client := c.MustGet("client").(web3.Client)

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.MafCrdDelReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdDel), adminInfo, client)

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

// MafCrdTrscListInqReq : 마피아 카드 거래 목록 조회 요청
// @Summary : 마피아 카드 거래 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdTrscListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdTrscListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MafCrdTrscListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdTrscListInq))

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

// MafCrdGftListInqReq : 마피아 카드 선물 목록 조회 요청
// @Summary : 마피아 카드 선물 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdGftListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdGftListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MafCrdGftListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdGftListInq))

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

// MafCrdGftListInqReq : 마피아 카드 스테이킹 목록 조회 요청
// @Summary : 마피아 카드 스테이킹 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdStkListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdStkListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MafCrdStkListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdStkListInq))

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

// MafCrdStkRwrdListInqReq : 마피아 카드 스테이킹 보상 목록 조회 요청
// @Summary : 마피아 카드 스테이킹 보상 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MafCrdStkRwrdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdStkRwrdListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MafCrdStkRwrdListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.MafCrdStkRwrdListInq))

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

// CartNftListInqReq : 카르텔 NFT 목록 조회 요청
// @Summary : 카르텔 NFT 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNftListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartNftListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartNftListInqReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartNftListInq))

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

// CartNftDtlsInfoInqReq : 카르텔 NFT 상세 정보 조회 요청
// @Summary : 카르텔 NFT 상세 정보 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNftDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartNftDtlsInfoInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartNftDtlsInfoInqReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartNftDtlsInfoInq))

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

// CartNftInfoSaveReq : 카르텔 NFT 정보 저장 요청
// @Summary : 카르텔 NFT 상세 정보 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNftInfoSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartNftInfoSave)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.CartNftInfoSaveReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartNftInfoSave))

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

// CartNftTrscListInqReq : 카르텔 NFT 거래 목록 조회 요청
// @Summary : 카르텔 NFT 거래 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNftTrscListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartNftTrscListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartNftTrscListInqReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartNftTrscListInq))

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

// CartNftTrscDtlsInfoInqReq : 카르텔 NFT 거래 상세 정보 요청
// @Summary : 카르텔 NFT 거래 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNftTrscDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartNftTrscDtlsInfoInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartNftTrscDtlsInfoInqReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartNftTrscDtlsInfoInq))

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

// CartNftGftListInqReq : 카르텔 NFT 선물 목록 조회 요청
// @Summary : 카르텔 NFT 선물 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNftGftListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartNftGftListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartNftGftListInqReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartNftGftListInq))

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

// CartSalePrdListInq : 카르텔 판매 상품 목록 조회 요청
// @Summary : 카르텔 판매 상품 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSalePrdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartSalePrdListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartSalePrdListInqReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartSalePrdListInq))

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

// SaleRsvMmbListInqReq : 판매 예약 회원 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SaleRsvMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.SaleRsvMmbListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.SaleRsvMmbListInqReq(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.SaleRsvMmbListInq))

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

// SaleRsvMmbListRegReq : 판매 예약 회원 목록 등록
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SaleRsvMmbListRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.SaleRsvMmbListReg)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.SaleRsvMmbListRegReq(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.SaleRsvMmbListReg))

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

// SaleRsvRegMmbListInqReq : 판매 예약 등록 회원 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SaleRsvRegMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.SaleRsvRegMmbListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.SaleRsvRegMmbListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.SaleRsvRegMmbListInq))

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

// SaleRsvRegMmbListDelReq : 판매 예약 등록 회원 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SaleRsvRegMmbListDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.SaleRsvRegMmbListDel)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.SaleRsvRegMmbListDel(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.SaleRsvRegMmbListDel))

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

// SaleRsvMmbExlRegReq : 판매 예약 회원 엑셀 등록 요청
// @Summary : 판매 예약 회원 엑셀 등록 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SaleRsvMmbExlRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.SaleRsvMmbExlReg)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.SaleRsvMmbExlRegReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.SaleRsvMmbExlReg))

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

// SaleRsvUpldMmbListInqReq : 판매 예약 업로드 회원 목록 조회 요청
// @Summary : 판매 예약 업로드 회원 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SaleRsvUpldMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.SaleRsvUpldMmbListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.SaleRsvUpldMmbListInqReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.SaleRsvUpldMmbListInq))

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

// SaleRsvUpldRegMmbListDelReq : 판매 예약 업로드 등록 회원 목록 삭제 요청
// @Summary : 판매 예약 업로드 등록 회원 목록 삭제 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SaleRsvUpldRegMmbListDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.SaleRsvUpldRegMmbListDel)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.SaleRsvUpldRegMmbListDelReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.SaleRsvUpldRegMmbListDel))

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

// SaleRsvUpldMmbListRegReq : 판매 예약 업로드 회원 목록 등록 요청
// @Summary : 판매 예약 업로드 회원 목록 등록 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SaleRsvUpldMmbListRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.SaleRsvUpldMmbListReg)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.SaleRsvUpldMmbListRegReqJob(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.SaleRsvUpldMmbListReg))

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

// CartSmctrtListInqReq
// @Summary : 카르텔 스마트컨트랙트 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSmctrtListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartSmctrtListInqReq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartSmctrtListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartSmctrtListInqReq))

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

// CartSmctrtDtlsInfoInqReq
// @Summary : 카르텔 스마트컨트랙트 상세정보 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSmctrtDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartSmctrtDtlsInfoInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartSmctrtDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartSmctrtDtlsInfoInq))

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

// CartSmctrtNewRegReq
// @Summary : 카르텔 스마트컨트랙트 신규 등록 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSmctrtNewRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartSmctrtNewReg)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.CartSmctrtNewReg(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartSmctrtNewReg))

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

// CartSmctrtSaveReq
// @Summary : 카르텔 스마트컨트랙트 저장 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSmctrtSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartSmctrtSave)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.CartSmctrtSave(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartSmctrtSave))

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

// CartSmctrtDelReq
// @Summary : 카르텔 스마트컨트랙트 삭제 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSmctrtDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.CartSmctrtDel)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.CartSmctrtDel(db, admnInfo, reqInfo.D.(*bmlmafiamngnft.CartSmctrtDel))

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
