package bizmafiaservice

import (
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiawlt "bcapi/com/bizconst/mafia/wlt"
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
			DvicStCd: "DV00200001",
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
					mi.stk_notc_yn,
					mi.all_coment_notc_yn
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
					stk_notc_yn,
					all_coment_notc_yn
		FROM mmb_info
		WHERE mmb_reg_id = ?) mi`, pTokenMmbRegID)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")
		dMmbInfo = dMmbInfo.Where("mi.mmb_no = ?", pMmbNo)

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartReg-->mmbInfo", err.Error())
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
					mi.stk_notc_yn,
					mi.all_coment_notc_yn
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
					stk_notc_yn,
					all_coment_notc_yn
		FROM mmb_info
		WHERE mmb_reg_id = ?) mi`, pTokenMmbRegID)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartReg-->mmbInfo", err.Error())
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
					mi.stk_notc_yn,
					mi.all_coment_notc_yn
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
					stk_notc_yn,
					all_coment_notc_yn
		FROM mmb_info
		WHERE mmb_no = ?) mi`, pMmbNo)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartReg-->mmbInfo", err.Error())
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
	dbMmbGrdInfo = dbMmbGrdInfo.Table("mmb_grd_info mgi")
	dbMmbGrdInfo = dbMmbGrdInfo.Where(`
	? BETWEEN unin_crd_hold_str_cnt AND unin_crd_hold_end_cnt
	AND CASE WHEN ? > 0 THEN 4 ELSE ? END BETWEEN a_crd_hold_str_cnt AND a_crd_hold_end_cnt
	AND CASE WHEN ? > 0 THEN 4 ELSE ? END BETWEEN gen_crd_hold_str_cnt AND gen_crd_hold_end_cnt
	`, crdU, crdU, crdA, crdU, crdN).Scan(&ret)
	if err := dbMmbGrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetMmbGrdCd-->dbMmbGrdInfo.Scan", err.Error())
		return false, "", "", bmlmafiacommon.MmbGrdCd{}
	}

	// 변경될 카르텔등급 가져옴
	dbCartGrdInfo := db.Select("cart_mmb_grd_cd")
	dbCartGrdInfo = dbCartGrdInfo.Table("cart_mmb_grd_info cmgi")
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

	//bucketUrl = useConfig.AwsInfoBucketName[bcnmafiacommon.MafiaBucketFile] + "/" + pApndFileRegUrlReqInfo.FileUpldCd + "/" + pApndFileRegUrlReqInfo.ApndFileDvCd
	bucketUrl = useConfig.AwsInfoBucketName[1] + "/" + pApndFileRegUrlReqInfo.FileUpldCd + "/" + pApndFileRegUrlReqInfo.ApndFileDvCd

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
func TrsnTrmsCommInqReqInfo(db *gorm.DB, pTrsnTrmsCommInq *bmlmafiacommon.TrsnTrmsCommInq, client web3.Client) (bool, string, string, bmlmafiacommon.TrsnTrmsCommInqReply) {

	var (
		value   = hexutil.EncodeUint64(0)
		data    = string(make([]byte, 0))
		to      common.Address
		wltAddr string
		ret     bmlmafiacommon.TrsnTrmsCommInqReply
	)

	// from
	wltAddr = bcnmafiawlt.MasterAccounts[0]
	from := common.HexToAddress(wltAddr)

	prefixedAddr := pTrsnTrmsCommInq.RcvWltAddr
	if !strings.HasPrefix(prefixedAddr, "0x") {
		prefixedAddr = "0x" + prefixedAddr
	}
	receiveAddr := common.HexToAddress(prefixedAddr)

	switch pTrsnTrmsCommInq.CoinTknCd {
	case "BC00200002":
		// 코인전송
		value = hexutil.EncodeBig(big.NewInt(1))

		// 코인 전송시 to
		to = receiveAddr

	case "BC00200003":
		// 토큰전송

		// 입금대상자 회원정보 찾음
		var targetRegId string
		dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_wlt").Where("wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", prefixedAddr[2:], pTrsnTrmsCommInq.BlkchnDvCd, pTrsnTrmsCommInq.CoinTknCd).Scan(&targetRegId)
		if err := dbMmbInfo.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbMmbInfo.Scan", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		// 지갑주소를 가진 회원이 있는 경우 내부거래로 취급하여 수수료 "0" 반환하고 함수 종료
		if targetRegId != "" {
			ret.TrmsComm = "0"
			return true, "", "", ret
		}

		var smctrtInfo map[string]interface{}
		dbSmctrtInfo := db.Select("smctrt_addr, com_cd_nm")
		dbSmctrtInfo = dbSmctrtInfo.Table("smctrt_info si")
		dbSmctrtInfo = dbSmctrtInfo.Joins("JOIN com_cd_info ccm ON si.smctrt_cd = ccm.com_cd")
		dbSmctrtInfo = dbSmctrtInfo.Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'")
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

		var funcName string
		switch comCdNm {
		case "ERC20":
			funcName = "transfer"
			// funcName = "transferFrom"
		case "ERC1155":
			funcName = "safeTransferFrom"
		}

		abiMap := klaytnsdkservice.GetAbiMap()
		input, errMsg := klaytnsdkutility.GetInputData(abiMap[comCdNm], funcName, receiveAddr, big.NewInt(1))
		if errMsg != "" {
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
