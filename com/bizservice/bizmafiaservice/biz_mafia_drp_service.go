package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiadrp "bcapi/com/bizmodels/mafia/drp"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiapmt "bcapi/database/dbmodels/mafia/pmt"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/utility"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gochain/web3"
	"github.com/pquerna/otp/totp"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func init() {
}

// function name :
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func drpfunctionname(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// MafNftCrdSaleInfoInq : 마피아 NFT 카드 판매 정보 조회
// @Summary : 마피아 NFT 카드의 판매 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiawlt.MafNftCrdSaleInfoInqReq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.MafNftCrdSaleInfoInqReply
func MafNftCrdSaleInfoInq(db *gorm.DB, pMafNftCrdSaleInfoInqReq *bmlmafiadrp.MafNftCrdSaleInfoInqReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.MafNftCrdSaleInfoInqReply) {
	var ret bmlmafiadrp.MafNftCrdSaleInfoInqReply

	dbMafNftSaleInfo := db.Select(`
		nft_sale_no,
        nft_crd_dv_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_dv_cd) as nft_crd_dv_nm,	
		nft_crd_grd_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_grd_cd) as nft_crd_grd_nm,
	    sale_qnt,
	    sale_cplt_qnt,
	    nft_nm,
	    nft_destn,
	    sale_st_cd,
	    (SELECT com_cd_nm FROM com_cd_info WHERE com_cd = sale_st_cd) as sale_st_nm,
	    sale_legt_dv_cd,
	    sale_legt_price,
	    sale_img_url,
		dc_sale_yn
	`)
	dbMafNftSaleInfo = dbMafNftSaleInfo.Table("sale_nft_crd")
	dbMafNftSaleInfo = dbMafNftSaleInfo.Where("sale_st_cd = 'NF01500004' and nft_crd_dv_cd = 'NF00100007' AND sale_strdt <= NOW() AND sale_enddt >= NOW()")
	dbMafNftSaleInfo = dbMafNftSaleInfo.Find(&ret)

	err := dbMafNftSaleInfo.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleListInq-->Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100003)
		return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
	}

	// klaytn 판매정보
	ok, errCd, errMsg, klayInfo := GetCoinTknSlInfo(db, pMmbInfo, ret.NftSaleNo, bcnmafiacommon.ChainKlaytn, bcnmafiacommon.CoinTknKlay, ret.SaleLegtDvCd, ret.SaleLegtPrice)
	if !ok {
		return ok, errCd, errMsg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
	}
	ret.SaleCoinTknList = append(ret.SaleCoinTknList, klayInfo)

	// mafi 판매정보
	ok, errCd, errMsg, mafiInfo := GetCoinTknSlInfo(db, pMmbInfo, ret.NftSaleNo, bcnmafiacommon.ChainKlaytn, bcnmafiacommon.CoinTknKlayMafi, ret.SaleLegtDvCd, ret.SaleLegtPrice)
	if !ok {
		return ok, errCd, errMsg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
	}
	ret.SaleCoinTknList = append(ret.SaleCoinTknList, mafiInfo)

	// reap 판매정보
	ok, errCd, errMsg, reapInfo := GetCoinTknSlInfo(db, pMmbInfo, ret.NftSaleNo, bcnmafiacommon.ChainEthereum, bcnmafiacommon.CoinTknEthReap, ret.SaleLegtDvCd, ret.SaleLegtPrice)
	if !ok {
		return ok, errCd, errMsg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
	}
	ret.SaleCoinTknList = append(ret.SaleCoinTknList, reapInfo)

	/*
		추후 결제 지원되는 코인토큰에 대해 SaleCoinTknList에 추가됨
	*/

	// 법정화폐 할인 정보
	var dcrate decimal.Decimal
	dbSaleLegtPriceDcInfo := db.Select("IFNULL(dcrt, 0)")
	dbSaleLegtPriceDcInfo = dbSaleLegtPriceDcInfo.Table("sale_nft_crd snc")
	dbSaleLegtPriceDcInfo = dbSaleLegtPriceDcInfo.Joins("LEFT OUTER JOIN sale_legt_price_dc_info slpdi ON slpdi.sale_nft_crd_reg_id = snc.sale_nft_crd_reg_id")
	dbSaleLegtPriceDcInfo = dbSaleLegtPriceDcInfo.Where("snc.sale_st_cd = 'NF01500004' AND snc.nft_crd_dv_cd = 'NF00100007' AND snc.sale_strdt <= NOW() AND snc.sale_enddt >= NOW()")
	dbSaleLegtPriceDcInfo = dbSaleLegtPriceDcInfo.Limit(1).Find(&dcrate)
	if err := dbSaleLegtPriceDcInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCoinTknSlInfo-->dbSaleLegtPriceDcInfo.Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
	}

	// 법정화폐 가격 정보
	dbSaleLegtPriceInfo := db.Select("IFNULL(sale_price, 0)")
	dbSaleLegtPriceInfo = dbSaleLegtPriceInfo.Table("sale_nft_crd snc")
	dbSaleLegtPriceInfo = dbSaleLegtPriceInfo.Joins("LEFT OUTER JOIN sale_legt_price_info slpi ON slpi.sale_nft_crd_reg_id = snc.sale_nft_crd_reg_id")
	dbSaleLegtPriceInfo = dbSaleLegtPriceInfo.Where("snc.sale_st_cd = 'NF01500004' AND snc.nft_crd_dv_cd = 'NF00100007' AND snc.sale_strdt <= NOW() AND snc.sale_enddt >= NOW()")
	dbSaleLegtPriceInfo = dbSaleLegtPriceInfo.Limit(1).Find(&ret.DcBefPmtMetdSalePrice)
	if err := dbSaleLegtPriceInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCoinTknSlInfo-->dbSaleLegtPriceInfo.Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
	}

	ret.PmtMetdSalePriceDcrt = dcrate.BigInt().Int64()
	ret.PmtMetdSalePrice = decimal.NewFromInt(ret.DcBefPmtMetdSalePrice).Mul(decimal.NewFromInt(100).Sub(dcrate).Div(decimal.NewFromInt(100))).BigInt().Int64()

	return true, "", "", ret
}

// MafNftCrdPchInfoInq : 마피아 NFT 카드 구매 정보 조회
// @Summary : 마피아 NFT 카드의 구매 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiawlt.MafNftCrdPchInfoInqReq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.MafNftCrdPchInfoInqReply
func MafNftCrdPchInfoInq(db *gorm.DB, pMafNftCrdPchInfoInqReq *bmlmafiadrp.MafNftCrdPchInfoInqReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.MafNftCrdPchInfoInqReply) {
	var ret bmlmafiadrp.MafNftCrdPchInfoInqReply

	dbMafNftSaleInfo := db.Select(`
		nft_sale_no,
        nft_crd_dv_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_dv_cd) as nft_crd_dv_nm,	
		nft_crd_grd_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_grd_cd) as nft_crd_grd_nm,
	    sale_qnt,
	    sale_cplt_qnt,
	    nft_nm,
	    nft_destn,
	    sale_st_cd,
	    (SELECT com_cd_nm FROM com_cd_info WHERE com_cd = sale_st_cd) as sale_st_nm,
	    sale_legt_dv_cd,
	    sale_legt_price,
	    sale_img_url,
		dc_sale_yn
	`)
	dbMafNftSaleInfo = dbMafNftSaleInfo.Table("sale_nft_crd")
	dbMafNftSaleInfo = dbMafNftSaleInfo.Where("sale_st_cd = 'NF01500004' and nft_crd_dv_cd = 'NF00100007' AND sale_strdt <= NOW() AND sale_enddt >= NOW()")
	dbMafNftSaleInfo = dbMafNftSaleInfo.Find(&ret)

	err := dbMafNftSaleInfo.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleListInq-->Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100003)
		return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.MafNftCrdPchInfoInqReply{}
	}

	// 판매법정화폐 정보로 coinTknSlInfo를 얻음
	ok, errCd, errMsg, coinTknSlInfo := GetCoinTknSlInfo(db, pMmbInfo, pMafNftCrdPchInfoInqReq.NftSaleNo, pMafNftCrdPchInfoInqReq.BlkchnDvCd, pMafNftCrdPchInfoInqReq.SaleCoinTknCd, ret.SaleLegtDvCd, ret.SaleLegtPrice)
	if !ok {
		return ok, errCd, errMsg, bmlmafiadrp.MafNftCrdPchInfoInqReply{}
	}

	ret.BlkchnDvCd = pMafNftCrdPchInfoInqReq.BlkchnDvCd
	ret.SaleCoinTknCd = pMafNftCrdPchInfoInqReq.SaleCoinTknCd
	ret.SaleCoinTknNm = coinTknSlInfo.SaleCoinTknNm
	ret.SaleCoinTknQnt = coinTknSlInfo.SaleCoinTknQnt
	ret.DcBefSaleCoinTknQnt = coinTknSlInfo.DcBefSaleCoinTknQnt
	ret.Dcrt = coinTknSlInfo.Dcrt

	return true, "", "", ret
}

// MafNftCrdLegtPchInfoInq : 마피아 NFT 카드 법정화폐 구매 정보 조회
// @Summary : 마피아 NFT 카드의 구매 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, pMafNftCrdLegtPchInfoInqReq *bmlmafiadrp.MafNftCrdLegtPchInfoInqReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client
// @Return bool, string, string, bmlmafiadrp.MafNftCrdLegtPchInfoInqReply
func MafNftCrdLegtPchInfoInq(db *gorm.DB, pMafNftCrdLegtPchInfoInqReq *bmlmafiadrp.MafNftCrdLegtPchInfoInqReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.MafNftCrdLegtPchInfoInqReply) {
	var ret bmlmafiadrp.MafNftCrdLegtPchInfoInqReply

	dbMafNftSaleInfo := db.Select(`
		nft_sale_no,
        nft_crd_dv_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_dv_cd) as nft_crd_dv_nm,	
		nft_crd_grd_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_grd_cd) as nft_crd_grd_nm,
	    sale_qnt,
	    sale_cplt_qnt,
	    nft_nm,
	    nft_destn,
	    sale_st_cd,
	    (SELECT com_cd_nm FROM com_cd_info WHERE com_cd = sale_st_cd) as sale_st_nm,
	    sale_legt_dv_cd,
	    sale_legt_price,
	    sale_img_url,
		dc_sale_yn
	`)
	dbMafNftSaleInfo = dbMafNftSaleInfo.Table("sale_nft_crd")
	dbMafNftSaleInfo = dbMafNftSaleInfo.Where("sale_st_cd = 'NF01500004' and nft_crd_dv_cd = 'NF00100007' AND sale_strdt <= NOW() AND sale_enddt >= NOW()")
	dbMafNftSaleInfo = dbMafNftSaleInfo.Find(&ret)

	err := dbMafNftSaleInfo.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleListInq-->Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100003)
		return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.MafNftCrdLegtPchInfoInqReply{}
	}

	// 회원의 신용카드 등록 정보
	dbPmtMetdInfo := db.Select("pmt_metd_nm, pmt_metd_no, pmt_metd_reg_no, rps_pmt_metd_yn")
	dbPmtMetdInfo = dbPmtMetdInfo.Table("mmb_legt_pmt_metd_info")
	dbPmtMetdInfo = dbPmtMetdInfo.Where("mmb_reg_id = ? AND pmt_metd_st_cd = 'PM00200002'", pMmbInfo.MmbRegId)
	dbPmtMetdInfo = dbPmtMetdInfo.Scan(&ret.PmtMetdList)
	if err := dbPmtMetdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleListInq-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100003)
		return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.MafNftCrdLegtPchInfoInqReply{}
	}

	// null반환 방지코드
	if ret.PmtMetdList == nil {
		ret.PmtMetdList = make([]bmlmafiadrp.PmtMetd, 0)
	}

	// 법정화폐 할인 정보
	var dcrate decimal.Decimal
	dbSaleLegtPriceDcInfo := db.Select("IFNULL(dcrt, 0)")
	dbSaleLegtPriceDcInfo = dbSaleLegtPriceDcInfo.Table("sale_nft_crd snc")
	dbSaleLegtPriceDcInfo = dbSaleLegtPriceDcInfo.Joins("LEFT OUTER JOIN sale_legt_price_dc_info slpdi ON slpdi.sale_nft_crd_reg_id = snc.sale_nft_crd_reg_id")
	dbSaleLegtPriceDcInfo = dbSaleLegtPriceDcInfo.Where("snc.sale_st_cd = 'NF01500004' AND snc.nft_crd_dv_cd = 'NF00100007' AND snc.sale_strdt <= NOW() AND snc.sale_enddt >= NOW()")
	dbSaleLegtPriceDcInfo = dbSaleLegtPriceDcInfo.Take(&dcrate)
	if err := dbSaleLegtPriceDcInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCoinTknSlInfo-->dbSaleLegtPriceDcInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.MafNftCrdLegtPchInfoInqReply{}
	}

	// 법정화폐 가격 정보
	dbSaleLegtPriceInfo := db.Select("sale_price")
	dbSaleLegtPriceInfo = dbSaleLegtPriceInfo.Table("sale_nft_crd snc")
	dbSaleLegtPriceInfo = dbSaleLegtPriceInfo.Joins("LEFT OUTER JOIN sale_legt_price_info slpi ON slpi.sale_nft_crd_reg_id = snc.sale_nft_crd_reg_id")
	dbSaleLegtPriceInfo = dbSaleLegtPriceInfo.Where("snc.sale_st_cd = 'NF01500004' AND snc.nft_crd_dv_cd = 'NF00100007' AND snc.sale_strdt <= NOW() AND snc.sale_enddt >= NOW()")
	dbSaleLegtPriceInfo = dbSaleLegtPriceInfo.Take(&ret.DcBefPmtMetdSalePrice)
	if err := dbSaleLegtPriceInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCoinTknSlInfo-->dbSaleLegtPriceInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.MafNftCrdLegtPchInfoInqReply{}
	}

	ret.PmtMetdSalePriceDcrt = dcrate.BigInt().Int64()
	ret.PmtMetdSalePrice = decimal.NewFromInt(ret.DcBefPmtMetdSalePrice).Mul(decimal.NewFromInt(100).Sub(dcrate).Div(decimal.NewFromInt(100))).BigInt().Int64()

	return true, "", "", ret
}

