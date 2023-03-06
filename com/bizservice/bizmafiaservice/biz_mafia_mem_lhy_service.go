package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

// IdPwdLogn : ID/PWD 로그인
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosTgtrInqReq *bmlmafiacart.CartUndbosTgtrInqReq
// @Return bmlmafiacart.CartUndbosTgtrInqReply, bool, string, string
func IdPwdLogn(db *gorm.DB, pTokenKey string, pTokenInfo bmlmafiacommon.WebAppTokenInfo, pLgnReq *bmlmafiamem.LgnReq) (bmlmafiamem.LgnReply, bool, string, string) {
	var (
		lgnID         string = ""
		mmbInfo       bmlmafiamem.MmbInfo
		lgnReplyReply bmlmafiamem.LgnReply // ID/PWD 로그인 회신 정보
	)

	lgnID = pLgnReq.LgnId
	lgnPwdHash := utility.MakeHash(pLgnReq.LgnPwd)

	// 회원 정보 조회
	if len(pLgnReq.LgnId) > 0 && len(pLgnReq.LgnPwd) > 0 && len(lgnID) > 0 && len(lgnPwdHash) > 0 {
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
						mi.lgn_pwd,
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
						lgn_pwd,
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
			WHERE eml = ? and lgn_pwd = ?) mi`, lgnID, lgnPwdHash)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(lgnID, bcncommon.SystemLogError, "IdPwdLogn-->mmbInfo", err.Error())
			return lgnReplyReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 토큰키 삭제
		rClient := utility.RedisInit()
		err := rClient.DelKey(pTokenKey)
		if err != nil {
			utility.PrintLog(lgnID, bcncommon.SystemLogError, "IdPwdLogn-->delete pTokenKey", pTokenKey)
			return lgnReplyReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		newWebAppTokenInfo := bmlmafiacommon.WebAppTokenInfo{
			TokenType:         "p",                       // pTknType(토큰타입), --> Public(b) : 최초 접속,  Private(p) : 로그인, Security(s) : 보안 적용
			TokenCntnDvCd:     pTokenInfo.TokenCntnDvCd,  // pCntnDvCd(접속구분코드)
			TokenMmbSocCertCd: "",                        // 소셜인증코드
			TokenMmbNo:        mmbInfo.MmbNo,             // pMmbNo(회원번호)
			TokenMmbRegID:     mmbInfo.MmbRegId,          // pMmbRegID(회원등록ID)
			TokenMmbStCd:      mmbInfo.MmbStCd,           // 회원상태코드
			TokenMmbCntnIP:    pTokenInfo.TokenMmbCntnIP, // pMmbCntnIP(회원접속IP)
			TokenUDID:         pTokenInfo.TokenUDID,      // pUDID(앱UDID)
			TokenMbleOsCd:     pTokenInfo.TokenMbleOsCd,
			TokenCphoneNo:     pTokenInfo.TokenCphoneNo,
			TokenTimeStamp:    pTokenInfo.TokenTimeStamp,
			TokenTimeGap:      pTokenInfo.TokenTimeGap,
		}

		token, encToken, sessHr, resultVal, errCd, errMsg := utility.MakeToken(
			newWebAppTokenInfo.TokenType,
			newWebAppTokenInfo.TokenCntnDvCd,
			newWebAppTokenInfo.TokenMmbSocCertCd,
			newWebAppTokenInfo.TokenMmbNo,
			newWebAppTokenInfo.TokenMmbRegID,
			newWebAppTokenInfo.TokenMmbCntnIP,
			newWebAppTokenInfo.TokenUDID,
			newWebAppTokenInfo.TokenMbleOsCd,
			newWebAppTokenInfo.TokenCphoneNo,
		)
		if resultVal != true {
			utility.PrintLog(lgnID, bcncommon.SystemLogError, "IdPwdLogn-->MakeToken->token", token)
			utility.PrintLog(lgnID, bcncommon.SystemLogError, "IdPwdLogn-->MakeToken->errCd", errCd)
			utility.PrintLog(lgnID, bcncommon.SystemLogError, "IdPwdLogn-->MakeToken->errMsg", errMsg)
			return lgnReplyReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 토큰 저장
		newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
			TokenInfo:       token,
			RsaPrivateKey:   "",
			RsaPublicKey:    "",
			AppRsaPublicKey: "",
			SessionAesKey:   "",
			CurCntnHr:       sessHr,
		}
		err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
		if err != nil {
			utility.PrintLog(lgnID, bcncommon.SystemLogError, "IdPwdLogn-->RedisTokenInfo", newRedisTokenInfo)
			return lgnReplyReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		lgnReplyReply.SessTkn = encToken
		lgnReplyReply.MmbNo = mmbInfo.MmbNo
		lgnReplyReply.GoglOtimpRegYn = mmbInfo.GoglOtimpKy

	} else {
		utility.PrintLog(lgnID, bcncommon.SystemLogError, "IdPwdLogn-->lgnPwdHash", lgnPwdHash)
		return lgnReplyReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return lgnReplyReply, true, "", ""
}
