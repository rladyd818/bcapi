package mafiaapi

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func JoinAPIApplyRoutes(r *gin.RouterGroup) {

	rgJoinAPI := r.Group("mem")
	rgJoinAPI.POST("socialcertfc", getListSocialCert)

}

// 회원 약관 목록 조회
func getListSocialCert(c *gin.Context) {
	//c.Get(memberSNScode string)
	//c.Get(kakaoCode string)

	db := c.MustGet("db").(*gorm.DB) // db 연결
	db.Select("select * from mmb_stpl_agrm")
}
