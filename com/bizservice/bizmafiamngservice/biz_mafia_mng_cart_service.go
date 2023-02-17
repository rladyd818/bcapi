package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	"bcapi/com/bizconst/mafiamng/mngcart"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamngcart "bcapi/com/bizmodels/mafiamng/mngcart"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"
	"strings"

	"gorm.io/gorm"
)

func init() {
}

// BosListInq : W-MNG-CART-01-001 보스 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosListReq
// @Return bool, string, string, bmlmafiamngcart.BosListReply
func BosListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosListReq) (bool, string, string, bmlmafiamngcart.BosListReply) {
	var (
		resp bmlmafiamngcart.BosListReply
	)

	// 보스 목록 조회(보유 카드 갯수)
	d1 := db.Select(`
		mi.mmb_no as mmb_no,
		mi.nick as nick,
		cc1.com_cd_nm AS mmb_st_cd,
		mi.ntrydt as ntrydt,
		COUNT(CASE WHEN nc.nft_crd_dv_cd = 'NF00100001' THEN 0 ELSE null END) AS s_crd_cnt,
		COUNT(CASE WHEN nc.nft_crd_dv_cd = 'NF00100002' THEN 0 ELSE null END) AS a_crd_cnt
	`)
	d1 = d1.Table(`mmb_info mi`)
	d1 = d1.Joins(`LEFT OUTER JOIN nft_crd nc ON mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd`)
	d1 = d1.Where(`mi.ntrydt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY) AND mi.nick LIKE ?`, pRequest.NtryTrmStrdt, pRequest.NtryTrmEnddt, "%"+strings.TrimSpace(pRequest.Nick)+"%")
	d1 = d1.Order(`mi.ntrydt ASC`)
	d1 = d1.Group(`mi.mmb_no, mi.nick, cc1.com_cd_nm, mi.ntrydt`)

	err, sp := new(utility.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.BosList)
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosListInq-->bosList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700001, err.Error())
		return false, bcnmafiamngcommon.ME000700001, bcnmafiamngcommon.ME000700001Msg, bmlmafiamngcart.BosListReply{}
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.BosList == nil {
		resp.BosList = make([]bmlmafiamngcart.BosList, 0)
	}

	return true, "", "", resp
}

