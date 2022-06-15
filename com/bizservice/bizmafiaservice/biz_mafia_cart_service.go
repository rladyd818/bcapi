package bizmafiaservice

import (
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	"gorm.io/gorm"
)

func init() {
}

// CartReg : 카르텔 등록
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartReg(db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo) (bool, string, string) {
	return true, "", ""
}
