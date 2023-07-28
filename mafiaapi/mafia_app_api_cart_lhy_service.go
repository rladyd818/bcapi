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
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartUndbosRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		cartUndbosRegReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosRegReq)}
		if err := c.BindJSON(&cartUndbosRegReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 등록
		resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosReg(db, mmbInfo, cartUndbosRegReq.D.(*bmlmafiacart.CartUndbosRegReq))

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

		cartUndbosDisslReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosDisslReq)}
		if err := c.BindJSON(&cartUndbosDisslReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 해임
		resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosDissl(db, mmbInfo, cartUndbosDisslReq.D.(*bmlmafiacart.CartUndbosDisslReq))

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

		cartUndbosAuthPlcyInqReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosAuthPlcyInqReq)}
		if err := c.BindJSON(&cartUndbosAuthPlcyInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 권한 정책 조회
		CartUndbosTgtrInqReply, resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosAuthPlcyInq(db, mmbInfo, cartUndbosAuthPlcyInqReq.D.(*bmlmafiacart.CartUndbosAuthPlcyInqReq))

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
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartUndbosAuthSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		cartUndbosAuthSaveReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUndbosAuthSaveReq)}
		if err := c.BindJSON(&cartUndbosAuthSaveReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 권한 저장
		resultFlag, errCd, errMsg := bizmafiaservice.CartUndbosAuthSave(db, mmbInfo, cartUndbosAuthSaveReq.D.(*bmlmafiacart.CartUndbosAuthSaveReq))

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

		cartOprTgtrInqReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartOprTgtrInqReq)}
		if err := c.BindJSON(&cartOprTgtrInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔  언더보스  대상자  조회
		resp, resultFlag, errCd, errMsg := bizmafiaservice.CartOprTgtrInq(db, mmbInfo, cartOprTgtrInqReq.D.(*bmlmafiacart.CartOprTgtrInqReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: cartOprTgtrInqReq.D.(*bmlmafiacart.CartOprTgtrInqReq).CartNo,
			})
		}

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

		cartAdminRegReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartAdminRegReq)}
		if err := c.BindJSON(&cartAdminRegReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 등록
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartAdminReg(db, mmbInfo, cartAdminRegReq.D.(*bmlmafiacart.CartAdminRegReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: cartAdminRegReq.D.(*bmlmafiacart.CartAdminRegReq).CartNo,
			})
		}

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

		cartAdminDisslReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartAdminDisslReq)}
		if err := c.BindJSON(&cartAdminDisslReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 해임
		resultFlag, errCd, errMsg, resp, targetMmbInfo := bizmafiaservice.CartAdminDissl(db, mmbInfo, cartAdminDisslReq.D.(*bmlmafiacart.CartAdminDisslReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &targetMmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  targetMmbInfo.MmbNo,
				CartNo: cartAdminDisslReq.D.(*bmlmafiacart.CartAdminDisslReq).CartNo,
			})
		}

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

		cartAdminAuthPlcyInqReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartAdminAuthPlcyInqReq)}
		if err := c.BindJSON(&cartAdminAuthPlcyInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 권한 정책 조회
		resp, resultFlag, errCd, errMsg := bizmafiaservice.CartAdminAuthPlcyInq(db, mmbInfo, cartAdminAuthPlcyInqReq.D.(*bmlmafiacart.CartAdminAuthPlcyInqReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: cartAdminAuthPlcyInqReq.D.(*bmlmafiacart.CartAdminAuthPlcyInqReq).CartNo,
			})
		}

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

		cartAdminAuthSaveReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartAdminAuthSaveReq)}
		if err := c.BindJSON(&cartAdminAuthSaveReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 카르텔 언더보스 권한 저장
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartAdminAuthSave(db, mmbInfo, cartAdminAuthSaveReq.D.(*bmlmafiacart.CartAdminAuthSaveReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: cartAdminAuthSaveReq.D.(*bmlmafiacart.CartAdminAuthSaveReq).CartNo,
			})
		}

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
