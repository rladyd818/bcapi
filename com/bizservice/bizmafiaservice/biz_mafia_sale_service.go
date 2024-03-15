package bizmafiaservice

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafianft "bcapi/com/bizconst/mafia/nft"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bcnmafiapmt "bcapi/com/bizconst/mafia/pmt"
	bcnmafiasale "bcapi/com/bizconst/mafia/sale"
	bcnmafiassc "bcapi/com/bizconst/mafia/ssc"
	bcnmafiawlt "bcapi/com/bizconst/mafia/wlt"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiasale "bcapi/com/bizmodels/mafia/sale"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	dbmlmafiapmt "bcapi/database/dbmodels/mafia/pmt"
	dbmlmafiasale "bcapi/database/dbmodels/mafia/sale"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/awssdk"
	"bcapi/lib/utility"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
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
	var imgResolCds []string
	switch pCntnDvCd {
	case bcnmafiamem.CntnDvApp:
		imgResolCds = append(imgResolCds, bcnmafiacart.ImgSize335) // 모바일용
	case bcnmafiamem.CntnDvWeb:
		imgResolCds = append(imgResolCds, bcnmafiacart.ImgSize270, bcnmafiacart.ImgSize552) // PC용
	case bcnmafiamem.CntnDvMblWeb:
		imgResolCds = append(imgResolCds, bcnmafiacart.ImgSize335) // 모바일용
	default:
		return bmlmafiasale.CartNftSaleComInfo{}, errors.Errorf("올바르지 않은 접속구분코드: %s", pCntnDvCd)
	}

	dbCartNftSaleImg := db.Select(`
		cnsimg.cart_nft_xps_psn_cd AS XpsPsnCd,
		cnsimg.img_resol_cd`)
	dbCartNftSaleImg = dbCartNftSaleImg.Table("cart_nft_sale_img cnsimg")
	dbCartNftSaleImg = dbCartNftSaleImg.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnsimg.cart_nft_sale_reg_id")
	dbCartNftSaleImg = dbCartNftSaleImg.Where("cnsi.cart_nft_sale_no = ? AND cnsimg.img_resol_cd IN (?)", pCartNftSaleNo, imgResolCds).Group("cnsimg.cart_nft_xps_psn_cd")
	if err := dbCartNftSaleImg.Scan(&cartNftSaleComInfo.CartNftSaleImgList).Error; err != nil {
		return cartNftSaleComInfo, errors.Wrap(err, "CartNftSaleComInfo.CartNftSaleImgList 조회 오류")
	}

	var cartNftSaleImgs []bmlmafiasale.CartNftSaleImg

	for _, CartNftSaleImg := range cartNftSaleComInfo.CartNftSaleImgList {
		d3 := db.Select(`
			cnsimg.reg_seq AS img_idx,
			cnsimg.file_logic_path AS img_file_path
				`).
			Table("cart_nft_sale_img cnsimg").
			Joins("INNER JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnsimg.cart_nft_sale_reg_id").
			Where("cnsi.cart_nft_sale_no = ? AND cnsimg.cart_nft_xps_psn_cd = ? AND cnsimg.img_resol_cd != ?", pCartNftSaleNo, CartNftSaleImg.XpsPsnCd, bcnmafiacart.ImgSize1)
		if err := d3.Scan(&CartNftSaleImg.SaleImgPatList).Error; err != nil {
			return cartNftSaleComInfo, errors.Wrap(err, "CartNftSaleComInfo.CartNftSaleImgList 조회 오류")
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if CartNftSaleImg.SaleImgPatList == nil {
			CartNftSaleImg.SaleImgPatList = make([]bmlmafiasale.SaleImgPatList, 0)
		}
		cartNftSaleImgs = append(cartNftSaleImgs, CartNftSaleImg)

	}

	cartNftSaleComInfo.CartNftSaleImgList = cartNftSaleImgs

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if cartNftSaleComInfo.CartNftSaleImgList == nil {
		cartNftSaleComInfo.CartNftSaleImgList = make([]bmlmafiasale.CartNftSaleImg, 0)
	}

	return cartNftSaleComInfo, nil
}

// CartNftSaleListInqReqInfo : 카르텔 NFT 판매 목록 조회
// @Summary : 카르텔 NFT 판매 목록을 반환한다.
// @Description :
func CartNftSaleListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNftSaleListInq *bmlmafiasale.CartNftSaleListInq) (bool, string, string, bmlmafiasale.CartNftSaleListInqReply) {
	var ret bmlmafiasale.CartNftSaleListInqReply

	var (
		cartNftXpsPsnCd string
		imgResolCd      string
	)

	switch pMmbInfo.CntnDvCd {
	case bcnmafiamem.CntnDvApp:
		cartNftXpsPsnCd = bcnmafiasale.CartNftXpsPsnCdLaunchPadMbleItrd1 // 모바일용
		imgResolCd = bcnmafiacart.ImgSize335
	case bcnmafiamem.CntnDvWeb:
		cartNftXpsPsnCd = bcnmafiasale.CartNftXpsPsnCdLaunchPadPcItrd1 // PC용
		imgResolCd = bcnmafiacart.ImgSize270
	case bcnmafiamem.CntnDvMblWeb:
		cartNftXpsPsnCd = bcnmafiasale.CartNftXpsPsnCdLaunchPadMbleItrd1 // 모바일용
		imgResolCd = bcnmafiacart.ImgSize335
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftSaleListInqReqInfo->dbSaleInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300003, "올바르지 않은 접속구분코드: %s", pMmbInfo.CntnDvCd)
		return false, bcnmafiacommon.E002300003, bcnmafiacommon.E002300003Msg, bmlmafiasale.CartNftSaleListInqReply{}
	}

	dbSaleInfo := db.Select(`
		c.cart_no,
		c.cart_nm,
		cnsi.cart_nft_sale_no,
		cnsi.sale_nm,
		cnspi.sale_price,
		DATE_FORMAT(cnsi.sale_strdt, '%m/%d') as sale_strdt,
		DATE_FORMAT(cnsi.sale_enddt, '%m/%d') as sale_enddt,
		cnsimg.cart_nft_xps_psn_cd as xps_psn_cd,
		cnsimg.img_resol_cd as img_resol_cd,
		cnsimg.file_logic_path as sale_img_file_path,
		cnsi.sale_st_cd,
		cc1.com_cd_nm as sale_st_nm
	`)
	dbSaleInfo = dbSaleInfo.Table("cart_nft_sale_info cnsi")
	dbSaleInfo = dbSaleInfo.Joins("JOIN cart c ON c.cart_reg_id = cnsi.cart_reg_id")
	dbSaleInfo = dbSaleInfo.Joins("JOIN cart_nft_sale_price_info cnspi ON cnspi.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbSaleInfo = dbSaleInfo.Joins("LEFT OUTER JOIN (SELECT * FROM cart_nft_sale_img WHERE cart_nft_xps_psn_cd = ? AND img_resol_cd = ?) cnsimg ON cnsimg.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id", cartNftXpsPsnCd, imgResolCd)
	dbSaleInfo = dbSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm, srt_seq FROM com_cd_info WHERE com_cd_grp_id = 'SA002' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsi.sale_st_cd")
	dbSaleInfo = dbSaleInfo.Where("cnspi.pmt_metd_cd = ? AND cnspi.price_apcl_st_cd NOT IN (?, ?) AND cnsi.sale_st_cd NOT IN (?, ?) AND cnspi.pmt_mny_cd = ?", bcnmafianft.PmtMetdCdCreditCard, bcnmafiasale.PriceApclStCdNonApcl, bcnmafiasale.PriceApclStCdDel, bcnmafiasale.SaleStCdReg, bcnmafiasale.SaleStCdDel, bcnmafiapmt.PmtMnyCdKrw)
	dbSaleInfo = dbSaleInfo.Order("cc1.srt_seq ASC, cnsi.sale_enddt ASC")
	dbSaleInfo = dbSaleInfo.Scan(&ret.CartNftSaleList)
	if err := dbSaleInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftSaleListInqReqInfo->dbSaleInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300003, err.Error())
		return false, bcnmafiacommon.E002300003, bcnmafiacommon.E002300003Msg, bmlmafiasale.CartNftSaleListInqReply{}
	}

	// null반환 방지 코드
	if ret.CartNftSaleList == nil {
		ret.CartNftSaleList = make([]bmlmafiasale.CartNftSale, 0)
	}

	return true, "", "", ret
}

