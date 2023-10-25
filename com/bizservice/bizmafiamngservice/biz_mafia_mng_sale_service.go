package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngsale "bcapi/com/bizmodels/mafiamng/mngsale"
	dbmlmafiasale "bcapi/database/dbmodels/mafia/sale"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"database/sql"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/shopspring/decimal"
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
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN cart c ON c.cart_reg_id = cnsi.cart_reg_id")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA001' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsi.sale_typ_cd")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA002' AND use_yn = 'Y') cc2 ON cc2.com_cd = cnsi.sale_st_cd")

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
		dbCartNftSaleInfo = dbCartNftSaleInfo.Where("cnsi.dc_sale_yn = ?", pSaleMgntListInq.DcSaleYn)
	}

	// 판매시작일 ~ 판매종료일
	dbCartNftSaleInfo = dbCartNftSaleInfo.Where("(DATE(?) BETWEEN cnsi.sale_strdt AND cnsi.sale_enddt) OR (DATE(?) BETWEEN cnsi.sale_strdt AND cnsi.sale_enddt)", pSaleMgntListInq.SaleStrdt, pSaleMgntListInq.SaleEnddt)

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
		cnsi.sale_cplt_qnt,
		cnsi.royt_paym_rto,
		cnsi.royt_paym_mny_cd,
		cc3.com_cd_nm as royt_paym_mny_nm
	`)
	dbCartNftSaleInfo = dbCartNftSaleInfo.Table("cart_nft_sale_info cnsi")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN cart c ON c.cart_reg_id = cnsi.cart_reg_id")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA001' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsi.sale_typ_cd")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA002' AND use_yn = 'Y') cc2 ON cc2.com_cd = cnsi.sale_st_cd")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA004' AND use_yn = 'Y') cc3 ON cc3.com_cd = cnsi.royt_paym_mny_cd")
	dbCartNftSaleInfo = dbCartNftSaleInfo.Where("cnsi.cart_nft_sale_no = ? AND c.cart_no = ?", pSaleDtlsInfoInq.CartNftSaleNo, pSaleDtlsInfoInq.CartNo)
	dbCartNftSaleInfo = dbCartNftSaleInfo.Take(&ret)
	if err := dbCartNftSaleInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleMgntListInqReqInfo-->dbCartNftSaleInfo.Take", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400002)
		return false, bcnmafiamngcommon.ME002400002, bcnmafiamngcommon.ME002400002Msg, bmlmafiamngsale.SaleDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// SaleInfoRegReqInfo : 판매 정보 등록
// @Summary : 판매 정보를 등록한다.
// @Description :
func SaleInfoRegReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleInfoReg *bmlmafiamngsale.SaleInfoReg) (bool, string, string) {

	// 카르텔 정보 확인
	var cartRegId string
	dbCartInfo := db.Select("cart_reg_id")
	dbCartInfo = dbCartInfo.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ? AND cart_st_cd = 'CA00100002'", pSaleInfoReg.CartNo)
	dbCartInfo = dbCartInfo.Take(&cartRegId)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->dbCartInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400003, err.Error())
		return false, bcnmafiamngcommon.ME002400003, bcnmafiamngcommon.ME002400003Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	saleStrdt, err := time.Parse("2006-01-02 15:04", pSaleInfoReg.SaleStrdt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400003, err.Error())
		return false, bcnmafiamngcommon.ME002400003, bcnmafiamngcommon.ME002400003Msg
	}

	saleEnddt, err := time.Parse("2006-01-02 15:04", pSaleInfoReg.SaleEnddt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400003, err.Error())
		return false, bcnmafiamngcommon.ME002400003, bcnmafiamngcommon.ME002400003Msg
	}

	saleInfo := dbmlmafiasale.CartNftSaleInfo{
		CartNftSaleRegId: utility.MakeBizID("", 4),
		CartRegId:        cartRegId,
		CartNftSaleNo:    utility.MakeBizNumber("", 18),
		SaleNm:           pSaleInfoReg.SaleNm,
		SaleTypCd:        pSaleInfoReg.SaleTypCd,
		SaleStCd:         pSaleInfoReg.SaleStCd,
		SaleStrdt:        saleStrdt,
		SaleEnddt:        saleEnddt,
		SaleGud:          pSaleInfoReg.SaleGud,
		DcSaleYn:         pSaleInfoReg.DcSaleYn,
		SaleQnt:          pSaleInfoReg.SaleQnt,
		SaleCpltQnt:      0,
		RoytPaymRto:      decimal.NewFromInt(pSaleInfoReg.RoytPaymRto),
		RoytPaymMnyCd:    pSaleInfoReg.RoytPaymMnyCd,
		// SrtSeq: ,
		Regdt:  srvrTime,
		Regr:   "",
		Moddt:  sql.NullTime{},
		Modifr: "",
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(&saleInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->tx.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400003, err.Error())
		return false, bcnmafiamngcommon.ME002400003, bcnmafiamngcommon.ME002400003Msg
	}

	dbSaleInfoUpdate := tx.Exec(`
		UPDATE cart_nft_sale_info
		SET srt_seq = (
			(
				SELECT sv
				FROM (
					SELECT MAX(srt_seq) as sv
					FROM cart_nft_sale_info
				) as sub_sv
			) + 1
		)
		WHERE cart_nft_sale_no = ?
	`, saleInfo.CartNftSaleNo)
	if err := dbSaleInfoUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->tx.Exec")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400003, err.Error())
		return false, bcnmafiamngcommon.ME002400003, bcnmafiamngcommon.ME002400003Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400003, err.Error())
		return false, bcnmafiamngcommon.ME002400003, bcnmafiamngcommon.ME002400003Msg
	}

	return true, "", ""
}

// SaleInfoChgReqInfo : 판매 정보 수정
// @Summary : 판매 정보를 수정한다.
// @Description :
func SaleInfoChgReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleInfoChg *bmlmafiamngsale.SaleInfoChg) (bool, string, string) {

	// 카르텔 정보 확인
	var isExistsCart bool
	dbIsExistsCart := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart
			WHERE cart_no = ? AND cart_st_cd = 'CA00100002'
		)
	`, pSaleInfoChg.CartNo)
	if err := dbIsExistsCart.Take(&isExistsCart).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoChgReqInfo-->dbIsExistsCart.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400004, err.Error())
		return false, bcnmafiamngcommon.ME002400004, bcnmafiamngcommon.ME002400004Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	saleStrdt, err := time.Parse("2006-01-02 15:04", pSaleInfoChg.SaleStrdt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400004, err.Error())
		return false, bcnmafiamngcommon.ME002400004, bcnmafiamngcommon.ME002400004Msg
	}

	saleEnddt, err := time.Parse("2006-01-02 15:04", pSaleInfoChg.SaleEnddt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400004, err.Error())
		return false, bcnmafiamngcommon.ME002400004, bcnmafiamngcommon.ME002400004Msg
	}

	saleInfo := dbmlmafiasale.CartNftSaleInfo{
		SaleNm:        pSaleInfoChg.SaleNm,
		SaleTypCd:     pSaleInfoChg.SaleTypCd,
		SaleStCd:      pSaleInfoChg.SaleStCd,
		SaleStrdt:     saleStrdt,
		SaleEnddt:     saleEnddt,
		SaleGud:       pSaleInfoChg.SaleGud,
		DcSaleYn:      pSaleInfoChg.DcSaleYn,
		SaleQnt:       pSaleInfoChg.SaleQnt,
		RoytPaymRto:   decimal.NewFromInt(pSaleInfoChg.RoytPaymRto),
		RoytPaymMnyCd: pSaleInfoChg.RoytPaymMnyCd,
		Moddt:         sql.NullTime{Time: srvrTime, Valid: true},
	}

	dbSaleInfoUpdate := db.Table("cart_nft_sale_info").Where("cart_nft_sale_no = ?", pSaleInfoChg.CartNftSaleNo).Updates(&saleInfo)
	if err := dbSaleInfoUpdate.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->dbSaleInfoUpdate.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400004, err.Error())
		return false, bcnmafiamngcommon.ME002400004, bcnmafiamngcommon.ME002400004Msg
	}

	return true, "", ""
}

