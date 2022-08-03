package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strings"
	"time"
)

func init() {
}

// 보스/언더보스 코드 + (언더보스임명상태)
func cartAuthInfo(db *gorm.DB, CartNo, MmbRegId string) (bmlmafiacart.MmbCartAuthInfo, error) {

	var (
		mmbCartAuthInfo bmlmafiacart.MmbCartAuthInfo
	)

	// 권한 체크
	// 로그인 회원이 보스 또는 언더보스이며 언더보스 관리여부가 Y이고 임명 상태일 경우 변경 가능
	d2 := db.Select(`
		ct.cart_reg_id,
		mnc.cart_mmb_grd_cd,
		mnc.undbos_appott_st_cd,
		cai.all_auth_yn,
		cai.undbos_mgnt_yn,
		cai.mmb_mgnt_yn,
		cai.noti_mttr_reg_yn,
		cai.brd_cre_yn
	`)
	d2 = d2.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", MmbRegId)
	d2 = d2.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_ntry_st_cd = 'CA00300004'")
	d2 = d2.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", CartNo)
	d2 = d2.Joins("inner join cart_auth_info cai on cai.mmb_reg_id = mi.mmb_reg_id and cai.cart_reg_id = mnc.cart_reg_id ")
	if err := d2.Find(&mmbCartAuthInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CartUndbosReg-->undbosTgtrList", err.Error())
		return bmlmafiacart.MmbCartAuthInfo{}, nil
	}

	return mmbCartAuthInfo, nil
}

// ApvWatgMmbListInq : 승인대기회원목록조회
// @Summary : MAF_091
// @Description :카르텔 가입승인 대기회원 목록
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pApvWatgMmbListReq *bmlmafiacart.ApvWatgMmbListReq
// @Return bool, string, string, bmlmafiacart.ApvWatgMmbListReply
func ApvWatgMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pApvWatgMmbListReq *bmlmafiacart.ApvWatgMmbListReq) (bool, string, string, bmlmafiacart.ApvWatgMmbListReply) {
	var (
		apvWatgMmbListReply bmlmafiacart.ApvWatgMmbListReply // 승인대기회원목록 회신
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pApvWatgMmbListReq.CartNo, pMmbInfo.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 승인대기회원목록조회
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.ntry_reqdt ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mmb_reg_id, mmb_no, nick, prof_nft_crd_reg_id").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, cci.com_cd_nm")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as mi", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = 'CM00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND mi.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+pApvWatgMmbListReq.Srchw+"%")
		dbApvWatgMmbList = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList)
		// 에러
		if err := dbApvWatgMmbList.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbListInq-->ReadyForReturn", dbApvWatgMmbList.Error.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbListInq-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiacart.ApvWatgCartMmbList, 0)
		}

		apvWatgMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		apvWatgMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		apvWatgMmbListReply.PageInfo.Page = pageInfo.Page
		apvWatgMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		apvWatgMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", apvWatgMmbListReply

	} else {

		return false, "", "권한이 없습니다.", apvWatgMmbListReply
	}
}

// CartMmbListInq : 카르텔회원목록조회
// @Summary : MAF-091-7
// @Description : 카르텔활동회원 목록
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiacart.CartMmbListReq
// @Return bool, string, string, bmlmafiacart.CartMmbListReply
func CartMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiacart.CartMmbListReq) (bool, string, string, bmlmafiacart.CartMmbListReply) {

	var (
		cartMmbListReply bmlmafiacart.CartMmbListReply // 카르텔회원목록회신
	)

	resp, err := cartAuthInfo(db, pCartMmbListReq.CartNo, pMmbInfo.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiacart.CartMmbListReply{}
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원목록조회
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.cart_mmb_grd_cd ASC, ntry_aprdt DESC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mmb_reg_id, mmb_no, nick, prof_nft_crd_reg_id").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path,  mi.nick, mnc.cart_mmb_grd_cd, cci.com_cd_nm")
		dbCartMmbList = dbCartMmbList.Table("(?) as mi", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = 'CM00300001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND mi.nick LIKE ?", pCartMmbListReq.CartNo, "%"+pCartMmbListReq.Srchw+"%")
		dbCartMmbList = dbCartMmbList.Scan(&cartMmbListReply.CartActMmbList)
		if dbCartMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", dbCartMmbList.Error.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartActMmbList == nil {
			cartMmbListReply.CartActMmbList = make([]bmlmafiacart.CartActMmbList, 0)
		}

		cartMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartMmbListReply.PageInfo.Page = pageInfo.Page
		cartMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartMmbListReply

	} else {

		return false, "", "권한이 없습니다.", cartMmbListReply
	}
}

