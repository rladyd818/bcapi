package bizmafiamngservice

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngpint "bcapi/com/bizconst/mafiamng/mngpint"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngsale "bcapi/com/bizmodels/mafiamng/mngsale"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiasale "bcapi/database/dbmodels/mafia/sale"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"database/sql"
	"fmt"
	"image"
	"net/url"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/disintegration/imaging"

	"github.com/pkg/errors"
	"gorm.io/gorm/clause"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type UrlElement struct {
	FullUrl       string
	BucketName    string   // 버킷명
	Region        string   // 리전
	DomainUri     string   // https://버킷+리전+domain
	DomainUriNDir string   // https://버킷+리전+domain/path
	Dir           string   // = fullurl - uri - filenameext
	PathNFile     string   // = fullurl - uri
	Paths         []string // split path "/"
	FileName      string   // 파일명
	Ext           string   // 확장자
	FilenameExt   string   // 파일명 + 확장자
}

// GetSplitFileUrl url 을 분해
// 파일 url 형식에 맞지 않으면 잘못된 데이터를 반환할 수 있음에 유의. 예를 들어 마지막 파일명이 없다거나, 확장자가 없는 경우 등
// 예시)
// Full URL: https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700015/CA01000001/M2624894316526298664/LnfgDsc2WD/RUZITmNKUVVjQUlfYWNYLmpwZw==.jpg
// Bucket Name: mafia-d-file
// Region: ap-northeast-2
// Domain URI: https://mafia-d-file.s3.ap-northeast-2.amazonaws.com
// Domain URI with Path: https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700015/CA01000001/M2624894316526298664/LnfgDsc2WD
// Directory: /CM00700015/CA01000001/M2624894316526298664/LnfgDsc2WD
// Path without File: /CM00700015/CA01000001/M2624894316526298664/LnfgDsc2WD/RUZITmNKUVVjQUlfYWNYLmpwZw==.jpg
// Paths: [CM00700015 CA01000001 M2624894316526298664 LnfgDsc2WD]
// File Name: RUZITmNKUVVjQUlfYWNYLmpwZw==
// Extension: .jpg
// File Name with Extension: RUZITmNKUVVjQUlfYWNYLmpwZw==.jpg
func GetSplitFileUrl(fullUrl string) (re UrlElement) {

	re.FullUrl = fullUrl

	// 주어진 URL을 파싱합니다.
	u, err := url.Parse(fullUrl)
	if err != nil {
		return
	}

	// DomainUri 생성
	re.DomainUri = u.Scheme + "://" + u.Host
	// Path 생성
	re.PathNFile = u.Path

	// URL 경로를 "/"로 분할하여 Paths에 저장합니다.
	pathParts := strings.Split(u.Path, "/")
	re.Paths = pathParts[1:]

	// 파일명과 확장자 추출
	fileName := path.Base(re.PathNFile)
	re.FilenameExt = fileName

	// Dir 생성 (fullurl - uri - filenameext)
	dir := strings.TrimSuffix(re.PathNFile, fileName)
	re.Dir = strings.TrimSuffix(dir, "/")

	re.DomainUriNDir = re.DomainUri + re.Dir

	fileNameParts := strings.Split(fileName, ".")
	if len(fileNameParts) > 1 {
		fileNameParts = fileNameParts[:len(fileNameParts)-1]
	}
	re.FileName = strings.Join(fileNameParts, ".")
	re.Ext = filepath.Ext(fullUrl)

	// 호스트에서 버킷명과 리전 추출
	hostParts := strings.Split(u.Host, ".")
	if len(hostParts) > 3 {
		re.BucketName = hostParts[0]
		re.Region = hostParts[2]
	}

	return re
}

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
	dbCartNftSaleInfo = dbCartNftSaleInfo.Where("cnsi.sale_strdt BETWEEN ? AND ? OR cnsi.sale_enddt BETWEEN ? AND ?", pSaleMgntListInq.SaleStrdt, pSaleMgntListInq.SaleEnddt, pSaleMgntListInq.SaleStrdt, pSaleMgntListInq.SaleEnddt)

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
	dbCartNftSaleInfo = dbCartNftSaleInfo.Order("cnsi.regdt DESC")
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

	loc, err := time.LoadLocation(bcnmafiacart.TmLocation)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->time.LoadLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400003, err.Error())
		return false, bcnmafiamngcommon.ME002400003, bcnmafiamngcommon.ME002400003Msg
	}

	saleStrdt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSaleInfoReg.SaleStrdt, loc)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->time.ParseInLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400003, err.Error())
		return false, bcnmafiamngcommon.ME002400003, bcnmafiamngcommon.ME002400003Msg
	}

	saleEnddt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSaleInfoReg.SaleEnddt, loc)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->time.ParseInLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400003, err.Error())
		return false, bcnmafiamngcommon.ME002400003, bcnmafiamngcommon.ME002400003Msg
	}

	saleInfo := dbmlmafiasale.CartNftSaleInfo{
		CartNftSaleRegId: utility.MakeBizID("NS", 4),
		CartRegId:        cartRegId,
		CartNftSaleNo:    utility.MakeBizNumber("NS", 18),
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
		NotcTrmsStCd:     "AL00400001",
		// SrtSeq: ,
		Regdt:  srvrTime,
		Regr:   pAdmnInfo.AdmnNm,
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

	loc, err := time.LoadLocation(bcnmafiacart.TmLocation)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->time.LoadLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400004, err.Error())
		return false, bcnmafiamngcommon.ME002400004, bcnmafiamngcommon.ME002400004Msg
	}

	saleStrdt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSaleInfoChg.SaleStrdt, loc)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->time.ParseInLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400004, err.Error())
		return false, bcnmafiamngcommon.ME002400004, bcnmafiamngcommon.ME002400004Msg
	}

	saleEnddt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSaleInfoChg.SaleEnddt, loc)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleInfoRegReqInfo-->time.ParseInLocation")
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
		NotcTrmsStCd:  "AL00400001",
		Moddt:         sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:        pAdmnInfo.AdmnNm,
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
		Modifr:   pAdmnInfo.AdmnNm,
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
		Modifr:        pAdmnInfo.AdmnNm,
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
		Modifr: pAdmnInfo.AdmnNm,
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
	var (
		ret bmlmafiamngsale.SaleImgListInqReply
	)

	// 판매이미지 등록 위치, 해상도코드 조회
	d1 := db.Select(`
			cc1.com_cd AS cart_nft_xps_psn_cd,
			cnsimg.img_resol_cd AS img_resol_cd,
			cnsimg.file_logic_path AS img_file_path
				`).
		Table("(SELECT com_cd FROM com_cd_info WHERE com_cd_grp_id = 'SA003' AND use_yn = 'Y') cc1").
		Joins("LEFT OUTER JOIN (SELECT cart_nft_xps_psn_cd, img_resol_cd, file_logic_path FROM cart_nft_sale_img WHERE cart_nft_sale_reg_id = (SELECT cnsi.cart_nft_sale_reg_id FROM cart_nft_sale_info cnsi WHERE cnsi.cart_nft_sale_no = ?) AND img_resol_cd = ?) cnsimg ON cnsimg.cart_nft_xps_psn_cd = cc1.com_cd", pSaleImgListInq.CartNftSaleNo, bcnmafiacart.ImgSize1)
	err := d1.Find(&ret.CartNftSaleImgList).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartVotOptoListInq-->OptoOrgImg-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400006, err.Error())
		return false, bcnmafiamngcommon.ME002400006, bcnmafiamngcommon.ME002400006Msg, ret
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

	srvrTime, _ := utility.GetSrvrTime(db)

	var fileDvCd string
	switch pSaleImgSave.CartNftXpsPsnCd {
	case "SA00300001", "SA00300002":
		fileDvCd = "CM00700024"
	case "SA00300003", "SA00300004":
		fileDvCd = "CM00700025"
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if strings.Compare(pSaleImgSave.ImgFilePath, "") != 0 {

		var cartNftSaleImgs []dbmlmafiasale.CartNftSaleImg

		UrlElement := GetSplitFileUrl(pSaleImgSave.ImgFilePath)

		img, _, err := utility.S3GetImgFile(pSaleImgSave.ImgFilePath, bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
		if err != nil {
			fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
			return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
		}

		// 기존 판매이미지 정보 삭제
		dbSaleImgDelete := db.Where("cart_nft_xps_psn_cd = ? AND cart_nft_sale_reg_id = (SELECT cnsi.cart_nft_sale_reg_id FROM cart_nft_sale_info cnsi WHERE cnsi.cart_nft_sale_no = ?)", pSaleImgSave.CartNftXpsPsnCd, pSaleImgSave.CartNftSaleNo).Delete(&dbmlmafiasale.CartNftSaleImg{})
		if err := dbSaleImgDelete.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo-->dbSaleImgDelete.Delete")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007, err.Error())
			return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
		}

		type SliceInfo struct {
			sliceImg image.Image
			imgSize  string
			imgSeq   int
		}

		type ResizeList struct {
			width    int
			height   int
			sizePath string
		}

		// 모바일 웹, 앱 상단 이미지
		mbleResizList1 := [2]ResizeList{
			{0, 0, bcnmafiacart.ImgSize1},     // 원본
			{335, 0, bcnmafiacart.ImgSize335}, // 모바일(목록)
		}

		// 모바일 웹, 앱 하단 이미지
		mbleResizList2 := [2]ResizeList{
			{0, 0, bcnmafiacart.ImgSize1},        // 원본
			{335, 1000, bcnmafiacart.ImgSize335}, // 모바일(목록)
		}

		// 웹 상단 이미지
		webResizList1 := [2]ResizeList{
			{0, 0, bcnmafiacart.ImgSize1},     // 원본
			{270, 0, bcnmafiacart.ImgSize270}, // pc
		}

		// 웹 하단 이미지
		webResizList2 := [2]ResizeList{
			{0, 0, bcnmafiacart.ImgSize1},        // 원본
			{552, 1000, bcnmafiacart.ImgSize552}, // pc
		}

		resizeMap := map[string][2]ResizeList{
			"SA00300001": mbleResizList1,
			"SA00300002": mbleResizList2,
			"SA00300003": webResizList1,
			"SA00300004": webResizList2,
		}

		// pSaleImgSave.CartNftXpsPsnCd에 해당하는 리사이징 정보 가져오기
		resizeList, ok := resizeMap[pSaleImgSave.CartNftXpsPsnCd]
		if !ok {
			return false, bcnmafiamngcommon.ME002400007, ""
		}

		// 각 리사이징 정보에 따라 이미지 처리
		for _, resizeInfo := range resizeList {
			// UrlElement := GetSplitFileUrl(pRequest.VotImgUrl)

			var (
				resizSaleImg image.Image

				sliceImgs []image.Image

				sliceInfoList []SliceInfo
			)

			originSaleImg := img

			// 규격이 있을때만 리사이징
			if resizeInfo.width > 0 {
				resizSaleImg = imaging.Resize(originSaleImg, resizeInfo.width, 0, imaging.Lanczos)

				// 리사이징 후 해당 이미지의 높이가 규격보다 높고 0보다 클경우 슬라이스
				if (resizSaleImg.Bounds().Max.Y > resizeInfo.height) && (resizeInfo.height > 0) {
					sliceImgs = utility.SliceImg(resizSaleImg, resizeInfo.height)

					// 슬라이스된 배열 돌면서 슬라이스 정보 구성
					for i, slice := range sliceImgs {
						sliceInfo := SliceInfo{
							sliceImg: slice,
							imgSize:  resizeInfo.sizePath,
							imgSeq:   i + 1,
						}
						sliceInfoList = append(sliceInfoList, sliceInfo)
					}
					// 리사이징은 했는데 해당 이미지의 높이가 규격보다 적을 경우 시퀀스 1로 그냥 저장
				} else {
					sliceInfo := SliceInfo{
						sliceImg: resizSaleImg,
						imgSize:  resizeInfo.sizePath,
						imgSeq:   1,
					}
					sliceInfoList = append(sliceInfoList, sliceInfo)
				}

				for _, sliceInfo := range sliceInfoList {

					pTgtUrl := path.Join(fileDvCd, pSaleImgSave.CartNftSaleNo, pSaleImgSave.CartNftXpsPsnCd, UrlElement.FileName+"_"+strconv.Itoa(sliceInfo.imgSeq)+UrlElement.Ext)
					err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, sliceInfo.sliceImg)
					if err != nil {
						tx.Rollback()
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo->S3SaveImg->SaleThumnImg")
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007)
						return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
					}

					pTgtFullUrl := UrlElement.DomainUri + "/" + pTgtUrl

					saleThumnImgSliceSave := dbmlmafiasale.CartNftSaleImg{
						CartNftSaleRegId: cartNftSaleInfo.CartNftSaleRegId,
						CartNftXpsPsnCd:  pSaleImgSave.CartNftXpsPsnCd,
						ImgResolCd:       resizeInfo.sizePath,
						RegSeq:           int64(sliceInfo.imgSeq),
						FilePhycPath:     "",
						FileLogicPath:    pTgtFullUrl,
						Regdt:            srvrTime,
						Regr:             pAdmnInfo.AdmnRegId,
					}
					cartNftSaleImgs = append(cartNftSaleImgs, saleThumnImgSliceSave)
				}
				// 원본의 경우
			} else {

				pTgtUrl := path.Join(fileDvCd, pSaleImgSave.CartNftSaleNo, pSaleImgSave.CartNftXpsPsnCd, UrlElement.FilenameExt)
				err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, originSaleImg)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo->S3SaveImg->SaleOrgImg")
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007)
					return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
				}

				// 대상 url 요소
				pTgtFullUrl := UrlElement.DomainUri + "/" + pTgtUrl

				saleThumnImgSave := dbmlmafiasale.CartNftSaleImg{
					CartNftSaleRegId: cartNftSaleInfo.CartNftSaleRegId,
					CartNftXpsPsnCd:  pSaleImgSave.CartNftXpsPsnCd,
					ImgResolCd:       resizeInfo.sizePath,
					RegSeq:           1,
					FilePhycPath:     "",
					FileLogicPath:    pTgtFullUrl,
					Regdt:            srvrTime,
					Regr:             pAdmnInfo.AdmnRegId,
				}
				cartNftSaleImgs = append(cartNftSaleImgs, saleThumnImgSave)
			}
		}

		if err := tx.Create(&cartNftSaleImgs).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgSaveReqInfo->cartVotImgs->Create", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400007, err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME002400007, bcnmafiamngcommon.ME002400007Msg
		}
	}

	// 판매 이미지의 임시파일 삭제
	rslt, _, _ := utility.DeleteObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaleImgSave.ImgFilePath)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg->VotTempImgFile->AwsS3DeleteFile", rslt)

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

	dbSaleImgDelete := db.Where("cart_nft_xps_psn_cd = ? AND cart_nft_sale_reg_id = (SELECT cnsi.cart_nft_sale_reg_id FROM cart_nft_sale_info cnsi WHERE cnsi.cart_nft_sale_no = ?)", pSaleImgDel.CartNftXpsPsnCd, pSaleImgDel.CartNftSaleNo).Delete(&dbmlmafiasale.CartNftSaleImg{})
	if err := dbSaleImgDelete.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleImgDelReqInfo-->dbSaleImgDelete.Delete")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400008, err.Error())
		return false, bcnmafiamngcommon.ME002400008, bcnmafiamngcommon.ME002400008Msg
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
	dbSalePriceInfo = dbSalePriceInfo.Order("srt_seq")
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

