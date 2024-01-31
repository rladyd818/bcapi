package mafiaapi

import (
	_ "bcapi/app"
	bcnmafiaevt "bcapi/com/bizconst/mafia/evt"
	"net/http"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiaevt "bcapi/com/bizmodels/mafia/evt"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {
}

// mmbStplListReq : MEM-01-001 회원 약관 목록 조회
// @Summary :
// @Description DB에 있는 회원 약관을 조회. 약관 텍스트는 파일로 저장되어 있음.
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbStplListReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reply, resultFlag, errCd, errMsg := bizmafiaservice.MmbStplList(db, mmbInfo)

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:
		reply, resultFlag, errCd, errMsg := bizmafiaservice.MmbStplListV110(db, mmbInfo)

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

// socCertReq : MEM-02-001 소셜 인증 요청
// @Summary :
// @Description 회원가입시 소셜 인증 요청. 소셜 인증 후 회원을 등록(DB insert)
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func socCertReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.SocCertReq)}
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
			reply, dbmmbInfo, resultFlag, errCd, errMsg := bizmafiaservice.SocCert(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.SocCertReq))
			if resultFlag {
				_ = bizmafiaservice.NtryCartForNewMmb(db, dbmmbInfo, mmbInfo)
			}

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.SocCertReq)}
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
		reply, resultFlag, errCd, errMsg := bizmafiaservice.SocCertV110(tokenKey, &mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.SocCertReq))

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

// goglOtimpKyInqReq : MEM-04-004 Google OTP 키 조회
// @Summary :
// @Description QR 코드 생성 후 반환
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func goglOtimpKyInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglOtimpKyInq(mmbInfo, appTokenInfo, db)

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

// goglOtimpCertReq : MEM-04-005 Google OTP 인증
// @Summary :
// @Description 사용자가 인증기로부터 입력한 인증번호를 검증
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func goglOtimpCertReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.GoglOtimpCertReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglOtimpCert(mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.GoglOtimpCertReq))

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

// cncrnSphrSaveReq : MEM-04-001 관심분야 저장 요청
// @Summary :
// @Description 회원 가입시 설정하는 관심분야를 저장하도록 요청
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cncrnSphrSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.CncrnSphrSaveReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CncrnSphrSave(mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.CncrnSphrSaveReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.CncrnSphrSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CncrnSphrSaveV110(mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.CncrnSphrSaveReq))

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

// nickSaveReq : MEM-04-002 닉네임 저장 요청
// @Summary :
// @Description 회원 가입시 닉네임을 저장
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func nickSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.NickSaveReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.NickSave(db, mmbInfo, appTokenInfo, reqInfo.D.(*bmlmafiamem.NickSaveReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.NickSaveReqV110)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, mmbInfo, resultFlag, errCd, errMsg := bizmafiaservice.NickSaveV110(db, mmbInfo, appTokenInfo, reqInfo.D.(*bmlmafiamem.NickSaveReqV110))
		if resultFlag {
			// 가입 후 일괄 처리되어야 하는 서비스 호출
			bizmafiaservice.ExeAfterJoined(db, mmbInfo)
		}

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

// pin_NoSaveReq : MEM-04-003 핀번호 저장 요청
// @Summary :
// @Description 회원 가입시 핀번호를 저장
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func pin_NoSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.Pin_NoSaveReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg, mmbInfo := bizmafiaservice.Pin_NoSave(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.Pin_NoSaveReq))
			if resultFlag {
				// 가입 회원의 지갑 자동생성
				bizmafiaservice.ChkNAutoMmbWltsCreAfterJoin(db, mmbInfo)
			}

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.Pin_NoSaveReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.Pin_NoSaveV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.Pin_NoSaveReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.Pin_NoSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.Pin_NoSaveV120(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.Pin_NoSaveReq))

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

// lgnSocCertReq MEM-04-006	휴대폰SMS 인증번호 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cphoneCertNoReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.CphoneCertNoReq)}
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

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CphoneCertNo(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.CphoneCertNoReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.CphoneCertNoReq)}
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

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CphoneCertNoV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.CphoneCertNoReq))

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