// CartMmbApv : 카르텔회원승인
// @Summary : MAF_091
// @Description : 가입대기중인 회원을 가입승인
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvInfoReq *bmlmafiacart.MmbApvInfoReq
// @Return bool, string, string
func CartMmbApv(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvInfoReq *bmlmafiacart.MmbApvInfoReq) (bool, string, string) {

	var (
		MmbGrdCd string
	)

	// 현재 회원등급코드
	dbMmbGrdCd := db.Select("mmb_grd_cd").Table("mmb_info").Where("mmb_no = ?", pMmbApvInfoReq.ApvMmbNo).Find(&MmbGrdCd)
	if dbMmbGrdCd.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbMmbGrdCd-->Select", dbMmbGrdCd.Error.Error())
		return false, "", ""
	}

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pMmbApvInfoReq.CartNo, pMmbInfo.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원승인
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {
		//회원 승인
		dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = NOW(),
		mnc.cart_mmb_grd_cd = ?
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, MmbGrdCd, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo)

		if dbMmbApv.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
			return false, "", ""
		}
		// 해당 카르텔 인원 +1
		dbCartMmbCnt := db.Exec(`
		UPDATE cart c
		SET
		c.cur_mmb_cnt = c.cur_mmb_cnt + 1
		WHERE c.cart_no = ?
		`, pMmbApvInfoReq.CartNo)

		if dbCartMmbCnt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbCnt-->Exec", dbCartMmbCnt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다."
	}
}

// CartMmbApvDel : 카르텔회원승인삭제
// @Summary : MAF_091
// @Description : 가입승인대기회원을 목록에서 삭제
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvDelInfoReq *bmlmafiacart.MmbApvDelInfoReq
// @Return bool, string, string
func CartMmbApvDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvDelInfoReq *bmlmafiacart.MmbApvDelInfoReq) (bool, string, string) {

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pMmbApvDelInfoReq.CartNo, pMmbInfo.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원승인
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		subQuery1 := db.Select("mi.mmb_reg_id").Table("mmb_info mi").Where("mmb_no = ?", pMmbApvDelInfoReq.ApvMmbNo)
		subQuery2 := db.Select("c.cart_reg_id").Table("cart c").Where("c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
		dbMmbApvDel := db.Where("mmb_reg_id = (?) AND cart_reg_id = (?) AND cart_ntry_st_cd = 'CA00300001'", subQuery1, subQuery2).Delete(dbmlmafiacart.MmbNtryCart{})

		//에러
		if dbMmbApvDel.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApvDel-->Delete", dbMmbApvDel.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다."
	}
}

// CartMmbStop : 카르텔회원정지
// @Summary : MAF_091-7, 092
// @Description : 활동하는 회원중 선택한 회원 정지(정지기간 7,15,30 일)
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbStopInfoReq *bmlmafiacart.MmbStopInfoReq
// @Return bool, string, string
func CartMmbStop(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbStopInfoReq *bmlmafiacart.MmbStopInfoReq) (bool, string, string) {

	var (
		endDt  time.Time
		dayNum int = 0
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
		return false, "", ""
	}

	// 정지 만료일
	srvrTime, _ := utility.GetSrvrTime(db)
	endDt = srvrTime.AddDate(0, 0, dayNum)

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pMmbStopInfoReq.CartNo, pMmbInfo.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원정지
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		dbMmbStop := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300005',
		mnc.stop_strdt = ?,
		mnc.stop_enddt = ?
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, srvrTime, endDt, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo)

		if dbMmbStop.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbStop-->Exec", dbMmbStop.Error.Error())
			return false, "", ""
		}
		return true, "", ""

	} else {

		return false, "", ""
	}
}

