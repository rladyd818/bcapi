package bizmafiaservice

import (
	dbmlcommon "bcapi/database/dbmodels/common"
	"math/big"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
)

func init() {
}

// DummyFunction : 더미 함수 : 삭제 예정
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func DummyFunction(db *gorm.DB) (bool, string, string) {
	return true, "", ""
}

// AppSessTknCre : 앱 세션 토큰 생성
// @Summary :
// @Description :
// @Param db *gorm.DB, pAppSessTknReqInfo bmlmafiacommon.AppSessTknReqInfo
// @Return bool, string, string
func AppSessTknCre(db *gorm.DB, pAppSessTknReqInfo *bmlmafiacommon.AppSessTknReqInfo) (bool, string, string, bmlmafiacommon.AppSessTknReplyInfo) {
	var (
		appSessTknReplyInfo bmlmafiacommon.AppSessTknReplyInfo
		appVerInfo          dbmlmafiacommon.AppVerInfo
		mmbDvic             dbmlmafiamem.MmbDvic
		mmbDvicCnt          int64 = 0
	)

	// 회원 디바이스 정보 존재 체크
	db.Table("mmb_dvic").Where("udid = ?", pAppSessTknReqInfo.Udid).Count(&mmbDvicCnt)

	// 회원 디바이스 정보 등록
	if mmbDvicCnt == 0 {
		newMmbDvic := dbmlmafiamem.MmbDvic{
			MmbRegId: "",
			Udid:     pAppSessTknReqInfo.Udid,
			MbleOsCd: pAppSessTknReqInfo.MbleOsCd,
			OsVer:    pAppSessTknReqInfo.OsVer,
			DvicStCd: "AP00400001",
			PushId:   pAppSessTknReqInfo.PushId,
		}

		if err := db.Create(&newMmbDvic).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, "AppSessTknCre-->newMmbMbleMchryInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
		}
	} else {
		// 회원 디바이스 정보 조회
		d1 := db.Where("udid = ?", pAppSessTknReqInfo.Udid)
		if err := d1.Find(&mmbDvic).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
		}
	}

	// 앱 버전 정보 조회
	d2 := db.Where("mble_os_cd = ?", pAppSessTknReqInfo.MbleOsCd)
	d2 = db.Where("app_ver = ?", pAppSessTknReqInfo.AppVer)
	if err := d2.Find(&appVerInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
	}

	// 토큰 생성
	// pTknType(토큰타입), --> Public(b) : 최초 접속,  Private(p) : 로그인, Security(s) : 보안 적용
	// pCntnDvCd(접속구분코드), -->
	// pLgnDvCd(로그인구분코드), -->
	// pMmbNo(회원번호), -->
	// pMmbRegID(회원등록ID), -->
	// pMmbCntnIP(회원접속IP), -->
	// pUDID(앱UDID) -->
	token, encToken, resultVal, errCd, errMsg := utility.MakeToken(db, "b", pAppSessTknReqInfo.CntnDvCd, "", "", "", pAppSessTknReqInfo.CntnIp, pAppSessTknReqInfo.Udid)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

	// 토큰 저장
	rClient := utility.RedisInit()
	defer rClient.Close()
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:       token,
		RsaPrivateKey:   "",
		RsaPublicKey:    "",
		AppRsaPublicKey: "",
		SessionAesKey:   "",
	}
	err := rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
	if err != nil {
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
	}

	appSessTknReplyInfo.SessTkn = encToken
	appSessTknReplyInfo.UpdateCd = "AP00300001"
	appSessTknReplyInfo.LnkCd = ""
	appSessTknReplyInfo.LnkScrnCd = ""
	appSessTknReplyInfo.NotcCtt = ""
	appSessTknReplyInfo.LnkUrl = ""

	return true, "", "", appSessTknReplyInfo
}

// GetMmbInfo : 회원 정보 조회 --> 삭제예정
// @Summary :
// @Description :
// @Paramdb *gorm.DB, pTokenMmbRegID string, pMmbNo string
// @Return bool, string, string, bmlmafiamem.MmbInfo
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
			utility.PrintLog(bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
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
			utility.PrintLog(bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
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
			utility.PrintLog(bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
		}
	}

	return true, "", "", mmbInfo
}

