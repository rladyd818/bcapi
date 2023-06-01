package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	dbmlmafiamng "bcapi/database/dbmodels/mafia/mng"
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
func AdmnLgn(db *gorm.DB, pRequest *bmlmafiamnglgn.LgnReqInfo) (bmlmafiamnglgn.LgnReplyInfo, bool, string, string) {

	var (
		admnInfo     bmlmafiamnglgn.AdmnInfo
		lgnReplyInfo bmlmafiamnglgn.LgnReplyInfo
		adminInfo    dbmlmafiamng.AdmnInfo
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
		AND admn_st_cd in ('MG00100002', 'MG00100003')) ai`, pRequest.AdmnId, utility.MakeHash(pRequest.AdmnPwd))
	dAdmnInfo = dAdmnInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MG001' AND use_yn = 'Y') cc1 ON cc1.com_cd = ai.admn_st_cd")
	dAdmnInfo = dAdmnInfo.Where("ai.lgn_pwd = ?", utility.MakeHash(pRequest.AdmnPwd))

	// 관리자 정보 검색
	if err := dAdmnInfo.Find(&admnInfo).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetAdmnInfo-->AdmnInfo", err.Error())
		utility.PrintLog(nil, bcncommon.SystemLogError, bcncommon.E000100001, bcncommon.E000100001Msg)
		return lgnReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if len(admnInfo.AdmnRegId) == 0 {
		return lgnReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 토큰 생성
	token, encToken, resultVal, errCd, errMsg := utility.MakeMngToken(db, admnInfo.AdmnNo, admnInfo.AdmnRegId, pRequest.CntnIp, admnInfo.AuthGrpCd)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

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

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 마지막 접속시간 업데이트
	err = tx.Model(&adminInfo).Where("lgn_id = ?", pRequest.AdmnId).Update("nrst_condt", srvrTime).Error
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, bcncommon.E000100001, bcncommon.E000100001Msg)
		return lgnReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 관리자 접속로그 생성
	cartImg := dbmlmafiamng.AdmnCntnLog{
		AdmnRegId: admnInfo.AdmnRegId,
		CntnHr:    srvrTime,
		AdmnLogCd: "MG00400001",
	}

	if err := tx.Create(&cartImg).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, bcncommon.E000100001, bcncommon.E000100001Msg)
		tx.Rollback()
		return lgnReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 최초 로그인 여부 회신
	if strings.Compare(admnInfo.AdmnStCd, "MG00100002") == 0 {
		lgnReplyInfo.FstLgnYn = "Y"
	} else if strings.Compare(admnInfo.AdmnStCd, "MG00100003") == 0 {
		lgnReplyInfo.FstLgnYn = "N"
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		return lgnReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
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
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "FstLgnPwdChg-->nowAdmPwd-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000200001, err.Error())
		return bmlmafiamnglgn.FstLgnPwdChgReplyInfo{}, false, bcnmafiamngcommon.ME000200001, bcnmafiamngcommon.ME000200001Msg
	}

	// 입력한 현재 비밀번호와 db상 비밀번호가 같은지 체크
	if utility.MakeHash(pFstLgnPwdChgReqInfo.CurPwd) == nowAdmPwd {

		// 변경 비밀번호화 입력한 현재 비밀번호가 같은지 체크
		if pFstLgnPwdChgReqInfo.CurPwd == pFstLgnPwdChgReqInfo.ChgPwd {

			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "FstLgnPwdChg-->CurPwd==ChgPwd-->Check ")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, bcnmafiamngcommon.ME000200002)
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
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "FstLgnPwdChg-->Update", err.Error())
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, bcnmafiamngcommon.ME000200003, err.Error())
					return bmlmafiamnglgn.FstLgnPwdChgReplyInfo{}, false, bcnmafiamngcommon.ME000200003, bcnmafiamngcommon.ME000200003Msg
				}
			} else {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "FstLgnPwdChg-->ChgPwd == ChgCnfmPwd-->Check")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, bcnmafiamngcommon.ME000200004)
				return bmlmafiamnglgn.FstLgnPwdChgReplyInfo{}, false, bcnmafiamngcommon.ME000200004, bcnmafiamngcommon.ME000200004Msg
			}
		}
	} else {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "FstLgnPwdChg-->CurPwd == nowAdmPwd-->Check")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, bcnmafiamngcommon.ME000200005)
		return bmlmafiamnglgn.FstLgnPwdChgReplyInfo{}, false, bcnmafiamngcommon.ME000200005, bcnmafiamngcommon.ME000200005Msg
	}

	// 세션토큰 생성
	token, encToken, resultVal, errCd, errMsg := utility.MakeMngToken(db, pMngTokenInfo.TokenAdmnNo, pMngTokenInfo.TokenAdmnRegId, pMngTokenInfo.TokenAdmnCntnIp, pMngTokenInfo.TokenAuthGrpCd)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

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
func AdmnLgout(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pAdmnLgoutReqInfo *bmlmafiamnglgn.AdmnLgoutReqInfo, pTokenKey string) (bool, string, string) {

	var (
		rClient utility.RedisClient
	)

	// 서버 시간
	srvrTime, _ := utility.GetSrvrTime(db)

	// 관리자 접속로그 생성
	cartImg := dbmlmafiamng.AdmnCntnLog{
		AdmnRegId: pAdmnInfo.AdmnRegId,
		CntnHr:    srvrTime,
		AdmnLogCd: "MG00400002",
	}

	if err := db.Create(&cartImg).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, bcncommon.E000100001, bcncommon.E000100001Msg)
		return false, bcncommon.E000100001, bcnmafiamngcommon.ME000200006Msg
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 앱세션토큰삭제 레디스
	err := rClient.DelKey(pTokenKey)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnLgout-->DelToken", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, bcnmafiamngcommon.ME000200006, err.Error())
		return false, bcnmafiamngcommon.ME000200006, bcnmafiamngcommon.ME000200006Msg
	}

	return true, "", ""
}
