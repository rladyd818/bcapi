package bizmafiaservice

import (
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	"database/sql"
	"fmt"
	"github.com/disintegration/imaging"
	"gorm.io/gorm/clause"
	"image"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"

	"gorm.io/gorm"
)

func init() {
}

// 보스/언더보스 코드 + (언더보스임명상태)
func cartAuthInfo(db *gorm.DB, CartNo string, pMmbInfo bmlmafiamem.MmbInfo) (bmlmafiacart.MmbCartAuthInfo, error) {

	var (
		mmbCartAuthInfo bmlmafiacart.MmbCartAuthInfo
	)

	// 권한 체크
	d1 := db.Select(`
		ct.cart_reg_id,
		mnc.cart_mmb_grd_cd,
		mnc.undbos_appott_st_cd,
		cai.all_auth_yn,
		cai.undbos_mgnt_yn,
		cai.mmb_mgnt_yn,
		cai.noti_mttr_reg_yn,
		cai.brd_cre_yn
	`)
	d1 = d1.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbRegId)
	d1 = d1.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_ntry_st_cd = 'CA00300004'")
	d1 = d1.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", CartNo)
	d1 = d1.Joins("inner join cart_auth_info cai on cai.mmb_reg_id = mi.mmb_reg_id and cai.cart_reg_id = mnc.cart_reg_id ")
	if err := d1.Find(&mmbCartAuthInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->bosUnbosAuth", err.Error())
		return bmlmafiacart.MmbCartAuthInfo{}, nil
	}
	return mmbCartAuthInfo, nil
}

// 개설자/운영자 관한정보
func cartAdminAuthInfo(db *gorm.DB, CartNo string, pMmbInfo bmlmafiamem.MmbInfo) (bmlmafiacart.CartAdminAuthInfo, error) {

	var (
		resp bmlmafiacart.CartAdminAuthInfo
	)

	// 권한 체크
	d1 := db.Select(`
		c.cart_reg_id,
		cmg.cart_mmb_dv_cd,
		mncai.admin_appott_st_cd,
		mncai.cart_all_auth_yn,
		mncai.cart_admin_mgnt_yn,
		mncai.cart_mmb_mgnt_yn,
		mncai.cart_noti_mttr_reg_yn,
		mncai.cart_brd_cre_yn,
		mncai.cart_mmb_grd_mgnt_yn,
		mncai.cart_sscrp_brd_cre_yn
	`)
	d1 = d1.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbRegId)
	d1 = d1.Joins("inner join mmb_ntry_cart_info mnci on mnci.mmb_reg_id = mi.mmb_reg_id and mnci.cart_ntry_st_cd = 'CA00300004'")
	d1 = d1.Joins("inner join cart c on c.cart_reg_id = mnci.cart_reg_id and c.cart_st_cd = 'CA00100002' and c.cart_no = ?", CartNo)
	d1 = d1.Joins("inner join mmb_ntry_cart_admin_info mncai on mncai.mmb_reg_id = mnci.mmb_reg_id and c.cart_reg_id = mncai.cart_reg_id")
	d1 = d1.Joins("inner join cart_mmb_grd cmg on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")

	if err := d1.Find(&resp).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAdminAuthInfo-->adminAuthInfo--Find", err.Error())
		return bmlmafiacart.CartAdminAuthInfo{}, nil
	}
	return resp, nil
}

// ApvWatgMmbListInq : 승인대기회원목록조회
// @Summary : MAF_091
// @Description :카르텔 가입승인 대기회원 목록
func ApvWatgMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pApvWatgMmbListReq *bmlmafiacart.ApvWatgMmbListReq) (bool, string, string, bmlmafiacart.ApvWatgMmbListReply) {
	var (
		apvWatgMmbListReply bmlmafiacart.ApvWatgMmbListReply // 승인대기회원목록 회신
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pApvWatgMmbListReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->cartAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205001, bcnmafiacommon.E001205001Msg, bmlmafiacart.ApvWatgMmbListReply{}
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 승인대기회원목록조회
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		// 가입대기인원 Cnt
		d1 := db.Select("mnc.mmb_reg_id").Table("cart c")
		d1 = d1.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ? AND mnc.cart_ntry_st_cd = 'CA00300001'", pApvWatgMmbListReq.CartNo)
		d1 = d1.Joins("INNER JOIN mmb_info mi on mnc.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
		err = d1.Count(&apvWatgMmbListReply.TotMmbCnt).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->apvWatgMmbCnt", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
			return false, bcnmafiacommon.E001205001, bcnmafiacommon.E001205001Msg, bmlmafiacart.ApvWatgMmbListReply{}
		}

		subQuery := db.Select("mmb_reg_id, mmb_no, nick, prof_nft_crd_reg_id").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.MblePaginate(int(pApvWatgMmbListReq.PageNo), int(pApvWatgMmbListReq.Pagerecnum), "mnc.cart_mmb_grd_cd ASC, mnc.ntry_reqdt ASC"))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, cci.com_cd_nm")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as mi", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id AND nci.img_resol_cd = 'CM00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND mi.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+strings.TrimSpace(pApvWatgMmbListReq.Srchw)+"%")
		if err = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->apvWatgMmbList", dbApvWatgMmbList.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205001, err.Error())
			return false, bcnmafiacommon.E001205001, bcnmafiacommon.E001205001Msg, bmlmafiacart.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiacart.ApvWatgCartMmbList, 0)
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ApvWatgMmbListInq-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ApvWatgMmbListInq-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, apvWatgMmbListReply
	}
	return true, "", "", apvWatgMmbListReply
}

// CartMmbListInq : 카르텔회원목록조회
// @Summary : MAF_091-7
// @Description : 카르텔활동회원 목록
func CartMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiacart.CartMmbListReq) (bool, string, string, bmlmafiacart.CartMmbListReply) {

	var (
		cartMmbListReply bmlmafiacart.CartMmbListReply // 카르텔회원목록회신
	)
	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pCartMmbListReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbListInq-->cartAuthInfo-->loginMmbAuth, loginMmbNo : ", pMmbInfo.MmbNo, err.Error())
		return false, bcnmafiacommon.E001205003, bcnmafiacommon.E001205003Msg, bmlmafiacart.CartMmbListReply{}
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원목록조회
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		// 활동중 회원 Cnt
		d1 := db.Select("mnc.mmb_reg_id").Table("cart c")
		d1 = d1.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pCartMmbListReq.CartNo)
		d1 = d1.Joins("INNER JOIN mmb_info mi on mnc.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
		err = d1.Count(&cartMmbListReply.TotMmbCnt).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbListInq-->CartMmbCnt", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
			return false, bcnmafiacommon.E001205003, bcnmafiacommon.E001205003Msg, bmlmafiacart.CartMmbListReply{}
		}

		subQuery := db.Select("mmb_reg_id, mmb_no, nick, prof_nft_crd_reg_id").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.MblePaginate(int(pCartMmbListReq.PageNo), int(pCartMmbListReq.Pagerecnum), "mnc.cart_mmb_grd_cd ASC, ntry_aprdt DESC"))
		dbCartMmbList = dbCartMmbList.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, mnc.cart_mmb_grd_cd, cci.com_cd_nm")
		dbCartMmbList = dbCartMmbList.Table("(?) as mi", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id AND nci.img_resol_cd = 'CM00300001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND mi.nick LIKE ?", pCartMmbListReq.CartNo, "%"+strings.TrimSpace(pCartMmbListReq.Srchw)+"%")
		if err = dbCartMmbList.Scan(&cartMmbListReply.CartActMmbList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbListInq-->cartMmbList", dbCartMmbList.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205003, err.Error())
			return false, bcnmafiacommon.E001205003, bcnmafiacommon.E001205003Msg, bmlmafiacart.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartActMmbList == nil {
			cartMmbListReply.CartActMmbList = make([]bmlmafiacart.CartActMmbList, 0)
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbListInq-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbListInq-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, cartMmbListReply
	}
	return true, "", "", cartMmbListReply
}

// CartMmbApv : 카르텔회원승인
// @Summary : MAF_091
// @Description : 가입대기중인 회원을 가입승인
func CartMmbApv(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvInfoReq *bmlmafiacart.MmbApvInfoReq) (bool, string, string) {

	var (
		MmbGrdCd string // 승인대기회원 회원등급코드
	)

	//승인대기회원 회원등급코드
	dbMmbGrdCd := db.Select("mmb_grd_cd").Table("mmb_info").Where("mmb_no = ?", pMmbApvInfoReq.ApvMmbNo)
	if err := dbMmbGrdCd.Find(&MmbGrdCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbGrdCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbGrdCd-->Find", bcnmafiacommon.E001205004+":"+bcnmafiacommon.E001205004Msg)
		return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205005Msg
	}

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pMmbApvInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbApv->cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205005Msg
	}

	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원승인
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {
		// 회원 승인
		err = db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = ?,
		mnc.cart_mmb_grd_cd = ?,
		mnc.moddt = ?,
		mnc.modifr = ?
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, srvrTime, mmbGrdCdToCartGrdCd[MmbGrdCd], srvrTime, pMmbInfo.MmbRegId, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbApv-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205005, err.Error())
			return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205005Msg
		}
		// 해당 카르텔 인원 +1
		err = db.Exec(`
		UPDATE cart c
		SET
		c.cur_mmb_cnt = c.cur_mmb_cnt + 1,
		c.moddt = ?,
		c.modifr = ?
		WHERE c.cart_no = ?
		`, srvrTime, pMmbInfo.MmbRegId, pMmbApvInfoReq.CartNo).Error

		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCnt-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205005, err.Error())
			return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205005Msg
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbApv-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbApv-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
	}
	return true, "", ""
}

// CartMmbApvDel : 카르텔회원승인삭제
// @Summary : MAF_091
// @Description : 가입승인대기회원을 목록에서 삭제
func CartMmbApvDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvDelInfoReq *bmlmafiacart.MmbApvDelInfoReq) (bool, string, string) {

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pMmbApvDelInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205006, bcnmafiacommon.E001205006Msg
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 승인대기삭제
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		subQuery1 := db.Select("mi.mmb_reg_id").Table("mmb_info mi").Where("mmb_no = ?", pMmbApvDelInfoReq.ApvMmbNo)
		subQuery2 := db.Select("c.cart_reg_id").Table("cart c").Where("c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
		dbMmbApvDel := db.Where("mmb_reg_id = (?) AND cart_reg_id = (?) AND cart_ntry_st_cd = 'CA00300001'", subQuery1, subQuery2)
		err = dbMmbApvDel.Delete(dbmlmafiacart.MmbNtryCart{}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbApvDel-->Delete", err.Error())
			return false, bcnmafiacommon.E001205006, bcnmafiacommon.E001205006Msg
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbApvDel-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbApvDel-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
	}
	return true, "", ""
}

// CartMmbStop : 카르텔회원정지
// @Summary : MAF_091-7, 092
// @Description : 활동하는 회원중 선택한 회원 정지(정지기간 7,15,30 일)
func CartMmbStop(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbStopInfoReq *bmlmafiacart.MmbStopInfoReq) (bool, string, string) {

	var (
		endDt  time.Time
		dayNum = 0
		mmbGrd bmlmafiacart.MmbGrd
	)

	// 정지 기간
	switch pMmbStopInfoReq.CartStopTrmCd {
	case "CA01600001":
		dayNum = 7
	case "CA01600002":
		dayNum = 15
	case "CA01600003":
		dayNum = 30
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbStop-->CartStopTrmCd :", pMmbStopInfoReq.CartStopTrmCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205020)
		return false, bcnmafiacommon.E001205020, bcnmafiacommon.E001205020Msg
	}

	// 정지 만료일
	srvrTime, _ := utility.GetSrvrTime(db)
	endDt = srvrTime.AddDate(0, 0, dayNum)

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pMmbStopInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205007Msg
	}

	// 정지대상의 카르텔회원등급 확인
	d1 := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("cart c")
	d1 = d1.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND mnc.cart_ntry_st_cd = 'CA00300004'")
	d1 = d1.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND c.cart_no = ? AND mi.mmb_no = ?", pMmbStopInfoReq.CartNo, pMmbStopInfoReq.StopMmbNo)
	err = d1.Find(&mmbGrd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbStop-->stopMmbGrd", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205007, err.Error())
		return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205007Msg
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원정지
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		// 정지대상이 보스나 언더보스가 아닐경우에 정지
		if !(strings.Compare(mmbGrd.MmbGrdCd, "CA00400001") == 0 || (strings.Compare(mmbGrd.MmbGrdCd, "CA00400002") == 0 && strings.Compare(mmbGrd.UnbsSt, "CA00500001") == 0)) {

			err = db.Exec(`
				UPDATE mmb_ntry_cart mnc
				SET
				mnc.cart_ntry_st_cd = 'CA00300005',
				mnc.stop_strdt = ?,
				mnc.stop_enddt = ?,
				mnc.moddt = ?,
				mnc.modifr = ?
				WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
				`, srvrTime, endDt, srvrTime, pMmbInfo.MmbRegId, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbStop-->Updates", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205007, err.Error())
				return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205007Msg
			}
			return true, "", ""

		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->MmbGrdCd-->bosOrUnbos")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->MmbGrdCd-->bosOrUnbos", bcncommon.E000100001+":"+bcnmafiacommon.E001205007Msg)
			return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205007Msg
		}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->cartAuthInfo", resp)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
	return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
}

// CartMmbCmplsWtddt : 카르텔회원강제탈퇴
// @Summary : MAF_091-7, 092-1
// @Description : 활동하는 회원중 선택한 회원 강제탈퇴
func CartMmbCmplsWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbCmplsWtddtInfoReq *bmlmafiacart.MmbCmplsWtddtInfoReq) (bool, string, string) {

	var (
		mmbGrd bmlmafiacart.MmbGrd
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pMmbCmplsWtddtInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205008, bcnmafiacommon.E001205008Msg
	}

	// 강제탈퇴대상의 카르텔회원등급 확인
	d1 := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("cart c")
	d1 = d1.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND mnc.cart_ntry_st_cd = 'CA00300004'")
	d1 = d1.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND c.cart_no = ? AND mi.mmb_no = ? AND mi.mmb_st_cd IN ('MB00500005')", pMmbCmplsWtddtInfoReq.CartNo, pMmbCmplsWtddtInfoReq.WtddtMmbNo)
	err = d1.Find(&mmbGrd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbStop-->stopMmbGrd", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205007, err.Error())
		return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205007Msg
	}
	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원강제탈퇴
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		// 강제탈퇴대상이 보스나 언더보스가 아닐경우에만 강제탈퇴
		if !(strings.Compare(mmbGrd.MmbGrdCd, "CA00400001") == 0 || (strings.Compare(mmbGrd.MmbGrdCd, "CA00400002") == 0 && strings.Compare(mmbGrd.UnbsSt, "CA00500001") == 0)) {
			err = db.Exec(`
			UPDATE mmb_ntry_cart mnc
			SET
			mnc.cart_ntry_st_cd = 'CA00300007',
			mnc.wtddt = ?,
			mnc.moddt = ?,
			mnc.modifr = ?
			WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
			`, srvrTime, srvrTime, pMmbInfo.MmbRegId, pMmbCmplsWtddtInfoReq.WtddtMmbNo, pMmbCmplsWtddtInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCmplsWtddt-->Updates", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205008, err.Error())
				return false, bcnmafiacommon.E001205008, bcnmafiacommon.E001205008Msg
			}
			// 강제탈퇴시 해당 카르텔 인원 -1
			err = db.Exec(`
			UPDATE cart c
			SET
			c.cur_mmb_cnt = cur_mmb_cnt - 1,
			c.moddt = ?,
			c.modifr = ?
			WHERE c.cart_no = ?
			`, srvrTime, pMmbInfo.MmbRegId, pMmbCmplsWtddtInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCmplsWtddt->CartMmbCnt-->Update", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205008, err.Error())
				return false, bcnmafiacommon.E001205008, bcnmafiacommon.E001205008Msg
			}
			return true, "", ""

		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbCmplsWtddt-->MmbGrdCd-->bosOrUnbos", mmbGrd)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbCmplsWtddt-->MmbGrdCd-->bosOrUnbos", bcncommon.E000100001+":"+bcnmafiacommon.E001205008Msg)
			return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205008Msg
		}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbCmplsWtddt-->cartAuthInfo", resp)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbCmplsWtddt-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
	return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
}