// MmbGrdRnw : 회원정보 테이블의 회원등급코드와 회원 가입 카르텔 테이블의 카르텔 회원 등급코드를 업데이트한다.
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return bool, string, string
func MmbGrdRnw(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo) (bool, string, string) {

	resultFlag, errCd, errMsg, mmbGrdCd := GetMmbGrdCd(db, pMmbInfo)

	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "MmbGrdRnw-->GetMmbGrdCd", errMsg)
		return false, errCd, "회원등급과 회원가입 카르텔 등급 변경중에 오류가 발생했습니다."
	}

	// 회원등급의 변화가 있을 때
	if pMmbInfo.MmbGrdCd != mmbGrdCd.MmbGrdCd {
		// 회원정보테이블의 회원등급 업데이트
		dbMmbInfo := db.Model(&dbmlmafiamem.MmbInfo{}).Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Updates(map[string]interface{}{"mmb_grd_cd": mmbGrdCd.MmbGrdCd})
		if err := dbMmbInfo.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbGrdRnw-->Updates", err.Error())
			return false, "", ""
		}
	}

	// 가입중인 카르텔 리스트중에 등급 변화가 있는 것만 가져옴
	var mmbNtryCart []dbmlmafiacart.MmbNtryCart
	dbMmbNtryCart := db.Model(&dbmlmafiacart.MmbNtryCart{})
	dbMmbNtryCart = dbMmbNtryCart.Select("cart_reg_id, cart_mmb_grd_cd")
	dbMmbNtryCart = dbMmbNtryCart.Where("mmb_reg_id = ? AND cart_mmb_grd_cd != ?", pMmbInfo.MmbRegId, mmbGrdCd.CartMmbGrdCd)
	dbMmbNtryCart = dbMmbNtryCart.Scan(&mmbNtryCart)
	if err := dbMmbNtryCart.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbGrdRnw-->Scan", err.Error())
		return false, "", ""
	}

	// 회원가입카르텔 테이블에 업데이트
	for _, usrCartInfo := range mmbNtryCart {
		dbMmbNtryCartUpdate := db.Model(&dbmlmafiacart.MmbNtryCart{})
		dbMmbNtryCartUpdate = dbMmbNtryCartUpdate.Where("mmb_reg_id = ? AND cart_reg_id = ?", pMmbInfo.MmbRegId, usrCartInfo.CartRegId)
		dbMmbNtryCartUpdate = dbMmbNtryCartUpdate.Updates(map[string]interface{}{"cart_mmb_grd_cd": mmbGrdCd.CartMmbGrdCd})
		if err := dbMmbNtryCartUpdate.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbGrdRnw-->Updates", err.Error())
			return false, "", ""
		}
	}

	return true, "", ""
}

// GetMmbGrdCd : 현재 소지중인 카드를 확인하여 회원정보 테이블의 회원등급코드와 회원가입카르텔 테이블의 카르텔 회원 등급코드를 계산하여 반환한다
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlcommon.MmbGrdCd
func GetMmbGrdCd(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiacommon.MmbGrdCd) {

	var ret bmlmafiacommon.MmbGrdCd
	cardGroup := []map[string]interface{}{}

	// A등급카드와 일반등급카드인 것만 그룹화함
	dbNftCrd := db.Select("nft_crd_dv_cd, COUNT(nft_crd_dv_cd) as cnt")
	dbNftCrd = dbNftCrd.Table("nft_crd")
	dbNftCrd = dbNftCrd.Where("cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd IN('NF00100001', 'NF00100003')", pMmbInfo.MmbRegId)
	dbNftCrd = dbNftCrd.Group("nft_crd_dv_cd")
	dbNftCrd = dbNftCrd.Scan(&cardGroup)
	if err := dbNftCrd.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetMmbGrdCd-->Scan", err.Error())
		return false, "", "", bmlmafiacommon.MmbGrdCd{}
	}

	var crdU, crdA, crdN int64
	for _, crdInfo := range cardGroup {
		grdCd := crdInfo["nft_crd_dv_cd"].(string)
		cnt := crdInfo["cnt"].(int64)

		switch grdCd {
		case "NF00100001": // Union
			crdU = cnt
		case "NF00100002": // A
			crdA = cnt
		case "NF00100003": // Normal
			crdN = cnt
		}
	}

	// 변경될 회원등급 가져옴
	dbMmbGrdInfo := db.Select("mmb_grd_cd")
	dbMmbGrdInfo = dbMmbGrdInfo.Table("mmb_grd_info")
	dbMmbGrdInfo = dbMmbGrdInfo.Where(`
	? BETWEEN unin_crd_hold_str_cnt AND unin_crd_hold_end_cnt
	OR ? BETWEEN a_crd_hold_str_cnt AND a_crd_hold_end_cnt
	OR ? BETWEEN gen_crd_hold_str_cnt AND gen_crd_hold_end_cnt
	`, crdU, crdA, crdN).Find(&ret).Order("srt_seq")
	if err := dbMmbGrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetMmbGrdCd-->dbMmbGrdInfo.Scan", err.Error())
		return false, "", "", bmlmafiacommon.MmbGrdCd{}
	}

	// 변경될 카르텔등급 가져옴
	dbCartGrdInfo := db.Select("cart_mmb_grd_cd")
	dbCartGrdInfo = dbCartGrdInfo.Table("cart_mmb_grd_info")
	dbCartGrdInfo = dbCartGrdInfo.Where(`
	? BETWEEN unin_crd_hold_str_cnt AND unin_crd_hold_end_cnt
	AND CASE WHEN ? > 0 THEN 4 ELSE ? END BETWEEN a_crd_hold_str_cnt AND a_crd_hold_end_cnt
	AND CASE WHEN ? > 0 THEN 4 ELSE ? END BETWEEN gen_crd_hold_str_cnt AND gen_crd_hold_end_cnt
	`, crdU, crdU, crdA, crdU, crdN).Scan(&ret)
	if err := dbCartGrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetMmbGrdCd-->dbCartGrdInfo.Scan", err.Error())
		return false, "", "", bmlmafiacommon.MmbGrdCd{}
	}

	return true, "", "", ret
}