// SaleInfoDelReqInfo : 판매 정보 삭제
// @Summary : 판매 정보를 삭제한다.
// @Description :
func SaleInfoDelReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleInfoDel *bmlmafiamngsale.SaleInfoDel) (bool, string, string) {

	// 판매등록ID 쿼리
	var cartNftSaleRegId string
	dbSaleRegId := db.Select("cart_nft_sale_reg_id")
	dbSaleRegId = dbSaleRegId.Table("cart_nft_sale_info")
	dbSaleRegId = dbSaleRegId.Where("cart_nft_sale_no = ?", pSaleInfoDel.CartNftSaleNo)
	dbSaleRegId = dbSaleRegId.Take(&cartNftSaleRegId)
	if err := dbSaleRegId.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoDelReqInfo-->dbSaleRegId.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400005, err.Error())
		return false, bcnmafiamngcommon.ME002400005, bcnmafiamngcommon.ME002400005Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 판매정보 상태 '삭제'로 변경
	saleInfo := dbmlmafiasale.CartNftSaleInfo{
		SaleStCd: "SA00200006",
		Moddt:    sql.NullTime{Time: srvrTime, Valid: true},
	}

	dbSaleInfoUpdates := tx.Where("cart_nft_sale_reg_id = ?", cartNftSaleRegId)
	dbSaleInfoUpdates = dbSaleInfoUpdates.Updates(&saleInfo)
	if err := dbSaleInfoUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoDelReqInfo-->dbSaleInfoUpdates.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400005, err.Error())
		return false, bcnmafiamngcommon.ME002400005, bcnmafiamngcommon.ME002400005Msg
	}

	// 판매정보에 대한 판매가격정보들 상태 '삭제'로 변경
	salePriceInfo := dbmlmafiasale.CartNftSalePriceInfo{
		PriceApclStCd: "SA00500004",
		Moddt:         sql.NullTime{Time: srvrTime, Valid: true},
	}

	dbSalePriceInfoUpdates := tx.Where("cart_nft_sale_reg_id = ?", cartNftSaleRegId)
	dbSalePriceInfoUpdates = dbSalePriceInfoUpdates.Updates(&salePriceInfo)
	if err := dbSalePriceInfoUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoDelReqInfo-->dbSalePriceInfoUpdates.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400005, err.Error())
		return false, bcnmafiamngcommon.ME002400005, bcnmafiamngcommon.ME002400005Msg
	}

	// 판매가격등록ID들 쿼리
	var salePriceRegIds []string
	dbSalePriceRegId := db.Select("cart_nft_sale_price_reg_id")
	dbSalePriceRegId = dbSalePriceRegId.Table("cart_nft_sale_price_info")
	dbSalePriceRegId = dbSalePriceRegId.Where("cart_nft_sale_reg_id = ?", cartNftSaleRegId)
	dbSalePriceRegId = dbSalePriceRegId.Scan(&salePriceRegIds)
	if err := dbSalePriceRegId.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoDelReqInfo-->dbSalePriceRegId.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400005, err.Error())
		return false, bcnmafiamngcommon.ME002400005, bcnmafiamngcommon.ME002400005Msg
	}

	// 판매가격정보에 대한 할인정보 상태 '삭제'로 변경
	saleDcInfo := dbmlmafiasale.CartNftSaleDcInfo{
		DcStCd: "SA00700004",
		Moddt:  sql.NullTime{Time: srvrTime, Valid: true},
	}

	dbSaleDcInfoUpdates := tx.Where("cart_nft_sale_price_reg_id IN ?", salePriceRegIds)
	dbSaleDcInfoUpdates = dbSaleDcInfoUpdates.Updates(&saleDcInfo)
	if err := dbSaleDcInfoUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoDelReqInfo-->dbSaleDcInfoUpdates.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400005, err.Error())
		return false, bcnmafiamngcommon.ME002400005, bcnmafiamngcommon.ME002400005Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoDelReqInfo-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400005, err.Error())
		return false, bcnmafiamngcommon.ME002400005, bcnmafiamngcommon.ME002400005Msg
	}

	return true, "", ""
}

// SaleImgListInqReqInfo : 판매 이미지 목록 조회
// @Summary : 판매 이미지 목록을 조회한다.
// @Description :
func SaleImgListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleImgListInq *bmlmafiamngsale.SaleImgListInq) (bool, string, string, bmlmafiamngsale.SaleImgListInqReply) {
	var ret bmlmafiamngsale.SaleImgListInqReply

	dbSaleImgInfo := db.Select(`
		cart_nft_sale_no,
		cart_nft_sale_img_no,
		cart_nft_xps_psn_cd,
		img_resol_cd,
		file_logic_path as img_file_path
	`)
	dbSaleImgInfo = dbSaleImgInfo.Table("cart_nft_sale_img cnsimg")
	dbSaleImgInfo = dbSaleImgInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsimg.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbSaleImgInfo = dbSaleImgInfo.Where("cnsi.cart_nft_sale_no = ?", pSaleImgListInq.CartNftSaleNo)
	dbSaleImgInfo = dbSaleImgInfo.Scan(&ret.CartNftSaleImgList)
	if err := dbSaleImgInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgListInqReqInfo-->dbSaleImgInfo.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400006, err.Error())
		return false, bcnmafiamngcommon.ME002400006, bcnmafiamngcommon.ME002400006Msg, bmlmafiamngsale.SaleImgListInqReply{}
	}

	// NULL 방지 코드
	if ret.CartNftSaleImgList == nil {
		ret.CartNftSaleImgList = make([]bmlmafiamngsale.CartNftSaleImg, 0)
	}

	return true, "", "", ret
}

// SaleImgSaveReqInfo : 판매 이미지 저장
// @Summary : 판매 이미지를 저장한다.
// @Description :
func SaleImgSaveReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleImgSave *bmlmafiamngsale.SaleImgSave) (bool, string, string) {

	var cartNftSaleInfo dbmlmafiasale.CartNftSaleInfo
	dbSaleInfo := db.Select("cart_nft_sale_reg_id")
	dbSaleInfo = dbSaleInfo.Table("cart_nft_sale_info")
	dbSaleInfo = dbSaleInfo.Where("cart_nft_sale_no = ?", pSaleImgSave.CartNftSaleNo)
	dbSaleInfo = dbSaleInfo.Take(&cartNftSaleInfo)
	if err := dbSaleInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo-->dbSaleInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007, err.Error())
		return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
	}

	var saleImg dbmlmafiasale.CartNftSaleImg
	dbSaleImgInfo := db.Select("cart_nft_sale_img_no, cart_nft_xps_psn_cd")
	dbSaleImgInfo = dbSaleImgInfo.Table("cart_nft_sale_img")
	dbSaleImgInfo = dbSaleImgInfo.Where("cart_nft_sale_img_no = ?", pSaleImgSave.CartNftSaleImgNo)
	dbSaleImgInfo = dbSaleImgInfo.Limit(1).Find(&saleImg)
	if err := dbSaleImgInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo-->dbIsExistsImg.Find")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007, err.Error())
		return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
	}

	var imgFilePath string
	if strings.Compare(pSaleImgSave.ImgFilePath, "") != 0 {
		_, fileName := path.Split(pSaleImgSave.ImgFilePath)
		pTgtUrl := path.Join(pSaleImgSave.CartNftXpsPsnCd, pSaleImgSave.CartNftSaleNo, pSaleImgSave.CartNftXpsPsnCd, fileName)
		ok, _, errMsg := utility.AwsS3CopyDeleteFile(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaleImgSave.ImgFilePath, pTgtUrl)
		if !ok {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo-->utility.AwsS3CopyDeleteFile")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007, errMsg)
			return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
		}

		u, err := url.Parse(pSaleImgSave.ImgFilePath)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo->Parse")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007, errMsg)
			return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
		}
		imgFilePath = strings.Replace(pSaleImgSave.ImgFilePath, u.EscapedPath(), "/"+pTgtUrl, -1)
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	if strings.Compare(saleImg.CartNftSaleImgNo, "") != 0 {
		saleImgInfo := dbmlmafiasale.CartNftSaleImg{
			FileLogicPath: imgFilePath,
			Moddt:         sql.NullTime{Time: srvrTime, Valid: true},
		}
		dbSaleImgUpdates := tx.Table("cart_nft_sale_img")
		dbSaleImgUpdates = dbSaleImgUpdates.Where("cart_nft_sale_img_no = ?", saleImg.CartNftSaleImgNo)
		dbSaleImgUpdates = dbSaleImgUpdates.Updates(&saleImgInfo)
		if err := dbSaleImgUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo->dbSaleImgUpdates.Updates")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007, err.Error())
			return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
		}
	} else {
		cartNftSaleImg := dbmlmafiasale.CartNftSaleImg{
			CartNftSaleRegId: cartNftSaleInfo.CartNftSaleRegId,
			CartNftXpsPsnCd:  pSaleImgSave.CartNftXpsPsnCd,
			ImgResolCd:       "CM00300001",
			CartNftSaleImgNo: utility.MakeBizNumber("CSI", 17),
			FilePhycPath:     "",
			FileLogicPath:    imgFilePath,
			Regdt:            srvrTime,
			Regr:             "",
			Moddt:            sql.NullTime{},
			Modifr:           "",
		}

		if err := tx.Create(&cartNftSaleImg).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo->db.Create")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007, err.Error())
			return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
		}

		dbSaleImgUpdate := tx.Table("cart_nft_sale_img")
		dbSaleImgUpdate = dbSaleImgUpdate.Where("cart_nft_sale_img_no = ?", cartNftSaleImg.CartNftSaleImgNo)
		dbSaleImgUpdate = dbSaleImgUpdate.Update("reg_seq", gorm.Expr("((SELECT sv FROM (SELECT MAX(reg_seq) as sv FROM cart_nft_sale_img) as sub_sv) + 1)"))
		if err := dbSaleImgUpdate.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo->dbSaleImgUpdate.Update")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007, err.Error())
			return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007, err.Error())
		return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
	}

	return true, "", ""
}

