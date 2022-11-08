// 소셜 인증 개발 완료 후 삭제할 파일
package mafiaapi

import (
	"net/http"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// calbkAthtcn : 인증 요청 후 콜백 함수. 사용자 정보 및 토큰을 받음
func calbkAthtcn(c *gin.Context) {
	bizmafiaservice.CalbkAuthtcn(c)
}

// logout : 로그아웃
func logout(c *gin.Context) {
	bizmafiaservice.Logout(c)
}

// cmpltUsrAthtcn : 다시 인증하지 않고 사용자 정보 얻어오기. 세션정보가 없다면 신규 인증 요청함.
func cmpltUsrAthtcn(c *gin.Context) {
	bizmafiaservice.CmpltUsrAuthtctn(c)
}

// 인증 시작 페이지
func reqAuth(c *gin.Context) {
	bizmafiaservice.ReqAuth(c.Writer, &bizmafiaservice.ProviderIndex{Providers: bizmafiaservice.ProvidersKeyArray, ProvidersMap: bizmafiaservice.ProvidersStringMap})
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

		httpReqNRes := bmlmafiamem.HttpReqNRes{
			Req: c.Request,
			Res: c.Writer,
		}

		tokenKey := c.Request.Header.Get(bcncommon.HeaderA)

		mmbInfo, resultFlag, errCd, errMsg := bizmafiaservice.DelMbrReq(db, tokenKey, httpReqNRes, reqInfo.D.(*bmlmafiamem.DelMbrInfoReq))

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

func cleanCartReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CleanCart(db)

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
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

func revokeApple(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.RevokeAppleReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, err.Error())
			c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			return
		}
		req := reqInfo.D.(*bmlmafiamem.RevokeAppleReq)

		enc := bizmafiaservice.SendSocAplRevoke(db, c, "", req.MmbRegID, req.MmbSocCertCd, req.SocCertCd)

		// 정상 처리 및 오류 정보 회신
		if enc == nil {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, enc.Code(), enc.Error()),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
