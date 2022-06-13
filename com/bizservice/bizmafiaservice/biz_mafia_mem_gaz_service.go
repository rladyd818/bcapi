package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bizmafiamem "bcapi/com/bizmodels/mafia/mem"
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
func MpagMainInfoInq(db *gorm.DB, pMpagMainReq bizmafiamem.MpagMainInfoReq) (bool, string, string, bizmafiamem.MpagMainInfoReply) {

	var mpagMainInfoReply bizmafiamem.MpagMainInfoReply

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
func MmbInfoInq(db *gorm.DB, pMmbInfoInq bizmafiamem.MmbInfoReq) (bool, string, string, bizmafiamem.MmbInfoReply) {

	var mmbInfoReply bizmafiamem.MmbInfoReply

	// 회원 프로필이미지, 닉네임, 상태메시지 정보
	mmbInfo := db.Select(`
	nci.img_logic_path,
	mi.nick, 
	mi.st_msg
	`)
	mmbInfo = mmbInfo.Table("mmb_info mi")
	mmbInfo = mmbInfo.Joins("LEFT JOIN nft_crd_img nci on mi.prof_nft_crd_reg_id = nci.nft_crd_reg_id")
	mmbInfo = mmbInfo.Where("mi.mmb_no = ?", pMmbInfoInq.MmbNo)
	rows, errMmbInfo := mmbInfo.Rows()
	if errMmbInfo != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errMmbInfo.Error())
		return false, "", "", bizmafiamem.MmbInfoReply{}
	}

	for rows.Next() {
		err := rows.Scan(&mmbInfoReply.ProfNftCrdImgUrl, &mmbInfoReply.Nick, &mmbInfoReply.StMsg)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
			return false, "", "", bizmafiamem.MmbInfoReply{}
		}
	}
	//if err := mmbInfo.Find(&mmbInfoReply).Error; err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "mmbInfoInq --> Scan", err.Error())
	//	return false, "CM00000001", bcncommon.E000100001Msg, bizmafiamem.MmbInfoReply{}
	//}

	// 관심분야 목록
	var cncrnSphrList bizmafiamem.CncrnSphrList

	CncrnSphr := db.Select(`
	mcs.cncrn_sphr_cd
	`)
	CncrnSphr = CncrnSphr.Table("mmb_info mi")
	CncrnSphr = CncrnSphr.Joins("LEFT JOIN mmb_cncrn_sphr mcs on mi.mmb_reg_id = mcs.mmb_reg_id")
	CncrnSphr = CncrnSphr.Where("mi.mmb_no = ?", pMmbInfoInq.MmbNo)
	rows, errCncrnSphrInfo := CncrnSphr.Rows()
	if errCncrnSphrInfo != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errCncrnSphrInfo.Error())
		return false, "", "", bizmafiamem.MmbInfoReply{}
	}

	for rows.Next() {
		err := rows.Scan(&cncrnSphrList.CncrnSphrCd)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
			return false, "", "", bizmafiamem.MmbInfoReply{}
		}
		mmbInfoReply.CncrnSphrList = append(mmbInfoReply.CncrnSphrList, cncrnSphrList)
	}

	if mmbInfoReply.CncrnSphrList == nil {
		mmbInfoReply.CncrnSphrList = make([]bizmafiamem.CncrnSphrList, 0)
	}

	return true, "", "", mmbInfoReply
}

// NftCrdListInfoInqReq : NFT카드 목록 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NftCrdListInfoInq(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// ProfInfoSave : 프로필정보저장
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ProfInfoSave(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// FrndListInq : 친구목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FrndListInq(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// NotiMttrNotcSettp : 공지사항알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiMttrNotcSettp(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// StkPtclNotcSettp : 스테이킹내역알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func StkPtclNotcSettp(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// NotiNotcCartListInq : 공지글알림카르텔목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiNotcCartListInq(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// NotiAtclNotcSettp : 공지글알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiAtclNotcSettp(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// ComentNotcSettp : 댓글알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ComentNotcSettp(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// ActInfoRlseSettp : 활동정보공개설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ActInfoRlseSettp(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}
