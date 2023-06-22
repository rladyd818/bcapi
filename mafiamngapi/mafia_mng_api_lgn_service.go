package mafiamngapi

import (
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"
)

func init() {
}

// AdmnLgnReq : W-MNG-LGI-01-001	로그인
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func AdmnLgnReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		lgnReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamnglgn.LgnReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&lgnReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 로그인 처리
		lgnReplyInfo, resultFlag, errCd, errMsg := bizmafiamngservice.AdmnLgn(db, lgnReqInfo.D.(*bmlmafiamnglgn.LgnReqInfo))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   lgnReplyInfo,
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

// FstLgnPwdChgReq : W-MNG-LGI-01-002	최초 관리자 로그인 비밀번호 변경
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FstLgnPwdChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		fstLgnPwdChgReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamnglgn.FstLgnPwdChgReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&fstLgnPwdChgReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 앱토큰정보
		appTokenInfo := c.MustGet("tokenInfo").(bmlmafiamngcommon.MngTokenInfo)

		// 비밀번호 변경 처리
		fstLgnPwdChgReplyInfo, resultFlag, errCd, errMsg := bizmafiamngservice.FstLgnPwdChg(db, admnInfo, appTokenInfo, fstLgnPwdChgReqInfo.D.(*bmlmafiamnglgn.FstLgnPwdChgReqInfo))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   fstLgnPwdChgReplyInfo,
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

// AdmnLgoutReq : W-MNG-LGI-01-003 관리자 로그아웃 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func AdmnLgoutReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		admnLgoutReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamnglgn.AdmnLgoutReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&admnLgoutReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 앱토큰정보
		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		// 로그아웃 처리
		resultFlag, errCd, errMsg := bizmafiamngservice.AdmnLgout(db, admnInfo, admnLgoutReqInfo.D.(*bmlmafiamnglgn.AdmnLgoutReqInfo), tokenKey)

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

// admnGoglOtimpKyInq : W-MNG-LGI-01-004 관리자 Google OTP 키 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func admnGoglOtimpKyInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiamngcommon.MngTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamnglgn.AdmnInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), AdmnNo: admnInfo.AdmnNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. login 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiamngcommon.MngTokenInfo)
		}

		// 로그아웃 처리
		resp, resultFlag, errCd, errMsg := bizmafiamngservice.AdmnGoglOtimpKyInq(db, admnInfo, appTokenInfo)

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

// admnOtimpCert : W-MNG-LGI-01-005 관리자 Google OTP 인증
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func admnOtimpCert(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		req := bmlcommon.WrapRequestD{D: new(bmlmafiamnglgn.AdmnOtimpCertReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&req); err != nil {
			if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiamngcommon.MngTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamnglgn.AdmnInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), AdmnNo: admnInfo.AdmnNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. login 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiamngcommon.MngTokenInfo)
		}

		// 로그아웃 처리
		resp, resultFlag, errCd, errMsg := bizmafiamngservice.AdmnOtimpCert(db, admnInfo, appTokenInfo, req.D.(*bmlmafiamnglgn.AdmnOtimpCertReq))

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

// admnLgnOtimpCert : W-MNG-LGI-01-006 관리자 로그인 Google OTP 인증
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func admnLgnOtimpCert(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		req := bmlcommon.WrapRequestD{D: new(bmlmafiamnglgn.AdmnLgnOtimpCertReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&req); err != nil {
			if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiamngcommon.MngTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamnglgn.AdmnInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), AdmnNo: admnInfo.AdmnNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. login 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiamngcommon.MngTokenInfo)
		}

		// 로그아웃 처리
		resp, resultFlag, errCd, errMsg := bizmafiamngservice.AdmnLgnOtimpCert(db, admnInfo, appTokenInfo, req.D.(*bmlmafiamnglgn.AdmnLgnOtimpCertReq))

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

// modAdminSt :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func modAdminSt(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		req := bmlcommon.WrapRequestD{D: new(bmlmafiamnglgn.ModAdminStReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&req); err != nil {
			if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiamngcommon.MngTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamnglgn.AdmnInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), AdmnNo: admnInfo.AdmnNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. login 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiamngcommon.MngTokenInfo)
		}

		// 로그아웃 처리
		resp, resultFlag, errCd, errMsg := bizmafiamngservice.ModAdminSt(db, admnInfo, appTokenInfo, req.D.(*bmlmafiamnglgn.ModAdminStReq))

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

// getAdminSt :
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func getAdminSt(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		req := bmlcommon.WrapRequestD{D: new(bmlmafiamnglgn.GetAdminStReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&req); err != nil {
			if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiamngcommon.MngTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamnglgn.AdmnInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), AdmnNo: admnInfo.AdmnNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. login 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiamngcommon.MngTokenInfo)
		}

		// 로그아웃 처리
		resp, resultFlag, errCd, errMsg := bizmafiamngservice.GetAdminSt(db, admnInfo, appTokenInfo, req.D.(*bmlmafiamnglgn.GetAdminStReq))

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
