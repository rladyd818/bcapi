package bizmafiaservice

import (
	"gorm.io/gorm"
)

func init() {
}

// AppSessTkn : 앱 세션 토큰 생성
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func AppSessTkn(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}
