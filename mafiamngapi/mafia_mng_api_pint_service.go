package mafiamngapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngpint "bcapi/com/bizmodels/mafiamng/mngpint"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

// PintChagPmtListInqReq : 포인트 충전 결제 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param admin_no body string  true "mafia admin number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintChagPmtListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngpint.PintChagPmtListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, resp := bizmafiamngservice.PintChagPmtListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngpint.PintChagPmtListReq))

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

// PintChagPmtDtlsInqReq : 포인트 충전 결제 상세 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param admin_no body string  true "mafia admin number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintChagPmtDtlsInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngpint.PintChagPmtDtlsReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.PintChagPmtDtlsInq(db, admnInfo, reqInfo.D.(*bmlmafiamngpint.PintChagPmtDtlsReq))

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

// PintChagPmtCanReq : 포인트 충전 결제 취소
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param admin_no body string  true "mafia admin number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintChagPmtCanReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngpint.PintChagPmtCanReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.PintChagPmtCan(db, admnInfo, reqInfo.D.(*bmlmafiamngpint.PintChagPmtCanReqInfo))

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