// lgnSocCertReq MEM-04-007	휴대폰SMS 인증번호 확인
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cphoneCertNoCnfmReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.CphoneCertNoCnfmReq)}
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

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CphoneCertNoCnfm(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.CphoneCertNoCnfmReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.CphoneCertNoCnfmReq)}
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

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CphoneCertNoCnfmV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.CphoneCertNoCnfmReq))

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

// lgnSocCertReq MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description 기가입회원의 로그인. 소셜 인증 요청.
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func lgnSocCertReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LgnSocCertReq)}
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

			reply, _, resultFlag, errCd, errMsg := bizmafiaservice.LgnSocCert(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.LgnSocCertReq))
			if resultFlag {
				_, _, _ = bizmafiaservice.EvntProc(db, mmbInfo,
					bmlmafiaevt.EvntProcReqInfo{
						MmbRegId: mmbInfo.MmbRegId,
						EvntCd:   bcnmafiaevt.EvtCdJoinAutoCart,
					})
			}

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LgnSocCertReq)}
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

		reply, resultFlag, errCd, errMsg := bizmafiaservice.LgnSocCertV110(tokenKey, &mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.LgnSocCertReq))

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

// LgnPin_NoCnfmReq : MEM-05-002 로그인 핀번호 확인 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func lgnPin_NoCnfmReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LgnPin_NoCnfmReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.LgnPin_NoCnfm(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.LgnPin_NoCnfmReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LgnPin_NoCnfmReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.LgnPin_NoCnfmV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.LgnPin_NoCnfmReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LgnPin_NoCnfmReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.LgnPin_NoCnfmV120(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.LgnPin_NoCnfmReq))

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