// SalePriceSrtSeqChgReqInfo : 판매 가격 정렬 순서 변경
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
		tx.Rollback()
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
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceSrtSeqChgReqInfo-->dbSalePriceUpdates.Exec")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400010, err.Error())
		return false, bcnmafiamngcommon.ME002400010, bcnmafiamngcommon.ME002400010Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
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
			WHERE cnsi.cart_nft_sale_no = ? AND cnspi.pmt_mny_cd = ? AND cnspi.pmt_metd_cd = ? AND cnspi.price_apcl_st_cd != 'SA00500004'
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

	loc, err := time.LoadLocation(bcnmafiacart.TmLocation)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->time.LoadLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
		return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
	}

	apclStrdt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSalePriceInfoReg.ApclStrdt, loc)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->time.ParseInLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400012, err.Error())
		return false, bcnmafiamngcommon.ME002400012, bcnmafiamngcommon.ME002400012Msg
	}

	apclEnddt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSalePriceInfoReg.ApclEnddt, loc)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->time.ParseInLocation")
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
		SrtSeq:                srtSeq,
		RpsSalePriceYn:        pSalePriceInfoReg.RpsSalePriceYn,
		Regdt:                 srvrTime,
		Regr:                  pAdmnInfo.AdmnNm,
		Moddt:                 sql.NullTime{},
		Modifr:                "",
	}

	// 결제수단이 가상화폐일 때
	if strings.Compare(pSalePriceInfoReg.PmtMetdCd, "PM01000001") == 0 {
		salePriceInfo.SalePriceCalcCd = pSalePriceInfoReg.SalePriceCalcDvCd

		// 판매가격계산에 따른 분기
		switch pSalePriceInfoReg.SalePriceCalcDvCd {
		case "SA00800001":
			// '지정가격'일 때
			salePriceInfo.SalePrice = decimal.NewFromInt(pSalePriceInfoReg.SalePriceQnt)
		case "SA00800002":
			// '시세가격'일 때
			if strings.Compare(pSalePriceInfoReg.BascPmtMnyCd, "") == 0 || pSalePriceInfoReg.BascPmtMnyPrice == 0 {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->required info missing")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400029, err.Error())
				return false, bcnmafiamngcommon.ME002400029, bcnmafiamngcommon.ME002400029Msg
			}

			salePriceInfo.BascPmtMnyCd = pSalePriceInfoReg.BascPmtMnyCd
			salePriceInfo.BascPmtMnyPrice = pSalePriceInfoReg.BascPmtMnyPrice
			salePriceInfo.SalePrice = decimal.Zero
		}
	} else if strings.Compare(pSalePriceInfoReg.PmtMetdCd, "PM01000003") == 0 {
		if strings.Compare(pSalePriceInfoReg.PmtMnyCd, "PM01100300") == 0 {
			salePriceInfo.AndidIapPriceId = pSalePriceInfoReg.AndidIapPriceId
			salePriceInfo.IosIapPriceId = pSalePriceInfoReg.IosIapPriceId
		} else {
			salePriceInfo.SalePrice = decimal.NewFromInt(pSalePriceInfoReg.SalePriceQnt)
		}
	} else {
		salePriceInfo.SalePrice = decimal.NewFromInt(pSalePriceInfoReg.SalePriceQnt)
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
			Regr:                  pAdmnInfo.AdmnNm,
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

	// 등록된 판매가격정보를 사용하여 이미 결제된건이 있는지 확인
	var isExistsPmtInfo bool
	dbIsExistsPmtInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart_nft_pmt_info
			WHERE cart_nft_sale_price_reg_id = ?
		)
	`, prevSalePriceInfo.CartNftSalePriceRegId)
	if err := dbIsExistsPmtInfo.Take(&isExistsPmtInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->dbIsExistsPmtInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	if isExistsPmtInfo {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->dbIsExistsPmtInfo.Take result true")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400030, isExistsPmtInfo)
		return false, bcnmafiamngcommon.ME002400030, bcnmafiamngcommon.ME002400030Msg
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

	loc, err := time.LoadLocation(bcnmafiacart.TmLocation)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->time.LoadLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	apclStrdt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSalePriceInfoChg.ApclStrdt, loc)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->time.ParseInLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	apclEnddt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSalePriceInfoChg.ApclEnddt, loc)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->time.ParseInLocation")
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

	// 결제수단이 가상화폐일 때
	if strings.Compare(pSalePriceInfoChg.PmtMetdCd, "PM01000001") == 0 {
		salePriceInfo.SalePriceCalcCd = pSalePriceInfoChg.SalePriceCalcDvCd

		// 판매가격계산에 따른 분기
		switch pSalePriceInfoChg.SalePriceCalcDvCd {
		case "SA00800001":
			// '지정가격'일 때
			salePriceInfo.SalePrice = decimal.NewFromInt(pSalePriceInfoChg.SalePriceQnt)
		case "SA00800002":
			// '시세가격'일 때
			if strings.Compare(pSalePriceInfoChg.BascPmtMnyCd, "") == 0 || pSalePriceInfoChg.BascPmtMnyPrice == 0 {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoRegReqInfo-->required info missing")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400029, err.Error())
				return false, bcnmafiamngcommon.ME002400029, bcnmafiamngcommon.ME002400029Msg
			}

			salePriceInfo.BascPmtMnyCd = pSalePriceInfoChg.BascPmtMnyCd
			salePriceInfo.BascPmtMnyPrice = pSalePriceInfoChg.BascPmtMnyPrice
			salePriceInfo.SalePrice = decimal.Zero
		}
	} else if strings.Compare(pSalePriceInfoChg.PmtMetdCd, "PM01000003") == 0 {
		if strings.Compare(pSalePriceInfoChg.PmtMnyCd, "PM01100300") == 0 {
			salePriceInfo.AndidIapPriceId = pSalePriceInfoChg.AndidIapPriceId
			salePriceInfo.IosIapPriceId = pSalePriceInfoChg.IosIapPriceId
		} else {
			salePriceInfo.SalePrice = decimal.NewFromInt(pSalePriceInfoChg.SalePriceQnt)
		}
	} else {
		salePriceInfo.SalePrice = decimal.NewFromInt(pSalePriceInfoChg.SalePriceQnt)
	}

	// 가격정보 업데이트
	dbSalePriceInfoUpdates := tx.Table("cart_nft_sale_price_info")
	dbSalePriceInfoUpdates = dbSalePriceInfoUpdates.Where("cart_nft_sale_price_no = ?", pSalePriceInfoChg.CartNftSalePriceNo)
	dbSalePriceInfoUpdates = dbSalePriceInfoUpdates.Updates(&salePriceInfo)
	if err := dbSalePriceInfoUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoChgReqInfo-->dbSalePriceInfoUpdates.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400014, err.Error())
		return false, bcnmafiamngcommon.ME002400014, bcnmafiamngcommon.ME002400014Msg
	}

	var priceXpsSettp []dbmlmafiasale.CartNftSalePriceXpsSettp
	for _, priceXpsDvReq := range pSalePriceInfoChg.PriceXpsDvList {
		priceXpsSettp = append(priceXpsSettp, dbmlmafiasale.CartNftSalePriceXpsSettp{
			CartNftSalePriceRegId: prevSalePriceInfo.CartNftSalePriceRegId,
			PriceXpsDvCd:          priceXpsDvReq.PriceXpsDvCd,
			Regdt:                 srvrTime,
			Regr:                  pAdmnInfo.AdmnNm,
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
		Modifr:        pAdmnInfo.AdmnNm,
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
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePriceInfoDelReqInfo-->dbSalePriceRegId.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400016, err.Error())
		return false, bcnmafiamngcommon.ME002400016, bcnmafiamngcommon.ME002400016Msg
	}

	// 판매가격정보에 대한 할인정보 상태 '삭제'로 변경
	saleDcInfo := dbmlmafiasale.CartNftSaleDcInfo{
		DcStCd: "SA00700004",
		Moddt:  sql.NullTime{Time: srvrTime, Valid: true},
		Modifr: pAdmnInfo.AdmnNm,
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
	dbSaleDcInfo = dbSaleDcInfo.Order("cnsdi.regdt DESC")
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

	loc, err := time.LoadLocation(bcnmafiacart.TmLocation)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcRegReqInfo-->time.LoadLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400020, err.Error())
		return false, bcnmafiamngcommon.ME002400020, bcnmafiamngcommon.ME002400020Msg
	}

	dcStrdt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSaleDcReg.DcStrdt, loc)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcRegReqInfo-->time.ParseInLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400020, err.Error())
		return false, bcnmafiamngcommon.ME002400020, bcnmafiamngcommon.ME002400020Msg
	}

	dcEnddt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSaleDcReg.DcEnddt, loc)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcRegReqInfo-->time.ParseInLocation")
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
		Regr:                  pAdmnInfo.AdmnNm,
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

	loc, err := time.LoadLocation(bcnmafiacart.TmLocation)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcChgReqInfo-->time.LoadLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400021, err.Error())
		return false, bcnmafiamngcommon.ME002400021, bcnmafiamngcommon.ME002400021Msg
	}

	dcStrdt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSaleDcChg.DcStrdt, loc)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcChgReqInfo-->time.ParseInLocation")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002400021, err.Error())
		return false, bcnmafiamngcommon.ME002400021, bcnmafiamngcommon.ME002400021Msg
	}

	dcEnddt, err := time.ParseInLocation(bcncommon.TimeFormatHHMM, pSaleDcChg.DcEnddt, loc)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleDcChgReqInfo-->time.ParseInLocation")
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
		Modifr:   pAdmnInfo.AdmnNm,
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
		Modifr: pAdmnInfo.AdmnNm,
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

	dbSaleNftSettpInfo = dbSaleNftSettpInfo.Where("cnsi.cart_nft_sale_no = ? AND cn.cart_nft_st_cd = 'NF00300003'", pSaleNftListInq.CartNftSaleNo)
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
		NOW() as regdt,
		? as regr
	`, pAdmnInfo.AdmnNm)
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