// CartStopMmbListInq : 카르텔정지회원목록조회
// @Summary : MAF_094
// @Description : 해당 카르텔의 정지회원목록 - 남은 정지기간
func CartStopMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartStopMmbListReq *bmlmafiacart.CartStopMmbListReq) (bool, string, string, bmlmafiacart.CartStopMmbListReply) {
	var cartStopMmbListReply bmlmafiacart.CartStopMmbListReply

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pCartStopMmbListReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205009, bcnmafiacommon.E001205009Msg, bmlmafiacart.CartStopMmbListReply{}
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 정지회원목록조회
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		// 정지회원 Cnt
		d1 := db.Select("mnc.mmb_reg_id").Table("cart c")
		d1 = d1.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ? AND mnc.cart_ntry_st_cd = 'CA00300005'", pCartStopMmbListReq.CartNo)
		d1 = d1.Joins("INNER JOIN mmb_info mi on mnc.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
		err = d1.Count(&cartStopMmbListReply.TotMmbCnt).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartStopMmbListInq-->CartStopMmbCnt", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205009, err.Error())
			return false, bcnmafiacommon.E001205009, bcnmafiacommon.E001205009Msg, bmlmafiacart.CartStopMmbListReply{}
		}

		subQuery := db.Select("mmb_reg_id, mmb_no, nick, prof_nft_crd_reg_id").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
		dbStopMmbList := db.Scopes(utility.MblePaginate(int(pCartStopMmbListReq.PageNo), int(pCartStopMmbListReq.Pagerecnum), "d_day ASC"))
		dbStopMmbList = dbStopMmbList.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, cci.com_cd_nm, DATEDIFF(mnc.stop_enddt, NOW()) AS d_day")
		dbStopMmbList = dbStopMmbList.Table("(?) as mi", subQuery)
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id AND nci.img_resol_cd = 'CM00300001'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbStopMmbList = dbStopMmbList.Where("c.cart_no = ? AND mi.nick LIKE ?", pCartStopMmbListReq.CartNo, "%"+strings.TrimSpace(pCartStopMmbListReq.Srchw)+"%")
		if err = dbStopMmbList.Scan(&cartStopMmbListReply.CartStopMmbList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartStopMmbListInq-->cartStopMmbList", dbStopMmbList.Error.Error())
			return false, bcnmafiacommon.E001205009, bcnmafiacommon.E001205009Msg, bmlmafiacart.CartStopMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartStopMmbListReply.CartStopMmbList == nil {
			cartStopMmbListReply.CartStopMmbList = make([]bmlmafiacart.CartStopMmbList, 0)
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, bmlmafiacart.CartStopMmbListReply{}
	}
	return true, "", "", cartStopMmbListReply
}

// CartStopMmbRls : 카르텔정지회원해제
// @Summary : MAF_094, MAF_095
// @Description : 아직 정지기간이 남아있는 회원을 현시간부로 정지해제, 활동회원으로 변경
func CartStopMmbRls(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbStopRlsReq *bmlmafiacart.CartMmbStopRlsReq) (bool, string, string) {

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pCartMmbStopRlsReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205010, bcnmafiacommon.E001205010Msg
	}

	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원정지해제
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		err = db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.stop_reledt = ?,
		mnc.moddt = ?,
		mnc.modifr = ?
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, srvrTime, srvrTime, pMmbInfo.MmbRegId, pCartMmbStopRlsReq.RlsMmbNo, pCartMmbStopRlsReq.CartNo).Error

		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartStopMmbRls-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205010, err.Error())
			return false, bcnmafiacommon.E001205010, bcnmafiacommon.E001205010Msg
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartStopMmbRls-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartStopMmbRls-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
	}
	return true, "", ""
}

// CartWtddt : 카르텔탈퇴
// @Summary : MAF_083
// @Description : 가입한 카르텔 탈퇴
func CartWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartWtddtInfoReq *bmlmafiacart.CartWtddtInfoReq) (bool, string, string) {

	var (
		//undBosNftCrd      dbmlmafianft.NftCrd            // 언더보스 NFT 카드 정보
		//bosMmbWlt         dbmlmafiawlt.MmbWlt            // 언더보스 회원 지갑 정보
		//undbosMmbWlt      dbmlmafiawlt.MmbWlt            // 언더보스 회원 지갑 정보
		//cartBosInfo       bmlmafiacart.CartBosInfo       // 카르텔 보스 정보
		cartWtddtMmbGrdCd bmlmafiacart.CartWtddtMmbGrdCd // 카르텔탈퇴회원등급코드
		cartStCd          string                         // 카르텔 상태 코드
	)

	//// 탈퇴하고자 하는 회원 정보 조회
	//resultFlag, errCd, errMsg, wtddtMmbInfo := GetMmbInfo(db, "", pMmbInfo.MmbNo)
	//if !resultFlag {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->cartWtddtMmbInfo-->GetMmbInfo-->errCd", errCd)
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->cartWtddtMmbInfo-->GetMmbInfo-->errMsg", errMsg)
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
	//}

	// 회원 가입 카르텔 정보 조회
	dbSelCartMmbGrdCd := db.Select(`
		mnc.cart_reg_id,
		mnc.cart_mmb_grd_cd,
		mnc.cart_ntry_st_cd,
		mnc.undbos_appott_st_cd,
		mnc.undbos_nft_crd_reg_id
	`)
	dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Table("mmb_ntry_cart mnc")
	dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartWtddtInfoReq.CartNo)
	dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Where("mnc.mmb_reg_id = ?", pMmbInfo.MmbRegId)

	if err := dbSelCartMmbGrdCd.Find(&cartWtddtMmbGrdCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->mmbNtryCart", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 카르텔 상태코드 조회
	d1 := db.Select(`
		c.cart_st_cd
	`)
	d1 = d1.Table(`cart c`)
	d1 = d1.Where(`c.cart_no = ?`, pCartWtddtInfoReq.CartNo)
	if err := d1.Find(&cartStCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->cartStCd-->Find", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 카르텔이 운영중 상태일때만 탈퇴가능
	if strings.Compare(cartStCd, "CA00100002") == 0 {

		// 카르텔 탈퇴자가 언더보스인 경우
		if strings.Compare(cartWtddtMmbGrdCd.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(cartWtddtMmbGrdCd.UndbosAppottStCd, "CA00500001") == 0 && strings.Compare(cartWtddtMmbGrdCd.CartNtryStCd, "CA00300004") == 0 && strings.Compare(pMmbInfo.MmbStCd, "MB00500005") == 0 {

			//// 카르텔 설정 보스 회원 정보 조회
			//dCartBosInfo := db.Select(`
			//	mi.mmb_reg_id
			//`)
			//dCartBosInfo = dCartBosInfo.Table("mmb_info mi")
			//dCartBosInfo = dCartBosInfo.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mi.mmb_st_cd = 'MB00500005' and mnc.cart_mmb_grd_cd = 'CA00400001'")
			//dCartBosInfo = dCartBosInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartWtddtInfoReq.CartNo)
			//if err := dCartBosInfo.Find(&cartBosInfo).Error; err != nil {
			//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->cartBosInfo", err.Error())
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}
			//
			//// 보스 회원 정보 조회
			//resultFlag, errCd, errMsg, bosMmbInfo := GetMmbInfo(db, cartBosInfo.MmbRegId, "")
			//if !resultFlag {
			//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->bosMmbInfo-->GetMmbInfo-->errCd", errCd)
			//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->bosMmbInfo-->GetMmbInfo-->errMsg", errMsg)
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}
			//
			//// 언더보스 nft카드 정보 조회
			//dBosNftCrd := db.Select(`
			//		nc.nft_crd_reg_id,
			//		nc.nft_crd_no,
			//		nc.nft_crd_dv_cd,
			//		nc.nft_crd_grd_cd,
			//		nc.nft_crd_aflt_cd,
			//		nc.nft_crd_nm,
			//		nc.nft_crd_destn,
			//		nc.nft_crd_st_cd,
			//		nc.blkchn_dv_cd,
			//		nc.smctrt_reg_id,
			//		nc.trsn_id,
			//		nc.nft_tkn_id,
			//		nc.cur_ownr_mmb_reg_id,
			//		nc.nft_crd_hold_dv_cd,
			//		nc.utlty_crd_mont_yn,
			//		nc.utlty_crd_istdt,
			//		nc.utlty_crd_mont_reledt,
			//		nc.biz_wlt_reg_id,
			//		nc.regdt,
			//		nc.regr,
			//		nc.moddt,
			//		nc.modifr
			//	`)
			//dBosNftCrd = dBosNftCrd.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbRegId)
			//dBosNftCrd = dBosNftCrd.Joins("inner join nft_crd nc on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id and nc.nft_crd_dv_cd  = 'NF00100002' and nc.nft_crd_st_cd in ('NF00300004','NF00300005') and nc.nft_crd_reg_id = ?", cartWtddtMmbGrdCd.UndbosNftCrdRegId)
			//if err := dBosNftCrd.Find(&undBosNftCrd).Error; err != nil {
			//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->undBosNftCrd", err.Error())
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}
			//
			//// 보스 지갑 주소 조회
			//dBosMmbWlt := db.Select(`
			//		mw.mmb_reg_id,
			//		mw.wlt_reg_seq,
			//		mw.blkchn_dv_cd,
			//		mw.coin_tkn_cd,
			//		mw.wlt_nm,
			//		mw.wlt_st_cd,
			//		mw.prvkey_file_path,
			//		mw.wlt_addr,
			//		mw.wlt_psw,
			//		mw.hold_coin_qnt,
			//		mw.regdt,
			//		mw.regr,
			//		mw.moddt,
			//		mw.modifr
			//	`)
			//dBosMmbWlt = dBosMmbWlt.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", bosMmbInfo.MmbRegId)
			//dBosMmbWlt = dBosMmbWlt.Joins("inner join mmb_wlt mw on mw.mmb_reg_id = mi.mmb_reg_id and mw.blkchn_dv_cd  = ? and mw.wlt_st_cd  = 'WL00100001'", undBosNftCrd.BlkchnDvCd)
			//if err := dBosMmbWlt.Find(&bosMmbWlt).Error; err != nil {
			//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->bosMmbWlt", err.Error())
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}
			//
			//// 언더보스 지갑 주소 조회
			//dUndbosMmbWlt := db.Select(`
			//		mw.mmb_reg_id,
			//		mw.wlt_reg_seq,
			//		mw.blkchn_dv_cd,
			//		mw.coin_tkn_cd,
			//		mw.wlt_nm,
			//		mw.wlt_st_cd,
			//		mw.prvkey_file_path,
			//		mw.wlt_addr,
			//		mw.wlt_psw,
			//		mw.hold_coin_qnt,
			//		mw.regdt,
			//		mw.regr,
			//		mw.moddt,
			//		mw.modifr
			//	`)
			//dUndbosMmbWlt = dUndbosMmbWlt.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbRegId)
			//dUndbosMmbWlt = dUndbosMmbWlt.Joins("inner join mmb_wlt mw on mw.mmb_reg_id = mi.mmb_reg_id and mw.blkchn_dv_cd  = ? and mw.wlt_st_cd  = 'WL00100001'", undBosNftCrd.BlkchnDvCd)
			//if err := dUndbosMmbWlt.Find(&undbosMmbWlt).Error; err != nil {
			//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->undbosMmbWlt", err.Error())
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}

			// 트랜잭션 Start
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					tx.Rollback()
				}
			}()

			//// 언더보스 A카드가 임명으로 양도된 카드이면 보스에게 양도 처리
			//if strings.Compare(undBosNftCrd.NftCrdHoldDvCd, "NF00900003") == 0 {
			//	// 서버시간
			//	srvrTime, _ := utility.GetSrvrTime(db)
			//
			//	// nft카드 정보 변경
			//	dNftCrd := tx.Table("nft_crd").Where("nft_crd_reg_id = ?", undBosNftCrd.NftCrdRegId)
			//	err := dNftCrd.Updates(map[string]interface{}{
			//		"cur_ownr_mmb_reg_id": bosMmbInfo.MmbRegId, // 현재 보유 회원 등록 id
			//		"nft_crd_hold_dv_cd":  "NF00900004",        // NFT카드보유구분코드
			//		"moddt":               srvrTime,            // 수정일
			//		"modifr":              pMmbInfo.MmbRegId,   // 수정자
			//	}).Error
			//	if err != nil {
			//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->nft_crd-->Updates", err.Error())
			//		tx.Rollback()
			//		return false, "CM00000001", bcncommon.E000100001Msg
			//	}
			//
			//	// nft카드 거래 내역 생성
			//	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
			//		NftTrscRegId:    utility.MakeBizID("N", 5), //NFT거래등록ID
			//		NftCrdRegId:     undBosNftCrd.NftCrdRegId,  //NFT카드등록ID
			//		InoutDvCd:       "CM00600001",              //내외부구분코드
			//		TrscDvCd:        "NF00800004",              //거래구분코드
			//		TnsfMmbRegId:    pMmbInfo.MmbRegId,         //양도회원등록ID
			//		TnsfWltAddr:     undbosMmbWlt.WltAddr,      //양도지갑주소
			//		UdtkMmbRegId:    bosMmbInfo.MmbRegId,       //양수회원등록ID
			//		UdtkWltAddr:     bosMmbWlt.WltAddr,         //양수지갑주소
			//		Trddy:           srvrTime,                  //거래일
			//		TrscCpldt:       srvrTime,                  //거래완료일
			//		NftTrscStCd:     "NF00700008",              //NFT거래상태코드
			//		TrscBlkchnDvCd:  undBosNftCrd.BlkchnDvCd,   //거래블록체인구분코드
			//		TrscCoinTknCd:   "",                        //거래코인토큰코드
			//		TrscCoinQnt:     decimal.NewFromFloat(0.0), //거래코인수량
			//		TrscCommCoinQnt: decimal.NewFromFloat(0.0), //거래수수료코인수량
			//		TrscAmt:         0,                         //거래금액
			//		NftTknId:        undBosNftCrd.NftTknId,     //NFT토큰ID
			//		PchTrsnId:       "",                        //구매트랜잭션ID
			//	}
			//
			//	if err := tx.Create(&crdTrscData).Error; err != nil {
			//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->crdTrscData", err.Error())
			//		tx.Rollback()
			//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//	}
			//}

			//// 언더보스회원 탈퇴 후 등급 조회
			//resultFlag, errCd, errMsg, mmbGrdCd := GetMmbGrdCd(db, &pMmbInfo)
			//if !resultFlag {
			//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosWtddt-->GetMmbGrdCd->errCd", errCd)
			//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosWtddt-->GetMmbGrdCd->errMsg", errMsg)
			//	tx.Rollback()
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}

			// 회원가입 카르텔 정보에 탈퇴 정보 업데이트
			srvrTime, _ := utility.GetSrvrTime(db)
			dMmbNtryCart := tx.Table("mmb_ntry_cart").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", cartWtddtMmbGrdCd.CartRegId)
			err := dMmbNtryCart.Updates(map[string]interface{}{
				"cart_mmb_grd_cd":       "CA00400005",      // 카르텔회원등급코드
				"undbos_appott_st_cd":   "CA00500002",      // 언더보스임명상태코드
				"cart_ntry_st_cd":       "CA00300006",      // 카르텔가입상태코드
				"wtddt":                 srvrTime,          // 탈퇴일
				"undbos_auth_dtdissl":   srvrTime,          // 언더보스권한해제일
				"undbos_nft_crd_reg_id": "",                // 언더보스NFT카드등록ID
				"moddt":                 srvrTime,          // 수정일
				"modifr":                pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->dMmbNtryCart-->Updates", err.Error())
				tx.Rollback()
				return false, "CM00000001", bcncommon.E000100001Msg
			}
			// 언더보스 탈퇴시 해당회원의 카르텔권한 업데이트
			dCartAuthInfo := tx.Table("cart_auth_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", cartWtddtMmbGrdCd.CartRegId)
			err = dCartAuthInfo.Updates(map[string]interface{}{
				"all_auth_yn":      "N",               // 전체권한여부
				"undbos_mgnt_yn":   "N",               // 언더보스관리여부
				"mmb_mgnt_yn":      "N",               // 회원관리여부
				"noti_mttr_reg_yn": "N",               // 공지사항등록여부
				"brd_cre_yn":       "N",               // 게시판생성여부
				"moddt":            srvrTime,          // 수정일
				"modifr":           pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->cartAuthInfo-->Updates", err.Error())
				tx.Rollback()
				return false, "CM00000001", bcncommon.E000100001Msg
			}
			// 카르텔탈퇴시 가입한 카르텔 인원 -1
			err = tx.Exec(`
				UPDATE cart c
				SET
				c.cur_mmb_cnt = cur_mmb_cnt - 1,
				c.moddt = ?,
				c.modifr = ?
				WHERE c.cart_no = ?
			`, srvrTime, pMmbInfo.MmbRegId, pCartWtddtInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCnt-->Update", err.Error())
				tx.Rollback()
				return false, "", ""
			}

			// 트랜잭션 COMMIT or 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt->Commit Error", txErr.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			//// (정책변경) 카포, 갱스터, 시민의 경우 회원탈퇴
			//} else if (strings.Compare(cartWtddtMmbGrdCd.CartMmbGrdCd, "CA00400003") == 0 && strings.Compare(cartWtddtMmbGrdCd.CartNtryStCd, "CA00300004") == 0) && strings.Compare(wtddtMmbInfo.MmbStCd, "MB00500005") == 0 || (strings.Compare(cartWtddtMmbGrdCd.CartMmbGrdCd, "CA00400004") == 0 && strings.Compare(cartWtddtMmbGrdCd.CartNtryStCd, "CA00300004") == 0) && strings.Compare(wtddtMmbInfo.MmbStCd, "MB00500005") == 0 || (strings.Compare(cartWtddtMmbGrdCd.CartMmbGrdCd, "CA00400005") == 0 && strings.Compare(cartWtddtMmbGrdCd.CartNtryStCd, "CA00300004") == 0) && strings.Compare(wtddtMmbInfo.MmbStCd, "MB00500005") == 0 {

			// 시민(일반)의 경우 카르텔탈퇴
		} else if (strings.Compare(cartWtddtMmbGrdCd.CartMmbGrdCd, "CA00400005") == 0 && strings.Compare(cartWtddtMmbGrdCd.CartNtryStCd, "CA00300004") == 0) && strings.Compare(pMmbInfo.MmbStCd, "MB00500005") == 0 {
			// 트랜잭션 Start
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					tx.Rollback()
				}
			}()

			//// 일반 회원 탈퇴 후 등급 조회
			//resultFlag, errCd, errMsg, mmbGrdCd := GetMmbGrdCd(db, &pMmbInfo)
			//if !resultFlag {
			//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->GetMmbGrdCd->errCd", errCd)
			//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->GetMmbGrdCd->errMsg", errMsg)
			//	tx.Rollback()
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}

			// 회원가입 카르텔 정보에 탈퇴 정보 업데이트
			srvrTime, _ := utility.GetSrvrTime(db)
			dMmbNtryCart := tx.Table("mmb_ntry_cart").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", cartWtddtMmbGrdCd.CartRegId)
			err := dMmbNtryCart.Updates(map[string]interface{}{
				"cart_ntry_st_cd": "CA00300006",      // 카르텔가입상태코드
				"wtddt":           srvrTime,          // 탈퇴일
				"moddt":           srvrTime,          // 수정일
				"modifr":          pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->dMmbNtryCart-->Updates", err.Error())
				tx.Rollback()
				return false, "CM00000001", bcncommon.E000100001Msg
			}
			// 카르텔탈퇴시 가입한 카르텔 인원 -1
			err = db.Exec(`
				UPDATE cart c
				SET
				c.cur_mmb_cnt = cur_mmb_cnt - 1,
				c.moddt = ?,
				c.modifr = ?
				WHERE c.cart_no = ?
			`, srvrTime, pMmbInfo.MmbRegId, pCartWtddtInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt->CartMmbCnt-->Updates", err.Error())
				tx.Rollback()
				return false, "", ""
			}
			// 트랜잭션 COMMIT or 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt->Commit Error", txErr.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartWtddt-->cartNtryStCd : ", cartWtddtMmbGrdCd.CartNtryStCd, " mmbStCd : ", pMmbInfo.MmbStCd)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartWtddt-->cartNtryStCd", bcncommon.E000100001+":"+bcnmafiacommon.E001205022Msg)
			return false, bcnmafiacommon.E001205022, bcnmafiacommon.E001205022Msg
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartWtddt-->carStCd : ", cartStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartWtddt-->cartStCd", bcncommon.E000100001+":"+bcnmafiacommon.E001205022Msg)
		return false, bcnmafiacommon.E001205022, bcnmafiacommon.E001205022Msg
	}
	return true, "", ""
}