// BosDtlsInfoInq : W-MNG-CART-01-002 보스 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosDtlsInfoReq
// @Return bool, string, string, bmlmafiamngcart.BosDtlsInfoReply
func BosDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosDtlsInfoReq) (bool, string, string, bmlmafiamngcart.BosDtlsInfoReply) {
	var (
		resp bmlmafiamngcart.BosDtlsInfoReply
	)

	// 보스 상세 정보 조회
	d1 := db.Select(`
		mi.mmb_no,
		mi.nick,
		cc1.com_cd_nm AS mmb_st_cd,
		mi.ntrydt
	`)
	d1 = d1.Table(`mmb_info mi`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd`)
	d1 = d1.Where(`mi.mmb_no = ?`, pRequest.MmbNo)

	err := d1.Find(&resp).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosDtlsInfoInq-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700002, err.Error())
		return false, bcnmafiamngcommon.ME000700002, bcnmafiamngcommon.ME000700002Msg, bmlmafiamngcart.BosDtlsInfoReply{}
	}

	return true, "", "", resp
}

// BosCrdDona : W-MNG-CART-01-003 보스 카드 증여
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosCrdDonaReq
// @Return bool, string, string
func BosCrdDona(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosCrdDonaReq) (bool, string, string) {
	var (
		donaTgtId string // 증여 대상 회원 ID
	)

	// 증여대상 ID 조회
	d1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pRequest.MmbNo)
	err := d1.Find(&donaTgtId).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosCrdDona-->donaTgtId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700003, err.Error())
		return false, bcnmafiamngcommon.ME000700003, bcnmafiamngcommon.ME000700003Msg
	}

	// 증여로 인한 카드상태 업데이트
	srvrTime, _ := utility.GetSrvrTime(db)
	dNftCrd := db.Table("nft_crd").Where("nft_crd_no = ? AND blkchn_dv_cd = ?", pRequest.NftCrdNo, pRequest.BlkchnDvCd)
	err = dNftCrd.Updates(map[string]interface{}{
		"cur_ownr_mmb_reg_id": donaTgtId,
		"nft_crd_st_cd":       "NF00300004",
		"moddt":               srvrTime,
		"modifr":              pAdmnInfo.AdmnRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosCrdDona-->Update", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700004, err.Error())
		return false, bcnmafiamngcommon.ME000700004, bcnmafiamngcommon.ME000700004Msg
	}

	return true, "", ""
}

// BosHoldCrdListInq : W-MNG-CART-01-004 보스 보유 카드 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosHoldCrdListReq
// @Return bool, string, string, bmlmafiamngcart.BosHoldCrdListReply
func BosHoldCrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosHoldCrdListReq) (bool, string, string, bmlmafiamngcart.BosHoldCrdListReply) {
	var (
		resp     bmlmafiamngcart.BosHoldCrdListReply
		cardList []bmlmafiamngcart.BosHoldCrdList
		sp       *utility.SimplyPageInfo
	)

	// 보스 보유 카드 목록 조회
	//d1 := db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "nc.nft_crd_dv_cd ASC"))
	d1 := db.Select(`
		nc.nft_crd_no,
		cc1.com_cd_nm AS nft_crd_dv_nm,
		cc2.com_cd_nm AS nft_crd_grd_nm,
		cc3.com_cd_nm AS nft_crd_aflt_nm,
		nc.nft_crd_nm,
		cc4.com_cd_nm AS nft_crd_st_nm,
		mi.nick,
		cc5.com_cd_nm AS nft_crd_hold_dv_nm,
		nc.utlty_crd_mont_yn,
		cc6.com_cd_nm AS blkchn_dv_nm
	`)
	d1 = d1.Table(`nft_crd nc`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'NF001' AND use_yn = 'Y') cc1 ON cc1.com_cd = nc.nft_crd_dv_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'NF002' AND use_yn = 'Y') cc2 ON cc2.com_cd = nc.nft_crd_grd_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CM004' AND use_yn = 'Y') cc3 ON cc3.com_cd = nc.nft_crd_aflt_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'NF003' AND use_yn = 'Y') cc4 ON cc4.com_cd = nc.nft_crd_st_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'NF009' AND use_yn = 'Y') cc5 ON cc5.com_cd = nc.nft_crd_hold_dv_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc6 ON cc6.com_cd = nc.blkchn_dv_cd AND nc.blkchn_dv_cd = ?`, pRequest.BlkchnDvCd)
	d1 = d1.Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id`)
	d1 = d1.Where(`nc.cur_ownr_mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?)`, pRequest.MmbNo)
	d1 = d1.Order(`nc.nft_crd_dv_cd ASC`)

	err, sp := sp.SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &cardList)
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosHoldCrdListInq-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700005, err.Error())
		return false, bcnmafiamngcommon.ME000700005, bcnmafiamngcommon.ME000700005Msg, bmlmafiamngcart.BosHoldCrdListReply{}
	}

	resp.BosHoldCrdList = cardList
	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.BosHoldCrdList == nil {
		resp.BosHoldCrdList = make([]bmlmafiamngcart.BosHoldCrdList, 0)
	}

	return true, "", "", resp
}

// BosHoldCrdWthd : W-MNG-CART-01-005 보스 보유 카드 회수
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosHoldCrdListReq
// @Return bool, string, string, bmlmafiamngcart.BosHoldCrdListReply
func BosHoldCrdWthd(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosHoldCrdWthdReq) (bool, string, string) {
	var (
		cartRegCrdCnt int64  // 카르텔 등록 카드 ID
		profNftCrdNo  string // 프로필NFT카드번호
	)

	// 회수 대상 프로필NFT카드번호 조회
	d1 := db.Select(`nc.nft_crd_no`).Table(`mmb_info mi`)
	d1 = d1.Joins(`INNER JOIN nft_crd nc ON nc.nft_crd_reg_id = mi.prof_nft_crd_reg_id`)
	d1 = d1.Where(`mi.mmb_no = ?`, pRequest.MmbNo)
	err := d1.Find(&profNftCrdNo).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosHoldCrdWthd-->wthdTgtId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700006, err.Error())
		return false, bcnmafiamngcommon.ME000700006, bcnmafiamngcommon.ME000700006Msg
	}

	// 해당 카드가 카르텔개설에 쓰였는지 확인(폐쇄제외)
	d2 := db.Select(`nc.nft_crd_reg_id`).Table(`nft_crd nc`)
	d2 = d2.Joins(`INNER JOIN cart c ON nc.nft_crd_reg_Id = c.nft_crd_reg_id AND c.cart_st_cd != 'CA00100004'`)
	d2 = d2.Where(`nc.nft_crd_no = ?`, pRequest.NftCrdNo).Count(&cartRegCrdCnt)

	// 사용되지 않을때 회수
	if cartRegCrdCnt == 0 {

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 회수로 인한 카드상태 업데이트
		srvrTime, _ := utility.GetSrvrTime(db)
		dNftCrd := tx.Table("nft_crd").Where("nft_crd_no = ? AND blkchn_dv_cd = ? AND cur_ownr_mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?)", pRequest.NftCrdNo, pRequest.BlkchnDvCd, pRequest.MmbNo)
		err = dNftCrd.Updates(map[string]interface{}{
			"cur_ownr_mmb_reg_id": "",
			"nft_crd_st_cd":       "NF00300009",
			"moddt":               srvrTime,
			"modifr":              pAdmnInfo.AdmnRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosHoldCrdWthd-->Update", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700007, err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME000700007, bcnmafiamngcommon.ME000700007Msg
		}

		// 회수 대상 카드가 프로필카드로 등록되어 있을경우 프로필카드해제
		if strings.Compare(profNftCrdNo, pRequest.NftCrdNo) == 0 {
			dProfNFTCrdDel := tx.Table("mmb_info").Where("mmb_no = ?", pRequest.MmbNo)
			err = dProfNFTCrdDel.Updates(map[string]interface{}{
				"prof_nft_crd_reg_id": "",
				"moddt":               srvrTime,
				"modifr":              pAdmnInfo.AdmnRegId,
			}).Error
			if err != nil {
				utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosHoldCrdWthd-->ProfNftCrdDel", err.Error())
				utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700007, err.Error())
				tx.Rollback()
				return false, bcnmafiamngcommon.ME000700007, bcnmafiamngcommon.ME000700007Msg
			}
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->Commit Error", txErr.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		// 사용했을때는 회수 불가
	} else if cartRegCrdCnt != 0 {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosHoldCrdWthd-->cartRegCrdCnt : ", cartRegCrdCnt)
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700009)
		return false, bcnmafiamngcommon.ME000700009, bcnmafiamngcommon.ME000700009Msg

	}
	return true, "", ""
}

// DonaCrdListInq : W-MNG-CART-01-006 증여 카드 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosHoldCrdListReq
// @Return bool, string, string, bmlmafiamngcart.BosHoldCrdListReply
func DonaCrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.DonaCrdListReq) (bool, string, string, bmlmafiamngcart.DonaCrdListReply) {
	var (
		resp bmlmafiamngcart.DonaCrdListReply
	)

	// 증여 카드 목록 조회
	d1 := db.Select(`
		nc.nft_crd_no,
		nc.nft_crd_nm
	`)
	d1 = d1.Table(`nft_crd nc`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc1 ON cc1.com_cd = nc.nft_crd_dv_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'NF001' AND use_yn = 'Y') cc2 ON cc2.com_cd = nc.nft_crd_grd_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'NF002' AND use_yn = 'Y') cc3 ON cc3.com_cd = nc.nft_crd_aflt_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CM004' AND use_yn = 'Y') cc4 ON cc4.com_cd = nc.nft_crd_st_cd`)
	d1 = d1.Where(`nc.blkchn_dv_cd = ? AND nc.nft_crd_dv_cd = ? AND nc.nft_crd_grd_cd = ? AND nc.nft_crd_aflt_cd = ? AND nc.nft_crd_st_cd = 'NF00300009'`, pRequest.BlkchnDvCd, pRequest.NftCrdDvCd, pRequest.NftCrdGrdCd, pRequest.NftCrdAfltCd)
	err := d1.Scan(&resp.DonaCrdList).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "DonaCrdListInq-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700008, err.Error())
		return false, bcnmafiamngcommon.ME000700008, bcnmafiamngcommon.ME000700008Msg, bmlmafiamngcart.DonaCrdListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.DonaCrdList == nil {
		resp.DonaCrdList = make([]bmlmafiamngcart.DonaCrdList, 0)
	}

	return true, "", "", resp
}

