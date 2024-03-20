package mafiapubapi

import (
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
)

func init() {
}

// RcmdCartListInqReq : CART-01-001 추천 카르텔 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func RcmdCartListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiacart.RcmdCartListReqInfo)}

		// 요청 파라미터를 구조체에 매핑 bindjson
		if err := c.BindJSON(&reqInfo); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		resultFlag, errCd, errMsg, reply := bizpubmafiaservice.RcmdCartListInq(db, reqInfo.D.(*bmlpubmafiacart.RcmdCartListReqInfo))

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

// AllCartListInqReq : CART-01-003 전체 카르텔 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func AllCartListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiacart.AllCartListReqInfo)}

		// 요청 파라미터를 구조체에 매핑
		if err := c.BindJSON(&reqInfo); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		resultFlag, errCd, errMsg, reply := bizpubmafiaservice.AllCartListInq(db, reqInfo.D.(*bmlpubmafiacart.AllCartListReqInfo))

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

// CartSscrpPosbPlanListInqReq : SSC-06-003 카르텔 구독 가능 플랜 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSscrpPosbPlanListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiacart.CartSscrpPosbPlanListInq)}

		// 요청 파라미터를 구조체에 매핑
		if err := c.BindJSON(&reqInfo); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		resultFlag, errCd, errMsg, reply := bizpubmafiaservice.CartSscrpPosbPlanListInq(db, reqInfo.D.(*bmlpubmafiacart.CartSscrpPosbPlanListInq))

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

// ShtplPostListInqReq : CART-03-004 숏플 게시물 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ShtplPostListInqReq(c *gin.Context) {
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiacart.ShtplPostListInq)}

		// 요청 파라미터를 구조체에 매핑
		if err := c.BindJSON(&reqInfo); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		resultFlag, errCd, errMsg, reply := bizpubmafiaservice.ShtplPostListInq(db, &mmbInfo, reqInfo.D.(*bmlpubmafiacart.ShtplPostListInq))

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