// ApndFileRegUrl : 첨부파일등록URL요청정보
// @Summary :
// @Description :
// @Param : db *gorm.DB, pApndFileRegUrlReqInfo *bmlmafiacommon.ApndFileRegUrlReqInfo
// @Return : string, bool, string, string
func ApndFileRegUrl(db *gorm.DB, pApndFileRegUrlReqInfo *bmlmafiacommon.ApndFileRegUrlReqInfo) (bmlmafiacommon.ApndFileRegUrlReplyInfo, bool, string, string) {
	var (
		apndFileRegUrlReplyInfo bmlmafiacommon.ApndFileRegUrlReplyInfo
		bucketUrl               string
	)

	bucketUrl = useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile] + "/" + pApndFileRegUrlReqInfo.FileUpldCd + "/" + pApndFileRegUrlReqInfo.ApndFileDvCd

	resultFlag, uploadUrl := utility.AwsS3PresingnUpLoadFile(bucketUrl, pApndFileRegUrlReqInfo.ApndFileNm)
	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "ApndFileRegUrl->AwsS3PresingnUpLoadFile", "aws s3 파일 업로드 url 생성 오류")
		return apndFileRegUrlReplyInfo, false, "", ""
	}

	apndFileRegUrlReplyInfo.FileUrl = uploadUrl

	return apndFileRegUrlReplyInfo, true, "", ""
}

