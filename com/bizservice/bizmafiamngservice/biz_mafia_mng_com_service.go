package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"bcapi/lib/utility"

	"gorm.io/gorm"
)

func init() {
}

// ScrnBascInfoInq : 화면 기준정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq
// @Return bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string
func ScrnBascInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq) (bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string) {

	var (
		scrnBascInfoReply bmlmafiamngcommon.ScrnBascInfoReply // 회신정보
		comCdGrpList      []bmlmafiamngcommon.ComCdGrpInfo    // 공통 코드 그룹 목록
		comCdGrpInfoRet   []bmlmafiamngcommon.ComCdGrpInfoRet // 공통코드 그룹 정보

	)

	// 공통코드 그룹 조회 쿼리 설정
	d := db.Select("com_cd_grp_id,com_cd_grp_nm")
	d = d.Table("com_cd_grp")

	// 관리자 메뉴 코드 별 검색 조건 분기
	switch pCartRegReq.AdmnScrnId {
	case "WM-FAQ-01":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CR001"}) //
	case "WM-MEM-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"MB005"}) //
	case "WM-MEM-01-T1-T3":
		d = d.Where("com_cd_grp_id IN (?)", []string{"NF004", "NF010"}) //
	case "WM-MEM-01-T2-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CM009", "CA009"}) //
	case "WM-MEM-01-T2-T1-T2":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CM009"}) //
	case "WM-MEM-01-T3":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CM006", "WL002", "WL003", "WL004"}) //
	case "WM-MEM-01-T5":
		d = d.Where("com_cd_grp_id IN (?)", []string{"AP004"}) //
	case "WM-MEM-01-T7":
		d = d.Where("com_cd_grp_id IN (?)", []string{"NF007"}) //
	case "WM-NFT-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"NF003", "NF011", "NF001", "NF002", "CM004", "NF009", "BC001"}) //
	case "WM-NFT-01-T3":
		d = d.Where("com_cd_grp_id IN (?)", []string{"NF010"}) //
	case "WM-NFT-02-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"NF003", "NF011", "NF007", "NF008"}) //
	case "WM-NFT-03":
		d = d.Where("com_cd_grp_id IN (?)", []string{"BC004", "BC001", "BC010"}) //
	case "WM-STK-02-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"BC001", "BC002", "CM009", "NF002"}) //
	case "WM-STK-03-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"BC001", "BC002", "CM009", "NF002"}) //
	case "WM-WLT-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"WL001", "BC001", "WL005", "WL001", "CM006", "WL002", "WL003", "WL004"}) //
	case "WM-WLT-02":
		d = d.Where("com_cd_grp_id IN (?)", []string{"WL003", "BC001", "WL006", "WL005", "WL003"}) //
	case "WM-CART-01":
		d = d.Where("com_cd_grp_id IN (?)", []string{"BC001", "NF001", "NF002", "CM004"}) //
	case "WM-CART-03-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CA013", "CA021", "CA019", "CA020"}) //
	case "WM-CART-04-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CA012", "CA023", "CA024", "CA022", "CA027", "CA004"}) //
	case "WM-CART-05":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CA027", "CA004"}) //
	case "WM-CART-06-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CA001", "CM009", "CM004"}) //
	case "WM-CART-06-T2":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CA025"}) //
	case "WM-CART-06-T3":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CA003", "CA005"}) //
	case "WM-EVT-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"EV001", "EV002", "EV003", "EV006"}) //
	case "WM-EVT-01-T3":
		d = d.Where("com_cd_grp_id IN (?)", []string{"EV001"}) //
	case "WM-EVT-01-T4":
		d = d.Where("com_cd_grp_id IN (?)", []string{"EV004", "EV005"}) //
	case "WM-SYS-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"MG005", "MG001"}) //
	default:
	}

	// 공통코드 그룹 조회
	d = d.Where("use_yn = 'Y'")
	rows, err := d.Scan(&comCdGrpList).Rows()
	defer rows.Close()
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ScrnBascInfoInq-->comCdGrpList", err.Error())
		return scrnBascInfoReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 공통코드 그룹 loop
	for rows.Next() {

		var comCdGrpInfoTmp bmlmafiamngcommon.ComCdGrpInfo       // 공통코드 그룹 정보
		var comCdGrpInfoRetTmp bmlmafiamngcommon.ComCdGrpInfoRet // 공통코드 그룹 정보
		var comCdList []bmlmafiamngcommon.ComCdInfo              // 공통코드 목록

		err := db.ScanRows(rows, &comCdGrpInfoTmp)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ScrnBascInfoInq-->comCdGrpInfo", err.Error())
			return scrnBascInfoReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 공통코드 조회
		d1 := db.Select("com_cd,com_cd_nm")
		d1 = d1.Table("com_cd_info")
		d1 = d1.Where("com_cd_grp_id = ?", comCdGrpInfoTmp.ComCdGrpId)
		d1 = d1.Where("use_yn = 'Y'")
		d1 = d1.Order("srt_seq")
		if err := d1.Scan(&comCdList).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ScrnBascInfoInq-->comCdList", err.Error())
			return scrnBascInfoReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		comCdGrpInfoRetTmp.ComCdList = comCdList
		comCdGrpInfoRetTmp.ComCdGrpId = comCdGrpInfoTmp.ComCdGrpId
		comCdGrpInfoRet = append(comCdGrpInfoRet, comCdGrpInfoRetTmp)
	}

	// 화면 별 추가 비즈니스 기준 정보 조회
	switch pCartRegReq.AdmnScrnId {
	case "WM-MEM-01-T2-T1":
		// 게시판목록
	case "WM-NFT-01-T1":
		// 스마트컨트랙트 목록
	case "WM-FAQ-01":
		// 상위 FAQ 목록
	default:
	}

	scrnBascInfoReply.ComCdGrpList = comCdGrpInfoRet

	return scrnBascInfoReply, true, "", ""
}

