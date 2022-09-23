package bizmafiamngservice

import (
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"gorm.io/gorm"
)

func init() {
}

// AdmnLgn : 관리자 로그인
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamnglgn.LgnReqInfo
// @Return bmlmafiamnglgn.LgnReplyInfo, bool, string, string
func AdmnLgn(db *gorm.DB, pCartRegReq *bmlmafiamnglgn.LgnReqInfo) (bmlmafiamnglgn.LgnReplyInfo, bool, string, string) {

	var (
		lgnReplyInfo bmlmafiamnglgn.LgnReplyInfo
	)

	return lgnReplyInfo, true, "", ""
}
