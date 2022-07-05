package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {
}

// MEM-01-001 회원 약관 목록 조회
// membersTipListReq
// @Summary :
// @Description DB에 있는 회원 약관을 조회. 약관 텍스트는 파일로 저장되어 있음.
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func membersTipListReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		membersTipListReply, resultFlag, errCd, errMsg := bizmafiaservice.MembersTipList(db)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   membersTipListReply,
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

// MEM-02-001 소셜 인증 요청
// socialCertfcReq
// @Summary :
// @Description 회원가입시 소셜 인증 요청. 소셜 인증 후 회원을 등록(DB insert)
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func socialCertfcReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰
	webAppTokenInfo := c.MustGet("webAppTokenInfo").(bmlmafiacommon.GetAndCheckWebAppTokenInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.SocialCertfcReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		socialCertfcReply, resultFlag, errCd, errMsg := bizmafiaservice.SocialCertfc(c, db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiamem.SocialCertfcReq))

		utility.PrintLog(bcncommon.SystemLogInfo, "socialCertfcReply", socialCertfcReply)
		utility.PrintLog(bcncommon.SystemLogInfo, "resultFlag", resultFlag)
		utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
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

// MEM-03-001 SMS 본인인증 정보 요청
// smsSelfCertfcInfoReq
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func smsSelfCertfcInfoReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰
	webAppTokenInfo := c.MustGet("webAppTokenInfo").(bmlmafiacommon.GetAndCheckWebAppTokenInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.SmsSelfCertfcInfoReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		smsSelfCertfcInfoReply, resultFlag, errCd, errMsg := bizmafiaservice.SmsSelfCertfcInfo(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiamem.SmsSelfCertfcInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   smsSelfCertfcInfoReply,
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

// MEM-03-003 SMS 본인인증 결과 확인 요청
// smsSelfCertfcResultConfirmationReq
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func smsSelfCertfcResultConfirmationReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰
	webAppTokenInfo := c.MustGet("webAppTokenInfo").(bmlmafiacommon.GetAndCheckWebAppTokenInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.SmsSelfCertfcResultConfirmationReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		smsSelfCertfcResultConfirmationReply, resultFlag, errCd, errMsg := bizmafiaservice.SmsSelfCertfcResultConfirmation(c, db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiamem.SmsSelfCertfcResultConfirmationReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   smsSelfCertfcResultConfirmationReply,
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

// MEM-04-001 관심분야 저장 요청
// concernSphereSaveReq
// @Summary :
// @Description 회원 가입시 설정하는 관심분야를 저장하도록 요청
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func concernSphereSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰
	webAppTokenInfo := c.MustGet("webAppTokenInfo").(bmlmafiacommon.GetAndCheckWebAppTokenInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.CncrnSphrSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		cncrnSphrSaveReply, resultFlag, errCd, errMsg := bizmafiaservice.CncrnSphrSave(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiamem.CncrnSphrSaveReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   cncrnSphrSaveReply,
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

// MEM-04-002 닉네임 저장 요청
// nicknameSaveReq
// @Summary :
// @Description 회원 가입시 닉네임을 저장
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func nicknameSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰
	webAppTokenInfo := c.MustGet("webAppTokenInfo").(bmlmafiacommon.GetAndCheckWebAppTokenInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.NicknameSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// TODO 회원등록번호로 해당 회원을 찾아야 하는데, 요청시 회원등록번호를 보내주지 않고 세션에 담긴 회원등록번호를 사용해야 함. 세션으로부터 회원등록번호를 reqInfo에 담는 로직 추가해야 함.

		nicknameSaveReply, resultFlag, errCd, errMsg := bizmafiaservice.NicknameSave(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiamem.NicknameSaveReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   nicknameSaveReply,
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

// MEM-04-003 핀번호 저장 요청
// pinNumberSaveReq
// @Summary :
// @Description 회원 가입시 핀번호를 저장
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func pinNumberSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰
	webAppTokenInfo := c.MustGet("webAppTokenInfo").(bmlmafiacommon.GetAndCheckWebAppTokenInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.PinNumberSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		pinNumberSaveReply, resultFlag, errCd, errMsg := bizmafiaservice.PinNumberSave(c, db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiamem.PinNumberSaveReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   pinNumberSaveReply,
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

// MEM-05-001 로그인 소셜 인증 요청
// loginSocialCertfcReq
// @Summary :
// @Description 기가입회원의 로그인. 소셜 인증 요청.
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func loginSocialCertfcReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰
	webAppTokenInfo := c.MustGet("webAppTokenInfo").(bmlmafiacommon.GetAndCheckWebAppTokenInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LoginSocialCertfcReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		loginSocialCertfcReply, resultFlag, errCd, errMsg := bizmafiaservice.LoginSocialCertfc(c, db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiamem.LoginSocialCertfcReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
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

// MEM-05-002 로그인 핀번호 확인 요청
// loginPinNumberConfirmationReq
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func loginPinNumberConfirmationReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰
	webAppTokenInfo := c.MustGet("webAppTokenInfo").(bmlmafiacommon.GetAndCheckWebAppTokenInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.LoginPinNumberConfirmationReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		loginPinNumberConfirmationReply, resultFlag, errCd, errMsg := bizmafiaservice.LoginPinNumberConfirmation(c, db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiamem.LoginPinNumberConfirmationReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   loginPinNumberConfirmationReply,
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