// function name : TrsnTrmsCommInqReqInfo
// @Summary : 가스수수료를 예측한다
// @Description :
// @Param db *gorm.DB, client web3.Client
// @Return bool, string, string, string
func TrsnTrmsCommInqReqInfo(db *gorm.DB, pTrsnTrmsCommInq *bmlmafiacommon.TrsnTrmsCommInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiacommon.TrsnTrmsCommInqReply) {

	var (
		value   = hexutil.EncodeUint64(0)
		data    = string(make([]byte, 0))
		to      common.Address
		wltAddr string
		ret     bmlmafiacommon.TrsnTrmsCommInqReply
	)

	// 회원 지갑에 맵핑된 업무지갑 가져옴
	wltSubQuery := db.Select("biz_wlt_reg_id").Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pTrsnTrmsCommInq.BlkchnDvCd, pTrsnTrmsCommInq.CoinTknCd)
	dbBizWltInfo := db.Select("wlt_addr").Table("biz_wlt").Where("blkchn_dv_cd = ? AND biz_wlt_reg_id = (?)", pTrsnTrmsCommInq.BlkchnDvCd, wltSubQuery).Take(&wltAddr)
	if err := dbBizWltInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbBizWltInfo.Take", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}

	if dbBizWltInfo.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbBizWltInfo.Take")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, dbBizWltInfo.RowsAffected)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}

	// from
	wltAddr = "0x" + wltAddr
	from := common.HexToAddress(wltAddr)

	prefixedAddr := pTrsnTrmsCommInq.RcvWltAddr
	if !strings.HasPrefix(prefixedAddr, "0x") {
		prefixedAddr = "0x" + prefixedAddr
	}
	receiveAddr := common.HexToAddress(prefixedAddr)

	// 입금대상자 회원정보 찾음
	var targetRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_wlt").Where("wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", prefixedAddr[2:], pTrsnTrmsCommInq.BlkchnDvCd, pTrsnTrmsCommInq.CoinTknCd).Scan(&targetRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbMmbInfo.Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}

	// 지갑주소를 가진 회원이 있는 경우 내부거래로 취급하여 수수료 "0" 반환하고 함수 종료
	if strings.Compare(targetRegId, "") != 0 {
		ret.TrmsComm = "0"
		return true, "", "", ret
	}

	switch pTrsnTrmsCommInq.CoinTknCd {
	case "BC00200002":
		// 코인전송
		value = hexutil.EncodeBig(big.NewInt(1))

		// 코인 전송시 to
		to = receiveAddr

	case "BC00200003":
		// 토큰전송

		var smctrtInfo map[string]interface{}
		dbSmctrtInfo := db.Select("smctrt_addr, com_cd_nm, refn_value_1")
		dbSmctrtInfo = dbSmctrtInfo.Table("smctrt_info si")
		dbSmctrtInfo = dbSmctrtInfo.Joins("JOIN com_cd_info ccm ON si.smctrt_cd = ccm.com_cd")
		dbSmctrtInfo = dbSmctrtInfo.Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001' AND smctrt_nm = 'Mafia20'")
		dbSmctrtInfo = dbSmctrtInfo.Scan(&smctrtInfo)
		if err := dbSmctrtInfo.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->Scan", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		smctrtAddr, ok := smctrtInfo["smctrt_addr"].(string)
		if !ok {
			utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->smctrtAddr", "'smctrt_addr' interface타입을 string으로 변환에 실패했습니다.")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, ok)
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		comCdNm, ok := smctrtInfo["com_cd_nm"].(string)
		if !ok {
			utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->com_cd_nm", "'com_cd_nm' interface타입을 string으로 변환에 실패했습니다.")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, ok)
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		abiName, ok := smctrtInfo["refn_value_1"].(string)
		if !ok {
			utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->refn_value_1", "'refn_value_1' interface타입을 string으로 변환에 실패했습니다.")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, ok)
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		var funcName string
		switch comCdNm {
		case "ERC20":
			funcName = "transfer"
			// funcName = "transferFrom"
		case "ERC1155":
			funcName = "safeTransferFrom"
		}

		abiPath := filepath.Join(smctrtAddr, abiName)
		abi, err := klaytnsdkutility.GetAbi(abiPath)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->GetAbi", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		input, errMsg := klaytnsdkutility.GetInputData(abi, funcName, receiveAddr, big.NewInt(1))
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->GetInputData", errMsg)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, errMsg)
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		data = hexutil.Encode(input)

		// 컨트랙트의 함수를 호출해야하므로 to는 스마트 컨트랙트 주소로 설정
		to = common.HexToAddress(smctrtAddr)
	}

	msg := map[string]interface{}{
		"From":  from,
		"To":    to,
		"Value": value,
		"Data":  data,
	}

	out, err := klaytnsdkservice.GetEstimateGas(msg, client)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->GetEstimateGas", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}
	ret.TrmsComm = out

	return true, "", "", ret
}

// MmbInfoInq : 회원정보조회
// @Summary : MAF_098, MAF_098-1
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbInfoReq *bmlmafiacommon.MmbInfoReq) (bool, string, string, bmlmafiacommon.MmbInfoReply) {
	var (
		mmbInfoReply  bmlmafiacommon.MmbInfoReply
		actInfoRlseYn string
	)

	db.Select("act_info_rlse_yn").Table("mmb_info").Where("mmb_no = ?", pMmbInfoReq.InqMmbNo).Find(&actInfoRlseYn)

	switch actInfoRlseYn {

	case "Y":
		if len(pMmbInfoReq.CartNo) > 0 {
			subQuery1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pMmbInfoReq.InqMmbNo)
			subQuery2 := db.Select("COUNT(cp.cart_post_reg_id)").Table("(SELECT cart_reg_id FROM cart WHERE cart_no = ?) as c", pMmbInfoReq.CartNo)
			subQuery2 = subQuery2.Joins("INNER JOIN cart_brd cb ON c.cart_reg_id = cb.cart_reg_id")
			subQuery2 = subQuery2.Joins("INNER JOIN cart_post cp ON cb.cart_brd_reg_id = cp.cart_brd_reg_id AND cp.mmb_reg_id = (?)", subQuery1)
			dbMmbInfo := db.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, IFNULL(mi.st_msg, '') as st_msg, IFNULL(mnc.vist_tcnt, 0) as vist_tcnt, (?) AS cart_post_cnt", subQuery2).Table("mmb_info mi")
			dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id")
			dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
			dbMmbInfo = dbMmbInfo.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id and mnc.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pMmbInfoReq.CartNo)
			dbMmbInfo = dbMmbInfo.Where("mi.mmb_reg_id = (?)", subQuery1)

			if err := dbMmbInfo.Find(&mmbInfoReply.MmbBasicInfo).Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", dbMmbInfo.Error.Error())
				return false, "", "", bmlmafiacommon.MmbInfoReply{}
			}

			subQuery3 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
			dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
			dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery3)
			dbCncrnSphr = dbCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = (?)", subQuery1)
			dbCncrnSphr = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList)
			if dbCncrnSphr.Error != nil {
				utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfo-->Select", dbCncrnSphr.Error.Error())
				return false, "", "", bmlmafiacommon.MmbInfoReply{}
			}
			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if mmbInfoReply.CncrnSphrList == nil {
				mmbInfoReply.CncrnSphrList = make([]bmlmafiacommon.CncrnSphrList, 0)
			}

		} else if len(pMmbInfoReq.CartNo) == 0 {
			subQuery1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pMmbInfoReq.InqMmbNo)
			dbMmbInfo := db.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, IFNULL(mi.st_msg, '') as st_msg").Table("mmb_info mi")
			dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id AND mi.mmb_reg_id = (?)", subQuery1)
			dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
			dbMmbInfo = dbMmbInfo.Where("mi.mmb_reg_id = (?)", subQuery1)

			if err := dbMmbInfo.Find(&mmbInfoReply.MmbBasicInfo).Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", dbMmbInfo.Error.Error())
				return false, "", "", bmlmafiacommon.MmbInfoReply{}
			}

			subQuery3 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
			dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
			dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery3)
			dbCncrnSphr = dbCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = (?)", subQuery1)
			dbCncrnSphr = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList)
			if dbCncrnSphr.Error != nil {
				utility.PrintLog(bcncommon.SystemLogError, "MmbInfoInq-->Select", dbCncrnSphr.Error.Error())
				return false, "", "", bmlmafiacommon.MmbInfoReply{}
			}
			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if mmbInfoReply.CncrnSphrList == nil {
				mmbInfoReply.CncrnSphrList = make([]bmlmafiacommon.CncrnSphrList, 0)
			}
		}
	case "N":
		subQuery1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pMmbInfoReq.InqMmbNo)
		dbMmbInfo := db.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, IFNULL(mi.st_msg, '') as st_msg").Table("mmb_info mi")
		dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id")
		dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
		dbMmbInfo = dbMmbInfo.Where("mi.mmb_reg_id = (?)", subQuery1)
		//dbMmbInfo = dbMmbInfo.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id and mnc.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pMmbInfoReq.CartNo)

		if err := dbMmbInfo.Find(&mmbInfoReply.MmbBasicInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", dbMmbInfo.Error.Error())
			return false, "", "", bmlmafiacommon.MmbInfoReply{}
		}

		subQuery3 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
		dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
		dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery3)
		dbCncrnSphr = dbCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = (?)", subQuery1)
		dbCncrnSphr = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList)
		if dbCncrnSphr.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfo-->Select", dbCncrnSphr.Error.Error())
			return false, "", "", bmlmafiacommon.MmbInfoReply{}
		}
		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if mmbInfoReply.CncrnSphrList == nil {
			mmbInfoReply.CncrnSphrList = make([]bmlmafiacommon.CncrnSphrList, 0)
		}

	}

	return true, "", "", mmbInfoReply
}