// MafNftCrdSaleInfoInqReqJob : 마피아 NFT 카드 구매 요청
// @Summary : Drops에서 판매하는 마피아 카드에 대한 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, pMafNftCrdPchReq *bmlmafiadrp.MafNftCrdPchReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.MafNftCrdSaleInfoInqReply
func MafNftCrdSaleInfoInqReqJob(db *gorm.DB, pMafNftCrdPchReq *bmlmafiadrp.MafNftCrdPchReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.MafNftCrdPchReqReply) {
	var ret bmlmafiadrp.MafNftCrdPchReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pMafNftCrdPchReq.Pin_No)

	// pin체크
	var mmbRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_reg_id = ? AND pin_no = ?", pMmbInfo.MmbRegId, hashPinNo).Take(&mmbRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100007, err.Error())
		return false, bcnmafiacommon.E001100007, bcnmafiacommon.E001100007Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// otp 동작 확인용 코드
	code, err := totp.GenerateCode(pMmbInfo.GoglOtimpKy, time.Now().UTC())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GenerateCode", "otp GenerateCode error")
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// otp체크
	valid := totp.Validate(pMafNftCrdPchReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Validate", "OTP Invalid passcode!")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->OTP code compare", "Generated otp code: ", code, "request otp code: ", pMafNftCrdPchReq.GoglOtimpCertNo)
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// 트랜잭션 생성
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var saleNftCrdInfo dbmlmafianft.SaleNftCrd
	dbSaleNftCrdInfo := tx.Table("sale_nft_crd")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Where("sale_st_cd = 'NF01500004' AND nft_sale_no = ? AND sale_strdt <= NOW() AND sale_enddt >= NOW()", pMafNftCrdPchReq.NftSaleNo)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Take(&saleNftCrdInfo)
	if err := dbSaleNftCrdInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100008, err.Error())
		return false, bcnmafiacommon.E001100008, bcnmafiacommon.E001100008Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// 예약 판매 여부 확인
	if strings.Compare(saleNftCrdInfo.MmbSaleRsvYn, "Y") == 0 {
		// 예약 판매 대상인지 확인
		var mmbRegId string
		dbSaleRsvMmbInfo := tx.Select("srm.mmb_reg_id")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Table("mmb_info mi")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Joins("JOIN sale_rsv_mmb srm ON srm.mmb_reg_id = mi.mmb_reg_id")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Where("mi.mmb_no = ? AND sale_nft_crd_reg_id = ?", pMmbInfo.MmbNo, saleNftCrdInfo.SaleNftCrdRegId)
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Take(&mmbRegId)
		if err := dbSaleRsvMmbInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbSaleRsvMmbInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100014)
			return false, bcnmafiacommon.E001100014, bcnmafiacommon.E001100014Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
		}
	}

	// 카르텔 이월 정보 처리
	ok, errCd, errMsg := CartCaovInfoProc(db, pMmbInfo, saleNftCrdInfo)
	if !ok {
		tx.Rollback()
		return ok, errCd, errMsg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// 가격 계산
	coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(pMafNftCrdPchReq.CoinTknCd, saleNftCrdInfo.SaleLegtDvCd)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100009, err.Error())
		return false, bcnmafiacommon.E001100009, bcnmafiacommon.E001100009Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->coinBasePrice", "1달러당 코인 갯수", coinBasePrice.String())

	// 분할 판매 여부 확인
	var pchQntNew int64
	switch saleNftCrdInfo.PatSaleYn {
	case "N":
		// 현재 남은 카드 개수가 구매요청으로 들어온 개수를 감당가능한지 확인
		// 판매 수량 - 판매 완료 수량 + 구매개수 >= 0
		pchQntNew = saleNftCrdInfo.SaleQnt - saleNftCrdInfo.SaleCpltQnt + pMafNftCrdPchReq.TotPchQnt
		if pchQntNew < 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->pchQntNew", "pchQntNew", pchQntNew)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010, "not enough cards for sale")
			return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
		}

	case "Y":
		// 현재 남은 카드 개수가 구매요청으로 들어온 개수를 감당가능한지 확인
		// 총 판매 수량 - 판매 완료 수량 + 전 이월 완료 수량 + 구매개수 >= 0
		pchQntNew = saleNftCrdInfo.TotSaleQnt - (saleNftCrdInfo.SaleCpltQnt + saleNftCrdInfo.BefCaovCpltQnt + pMafNftCrdPchReq.TotPchQnt)
		if pchQntNew < 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->pchQntNew", "pchQntNew", pchQntNew)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010, "not enough cards for sale")
			return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
		}
	}

	// 할인여부 확인
	var dcrate decimal.Decimal
	dbDcInfo := tx.Select("spdi.dcrt")
	dbDcInfo = dbDcInfo.Table("sale_dc_info sdi")
	dbDcInfo = dbDcInfo.Joins("JOIN sale_price_dc_info spdi ON spdi.sale_nft_crd_reg_id = sdi.sale_nft_crd_reg_id AND spdi.reg_seq = sdi.reg_seq")
	dbDcInfo = dbDcInfo.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = sdi.sale_nft_crd_reg_id")
	dbDcInfo = dbDcInfo.Where("snc.nft_sale_no = ? AND spdi.blkchn_dv_cd = (SELECT prts_com_cd FROM com_cd_info WHERE com_cd = ?) AND spdi.coin_tkn_cd = ? AND spdi.legt_dv_cd = ? AND dc_strdt <= NOW() AND sale_enddt >= NOW()", saleNftCrdInfo.NftSaleNo, pMafNftCrdPchReq.CoinTknCd, pMafNftCrdPchReq.CoinTknCd, saleNftCrdInfo.SaleLegtDvCd)
	dbDcInfo = dbDcInfo.Limit(1).Find(&dcrate)
	if err := dbDcInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbDcInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->dcrate", "할인율", dcrate.String())

	// 판매법정화폐가격
	SaleLegtPriceDecimal := decimal.NewFromInt(saleNftCrdInfo.SaleLegtPrice)
	// 구매개수
	pchQntDecimal := decimal.NewFromInt(pMafNftCrdPchReq.TotPchQnt)

	// 카드 1개의 가격 = 1달러당 코인개수 * 법정화폐가격
	discount := SaleLegtPriceDecimal.Mul(decimal.NewFromInt(100).Sub(dcrate).Div(decimal.NewFromInt(100)))
	crdPrice := coinBasePrice.Mul(discount).RoundCeil(3)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->crdPrice", "1개당 가격", crdPrice.String())

	// 총 가격 = 카드 1개의 가격 * 구매개수
	totalPrice := crdPrice.Mul(pchQntDecimal)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->totalPrice", "토탈 가격", totalPrice.String())

	/*
		pMafNftCrdPchReq.TotPchCoinTknQnt이 96.530이고, totalPrice.String()이 96.53일 때 실제로는 같은 값이지만 string으로 비교하면 다른값으로 취급 되어버리는 문제가 있음
		이 문제를 피하기 위해 pMafNftCrdPchReq.TotPchCoinTknQnt를 decimal로 변환 후 비교
	*/
	totPchCoinTknQnt, err := decimal.NewFromString(pMafNftCrdPchReq.TotPchCoinTknQnt)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->NewFromString", "TotPchCoinTknQnt", pMafNftCrdPchReq.TotPchCoinTknQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	if totalPrice.Cmp(totPchCoinTknQnt) != 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->compare price", "client", pMafNftCrdPchReq.TotPchCoinTknQnt, "server", totalPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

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
		wlt_reg_seq,
	`)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND wlt_st_cd = 'WL00100001'", pMmbInfo.MmbRegId, pMafNftCrdPchReq.CoinTknCd)
	dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100002, err.Error())
		return false, bcnmafiacommon.E001100002, bcnmafiacommon.E001100002Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->totalPrice", "회원 보유 코인", wltInfo.HoldCoinQnt.String())

	// 카드 판매 가격보다 보유 밸런스가 작을 때
	if totalPrice.Cmp(wltInfo.HoldCoinQnt) > 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->balance Cmp")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100011, "보유: "+wltInfo.HoldCoinQnt.String()+", 총 가격: "+totalPrice.String())
		return false, bcnmafiacommon.E001100011, bcnmafiacommon.E001100011Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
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
		WltHistDvCd:    "WL00800003",
		Regdt:          srvrTime,
		Regr:           "",
	}

	if err := tx.Create(&mmbWltHist).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->db.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	var trmsStCd string
	switch saleNftCrdInfo.SaleCoinTknCd {
	case bcnmafiacommon.CoinTknKlay, bcnmafiacommon.CoinTknEth:
		trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
	case bcnmafiacommon.CoinTknKlayMafi, bcnmafiacommon.CoinTknEthReap:
		trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
	}

	// 실제 판매가능한 카드 갯수가 충분한지 확인
	var crdCnt int64
	dbCrdCheck := tx.Select("cn.cart_nft_reg_id, cn.cart_nft_no, cn.nft_tkn_id")
	dbCrdCheck = dbCrdCheck.Table("cart_nft cn")
	dbCrdCheck = dbCrdCheck.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = cn.sale_nft_crd_reg_id")
	dbCrdCheck = dbCrdCheck.Where("cn.cart_nft_st_cd = 'NF00300003' AND cn.blkchn_dv_cd = ? AND snc.nft_sale_no = ?", bcnmafiacommon.ChainKlaytn, pMafNftCrdPchReq.NftSaleNo)
	dbCrdCheck = dbCrdCheck.Count(&crdCnt)
	if err := dbCrdCheck.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbCrdCheck.Count")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010)
		return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	if crdCnt < pMafNftCrdPchReq.TotPchQnt {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->compare crdCnt and pchQnt", "판매가능갯수", crdCnt, "구매요청갯수", pMafNftCrdPchReq.TotPchQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010)
		return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// NFT카드상태코드가 판매인 마피아카드 랜덤으로 뽑음
	var nftCrdRegId string
	var nftTknId int64
	dbNftCrdInfo := db.Select(`
		cn.cart_nft_reg_id, 
		cn.cart_nft_no, 
		IFNULL(cni.file_logic_path, "") as cart_nft_img_url, 
		cnk.nft_kind_nm as cart_nft_kind_nm,
		IFNULL(cnkif.file_logic_path, "") as cart_nft_kind_img_url,
		(SELECT nft_ctgr_nm FROM cart_nft_ctgr cnc WHERE cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id) as cart_nft_ctgr_nm,
		IFNULL((SELECT file_logic_path FROM cart_nft_ctgr_img_file cncif WHERE cncif.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id), "") as cart_nft_ctgr_img_url,
		cn.nft_tkn_id
	`)
	dbNftCrdInfo = dbNftCrdInfo.Table("cart_nft cn")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = cn.sale_nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("cn.cart_nft_st_cd = 'NF00300003' AND cn.blkchn_dv_cd = ? AND snc.nft_sale_no = ?", bcnmafiacommon.ChainKlaytn, pMafNftCrdPchReq.NftSaleNo)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(int(pMafNftCrdPchReq.TotPchQnt))
	rows, err := dbNftCrdInfo.Rows()
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Rows")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100012, err.Error())
		return false, bcnmafiacommon.E001100012, bcnmafiacommon.E001100012Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// // 트랜잭션 생성
	// tx := db.Begin()
	// defer func() {
	// 	if r := recover(); r != nil {
	// 		tx.Rollback()
	// 	}
	// }()

	var wltTrscInfos []dbmlmafiawlt.MmbWltTrscInfo
	var cartNftTrscInfos []dbmlmafiacart.CartNftTrscInfo
	for rows.Next() {
		var cartNftPch bmlmafiadrp.CartNftPch
		crdInfoRowErr := rows.Scan(&nftCrdRegId, &cartNftPch.CartNftNo, &cartNftPch.CartNftImgUrl, &cartNftPch.CartNftKindNm, &cartNftPch.CartNftKindImgUrl, &cartNftPch.CartNftCtgrNm, &cartNftPch.CartNftCtgrImgUrl, &nftTknId)
		if crdInfoRowErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, crdInfoRowErr.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
		}

		cartNftPch.CartPchCoinTknCd = pMafNftCrdPchReq.CoinTknCd
		cartNftPch.CartNftPchCoinTknQnt = crdPrice.String()

		wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:     utility.MakeBizID("T", 5),
			BlkchnDvCd:    wltInfo.BlkchnDvCd,
			CoinTknCd:     pMafNftCrdPchReq.CoinTknCd,
			WltTrscDvCd:   "WL00700002",
			TrmsDvCd:      trmsStCd,
			TrmsStCd:      bcnmafiacommon.TxStatusS,
			WdrwMmbRegId:  pMmbInfo.MmbRegId,
			WdrwWltAddr:   wltInfo.WltAddr,
			RcvMmbRegId:   "",
			RcvWltAddr:    "",
			SmctrtAddr:    "",
			TrmsCoin:      crdPrice,
			TrmsCoinComm:  decimal.Zero, // 테이블 거래는 수수료 0
			TrsnId:        "",
			MmbRegId:      pMmbInfo.MmbRegId,
			WltTrscNo:     utility.MakeBizNumber("W", 19),
			WltRegSeq:     wltInfo.WltRegSeq,
			InoutDvCd:     "CM00600001",
			TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
			PlfrmTrmsComm: decimal.Zero,
		}

		// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
		dbGiftReqTx := tx.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ? AND LENGTH(cur_ownr_mmb_reg_id) = 0 OR cur_ownr_mmb_reg_id IS NULL", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "cart_nft_st_cd": "NF00300004", "moddt": srvrTime})
		if err := dbGiftReqTx.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Updates", "nft_crd_reg_id", nftCrdRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
		}

		if dbGiftReqTx.RowsAffected == 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
		}

		cartNftTrscInfo := dbmlmafiacart.CartNftTrscInfo{
			CartNftTrscRegId: utility.MakeBizID("CT", 4),
			CartNftRegId:     nftCrdRegId,
			InoutDvCd:        "CM00600001",
			TrscDvCd:         "NF00800001",
			TnsfMmbRegId:     "",
			TnsfWltAddr:      "",
			UdtkMmbRegId:     pMmbInfo.MmbRegId,
			UdtkWltAddr:      wltInfo.WltAddr,
			Trddy:            srvrTime,
			TrscCpldt:        sql.NullTime{Time: srvrTime, Valid: true},
			NftTrscStCd:      "NF00700006",
			TrscBlkchnDvCd:   wltInfo.BlkchnDvCd,
			TrscCoinTknCd:    pMafNftCrdPchReq.CoinTknCd,
			TrscCoinQnt:      crdPrice,
			TrscCommCoinQnt:  decimal.Zero,
			TrscAmt:          0,
			NftTknId:         nftTknId,
			PchTrsnId:        "",
			NftPmtTypCd:      "NF00500001",
			PmtMetdRegId:     "",
			LegtPmtApvNo:     "",
			NftTrscNo:        utility.MakeBizNumber("T", 19),
			ItlmMmsCnt:       0,
			CartNftSaleRegId: saleNftCrdInfo.SaleNftCrdRegId,
			LegtTrsnNo:       "",
			PgTrscNo:         "",
			PgOrdrNo:         "",
		}

		cartNftTrscInfos = append(cartNftTrscInfos, cartNftTrscInfo)
		wltTrscInfos = append(wltTrscInfos, wltTrscInfo)
		ret.CartNftPchList = append(ret.CartNftPchList, cartNftPch)
	}

	// 분할 판매 여부 확인
	switch saleNftCrdInfo.PatSaleYn {
	case "N":
		// 판매 NFT 카드 테이블에 판매완료된 수량 업데이트
		dbSaleNftCrdUpdates := tx.Table("sale_nft_crd")
		dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Where("nft_sale_no = ?", pMafNftCrdPchReq.NftSaleNo)
		dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Updates(map[string]interface{}{
			"sale_cplt_qnt": saleNftCrdInfo.SaleCpltQnt + pMafNftCrdPchReq.TotPchQnt,
			"moddt":         srvrTime,
			"modifr":        bcncommon.SystemUsr,
		})
		if err := dbSaleNftCrdUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbSaleNftCrdUpdates.Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
		}

	case "Y":
		// 카드가 모두 판매되었는지 확인용
		var isLast bool

		// 전 이월된 수량중에 판매되지 않은 잔여수량
		remainQnt := saleNftCrdInfo.BefCaovQnt - saleNftCrdInfo.BefCaovCpltQnt // 이월된 수량중에 판매되지 않은 잔여수량

		// 전 이월 잔여수량이 완판 되었는지 확인
		var queryString string
		if remainQnt == 0 {
			// 전 이월 잔여수량 완판일 때
			saleCpltQnt := saleNftCrdInfo.SaleCpltQnt + pMafNftCrdPchReq.TotPchQnt
			caovQnt := saleNftCrdInfo.CaovQnt - pMafNftCrdPchReq.TotPchQnt

			queryString = fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET sale_cplt_qnt = %d, caov_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, saleCpltQnt, caovQnt, bcncommon.SystemUsr, pMafNftCrdPchReq.NftSaleNo)

			// 해당 회차의 카드가 모두 판매되었는지 확인
			if saleCpltQnt == saleNftCrdInfo.SaleQnt {
				isLast = true
			}

		} else if remainQnt >= pMafNftCrdPchReq.TotPchQnt {
			// 구매개수가 이월된 것만 판매하는 것으로 충당이 될 때
			befCaovCpltQnt := saleNftCrdInfo.BefCaovCpltQnt + pMafNftCrdPchReq.TotPchQnt

			queryString = fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET bef_caov_cplt_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, befCaovCpltQnt, bcncommon.SystemUsr, pMafNftCrdPchReq.NftSaleNo)

			// 이월된 카드 판매가 우선이므로, 이월된 수량많으로 구매요청수량이 감당 가능한 해당 케이스에서는
			// 해당 회차의 카드가 전량 판매되었는지 확인하지 않음

		} else {
			// 구매개수가 이월된 것만으로는 부족할 때
			weight := pMafNftCrdPchReq.TotPchQnt - remainQnt
			saleCpltQnt := saleNftCrdInfo.SaleCpltQnt + weight
			caovQnt := saleNftCrdInfo.CaovQnt - weight
			befCaovCpltQnt := saleNftCrdInfo.BefCaovCpltQnt + remainQnt

			queryString = fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET sale_cplt_qnt = %d, caov_qnt = %d, bef_caov_cplt_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, saleCpltQnt, caovQnt, befCaovCpltQnt, bcncommon.SystemUsr, pMafNftCrdPchReq.NftSaleNo)

			// 해당 회차의 카드가 모두 판매되었는지 확인
			if saleCpltQnt == saleNftCrdInfo.SaleQnt {
				isLast = true
			}
		}

		if err := tx.Exec(queryString).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
		}

		// 해당 회차의 카드가 모두 판매되었을 때 판매종료처리
		if isLast {
			dbSaleInfoUpdate := tx.Table("sale_nft_crd").Where("nft_sale_no = ?", pMafNftCrdPchReq.NftSaleNo).Updates(map[string]interface{}{
				"sale_st_cd": "NF01500005",
				"modifr":     bcncommon.SystemUsr,
			})
			if err := dbSaleInfoUpdate.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
				return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
			}
		}
	}

	// 지갑거래정보 테이블에 거래남김
	if tx := tx.Create(&wltTrscInfos); tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// 카르텔 NFT 거래 정보 테이블에 거래남김
	if tx := tx.Create(&cartNftTrscInfos); tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// 구매후 갱신되어야할 회원 밸런스값 (보유밸런스 - 판매가격)
	afterBuyQnt := wltInfo.HoldCoinQnt.Sub(totalPrice)

	dbWltInfoUpdate := tx.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pMafNftCrdPchReq.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterBuyQnt,
		"moddt":         srvrTime,
		"modifr":        bcncommon.SystemUsr,
	})

	if err := dbWltInfoUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbWltInfoUpdate.UpdateColumns", "mmb_reg_id", pMmbInfo.MmbRegId, "coin_token_code", pMafNftCrdPchReq.CoinTknCd, "afterBuyQnt", afterBuyQnt.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// 업데이트 대상이 없는 경우 에러로 간주
	if dbWltInfoUpdate.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbWltInfoUpdate.UpdateColumns result", dbWltInfoUpdate.RowsAffected)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbWltInfoUpdate.RowsAffected)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	// 모두 문제 없을 시 커밋
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->tx.Commit")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply{}
	}

	ret.PchCoinTknCd = pMafNftCrdPchReq.CoinTknCd
	ret.TotPchQnt = pMafNftCrdPchReq.TotPchQnt
	ret.TotPchCoinTknQnt = pMafNftCrdPchReq.TotPchCoinTknQnt

	return true, "", "", ret
}

// MafNftCrdLegtPchReqJob : 마피아 NFT 카드 법정화폐 구매 요청
// @Summary : Drops에서 판매하는 마피아 카드에 대한 법정화폐 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, pMafNftCrdLegtPch *bmlmafiadrp.MafNftCrdLegtPch, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.MafNftCrdLegtPchReply
func MafNftCrdLegtPchReqJob(db *gorm.DB, pMafNftCrdLegtPch *bmlmafiadrp.MafNftCrdLegtPch, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.MafNftCrdLegtPchReply) {
	var ret bmlmafiadrp.MafNftCrdLegtPchReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pMafNftCrdLegtPch.Pin_No)

	// pin체크
	var mmbRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_reg_id = ? AND pin_no = ?", pMmbInfo.MmbRegId, hashPinNo).Take(&mmbRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100007, err.Error())
		return false, bcnmafiacommon.E001100007, bcnmafiacommon.E001100007Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// otp 동작 확인용 코드
	code, err := totp.GenerateCode(pMmbInfo.GoglOtimpKy, time.Now().UTC())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GenerateCode", "otp GenerateCode error")
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// otp체크
	valid := totp.Validate(pMafNftCrdLegtPch.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Validate", "OTP Invalid passcode!")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->OTP code compare", "Generated otp code: ", code, "request otp code: ", pMafNftCrdLegtPch.GoglOtimpCertNo)
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	var saleNftCrdInfo dbmlmafianft.SaleNftCrd
	dbSaleNftCrdInfo := db.Table("sale_nft_crd")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Where("sale_st_cd = 'NF01500004' AND nft_sale_no = ? AND sale_strdt <= NOW() AND sale_enddt >= NOW()", pMafNftCrdLegtPch.NftSaleNo)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Take(&saleNftCrdInfo)
	if err := dbSaleNftCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100008, err.Error())
		return false, bcnmafiacommon.E001100008, bcnmafiacommon.E001100008Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// 예약 판매 여부 확인
	if strings.Compare(saleNftCrdInfo.MmbSaleRsvYn, "Y") == 0 {
		// 예약 판매 대상인지 확인
		var mmbRegId string
		dbSaleRsvMmbInfo := db.Select("srm.mmb_reg_id")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Table("mmb_info mi")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Joins("JOIN sale_rsv_mmb srm ON srm.mmb_reg_id = mi.mmb_reg_id")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Where("mi.mmb_no = ? AND sale_nft_crd_reg_id = ?", pMmbInfo.MmbNo, saleNftCrdInfo.SaleNftCrdRegId)
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Take(&mmbRegId)
		if err := dbSaleRsvMmbInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbSaleRsvMmbInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100014)
			return false, bcnmafiacommon.E001100014, bcnmafiacommon.E001100014Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
		}
	}

	// 카르텔 이월 정보 처리
	ok, errCd, errMsg := CartCaovInfoProc(db, pMmbInfo, saleNftCrdInfo)
	if !ok {
		return ok, errCd, errMsg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// 법정화폐 가격, 할인정보 가져옴
	dbLegtPrice := db.Select("IFNULL(dcrt, 0), sale_price")
	dbLegtPrice = dbLegtPrice.Table("sale_nft_crd snc")
	dbLegtPrice = dbLegtPrice.Joins("LEFT OUTER JOIN sale_legt_price_info slpi ON slpi.sale_nft_crd_reg_id = snc.sale_nft_crd_reg_id")
	dbLegtPrice = dbLegtPrice.Joins("LEFT OUTER JOIN sale_legt_price_dc_info slpdi ON slpdi.sale_nft_crd_reg_id = snc.sale_nft_crd_reg_id")
	dbLegtPrice = dbLegtPrice.Where("snc.sale_st_cd = 'NF01500004' AND snc.nft_crd_dv_cd = 'NF00100007' AND snc.sale_strdt <= NOW() AND snc.sale_enddt >= NOW()")
	row := dbLegtPrice.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbLegtPrice.Row")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100009, err.Error())
		return false, bcnmafiacommon.E001100009, bcnmafiacommon.E001100009Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	var dcrate decimal.Decimal
	var pchPrice int64
	rowScanErr := row.Scan(&dcrate, &pchPrice)
	if rowScanErr != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->rowScanErr")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100009, rowScanErr.Error())
		return false, bcnmafiacommon.E001100009, bcnmafiacommon.E001100009Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->coinBasePrice", "카드당 가격", pchPrice)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->dcrate", "할인율", dcrate.String())

	// 분할 판매 여부 확인
	var pchQntNew int64
	switch saleNftCrdInfo.PatSaleYn {
	case "N":
		// 현재 남은 카드 개수가 구매요청으로 들어온 개수를 감당가능한지 확인
		// 판매 수량 - 판매 완료 수량 + 구매개수 >= 0
		pchQntNew = saleNftCrdInfo.SaleQnt - saleNftCrdInfo.SaleCpltQnt + pMafNftCrdLegtPch.TotPchQnt
		if pchQntNew < 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->pchQntNew", "pchQntNew", pchQntNew)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010, "not enough cards for sale")
			return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
		}

	case "Y":
		// 현재 남은 카드 개수가 구매요청으로 들어온 개수를 감당가능한지 확인
		// 총 판매 수량 - 판매 완료 수량 + 전 이월 완료 수량 + 구매개수 >= 0
		pchQntNew = saleNftCrdInfo.TotSaleQnt - (saleNftCrdInfo.SaleCpltQnt + saleNftCrdInfo.BefCaovCpltQnt + pMafNftCrdLegtPch.TotPchQnt)
		if pchQntNew < 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->pchQntNew", "pchQntNew", pchQntNew)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010, "not enough cards for sale")
			return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
		}
	}

	// 구매개수
	pchQntDecimal := decimal.NewFromInt(pMafNftCrdLegtPch.TotPchQnt)

	// 할인율이 적용된 카드가격
	discount := decimal.NewFromInt(pchPrice).Mul(decimal.NewFromInt(100).Sub(dcrate).Div(decimal.NewFromInt(100)))

	// 총 가격 = 카드 1개의 가격 * 구매개수
	totalPrice := discount.Mul(pchQntDecimal)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->totalPrice", "VAT미포함 총 가격", totalPrice.String())

	// VAT이 포함되지 않은 총가격 비교
	totPmtMetdPchPrice := decimal.NewFromInt(pMafNftCrdLegtPch.TotPmtMetdPchPrice)
	if totalPrice.Cmp(totPmtMetdPchPrice) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->compare price", "client", pMafNftCrdLegtPch.TotPmtMetdPchPrice, "server", totalPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// VAT포함 총 가격
	vat := totalPrice.Mul(decimal.NewFromInt(10).Div(decimal.NewFromInt(100))).Ceil()
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->totalPrice", "VAT", vat.String())

	withVatPrice := totalPrice.Add(vat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->totalPrice", "VAT포함 총 가격", withVatPrice.String())

	// VAT포함 총 가격 비교
	totVatPmtMetdPchPrice := decimal.NewFromInt(pMafNftCrdLegtPch.TotVatPmtMetdPchPrice)
	if withVatPrice.Cmp(totVatPmtMetdPchPrice) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->compare price", "client", pMafNftCrdLegtPch.TotVatPmtMetdPchPrice, "server", withVatPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// 실제 판매가능한 카드 갯수가 충분한지 확인
	var crdCnt int64
	dbCrdCheck := db.Select("cn.cart_nft_reg_id, cn.cart_nft_no, cn.nft_tkn_id")
	dbCrdCheck = dbCrdCheck.Table("cart_nft cn")
	dbCrdCheck = dbCrdCheck.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = cn.sale_nft_crd_reg_id")
	dbCrdCheck = dbCrdCheck.Where("cn.cart_nft_st_cd = 'NF00300003' AND cn.blkchn_dv_cd = ? AND snc.nft_sale_no = ?", bcnmafiacommon.ChainKlaytn, pMafNftCrdLegtPch.NftSaleNo)
	dbCrdCheck = dbCrdCheck.Count(&crdCnt)
	if err := dbCrdCheck.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbCrdCheck.Count")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010)
		return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	if crdCnt < pMafNftCrdLegtPch.TotPchQnt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->compare crdCnt and pchQnt", "판매가능갯수", crdCnt, "구매요청갯수", pMafNftCrdLegtPch.TotPchQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010)
		return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// NFT카드상태코드가 판매인 마피아카드 랜덤으로 뽑음
	var nftCrdRegId string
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
		blkchn_dv_cd
	`)
	dbNftCrdInfo = dbNftCrdInfo.Table("cart_nft cn")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = cn.sale_nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("cn.cart_nft_st_cd = 'NF00300003' AND cn.blkchn_dv_cd = ? AND snc.nft_sale_no = ?", bcnmafiacommon.ChainKlaytn, pMafNftCrdLegtPch.NftSaleNo)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(int(pMafNftCrdLegtPch.TotPchQnt))
	rows, err := dbNftCrdInfo.Rows()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Rows")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100012, err.Error())
		return false, bcnmafiacommon.E001100012, bcnmafiacommon.E001100012Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// 회원 지갑 가져옴(현재는 클레이튼으로 가져오도록 되어있음)
	var wltInfo dbmlmafiawlt.MmbWlt
	dbMmbWltInfo := db.Select("wlt_addr, blkchn_dv_cd")
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND wlt_st_cd = 'WL00100001'", pMmbInfo.MmbRegId, bcnmafiacommon.ChainKlaytn)
	dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100002, err.Error())
		return false, bcnmafiacommon.E001100002, bcnmafiacommon.E001100002Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// 신용카드 정보
	var mmbLegtPmtMetdInfo dbmlmafiapmt.MmbLegtPmtMetdInfo
	dbInfo := db.Table("mmb_legt_pmt_metd_info")
	dbInfo = dbInfo.Where("mmb_reg_id = ? AND pmt_metd_no = ?", pMmbInfo.MmbRegId, pMafNftCrdLegtPch.PmtMetdNo)
	dbInfo = dbInfo.Take(&mmbLegtPmtMetdInfo)
	if err := dbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbInfo.Take", "신용카드정보를 찾을 수 없음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// aws secrets manager에서 저장된 key-value쌍 데이터들을 가져옴
	var secrets utility.Secrets
	value := utility.GetSecretValue(utility.GetSecretManagerClient(), useConfig.SecretName)
	if err := json.Unmarshal([]byte(value), &secrets); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Unmarshal")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// pg사의 계정정보로 로그인 후 토큰발급
	err, loginRes := utility.Login(secrets)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Login err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	if loginRes.Status != http.StatusOK {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Login response err", "loginRes.Status: ", loginRes.Status, "loginRes.Message: ", loginRes.Message)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	var cartNftTrscInfos []dbmlmafiacart.CartNftTrscInfo
	for rows.Next() {
		var cartNftLegtPch bmlmafiadrp.CartNftLegtPch
		var blkchnDvCd string
		crdInfoRowErr := rows.Scan(&nftCrdRegId, &cartNftLegtPch.CartNftNo, &cartNftLegtPch.CartNftImgUrl, &cartNftLegtPch.CartNftKindNm, &cartNftLegtPch.CartNftKindImgUrl, &cartNftLegtPch.CartNftCtgrNm, &cartNftLegtPch.CartNftCtgrImgUrl, &nftTknId, &blkchnDvCd)
		if crdInfoRowErr != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, crdInfoRowErr.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
		}

		cartNftLegtPch.CartNftPmtMetdPchPrice = discount.BigInt().Int64()

		cartNftTrscInfo := dbmlmafiacart.CartNftTrscInfo{
			CartNftTrscRegId: utility.MakeBizID("CT", 4),
			CartNftRegId:     nftCrdRegId,
			InoutDvCd:        "CM00600001",
			TrscDvCd:         "NF00800001",
			TnsfMmbRegId:     "",
			TnsfWltAddr:      "",
			UdtkMmbRegId:     pMmbInfo.MmbRegId,
			UdtkWltAddr:      wltInfo.WltAddr,
			Trddy:            srvrTime,
			NftTrscStCd:      "NF00700006",
			TrscBlkchnDvCd:   blkchnDvCd,
			TrscCoinTknCd:    "",
			TrscCoinQnt:      decimal.Zero,
			TrscCommCoinQnt:  decimal.Zero,
			TrscAmt:          withVatPrice.BigInt().Int64(),
			NftTknId:         nftTknId,
			PchTrsnId:        "",
			NftPmtTypCd:      "NF00500002",
			PmtMetdRegId:     mmbLegtPmtMetdInfo.PmtMetdRegId,
			LegtPmtApvNo:     "",
			NftTrscNo:        utility.MakeBizNumber("T", 19),
			ItlmMmsCnt:       0,
			CartNftSaleRegId: saleNftCrdInfo.SaleNftCrdRegId,
			LegtTrsnNo:       "",
			PgTrscNo:         "",
			PgOrdrNo:         "",
		}

		cartNftTrscInfos = append(cartNftTrscInfos, cartNftTrscInfo)
		ret.CartNftPchList = append(ret.CartNftPchList, cartNftLegtPch)
	}

	// 카르텔 NFT 거래 정보 테이블에 거래남김
	if err := db.Create(&cartNftTrscInfos).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	// 분할 판매 여부 확인
	switch saleNftCrdInfo.PatSaleYn {
	case "N":
		// 판매 NFT 카드 테이블에 판매완료된 수량 업데이트
		dbSaleNftCrdUpdates := db.Table("sale_nft_crd")
		dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Where("nft_sale_no = ?", pMafNftCrdLegtPch.NftSaleNo)
		dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Updates(map[string]interface{}{
			"sale_cplt_qnt": saleNftCrdInfo.SaleCpltQnt + pMafNftCrdLegtPch.TotPchQnt,
			"moddt":         srvrTime,
			"modifr":        bcncommon.SystemUsr,
		})
		if err := dbSaleNftCrdUpdates.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbSaleNftCrdUpdates.Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
		}

	case "Y":
		// 카드가 모두 판매되었는지 확인용
		var isLast bool

		// 전 이월된 수량중에 판매되지 않은 잔여수량
		remainQnt := saleNftCrdInfo.BefCaovQnt - saleNftCrdInfo.BefCaovCpltQnt // 이월된 수량중에 판매되지 않은 잔여수량

		// 전 이월 잔여수량이 완판 되었는지 확인
		// var queryString string
		if remainQnt == 0 {
			// 전 이월 잔여수량 완판일 때
			saleCpltQnt := saleNftCrdInfo.SaleCpltQnt + pMafNftCrdLegtPch.TotPchQnt
			caovQnt := saleNftCrdInfo.CaovQnt - pMafNftCrdLegtPch.TotPchQnt

			queryString := fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET sale_cplt_qnt = %d, caov_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, saleCpltQnt, caovQnt, bcncommon.SystemUsr, pMafNftCrdLegtPch.NftSaleNo)

			if err := db.Exec(queryString).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
				return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
			}

			// 해당 회차의 카드가 모두 판매되었는지 확인
			if saleCpltQnt == saleNftCrdInfo.SaleQnt {
				isLast = true
			}

		} else if remainQnt >= pMafNftCrdLegtPch.TotPchQnt {
			// 구매개수가 이월된 것만 판매하는 것으로 충당이 될 때
			befCaovCpltQnt := saleNftCrdInfo.BefCaovCpltQnt + pMafNftCrdLegtPch.TotPchQnt

			queryString := fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET bef_caov_cplt_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, befCaovCpltQnt, bcncommon.SystemUsr, pMafNftCrdLegtPch.NftSaleNo)

			if err := db.Exec(queryString).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
				return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
			}

			// 이월된 카드 판매가 우선이므로, 이월된 수량많으로 구매요청수량이 감당 가능한 해당 케이스에서는
			// 해당 회차의 카드가 전량 판매되었는지 확인하지 않음

		} else {
			// 구매개수가 이월된 것만으로는 부족할 때
			weight := pMafNftCrdLegtPch.TotPchQnt - remainQnt
			saleCpltQnt := saleNftCrdInfo.SaleCpltQnt + weight
			caovQnt := saleNftCrdInfo.CaovQnt - weight
			befCaovCpltQnt := saleNftCrdInfo.BefCaovCpltQnt + remainQnt

			queryString := fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET sale_cplt_qnt = %d, caov_qnt = %d, bef_caov_cplt_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, saleCpltQnt, caovQnt, befCaovCpltQnt, bcncommon.SystemUsr, pMafNftCrdLegtPch.NftSaleNo)

			if err := db.Exec(queryString).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
				return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
			}

			// 해당 회차의 카드가 모두 판매되었는지 확인
			if saleCpltQnt == saleNftCrdInfo.SaleQnt {
				isLast = true
			}
		}

		// 해당 회차의 카드가 모두 판매되었을 때 판매종료처리
		if isLast {
			dbSaleInfoUpdate := db.Table("sale_nft_crd").Where("nft_sale_no = ?", pMafNftCrdLegtPch.NftSaleNo).Updates(map[string]interface{}{
				"sale_st_cd": "NF01500005",
				"modifr":     bcncommon.SystemUsr,
			})
			if err := dbSaleInfoUpdate.Error; err != nil {
				RecoverQnt(db, saleNftCrdInfo.SaleQnt, saleNftCrdInfo.CaovQnt, saleNftCrdInfo.TotSaleQnt, pMafNftCrdLegtPch.TotPchQnt, saleNftCrdInfo.SaleNftCrdRegId)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
				return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
			}
		}
	}

	/*********************************신용카드결제*********************************/

	var cardCate string
	switch mmbLegtPmtMetdInfo.PmtMetdDvCd {
	case "PM00100001":
		//개인
		cardCate = "0"
	case "PM00100002":
		//법인
		cardCate = "1"
	}

	// 빌키결제 요청
	payInfo := utility.BillKeyPayReq{
		BillingToken: mmbLegtPmtMetdInfo.PmtTkn,
		BuyerTel:     pMmbInfo.CphoneNo,
		CardCate:     cardCate,
		GoodsName:    "마피아카드",
		Installment:  "0",
		InterestFree: "",
		Payload:      nftCrdRegId,
		ProductType:  1,
		TaxFlag:      "00",
		TestPay:      useConfig.PgTestYn,
		TotalAmount:  withVatPrice.String(),
		VatAmount:    vat.String(),
	}
	err, payRes := utility.BillKeyApiRequest(loginRes.Content.AccessToken, "billkeypay", payInfo)
	if err != nil {
		RecoverQnt(db, saleNftCrdInfo.SaleQnt, saleNftCrdInfo.CaovQnt, saleNftCrdInfo.TotSaleQnt, pMafNftCrdLegtPch.TotPchQnt, saleNftCrdInfo.SaleNftCrdRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->BillKeyApiRequest")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	if !utility.ResValidator(&payRes).ResValid() {
		RecoverQnt(db, saleNftCrdInfo.SaleQnt, saleNftCrdInfo.CaovQnt, saleNftCrdInfo.TotSaleQnt, pMafNftCrdLegtPch.TotPchQnt, saleNftCrdInfo.SaleNftCrdRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->BillKeyApiRequest response err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CrdtcrdRegReqJob-->payInfo", "approvalNumber", *payRes.Content.ApprovalNumber, "transeq", *payRes.Content.Transeq)

	cplSrvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		RecoverQnt(db, saleNftCrdInfo.SaleQnt, saleNftCrdInfo.CaovQnt, saleNftCrdInfo.TotSaleQnt, pMafNftCrdLegtPch.TotPchQnt, saleNftCrdInfo.SaleNftCrdRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
	}

	var isCompl bool
	var endOfIdx int
	defer func() {
		if !isCompl {
			// 감소시킨 판매수량만큼 다시 증가
			RecoverQnt(db, saleNftCrdInfo.SaleQnt, saleNftCrdInfo.CaovQnt, saleNftCrdInfo.TotSaleQnt, pMafNftCrdLegtPch.TotPchQnt, saleNftCrdInfo.SaleNftCrdRegId)

			// 망취소 프로세스 시작
			if ok, payCancelRes := VoidTransaction(loginRes.Content.AccessToken, pMmbInfo, withVatPrice, payRes); ok {
				canclDt, _ := utility.GetSrvrTime(db)

				// 구매취소 트랜잭션 생성
				for i := 0; i <= endOfIdx; i++ {
					cartNftTrscInfo := cartNftTrscInfos[i]

					cartNftTrscInfo.CartNftTrscRegId = utility.MakeBizID("CT", 4)
					cartNftTrscInfo.NftTrscStCd = "NF00700014" // 구매취소
					cartNftTrscInfo.Cancldt = sql.NullTime{Valid: true, Time: canclDt}
					cartNftTrscInfo.LegtCanTrsnNo = *payCancelRes.Content.TranSeq
					cartNftTrscInfo.PrtsCartNftTrscRegId = cartNftTrscInfo.CartNftTrscRegId

					if err := db.Create(&cartNftTrscInfo).Error; err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Cancel Trsc Create", "cartNftTrscRegId", cartNftTrscInfo.CartNftTrscRegId)
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
					}
				}
			}
		}
	}()

	// 위에서 일괄 결제요청 완료 후 개별 거래정보 업데이트 & 카드 소유주 변경
	for i := 0; i < len(cartNftTrscInfos); i++ {
		// 새롭게 트랜잭션 생성
		endOfIdx = i
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CrdtcrdRegReqJob-->Update trscInfo", "cartNftRegId ", cartNftTrscInfos[i].CartNftRegId)

		cartNftTrscInfos[i].TrscCpldt = sql.NullTime{Time: cplSrvrTime, Valid: true}
		cartNftTrscInfos[i].LegtPmtApvNo = *payRes.Content.ApprovalNumber
		cartNftTrscInfos[i].PgOrdrNo = *payRes.Content.OrderNo
		cartNftTrscInfos[i].PgTrscNo = *payRes.Content.ID
		cartNftTrscInfos[i].LegtTrsnNo = *payRes.Content.Transeq

		if err := db.Table("cart_nft_trsc_info").Updates(&cartNftTrscInfos[i]).Error; err != nil {
			isCompl = false
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Updates", "cartNftTrscRegId", cartNftTrscInfos[i].CartNftTrscRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
		}

		// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
		dbGiftReqTx := db.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ? AND cart_nft_st_cd = 'NF00300003' AND LENGTH(cur_ownr_mmb_reg_id) = 0 OR cur_ownr_mmb_reg_id IS NULL", cartNftTrscInfos[i].CartNftRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "cart_nft_st_cd": "NF00300004", "moddt": srvrTime})
		if err := dbGiftReqTx.Error; err != nil {
			isCompl = false
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Updates", "nft_crd_reg_id", nftCrdRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
		}

		if dbGiftReqTx.RowsAffected == 0 {
			isCompl = false
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply{}
		}
	}

	isCompl = true
	ret.TotPmtMetdPchPrice = totVatPmtMetdPchPrice.String()
	ret.TotPchQnt = pMafNftCrdLegtPch.TotPchQnt

	return true, "", "", ret
}

// MafNftCrdSaleInfoInqReqJob_v2 : 마피아 NFT 카드 구매 요청 v110
// @Summary : Drops에서 판매하는 마피아 카드에 대한 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, pMafNftCrdPchReq *bmlmafiadrp.MafNftCrdPchReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.MafNftCrdSaleInfoInqReply
func MafNftCrdSaleInfoInqReqJob_v2(db *gorm.DB, pMafNftCrdPchReq *bmlmafiadrp.MafNftCrdPchReq_v2, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.MafNftCrdPchReqReply_v2) {
	var ret bmlmafiadrp.MafNftCrdPchReqReply_v2

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pMafNftCrdPchReq.Pin_No)

	// pin체크
	var mmbRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_reg_id = ? AND pin_no = ?", pMmbInfo.MmbRegId, hashPinNo).Take(&mmbRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100007, err.Error())
		return false, bcnmafiacommon.E001100007, bcnmafiacommon.E001100007Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	// 트랜잭션 생성
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var saleNftCrdInfo dbmlmafianft.SaleNftCrd
	dbSaleNftCrdInfo := tx.Table("sale_nft_crd")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Where("sale_st_cd = 'NF01500004' AND nft_sale_no = ? AND sale_strdt <= NOW() AND sale_enddt >= NOW()", pMafNftCrdPchReq.NftSaleNo)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Take(&saleNftCrdInfo)
	if err := dbSaleNftCrdInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100008, err.Error())
		return false, bcnmafiacommon.E001100008, bcnmafiacommon.E001100008Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	// 예약 판매 여부 확인
	if strings.Compare(saleNftCrdInfo.MmbSaleRsvYn, "Y") == 0 {
		// 예약 판매 대상인지 확인
		var mmbRegId string
		dbSaleRsvMmbInfo := tx.Select("srm.mmb_reg_id")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Table("mmb_info mi")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Joins("JOIN sale_rsv_mmb srm ON srm.mmb_reg_id = mi.mmb_reg_id")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Where("mi.mmb_no = ? AND sale_nft_crd_reg_id = ?", pMmbInfo.MmbNo, saleNftCrdInfo.SaleNftCrdRegId)
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Take(&mmbRegId)
		if err := dbSaleRsvMmbInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbSaleRsvMmbInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100014)
			return false, bcnmafiacommon.E001100014, bcnmafiacommon.E001100014Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
		}
	}

	// 카르텔 이월 정보 처리
	ok, errCd, errMsg := CartCaovInfoProc(db, pMmbInfo, saleNftCrdInfo)
	if !ok {
		tx.Rollback()
		return ok, errCd, errMsg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	// 가격 계산
	coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(pMafNftCrdPchReq.CoinTknCd, saleNftCrdInfo.SaleLegtDvCd)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100009, err.Error())
		return false, bcnmafiacommon.E001100009, bcnmafiacommon.E001100009Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->coinBasePrice", "1달러당 코인 갯수", coinBasePrice.String())

	// 분할 판매 여부 확인
	var pchQntNew int64
	switch saleNftCrdInfo.PatSaleYn {
	case "N":
		// 현재 남은 카드 개수가 구매요청으로 들어온 개수를 감당가능한지 확인
		// 판매 수량 - 판매 완료 수량 + 구매개수 >= 0
		pchQntNew = saleNftCrdInfo.SaleQnt - saleNftCrdInfo.SaleCpltQnt + pMafNftCrdPchReq.TotPchQnt
		if pchQntNew < 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->pchQntNew", "pchQntNew", pchQntNew)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010, "not enough cards for sale")
			return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
		}

	case "Y":
		// 현재 남은 카드 개수가 구매요청으로 들어온 개수를 감당가능한지 확인
		// 총 판매 수량 - 판매 완료 수량 + 전 이월 완료 수량 + 구매개수 >= 0
		pchQntNew = saleNftCrdInfo.TotSaleQnt - (saleNftCrdInfo.SaleCpltQnt + saleNftCrdInfo.BefCaovCpltQnt + pMafNftCrdPchReq.TotPchQnt)
		if pchQntNew < 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->pchQntNew", "pchQntNew", pchQntNew)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010, "not enough cards for sale")
			return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
		}
	}

	// 할인여부 확인
	var dcrate decimal.Decimal
	dbDcInfo := tx.Select("spdi.dcrt")
	dbDcInfo = dbDcInfo.Table("sale_dc_info sdi")
	dbDcInfo = dbDcInfo.Joins("JOIN sale_price_dc_info spdi ON spdi.sale_nft_crd_reg_id = sdi.sale_nft_crd_reg_id AND spdi.reg_seq = sdi.reg_seq")
	dbDcInfo = dbDcInfo.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = sdi.sale_nft_crd_reg_id")
	dbDcInfo = dbDcInfo.Where("snc.nft_sale_no = ? AND spdi.blkchn_dv_cd = (SELECT prts_com_cd FROM com_cd_info WHERE com_cd = ?) AND spdi.coin_tkn_cd = ? AND spdi.legt_dv_cd = ? AND dc_strdt <= NOW() AND sale_enddt >= NOW()", saleNftCrdInfo.NftSaleNo, pMafNftCrdPchReq.CoinTknCd, pMafNftCrdPchReq.CoinTknCd, saleNftCrdInfo.SaleLegtDvCd)
	dbDcInfo = dbDcInfo.Limit(1).Find(&dcrate)
	if err := dbDcInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbDcInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->dcrate", "할인율", dcrate.String())

	// 판매법정화폐가격
	SaleLegtPriceDecimal := decimal.NewFromInt(saleNftCrdInfo.SaleLegtPrice)
	// 구매개수
	pchQntDecimal := decimal.NewFromInt(pMafNftCrdPchReq.TotPchQnt)

	// 카드 1개의 가격 = 1달러당 코인개수 * 법정화폐가격
	discount := SaleLegtPriceDecimal.Mul(decimal.NewFromInt(100).Sub(dcrate).Div(decimal.NewFromInt(100)))
	crdPrice := coinBasePrice.Mul(discount).RoundCeil(3)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->crdPrice", "1개당 가격", crdPrice.String())

	// 총 가격 = 카드 1개의 가격 * 구매개수
	totalPrice := crdPrice.Mul(pchQntDecimal)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->totalPrice", "토탈 가격", totalPrice.String())

	/*
		pMafNftCrdPchReq.TotPchCoinTknQnt이 96.530이고, totalPrice.String()이 96.53일 때 실제로는 같은 값이지만 string으로 비교하면 다른값으로 취급 되어버리는 문제가 있음
		이 문제를 피하기 위해 pMafNftCrdPchReq.TotPchCoinTknQnt를 decimal로 변환 후 비교
	*/
	totPchCoinTknQnt, err := decimal.NewFromString(pMafNftCrdPchReq.TotPchCoinTknQnt)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->NewFromString", "TotPchCoinTknQnt", pMafNftCrdPchReq.TotPchCoinTknQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	if totalPrice.Cmp(totPchCoinTknQnt) != 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->compare price", "client", pMafNftCrdPchReq.TotPchCoinTknQnt, "server", totalPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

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
		wlt_reg_seq,
	`)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND wlt_st_cd = 'WL00100001'", pMmbInfo.MmbRegId, pMafNftCrdPchReq.CoinTknCd)
	dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100002, err.Error())
		return false, bcnmafiacommon.E001100002, bcnmafiacommon.E001100002Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->totalPrice", "회원 보유 코인", wltInfo.HoldCoinQnt.String())

	// 카드 판매 가격보다 보유 밸런스가 작을 때
	if totalPrice.Cmp(wltInfo.HoldCoinQnt) > 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->balance Cmp")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100011, "보유: "+wltInfo.HoldCoinQnt.String()+", 총 가격: "+totalPrice.String())
		return false, bcnmafiacommon.E001100011, bcnmafiacommon.E001100011Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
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
		WltHistDvCd:    "WL00800003",
		Regdt:          srvrTime,
		Regr:           "",
	}

	if err := tx.Create(&mmbWltHist).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->db.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	var trmsStCd string
	switch saleNftCrdInfo.SaleCoinTknCd {
	case bcnmafiacommon.CoinTknKlay, bcnmafiacommon.CoinTknEth:
		trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
	case bcnmafiacommon.CoinTknKlayMafi, bcnmafiacommon.CoinTknEthReap:
		trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
	}

	// 실제 판매가능한 카드 갯수가 충분한지 확인
	var crdCnt int64
	dbCrdCheck := tx.Select("cn.cart_nft_reg_id, cn.cart_nft_no, cn.nft_tkn_id")
	dbCrdCheck = dbCrdCheck.Table("cart_nft cn")
	dbCrdCheck = dbCrdCheck.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = cn.sale_nft_crd_reg_id")
	dbCrdCheck = dbCrdCheck.Where("cn.cart_nft_st_cd = 'NF00300003' AND cn.blkchn_dv_cd = ? AND snc.nft_sale_no = ?", bcnmafiacommon.ChainKlaytn, pMafNftCrdPchReq.NftSaleNo)
	dbCrdCheck = dbCrdCheck.Count(&crdCnt)
	if err := dbCrdCheck.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbCrdCheck.Count")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010)
		return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	if crdCnt < pMafNftCrdPchReq.TotPchQnt {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->compare crdCnt and pchQnt", "판매가능갯수", crdCnt, "구매요청갯수", pMafNftCrdPchReq.TotPchQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010)
		return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	// NFT카드상태코드가 판매인 마피아카드 랜덤으로 뽑음
	var nftCrdRegId string
	var nftTknId int64
	dbNftCrdInfo := db.Select(`
		cn.cart_nft_reg_id, 
		cn.cart_nft_no, 
		IFNULL(cni.file_logic_path, "") as cart_nft_img_url, 
		cnk.nft_kind_nm as cart_nft_kind_nm,
		IFNULL(cnkif.file_logic_path, "") as cart_nft_kind_img_url,
		(SELECT nft_ctgr_nm FROM cart_nft_ctgr cnc WHERE cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id) as cart_nft_ctgr_nm,
		IFNULL((SELECT file_logic_path FROM cart_nft_ctgr_img_file cncif WHERE cncif.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id), "") as cart_nft_ctgr_img_url,
		cn.nft_tkn_id
	`)
	dbNftCrdInfo = dbNftCrdInfo.Table("cart_nft cn")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = cn.sale_nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("cn.cart_nft_st_cd = 'NF00300003' AND cn.blkchn_dv_cd = ? AND snc.nft_sale_no = ?", bcnmafiacommon.ChainKlaytn, pMafNftCrdPchReq.NftSaleNo)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(int(pMafNftCrdPchReq.TotPchQnt))
	rows, err := dbNftCrdInfo.Rows()
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Rows")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100012, err.Error())
		return false, bcnmafiacommon.E001100012, bcnmafiacommon.E001100012Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	// // 트랜잭션 생성
	// tx := db.Begin()
	// defer func() {
	// 	if r := recover(); r != nil {
	// 		tx.Rollback()
	// 	}
	// }()

	var wltTrscInfos []dbmlmafiawlt.MmbWltTrscInfo
	var cartNftTrscInfos []dbmlmafiacart.CartNftTrscInfo
	for rows.Next() {
		var cartNftPch bmlmafiadrp.CartNftPch_v2
		crdInfoRowErr := rows.Scan(&nftCrdRegId, &cartNftPch.CartNftNo, &cartNftPch.CartNftImgUrl, &cartNftPch.CartNftKindNm, &cartNftPch.CartNftKindImgUrl, &cartNftPch.CartNftCtgrNm, &cartNftPch.CartNftCtgrImgUrl, &nftTknId)
		if crdInfoRowErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, crdInfoRowErr.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
		}

		cartNftPch.CartPchCoinTknCd = pMafNftCrdPchReq.CoinTknCd
		cartNftPch.CartNftPchCoinTknQnt = crdPrice.String()

		wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:     utility.MakeBizID("T", 5),
			BlkchnDvCd:    wltInfo.BlkchnDvCd,
			CoinTknCd:     pMafNftCrdPchReq.CoinTknCd,
			WltTrscDvCd:   "WL00700002",
			TrmsDvCd:      trmsStCd,
			TrmsStCd:      bcnmafiacommon.TxStatusS,
			WdrwMmbRegId:  pMmbInfo.MmbRegId,
			WdrwWltAddr:   wltInfo.WltAddr,
			RcvMmbRegId:   "",
			RcvWltAddr:    "",
			SmctrtAddr:    "",
			TrmsCoin:      crdPrice,
			TrmsCoinComm:  decimal.Zero, // 테이블 거래는 수수료 0
			TrsnId:        "",
			MmbRegId:      pMmbInfo.MmbRegId,
			WltTrscNo:     utility.MakeBizNumber("W", 19),
			WltRegSeq:     wltInfo.WltRegSeq,
			InoutDvCd:     "CM00600001",
			TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
			PlfrmTrmsComm: decimal.Zero,
		}

		// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
		dbGiftReqTx := tx.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ? AND LENGTH(cur_ownr_mmb_reg_id) = 0 OR cur_ownr_mmb_reg_id IS NULL", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "cart_nft_st_cd": "NF00300004", "moddt": srvrTime})
		if err := dbGiftReqTx.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Updates", "nft_crd_reg_id", nftCrdRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
		}

		if dbGiftReqTx.RowsAffected == 0 {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
		}

		cartNftTrscInfo := dbmlmafiacart.CartNftTrscInfo{
			CartNftTrscRegId: utility.MakeBizID("CT", 4),
			CartNftRegId:     nftCrdRegId,
			InoutDvCd:        "CM00600001",
			TrscDvCd:         "NF00800001",
			TnsfMmbRegId:     "",
			TnsfWltAddr:      "",
			UdtkMmbRegId:     pMmbInfo.MmbRegId,
			UdtkWltAddr:      wltInfo.WltAddr,
			Trddy:            srvrTime,
			TrscCpldt:        sql.NullTime{Time: srvrTime, Valid: true},
			NftTrscStCd:      "NF00700006",
			TrscBlkchnDvCd:   wltInfo.BlkchnDvCd,
			TrscCoinTknCd:    pMafNftCrdPchReq.CoinTknCd,
			TrscCoinQnt:      crdPrice,
			TrscCommCoinQnt:  decimal.Zero,
			TrscAmt:          0,
			NftTknId:         nftTknId,
			PchTrsnId:        "",
			NftPmtTypCd:      "NF00500001",
			PmtMetdRegId:     "",
			LegtPmtApvNo:     "",
			NftTrscNo:        utility.MakeBizNumber("T", 19),
			ItlmMmsCnt:       0,
			CartNftSaleRegId: saleNftCrdInfo.SaleNftCrdRegId,
			LegtTrsnNo:       "",
			PgTrscNo:         "",
			PgOrdrNo:         "",
		}

		cartNftTrscInfos = append(cartNftTrscInfos, cartNftTrscInfo)
		wltTrscInfos = append(wltTrscInfos, wltTrscInfo)
		ret.CartNftPchList = append(ret.CartNftPchList, cartNftPch)
	}

	// 분할 판매 여부 확인
	switch saleNftCrdInfo.PatSaleYn {
	case "N":
		// 판매 NFT 카드 테이블에 판매완료된 수량 업데이트
		dbSaleNftCrdUpdates := tx.Table("sale_nft_crd")
		dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Where("nft_sale_no = ?", pMafNftCrdPchReq.NftSaleNo)
		dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Updates(map[string]interface{}{
			"sale_cplt_qnt": saleNftCrdInfo.SaleCpltQnt + pMafNftCrdPchReq.TotPchQnt,
			"moddt":         srvrTime,
			"modifr":        bcncommon.SystemUsr,
		})
		if err := dbSaleNftCrdUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbSaleNftCrdUpdates.Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
		}

	case "Y":
		// 카드가 모두 판매되었는지 확인용
		var isLast bool

		// 전 이월된 수량중에 판매되지 않은 잔여수량
		remainQnt := saleNftCrdInfo.BefCaovQnt - saleNftCrdInfo.BefCaovCpltQnt // 이월된 수량중에 판매되지 않은 잔여수량

		// 전 이월 잔여수량이 완판 되었는지 확인
		var queryString string
		if remainQnt == 0 {
			// 전 이월 잔여수량 완판일 때
			saleCpltQnt := saleNftCrdInfo.SaleCpltQnt + pMafNftCrdPchReq.TotPchQnt
			caovQnt := saleNftCrdInfo.CaovQnt - pMafNftCrdPchReq.TotPchQnt

			queryString = fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET sale_cplt_qnt = %d, caov_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, saleCpltQnt, caovQnt, bcncommon.SystemUsr, pMafNftCrdPchReq.NftSaleNo)

			// 해당 회차의 카드가 모두 판매되었는지 확인
			if saleCpltQnt == saleNftCrdInfo.SaleQnt {
				isLast = true
			}

		} else if remainQnt >= pMafNftCrdPchReq.TotPchQnt {
			// 구매개수가 이월된 것만 판매하는 것으로 충당이 될 때
			befCaovCpltQnt := saleNftCrdInfo.BefCaovCpltQnt + pMafNftCrdPchReq.TotPchQnt

			queryString = fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET bef_caov_cplt_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, befCaovCpltQnt, bcncommon.SystemUsr, pMafNftCrdPchReq.NftSaleNo)

			// 이월된 카드 판매가 우선이므로, 이월된 수량많으로 구매요청수량이 감당 가능한 해당 케이스에서는
			// 해당 회차의 카드가 전량 판매되었는지 확인하지 않음

		} else {
			// 구매개수가 이월된 것만으로는 부족할 때
			weight := pMafNftCrdPchReq.TotPchQnt - remainQnt
			saleCpltQnt := saleNftCrdInfo.SaleCpltQnt + weight
			caovQnt := saleNftCrdInfo.CaovQnt - weight
			befCaovCpltQnt := saleNftCrdInfo.BefCaovCpltQnt + remainQnt

			queryString = fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET sale_cplt_qnt = %d, caov_qnt = %d, bef_caov_cplt_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, saleCpltQnt, caovQnt, befCaovCpltQnt, bcncommon.SystemUsr, pMafNftCrdPchReq.NftSaleNo)

			// 해당 회차의 카드가 모두 판매되었는지 확인
			if saleCpltQnt == saleNftCrdInfo.SaleQnt {
				isLast = true
			}
		}

		if err := tx.Exec(queryString).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
		}

		// 해당 회차의 카드가 모두 판매되었을 때 판매종료처리
		if isLast {
			dbSaleInfoUpdate := tx.Table("sale_nft_crd").Where("nft_sale_no = ?", pMafNftCrdPchReq.NftSaleNo).Updates(map[string]interface{}{
				"sale_st_cd": "NF01500005",
				"modifr":     bcncommon.SystemUsr,
			})
			if err := dbSaleInfoUpdate.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
				return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
			}
		}
	}

	// 지갑거래정보 테이블에 거래남김
	if tx := tx.Create(&wltTrscInfos); tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	// 카르텔 NFT 거래 정보 테이블에 거래남김
	if tx := tx.Create(&cartNftTrscInfos); tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	// 구매후 갱신되어야할 회원 밸런스값 (보유밸런스 - 판매가격)
	afterBuyQnt := wltInfo.HoldCoinQnt.Sub(totalPrice)

	dbWltInfoUpdate := tx.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pMafNftCrdPchReq.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterBuyQnt,
		"moddt":         srvrTime,
		"modifr":        bcncommon.SystemUsr,
	})

	if err := dbWltInfoUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbWltInfoUpdate.UpdateColumns", "mmb_reg_id", pMmbInfo.MmbRegId, "coin_token_code", pMafNftCrdPchReq.CoinTknCd, "afterBuyQnt", afterBuyQnt.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	// 업데이트 대상이 없는 경우 에러로 간주
	if dbWltInfoUpdate.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbWltInfoUpdate.UpdateColumns result", dbWltInfoUpdate.RowsAffected)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbWltInfoUpdate.RowsAffected)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	// 모두 문제 없을 시 커밋
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->tx.Commit")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdPchReqReply_v2{}
	}

	ret.PchCoinTknCd = pMafNftCrdPchReq.CoinTknCd
	ret.TotPchQnt = pMafNftCrdPchReq.TotPchQnt
	ret.TotPchCoinTknQnt = pMafNftCrdPchReq.TotPchCoinTknQnt

	return true, "", "", ret
}

// MafNftCrdLegtPchReqJob_v2 : 마피아 NFT 카드 법정화폐 구매 요청 v110
// @Summary : Drops에서 판매하는 마피아 카드에 대한 법정화폐 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, pMafNftCrdLegtPch *bmlmafiadrp.MafNftCrdLegtPch, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.MafNftCrdLegtPchReply
func MafNftCrdLegtPchReqJob_v2(db *gorm.DB, pMafNftCrdLegtPch *bmlmafiadrp.MafNftCrdLegtPch_v2, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.MafNftCrdLegtPchReply_v2) {
	var ret bmlmafiadrp.MafNftCrdLegtPchReply_v2

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pMafNftCrdLegtPch.Pin_No)

	// pin체크
	var mmbRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_reg_id = ? AND pin_no = ?", pMmbInfo.MmbRegId, hashPinNo).Take(&mmbRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100007, err.Error())
		return false, bcnmafiacommon.E001100007, bcnmafiacommon.E001100007Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	var saleNftCrdInfo dbmlmafianft.SaleNftCrd
	dbSaleNftCrdInfo := db.Table("sale_nft_crd")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Where("sale_st_cd = 'NF01500004' AND nft_sale_no = ? AND sale_strdt <= NOW() AND sale_enddt >= NOW()", pMafNftCrdLegtPch.NftSaleNo)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Take(&saleNftCrdInfo)
	if err := dbSaleNftCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100008, err.Error())
		return false, bcnmafiacommon.E001100008, bcnmafiacommon.E001100008Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	// 예약 판매 여부 확인
	if strings.Compare(saleNftCrdInfo.MmbSaleRsvYn, "Y") == 0 {
		// 예약 판매 대상인지 확인
		var mmbRegId string
		dbSaleRsvMmbInfo := db.Select("srm.mmb_reg_id")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Table("mmb_info mi")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Joins("JOIN sale_rsv_mmb srm ON srm.mmb_reg_id = mi.mmb_reg_id")
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Where("mi.mmb_no = ? AND sale_nft_crd_reg_id = ?", pMmbInfo.MmbNo, saleNftCrdInfo.SaleNftCrdRegId)
		dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Take(&mmbRegId)
		if err := dbSaleRsvMmbInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbSaleRsvMmbInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100014)
			return false, bcnmafiacommon.E001100014, bcnmafiacommon.E001100014Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
		}
	}

	// 카르텔 이월 정보 처리
	ok, errCd, errMsg := CartCaovInfoProc(db, pMmbInfo, saleNftCrdInfo)
	if !ok {
		return ok, errCd, errMsg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	// 법정화폐 가격, 할인정보 가져옴
	dbLegtPrice := db.Select("IFNULL(dcrt, 0), sale_price")
	dbLegtPrice = dbLegtPrice.Table("sale_nft_crd snc")
	dbLegtPrice = dbLegtPrice.Joins("LEFT OUTER JOIN sale_legt_price_info slpi ON slpi.sale_nft_crd_reg_id = snc.sale_nft_crd_reg_id")
	dbLegtPrice = dbLegtPrice.Joins("LEFT OUTER JOIN sale_legt_price_dc_info slpdi ON slpdi.sale_nft_crd_reg_id = snc.sale_nft_crd_reg_id")
	dbLegtPrice = dbLegtPrice.Where("snc.sale_st_cd = 'NF01500004' AND snc.nft_crd_dv_cd = 'NF00100007' AND snc.sale_strdt <= NOW() AND snc.sale_enddt >= NOW()")
	row := dbLegtPrice.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbLegtPrice.Row")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100009, err.Error())
		return false, bcnmafiacommon.E001100009, bcnmafiacommon.E001100009Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	var dcrate decimal.Decimal
	var pchPrice int64
	rowScanErr := row.Scan(&dcrate, &pchPrice)
	if rowScanErr != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->rowScanErr")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100009, rowScanErr.Error())
		return false, bcnmafiacommon.E001100009, bcnmafiacommon.E001100009Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->coinBasePrice", "카드당 가격", pchPrice)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->dcrate", "할인율", dcrate.String())

	// 분할 판매 여부 확인
	var pchQntNew int64
	switch saleNftCrdInfo.PatSaleYn {
	case "N":
		// 현재 남은 카드 개수가 구매요청으로 들어온 개수를 감당가능한지 확인
		// 판매 수량 - 판매 완료 수량 + 구매개수 >= 0
		pchQntNew = saleNftCrdInfo.SaleQnt - saleNftCrdInfo.SaleCpltQnt + pMafNftCrdLegtPch.TotPchQnt
		if pchQntNew < 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->pchQntNew", "pchQntNew", pchQntNew)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010, "not enough cards for sale")
			return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
		}

	case "Y":
		// 현재 남은 카드 개수가 구매요청으로 들어온 개수를 감당가능한지 확인
		// 총 판매 수량 - 판매 완료 수량 + 전 이월 완료 수량 + 구매개수 >= 0
		pchQntNew = saleNftCrdInfo.TotSaleQnt - (saleNftCrdInfo.SaleCpltQnt + saleNftCrdInfo.BefCaovCpltQnt + pMafNftCrdLegtPch.TotPchQnt)
		if pchQntNew < 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->pchQntNew", "pchQntNew", pchQntNew)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010, "not enough cards for sale")
			return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
		}
	}

	// 구매개수
	pchQntDecimal := decimal.NewFromInt(pMafNftCrdLegtPch.TotPchQnt)

	// 할인율이 적용된 카드가격
	discount := decimal.NewFromInt(pchPrice).Mul(decimal.NewFromInt(100).Sub(dcrate).Div(decimal.NewFromInt(100)))

	// 총 가격 = 카드 1개의 가격 * 구매개수
	totalPrice := discount.Mul(pchQntDecimal)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->totalPrice", "VAT미포함 총 가격", totalPrice.String())

	// VAT이 포함되지 않은 총가격 비교
	totPmtMetdPchPrice := decimal.NewFromInt(pMafNftCrdLegtPch.TotPmtMetdPchPrice)
	if totalPrice.Cmp(totPmtMetdPchPrice) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->compare price", "client", pMafNftCrdLegtPch.TotPmtMetdPchPrice, "server", totalPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	// VAT포함 총 가격
	vat := totalPrice.Mul(decimal.NewFromInt(10).Div(decimal.NewFromInt(100))).Ceil()
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->totalPrice", "VAT", vat.String())

	withVatPrice := totalPrice.Add(vat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MafNftCrdSaleInfoInqReqJob-->totalPrice", "VAT포함 총 가격", withVatPrice.String())

	// VAT포함 총 가격 비교
	totVatPmtMetdPchPrice := decimal.NewFromInt(pMafNftCrdLegtPch.TotVatPmtMetdPchPrice)
	if withVatPrice.Cmp(totVatPmtMetdPchPrice) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->compare price", "client", pMafNftCrdLegtPch.TotVatPmtMetdPchPrice, "server", withVatPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	// 실제 판매가능한 카드 갯수가 충분한지 확인
	var crdCnt int64
	dbCrdCheck := db.Select("cn.cart_nft_reg_id, cn.cart_nft_no, cn.nft_tkn_id")
	dbCrdCheck = dbCrdCheck.Table("cart_nft cn")
	dbCrdCheck = dbCrdCheck.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = cn.sale_nft_crd_reg_id")
	dbCrdCheck = dbCrdCheck.Where("cn.cart_nft_st_cd = 'NF00300003' AND cn.blkchn_dv_cd = ? AND snc.nft_sale_no = ?", bcnmafiacommon.ChainKlaytn, pMafNftCrdLegtPch.NftSaleNo)
	dbCrdCheck = dbCrdCheck.Count(&crdCnt)
	if err := dbCrdCheck.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbCrdCheck.Count")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010)
		return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	if crdCnt < pMafNftCrdLegtPch.TotPchQnt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->compare crdCnt and pchQnt", "판매가능갯수", crdCnt, "구매요청갯수", pMafNftCrdLegtPch.TotPchQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100010)
		return false, bcnmafiacommon.E001100010, bcnmafiacommon.E001100010Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	// NFT카드상태코드가 판매인 마피아카드 랜덤으로 뽑음
	var nftCrdRegId string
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
		blkchn_dv_cd
	`)
	dbNftCrdInfo = dbNftCrdInfo.Table("cart_nft cn")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = cn.sale_nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("cn.cart_nft_st_cd = 'NF00300003' AND cn.blkchn_dv_cd = ? AND snc.nft_sale_no = ?", bcnmafiacommon.ChainKlaytn, pMafNftCrdLegtPch.NftSaleNo)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(int(pMafNftCrdLegtPch.TotPchQnt))
	rows, err := dbNftCrdInfo.Rows()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Rows")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100012, err.Error())
		return false, bcnmafiacommon.E001100012, bcnmafiacommon.E001100012Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	// 회원 지갑 가져옴(현재는 클레이튼으로 가져오도록 되어있음)
	var wltInfo dbmlmafiawlt.MmbWlt
	dbMmbWltInfo := db.Select("wlt_addr, blkchn_dv_cd")
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND wlt_st_cd = 'WL00100001'", pMmbInfo.MmbRegId, bcnmafiacommon.ChainKlaytn)
	dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100002, err.Error())
		return false, bcnmafiacommon.E001100002, bcnmafiacommon.E001100002Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	// 신용카드 정보
	var mmbLegtPmtMetdInfo dbmlmafiapmt.MmbLegtPmtMetdInfo
	dbInfo := db.Table("mmb_legt_pmt_metd_info")
	dbInfo = dbInfo.Where("mmb_reg_id = ? AND pmt_metd_no = ?", pMmbInfo.MmbRegId, pMafNftCrdLegtPch.PmtMetdNo)
	dbInfo = dbInfo.Take(&mmbLegtPmtMetdInfo)
	if err := dbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbInfo.Take", "신용카드정보를 찾을 수 없음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	// aws secrets manager에서 저장된 key-value쌍 데이터들을 가져옴
	var secrets utility.Secrets
	value := utility.GetSecretValue(utility.GetSecretManagerClient(), useConfig.SecretName)
	if err := json.Unmarshal([]byte(value), &secrets); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Unmarshal")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	// pg사의 계정정보로 로그인 후 토큰발급
	err, loginRes := utility.Login(secrets)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Login err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	if loginRes.Status != http.StatusOK {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Login response err", "loginRes.Status: ", loginRes.Status, "loginRes.Message: ", loginRes.Message)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	var cartNftTrscInfos []dbmlmafiacart.CartNftTrscInfo
	for rows.Next() {
		var cartNftLegtPch bmlmafiadrp.CartNftLegtPch_v2
		var blkchnDvCd string
		crdInfoRowErr := rows.Scan(&nftCrdRegId, &cartNftLegtPch.CartNftNo, &cartNftLegtPch.CartNftImgUrl, &cartNftLegtPch.CartNftKindNm, &cartNftLegtPch.CartNftKindImgUrl, &cartNftLegtPch.CartNftCtgrNm, &cartNftLegtPch.CartNftCtgrImgUrl, &nftTknId, &blkchnDvCd)
		if crdInfoRowErr != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, crdInfoRowErr.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
		}

		cartNftLegtPch.CartNftPmtMetdPchPrice = discount.BigInt().Int64()

		cartNftTrscInfo := dbmlmafiacart.CartNftTrscInfo{
			CartNftTrscRegId: utility.MakeBizID("CT", 4),
			CartNftRegId:     nftCrdRegId,
			InoutDvCd:        "CM00600001",
			TrscDvCd:         "NF00800001",
			TnsfMmbRegId:     "",
			TnsfWltAddr:      "",
			UdtkMmbRegId:     pMmbInfo.MmbRegId,
			UdtkWltAddr:      wltInfo.WltAddr,
			Trddy:            srvrTime,
			NftTrscStCd:      "NF00700006",
			TrscBlkchnDvCd:   blkchnDvCd,
			TrscCoinTknCd:    "",
			TrscCoinQnt:      decimal.Zero,
			TrscCommCoinQnt:  decimal.Zero,
			TrscAmt:          withVatPrice.BigInt().Int64(),
			NftTknId:         nftTknId,
			PchTrsnId:        "",
			NftPmtTypCd:      "NF00500002",
			PmtMetdRegId:     mmbLegtPmtMetdInfo.PmtMetdRegId,
			LegtPmtApvNo:     "",
			NftTrscNo:        utility.MakeBizNumber("T", 19),
			ItlmMmsCnt:       0,
			CartNftSaleRegId: saleNftCrdInfo.SaleNftCrdRegId,
			LegtTrsnNo:       "",
			PgTrscNo:         "",
			PgOrdrNo:         "",
		}

		cartNftTrscInfos = append(cartNftTrscInfos, cartNftTrscInfo)
		ret.CartNftPchList = append(ret.CartNftPchList, cartNftLegtPch)
	}

	// 카르텔 NFT 거래 정보 테이블에 거래남김
	if err := db.Create(&cartNftTrscInfos).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	// 분할 판매 여부 확인
	switch saleNftCrdInfo.PatSaleYn {
	case "N":
		// 판매 NFT 카드 테이블에 판매완료된 수량 업데이트
		dbSaleNftCrdUpdates := db.Table("sale_nft_crd")
		dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Where("nft_sale_no = ?", pMafNftCrdLegtPch.NftSaleNo)
		dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Updates(map[string]interface{}{
			"sale_cplt_qnt": saleNftCrdInfo.SaleCpltQnt + pMafNftCrdLegtPch.TotPchQnt,
			"moddt":         srvrTime,
			"modifr":        bcncommon.SystemUsr,
		})
		if err := dbSaleNftCrdUpdates.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbSaleNftCrdUpdates.Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
		}

	case "Y":
		// 카드가 모두 판매되었는지 확인용
		var isLast bool

		// 전 이월된 수량중에 판매되지 않은 잔여수량
		remainQnt := saleNftCrdInfo.BefCaovQnt - saleNftCrdInfo.BefCaovCpltQnt // 이월된 수량중에 판매되지 않은 잔여수량

		// 전 이월 잔여수량이 완판 되었는지 확인
		// var queryString string
		if remainQnt == 0 {
			// 전 이월 잔여수량 완판일 때
			saleCpltQnt := saleNftCrdInfo.SaleCpltQnt + pMafNftCrdLegtPch.TotPchQnt
			caovQnt := saleNftCrdInfo.CaovQnt - pMafNftCrdLegtPch.TotPchQnt

			queryString := fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET sale_cplt_qnt = %d, caov_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, saleCpltQnt, caovQnt, bcncommon.SystemUsr, pMafNftCrdLegtPch.NftSaleNo)

			if err := db.Exec(queryString).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
				return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
			}

			// 해당 회차의 카드가 모두 판매되었는지 확인
			if saleCpltQnt == saleNftCrdInfo.SaleQnt {
				isLast = true
			}

		} else if remainQnt >= pMafNftCrdLegtPch.TotPchQnt {
			// 구매개수가 이월된 것만 판매하는 것으로 충당이 될 때
			befCaovCpltQnt := saleNftCrdInfo.BefCaovCpltQnt + pMafNftCrdLegtPch.TotPchQnt

			queryString := fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET bef_caov_cplt_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, befCaovCpltQnt, bcncommon.SystemUsr, pMafNftCrdLegtPch.NftSaleNo)

			if err := db.Exec(queryString).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
				return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
			}

			// 이월된 카드 판매가 우선이므로, 이월된 수량많으로 구매요청수량이 감당 가능한 해당 케이스에서는
			// 해당 회차의 카드가 전량 판매되었는지 확인하지 않음

		} else {
			// 구매개수가 이월된 것만으로는 부족할 때
			weight := pMafNftCrdLegtPch.TotPchQnt - remainQnt
			saleCpltQnt := saleNftCrdInfo.SaleCpltQnt + weight
			caovQnt := saleNftCrdInfo.CaovQnt - weight
			befCaovCpltQnt := saleNftCrdInfo.BefCaovCpltQnt + remainQnt

			queryString := fmt.Sprintf(`
				UPDATE sale_nft_crd 
				SET sale_cplt_qnt = %d, caov_qnt = %d, bef_caov_cplt_qnt = %d, modifr = '%s'
				WHERE nft_sale_no = '%s'
			`, saleCpltQnt, caovQnt, befCaovCpltQnt, bcncommon.SystemUsr, pMafNftCrdLegtPch.NftSaleNo)

			if err := db.Exec(queryString).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
				return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
			}

			// 해당 회차의 카드가 모두 판매되었는지 확인
			if saleCpltQnt == saleNftCrdInfo.SaleQnt {
				isLast = true
			}
		}

		// 해당 회차의 카드가 모두 판매되었을 때 판매종료처리
		if isLast {
			dbSaleInfoUpdate := db.Table("sale_nft_crd").Where("nft_sale_no = ?", pMafNftCrdLegtPch.NftSaleNo).Updates(map[string]interface{}{
				"sale_st_cd": "NF01500005",
				"modifr":     bcncommon.SystemUsr,
			})
			if err := dbSaleInfoUpdate.Error; err != nil {
				RecoverQnt(db, saleNftCrdInfo.SaleQnt, saleNftCrdInfo.CaovQnt, saleNftCrdInfo.TotSaleQnt, pMafNftCrdLegtPch.TotPchQnt, saleNftCrdInfo.SaleNftCrdRegId)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Exec")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
				return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
			}
		}
	}

	/*********************************신용카드결제*********************************/

	var cardCate string
	switch mmbLegtPmtMetdInfo.PmtMetdDvCd {
	case "PM00100001":
		//개인
		cardCate = "0"
	case "PM00100002":
		//법인
		cardCate = "1"
	}

	// 빌키결제 요청
	payInfo := utility.BillKeyPayReq{
		BillingToken: mmbLegtPmtMetdInfo.PmtTkn,
		BuyerTel:     pMmbInfo.CphoneNo,
		CardCate:     cardCate,
		GoodsName:    "마피아카드",
		Installment:  "0",
		InterestFree: "",
		Payload:      nftCrdRegId,
		ProductType:  1,
		TaxFlag:      "00",
		TestPay:      useConfig.PgTestYn,
		TotalAmount:  withVatPrice.String(),
		VatAmount:    vat.String(),
	}
	err, payRes := utility.BillKeyApiRequest(loginRes.Content.AccessToken, "billkeypay", payInfo)
	if err != nil {
		RecoverQnt(db, saleNftCrdInfo.SaleQnt, saleNftCrdInfo.CaovQnt, saleNftCrdInfo.TotSaleQnt, pMafNftCrdLegtPch.TotPchQnt, saleNftCrdInfo.SaleNftCrdRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->BillKeyApiRequest")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	if !utility.ResValidator(&payRes).ResValid() {
		RecoverQnt(db, saleNftCrdInfo.SaleQnt, saleNftCrdInfo.CaovQnt, saleNftCrdInfo.TotSaleQnt, pMafNftCrdLegtPch.TotPchQnt, saleNftCrdInfo.SaleNftCrdRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->BillKeyApiRequest response err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CrdtcrdRegReqJob-->payInfo", "approvalNumber", *payRes.Content.ApprovalNumber, "transeq", *payRes.Content.Transeq)

	cplSrvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		RecoverQnt(db, saleNftCrdInfo.SaleQnt, saleNftCrdInfo.CaovQnt, saleNftCrdInfo.TotSaleQnt, pMafNftCrdLegtPch.TotPchQnt, saleNftCrdInfo.SaleNftCrdRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
	}

	var isCompl bool
	var endOfIdx int
	defer func() {
		if !isCompl {
			// 감소시킨 판매수량만큼 다시 증가
			RecoverQnt(db, saleNftCrdInfo.SaleQnt, saleNftCrdInfo.CaovQnt, saleNftCrdInfo.TotSaleQnt, pMafNftCrdLegtPch.TotPchQnt, saleNftCrdInfo.SaleNftCrdRegId)

			// 망취소 프로세스 시작
			if ok, payCancelRes := VoidTransaction(loginRes.Content.AccessToken, pMmbInfo, withVatPrice, payRes); ok {
				canclDt, _ := utility.GetSrvrTime(db)

				// 구매취소 트랜잭션 생성
				for i := 0; i <= endOfIdx; i++ {
					cartNftTrscInfo := cartNftTrscInfos[i]

					cartNftTrscInfo.CartNftTrscRegId = utility.MakeBizID("CT", 4)
					cartNftTrscInfo.NftTrscStCd = "NF00700014" // 구매취소
					cartNftTrscInfo.Cancldt = sql.NullTime{Valid: true, Time: canclDt}
					cartNftTrscInfo.LegtCanTrsnNo = *payCancelRes.Content.TranSeq
					cartNftTrscInfo.PrtsCartNftTrscRegId = cartNftTrscInfo.CartNftTrscRegId

					if err := db.Create(&cartNftTrscInfo).Error; err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Cancel Trsc Create", "cartNftTrscRegId", cartNftTrscInfo.CartNftTrscRegId)
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
					}
				}
			}
		}
	}()

	// 위에서 일괄 결제요청 완료 후 개별 거래정보 업데이트 & 카드 소유주 변경
	for i := 0; i < len(cartNftTrscInfos); i++ {
		// 새롭게 트랜잭션 생성
		endOfIdx = i
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CrdtcrdRegReqJob-->Update trscInfo", "cartNftRegId ", cartNftTrscInfos[i].CartNftRegId)

		cartNftTrscInfos[i].TrscCpldt = sql.NullTime{Time: cplSrvrTime, Valid: true}
		cartNftTrscInfos[i].LegtPmtApvNo = *payRes.Content.ApprovalNumber
		cartNftTrscInfos[i].PgOrdrNo = *payRes.Content.OrderNo
		cartNftTrscInfos[i].PgTrscNo = *payRes.Content.ID
		cartNftTrscInfos[i].LegtTrsnNo = *payRes.Content.Transeq

		if err := db.Table("cart_nft_trsc_info").Updates(&cartNftTrscInfos[i]).Error; err != nil {
			isCompl = false
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Updates", "cartNftTrscRegId", cartNftTrscInfos[i].CartNftTrscRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
		}

		// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
		dbGiftReqTx := db.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ? AND cart_nft_st_cd = 'NF00300003' AND LENGTH(cur_ownr_mmb_reg_id) = 0 OR cur_ownr_mmb_reg_id IS NULL", cartNftTrscInfos[i].CartNftRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "cart_nft_st_cd": "NF00300004", "moddt": srvrTime})
		if err := dbGiftReqTx.Error; err != nil {
			isCompl = false
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Updates", "nft_crd_reg_id", nftCrdRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
		}

		if dbGiftReqTx.RowsAffected == 0 {
			isCompl = false
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.MafNftCrdLegtPchReply_v2{}
		}
	}

	isCompl = true
	ret.TotPmtMetdPchPrice = totVatPmtMetdPchPrice.String()
	ret.TotPchQnt = pMafNftCrdLegtPch.TotPchQnt

	return true, "", "", ret
}

// UtltyNftCrdSaleInfoInqReqInfo : 유틸리티 NFT 카드 판매 정보 조회
// @Summary : Drops에서 판매하는 유틸리티 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, mUtltyNftCrdSaleInfoInq *bmlmafiadrp.UtltyNftCrdSaleInfoInq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply
func UtltyNftCrdSaleInfoInqReqInfo(db *gorm.DB, mUtltyNftCrdSaleInfoInq *bmlmafiadrp.UtltyNftCrdSaleInfoInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply) {
	var ret bmlmafiadrp.UtltyNftCrdSaleInfoInqReply

	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300006' AND smctrt_st_cd = 'BC00400001'").Order("moddt DESC").Limit(1)
	dbWltInfo := db.Select("wlt_addr, coin_tkn_cd, hold_coin_qnt, (?)", smctrtSubQuery)
	dbWltInfo = dbWltInfo.Table("mmb_wlt mw")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mi.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	rows, err := dbWltInfo.Rows()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Rows", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
		return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
	}
	defer rows.Close()

	for rows.Next() {
		var (
			wltAddr, smctrtAddr, coinTknCd string
			holdCoinQnt                    decimal.Decimal
		)
		err := rows.Scan(&wltAddr, &coinTknCd, &holdCoinQnt, &smctrtAddr)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
			return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
		}

		wltAddr = "0x" + wltAddr

		var coinTknBalance string
		switch coinTknCd {
		case bcnmafiacommon.CoinTknKlay:
			balance, err := client.GetBalance(context.Background(), wltAddr, nil)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->GetBalance", "wlt_addr", wltAddr)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100004, err.Error())
				return false, bcnmafiacommon.E001100004, bcnmafiacommon.E001100004Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
			}

			balanceStr := balance.String()
			if strings.Compare(balanceStr, "0") == 0 {
				coinTknBalance = "0.0"
			} else {
				base := balanceStr[:len(balanceStr)-18]
				back := balanceStr[len(base):]

				coinTknBalance = base + "." + back
			}

		case bcnmafiacommon.CoinTknKlayMafi:
			// Mafi
			coinTknBalance = holdCoinQnt.String()
		}

		// 추후 정책이 나오면 nft_crd테이블에 해당 컬럼들의 값을 가져와서 쓸 것인지 아니면 다른테이블(가격테이블)을 참고해서 가져와서 보여줄 것인지 보고 구현을 마무리해야함
		var saleCoinQntDec decimal.Decimal
		dbCrdPrice := db.Select("sale_coin_qnt")
		dbCrdPrice = dbCrdPrice.Table("nft_crd_price_info")
		dbCrdPrice = dbCrdPrice.Where("nft_crd_dv_cd = ? AND sale_coin_tkn_cd = ?", bcnmafiacommon.CardN, coinTknCd) // 임시로 고정
		dbCrdPrice = dbCrdPrice.Take(&saleCoinQntDec)
		if err := dbCrdPrice.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->dbCrdPrice.Scan", "coin_token_code", coinTknCd)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
			return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
		}

		saleCoinQnt := saleCoinQntDec.String()

		ret.TrscInfoList = append(ret.TrscInfoList, bmlmafiadrp.TrscInfoList{
			CoinTknCd:       coinTknCd,
			HoldCoinTknQnt:  coinTknBalance,
			TrscCoinQnt:     saleCoinQnt, // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
			TrscCommCoinQnt: "0",         // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
		})
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.TrscInfoList == nil {
		ret.TrscInfoList = make([]bmlmafiadrp.TrscInfoList, 0)
	}

	return true, "", "", ret
}