// SaleImgDelReqInfo : 판매 이미지 삭제
// @Summary : 판매 이미지를 삭제한다.
// @Description :
func SaleImgDelReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleImgDel *bmlmafiamngsale.SaleImgDel) (bool, string, string) {

	dbSaleImgDelete := db.Where("cart_nft_sale_no = ?", pSaleImgDel.CartNftSaleImgNo).Delete(&dbmlmafiasale.CartNftSaleInfo{})
	if err := dbSaleImgDelete.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgDelReqInfo-->dbSaleImgDelete.Delete")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400005, err.Error())
		return false, bcnmafiamngcommon.ME002400005, bcnmafiamngcommon.ME002400005Msg
	}

	return true, "", ""
}

// SalePriceListInqReqInfo : 판매 가격 목록 조회
// @Summary : 판매 가격 목록을 조회한다.
// @Description :
func SalePriceListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSalePriceListInq *bmlmafiamngsale.SalePriceListInq) (bool, string, string, bmlmafiamngsale.SalePriceListInqReply) {
	var ret bmlmafiamngsale.SalePriceListInqReply

	dbSalePriceInfo := db.Select(`
		cnsi.cart_nft_sale_no,
		cnspi.cart_nft_sale_price_no,
		cnspi.pmt_metd_cd,
		cc1.com_cd_nm as pmt_metd_nm,
		CASE sale_price_calc_cd 
			WHEN 'SA00800002' THEN cc4.com_cd_nm 
			ELSE '' 
		END as sale_price_calc,
		CASE sale_price_calc_cd
			WHEN 'SA00800002' THEN cnspi.basc_pmt_mny_price
			ELSE 0
		END as basc_pmt_mny_price,
		cc5.com_cd_nm as basc_pmt_mny_nm,
		cnspi.pmt_mny_cd,
		cc2.com_cd_nm as pmt_mny_nm,
		cnspi.price_apcl_st_cd,
		cc3.com_cd_nm as price_apcl_st_nm,
		DATE_FORMAT(cnspi.apcl_strdt, '%Y-%m-%d %H:%i') as apcl_strdt,
		DATE_FORMAT(cnspi.apcl_enddt, '%Y-%m-%d %H:%i') as apcl_enddt,
		cnspi.sale_price as sale_price_qnt,
		cnspi.srt_seq,
		DATE_FORMAT(cnspi.regdt, '%Y-%m-%d %T') as regdt,
		DATE_FORMAT(cnspi.moddt, '%Y-%m-%d %T') as moddt
	`)
	dbSalePriceInfo = dbSalePriceInfo.Table("cart_nft_sale_price_info cnspi")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnspi.cart_nft_sale_reg_id")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM010' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnspi.pmt_metd_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM011' AND use_yn = 'Y') cc2 ON cc2.com_cd = cnspi.pmt_mny_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA005' AND use_yn = 'Y') cc3 ON cc3.com_cd = cnspi.price_apcl_st_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA008' AND use_yn = 'Y') cc4 ON cc4.com_cd = cnspi.sale_price_calc_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC008' AND use_yn = 'Y') cc5 ON cc5.com_cd = cnspi.basc_pmt_mny_cd")
	dbSalePriceInfo = dbSalePriceInfo.Where("cnsi.cart_nft_sale_no = ?", pSalePriceListInq.CartNftSaleNo)
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbSalePriceInfo, pSalePriceListInq.PageNo, pSalePriceListInq.Pagerecnum, &ret.SalePriceList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceListInqReqInfo-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400009)
		return false, bcnmafiamngcommon.ME002400009, bcnmafiamngcommon.ME002400009Msg, bmlmafiamngsale.SalePriceListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.SalePriceList == nil {
		ret.SalePriceList = make([]bmlmafiamngsale.SalePrice, 0)
	}

	return true, "", "", ret
}

// SalePriceListInqReqInfo : 판매 가격 정렬 순서 변경
// @Summary : 판매 가격 정렬 순서를 변경한다.
// @Description :
func SalePriceSrtSeqChgReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSalePriceSrtSeqChg *bmlmafiamngsale.SalePriceSrtSeqChg) (bool, string, string) {

	var salePriceInfo []dbmlmafiasale.CartNftSalePriceInfo
	dbSalePriceInfo := db.Select(`
		cnspi.cart_nft_sale_price_reg_id,
		cnspi.srt_seq
	`)
	dbSalePriceInfo = dbSalePriceInfo.Table("cart_nft_sale_price_info cnspi")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnspi.cart_nft_sale_reg_id")
	dbSalePriceInfo = dbSalePriceInfo.Where("cnspi.cart_nft_sale_price_no IN (?, ?)", pSalePriceSrtSeqChg.CartNftSalePriceNo, pSalePriceSrtSeqChg.TgtCartNftSalePriceNo)
	dbSalePriceInfo = dbSalePriceInfo.Scan(&salePriceInfo)
	if err := dbSalePriceInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceSrtSeqChgReqInfo-->dbSalePriceInfo.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400010, err.Error())
		return false, bcnmafiamngcommon.ME002400010, bcnmafiamngcommon.ME002400010Msg
	}

	if len(salePriceInfo) != 2 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceSrtSeqChgReqInfo-->dbSalePriceInfo.Scan", "salePriceInfo length: ", len(salePriceInfo))
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400010)
		return false, bcnmafiamngcommon.ME002400010, bcnmafiamngcommon.ME002400010Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	dbSalePriceUpdates := tx.Exec(`
		UPDATE cart_nft_sale_price_info
		SET srt_seq = ?, moddt = ?
		WHERE srt_seq = ? AND cart_nft_sale_price_reg_id = ?
	`, salePriceInfo[1].SrtSeq, srvrTime, salePriceInfo[0].SrtSeq, salePriceInfo[0].CartNftSalePriceRegId)
	if err := dbSalePriceUpdates.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceSrtSeqChgReqInfo-->dbSalePriceUpdates.Exec")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400010, err.Error())
		return false, bcnmafiamngcommon.ME002400010, bcnmafiamngcommon.ME002400010Msg
	}

	dbTargetSalePriceUpdates := tx.Exec(`
		UPDATE cart_nft_sale_price_info
		SET srt_seq = ?, moddt = ?
		WHERE srt_seq = ? AND cart_nft_sale_price_reg_id = ?
	`, salePriceInfo[0].SrtSeq, srvrTime, salePriceInfo[1].SrtSeq, salePriceInfo[1].CartNftSalePriceRegId)
	if err := dbTargetSalePriceUpdates.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceSrtSeqChgReqInfo-->dbSalePriceUpdates.Exec")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400010, err.Error())
		return false, bcnmafiamngcommon.ME002400010, bcnmafiamngcommon.ME002400010Msg
	}

	if err := tx.Commit().Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceSrtSeqChgReqInfo-->dbSalePriceUpdates.Exec")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400010, err.Error())
		return false, bcnmafiamngcommon.ME002400010, bcnmafiamngcommon.ME002400010Msg
	}

	return true, "", ""
}

