package openapi

import (
	"github.com/gin-gonic/gin"
)

func OpenAppAPIApplyRoutesTmp(r *gin.RouterGroup) {

	rgAthSttAPIs := r.Group("/start")
	{
		rgAthSttAPIs.GET("/:version", socStart)
	}

	rgAthLgnAPIs := r.Group("/login")
	{
		rgAthLgnAPIs.GET("/:provider/:version", socLgn)
	}

	rgAthJnAPIs := r.Group("/join")
	{
		rgAthJnAPIs.GET("/:provider/:version", socJn)
	}

	rgAthLgotAPIs := r.Group("/logout")
	{
		rgAthLgotAPIs.GET("/:provider/:version", socLgot)
	}
}
