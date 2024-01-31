package bizmafiamngservice

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"bcapi/lib/awssdk"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"gorm.io/gorm"
)

func init() {
}

// ScrnBascInfoInq : 화면 기준정보 조회
// @Summary :
// @Description :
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
	case "WM-MEM-01-T2-T4":
		d = d.Where("com_cd_grp_id IN (?)", []string{"SS004"}) //
	case "WM-MEM-01-T2-T1-T2":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CM009"}) //
	case "WM-MEM-01-T3":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CM006", "WL002", "WL003", "WL004"}) //
	case "WM-MEM-01-T5":
		d = d.Where("com_cd_grp_id IN (?)", []string{"AP004"}) //
	case "WM-MEM-01-T7":
		d = d.Where("com_cd_grp_id IN (?)", []string{"NF007"}) //
	case "WM-MEM-01-T8":
		d = d.Where("com_cd_grp_id IN (?)", []string{"PT007"})
	case "WM-MEM-01-T8-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"AP001", "PM003", "PM004"})
	case "WM-MEM-01-T8-T2":
		d = d.Where("com_cd_grp_id IN (?)", []string{"AP001", "PT003", "PT004"})
	case "WM-MEM-01-T8-T3":
		d = d.Where("com_cd_grp_id IN (?)", []string{"AP001", "PT002", "PT005", "PT006", "SS003"})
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
	case "WM-SSC-01":
		d = d.Where("com_cd_grp_id IN (?)", []string{"PM003", "PM004", "PM008"}) //
	case "WM-SSC-02":
		d = d.Where("com_cd_grp_id IN (?)", []string{"SE006", "SE007"}) //
	case "WM-PINT-01":
		d = d.Where("com_cd_grp_id IN (?)", []string{"PM004", "PM008"}) //
	case "WM-PINT-02":
		d = d.Where("com_cd_grp_id IN (?)", []string{"SE006", "SE007"}) //
	case "WM-SALE-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"SA001", "SA002", "SA004"}) //
	case "WM-SALE-01-T2":
		d = d.Where("com_cd_grp_id IN (?)", []string{"PM010", "PM011", "SA005", "SA008", "PM011", "SA006", "SA007", "PM007"}) //
	case "WM-SALE-01-T4":
		d = d.Where("com_cd_grp_id IN (?)", []string{"PM010", "PM011", "PM004", "SA009"}) //
	case "WM-SYS-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"MG005", "MG001"}) //
	case "WM-SYS-02":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CM014"}) //
	case "WM-SYS-03":
		d = d.Where("com_cd_grp_id IN (?)", []string{"BC001", "BC002", "WL005"}) //
	case "WM-SYS-04":
		d = d.Where("com_cd_grp_id IN (?)", []string{"MG003"}) //
	case "WM-SYS-05":
		d = d.Where("com_cd_grp_id IN (?)", []string{"MG002"}) //
	case "WM-SYS-07":
		d = d.Where("com_cd_grp_id IN (?)", []string{"BC001", "BC002", "WL005"}) //
	case "WM-SYS-10":
		d = d.Where("com_cd_grp_id IN (?)", []string{"AP001", "AP002", "AP003", "AP005", "CM001", "CM002"}) //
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

