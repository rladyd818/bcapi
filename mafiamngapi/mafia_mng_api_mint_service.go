package mafiamngapi

// "net/http"

// "github.com/gin-gonic/gin"
// "gorm.io/gorm"

// bcncommon "bcapi/com/bizconst/common"
// bmlcommon "bcapi/com/bizmodels/common"
// bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
// "bcapi/com/bizservice/bizmafiamngservice"
// "bcapi/lib/utility"

// var (
// 	useConfig = utility.GetConfig()
// )

func init() {
}

// ScrnBascInfoInqReq : 화면 기준정보 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
// func ScrnBascInfoInqReq(c *gin.Context) {
// 	db := c.MustGet("db").(*gorm.DB)

// 	// API 버전 1.0.0 처리
// 	switch c.Request.Header.Get(bcncommon.HeaderV) {
// 	case bcncommon.V100:

// 		// 요청정보
// 		scrnBascInfoReq := bmlcommon.WrapRequestD{D: new(bmlmafiamngcommon.ScrnBascInfoReq)}

// 		// json 요청정보 바인딩
// 		if err := c.BindJSON(&scrnBascInfoReq); err != nil {
// 			c.AbortWithStatus(400)
// 			return
// 		}

// 		// 화면 기존 정보 조회
// 		scrnBascInfoReply, resultFlag, errCd, errMsg := bizmafiamngservice.ScrnBascInfoInq(db, scrnBascInfoReq.D.(*bmlmafiamngcommon.ScrnBascInfoReq))

// 		// 정상 처리 및 오류 정보 회신
// 		if resultFlag {
// 			// 정상 회신
// 			c.JSON(http.StatusOK, gin.H{
// 				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
// 				bcncommon.CommonResultD:   scrnBascInfoReply,
// 			})
// 			return
// 		} else {
// 			// 오류 회신
// 			c.JSON(http.StatusOK, gin.H{
// 				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
// 				bcncommon.CommonResultD:   "",
// 			})
// 			return
// 		}
// 	default:
// 		// 오류 회신 : 400 오류
// 		c.AbortWithStatus(400)
// 		return
// 	}
// }