// MmbNtryCartListInq : 회원가입카르텔목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbNtryCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbNtryCartListReq *bmlmafiacommon.MmbNtryCartListReq) (bool, string, string, bmlmafiacommon.MmbNtryCartListReply) {
	var mmbNtryCartListReply bmlmafiacommon.MmbNtryCartListReply

	offset := (pMmbNtryCartListReq.PageNo - 1) * pMmbNtryCartListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pMmbNtryCartListReq.PageNo, PageSize: pMmbNtryCartListReq.Pagerecnum, Sort: "mnc.ntry_aprdt ASC"}
	subQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pMmbNtryCartListReq.InqMmbNo)
	db.Select("mnc.cart_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("mnc.mmb_reg_id = (?)", subQuery).Count(&pageInfo.TotalRows)

	dbMmbNtryCartList := db.Scopes(utility.Paginate(&pageInfo))
	dbMmbNtryCartList = dbMmbNtryCartList.Select("c.cart_no, c.cart_nm, ci.img_logic_path").Table("cart c").Joins("INNER JOIN cart_img ci ON ci.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
	dbMmbNtryCartList = dbMmbNtryCartList.Joins("INNER JOIN mmb_ntry_cart mnc ON mnc.cart_reg_id = c.cart_reg_id AND mnc.mmb_reg_id = (?) AND mnc.cart_ntry_st_cd = 'CA00300004'", subQuery)
	dbMmbNtryCartList = dbMmbNtryCartList.Scan(&mmbNtryCartListReply.CartSrchRslt)

	if dbMmbNtryCartList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbNtryCartListInq-->Select", dbMmbNtryCartList.Error.Error())
		return false, "", "", bmlmafiacommon.MmbNtryCartListReply{}
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbNtryCartListInq-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiacommon.MmbNtryCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if mmbNtryCartListReply.CartSrchRslt == nil {
		mmbNtryCartListReply.CartSrchRslt = make([]bmlmafiacommon.CartSrchRslt, 0)
	}

	mmbNtryCartListReply.PageInfo.BefPage = pageInfo.PrevPage
	mmbNtryCartListReply.PageInfo.NextPage = pageInfo.NextPage
	mmbNtryCartListReply.PageInfo.Page = pageInfo.Page
	mmbNtryCartListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
	mmbNtryCartListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return true, "", "", mmbNtryCartListReply
}

// FrndAdd : 친구추가
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FrndAdd(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndAddInfoReq *bmlmafiacommon.FrndAddInfoReq) (bool, string, string) {

	var (
		FrndRegId string
	)

	// 친구의 회원등록ID
	dbFrndId := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pFrndAddInfoReq.FrndMmbNo)

	if err := dbFrndId.Find(&FrndRegId).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbFrndId-->ReadyForReturn", dbFrndId.Error.Error())
		return false, "", ""
	}

	// 알림여부
	notcYn := strings.ToUpper(strings.TrimSpace(pFrndAddInfoReq.NotcYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(notcYn, "Y") != 0 && strings.Compare(notcYn, "N") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "FrndAdd-->Update", "'notcYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다."
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	// 친구추가
	FrndAdd := dbmlmafiamem.MmbFrnd{
		MmbRegId:     pMmbInfo.MmbRegId,
		MmbFrndRegId: FrndRegId,
		NotcYn:       notcYn,
		Regdt:        srvrTime,
	}

	if err := db.Create(&FrndAdd).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "FrndAdd-->Create", err.Error())
		return false, "", ""
	}

	return true, "", ""
}