// CartNftPchDtlsInfoInqReqInfo : 카르텔 NFT 구매 상세 정보 조회
// @Summary : 카르텔 NFT 구매 상세 정보를 반환한다.
// @Description :
func CartNftPchDtlsInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNftPchDtlsInfoInq *bmlmafiasale.CartNftPchDtlsInfoInq) (bool, string, string, bmlmafiasale.CartNftPchDtlsInfoInqReply) {
	var ret bmlmafiasale.CartNftPchDtlsInfoInqReply

	// 판매중인지 확인
	var isSale bool
	dbIsSale := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart_nft_sale_info
			WHERE cart_nft_sale_no = ? AND sale_st_cd = ? AND NOW() BETWEEN sale_strdt AND DATE_ADD(DATE(sale_enddt), INTERVAL 1 DAY)
		)
	`, pCartNftPchDtlsInfoInq.CartNftSaleNo, bcnmafiasale.SaleStCdInProgress)
	dbIsSale = dbIsSale.Take(&isSale)
	if err := dbIsSale.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchDtlsInfoInqReqInfo->dbSaleInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300004, err.Error())
		return false, bcnmafiacommon.E002300004, bcnmafiacommon.E002300004Msg, bmlmafiasale.CartNftPchDtlsInfoInqReply{}
	}

	if !isSale {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo->dbSaleInfo.Take result false")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300007)
		return false, bcnmafiacommon.E002300007, bcnmafiacommon.E002300007Msg, bmlmafiasale.CartNftPchDtlsInfoInqReply{}
	}

	// 카르텔 NFT 판매 공통 정보
	cartNftSaleComInfo, err := getCartNftSaleComInfo(db, pMmbInfo.CntnDvCd, pCartNftPchDtlsInfoInq.CartNftSaleNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchDtlsInfoInqReqInfo->getCartNftSaleComInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300004, err.Error())
		return false, bcnmafiacommon.E002300004, bcnmafiacommon.E002300004Msg, bmlmafiasale.CartNftPchDtlsInfoInqReply{}
	}

	ret.CartNftSaleNo = pCartNftPchDtlsInfoInq.CartNftSaleNo
	ret.CartNftSaleComInfo = cartNftSaleComInfo

	// 신용카드 정보 조회
	dbPmtMetdInfo := db.Select(`
		pmt_metd_no,
		pmt_metd_nm,
		rps_pmt_metd_yn
	`)
	dbPmtMetdInfo = dbPmtMetdInfo.Table("mmb_legt_pmt_metd_info")
	dbPmtMetdInfo = dbPmtMetdInfo.Where("mmb_reg_id = ? AND pmt_metd_st_cd = ?", pMmbInfo.MmbRegId, bcnmafiapmt.PmtMetdStCdUse)
	dbPmtMetdInfo = dbPmtMetdInfo.Scan(&ret.CrdtcrdList)
	if err := dbPmtMetdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchDtlsInfoInqReqInfo->dbPmtMetdInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300004, err.Error())
		return false, bcnmafiacommon.E002300004, bcnmafiacommon.E002300004Msg, bmlmafiasale.CartNftPchDtlsInfoInqReply{}
	}

	// 신용카드목록 null반환 방지 코드
	if ret.CrdtcrdList == nil {
		ret.CrdtcrdList = make([]bmlmafiasale.Crdtcrd, 0)
	}

	type PmtMetdInfo struct {
		PmtMetdCd       string          `json:"pmt_metd_cd"`            // 결제수단코드
		PmtMnyCd        string          `json:"pmt_mny_cd"`             // 결제화폐코드
		PmtMnyNm        string          `json:"pmt_mny_nm"`             // 결제화폐명
		SalePriceQnt    decimal.Decimal `json:"sale_price_qnt"`         // 판매가격수량
		DcMthdCd        string          `json:"dc_mthd_cd"`             // 할인방식코드
		DcMthdNm        string          `json:"dc_mthd_nm"`             // 할인방식명
		DcAmt           decimal.Decimal `json:"dc_amt"`                 // 할인금액수량
		Dcrt            decimal.Decimal `json:"dcrt"`                   // 할인율
		BlkchnDvCd      string          `json:"blkchn_dv_cd"`           // 블록체인구분코드
		CoinTknCd       string          `json:"coin_tkn_cd"`            // 코인토큰코드
		PriceApclStCd   string          `json:"price_apcl_st_cd"`       // 가격적용상태코드
		SalePriceCalcCd string          `json:"sale_price_calc_cd"`     // 판매가격계산코드
		BascPmtMnyCd    string          `json:"basc_pmt_mny_cd"`        // 기준결제화폐코드
		BascPmtMnyPrice decimal.Decimal `json:"basc_pmt_mny_price"`     // 기준결제화폐가격
		IosIapPriceId   string          `json:"ios_inapp_price_id"`     // IOS인앱가격ID
		AndidIapPriceId string          `json:"android_inapp_price_id"` // 안드로이드인앱가격ID
	}

	// 결제수단 정보 조회
	var pmtMetdInfo []PmtMetdInfo
	dbSalePriceInfo := db.Select(`
		cnspi.pmt_metd_cd,
		cnspi.pmt_mny_cd,
		CASE cnspi.pmt_mny_cd
			WHEN ? THEN '신용카드(VAT10%)'
			ELSE cc2.com_cd_nm
		END as pmt_mny_nm,
		cnspi.sale_price as sale_price_qnt,
		cnsdi.dc_mthd_cd,
		cc1.com_cd_nm as dc_mthd_nm,
		cnsdi.dc_amt,
		cnsdi.dcrt,
		pmgi.blkchn_dv_cd,
		pmgi.coin_tkn_cd,
		cnspi.price_apcl_st_cd,
		cnspi.sale_price_calc_cd,
		cnspi.basc_pmt_mny_cd,
		cnspi.basc_pmt_mny_price,
		cnspi.ios_iap_price_id,
		cnspi.andid_iap_price_id
	`, bcnmafiapmt.PmtMnyCdKrw)
	dbSalePriceInfo = dbSalePriceInfo.Table("cart_nft_sale_price_info cnspi")
	dbSalePriceInfo = dbSalePriceInfo.Joins("LEFT OUTER JOIN (SELECT cart_nft_sale_price_reg_id, dc_mthd_cd, dc_amt, dcrt FROM cart_nft_sale_dc_info WHERE NOW() BETWEEN dc_strdt AND dc_enddt) cnsdi ON cnsdi.cart_nft_sale_price_reg_id = cnspi.cart_nft_sale_price_reg_id")
	dbSalePriceInfo = dbSalePriceInfo.Joins("LEFT OUTER JOIN pmt_mny_gear_info pmgi ON pmgi.pmt_mny_cd = cnspi.pmt_mny_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM007' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsdi.dc_mthd_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM011' AND use_yn = 'Y') cc2 ON cc2.com_cd = cnspi.pmt_mny_cd")
	dbSalePriceInfo = dbSalePriceInfo.Where("cnspi.price_apcl_st_cd = ? AND cnspi.cart_nft_sale_reg_id = (SELECT cart_nft_sale_reg_id FROM cart_nft_sale_info WHERE cart_nft_sale_no = ?)", bcnmafiasale.PriceApclStCdApcl, pCartNftPchDtlsInfoInq.CartNftSaleNo)
	dbSalePriceInfo = dbSalePriceInfo.Where("NOW() BETWEEN cnspi.apcl_strdt AND cnspi.apcl_enddt")
	dbSalePriceInfo = dbSalePriceInfo.Scan(&pmtMetdInfo)
	if err := dbSalePriceInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchDtlsInfoInqReqInfo->dbSalePriceInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300004, err.Error())
		return false, bcnmafiacommon.E002300004, bcnmafiacommon.E002300004Msg, bmlmafiasale.CartNftPchDtlsInfoInqReply{}
	}

	// 판매 정보에 '할인 판매 여부' 쿼리
	var dcSaleYn string
	dbDcSaleYn := db.Select("dc_sale_yn")
	dbDcSaleYn = dbDcSaleYn.Table("cart_nft_sale_info")
	dbDcSaleYn = dbDcSaleYn.Where("cart_nft_sale_no = ?", pCartNftPchDtlsInfoInq.CartNftSaleNo)
	dbDcSaleYn = dbDcSaleYn.Take(&dcSaleYn)
	if err := dbDcSaleYn.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchDtlsInfoInqReqInfo->dbDcSaleYn.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300004, err.Error())
		return false, bcnmafiacommon.E002300004, bcnmafiacommon.E002300004Msg, bmlmafiasale.CartNftPchDtlsInfoInqReply{}
	}

	if strings.Compare(dcSaleYn, "Y") == 0 {
		// 할인 적용일 때 결제수단별 가격 계산
		for _, _pmtMetdInfo := range pmtMetdInfo {
			pmtMetd := bmlmafiasale.PmtMetd{
				PmtMnyCd:        _pmtMetdInfo.PmtMnyCd,
				PmtMnyNm:        _pmtMetdInfo.PmtMnyNm,
				DcMthdCd:        _pmtMetdInfo.DcMthdCd,
				DcMthdNm:        _pmtMetdInfo.DcMthdNm,
				AndidIapPriceId: _pmtMetdInfo.AndidIapPriceId,
				IosIapPriceId:   _pmtMetdInfo.IosIapPriceId,
			}

			var salePriceQnt decimal.Decimal
			if strings.Compare(_pmtMetdInfo.PmtMetdCd, bcnmafianft.PmtMetdCdCoinTkn) == 0 {
				// 가상화폐
				if strings.Compare(_pmtMetdInfo.SalePriceCalcCd, bcnmafiasale.SalePriceCalcCdDstnPrice) == 0 {
					// 지정가격
					salePriceQnt = _pmtMetdInfo.SalePriceQnt

				} else if strings.Compare(_pmtMetdInfo.SalePriceCalcCd, bcnmafiasale.SalePriceCalcCdMrkpPrice) == 0 {
					// 시세가격
					coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(_pmtMetdInfo.CoinTknCd, bcnmafiassc.LegtPmtDvCdKRW)
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftPchDtlsInfoInqReqInfo-->GetCoinLegtPriceRatio", "coinBasePrice", coinBasePrice.String())
					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchDtlsInfoInqReqInfo-->GetCoinLegtPriceRatio")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300004, err.Error())
						return false, bcnmafiacommon.E002300004, bcnmafiacommon.E002300004Msg, bmlmafiasale.CartNftPchDtlsInfoInqReply{}
					}

					salePriceQnt = coinBasePrice.Mul(_pmtMetdInfo.BascPmtMnyPrice)
					if _pmtMetdInfo.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
						salePriceQnt = salePriceQnt.RoundCeil(8)
					}
				}

			} else {
				// 신용카드 & 포인트
				salePriceQnt = _pmtMetdInfo.SalePriceQnt

				// 판매기준가격은 신용카드에 적용한 가격을 사용함
				if strings.Compare(_pmtMetdInfo.PmtMetdCd, bcnmafianft.PmtMetdCdCreditCard) == 0 {
					ret.SaleBascPrice = salePriceQnt.BigInt().Int64()
				}
			}

			// 할인 관련 데이터 채움
			var dcAmt decimal.Decimal
			if strings.Compare(_pmtMetdInfo.DcMthdCd, bcnmafiassc.DcMthdCdFlatDc) == 0 {
				// 정액
				pmtMetd.DcAmtQnt = _pmtMetdInfo.DcAmt.String()
				dcAmt = _pmtMetdInfo.DcAmt
			} else if strings.Compare(_pmtMetdInfo.DcMthdCd, bcnmafiassc.DcMthdCdFlatRateDc) == 0 {
				// 정률
				pmtMetd.DcAmtQnt = _pmtMetdInfo.Dcrt.String()
				dcAmt = salePriceQnt.Mul(_pmtMetdInfo.Dcrt).Div(decimal.NewFromInt(100))
				if _pmtMetdInfo.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
					dcAmt = dcAmt.RoundCeil(8)
				}
			}

			// 할인적용된 1개 가격
			discountedPmtAmtQnt := salePriceQnt.Sub(dcAmt)

			// 신용카드일 때는 부가세도 같이 고려해야함
			var vat, lstPmtAmtQnt decimal.Decimal
			if strings.Compare(_pmtMetdInfo.PmtMetdCd, bcnmafianft.PmtMetdCdCreditCard) == 0 {
				// NFT 1개에 해당하는 부가세
				vat = discountedPmtAmtQnt.Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftPchReqInfo-->vat", "VAT", vat.String())

				lstPmtAmtQnt = discountedPmtAmtQnt.Add(vat)
			} else {
				lstPmtAmtQnt = discountedPmtAmtQnt
			}

			// 결제금액은 화면에서 할인 적용 안되어있음
			pmtMetd.PmtAmtQnt = salePriceQnt.String()

			// 최종결제금액
			pmtMetd.LstPmtAmtQnt = lstPmtAmtQnt.String()

			// 부가가치세
			pmtMetd.Vat = vat.BigInt().Int64()

			ret.PmtMetdList = append(ret.PmtMetdList, pmtMetd)
		}
	} else {
		// 할인 미적용일 때 결제수단별 가격 계산
		for _, _pmtMetdInfo := range pmtMetdInfo {
			pmtMetd := bmlmafiasale.PmtMetd{
				PmtMnyCd:        _pmtMetdInfo.PmtMnyCd,
				PmtMnyNm:        _pmtMetdInfo.PmtMnyNm,
				AndidIapPriceId: _pmtMetdInfo.AndidIapPriceId,
				IosIapPriceId:   _pmtMetdInfo.IosIapPriceId,
			}

			var salePriceQnt decimal.Decimal
			if strings.Compare(_pmtMetdInfo.PmtMetdCd, bcnmafianft.PmtMetdCdCoinTkn) == 0 {
				// 가상화폐
				if strings.Compare(_pmtMetdInfo.SalePriceCalcCd, bcnmafiasale.SalePriceCalcCdDstnPrice) == 0 {
					// 지정가격
					salePriceQnt = _pmtMetdInfo.SalePriceQnt

				} else if strings.Compare(_pmtMetdInfo.SalePriceCalcCd, bcnmafiasale.SalePriceCalcCdMrkpPrice) == 0 {
					// 시세가격
					coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(_pmtMetdInfo.CoinTknCd, bcnmafiassc.LegtPmtDvCdKRW)
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftPchDtlsInfoInqReqInfo-->GetCoinLegtPriceRatio", "coinBasePrice", coinBasePrice.String())
					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchDtlsInfoInqReqInfo-->GetCoinLegtPriceRatio")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300004, err.Error())
						return false, bcnmafiacommon.E002300004, bcnmafiacommon.E002300004Msg, bmlmafiasale.CartNftPchDtlsInfoInqReply{}
					}

					salePriceQnt = coinBasePrice.Mul(_pmtMetdInfo.BascPmtMnyPrice)
					if _pmtMetdInfo.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
						salePriceQnt = salePriceQnt.RoundCeil(8)
					}
				}

			} else {
				// 신용카드 & 포인트
				salePriceQnt = _pmtMetdInfo.SalePriceQnt

				// 판매기준가격은 신용카드에 적용한 가격을 사용함
				if strings.Compare(_pmtMetdInfo.PmtMetdCd, bcnmafianft.PmtMetdCdCreditCard) == 0 {
					ret.SaleBascPrice = salePriceQnt.BigInt().Int64()
				}
			}

			// 신용카드일 때는 부가세도 같이 고려해야함
			var vat, lstPmtAmtQnt decimal.Decimal
			if strings.Compare(_pmtMetdInfo.PmtMetdCd, bcnmafianft.PmtMetdCdCreditCard) == 0 {
				// NFT 1개에 해당하는 부가세
				vat = salePriceQnt.Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftPchReqInfo-->vat", "VAT", vat.String())

				lstPmtAmtQnt = salePriceQnt.Add(vat)
			} else {
				lstPmtAmtQnt = salePriceQnt
			}

			// 결제금액
			pmtMetd.PmtAmtQnt = salePriceQnt.String()
			pmtMetd.LstPmtAmtQnt = lstPmtAmtQnt.String()
			pmtMetd.Vat = vat.BigInt().Int64()

			ret.PmtMetdList = append(ret.PmtMetdList, pmtMetd)
		}
	}

	/* pg와의 문제때문에 신용카드를 결제수단 사용하지 않고 등록상태여도 기준가격 정보는 가져올 수 있도록 해당 코드를 임시로 삽입함 */
	var saleBascPrice decimal.Decimal
	dbBasicPriceInfo := db.Select("sale_price as sale_price_qnt")
	dbBasicPriceInfo = dbBasicPriceInfo.Table("cart_nft_sale_price_info")
	dbBasicPriceInfo = dbBasicPriceInfo.Where("price_apcl_st_cd NOT IN (?, ?) AND pmt_metd_cd = ?  AND cart_nft_sale_reg_id = (SELECT cart_nft_sale_reg_id FROM cart_nft_sale_info WHERE cart_nft_sale_no = ?)", bcnmafiasale.PriceApclStCdNonApcl, bcnmafiasale.PriceApclStCdDel, bcnmafianft.PmtMetdCdCreditCard, pCartNftPchDtlsInfoInq.CartNftSaleNo)
	dbBasicPriceInfo = dbBasicPriceInfo.Where("NOW() BETWEEN apcl_strdt AND apcl_enddt")
	dbBasicPriceInfo = dbBasicPriceInfo.Take(&saleBascPrice)
	if err := dbBasicPriceInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchDtlsInfoInqReqInfo->dbBasicPriceInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300004, err.Error())
		return false, bcnmafiacommon.E002300004, bcnmafiacommon.E002300004Msg, bmlmafiasale.CartNftPchDtlsInfoInqReply{}
	}
	ret.SaleBascPrice = saleBascPrice.BigInt().Int64()

	return true, "", "", ret
}

// CartNftPchReqInfo : 카르텔 NFT 구매
// @Summary : 카르텔 NFT를 구매한다.
// @Description :
func CartNftPchReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNftPch *bmlmafiasale.CartNftPch) (bool, string, string, bmlmafiasale.CartNftPchReply) {
	var ret bmlmafiasale.CartNftPchReply

	// 판매중인지 확인
	var isSale bool
	dbIsSale := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart_nft_sale_info
			WHERE cart_nft_sale_no = ? AND sale_st_cd = ? AND NOW() BETWEEN sale_strdt AND DATE_ADD(DATE(sale_enddt), INTERVAL 1 DAY)
		)
	`, pCartNftPch.CartNftSaleNo, bcnmafiasale.SaleStCdInProgress)
	dbIsSale = dbIsSale.Take(&isSale)
	if err := dbIsSale.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo->dbSaleInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
	}

	if !isSale {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo->dbSaleInfo.Take result false")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300007)
		return false, bcnmafiacommon.E002300007, bcnmafiacommon.E002300007Msg, bmlmafiasale.CartNftPchReply{}
	}

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartNftPch.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800007)
		return false, bcnmafiacommon.E001800007, bcnmafiacommon.E001800007Msg, bmlmafiasale.CartNftPchReply{}
	}

	type PmtMetdInfo struct {
		CartNftSalePriceRegId string          `json:"cart_nft_sale_price_reg_id"` // 카르텔NFT판매가격등록ID
		PmtMetdCd             string          `json:"pmt_metd_cd"`                // 결제수단코드
		PmtMnyCd              string          `json:"pmt_mny_cd"`                 // 결제화폐코드
		PmtMnyNm              string          `json:"pmt_mny_nm"`                 // 결제화폐명
		SalePriceQnt          decimal.Decimal `json:"sale_price_qnt"`             // 판매가격수량
		DcMthdCd              string          `json:"dc_mthd_cd"`                 // 할인방식코드
		DcMthdNm              string          `json:"dc_mthd_nm"`                 // 할인방식명
		DcAmt                 decimal.Decimal `json:"dc_amt"`                     // 할인금액수량
		Dcrt                  decimal.Decimal `json:"dcrt"`                       // 할인율
		BlkchnDvCd            string          `json:"blkchn_dv_cd"`               // 블록체인구분코드
		CoinTknCd             string          `json:"coin_tkn_cd"`                // 코인토큰코드
		PriceApclStCd         string          `json:"price_apcl_st_cd"`           // 가격적용상태코드
		SalePriceCalcCd       string          `json:"sale_price_calc_cd"`         // 판매가격계산코드
		BascPmtMnyCd          string          `json:"basc_pmt_mny_cd"`            // 기준결제화폐코드
		BascPmtMnyPrice       decimal.Decimal `json:"basc_pmt_mny_price"`         // 기준결제화폐가격
	}

	// 결제수단 정보 조회
	var pmtMetdInfo PmtMetdInfo
	dbSalePriceInfo := db.Select(`
		cnspi.pmt_metd_cd,
		cnspi.pmt_mny_cd,
		CASE cnspi.pmt_metd_cd
			WHEN ? THEN '신용카드(VAT10%)'
			ELSE cc2.com_cd_nm
		END as pmt_mny_nm,
		cnspi.sale_price as sale_price_qnt,
		cnsdi.dc_mthd_cd,
		cc1.com_cd_nm as dc_mthd_nm,
		cnsdi.dc_amt,
		cnsdi.dcrt,
		pmgi.blkchn_dv_cd,
		pmgi.coin_tkn_cd,
		cnspi.price_apcl_st_cd,
		cnspi.sale_price_calc_cd,
		cnspi.basc_pmt_mny_cd,
		cnspi.basc_pmt_mny_price
	`, bcnmafiapmt.PmtMnyCdKrw)
	dbSalePriceInfo = dbSalePriceInfo.Table("cart_nft_sale_price_info cnspi")
	dbSalePriceInfo = dbSalePriceInfo.Joins("LEFT OUTER JOIN (SELECT cart_nft_sale_price_reg_id, dc_mthd_cd, dc_amt, dcrt FROM cart_nft_sale_dc_info WHERE NOW() BETWEEN dc_strdt AND dc_enddt) cnsdi ON cnsdi.cart_nft_sale_price_reg_id = cnspi.cart_nft_sale_price_reg_id")
	dbSalePriceInfo = dbSalePriceInfo.Joins("LEFT OUTER JOIN pmt_mny_gear_info pmgi ON pmgi.pmt_mny_cd = cnspi.pmt_mny_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM007' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsdi.dc_mthd_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM011' AND use_yn = 'Y') cc2 ON cc2.com_cd = cnspi.pmt_mny_cd")
	dbSalePriceInfo = dbSalePriceInfo.Where("cnspi.price_apcl_st_cd = ? AND cnspi.cart_nft_sale_reg_id = (SELECT cart_nft_sale_reg_id FROM cart_nft_sale_info WHERE cart_nft_sale_no = ?) AND cnspi.pmt_mny_cd = ?", bcnmafiasale.PriceApclStCdApcl, pCartNftPch.CartNftSaleNo, pCartNftPch.PmtMnyCd)
	dbSalePriceInfo = dbSalePriceInfo.Where("NOW() BETWEEN cnspi.apcl_strdt AND cnspi.apcl_enddt")
	dbSalePriceInfo = dbSalePriceInfo.Scan(&pmtMetdInfo)
	if err := dbSalePriceInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo->dbSalePriceInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
	}

	// 판매 정보에 '할인 판매 여부' 쿼리
	var saleInfo dbmlmafiasale.CartNftSaleInfo
	dbSaleInfo := db.Select("dc_sale_yn, sale_qnt, sale_cplt_qnt, cart_nft_sale_reg_id")
	dbSaleInfo = dbSaleInfo.Table("cart_nft_sale_info")
	dbSaleInfo = dbSaleInfo.Where("cart_nft_sale_no = ?", pCartNftPch.CartNftSaleNo)
	dbSaleInfo = dbSaleInfo.Take(&saleInfo)
	if err := dbSaleInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo->dbSaleInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
	}

	var srvrSalePriceQnt, discountedPmtAmtQnt, srvrLstPmtAmtQnt, dcAmt, vat decimal.Decimal
	if strings.Compare(saleInfo.DcSaleYn, "Y") == 0 {
		// 할인 적용일 때 결제수단별 가격 계산
		if strings.Compare(pmtMetdInfo.PmtMetdCd, bcnmafianft.PmtMetdCdCoinTkn) == 0 {
			// 가상화폐
			if strings.Compare(pmtMetdInfo.SalePriceCalcCd, bcnmafiasale.SalePriceCalcCdDstnPrice) == 0 {
				// 지정가격
				srvrSalePriceQnt = pmtMetdInfo.SalePriceQnt

			} else if strings.Compare(pmtMetdInfo.SalePriceCalcCd, bcnmafiasale.SalePriceCalcCdMrkpPrice) == 0 {
				// 시세가격
				coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(pmtMetdInfo.CoinTknCd, bcnmafiassc.LegtPmtDvCdKRW)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftPchReqInfo-->GetCoinLegtPriceRatio", "coinBasePrice", coinBasePrice.String())
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->GetCoinLegtPriceRatio")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
					return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
				}

				srvrSalePriceQnt = coinBasePrice.Mul(pmtMetdInfo.BascPmtMnyPrice)
				if pmtMetdInfo.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
					srvrSalePriceQnt = srvrSalePriceQnt.RoundCeil(8)
				}
			}

		} else {
			// 신용카드 & 포인트
			srvrSalePriceQnt = pmtMetdInfo.SalePriceQnt
		}

		salePriceQnt, err := decimal.NewFromString(pCartNftPch.SalePriceQnt)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->decimal.NewFromString")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 할인적용 전 1개당 판매가격 비교
		if !salePriceQnt.Equal(srvrSalePriceQnt) {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->compare salePriceQnt to srvrSalePriceQnt")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013Msg)
			return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 할인 관련 데이터 채움
		if strings.Compare(pmtMetdInfo.DcMthdCd, bcnmafiassc.DcMthdCdFlatDc) == 0 {
			// 정액
			dcAmt = pmtMetdInfo.DcAmt
		} else if strings.Compare(pmtMetdInfo.DcMthdCd, bcnmafiassc.DcMthdCdFlatRateDc) == 0 {
			// 정률
			dcAmt = salePriceQnt.Mul(pmtMetdInfo.Dcrt).Div(decimal.NewFromInt(100))
			if pmtMetdInfo.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
				dcAmt = dcAmt.RoundCeil(8)
			}
		}

		// 할인적용된 1개 가격
		discountedPmtAmtQnt = srvrSalePriceQnt.Sub(dcAmt)

		// 신용카드일 때는 부가세도 같이 고려해야함
		if strings.Compare(pmtMetdInfo.PmtMetdCd, bcnmafianft.PmtMetdCdCreditCard) == 0 {
			// NFT 1개에 해당하는 부가세
			vat = discountedPmtAmtQnt.Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftPchReqInfo-->vat", "VAT", vat.String())

			// 부가가치세 비교
			if vat.BigInt().Int64() != pCartNftPch.Vat/pCartNftPch.PchQnt {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->compare vat to pCartNftPch.Vat", vat.String(), pCartNftPch.Vat)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013Msg)
				return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiasale.CartNftPchReply{}
			}

			srvrLstPmtAmtQnt = discountedPmtAmtQnt.Add(vat).Mul(decimal.NewFromInt(pCartNftPch.PchQnt))
		} else {
			srvrLstPmtAmtQnt = discountedPmtAmtQnt.Mul(decimal.NewFromInt(pCartNftPch.PchQnt))
		}

		// 최종결제금액
		lstPmtAmtQnt, err := decimal.NewFromString(pCartNftPch.LstPmtAmtQnt)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->decimal.NewFromString")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 최종결제금액 비교
		if !lstPmtAmtQnt.Equal(srvrLstPmtAmtQnt) {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->compare lstPmtAmtQnt to srvrLstPmtAmtQnt ", lstPmtAmtQnt.String(), srvrLstPmtAmtQnt.String())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013Msg)
			return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiasale.CartNftPchReply{}
		}
	} else {
		// 할인 미적용일 때 결제수단별 가격 계산
		if strings.Compare(pmtMetdInfo.PmtMetdCd, bcnmafianft.PmtMetdCdCoinTkn) == 0 {
			// 가상화폐
			if strings.Compare(pmtMetdInfo.SalePriceCalcCd, bcnmafiasale.SalePriceCalcCdDstnPrice) == 0 {
				// 지정가격
				srvrSalePriceQnt = pmtMetdInfo.SalePriceQnt

			} else if strings.Compare(pmtMetdInfo.SalePriceCalcCd, bcnmafiasale.SalePriceCalcCdMrkpPrice) == 0 {
				// 시세가격
				coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(pmtMetdInfo.CoinTknCd, bcnmafiassc.LegtPmtDvCdKRW)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftPchReqInfo-->GetCoinLegtPriceRatio", "coinBasePrice", coinBasePrice.String())
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->GetCoinLegtPriceRatio")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
					return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
				}

				srvrSalePriceQnt = coinBasePrice.Mul(pmtMetdInfo.BascPmtMnyPrice)
				if pmtMetdInfo.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
					srvrSalePriceQnt = srvrSalePriceQnt.RoundCeil(8)
				}
			}

		} else {
			// 신용카드 & 포인트
			srvrSalePriceQnt = pmtMetdInfo.SalePriceQnt
		}

		salePriceQnt, err := decimal.NewFromString(pCartNftPch.SalePriceQnt)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->decimal.NewFromString")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 1개당 판매가격 비교
		if !salePriceQnt.Equal(srvrSalePriceQnt) {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->compare salePriceQnt to srvrSalePriceQnt ", salePriceQnt.String(), srvrSalePriceQnt.String())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013Msg)
			return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 할인적용된 1개 가격
		discountedPmtAmtQnt = srvrSalePriceQnt

		// 신용카드일 때는 부가세도 같이 고려해야함
		if strings.Compare(pmtMetdInfo.PmtMetdCd, bcnmafianft.PmtMetdCdCreditCard) == 0 {
			// NFT 1개에 해당하는 부가세
			vat = discountedPmtAmtQnt.Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftPchReqInfo-->vat", "VAT", vat.String())

			srvrLstPmtAmtQnt = discountedPmtAmtQnt.Add(vat).Mul(decimal.NewFromInt(pCartNftPch.PchQnt))
		} else {
			srvrLstPmtAmtQnt = discountedPmtAmtQnt.Mul(decimal.NewFromInt(pCartNftPch.PchQnt))
		}

		// 최종결제금액
		lstPmtAmtQnt, err := decimal.NewFromString(pCartNftPch.LstPmtAmtQnt)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->decimal.NewFromString")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 최종결제금액 비교
		if !lstPmtAmtQnt.Equal(srvrLstPmtAmtQnt) {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->compare lstPmtAmtQnt to srvrLstPmtAmtQnt", lstPmtAmtQnt.String(), srvrLstPmtAmtQnt.String())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013Msg)
			return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiasale.CartNftPchReply{}
		}
	}

	// 판매가능한 nft 갯수 확인
	saleCpltQnt := saleInfo.SaleCpltQnt + pCartNftPch.PchQnt
	if saleCpltQnt >= saleInfo.SaleQnt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->compare saleQnt to saleCpltQnt", saleInfo.SaleQnt, saleCpltQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300004)
		return false, bcnmafiacommon.E002300004, bcnmafiacommon.E002300004Msg, bmlmafiasale.CartNftPchReply{}
	}

	// 실제 판매가능한 카드 갯수가 충분한지 확인
	var crdCnt int64
	dbCrdCheck := db.Select("cn.cart_nft_reg_id")
	dbCrdCheck = dbCrdCheck.Table("cart_nft cn")
	dbCrdCheck = dbCrdCheck.Joins("JOIN cart_nft_sale_nft_settp cnsns ON cnsns.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCrdCheck = dbCrdCheck.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnsns.cart_nft_sale_reg_id")
	dbCrdCheck = dbCrdCheck.Where("cn.cart_nft_st_cd = ? AND cnsns.cart_nft_sale_reg_id = ?", bcnmafianft.NftCrdStCdSale, saleInfo.CartNftSaleRegId)
	dbCrdCheck = dbCrdCheck.Count(&crdCnt)
	if err := dbCrdCheck.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbCrdCheck.Count")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
	}

	if crdCnt < pCartNftPch.PchQnt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->compare crdCnt and pchQnt", "판매가능갯수", crdCnt, "구매요청갯수", pCartNftPch.PchQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300006)
		return false, bcnmafiacommon.E002300006, bcnmafiacommon.E002300006Msg, bmlmafiasale.CartNftPchReply{}
	}

	// NFT카드상태코드가 판매인 마피아카드 랜덤으로 뽑음
	var cartNftRegId string
	var nftTknId int64
	dbNftCrdInfo := db.Select(`
		cn.cart_nft_reg_id, 
		cn.cart_nft_no,
		IFNULL(cni.file_logic_path, "") as cart_nft_img_url, 
		cnk.nft_kind_nm as cart_nft_kind_nm,
		IFNULL(cnkif.file_logic_path, "") as cart_nft_kind_img_url,
		(SELECT nft_ctgr_nm FROM cart_nft_ctgr cnc WHERE cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id) as cart_nft_ctgr_nm,
		IFNULL((SELECT file_logic_path FROM cart_nft_ctgr_img_file cncif WHERE cncif.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id), "") as cart_nft_ctgr_img_url,
		cn.nft_tkn_id,
		cn.blkchn_dv_cd
	`)
	dbNftCrdInfo = dbNftCrdInfo.Table("cart_nft cn")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_sale_nft_settp cnsns ON cnsns.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnsns.cart_nft_sale_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("cn.cart_nft_st_cd = ? AND cnsi.cart_nft_sale_no = ?", bcnmafianft.NftCrdStCdSale, pCartNftPch.CartNftSaleNo)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(int(pCartNftPch.PchQnt))
	rows, err := dbNftCrdInfo.Rows()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Rows")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, errMsg)
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
	}

	// 카르텔 NFT 결제 정보
	cartNftPmtInfo := dbmlmafiacart.CartNftPmtInfo{
		CartNftPmtRegId:       utility.MakeBizID("NP", 4),
		CartNftSaleRegId:      saleInfo.CartNftSaleRegId,
		PmtMmbRegId:           pMmbInfo.MmbRegId,
		CartNftPmtNo:          utility.MakeBizNumber("NP", 18),
		PmtReqdt:              srvrTime,
		PmtCpldt:              sql.NullTime{},
		PmtStCd:               bcnmafiassc.PmtStCdPaying,
		PmtMetdCd:             pmtMetdInfo.PmtMetdCd,
		PmtMnyCd:              pmtMetdInfo.PmtMnyCd,
		TotPmtNftQnt:          decimal.NewFromInt(pCartNftPch.PchQnt),
		TotPmtAmt:             srvrSalePriceQnt.Mul(decimal.NewFromInt(pCartNftPch.PchQnt)),
		TotPmtDcAmt:           dcAmt.Mul(decimal.NewFromInt(pCartNftPch.PchQnt)),
		DcAfPmtAmt:            discountedPmtAmtQnt.Mul(decimal.NewFromInt(pCartNftPch.PchQnt)),
		DcAfPmtAmtAdtx:        decimal.Zero,
		LstPmtAmt:             srvrLstPmtAmtQnt,
		CartNftSalePriceRegId: pmtMetdInfo.CartNftSalePriceRegId,
	}

	if err := tx.Create(&cartNftPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
	}

	switch pmtMetdInfo.PmtMetdCd {
	case bcnmafianft.PmtMetdCdCoinTkn:
		// 가상화폐
		// 회원 지갑 가져옴
		var wltInfo dbmlmafiawlt.MmbWlt
		dbMmbWltInfo := tx.Select(`
			mmb_reg_id,
			wlt_addr,
			blkchn_dv_cd,
			coin_tkn_cd,
			wlt_nm,
			wlt_st_cd,
			prvkey_file_path,
			wlt_psw,
			hold_coin_qnt,
			biz_wlt_reg_id,
			wlt_reg_seq
		`)
		dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
		dbMmbWltInfo = dbMmbWltInfo.Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND wlt_st_cd = ?", pMmbInfo.MmbRegId, pmtMetdInfo.CoinTknCd, bcnmafiacommon.WltStatusUse)
		dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
		if err := dbMmbWltInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbMmbWltInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftPchReqInfo-->totalPrice", "회원 보유 코인", wltInfo.HoldCoinQnt.String())

		// nft 판매 가격보다 보유 밸런스가 작을 때
		if srvrLstPmtAmtQnt.Cmp(wltInfo.HoldCoinQnt) > 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->balance Cmp")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800011, "보유: "+wltInfo.HoldCoinQnt.String()+", 총 가격: "+srvrLstPmtAmtQnt.String())
			return false, bcnmafiacommon.E001800011, bcnmafiacommon.E001800011Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 구매자 회원 지갑 이력 생성
		mmbWltHist := dbmlmafiawlt.MmbWltHist{
			LogCredt:       srvrTime,
			MmbRegId:       pMmbInfo.MmbRegId,
			WltRegSeq:      wltInfo.WltRegSeq,
			BlkchnDvCd:     wltInfo.BlkchnDvCd,
			CoinTknCd:      wltInfo.CoinTknCd,
			WltNm:          wltInfo.WltNm,
			WltStCd:        wltInfo.WltStCd,
			PrvkeyFilePath: wltInfo.PrvkeyFilePath,
			WltAddr:        wltInfo.WltAddr,
			WltPsw:         wltInfo.WltPsw,
			HoldCoinQnt:    wltInfo.HoldCoinQnt,
			BizWltRegId:    wltInfo.BizWltRegId,
			WltHistDvCd:    bcnmafiawlt.WltHistDvCdNftBuy,
			Regdt:          srvrTime,
			Regr:           "",
		}

		if err := tx.Create(&mmbWltHist).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->db.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		var trmsStCd string
		switch pmtMetdInfo.CoinTknCd {
		case bcnmafiacommon.CoinTknKlay, bcnmafiacommon.CoinTknEth, bcnmafiacommon.CoinTknMatic:
			trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
		case bcnmafiacommon.CoinTknKlayMafi, bcnmafiacommon.CoinTknEthReap:
			trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
		}

		// 지갑 거래 정보는 총구매금액으로 한 건의 거래로 처리
		wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:     utility.MakeBizID("T", 5),
			BlkchnDvCd:    wltInfo.BlkchnDvCd,
			CoinTknCd:     wltInfo.CoinTknCd,
			WltTrscDvCd:   bcnmafiawlt.WltTrscDvCdBuy,
			TrmsDvCd:      trmsStCd,
			TrmsStCd:      bcnmafiacommon.TxStatusS,
			WdrwMmbRegId:  pMmbInfo.MmbRegId,
			WdrwWltAddr:   wltInfo.WltAddr,
			RcvMmbRegId:   "",
			RcvWltAddr:    "",
			SmctrtAddr:    "",
			TrmsCoin:      srvrLstPmtAmtQnt,
			TrmsCoinComm:  decimal.Zero, // 테이블 거래는 수수료 0
			TrsnId:        "",
			MmbRegId:      pMmbInfo.MmbRegId,
			WltTrscNo:     utility.MakeBizNumber("W", 19),
			WltRegSeq:     wltInfo.WltRegSeq,
			InoutDvCd:     bcnmafiawlt.InoutDvCdIn,
			TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
			PlfrmTrmsComm: decimal.Zero,
		}

		// 지갑거래정보 테이블에 거래남김
		if err := tx.Create(&wltTrscInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}
		cartNftPmtInfo.WltPmtTrscRegId = wltTrscInfo.TrscRegId

		var cartNftTrscInfos []dbmlmafiacart.CartNftTrscInfo
		var cartNftPmtNfts []dbmlmafiacart.CartNftPmtNft
		for rows.Next() {
			var (
				cartNftPch bmlmafiasale.CartNftPchInfo
				blkchnDvCd string
			)
			crdInfoRowErr := rows.Scan(&cartNftRegId, &cartNftPch.CartNftNo, &cartNftPch.CartNftImgUrl, &cartNftPch.CartNftKindNm, &cartNftPch.CartNftKindImgUrl, &cartNftPch.CartNftCtgrNm, &cartNftPch.CartNftCtgrImgUrl, &nftTknId, &blkchnDvCd)
			if crdInfoRowErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Scan")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, crdInfoRowErr.Error())
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			cartNftPch.PmtAmtQnt = discountedPmtAmtQnt.String()

			// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
			dbNftUpdates := tx.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ? AND LENGTH(cur_ownr_mmb_reg_id) = 0 OR cur_ownr_mmb_reg_id IS NULL", cartNftRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "cart_nft_st_cd": bcnmafianft.NftCrdStCdHeld, "moddt": srvrTime})
			if err := dbNftUpdates.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbNftUpdates.Updates", "cart_nft_reg_id", cartNftRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			if dbNftUpdates.RowsAffected == 0 {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbNftUpdates.Updates result 0", "nft소우쥬 업데이트 타겟이 존재하지 않음")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			cartNftTrscInfo := dbmlmafiacart.CartNftTrscInfo{
				CartNftTrscRegId: utility.MakeBizID("CT", 4),
				CartNftSaleRegId: saleInfo.CartNftSaleRegId,
				CartNftRegId:     cartNftRegId,
				InoutDvCd:        bcnmafiawlt.InoutDvCdIn,
				TrscDvCd:         bcnmafianft.TrscDvCdBuy,
				TnsfMmbRegId:     "",
				TnsfWltAddr:      "",
				UdtkMmbRegId:     pMmbInfo.MmbRegId,
				UdtkWltAddr:      wltInfo.WltAddr,
				Trddy:            srvrTime,
				TrscCpldt:        sql.NullTime{Time: srvrTime, Valid: true},
				NftTrscStCd:      bcnmafianft.NftTrscStCdPurchased,
				NftTknId:         nftTknId,
				NftTrscNo:        utility.MakeBizNumber("T", 19),
			}

			cartNftPmtNft := dbmlmafiacart.CartNftPmtNft{
				CartNftPmtRegId:  cartNftPmtInfo.CartNftPmtRegId,
				CartNftTrscRegId: cartNftTrscInfo.CartNftTrscRegId,
				PmtMnyCd:         pmtMetdInfo.PmtMnyCd,
				PmtAmt:           discountedPmtAmtQnt,
				Regdt:            srvrTime,
			}

			cartNftTrscInfos = append(cartNftTrscInfos, cartNftTrscInfo)
			cartNftPmtNfts = append(cartNftPmtNfts, cartNftPmtNft)
			ret.CartNftPchList = append(ret.CartNftPchList, cartNftPch)
		}

		// 판매정보에 판매수량 업데이트
		saleInfoUpdates := tx.Exec(`
			UPDATE cart_nft_sale_info
			SET sale_cplt_qnt = ?, moddt = ?
			WHERE cart_nft_sale_reg_id = ? AND sale_cplt_qnt = ? AND sale_qnt >= ?
		`, saleCpltQnt, srvrTime, saleInfo.CartNftSaleRegId, saleInfo.SaleCpltQnt, saleCpltQnt)
		if err := saleInfoUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->saleInfoUpdates.Exec")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		if saleInfoUpdates.RowsAffected == 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->saleInfoUpdates.Exec result 0")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 카르텔 NFT 거래 정보 테이블에 거래남김
		if err := tx.Create(&cartNftTrscInfos).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 카르텔 NFT 결제 NFT 테이블에 맵핑정보 남김
		if err := tx.Create(&cartNftPmtNfts).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 구매후 갱신되어야할 회원 밸런스값 (보유밸런스 - 판매가격)
		afterBuyQnt := wltInfo.HoldCoinQnt.Sub(srvrLstPmtAmtQnt)

		dbWltInfoUpdates := tx.Exec(`
			UPDATE mmb_wlt
			SET hold_coin_qnt = hold_coin_qnt - ?, moddt = ?
			WHERE mmb_reg_id = ? AND coin_tkn_cd = ? AND hold_coin_qnt >= ?
		`, srvrLstPmtAmtQnt, srvrTime, pMmbInfo.MmbRegId, pmtMetdInfo.CoinTknCd, afterBuyQnt)
		if err := dbWltInfoUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbWltInfoUpdates.Exec", "mmb_reg_id", pMmbInfo.MmbRegId, "coin_token_code", pmtMetdInfo.CoinTknCd, "afterBuyQnt", afterBuyQnt.String())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 업데이트 대상이 없는 경우 에러로 간주
		if dbWltInfoUpdates.RowsAffected == 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbWltInfoUpdates.Exec result 0")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, dbWltInfoUpdates.RowsAffected)
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		cpltTime, _ := utility.GetSrvrTime(db)
		cartNftPmtInfo.PmtCpldt = sql.NullTime{Time: cpltTime, Valid: true}
		cartNftPmtInfo.PmtStCd = bcnmafiassc.PmtStCdPayed

		dbNftPmtInfoUpdates := tx.Table("cart_nft_pmt_info").Where("cart_nft_pmt_reg_id = ?", cartNftPmtInfo.CartNftPmtRegId).Updates(&cartNftPmtInfo)
		if err := dbNftPmtInfoUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Updates", "CartNftPmtRegId", cartNftPmtInfo.CartNftPmtRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		if err := tx.Commit().Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Updates", "CartNftPmtRegId", cartNftPmtInfo.CartNftPmtRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

	case bcnmafianft.PmtMetdCdPint:
		// 포인트
		// 포인트 정보 쿼리
		var pintInfo dbmlmafiapint.Pint
		dbPintInfo := db.Table("pint")
		dbPintInfo = dbPintInfo.Where("pint_st_cd = ? AND pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
		dbPintInfo = dbPintInfo.Take(&pintInfo)
		if err := dbPintInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbPintInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		ok, errCd, errMsg, mmbHoldPintInfo := GetMmbHoldPintInfo(db, pMmbInfo, pMmbInfo.MmbRegId)
		if !ok {
			tx.Rollback()
			return ok, errCd, errMsg, bmlmafiasale.CartNftPchReply{}
		}

		// nft판매 가격보다 보유 포인트가 적을 때
		if srvrLstPmtAmtQnt.Cmp(decimal.NewFromInt(mmbHoldPintInfo.HoldPint)) > 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->compare price", "hold", mmbHoldPintInfo.HoldPint, "server", srvrLstPmtAmtQnt.String())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300008)
			return false, bcnmafiacommon.E002300008, bcnmafiacommon.E002300008Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 포인트 사용 처리
		ok, err := PintUseProcWithTx(tx, pMmbInfo, mmbHoldPintInfo.HoldPint, srvrLstPmtAmtQnt.BigInt().Int64(), bcnmafiapint.PintUseCdNftPch, cartNftPmtInfo.CartNftPmtRegId)
		if !ok {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->PintUseProcWithTx")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 포인트 사용 등록 아이디 쿼리
		dbPintUseInfo := tx.Select("pint_use_reg_id")
		dbPintUseInfo = dbPintUseInfo.Table("pint_use")
		dbPintUseInfo = dbPintUseInfo.Where("reln_ky = ?", cartNftPmtInfo.CartNftPmtRegId)
		dbPintUseInfo = dbPintUseInfo.Take(&cartNftPmtInfo.PintUseRegId)
		if err := dbPintUseInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbPintUseInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		var cartNftTrscInfos []dbmlmafiacart.CartNftTrscInfo
		var cartNftPmtNfts []dbmlmafiacart.CartNftPmtNft
		for rows.Next() {
			var (
				cartNftPch bmlmafiasale.CartNftPchInfo
				blkchnDvCd string
			)
			crdInfoRowErr := rows.Scan(&cartNftRegId, &cartNftPch.CartNftNo, &cartNftPch.CartNftImgUrl, &cartNftPch.CartNftKindNm, &cartNftPch.CartNftKindImgUrl, &cartNftPch.CartNftCtgrNm, &cartNftPch.CartNftCtgrImgUrl, &nftTknId, &blkchnDvCd)
			if crdInfoRowErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Scan")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, crdInfoRowErr.Error())
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			cartNftPch.PmtAmtQnt = discountedPmtAmtQnt.Add(vat).String()

			// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
			dbNftUpdates := tx.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ? AND LENGTH(cur_ownr_mmb_reg_id) = 0 OR cur_ownr_mmb_reg_id IS NULL", cartNftRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "cart_nft_st_cd": bcnmafianft.NftCrdStCdHeld, "moddt": srvrTime})
			if err := dbNftUpdates.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbNftUpdates.Updates", "cart_nft_reg_id", cartNftRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			if dbNftUpdates.RowsAffected == 0 {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbNftUpdates.Updates result 0", "card소우쥬 업데이트 타겟이 존재하지 않음")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			// 회원 지갑 가져옴
			var wltInfo dbmlmafiawlt.MmbWlt
			dbMmbWltInfo := tx.Select("wlt_addr")
			dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
			dbMmbWltInfo = dbMmbWltInfo.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND wlt_st_cd = ?", pMmbInfo.MmbRegId, blkchnDvCd, bcnmafiacommon.WltStatusUse)
			dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
			if err := dbMmbWltInfo.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbMmbWltInfo.Take")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			cartNftTrscInfo := dbmlmafiacart.CartNftTrscInfo{
				CartNftTrscRegId: utility.MakeBizID("CT", 4),
				CartNftSaleRegId: saleInfo.CartNftSaleRegId,
				CartNftRegId:     cartNftRegId,
				InoutDvCd:        bcnmafiawlt.InoutDvCdIn,
				TrscDvCd:         bcnmafianft.TrscDvCdBuy,
				TnsfMmbRegId:     "",
				TnsfWltAddr:      "",
				UdtkMmbRegId:     pMmbInfo.MmbRegId,
				UdtkWltAddr:      wltInfo.WltAddr,
				Trddy:            srvrTime,
				TrscCpldt:        sql.NullTime{Time: srvrTime, Valid: true},
				NftTrscStCd:      bcnmafianft.NftTrscStCdPurchased,
				NftTknId:         nftTknId,
				NftTrscNo:        utility.MakeBizNumber("T", 19),
			}

			cartNftPmtNft := dbmlmafiacart.CartNftPmtNft{
				CartNftPmtRegId:  cartNftPmtInfo.CartNftPmtRegId,
				CartNftTrscRegId: cartNftTrscInfo.CartNftTrscRegId,
				PmtMnyCd:         pmtMetdInfo.PmtMnyCd,
				PmtAmt:           srvrSalePriceQnt,
				Regdt:            srvrTime,
			}

			cartNftTrscInfos = append(cartNftTrscInfos, cartNftTrscInfo)
			cartNftPmtNfts = append(cartNftPmtNfts, cartNftPmtNft)
			ret.CartNftPchList = append(ret.CartNftPchList, cartNftPch)
		}

		// 판매정보에 판매수량 업데이트
		saleInfoUpdates := tx.Exec(`
			UPDATE cart_nft_sale_info
			SET sale_cplt_qnt = ?, moddt = ?
			WHERE cart_nft_sale_reg_id = ? AND sale_cplt_qnt = ? AND sale_qnt >= ?
		`, saleCpltQnt, srvrTime, saleInfo.CartNftSaleRegId, saleInfo.SaleCpltQnt, saleCpltQnt)
		if err := saleInfoUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->saleInfoUpdates.Exec")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		if saleInfoUpdates.RowsAffected == 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->saleInfoUpdates.Exec result 0")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 카르텔 NFT 거래 정보 테이블에 거래남김
		if err := tx.Create(&cartNftTrscInfos).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 카르텔 NFT 결제 NFT 테이블에 맵핑정보 남김
		if err := tx.Create(&cartNftPmtNfts).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		cpltTime, _ := utility.GetSrvrTime(db)
		cartNftPmtInfo.PmtCpldt = sql.NullTime{Time: cpltTime, Valid: true}
		cartNftPmtInfo.PmtStCd = bcnmafiassc.PmtStCdPayed

		dbNftPmtInfoUpdates := tx.Table("cart_nft_pmt_info").Where("cart_nft_pmt_reg_id = ?", cartNftPmtInfo.CartNftPmtRegId).Updates(&cartNftPmtInfo)
		if err := dbNftPmtInfoUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Updates", "CartNftPmtRegId", cartNftPmtInfo.CartNftPmtRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		if err := tx.Commit().Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Updates", "CartNftPmtRegId", cartNftPmtInfo.CartNftPmtRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

	case bcnmafianft.PmtMetdCdCreditCard:
		// 신용카드

		// 할인 후 결제금액 부가세 설정
		cartNftPmtInfo.DcAfPmtAmtAdtx = vat.Mul(decimal.NewFromInt(pCartNftPch.PchQnt))

		// 신용카드 정보 확인
		var mmbLegtPmtMetdInfo dbmlmafiapmt.MmbLegtPmtMetdInfo
		dbMmbLegtPmtMetdInfo := db.Table("mmb_legt_pmt_metd_info")
		dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Where("mmb_reg_id = ? AND pmt_metd_no = ? AND pmt_metd_st_cd = ?", pMmbInfo.MmbRegId, pCartNftPch.PmtMetdNo, bcnmafiapmt.PmtMetdStCdUse)
		dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Take(&mmbLegtPmtMetdInfo)
		if err := dbMmbLegtPmtMetdInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbMmbLegtPmtMetdInfo.Take", "신용카드정보를 찾을 수 없음")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}
		cartNftPmtInfo.PmtMetdRegId = mmbLegtPmtMetdInfo.PmtMetdRegId

		var cartNftTrscInfos []dbmlmafiacart.CartNftTrscInfo
		var cartNftPmtNfts []dbmlmafiacart.CartNftPmtNft
		for rows.Next() {
			var (
				cartNftPch bmlmafiasale.CartNftPchInfo
				blkchnDvCd string
			)
			crdInfoRowErr := rows.Scan(&cartNftRegId, &cartNftPch.CartNftNo, &cartNftPch.CartNftImgUrl, &cartNftPch.CartNftKindNm, &cartNftPch.CartNftKindImgUrl, &cartNftPch.CartNftCtgrNm, &cartNftPch.CartNftCtgrImgUrl, &nftTknId, &blkchnDvCd)
			if crdInfoRowErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Scan")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, crdInfoRowErr.Error())
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			cartNftPch.PmtAmtQnt = discountedPmtAmtQnt.Add(vat).String()

			// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
			dbNftUpdates := tx.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ? AND LENGTH(cur_ownr_mmb_reg_id) = 0 OR cur_ownr_mmb_reg_id IS NULL", cartNftRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "cart_nft_st_cd": bcnmafianft.NftCrdStCdHeld, "moddt": srvrTime})
			if err := dbNftUpdates.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbNftUpdates.Updates", "cart_nft_reg_id", cartNftRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			if dbNftUpdates.RowsAffected == 0 {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbNftUpdates.Updates result 0", "card소우쥬 업데이트 타겟이 존재하지 않음")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			// 회원 지갑 가져옴
			var wltInfo dbmlmafiawlt.MmbWlt
			dbMmbWltInfo := tx.Select("wlt_addr")
			dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
			dbMmbWltInfo = dbMmbWltInfo.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND wlt_st_cd = ?", pMmbInfo.MmbRegId, blkchnDvCd, bcnmafiacommon.WltStatusUse)
			dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
			if err := dbMmbWltInfo.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->dbMmbWltInfo.Take")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
				return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
			}

			cartNftTrscInfo := dbmlmafiacart.CartNftTrscInfo{
				CartNftTrscRegId: utility.MakeBizID("CT", 4),
				CartNftSaleRegId: saleInfo.CartNftSaleRegId,
				CartNftRegId:     cartNftRegId,
				InoutDvCd:        bcnmafiawlt.InoutDvCdIn,
				TrscDvCd:         bcnmafianft.TrscDvCdBuy,
				TnsfMmbRegId:     "",
				TnsfWltAddr:      "",
				UdtkMmbRegId:     pMmbInfo.MmbRegId,
				UdtkWltAddr:      wltInfo.WltAddr,
				Trddy:            srvrTime,
				TrscCpldt:        sql.NullTime{Time: srvrTime, Valid: true},
				NftTrscStCd:      bcnmafianft.NftTrscStCdPurchased,
				NftTknId:         nftTknId,
				NftTrscNo:        utility.MakeBizNumber("T", 19),
			}

			cartNftPmtNft := dbmlmafiacart.CartNftPmtNft{
				CartNftPmtRegId:  cartNftPmtInfo.CartNftPmtRegId,
				CartNftTrscRegId: cartNftTrscInfo.CartNftTrscRegId,
				PmtMnyCd:         pmtMetdInfo.PmtMnyCd,
				PmtAmt:           discountedPmtAmtQnt.Add(vat),
				Regdt:            srvrTime,
			}

			cartNftTrscInfos = append(cartNftTrscInfos, cartNftTrscInfo)
			cartNftPmtNfts = append(cartNftPmtNfts, cartNftPmtNft)
			ret.CartNftPchList = append(ret.CartNftPchList, cartNftPch)
		}

		// 판매정보에 판매수량 업데이트
		saleInfoUpdates := tx.Exec(`
			UPDATE cart_nft_sale_info
			SET sale_cplt_qnt = ?, moddt = ?
			WHERE cart_nft_sale_reg_id = ? AND sale_cplt_qnt = ? AND sale_qnt >= ?
		`, saleCpltQnt, srvrTime, saleInfo.CartNftSaleRegId, saleInfo.SaleCpltQnt, saleCpltQnt)
		if err := saleInfoUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->saleInfoUpdates.Exec")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		if saleInfoUpdates.RowsAffected == 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->saleInfoUpdates.Exec result 0")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 카르텔 NFT 거래 정보 테이블에 거래남김
		if err := tx.Create(&cartNftTrscInfos).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// 카르텔 NFT 결제 NFT 테이블에 맵핑정보 남김
		if err := tx.Create(&cartNftPmtNfts).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// aws secrets manager에서 저장된 key-value쌍 데이터들을 가져옴
		var secrets utility.Secrets
		smClient, err := awssdk.NewSecretsManagerClient()
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->NewSecretsManagerClient")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		value, err := smClient.GetSecretValue(app.GetConfig().PgSecretName)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->GetSecretValue")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		if err := json.Unmarshal([]byte(value), &secrets); err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Unmarshal")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		// pg사의 계정정보로 로그인 후 토큰발급
		err, loginRes := utility.Login(secrets)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Login err")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		if loginRes.Status != http.StatusOK {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Login response err", "loginRes.Status: ", loginRes.Status, "loginRes.Message: ", loginRes.Message)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		/*********************************신용카드결제*********************************/

		var cardCate string
		switch mmbLegtPmtMetdInfo.PmtMetdDvCd {
		case bcnmafiassc.PmtMetdDvCdPrvt:
			// 개인
			cardCate = "0"
		case bcnmafiassc.PmtMetdDvCdCorp:
			// 법인
			cardCate = "1"
		}

		// 빌키결제 요청
		payInfo := utility.BillKeyPayReq{
			BillingToken: mmbLegtPmtMetdInfo.PmtTkn,
			BuyerTel:     pMmbInfo.CphoneNo,
			CardCate:     cardCate,
			GoodsName:    "NFT",
			Installment:  "0",
			InterestFree: "",
			Payload:      cartNftRegId,
			ProductType:  1,
			TaxFlag:      "00",
			TestPay:      app.GetConfig().PgTestYn,
			TotalAmount:  srvrLstPmtAmtQnt.String(),
			VatAmount:    vat.String(),
		}
		err, payRes := utility.BillKeyApiRequest(loginRes.Content.AccessToken, "billkeypay", payInfo)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->BillKeyApiRequest")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		if !utility.ResValidator(&payRes).ResValid() {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->BillKeyApiRequest response err")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftPchReqInfo-->payInfo", "approvalNumber", *payRes.Content.ApprovalNumber, "transeq", *payRes.Content.Transeq)

		// 망취소
		var isCompl bool
		defer func() {
			if !isCompl {
				tx.Rollback()
				if ok, payCancelRes := VoidTransaction(loginRes.Content.AccessToken, pMmbInfo, srvrLstPmtAmtQnt, payRes); ok {
					canclDt, _ := utility.GetSrvrTime(db)

					cartNftPmtInfo.PmtStCd = bcnmafiassc.PmtStCdPayFailed // 결제실패
					cartNftPmtInfo.PmtCancldt = sql.NullTime{Valid: true, Time: canclDt}
					cartNftPmtInfo.CanTrsnId = *payCancelRes.Content.TranSeq
					// cartNftPmtInfo.LegtCanTrsnNo = *payCancelRes.Content.TranSeq
					cartNftPmtInfo.PmtCanRsn = "결제오류"

					if err := db.Table("cart_nft_pmt_info").Where("cart_nft_pmt_reg_id = ?", cartNftPmtInfo.CartNftPmtRegId).Updates(&cartNftPmtInfo).Error; err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Cancel Trsc Create", "CartNftPmtRegId", cartNftPmtInfo.CartNftPmtRegId)
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
					}
				}
			}
		}()

		cpltTime, _ := utility.GetSrvrTime(db)

		cartNftPmtInfo.PmtStCd = bcnmafiassc.PmtStCdPayed // 결제완료
		cartNftPmtInfo.LegtPmtApvNo = *payRes.Content.ApprovalNumber
		cartNftPmtInfo.PmtTrsnId = *payRes.Content.Transeq
		// cartNftPmtInfo.LegtTrsnNo = *payRes.Content.Transeq
		cartNftPmtInfo.PgTrscNo = *payRes.Content.ID
		cartNftPmtInfo.PgOrdrNo = *payRes.Content.OrderNo
		cartNftPmtInfo.PmtCpldt = sql.NullTime{Time: cpltTime, Valid: true}

		if err := tx.Table("cart_nft_pmt_info").Where("cart_nft_pmt_reg_id = ?", cartNftPmtInfo.CartNftPmtRegId).Updates(&cartNftPmtInfo).Error; err != nil {
			isCompl = false
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Updates", "CartNftPmtRegId", cartNftPmtInfo.CartNftPmtRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		if err := tx.Commit().Error; err != nil {
			isCompl = false
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftPchReqInfo-->Updates", "CartNftPmtRegId", cartNftPmtInfo.CartNftPmtRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
			return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftPchReply{}
		}

		isCompl = true
	}

	ret.PmtMnyNm = pmtMetdInfo.PmtMnyNm
	ret.LstPmtAmtQnt = srvrLstPmtAmtQnt.String()

	return true, "", "", ret
}

