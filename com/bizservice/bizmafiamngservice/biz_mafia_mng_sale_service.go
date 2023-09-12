package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngsale "bcapi/com/bizmodels/mafiamng/mngsale"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"strings"

	"gorm.io/gorm"
)

// SaleMgntListInqReqInfo : 판매 관리 목록 조회 요청 정보
// @Summary : 판매 관리 목록을 조회한다.
// @Description :
func SaleMgntListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleMgntListInq *bmlmafiamngsale.SaleMgntListInq) (bool, string, string, bmlmafiamngsale.SaleMgntListInqReply) {
	var ret bmlmafiamngsale.SaleMgntListInqReply

	dbCartNftSaleInfo := db.Select(`
		cnsi.cart_nft_sale_no,
		c.cart_no,
		c.cart_nm,
		cnsi.sale_nm,
		cnsi.sale_typ_cd,
		cc1.com_cd_nm as sale_typ_nm,
		cnsi.sale_st_cd,
		cc2.com_cd_nm as sale_st_nm,
		DATE_FORMAT(cnsi.sale_strdt, '%Y-%m-%d %H:%i') as sale_strdt,
		DATE_FORMAT(cnsi.sale_enddt, '%Y-%m-%d %H:%i') as sale_enddt,
		cnsi.sale_qnt,
		cnsi.sale_cplt_qnt,
		DATE_FORMAT(cnsi.regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(cnsi.moddt, '%Y-%m-%d') as moddt
	`)
	dbCartNftSaleInfo = dbCartNftSaleInfo.Table("cart_nft_sale_info cnsi")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN cart_nft_sale_nft_settp cnsns ON cnsns.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN cart_nft cn ON cn.cart_nft_reg_id = cnsns.cart_nft_reg_id")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN cart c ON c.cart_reg_id = cn.cart_reg_id")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA001' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsi.sale_typ_cd")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA002' AND use_yn = 'Y') cc2 ON cc2.com_cd = cnsi.sale_typ_cd")

	// 카르텔명 확인
	if strings.Compare(pSaleMgntListInq.CartNm, "") != 0 {
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("c.cart_nm LIKE ?", "%"+pSaleMgntListInq.CartNm+"%")
	}

	// 판매명 확인
	if strings.Compare(pSaleMgntListInq.SaleNm, "") != 0 {
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("cnsi.sale_nm LIKE ?", "%"+pSaleMgntListInq.SaleNm+"%")
	}

	// 판매유형코드 확인
	if strings.Compare(pSaleMgntListInq.SaleTypCd, "") != 0 {
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("cc1.com_cd = ?", pSaleMgntListInq.SaleTypCd)
	}

	// 판매상태코드 확인
	if strings.Compare(pSaleMgntListInq.SaleStCd, "") != 0 {
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("cc2.com_cd = ?", pSaleMgntListInq.SaleStCd)
	}

	// 할인판매여부 확인
	if strings.Compare(pSaleMgntListInq.DcSaleYn, "") != 0 {
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("cc2.com_cd = ?", pSaleMgntListInq.SaleStCd)
	}

	// 할인판매여부 확인
	if strings.Compare(pSaleMgntListInq.DcSaleYn, "") != 0 {
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("cc2.com_cd = ?", pSaleMgntListInq.SaleStCd)
	}

	// 판매시작일 ~ 판매종료일
	dbCartNftSaleInfo = dbCartNftSaleInfo.Where("cnsi.sale_strdt <= DATE(?) AND cnsi.sale_enddt >= DATE(?)", pSaleMgntListInq.SaleStrdt, pSaleMgntListInq.SaleEnddt)

	// 판매검색시작수량
	if pSaleMgntListInq.SaleSrchStrQnt > 0 && pSaleMgntListInq.SaleSrchEndQnt > 0 {
		// 시작 & 종료 수량이 둘 다 있는 경우
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("sale_qnt BETWEEN ? AND ?", pSaleMgntListInq.SaleSrchStrQnt, pSaleMgntListInq.SaleSrchEndQnt)
	} else if pSaleMgntListInq.SaleSrchStrQnt > 0 && pSaleMgntListInq.SaleSrchEndQnt == 0 {
		// 시작 수량만 있는 경우
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("sale_qnt >= ?", pSaleMgntListInq.SaleSrchStrQnt)
	} else if pSaleMgntListInq.SaleSrchStrQnt == 0 && pSaleMgntListInq.SaleSrchEndQnt > 0 {
		// 종료 수량만 있는 경우
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("sale_qnt <= ?", pSaleMgntListInq.SaleSrchEndQnt)
	}

	// 판매완료검색시작수량
	if pSaleMgntListInq.SaleCpltSrchStrQnt > 0 && pSaleMgntListInq.SaleCpltSrchEndQnt > 0 {
		// 시작 & 종료 수량이 둘 다 있는 경우
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("sale_qnt BETWEEN ? AND ?", pSaleMgntListInq.SaleCpltSrchStrQnt, pSaleMgntListInq.SaleCpltSrchEndQnt)
	} else if pSaleMgntListInq.SaleCpltSrchStrQnt > 0 && pSaleMgntListInq.SaleCpltSrchEndQnt == 0 {
		// 시작 수량만 있는 경우
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("sale_qnt >= ?", pSaleMgntListInq.SaleCpltSrchStrQnt)
	} else if pSaleMgntListInq.SaleCpltSrchStrQnt == 0 && pSaleMgntListInq.SaleCpltSrchEndQnt > 0 {
		// 종료 수량만 있는 경우
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("sale_qnt <= ?", pSaleMgntListInq.SaleCpltSrchEndQnt)
	}
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbCartNftSaleInfo, pSaleMgntListInq.PageNo, pSaleMgntListInq.Pagerecnum, &ret.SaleList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleMgntListInqReqInfo-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400001)
		return false, bcnmafiamngcommon.ME002400001, bcnmafiamngcommon.ME002400001Msg, bmlmafiamngsale.SaleMgntListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.SaleList == nil {
		ret.SaleList = make([]bmlmafiamngsale.Sale, 0)
	}

	return true, "", "", ret
}

