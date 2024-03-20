package mafiapubapi

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlpubmafiacart "bcapi/com/bizmodels/pubmafia/cart"
	"bcapi/com/bizservice/bizpubmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

// AllCartPostListInq : CART-01-004 전체 카르텔 게시물 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func AllCartPostListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := bmlmafiamem.MmbInfo{
		ReqPathTail:  utility.GetTail(c.FullPath(), "/"),
		ReqId:        "",
		SessionToken: "",
		CntnDvCd:     bcnmafiamem.CntnDvMblWeb,
		MbleOsCd:     bcnmafiamem.MblOsAnd,
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiacart.AllCartPostListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(app.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizpubmafiaservice.AllCartPostListInq(db, &mmbInfo, reqInfo.D.(*bmlpubmafiacart.AllCartPostListInqReq))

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

// CartInfoInqReq :  CART-04-001 카르텔 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := bmlmafiamem.MmbInfo{
		ReqPathTail:  utility.GetTail(c.FullPath(), "/"),
		ReqId:        "",
		SessionToken: "",
		CntnDvCd:     bcnmafiamem.CntnDvMblWeb,
		MbleOsCd:     bcnmafiamem.MblOsAnd,
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiacart.CartInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(app.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizpubmafiaservice.CartInfoInq(db, &mmbInfo, reqInfo.D.(*bmlpubmafiacart.CartInfoInqReq))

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

// PostInfoInqReq : CART-17-002	게시물  정보  조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PostInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := bmlmafiamem.MmbInfo{
		ReqPathTail:  utility.GetTail(c.FullPath(), "/"),
		ReqId:        "",
		SessionToken: "",
		CntnDvCd:     bcnmafiamem.CntnDvMblWeb,
		MbleOsCd:     bcnmafiamem.MblOsAnd,
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiacart.PostInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(app.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizpubmafiaservice.PostInfoInq(db, &mmbInfo, reqInfo.D.(*bmlpubmafiacart.PostInfoInqReq))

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
