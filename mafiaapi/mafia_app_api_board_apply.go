package mafiaapi

import (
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
		rsltD := bizmafiaservice.BoardInfoInquiry(db)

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
		rsltD := bizmafiaservice.BoardCommentListInquiry(db)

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
		rsltD := bizmafiaservice.BoardTypeInfoInquiry(db)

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
		rsltD := bizmafiaservice.BoardRegRequest(db)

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
		rsltD := bizmafiaservice.BoardChangeRequest(db)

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
		rsltD := bizmafiaservice.BoardDeleteRequest(db)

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
		rsltD := bizmafiaservice.BoardCommentRegRequest(db)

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
		rsltD := bizmafiaservice.BoardCommentChangeRequest(db)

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
		rsltD := bizmafiaservice.BoardCommentDeleteRequest(db)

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
		rsltD := bizmafiaservice.BoardCommentDeclarationReasonListInquiry(db)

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
		rsltD := bizmafiaservice.BoardCommentDeclarationRequest(db)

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
		rsltD := bizmafiaservice.BoardVoteInfoRegRequest(db)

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
		rsltD := bizmafiaservice.BoardVoteInfoChangeRequest(db)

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
		rsltD := bizmafiaservice.BoardVoteItemInfoChangeRequest(db)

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
		rsltD := bizmafiaservice.BoardVoteInfoDeleteRequest(db)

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
		rsltD := bizmafiaservice.BoardVoteInfoInquiry(db)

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
		rsltD := bizmafiaservice.BoardSympatyRegRequest(db)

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
		rsltD := bizmafiaservice.BoardSympatyDeleteRequest(db)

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
		rsltD := bizmafiaservice.BoardSympatyListInquiry(db)

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
