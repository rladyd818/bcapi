package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcomm "bcapi/com/bizmodels/common"
	bmlmafiacomm "bcapi/com/bizmodels/mafia/common"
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
// reqMembersTipList
// @Summary :
// @Description DB에 있는 회원 약관을 조회. 약관 텍스트는 파일로 저장되어 있음.
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqMembersTipList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		rsltD := bizmafiaservice.MembersTipList(db)

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// MEM-02-001 소셜 인증 요청
// reqSocialCertfc
// @Summary :
// @Description 회원가입시 소셜 인증 요청. 소셜 인증 후 회원을 등록(DB insert)
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqSocialCertfc(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	tokenInfo := bmlmafiacomm.WebAppTokenInfo{}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcomm.WrapRequestD{D: new(bmlmafiamem.ReqSocCertInfo)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.SocialCertfc(c, db, tokenInfo, reqInfo.D.(*bmlmafiamem.ReqSocCertInfo))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// MEM-03-001 SMS 본인인증 정보 요청
// reqSmsSelfCertfcInfo
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqSmsSelfCertfcInfo(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	tokenInfo := bmlmafiacomm.WebAppTokenInfo{}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcomm.WrapRequestD{D: new(bmlmafiamem.ReqSmsSelfCertfcInfo)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.SmsSelfCertfcInfo(db, tokenInfo, reqInfo.D.(*bmlmafiamem.ReqSmsSelfCertfcInfo))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// MEM-03-003 SMS 본인인증 결과 확인 요청
// reqSmsSelfCertfcResultConfirmation
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqSmsSelfCertfcResultConfirmation(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	tokenInfo := bmlmafiacomm.WebAppTokenInfo{}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcomm.WrapRequestD{D: new(bmlmafiamem.ReqSmsSelfCertfcResultConfirmation)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.SmsSelfCertfcResultConfirmation(db, tokenInfo, reqInfo.D.(*bmlmafiamem.ReqSmsSelfCertfcResultConfirmation))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// MEM-04-001 관심분야 저장 요청
// reqConcernSphereSave
// @Summary :
// @Description 회원 가입시 설정하는 관심분야를 저장하도록 요청
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqConcernSphereSave(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	tokenInfo := bmlmafiacomm.WebAppTokenInfo{}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcomm.WrapRequestD{D: new(bmlmafiamem.ReqCncrnSphrSave)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		// TODO 회원등록번호로 해당 회원을 찾아야 하는데, 요청시 회원등록번호를 보내주지 않고 세션에 담긴 회원등록번호를 사용해야 함. 세션으로부터 회원등록번호를 reqInfo에 담는 로직 추가해야 함.

		rsltD := bizmafiaservice.SaveConcernSphere(db, tokenInfo, reqInfo.D.(*bmlmafiamem.ReqCncrnSphrSave))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// MEM-04-002 닉네임 저장 요청
// reqNicknameSave
// @Summary :
// @Description 회원 가입시 닉네임을 저장
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNicknameSave(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	tokenInfo := bmlmafiacomm.WebAppTokenInfo{}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcomm.WrapRequestD{D: new(bmlmafiamem.ReqNicknameSave)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		// TODO 회원등록번호로 해당 회원을 찾아야 하는데, 요청시 회원등록번호를 보내주지 않고 세션에 담긴 회원등록번호를 사용해야 함. 세션으로부터 회원등록번호를 reqInfo에 담는 로직 추가해야 함.

		rsltD := bizmafiaservice.NicknameSave(db, tokenInfo, reqInfo.D.(*bmlmafiamem.ReqNicknameSave))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// MEM-04-003 핀번호 저장 요청
// reqPinNumberSave
// @Summary :
// @Description 회원 가입시 핀번호를 저장
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqPinNumberSave(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	tokenInfo := bmlmafiacomm.WebAppTokenInfo{}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcomm.WrapRequestD{D: new(bmlmafiamem.ReqPinNumberSave)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		// TODO 회원등록번호로 해당 회원을 찾아야 하는데, 요청시 회원등록번호를 보내주지 않고 세션에 담긴 회원등록번호를 사용해야 함. 세션으로부터 회원등록번호를 reqInfo에 담는 로직 추가해야 함.

		rsltD := bizmafiaservice.PinNumberSave(db, tokenInfo, reqInfo.D.(*bmlmafiamem.ReqPinNumberSave))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// MEM-05-001 로그인 소셜 인증 요청
// reqLoginSocialCertfc
// @Summary :
// @Description 기가입회원의 로그인. 소셜 인증 요청.
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqLoginSocialCertfc(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	tokenInfo := bmlmafiacomm.WebAppTokenInfo{}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcomm.WrapRequestD{D: new(bmlmafiamem.ReqLoginSocialCertfc)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.LoginSocialCertfc(c, db, tokenInfo, reqInfo.D.(*bmlmafiamem.ReqLoginSocialCertfc))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// MEM-05-002 로그인 핀번호 확인 요청
// reqLoginPinNumberConfirmation
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqLoginPinNumberConfirmation(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	tokenInfo := bmlmafiacomm.WebAppTokenInfo{}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcomm.WrapRequestD{D: new(bmlmafiamem.ReqLoginPinNumberConfirmation)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.LoginPinNumberConfirmation(db, tokenInfo, reqInfo.D.(*bmlmafiamem.ReqLoginPinNumberConfirmation))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