// KlytUtltyNftCrdPchReqInfo : Klaytn 유틸리티 NFT 카드 구매 요청
// @Summary : Drops에서 판매하는 유틸리티 카드에 대한 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiadrp.KlytUtltyNftCrdPchReq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.KlytUtltyNftCrdPchReqReply
func KlytUtltyNftCrdPchReqInfo(db *gorm.DB, pKlytMafNftCrdPchReq *bmlmafiadrp.KlytUtltyNftCrdPchReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.KlytUtltyNftCrdPchReqReply) {
	var ret bmlmafiadrp.KlytUtltyNftCrdPchReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pKlytMafNftCrdPchReq.Pin_No)

	var (
		wltAddr, smctrtAddr, blkchnDvCd string
		holdCoinQnt                     decimal.Decimal
	)
	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300006' AND smctrt_st_cd = 'BC00400001'").Order("moddt DESC").Limit(1)
	dbMmbWltInfo := db.Select("wlt_addr, hold_coin_qnt, blkchn_dv_cd, (?)", smctrtSubQuery)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ? AND pin_no = ?", pKlytMafNftCrdPchReq.CoinTknCd, hashPinNo)
	row := dbMmbWltInfo.Row()

	// 여기서 에러 발생시 핀번호가 틀렸을 가능성이 매우 높음
	if err := row.Err(); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Row", "coin_token_code", pKlytMafNftCrdPchReq.CoinTknCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100002, err.Error())
		return false, bcnmafiacommon.E001100002, bcnmafiacommon.E001100002Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	err := row.Scan(&wltAddr, &holdCoinQnt, &blkchnDvCd, &smctrtAddr)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}
	wltAddr = "0x" + wltAddr

	// otp체크
	valid := totp.Validate(pKlytMafNftCrdPchReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Validate", "OTP Invalid passcode!")
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// NFT카드 가격 테이블에서 가격정보 가져옴
	var crdPrice dbmlmafianft.NftCrdPriceInfo
	dbCrdPriceInfo := db.Select("sale_coin_qnt")
	dbCrdPriceInfo = dbCrdPriceInfo.Table("nft_crd_price_info")
	dbCrdPriceInfo = dbCrdPriceInfo.Where("blkchn_dv_cd = ? AND sale_coin_tkn_cd = ? AND nft_crd_dv_cd = ?", blkchnDvCd, pKlytMafNftCrdPchReq.CoinTknCd, bcnmafiacommon.CardUt)
	dbCrdPriceInfo = dbCrdPriceInfo.Take(&crdPrice)
	if err := dbCrdPriceInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->dbCrdPriceInfo.Take", "blockchain_div_code", blkchnDvCd, "coin_token_code", pKlytMafNftCrdPchReq.CoinTknCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 가격 정보가 없으면 에러로 간주
	if dbCrdPriceInfo.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->dbCrdPriceInfo.Take result")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbCrdPriceInfo.RowsAffected)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 카드 판매 가격보다 보유 밸런스가 작을 때
	if crdPrice.SaleCoinQnt.Cmp(holdCoinQnt) > 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->balance Cmp")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, "보유: "+holdCoinQnt.String()+", 가격: "+crdPrice.SaleCoinQnt.String())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	var nftCrdRegId string
	var nftTknId int64
	// NFT카드상태코드가 판매인 것을 찾음
	dbNftCrdInfo := db.Select("nft_crd.nft_crd_reg_id, nft_crd_no, nft_crd_nm, nft_crd_destn, img_logic_path, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN nft_crd_img ON nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd = 'NF00300003' AND nft_crd_dv_cd = ?", bcnmafiacommon.CardUt)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(1)
	crdInfoRow := dbNftCrdInfo.Row()
	if err := crdInfoRow.Err(); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Rows")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	crdInfoRowErr := crdInfoRow.Scan(&nftCrdRegId, &ret.UtltyNftCrdNo, &ret.UtltyNftCrdNm, &ret.UtltyNftCrdDestn, &ret.UtltyNftCrdImgUrl, &ret.UtltyNftCrdDvCd, &ret.UtltyNftCrdGrdCd, &ret.UtltyNftCrdAfltCd, &nftTknId)
	if crdInfoRowErr != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, crdInfoRowErr.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 구매후 갱신되어야할 회원 밸런스값 (보유밸런스 - 판매가격)
	afterBuyQnt := holdCoinQnt.Sub(crdPrice.SaleCoinQnt)

	dbWltInfoUpdate := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pKlytMafNftCrdPchReq.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterBuyQnt,
		"moddt":         srvrTime,
	})

	if err := dbWltInfoUpdate.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->dbWltInfoUpdate.UpdateColumns", "mmb_reg_id", pMmbInfo.MmbRegId, "coin_token_code", pKlytMafNftCrdPchReq.CoinTknCd, "afterBuyQnt", afterBuyQnt.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 업데이트 대상이 없는 경우 에러로 간주
	if dbWltInfoUpdate.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->dbWltInfoUpdate.UpdateColumns result")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbWltInfoUpdate.RowsAffected)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	var trmsStCd string
	if strings.Compare(pKlytMafNftCrdPchReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 {
		trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
	} else if strings.Compare(pKlytMafNftCrdPchReq.CoinTknCd, bcnmafiacommon.CoinTknKlayMafi) == 0 {
		trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
	}

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:     utility.MakeBizID("T", 5),
		BlkchnDvCd:    blkchnDvCd,
		CoinTknCd:     pKlytMafNftCrdPchReq.CoinTknCd,
		WltTrscDvCd:   "WL00700002",
		TrmsDvCd:      trmsStCd,
		TrmsStCd:      bcnmafiacommon.TxStatusS,
		WdrwMmbRegId:  pMmbInfo.MmbRegId,
		WdrwWltAddr:   wltAddr[2:],
		RcvMmbRegId:   "",
		RcvWltAddr:    "",
		SmctrtAddr:    "",
		TrmsCoin:      crdPrice.SaleCoinQnt,
		TrmsCoinComm:  decimal.Zero, // 코인전송 수수료는 고정
		TrsnId:        "",
		InoutDvCd:     "CM00600001",
		TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
		Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
		PlfrmTrmsComm: decimal.Zero,
	}

	// 지갑거래정보 테이블에 거래남김
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// nft_crd테이블에 카드 소유주 변경
	dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "nft_crd_st_cd": "NF00300004", "nft_crd_hold_dv_cd": "NF00900001", "moddt": srvrTime})
	if err := dbGiftReqTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Updates", "nft_crd_reg_id", nftCrdRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	if dbGiftReqTx.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    utility.MakeBizID("N", 5),
		NftCrdRegId:     nftCrdRegId,
		InoutDvCd:       "CM00600001",
		TnsfMmbRegId:    "",
		TnsfWltAddr:     "",
		UdtkMmbRegId:    pMmbInfo.MmbRegId,
		UdtkWltAddr:     wltAddr[2:],
		Trddy:           srvrTime,
		TrscBlkchnDvCd:  blkchnDvCd,
		TrscCoinTknCd:   pKlytMafNftCrdPchReq.CoinTknCd,
		TrscCoinQnt:     crdPrice.SaleCoinQnt, // 코인혹은 토큰
		TrscCommCoinQnt: decimal.Zero,         // 고정
		TrscCpldt:       sql.NullTime{Time: srvrTime, Valid: true},
		TrscDvCd:        "NF00800001",
		NftTrscStCd:     "NF00700006",
		TrscAmt:         0,
		NftTknId:        nftTknId,
		PchTrsnId:       "",
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if tx := db.Create(&crdTrscData); tx.Error != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 회원등급 및 카르텔등급 업데이트
	resultFlag, _, errMsg := MmbGrdRnw(db, &pMmbInfo)

	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "WltWdrwReqJob-->MmbGrdRnw")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, errMsg)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	return true, "", "", ret
}