// CartClse : 카르텔폐쇄
// @Summary : MAF_083-1,
// @Description : 남은 회원이 1명일때만 폐쇄 가능(보스)
func CartClse(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartClseInfoReq *bmlmafiacart.CartClseInfoReq) (bool, string, string) {

	var (
		mmbStCd  string // 회원상태코드
		mmbCount int64  // 현재 카르텔 회원 수
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pCartClseInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartClse->cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205011, bcnmafiacommon.E001205011Msg
	}

	// 회원상태코드
	d2 := db.Select("mmb_st_cd").Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	if err = d2.Find(&mmbStCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg-->mmbStCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205023, err.Error())
		return false, bcnmafiacommon.E001205011, bcnmafiacommon.E001205011Msg
	}

	// 현재 카르텔 회원 수 카운팅
	err = db.Select("cur_mmb_cnt").Table("cart").Where("cart_no = ?", pCartClseInfoReq.CartNo).Find(&mmbCount).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartClse-->mmbCnt : ", mmbCount, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205011, err.Error())
		return false, bcnmafiacommon.E001205011, bcnmafiacommon.E001205011Msg
	}
	srvrTime, _ := utility.GetSrvrTime(db)

	// 보스일 경우만 카르텔 폐쇄
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 && strings.Compare(mmbStCd, "MB00500005") == 0 {

		// 카르텔에 남아있는 회원 수가 1명일때 폐쇄(보스)
		if mmbCount == 1 {
			// 카르텔 상태 변경
			err = db.Exec(`
			UPDATE cart c
			SET 
			c.cart_st_cd = 'CA00100004',
			c.cur_mmb_cnt = cur_mmb_cnt - 1,
			c.moddt = ?,
			c.modifr = ?
			WHERE c.cart_no = ? AND c.cart_st_cd = 'CA00100002'
		`, srvrTime, pMmbInfo.MmbRegId, pCartClseInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartClse-->Cart-->Updates", err.Error())
				return false, bcnmafiacommon.E001205011, bcnmafiacommon.E001205011Msg
			}

			// 카르텔 가입상태 변경
			err = db.Exec(`
			UPDATE mmb_ntry_cart mnc
			SET 
			mnc.cart_ntry_st_cd = 'CA00300006',
			mnc.moddt = ?,
			mnc.modifr = ?,
			mnc.wtddt = ?
			WHERE mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?) AND mnc.mmb_reg_id = ?
		`, srvrTime, pMmbInfo.MmbRegId, srvrTime, pCartClseInfoReq.CartNo, pMmbInfo.MmbRegId).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartClse-->MmbNtryCart-->Updates", err.Error())
				return false, bcnmafiacommon.E001205011, bcnmafiacommon.E001205011Msg
			}
		} else if mmbCount > 1 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartClse-->mmbCnt : ", mmbCount)
			return false, bcnmafiacommon.E001205012, bcnmafiacommon.E001205012Msg
		}
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartClse-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartClse-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
	}
	return true, "", ""
}

// CartChg : 카르텔수정
// @Summary : MAF_74(설정1, 설정2)
// @Description : 카르텔 수정(카르텔명, 카르텔설명, 가입승인여부, 카르텔관심사)
func CartChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartChgInfoReq *bmlmafiacart.CartChgInfoReq) (bool, string, string) {

	var (
		mmbStCd string // 회원상태코드
	)

	// 가입승인여부
	ntryApvYn := strings.ToUpper(strings.TrimSpace(pCartChgInfoReq.NtryApvYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(ntryApvYn, "Y") != 0 && strings.Compare(ntryApvYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ntryApvYn-->Compare", "'ntryApvYn' is not Y or N")
		return false, bcnmafiacommon.E001205013, bcnmafiacommon.E001205013Msg
	}
	// 회원상태코드
	d2 := db.Select("mmb_st_cd").Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	if err := d2.Find(&mmbStCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg-->mmbStCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205023, err.Error())
		return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
	}

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pCartChgInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	// 보스인 경우만 카르텔 수정
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 && strings.Compare(mmbStCd, "MB00500005") == 0 {

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 카르텔이름, 카르텔설명, 가입승인여부, 수정일, 수정자 업데이트
		//subquery := db.Select("ci.img_logic_path").Table("cart c").Joins("INNER JOIN cart_img ci ON c.cart_reg_id = ci.cart_reg_id AND c.cart_no = ?").Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd = 'NF00100001' AND nft_crd_st_cd = 'NF00300004'", pProfInfoSaveReq.NftCrdNo, pMmbInfo.MmbRegId)
		dbCartChg := tx.Table("cart").Where("cart_no = ?", pCartChgInfoReq.CartNo)
		err = dbCartChg.Updates(map[string]interface{}{
			"cart_nm":       pCartChgInfoReq.CartNm,
			"cart_destn":    pCartChgInfoReq.CartDestn,
			"ntry_apv_yn":   pCartChgInfoReq.NtryApvYn,
			"cncrn_sphr_cd": pCartChgInfoReq.CncrnSphrCd,
			"moddt":         srvrTime,
			"modifr":        pMmbInfo.MmbRegId,
		}).Error
		// 에러
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg-->CartInfoChg-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205014, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
		}

		// 카르텔 이미지 업데이트
		subQuery2 := db.Select("cart_reg_id").Table("cart").Where("cart_no = ?", pCartChgInfoReq.CartNo)
		dbCrtImgSett := tx.Table("cart_img").Where("cart_reg_id = (?)", subQuery2)
		if err = dbCrtImgSett.Update("img_logic_path", "").Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg-->CrtImgSett-->Update", dbCrtImgSett.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205014, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->Commit Error", txErr.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartChg-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartChg-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
	}
	return true, "", ""
}

// CartNtryApvCnfm : 카르텔가입승인확인
// @Summary : MAF_74(설정1)
// @Description : MAF_091 승인대기회원이 있을경우 승인여부가 off 되지않음
func CartNtryApvCnfm(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNtryApvInfoReq *bmlmafiacart.CartNtryApvInfoReq) (bool, string, string, bmlmafiacart.CartNtryApvInfoReply) {
	var (
		cntApvWatgMmb int64
		nowNtryApvYn  string
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pCartNtryApvInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg, bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 승인여부
	ntryApvYn := strings.ToUpper(strings.TrimSpace(pCartNtryApvInfoReq.NtryApvYn))

	// 요청으로 들어온 승인여부 값 체크
	if strings.Compare(ntryApvYn, "Y") != 0 && strings.Compare(ntryApvYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ntryApvYn-->Compare", "'ntryApvYn' is not Y or N")
		return false, bcnmafiacommon.E001205013, bcnmafiacommon.E001205013Msg, bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 가입대기인원 cnt - cntApvWatgMmb
	d1 := db.Select("mnc.mmb_reg_id").Table("cart c")
	d1 = d1.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ? AND mnc.cart_ntry_st_cd = 'CA00300001'", pCartNtryApvInfoReq.CartNo)
	d1 = d1.Joins("INNER JOIN mmb_info mi ON mnc.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
	d1.Count(&cntApvWatgMmb)

	if d1.Error != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CntApvWatgMmb-->Count", d1.Error.Error())
		return false, bcnmafiacommon.E001205015, bcnmafiacommon.E001205015Msg, bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 카르텔 현재 가입승인여부 - ntryApvYn
	dbNowNtryApvYn := db.Select("ntry_apv_yn").Table("cart").Where("cart_no = ?", pCartNtryApvInfoReq.CartNo)
	if err := dbNowNtryApvYn.Find(&nowNtryApvYn).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NowNtryApvYn-->Find", dbNowNtryApvYn.Error.Error())
		return false, bcnmafiacommon.E001205015, bcnmafiacommon.E001205015Msg, bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 보스만 가입승인여부 변경
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 {

		// 현재가입승인여부에 따른 결과
		switch nowNtryApvYn {
		// 현재가입승인여부 Y
		case "Y":
			// 가입승인인원이 없을 때
			if cntApvWatgMmb == 0 {

				res := bmlmafiacart.CartNtryApvInfoReply{
					NtryApvChgYn:      pCartNtryApvInfoReq.NtryApvYn,
					NtryApvChgCnfmMsg: "변경 되었습니다.",
				}

				return true, "", "", res

				// 가입대기인원이 있을 때
			} else if cntApvWatgMmb > 0 {
				if pCartNtryApvInfoReq.NtryApvYn == "Y" {

					res := bmlmafiacart.CartNtryApvInfoReply{
						NtryApvChgYn:      "Y",
						NtryApvChgCnfmMsg: "변경 되었습니다.",
					}
					return true, "", "", res

				} else if pCartNtryApvInfoReq.NtryApvYn == "N" {
					res := bmlmafiacart.CartNtryApvInfoReply{
						NtryApvChgYn:      "Y",
						NtryApvChgCnfmMsg: "가입대기중인 회원이 있습니다.",
					}
					return true, "", "", res
				}
			}
		// 현재가입승인여부 N
		case "N":
			res := bmlmafiacart.CartNtryApvInfoReply{
				NtryApvChgYn:      pCartNtryApvInfoReq.NtryApvYn,
				NtryApvChgCnfmMsg: "변경 되었습니다.",
			}
			return true, "", "", res

		default:
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryApvCnfm-->SettErr", resp)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryApvCnfm-->SettErr", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
			return false, "", "", bmlmafiacart.CartNtryApvInfoReply{}
		}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryApvCnfm-->cartAuthInfo", resp)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryApvCnfm-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
	return false, "", "", bmlmafiacart.CartNtryApvInfoReply{}
}

// CartSettpInfoInq : 카르텔설정정보조회
// @Summary : MAF_074
// @Description : 가입한 카르텔 별로 권한에 따른 설정 정보를 조회
func CartSettpInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSettpInfoReq *bmlmafiacart.CartSettpInfoReq) (bool, string, string, bmlmafiacart.CartSettpInfoReply) {

	var (
		cartSettpInfoReply bmlmafiacart.CartSettpInfoReply // 카르텔설정정보회신
		cartActSt          string                          // 카르텔활동상태코드
	)

	// 카르텔 활동 상태
	d2 := db.Select("mnc.cart_ntry_st_cd").Table("cart c")
	d2 = d2.Joins("INNER JOIN mmb_ntry_cart mnc ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_no = ? AND mnc.mmb_reg_id = ?", pCartSettpInfoReq.CartNo, pMmbInfo.MmbRegId)
	d2 = d2.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
	if err := d2.Find(&cartActSt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSettpInfoInq-->CartActSt-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205021, err.Error())
		return false, bcnmafiacommon.E001205016, bcnmafiacommon.E001205016Msg, bmlmafiacart.CartSettpInfoReply{}
	}

	if strings.Compare(cartActSt, "CA00300004") == 0 {
		// 카르텔설정정보
		subQuery := db.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("com_cd_grp_id = 'CA002' AND use_yn = 'Y'")
		d1 := db.Select(`
			ci.img_logic_path,
			c.cart_nm,
			cci.com_cd_nm,
			c.cur_mmb_cnt,
			c.cncrn_sphr_cd,
			c.cart_destn,
			mnc.noti_notc_yn,
			mnc.coment_notc_yn,
			mnc.cart_mmb_grd_cd,
			IFNULL(cai.undbos_mgnt_yn, 'N') as undbos_mgnt_yn,
			IFNULL(cai.brd_cre_yn, 'N') as brd_cre_yn,
			IFNULL(cai.mmb_mgnt_yn, 'N') as mmb_mgnt_yn
		`)
		d1 = d1.Table("(?) as cci", subQuery)
		d1 = d1.Joins("INNER JOIN cart c ON c.cart_lvl_cd = cci.com_cd AND c.cart_no = ?", pCartSettpInfoReq.CartNo)
		d1 = d1.Joins("LEFT OUTER JOIN cart_img ci ON ci.cart_reg_id = c.cart_reg_id")
		d1 = d1.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND mnc.mmb_reg_id = ?", pMmbInfo.MmbRegId)
		d1 = d1.Joins("LEFT OUTER JOIN cart_auth_info cai ON cai.cart_reg_id = c.cart_reg_id AND cai.mmb_reg_id = mnc.mmb_reg_id")
		if err := d1.Find(&cartSettpInfoReply).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSettpInfoInq-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205016, err.Error())
			return false, bcnmafiacommon.E001205016, bcnmafiacommon.E001205016Msg, bmlmafiacart.CartSettpInfoReply{}
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartSettpInfoInq-->cartAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartSettpInfoInq-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205019Msg)
		return false, bcnmafiacommon.E001205019, bcnmafiacommon.E001205019Msg, bmlmafiacart.CartSettpInfoReply{}
	}

	return true, "", "", cartSettpInfoReply
}

// CartAllMmbSrch : 카르텔전체회원검색
// @Summary : MAF_082
// @Description : 가입한 카르텔에서 전체회원목록조회(검색최상단 본인)
func CartAllMmbSrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartAllMmbSrchInfoReq *bmlmafiacart.CartAllMmbSrchInfoReq) (bool, string, string, bmlmafiacart.CartAllMmbSrchReply) {

	var (
		cartAllMmbSrchReply bmlmafiacart.CartAllMmbSrchReply // 회신정보
		cartActSt           string                           // 카르텔활동상태코드
	)

	// 카르텔 활동 상태
	d2 := db.Select("mnc.cart_ntry_st_cd").Table("cart c")
	d2 = d2.Joins("INNER JOIN mmb_ntry_cart mnc ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_no = ? AND mnc.mmb_reg_id = ?", pCartAllMmbSrchInfoReq.CartNo, pMmbInfo.MmbRegId)
	d2 = d2.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
	if err := d2.Find(&cartActSt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSettpInfoInq-->CartActSt-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205021, err.Error())
		return false, bcnmafiacommon.E001205017, bcnmafiacommon.E001205017Msg, bmlmafiacart.CartAllMmbSrchReply{}
	}

	if strings.Compare(cartActSt, "CA00300004") == 0 {

		subQuery := db.Select("mmb_reg_id, mmb_no, nick, prof_nft_crd_reg_id").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.MblePaginate(int(pCartAllMmbSrchInfoReq.PageNo), int(pCartAllMmbSrchInfoReq.Pagerecnum), ""))
		dbCartMmbList = dbCartMmbList.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, IF(mi.mmb_no = ?, 'ME', cci.com_cd_nm) as com_cd_nm", pMmbInfo.MmbNo)
		dbCartMmbList = dbCartMmbList.Table("(?) as mi", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id AND nci.img_resol_cd = 'CM00300001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND mi.nick LIKE ? ORDER BY FIELD(mmb_no, ?) DESC, mnc.cart_mmb_grd_cd ASC, ntry_aprdt DESC", pCartAllMmbSrchInfoReq.CartNo, "%"+strings.TrimSpace(pCartAllMmbSrchInfoReq.Srchw)+"%", pMmbInfo.MmbNo)

		if err := dbCartMmbList.Scan(&cartAllMmbSrchReply.CartMmbList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAllMmbSrch-->CartAllMmbList", dbCartMmbList.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205017, err.Error())
			return false, bcnmafiacommon.E001205017, bcnmafiacommon.E001205017Msg, bmlmafiacart.CartAllMmbSrchReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartAllMmbSrchReply.CartMmbList == nil {
			cartAllMmbSrchReply.CartMmbList = make([]bmlmafiacart.CartMmbList, 0)
		}
		return true, "", "", cartAllMmbSrchReply
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAllMmbSrch-->cartAuthInfo")
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAllMmbSrch-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205019Msg)
	return false, bcnmafiacommon.E001205019, bcnmafiacommon.E001205019Msg, bmlmafiacart.CartAllMmbSrchReply{}
}