// SalePmtPtclListInq
// @Summary : 판매 결제 내역 목록 조회
// @Description :
func SalePmtPtclListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsale.SalePmtPtclListInqReq) (bool, string, string, bmlmafiamngsale.SalePmtPtclListInqReply) {

	var reply bmlmafiamngsale.SalePmtPtclListInqReply

	dbSalePmtList := db.Select(`
		mi.nick AS Nick,
		DATE_FORMAT(cnpi.pmt_reqdt, '%Y-%m-%d %H:%i') AS PmtReqdt,
		cnpi.cart_nft_pmt_no AS PmtNo,
		cnpi.pmt_st_cd AS PmtStCd,
		cci4.com_cd_nm AS PmtStNm,
		cci5.com_cd AS PmtMetdCd,
		cci5.com_cd_nm AS PmtMetdNm,
		cci.com_cd AS PmtMnyCd,
		CASE
			WHEN cci2.com_cd = 'SA00800002' AND cnpi.pmt_metd_cd = 'PM01000001' AND cnspi.basc_pmt_mny_cd = 'BC00800001'
			THEN CONCAT(cci.com_cd_nm, ' ', cnspi.basc_pmt_mny_price, cci3.refn_value_1)
			ELSE cci.com_cd_nm
		END AS PmtMnyNm,
		cnpi.tot_pmt_nft_qnt AS TotPmtNftQnt,
		cnpi.tot_pmt_amt AS TotPmtAmt,
		cnpi.tot_pmt_dc_amt AS TotDcAmt,
		cnpi.lst_pmt_amt AS LstPmtAmt`)
	dbSalePmtList = dbSalePmtList.Table("cart_nft_pmt_info cnpi")
	dbSalePmtList = dbSalePmtList.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = cnpi.pmt_mmb_reg_id")
	dbSalePmtList = dbSalePmtList.Joins("JOIN cart_nft_sale_info cnsi ON cnpi.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbSalePmtList = dbSalePmtList.Joins("JOIN cart_nft_sale_price_info cnspi ON cnspi.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id AND cnspi.pmt_mny_cd = cnpi.pmt_mny_cd")
	dbSalePmtList = dbSalePmtList.Joins("JOIN com_cd_info cci ON cnpi.pmt_mny_cd = cci.com_cd")
	dbSalePmtList = dbSalePmtList.Joins("LEFT OUTER JOIN com_cd_info cci2 ON cnspi.sale_price_calc_cd = cci2.com_cd")
	dbSalePmtList = dbSalePmtList.Joins("LEFT OUTER JOIN com_cd_info cci3 ON cnspi.basc_pmt_mny_cd = cci3.com_cd")
	dbSalePmtList = dbSalePmtList.Joins("JOIN com_cd_info cci4 ON cnpi.pmt_st_cd = cci4.com_cd")
	dbSalePmtList = dbSalePmtList.Joins("JOIN com_cd_info cci5 ON cnpi.pmt_metd_cd = cci5.com_cd")
	dbSalePmtList = dbSalePmtList.Where("cnsi.cart_nft_sale_no = ?", pRequest.CartNftSaleNo)

	if strings.Compare(pRequest.Nick, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("mi.nick LIKE ?", "%"+pRequest.Nick+"%")
	}

	if strings.Compare(pRequest.MmbNo, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("mi.mmb_no LIKE ?", "%"+pRequest.MmbNo+"%")
	}

	if strings.Compare(pRequest.Eml, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("mi.eml LIKE ?", "%"+pRequest.Eml+"%")
	}

	if strings.Compare(pRequest.CphoneNo, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("mi.cphone_no LIKE ?", "%"+pRequest.CphoneNo+"%")
	}

	if strings.Compare(pRequest.PmtMetdCd, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("cnpi.pmt_metd_cd = ?", pRequest.PmtMetdCd)
	}

	if strings.Compare(pRequest.PmtMnyCd, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("cnpi.pmt_mny_cd = ?", pRequest.PmtMnyCd)
	}

	if strings.Compare(pRequest.PmtStCd, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("cnpi.pmt_st_cd = ?", pRequest.PmtStCd)
	}

	if strings.Compare(pRequest.SalePmtNo, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("cnpi.cart_nft_pmt_no LIKE ?", "%"+pRequest.SalePmtNo+"%")
	}

	if strings.Compare(pRequest.MinTotPmtAmt, "") != 0 && strings.Compare(pRequest.MaxTotPmtAmt, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("cnpi.tot_pmt_amt BETWEEN ? AND ?", pRequest.MinTotPmtAmt, pRequest.MaxTotPmtAmt)
	} else if strings.Compare(pRequest.MinTotPmtAmt, "") != 0 && strings.Compare(pRequest.MaxTotPmtAmt, "") == 0 {
		// 시작 수량만 있는 경우
		dbSalePmtList = dbSalePmtList.Where("cnpi.tot_pmt_amt >= ?", pRequest.MinTotPmtAmt)
	} else if strings.Compare(pRequest.MinTotPmtAmt, "") == 0 && strings.Compare(pRequest.MaxTotPmtAmt, "") != 0 {
		// 종료 수량만 있는 경우
		dbSalePmtList = dbSalePmtList.Where("cnpi.tot_pmt_amt <= ?", pRequest.MaxTotPmtAmt)
	}

	if strings.Compare(pRequest.MinLstPmtAmt, "") != 0 && strings.Compare(pRequest.MaxLstPmtAmt, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("cnpi.lst_pmt_amt BETWEEN ? AND ?", pRequest.MinLstPmtAmt, pRequest.MaxLstPmtAmt)
	} else if strings.Compare(pRequest.MinLstPmtAmt, "") != 0 && strings.Compare(pRequest.MaxLstPmtAmt, "") == 0 {
		dbSalePmtList = dbSalePmtList.Where("cnpi.lst_pmt_amt >= ?", pRequest.MinLstPmtAmt)
	} else if strings.Compare(pRequest.MinLstPmtAmt, "") == 0 && strings.Compare(pRequest.MaxLstPmtAmt, "") != 0 {
		dbSalePmtList = dbSalePmtList.Where("cnpi.lst_pmt_amt <= ?", pRequest.MaxLstPmtAmt)
	}

	if strings.Compare(pRequest.SrchStrDt, "") != 0 || strings.Compare(pRequest.SrchEndDt, "") != 0 {
		if strings.Compare(pRequest.SrchTrmDvCd, "") == 0 || strings.Compare(pRequest.SrchTrmDvCd, "SA00900001") == 0 {
			// 미선택 or 결제요청일
			dbSalePmtList = dbSalePmtList.Where("cnpi.pmt_reqdt BETWEEN ? AND ?", pRequest.SrchStrDt, pRequest.SrchEndDt)
		} else {
			// 결제완료일
			dbSalePmtList = dbSalePmtList.Where("cnpi.pmt_cpldt BETWEEN ? AND ?", pRequest.SrchStrDt, pRequest.SrchEndDt)
		}
	}
	dbSalePmtList = dbSalePmtList.Order("cnpi.pmt_reqdt DESC")

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbSalePmtList, pRequest.PageNo, pRequest.Pagerecnum, &reply.SalePmtList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtPtclListInq->SimplyPagination", err.Error())
		return false, bcnmafiamngcommon.ME002401001, bcnmafiamngcommon.ME002401001Msg, reply
	}

	reply.PageInfo = sp

	return true, "", "", reply
}

