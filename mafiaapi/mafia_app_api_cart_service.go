package mafiaapi

import (
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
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

// bossListInquiryReq : CART-21-001 보스 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func bossListInquiryReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BossListInquiryReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.BossListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.BossListInquiryReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// CartRegReq : CART-21-003 카르텔 등록 요청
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

// cartlMainInfoInquiryReq : CART-02-001 카르텔 메인 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlMainInfoInquiryReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlMainInfoInquiryReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlMainInfoInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlMainInfoInquiryReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// recomCartlListInquiryReq : CART-02-002 추천 카르텔 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func recomCartlListInquiryReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.RecomCartlListInquiryReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.RecomCartlListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.RecomCartlListInquiryReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlMainEntryRequestReq : CART-02-003 카르텔 가입 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlMainEntryRequestReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlMainEntryRequestReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlMainEntryRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlMainEntryRequestReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlInfoInquiryReq :  CART-03-001 카르텔 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlInfoInquiryReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlInfoInquiryReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlInfoInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlInfoInquiryReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postListInquiryReq : CART-03-002 게시글 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func postListInquiryReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostListInquiryReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.PostListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.PostListInquiryReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// commentListInquiryReq : CART-03-003 댓글 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func commentListInquiryReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CommentListInquiryReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CommentListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CommentListInquiryReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlMenuInquiryReq : CART-03-004 카르텔 메뉴 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlMenuInquiryReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlMenuInquiryReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlMenuInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlMenuInquiryReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlMenuBookmarkRegRequestReq : CART-03-005 카르텔 메뉴 즐겨찾기 등록/해제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlMenuBookmarkRegRequestReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlMenuBookmarkRegRequestReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlMenuBookmarkRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlMenuBookmarkRegRequestReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlInvitationMemberListInquiryReq :  CART-04-001 카르텔 초대 회원 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlInvitationMemberListInquiryReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlInvitationMemberListInquiryReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlInvitationMemberListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlInvitationMemberListInquiryReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlInvitationRequestReq : CART-04-002 카르텔 초대 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlInvitationRequestReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlInvitationRequestReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlInvitationRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlInvitationRequestReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlBoardListInquiryReq : CART-11-001 게시판 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlBoardListInquiryReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlBoardListInquiryReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlBoardListInquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlBoardListInquiryReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlBoardRegRequestReq : CART-11-002 게시판 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlBoardRegRequestReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlBoardRegRequestReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlBoardRegRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlBoardRegRequestReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlBoardChangeRequestReq : CART-11-003 게시판 수정 오청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlBoardChangeRequestReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlBoardChangeRequestReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlBoardChangeRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlBoardChangeRequestReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlBoardDeleteRequestReq : CART-11-004 게시판 삭제 오청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlBoardDeleteRequestReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlBoardDeleteRequestReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlBoardDeleteRequest(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlBoardDeleteRequestReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartlBoardauthoritypolicyinquiryReq : CART-11-005 게시판 권한 정책 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cartlBoardauthoritypolicyinquiryReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 세션토큰 체크
	webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
	if !webAppTokenInfo.TokenCheck {
		return
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartlBoardauthoritypolicyinquiryReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		rsltD := bizmafiaservice.CartlBoardauthoritypolicyinquiry(db, webAppTokenInfo.TokenInfo, reqInfo.D.(*bmlmafiacart.CartlBoardauthoritypolicyinquiryReq))

		c.JSON(http.StatusOK, rsltD)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// ApvWatgMmbListInqReq : 승인대기회원목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func ApvWatgMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.ApvWatgMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, apvWatgMmbList := bizmafiaservice.ApvWatgMmbListInq(db, mmbInfo, reqInfo.D.(*bmlmafiamem.ApvWatgMmbListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   apvWatgMmbList,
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

// CartMmbListInqReq : 카르텔회원목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func CartMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.CartMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, cartMmbList := bizmafiaservice.CartMmbListInq(db, mmbInfo, reqInfo.D.(*bmlmafiamem.CartMmbListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   cartMmbList,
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

// MmbApvReq : 회원승인요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func MmbApvReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.MmbApvInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.MmbApv(db, mmbInfo, reqInfo.D.(*bmlmafiamem.MmbApvInfoReq))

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

// MmbApvDelReq : 회원승인삭제요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func MmbApvDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.MmbApvDelInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.MmbApvDel(db, mmbInfo, reqInfo.D.(*bmlmafiamem.MmbApvDelInfoReq))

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

// MmbStopReq : 회원정지요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func MmbStopReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.MmbStopInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.MmbStop(db, mmbInfo, reqInfo.D.(*bmlmafiamem.MmbStopInfoReq))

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

// MmbCmplsWtddtReq : 회원강제탈퇴요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func MmbCmplsWtddtReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.MmbCmplsWtddtInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.MmbCmplsWtddt(db, mmbInfo, reqInfo.D.(*bmlmafiamem.MmbCmplsWtddtInfoReq))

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