// RcmdTgtCartListInq : W-MNG-CART-02-001 추천 대상 카르텔 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.RcmdTgtCartListReq
// @Return bool, string, string, bmlmafiamngcart.RcmdTgtCartListReply
func RcmdTgtCartListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.RcmdTgtCartListReq) (bool, string, string, bmlmafiamngcart.RcmdTgtCartListReply) {
	var (
		resp bmlmafiamngcart.RcmdTgtCartListReply
	)

	// 추천 대상 카르텔 목록 조회
	d1 := db.Select(`
		c.cart_no, 
		c.cart_nm
	`)
	d1 = d1.Table(`(SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA001' AND use_yn = 'Y') AS cci`)
	d1 = d1.Joins(`INNER JOIN cart c on c.cart_st_cd = cci.com_cd and c.cart_st_cd = 'CA00100002'`)
	d1 = d1.Where(`c.cart_reg_id NOT IN (SELECT rc.cart_reg_id FROM rcmd_cart rc) AND c.cart_nm LIKE ?`, "%"+strings.TrimSpace(pRequest.CartNm)+"%")
	err := d1.Scan(&resp.RcmdTgtCartList).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "RcmdTgtCartListInq-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800001, err.Error())
		return false, bcnmafiamngcommon.ME000800001, bcnmafiamngcommon.ME000800001Msg, bmlmafiamngcart.RcmdTgtCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.RcmdTgtCartList == nil {
		resp.RcmdTgtCartList = make([]bmlmafiamngcart.RcmdTgtCartList, 0)
	}

	return true, "", "", resp
}

// RcmdCartListInq : W-MNG-CART-02-002 추천 카르텔 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo
// @Return bool, string, string, bmlmafiamngcart.RcmdCartListReply
func RcmdCartListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string, bmlmafiamngcart.RcmdCartListReply) {
	var (
		resp bmlmafiamngcart.RcmdCartListReply
	)

	// 추천 대상 카르텔 목록 조회
	d1 := db.Select(`
		c.cart_no, 
		c.cart_nm
	`)
	d1 = d1.Table(`rcmd_cart rc`)
	d1 = d1.Joins(`INNER JOIN cart c ON c.cart_reg_id = rc.cart_reg_id`)
	err := d1.Scan(&resp.RcmdCartList).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "RcmdCartListInq-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800002, err.Error())
		return false, bcnmafiamngcommon.ME000800002, bcnmafiamngcommon.ME000800002Msg, bmlmafiamngcart.RcmdCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.RcmdCartList == nil {
		resp.RcmdCartList = make([]bmlmafiamngcart.RcmdCartList, 0)
	}

	return true, "", "", resp
}

// RcmdCartReg : W-MNG-CART-02-003 추천 카르텔 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest bmlmafiamngcart.RcmdCartRegReqInfo
// @Return bool, string, string
func RcmdCartReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.RcmdCartRegReqInfo) (bool, string, string) {

	var rcmdCart []dbmlmafiacart.RcmdCart
	var maxSeq int64 // 추천카르텔최고등록순번

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 추천 카르텔 최고 등록 순번 조회
	err := db.Select(`rc.srt_seq`).Table(`rcmd_cart rc ORDER BY rc.srt_seq DESC LIMIT 1`).Find(&maxSeq).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "RcmdCartReg-->MaxRcmdCartRegSeq-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800006, err.Error())
		return false, bcnmafiamngcommon.ME000800003, bcnmafiamngcommon.ME000800004Msg
	}

	// 추천 카르텔 등록
	rcmdCart = make([]dbmlmafiacart.RcmdCart, len(pRequest.RegCartList))
	for idx, value := range pRequest.RegCartList {

		var cartRegId string

		// 카르텔 ID 조회
		d1 := db.Select(`cart_reg_id`).Table(`cart`).Where(`cart_no = ?`, value.CartNo)
		err = d1.Find(&cartRegId).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "RcmdCartReg-->cartRegId-->Find", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800003, err.Error())
			return false, bcnmafiamngcommon.ME000800003, bcnmafiamngcommon.ME000800004Msg
		}
		rcmdCart[idx].CartRegId = cartRegId
		// 순서가 없을 경우
		if maxSeq == 0 {
			rcmdCart[idx].SrtSeq = int64(idx) + 1
		}
		// 순서가 있을 경우
		rcmdCart[idx].SrtSeq = maxSeq + int64(idx) + 1
	}

	if err := tx.Create(&rcmdCart).Error; err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "RcmdCartReg-->RcmdCart-->Create", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800004, err.Error())
		tx.Rollback()
		return false, bcnmafiamngcommon.ME000800004, bcnmafiamngcommon.ME000800004Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "RcmdCartReg->Commit Error", txErr.Error())
		return false, bcnmafiamngcommon.ME000800004, bcnmafiamngcommon.ME000800004Msg
	}

	return true, "", ""
}

// RcmdCartDel : W-MNG-CART-02-004 추천 카르텔 삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest bmlmafiamngcart.RcmdCartRegReqInfo
// @Return bool, string, string
func RcmdCartDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.RcmdCartDelReqInfo) (bool, string, string) {

	var rcmdCart []dbmlmafiacart.RcmdCart

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 추천 카르텔 선택 삭제
	rcmdCart = make([]dbmlmafiacart.RcmdCart, len(pRequest.DelCartList))
	for idx, value := range pRequest.DelCartList {

		var cartRegId string

		// 카르텔id조회
		d1 := db.Select(`cart_reg_id`).Table(`cart`).Where(`cart_no = ?`, value.CartNo)
		err := d1.Find(&cartRegId).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "RcmdCartDel-->cartRegId-->Find", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800003, err.Error())
			return false, bcnmafiamngcommon.ME000800003, bcnmafiamngcommon.ME000800005Msg
		}
		rcmdCart[idx].CartRegId = cartRegId
	}

	if err := tx.Delete(&rcmdCart).Error; err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "RcmdCartDel-->RcmdCart-->Delete", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800005, err.Error())
		tx.Rollback()
		return false, bcnmafiamngcommon.ME000800005, bcnmafiamngcommon.ME000800005Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "RcmdCartDel->Commit Error", txErr.Error())
		return false, bcnmafiamngcommon.ME000800005, bcnmafiamngcommon.ME000800005Msg
	}

	return true, "", ""
}

