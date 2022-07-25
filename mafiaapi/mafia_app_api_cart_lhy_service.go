package mafiaapi

import (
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
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func CartUndbosTgtrInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		cartUndbosTgtrInqReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosTgtrInqReq)}
		if err := c.BindJSON(&cartUndbosTgtrInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔  언더보스  대상자  조회
		CartUndbosTgtrInqReply, resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosTgtrInq(db, mmbInfo, cartUndbosTgtrInqReq.D.(*bmlmafiacart.CartUndbosTgtrInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   CartUndbosTgtrInqReply,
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

// CartUndbosRegReq : CART-09-002	카르텔 언더보스 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func CartUndbosRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		cartUndbosTgtrInqReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosTgtrInqReq)}
		if err := c.BindJSON(&cartUndbosTgtrInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔  언더보스  대상자  조회
		CartUndbosTgtrInqReply, resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosReg(db, mmbInfo, cartUndbosTgtrInqReq.D.(*bmlmafiacart.CartUndbosTgtrInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   CartUndbosTgtrInqReply,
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

// CartUndbosDisslReq : CART-09-003	카르텔 언더보스 해임 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func CartUndbosDisslReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		cartUndbosTgtrInqReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosTgtrInqReq)}
		if err := c.BindJSON(&cartUndbosTgtrInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔  언더보스  대상자  조회
		CartUndbosTgtrInqReply, resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosDissl(db, mmbInfo, cartUndbosTgtrInqReq.D.(*bmlmafiacart.CartUndbosTgtrInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   CartUndbosTgtrInqReply,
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

// CartUndbosAuthPlcyInqReq : CART-09-004	카르텔 언더보스 권한 정책 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func CartUndbosAuthPlcyInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		cartUndbosTgtrInqReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosTgtrInqReq)}
		if err := c.BindJSON(&cartUndbosTgtrInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔  언더보스  대상자  조회
		CartUndbosTgtrInqReply, resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosAuthPlcyInq(db, mmbInfo, cartUndbosTgtrInqReq.D.(*bmlmafiacart.CartUndbosTgtrInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   CartUndbosTgtrInqReply,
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

// CartUndbosAuthSaveReq : CART-09-005	카르텔 언더보스 권한 저장
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func CartUndbosAuthSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		cartUndbosTgtrInqReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosTgtrInqReq)}
		if err := c.BindJSON(&cartUndbosTgtrInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔  언더보스  대상자  조회
		CartUndbosTgtrInqReply, resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosAuthSave(db, mmbInfo, cartUndbosTgtrInqReq.D.(*bmlmafiacart.CartUndbosTgtrInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   CartUndbosTgtrInqReply,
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