// CartSrchInqReqInfo : 카르텔 검색 조회 요청 정보
// @Summary :
// @Description :
func CartSrchInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartSrchInq *bmlmafiamngcommon.CartSrchInq) (bool, string, string, bmlmafiamngcommon.CartSrchInqReply) {
	var ret bmlmafiamngcommon.CartSrchInqReply

	// 카르텔 정보 쿼리
	dbCartInfo := db.Select("c.cart_no, c.cart_nm, mi.nick")
	dbCartInfo = dbCartInfo.Table("cart c")
	dbCartInfo = dbCartInfo.Joins("LEFT OUTER JOIN cart_open_req cor ON cor.cart_open_req_reg_id = c.cart_open_req_reg_id")
	dbCartInfo = dbCartInfo.Joins("LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = cor.mmb_reg_id")

	// 카르텔명 확인
	if strings.Compare(pCartSrchInq.CartNm, "") != 0 {
		dbCartInfo = dbCartInfo.Where("c.cart_nm LIKE ?", "%"+pCartSrchInq.CartNm+"%")
	}

	// 닉네임 확인
	if strings.Compare(pCartSrchInq.Nick, "") != 0 {
		dbCartInfo = dbCartInfo.Where("mi.nick LIKE ?", "%"+pCartSrchInq.Nick+"%")
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbCartInfo, pCartSrchInq.PageNo, pCartSrchInq.Pagerecnum, &ret.CartList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartSrchInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlmafiamngcommon.CartSrchInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.CartList == nil {
		ret.CartList = make([]bmlmafiamngcommon.CartSrchList, 0)
	}

	return true, "", "", ret
}

// GetMmbInfo : 회원 정보 조회
// @Summary :
// @Description :
func GetMmbInfo(db *gorm.DB, pTokenMmbRegID string, pMmbNo string) (bool, string, string, bmlmafiamem.MmbInfo) {
	var (
		mmbInfo bmlmafiamem.MmbInfo
	)

	if len(pTokenMmbRegID) > 0 && len(pMmbNo) > 0 {
		dMmbInfo := db.Select(`
					mi.mmb_reg_id,
					mi.mmb_st_cd,
					cc1.com_cd_nm as mmb_st_nm,
					mi.mmb_no,
					mi.nick,
					mi.st_msg,
					mi.korn_nm,
					mi.eng_nm,
					mi.birthdt,
					mi.gndr_cd,
					cc2.com_cd_nm as gndr_nm,
					mi.eml,
					mi.cphone_cnty_no,
					mi.cphone_no,
					mi.pin_no,
					mi.mmb_grd_cd,
					cc3.com_cd_nm as mmb_grd_nm,
					mi.prof_nft_crd_reg_id,
					mi.act_info_rlse_yn,
					mi.ntrydt,
					mi.wtddt,
					mi.inactdt,
					mi.gogl_otimp_ky,
					mi.chg_gogl_otimp_ky,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn
				`)
		dMmbInfo = dMmbInfo.Table(`(SELECT
					mmb_reg_id,
					mmb_st_cd,
					mmb_no,
					nick,
					st_msg,
					korn_nm,
					eng_nm,
					birthdt,
					gndr_cd,
					eml,
					cphone_cnty_no,
					cphone_no,
					pin_no,
					mmb_grd_cd,
					prof_nft_crd_reg_id,
					act_info_rlse_yn,
					ntrydt,
					wtddt,
					inactdt,
					gogl_otimp_ky,
					chg_gogl_otimp_ky,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn
		FROM mmb_info
		WHERE mmb_reg_id = ?) mi`, pTokenMmbRegID)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")
		dMmbInfo = dMmbInfo.Where("mi.mmb_no = ?", pMmbNo)

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bmlmafiamem.MmbInfo{MmbNo: pMmbNo}, bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
		}
	} else if len(pTokenMmbRegID) > 0 && len(pMmbNo) == 0 {
		dMmbInfo := db.Select(`
					mi.mmb_reg_id,
					mi.mmb_st_cd,
					cc1.com_cd_nm as mmb_st_nm,
					mi.mmb_no,
					mi.nick,
					mi.st_msg,
					mi.korn_nm,
					mi.eng_nm,
					mi.birthdt,
					mi.gndr_cd,
					cc2.com_cd_nm as gndr_nm,
					mi.eml,
					mi.cphone_cnty_no,
					mi.cphone_no,
					mi.pin_no,
					mi.mmb_grd_cd,
					cc3.com_cd_nm as mmb_grd_nm,
					mi.prof_nft_crd_reg_id,
					mi.act_info_rlse_yn,
					mi.ntrydt,
					mi.wtddt,
					mi.inactdt,
					mi.gogl_otimp_ky,
					mi.chg_gogl_otimp_ky,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn
				`)
		dMmbInfo = dMmbInfo.Table(`(SELECT
					mmb_reg_id,
					mmb_st_cd,
					mmb_no,
					nick,
					st_msg,
					korn_nm,
					eng_nm,
					birthdt,
					gndr_cd,
					eml,
					cphone_cnty_no,
					cphone_no,
					pin_no,
					mmb_grd_cd,
					prof_nft_crd_reg_id,
					act_info_rlse_yn,
					ntrydt,
					wtddt,
					inactdt,
					gogl_otimp_ky,
					chg_gogl_otimp_ky,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn
		FROM mmb_info
		WHERE mmb_reg_id = ?) mi`, pTokenMmbRegID)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bmlmafiamem.MmbInfo{MmbNo: pMmbNo}, bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
		}
	} else if len(pTokenMmbRegID) == 0 && len(pMmbNo) > 0 {
		dMmbInfo := db.Select(`
					mi.mmb_reg_id,
					mi.mmb_st_cd,
					cc1.com_cd_nm as mmb_st_nm,
					mi.mmb_no,
					mi.nick,
					mi.st_msg,
					mi.korn_nm,
					mi.eng_nm,
					mi.birthdt,
					mi.gndr_cd,
					cc2.com_cd_nm as gndr_nm,
					mi.eml,
					mi.cphone_cnty_no,
					mi.cphone_no,
					mi.pin_no,
					mi.mmb_grd_cd,
					cc3.com_cd_nm as mmb_grd_nm,
					mi.prof_nft_crd_reg_id,
					mi.act_info_rlse_yn,
					mi.ntrydt,
					mi.wtddt,
					mi.inactdt,
					mi.gogl_otimp_ky,
					mi.chg_gogl_otimp_ky,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn
				`)
		dMmbInfo = dMmbInfo.Table(`(SELECT
					mmb_reg_id,
					mmb_st_cd,
					mmb_no,
					nick,
					st_msg,
					korn_nm,
					eng_nm,
					birthdt,
					gndr_cd,
					eml,
					cphone_cnty_no,
					cphone_no,
					pin_no,
					mmb_grd_cd,
					prof_nft_crd_reg_id,
					act_info_rlse_yn,
					ntrydt,
					wtddt,
					inactdt,
					gogl_otimp_ky,
					chg_gogl_otimp_ky,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn
		FROM mmb_info
		WHERE mmb_no = ?) mi`, pMmbNo)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bmlmafiamem.MmbInfo{MmbNo: pMmbNo}, bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
		}
	}

	return true, "", "", mmbInfo
}

