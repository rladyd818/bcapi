package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiasale "bcapi/com/bizconst/mafia/sale"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiasale "bcapi/com/bizmodels/mafia/sale"
	"bcapi/lib/utility"
	"strings"

	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// NonPrgrNftSaleInq : 미진행NFT판매조회
// @Summary : 카르텔 NFT 판매 정보 중 가격정보를 제외한 기본 정보를 반환
// @Description :
func NonPrgrNftSaleInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiasale.NonPrgrNftSaleInqReq) (bool, string, string, bmlmafiasale.NonPrgrNftSaleInqReply) {
	var reply bmlmafiasale.NonPrgrNftSaleInqReply

	cartNftSaleComInfo, err := getCartNftSaleComInfo(db, pMmbInfo.CntnDvCd, pRequest.CartNftSaleNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NonPrgrNftSaleInq->getCartNftSaleComInfo", err.Error())
		return false, bcnmafiacommon.E002300001, bcnmafiacommon.E002300001Msg, reply
	}

	// '판매중' 카르텔 NFT 판매인 경우 다른 API를 호출해야하므로 재시도 안내
	if strings.Compare(cartNftSaleComInfo.SaleStCd, bcnmafiasale.SaleStCdInProgress) == 0 {
		errCtx := errors.Errorf("CartNftSaleNo: %s, SaleStNm: %s", pRequest.CartNftSaleNo, cartNftSaleComInfo.SaleStNm)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NonPrgrNftSaleInq", errors.Wrap(errCtx, "해당 판매코드상태 미지원 API"))
		return false, bcnmafiacommon.E002300002, bcnmafiacommon.E002300002Msg, reply
	}

	// '삭제' 카르텔 NFT 판매인 경우 오류 반환
	if strings.Compare(cartNftSaleComInfo.SaleStCd, bcnmafiasale.SaleStCdDel) == 0 {
		errCtx := errors.Errorf("CartNftSaleNo: %s, SaleStNm: %s", pRequest.CartNftSaleNo, cartNftSaleComInfo.SaleStNm)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NonPrgrNftSaleInq", errors.Wrap(errCtx, "해당 판매코드상태 미지원 API"))
		return false, bcnmafiacommon.E002300001, bcnmafiacommon.E002300001Msg, reply
	}

	//
	if err := utility.RecastStruct(cartNftSaleComInfo, &reply); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NonPrgrNftSaleInq->RecastStruct", err.Error())
		return false, bcnmafiacommon.E002300001, bcnmafiacommon.E002300001Msg, reply
	}

	return true, "", "", reply
}

