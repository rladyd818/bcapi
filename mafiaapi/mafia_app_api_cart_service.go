package mafiaapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
)

func init() {
}

// reqBossListInquiry : 보스 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqBossListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqBossListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BossListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqBossListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlConcernListInquiry : 카르텔 관심사 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlConcernListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlConcernListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlConcernListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlConcernListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// CartRegReq : 카르텔 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func CartRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// 세션토큰 체크
	if !tokenCheck {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		cartRegReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartRegReq)}
		if err := c.BindJSON(&cartRegReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 등록
		resultFlag, errCd, errMsg := bizmafiaservice.CartReg(db, tokenInfo, cartRegReq.D.(*bmlmafiacart.CartRegReq))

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

// reqCartlOpenApprovalProcess : 카르텔 개설 승인 처리
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlOpenApprovalProcess(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlOpenApprovalProcess)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlOpenApprovalProcess(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlOpenApprovalProcess))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlMainInfoInquiry : 카르텔 메인 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlMainInfoInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlMainInfoInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlMainInfoInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlMainInfoInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqRecomCartlListInquiry : 추천 카르텔 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqRecomCartlListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqRecomCartlListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.RecomCartlListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqRecomCartlListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlMainEntryRequest : 카르텔 가입 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlMainEntryRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlMainEntryRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlMainEntryRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlMainEntryRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlInfoInquiry : 카르텔 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlInfoInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlInfoInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlInfoInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlInfoInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqPostListInquiry : 게시글 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqPostListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqPostListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.PostListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqPostListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCommentListInquiry : 댓글 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCommentListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCommentListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CommentListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCommentListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlMenuInquiry : 카르텔 메뉴 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlMenuInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlMenuInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlMenuInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlMenuInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlMenuBookmarkRegRequest : 카르텔 메뉴 즐겨찾기 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlMenuBookmarkRegRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlMenuBookmarkRegRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlMenuBookmarkRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlMenuBookmarkRegRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlMenuBookmarkReleaseRequest : 카르텔 메뉴 즐겨찾기 해제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlMenuBookmarkReleaseRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlMenuBookmarkReleaseRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlMenuBookmarkReleaseRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlMenuBookmarkReleaseRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlDetilMainSearchInfoInquiry : 카르텔 상세 메인 검색 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlDetilMainSearchInfoInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlDetilMainSearchInfoInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlDetilMainSearchInfoInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlDetilMainSearchInfoInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqPostSearchListInquiry : 게시글 검색 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqPostSearchListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqPostSearchListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.PostSearchListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqPostSearchListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlEntryRequest : 카르텔 가입 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlEntryRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlEntryRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlEntryRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlEntryRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlInvitationMemberListInquiry : 카르텔 초대 맴버 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlInvitationMemberListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlInvitationMemberListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlInvitationMemberListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlInvitationMemberListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlInvitationRequest : 카르텔 초대 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlInvitationRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlInvitationRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlInvitationRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlInvitationRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlBoardListInquiry : 게시판 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlBoardListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlBoardListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlBoardListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlBoardListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlBoardAuthorityListInquiry : 게시판 권한 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlBoardAuthorityListInquiry(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlBoardAuthorityListInquiry)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlBoardAuthorityListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlBoardAuthorityListInquiry))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlBoardRegRequest : 게시판 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlBoardRegRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlBoardRegRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlBoardRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlBoardRegRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlBoardChangeRequest : 게시판 수정 오청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlBoardChangeRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlBoardChangeRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlBoardChangeRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlBoardChangeRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// reqCartlBoardDeleteRequest : 게시판 삭제 오청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func reqCartlBoardDeleteRequest(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ReqCartlBoardDeleteRequest)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.DfltRspns("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlBoardDeleteRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.ReqCartlBoardDeleteRequest))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