// SaleNftCrdListInqReqJob : 판매 NFT 카드 목록 조회 요청 작업
// @Summary : 판매중엔 NFT 카드를 조회한다.
// @Description :
// @Param db *gorm.DB, pSaleNftCrdListInq *bmlmafiadrp.SaleNftCrdListInq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.SaleNftCrdListInqReply
func SaleNftCrdListInqReqJob(db *gorm.DB, pSaleNftCrdListInq *bmlmafiadrp.SaleNftCrdListInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.SaleNftCrdListInqReply) {
	var ret bmlmafiadrp.SaleNftCrdListInqReply

	dbSaleNftCrdInfo := db.Select(`
		nft_sale_no,
		nft_crd_dv_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_dv_cd) as nft_crd_dv_nm,
		nft_crd_grd_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_grd_cd) as nft_crd_grd_nm,
		sale_qnt,
		sale_cplt_qnt,
		nft_nm,
		nft_destn,
		sale_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = sale_st_cd) as sale_st_nm,
		sale_legt_dv_cd,
		sale_legt_price,
		sale_img_url
	`)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Table("sale_nft_crd")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Where("sale_st_cd = 'NF01500004' and nft_crd_dv_cd = 'NF00100005'")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Find(&ret.NftCrdSaleList)
	if err := dbSaleNftCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdListInqReqJob-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.SaleNftCrdListInqReply{}
	}

	for idx, saleInfo := range ret.NftCrdSaleList {

		// klaytn 판매정보
		ok, errCd, errMsg, klayInfo := GetCoinTknSlInfo(db, pMmbInfo, saleInfo.NftSaleNo, bcnmafiacommon.ChainKlaytn, bcnmafiacommon.CoinTknKlay, saleInfo.SaleLegtDvCd, saleInfo.SaleLegtPrice)
		if !ok {
			return ok, errCd, errMsg, bmlmafiadrp.SaleNftCrdListInqReply{}
		}
		ret.NftCrdSaleList[idx].SaleCoinTknList = append(ret.NftCrdSaleList[idx].SaleCoinTknList, klayInfo)

		// eth 판매정보
		ok, errCd, errMsg, ethInfo := GetCoinTknSlInfo(db, pMmbInfo, saleInfo.NftSaleNo, bcnmafiacommon.ChainEthereum, bcnmafiacommon.CoinTknEth, saleInfo.SaleLegtDvCd, saleInfo.SaleLegtPrice)
		if !ok {
			return ok, errCd, errMsg, bmlmafiadrp.SaleNftCrdListInqReply{}
		}
		ret.NftCrdSaleList[idx].SaleCoinTknList = append(ret.NftCrdSaleList[idx].SaleCoinTknList, ethInfo)

		// eth price

		// coinBasePriceStr := coinBasePrice.String()
		// startIdx := strings.Index(coinBasePriceStr, ".")

		// switch startIdx {
		// case -1:
		// 	// 소수부 없음
		// 	ret.NftCrdSaleList[idx].SaleCoinTknQnt = coinBasePrice.Mul(decimal.NewFromInt(saleInfo.SaleLegtPrice)).String()

		// default:
		// 	// 소수부 있음
		// 	length := len(coinBasePriceStr) - 1

		// 	var exponent int
		// 	for i := startIdx; i < length; i++ {
		// 		char := coinBasePriceStr[i : i+1]

		// 		if char != "0" && char != "." {
		// 			exponent = i - startIdx
		// 			break
		// 		}
		// 	}

		// 	mulTarget := int64(1)
		// 	for i := 0; i < exponent; i++ {
		// 		mulTarget *= 10
		// 	}

		// 	coinBasePriceMul := coinBasePrice.Mul(decimal.NewFromInt(mulTarget)).Ceil()

		// 	ret.NftCrdSaleList[idx].SaleCoinTknQnt = coinBasePriceMul.Mul(decimal.NewFromInt(saleInfo.SaleLegtPrice)).Div(decimal.NewFromInt(mulTarget)).String()
		// }
	}

	return true, "", "", ret
}

