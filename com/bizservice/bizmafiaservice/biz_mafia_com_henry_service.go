package bizmafiaservice

import (
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"gorm.io/gorm"
)

func init() {
}

// MmbNtryCartPostListInq : COM-02-007	회원 가입 카르텔 게시물 목록 조회
// @Summary :
// @Description : 회원이 등록한 모든 게시물을 확인할 수 있는 API
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacommon.MmbNtryCartPostListInqReq
// @Return bmlmafiacommon.MmbNtryCartPostListInqReply, bool, string, string
func MmbNtryCartPostListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacommon.MmbNtryCartPostListInqReq) (bmlmafiacommon.MmbNtryCartPostListInqReply, bool, string, string) {
	var (
		reply bmlmafiacommon.MmbNtryCartPostListInqReply
	)

	// 회원이 가입한 카르텔을 모두 조회

	// 해당 카르텔에 회원이 올린 모든 게시글 조회

	return reply, true, "", ""
}