// CartNotcInq : 카르텔알림조회
// @Summary : MAF_076
// @Description : 개별카르텔에서의 알림(댓글, 공지) 확인
func CartNotcInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNotcInqInfoReq *bmlmafiacart.CartNotcInqInfoReq) (bool, string, string, bmlmafiacart.CartNotcInqInfoReply) {

	var (
		cartNotcInqInfoReply bmlmafiacart.CartNotcInqInfoReply // 회신정보
		cartActSt            string                            // 카르텔활동상태코드
	)

	// 카르텔 활동 상태
	d2 := db.Select("mnc.cart_ntry_st_cd").Table("cart c")
	d2 = d2.Joins("INNER JOIN mmb_ntry_cart mnc ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_no = ? AND mnc.mmb_reg_id = ?", pCartNotcInqInfoReq.CartNo, pMmbInfo.MmbRegId)
	d2 = d2.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
	if err := d2.Find(&cartActSt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSettpInfoInq-->CartActSt-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205021, err.Error())
		return false, bcnmafiacommon.E001205018, bcnmafiacommon.E001205018Msg, bmlmafiacart.CartNotcInqInfoReply{}
	}
	// 활동상태가 활동중일때만 알림조회
	if strings.Compare(cartActSt, "CA00300004") == 0 {

		d1 := db.Select("c.cart_nm, mnc.noti_notc_yn, mnc.coment_notc_yn").Table("cart c")
		d1 = d1.Joins("INNER JOIN mmb_ntry_cart mnc ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_no = ?", pCartNotcInqInfoReq.CartNo)
		d1 = d1.Where("mnc.mmb_reg_id = ?", pMmbInfo.MmbRegId)
		if err := d1.Find(&cartNotcInqInfoReply).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNotcInq-->cartNo : ", pCartNotcInqInfoReq.CartNo, d1.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205018, err.Error())
			return false, bcnmafiacommon.E001205018, bcnmafiacommon.E001205018Msg, bmlmafiacart.CartNotcInqInfoReply{}
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotcInq-->cartAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotcInq-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205019Msg)
		return false, bcnmafiacommon.E001205019, bcnmafiacommon.E001205019Msg, bmlmafiacart.CartNotcInqInfoReply{}
	}
	return true, "", "", cartNotcInqInfoReply
}

// CartMmbGrdListInq : 카르텔회원등급목록조회
// @Summary : MAF_076
// @Description : 개별카르텔에서의 알림(댓글, 공지) 확인
func CartMmbGrdListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMmbGrdListReq) (bool, string, string, bmlmafiacart.CartMmbGrdListReply) {

	var (
		resp    bmlmafiacart.CartMmbGrdListReply
		mmbStCd string // 회원상태코드
	)

	// 로그인한 회원의 카르텔 활동상태
	d1 := db.Select(`
				mi.mmb_st_cd
			`)
	d1 = d1.Table(`mmb_info mi`).Where(`mi.mmb_no = ?`, pRequest.MmbNo)
	if err := d1.Find(&mmbStCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdListInq-->ntryStCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205024, err.Error())
		return false, bcnmafiacommon.E001205024, bcnmafiacommon.E001205024Msg, bmlmafiacart.CartMmbGrdListReply{}
	}

	// 개설자, 운영자(운영자 임명코드, 회원등급관리여부 Y)의 경우 등급목록조회
	if strings.Compare(mmbStCd, "MB00500005") == 0 {

		d1 := db.Select(`
				cart_mmb_dv_cd,
				cart_mmb_grd_no,
				cart_mmb_grd_nm,
				use_yn,
				base_auth_yn,
				nft_hold_qnt,
				scor
			`)
		d1 = d1.Table(`cart_mmb_grd`)
		d1 = d1.Where(`cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?) AND use_yn = 'Y' ORDER BY cart_mmb_dv_cd ASC, auth_seq ASC, nft_hold_qnt DESC, scor DESC`, pRequest.CartNo)
		if err := d1.Scan(&resp.CartMmbGrdList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdListInq-->CartMmbGrdList-->Scan", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205024, err.Error())
			return false, bcnmafiacommon.E001205024, bcnmafiacommon.E001205024Msg, bmlmafiacart.CartMmbGrdListReply{}
		}
		// 권한없을 경우
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSettpInfoInq-->CartActSt-->Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205000)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, bmlmafiacart.CartMmbGrdListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartMmbGrdList == nil {
		resp.CartMmbGrdList = make([]bmlmafiacart.CartMmbGrdList, 0)
	}

	return true, "", "", resp
}

// CartMmbGrdSave : 카르텔회원등급저장
// @Summary : MAF_076
// @Description : 개별카르텔에서의 알림(댓글, 공지) 확인
func CartMmbGrdSave(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMmbGrdSaveReqInfo) (bool, string, string, bmlmafiacart.CartMmbGrdSaveReplyInfo) {

	var (
		resp            bmlmafiacart.CartMmbGrdSaveReplyInfo // 회신정보
		reqAddGrdList   []bmlmafiacart.CartMmbGrdSaveList    // 요청추가등급목록
		curAddGrdList   []bmlmafiacart.CartMmbGrdSaveList    // 현재추가등급목록
		finalAddGrdList []bmlmafiacart.CartMmbGrdSaveList    // 최종추가등급목록

	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdSave-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205025, bcnmafiacommon.E001205025Msg, resp
	}

	// 개설자, 운영자(운영자 임명코드, 회원등급관리여부 Y)의 경우 회원등급저장
	if (strings.Compare(res.CartMmbDvCd, "CA02500001") == 0 && strings.Compare(res.CartAllAuthYn, "Y") == 0) || (strings.Compare(res.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(res.AdminAppottStCd, "CA00500001") == 0 && strings.Compare(res.CartMmbGrdMgntYn, "Y") == 0) {

		// 현재등급목록 조회
		d3 := db.Select(`cmg.cart_mmb_dv_cd, cmg.cart_mmb_grd_no, cmg.cart_mmb_grd_nm, cmg.use_yn, cmg.base_auth_yn, cmg.nft_hold_qnt, cmg.scor`)
		d3 = d3.Table(`cart_mmb_grd cmg`).Where(`cmg.cart_reg_id = ? and cmg.use_yn = "Y"`, res.CartRegId)
		if err = d3.Scan(&curAddGrdList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdSave-->mmbGrdList-->Scan", err.Error())
			//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205024, err.Error())
			return false, bcnmafiacommon.E001205025, bcnmafiacommon.E001205025Msg, resp
		}

		// 요청추가등급목록
		for _, reqAddGrd := range pRequest.CartMmbGrdSaveList {
			reqAddGrdList = append(reqAddGrdList, reqAddGrd)
		}

		// 회원구분코드로 정렬
		sort.Slice(reqAddGrdList, func(i, j int) bool {
			return reqAddGrdList[i].CartMmbDvCd < reqAddGrdList[j].CartMmbDvCd
		})
		// 카드갯수가 같을경우 획득점수 내림차수 -> 카드 갯수 낮은수부터 내림차수
		sort.Slice(reqAddGrdList, func(i, j int) bool {
			if reqAddGrdList[i].NftHoldQnt == reqAddGrdList[j].NftHoldQnt {
				return reqAddGrdList[i].Scor < reqAddGrdList[j].Scor
			}
			return reqAddGrdList[i].NftHoldQnt < reqAddGrdList[j].NftHoldQnt
		})

		var valid = true
		for i := 3; i < len(reqAddGrdList)-1; i++ {
			// 3번까지는 기본등급으로 정렬됐으니 4번째부터 비교
			// 정렬된 순서중 앞과 뒤의 카드갯수와, 획득점수가 같으면 false
			if (reqAddGrdList[i].NftHoldQnt == reqAddGrdList[i+1].NftHoldQnt) && (reqAddGrdList[i].Scor == reqAddGrdList[i+1].Scor) {
				valid = false
				break
			}
			// 정렬된 순서중 앞의 카드갯수가 뒤에보다 많으나 획득점수가 높으면 false
			if (reqAddGrdList[i].NftHoldQnt < reqAddGrdList[i+1].NftHoldQnt) && (reqAddGrdList[i].Scor > reqAddGrdList[i+1].Scor) {
				valid = false
				break
			}
		}

		if !valid {
			return false, bcnmafiacommon.E001205041, bcnmafiacommon.E001205041Msg, resp
		}

		// 요청등급과 현재등급비교해서 업데이트와 생성구분
		for _, reqAddGrdInfo := range reqAddGrdList {
			var isUpdate bool

			if reqAddGrdInfo.BaseAuthYn == "Y" {
				finalAddGrdList = append(finalAddGrdList, reqAddGrdInfo)
				continue
			}
			for _, curAddGrdInfo := range curAddGrdList {
				if reqAddGrdInfo.CartMmbGrdNo == curAddGrdInfo.CartMmbGrdNo {
					isUpdate = true

					curAddGrdInfo.CartMmbGrdNm = reqAddGrdInfo.CartMmbGrdNm
					curAddGrdInfo.NftHoldQnt = reqAddGrdInfo.NftHoldQnt
					curAddGrdInfo.Scor = reqAddGrdInfo.Scor
					finalAddGrdList = append(finalAddGrdList, curAddGrdInfo)
					break
				}
			}
			if !isUpdate {
				var newAddGrdInfo bmlmafiacart.CartMmbGrdSaveList // 추가할새로운등급정보

				newAddGrdInfo.CartMmbGrdNm = reqAddGrdInfo.CartMmbGrdNm
				newAddGrdInfo.BaseAuthYn = reqAddGrdInfo.BaseAuthYn
				newAddGrdInfo.UseYn = reqAddGrdInfo.UseYn
				newAddGrdInfo.NftHoldQnt = reqAddGrdInfo.NftHoldQnt
				newAddGrdInfo.Scor = reqAddGrdInfo.Scor
				finalAddGrdList = append(finalAddGrdList, newAddGrdInfo)
			}
		}

		// 요청정보가있을때
		if len(pRequest.CartMmbGrdSaveList) > 0 {

			var (
				cartMmbGrdList  []dbmlmafiacart.CartMmbGrd      //카르텔회원등급목록
				cartBrdAuthInfo []dbmlmafiacart.CartBrdAuthInfo //카르텔게시판권한정보
				cartBrdRegId    []string                        //카르텔게시판등록ID
			)

			// 카르텔 게시판 전체 조회
			d1 := db.Select(`cart_brd_reg_id`).Table(`cart_brd`).Where(`cart_reg_id = ?`, res.CartRegId)
			err = d1.Scan(&cartBrdRegId).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdSave-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
				return false, bcnmafiacommon.E001205025, bcnmafiacommon.E001205025Msg, resp
			}

			// 트랜잭션 Start
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					tx.Rollback()
				}
			}()

			for i, value := range finalAddGrdList {
				cartMmbGrd := dbmlmafiacart.CartMmbGrd{}

				// upsert 등급생성
				if len(value.CartMmbGrdNo) == 0 {
					cartMmbGrd.CartMmbGrdRegId = utility.MakeBizID("CG", 6)
					cartMmbGrd.CartRegId = res.CartRegId
					cartMmbGrd.CartMmbDvCd = "CA02500003"
					cartMmbGrd.CartMmbGrdNo = utility.MakeBizNumber("CG", 18)
					cartMmbGrd.CartMmbGrdNm = value.CartMmbGrdNm
					cartMmbGrd.UseYn = value.UseYn
					cartMmbGrd.BaseAuthYn = value.BaseAuthYn
					cartMmbGrd.AuthSeq = 1 + int64(i)
					cartMmbGrd.NftHoldQnt = value.NftHoldQnt
					cartMmbGrd.Scor = value.Scor
					cartMmbGrd.Regdt = srvrTime
					cartMmbGrd.Regr = pMmbInfo.MmbRegId

					// 각 게시판 별 회원등급에 따른 권한 create
					cartBrdAuthInfo = make([]dbmlmafiacart.CartBrdAuthInfo, len(cartBrdRegId))
					for idx, value := range cartBrdRegId {
						cartBrdAuthInfo[idx].CartBrdRegId = value
						cartBrdAuthInfo[idx].CartMmbGrdRegId = cartMmbGrd.CartMmbGrdRegId
						cartBrdAuthInfo[idx].Reg = "Y"
						cartBrdAuthInfo[idx].Inq = "Y"
						cartBrdAuthInfo[idx].Chg = "Y"
						cartBrdAuthInfo[idx].Del = "Y"
						cartBrdAuthInfo[idx].Mvg = "N"
						cartBrdAuthInfo[idx].AdmnAuthYn = "N"
						cartBrdAuthInfo[idx].Regdt = srvrTime
						cartBrdAuthInfo[idx].Regr = pMmbInfo.MmbRegId
						cartBrdAuthInfo[idx].Moddt = sql.NullTime{Time: srvrTime, Valid: true}
						cartBrdAuthInfo[idx].Modifr = pMmbInfo.MmbRegId
					}

					if err = tx.Create(&cartBrdAuthInfo).Error; err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->CncrnCre-->Create", err.Error())
						tx.Rollback()
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
						return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg, resp
					}

					// upsert - 등급수정
				} else {
					cartMmbGrd.CartMmbGrdNo = value.CartMmbGrdNo
					db.Find(&cartMmbGrd, &cartMmbGrd)
					cartMmbGrd.CartMmbGrdNm = value.CartMmbGrdNm
					cartMmbGrd.AuthSeq = 1 + int64(i)
					cartMmbGrd.NftHoldQnt = value.NftHoldQnt
					cartMmbGrd.Scor = value.Scor
					cartMmbGrd.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
					cartMmbGrd.Modifr = pMmbInfo.MmbRegId
				}
				cartMmbGrdList = append(cartMmbGrdList, cartMmbGrd)
			}

			cartMmbGrdUpSert := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "cart_mmb_grd_no"}},
				UpdateAll: true,
			}).Create(&cartMmbGrdList)

			if cartMmbGrdUpSert.Error != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdSave-->Upsert", cartMmbGrdUpSert.Error.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205025, cartMmbGrdUpSert.Error.Error())
				return false, bcnmafiacommon.E001205025, bcnmafiacommon.E001205025Msg, resp
			}

			// 트랜잭션 COMMIT and 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdSave->Commit Error", txErr.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg, resp
			}
		}
		// 권한없는 경우
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdSave-->cartAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205000)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, resp
	}

	return true, "", "", resp
}

// CartMmbGrdDel : 카르텔회원등급삭제
// @Summary : MAF_076
// @Description : 개별카르텔에서의 알림(댓글, 공지) 확인
func CartMmbGrdDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMmbGrdDelReqInfo) (bool, string, string, bmlmafiacart.CartMmbGrdDelReplyInfo) {

	var (
		resp bmlmafiacart.CartMmbGrdDelReplyInfo
	)

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->cartAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205026, bcnmafiacommon.E001205026Msg, resp
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 개설자, 운영자(운영자 임명코드, 회원등급관리여부 Y)의 경우 회원등급삭제(미사용)
	if (strings.Compare(res.CartAllAuthYn, "Y") == 0) || (strings.Compare(res.CartMmbDvCd, "CA00500001") == 0 && strings.Compare(res.CartMmbGrdMgntYn, "Y") == 0) {

		d1 := db.Table("cart_mmb_grd").Where("cart_mmb_grd_no = ? AND cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?) AND base_auth_yn = 'N'", pRequest.CartMmbGrdNo, pRequest.CartNo)
		err := d1.Updates(map[string]interface{}{
			"use_yn": pRequest.UseYn,    // 사용여부
			"moddt":  srvrTime,          // 수정일
			"modifr": pMmbInfo.MmbRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdDel-->cartMmbGrd-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205026)
			return false, bcnmafiacommon.E001205026, bcnmafiacommon.E001205026Msg, resp
		}
	}
	return true, "", "", resp
}

// ApvWatgMmbListInqV110 : 승인대기회원목록조회V110
// @Summary : MAF_091
// @Description :카르텔 가입승인 대기회원 목록
func ApvWatgMmbListInqV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pApvWatgMmbListReq *bmlmafiacart.ApvWatgMmbListReq) (bool, string, string, bmlmafiacart.ApvWatgMmbListReplyV110) {
	var (
		apvWatgMmbListReply bmlmafiacart.ApvWatgMmbListReplyV110 // 승인대기회원목록 회신
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pApvWatgMmbListReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->cartAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205001, bcnmafiacommon.E001205001Msg, apvWatgMmbListReply
	}

	// 개설자, 운영자(운영자 임명코드, 회원관리여부 Y)의 경우 승인대기회원목록조회
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0 && strings.Compare(resp.CartMmbMgntYn, "Y") == 0) {

		// 가입대기인원 Cnt
		d1 := db.Select("mnci.mmb_reg_id").Table("cart c")
		d1 = d1.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id AND c.cart_no = ? AND mnci.cart_ntry_st_cd = 'CA00300001'", pApvWatgMmbListReq.CartNo)
		d1 = d1.Joins("INNER JOIN mmb_info mi on mnci.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
		err = d1.Count(&apvWatgMmbListReply.TotMmbCnt).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->apvWatgMmbCnt", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
			return false, bcnmafiacommon.E001205001, bcnmafiacommon.E001205001Msg, apvWatgMmbListReply
		}

		subQuery := db.Select("mmb_reg_id, mmb_no, nick").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.MblePaginate(int(pApvWatgMmbListReq.PageNo), int(pApvWatgMmbListReq.Pagerecnum), "mnci.ntry_reqdt ASC"))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("mi.mmb_no, IFNULL(mpi.file_logic_path, '') as img_logic_path, mi.nick")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as mi", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart_info mnci ON mi.mmb_reg_id = mnci.mmb_reg_id AND mnci.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnci.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND mi.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+strings.TrimSpace(pApvWatgMmbListReq.Srchw)+"%")
		if err = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbListV110).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->apvWatgMmbList", dbApvWatgMmbList.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205001, err.Error())
			return false, bcnmafiacommon.E001205001, bcnmafiacommon.E001205001Msg, apvWatgMmbListReply
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbListV110 == nil {
			apvWatgMmbListReply.ApvWatgCartMmbListV110 = make([]bmlmafiacart.ApvWatgCartMmbListV110, 0)
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ApvWatgMmbListInq-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ApvWatgMmbListInq-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, apvWatgMmbListReply
	}
	return true, "", "", apvWatgMmbListReply
}