// SalePmtDtlsInfoInq
// @Summary : 판매 결제 상세 정보 조회
// @Description :
func SalePmtDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsale.SalePmtDtlsInfoInqReq) (bool, string, string, bmlmafiamngsale.SalePmtDtlsInfoInqReply) {

	var reply bmlmafiamngsale.SalePmtDtlsInfoInqReply

	// 1. 판매 결제 상세 정보
	dbSalePmtDtlsInfo := db.Select(`
		mi.nick AS Nick,
		mi.mmb_no AS MmbNo,
		mi.mmb_st_cd AS MmbStCd,
		cci1.com_cd_nm AS MmbStNm,
		mi.eml AS Eml,
		mi.cphone_no AS CphoneNo,
		DATE_FORMAT(cnpi.pmt_reqdt, '%Y-%m-%d %H:%i') AS PmtReqdt,
		DATE_FORMAT(cnpi.pmt_cpldt, '%Y-%m-%d %H:%i') AS PmtCpldt,
		cnpi.cart_nft_pmt_no AS SalePmtNo,
		cnpi.pmt_metd_cd AS PmtMetdCd,
		cci2.com_cd_nm AS PmtMetdNm,
		cnpi.pmt_mny_cd AS PmtMnyCd,
		CASE
		   WHEN cnpi.pmt_metd_cd = 'PM01000001' AND cnspi.sale_price_calc_cd = 'SA00800001'
			   THEN CONCAT(cci3.com_cd_nm, ' ', cci4.com_cd_nm) # 지정가격
		   WHEN cnpi.pmt_metd_cd = 'PM01000001' AND cnspi.sale_price_calc_cd = 'SA00800002'
			   THEN CONCAT(cci3.com_cd_nm, ' ', cci4.com_cd_nm, ' ', cnspi.basc_pmt_mny_price, cci5.refn_value_1) # 시세가격
		   ELSE cci3.com_cd_nm
		   END AS PmtMnyNm,
		cnpi.pmt_st_cd AS PmtStCd,
		cci6.com_cd_nm AS PmtStNm,
		cnpi.tot_pmt_nft_qnt AS TotPmtNftQnt,
		cnpi.tot_pmt_amt AS TotPmtAmt,
		cnpi.tot_pmt_dc_amt AS TotDcAmt, 
		cnpi.dc_af_pmt_amt AS DcAfPmtAmt,
		IFNULL(cnpi.dc_af_pmt_amt_adtx, '0') AS AdtnTax,
		cnpi.lst_pmt_amt AS LstPmtAmt,
		IFNULL(DATE_FORMAT(cnpi.pmt_cancldt, '%Y-%m-%d %H:%i'), '') AS PmtCancldt,
		IFNULL(cnpi.pmt_can_rsn, '') AS PmtCanRsn`)
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Table("cart_nft_pmt_info cnpi")
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = cnpi.pmt_mmb_reg_id")
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Joins("JOIN cart_nft_sale_info cnsi ON cnsi.cart_nft_sale_reg_id = cnpi.cart_nft_sale_reg_id")
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Joins("JOIN cart_nft_sale_price_info cnspi ON cnspi.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id AND cnspi.pmt_metd_cd = cnpi.pmt_metd_cd")
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Joins("JOIN com_cd_info cci1 ON cci1.com_cd = mi.mmb_st_cd AND cci1.use_yn = 'Y'")
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Joins("JOIN com_cd_info cci2 ON cci2.com_cd = cnpi.pmt_metd_cd AND cci2.use_yn = 'Y'")
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Joins("JOIN com_cd_info cci3 ON cci3.com_cd = cnpi.pmt_mny_cd AND cci3.use_yn = 'Y'")
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Joins("LEFT OUTER JOIN com_cd_info cci4 ON cci4.com_cd = cnspi.sale_price_calc_cd AND cci4.use_yn = 'Y'")
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Joins("LEFT OUTER JOIN com_cd_info cci5 ON cci5.com_cd = cnspi.basc_pmt_mny_cd AND cci5.use_yn = 'Y'")
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Joins("JOIN com_cd_info cci6 ON cci6.com_cd = cnpi.pmt_st_cd AND cci6.use_yn = 'Y'")
	dbSalePmtDtlsInfo = dbSalePmtDtlsInfo.Where("cnpi.cart_nft_pmt_no = ?", pRequest.CartNftPmtNo)
	if err := dbSalePmtDtlsInfo.Take(&reply.SalePmtDtlsInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtDtlsInfoInq->Take(&reply.SalePmtDtlsInfo)", err.Error())
		return false, bcnmafiamngcommon.ME002401002, bcnmafiamngcommon.ME002401002Msg, reply
	}

	// 2. 결제 할인 정보
	dbSalePmtDcInfo := db.Select(`
		cnpd.dc_typ_cd AS DcDvCd,
		cci.com_cd_nm AS DcDvNm,
		cnpd.dc_mthd_cd AS DcMthdCd,
		cci2.com_cd_nm AS DcMthdNm,
		cnpd.dc_tgt_amt AS DcTgtAmt,
		cnpd.dcrt AS Dcrt,
		cnpd.dc_amt AS DcAmt,
		DATE_FORMAT(cnpd.regdt, '%Y-%m-%d %H:%i') AS Regdt`)
	dbSalePmtDcInfo = dbSalePmtDcInfo.Table("cart_nft_pmt_dc cnpd")
	dbSalePmtDcInfo = dbSalePmtDcInfo.Joins("JOIN cart_nft_pmt_info cnpi ON cnpi.cart_nft_pmt_reg_id = cnpd.cart_nft_pmt_reg_id")
	dbSalePmtDcInfo = dbSalePmtDcInfo.Joins("JOIN com_cd_info cci ON cci.com_cd = cnpd.dc_typ_cd AND cci.use_yn = 'Y'")
	dbSalePmtDcInfo = dbSalePmtDcInfo.Joins("JOIN com_cd_info cci2 ON cci2.com_cd = cnpd.dc_mthd_cd AND cci2.use_yn = 'Y'")
	dbSalePmtDcInfo = dbSalePmtDcInfo.Where("cnpi.cart_nft_pmt_no = ?", pRequest.CartNftPmtNo)
	if err := dbSalePmtDcInfo.Find(&reply.PmtDcInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtDtlsInfoInq->Find(&reply.PmtDcInfo)", err.Error())
		return false, bcnmafiamngcommon.ME002401002, bcnmafiamngcommon.ME002401002Msg, reply
	}

	// 3. 카르텔 NFT 거래 정보
	dbCartNftTrscInfo := db.Select(`
		c.cart_no AS CartNo,
		c.cart_nm AS CartNm,
		cnti.nft_trsc_no AS NftTrscNo,
		DATE_FORMAT(cnti.trddy, '%Y-%m-%d %H:%i') AS Trddy,
		DATE_FORMAT(cnti.trsc_cpldt, '%Y-%m-%d %H:%i') AS TrscCpldt,
		cnti.nft_trsc_st_cd AS TrscStCd,
		cci.com_cd_nm AS TrscStNm,
		mi.nick AS TnsfMmbNick,
		mi2.nick AS UdtkMmbNick,
		cnti.nft_tkn_id AS NftTknId,
		cnpn.pmt_mny_cd AS PmtMnyCd,
		cci2.com_cd_nm AS PmtMnyNm,
		cnpn.pmt_amt AS PmtAmt`)
	dbCartNftTrscInfo = dbCartNftTrscInfo.Table("cart_nft_pmt_nft cnpn")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN cart_nft_trsc_info cnti ON cnti.cart_nft_trsc_reg_id = cnpn.cart_nft_trsc_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN cart_nft_pmt_info cnpi ON cnpi.cart_nft_pmt_reg_id = cnpn.cart_nft_pmt_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN (SELECT cart_nft_sale_reg_id, cart_reg_id FROM cart_nft_sale_info) cnsi ON cnti.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("LEFT OUTER JOIN (SELECT nick, mmb_reg_id FROM mmb_info) mi ON mi.mmb_reg_id = cnti.tnsf_mmb_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN (SELECT nick, mmb_reg_id FROM mmb_info) mi2 ON mi2.mmb_reg_id = cnti.udtk_mmb_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN cart c ON c.cart_reg_id = cnsi.cart_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN com_cd_info cci ON cci.com_cd = cnti.nft_trsc_st_cd AND cci.use_yn = 'Y'")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN com_cd_info cci2 ON cci2.com_cd = cnpn.pmt_mny_cd AND cci2.use_yn = 'Y'")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cnpi.cart_nft_pmt_no = ?", pRequest.CartNftPmtNo)
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbCartNftTrscInfo, pRequest.PageNo, pRequest.Pagerecnum, &reply.CartNftTrscInfo)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtDtlsInfoInq->Find(&reply.CartNftTrscInfo)", err.Error())
		return false, bcnmafiamngcommon.ME002401002, bcnmafiamngcommon.ME002401002Msg, reply
	}

	reply.PageInfo = sp

	if reply.CartNftTrscInfo == nil {
		reply.CartNftTrscInfo = make([]bmlmafiamngsale.CartNftTrscInfo, 0)
	}

	// 4. 결제수단에 따른 결제 정보
	switch reply.SalePmtDtlsInfo.PmtMetdCd {

	// 4-1. 신용카드
	case "PM01000003":
		dbLegtPmtInfo := db.Select(`
			mlpmi.pmt_metd_no AS PmtMetdNo,
			mlpmi.pmt_metd_dv_cd AS PmtMetdDvCd,
			cci.com_cd_nm AS PmtMetdDvNm,
			mlpmi.pmt_metd_nm AS PmtMetdNm,
			mlpmi.pmt_metd_reg_no AS PmtMetdRegNo,
			cnpi.legt_pmt_apv_no AS PmtApvNo,
			cnpi.itlm_mms_cnt AS ItlmMmsCnt,
			cnpi.pmt_trsn_id AS PmtTrsnId,
			cnpi.pg_trsc_no AS PgTrscNo,
			cnpi.pg_ordr_no AS PgOrdrNo,
			DATE_FORMAT(cnpi.pmt_cancldt, '%Y.%m.%d %T') AS PmtCancldt,
			cnpi.can_trsn_id AS PmtCanTrsnNo`)
		dbLegtPmtInfo = dbLegtPmtInfo.Table("cart_nft_pmt_info cnpi")
		dbLegtPmtInfo = dbLegtPmtInfo.Joins("JOIN mmb_legt_pmt_metd_info mlpmi ON cnpi.pmt_metd_reg_id = mlpmi.pmt_metd_reg_id")
		dbLegtPmtInfo = dbLegtPmtInfo.Joins("JOIN com_cd_info cci ON cci.com_cd = mlpmi.pmt_metd_dv_cd AND cci.use_yn = 'Y'")
		dbLegtPmtInfo = dbLegtPmtInfo.Where("cnpi.cart_nft_pmt_no = ?", pRequest.CartNftPmtNo)
		if err := dbLegtPmtInfo.Find(&reply.LegtPmtInfo).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtDtlsInfoInq->Find(&reply.LegtPmtInfo)", err.Error())
			return false, bcnmafiamngcommon.ME002401002, bcnmafiamngcommon.ME002401002Msg, reply
		}

	// 4-2. 코인
	case "PM01000001":

		// 4-2-a. 코인 결제 정보
		dbCoinTknPmtInfo := db.Select(`
			mwti.wlt_trsc_no AS WltTrscNo,
			mwti.blkchn_dv_cd AS BlkchnDvCd,
			cci.com_cd_nm AS BlkchnNm,
			mwti.coin_tkn_cd AS CoinTknCd,
			cci2.com_cd_nm AS CoinTknNm,
			DATE_FORMAT(mwti.trmsdt, '%Y-%m-%d %H:%i') AS Trmsdt,
			mw.wlt_nm AS WltNm,
			mw.wlt_st_cd AS WltStCd,
			cci3.com_cd_nm AS WltStNm,
			mw.wlt_addr AS WltAddr,
			mwti.wlt_trsc_dv_cd AS WltTrscDvCd,
			cci4.com_cd_nm AS WltTrscDvNm,
			mwti.trms_st_cd AS TrscStCd,
			cci5.com_cd_nm AS TrscStNm,
			mwti.trms_coin AS CoinQnt`)
		dbCoinTknPmtInfo = dbCoinTknPmtInfo.Table("mmb_wlt_trsc_info mwti")
		dbCoinTknPmtInfo = dbCoinTknPmtInfo.Joins("JOIN cart_nft_pmt_info cnpi ON cnpi.wlt_pmt_trsc_reg_id = mwti.trsc_reg_id")
		dbCoinTknPmtInfo = dbCoinTknPmtInfo.Joins("JOIN mmb_wlt mw ON mwti.wlt_reg_seq = mw.wlt_reg_seq AND mw.mmb_reg_id = mwti.mmb_reg_id")
		dbCoinTknPmtInfo = dbCoinTknPmtInfo.Joins("JOIN com_cd_info cci ON cci.com_cd = mwti.blkchn_dv_cd")
		dbCoinTknPmtInfo = dbCoinTknPmtInfo.Joins("JOIN com_cd_info cci2 ON cci2.com_cd = mwti.coin_tkn_cd")
		dbCoinTknPmtInfo = dbCoinTknPmtInfo.Joins("JOIN com_cd_info cci3 ON cci3.com_cd = mw.wlt_st_cd")
		dbCoinTknPmtInfo = dbCoinTknPmtInfo.Joins("JOIN com_cd_info cci4 ON cci4.com_cd = mwti.wlt_trsc_dv_cd")
		dbCoinTknPmtInfo = dbCoinTknPmtInfo.Joins("JOIN com_cd_info cci5 ON cci5.com_cd = mwti.trms_st_cd")
		dbCoinTknPmtInfo = dbCoinTknPmtInfo.Where("cnpi.cart_nft_pmt_no = ?", pRequest.CartNftPmtNo)
		if err := dbCoinTknPmtInfo.Find(&reply.CoinPmtInfo).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtDtlsInfoInq->Find(&reply.CoinPmtInfo)", err.Error())
			return false, bcnmafiamngcommon.ME002401002, bcnmafiamngcommon.ME002401002Msg, reply
		}

		// 4-2-b. 코인 결제 취소 지갑 거래 정보
		if strings.Compare(reply.SalePmtDtlsInfo.PmtStCd, "PM00400006") == 0 {
			dbCoinTknPmtCanInfo := db.Select(`
				mwti.wlt_trsc_no AS WltTrscNo,
				mwti.blkchn_dv_cd AS BlkchnDvCd,
				cci.com_cd_nm AS BlkchnNm,
				mwti.coin_tkn_cd AS CoinTknCd,
				cci2.com_cd_nm AS CoinTknNm,
				DATE_FORMAT(mwti.trmsdt, '%Y-%m-%d %H:%i') AS Trmsdt,
				mw.wlt_nm AS WltNm,
				mw.wlt_st_cd AS WltStCd,
				cci3.com_cd_nm AS WltStNm,
				mw.wlt_addr AS WltAddr,
				mwti.wlt_trsc_dv_cd AS WltTrscDvCd,
				cci4.com_cd_nm AS WltTrscDvNm,
				mwti.trms_st_cd AS TrscStCd,
				cci5.com_cd_nm AS TrscStNm,
				mwti.trms_coin AS CoinQnt`)
			dbCoinTknPmtCanInfo = dbCoinTknPmtCanInfo.Table("mmb_wlt_trsc_info mwti")
			dbCoinTknPmtCanInfo = dbCoinTknPmtCanInfo.Joins("JOIN cart_nft_pmt_info cnpi ON cnpi.wlt_pmt_can_trsc_reg_id = mwti.trsc_reg_id")
			dbCoinTknPmtCanInfo = dbCoinTknPmtCanInfo.Joins("JOIN mmb_wlt mw ON mwti.wlt_reg_seq = mw.wlt_reg_seq AND mw.mmb_reg_id = mwti.mmb_reg_id")
			dbCoinTknPmtCanInfo = dbCoinTknPmtCanInfo.Joins("JOIN com_cd_info cci ON cci.com_cd = mwti.blkchn_dv_cd")
			dbCoinTknPmtCanInfo = dbCoinTknPmtCanInfo.Joins("JOIN com_cd_info cci2 ON cci2.com_cd = mwti.coin_tkn_cd")
			dbCoinTknPmtCanInfo = dbCoinTknPmtCanInfo.Joins("JOIN com_cd_info cci3 ON cci3.com_cd = mw.wlt_st_cd")
			dbCoinTknPmtCanInfo = dbCoinTknPmtCanInfo.Joins("JOIN com_cd_info cci4 ON cci4.com_cd = mwti.wlt_trsc_dv_cd")
			dbCoinTknPmtCanInfo = dbCoinTknPmtCanInfo.Joins("JOIN com_cd_info cci5 ON cci5.com_cd = mwti.trms_st_cd")
			dbCoinTknPmtCanInfo = dbCoinTknPmtCanInfo.Where("cnpi.cart_nft_pmt_no = ?", pRequest.CartNftPmtNo)
			if err := dbCoinTknPmtCanInfo.Find(&reply.CoinPmtCanWltTrscInfo).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtDtlsInfoInq->Find(&reply.CoinPmtCanWltTrscInfo)", err.Error())
				return false, bcnmafiamngcommon.ME002401002, bcnmafiamngcommon.ME002401002Msg, reply
			}
		}

	// 4-3. 포인트
	case "PM01000002":

		// 4-3-a. 포인트 결제 정보
		dbPintPmtInfo := db.Select(`
			p.pint_nm AS PintNm,
			pu.use_pint AS UsePint,
			p.pint_cvs_amt * pu.use_pint AS LegtCvsAmt,
			pu.pint_use_no AS PintUseNo,
			pu.pint_use_cd AS PintUseDvCd,
			cci.com_cd_nm AS PintUseDvNm,
			DATE_FORMAT(pu.pint_usedy, '%Y.%m.%d %T') AS PintUsedy,
			pu.pint_use_st_cd AS PintUseStCd,
			cci2.com_cd_nm AS PintUseStNm,
			pu.reln_ky AS RelnKy`)
		dbPintPmtInfo = dbPintPmtInfo.Table("cart_nft_pmt_info cnpi")
		dbPintPmtInfo = dbPintPmtInfo.Joins("JOIN pint_use pu ON cnpi.pint_use_reg_id = pu.pint_use_reg_id")
		dbPintPmtInfo = dbPintPmtInfo.Joins("JOIN (SELECT pint_reg_id, pint_nm, pint_cvs_amt, pint_dv_cd FROM pint) p ON pu.pint_reg_id = p.pint_reg_id AND p.pint_dv_cd = 'PT00900001'")
		dbPintPmtInfo = dbPintPmtInfo.Joins("JOIN com_cd_info cci ON cci.com_cd = pu.pint_use_cd AND cci.use_yn = 'Y'")
		dbPintPmtInfo = dbPintPmtInfo.Joins("JOIN com_cd_info cci2 ON cci2.com_cd = pu.pint_use_st_cd AND cci2.use_yn = 'Y'")
		dbPintPmtInfo = dbPintPmtInfo.Where("cnpi.cart_nft_pmt_no = ?", pRequest.CartNftPmtNo)
		if err := dbPintPmtInfo.Find(&reply.PintPmtInfo).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtDtlsInfoInq->Find(&reply.PintPmtInfo)", err.Error())
			return false, bcnmafiamngcommon.ME002401002, bcnmafiamngcommon.ME002401002Msg, reply
		}

		// 4-3-b. 포인트 결제 취소 적립 정보
		if strings.Compare(reply.SalePmtDtlsInfo.PmtStCd, "PM00400006") == 0 {
			dbPintPmtCanInfo := db.Select(`
				pa.pint_acml_no AS PintAcmlNo,
				pa.pint_acml_cd AS PintAcmlCd,
				cci.com_cd_nm AS PintAcmlNm,
				pa.pint_acmldt AS PintAcmldt, 
				pa.acml_pint AS AcmlPint,
				pa.pint_acml_st_cd AS PintAcmlStCd,
				cci2.com_cd_nm AS PintAcmlStNm,
				pa.reln_ky AS RelnKy`)
			dbPintPmtCanInfo = dbPintPmtCanInfo.Table("pint_acml pa")
			dbPintPmtCanInfo = dbPintPmtCanInfo.Joins("JOIN cart_nft_pmt_info cnpi ON cnpi.cart_nft_pmt_reg_id = pa.reln_ky")
			dbPintPmtCanInfo = dbPintPmtCanInfo.Joins("JOIN com_cd_info cci ON cci.com_cd = pa.pint_acml_cd AND cci.use_yn = 'Y'")
			dbPintPmtCanInfo = dbPintPmtCanInfo.Joins("JOIN com_cd_info cci2 ON cci2.com_cd = pa.pint_acml_st_cd AND cci2.use_yn = 'Y'")
			dbPintPmtCanInfo = dbPintPmtCanInfo.Where("cnpi.cart_nft_pmt_no = ? AND cnpi.pmt_st_cd IN ('PM00400004', 'PM00400005', 'PM00400006', 'PM00400007') AND pa.pint_acml_cd = 'PT00300003'", pRequest.CartNftPmtNo)
			if err := dbPintPmtCanInfo.Find(&reply.PintPmtCanAcmlInfo).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtDtlsInfoInq->Find(&reply.PintPmtCanAcmlInfo)", err.Error())
				return false, bcnmafiamngcommon.ME002401002, bcnmafiamngcommon.ME002401002Msg, reply
			}
		}

	// 4-4. 인앱결제
	// case "PM01000001":

	default:
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtDtlsInfoInq", fmt.Sprintf("미지원 결제구분: %s %s", reply.SalePmtDtlsInfo.PmtMetdCd, reply.SalePmtDtlsInfo.PmtMetdNm))
		return false, bcnmafiamngcommon.ME002401002, bcnmafiamngcommon.ME002401002Msg, reply
	}

	return true, "", "", reply
}

