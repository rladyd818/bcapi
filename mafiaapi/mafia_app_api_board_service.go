package mafiaapi

import (
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiaboard "bcapi/com/bizmodels/mafia/board"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
)

func init() {
}

// reqBoardInfoInquiry : 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardInfoInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardInfoInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardInfoInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardInfoInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardCommentListInquiry : 댓글 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardCommentListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardCommentListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardCommentListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardCommentListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardTypeInfoInquiry : 유형 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardTypeInfoInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardTypeInfoInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardTypeInfoInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardTypeInfoInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardRegRequest : 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardRegRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardRegRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardRegRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardChangeRequest : 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardChangeRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardChangeRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardChangeRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardChangeRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardDeleteRequest : 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardDeleteRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardDeleteRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardDeleteRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardDeleteRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardCommentRegRequest : 댓글 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardCommentRegRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardCommentRegRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardCommentRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardCommentRegRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardCommentChangeRequest : 댓글 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardCommentChangeRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardCommentChangeRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardCommentChangeRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardCommentChangeRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardCommentDeleteRequest : 댓글 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardCommentDeleteRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardCommentDeleteRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardCommentDeleteRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardCommentDeleteRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardCommentDeclarationReasonListInquiry : 댓글 신고 사유 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardCommentDeclarationReasonListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardCommentDeclarationReasonListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardCommentDeclarationReasonListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardCommentDeclarationReasonListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardCommentDeclarationRequest : 댓글 신고 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardCommentDeclarationRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardCommentDeclarationRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardCommentDeclarationRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardCommentDeclarationRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardVoteInfoRegRequest : 투표 정보 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardVoteInfoRegRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardVoteInfoRegRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardVoteInfoRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardVoteInfoRegRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardVoteInfoChangeRequest : 투표 정보 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardVoteInfoChangeRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardVoteInfoChangeRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardVoteInfoChangeRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardVoteInfoChangeRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardVoteItemInfoChangeRequest : 투표 항목 정보 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardVoteItemInfoChangeRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardVoteItemInfoChangeRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardVoteItemInfoChangeRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardVoteItemInfoChangeRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardVoteInfoDeleteRequest : 투표 정보 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardVoteInfoDeleteRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardVoteInfoDeleteRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardVoteInfoDeleteRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardVoteInfoDeleteRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardVoteInfoInquiry : 투표 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardVoteInfoInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardVoteInfoInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardVoteInfoInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardVoteInfoInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardSympatyRegRequest : 공감 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardSympatyRegRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardSympatyRegRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardSympatyRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardSympatyRegRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardSympatyDeleteRequest : 공감 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardSympatyDeleteRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardSympatyDeleteRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardSympatyDeleteRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardSympatyDeleteRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqBoardSympatyListInquiry : 공감 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBoardSympatyListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaboard.ReqBoardSympatyListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BoardSympatyListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiaboard.ReqBoardSympatyListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