// GetPGAcsTkn : PG 액세스토큰 획득
// @Summary : PG 로그인 후 액세스 토큰을 반환함
// @Description :
func GetPGAcsTkn(pAdminInfo bmlmafiamnglgn.AdmnInfo) (string, error) {
	// aws secrets manager에서 저장된 key-value쌍 데이터들을 가져옴
	var secrets utility.Secrets
	smClient, err := awssdk.NewSecretsManagerClient()
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "GetPGAcsTkn->NewSecretsManagerClient")
		return "", err
	}

	value, err := smClient.GetSecretValue(bmlcommon.GetConfig().PgSecretName)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "GetPGAcsTkn->GetSecretValue")
		return "", err
	}

	if err := json.Unmarshal([]byte(value), &secrets); err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "GetPGAcsTkn->Unmarshal", "src: ", value)
		return "", err
	}

	// pg사의 계정정보로 로그인 후 토큰발급
	err, loginRes := utility.Login(secrets)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "GetPGAcsTkn-->Login", "secrets: ", fmt.Sprintf("%#v", secrets))
		return "", err
	}

	if loginRes.Status != http.StatusOK {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "GetPGAcsTkn-->Login response err", fmt.Sprintf("%#v", loginRes))
		return "", err
	}
	return loginRes.Content.AccessToken, nil
}

// 망취소
func VoidTransaction(token string, pAdminInfo bmlmafiamnglgn.AdmnInfo, withVatPrice decimal.Decimal, payRes utility.BillKeycommonRes) (bool, utility.PayCancelRes) {
	var (
		err          error
		payCancelRes utility.PayCancelRes
	)

	for i := 0; i < 3; i++ {
		if i > 0 {
			time.Sleep(10 * time.Second)
		}

		payCancelInfo := utility.PayCancelReq{
			CancelAmount: withVatPrice.String(),
			CancelType:   "0",
			RequestID:    *payRes.Content.ID,
			TranSeq:      *payRes.Content.Transeq,
		}
		err, payCancelRes = utility.PayCancel(token, payCancelInfo)
		if err != nil {
			utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "VoidTransaction-->망 취소 ", i+1, "회차 실패")
			continue
		}

		if !utility.ResValidator(&payCancelRes).ResValid() {
			utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "VoidTransaction-->망 취소 ", i+1, "회차 실패")
		} else {
			utility.PrintLog(pAdminInfo, bcncommon.SystemLogInfo, "VoidTransaction-->망 취소 ", i+1, "회차 성공")
			return true, payCancelRes
		}
	}

	// 결제취소 3회 시도가 모두 실패했을 때 teams로 알람
	utility.PrintLog(pAdminInfo, bcncommon.SystemLogHookMSTeams, "VoidTransaction-->망 취소 ", "최종 실패")
	return false, payCancelRes
}
