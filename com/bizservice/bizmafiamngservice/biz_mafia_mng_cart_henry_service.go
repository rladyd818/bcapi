package bizmafiamngservice

import (
	bmlmafiamngcart "bcapi/com/bizmodels/mafiamng/mngcart"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"gorm.io/gorm"
)

// CartInq : W-MNG-CART-06-001	카르텔 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartInqReq
// @Return bmlmafiamngcart.CartInqReply, bool, string, string
func CartInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartInqReq) (bmlmafiamngcart.CartInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartInqReply
	)

	return reply, true, "", ""
}

// CartDtlsInfoInq : W-MNG-CART-06-002	카르텔 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoInqReq
// @Return bmlmafiamngcart.CartDtlsInfoInqReply, bool, string, string
func CartDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoInqReq) (bmlmafiamngcart.CartDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartDtlsInfoInqReply
	)

	return reply, true, "", ""
}

// CartDtlsInfoSave : W-MNG-CART-06-003	카르텔 상세 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoSaveReq
// @Return bmlmafiamngcart.CartDtlsInfoSaveReply, bool, string, string
func CartDtlsInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoSaveReq) (bmlmafiamngcart.CartDtlsInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartDtlsInfoSaveReply
	)

	return reply, true, "", ""
}
