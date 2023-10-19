package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiapint "bcapi/com/bizmodels/mafia/pint"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// MmbHoldPintInqReq
// @Summary : PINT-01-001 회원 보유 포인트 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbHoldPintInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.MmbHoldPintInqReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, resp := bizmafiaservice.MmbHoldPintInq(db, mmbInfo, reqInfo.D.(*bmlmafiapint.MmbHoldPintInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// PintUnfyUtlzPtclInqReq
// @Summary : PINT-01-002 포인트 통합 이용 내역 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintUnfyUtlzPtclInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.PintUnfyUtlzPtclInqReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, resp := bizmafiaservice.PintUnfyUtlzPtclInq(db, mmbInfo, reqInfo.D.(*bmlmafiapint.PintUnfyUtlzPtclInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// PintPmtPtclListInqReq
// @Summary : PINT-01-003 포인트 결제 내역 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintPmtPtclListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.PintPmtPtclListInqReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, resp := bizmafiaservice.PintPmtPtclListInq(db, mmbInfo, reqInfo.D.(*bmlmafiapint.PintPmtPtclListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// PintPmtDtlsPtclInqReq
// @Summary : PINT-01-004 포인트 결제 상세 내역 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintPmtDtlsPtclInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.PintPmtDtlsPtclInqReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, resp := bizmafiaservice.PintPmtDtlsPtclInq(db, mmbInfo, reqInfo.D.(*bmlmafiapint.PintPmtDtlsPtclInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// PintChagInfoListInqReq
// @Summary : PINT-02-001 포인트 충전 정보 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintChagInfoListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.PintChagInfoListInqReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, resp := bizmafiaservice.PintChagInfoListInq(db, mmbInfo, reqInfo.D.(*bmlmafiapint.PintChagInfoListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// PintLegtPchReq
// @Summary : PINT-02-002 포인트 법정화폐 구매 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintLegtPchReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.PintLegtPchReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, resp := bizmafiaservice.PintLegtPch(db, mmbInfo, reqInfo.D.(*bmlmafiapint.PintLegtPchReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// CrdtcrdPmtCanReq : 신용카드 결제 취소 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CrdtcrdPmtCanReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.CrdtcrdPmtCanReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 이벤트 투표 처리
		resultFlag, errCd, errMsg := bizmafiaservice.CrdtcrdPmtCan(db, mmbInfo, reqInfo.D.(*bmlmafiapint.CrdtcrdPmtCanReq))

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

// PintIosIapPchStrReq
// @Summary : PINT-02-003 포인트 IOS 인앱 구매 시작 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintIosIapPchStrReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.PintIosIapPchStrReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신z
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, resp := bizmafiaservice.PintIosIapPchStr(db, mmbInfo, reqInfo.D.(*bmlmafiapint.PintIosIapPchStrReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// PintIosIapPchVrfcReq
// @Summary : PINT-02-004 포인트 IOS 인앱 구매 검증 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintIosIapPchVrfcReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.PintIosIapPchVrfcReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, resp := bizmafiaservice.PintIosIapPchVrfc(db, mmbInfo, reqInfo.D.(*bmlmafiapint.PintIosIapPchVrfcReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.PintIosIapPchVrfcReqV110)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, resp := bizmafiaservice.PintIosIapPchVrfcV110(db, mmbInfo, reqInfo.D.(*bmlmafiapint.PintIosIapPchVrfcReqV110))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// PintIosIapPchCpltReq
// @Summary : PINT-02-005 포인트 IOS 인앱 구매 완료 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintIosIapPchCpltReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiapint.PintIosIapPchCpltReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, resp := bizmafiaservice.PintIosIapPchCplt(db, mmbInfo, reqInfo.D.(*bmlmafiapint.PintIosIapPchCpltReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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