// lgnReq : MEM-05-003 ID/PWD 로그인 요청
// @Summary : 구글 앱 심사 요청에 따른 ID/PWD 로그인 처리
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func lgnReq(c *gin.Context) {
	var appTokenInfo bmlmafiacommon.WebAppTokenInfo
	db := c.MustGet("db").(*gorm.DB)
	tokenKey := c.Request.Header.Get(bcncommon.HeaderA)
	tokenInfo, ok := c.Get("tokenInfo")
	if !ok || tokenInfo == nil {
		c.AbortWithStatus(400)
		return
	} else {
		appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		lgnReq := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LgnReq)}
		if err := c.BindJSON(&lgnReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		lgnReply, resultFlag, errCd, errMsg := bizmafiaservice.IdPwdLogn(db, tokenKey, appTokenInfo, lgnReq.D.(*bmlmafiamem.LgnReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   lgnReply,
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

// lgnPinNoPinTknCnfm : MEM-05-004 로그인 핀번호 핀토큰 확인 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func lgnPinNoPinTknCnfmReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LgnPinNoPinTknCnfmReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		result := bizmafiaservice.LgnPinNoPinTknCnfm(db, reqInfo.D.(*bmlmafiamem.LgnPinNoPinTknCnfmReq))

		c.JSON(http.StatusOK, result)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// pinNoChgPinCertReq : MEM-17-001 핀 번호 변경 핀 인증
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func pinNoChgPinCertReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoChgPinCertReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoChgPinCert(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoChgPinCertReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoChgPinCertReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoChgPinCertV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoChgPinCertReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoChgPinCertReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoChgPinCertV120(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoChgPinCertReq))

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

// pinNoChgSaveReq : MEM-17-002 핀번호 변경 저장
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func pinNoChgSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoChgSaveReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoChgSave(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoChgSaveReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoChgSaveReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoChgSaveV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoChgSaveReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoChgSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoChgSaveV120(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoChgSaveReq))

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

// goglOtimpChgSocCertCnfmReq : MEM-21-001 구글 OTP 변경 소셜 인증 확인
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func goglOtimpChgSocCertCnfmReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.GoglOtimpChgSocCertCnfmReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglOtimpChgSocCertCnfm(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.GoglOtimpChgSocCertCnfmReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.GoglOtimpChgSocCertCnfmReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglOtimpChgSocCertCnfmV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.GoglOtimpChgSocCertCnfmReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.GoglOtimpChgSocCertCnfmReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglOtimpChgSocCertCnfmV120(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.GoglOtimpChgSocCertCnfmReq))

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

// goglPtimpChgPinNoCnfmReq : MEM-21-002 구글 OTP 변경 핀번호 확인
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func goglPtimpChgPinNoCnfmReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.GoglPtimpChgPinNoCnfmReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglPtimpChgPinNoCnfm(mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.GoglPtimpChgPinNoCnfmReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.GoglPtimpChgPinNoCnfmReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglPtimpChgPinNoCnfmV110(mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.GoglPtimpChgPinNoCnfmReq))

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

// goglOtimpChgKyInqReq : MEM-21-003 Google OTP 변경 키 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func goglOtimpChgKyInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.GoglOtimpChgKyInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglOtimpChgKyInq(mmbInfo, appTokenInfo, db)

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.GoglOtimpChgKyInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglOtimpChgKyInqV110(mmbInfo, appTokenInfo, db)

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

// goglOtimpChgCertReq : MEM-21-004 구글 OTP 변경 인증
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func goglOtimpChgCertReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.GoglOtimpChgCertReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglOtimpChgCert(mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.GoglOtimpChgCertReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.GoglOtimpChgCertReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: c.Request.Header.Get(bcncommon.HeaderA), MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.GoglOtimpChgCertV110(mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.GoglOtimpChgCertReq))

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

// pinNoLostRegSocCertReq : MEM-22-001 핀 번호 분실 등록 소셜 인증
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func pinNoLostRegSocCertReq(c *gin.Context) {

	if true {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	if true {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoLostRegSocCertReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoLostRegSocCert(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoLostRegSocCertReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoLostRegSocCertReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoLostRegSocCertV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoLostRegSocCertReq))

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

// pinNoLostRegGoglOtimpCertReq : MEM-22-002 핀 번호 분실 등록 구글 OTP 인증
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func pinNoLostRegGoglOtimpCertReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoLostRegGoglOtimpCertReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoLostRegGoglOtimpCert(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoLostRegGoglOtimpCertReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoLostRegGoglOtimpCertReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoLostRegGoglOtimpCertV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoLostRegGoglOtimpCertReq))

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

// pinNoLostSaveReq : MEM-22-003 핀번호 분실 저장
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func pinNoLostSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoLostSaveReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoLostSave(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoLostSaveReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoLostSaveReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

			// tokenInfo 존재 유무 확인
			var appTokenInfo bmlmafiacommon.WebAppTokenInfo
			val, ok := c.Get("tokenInfo")
			if !ok || val == nil || val == "" {
				utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
			} else {
				// tokenInfo 가져오기
				appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoLostSaveV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoLostSaveReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoLostSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(bmlmafiamem.MmbInfo{SessionToken: tokenKey, MmbNo: mmbInfo.MmbNo}, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoLostSaveV120(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoLostSaveReq))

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

// lgnSocCertReq MEM-22-004	핀번호 분실 휴대폰 인증번호 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func pinNoLostCphoneCertNoReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoLostCphoneCertNoReq)}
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

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoLostCphoneCertNo(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoLostCphoneCertNoReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNoLostCphoneCertNoReq)}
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

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PinNoLostCphoneCertNoV110(tokenKey, mmbInfo, appTokenInfo, db, reqInfo.D.(*bmlmafiamem.PinNoLostCphoneCertNoReq))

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

// mmbShtplDtlsListInq : MEM-28-003 회원 숏플 상세목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbShtplDtlsListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.MmbShtplDtlsListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.MmbShtplDtlsListInq(db, &mmbInfo, reqInfo.D.(*bmlmafiamem.MmbShtplDtlsListInqReq))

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
	case bcncommon.V110:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.MmbShtplDtlsListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.MmbShtplDtlsListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiamem.MmbShtplDtlsListInqReq))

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