// AdmnMenuListInq : 관리자 메뉴 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pAdmnMenuListInqReq *bmlmafiamngcommon.AdmnMenuListInqReq
// @Return []bmlmafiamngcommon.AdmnMenuInfo, bool, string, string
func AdmnMenuListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pAdmnMenuListInqReq *bmlmafiamngcommon.AdmnMenuListInqReq) ([]bmlmafiamngcommon.AdmnMenuInfo, bool, string, string) {

	var (
		admnMenuList []bmlmafiamngcommon.AdmnMenuInfo
	)

	// 관리자 권한 메뉴 조회
	d1 := db.Select(`
	mi.menu_cd,
	cc4.com_cd_nm as menu_nm,
	mi.menu_lvl,
	mi.lnk_yn,
	mi.menu_url
	`)
	d1 = d1.Table("admn_info ai")
	d1 = d1.Joins("INNER JOIN admn_auth_grp_mapp aagm ON aagm.admn_reg_id = ai.admn_reg_id AND ai.admn_st_cd = 'MG00100003' AND ai.admn_reg_id = ? AND ai.admn_no = ?", pAdmnInfo.AdmnRegId, pAdmnMenuListInqReq.AdmnNo)
	d1 = d1.Joins("INNER JOIN admn_auth_grp aag ON aag.auth_grp_reg_id = aagm.auth_grp_reg_id AND aag.use_yn = 'Y'")
	d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MG002' AND use_yn = 'Y') cc2 ON cc2.com_cd = aag.auth_grp_cd")
	d1 = d1.Joins("INNER JOIN admn_auth_grp_menu_mapp agmm ON agmm.auth_grp_reg_id = aag.auth_grp_reg_id")
	d1 = d1.Joins("INNER JOIN admn_menu_info mi ON mi.menu_cd = agmm.menu_cd AND mi.use_yn = 'Y'")
	d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm,prts_com_cd,srt_seq FROM com_cd_info WHERE com_cd_grp_id = 'MG003' AND use_yn = 'Y') cc4 ON cc4.com_cd = mi.menu_cd")
	d1 = d1.Order("mi.srt_seq")

	if err := d1.Scan(&admnMenuList).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ScrnBascInfoInq-->comCdList", err.Error())
		return admnMenuList, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return admnMenuList, true, "", ""
}

