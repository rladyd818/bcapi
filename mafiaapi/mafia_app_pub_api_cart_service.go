package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

func init() {
}

// RcmdCartListReq : CART-01-001	오픈 카르텔  메인  통합  검색
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func RcmdCartListReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.RcmdCartListReqInfo)}

		// 요청 파라미터를 구조체에 매핑 bindjson
		if err := c.BindJSON(&reqInfo); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		resultFlag, errCd, errMsg, reply := bizmafiaservice.RcmdCartList(db, reqInfo.D.(*bmlmafiacart.RcmdCartListReqInfo))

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

// UnfyCartSrchReq : CART-01-002 통합 카르텔 검색
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func UnfyCartSrchReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.UnfyCartSrchReqInfo)}

		// 요청 파라미터를 구조체에 매핑
		if err := c.BindJSON(&reqInfo); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		resultFlag, errCd, errMsg, reply := bizmafiaservice.UnfyCartSrch(db, reqInfo.D.(*bmlmafiacart.UnfyCartSrchReqInfo))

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

//// CartSscrpPlanReq : CART-02-001 오픈
//// @Summary :
//// @Description
//// @Accept  json
//// @Produce  json
//// @Param mmb_no body string true "회원번호"
//// @Success 200 {object} object "응답"
//// @Failure 400 {string} string "http status 400"
//func CartSscrpPlanReq(c *gin.Context) {
//	db := c.MustGet("db").(*gorm.DB)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//		var (
//			// fileKey string
//			req   bmlmafiacart.PubUnfyCartSrchReqInfo
//			reply bmlmafiacart.PubUnfyCartSrchReply
//		)
//
//		// 요청 파라미터를 구조체에 매핑
//		if err := c.ShouldBindQuery(&req); err != nil {
//			c.JSON(400, gin.H{
//				"error": err.Error(),
//			})
//			return
//		}
//
//		resultFlag, errCd, errMsg, reply := bizmafiaservice.PubCartSscrpPlan(db, &mmbInfo, req)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				bcncommon.CommonResultD:   reply,
//			})
//			return
//		} else {
//			// 오류 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
//			})
//			return
//		}
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//	}
//}

//
//// pubPostDtlsReq : CART-01-002 오픈 통합 카르텔 검색
//// @Summary :
//// @Description
//// @Accept  json
//// @Produce  json
//// @Param mmb_no body string true "회원번호"
//// @Success 200 {object} object "응답"
//// @Failure 400 {string} string "http status 400"
//func pubPostDtlsReq(c *gin.Context) {
//	db := c.MustGet("db").(*gorm.DB)
//	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//		var (
//			// fileKey string
//			req   bmlmafiacart.PubUnfyCartSrchReqInfo
//			reply bmlmafiacart.PubUnfyCartSrchReply
//		)
//
//		// 요청 파라미터를 구조체에 매핑
//		if err := c.ShouldBindQuery(&req); err != nil {
//			c.JSON(400, gin.H{
//				"error": err.Error(),
//			})
//			return
//		}
//
//		resultFlag, errCd, errMsg, reply := bizmafiaservice.PubPostDtls(db, &mmbInfo, req)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				bcncommon.CommonResultD:   reply,
//			})
//			return
//		} else {
//			// 오류 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
//			})
//			return
//		}
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//	}
//}
