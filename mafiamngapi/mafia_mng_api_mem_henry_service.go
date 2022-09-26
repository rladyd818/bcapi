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
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func mmbMgntListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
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
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func mmbMgntListExlDnld(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntListExlDnldReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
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
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func mmbMgntMmbDtlsInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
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
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func mmbMgntMmbInfoSave(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntMmbInfoSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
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

// mmbMgntMafCrdListInq : W-MNG-MEM-02-001	회원 관리 마피아 카드 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func mmbMgntMafCrdListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntMafCrdListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntMafCrdListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntMafCrdListInqReq))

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

// mmbMgntMafCrdTrscListInq : W-MNG-MEM-02-002	회원 관리 마피아 카드 거래 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func mmbMgntMafCrdTrscListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntMafCrdTrscListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntMafCrdTrscListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntMafCrdTrscListInqReq))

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

// mmbMgntCrdGftTrscListInq : W-MNG-MEM-02-003	회원 관리 마피아 카드 선물 거래 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func mmbMgntCrdGftTrscListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntCrdGftTrscListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntCrdGftTrscListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntCrdGftTrscListInqReq))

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

// mmbMgntCrdStkHistListInq : W-MNG-MEM-02-004	회원 관리 마피아 카드 스테이킹 이력 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func mmbMgntCrdStkHistListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntCrdStkHistListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntCrdStkHistListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntCrdStkHistListInqReq))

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

// mmbMgntCrdStkRwrdListInq : W-MNG-MEM-02-005	회원 관리 마피아 카드 스테이킹 보상 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func mmbMgntCrdStkRwrdListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.MmbMgntCrdStkRwrdListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReq))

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