// SaleDtlsInfoInqReqInfo : 판매 상세 정보 조회
// @Summary : 판매 상세 정보 조회한다.
// @Description :
func SaleDtlsInfoInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleDtlsInfoInq *bmlmafiamngsale.SaleDtlsInfoInq) (bool, string, string, bmlmafiamngsale.SaleDtlsInfoInqReply) {
	var ret bmlmafiamngsale.SaleDtlsInfoInqReply

	dbCartNftSaleInfo := db.Select(`
		c.cart_no,
		c.cart_nm,
		cnsi.sale_nm,
		cnsi.sale_typ_cd,
		cc1.com_cd_nm as sale_typ_nm,
		cnsi.sale_st_cd,
		cc2.com_cd_nm as sale_st_nm,
		DATE_FORMAT(cnsi.sale_strdt, '%Y-%m-%d %H:%i') as sale_strdt,
		DATE_FORMAT(cnsi.sale_enddt, '%Y-%m-%d %H:%i') as sale_enddt,
		cnsi.sale_gud,
		cnsi.dc_sale_yn,
		cnsi.sale_qnt,
		cnsi.sale_cplt_qnt
	`)
	dbCartNftSaleInfo = dbCartNftSaleInfo.Table("cart_nft_sale_info cnsi")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN cart_nft_sale_nft_settp cnsns ON cnsns.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN cart_nft cn ON cn.cart_nft_reg_id = cnsns.cart_nft_reg_id")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN cart c ON c.cart_reg_id = cn.cart_reg_id")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA001' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsi.sale_typ_cd")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA002' AND use_yn = 'Y') cc2 ON cc2.com_cd = cnsi.sale_typ_cd")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Where("cnsi.cart_nft_sale_no = ? AND c.cart_no = ?", pSaleDtlsInfoInq.CartNftSaleNo, pSaleDtlsInfoInq.CartNo)
	dbCartNftSaleInfo = dbCartNftSaleInfo.Take(&ret)
	if err := dbCartNftSaleInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleMgntListInqReqInfo-->dbCartNftSaleInfo.Take", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400002)
		return false, bcnmafiamngcommon.ME002400002, bcnmafiamngcommon.ME002400002Msg, bmlmafiamngsale.SaleDtlsInfoInqReply{}
	}

	return true, "", "", ret
}