// ComentDclListInq : W-MNG-CART-03-001	댓글 신고 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosHoldCrdListReq
// @Return bool, string, string, bmlmafiamngcart.BosHoldCrdListReply
func ComentDclListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.ComentDclListReq) (bool, string, string, bmlmafiamngcart.ComentDclListReply) {
	var (
		resp bmlmafiamngcart.ComentDclListReply
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 댓글 신고 목록 조회
	d1 := db.Select(`
		c.cart_no CartNo,
		cb.brd_no BrdNo,
		cc1.com_cd_nm ComentDclRsn,
		DATE_FORMAT(mpcd.rptdt, '%Y-%m-%d %H:%i') ComentRptdt,
		cp.bltn_no BltnNo,
		mi.mmb_no DclMmbNo,
		mi.nick DclMmbNick,
		cp.ctt BltnCtt,
		pc.coment_no ComentNo,
		pc.coment ComentCtt,
		pc.del_yn ComentDelYn,
		cc2.com_cd_nm DclStNm
	`)
	d1 = d1.Table(`post_coment pc`)
	d1 = d1.Joins(`INNER JOIN mmb_post_coment_dcl mpcd ON pc.coment_reg_id = mpcd.coment_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart_post cp ON pc.cart_post_reg_id = cp.cart_post_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart_brd cb ON cp.cart_brd_reg_id = cb.cart_brd_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart c ON cb.cart_reg_id = c.cart_reg_id`)
	d1 = d1.Joins(`LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = mpcd.mmb_reg_id`)
	d1 = d1.Joins(`LEFT OUTER JOIN mmb_info mi2 ON mi2.mmb_reg_id = cp.mmb_reg_id`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA013' AND use_yn = 'Y') cc1 ON cc1.com_cd = mpcd.coment_dcl_rsn_cd`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA021' AND use_yn = 'Y') cc2 ON cc2.com_cd = mpcd.coment_dcl_st_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA019' AND use_yn = 'Y') cc3 ON cc3.com_cd = mpcd.rptdt`)

	// 신고자, 피신고자 닉네임
	if len(pRequest.Srchw) > 0 {
		d1 = d1.Where(`(mi.nick LIKE ? || mi2.nick LIKE ?`, "%"+strings.TrimSpace(pRequest.Srchw)+"%", "%"+strings.TrimSpace(pRequest.Srchw)+"%")
	}

	// 댓글신고사유
	if len(pRequest.ComentDclRsnCd) > 0 {
		d1 = d1.Where(`mpcd.coment_dcl_rsn_cd = ?`, pRequest.ComentDclRsnCd)
	}

	// 댓글 신고 상태
	if len(pRequest.ComentDclStCd) > 0 {
		d1 = d1.Where(`mpcd.coment_dcl_st_cd = ?`, pRequest.ComentDclStCd)
	}

	// 신고일자
	if len(pRequest.SrchStrdt) > 0 && len(pRequest.SrchEnddt) > 0 {
		d1 = d1.Where(`mpcd.rptdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.SrchStrdt, pRequest.SrchEnddt)
	} else if len(pRequest.SrchStrdt) == 0 || len(pRequest.SrchEnddt) == 0 {
		d1 = d1.Where(`mpcd.rptdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
	}

	err, sp := new(utility.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.ComentDclList)
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "ComentDclListInq-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001200001, err.Error())
		return false, bcnmafiamngcommon.ME001200001, bcnmafiamngcommon.ME001200001Msg, bmlmafiamngcart.ComentDclListReply{}
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.ComentDclList == nil {
		resp.ComentDclList = make([]bmlmafiamngcart.ComentDclList, 0)
	}

	return true, "", "", resp
}

// ComentDclDtlsInfoInq : W-MNG-CART-03-002	댓글 신고 상세정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosDtlsInfoReq
// @Return bool, string, string, bmlmafiamngcart.BosDtlsInfoReply
func ComentDclDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.ComentDclDtlsInfoReq) (bool, string, string, bmlmafiamngcart.ComentDclDtlsInfoReply) {
	var (
		resp bmlmafiamngcart.ComentDclDtlsInfoReply
	)

	// 댓글 신고 상세 정보 조회
	d1 := db.Select(`
		cc1.com_cd_nm ComentDclRsn,
		DATE_FORMAT(mpcd.rptdt, '%Y-%m-%d %H:%i') ComentRptdt,
		mi.nick ComentDclMmbNick,
		cc2.com_cd_nm ComentDclSt,
		cp.bltn_no BltnNo,
		DATE_FORMAT(cp.regdt, '%Y-%m-%d %H:%i') BltnRegDtm,
		cc3.com_cd_nm PostSt,
		cb.brd_nm BrdNm,
		mi2.mmb_no BltnMmbNo,
		mi2.nick BltnNick,
		cc4.com_cd_nm BltnMmbSt,
		DATE_FORMAT(mi2.ntrydt, '%Y-%m-%d %H:%i') BltnMmbNtrydt,
		pc.coment_no ComentNo,
		DATE_FORMAT(pc.regdt, '%Y-%m-%d %H:%i') ComentRegDtm,
		pc.del_yn ComentDelYn,
		pc.coment_img_url ComentImgUrl,
		mi3.mmb_no ComentMmbNo,
		mi3.nick ComentNick, 
		cc5.com_cd_nm ComentMmbSt,
		DATE_FORMAT(mi3.ntrydt, '%Y-%m-%d %H:%i') ComentMmbNtrydt,
		cp.ctt BltnCtt,
		pc.coment Coment,
		cc6.com_cd_nm ComentDclProcCd,
		mnc.stop_strdt CartMmbStopStrdt,
		mnc.stop_enddt CartMmbStopEnddt,
		mpcdp.proc_ctt ProcCtt
	`)
	d1 = d1.Table(`post_coment pc`)
	d1 = d1.Joins(`INNER JOIN mmb_post_coment_dcl mpcd ON pc.coment_reg_id = mpcd.coment_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart_post cp ON pc.cart_post_reg_id = cp.cart_post_reg_id`)
	d1 = d1.Joins(`LEFT OUTER JOIN mmb_post_coment_dcl_proc mpcdp ON mpcdp.coment_reg_id = mpcd.coment_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart_brd cb ON cp.cart_brd_reg_id = cb.cart_brd_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart c ON cb.cart_reg_id = c.cart_reg_id`)
	d1 = d1.Joins(`LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = mpcd.mmb_reg_id`)
	d1 = d1.Joins(`LEFT OUTER JOIN mmb_info mi2 ON mi2.mmb_reg_id = cp.mmb_reg_id`)
	d1 = d1.Joins(`LEFT OUTER JOIN mmb_info mi3 ON mi3.mmb_reg_id = pc.mmb_reg_id`)
	d1 = d1.Joins(`LEFT OUTER JOIN mmb_ntry_cart mnc ON mi3.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_reg_id = cb.cart_reg_id `)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA013' AND use_yn = 'Y') cc1 ON cc1.com_cd = mpcd.coment_dcl_rsn_cd`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA021' AND use_yn = 'Y') cc2 ON cc2.com_cd = mpcd.coment_dcl_st_cd`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA009' AND use_yn = 'Y') cc3 ON cc3.com_cd = cp.post_st_cd`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc4 ON cc4.com_cd = mi2.mmb_st_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc5 ON cc5.com_cd = mi3.mmb_st_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA020' AND use_yn = 'Y') cc6 ON cc6.com_cd = mpcdp.coment_dcl_proc_cd`)
	d1 = d1.Where(`c.cart_no = ? AND cb.brd_no = ? AND cp.bltn_no = ? AND pc.coment_no = ? AND mi.mmb_no = ?`, pRequest.CartNo, pRequest.BrdNo, pRequest.BltnNo, pRequest.ComentNo, pRequest.DclMmbNo)

	err := d1.Find(&resp).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "ComentDclDtlsInfoInq-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001200002, err.Error())
		return false, bcnmafiamngcommon.ME001200002, bcnmafiamngcommon.ME001200002Msg, bmlmafiamngcart.ComentDclDtlsInfoReply{}
	}

	return true, "", "", resp
}