// getCartNftSaleComInfo
// @Summary : 카르텔 NFT 판매 정보 중 가격정보를 제외한 기본 정보를 반환
// @Description :
func getCartNftSaleComInfo(db *gorm.DB, pCntnDvCd string, pCartNftSaleNo string) (bmlmafiasale.CartNftSaleComInfo, error) {
	var cartNftSaleComInfo bmlmafiasale.CartNftSaleComInfo

	dbCartNftSaleBasicInfo := db.Select(`
		cnsi.sale_st_cd AS SaleStCd,
		cci.com_cd_nm AS SaleStNm,
		cnsi.sale_nm AS NftSaleNm,
		DATE_FORMAT(cnsi.sale_strdt, '%Y.%m.%d %T') AS SaleStrdt,
		DATE_FORMAT(cnsi.sale_enddt, '%Y.%m.%d %T') AS SaleEnddt,
		c.cart_no AS CartNo,
		c.cart_nm AS CartNm,
		cnsi.sale_qnt AS SaleQnt,
		cnsi.sale_cplt_qnt AS SaleCpltQnt,
		cnsi.sale_gud AS SaleGud`)
	dbCartNftSaleBasicInfo = dbCartNftSaleBasicInfo.Table("cart_nft_sale_info cnsi")
	dbCartNftSaleBasicInfo = dbCartNftSaleBasicInfo.Joins("JOIN cart c ON c.cart_reg_id = cnsi.cart_reg_id")
	dbCartNftSaleBasicInfo = dbCartNftSaleBasicInfo.Joins("JOIN com_cd_info cci ON cci.com_cd = cnsi.sale_st_cd AND cci.use_yn = 'Y'")
	dbCartNftSaleBasicInfo = dbCartNftSaleBasicInfo.Where("cnsi.cart_nft_sale_no = ?", pCartNftSaleNo)
	if err := dbCartNftSaleBasicInfo.Find(&cartNftSaleComInfo).Error; err != nil {
		return cartNftSaleComInfo, errors.Wrap(err, "CartNftSaleComInfo 조회 오류")
	}

	if dbCartNftSaleBasicInfo.RowsAffected != 1 {
		errCtx := errors.Errorf("dbCartNftSaleComInfo.RowsAffected: %d", dbCartNftSaleBasicInfo.RowsAffected)
		return cartNftSaleComInfo, errors.Wrap(errCtx, "CartNftSaleComInfo 조회 오류")
	}

	// 접속구분코드에 따른 판매이미지 조회 대상 설정
	var cartNftXpsPsnCds []string
	switch pCntnDvCd {
	case bcnmafiamem.CntnDvApp:
		cartNftXpsPsnCds = append(cartNftXpsPsnCds, bcnmafiasale.CartNftXpsPsnCdLaunchPadMbleItrd1, bcnmafiasale.CartNftXpsPsnCdLaunchPadMbleItrd2) // 모바일용
	case bcnmafiamem.CntnDvWeb:
		cartNftXpsPsnCds = append(cartNftXpsPsnCds, bcnmafiasale.CartNftXpsPsnCdLaunchPadPcItrd1, bcnmafiasale.CartNftXpsPsnCdLaunchPadPcItrd2) // PC용
	case bcnmafiamem.CntnDvMblWeb:
		cartNftXpsPsnCds = append(cartNftXpsPsnCds, bcnmafiasale.CartNftXpsPsnCdLaunchPadMbleItrd1, bcnmafiasale.CartNftXpsPsnCdLaunchPadMbleItrd2) // 모바일용
	default:
		return bmlmafiasale.CartNftSaleComInfo{}, errors.Errorf("올바르지 않은 접속구분코드: %s", pCntnDvCd)
	}

	dbCartNftSaleImg := db.Select(`
		cnsimg.cart_nft_sale_img_no AS CartNftSaleImgNo,
		cnsimg.cart_nft_xps_psn_cd AS XpsPsnCd,
		cnsimg.file_logic_path AS SaleImgFilePath`)
	dbCartNftSaleImg = dbCartNftSaleImg.Table("cart_nft_sale_img cnsimg")
	dbCartNftSaleImg = dbCartNftSaleImg.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnsimg.cart_nft_sale_reg_id")
	dbCartNftSaleImg = dbCartNftSaleImg.Where("cnsi.cart_nft_sale_no = ? AND cnsimg.cart_nft_xps_psn_cd IN (?)", pCartNftSaleNo, cartNftXpsPsnCds)
	if err := dbCartNftSaleImg.Find(&cartNftSaleComInfo.CartNftSaleImgList).Error; err != nil {
		return cartNftSaleComInfo, errors.Wrap(err, "CartNftSaleComInfo.CartNftSaleImgList 조회 오류")
	}

	return cartNftSaleComInfo, nil
}

// CartNftSaleListInqReqInfo : 카르텔 NFT 판매 목록 조회
// @Summary : 카르텔 NFT 판매 목록을 반환한다.
// @Description :
func CartNftSaleListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNftSaleListInq *bmlmafiasale.CartNftSaleListInq) (bool, string, string, bmlmafiasale.CartNftSaleListInqReplay) {
	var ret bmlmafiasale.CartNftSaleListInqReplay

	dbSaleInfo := db.Select(`
		c.cart_no,
		c.cart_nm,
		cnsi.cart_nft_sale_no,
		cnsi.sale_nm,
		cnspi.sale_price,
		DATE_FORMAT(cnsi.sale_strdt, '%m/%d') as sale_strdt,
		DATE_FORMAT(cnsi.sale_enddt, '%m/%d') as sale_enddt,
		cnsi.sale_st_cd,
		cc1.com_cd_nm as sale_st_nm
	`)
	dbSaleInfo = dbSaleInfo.Table("cart_nft_sale_info cnsi")
	dbSaleInfo = dbSaleInfo.Joins("JOIN cart c ON c.cart_reg_id = cnsi.cart_reg_id")
	dbSaleInfo = dbSaleInfo.Joins("JOIN cart_nft_sale_price_info cnspi ON cnspi.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbSaleInfo = dbSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA002' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsi.sale_st_cd")
	dbSaleInfo = dbSaleInfo.Where("cnspi.pmt_metd_cd = 'PM01000003'")
	dbSaleInfo = dbSaleInfo.Scan(&ret.CartNftSaleList)
	if err := dbSaleInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftSaleListInqReqInfo->dbSaleInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300003, err.Error())
		return false, bcnmafiacommon.E002300003, bcnmafiacommon.E002300003Msg, bmlmafiasale.CartNftSaleListInqReplay{}
	}

	// null반환 방지 코드
	if ret.CartNftSaleList == nil {
		ret.CartNftSaleList = make([]bmlmafiasale.CartNftSale, 0)
	}

	return true, "", "", ret
}