// SmctrtListInqReqInfo : 스마트컨트랙트 목록 조회 요청 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSmctrtListInq *bmlmafiamngcommon.SmctrtListInq
// @Return bool, string, string, bmlmafiamngcommon.SmctrtListInqReply
func SmctrtListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSmctrtListInq *bmlmafiamngcommon.SmctrtListInq) (bool, string, string, bmlmafiamngcommon.SmctrtListInqReply) {

	var ret bmlmafiamngcommon.SmctrtListInqReply

	dbSmctrtInfo := db.Select("smctrt_addr, smctrt_nm").Table("smctrt_info").Where("smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = ? AND smctrt_addr IS NOT NULL", pSmctrtListInq.BlkchnDvCd)
	dbSmctrtInfo = dbSmctrtInfo.Scan(&ret.SmctrtList)
	if err := dbSmctrtInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SmctrtListInqReqInfo-->dbSmctrtInfo.Scan", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcommon.SmctrtListInqReply{}
	}

	return true, "", "", ret
}

// CartListInqReqInfo : 카르텔 목록 조회 요청 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartListInq *bmlmafiamngcommon.CartListInq
// @Return bool, string, string, bmlmafiamngcommon.CartListInqReply
func CartListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartListInq *bmlmafiamngcommon.CartListInq) (bool, string, string, bmlmafiamngcommon.CartListInqReply) {
	var ret bmlmafiamngcommon.CartListInqReply

	// 카르텔 정보 쿼리
	dbCartInfo := db.Select("cart_no, cart_nm")
	dbCartInfo = dbCartInfo.Table("cart")
	dbCartInfo = dbCartInfo.Scan(&ret.CartList)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartListInqReqInfo-->dbCartInfo.Scan", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcommon.CartListInqReply{}
	}

	for idx, cartInfo := range ret.CartList {
		// 카르텔에서 민팅한 NFT 종류 쿼리
		var cartKindInfo []bmlmafiamngcommon.CartNftKindList
		dbCartKindInfo := db.Select("cnk.nft_kind_nm, cnk.nft_kind_no")
		dbCartKindInfo = dbCartKindInfo.Table("cart c")
		dbCartKindInfo = dbCartKindInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_reg_id = c.cart_reg_id")
		dbCartKindInfo = dbCartKindInfo.Where("c.cart_no = ?", cartInfo.CartNo)
		dbCartKindInfo = dbCartKindInfo.Scan(&cartKindInfo)
		if err := dbCartKindInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartListInqReqInfo-->dbCartKindInfo.Scan", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcommon.CartListInqReply{}
		}

		var cartCtgrInfo []bmlmafiamngcommon.CartNftCtgrList
		dbCartCtrgInfo := db.Select("cnc.nft_ctgr_nm, cnc.nft_ctgr_no")
		dbCartCtrgInfo = dbCartCtrgInfo.Table("cart c")
		dbCartCtrgInfo = dbCartCtrgInfo.Joins("JOIN cart_nft_ctgr cnc ON cnc.cart_reg_id = c.cart_reg_id")
		dbCartCtrgInfo = dbCartCtrgInfo.Where("c.cart_no = ?", cartInfo.CartNo)
		dbCartCtrgInfo = dbCartCtrgInfo.Scan(&cartCtgrInfo)
		if err := dbCartCtrgInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartListInqReqInfo-->dbCartCtrgInfo.Scan", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcommon.CartListInqReply{}
		}

		ret.CartList[idx].CartNftKindList = cartKindInfo
		ret.CartList[idx].CartNftCtgrList = cartCtgrInfo
	}

	// 카르텔에서 민팅한 NFT의 카테고리 쿼리

	return true, "", "", ret
}
