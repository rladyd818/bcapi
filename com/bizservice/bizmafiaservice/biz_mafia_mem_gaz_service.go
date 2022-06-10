package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// function name :
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
//func memfunctionname(db *gorm.DB) (bool, string, string) {
//
//	return true, "", ""
//}

// MpagMainInfoInqReq : 마이페이지 메인 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MpagMainInfoInq(db *gorm.DB, pMpagMainReq bmlmafiamem.MpagMainInfoReq) (bool, string, string, bmlmafiamem.MpagMainInfoReply) {

	var mpagMainInfoReply bmlmafiamem.MpagMainInfoReply

	d1 := db.Select(`
	nci.img_logic_path,
	mi.nick,
	mi.st_msg,
	mcs.cncrn_sphr_cd
	`)
	d1 = d1.Table("mmb_info mi")
	d1 = d1.Joins("LEFT JOIN mmb_cncrn_sphr mcs on mi.mmb_reg_id = mcs.mmb_reg_id")
	d1 = d1.Joins("LEFT JOIN nft_crd nc on mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id")
	d1 = d1.Joins("LEFT JOIN nft_crd_img nci on nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	d1 = d1.Where("mi.mmb_no = ?", pMpagMainReq.MmbNo)

	if err := d1.Find(&mpagMainInfoReply).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "mpagMainInfoInq --> first", err.Error())
		return false, "CM00000001", bcncommon.E000100001Msg, mpagMainInfoReply
	}

	return true, "", "", mpagMainInfoReply
}

// MmbInfoInq : 회원 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbInfoInq(db *gorm.DB, pMmbInfoInq bmlmafiamem.MmbInfoReq) (bool, string, string, bmlmafiamem.MmbInfoReply) {

	var mmbInfoReply bmlmafiamem.MmbInfoReply

	mmbInfo := db.Select(`
	nci.img_logic_path,
	mi.nick, 
	mi.st_msg,
	mcs.cncrn_sphr_cd
	`)
	mmbInfo = mmbInfo.Table("mmb_info mi")
	mmbInfo = mmbInfo.Joins("LEFT JOIN mmb_cncrn_sphr mcs ON mi.mmb_reg_id = mcs.mmb_reg_id")
	mmbInfo = mmbInfo.Joins("LEFT JOIN nnft_crd_img nci on mi.prof_nft_crd_reg_id = nci.nft_crd_reg_id")
	mmbInfo = mmbInfo.Where("mi.mmb_no = ?", pMmbInfoInq.MmbNo)

	if err := mmbInfo.Find(&mmbInfoReply).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "mmbInfoInq --> first", err.Error())
		return false, "CM00000001", bcncommon.E000100001Msg, mmbInfoReply
	}

	return true, "", "", mmbInfoReply
}

//// NftCrdListInfoInqReq : NFT카드 목록 정보 조회 요청
//// @Summary :
//// @Description :
//// @Param db *gorm.DB,
//// @Return bool, string, string
//func NftCrdListInfoInqReq(db *gorm.DB) (bool, string, string) {
//
//	return true, "", ""
//}
//
//// ProfSaveInfoInqReq :
//// @Summary :
//// @Description :
//// @Param db *gorm.DB,
//// @Return bool, string, string
//func ProfSaveInfoInqReq(db *gorm.DB) (bool, string, string) {
//
//	return true, "", ""
//}
//
//// FrndListInfoInqReq : 친구목록 정보 조회 요청
//// @Summary :
//// @Description :
//// @Param db *gorm.DB,
//// @Return bool, string, string
//func FrndListInfoInqReq(db *gorm.DB) (bool, string, string) {
//
//	return true, "", ""
//}