// CartMmbCmplsWtddt : 카르텔회원강제탈퇴
// @Summary : MAF_091-7, 092-1
// @Description : 활동하는 회원중 선택한 회원 강제탈퇴
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbCmplsWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbCmplsWtddtInfoReq *bmlmafiacart.MmbCmplsWtddtInfoReq) (bool, string, string) {

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pMmbCmplsWtddtInfoReq.CartNo, pMmbInfo.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원강제탈퇴
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300007'
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, pMmbCmplsWtddtInfoReq.WtddtMmbNo, pMmbCmplsWtddtInfoReq.CartNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbCmplsWtddt-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}
		// 강제탈퇴시 해당 카르텔 인원 -1
		dbCartMmbCnt := db.Exec(`
		UPDATE cart c
		SET
		c.cur_mmb_cnt = cur_mmb_cnt - 1
		WHERE c.cart_no = ?
		`, pMmbCmplsWtddtInfoReq.CartNo)

		if dbCartMmbCnt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbCnt-->Exec", dbCartMmbCnt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 업습니다."
	}
}

// CartStopMmbListInq : 카르텔정지회원목록조회
// @Summary : MAF_094
// @Description : 해당 카르텔의 정지회원목록 - 남은 정지기간
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartStopMmbListReq *bmlmafiacart.CartStopMmbListReq
// @Return bool, string, string, bmlmafiacart.CartStopMmbListReply
func CartStopMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartStopMmbListReq *bmlmafiacart.CartStopMmbListReq) (bool, string, string, bmlmafiacart.CartStopMmbListReply) {
	var cartStopMmbListReply bmlmafiacart.CartStopMmbListReply

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pCartStopMmbListReq.CartNo, pMmbInfo.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", "", cartStopMmbListReply
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 정지회원목록조회
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		offset := (pCartStopMmbListReq.PageNo - 1) * pCartStopMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartStopMmbListReq.PageNo, PageSize: pCartStopMmbListReq.Pagerecnum, Sort: "d_day ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'").Where("c.cart_no = ?", pCartStopMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbStopMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbStopMmbList = dbStopMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm, DATEDIFF(mnc.stop_enddt, NOW()) AS d_day")
		dbStopMmbList = dbStopMmbList.Table("(?) as cc1", subQuery)
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartStopMmbListReq.CartNo, "%"+pCartStopMmbListReq.Srchw+"%")
		dbStopMmbList = dbStopMmbList.Scan(&cartStopMmbListReply.CartStopMmbList)
		if dbStopMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartStopMmbListInq-->ReadyForReturn", dbStopMmbList.Error.Error())
			return false, "", "", bmlmafiacart.CartStopMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartStopMmbListInq-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartStopMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartStopMmbListReply.CartStopMmbList == nil {
			cartStopMmbListReply.CartStopMmbList = make([]bmlmafiacart.CartStopMmbList, 0)
		}

		cartStopMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartStopMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartStopMmbListReply.PageInfo.Page = pageInfo.Page
		cartStopMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartStopMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartStopMmbListReply

	} else {

		return false, "", "권한이 없습니다.", cartStopMmbListReply

	}

}