// SalePriceDtlsInfoInqReqInfo : 판매 가격 상세 정보 조회
// @Summary : 판매 가격 상세 정보를 조회한다.
// @Description :
func SalePriceDtlsInfoInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSalePriceDtlsInfoInq *bmlmafiamngsale.SalePriceDtlsInfoInq) (bool, string, string, bmlmafiamngsale.SalePriceDtlsInfoInqReply) {
	var ret bmlmafiamngsale.SalePriceDtlsInfoInqReply

	dbSalePriceInfo := db.Select(`
		cnspi.pmt_metd_cd,
		cc1.com_cd_nm as pmt_metd_nm,
		CASE sale_price_calc_cd 
			WHEN 'SA00800002' THEN cc4.com_cd_nm 
			ELSE '' 
		END as sale_price_calc,
		CASE sale_price_calc_cd
			WHEN 'SA00800002' THEN cnspi.basc_pmt_mny_price
			ELSE 0
		END as basc_pmt_mny_price,
		cnspi.pmt_mny_cd,
		cc2.com_cd_nm as pmt_mny_nm,
		cnspi.price_apcl_st_cd,
		cc3.com_cd_nm as price_apcl_st_nm,
		DATE_FORMAT(cnspi.apcl_strdt, '%Y-%m-%d %H:%i') as apcl_strdt,
		DATE_FORMAT(cnspi.apcl_enddt, '%Y-%m-%d %H:%i') as apcl_enddt,
		cnspi.sale_price as sale_price_qnt,
		cnspi.rps_sale_price_yn,
		cnspi.sale_price_calc_cd,
		cc4.com_cd_nm as sale_price_calc_nm,
		cnspi.basc_pmt_mny_cd,
		cc5.com_cd_nm as basc_pmt_mny_nm,
		cnspi.andid_iap_price_id,
		cnspi.ios_iap_price_id,
		DATE_FORMAT(cnspi.regdt, '%Y-%m-%d %T') as regdt,
		DATE_FORMAT(cnspi.moddt, '%Y-%m-%d %T') as moddt
	`)
	dbSalePriceInfo = dbSalePriceInfo.Table("cart_nft_sale_price_info cnspi")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM010' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnspi.pmt_metd_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM011' AND use_yn = 'Y') cc2 ON cc2.com_cd = cnspi.pmt_mny_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA005' AND use_yn = 'Y') cc3 ON cc3.com_cd = cnspi.price_apcl_st_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA008' AND use_yn = 'Y') cc4 ON cc4.com_cd = cnspi.sale_price_calc_cd")
	dbSalePriceInfo = dbSalePriceInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC008' AND use_yn = 'Y') cc5 ON cc5.com_cd = cnspi.basc_pmt_mny_cd")
	dbSalePriceInfo = dbSalePriceInfo.Where("cnspi.cart_nft_sale_price_no = ?", pSalePriceDtlsInfoInq.CartNftSalePriceNo)
	dbSalePriceInfo = dbSalePriceInfo.Take(&ret)
	if err := dbSalePriceInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceDtlsInfoInqReqInfo-->dbSalePriceInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400011, err.Error())
		return false, bcnmafiamngcommon.ME002400011, bcnmafiamngcommon.ME002400011Msg, bmlmafiamngsale.SalePriceDtlsInfoInqReply{}
	}

	dbPriceXpsSettpInfo := db.Select(`
		cnspxs.price_xps_dv_cd,
		cc1.com_cd_nm as price_xps_dv_nm
	`)
	dbPriceXpsSettpInfo = dbPriceXpsSettpInfo.Table("cart_nft_sale_price_xps_settp cnspxs")
	dbPriceXpsSettpInfo = dbPriceXpsSettpInfo.Joins("JOIN cart_nft_sale_price_info cnspi ON cnspi.cart_nft_sale_price_reg_id = cnspxs.cart_nft_sale_price_reg_id")
	dbPriceXpsSettpInfo = dbPriceXpsSettpInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA010' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnspxs.price_xps_dv_cd")
	dbPriceXpsSettpInfo = dbPriceXpsSettpInfo.Where("cnspi.cart_nft_sale_price_no = ?", pSalePriceDtlsInfoInq.CartNftSalePriceNo)
	dbPriceXpsSettpInfo = dbPriceXpsSettpInfo.Scan(&ret.PriceXpsDvList)
	if err := dbPriceXpsSettpInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceDtlsInfoInqReqInfo-->dbPriceXpsSettpInfo.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400011, err.Error())
		return false, bcnmafiamngcommon.ME002400011, bcnmafiamngcommon.ME002400011Msg, bmlmafiamngsale.SalePriceDtlsInfoInqReply{}
	}

	// null반환 방지 코드
	if ret.PriceXpsDvList == nil {
		ret.PriceXpsDvList = make([]bmlmafiamngsale.PriceXpsDv, 0)
	}

	return true, "", "", ret
}