// SalePmtCan
// @Summary : 판매 결제 취소
// @Description :
func SalePmtCan(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsale.SalePmtCanReq) (bool, string, string, bmlmafiamngcommon.LegtPmtCanErrReply) {

	var legtPmtCanErrReply bmlmafiamngcommon.LegtPmtCanErrReply // 신용카드 결제 취소에 한해서 VoidTransaction 오류 메시지를 응답하기 위함

	// 완료된 결제 정보 조회
	var cartNftPmtInfo dbmlmafiacart.CartNftPmtInfo
	dbSalePmt := db.Table("cart_nft_pmt_info cnpi")
	dbSalePmt = dbSalePmt.Where("cnpi.cart_nft_pmt_no = ? AND cnpi.pmt_st_cd = 'PM00400003'", pRequest.CartNftPmtNo)
	if err := dbSalePmt.Take(&cartNftPmtInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->Take(&cartNftPmtInfo)", errors.Wrap(err, "카르텔 NFT 결제 정보 조회 실패"))
		return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
	}

	// 구매한 NFT 보유 확인을 위한 조회
	var holdCartNftInfos []bmlmafiamngsale.HoldCartNftInfo
	dbHoldCartNftInfo := db.Select("cn.cart_nft_reg_id, cn.cart_nft_st_cd, cn.cur_ownr_mmb_reg_id")
	dbHoldCartNftInfo = dbHoldCartNftInfo.Table("cart_nft_pmt_nft cnpn")
	dbHoldCartNftInfo = dbHoldCartNftInfo.Joins("JOIN (SELECT cart_nft_reg_id, cart_nft_trsc_reg_id FROM cart_nft_trsc_info) cnti ON cnti.cart_nft_trsc_reg_id = cnpn.cart_nft_trsc_reg_id")
	dbHoldCartNftInfo = dbHoldCartNftInfo.Joins("JOIN (SELECT cart_nft_reg_id, cart_nft_st_cd, cur_ownr_mmb_reg_id FROM cart_nft) cn ON cn.cart_nft_reg_id = cnti.cart_nft_reg_id")
	dbHoldCartNftInfo = dbHoldCartNftInfo.Where("cnpn.cart_nft_pmt_reg_id = ?", cartNftPmtInfo.CartNftPmtRegId)
	if err := dbHoldCartNftInfo.Find(&holdCartNftInfos).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->Find(&holdCartNftInfos)", errors.Wrap(err, "결제된 카르텔 NFT 조회 실패"))
		return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
	}

	// 구매한 NFT의 보유 상태에 따른 결제 취소 가능여부 로깅
	var errMsgs []error
	for _, holdCartNftInfo := range holdCartNftInfos {
		if holdCartNftInfo.CartNftStCd != "NF00300004" || holdCartNftInfo.CurOwnrMmbRegId != cartNftPmtInfo.PmtMmbRegId {
			errMsg := errors.Errorf("결제 취소가 불가능한 NFT= cart_nft_reg_id: %s, cart_nft_st_cd: %s, cur_ownr_mmb_reg_id: %s", holdCartNftInfo.CartNftRegId, holdCartNftInfo.CartNftStCd, holdCartNftInfo.CurOwnrMmbRegId)
			errMsgs = append(errMsgs, errMsg)
		}
	}

	if len(errMsgs) != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan", fmt.Sprintf("결제한 %d 개의 카드 중 %d 개의 카드 환불 불가", cartNftPmtInfo.TotPmtNftQnt.IntPart(), len(errMsgs)))
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan", errMsgs)
		return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	switch cartNftPmtInfo.PmtMetdCd {

	// 가상화폐
	case "PM01000001":

		// 회원지갑거래정보 조회
		var mmbWltTrscInfo dbmlmafiawlt.MmbWltTrscInfo
		dbMmbWltTrscInfo := tx.Where("trsc_reg_id = ? AND wdrw_mmb_reg_id = ? AND trms_st_cd = 'WL00300002'", cartNftPmtInfo.WltPmtTrscRegId, cartNftPmtInfo.PmtMmbRegId)
		if err := dbMmbWltTrscInfo.Take(&mmbWltTrscInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->Take(&mmbWltTrscInfo)", errors.Wrap(err, "회원지갑거래정보 조회 실패"))
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}

		// 회원지갑 조회 - 해당 row 에 LOCK
		var mmbWlt dbmlmafiawlt.MmbWlt
		dbMmbWlt := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("mmb_reg_id = ? AND wlt_reg_seq = ? AND wlt_st_cd = 'WL00100001'", mmbWltTrscInfo.MmbRegId, mmbWltTrscInfo.WltRegSeq)
		if err := dbMmbWlt.Take(&mmbWlt).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->Take(&mmbWlt)", errors.Wrap(err, "회원지갑 조회 실패"))
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}

		// 회원지갑이력 생성(회원지갑 capture)
		var mmbWltHist dbmlmafiawlt.MmbWltHist
		if err := utility.RecastStruct(mmbWlt, &mmbWltHist); err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->RecastStruct", errors.Wrap(err, "회원지갑이력 구조체 생성 실패"))
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}

		logCredt, _ := utility.GetSrvrTime(tx)
		mmbWltHist.LogCredt = logCredt        // 로그생성일
		mmbWltHist.WltHistDvCd = "WL00800008" // NFT 결제취소
		mmbWltHist.Regdt = logCredt
		mmbWltHist.Regr = pAdmnInfo.AdmnRegId

		// 트랜잭션을 이용하지 않고 이력 생성
		if err := db.Create(&mmbWltHist).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->Create(&mmbWltHist)", errors.Wrap(err, "회원지갑이력 생성 실패"))
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}

		// 환불에 의한 지갑거래정보 생성
		refdWltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:     utility.MakeBizID("T", 5),
			InoutDvCd:     "CM00600001", // 내부
			BlkchnDvCd:    mmbWltTrscInfo.BlkchnDvCd,
			CoinTknCd:     mmbWltTrscInfo.CoinTknCd,
			WltTrscDvCd:   "WL00700005", // 결제취소 환불
			TrmsDvCd:      mmbWltTrscInfo.TrmsDvCd,
			TrmsStCd:      "WL00300002", // 전송성공
			RcvMmbRegId:   mmbWlt.MmbRegId,
			RcvWltAddr:    mmbWlt.WltAddr,
			TrmsCoin:      mmbWltTrscInfo.TrmsCoin,
			TrmsCoinComm:  decimal.Zero,
			TrmsReqdt:     sql.NullTime{Time: logCredt, Valid: true},
			Trmsdt:        sql.NullTime{Time: logCredt, Valid: true},
			WltTrscNo:     utility.MakeBizNumber("W", 19),
			MmbRegId:      mmbWlt.MmbRegId,
			WltRegSeq:     mmbWlt.WltRegSeq,
			PlfrmTrmsComm: decimal.Zero,
		}

		if err := tx.Create(&refdWltTrscInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->Create(&refdWltTrscInfo)", errors.Wrap(err, "결제 취소 지갑거래정보 생성 실패"))
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}

		// 결제취소 트랜잭션 등록 ID 할당
		cartNftPmtInfo.WltPmtCanTrscRegId = refdWltTrscInfo.TrscRegId

		// 결제금액만큼 회원지갑 밸런스 업데이트
		mmbWlt.HoldCoinQnt = mmbWlt.HoldCoinQnt.Add(cartNftPmtInfo.LstPmtAmt)
		if err := tx.Where("mmb_reg_id = ? AND wlt_reg_seq = ?", mmbWlt.MmbRegId, mmbWlt.WltRegSeq).Updates(&mmbWlt).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->Updates(&mmbWlt)", errors.Wrap(err, "보유 코인 수량 업데이트 실패"))
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}

		// 포인트
	case "PM01000002":

		// 포인트 조회
		var pintRegId string
		dbPintRegId := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
		if err := dbPintRegId.Find(&pintRegId).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->Find(&pintRegId)", errors.Wrap(err, "포인트등록ID 조회 실패"))
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}

		ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPint(tx, cartNftPmtInfo.PmtMmbRegId, pintRegId)
		if !ok {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->GetMmbHoldPint", errCd, errMsg)
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}

		_, err := PintAcmlProcWithTx(tx, pAdmnInfo, cartNftPmtInfo.PmtMmbRegId, mmbHoldPint.HoldPint, cartNftPmtInfo.LstPmtAmt.IntPart(), bcnmafiamngpint.PintAcmlCdRefd, cartNftPmtInfo.CartNftPmtRegId)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->PintAcmlProcWithTx", err.Error())
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}

		// 신용카드
	case "PM01000003":

		payAcsTkn, err := GetPGAcsTkn(pAdmnInfo)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->GetPGAcsTkn")
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}

		// 성공된 결제건을 바탕으로 결제취소 로직에 사용될 payResForCancel 생성
		payResForCancel := utility.BillKeycommonRes{
			Content: &utility.BillKeyCommonContent{
				ID:      &cartNftPmtInfo.PgTrscNo,
				Transeq: &cartNftPmtInfo.PmtTrsnId,
			},
		}

		ok, payCancelRes := VoidTransaction(payAcsTkn, pAdmnInfo, cartNftPmtInfo.LstPmtAmt, payResForCancel)
		if !ok {
			tx.Rollback()
			errInfo := errors.Errorf("PgTrscNo: %v, PmtTrsnId: %v, pg response for cancel: %+v", *payResForCancel.Content.ID, *payResForCancel.Content.Transeq, payCancelRes)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->VoidTransaction", errors.Wrap(errInfo, "망취소 실패"))
			legtPmtCanErrReply.ErrMsg = payCancelRes.Message
			return false, bcnmafiamngcommon.ME002401004, bcnmafiamngcommon.ME002401004Msg, legtPmtCanErrReply
		}

		cartNftPmtInfo.CanTrsnId = *payCancelRes.Content.TranSeq

	// 인앱결제
	// case "PM01000004":

	default:
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan", "미지원 결제수단코드: ", cartNftPmtInfo.PmtMetdCd)
		return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
	}

	/*
		 결제수단에 무관하게 업데이트 되는 정보
		1. cart_nft_pmt_info - 상태코드, 결제취소사유, 결제취소일 업데이트
		2. cart_nft - 상태코드, 현재보유회원등록ID 업데이트
	*/

	cancldt, _ := utility.GetSrvrTime(db)
	cartNftPmtInfo.PmtStCd = "PM00400006" // 환불완료
	cartNftPmtInfo.PmtCancldt = sql.NullTime{Time: cancldt, Valid: true}
	cartNftPmtInfo.PmtCanRsn = pRequest.PmtCanRsn
	if err := tx.Model(&cartNftPmtInfo).Updates(&cartNftPmtInfo).Error; err != nil {
		tx.Rollback()
		errCtx := errors.Errorf("err: %v, cart_nft_pmt_no: %s", err, cartNftPmtInfo.CartNftPmtNo)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->Updates(&cartNftPmtInfo)", errors.Wrap(errCtx, "카르텔NFT결제정보 업데이트 실패"))
		return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
	}

	for _, cartNft := range holdCartNftInfos {
		dbCartNftWthdUpd := tx.Table("cart_nft")
		dbCartNftWthdUpd = dbCartNftWthdUpd.Where("cart_nft_reg_id = ? AND cart_nft_st_cd = ? AND cur_ownr_mmb_reg_id = ?", cartNft.CartNftRegId, cartNft.CartNftStCd, cartNft.CurOwnrMmbRegId)
		if err := dbCartNftWthdUpd.UpdateColumns(map[string]interface{}{
			"cart_nft_st_cd":      "NF00300003",
			"cur_ownr_mmb_reg_id": "",
		}).Error; err != nil {
			tx.Rollback()
			errCtx := errors.Errorf("err: %v, cart_nft_reg_id: %s", err, cartNft.CartNftRegId)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->UpdateColumns", errors.Wrap(errCtx, "카르텔NFT 업데이트 실패"))
			return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
		}
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SalePmtCan->tx.Commit()", txErr.Error())
		return false, bcnmafiamngcommon.ME002401003, bcnmafiamngcommon.ME002401003Msg, bmlmafiamngcommon.LegtPmtCanErrReply{}
	}

	return true, "", "", bmlmafiamngcommon.LegtPmtCanErrReply{}
}
