package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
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
func AdmnLgn(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartRegReq *bmlmafiamnglgn.LgnReqInfo) (bmlmafiamnglgn.LgnReplyInfo, bool, string, string) {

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
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcncommon.E000100001, bcncommon.E000100001Msg)
		return lgnReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if len(admnInfo.AdmnRegId) == 0 {
		return lgnReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 토큰 생성
	token, encToken, resultVal, errCd, errMsg := utility.MakeMngToken(admnInfo.AdmnNo, admnInfo.AdmnRegId, pCartRegReq.CntnIp, admnInfo.AuthGrpCd)
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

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
func FstLgnPwdChg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMngTokenInfo bmlmafiamngcommon.MngTokenInfo, pFstLgnPwdChgReqInfo *bmlmafiamnglgn.FstLgnPwdChgReqInfo) (bmlmafiamnglgn.FstLgnPwdChgReplyInfo, bool, string, string) {

	var (
		fstLgnPwdChgReplyInfo bmlmafiamnglgn.FstLgnPwdChgReplyInfo
		nowAdmPwd             string // 현재 비밀번호
	)

	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	// 현재 비밀번호
	d1 := db.Select(`lgn_pwd`).Table(`admn_info`).Where(`admn_no = ?`, pFstLgnPwdChgReqInfo.AdmnNo)
	err := d1.Find(&nowAdmPwd).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FstLgnPwdChg-->nowAdmPwd-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000200001, err.Error())
		return bmlmafiamnglgn.FstLgnPwdChgReplyInfo{}, false, bcnmafiamngcommon.ME000200001, bcnmafiamngcommon.ME000200001Msg
	}

	// 입력한 현재 비밀번호와 db상 비밀번호가 같은지 체크
	if utility.MakeHash(pFstLgnPwdChgReqInfo.CurPwd) == nowAdmPwd {

		// 변경 비밀번호화 입력한 현재 비밀번호가 같은지 체크
		if pFstLgnPwdChgReqInfo.CurPwd == pFstLgnPwdChgReqInfo.ChgPwd {

			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, "FstLgnPwdChg-->CurPwd==ChgPwd-->Check ")
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, bcnmafiamngcommon.ME000200002)
			return bmlmafiamnglgn.FstLgnPwdChgReplyInfo{}, false, bcnmafiamngcommon.ME000200002, bcnmafiamngcommon.ME000200002Msg

		} else {

			// 변경 비밀번호화 변경 비밀번호 확인 값이 같은지 체크
			if pFstLgnPwdChgReqInfo.ChgPwd == pFstLgnPwdChgReqInfo.ChgCnfmPwd {

				// 현재 비밀번호와 같다면 비밀번호 변경
				pwdChg := db.Table(`admn_info`).Where(`admn_no = ?`, pFstLgnPwdChgReqInfo.AdmnNo)
				err = pwdChg.Updates(map[string]interface{}{
					"lgn_pwd":    utility.MakeHash(pFstLgnPwdChgReqInfo.ChgPwd),
					"admn_st_cd": "MG00100003",
					"moddt":      srvrTime,
					"modifr":     pMngTokenInfo.TokenAdmnRegId,
				}).Error
				if err != nil {
					utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, "FstLgnPwdChg-->Update", err.Error())
					utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, bcnmafiamngcommon.ME000200003, err.Error())
					return bmlmafiamnglgn.FstLgnPwdChgReplyInfo{}, false, bcnmafiamngcommon.ME000200003, bcnmafiamngcommon.ME000200003Msg
				}
			} else {
				utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, "FstLgnPwdChg-->ChgPwd == ChgCnfmPwd-->Check")
				utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, bcnmafiamngcommon.ME000200004)
				return bmlmafiamnglgn.FstLgnPwdChgReplyInfo{}, false, bcnmafiamngcommon.ME000200004, bcnmafiamngcommon.ME000200004Msg
			}
		}
	} else {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, "FstLgnPwdChg-->CurPwd == nowAdmPwd-->Check")
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, bcnmafiamngcommon.ME000200005)
		return bmlmafiamnglgn.FstLgnPwdChgReplyInfo{}, false, bcnmafiamngcommon.ME000200005, bcnmafiamngcommon.ME000200005Msg
	}

	// 세션토큰 생성
	token, encToken, resultVal, errCd, errMsg := utility.MakeMngToken(pMngTokenInfo.TokenAdmnNo, pMngTokenInfo.TokenAdmnRegId, pMngTokenInfo.TokenAdmnCntnIp, pMngTokenInfo.TokenAuthGrpCd)
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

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
	err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
	if err != nil {
		return fstLgnPwdChgReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	fstLgnPwdChgReplyInfo.SessTkn = encToken

	return fstLgnPwdChgReplyInfo, true, "", ""
}

// AdmnLgout : 관리자 로그아웃
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamnglgn.LgnReqInfo
// @Return bmlmafiamnglgn.LgnReplyInfo, bool, string, string
func AdmnLgout(pAdmnInfo bmlmafiamnglgn.AdmnInfo, pAdmnLgoutReqInfo *bmlmafiamnglgn.AdmnLgoutReqInfo, pTokenKey string) (bool, string, string) {

	var (
		rClient utility.RedisClient
	)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 앱세션토큰삭제 레디스
	err := rClient.DelKey(pTokenKey)
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "AdmnLgout-->DelToken", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, bcnmafiamngcommon.ME000200006, err.Error())
		return false, bcnmafiamngcommon.ME000200006, bcnmafiamngcommon.ME000200006Msg
	}

	return true, "", ""
}
