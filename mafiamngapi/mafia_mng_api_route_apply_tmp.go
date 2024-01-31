// 소셜 인증 개발 완료 후 삭제할 파일
package mafiamngapi

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamngtmp "bcapi/com/bizmodels/mafiamng/mngtmp"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

func MafiaMngAPIApplyRoutesTmp(r *gin.RouterGroup) {

	var mafiaMiddleware utility.RequestInfo

	// token
	rgAthctknAPIs := r.Group("/tmp").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAthctknAPIs.POST("/chgsstm", changeSessionExpireTime) // 토큰만료시간 설정(초)
	}
}

// changeSessionExpireTime 토큰만료시간 설정(초)
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func changeSessionExpireTime(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngtmp.ChangeSessionExpireTimeReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiamngservice.ChangeSessionExpireTime(db, reqInfo.D.(*bmlmafiamngtmp.ChangeSessionExpireTimeReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg),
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
