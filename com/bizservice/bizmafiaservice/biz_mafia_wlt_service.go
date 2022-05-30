package bizmafiaservice

import (
	"gorm.io/gorm"
)

func init() {
}

// function name :
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func functionname(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}