// CartMmbListInqV110 : 카르텔회원목록조회V110
// @Summary : MAF_091-7
// @Description : 카르텔활동회원 목록
func CartMmbListInqV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiacart.CartMmbListReq) (bool, string, string, bmlmafiacart.CartMmbListReplyV110) {

	var (
		cartMmbListReply bmlmafiacart.CartMmbListReplyV110 // 카르텔회원목록회신
	)
	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pCartMmbListReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbListInq-->cartAuthInfo-->loginMmbAuth, loginMmbNo : ", pMmbInfo.MmbNo, err.Error())
		return false, bcnmafiacommon.E001205003, bcnmafiacommon.E001205003Msg, cartMmbListReply
	}

	// 개설자, 운영자(운영자 임명코드, 회원관리여부 Y)의 경우 회원목록조회
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0 && strings.Compare(resp.CartMmbMgntYn, "Y") == 0) {

		// 활동중 회원 Cnt
		d1 := db.Select("mnci.mmb_reg_id").Table("cart c")
		d1 = d1.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id AND c.cart_no = ? AND mnci.cart_ntry_st_cd = 'CA00300004'", pCartMmbListReq.CartNo)
		d1 = d1.Joins("INNER JOIN mmb_info mi on mnci.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
		err = d1.Count(&cartMmbListReply.TotMmbCnt).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbListInq-->CartMmbCnt", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
			return false, bcnmafiacommon.E001205003, bcnmafiacommon.E001205003Msg, cartMmbListReply
		}

		subQuery := db.Select("mmb_reg_id, mmb_no, nick").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.MblePaginate(int(pCartMmbListReq.PageNo), int(pCartMmbListReq.Pagerecnum), "cmg.cart_mmb_dv_cd ASC, cmg.auth_seq DESC, ntry_aprdt DESC"))
		dbCartMmbList = dbCartMmbList.Select("mi.mmb_no, IFNULL(mpi.file_logic_path, '') as img_logic_path, mi.nick, cmg.cart_mmb_dv_cd, cmg.cart_mmb_grd_nm")
		dbCartMmbList = dbCartMmbList.Table("(?) as mi", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart_info mnci ON mi.mmb_reg_id = mnci.mmb_reg_id AND mnci.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnci.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND mi.nick LIKE ?", pCartMmbListReq.CartNo, "%"+strings.TrimSpace(pCartMmbListReq.Srchw)+"%")
		if err = dbCartMmbList.Scan(&cartMmbListReply.CartActMmbListV110).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbListInq-->cartMmbList", dbCartMmbList.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205003, err.Error())
			return false, bcnmafiacommon.E001205003, bcnmafiacommon.E001205003Msg, cartMmbListReply
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartActMmbListV110 == nil {
			cartMmbListReply.CartActMmbListV110 = make([]bmlmafiacart.CartActMmbListV110, 0)
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbListInq-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbListInq-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, cartMmbListReply
	}
	return true, "", "", cartMmbListReply
}

// CartMmbApvV110 : 카르텔회원승인V110
// @Summary : MAF_091
// @Description : 가입대기중인 회원을 가입승인
func CartMmbApvV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvInfoReq *bmlmafiacart.MmbApvInfoReq) (bool, string, string, bmlmafiacart.MmbApvInfoReply) {

	var (
		res               bmlmafiacart.MmbApvInfoReply // 회신정보
		CartMmbBasicRegId string                       // 최초가입시 등급 등록 id
		ApvTgtMmbRegId    string                       // 승인 대상 회원 등록 id
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pMmbApvInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbApv->cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205005Msg, res
	}

	// 해당 카르텔의 가입직후 등급 등록 id 조회
	dbMmbGrdCd := db.Select("cart_mmb_grd_reg_id").Table("cart_mmb_grd").Where("cart_reg_id = ? AND base_auth_yn = ? AND cart_mmb_dv_cd = ?", resp.CartRegId, "Y", "CA02500003")
	if err := dbMmbGrdCd.Find(&CartMmbBasicRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbGrdRegId-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbGrdRegId-->Find", bcnmafiacommon.E001205004+":"+bcnmafiacommon.E001205004Msg)
		return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205005Msg, res
	}

	// 가입승인대상의 회원등록ID
	d1 := db.Select("mi.mmb_reg_id").Table("(SELECT mmb_reg_id FROM mmb_info WHERE mmb_st_cd = 'MB00500005' AND mmb_no = ?) mi", pMmbApvInfoReq.ApvMmbNo)
	if err := d1.Find(&ApvTgtMmbRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbGrdRegId-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbGrdRegId-->Find", bcnmafiacommon.E001205004+":"+bcnmafiacommon.E001205004Msg)
		return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205005Msg, res
	}

	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	// 개설자, 운영자(운영 임명코드, 회원관리여부 Y)의 경우 가입승인
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0 && strings.Compare(resp.CartMmbMgntYn, "Y") == 0) {

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 회원 승인
		err = tx.Exec(`
		UPDATE mmb_ntry_cart_info mnci
		SET
		mnci.cart_ntry_st_cd = 'CA00300004',
		mnci.ntry_aprdt = ?,
		mnci.cart_mmb_grd_reg_id = ?,
		mnci.moddt = ?,
		mnci.modifr = ?
		WHERE mnci.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnci.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, srvrTime, CartMmbBasicRegId, srvrTime, pMmbInfo.MmbRegId, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbApv-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205005, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205005Msg, res
		}
		// 해당 카르텔 인원 +1
		err = tx.Exec(`
		UPDATE cart c
		SET
		c.cur_mmb_cnt = c.cur_mmb_cnt + 1,
		c.moddt = ?,
		c.modifr = ?
		WHERE c.cart_no = ?
		`, srvrTime, pMmbInfo.MmbRegId, pMmbApvInfoReq.CartNo).Error

		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbApv-->CartMmbCnt-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205005, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205005Msg, res
		}

		var (
			cartBrd  dbmlmafiacart.CartBrd
			cartBrds []dbmlmafiacart.CartBrd

			mmbCartBrdBkmk  dbmlmafiacart.MmbCartBrdBkmk
			mmbCartBrdBkmks []dbmlmafiacart.MmbCartBrdBkmk
		)

		// 카르텔 자동등록 게시판 조회
		cartBrd.CartRegId = resp.CartRegId
		// 게시판 사용중
		cartBrd.BrdStCd = bcnmafiacart.CartBrdUsing
		// 자동등록 게시판 여부
		cartBrd.AutoRegYn = bcnmafiacart.FlagY
		if err = tx.Find(&cartBrds, &cartBrd).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbApv-->Find-->cartBrd", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205054, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205054, bcnmafiacommon.E001205005Msg, res
		}

		if len(cartBrds) > 0 {
			for _, v := range cartBrds {
				mmbCartBrdBkmk.MmbRegId = ApvTgtMmbRegId
				mmbCartBrdBkmk.CartBrdRegId = v.CartBrdRegId
				mmbCartBrdBkmk.BrdBkmkStCd = "CA03500002"
				mmbCartBrdBkmk.Regdt = srvrTime
				mmbCartBrdBkmk.Regr = pMmbInfo.MmbRegId

				mmbCartBrdBkmks = append(mmbCartBrdBkmks, mmbCartBrdBkmk)
			}
		}
		//mmbCartBrdBkmk := dbmlmafiacart.MmbCartBrdBkmk{
		//	MmbRegId:     ApvTgtMmbRegId,
		//	CartBrdRegId: ,
		//	BrdBkmkStCd:  "CA03500002",
		//	Regdt:        srvrTime,
		//	Regr:         pMmbInfo.MmbRegId,
		//}

		if err := tx.Create(&mmbCartBrdBkmks).Error; err != nil {
			utility.PrintLog("", bcncommon.SystemLogError, "CartMmbApv-->Create-->mmbCartBrdBkmk", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205055, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205055, bcnmafiacommon.E001205005Msg, res
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbApv->Commit Error", txErr.Error())
			return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205056Msg, res
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbApv-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbApv-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, res
	}
	return true, "", "", res
}

// CartMmbApvDelV110 : 카르텔회원승인삭제V110
// @Summary : MAF_091
// @Description : 가입승인대기회원을 목록에서 삭제
func CartMmbApvDelV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvDelInfoReq *bmlmafiacart.MmbApvDelInfoReq) (bool, string, string, bmlmafiacart.MmbApvDelInfoReply) {
	var (
		res bmlmafiacart.MmbApvDelInfoReply // 회신정보
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pMmbApvDelInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbApv->cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205005, bcnmafiacommon.E001205005Msg, res
	}

	// 개설자, 운영자(운영 임명코드, 회원관리여부 Y)의 경우 승인거부(삭제)
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0 && strings.Compare(resp.CartMmbMgntYn, "Y") == 0) {

		subQuery1 := db.Select("mi.mmb_reg_id").Table("mmb_info mi").Where("mmb_no = ?", pMmbApvDelInfoReq.ApvMmbNo)
		subQuery2 := db.Select("c.cart_reg_id").Table("cart c").Where("c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
		dbMmbApvDel := db.Where("mmb_reg_id = (?) AND cart_reg_id = (?) AND cart_ntry_st_cd = 'CA00300001'", subQuery1, subQuery2)
		err = dbMmbApvDel.Delete(dbmlmafiacart.MmbNtryCartInfo{}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbApvDel-->Delete", err.Error())
			return false, bcnmafiacommon.E001205006, bcnmafiacommon.E001205006Msg, res
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbApvDel-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbApvDel-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, res
	}
	return true, "", "", res
}

// CartMmbStopV110 : 카르텔회원정지V110
// @Summary : MAF_091-7, 092
// @Description : 활동하는 회원중 선택한 회원 정지(정지기간 7,15,30 일)
func CartMmbStopV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbStopInfoReq *bmlmafiacart.MmbStopInfoReq) (bool, string, string, bmlmafiacart.MmbStopInfoReply) {

	var (
		res bmlmafiacart.MmbStopInfoReply // 회신정보

		endDt      time.Time
		dayNum     = 0
		cartMmbGrd bmlmafiacart.CartMmbGrd
	)

	// 정지 기간
	switch pMmbStopInfoReq.CartStopTrmCd {
	case "CA01600001":
		dayNum = 7
	case "CA01600002":
		dayNum = 15
	case "CA01600003":
		dayNum = 30
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbStop-->CartStopTrmCd :", pMmbStopInfoReq.CartStopTrmCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205020)
		return false, bcnmafiacommon.E001205020, bcnmafiacommon.E001205020Msg, res
	}

	// 정지 만료일
	srvrTime, _ := utility.GetSrvrTime(db)
	endDt = srvrTime.AddDate(0, 0, dayNum)

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pMmbStopInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205007Msg, res
	}

	// 정지대상의 카르텔회원등급 확인
	d1 := db.Select("cmg.cart_mmb_dv_cd, mncai.admin_appott_st_cd").Table("cart c")
	d1 = d1.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND mnci.cart_ntry_st_cd = 'CA00300004'")
	d1 = d1.Joins("LEFT OUTER JOIN mmb_ntry_cart_admin_info mncai ON mnci.mmb_reg_id = mncai.mmb_reg_id")
	d1 = d1.Joins("INNER JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
	d1 = d1.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnci.mmb_reg_id AND c.cart_no = ? AND mi.mmb_no = ?", pMmbStopInfoReq.CartNo, pMmbStopInfoReq.StopMmbNo)
	err = d1.Find(&cartMmbGrd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbStop-->stopMmbGrd", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205007, err.Error())
		return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205007Msg, res
	}

	// 개설자, 운영자(운영자 임명코드, 회원관리여부 Y)의 경우 회원정지
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0 && strings.Compare(resp.CartMmbMgntYn, "Y") == 0) {

		// 정지대상이 개설자나 운영자가 아닐경우에 정지
		if !(strings.Compare(cartMmbGrd.MmbGrdDvCd, "CA02500001") == 0 || (strings.Compare(cartMmbGrd.MmbGrdDvCd, "CA02500002") == 0 && strings.Compare(cartMmbGrd.AdminStCd, "CA00500001") == 0)) {

			err = db.Exec(`
				UPDATE mmb_ntry_cart_info mnci
				SET
				mnci.cart_ntry_st_cd = 'CA00300005',
				mnci.stop_strdt = ?,
				mnci.stop_enddt = ?,
				mnci.moddt = ?,
				mnci.modifr = ?
				WHERE mnci.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnci.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
				`, srvrTime, endDt, srvrTime, pMmbInfo.MmbRegId, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbStop-->Updates", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205007, err.Error())
				return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205007Msg, res
			}
			return true, "", "", res

		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->MmbGrdCd-->bosOrUnbos")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->MmbGrdCd-->bosOrUnbos", bcncommon.E000100001+":"+bcnmafiacommon.E001205007Msg)
			return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205007Msg, res
		}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->cartAuthInfo", resp)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
	return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, res
}

// CartMmbCmplsWtddtV110 : 카르텔회원강제탈퇴V110
// @Summary : MAF_091-7, 092-1
// @Description : 활동하는 회원중 선택한 회원 강제탈퇴
func CartMmbCmplsWtddtV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbCmplsWtddtInfoReq *bmlmafiacart.MmbCmplsWtddtInfoReq) (bool, string, string, bmlmafiacart.MmbCmplsWtddtInfoReply) {

	var (
		res        bmlmafiacart.MmbCmplsWtddtInfoReply // 회신정보
		cartMmbGrd bmlmafiacart.CartMmbGrd             // 카르텔회원등급
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pMmbCmplsWtddtInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205008, bcnmafiacommon.E001205008Msg, res
	}

	// 강제탈퇴대상의 카르텔회원등급 확인
	d1 := db.Select("cmg.cart_mmb_dv_cd, mncai.admin_appott_st_cd").Table("cart c")
	d1 = d1.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND mnci.cart_ntry_st_cd = 'CA00300004'")
	d1 = d1.Joins("INNER JOIN mmb_ntry_cart_admin_info mncai ON mnci.cart_reg_id = mncai.cart_reg_id")
	d1 = d1.Joins("INNER JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
	d1 = d1.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnci.mmb_reg_id AND c.cart_no = ? AND mi.mmb_no = ?", pMmbCmplsWtddtInfoReq.CartNo, pMmbCmplsWtddtInfoReq.WtddtMmbNo)
	err = d1.Find(&cartMmbGrd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCmplsWtddt-->CmplsWtddtMmbGrd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205008, err.Error())
		return false, bcnmafiacommon.E001205008, bcnmafiacommon.E001205008Msg, res
	}
	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	// 개설자, 운영자(운영자 임명코드, 회원관리여부 Y)의 경우 강제탈퇴
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0 && strings.Compare(resp.CartMmbMgntYn, "Y") == 0) {

		// 강제탈퇴대상이 개설자나 운영자가 아니며 카르텔탈퇴상태가 아닐때 강제탈퇴
		if !(strings.Compare(cartMmbGrd.MmbGrdDvCd, "CA02500001") == 0 || (strings.Compare(cartMmbGrd.MmbGrdDvCd, "CA02500002") == 0 && strings.Compare(cartMmbGrd.AdminStCd, "CA00500001") == 0)) {
			// 트랜잭션 Start
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					tx.Rollback()
				}
			}()

			dMmbNtryCart := tx.Table("mmb_ntry_cart_info").Where("mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pMmbCmplsWtddtInfoReq.WtddtMmbNo).Where("cart_reg_id = ?", resp.CartRegId)
			err := dMmbNtryCart.Updates(map[string]interface{}{
				"cart_mmb_grd_reg_id": "",                // 카르텔회원등급등록ID
				"cart_ntry_st_cd":     "CA00300007",      // 카르텔가입상태코드
				"ntry_reqdt":          &time.Time{},      // 가입요청일
				"ntry_aprdt":          &sql.NullTime{},   // 가입승인일
				"stop_strdt":          &sql.NullTime{},   // 정지시작일
				"stop_enddt":          &sql.NullTime{},   // 정지종료일
				"stop_reledt":         &sql.NullTime{},   // 정지해제일
				"wtddt":               srvrTime,          // 탈퇴일
				"cart_acqs_scor":      int64(0),          // 카르텔취득점수
				"noti_notc_yn":        "",                // 공지글알림여부
				"coment_notc_yn":      "",                // 댓글알림여부
				"vist_tcnt":           int64(0),          // 방문횟수
				"nrst_vistdt":         &sql.NullTime{},   // 최근방문일
				"mmb_grd_ag_calc_yn":  "",                // 회원등급재계산여부
				"moddt":               srvrTime,          // 수정일
				"modifr":              pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCmplsWtddt-->mmbNtryCartInfo-->Updates", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205008, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E001205008, bcnmafiacommon.E001205008Msg, res
			}

			// 게시판 즐겨찾기 초기화
			err = tx.Exec(`
						DELETE mmb_cart_brd_bkmk
						FROM mmb_cart_brd_bkmk
						JOIN cart_brd ON mmb_cart_brd_bkmk.cart_brd_reg_id = cart_brd.cart_brd_reg_id
						WHERE mmb_cart_brd_bkmk.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND cart_brd.cart_reg_id = ?
							`, pMmbCmplsWtddtInfoReq.WtddtMmbNo, resp.CartRegId).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCmplsWtddt-->mmbCartBrdBkmk-->Delete", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205058, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E001205058, bcnmafiacommon.E001205008Msg, res
			}

			// 강제탈퇴시 해당 카르텔 인원 -1
			err = tx.Exec(`
			UPDATE cart c
			SET
			c.cur_mmb_cnt = cur_mmb_cnt - 1,
			c.moddt = ?,
			c.modifr = ?
			WHERE c.cart_no = ?
			`, srvrTime, pMmbInfo.MmbRegId, pMmbCmplsWtddtInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCmplsWtddt->CartMmbCnt-->Update", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205008, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E001205008, bcnmafiacommon.E001205008Msg, res
			}

			// 트랜잭션 COMMIT or 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt->Commit Error", txErr.Error())
				return false, bcnmafiacommon.E001205008, bcnmafiacommon.E001205008Msg, res
			}

			return true, "", "", res

		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbCmplsWtddt-->MmbGrdCd-->bosOrUnbos")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbCmplsWtddt-->MmbGrdCd-->bosOrUnbos", bcncommon.E000100001+":"+bcnmafiacommon.E001205008Msg)
			return false, bcnmafiacommon.E001205057, bcnmafiacommon.E001205057Msg, res
		}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbCmplsWtddt-->cartAuthInfo", resp)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbCmplsWtddt-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
	return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, res
}

// CartStopMmbListInqV110 : 카르텔정지회원목록조회V110
// @Summary : MAF_094
// @Description : 해당 카르텔의 정지회원목록 - 남은 정지기간
func CartStopMmbListInqV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartStopMmbListReq *bmlmafiacart.CartStopMmbListReq) (bool, string, string, bmlmafiacart.CartStopMmbListReply) {
	var cartStopMmbListReply bmlmafiacart.CartStopMmbListReply

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pCartStopMmbListReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205009, bcnmafiacommon.E001205009Msg, bmlmafiacart.CartStopMmbListReply{}
	}

	// 개설자, 운영자(운영자 임명코드, 회원관리여부 Y)의 경우 정지회원목록조회
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0 && strings.Compare(resp.CartMmbMgntYn, "Y") == 0) {

		// 정지회원 Cnt
		d1 := db.Select("mnci.mmb_reg_id").Table("cart c")
		d1 = d1.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id AND c.cart_no = ? AND mnci.cart_ntry_st_cd = 'CA00300005'", pCartStopMmbListReq.CartNo)
		d1 = d1.Joins("INNER JOIN mmb_info mi on mnci.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
		err = d1.Count(&cartStopMmbListReply.TotMmbCnt).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartStopMmbListInq-->CartStopMmbCnt", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205009, err.Error())
			return false, bcnmafiacommon.E001205009, bcnmafiacommon.E001205009Msg, bmlmafiacart.CartStopMmbListReply{}
		}

		subQuery := db.Select("mmb_reg_id, mmb_no, nick").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
		dbStopMmbList := db.Scopes(utility.MblePaginate(int(pCartStopMmbListReq.PageNo), int(pCartStopMmbListReq.Pagerecnum), "d_day ASC"))
		dbStopMmbList = dbStopMmbList.Select("mi.mmb_no, IFNULL(mpi.file_logic_path, '') as img_logic_path, mi.nick, cmg.cart_mmb_grd_nm, DATEDIFF(mnci.stop_enddt, NOW()) AS d_day")
		dbStopMmbList = dbStopMmbList.Table("(?) as mi", subQuery)
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN mmb_ntry_cart_info mnci ON mi.mmb_reg_id = mnci.mmb_reg_id AND mnci.cart_ntry_st_cd = 'CA00300005'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN cart c ON mnci.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbStopMmbList = dbStopMmbList.Where("c.cart_no = ? AND mi.nick LIKE ?", pCartStopMmbListReq.CartNo, "%"+strings.TrimSpace(pCartStopMmbListReq.Srchw)+"%")
		if err = dbStopMmbList.Scan(&cartStopMmbListReply.CartStopMmbList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartStopMmbListInq-->cartStopMmbList", dbStopMmbList.Error.Error())
			return false, bcnmafiacommon.E001205009, bcnmafiacommon.E001205009Msg, bmlmafiacart.CartStopMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartStopMmbListReply.CartStopMmbList == nil {
			cartStopMmbListReply.CartStopMmbList = make([]bmlmafiacart.CartStopMmbList, 0)
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbStop-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, bmlmafiacart.CartStopMmbListReply{}
	}
	return true, "", "", cartStopMmbListReply
}

// CartStopMmbRlsV110 : 카르텔정지회원해제V110
// @Summary : MAF_094, MAF_095
// @Description : 아직 정지기간이 남아있는 회원을 현시간부로 정지해제, 활동회원으로 변경
func CartStopMmbRlsV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbStopRlsReq *bmlmafiacart.CartMmbStopRlsReq) (bool, string, string, bmlmafiacart.CartMmbStopRlsReply) {

	var (
		res bmlmafiacart.CartMmbStopRlsReply
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pCartMmbStopRlsReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205010, bcnmafiacommon.E001205010Msg, res
	}

	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	// 개설자, 운영자(운영자 임명코드, 회원관리여부 Y)의 경우 회원정지해제
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0 && strings.Compare(resp.CartMmbMgntYn, "Y") == 0) {

		err = db.Exec(`
		UPDATE mmb_ntry_cart_info mnci
		SET
		mnci.cart_ntry_st_cd = 'CA00300004',
		mnci.stop_reledt = ?,
		mnci.moddt = ?,
		mnci.modifr = ?
		WHERE mnci.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnci.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, srvrTime, srvrTime, pMmbInfo.MmbRegId, pCartMmbStopRlsReq.RlsMmbNo, pCartMmbStopRlsReq.CartNo).Error

		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartStopMmbRls-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205010, err.Error())
			return false, bcnmafiacommon.E001205010, bcnmafiacommon.E001205010Msg, res
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartStopMmbRls-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartStopMmbRls-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg, res
	}
	return true, "", "", res
}