// SaleNftCrdInfoInqReqJob : 판매 NFT 카드 정보 조회 요청 작업
// @Summary : 판매 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, pSaleNftCrdInfoInq *bmlmafiadrp.SaleNftCrdInfoInq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.SaleNftCrdInfoInqReply
func SaleNftCrdInfoInqReqJob(db *gorm.DB, pSaleNftCrdInfoInq *bmlmafiadrp.SaleNftCrdInfoInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.SaleNftCrdInfoInqReply) {
	var ret bmlmafiadrp.SaleNftCrdInfoInqReply

	dbSaleNftCrdInfo := db.Select(`
		nft_crd_dv_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_dv_cd) as nft_crd_dv_nm,
		nft_crd_grd_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_grd_cd) as nft_crd_grd_nm,
		sale_qnt,
		sale_cplt_qnt,
		nft_nm,
		nft_destn,
		sale_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = sale_st_cd) as sale_st_nm,
		sale_blkchn_dv_cd as blkchn_dv_cd,
		sale_legt_dv_cd,
		sale_legt_price,
		sale_img_url
	`)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Table("sale_nft_crd")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Where("sale_st_cd = 'NF01500004' AND nft_sale_no = ?", pSaleNftCrdInfoInq.NftSaleNo)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Scan(&ret)
	if err := dbSaleNftCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdInfoInqReqJob-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.SaleNftCrdInfoInqReply{}
	}

	// 코인 토큰 코드에 따른 판매정보
	ok, errCd, errMsg, saleInfo := GetCoinTknSlInfo(db, pMmbInfo, pSaleNftCrdInfoInq.NftSaleNo, pSaleNftCrdInfoInq.BlkchnDvCd, pSaleNftCrdInfoInq.SaleCoinTknCd, ret.SaleLegtDvCd, ret.SaleLegtPrice)
	if !ok {
		return ok, errCd, errMsg, bmlmafiadrp.SaleNftCrdInfoInqReply{}
	}
	ret.BlkchnDvCd = saleInfo.BlkchnDvCd
	ret.SaleCoinTknCd = saleInfo.SaleCoinTknCd
	ret.SaleCoinTknNm = saleInfo.SaleCoinTknNm
	ret.SaleCoinTknQnt = saleInfo.SaleCoinTknQnt

	return true, "", "", ret
}

