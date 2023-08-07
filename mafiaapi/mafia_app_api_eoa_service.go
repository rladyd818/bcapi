package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strings"

	bmlmafiaeoa "bcapi/com/bizmodels/mafia/eoa"
)

func init() {
}

// UninCrdMmbTrmsReq : 앱유니온카드회원전송 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func UninCrdMmbTrmsReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 요청정보
	var uninCrdMmbTrmsReqInfo bmlmafiaeoa.UninCrdMmbTrmsReqInfo
	uninCrdMmbTrmsReqInfo.CoopcoNo = strings.TrimSpace(c.Param("copncomnumber"))
	uninCrdMmbTrmsReqInfo.CertTkn = strings.TrimSpace(c.Param("certfctoken"))
	uninCrdMmbTrmsReqInfo.MmbNo = strings.TrimSpace(c.Param("membernumber"))
	uninCrdMmbTrmsReqInfo.CphoneNo = strings.TrimSpace(c.Param("mphonenumber"))
	uninCrdMmbTrmsReqInfo.NftCrdGrdCd = strings.TrimSpace(c.Param("nftcardgradecode"))
	uninCrdMmbTrmsReqInfo.CoopcoRcgnValue = strings.TrimSpace(c.Param("copncomrecognitionvalue"))

	// 앱세션토큰 생성
	resultFlag, errCd, errMsg := bizmafiaservice.UninCrdMmbTrms(db, uninCrdMmbTrmsReqInfo)

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg),
		})
		return
	} else {
		// 오류 회신 : 400 오류
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
}