// CartWtddtV110 : 카르텔탈퇴V110
// @Summary : MAF_083
// @Description : 가입한 카르텔 탈퇴
func CartWtddtV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartWtddtInfoReq *bmlmafiacart.CartWtddtInfoReq) (bool, string, string) {

	var (
		cartWtddtMmbInfo bmlmafiacart.CartWtddtMmbInfo // 카르텔탈퇴회원등급코드
		cartStCd         string                        // 카르텔 상태 코드
	)

	// 회원 가입 카르텔 정보 조회
	dbSelCartMmbGrdCd := db.Select(`
		mnci.cart_reg_id,
		cmg.cart_mmb_dv_cd,
		mnci.cart_ntry_st_cd,
		mncai.admin_appott_st_cd
	`)
	dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Table("mmb_ntry_cart_info mnci")
	dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Joins("INNER JOIN cart c ON c.cart_reg_id = mnci.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartWtddtInfoReq.CartNo)
	dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Joins("INNER JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
	dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Joins("LEFT OUTER JOIN mmb_ntry_cart_admin_info mncai ON mncai.mmb_reg_id = mnci.mmb_reg_id")
	dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Where("mnci.mmb_reg_id = ?", pMmbInfo.MmbRegId)

	if err := dbSelCartMmbGrdCd.Find(&cartWtddtMmbInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->mmbNtryCart", err.Error())
		return false, bcnmafiacommon.E001205023, bcnmafiacommon.E001205059Msg
	}

	// 카르텔 상태코드 조회
	d1 := db.Select(`
		c.cart_st_cd
	`)
	d1 = d1.Table(`cart c`)
	d1 = d1.Where(`c.cart_no = ?`, pCartWtddtInfoReq.CartNo)
	if err := d1.Find(&cartStCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->cartStCd-->Find", err.Error())
		return false, bcncommon.E000100001, bcnmafiacommon.E001205059Msg
	}

	// 카르텔이 운영중 상태일때만 탈퇴가능
	if strings.Compare(cartStCd, "CA00100002") == 0 {

		// 카르텔 탈퇴자가 운영자인 경우
		if strings.Compare(cartWtddtMmbInfo.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(cartWtddtMmbInfo.AdminAppottStCd, "CA00500001") == 0 && strings.Compare(cartWtddtMmbInfo.CartNtryStCd, "CA00300004") == 0 && strings.Compare(pMmbInfo.MmbStCd, "MB00500005") == 0 {

			// 트랜잭션 Start
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					tx.Rollback()
				}
			}()

			// 회원가입 카르텔 정보에 탈퇴 정보 업데이트
			srvrTime, _ := utility.GetSrvrTime(db)
			dMmbNtryCart := tx.Table("mmb_ntry_cart_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", cartWtddtMmbInfo.CartRegId)
			err := dMmbNtryCart.Updates(map[string]interface{}{
				"cart_mmb_grd_reg_id": "",                // 카르텔회원등급등록ID
				"cart_ntry_st_cd":     "CA00300006",      // 카르텔가입상태코드
				"ntry_reqdt":          &time.Time{},      // 가입요청일
				"ntry_aprdt":          &sql.NullTime{},   // 가입승인일
				"stop_strdt":          &sql.NullTime{},   // 정지시작일
				"stop_enddt":          &sql.NullTime{},   // 정지종료일
				"stop_reledt":         &sql.NullTime{},   // 정지해제일
				"wtddt":               srvrTime,          // 탈퇴일
				"cart_acqs_scor":      int64(0),          // 카르텔취득점수
				"noti_notc_yn":        "",                // 공지글알림여부
				"coment_notc_yn":      "",                // 댓글알림여부
				"vist_tcnt":           int64(0),          //방문횟수
				"nrst_vistdt":         &sql.NullTime{},   //최근방문일
				"mmb_grd_ag_calc_yn":  "",                //회원등급재계산여부
				"moddt":               srvrTime,          // 수정일
				"modifr":              pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->dMmbNtryCart-->Updates", err.Error())
				tx.Rollback()
				return false, "CM00000001", bcncommon.E000100001Msg
			}
			// 운영자 탈퇴시 해당회원의 카르텔권한 업데이트
			dCartAuthInfo := tx.Table("mmb_ntry_cart_admin_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", cartWtddtMmbInfo.CartRegId)
			err = dCartAuthInfo.Updates(map[string]interface{}{
				"admin_appott_st_cd":    "CA00500002",      // 운영자임명상태코드
				"admin_auth_dtdissl":    srvrTime,          // 운영자권한해임일
				"cart_all_auth_yn":      "N",               // 카르텔전체권한여부
				"cart_admin_mgnt_yn":    "N",               // 카르텔운영자관리여부
				"cart_mmb_mgnt_yn":      "N",               // 카르텔회원관리여부
				"cart_noti_mttr_reg_yn": "N",               // 카르텔공지사항등록여부
				"cart_brd_cre_yn":       "N",               // 카르텔게시판생성여부
				"cart_mmb_grd_mgnt_yn":  "N",               // 카르텔회원등급관리여부
				"moddt":                 srvrTime,          // 수정일
				"modifr":                pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->cartAuthInfo-->Updates", err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E001205060, bcnmafiacommon.E001205059Msg
			}

			// 게시판 즐겨찾기 초기화
			err = tx.Exec(`
						DELETE mmb_cart_brd_bkmk
						FROM mmb_cart_brd_bkmk
						JOIN cart_brd ON mmb_cart_brd_bkmk.cart_brd_reg_id = cart_brd.cart_brd_reg_id
						WHERE mmb_cart_brd_bkmk.mmb_reg_id = ? AND cart_brd.cart_reg_id = ?
							`, pMmbInfo.MmbRegId, cartWtddtMmbInfo.CartRegId).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->mmbCartBrdBkmk-->Delete", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205058, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E001205058, bcnmafiacommon.E001205059Msg
			}

			// 카르텔탈퇴시 가입한 카르텔 인원 -1
			err = tx.Exec(`
				UPDATE cart c
				SET
				c.cur_mmb_cnt = cur_mmb_cnt - 1,
				c.moddt = ?,
				c.modifr = ?
				WHERE c.cart_no = ?
			`, srvrTime, pMmbInfo.MmbRegId, pCartWtddtInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCnt-->Update", err.Error())
				tx.Rollback()
				return false, "", ""
			}

			// 트랜잭션 COMMIT or 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt->Commit Error", txErr.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 일반회원의의 경우 카르텔탈퇴
		} else if (strings.Compare(cartWtddtMmbInfo.CartMmbDvCd, "CA02500003") == 0 && strings.Compare(cartWtddtMmbInfo.CartNtryStCd, "CA00300004") == 0) && strings.Compare(pMmbInfo.MmbStCd, "MB00500005") == 0 {
			// 트랜잭션 Start
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					tx.Rollback()
				}
			}()

			// 회원가입 카르텔 정보에 탈퇴 정보 업데이트
			srvrTime, _ := utility.GetSrvrTime(db)
			dMmbNtryCart := tx.Table("mmb_ntry_cart_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", cartWtddtMmbInfo.CartRegId)
			err := dMmbNtryCart.Updates(map[string]interface{}{
				"cart_mmb_grd_reg_id": "",                // 카르텔회원등급등록ID
				"cart_ntry_st_cd":     "CA00300006",      // 카르텔가입상태코드
				"ntry_reqdt":          &time.Time{},      // 가입요청일
				"ntry_aprdt":          &sql.NullTime{},   // 가입승인일
				"stop_strdt":          &sql.NullTime{},   // 정지시작일
				"stop_enddt":          &sql.NullTime{},   // 정지종료일
				"stop_reledt":         &sql.NullTime{},   // 정지해제일
				"wtddt":               srvrTime,          // 탈퇴일
				"cart_acqs_scor":      int64(0),          // 카르텔취득점수
				"noti_notc_yn":        "",                // 공지글알림여부
				"coment_notc_yn":      "",                // 댓글알림여부
				"vist_tcnt":           int64(0),          //방문횟수
				"nrst_vistdt":         &sql.NullTime{},   //최근방문일
				"mmb_grd_ag_calc_yn":  "",                //회원등급재계산여부
				"moddt":               srvrTime,          // 수정일
				"modifr":              pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->dMmbNtryCart-->Updates", err.Error())
				tx.Rollback()
				return false, "CM00000001", bcncommon.E000100001Msg
			}

			// 게시판 즐겨찾기 초기화
			err = tx.Exec(`
						DELETE mmb_cart_brd_bkmk
						FROM mmb_cart_brd_bkmk
						JOIN cart_brd ON mmb_cart_brd_bkmk.cart_brd_reg_id = cart_brd.cart_brd_reg_id
						WHERE mmb_cart_brd_bkmk.mmb_reg_id = ? AND cart_brd.cart_reg_id = ?
							`, pMmbInfo.MmbRegId, cartWtddtMmbInfo.CartRegId).Error
			if err != nil {
				//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt-->CncrnDel-->Delete", err.Error())
				//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E001205008, bcnmafiacommon.E001205008Msg
			}

			// 카르텔탈퇴시 가입한 카르텔 인원 -1
			err = db.Exec(`
				UPDATE cart c
				SET
				c.cur_mmb_cnt = cur_mmb_cnt - 1,
				c.moddt = ?,
				c.modifr = ?
				WHERE c.cart_no = ?
			`, srvrTime, pMmbInfo.MmbRegId, pCartWtddtInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt->CartMmbCnt-->Updates", err.Error())
				tx.Rollback()
				return false, "", ""
			}
			// 트랜잭션 COMMIT or 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt->Commit Error", txErr.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartWtddt-->cartNtryStCd : ", cartWtddtMmbInfo.CartNtryStCd, " mmbStCd : ", pMmbInfo.MmbStCd)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartWtddt-->cartNtryStCd", bcncommon.E000100001+":"+bcnmafiacommon.E001205022Msg)
			return false, bcnmafiacommon.E001205022, bcnmafiacommon.E001205022Msg
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartWtddt-->carStCd : ", cartStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartWtddt-->cartStCd", bcncommon.E000100001+":"+bcnmafiacommon.E001205022Msg)
		return false, bcnmafiacommon.E001205022, bcnmafiacommon.E001205022Msg
	}
	return true, "", ""
}

// CartClseV110 : 카르텔폐쇄V110
// @Summary : MAF_083-1,
// @Description : 남은 회원이 1명일때만 폐쇄 가능(보스)
func CartClseV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartClseInfoReq *bmlmafiacart.CartClseInfoReq) (bool, string, string) {

	var (
		mmbStCd  string // 회원상태코드
		mmbCount int64  // 현재 카르텔 회원 수
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pCartClseInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartClse->cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205011, bcnmafiacommon.E001205011Msg
	}

	// 회원상태코드
	d2 := db.Select("mmb_st_cd").Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	if err = d2.Find(&mmbStCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg-->mmbStCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205023, err.Error())
		return false, bcnmafiacommon.E001205011, bcnmafiacommon.E001205011Msg
	}

	// 현재 카르텔 회원 수 카운팅
	err = db.Select("cur_mmb_cnt").Table("cart").Where("cart_no = ?", pCartClseInfoReq.CartNo).Find(&mmbCount).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartClse-->mmbCnt : ", mmbCount, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205011, err.Error())
		return false, bcnmafiacommon.E001205011, bcnmafiacommon.E001205011Msg
	}
	srvrTime, _ := utility.GetSrvrTime(db)

	// 카르텔 개설자일 경우만 카르텔 폐쇄
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 && strings.Compare(mmbStCd, "MB00500005") == 0 {

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 카르텔에 남아있는 회원 수가 1명일때 폐쇄(보스)
		if mmbCount == 1 {
			// 카르텔 상태 변경
			err = tx.Exec(`
			UPDATE cart c
			SET 
			c.cart_st_cd = 'CA00100004',
			c.cur_mmb_cnt = cur_mmb_cnt - 1,
			c.moddt = ?,
			c.modifr = ?
			WHERE c.cart_no = ? AND c.cart_st_cd = 'CA00100002'
		`, srvrTime, pMmbInfo.MmbRegId, pCartClseInfoReq.CartNo).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartClse-->Cart-->Updates", err.Error())
				return false, bcnmafiacommon.E001205011, bcnmafiacommon.E001205011Msg
			}

			// 카르텔 가입상태 변경
			err = tx.Exec(`
			UPDATE mmb_ntry_cart_info mnci
			SET 
			mnci.cart_mmb_grd_reg_id = "",
			mnci.cart_ntry_st_cd = 'CA00300006',
			mnci.moddt = ?,
			mnci.modifr = ?,
			mnci.wtddt = ?
			WHERE mnci.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?) AND mnci.mmb_reg_id = ?
		`, srvrTime, pMmbInfo.MmbRegId, srvrTime, pCartClseInfoReq.CartNo, pMmbInfo.MmbRegId).Error

			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartClse-->MmbNtryCart-->Updates", err.Error())
				return false, bcnmafiacommon.E001205011, bcnmafiacommon.E001205011Msg
			}

			// 트랜잭션 COMMIT or 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartWtddt->Commit Error", txErr.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 인원수가 1보다 많을떄
		} else if mmbCount > 1 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartClse-->mmbCnt : ", mmbCount)
			return false, bcnmafiacommon.E001205012, bcnmafiacommon.E001205012Msg
		}
		// 권한이 없는경우
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartClse-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartClse-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
	}
	return true, "", ""
}