// ComentDclSave : W-MNG-CART-03-003 댓글 신고 저장 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosCrdDonaReq
// @Return bool, string, string
func ComentDclSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.ComentDclSaveReqInfo) (bool, string, string) {
	var (
		dclMmbRegId      string // 신고자등록ID
		comentRegId      string // 댓글등록ID
		comentRegMmbId   string // 댓글등록회원ID
		dclProcComentSeq int64  // 신고처리댓글순서
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 신고자 ID 조회
	d1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pRequest.DclMmbNo)
	err := d1.Find(&dclMmbRegId).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosCrdDona-->donaTgtId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700003, err.Error())
		return false, bcnmafiamngcommon.ME000700003, bcnmafiamngcommon.ME000700003Msg
	}

	// 신고받은 댓글 ID 조회
	d2 := db.Select("pc.coment_reg_id").Table("post_comment pc")
	d2 = d2.Joins(`INNER JOIN cart_post cp ON cp.cart_post_reg_id = pc.cart_post_reg_id`)
	d2 = d2.Joins(`INNER JOIN cart_brd cb ON cb.cart_brd_reg_id = cp.cart_brd_reg_id`)
	d2 = d2.Joins(`INNER JOIN cart c ON c.cart_reg_id = cb.cart_reg_id`)
	d2 = d2.Joins(`INNER JOIN mmb_post_coment_dcl mpcd ON pc.coment_reg_id = mpcd.cart_reg_id`)
	d2 = d2.Where("c.cart_no = ? AND cb.brd_no = ? AND cp.bltn_no = ? AND pc.coment_no = ?", pRequest.DclMmbNo)

	err = d2.Find(&comentRegId).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosCrdDona-->donaTgtId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700003, err.Error())
		return false, bcnmafiamngcommon.ME000700003, bcnmafiamngcommon.ME000700003Msg
	}

	// 피신고자 등록 ID 조회
	d3 := db.Select(`pc.mmb_reg_id`).Table("post_comment pc")
	d3 = d3.Joins(`INNER JOIN cart_post cp ON cp.cart_post_reg_id = pc.cart_post_reg_id`)
	d3 = d3.Joins(`INNER JOIN cart_brd cb ON cb.cart_brd_reg_id = cp.cart_brd_reg_id`)
	d3 = d3.Joins(`INNER JOIN cart c ON c.cart_reg_id = cb.cart_reg_id`)
	d3 = d3.Joins(`INNER JOIN mmb_post_coment_dcl mpcd ON pc.coment_reg_id = mpcd.cart_reg_id`)
	d3 = d3.Where("c.cart_no = ? AND cb.brd_no = ? AND cp.bltn_no = ? AND pc.coment_no = ?", pRequest.DclMmbNo)

	err = d3.Find(&comentRegMmbId).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosCrdDona-->donaTgtId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700003, err.Error())
		return false, bcnmafiamngcommon.ME000700003, bcnmafiamngcommon.ME000700003Msg
	}

	// 신고처리순 시퀀스 조회
	d4 := db.Select(`IFNULL(mpcdp.reg_seq , 0)`).Table("mmb_post_coment_dcl_proc mpcdp")
	d4 = d4.Where(`mpcdp.mmb_reg_id = ?`, dclMmbRegId)

	err = d4.Find(&dclProcComentSeq).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosCrdDona-->donaTgtId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700003, err.Error())
		return false, bcnmafiamngcommon.ME000700003, bcnmafiamngcommon.ME000700003Msg
	}

	if len(pRequest.ComentDclProcCd) > 0 && len(pRequest.ProcCtt) > 0 {

		ComentDclProc := dbmlmafiacart.MmbPostComentDclProc{
			ComentRegId:     comentRegId,
			MmbRegId:        dclMmbRegId,
			RegSeq:          dclProcComentSeq + 1,
			ProcCtt:         pRequest.ProcCtt,
			ComentDclProcCd: pRequest.ComentDclProcCd,
			ProcDay:         srvrTime,
			Dspsr:           pAdmnInfo.AdmnRegId,
		}
		if err = db.Create(&ComentDclProc).Error; err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FrndAdd-->Create", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiacommon.E000700017, err.Error())
			return false, bcnmafiacommon.E000700017, bcnmafiacommon.E000700017Msg
		}
	} else {
		return false, bcnmafiacommon.E000700017, bcnmafiacommon.E000700017Msg
	}

	switch pRequest.ComentDclProcCd {

	// 제재없음
	case "CA02000001":

	// 카르텔 회원 정지 - 기존 정지는 언더보스, 보스 공통코드를 제외한 카르텔정지 였다 정책이 필요함
	case "CA02000002":
		err = db.Exec(`
				UPDATE mmb_ntry_cart mnc
				SET
				mnc.cart_ntry_st_cd = 'CA00300005',
				mnc.stop_strdt = DATE(?),
				mnc.stop_enddt = DATE_ADD(DATE(?), INTERVAL 1 DAY),
				mnc.moddt = ?,
				mnc.modifr = ?
				WHERE mnc.mmb_reg_id = ? AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
				`, pRequest.CartMmbStopStrdt, pRequest.CartMmbStopEnddt, srvrTime, pAdmnInfo.AdmnRegId, comentRegId, pRequest.CartNo).Error

		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartMmbStop-->Updates", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiacommon.E001205007, err.Error())
			return false, bcnmafiacommon.E001205007, bcnmafiacommon.E001205007Msg
		}
	// 카르텔 강제 탈퇴 - 문제는 기존의 탈퇴는 언더보스 보스 코드를 조회해서 제외하고 했는데..어쩌쓰까..
	case "CA02000003":
	// 법적 제재 - 뭘 어떻게 할건지 알 수 없음
	case "CA02000004":
	// 댓글 삭제 - 그냥 삭제만 하면 끝인가? 해당 댓글의 신고처리를 알 수 없을수도 있다
	case "CA02000005":

	default:
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartMmbStop-->CartStopTrmCd :")
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiacommon.E001205020)
		return false, bcnmafiacommon.E001205020, bcnmafiacommon.E001205020Msg
	}

	//// 증여로 인한 카드상태 업데이트
	//srvrTime, _ := utility.GetSrvrTime(db)
	//dNftCrd := db.Table("nft_crd").Where("nft_crd_no = ? AND blkchn_dv_cd = ?", pRequest.NftCrdNo, pRequest.BlkchnDvCd)
	//err = dNftCrd.Updates(map[string]interface{}{
	//	"cur_ownr_mmb_reg_id": donaTgtId,
	//	"nft_crd_st_cd":       "NF00300004",
	//	"moddt":               srvrTime,
	//	"modifr":              pAdmnInfo.AdmnRegId,
	//}).Error
	//if err != nil {
	//	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosCrdDona-->Update", err.Error())
	//	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700004, err.Error())
	//	return false, bcnmafiamngcommon.ME000700004, bcnmafiamngcommon.ME000700004Msg
	//}

	return true, "", ""
}

