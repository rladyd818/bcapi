package mafiaapi

import (
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafianotice "bcapi/com/bizmodels/mafia/notice"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
)

func init() {
}

// reqNoticemttrsInfoInquiry : 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsInfoInquiry(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsInfoInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsInfoInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsInfoInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsCommentListInquiry : 댓글 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsCommentListInquiry(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsCommentListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsCommentListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsCommentListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsRegRequest : 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsRegRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsRegRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsRegRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsChangeRequest : 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsChangeRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsChangeRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsChangeRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsChangeRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsDeleteRequest : 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsDeleteRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsDeleteRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsDeleteRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsDeleteRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsCommentRegRequest : 댓글 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsCommentRegRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsCommentRegRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsCommentRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsCommentRegRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsCommentChangeRequest : 댓글 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsCommentChangeRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsCommentChangeRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsCommentChangeRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsCommentChangeRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsCommentDeleteRequest : 댓글 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsCommentDeleteRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsCommentDeleteRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsCommentDeleteRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsCommentDeleteRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsVoteInfoRegRequest : 투표 정보 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsVoteInfoRegRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsVoteInfoRegRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsVoteInfoRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsVoteInfoRegRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsVoteInfoChangeRequest : 투표 정보 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsVoteInfoChangeRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsVoteInfoChangeRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsVoteInfoChangeRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsVoteInfoChangeRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsVoteItemInfoChangeRequest : 투표 항목 정보 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsVoteItemInfoChangeRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsVoteItemInfoChangeRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsVoteItemInfoChangeRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsVoteItemInfoChangeRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsVoteInfoDeleteRequest : 투표 정보 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsVoteInfoDeleteRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsVoteInfoDeleteRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsVoteInfoDeleteRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsVoteInfoDeleteRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsVoteInfoInquiry : 투표 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsVoteInfoInquiry(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsVoteInfoInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsVoteInfoInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsVoteInfoInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsSympatyRegRequest : 공감 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsSympatyRegRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsSympatyRegRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsSympatyRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsSympatyRegRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsSympatyDeleteRequest : 공감 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsSympatyDeleteRequest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsSympatyDeleteRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsSympatyDeleteRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsSympatyDeleteRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqNoticemttrsSympatyListInquiry : 공감 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqNoticemttrsSympatyListInquiry(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		c.JSON(http.StatusOK, webAppTokenInfo.ResultH)
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafianotice.ReqNoticemttrsSympatyListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.NoticemttrsSympatyListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafianotice.ReqNoticemttrsSympatyListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