// CartStopMmbRls : 카르텔정지회원해제
// @Summary : MAF_094, MAF_095
// @Description : 아직 정지기간이 남아있는 회원을 현시간부로 정지해제, 활동회원으로 변경
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbStopRlsReq *bmlmafiacart.CartMmbStopRlsReq
// @Return bool, string, string
func CartStopMmbRls(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbStopRlsReq *bmlmafiacart.CartMmbStopRlsReq) (bool, string, string) {

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pCartMmbStopRlsReq.CartNo, pMmbInfo.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원정지해제
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.stop_reledt = NOW()
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, pCartMmbStopRlsReq.RlsMmbNo, pCartMmbStopRlsReq.CartNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "StopMmbRls-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}

// CartWtddt : 카르텔탈퇴
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartWtddtInfoReq *bmlmafiacart.CartWtddtInfoReq) (bool, string, string) {

	dbCartWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300006',
		mnc.wtddt = NOW()
		WHERE mnc.mmb_reg_id = ? AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?) AND mnc.cart_ntry_st_cd = 'CA00300004'
		`, pMmbInfo.MmbRegId, pCartWtddtInfoReq.CartNo)

	if dbCartWtddt.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CartWtddt-->Exec", dbCartWtddt.Error.Error())
		return false, "", "요청이 올바르지 않습니다"
	}

	dbCartMmbCnt := db.Exec(`
		UPDATE cart c
		SET
		c.cur_mmb_cnt = cur_mmb_cnt - 1
		WHERE c.cart_no = ?
		`, pCartWtddtInfoReq.CartNo)

	if dbCartMmbCnt.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CartMmbCnt-->Exec", dbCartMmbCnt.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// CartClse : 카르텔폐쇄
// @Summary : MAF_083-1,
// @Description : 남은 회원이 1명일때만 폐쇄 가능(보스)
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartClseInfoReq *bmlmafiacart.CartClseInfoReq
// @Return bool, string, string
func CartClse(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartClseInfoReq *bmlmafiacart.CartClseInfoReq) (bool, string, string) {

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pCartClseInfoReq.CartNo, pMmbInfo.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스, 언더보스(언더보스 임명코드, 회원관리여부 Y)의 경우 회원강제탈퇴
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(resp.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(resp.MmbMgntYn, "Y") == 0 && strings.Compare(resp.UndbosAppottStCd, "CA00500001") == 0) {
		var mmbCount int64

		//db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?", pCartClseInfoReq.CartNo).Count(&mmbCount)
		db.Select("cur_mmb_cnt").Table("cart").Where("cart_no = ?", pCartClseInfoReq.CartNo).Find(&mmbCount)

		if mmbCount == 1 {
			dbCartClse := db.Exec(`
			UPDATE cart c
			SET c.cart_st_cd = 'CA00100004'
			WHERE c.cart_no = ? AND c.cart_st_cd = 'CA00100002'
		`, pCartClseInfoReq.CartNo)

			if dbCartClse.Error != nil {
				utility.PrintLog(bcncommon.SystemLogError, "CartClse-->Exec", dbCartClse.Error.Error())
				return false, "", ""
			}
			return true, "", ""

		} else if mmbCount > 1 {

			return false, "", "카르텔 내 멤버가 존재합니다"
		}
	}
	return false, "", "권한이 없습니다."
}

// CartChg : 카르텔수정
// @Summary : MAF_74(설정1, 설정2)
// @Description : 카르텔 수정(카르텔명, 카르텔설명, 가입승인여부, 카르텔관심사)
// @Param db *gorm.DB,
// @Return bool, string, string
func CartChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartChgInfoReq *bmlmafiacart.CartChgInfoReq) (bool, string, string) {

	// 알림여부
	ntryApvYn := strings.ToUpper(strings.TrimSpace(pCartChgInfoReq.NtryApvYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(ntryApvYn, "Y") != 0 && strings.Compare(ntryApvYn, "N") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "CartChg-->Update", "'ntryApvYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다."
	}

	// 로그인한 회원의 권한체크
	resp, err := cartAuthInfo(db, pCartChgInfoReq.CartNo, pMmbInfo.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	// 보스인 경우만 카르텔 수정
	if strings.Compare(resp.CartMmbGrdCd, "CA00400001") == 0 {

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
		dbCartChg = dbCartChg.Updates(map[string]interface{}{
			"cart_nm":       pCartChgInfoReq.CartNm,
			"cart_destn":    pCartChgInfoReq.CartDestn,
			"ntry_apv_yn":   pCartChgInfoReq.NtryApvYn,
			"cncrn_sphr_cd": pCartChgInfoReq.CncrnSphrCd,
			"moddt":         srvrTime,
			"modifr":        pMmbInfo.Nick,
		})
		// 에러
		if dbCartChg.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartChg-->Update", dbCartChg.Error.Error())
			return false, "", ""
		}

		// 카르텔 이미지 업데이트
		subQuery2 := db.Select("cart_reg_id").Table("cart").Where("cart_no = ?", pCartChgInfoReq.CartNo)
		dbCrtImgSett := tx.Table("cart_img").Where("cart_reg_id = (?)", subQuery2).Update("img_logic_path", pCartChgInfoReq.CartImgUrl)

		// 에러
		if dbCrtImgSett.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CrtImgSett-->Update", dbCrtImgSett.Error.Error())
			return false, "", ""
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}

// CartNtryApvCnfm : 카르텔가입승인확인
// @Summary : MAF_74(설정1)
// @Description : MAF_091 승인대기회원이 있을경우 승인여부가 off 되지않음
// @Param db *gorm.DB,
// @Return bool, string, string
func CartNtryApvCnfm(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNtryApvInfoReq *bmlmafiacart.CartNtryApvInfoReq) (bool, string, string, bmlmafiacart.CartNtryApvInfoReply) {
	var (
		cartNtryApvInfoReply bmlmafiacart.CartNtryApvInfoReply
		cntApvWatgMmb        int64
		ntryApvYn            string
	)

	// 요청으로 들어온 등록해제여부 값 체크
	if len(strings.TrimSpace(pCartNtryApvInfoReq.NtryApvYn)) == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "CartNtryApvCnfm-->Update", "'StkNotcYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다.", bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 가입대기인원 cnt - cntApvWatgMmb
	dbCntApvWatgMmb := db.Select("mnc.mmb_reg_id").Table("cart c").Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ? AND mnc.cart_ntry_st_cd = 'CA00300001'", pCartNtryApvInfoReq.CartNo).Count(&cntApvWatgMmb)

	if dbCntApvWatgMmb.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbCntApvWatgMmb-->Select", dbCntApvWatgMmb.Error.Error())
		return false, "", "", bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 카르텔 현재 가입승인여부 - ntryApvYn
	dbNtryApvYn := db.Select("ntry_apv_yn").Table("cart").Where("cart_no = ?", pCartNtryApvInfoReq.CartNo).Find(&ntryApvYn)

	if dbNtryApvYn.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbNtryApvYn-->Select", dbNtryApvYn.Error.Error())
		return false, "", "", bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 현재가입승인여부에 따른 결과
	switch ntryApvYn {
	case "Y":
		// 가입대기인원이 없을 때
		if cntApvWatgMmb == 0 {

			res := bmlmafiacart.CartNtryApvInfoReply{
				NtryApvChgYn:      pCartNtryApvInfoReq.NtryApvYn,
				NtryApvChgCnfmMsg: "",
			}

			return true, "", "", res

			// 가입대기인원이 있을 때
		} else if cntApvWatgMmb > 0 {
			if pCartNtryApvInfoReq.NtryApvYn == "Y" {

				res := bmlmafiacart.CartNtryApvInfoReply{
					NtryApvChgYn:      "Y",
					NtryApvChgCnfmMsg: "가입대기중인 회원이 없습니다",
				}

				return true, "", "", res

			} else if pCartNtryApvInfoReq.NtryApvYn == "N" {

				res := bmlmafiacart.CartNtryApvInfoReply{
					NtryApvChgYn:      "Y",
					NtryApvChgCnfmMsg: "가입대기중인 회원이 있습니다",
				}

				return true, "", "", res
			}
		}
	case "N":

		res := bmlmafiacart.CartNtryApvInfoReply{
			NtryApvChgYn:      pCartNtryApvInfoReq.NtryApvYn,
			NtryApvChgCnfmMsg: "",
		}

		return true, "", "", res

	}
	return true, "", "", cartNtryApvInfoReply
}

// CartSettpInfoInq : 카르텔설정정보조회
// @Summary : MAF_074
// @Description : 가입한 카르텔 별로 권한에 따른 설정 정보를 조회
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSettpInfoReq *bmlmafiacart.CartSettpInfoReq
// @Return bool, string, string, bmlmafiacart.CartSettpInfoReply
func CartSettpInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSettpInfoReq *bmlmafiacart.CartSettpInfoReq) (bool, string, string, bmlmafiacart.CartSettpInfoReply) {

	var (
		cartSettpInfoReply bmlmafiacart.CartSettpInfoReply
	)

	//// 카르텔 작성게시물 카운팅 서브쿼리
	//subQuery1 := db.Select("COUNT(cp.cart_post_reg_id)").Table("(SELECT cart_reg_id FROM cart WHERE cart_no = ?) as c", pCartSettpInfoReq.CartNo)
	//subQuery1 = subQuery1.Joins("INNER JOIN cart_brd cb ON c.cart_reg_id = cb.cart_reg_id")
	//subQuery1 = subQuery1.Joins("INNER JOIN cart_post cp ON cb.cart_brd_reg_id = cp.cart_brd_reg_id AND cp.mmb_reg_id = (?)", pMmbInfo.MmbRegId)
	//// 해당 멤버 기본정보 서브쿼리
	//subQuery2 := db.Select("mmb_reg_id, mmb_no, prof_nft_crd_reg_id, nick, st_msg, act_info_rlse_yn").Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)

	// 공통코드 카르텔 레벨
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
			cai.undbos_mgnt_yn,
			cai.brd_cre_yn,
			cai.mmb_mgnt_yn
		`)
	d1 = d1.Table("(?) as cci", subQuery)
	d1 = d1.Joins("INNER JOIN cart c ON c.cart_lvl_cd = cci.com_cd AND c.cart_no = ?", pCartSettpInfoReq.CartNo)
	d1 = d1.Joins("LEFT OUTER JOIN cart_img ci ON ci.cart_reg_id = c.cart_reg_id")
	d1 = d1.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND mnc.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	d1 = d1.Joins("INNER JOIN cart_auth_info cai ON cai.cart_reg_id = c.cart_reg_id AND cai.mmb_reg_id = mnc.mmb_reg_id")
	if err := d1.Find(&cartSettpInfoReply).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CartSettpInfoInq-->Select", err.Error())
		return false, "", "", bmlmafiacart.CartSettpInfoReply{}
	}

	utility.SprintfLog(bcncommon.SystemLogError, "CartSefMmbInfoInq-->cartSefMmbInfoReply.SefBasicInfo %+v", cartSettpInfoReply)
	return true, "", "", cartSettpInfoReply
}

