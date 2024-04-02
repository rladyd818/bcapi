package pubmafiaapi

import (
	"bcapi/app"
	"net/http"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlpubmafiavtg "bcapi/com/bizmodels/pubmafia/vtg"
	bizpubmafiaservice "bcapi/com/bizservice/bizpubmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CartVotBrdListInqReq : VTG-01-001 카르텔 투표 게시판 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotBrdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiavtg.CartVotBrdListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(app.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizpubmafiaservice.CartVotBrdListInq(db, &mmbInfo, reqInfo.D.(*bmlpubmafiavtg.CartVotBrdListInqReq))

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

// CartVotBrdDtlsInq : VTG-01-006 카르텔 투표 게시판 상세 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotBrdDtlsInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiavtg.CartVotBrdDtlsInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(app.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizpubmafiaservice.CartVotBrdDtlsInq(db, &mmbInfo, reqInfo.D.(*bmlpubmafiavtg.CartVotBrdDtlsInqReq))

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

// CartVotBrdPrgrListInq : VTG-03-001 카르텔 투표 게시판 진행 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotBrdPrgrListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiavtg.CartVotBrdPrgrListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(app.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizpubmafiaservice.CartVotBrdPrgrListInq(db, &mmbInfo, reqInfo.D.(*bmlpubmafiavtg.CartVotBrdPrgrListInqReq))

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

// CartVotBrdEndListInq : VTG-03-002 카르텔 투표 게시판 종료 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotBrdEndListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiavtg.CartVotBrdEndListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(app.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizpubmafiaservice.CartVotBrdEndListInq(db, &mmbInfo, reqInfo.D.(*bmlpubmafiavtg.CartVotBrdEndListInqReq))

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

// CartVotInfoInq : VTG-03-003 카르텔 투표 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiavtg.CartVotInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(app.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizpubmafiaservice.CartVotInfoInq(db, &mmbInfo, reqInfo.D.(*bmlpubmafiavtg.CartVotInfoInqReq))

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