// CartChgV110 : 카르텔수정V110
// @Summary : MAF_74(설정1, 설정2)
// @Description : 카르텔 수정(카르텔명, 카르텔설명, 가입승인여부, 카르텔관심사)
func CartChgV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartChgInfoReq *bmlmafiacart.CartChgInfoReq) (bool, string, string) {

	var (
		cartImgDBInfo bmlmafiacart.CartImgDBInfo
	)

	// 가입승인여부
	ntryApvYn := strings.ToUpper(strings.TrimSpace(pCartChgInfoReq.NtryApvYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(ntryApvYn, "Y") != 0 && strings.Compare(ntryApvYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ntryApvYn-->Compare", "'ntryApvYn' is not Y or N")
		return false, bcnmafiacommon.E001205013, bcnmafiacommon.E001205013Msg
	}

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pCartChgInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
	}

	d1 := db.Select(`
				cpi.img_logic_path as cart_prof_img_url,
				ccvi.img_logic_path as cart_cvr_img_url,
				cmcvi.img_logic_path as cart_mble_cvr_img_url
		`).Table(`(SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?) AS c`, pCartChgInfoReq.CartNo).
		Joins(`LEFT OUTER JOIN (SELECT img_logic_path, cart_reg_id FROM cart_img WHERE img_resol_cd = 'CM00300060') as cpi ON c.cart_reg_id = cpi.cart_reg_id`).
		Joins(`LEFT OUTER JOIN (SELECT img_logic_path, cart_reg_id FROM cart_img WHERE img_resol_cd = 'CM00300375') as cmcvi ON c.cart_reg_id = cmcvi.cart_reg_id`).
		Joins(`LEFT OUTER JOIN (SELECT img_logic_path, cart_reg_id FROM cart_img WHERE img_resol_cd = 'CM00301920') as ccvi ON c.cart_reg_id = ccvi.cart_reg_id`)
	// 카르텔 이미지 DB 정보 조회
	err = d1.Find(&cartImgDBInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg-->cartImgDBInfo-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001500025, err.Error())
		return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
	}
	srvrTime, _ := utility.GetSrvrTime(db)
	// 개설자인 경우만 카르텔 수정
	if strings.Compare(resp.CartAllAuthYn, "Y") == 0 && strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 {

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 카르텔이름, 카르텔설명, 가입승인여부, 수정일, 수정자 업데이트
		//subquery := db.Select("ci.img_logic_path").Table("cart c").Joins("INNER JOIN cart_img ci ON c.cart_reg_id = ci.cart_reg_id AND c.cart_no = ?").Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd = 'NF00100001' AND nft_crd_st_cd = 'NF00300004'", pProfInfoSaveReq.NftCrdNo, pMmbInfo.MmbRegId)
		dbCartChg := tx.Table("cart").Where("cart_no = ?", pCartChgInfoReq.CartNo)
		err = dbCartChg.Updates(map[string]interface{}{
			"cart_nm":       pCartChgInfoReq.CartNm,
			"cart_destn":    pCartChgInfoReq.CartDestn,
			"ntry_apv_yn":   pCartChgInfoReq.NtryApvYn,
			"cncrn_sphr_cd": pCartChgInfoReq.CncrnSphrCd,
			"moddt":         srvrTime,
			"modifr":        pMmbInfo.MmbRegId,
		}).Error
		// 에러
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg-->CartInfoChg-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205014, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
		}

		// 시분초 string
		nowTime := time.Now().Format("20060102150405")

		// 카르텔프로필이미지 변경
		if len(pCartChgInfoReq.CartProfImgUrl) > 0 {

			ext := path.Ext(pCartChgInfoReq.CartProfImgUrl)
			ext = strings.ToLower(ext)
			img, _, err := utility.S3GetImgFile(pCartChgInfoReq.CartProfImgUrl, useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
			if err != nil {
				fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
				return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
			}

			type ResizeList struct {
				size     int
				sizePath string
			}

			// 카르텔 프로필 경우 60, 100사이즈 필요함
			resizList := [3]ResizeList{
				{0, bcnmafiacart.ImgSize1},
				{60, bcnmafiacart.ImgSize60},
				{100, bcnmafiacart.ImgSize100},
			}

			// size를 돌면서 저장
			for _, s := range resizList {

				var cartProfImg image.Image

				cartProfImg = img

				// size가 있을경우만 리사이징
				if s.size > 0 {
					cartProfImg = imaging.Resize(img, s.size, s.size, imaging.Lanczos)
				}

				pTgtUrl := path.Join(bcnmafiamem.FileUploadCartImg, pCartChgInfoReq.CartNo, s.sizePath, "PROF"+nowTime+ext)
				err = utility.S3SaveImg(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, cartProfImg)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->CartProfImg->S3SaveImg")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205042)
					return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
				}

				u, err := url.Parse(cartImgDBInfo.CartProfImgUrl)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->CartProfImgUrl->Parse")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205043)
					return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
				}

				cartProfImgURL := strings.Replace(cartImgDBInfo.CartProfImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

				// 카르텔 프로필 이미지 업데이트
				cartProfImgUdt := dbmlmafiacart.CartImg{
					CartRegId:    resp.CartRegId,
					ImgResolCd:   s.sizePath,
					ImgPhycPath:  "",
					ImgLogicPath: cartProfImgURL,
					Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
					Modifr:       sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
				}
				err = tx.Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "cart_reg_id, img_resol_cd"}},
					UpdateAll: true,
				}).Create(&cartProfImgUdt).Error

				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg-->CartProfImg-->Upsert", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205044, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E001205044, bcnmafiacommon.E001205014Msg
				}

				// 기존에 있던 카르텔 프로필 이미지 삭제
				if len(cartImgDBInfo.CartProfImgUrl) > 0 {
					rslt, _, _ := utility.DeleteObject(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], cartImgDBInfo.CartProfImgUrl)
					if !rslt {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->DBCartProfImgUrl->AwsS3DeleteFile")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205051)
						return true, bcnmafiacommon.E001205051, bcnmafiacommon.E001205014Msg
					}
				}
			}
		}

		// 카르텔커버이미지 변경
		if len(pCartChgInfoReq.CartCvrImgUrl) > 0 {

			ext := path.Ext(pCartChgInfoReq.CartCvrImgUrl)
			ext = strings.ToLower(ext)
			img, _, err := utility.S3GetImgFile(pCartChgInfoReq.CartCvrImgUrl, useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
			if err != nil {
				fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
				return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
			}

			type ResizeList struct {
				width    int
				height   int
				sizePath string
			}

			// 카르텔 웹커버인 경우 원본,
			resizList := [2]ResizeList{
				{0, 0, bcnmafiacart.ImgSize1},
				{1920, 380, bcnmafiacart.ImgSize1920},
			}
			// size를 돌면서 저장
			for _, s := range resizList {

				var cartWebCovImg image.Image

				cartWebCovImg = img

				// size가 있을경우만 리사이징
				if s.width > 0 && s.height > 0 {
					cartWebCovImg = imaging.Resize(img, s.width, s.height, imaging.Lanczos)
				}

				pTgtUrl := path.Join(bcnmafiamem.FileUploadCartImg, pCartChgInfoReq.CartNo, s.sizePath, "WebCOV"+nowTime+ext)
				err = utility.S3SaveImg(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, cartWebCovImg)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->CartWebCovImg->S3SaveImg")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205045)
					return false, bcnmafiacommon.E001205045, bcnmafiacommon.E001205014Msg
				}

				u, err := url.Parse(cartImgDBInfo.CartProfImgUrl)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->CartWebCovImgUrl->Parse")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205046)
					return false, bcnmafiacommon.E001205046, bcnmafiacommon.E001205014Msg
				}

				cartWebCovImgURL := strings.Replace(cartImgDBInfo.CartCvrImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

				// 카르텔 웹커버 이미지 업데이트
				cartCovImgUdt := dbmlmafiacart.CartImg{
					CartRegId:    resp.CartRegId,
					ImgResolCd:   s.sizePath,
					ImgPhycPath:  "",
					ImgLogicPath: cartWebCovImgURL,
					Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
					Modifr:       sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
				}
				err = tx.Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "cart_reg_id, img_resol_cd"}},
					UpdateAll: true,
				}).Create(&cartCovImgUdt).Error

				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg-->CartWebCovImg-->Upsert", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205047, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E001205047, bcnmafiacommon.E001205014Msg
				}

				// 기존에 있던 카르텔 웹커버 이미지 삭제
				if len(cartImgDBInfo.CartCvrImgUrl) > 0 {
					rslt, _, _ := utility.DeleteObject(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], cartImgDBInfo.CartCvrImgUrl)
					if !rslt {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->DBCartCovImgUrl->AwsS3DeleteFile")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205052)
						return true, bcnmafiacommon.E001205052, bcnmafiacommon.E001205014Msg
					}
				}
			}
		}

		// 카르텔모바일커버이미지 변경
		if len(pCartChgInfoReq.CartMbleCvrImgUrl) > 0 {

			ext := path.Ext(pCartChgInfoReq.CartMbleCvrImgUrl)
			ext = strings.ToLower(ext)
			img, _, err := utility.S3GetImgFile(pCartChgInfoReq.CartMbleCvrImgUrl, useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
			if err != nil {
				fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
				return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg
			}

			type ResizeList struct {
				width    int
				height   int
				sizePath string
			}

			// 카르텔 모바일커버인 경우 원본,
			resizList := [2]ResizeList{
				{0, 0, bcnmafiacart.ImgSize1},
				{375, 250, bcnmafiacart.ImgSize375},
			}

			// size를 돌면서 저장
			for _, s := range resizList {

				var cartMblCovImg image.Image

				cartMblCovImg = img

				// size가 있을경우만 리사이징
				if s.width > 0 && s.height > 0 {
					cartMblCovImg = imaging.Resize(img, s.width, s.height, imaging.Lanczos)
				}

				pTgtUrl := path.Join(bcnmafiamem.FileUploadCartImg, pCartChgInfoReq.CartNo, s.sizePath, "MblCOV"+nowTime+ext)
				err = utility.S3SaveImg(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, cartMblCovImg)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->CartMbleCovImg->S3SaveImg")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205048)
					return false, bcnmafiacommon.E001205048, bcnmafiacommon.E001205014Msg
				}

				u, err := url.Parse(cartImgDBInfo.CartMbleCvrImgUrl)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->CartMbleCovImgUrl->Parse")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205049)
					return false, bcnmafiacommon.E001205048, bcnmafiacommon.E001205014Msg
				}

				cartMblCovImgURL := strings.Replace(cartImgDBInfo.CartMbleCvrImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

				// 카르텔 모바일 커버 이미지 업데이트
				cartMblCovImgUdt := dbmlmafiacart.CartImg{
					CartRegId:    resp.CartRegId,
					ImgResolCd:   s.sizePath,
					ImgPhycPath:  "",
					ImgLogicPath: cartMblCovImgURL,
					Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
					Modifr:       sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
				}
				err = tx.Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "cart_reg_id, img_resol_cd"}},
					UpdateAll: true,
				}).Create(&cartMblCovImgUdt).Error

				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg-->CartMbleCovImg-->Upsert", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205050, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E001205050, bcnmafiacommon.E001205014Msg
				}

				// 기존에 있던 카르텔 웹커버 이미지 삭제
				if len(cartImgDBInfo.CartMbleCvrImgUrl) > 0 {
					rslt, _, _ := utility.DeleteObject(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], cartImgDBInfo.CartMbleCvrImgUrl)
					if !rslt {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->DBCartMblCovImgUrl->AwsS3DeleteFile")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205053)
						return true, bcnmafiacommon.E001205053, bcnmafiacommon.E001205014Msg
					}
				}
			}
		}

		//// 카르텔모바일커버이미지 변경
		//if len(pCartChgInfoReq.CartMbleCvrImgUrl) > 0 {
		//
		//	ext := path.Ext(pCartChgInfoReq.CartProfImgUrl)
		//	pTgtUrl := path.Join(bcnmafiamem.FileUploadCartImg, pCartChgInfoReq.CartNo, bcnmafiacart.ImgSize375, pCartChgInfoReq.CartNo+nowTime+ext)
		//	rslt, _, errMsg := utility.AwsS3CopyDeleteFile(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pCartChgInfoReq.CartMbleCvrImgUrl, pTgtUrl)
		//	if !rslt {
		//		tx.Rollback()
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->CartMbleCvrImg->AwsS3CopyDeleteFile")
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001500016, errMsg)
		//		return false, bcnmafiamngcommon.ME001500016, bcnmafiamngcommon.ME001500017Msg
		//	}
		//
		//	u, err := url.Parse(pCartChgInfoReq.CartMbleCvrImgUrl)
		//	if err != nil {
		//		tx.Rollback()
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartMbleCvrImgUrl->Parse")
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001500018)
		//		return false, bcnmafiamngcommon.ME001500018, bcnmafiamngcommon.ME001500017Msg
		//	}
		//
		//	cartMbleCvrImgURL := strings.Replace(pCartChgInfoReq.CartMbleCvrImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)
		//
		//	// 카르텔 모바일 커버 이미지 업데이트
		//	cartImg := dbmlmafiacart.CartImg{
		//		CartRegId:    resp.CartRegId,
		//		ImgResolCd:   bcnmafiacart.ImgSize375,
		//		ImgPhycPath:  "",
		//		ImgLogicPath: cartMbleCvrImgURL,
		//		Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
		//		Modifr:       sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
		//	}
		//	err = tx.Clauses(clause.OnConflict{
		//		Columns:   []clause.Column{{Name: "cart_reg_id, img_resol_cd"}},
		//		UpdateAll: true,
		//	}).Create(&cartImg).Error
		//
		//	if err != nil {
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdSave-->Upsert", err.Error())
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205025, err.Error())
		//		tx.Rollback()
		//		return false, bcnmafiamngcommon.ME001500018, bcnmafiamngcommon.ME001500017Msg
		//	}
		//}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChg->Commit Error", txErr.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartChg-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartChg-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
	}
	return true, "", ""
}

