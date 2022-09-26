package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strings"
)

func init() {
}

// AdmnLgn : 관리자 로그인
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamnglgn.LgnReqInfo
// @Return bmlmafiamnglgn.LgnReplyInfo, bool, string, string
func AdmnLgn(db *gorm.DB, pCartRegReq *bmlmafiamnglgn.LgnReqInfo) (bmlmafiamnglgn.LgnReplyInfo, bool, string, string) {

	var (
		admnInfo     bmlmafiamnglgn.AdmnInfo
		lgnReplyInfo bmlmafiamnglgn.LgnReplyInfo
	)

	// 회원상태코드 : 가입완료
	dAdmnInfo := db.Select(`
			admn_reg_id, 
			admn_no, 
			admn_nm, 
			lgn_id, 
			lgn_pwd, 
			admn_st_cd, 
			eml, 
			cphone_no, 
			nrst_condt,
			'MG00200001' as auth_grp_cd
			`)
	dAdmnInfo = dAdmnInfo.Table(`(SELECT
					admn_reg_id, 
					admn_no, 
					admn_nm, 
					lgn_id, 
					lgn_pwd, 
					admn_st_cd, 
					eml, 
					cphone_no, 
					nrst_condt
		FROM admn_info
		WHERE lgn_id = ?
		AND lgn_pwd = ?
		AND admn_st_cd in ('MG00100002', 'MG00100003')) ai`, pCartRegReq.AdmnId, utility.MakeHash(pCartRegReq.AdmnPwd))
	dAdmnInfo = dAdmnInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MG001' AND use_yn = 'Y') cc1 ON cc1.com_cd = ai.admn_st_cd")
	dAdmnInfo = dAdmnInfo.Where("ai.lgn_pwd = ?", utility.MakeHash(pCartRegReq.AdmnPwd))

	// 관리자 정보 검색
	if err := dAdmnInfo.Find(&admnInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcncommon.E000100001, bcncommon.E000100001Msg)
		return lgnReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if len(admnInfo.AdmnRegId) == 0 {
		return lgnReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 토큰 생성
	token, encToken, resultVal, errCd, errMsg := utility.MakeMngToken(db, admnInfo.AdmnNo, admnInfo.AdmnRegId, pCartRegReq.CntnIp, admnInfo.AuthGrpCd)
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
		return lgnReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	lgnReplyInfo.AdmnNo = admnInfo.AdmnNo
	lgnReplyInfo.SessTkn = encToken

	if strings.Compare(admnInfo.AdmnStCd, "MG00100002") == 0 {
		lgnReplyInfo.FstLgnYn = "Y"
	} else {
		lgnReplyInfo.FstLgnYn = "N"
	}

	return lgnReplyInfo, true, "", ""
}

// FstLgnPwdChg : 최초 관리자 로그인 비밀번호 변경
// @Summary :
// @Description :
// @Param db *gorm.DB, pFstLgnPwdChgReqInfo *bmlmafiamnglgn.FstLgnPwdChgReqInfo
// @Return bmlmafiamnglgn.FstLgnPwdChgReplyInfo, bool, string, string
func FstLgnPwdChg(db *gorm.DB, pFstLgnPwdChgReqInfo *bmlmafiamnglgn.FstLgnPwdChgReqInfo) (bmlmafiamnglgn.FstLgnPwdChgReplyInfo, bool, string, string) {

	var (
		fstLgnPwdChgReplyInfo bmlmafiamnglgn.FstLgnPwdChgReplyInfo
	)

	// 현재 비밀번호화 같은지 체크

	// 변경 비밀번호화 변경 비밀번호 확인 값이 같은지 체크

	// 현재 비밀번호와 같다면 비밂번호 변경

	// 세션토큰 생성

	return fstLgnPwdChgReplyInfo, true, "", ""
}
