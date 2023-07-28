package mafiamngapi

import (
	"net/http"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngmem "bcapi/com/bizmodels/mafiamng/mngmem"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {
}

// mmbMgntListInq : W-MNG-MEM-01-001	회원 관리 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntListInqReq))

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

// mmbMgntListExlDnld : W-MNG-MEM-01-002	회원 관리 목록 엑셀 다운로드
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntListExlDnld(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntListExlDnldReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntListExlDnld(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntListExlDnldReq))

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

// mmbMgntMmbDtlsInfoInq : W-MNG-MEM-01-003	회원 관리 회원 상세 정보 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntMmbDtlsInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntMmbDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReq))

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

// mmbMgntMmbInfoSave : W-MNG-MEM-01-004	회원 관리 회원 정보 저장
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntMmbInfoSave(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntMmbInfoSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntMmbInfoSave(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntMmbInfoSaveReq))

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

// mmbMgntUninCrdListInq : W-MNG-MEM-02-001	회원 관리 유니온  카드 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntUninCrdListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntUninCrdListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntMafCrdListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntUninCrdListInqReq))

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

// mmbMgntUninCrdTrscListInq : W-MNG-MEM-02-002	회원 관리 유니온 카드 거래 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntUninCrdTrscListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntUninCrdTrscListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntMafCrdTrscListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntUninCrdTrscListInqReq))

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

// mmbUninCrdGftTrscListInq : W-MNG-MEM-02-003	회원 관리 유니온 카드 선물 거래 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbUninCrdGftTrscListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbUninCrdGftTrscListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntCrdGftTrscListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbUninCrdGftTrscListInqReq))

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

// mmbUninCrdStkHistListInq : W-MNG-MEM-02-004	회원 관리 유니온 카드 스테이킹 이력 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbUninCrdStkHistListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbUninCrdStkHistListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntCrdStkHistListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbUninCrdStkHistListInqReq))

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

// mmbUninCrdStkRwrdListInq : W-MNG-MEM-02-005	회원 관리 유니온 카드 스테이킹 보상 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbUninCrdStkRwrdListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbUninCrdStkRwrdListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntCrdStkRwrdListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbUninCrdStkRwrdListInqReq))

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

// mmbMgntCartListInq : W-MNG-MEM-03-001 회원 관리 카르텔 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntCartListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntCartListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntCartListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntCartListInqReq))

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

// mmbMgntCartDtlsInfoInq : W-MNG-MEM-03-002 회원 관리 카르텔 상세 정보 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntCartDtlsInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntCartDtlsInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntCartDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntCartDtlsInfoInqReq))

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

// mmbMgntBltnatclListInq : W-MNG-MEM-04-001 회원 관리 게시글 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntBltnatclListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntBltnatclListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntBltnatclListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntBltnatclListInqReq))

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

// mmbMgntBltnatclDtlsInfoInq : W-MNG-MEM-04-002 회원 관리 게시글 상세 정보 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntBltnatclDtlsInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntBltnatclDtlsInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntBltnatclDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntBltnatclDtlsInfoInqReq))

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

// mmbMgntBltnatclInfoSave : W-MNG-MEM-04-003 회원 관리 게시글 정보 저장
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntBltnatclInfoSave(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntBltnatclInfoSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntBltnatclInfoSave(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntBltnatclInfoSaveReq))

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

// mmbMgntBltnatclMvg : W-MNG-MEM-04-004 회원 관리 게시글 이동
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntBltnatclMvg(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntBltnatclMvgReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntBltnatclMvg(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntBltnatclMvgReq))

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

// mmbMgntBltnatclApndFileInq : W-MNG-MEM-04-005 회원 관리 게시글 첨부 파일 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntBltnatclApndFileInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntBltnatclApndFileInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntBltnatclApndFileInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntBltnatclApndFileInqReq))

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

// mmbMgntBltnatclComentListInq : W-MNG-MEM-04-006 회원 관리 게시글 댓글 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntBltnatclComentListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntBltnatclComentListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntBltnatclComentListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntBltnatclComentListInqReq))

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

// mmbMgntBltnatclVotInfoInq : W-MNG-MEM-04-007 회원 관리 게시글 투표 정보 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntBltnatclVotInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntBltnatclVotInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReq))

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

// mmbMgntCartBltnatclScorHist : W-MNG-MEM-05-001 회원 관리 카르텔 게시글 점수 취득 이력 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntCartBltnatclScorHist(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntCartBltnatclScorHistReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntCartBltnatclScorHist(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntCartBltnatclScorHistReq))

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

// cartMmbGrdPlcyInq : W-MNG-MEM-05-002	카르텔 회원 등급 정책 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartMmbAuthInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.CartMmbAuthInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.CartMmbAuthInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.CartMmbAuthInqReq))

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

// mmbMgntWltListInq : W-MNG-MEM-06-001 회원 관리 지갑 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntWltListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntWltListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntWltListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntWltListInqReq))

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

// mmbMgntWltDtlsInfoInq : W-MNG-MEM-06-002 회원 관리 지갑 상세 정보 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntWltDtlsInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntWltDtlsInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntWltDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntWltDtlsInfoInqReq))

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
	case bcncommon.V110:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntWltDtlsInfoInqReqV110)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntWltDtlsInfoInqV110(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntWltDtlsInfoInqReqV110))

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

// mmbMgntWltTrscListInq : W-MNG-MEM-06-003 회원 관리 지갑 거래 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbMgntWltTrscListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntWltTrscListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntWltTrscListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntWltTrscListInqReq))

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

// MmbMgntExtnWdrwWltListInqReq : W-MNG-MEM-06-004 회원 관리 외부 출금 지갑 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbMgntExtnWdrwWltListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntExtnWdrwWltListInq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MmbMgntExtnWdrwWltListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntExtnWdrwWltListInq))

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