// SalePriceInfoRegReqInfo : 판매 가격 정보 등록
// @Summary : 판매 가격 정보를 등록한다.
// @Description :
func SalePriceInfoRegReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSalePriceInfoReg *bmlmafiamngsale.SalePriceInfoReg) (bool, string, string) {

	// 이미 같은 결제화폐로 등록된 판매 가격이 있는지 확인
	var isExistsSalePrice bool
	dbIsExistsSalePriceInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart_nft_sale_price_info cnspi
			JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnspi.cart_nft_sale_reg_id
			WHERE cnsi.cart_nft_sale_no = ? AND cnspi.pmt_mny_cd = ? AND cnspi.pmt_metd_cd = ?
		)
	`, pSalePriceInfoReg.CartNftSaleNo, pSalePriceInfoReg.PmtMnyCd, pSalePriceInfoReg.PmtMetdCd)
	if err := dbIsExistsSalePriceInfo.Take(&isExistsSalePrice).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->dbIsExistsSalePriceInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
		return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
	}

	if isExistsSalePrice {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->isExistsSalePrice")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400013, isExistsSalePrice)
		return false, bcnmafiamngcommon.ME002400013, bcnmafiamngcommon.ME002400013Msg
	}

	var (
		cartNftSaleRegId string
		srtSeq           int64
	)
	dbSaleRegID := db.Select("cnsi.cart_nft_sale_reg_id, IFNULL(MAX(cnspi.srt_seq), 0) + 1")
	dbSaleRegID = dbSaleRegID.Table("cart_nft_sale_info cnsi")
	dbSaleRegID = dbSaleRegID.Joins("LEFT OUTER JOIN cart_nft_sale_price_info cnspi ON cnspi.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbSaleRegID = dbSaleRegID.Where("cart_nft_sale_no = ?", pSalePriceInfoReg.CartNftSaleNo)
	row := dbSaleRegID.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->dbSaleRegID.Row")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
		return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
	}

	if err := row.Scan(&cartNftSaleRegId, &srtSeq); err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->row.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
		return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
	}

	apclStrdt, err := time.Parse("2006-01-02 15:04", pSalePriceInfoReg.ApclStrdt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
		return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
	}

	apclEnddt, err := time.Parse("2006-01-02 15:04", pSalePriceInfoReg.ApclEnddt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
		return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	salePriceInfo := dbmlmafiasale.CartNftSalePriceInfo{
		CartNftSalePriceRegId: utility.MakeBizID("CP", 4),
		CartNftSalePriceNo:    utility.MakeBizNumber("CP", 18),
		CartNftSaleRegId:      cartNftSaleRegId,
		PmtMetdCd:             pSalePriceInfoReg.PmtMetdCd,
		PmtMnyCd:              pSalePriceInfoReg.PmtMnyCd,
		PriceApclStCd:         pSalePriceInfoReg.PriceApclStCd,
		ApclStrdt:             apclStrdt,
		ApclEnddt:             apclEnddt,
		SalePrice:             decimal.NewFromInt(pSalePriceInfoReg.SalePriceQnt),
		SrtSeq:                srtSeq,
		RpsSalePriceYn:        pSalePriceInfoReg.RpsSalePriceYn,
		Regdt:                 srvrTime,
		Regr:                  "",
		Moddt:                 sql.NullTime{},
		Modifr:                "",
	}

	// 결제수단이 신용카드일 때
	if strings.Compare(pSalePriceInfoReg.PmtMetdCd, "PM01000001") == 0 {
		salePriceInfo.SalePriceCalcCd = pSalePriceInfoReg.SalePriceCalcDvCd

		// 판매가격계산에 따른 분기
		switch pSalePriceInfoReg.SalePriceCalcDvCd {
		case "SA00800001":
			// '지정가격'일 때
			salePriceInfo.BascPmtMnyPrice = pSalePriceInfoReg.BascPmtMnyPrice
		case "SA00800002":
			// '시세가격'일 때
			salePriceInfo.BascPmtMnyCd = pSalePriceInfoReg.BascPmtMnyCd
		}
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 가격정보생성
	if err := tx.Create(&salePriceInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->tx.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
		return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
	}

	var priceXpsSettp []dbmlmafiasale.CartNftSalePriceXpsSettp
	for _, priceXpsDvReq := range pSalePriceInfoReg.PriceXpsDvList {
		priceXpsSettp = append(priceXpsSettp, dbmlmafiasale.CartNftSalePriceXpsSettp{
			CartNftSalePriceRegId: salePriceInfo.CartNftSalePriceRegId,
			PriceXpsDvCd:          priceXpsDvReq.PriceXpsDvCd,
			Regdt:                 srvrTime,
			Regr:                  "",
		})
	}

	// 가격노출설정정보 생성
	if priceXpsSettp != nil {
		if err := tx.Create(&priceXpsSettp).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->tx.Create")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
			return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
		return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
	}

	return true, "", ""
}

// SalePriceInfoChgReqInfo : 판매 가격 정보 수정
// @Summary : 판매 가격 정보를 수정한다.
// @Description :
func SalePriceInfoChgReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSalePriceInfoChg *bmlmafiamngsale.SalePriceInfoChg) (bool, string, string) {

	// 해당 결제화폐로 등록된 기존 판매 가격정보 쿼리
	var prevSalePriceInfo dbmlmafiasale.CartNftSalePriceInfo
	dbSalePriceInfo := db.Table("cart_nft_sale_price_info")
	dbSalePriceInfo = dbSalePriceInfo.Where("cart_nft_sale_price_no = ?", pSalePriceInfoChg.CartNftSalePriceNo)
	dbSalePriceInfo = dbSalePriceInfo.Take(&prevSalePriceInfo)
	if err := dbSalePriceInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->dbIsExistsSalePriceInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 변경 이력 생성
	salePriceChgHist := dbmlmafiasale.CartNftSalePriceChgHistInfo{
		ChgDay:                srvrTime,
		CartNftSalePriceRegId: prevSalePriceInfo.CartNftSalePriceRegId,
		CartNftSalePriceNo:    prevSalePriceInfo.CartNftSalePriceNo,
		CartNftSaleRegId:      prevSalePriceInfo.CartNftSaleRegId,
		PmtMetdCd:             prevSalePriceInfo.PmtMetdCd,
		PmtMnyCd:              prevSalePriceInfo.PmtMnyCd,
		PriceApclStCd:         prevSalePriceInfo.PriceApclStCd,
		ApclStrdt:             prevSalePriceInfo.ApclStrdt,
		ApclEnddt:             prevSalePriceInfo.ApclEnddt,
		SalePrice:             prevSalePriceInfo.SalePrice,
		SrtSeq:                prevSalePriceInfo.SrtSeq,
		RpsSalePriceYn:        prevSalePriceInfo.RpsSalePriceYn,
		SalePriceCalcCd:       prevSalePriceInfo.SalePriceCalcCd,
		BascPmtMnyCd:          prevSalePriceInfo.BascPmtMnyCd,
		BascPmtMnyPrice:       prevSalePriceInfo.BascPmtMnyPrice,
		AndidIapPriceId:       prevSalePriceInfo.AndidIapPriceId,
		IosIapPriceId:         prevSalePriceInfo.IosIapPriceId,
		Regdt:                 srvrTime,
		Regr:                  pAdmnInfo.AdmnNm,
		Moddt:                 sql.NullTime{},
		Modifr:                "",
	}

	// 변경이력생성
	if err := tx.Create(&salePriceChgHist).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->tx.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	apclStrdt, err := time.Parse("2006-01-02 15:04", pSalePriceInfoChg.ApclStrdt)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	apclEnddt, err := time.Parse("2006-01-02 15:04", pSalePriceInfoChg.ApclEnddt)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	salePriceInfo := dbmlmafiasale.CartNftSalePriceInfo{
		PmtMetdCd:      pSalePriceInfoChg.PmtMetdCd,
		PmtMnyCd:       pSalePriceInfoChg.PmtMnyCd,
		PriceApclStCd:  pSalePriceInfoChg.PriceApclStCd,
		ApclStrdt:      apclStrdt,
		ApclEnddt:      apclEnddt,
		SalePrice:      decimal.NewFromInt(pSalePriceInfoChg.SalePriceQnt),
		RpsSalePriceYn: pSalePriceInfoChg.RpsSalePriceYn,
		Moddt:          sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:         pAdmnInfo.AdmnNm,
	}

	// 결제수단이 신용카드일 때
	if strings.Compare(pSalePriceInfoChg.PmtMetdCd, "PM01000001") == 0 {
		salePriceInfo.SalePriceCalcCd = pSalePriceInfoChg.PmtMetdCd

		// 판매가격계산에 따른 분기
		switch pSalePriceInfoChg.SalePriceCalcDvCd {
		case "SA00800001":
			// '지정가격'일 때
			salePriceInfo.BascPmtMnyPrice = pSalePriceInfoChg.BascPmtMnyPrice
		case "SA00800002":
			// '시세가격'일 때
			salePriceInfo.BascPmtMnyCd = pSalePriceInfoChg.BascPmtMnyCd
		}
	}

	// 가격정보 업데이트
	dbSalePriceInfoUpdates := tx.Table("cart_nft_sale_price_info")
	dbSalePriceInfoUpdates = dbSalePriceInfoUpdates.Where("cart_nft_sale_price_no = ?", pSalePriceInfoChg.CartNftSalePriceNo)
	dbSalePriceInfoUpdates = dbSalePriceInfoUpdates.Updates(&salePriceInfo)
	if err := dbSalePriceInfoUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	var priceXpsSettp []dbmlmafiasale.CartNftSalePriceXpsSettp
	for _, priceXpsDvReq := range pSalePriceInfoChg.PriceXpsDvList {
		priceXpsSettp = append(priceXpsSettp, dbmlmafiasale.CartNftSalePriceXpsSettp{
			CartNftSalePriceRegId: prevSalePriceInfo.CartNftSalePriceRegId,
			PriceXpsDvCd:          priceXpsDvReq.PriceXpsDvCd,
			Regdt:                 srvrTime,
			Regr:                  "",
		})
	}

	// 기존 가격노출설정정보 모두 삭제
	dbPriceXpsSettpDelete := tx.Where("cart_nft_sale_price_reg_id = ?", prevSalePriceInfo.CartNftSalePriceRegId)
	dbPriceXpsSettpDelete = dbPriceXpsSettpDelete.Delete(&dbmlmafiasale.CartNftSalePriceXpsSettp{})
	if err := dbPriceXpsSettpDelete.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->dbPriceXpsSettpDelete.Delete")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	// 가격노출설정정보 생성
	if priceXpsSettp != nil {
		if err := tx.Create(&priceXpsSettp).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->tx.Create")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
			return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	return true, "", ""
}

// SalePriceInfoDelReqInfo : 판매 가격 정보 삭제
// @Summary : 판매 가격 정보를 삭제한다.
// @Description :
func SalePriceInfoDelReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSalePriceInfoDel *bmlmafiamngsale.SalePriceInfoDel) (bool, string, string) {

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 판매정보에 대한 판매가격정보들 상태 '삭제'로 변경
	salePriceInfo := dbmlmafiasale.CartNftSalePriceInfo{
		PriceApclStCd: "SA00500004",
		Moddt:         sql.NullTime{Time: srvrTime, Valid: true},
	}

	dbSalePriceInfoUpdates := tx.Where("cart_nft_sale_price_no = ?", pSalePriceInfoDel.CartNftSalePriceNo)
	dbSalePriceInfoUpdates = dbSalePriceInfoUpdates.Updates(&salePriceInfo)
	if err := dbSalePriceInfoUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoDelReqInfo-->dbSalePriceInfoUpdates.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400016, err.Error())
		return false, bcnmafiamngcommon.ME002400016, bcnmafiamngcommon.ME002400016Msg
	}

	// 판매가격등록ID들 쿼리
	var salePriceRegIds []string
	dbSalePriceRegId := db.Select("cart_nft_sale_price_reg_id")
	dbSalePriceRegId = dbSalePriceRegId.Table("cart_nft_sale_price_info")
	dbSalePriceRegId = dbSalePriceRegId.Where("cart_nft_sale_price_no = ?", pSalePriceInfoDel.CartNftSalePriceNo)
	dbSalePriceRegId = dbSalePriceRegId.Scan(&salePriceRegIds)
	if err := dbSalePriceRegId.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoDelReqInfo-->dbSalePriceRegId.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400016, err.Error())
		return false, bcnmafiamngcommon.ME002400016, bcnmafiamngcommon.ME002400016Msg
	}

	// 판매가격정보에 대한 할인정보 상태 '삭제'로 변경
	saleDcInfo := dbmlmafiasale.CartNftSaleDcInfo{
		DcStCd: "SA00700004",
		Moddt:  sql.NullTime{Time: srvrTime, Valid: true},
	}

	dbSaleDcInfoUpdates := tx.Where("cart_nft_sale_price_reg_id IN ?", salePriceRegIds)
	dbSaleDcInfoUpdates = dbSaleDcInfoUpdates.Updates(&saleDcInfo)
	if err := dbSaleDcInfoUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoDelReqInfo-->dbSaleDcInfoUpdates.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400016, err.Error())
		return false, bcnmafiamngcommon.ME002400016, bcnmafiamngcommon.ME002400016Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoDelReqInfo-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400016, err.Error())
		return false, bcnmafiamngcommon.ME002400016, bcnmafiamngcommon.ME002400016Msg
	}

	return true, "", ""
}

// SaleDcListInqReqInfo : 판매 할인 목록 조회 요청 정보
// @Summary : 판매 할인 목록을 조회한다.
// @Description :
func SaleDcListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleDcListInq *bmlmafiamngsale.SaleDcListInq) (bool, string, string, bmlmafiamngsale.SaleDcListInqReply) {
	var ret bmlmafiamngsale.SaleDcListInqReply

	dbSaleDcInfo := db.Select(`
		cnspi.cart_nft_sale_price_no,
		cnsdi.sale_dc_no,
		cnsdi.reg_seq,
		cnsdi.dc_nm,
		cnsdi.dc_typ_cd,
		cc1.com_cd_nm as dc_typ_nm,
		cnsdi.dc_st_cd,
		cc2.com_cd_nm as dc_st_nm,
		DATE_FORMAT(cnsdi.dc_strdt, '%Y-%m-%d %H:%i') as dc_strdt,
		DATE_FORMAT(cnsdi.dc_enddt, '%Y-%m-%d %H:%i') as dc_enddt,
		cnsdi.dc_mthd_cd,
		cc3.com_cd_nm as dc_mthd_nm,
		cnsdi.dc_amt,
		cnsdi.dcrt,
		DATE_FORMAT(cnsdi.regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(cnsdi.moddt, '%Y-%m-%d') as moddt
	`)
	dbSaleDcInfo = dbSaleDcInfo.Table("cart_nft_sale_dc_info cnsdi")
	dbSaleDcInfo = dbSaleDcInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA006' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsdi.dc_typ_cd")
	dbSaleDcInfo = dbSaleDcInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA007' AND use_yn = 'Y') cc2 ON cc2.com_cd = cnsdi.dc_st_cd")
	dbSaleDcInfo = dbSaleDcInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM007' AND use_yn = 'Y') cc3 ON cc3.com_cd = cnsdi.dc_mthd_cd")
	dbSaleDcInfo = dbSaleDcInfo.Joins("JOIN cart_nft_sale_price_info cnspi ON cnspi.cart_nft_sale_price_reg_id = cnsdi.cart_nft_sale_price_reg_id")
	dbSaleDcInfo = dbSaleDcInfo.Where("cnspi.cart_nft_sale_price_no = ?", pSaleDcListInq.CartNftSalePriceNo)
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbSaleDcInfo, pSaleDcListInq.PageNo, pSaleDcListInq.Pagerecnum, &ret.SaleDcList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400017, err.Error())
		return false, bcnmafiamngcommon.ME002400017, bcnmafiamngcommon.ME002400017Msg, bmlmafiamngsale.SaleDcListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.SaleDcList == nil {
		ret.SaleDcList = make([]bmlmafiamngsale.SaleDc, 0)
	}

	return true, "", "", ret
}

// SaleDcDtlsInfoInqReqInfo : 판매 할인 상세 정보 조회
// @Summary : 판매 관리 목록을 조회한다.
// @Description :
func SaleDcDtlsInfoInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleDcDtlsInfoInq *bmlmafiamngsale.SaleDcDtlsInfoInq) (bool, string, string, bmlmafiamngsale.SaleDcDtlsInfoInqReply) {
	var ret bmlmafiamngsale.SaleDcDtlsInfoInqReply

	dbSaleDcInfo := db.Select(`
		cnsdi.dc_nm,
		cnsdi.dc_typ_cd,
		cc1.com_cd_nm as dc_typ_nm,
		cnsdi.dc_st_cd,
		cc2.com_cd_nm as dc_st_nm,
		DATE_FORMAT(cnsdi.dc_strdt, '%Y-%m-%d %H:%i') as dc_strdt,
		DATE_FORMAT(cnsdi.dc_enddt, '%Y-%m-%d %H:%i') as dc_enddt,
		cnsdi.dc_mthd_cd,
		cc3.com_cd_nm as dc_mthd_nm,
		cnsdi.dc_amt,
		cnsdi.dcrt,
		DATE_FORMAT(cnsdi.regdt, '%Y-%m-%d %T') as regdt,
		DATE_FORMAT(cnsdi.moddt, '%Y-%m-%d %T') as moddt
	`)
	dbSaleDcInfo = dbSaleDcInfo.Table("cart_nft_sale_dc_info cnsdi")
	dbSaleDcInfo = dbSaleDcInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA006' AND use_yn = 'Y') cc1 ON cc1.com_cd = cnsdi.dc_typ_cd")
	dbSaleDcInfo = dbSaleDcInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SA007' AND use_yn = 'Y') cc2 ON cc2.com_cd = cnsdi.dc_st_cd")
	dbSaleDcInfo = dbSaleDcInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM007' AND use_yn = 'Y') cc3 ON cc3.com_cd = cnsdi.dc_mthd_cd")
	dbSaleDcInfo = dbSaleDcInfo.Joins("JOIN cart_nft_sale_price_info cnspi ON cnspi.cart_nft_sale_price_reg_id = cnsdi.cart_nft_sale_price_reg_id")
	dbSaleDcInfo = dbSaleDcInfo.Where("cnspi.cart_nft_sale_price_no = ? AND cnsdi.sale_dc_no = ?", pSaleDcDtlsInfoInq.CartNftSalePriceNo, pSaleDcDtlsInfoInq.SaleDcNo)
	dbSaleDcInfo = dbSaleDcInfo.Take(&ret)
	if err := dbSaleDcInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcDtlsInfoInqReqInfo-->dbSaleDcInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400018, err.Error())
		return false, bcnmafiamngcommon.ME002400018, bcnmafiamngcommon.ME002400018Msg, bmlmafiamngsale.SaleDcDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// SaleDcRegReqInfo : 판매 할인 등록
// @Summary : 판매 할인 정보를 등록한다.
// @Description :
func SaleDcRegReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleDcReg *bmlmafiamngsale.SaleDcReg) (bool, string, string) {

	// 판매 가격 정보, 판매 정보 테이블의 연관데이터가 있는지 확인
	var salePriceRegId string
	dbSalePriceInfo := db.Select("cnspi.cart_nft_sale_price_reg_id")
	dbSalePriceInfo = dbSalePriceInfo.Table("cart_nft_sale_price_info cnspi")
	dbSalePriceInfo = dbSalePriceInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnspi.cart_nft_sale_reg_id")
	dbSalePriceInfo = dbSalePriceInfo.Where("cnspi.cart_nft_sale_price_no = ?", pSaleDcReg.CartNftSalePriceNo)
	dbSalePriceInfo = dbSalePriceInfo.Take(&salePriceRegId)
	if err := dbSalePriceInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcRegReqInfo-->dbSalePriceInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400020, err.Error())
		return false, bcnmafiamngcommon.ME002400020, bcnmafiamngcommon.ME002400020Msg
	}

	dcStrdt, err := time.Parse("2006-01-02 15:04", pSaleDcReg.DcStrdt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcRegReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400020, err.Error())
		return false, bcnmafiamngcommon.ME002400020, bcnmafiamngcommon.ME002400020Msg
	}

	dcEnddt, err := time.Parse("2006-01-02 15:04", pSaleDcReg.DcEnddt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcRegReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400020, err.Error())
		return false, bcnmafiamngcommon.ME002400020, bcnmafiamngcommon.ME002400020Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	saleDcInfo := dbmlmafiasale.CartNftSaleDcInfo{
		CartNftSalePriceRegId: salePriceRegId,
		SaleDcNo:              utility.MakeBizNumber("SDN", 17),
		RegSeq:                0,
		DcTypCd:               pSaleDcReg.DcTypCd,
		DcNm:                  pSaleDcReg.DcNm,
		DcStCd:                pSaleDcReg.DcStCd,
		DcStrdt:               dcStrdt,
		DcEnddt:               dcEnddt,
		DcMthdCd:              pSaleDcReg.DcMthdCd,
		DcAmt:                 decimal.NewFromInt(pSaleDcReg.DcAmt),
		DcRt:                  decimal.NewFromInt(pSaleDcReg.DcRt),
		Regdt:                 srvrTime,
		Regr:                  "",
		Moddt:                 sql.NullTime{},
		Modifr:                "",
	}

	if err := tx.Create(&saleDcInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcRegReqInfo-->tx.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400020, err.Error())
		return false, bcnmafiamngcommon.ME002400020, bcnmafiamngcommon.ME002400020Msg
	}

	// reg_seq 업데이트
	saleDcUpdates := tx.Table("cart_nft_sale_dc_info")
	saleDcUpdates = saleDcUpdates.Where("sale_dc_no = ?", saleDcInfo.SaleDcNo)
	saleDcUpdates = saleDcUpdates.Updates(map[string]interface{}{
		"reg_seq": gorm.Expr("(SELECT fn_get_cart_nft_sale_dc_info_calc_seq())"),
	})
	if err := saleDcUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcRegReqInfo-->saleDcUpdates.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400020, err.Error())
		return false, bcnmafiamngcommon.ME002400020, bcnmafiamngcommon.ME002400020Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcRegReqInfo-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400020, err.Error())
		return false, bcnmafiamngcommon.ME002400020, bcnmafiamngcommon.ME002400020Msg
	}

	return true, "", ""
}

// SaleDcChgReqInfo : 판매 할인 수정
// @Summary : 판매 할인 정보를 수정한다.
// @Description :
func SaleDcChgReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleDcChg *bmlmafiamngsale.SaleDcChg) (bool, string, string) {

	// 판매 가격 정보, 판매 정보 테이블의 연관데이터가 있는지 확인
	var isExistsDcInfo bool
	dbIsExistsDcInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart_nft_sale_dc_info cnsdi
			JOIN cart_nft_sale_price_info cnspi ON cnspi.cart_nft_sale_price_reg_id = cnsdi.cart_nft_sale_price_reg_id
			JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnspi.cart_nft_sale_reg_id
			WHERE cnspi.cart_nft_sale_price_no = ? AND cnsdi.sale_dc_no = ? AND cnsdi.reg_seq = ?
		)
	`, pSaleDcChg.CartNftSalePriceNo, pSaleDcChg.SaleDcNo, pSaleDcChg.RegSeq)
	dbIsExistsDcInfo = dbIsExistsDcInfo.Take(&isExistsDcInfo)
	if err := dbIsExistsDcInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcChgReqInfo-->dbIsExistsDcInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400021, err.Error())
		return false, bcnmafiamngcommon.ME002400021, bcnmafiamngcommon.ME002400021Msg
	}

	// 판매 가격 정보 혹은 판매 정보가 없을 때
	if !isExistsDcInfo {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcChgReqInfo-->dbIsExistsDcInfo.Take result")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400022, isExistsDcInfo)
		return false, bcnmafiamngcommon.ME002400022, bcnmafiamngcommon.ME002400022Msg
	}

	dcStrdt, err := time.Parse("2006-01-02 15:04", pSaleDcChg.DcStrdt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcChgReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400021, err.Error())
		return false, bcnmafiamngcommon.ME002400021, bcnmafiamngcommon.ME002400021Msg
	}

	dcEnddt, err := time.Parse("2006-01-02 15:04", pSaleDcChg.DcEnddt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcChgReqInfo-->time.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400021, err.Error())
		return false, bcnmafiamngcommon.ME002400021, bcnmafiamngcommon.ME002400021Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	saleDcInfo := dbmlmafiasale.CartNftSaleDcInfo{
		DcTypCd:  pSaleDcChg.DcTypCd,
		DcNm:     pSaleDcChg.DcNm,
		DcStCd:   pSaleDcChg.DcStCd,
		DcStrdt:  dcStrdt,
		DcEnddt:  dcEnddt,
		DcMthdCd: pSaleDcChg.DcMthdCd,
		DcAmt:    decimal.NewFromInt(pSaleDcChg.DcAmt),
		DcRt:     decimal.NewFromInt(pSaleDcChg.DcRt),
		Moddt:    sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:   "",
	}

	// 판매 할인 정보 업데이트
	saleDcUpdates := db.Table("cart_nft_sale_dc_info")
	saleDcUpdates = saleDcUpdates.Where("sale_dc_no = ? AND reg_seq = ?", pSaleDcChg.SaleDcNo, pSaleDcChg.RegSeq)
	saleDcUpdates = saleDcUpdates.Updates(&saleDcInfo)
	if err := saleDcUpdates.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcChgReqInfo-->saleDcUpdates.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400021, err.Error())
		return false, bcnmafiamngcommon.ME002400021, bcnmafiamngcommon.ME002400021Msg
	}

	return true, "", ""
}