// FrndDel : 친구삭제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FrndDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndDelInfoReq *bmlmafiacommon.FrndDelInfoReq) (bool, string, string) {

	subQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pFrndDelInfoReq.FrndMmbNo)
	dbFrndDel := db.Where("mmb_reg_id = ? AND mmb_frnd_reg_id = (?)", pMmbInfo.MmbRegId, subQuery).Delete(dbmlmafiamem.MmbFrnd{})

	// 에러
	if dbFrndDel.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "FrndDel-->Delete", dbFrndDel.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// MmbBlk : 회원차단
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbBlk(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbBlkInfoReq *bmlmafiacommon.MmbBlkInfoReq) (bool, string, string) {

	var (
		BlkRegId string
	)

	// 차단할 회원의 등록ID
	dbBlkRegId := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pMmbBlkInfoReq.BlkMmbNo)

	if err := dbBlkRegId.Find(&BlkRegId).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbBlkRegId-->ReadyForReturn", dbBlkRegId.Error.Error())
		return false, "", ""
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	// 회원차단
	MmbBlk := dbmlmafiamem.MmbBlk{
		MmbRegId:    pMmbInfo.MmbRegId,
		BlkMmbRegId: BlkRegId,
		Blkfrddt:    srvrTime,
	}

	if err := db.Create(&MmbBlk).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbBlk-->Create", err.Error())
		return false, "", ""
	}

	return true, "", ""
}