// SaleNftCrdPchReqJob : 판매 NFT 카드 구매 요청 작업
// @Summary : 판매 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, pSaleNftCrdPch *bmlmafiadrp.SaleNftCrdPch, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.SaleNftCrdPchReply
func SaleNftCrdPchReqJob(db *gorm.DB, pSaleNftCrdPch *bmlmafiadrp.SaleNftCrdPch, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.SaleNftCrdPchReply) {
	var ret bmlmafiadrp.SaleNftCrdPchReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pSaleNftCrdPch.Pin_No)

	// pin체크
	var mmbRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_reg_id = ? AND pin_no = ?", pMmbInfo.MmbRegId, hashPinNo).Take(&mmbRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100007, err.Error())
		return false, bcnmafiacommon.E001100007, bcnmafiacommon.E001100007Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// otp 동작 확인용 코드
	code, err := totp.GenerateCode(pMmbInfo.GoglOtimpKy, time.Now().UTC())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->GenerateCode", "otp GenerateCode error")
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// otp체크
	valid := totp.Validate(pSaleNftCrdPch.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->Validate", "OTP Invalid passcode!")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->OTP code compare", "Generated otp code: ", code, "request otp code: ", pSaleNftCrdPch.GoglOtimpCertNo)
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// 가격정보를 만들기 위해 조회
	var SaleNftCrd bmlmafiadrp.SaleNftCrdPchQuery
	dbSaleNftCrdInfo := db.Select(`
		nft_crd_dv_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_dv_cd) as nft_crd_dv_nm,
		nft_crd_grd_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_grd_cd) as nft_crd_grd_nm,
		nft_nm,
		nft_destn,
		sale_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = sale_st_cd) as sale_st_nm,
		sale_coin_tkn_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = sale_coin_tkn_cd) as sale_coin_tkn_nm,
		sale_qnt,
		sale_cplt_qnt,
		sale_blkchn_dv_cd,
		sale_coin_tkn_qnt,
		sale_legt_dv_cd,
		sale_legt_price,
		sale_img_url
	`)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Table("sale_nft_crd")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Where("sale_st_cd = 'NF01500004' AND nft_sale_no = ?", pSaleNftCrdPch.NftSaleNo)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Take(&SaleNftCrd)
	if err := dbSaleNftCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// 가격 계산
	coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(pSaleNftCrdPch.CoinTknCd, SaleNftCrd.SaleLegtDvCd)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SaleNftCrdPchReqJob-->coinBasePrice", "1달러당 코인 갯수", coinBasePrice.String())

	pchQnt, err := strconv.ParseInt(pSaleNftCrdPch.PchQnt, 10, 64)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->ParseInt", "pchQnt", pSaleNftCrdPch.PchQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// 현재 남은 카드 개수가 구매요청으로 들어온 개수를 감당가능한지 확인
	// 판매 수량 - 판매 완료 수량 + 구매개수 >= 0
	pchQntNew := SaleNftCrd.SaleQnt - SaleNftCrd.SaleCpltQnt + pchQnt
	if pchQntNew < 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->pchQntNew", "pchQntNew", pchQntNew)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, "not enough cards for sale")
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// 판매법정화폐가격
	SaleLegtPriceDecimal := decimal.NewFromInt(SaleNftCrd.SaleLegtPrice)
	// 구매개수
	pchQntDecimal, err := decimal.NewFromString(pSaleNftCrdPch.PchQnt)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->NewFromString", "pchQnt", pSaleNftCrdPch.PchQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// 1달러당 코인개수 * 법정화폐가격 = 카드 1개의 가격
	crdPrice := coinBasePrice.Mul(SaleLegtPriceDecimal).RoundCeil(3)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SaleNftCrdPchReqJob-->crdPrice", "1개당 가격", crdPrice.String())

	// 카드 1개의 가격 * 구매개수 = 총 가격
	totalPrice := crdPrice.Mul(pchQntDecimal)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SaleNftCrdPchReqJob-->totalPrice", "토탈 가격", totalPrice.String())

	if strings.Compare(totalPrice.String(), pSaleNftCrdPch.CoinTknQnt) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->compare price", "client", pSaleNftCrdPch.CoinTknQnt, "server", totalPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// 회원 지갑 가져옴
	var wltInfo dbmlmafiawlt.MmbWlt
	dbMmbWltInfo := db.Select("wlt_addr, hold_coin_qnt, wlt_reg_seq, blkchn_dv_cd").Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pSaleNftCrdPch.CoinTknCd).Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SaleNftCrdPchReqJob-->totalPrice", "회원 보유 코인", wltInfo.HoldCoinQnt.String())

	// 카드 판매 가격보다 보유 밸런스가 작을 때
	if totalPrice.Cmp(wltInfo.HoldCoinQnt) > 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->balance Cmp")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, "보유: "+wltInfo.HoldCoinQnt.String()+", 총 가격: "+totalPrice.String())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	var trmsStCd string
	if strings.Compare(SaleNftCrd.SaleCoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 {
		trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
	} else if strings.Compare(SaleNftCrd.SaleCoinTknCd, bcnmafiacommon.CoinTknKlayMafi) == 0 {
		trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
	}

	// 판매가능한 카드 갯수가 충분한지 확인
	var crdCnt int64
	dbCrdCheck := db.Select("nft_crd_reg_id, nft_crd_no, nft_tkn_id")
	dbCrdCheck = dbCrdCheck.Table("nft_crd")
	dbCrdCheck = dbCrdCheck.Where("nft_crd_st_cd = 'NF00300003' AND nft_crd_dv_cd = ? AND nft_crd_grd_cd = ? AND blkchn_dv_cd = ?", SaleNftCrd.NftCrdDvCd, SaleNftCrd.NftCrdGrdCd, bcnmafiacommon.ChainKlaytn)
	dbCrdCheck = dbCrdCheck.Count(&crdCnt)
	if err := dbCrdCheck.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->dbCrdCheck.Count")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	if crdCnt < pchQnt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->compare crdCnt and pchQnt", "판매가능갯수", crdCnt, "구매요청갯수", pchQnt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// NFT카드상태코드가 판매인 유니온카드 랜덤으로 뽑음
	var nftCrdRegId string
	var nftTknId int64
	dbNftCrdInfo := db.Select("nft_crd_reg_id, nft_crd_no, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd = 'NF00300003' AND nft_crd_dv_cd = ? AND nft_crd_grd_cd = ? AND blkchn_dv_cd = ?", SaleNftCrd.NftCrdDvCd, SaleNftCrd.NftCrdGrdCd, bcnmafiacommon.ChainKlaytn)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(int(pchQnt))
	rows, err := dbNftCrdInfo.Rows()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->Rows")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	var wltTrscInfos []dbmlmafiawlt.MmbWltTrscInfo
	var crdTrscDatas []dbmlmafianft.NftCrdTrscInfo
	for rows.Next() {
		var nftCrdNo string
		crdInfoRowErr := rows.Scan(&nftCrdRegId, &nftCrdNo, &nftTknId)
		if crdInfoRowErr != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, crdInfoRowErr.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
		}

		wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:     utility.MakeBizID("T", 5),
			BlkchnDvCd:    wltInfo.BlkchnDvCd,
			CoinTknCd:     pSaleNftCrdPch.CoinTknCd,
			WltTrscDvCd:   "WL00700002",
			TrmsDvCd:      trmsStCd,
			TrmsStCd:      bcnmafiacommon.TxStatusS,
			WdrwMmbRegId:  pMmbInfo.MmbRegId,
			WdrwWltAddr:   wltInfo.WltAddr,
			RcvMmbRegId:   "",
			RcvWltAddr:    "",
			SmctrtAddr:    "",
			TrmsCoin:      crdPrice,
			TrmsCoinComm:  decimal.Zero, // 코인전송 수수료는 고정
			TrsnId:        "",
			MmbRegId:      pMmbInfo.MmbRegId,
			WltTrscNo:     utility.MakeBizNumber("W", 19),
			WltRegSeq:     wltInfo.WltRegSeq,
			InoutDvCd:     "CM00600001",
			TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
			PlfrmTrmsComm: decimal.Zero,
		}

		// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
		dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ? AND LENGTH(cur_ownr_mmb_reg_id) = 0", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "nft_crd_st_cd": "NF00300004", "nft_crd_hold_dv_cd": "NF00900001", "moddt": srvrTime})
		if err := dbGiftReqTx.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->Updates", "nft_crd_reg_id", nftCrdRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
		}

		if dbGiftReqTx.RowsAffected == 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
		}

		crdTrscData := dbmlmafianft.NftCrdTrscInfo{
			NftTrscRegId:    utility.MakeBizID("N", 5),
			NftCrdRegId:     nftCrdRegId,
			InoutDvCd:       "CM00600001",
			TnsfMmbRegId:    "",
			TnsfWltAddr:     "",
			UdtkMmbRegId:    pMmbInfo.MmbRegId,
			UdtkWltAddr:     wltInfo.WltAddr,
			Trddy:           srvrTime,
			TrscBlkchnDvCd:  wltInfo.BlkchnDvCd,
			TrscCoinTknCd:   pSaleNftCrdPch.CoinTknCd,
			TrscCoinQnt:     crdPrice,     // 코인혹은 토큰
			TrscCommCoinQnt: decimal.Zero, // 내부거래이므로 수수료 0으로 고정
			TrscCpldt:       sql.NullTime{Time: srvrTime, Valid: true},
			TrscDvCd:        "NF00800001",
			NftTrscStCd:     "NF00700006",
			TrscAmt:         0,
			NftTknId:        nftTknId,
			PchTrsnId:       "",
		}

		crdTrscDatas = append(crdTrscDatas, crdTrscData)
		wltTrscInfos = append(wltTrscInfos, wltTrscInfo)
	}

	// 트랜잭션 생성
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 판매 NFT 카드 테이블에 판매완료된 수량 업데이트
	dbSaleNftCrdUpdates := tx.Table("sale_nft_crd")
	dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Where("nft_crd_dv_cd = ? AND nft_crd_grd_cd = ? AND sale_blkchn_dv_cd = ? AND sale_coin_tkn_cd = ?", SaleNftCrd.NftCrdDvCd, SaleNftCrd.NftCrdGrdCd, SaleNftCrd.SaleBlkchnDvCd, SaleNftCrd.SaleCoinTknCd)
	dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Updates(map[string]interface{}{
		"sale_cplt_qnt": SaleNftCrd.SaleCpltQnt + pchQnt,
		"moddt":         srvrTime,
	})

	// 지갑거래정보 테이블에 거래남김
	if tx := tx.Create(&wltTrscInfos); tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if tx := tx.Create(&crdTrscDatas); tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// 구매후 갱신되어야할 회원 밸런스값 (보유밸런스 - 판매가격)
	afterBuyQnt := wltInfo.HoldCoinQnt.Sub(totalPrice)

	dbWltInfoUpdate := tx.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pSaleNftCrdPch.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterBuyQnt,
		"moddt":         srvrTime,
	})

	if err := dbWltInfoUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->dbWltInfoUpdate.UpdateColumns", "mmb_reg_id", pMmbInfo.MmbRegId, "coin_token_code", pSaleNftCrdPch.CoinTknCd, "afterBuyQnt", afterBuyQnt.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// 업데이트 대상이 없는 경우 에러로 간주
	if dbWltInfoUpdate.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->dbWltInfoUpdate.UpdateColumns result", dbWltInfoUpdate.RowsAffected)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbWltInfoUpdate.RowsAffected)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	// 모두 문제 없을 시 커밋
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SaleNftCrdPchReqJob-->tx.Commit")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.SaleNftCrdPchReply{}
	}

	ret.CoinTknCd = pSaleNftCrdPch.CoinTknCd
	ret.CoinTknQnt = pSaleNftCrdPch.CoinTknQnt
	ret.NftCrdDvCd = SaleNftCrd.NftCrdDvCd
	ret.NftCrdDvNm = SaleNftCrd.NftCrdDvNm
	ret.NftCrdGrdCd = SaleNftCrd.NftCrdGrdCd
	ret.NftCrdGrdNm = SaleNftCrd.NftCrdGrdNm
	ret.NftDestn = SaleNftCrd.NftDestn
	ret.NftNm = SaleNftCrd.NftNm
	ret.PchQnt = pSaleNftCrdPch.PchQnt
	ret.SaleCoinTknCd = SaleNftCrd.SaleCoinTknCd
	ret.SaleCoinTknNm = SaleNftCrd.SaleCoinTknNm
	ret.SaleCoinTknQnt = crdPrice.String()
	ret.SaleImgUrl = SaleNftCrd.SaleImgUrl
	ret.SaleLegtDvCd = SaleNftCrd.SaleLegtDvCd
	ret.SaleLegtPrice = SaleNftCrd.SaleLegtPrice
	ret.SaleStCd = SaleNftCrd.SaleStCd
	ret.SaleStNm = SaleNftCrd.SaleStNm

	return true, "", "", ret
}

func GetCoinTknSlInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, nftSaleNo string, blkchnDvCd string, coinTknCd string, saleLegtDvCd string, SaleLegtPrice int64) (bool, string, string, bmlmafiadrp.SaleCoinTknInfo) {
	// 판매정보
	saleCoinTkn := bmlmafiadrp.SaleCoinTknInfo{
		BlkchnDvCd:    blkchnDvCd,
		SaleCoinTknCd: coinTknCd,
	}

	// 코인토큰이름 구함
	dbCoinTknInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", coinTknCd).Take(&saleCoinTkn.SaleCoinTknNm)
	if err := dbCoinTknInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCoinTknSlInfo-->dbCoinTknInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.SaleCoinTknInfo{}
	}

	// 화폐에 대한 정보가 없을 땐 판매정보가 없어서 빈 값이거나, 잘못된 요청이 들어왔을 때
	if strings.Compare(saleLegtDvCd, "") == 0 {
		return true, "", "", bmlmafiadrp.SaleCoinTknInfo{
			BlkchnDvCd:          saleCoinTkn.BlkchnDvCd,
			SaleCoinTknCd:       saleCoinTkn.SaleCoinTknCd,
			SaleCoinTknNm:       saleCoinTkn.SaleCoinTknNm,
			DcBefSaleCoinTknQnt: "0",
			SaleCoinTknQnt:      "0",
			Dcrt:                0,
		}
	}

	// klay price
	coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(coinTknCd, saleLegtDvCd)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GetCoinTknSlInfo-->GetCoinLegtPriceRatio", "coinBasePrice", coinBasePrice.String())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCoinTknSlInfo-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.SaleCoinTknInfo{}
	}

	// 할인여부 확인
	var dcrate decimal.Decimal
	dbDcInfo := db.Select("spdi.dcrt")
	dbDcInfo = dbDcInfo.Table("sale_dc_info sdi")
	dbDcInfo = dbDcInfo.Joins("JOIN sale_price_dc_info spdi ON spdi.sale_nft_crd_reg_id = sdi.sale_nft_crd_reg_id AND spdi.reg_seq = sdi.reg_seq")
	dbDcInfo = dbDcInfo.Joins("JOIN sale_nft_crd snc ON snc.sale_nft_crd_reg_id = sdi.sale_nft_crd_reg_id")
	dbDcInfo = dbDcInfo.Where("snc.nft_sale_no = ? AND spdi.blkchn_dv_cd = ? AND spdi.coin_tkn_cd = ? AND spdi.legt_dv_cd = ? AND dc_strdt <= NOW() AND sale_enddt >= NOW()", nftSaleNo, blkchnDvCd, coinTknCd, saleLegtDvCd)
	dbDcInfo = dbDcInfo.Limit(1).Find(&dcrate)
	if err := dbDcInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCoinTknSlInfo-->dbDcInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.SaleCoinTknInfo{}
	}

	saleCoinTkn.DcBefSaleCoinTknQnt = coinBasePrice.Mul(decimal.NewFromInt(SaleLegtPrice)).RoundCeil(3).String()

	discount := decimal.NewFromInt(SaleLegtPrice).Mul(decimal.NewFromInt(100).Sub(dcrate).Div(decimal.NewFromInt(100)))
	saleCoinTkn.SaleCoinTknQnt = coinBasePrice.Mul(discount).RoundCeil(3).String()
	saleCoinTkn.Dcrt = dcrate.BigInt().Int64()
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GetCoinTknSlInfo-->saleInfo", "SaleCoinTknQnt", saleCoinTkn.SaleCoinTknQnt)

	return true, "", "", saleCoinTkn
}

