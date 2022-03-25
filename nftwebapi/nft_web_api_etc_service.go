package nftwebapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlnft "bcapi/com/bizmodels/nft"
	"bcapi/com/bizservice/biznftservice"
	"bcapi/lib/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 패키지 로드시 초기화
func init() {

}

// Test : FAQ 등록 요청
// @Summary FAQ 등록
// @Description FAQ table db data 등록
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func Test(c *gin.Context) {

	db := c.MustGet("db").(*gorm.DB) // db 연결

	// //// 토큰 체크
	// var webAppTokenInfo bmlcommon.WebAppTokenInfo
	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA))
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		var faqRegReq bmlnft.FaqRegReq // 요청정보

		// json 요청정보 바인딩
		if err := c.BindJSON(&faqRegReq); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// FAQ 등록 정보 체크
		if len(faqRegReq.Title) > 0 {

			// 시세조회
			resultFlag, errCd, errMsg := biznftservice.Test(db)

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

		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100001, bcncommon.E000100001Msg),
			})
			return
		}

	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