// CartNtryApvCnfmV110 : 카르텔가입승인확인V110
// @Summary : MAF_74(설정1)
// @Description : MAF_091 승인대기회원이 있을경우 승인여부가 off 되지않음
func CartNtryApvCnfmV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNtryApvInfoReq *bmlmafiacart.CartNtryApvInfoReq) (bool, string, string, bmlmafiacart.CartNtryApvInfoReply) {
	var (
		cntApvWatgMmb int64
		nowNtryApvYn  string
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pCartNtryApvInfoReq.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "cartAuthInfo-->loginMmbAuth", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E001205014, bcnmafiacommon.E001205014Msg, bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 승인여부
	ntryApvYn := strings.ToUpper(strings.TrimSpace(pCartNtryApvInfoReq.NtryApvYn))

	// 요청으로 들어온 승인여부 값 체크
	if strings.Compare(ntryApvYn, "Y") != 0 && strings.Compare(ntryApvYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ntryApvYn-->Compare", "'ntryApvYn' is not Y or N")
		return false, bcnmafiacommon.E001205013, bcnmafiacommon.E001205013Msg, bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 가입대기인원 cnt - cntApvWatgMmb
	d1 := db.Select("mnci.mmb_reg_id").Table("cart c")
	d1 = d1.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id AND c.cart_no = ? AND mnci.cart_ntry_st_cd = 'CA00300001'", pCartNtryApvInfoReq.CartNo)
	d1 = d1.Joins("INNER JOIN mmb_info mi ON mnci.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
	d1.Count(&cntApvWatgMmb)

	if d1.Error != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CntApvWatgMmb-->Count", d1.Error.Error())
		return false, bcnmafiacommon.E001205015, bcnmafiacommon.E001205015Msg, bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 카르텔 현재 가입승인여부 - ntryApvYn
	dbNowNtryApvYn := db.Select("ntry_apv_yn").Table("cart").Where("cart_no = ?", pCartNtryApvInfoReq.CartNo)
	if err := dbNowNtryApvYn.Find(&nowNtryApvYn).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NowNtryApvYn-->Find", dbNowNtryApvYn.Error.Error())
		return false, bcnmafiacommon.E001205015, bcnmafiacommon.E001205015Msg, bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 개설자만 가입승인여부 변경
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 {

		// 현재가입승인여부에 따른 결과
		switch nowNtryApvYn {
		// 현재가입승인여부 Y
		case "Y":
			// 가입승인인원이 없을 때
			if cntApvWatgMmb == 0 {

				res := bmlmafiacart.CartNtryApvInfoReply{
					NtryApvChgYn:      pCartNtryApvInfoReq.NtryApvYn,
					NtryApvChgCnfmMsg: "변경 되었습니다.",
				}

				return true, "", "", res

				// 가입대기인원이 있을 때
			} else if cntApvWatgMmb > 0 {
				if pCartNtryApvInfoReq.NtryApvYn == "Y" {

					res := bmlmafiacart.CartNtryApvInfoReply{
						NtryApvChgYn:      "Y",
						NtryApvChgCnfmMsg: "변경 되었습니다.",
					}
					return true, "", "", res

				} else if pCartNtryApvInfoReq.NtryApvYn == "N" {
					res := bmlmafiacart.CartNtryApvInfoReply{
						NtryApvChgYn:      "Y",
						NtryApvChgCnfmMsg: "가입대기중인 회원이 있습니다.",
					}
					return true, "", "", res
				}
			}
		// 현재가입승인여부 N
		case "N":
			res := bmlmafiacart.CartNtryApvInfoReply{
				NtryApvChgYn:      pCartNtryApvInfoReq.NtryApvYn,
				NtryApvChgCnfmMsg: "변경 되었습니다.",
			}
			return true, "", "", res

		default:
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryApvCnfm-->SettErr", resp)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryApvCnfm-->SettErr", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
			return false, "", "", bmlmafiacart.CartNtryApvInfoReply{}
		}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryApvCnfm-->cartAuthInfo", resp)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryApvCnfm-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
	return false, "", "", bmlmafiacart.CartNtryApvInfoReply{}
}

// CartSettpInfoInqV110 : 카르텔설정정보조회V110
// @Summary : MAF_074
// @Description : 가입한 카르텔 별로 권한에 따른 설정 정보를 조회
func CartSettpInfoInqV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSettpInfoReq *bmlmafiacart.CartSettpInfoReq) (bool, string, string, bmlmafiacart.CartSettpInfoReplyV110) {

	var (
		cartSettpInfoRep   bmlmafiacart.CartSettpInfoRepV110   // 카르텔설정정보회신
		cartSettpInfoReply bmlmafiacart.CartSettpInfoReplyV110 // 카르텔설정정보회신
		cartActSt          string                              // 카르텔활동상태코드
	)

	// 카르텔 활동 상태
	d2 := db.Select("mnci.cart_ntry_st_cd").Table("cart c")
	d2 = d2.Joins("INNER JOIN mmb_ntry_cart_info mnci ON mnci.cart_reg_id = c.cart_reg_id AND c.cart_no = ? AND mnci.mmb_reg_id = ?", pCartSettpInfoReq.CartNo, pMmbInfo.MmbRegId)
	d2 = d2.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnci.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
	if err := d2.Find(&cartActSt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSettpInfoInq-->CartActSt-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205021, err.Error())
		return false, bcnmafiacommon.E001205016, bcnmafiacommon.E001205016Msg, bmlmafiacart.CartSettpInfoReplyV110{}
	}

	// 카르텔활동상태가 활동중일 경우만
	if strings.Compare(cartActSt, "CA00300004") == 0 {
		// 카르텔설정정보
		subQuery := db.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("com_cd_grp_id = 'CA002' AND use_yn = 'Y'")
		d1 := db.Select(`
			ci.img_logic_path,
			c.cart_nm,
			cci.com_cd_nm,
			c.cur_mmb_cnt,
			c.cncrn_sphr_cd,
			c.cart_destn,
			mnci.noti_notc_yn,
			mnci.coment_notc_yn,
			cmg.cart_mmb_dv_cd,
			cmg.cart_mmb_grd_nm,
			IFNULL(mncai.cart_admin_mgnt_yn, 'N') as cart_admin_mgnt_yn,
			IFNULL(mncai.cart_mmb_mgnt_yn, 'N') as cart_mmb_mgnt_yn,
			IFNULL(mncai.cart_noti_mttr_reg_yn, 'N') as cart_noti_mttr_reg_yn,
			IFNULL(mncai.cart_brd_cre_yn, 'N') as cart_brd_cre_yn,
			IFNULL(mncai.cart_mmb_grd_mgnt_yn, 'N') as cart_mmb_grd_mgnt_yn
		`)
		d1 = d1.Table("(?) as cci", subQuery)
		d1 = d1.Joins("INNER JOIN cart c ON c.cart_lvl_cd = cci.com_cd AND c.cart_no = ?", pCartSettpInfoReq.CartNo)
		d1 = d1.Joins("LEFT OUTER JOIN cart_img ci ON ci.cart_reg_id = c.cart_reg_id")
		d1 = d1.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id AND mnci.mmb_reg_id = ?", pMmbInfo.MmbRegId)
		d1 = d1.Joins("INNER JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
		d1 = d1.Joins("LEFT OUTER JOIN mmb_ntry_cart_admin_info mncai ON mncai.cart_reg_id = c.cart_reg_id AND mncai.mmb_reg_id = mnci.mmb_reg_id")
		if err := d1.Find(&cartSettpInfoRep).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSettpInfoInq-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205016, err.Error())
			return false, bcnmafiacommon.E001205016, bcnmafiacommon.E001205016Msg, bmlmafiacart.CartSettpInfoReplyV110{}
		}

		cartSettpInfoReply.CartImgUrl = cartSettpInfoRep.CartImgUrl
		cartSettpInfoReply.CartNm = cartSettpInfoRep.CartNm
		cartSettpInfoReply.CartLvlNm = cartSettpInfoRep.CartLvlNm
		cartSettpInfoReply.CurMmbCnt = cartSettpInfoRep.CurMmbCnt
		cartSettpInfoReply.CartCncrnSphrCd = cartSettpInfoRep.CartCncrnSphrCd
		cartSettpInfoReply.CartDestn = cartSettpInfoRep.CartDestn
		cartSettpInfoReply.NotiNotcYn = cartSettpInfoRep.NotiNotcYn
		cartSettpInfoReply.ComentNotcYn = cartSettpInfoRep.ComentNotcYn
		cartSettpInfoReply.CartMmbDvCd = cartSettpInfoRep.CartMmbDvCd
		cartSettpInfoReply.CartMmbGrdNm = cartSettpInfoRep.CartMmbGrdNm
		cartSettpInfoReply.AdminMgntYn = cartSettpInfoRep.AdminMgntYn
		cartSettpInfoReply.MmbMgntYn = cartSettpInfoRep.MmbMgntYn
		cartSettpInfoReply.CartNotiMttrRegYn = cartSettpInfoRep.CartNotiMttrRegYn
		cartSettpInfoReply.BrdCreYn = cartSettpInfoRep.BrdCreYn
		cartSettpInfoReply.MmbGrdMgntYn = cartSettpInfoRep.MmbGrdMgntYn
		cartSettpInfoRep.CartMmbGrdInfoInqReply, _, _, _ = CartMmbGrdInfoInq(db, &pMmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
			MmbNo:  pMmbInfo.MmbNo,
			CartNo: pCartSettpInfoReq.CartNo,
		})

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartSettpInfoInq-->cartAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartSettpInfoInq-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205019Msg)
		return false, bcnmafiacommon.E001205019, bcnmafiacommon.E001205019Msg, bmlmafiacart.CartSettpInfoReplyV110{}
	}

	return true, "", "", cartSettpInfoReply
}

// CartAllMmbSrchV110 : 카르텔전체회원검색V110
// @Summary : MAF_082
// @Description : 가입한 카르텔에서 전체회원목록조회(검색최상단 본인)
func CartAllMmbSrchV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartAllMmbSrchInfoReq *bmlmafiacart.CartAllMmbSrchInfoReq) (bool, string, string, bmlmafiacart.CartAllMmbSrchReplyV110) {

	var (
		cartAllMmbSrchReply bmlmafiacart.CartAllMmbSrchReplyV110
		cartActSt           string // 카르텔활동상태코드
	)

	// 카르텔 활동 상태
	d2 := db.Select("mnci.cart_ntry_st_cd").Table("cart c")
	d2 = d2.Joins("INNER JOIN mmb_ntry_cart_info mnci ON mnci.cart_reg_id = c.cart_reg_id AND c.cart_no = ? AND mnci.mmb_reg_id = ?", pCartAllMmbSrchInfoReq.CartNo, pMmbInfo.MmbRegId)
	d2 = d2.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnci.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
	if err := d2.Find(&cartActSt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSettpInfoInq-->CartActSt-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205021, err.Error())
		return false, bcnmafiacommon.E001205017, bcnmafiacommon.E001205017Msg, cartAllMmbSrchReply
	}

	if strings.Compare(cartActSt, "CA00300004") == 0 {

		subQuery := db.Select("mmb_reg_id, mmb_no, nick").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.MblePaginate(int(pCartAllMmbSrchInfoReq.PageNo), int(pCartAllMmbSrchInfoReq.Pagerecnum), ""))
		dbCartMmbList = dbCartMmbList.Select("mi.mmb_no, IFNULL(mpi.file_logic_path, '') as img_logic_path, mi.nick, IF(mi.mmb_no = ?, 'ME', cmg.cart_mmb_grd_nm) as cart_mmb_grd_nm", pMmbInfo.MmbNo)
		dbCartMmbList = dbCartMmbList.Table("(?) as mi", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart_info mnci ON mi.mmb_reg_id = mnci.mmb_reg_id AND mnci.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnci.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND mi.nick LIKE ? ORDER BY FIELD(mmb_no, ?) DESC, cmg.cart_mmb_dv_cd ASC, cmg.auth_seq DESC, ntry_aprdt DESC", pCartAllMmbSrchInfoReq.CartNo, "%"+strings.TrimSpace(pCartAllMmbSrchInfoReq.Srchw)+"%", pMmbInfo.MmbNo)

		if err := dbCartMmbList.Scan(&cartAllMmbSrchReply.CartMmbListV110).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAllMmbSrch-->CartAllMmbList", dbCartMmbList.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205017, err.Error())
			return false, bcnmafiacommon.E001205017, bcnmafiacommon.E001205017Msg, cartAllMmbSrchReply
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartAllMmbSrchReply.CartMmbListV110 == nil {
			cartAllMmbSrchReply.CartMmbListV110 = make([]bmlmafiacart.CartMmbListV110, 0)
		}
		return true, "", "", cartAllMmbSrchReply
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAllMmbSrch-->cartAuthInfo")
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAllMmbSrch-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205019Msg)
	return false, bcnmafiacommon.E001205019, bcnmafiacommon.E001205019Msg, cartAllMmbSrchReply
}

// CartNotcInqV110 : 카르텔알림조회V110
// @Summary : MAF_076
// @Description : 개별카르텔에서의 알림(댓글, 공지) 확인
func CartNotcInqV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNotcInqInfoReq *bmlmafiacart.CartNotcInqInfoReq) (bool, string, string, bmlmafiacart.CartNotcInqInfoReplyV110) {

	var (
		cartNotcInqInfoReply bmlmafiacart.CartNotcInqInfoReplyV110
		cartNotcInqInfoRep   bmlmafiacart.CartNotcInqInfoRepV110
		cartActSt            string // 카르텔활동상태코드
	)

	// 카르텔 활동 상태
	d2 := db.Select("mnci.cart_ntry_st_cd").Table("cart c")
	d2 = d2.Joins("INNER JOIN mmb_ntry_cart_info mnci ON mnci.cart_reg_id = c.cart_reg_id AND c.cart_no = ? AND mnci.mmb_reg_id = ?", pCartNotcInqInfoReq.CartNo, pMmbInfo.MmbRegId)
	d2 = d2.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnci.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005'")
	if err := d2.Find(&cartActSt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSettpInfoInq-->CartActSt-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205021, err.Error())
		return false, bcnmafiacommon.E001205018, bcnmafiacommon.E001205018Msg, cartNotcInqInfoReply
	}
	// 활동상태가 활동중일때만 알림조회
	if strings.Compare(cartActSt, "CA00300004") == 0 {

		d1 := db.Select("c.cart_nm, mnci.noti_notc_yn, mnci.coment_notc_yn").Table("cart c")
		d1 = d1.Joins("INNER JOIN mmb_ntry_cart_info mnci ON mnci.cart_reg_id = c.cart_reg_id AND c.cart_no = ?", pCartNotcInqInfoReq.CartNo)
		d1 = d1.Where("mnci.mmb_reg_id = ?", pMmbInfo.MmbRegId)
		if err := d1.Find(&cartNotcInqInfoRep).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNotcInq-->cartNo : ", pCartNotcInqInfoReq.CartNo, err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205018, err.Error())
			return false, bcnmafiacommon.E001205018, bcnmafiacommon.E001205018Msg, cartNotcInqInfoReply
		}

		cartNotcInqInfoReply.CartNm = cartNotcInqInfoRep.CartNm
		cartNotcInqInfoReply.NotiNotcYn = cartNotcInqInfoRep.NotiNotcYn
		cartNotcInqInfoReply.ComentNotcYn = cartNotcInqInfoRep.ComentNotcYn
		cartNotcInqInfoRep.CartMmbGrdInfoInqReply, _, _, _ = CartMmbGrdInfoInq(db, &pMmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
			MmbNo:  pMmbInfo.MmbNo,
			CartNo: pCartNotcInqInfoReq.CartNo,
		})

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotcInq-->cartAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotcInq-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205019Msg)
		return false, bcnmafiacommon.E001205019, bcnmafiacommon.E001205019Msg, cartNotcInqInfoReply
	}
	return true, "", "", cartNotcInqInfoReply
}

//// ResizeImage : 이미지 리사ㅣㅇ지ㅣㅇ
//// @Summary : MAF_076
//// @Description : 개별카르텔에서의 알림(댓글, 공지) 확인
//func ResizeImage(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {
//
//	//// 시분초 string
//	//nowTime := time.Now().Format("20060102150405")
//	//filename := "https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700015/CA01000001/M7346445785213283603/pLnfgDsc2W/c2ltYmEucG5n.png"
//	//ext := path.Ext(filename)
//	//pTgtUrl := path.Join(bcnmafiamem.FileUploadMmbProfImg, pMmbInfo.MmbNo, pMmbInfo.MmbNo+nowTime+ext)
//	//rslt, _, errMsg := utility.AwsS3ResizeBlurSliceImg(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], filename, pTgtUrl, 8, 320, 100)
//	//if !rslt {
//	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->ImgUrl->AwsS3CopyDeleteFile")
//	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700032, errMsg)
//	//	return false, bcnmafiacommon.E000700032, bcnmafiacommon.E000700003Msg
//	//}
//
//	//filePath := "/Users/gajae/Downloads/camdown.jpg"
//	//
//	//// 이미지 파일 열기
//	//srcImg, err := imaging.Open(filePath)
//	//if err != nil {
//	//	panic(err)
//	//}
//	//
//	//buf := new(bytes.Buffer)
//	//err = jpeg.Encode(buf, srcImg, nil)
//	//if err != nil {
//	//	return false, "", ""
//	//}
//	//
//	//bufReader := bytes.NewReader(buf.Bytes())
//	////bufClone := bytes.NewBuffer(ByteBody)
//	//x, err := exif.Decode(bufReader)
//	//
//	//if err != nil {
//	//	fmt.Println("Error decoding EXIF data:", err)
//	//}
//	//var rotation float64 = 0
//	//
//	//if x != nil {
//	//	orientationRaw, err := x.Get("Orientation")
//	//
//	//	if err == nil {
//	//		orientation := orientationRaw.String()
//	//
//	//		if orientation == "3" {
//	//			rotation = 180
//	//		} else if orientation == "6" {
//	//			rotation = 270
//	//		} else if orientation == "8" {
//	//			rotation = 90
//	//		}
//	//	}
//	//}
//	//
//	//switch rotation {
//	//case 180:
//	//	srcImg = imaging.Rotate180(srcImg)
//	//case 270:
//	//	srcImg = imaging.Rotate270(srcImg)
//	//case 90:
//	//	srcImg = imaging.Rotate90(srcImg)
//	//}
//
//	var img image.Image
//
//	img, err := utility.S3GetImgFile("https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700014/M7346445785213283603/camdown.jpeg", useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
//
//	//// 이미지 리사이즈
//	//resizedImg := imaging.Resize(srcImg, 100, 100, imaging.Lanczos)
//
//	// 리사이즈된 이미지 저장
//	err = imaging.Save(img, "/Users/gajae/Downloads/output123.jpg")
//	if err != nil {
//		panic(err)
//	}
//
//	//resizingImg := resize.Resize(100, 100, srcImg, resize.Lanczos3)
//
//	//// 리사이즈된 이미지 저장
//	//err = imaging.Save(resizingImg, "/Users/gajae/Downloads/output2.jpg")
//	//if err != nil {
//	//	panic(err)
//	//}
//
//	return true, "", ""
//}