// CartNftSaleListInqReqInfoTemp : 카르텔 NFT 인앱 판매 목록 조회
// @Summary : 카르텔 NFT 인앱 판매 목록을 반환한다.
// @Description :
func CartNftSaleListInqReqInfoTemp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNftSaleListInq *bmlmafiasale.CartNftSaleListInq) (bool, string, string, bmlmafiasale.CartNftSaleListInqReply) {
	var ret bmlmafiasale.CartNftSaleListInqReply

	var cartNftXpsPsnCd string
	switch pMmbInfo.CntnDvCd {
	case bcnmafiamem.CntnDvApp:
		cartNftXpsPsnCd = bcnmafiasale.CartNftXpsPsnCdLaunchPadMbleItrd1 // 모바일용
	case bcnmafiamem.CntnDvWeb:
		cartNftXpsPsnCd = bcnmafiasale.CartNftXpsPsnCdLaunchPadPcItrd1 // PC용
	case bcnmafiamem.CntnDvMblWeb:
		cartNftXpsPsnCd = bcnmafiasale.CartNftXpsPsnCdLaunchPadMbleItrd1 // 모바일용
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftSaleListInqReqInfo->dbSaleInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300003, "올바르지 않은 접속구분코드: %s", pMmbInfo.CntnDvCd)
		return false, bcnmafiacommon.E002300003, bcnmafiacommon.E002300003Msg, bmlmafiasale.CartNftSaleListInqReply{}
	}

	dbSaleInfo := db.Select(`
        c.cart_no,
        c.cart_nm,
        cnsi.cart_nft_sale_no,
        cnsi.sale_nm,
        cnspi.sale_price,
        DATE_FORMAT(cnsi.sale_strdt, '%m/%d') as sale_strdt,
        DATE_FORMAT(cnsi.sale_enddt, '%m/%d') as sale_enddt,
        cnsimg.cart_nft_sale_img_no,
        cnsimg.cart_nft_xps_psn_cd as xps_psn_cd, 
        cnsimg.file_logic_path as sale_img_file_path,
        cnsi.sale_st_cd,
        cc1.com_cd_nm as sale_st_nm
    `)
	dbSaleInfo = dbSaleInfo.Table("cart_nft_sale_info cnsi")
	dbSaleInfo = dbSaleInfo.Joins("JOIN cart c ON c.cart_reg_id = cnsi.cart_reg_id")
	dbSaleInfo = dbSaleInfo.Joins("JOIN cart_nft_sale_price_info cnspi ON cnspi.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbSaleInfo = dbSaleInfo.Joins("LEFT OUTER JOIN (SELECT * FROM cart_nft_sale_img WHERE cart_nft_xps_psn_cd = ?) cnsimg ON cnsimg.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id", cartNftXpsPsnCd)
	dbSaleInfo = dbSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA002' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsi.sale_st_cd")
	dbSaleInfo = dbSaleInfo.Where("cnspi.pmt_metd_cd = ? AND cnspi.price_apcl_st_cd = ? AND cnsi.sale_st_cd NOT IN (?, ?) AND cnspi.pmt_mny_cd = ?", bcnmafianft.PmtMetdCdCreditCard, bcnmafiasale.PriceApclStCdApcl, bcnmafiasale.SaleStCdReg, bcnmafiasale.SaleStCdDel, bcnmafiapmt.PmtMnyCdInAppKrw)
	dbSaleInfo = dbSaleInfo.Scan(&ret.CartNftSaleList)
	if err := dbSaleInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftSaleListInqReqInfo2->dbSaleInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300003, err.Error())
		return false, bcnmafiacommon.E002300003, bcnmafiacommon.E002300003Msg, bmlmafiasale.CartNftSaleListInqReply{}
	}

	// null반환 방지 코드
	if ret.CartNftSaleList == nil {
		ret.CartNftSaleList = make([]bmlmafiasale.CartNftSale, 0)
	}

	return true, "", "", ret
}

