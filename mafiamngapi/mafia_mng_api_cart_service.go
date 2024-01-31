package mafiamngapi

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamngcart "bcapi/com/bizmodels/mafiamng/mngcart"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

func init() {
}

// BosListInqReq : 보스 목록 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func BosListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.BosListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.BosListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.BosListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// BosDtlsInfoInqReq : 보스 상세 정보 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func BosDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.BosDtlsInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.BosDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.BosDtlsInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// BosCrdDonaReq : 보스 카드 증여 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func BosCrdDonaReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.BosCrdDonaReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.BosCrdDona(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.BosCrdDonaReq))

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

// BosHoldCrdListInqReq : 보스 보유 카드 목록 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func BosHoldCrdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.BosHoldCrdListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.BosHoldCrdListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.BosHoldCrdListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// BosHoldCrdWthdReq : 보스 보유 카드 회수 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func BosHoldCrdWthdReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.BosHoldCrdWthdReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.BosHoldCrdWthd(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.BosHoldCrdWthdReq))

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

// DonaCrdListInqReq : 증여 카드 목록 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func DonaCrdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.DonaCrdListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.DonaCrdListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.DonaCrdListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// RcmdTgtCartListInqReq : 추천 대상 카르텔 목록 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func RcmdTgtCartListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.RcmdTgtCartListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.RcmdTgtCartListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.RcmdTgtCartListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// RcmdCartListInqReq : 추천 카르텔 목록 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func RcmdCartListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.RcmdCartListInq(db, admnInfo)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// RcmdCartRegReq : 추천 카르텔 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func RcmdCartRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.RcmdCartRegReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.RcmdCartReg(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.RcmdCartRegReqInfo))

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

// RcmdCartDelReq : 추천 카르텔 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func RcmdCartDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.RcmdCartDelReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.RcmdCartDel(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.RcmdCartDelReqInfo))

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

// ComentDclListInqReq : W-MNG-CART-03-001	댓글 신고 목록 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ComentDclListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.ComentDclListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.ComentDclListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.ComentDclListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// ComentDclDtlsInfoInqReq : W-MNG-CART-03-002	댓글 신고 상세정보 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ComentDclDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.ComentDclDtlsInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.ComentDclDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.ComentDclDtlsInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// ComentDclSaveReq : W-MNG-CART-03-003	댓글 신고 저장 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ComentDclSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.ComentDclSaveReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.ComentDclSave(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.ComentDclSaveReqInfo))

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

// CartRegReq : CART-21-003 카르텔 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		cartRegReq := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.CartRegReq)}
		if err := c.BindJSON(&cartRegReq); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// 카르텔 등록
		resultFlag, errCd, errMsg, cartRegReply := bizmafiamngservice.CartReg(db, admnInfo, cartRegReq.D.(*bmlmafiamngcart.CartRegReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   cartRegReply,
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

// PostDclListInqReq : 게시물 신고 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PostDclListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.PostDclListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.PostDclListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.PostDclListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// PostDclDtlsInfoInqReq : 게시물 신고 상세 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PostDclDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.PostDclDtlsInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.PostDclDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.PostDclDtlsInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// CartOpenReqListInqReq : 카르텔 개설 요청 목록 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartOpenReqListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.CartOpenReqListReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartOpenReqListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.CartOpenReqListReqInfo))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// CartOpenReqDtlsInfoInqReq : 카르텔 개설 요청 상세정보 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartOpenReqDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.CartOpenReqDtlsInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartOpenReqDtlsInfoInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.CartOpenReqDtlsInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

// CartOpenReqSaveReq : 카르텔 개설 요청 저장 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartOpenReqSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.CartOpenReqSaveReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.CartOpenReqSave(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.CartOpenReqSaveReqInfo))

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

// CartOpenReqProcReq : 카르텔 개설 요청 처리 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartOpenReqProcReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.CartOpenReqProcReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.CartOpenReqProc(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.CartOpenReqProcReqInfo))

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

// CartOpenReqNewRegReq : 카르텔 개설 요청 신규 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartOpenReqNewRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcart.CartOpenNewRegReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.CartOpenReqNewReg(db, admnInfo, reqInfo.D.(*bmlmafiamngcart.CartOpenNewRegReq))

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