// SaleDcDelReqInfo : 판매 할인 삭제
// @Summary : 판매 할인 정보를 삭제한다.
// @Description :
func SaleDcDelReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleDcDel *bmlmafiamngsale.SaleDcDel) (bool, string, string) {

	srvrTime, _ := utility.GetSrvrTime(db)

	saleDcInfo := dbmlmafiasale.CartNftSaleDcInfo{
		DcStCd: "SA00700004",
		Moddt:  sql.NullTime{Time: srvrTime, Valid: true},
	}

	// 판매 할인 정보 업데이트
	saleDcUpdates := db.Table("cart_nft_sale_dc_info")
	saleDcUpdates = saleDcUpdates.Where("sale_dc_no = ? AND reg_seq = ?", pSaleDcDel.SaleDcNo, pSaleDcDel.RegSeq)
	saleDcUpdates = saleDcUpdates.Updates(&saleDcInfo)
	if err := saleDcUpdates.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcDelReqInfo-->saleDcUpdates.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400021, err.Error())
		return false, bcnmafiamngcommon.ME002400021, bcnmafiamngcommon.ME002400021Msg
	}

	return true, "", ""
}

// SaleNftListInqReqInfo : 판매 NFT 목록 조회 요청 정보
// @Summary : 판매 NFT 목록을 조회한다.
// @Description :
func SaleNftListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleNftListInq *bmlmafiamngsale.SaleNftListInq) (bool, string, string, bmlmafiamngsale.SaleNftListInqReply) {
	var ret bmlmafiamngsale.SaleNftListInqReply

	dbSaleNftSettpInfo := db.Select(`
		cart_nft_no,
		cart_nft_nm,
		cart_nft_st_cd,
		cc1.com_cd_nm as cart_nft_st_nm
	`)
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Table("cart_nft cn")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart_nft_ctgr cnc ON cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart c ON c.cart_reg_id = cn.cart_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_reg_id = c.cart_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'NF003' AND use_yn = 'Y') cc1 ON cc1.com_cd = cn.cart_nft_st_cd")

	// 카르텔 NFT 명
	if strings.Compare(pSaleNftListInq.CartNftNm, "") != 0 {
		dbSaleNftSettpInfo = dbSaleNftSettpInfo.Where("cn.cart_nft_nm LIKE ?", "%"+pSaleNftListInq.CartNftNm+"%")
	}

	// NFT 종류 번호
	if strings.Compare(pSaleNftListInq.NftKindNo, "") != 0 {
		dbSaleNftSettpInfo = dbSaleNftSettpInfo.Where("cnk.nft_kind_no = ?", pSaleNftListInq.NftKindNo)
	}

	// NFT 카테고리 번호
	if strings.Compare(pSaleNftListInq.NftCtgrNo, "") != 0 {
		dbSaleNftSettpInfo = dbSaleNftSettpInfo.Where("cncm.cart_nft_ctgr_reg_id = (SELECT cart_nft_ctgr_reg_id FROM cart_nft_ctgr WHERE nft_ctgr_no = ?)", pSaleNftListInq.NftCtgrNo)
	}

	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Where("cnsi.cart_nft_sale_no = ?", pSaleNftListInq.CartNftSaleNo)
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Where("(SELECT NOT EXISTS(SELECT 1 FROM cart_nft_sale_nft_settp cnsns WHERE cnsns.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id AND cnsns.cart_nft_reg_id = cn.cart_nft_reg_id))")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbSaleNftSettpInfo, pSaleNftListInq.PageNo, pSaleNftListInq.Pagerecnum, &ret.CartNftList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleNftListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400024, err.Error())
		return false, bcnmafiamngcommon.ME002400024, bcnmafiamngcommon.ME002400024Msg, bmlmafiamngsale.SaleNftListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.CartNftList == nil {
		ret.CartNftList = make([]bmlmafiamngsale.CartNft, 0)
	}

	return true, "", "", ret
}

