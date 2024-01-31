// 소셜 인증 개발 완료 후 삭제할 파일
package mafiaapi

import (
	_ "bcapi/app"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	"net/http"
	"strconv"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// calbkAthtcn : 인증 요청 후 콜백 함수. 사용자 정보 및 토큰을 받음
func calbkAthtcn(c *gin.Context) {
	bizmafiaservice.CalbkAuthtcn(c)
}

// logout : 로그아웃
func logout(c *gin.Context) {
	bizmafiaservice.Logout(c)
}

// cmpltUsrAthtcn : 다시 인증하지 않고 사용자 정보 얻어오기. 세션정보가 없다면 신규 인증 요청함.
func cmpltUsrAthtcn(c *gin.Context) {
	bizmafiaservice.CmpltUsrAuthtctn(c)
}

// 인증 시작 페이지
func reqAuth(c *gin.Context) {
	bizmafiaservice.ReqAuth(c.Writer, &bizmafiaservice.ProviderIndex{Providers: bizmafiaservice.ProvidersKeyArray, ProvidersMap: bizmafiaservice.ProvidersStringMap})
}
func getAuthCode(c *gin.Context) {
	bizmafiaservice.CalbkAuthtcnEmpty(c)
}

// socCertFakeReq : MEM-02-001 소셜 인증 요청
// @Summary :
// @Description 회원가입시 소셜 인증 요청. 소셜 인증 후 회원을 등록(DB insert)
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func socCertFakeReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.SocCertFakeReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// 앱토큰정보
		appTokenInfo := c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		if len(strings.TrimSpace(appTokenInfo.TokenUDID)) == 0 {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
			})
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)
		socialCertfcReply, resultFlag, errCd, errMsg := bizmafiaservice.SocCertFk(tokenKey, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.SocCertFakeReq))

		utility.PrintLog(nil, bcncommon.SystemLogInfo, "socialCertfcReply", socialCertfcReply)
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "resultFlag", resultFlag)
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "errCd", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "errMsg", errMsg)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg),
				bcncommon.CommonResultD:   socialCertfcReply,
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

// lgnSocCertFakeReq MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description 기가입회원의 로그인. 소셜 인증 요청.
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func lgnSocCertFakeReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LgnSocCertFakeReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// 앱토큰정보
		appTokenInfo := c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		if len(strings.TrimSpace(appTokenInfo.TokenUDID)) == 0 {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
			})
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		loginSocialCertfcReply, resultFlag, errCd, errMsg := bizmafiaservice.LgnSocCertFk(appTokenInfo, tokenKey, db, reqInfo.D.(*bmlmafiamem.LgnSocCertFakeReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg),
				bcncommon.CommonResultD:   loginSocialCertfcReply,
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LgnSocCertFakeReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// 앱토큰정보
		appTokenInfo := c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		if len(strings.TrimSpace(appTokenInfo.TokenUDID)) == 0 {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
			})
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		loginSocialCertfcReply, resultFlag, errCd, errMsg := bizmafiaservice.LgnSocCertFkV110(appTokenInfo, tokenKey, db, reqInfo.D.(*bmlmafiamem.LgnSocCertFakeReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg),
				bcncommon.CommonResultD:   loginSocialCertfcReply,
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

// nunStopLogin
// @Summary :
// @Description 앱인증부터 핀번호까지 모두 완료
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func nunStopLogin(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.NonStopLoginReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// // 앱토큰정보
		// appTokenInfo := c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		// if len(strings.TrimSpace(appTokenInfo.TokenUDID)) == 0 {
		//	// 오류 회신
		//	c.JSON(http.StatusOK, gin.H{
		//		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
		//	})
		//	return
		// }
		//
		// tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		loginSocialCertfcReply, resultFlag, errCd, errMsg := bizmafiaservice.NunStopLogin( /*appTokenInfo, tokenKey, */ db, reqInfo.D.(*bmlmafiamem.NonStopLoginReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg),
				bcncommon.CommonResultD:   loginSocialCertfcReply,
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

// checkToken 토큰 정보
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func checkToken(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.CheckTokenReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CheckToken(db, reqInfo.D.(*bmlmafiamem.CheckTokenReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg),
				bcncommon.CommonResultD:   reply,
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

// checkToken 세션 만료시간 변경
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func changeSessionExpireTime(c *gin.Context) {

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.ChangeSessionExpireTimeReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.ChangeSessionExpireTime(reqInfo.D.(*bmlmafiamem.ChangeSessionExpireTimeReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg),
				bcncommon.CommonResultD:   reply,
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

func joinForceToTheMafiaOfficial(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.JoinForceToTheMafiaOfficialReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		httpReqNRes := bmlmafiamem.HttpReqNRes{
			Req: c.Request,
			Res: c.Writer,
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		mmbInfo, resultFlag, errCd, errMsg := bizmafiaservice.JoinForceToTheMafiaOfficialReq(db, tokenKey, httpReqNRes, reqInfo.D.(*bmlmafiamem.JoinForceToTheMafiaOfficialReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   mmbInfo,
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

func delMbrReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.DelMbrInfoReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		httpReqNRes := bmlmafiamem.HttpReqNRes{
			Req: c.Request,
			Res: c.Writer,
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		mmbInfo, resultFlag, errCd, errMsg := bizmafiaservice.DelMbrReq(db, tokenKey, httpReqNRes, reqInfo.D.(*bmlmafiamem.DelMbrInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   mmbInfo,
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

func cleanCartReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CleanCart(db)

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
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

func revokeApple(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.RevokeAppleReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}
		req := reqInfo.D.(*bmlmafiamem.RevokeAppleReq)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		enc := bizmafiaservice.SendSocAplRevoke(db, c, appTokenInfo, "", req.MmbRegID, req.MmbSocCertCd, req.SocCertCd)

		// 정상 처리 및 오류 정보 회신
		if enc == nil {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, enc.Code(), enc.Error()),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

func testPanic(c *gin.Context) {
	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PanicReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		enc := bizmafiaservice.EventPanic(mmbInfo, reqInfo.D.(*bmlmafiamem.PanicReq))

		// 정상 처리 및 오류 정보 회신
		if !enc.TxSucess() {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, enc.Code(), enc.Msg()),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

func testHttpStatus(c *gin.Context) {
	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.TestHttpStatusReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		statusCode, err := strconv.Atoi(reqInfo.D.(*bmlmafiamem.TestHttpStatusReq).HttpStatusCode)
		if err != nil {
			c.AbortWithStatus(400)
			return
		}

		c.AbortWithStatus(statusCode)
	}
}

func migratePostFileThumn(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		resultFlag, errCd, errMsg := bizmafiaservice.MigratePostFileThumn(db)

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