// CartAllMmbSrch : 카르텔전체회원검색
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartAllMmbSrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartAllMmbSrchInfoReq *bmlmafiacart.CartAllMmbSrchInfoReq) (bool, string, string, bmlmafiacart.CartAllMmbSrchReply) {

	var (
		cartAllMmbSrchReply bmlmafiacart.CartAllMmbSrchReply
	)

	offset := (pCartAllMmbSrchInfoReq.PageNo - 1) * pCartAllMmbSrchInfoReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pCartAllMmbSrchInfoReq.PageNo, PageSize: pCartAllMmbSrchInfoReq.Pagerecnum}
	db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartAllMmbSrchInfoReq.CartNo).Count(&pageInfo.TotalRows)

	subQuery := db.Select("mmb_reg_id, mmb_no, nick, prof_nft_crd_reg_id").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
	dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
	dbCartMmbList = dbCartMmbList.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, cci.com_cd_nm")
	dbCartMmbList = dbCartMmbList.Table("(?) as mi", subQuery)
	dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
	dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = 'CM00300001'")
	dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
	dbCartMmbList = dbCartMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
	dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND mi.nick LIKE ? ORDER BY FIELD(mmb_no, ?) DESC, mnc.cart_mmb_grd_cd ASC, ntry_aprdt DESC", pCartAllMmbSrchInfoReq.CartNo, "%"+pCartAllMmbSrchInfoReq.Srchw+"%", pMmbInfo.MmbNo)
	dbCartMmbList = dbCartMmbList.Scan(&cartAllMmbSrchReply.CartMmbList)

	if dbCartMmbList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", dbCartMmbList.Error.Error())
		return false, "", "", bmlmafiacart.CartAllMmbSrchReply{}
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiacart.CartAllMmbSrchReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if cartAllMmbSrchReply.CartMmbList == nil {
		cartAllMmbSrchReply.CartMmbList = make([]bmlmafiacart.CartMmbList, 0)
	}

	cartAllMmbSrchReply.PageInfo.BefPage = pageInfo.PrevPage
	cartAllMmbSrchReply.PageInfo.NextPage = pageInfo.NextPage
	cartAllMmbSrchReply.PageInfo.Page = pageInfo.Page
	cartAllMmbSrchReply.PageInfo.TotPageCnt = pageInfo.TotalPages
	cartAllMmbSrchReply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return true, "", "", cartAllMmbSrchReply
}