// CartNftIapPchVrfcReqInfo : 카르텔 NFT 인앱 구매 검증
// @Summary : 카르텔 NFT 인앱 판매 목록을 반환한다.
// @Description :
func CartNftIapPchVrfcReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNftIapPchVrfc *bmlmafiasale.CartNftIapPchVrfc) (bool, string, string, bmlmafiasale.CartNftIapPchVrfcReply) {
	var ret bmlmafiasale.CartNftIapPchVrfcReply

	// 인앱구매 검증
	transactionID, err := VrfcRcpt(pMmbInfo, pCartNftIapPchVrfc.PchTkn, pCartNftIapPchVrfc.CartNftSaleNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo->VrfcIapTrsc", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// 판매중인지 확인
	var isSale bool
	dbIsSale := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart_nft_sale_info
			WHERE cart_nft_sale_no = ? AND sale_st_cd = ? AND NOW() BETWEEN sale_strdt AND DATE_ADD(DATE(sale_enddt), INTERVAL 1 DAY)
		)
	`, pCartNftIapPchVrfc.CartNftSaleNo, bcnmafiasale.SaleStCdInProgress)
	dbIsSale = dbIsSale.Take(&isSale)
	if err := dbIsSale.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo->dbSaleInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	if !isSale {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo->dbSaleInfo.Take result false")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300007)
		return false, bcnmafiacommon.E002300007, bcnmafiacommon.E002300007Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// 인앱에서는 1요청 1NFT구매
	pchQnt := int64(1)
	pchQntDec := decimal.NewFromInt(pchQnt)

	// 판매 정보 쿼리
	var saleInfo dbmlmafiasale.CartNftSaleInfo
	dbSaleInfo := db.Select("dc_sale_yn, sale_qnt, sale_cplt_qnt, cart_nft_sale_reg_id")
	dbSaleInfo = dbSaleInfo.Table("cart_nft_sale_info")
	dbSaleInfo = dbSaleInfo.Where("cart_nft_sale_no = ?", pCartNftIapPchVrfc.CartNftSaleNo)
	dbSaleInfo = dbSaleInfo.Take(&saleInfo)
	if err := dbSaleInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo->dbSaleInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// 판매가능한 nft 갯수 확인
	saleCpltQnt := saleInfo.SaleCpltQnt + pchQnt
	if saleCpltQnt >= saleInfo.SaleQnt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->compare saleQnt to saleCpltQnt", saleInfo.SaleQnt, saleCpltQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// 인앱 판매 가격 정보 쿼리
	var salePrice decimal.Decimal
	dbSalePriceInfo := db.Select("sale_price")
	dbSalePriceInfo = dbSalePriceInfo.Table("cart_nft_sale_price_info")
	dbSalePriceInfo = dbSalePriceInfo.Where("cart_nft_sale_reg_id = ? AND pmt_metd_cd = ? AND pmt_mny_cd = ? AND price_apcl_st_cd = ?", saleInfo.CartNftSaleRegId, bcnmafianft.PmtMetdCdCreditCard, bcnmafiapmt.PmtMnyCdInAppKrw, bcnmafiasale.PriceApclStCdApcl)
	dbSalePriceInfo = dbSalePriceInfo.Take(&salePrice)
	if err := dbSalePriceInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo->dbSalePriceInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// 실제 판매가능한 카드 갯수가 충분한지 확인
	var crdCnt int64
	dbCrdCheck := db.Select("cn.cart_nft_reg_id")
	dbCrdCheck = dbCrdCheck.Table("cart_nft cn")
	dbCrdCheck = dbCrdCheck.Joins("JOIN cart_nft_sale_nft_settp cnsns ON cnsns.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCrdCheck = dbCrdCheck.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnsns.cart_nft_sale_reg_id")
	dbCrdCheck = dbCrdCheck.Where("cn.cart_nft_st_cd = ? AND cnsns.cart_nft_sale_reg_id = ?", bcnmafianft.NftCrdStCdSale, saleInfo.CartNftSaleRegId)
	dbCrdCheck = dbCrdCheck.Count(&crdCnt)
	if err := dbCrdCheck.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->dbCrdCheck.Count")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	if crdCnt < pchQnt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->compare crdCnt and pchQnt", "판매가능갯수", crdCnt, "구매요청갯수", pchQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300006)
		return false, bcnmafiacommon.E002300006, bcnmafiacommon.E002300006Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// NFT카드상태코드가 판매인 마피아카드 랜덤으로 뽑음
	var cartNftRegId string
	var nftTknId int64
	dbNftCrdInfo := db.Select(`
		cn.cart_nft_reg_id,
		cn.cart_nft_no,
		IFNULL(cni.file_logic_path, "") as cart_nft_img_url,
		cnk.nft_kind_nm as cart_nft_kind_nm,
		IFNULL(cnkif.file_logic_path, "") as cart_nft_kind_img_url,
		(SELECT nft_ctgr_nm FROM cart_nft_ctgr cnc WHERE cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id) as cart_nft_ctgr_nm,
		IFNULL((SELECT file_logic_path FROM cart_nft_ctgr_img_file cncif WHERE cncif.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id), "") as cart_nft_ctgr_img_url,
		cn.nft_tkn_id,
		cn.blkchn_dv_cd
	`)
	dbNftCrdInfo = dbNftCrdInfo.Table("cart_nft cn")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_sale_nft_settp cnsns ON cnsns.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnsns.cart_nft_sale_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("cn.cart_nft_st_cd = ? AND cnsi.cart_nft_sale_no = ?", bcnmafianft.NftCrdStCdSale, pCartNftIapPchVrfc.CartNftSaleNo)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(int(pchQnt))
	row := dbNftCrdInfo.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->Row")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, errMsg)
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// 카르텔 NFT 결제 정보
	cartNftPmtInfo := dbmlmafiacart.CartNftPmtInfo{
		CartNftPmtRegId:  utility.MakeBizID("NP", 4),
		CartNftSaleRegId: saleInfo.CartNftSaleRegId,
		PmtMmbRegId:      pMmbInfo.MmbRegId,
		CartNftPmtNo:     utility.MakeBizNumber("NP", 18),
		PmtReqdt:         srvrTime,
		PmtCpldt:         sql.NullTime{},
		PmtStCd:          bcnmafiassc.PmtStCdPaying,
		PmtMetdCd:        bcnmafianft.PmtMetdCdCreditCard,
		PmtMnyCd:         bcnmafiapmt.PmtMnyCdInAppKrw,
		TotPmtNftQnt:     pchQntDec,
		TotPmtAmt:        salePrice,
		TotPmtDcAmt:      decimal.Zero,
		DcAfPmtAmt:       salePrice,
		DcAfPmtAmtAdtx:   decimal.Zero,
		LstPmtAmt:        salePrice,
		LegtPmtApvNo:     transactionID + pCartNftIapPchVrfc.CartNftSaleNo,
	}

	if err := db.Create(&cartNftPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	var (
		cartNftPch bmlmafiasale.CartNftPchInfo
		blkchnDvCd string
	)
	err = row.Scan(&cartNftRegId, &cartNftPch.CartNftNo, &cartNftPch.CartNftImgUrl, &cartNftPch.CartNftKindNm, &cartNftPch.CartNftKindImgUrl, &cartNftPch.CartNftCtgrNm, &cartNftPch.CartNftCtgrImgUrl, &nftTknId, &blkchnDvCd)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->row.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	cartNftPch.PmtAmtQnt = salePrice.String()

	// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
	dbNftUpdates := tx.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ? AND LENGTH(cur_ownr_mmb_reg_id) = 0 OR cur_ownr_mmb_reg_id IS NULL", cartNftRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "cart_nft_st_cd": bcnmafianft.NftCrdStCdHeld, "moddt": srvrTime})
	if err := dbNftUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->dbNftUpdates.Updates", "cart_nft_reg_id", cartNftRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	if dbNftUpdates.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->dbNftUpdates.Updates result 0", "card소우쥬 업데이트 타겟이 존재하지 않음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// 회원 지갑 가져옴
	var wltInfo dbmlmafiawlt.MmbWlt
	dbMmbWltInfo := tx.Select("wlt_addr")
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND wlt_st_cd = ?", pMmbInfo.MmbRegId, blkchnDvCd, bcnmafiacommon.WltStatusUse)
	dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	cartNftTrscInfo := dbmlmafiacart.CartNftTrscInfo{
		CartNftTrscRegId: utility.MakeBizID("CT", 4),
		CartNftSaleRegId: saleInfo.CartNftSaleRegId,
		CartNftRegId:     cartNftRegId,
		InoutDvCd:        bcnmafiawlt.InoutDvCdIn,
		TrscDvCd:         bcnmafianft.TrscDvCdBuy,
		TnsfMmbRegId:     "",
		TnsfWltAddr:      "",
		UdtkMmbRegId:     pMmbInfo.MmbRegId,
		UdtkWltAddr:      wltInfo.WltAddr,
		Trddy:            srvrTime,
		TrscCpldt:        sql.NullTime{Time: srvrTime, Valid: true},
		NftTrscStCd:      bcnmafianft.NftTrscStCdPurchased,
		NftTknId:         nftTknId,
		NftTrscNo:        utility.MakeBizNumber("T", 19),
	}

	cartNftPmtNft := dbmlmafiacart.CartNftPmtNft{
		CartNftPmtRegId:  cartNftPmtInfo.CartNftPmtRegId,
		CartNftTrscRegId: cartNftTrscInfo.CartNftTrscRegId,
		PmtMnyCd:         bcnmafiapmt.PmtMnyCdInAppKrw,
		PmtAmt:           salePrice,
		Regdt:            srvrTime,
	}

	ret.CartNftPchList = append(ret.CartNftPchList, cartNftPch)

	// 판매정보에 판매수량 업데이트
	saleInfoUpdates := tx.Exec(`
		UPDATE cart_nft_sale_info
		SET sale_cplt_qnt = ?, moddt = ?
		WHERE cart_nft_sale_reg_id = ? AND sale_cplt_qnt = ? AND sale_qnt >= ?
	`, saleCpltQnt, srvrTime, saleInfo.CartNftSaleRegId, saleInfo.SaleCpltQnt, saleCpltQnt)
	if err := saleInfoUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->saleInfoUpdates.Exec")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	if saleInfoUpdates.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->saleInfoUpdates.Exec result 0")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005)
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// 카르텔 NFT 거래 정보 테이블에 거래남김
	if err := tx.Create(&cartNftTrscInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	// 카르텔 NFT 결제 NFT 테이블에 맵핑정보 남김
	if err := tx.Create(&cartNftPmtNft).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	cpltTime, _ := utility.GetSrvrTime(db)
	cartNftPmtInfo.PmtCpldt = sql.NullTime{Time: cpltTime, Valid: true}
	cartNftPmtInfo.PmtStCd = bcnmafiassc.PmtStCdPayed

	dbNftPmtInfoUpdates := tx.Table("cart_nft_pmt_info").Where("cart_nft_pmt_reg_id = ?", cartNftPmtInfo.CartNftPmtRegId).Updates(&cartNftPmtInfo)
	if err := dbNftPmtInfoUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->Updates", "CartNftPmtRegId", cartNftPmtInfo.CartNftPmtRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	if err := tx.Commit().Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftIapPchVrfcReqInfo-->tx.Commit", "CartNftPmtRegId", cartNftPmtInfo.CartNftPmtRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002300005, err.Error())
		return false, bcnmafiacommon.E002300005, bcnmafiacommon.E002300005Msg, bmlmafiasale.CartNftIapPchVrfcReply{}
	}

	return true, "", "", ret
}