// SaleNftRegReqInfo : 판매 NFT 등록
// @Summary : 판매 NFT 정보를 등록한다.
// @Description :
func SaleNftRegReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleNftReg *bmlmafiamngsale.SaleNftReg) (bool, string, string) {

	var cartNftNoList []string
	for _, cartNftNo := range pSaleNftReg.CartNftRegList {
		cartNftNoList = append(cartNftNoList, cartNftNo.CartNftNo)
	}

	var saleNftSettpInfo []dbmlmafiasale.CartNftSaleNftSettp
	dbCartNftInfo := db.Select(`
		cn.cart_nft_reg_id,
		cnsi.cart_nft_sale_reg_id,
		NOW() as regdt
	`)
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft cn")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart c ON c.cart_reg_id = cn.cart_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_reg_id = c.cart_reg_id")
	dbCartNftInfo = dbCartNftInfo.Where("cnsi.cart_nft_sale_no = ? AND cn.cart_nft_no IN ?", pSaleNftReg.CartNftSaleNo, cartNftNoList)
	dbCartNftInfo = dbCartNftInfo.Scan(&saleNftSettpInfo)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleNftRegReqInfo-->dbCartNftInfo.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400025, err.Error())
		return false, bcnmafiamngcommon.ME002400025, bcnmafiamngcommon.ME002400025Msg
	}

	if err := db.Create(&saleNftSettpInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleNftRegReqInfo-->db.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400025, err.Error())
		return false, bcnmafiamngcommon.ME002400025, bcnmafiamngcommon.ME002400025Msg
	}

	return true, "", ""
}

