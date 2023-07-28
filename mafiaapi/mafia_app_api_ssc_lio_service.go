package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

// sscrpPostApndFileDnld : "SSC-02-006	구독 게시물 첨부파일 다운로드 - 파일 스트림"
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func sscrpPostApndFileDnld(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostApndFileDnldReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiaservice.SscrpPostApndFileDnld(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostApndFileDnldReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			// c.JSON(http.StatusOK, gin.H{
			// 	bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			// })
			c.Status(http.StatusOK)
			c.Header("Content-Type", "image/jpeg")
			c.Writer.Write(ret)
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
