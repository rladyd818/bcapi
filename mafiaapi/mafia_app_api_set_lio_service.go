package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiaset "bcapi/com/bizmodels/mafia/set"
	"bcapi/com/bizservice/bizmafiaservice"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SposSttlPtclListInqReq : 후원 정산 내역 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SposSttlPtclListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaset.SposSttlPtclListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, reply := bizmafiaservice.SposSttlPtclListInq(db, mmbInfo, reqInfo.D.(*bmlmafiaset.SposSttlPtclListInqReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiaset.SposSttlPtclListInqReq).CartNo,
			Reply:        reply,
			ResultFlag:   resultFlag,
			ErrorCode:    errCd,
			ErrorMessage: errMsg,
		})
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// SposSttlDtlsInfoInqReq : 후원 정산 상세 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SposSttlDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaset.SposSttlDtlsInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, reply := bizmafiaservice.SposSttlDtlsInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiaset.SposSttlDtlsInfoInqReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiaset.SposSttlDtlsInfoInqReq).CartNo,
			Reply:        reply,
			ResultFlag:   resultFlag,
			ErrorCode:    errCd,
			ErrorMessage: errMsg,
		})
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// SposSttlApcReq : 후원 정산 신청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SposSttlApcReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaset.SposSttlApcReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, reply := bizmafiaservice.SposSttlApc(db, mmbInfo, reqInfo.D.(*bmlmafiaset.SposSttlApcReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiaset.SposSttlApcReq).CartNo,
			Reply:        reply,
			ResultFlag:   resultFlag,
			ErrorCode:    errCd,
			ErrorMessage: errMsg,
		})
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// SposSttlApcCanReq : 후원 정산 신청 취소
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SposSttlApcCanReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaset.SposSttlApcCanReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg := bizmafiaservice.SposSttlApcCan(db, mmbInfo, reqInfo.D.(*bmlmafiaset.SposSttlApcCanReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiaset.SposSttlApcCanReq).CartNo,
			Reply:        nil,
			ResultFlag:   resultFlag,
			ErrorCode:    errCd,
			ErrorMessage: errMsg,
		})
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
