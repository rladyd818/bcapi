package bizmafiaservice

import (
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"gorm.io/gorm"
)

// IdPwdLogn : ID/PWD 로그인
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosTgtrInqReq *bmlmafiacart.CartUndbosTgtrInqReq
// @Return bmlmafiacart.CartUndbosTgtrInqReply, bool, string, string
func IdPwdLogn(db *gorm.DB, pLgnReq *bmlmafiamem.LgnReq) (bmlmafiamem.LgnReply, bool, string, string) {
	var (
		lgnReplyReply bmlmafiamem.LgnReply // ID/PWD 로그인 회신 정보
	)

	return lgnReplyReply, true, "", ""
}
