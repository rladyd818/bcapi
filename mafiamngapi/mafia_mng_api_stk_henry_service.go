package mafiamngapi

import (
	"net/http"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngstk "bcapi/com/bizmodels/mafiamng/mngstk"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {
}

// stkPlcyListInq : W-MNG-STK-02-001	스테이킹 정책 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func stkPlcyListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.StkPlcyListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.StkPlcyListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.StkPlcyListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// stkPlcyDtlsInfoInq : W-MNG-STK-02-002	스테이킹 정책 상세 정보 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func stkPlcyDtlsInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.StkPlcyDtlsInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.StkPlcyDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.StkPlcyDtlsInfoInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// stkPlcyReg : W-MNG-STK-02-003	스테이킹 정책 등록
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func stkPlcyReg(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.StkPlcyRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.StkPlcyReg(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.StkPlcyRegReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// stkPlcyInfoSave : W-MNG-STK-02-004	스테이킹 정책 정보 저장
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func stkPlcyInfoSave(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.StkPlcyInfoSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.StkPlcyInfoSave(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.StkPlcyInfoSaveReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// stkPlcyInfoDel : W-MNG-STK-02-005	스테이킹 정책 삭제
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func stkPlcyInfoDel(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.StkPlcyInfoDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.StkPlcyInfoDel(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.StkPlcyInfoDelReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// stkRwrdPlcyListInq : W-MNG-STK-02-006	스테이킹 보상 정책 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func stkRwrdPlcyListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.StkRwrdPlcyListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.StkRwrdPlcyListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.StkRwrdPlcyListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// stkRwrdPlcyDtlsInfoInq : W-MNG-STK-02-007	스테이킹 보상 정책 상세 정보 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func stkRwrdPlcyDtlsInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.StkRwrdPlcyDtlsInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.StkRwrdPlcyDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.StkRwrdPlcyDtlsInfoInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// stkRwrdPlcyReg : W-MNG-STK-02-008	스테이킹 보상 정책 등록
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func stkRwrdPlcyReg(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.StkRwrdPlcyRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.StkRwrdPlcyReg(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.StkRwrdPlcyRegReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// stkRwrdPlcySave : W-MNG-STK-02-009	스테이킹 보상 정책 저장
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func stkRwrdPlcySave(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.StkRwrdPlcySaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.StkRwrdPlcySave(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.StkRwrdPlcySaveReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// stkRwrdPlcyDel : W-MNG-STK-02-010	스테이킹 보상 정책 삭제
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func stkRwrdPlcyDel(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.StkRwrdPlcyDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.StkRwrdPlcyDel(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.StkRwrdPlcyDelReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// smctrtListInq : W-MNG-STK-02-011	스마트컨트랙트 코드 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func smctrtListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.SmctrtListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.SmctrtListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.SmctrtListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartStkPlcyListInq : W-MNG-STK-03-001	카르텔 스테이킹 정책 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartStkPlcyListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartStkPlcyListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartStkPlcyListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartStkPlcyListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartStkPlcyDtlsInfoInq : W-MNG-STK-03-002	카르텔 스테이킹 정책 상세 정보 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartStkPlcyDtlsInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartStkPlcyDtlsInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartStkPlcyDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartStkPlcyDtlsInfoInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartStkPlcyReg : W-MNG-STK-03-003	카르텔 스테이킹 정책 등록
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartStkPlcyReg(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartStkPlcyRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartStkPlcyReg(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartStkPlcyRegReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartStkPlcyInfoSave : W-MNG-STK-03-004	카르텔 스테이킹 정책 정보 저장
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartStkPlcyInfoSave(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartStkPlcyInfoSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartStkPlcyInfoSave(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartStkPlcyInfoSaveReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartStkPlcyInfoDel : W-MNG-STK-03-005	카르텔 스테이킹 정책 삭제
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartStkPlcyInfoDel(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartStkPlcyInfoDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartStkPlcyInfoDel(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartStkPlcyInfoDelReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartStkRwrdPlcyListInq : W-MNG-STK-03-006	카르텔 스테이킹 보상 정책 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartStkRwrdPlcyListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartStkRwrdPlcyListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartStkRwrdPlcyListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartStkRwrdPlcyListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartStkRwrdPlcyDtlsInfoInq : W-MNG-STK-03-007	카르텔 스테이킹 보상 정책 상세 정보 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartStkRwrdPlcyDtlsInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartStkRwrdPlcyDtlsInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartStkRwrdPlcyDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartStkRwrdPlcyDtlsInfoInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartStkRwrdPlcyReg : W-MNG-STK-03-008	카르텔 스테이킹 보상 정책 등록
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartStkRwrdPlcyReg(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartStkRwrdPlcyRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartStkRwrdPlcyReg(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartStkRwrdPlcyRegReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartStkRwrdPlcySave : W-MNG-STK-03-009	카르텔 스테이킹 보상 정책 저장
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartStkRwrdPlcySave(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartStkRwrdPlcySaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartStkRwrdPlcySave(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartStkRwrdPlcySaveReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartStkRwrdPlcyDel : W-MNG-STK-03-010	카르텔 스테이킹 보상 정책 삭제
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartStkRwrdPlcyDel(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartStkRwrdPlcyDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartStkRwrdPlcyDel(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartStkRwrdPlcyDelReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartSmctrtListInq : W-MNG-STK-03-011	카르텔 스마트컨트랙트 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartSmctrtListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartSmctrtListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartSmctrtDtlListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartSmctrtListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartNftKindListInq : W-MNG-STK-03-012	카르텔 NFT 종류 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartNftKindListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngstk.CartNftKindListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartNftKindListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngstk.CartNftKindListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