// CartReg : 카르텔 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pCartRegReq *bmlmafiacart.CartRegReq
// @Return bmlmafiacart.CartRegReply, bool, string, string
func CartReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartRegReq) (bool, string, string, bmlmafiamngcart.CartRegReply) {

	var (
		resp          bmlmafiamngcart.CartRegReply
		cartOpenRegId string // 개설자등록 ID
	)

	// 카르텔 개설자 대상 ID
	d1 := db.Select(`mmb_reg_id`).Table(`mmb_info`).Where(`mmb_no = ?`, pRequest.MmbNo)
	err := d1.Find(&cartOpenRegId).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "BosCrdDona-->donaTgtId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700003, err.Error())
		return false, "", "", bmlmafiamngcart.CartRegReply{}
	}
	// 회원 정보가 있으면 카르텔 생성
	if len(cartOpenRegId) > 0 {

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// DB 시간 조회
		srvrTime, _ := utility.GetSrvrTime(db)

		// 등록ID 생성
		cartRegId := utility.MakeBizID("C", 5)
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, "cartRegId=", cartRegId)

		// 카르텔 번호 생성
		var newCartNoInfo bmlmafiamngcart.NewCartNoInfo
		if err := db.Select("cnft.fn_get_biz_no(99999) as cart_no").Table("dummy").Find(&newCartNoInfo).Error; err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->cart max cart_no", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiacommon.E001200001, err.Error())
			return false, "", "", bmlmafiamngcart.CartRegReply{}
		}

		// 카르텔 생성
		cart := dbmlmafiacart.Cart{
			CartRegId:   cartRegId,               //카르텔등록ID
			CartNo:      newCartNoInfo.NewCartNo, //카르텔번호
			CartNm:      pRequest.CartNm,         //카르텔명
			CartStCd:    "CA00100002",            //카르텔상태코드
			CartCredt:   srvrTime,                //카르텔생성일
			CurMmbCnt:   1,                       //현재회원수
			CartDestn:   pRequest.CartDestn,      //카르텔설명
			CncrnSphrCd: pRequest.CncrnSphrCd,    //관심분야코드
			CartLvlCd:   "CA00200001",            //카르텔레벨코드
			NtryApvYn:   pRequest.NtryApvYn,      //가입승인여부
			//NftCrdRegId: sNftCrd.NftCrdRegId,     //NFT카드등록ID
			Regdt: srvrTime,            //등록일
			Regr:  pAdmnInfo.AdmnRegId, //등록자
		}

		if err := tx.Create(&cart).Error; err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->dbmlmafiacart.Cart", err.Error())
			tx.Rollback()
			return false, "", "", bmlmafiamngcart.CartRegReply{}
		}

		// 카르텔 이미지 정보 생성
		cartImg := dbmlmafiacart.CartImg{
			CartRegId:    cartRegId,           //카르텔등록ID
			ImgResolCd:   "CM00300001",        //이미지해상도코드
			ImgPhycPath:  "",                  //이미지물리경로
			ImgLogicPath: pRequest.CartImgUrl, //이미지논리경로
			Regdt:        srvrTime,            //등록일
			Regr:         pAdmnInfo.AdmnRegId, //등록자
		}

		if err := tx.Create(&cartImg).Error; err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->dbmlmafiacart.CartImg", err.Error())
			tx.Rollback()
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcart.CartRegReply{}
		}

		// 카르텔 회원 등급 생성(구분) - 등급번호는 수정이 필요함
		err := tx.Exec(`
				INSERT INTO cnft.cart_mmb_grd (
					cart_mmb_grd_reg_id,
					cart_reg_id,
					cart_mmb_dv_cd,
					cart_mmb_grd_no,
					cart_mmb_grd_nm,
					use_yn,
					auth_seq,
					nft_hold_qnt,
					scor,
					regdt,
					regr,
					moddt,
					modifr
				)
				SELECT
					cnft.fn_get_biz_reg_id('CG',6),
					?,
					cart_mmb_dv_cd,
					cnft.fn_get_biz_no(99999), 
					cart_mmb_grd_nm,
					'Y',
					auth_seq,
					0,
					0,
					regdt,
					regr,
					"",
					""
				FROM cnft.cart_base_mmb_dv_info
			`, cartRegId).Error

		if err != nil {
			tx.Rollback()
			//utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->INSERT INTO cnft.cart_brd", err)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcart.CartRegReply{}
		}

		// 생성한 카르텔의 개설자 등급 ID 조회
		var cartRegGrdId string
		d1 := tx.Select(`cart_mmb_grd_reg_id`).Table(`cart_mmb_grd`).Where(`cart_mmb_dv_cd = 'CA02500001' AND cart_reg_id = ?`, cartRegId)
		err = d1.Find(&cartRegGrdId).Error
		if err != nil {
			tx.Rollback()
			//utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->INSERT INTO cnft.cart_brd", err)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcart.CartRegReply{}
		}

		// 회원 가입 카르텔 정보 생성
		mmbNtryCartInfo := dbmlmafiacart.MmbNtryCartInfo{
			CartRegId:       cartRegId,     //카르텔등록ID
			MmbRegId:        cartOpenRegId, //회원등록ID
			CartMmbGrdRegId: cartRegGrdId,  //카르텔회원등급등록ID - 개설자등급ID
			CartNtryStCd:    "CA00300004",  //카르텔가입상태코드
			NtryReqdt:       srvrTime,      //가입요청일
			CartAcqsScor:    0,             //카르텔취득점수
			//ActInfoRlseYn: "Y",               //활동정보공개여부
			NotiNotcYn:   "Y", //공지글알림여부
			ComentNotcYn: "Y", //댓글알림여부
			VistTcnt:     0,   //방문횟수
		}

		if err := tx.Create(&mmbNtryCartInfo).Error; err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->dbmlmafiacart.mmbNtryCart", err.Error())
			tx.Rollback()
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcart.CartRegReply{}
		}

		// 회원가입카르텔운영자정보 생성
		mmbNtryCartAdminInfo := dbmlmafiacart.MmbNtryCartAdminInfo{
			CartRegId:         cartRegId,     //카르텔등록ID
			MmbRegId:          cartOpenRegId, //회원등록ID
			AdminAppottStCd:   "CA00500001",  //운영자임명상태코드
			AdminAuthRegdt:    srvrTime,      //운영자권한등록일
			CartAllAuthYn:     "Y",           //전체권한여부
			CartAdminMgntYn:   "Y",           //운영자관리여부
			CartMmbMgntYn:     "Y",           //회원관리여부
			CartNotiMttrRegYn: "Y",           //공지사항등록여부
			CartBrdCreYn:      "Y",           //게시판생성여부
			CartMmbGrdMgntYn:  "Y",           //멤버등급관리여부
			Regdt:             srvrTime,      //등록일
			Regr:              cartOpenRegId, //등록자
		}

		if err := tx.Create(&mmbNtryCartAdminInfo).Error; err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->dbmlmafiacart.cartAuthInfo", err.Error())
			tx.Rollback()
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcart.CartRegReply{}
		}

		// 기본 게시판 생성
		err = tx.Exec(`
				INSERT INTO cnft.cart_brd (
					cart_brd_reg_id,
					cart_reg_id,
					brd_typ_cd,
					brd_no,
					brd_nm,
					brd_st_cd,
					apnd_img_file_cnt,
					apnd_video_file_cnt,
					srt_seq,
					rlse_yn
				)
				SELECT
					cnft.fn_get_biz_reg_id('CB',6),
					?,
					brd_typ_cd,
					cnft.fn_get_biz_no(99999),
					brd_nm,
					'CA00800002',
					apnd_img_file_cnt,
					apnd_video_file_cnt,
					srt_seq,
					rlse_yn
				FROM cnft.cart_base_brd
			`, cartRegId).Error

		if err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->INSERT INTO cnft.cart_brd", err)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcart.CartRegReply{}
		}

		// 기본 게시판 권한 생성
		err = tx.Exec(`
				INSERT INTO cnft.cart_brd_auth_info(
					cart_brd_reg_id,
					cart_mmb_grd_reg_id,
					reg,
					inq,
					chg,
					del,
					mvg,
					admn_auth_yn
				)
				SELECT distinctrow
					cb.cart_brd_reg_id,
					cmg.cart_mmb_grd_reg_id,
					cbbasi.reg,
					cbbasi.inq,
					cbbasi.chg,
					cbbasi.del,
					cbbasi.mvg,
					cbbasi.admn_auth_yn
				FROM cart_brd cb
				INNER JOIN cart_base_brd_auth_settp_info cbbasi on cbbasi.brd_typ_cd = cb.brd_typ_cd
				INNER JOIN cart_mmb_grd cmg on cmg.cart_mmb_dv_cd = cbbasi.cart_mmb_dv_cd
				WHERE cb.cart_reg_id = ?
			`, cartRegId).Error

		if err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->INSERT INTO cnft.cart_brd_auth", err)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcart.CartRegReply{}
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()

			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "CartReg->Commit Error", txErr.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcart.CartRegReply{}
		}

	} else {
		return false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg, bmlmafiamngcart.CartRegReply{}
	}
	//else {
	//	return cartRegReply, false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg
	//}

	return true, "", "", resp
}