// FrndNpotNotcSettp : 친구새글알림설정
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FrndNpotNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndNpotNotcReq *bmlmafiacommon.FrndNpotNotcReq) (bool, string, string) {

	// 알림여부
	notcYn := strings.ToUpper(strings.TrimSpace(pFrndNpotNotcReq.NotcYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(notcYn, "Y") != 0 && strings.Compare(notcYn, "N") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "FrndNpotNotcSettp-->Update", "'notcYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다."
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	dbFrndNpotNotc := db.Model(&dbmlmafiamem.MmbFrnd{})
	dbFrndNpotNotc = dbFrndNpotNotc.Where("mmb_reg_id = ? AND mmb_frnd_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?)", pMmbInfo.MmbRegId, pFrndNpotNotcReq.FrndMmbNo)
	dbFrndNpotNotc = dbFrndNpotNotc.Updates(map[string]interface{}{
		"notc_yn": notcYn,
		"moddt":   srvrTime,
	})

	// 에러
	if dbFrndNpotNotc.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "FrndNpotNotcSettp-->Update", dbFrndNpotNotc.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// AppVerInq : 앱버전조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func AppVerInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pFrndNpotNotcReq *bmlmafiacommon.AppVerInfoReq) (bool, string, string, bmlmafiacommon.AppVerInfoReply) {
	var (
		VrInfo    dbmlcommon.ComCdInfo
		SrvAppVer string
	)

	// 사용중인 최신 서버앱버전
	subQuery1 := db.Select("mble_os_cd").Table("mmb_dvic").Where("udid = ?", pWebAppTokenInfo.TokenUDID)
	dbSrvAppVer := db.Select("avi.app_ver").Table("app_ver_info avi")
	dbSrvAppVer = dbSrvAppVer.Joins("INNER JOIN mmb_dvic md ON md.mble_os_cd = avi.mble_os_cd AND md.mble_os_cd = (?) AND avi.app_ver_st_cd = 'AP00200002'", subQuery1)
	dbSrvAppVer = dbSrvAppVer.Where("md.mmb_reg_id = ?", pMmbInfo.MmbRegId).Order("avi.app_ver DESC LIMIT 1").Find(&SrvAppVer)
	// 에러
	if dbSrvAppVer.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbSrvAppVer-->Select", dbSrvAppVer.Error.Error())
		return false, "", "", bmlmafiacommon.AppVerInfoReply{}
	}

	// 업데이트 코드
	subQuery2 := db.Select("com_cd, refn_value_1").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'AP003' AND cci.use_yn = 'Y'")
	dbUpdtCd := db.Select("cc.com_cd, cc.refn_value_1").Table("(?) AS cc", subQuery2)
	dbUpdtCd = dbUpdtCd.Joins("INNER JOIN app_ver_info avi ON cc.com_cd = avi.update_cd").Where("avi.app_ver = ? AND avi.mble_os_cd = (?)", pFrndNpotNotcReq.AppVer, subQuery1)
	row := dbUpdtCd.Row()

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbUpdtCd-->Row", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiacommon.AppVerInfoReply{}
	}

	err := row.Scan(&VrInfo.ComCd, &VrInfo.RefnValue1)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbUpdtCd-->Scan", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiacommon.AppVerInfoReply{}
	}

	if strings.Compare(pFrndNpotNotcReq.AppVer, SrvAppVer) == 0 {

		res := bmlmafiacommon.AppVerInfoReply{
			UpdateCd:  VrInfo.ComCd,
			UpdateMsg: VrInfo.RefnValue1,
		}

		return true, "", "", res

	} else if strings.Compare(pFrndNpotNotcReq.AppVer, SrvAppVer) < 0 {

		res := bmlmafiacommon.AppVerInfoReply{
			UpdateCd:  VrInfo.ComCd,
			UpdateMsg: VrInfo.RefnValue1,
			UpdateUrl: "",
		}

		return true, "", "", res

	}
	return true, "", "", bmlmafiacommon.AppVerInfoReply{}
}
