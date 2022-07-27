// 소셜 인증 개발 완료 후 삭제할 파일
package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"bcapi/com/bizmodels/mafia/mem"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

// calbkAthtcn
// @Summary :
// @Description 인증 요청 후 콜백 함수. 사용자 정보 및 토큰을 받음
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func calbkAthtcn(c *gin.Context) {

	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	bizmafiaservice.CalbkAuthtcn(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		utility.PrintLog(bcncommon.SystemLogDebug, "~~~~~~~~~~~CALLBACK")

		resultFlag, errCd, errMsg := bizmafiaservice.CmpltUsrAuthtctn(db, c)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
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

// lgout
// @Summary :
// @Description 로그아웃
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func lgout(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// TODO 버전 처리로 향후 변경 예정. 현재는 헤더에 버전 정보가 없으므로...
	bizmafiaservice.Logout(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		resultFlag, errCd, errMsg := bizmafiaservice.CmpltUsrAuthtctn(db, c)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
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

// cmpltUsrAthtcn
// @Summary :
// @Description 다시 인증하지 않고 사용자 정보 얻어오기. 세션정보가 없다면 신규 인증 요청함.
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func cmpltUsrAthtcn(c *gin.Context) {
	utility.PrintLog(bcncommon.SystemLogInfo, "version", c.Request.Header.Get(bcncommon.HeaderV))
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// TODO 버전 처리로 향후 변경 예정. 현재는 헤더에 버전 정보가 없으므로...
	// 세션에 정보가 없기 때문에 버전정보등이 없어 이것으로만 동작함.
	bizmafiaservice.CmpltUsrAuthtctn(db, c)
	// 이하 코드는 동작하지 않음

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		resultFlag, errCd, errMsg := bizmafiaservice.CmpltUsrAuthtctn(db, c)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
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

// TODO : 인증 개발용 더미. 삭제 예정
// 인증 시작 페이지
func reqAuth(c *gin.Context) {
	bizmafiaservice.ReqAuth(c.Writer, &mem.ProviderIndex{Providers: bizmafiaservice.ProvidersKeyArray, ProvidersMap: bizmafiaservice.ProvidersStringMap})
}
func getAuthCode(c *gin.Context) {
	bizmafiaservice.CalbkAuthtcnEmpty(c)
}

func delMbrReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.DelMbrInfoReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}

		mmbInfo, resultFlag, errCd, errMsg := bizmafiaservice.DelMbrReq(db, reqInfo.D.(*bmlmafiamem.DelMbrInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   mmbInfo,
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
