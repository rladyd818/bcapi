package bizmafiamngservice

import (
	bmlmafiamngnft "bcapi/com/bizmodels/mafiamng/mngnft"
	"gorm.io/gorm"
)

func init() {
}

// MafCrdList : 마피아카드목록
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamngnft.MafCrdListReqInfo
// @Return bmlmafiamngnft.MafCrdListReplyInfo, bool, string, string
func MafCrdList(db *gorm.DB, pCartRegReq *bmlmafiamngnft.MafCrdListReqInfo) (bmlmafiamngnft.MafCrdListReplyInfo, bool, string, string) {

	var (
		mafCrdListReplyInfo bmlmafiamngnft.MafCrdListReplyInfo
	)

	return mafCrdListReplyInfo, true, "", ""
}
