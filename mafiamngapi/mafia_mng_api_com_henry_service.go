package mafiamngapi

import (
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"
)

func init() {
}

// brdListInqReq : W-MNG-COM-01-004	게시판 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func brdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcommon.BrdListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		// 로그인 처리
		reply, resultFlag, errCd, errMsg := bizmafiamngservice.BrdListInq(db, admnInfo, reqInfo.D.(*bmlmafiamngcommon.BrdListInqReq))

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
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
