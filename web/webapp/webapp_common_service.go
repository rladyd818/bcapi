package webapp

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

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