// SaleRegNftListInqReqInfo : 판매 NFT 목록 조회 요청 정보
// @Summary : 판매 NFT 목록을 조회한다.
// @Description :
func SaleRegNftListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleRegNftListInq *bmlmafiamngsale.SaleRegNftListInq) (bool, string, string, bmlmafiamngsale.SaleRegNftListInqReply) {
	var ret bmlmafiamngsale.SaleRegNftListInqReply

	dbSaleNftSettpInfo := db.Select(`
		cart_nft_no,
		cart_nft_nm,
		cart_nft_st_cd,
		cc1.com_cd_nm as cart_nft_st_nm
	`)
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Table("cart_nft_sale_nft_settp cnsns")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnsns.cart_nft_sale_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart_nft cn ON cn.cart_nft_reg_id = cnsns.cart_nft_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart_nft_ctgr cnc ON cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN cart c ON c.cart_reg_id = cnsi.cart_reg_id")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'NF003' AND use_yn = 'Y') cc1 ON cc1.com_cd = cn.cart_nft_st_cd")
	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Where("cnsi.cart_nft_sale_no = ?", pSaleRegNftListInq.CartNftSaleNo)
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbSaleNftSettpInfo, pSaleRegNftListInq.PageNo, pSaleRegNftListInq.Pagerecnum, &ret.CartNftList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleNftListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400026, err.Error())
		return false, bcnmafiamngcommon.ME002400026, bcnmafiamngcommon.ME002400026Msg, bmlmafiamngsale.SaleRegNftListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.CartNftList == nil {
		ret.CartNftList = make([]bmlmafiamngsale.CartNftList, 0)
	}

	return true, "", "", ret
}

// SaleRegNftDelReqInfo : 판매 등록 NFT 삭제
// @Summary : 판매 등록 NFT를 삭제한다.
// @Description :
func SaleRegNftDelReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleRegNftDel *bmlmafiamngsale.SaleRegNftDel) (bool, string, string) {

	var cartNftNoList []string
	for _, cartNftNo := range pSaleRegNftDel.CartNftDelList {
		cartNftNoList = append(cartNftNoList, cartNftNo.CartNftNo)
	}

	var saleNftSettpInfo []dbmlmafiasale.CartNftSaleNftSettp
	dbCartNftInfo := db.Select(`
		cn.cart_nft_reg_id,
		cnsi.cart_nft_sale_reg_id
	`)
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft cn")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart c ON c.cart_reg_id = cn.cart_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_reg_id = c.cart_reg_id")
	dbCartNftInfo = dbCartNftInfo.Where("cnsi.cart_nft_sale_no = ? AND cn.cart_nft_no IN ?", pSaleRegNftDel.CartNftSaleNo, cartNftNoList)
	dbCartNftInfo = dbCartNftInfo.Scan(&saleNftSettpInfo)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRegNftDelReqInfo-->dbCartNftInfo.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400027, err.Error())
		return false, bcnmafiamngcommon.ME002400027, bcnmafiamngcommon.ME002400027Msg
	}

	if err := db.Delete(&saleNftSettpInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRegNftDelReqInfo-->db.Delete")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400027, err.Error())
		return false, bcnmafiamngcommon.ME002400027, bcnmafiamngcommon.ME002400027Msg
	}

	return true, "", ""
}

// SaleNftSrchTrcnListInqReqInfo : 판매 NFT 검색 조건 목록 조회 요청 정보
// @Summary : 판매 NFT 검색 조건 목록을 조회한다.
// @Description :
func SaleNftSrchTrcnListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleNftSrchTrcnListInq *bmlmafiamngsale.SaleNftSrchTrcnListInq) (bool, string, string, bmlmafiamngsale.SaleNftSrchTrcnListInqReply) {
	var ret bmlmafiamngsale.SaleNftSrchTrcnListInqReply

	dbNftKindInfo := db.Select("cnk.nft_kind_no, cnk.nft_kind_nm")
	dbNftKindInfo = dbNftKindInfo.Table("cart_nft_sale_info cnsi")
	dbNftKindInfo = dbNftKindInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_reg_id = cnsi.cart_reg_id")
	dbNftKindInfo = dbNftKindInfo.Joins("JOIN cart c ON c.cart_reg_id = cnsi.cart_reg_id")
	dbNftKindInfo = dbNftKindInfo.Where("cnsi.cart_nft_sale_no = ?", pSaleNftSrchTrcnListInq.CartNftSaleNo)
	dbNftKindInfo = dbNftKindInfo.Scan(&ret.CartNftKindList)
	if err := dbNftKindInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleNftSrchTrcnListInqReqInfo-->dbNftKindInfo.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400028, err.Error())
		return false, bcnmafiamngcommon.ME002400028, bcnmafiamngcommon.ME002400028Msg, bmlmafiamngsale.SaleNftSrchTrcnListInqReply{}
	}

	// null반환 방지 코드
	if ret.CartNftKindList == nil {
		ret.CartNftKindList = make([]bmlmafiamngsale.CartNftKind, 0)
	}

	dbNftCtgrInfo := db.Select("cnc.nft_ctgr_no, cnc.nft_ctgr_nm")
	dbNftCtgrInfo = dbNftCtgrInfo.Table("cart_nft_sale_info cnsi")
	dbNftCtgrInfo = dbNftCtgrInfo.Joins("JOIN cart_nft_ctgr cnc ON cnc.cart_reg_id = cnsi.cart_reg_id")
	dbNftCtgrInfo = dbNftCtgrInfo.Joins("JOIN cart c ON c.cart_reg_id = cnsi.cart_reg_id")
	dbNftCtgrInfo = dbNftCtgrInfo.Where("cnsi.cart_nft_sale_no = ?", pSaleNftSrchTrcnListInq.CartNftSaleNo)
	dbNftCtgrInfo = dbNftCtgrInfo.Scan(&ret.CartNftCtgrList)
	if err := dbNftCtgrInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleNftSrchTrcnListInqReqInfo-->dbNftCtgrInfo.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400028, err.Error())
		return false, bcnmafiamngcommon.ME002400028, bcnmafiamngcommon.ME002400028Msg, bmlmafiamngsale.SaleNftSrchTrcnListInqReply{}
	}

	// null반환 방지 코드
	if ret.CartNftCtgrList == nil {
		ret.CartNftCtgrList = make([]bmlmafiamngsale.CartNftCtgr, 0)
	}

	return true, "", "", ret
}