func RecoverQnt(db *gorm.DB, saleQnt int64, caovQnt int64, totSaleQnt int64, totPchQnt int64, saleNftCrdRegId string) {
	saleQnt += saleQnt + totPchQnt
	caovQnt += totPchQnt
	totSaleQnt += totPchQnt

	fixedSrvrTime, _ := utility.GetSrvrTime(db)
	queryString := fmt.Sprintf(`
		UPDATE sale_nft_crd 
		SET sale_qnt = %d, caov_qnt = %d, tot_sale_qnt = %d, moddt = '%s', modifr = '%s'
		WHERE sale_nft_crd_reg_id = '%s'
	`, saleQnt, caovQnt, totSaleQnt, fixedSrvrTime.Format("2006-01-02 15:04:05.000"), bcncommon.SystemUsr, saleNftCrdRegId)
	if err := db.Exec(queryString).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "RecoverQnt-->recover failed")
		utility.PrintLog(nil, bcncommon.SystemLogError, "RecoverQnt-->recover failed message", err.Error())
	}
}

// 망취소
func VoidTransaction(token string, pMmbInfo bmlmafiamem.MmbInfo, withVatPrice decimal.Decimal, payRes utility.BillKeycommonRes) (bool, utility.PayCancelRes) {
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
		err, payCancelRes := utility.PayCancel(token, payCancelInfo)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "VoidTransaction-->망 취소 ", i+1, "회차 실패")
			continue
		}

		if !utility.ResValidator(&payCancelRes).ResValid() {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "VoidTransaction-->망 취소 ", i+1, "회차 실패")
		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "VoidTransaction-->망 취소 ", i+1, "회차 성공")
			return true, payCancelRes
		}
	}

	// 결제취소 3회 시도가 모두 실패했을 때 teams로 알람
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "VoidTransaction-->망 취소 ", "최종 실패")
	return false, utility.PayCancelRes{}
}
