package mafiaapi

import (
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
)

func init() {
}

// CartUndbosTgtrInqReq : CART-09-001	카르텔  언더보스  대상자  조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
// @Router /service-path [post]
func CartUndbosTgtrInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosTgtrInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔  언더보스  대상자  조회
		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosTgtrInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartUndbosTgtrInqReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartUndbosTgtrInqReq).CartNo,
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

// CartUndbosRegReq : CART-09-002	카르텔 언더보스 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartUndbosRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 등록
		resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosReg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartUndbosRegReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartUndbosRegReq).CartNo,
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

// CartUndbosDisslReq : CART-09-003	카르텔 언더보스 해임 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartUndbosDisslReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosDisslReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 해임
		resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosDissl(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartUndbosDisslReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartUndbosDisslReq).CartNo,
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

// CartUndbosAuthPlcyInqReq : CART-09-004	카르텔 언더보스 권한 정책 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartUndbosAuthPlcyInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosAuthPlcyInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 권한 정책 조회
		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosAuthPlcyInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartUndbosAuthPlcyInqReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartUndbosAuthPlcyInqReq).CartNo,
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

// CartUndbosAuthSaveReq : CART-09-005	카르텔 언더보스 권한 저장
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartUndbosAuthSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosAuthSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 권한 저장
		resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosAuthSave(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartUndbosAuthSaveReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartUndbosAuthSaveReq).CartNo,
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

// PostVotReq : CART-22-001 게시물 투표 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PostVotReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		postVotReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostVotReq)}
		if err := c.BindJSON(&postVotReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 권한 저장
		resultFlag, errCd, errMsg := bizmafiaservice.PostVotReq(db, mmbInfo, postVotReq.D.(*bmlmafiacart.PostVotReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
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

// CartOprTgtrInqReq : CART-09-009 카르텔 운영 대상자 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartOprTgtrInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartOprTgtrInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔  언더보스  대상자  조회
		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartOprTgtrInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartOprTgtrInqReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartOprTgtrInqReq).CartNo,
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

// CartAdminRegReq : CART-09-010 카르텔 운영자 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartAdminRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartAdminRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 등록
		resultFlag, errCd, errMsg, reply := bizmafiaservice.CartAdminReg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartAdminRegReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartAdminRegReq).CartNo,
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

// CartAdminDisslReq : CART-09-011	카르텔 운영자 해임 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartAdminDisslReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartAdminDisslReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 해임
		resultFlag, errCd, errMsg, reply, _ := bizmafiaservice.CartAdminDissl(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartAdminDisslReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartAdminDisslReq).CartNo,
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

// CartAdminAuthPlcyInqReq : CART-09-012	카르텔 운영자 권한 정책 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartAdminAuthPlcyInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartAdminAuthPlcyInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 권한 정책 조회
		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartAdminAuthPlcyInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartAdminAuthPlcyInqReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartAdminAuthPlcyInqReq).CartNo,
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

// CartAdminAuthSaveReq : CART-09-013	카르텔 운영자 권한 저장
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartAdminAuthSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartAdminAuthSaveReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 권한 저장
		resultFlag, errCd, errMsg, reply := bizmafiaservice.CartAdminAuthSave(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartAdminAuthSaveReq))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartAdminAuthSaveReq).CartNo,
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
