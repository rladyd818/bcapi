package webapp

import (
	"net/http"

	"github.com/gin-gonic/gin"

	bmlcommon "bcapi/com/bizmodels/common"
	utility "bcapi/lib/utility"
)

// 환경설정
var useConfig bmlcommon.SysUseConfig

// 패키지 로드시 초기화
func init() {
	// 개발/운영모드 환경설정 가져오기
	useConfig = utility.GetConfig()
}

// WebMain :
// @Summary
// @Description
// Accept  html
// Produce  html
// Param
// Success 200 {object} object "응답"
// Failure 400 {string} string "http status 400"
// Router
func WebMain(c *gin.Context) {
	c.HTML(
		http.StatusOK,
		"main.html",
		gin.H{
			"title": "",
		},
	)
}

// WebTest :
// @Summary
// @Description
// Accept  html
// Produce  html
// Param
// Success 200 {object} object "응답"
// Failure 400 {string} string "http status 400"
// Router
func WebTest(c *gin.Context) {
	c.HTML(
		http.StatusOK,
		"common/test.tmpl",
		gin.H{
			"title": "test Page",
		},
	)
}