// PostDclListInq : W-MNG-CART-04-001 게시물 신고 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.PostDclListReq
// @Return bool, string, string, bmlmafiamngcart.PostDclListReply
func PostDclListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.PostDclListReq) (bool, string, string, bmlmafiamngcart.PostDclListReply) {
	var (
		resp        bmlmafiamngcart.PostDclListReply
		postDclList []bmlmafiamngcart.PostDclList
		sp          *utility.SimplyPageInfo

		escStr = bcnmafiacart.EscStr
	)
	srvrTime, _ := utility.GetSrvrTime(db)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 게시물신고사유코드 미선택시 전체를 조회하도록 처리
	if len(pRequest.PostDclRsnCd) < 1 {
		pRequest.PostDclRsnCd = "%"
	}
	// 게시물신고상태코드 미선택시 전체를 조회하도록 처리
	if len(pRequest.PostDclStCd) < 1 {
		pRequest.PostDclStCd = "%"
	}

	d1 := db.Select(`
		c.cart_no AS CartNo, 
		cb.brd_no AS BrdNo, 
		mi.mmb_no AS DclMmbNo, 
		mi.nick AS DclMmbNick, 
		cp.bltn_no AS BltnNo, 
		cp.ctt AS BltnCtt,
		DATE_FORMAT(mpd.rptdt, '%Y-%m-%d %H:%i') PostRptdt,
		(SELECT cci.com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = cp.post_st_cd and cci.use_yn = "Y")       AS PostSt,
		(SELECT cci.com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = mpd.post_dcl_st_cd and cci.use_yn = "Y")  AS DclSt,
		(SELECT cci.com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = mpd.post_dcl_rsn_cd and cci.use_yn = "Y") AS PostDclRsn`)
	d1 = d1.Table(`mmb_post_dcl mpd`)
	d1 = d1.Joins(`JOIN mmb_info mi ON mpd.mmb_reg_id = mi.mmb_reg_id`)
	d1 = d1.Joins(`JOIN cart_post cp ON mpd.cart_post_reg_id = cp.cart_post_reg_id`)
	d1 = d1.Joins(`JOIN cart_brd cb ON cp.cart_brd_reg_id = cb.cart_brd_reg_id`)
	d1 = d1.Joins(`JOIN cart c ON c.cart_reg_id = cb.cart_reg_id`)
	d1 = d1.Where(`mi.nick LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	d1 = d1.Where(`mpd.post_dcl_st_cd LIKE ? and mpd.post_dcl_rsn_cd LIKE ?`, pRequest.PostDclStCd, pRequest.PostDclRsnCd)

	// 기간 검색
	if len(pRequest.SrchStrdt) > 0 && len(pRequest.SrchEnddt) > 0 {
		d1 = d1.Where(`mpd.rptdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.SrchStrdt, pRequest.SrchEnddt)
	} else if len(pRequest.SrchStrdt) == 0 || len(pRequest.SrchEnddt) == 0 {
		d1 = d1.Where(`mpd.rptdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
	}

	err, sp := sp.SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &postDclList)
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "PostDclListInq-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001200051, err.Error())
		return false, bcnmafiamngcommon.ME001200051, bcnmafiamngcommon.ME001200051Msg, bmlmafiamngcart.PostDclListReply{}
	}

	resp.PostDclList = postDclList
	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.PostDclList == nil {
		resp.PostDclList = make([]bmlmafiamngcart.PostDclList, 0)
	}

	return true, "", "", resp
}

// PostDclDtlsInfoInq : W-MNG-CART-04-002 게시물 신고 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.PostDclDtlsInfoReq
// @Return bool, string, string, bmlmafiamngcart.PostDclListReply
func PostDclDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.PostDclDtlsInfoReq) (bool, string, string, bmlmafiamngcart.PostDclDtlsInfoReply) {

	var (
		resp        bmlmafiamngcart.PostDclDtlsInfoReply
		postFile    bmlmafiamngcart.PostFile
		dvCdAndPath []bmlmafiamngcart.DvCdAndPath
	)

	subQuery := db.Select(`cart_post_reg_id`).Table(`cart_post`).Where(`bltn_no = ?`, pRequest.BltnNo)
	dbPostDclInfo := db.Select(`
		mpd.rptdt AS PostRptdt,
		mi1.nick AS PostDclMmbNick,
		cp.bltn_no AS BltnNo,
		cp.regdt AS BltnRegDtm,
		cb.brd_nm AS BrdNm,
		mi2.mmb_no AS BltnMmbNo,
		mi2.nick AS BltnNick,
		mi2.ntrydt AS BltnMmbNtrydt,
		cp.ctt AS BltnCtt,
		mpdp.post_dcl_proc_cd AS PostDclProcCd,
		mnc.stop_strdt AS CartMmbStopStrdt,
		mnc.stop_enddt AS CartMmbStopEnddt,
		mpdp.proc_ctt AS ProcCtt,
		(SELECT com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = mi2.mmb_st_cd AND use_yn = "Y")       AS BltnMmbSt,
		(SELECT com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = cb.brd_st_cd AND use_yn = "Y")        AS PostSt,
		(SELECT com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = mpd.post_dcl_st_cd AND use_yn = "Y")  AS PostDclSt,
		(SELECT com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = mpd.post_dcl_rsn_cd AND use_yn = "Y") AS PostDclRsn`)
	dbPostDclInfo = dbPostDclInfo.Table(`mmb_post_dcl mpd`)
	dbPostDclInfo = dbPostDclInfo.Joins(`JOIN mmb_info mi1 ON mpd.mmb_reg_id = mi1.mmb_reg_id`)
	dbPostDclInfo = dbPostDclInfo.Joins(`JOIN cart_post cp ON mpd.cart_post_reg_id = cp.cart_post_reg_id`)
	dbPostDclInfo = dbPostDclInfo.Joins(`JOIN cart_brd cb ON cp.cart_brd_reg_id = cb.cart_brd_reg_id`)
	dbPostDclInfo = dbPostDclInfo.Joins(`JOIN cart c ON c.cart_reg_id = cb.cart_reg_id`)
	dbPostDclInfo = dbPostDclInfo.Joins(`JOIN mmb_info mi2 ON cp.mmb_reg_id = mi2.mmb_reg_id`)
	dbPostDclInfo = dbPostDclInfo.Joins(`JOIN mmb_ntry_cart mnc ON mnc.mmb_reg_id = mi2.mmb_reg_id AND mnc.cart_reg_id = c.cart_reg_id`)
	dbPostDclInfo = dbPostDclInfo.Joins(`LEFT OUTER JOIN mmb_post_dcl_proc mpdp ON cp.cart_post_reg_id = mpdp.cart_post_reg_id`)
	dbPostDclInfo = dbPostDclInfo.Where(`mpd.cart_post_reg_id = (?)`, subQuery).Limit(1).Find(&resp)

	if err := dbPostDclInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "PostDclDtlsInfoInq-->dbPostDclInfo-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001200052, err.Error())
		return false, bcnmafiamngcommon.ME001200052, bcnmafiamngcommon.ME001200052Msg, bmlmafiamngcart.PostDclDtlsInfoReply{}
	}

	if dbPostDclInfo.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "PostDclDtlsInfoInq-->dbPostDclInfo-->Find", "bltn_no: ", pRequest.BltnNo)
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001200052)
		return false, bcnmafiamngcommon.ME001200052, bcnmafiamngcommon.ME001200052Msg, bmlmafiamngcart.PostDclDtlsInfoReply{}
	}

	// 게시물의 첨부파일 URL을 조회하여 응답에 추가
	dbFileInfo := db.Select(`apnd_file_dv_cd AS DvCd, file_logic_path AS Path`).Table(`post_file`).Where(`cart_post_reg_id = (?)`, subQuery).Scan(&dvCdAndPath)
	if err := dbFileInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "PostDclDtlsInfoInq-->dbFileInfo-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001200053)
		return false, bcnmafiamngcommon.ME001200053, bcnmafiamngcommon.ME001200053Msg, bmlmafiamngcart.PostDclDtlsInfoReply{}
	}

	for _, file := range dvCdAndPath {
		switch file.DvCd {
		case mngcart.PostApndFileImg:
			postFile.ImgFileUrl = append(postFile.ImgFileUrl, file.Path)
		case mngcart.PostApndFileVideo:
			postFile.VideoFileUrl = append(postFile.VideoFileUrl, file.Path)
		case mngcart.PostApndFileSondsc:
			postFile.SondscFileUrl = append(postFile.SondscFileUrl, file.Path)
		}
	}

	resp.PostFile = postFile

	return true, "", "", resp
}
