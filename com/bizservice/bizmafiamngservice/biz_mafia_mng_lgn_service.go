package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamnglgn "bcapi/com/bizconst/mafiamng/mnglgn"
	bcnmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	dbmlmafiamng "bcapi/database/dbmodels/mafia/mng"
	"bcapi/lib/utility"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"
)

func init() {
}

// AdmnLgn : 관리자 로그인
// @Summary :
// @Description :
func AdmnLgn(db *gorm.DB, pRequest *bmlmafiamnglgn.LgnReqInfo) (bmlmafiamnglgn.LgnReplyInfo, bool, string, string) {

	var (
		admnInfo     bmlmafiamnglgn.AdmnInfo
		lgnReplyInfo bmlmafiamnglgn.LgnReplyInfo
		adminInfo    dbmlmafiamng.AdmnInfo

		encNew   *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	encNew = utility.NewEnc(nil, bcncommon.SystemLogDebug)

	// 관리자 정보 조회
	adminInfo.LgnId = pRequest.AdmnId
	crdValid = db.Find(&adminInfo, adminInfo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("AdmnLgn-->Find(&adminInfo, adminInfo)").
			SetErrCode(bcnmafiamngcommon.ME000200020, bcnmafiamngcommon.ME000200020Caus, bcnmafiamngcommon.ME000200020Msg).
			SetErr(err).
			Logs("adminInfo", adminInfo, "adminInfo.LgnId", adminInfo.LgnId)
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 관리자 정보 조회 실패
	if len(adminInfo.AdmnRegId) < 1 {
		encNew.SetTag("AdmnLgn-->len(adminInfo.AdmnRegId) < 1").
			SetErrCode(bcnmafiamngcommon.ME000200021, bcnmafiamngcommon.ME000200021Caus, bcnmafiamngcommon.ME000200021Msg).
			Logs("adminInfo.LgnId", adminInfo.LgnId)
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	}

	// 비밀번호 오류
	if strings.Compare(adminInfo.LgnPwd, utility.MakeHash(pRequest.AdmnPwd)) != 0 {
		encNew.SetTag("AdmnLgn-->strings.Compare(adminInfo.LgnPwd, utility.MakeHash(pRequest.AdmnPwd)) != 0").
			SetErrCode(bcnmafiamngcommon.ME000200022, bcnmafiamngcommon.ME000200022Caus, bcnmafiamngcommon.ME000200022Msg).
			Logs("adminInfo.LgnId", adminInfo.LgnId)
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	}

	// 관리자 정보 캐스팅
	_ = utility.RecastStruct(adminInfo, &admnInfo)
	// 권한 그룹은 관리자로 고정
	admnInfo.AuthGrpCd = bcnmafiamnglgn.AuthGrpAdmin
	// 로그에 관리자 정보 설정
	encNew = encNew.SetInfo(admnInfo)

	// 관리자 상태코드에 따른 오류
	switch adminInfo.AdmnStCd {
	case bcnmafiamnglgn.AdmnStReg:
		// 등록
		encNew.SetTag("AdmnLgn-->Find(&adminInfo, adminInfo)").
			SetErrCode(bcnmafiamngcommon.ME000200016, bcnmafiamngcommon.ME000200016Caus, bcnmafiamngcommon.ME000200016Msg).
			Logs("adminInfo", adminInfo, "adminInfo.LgnId", adminInfo.LgnId)
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	case bcnmafiamnglgn.AdmnStPwdSettp:
		// 비밀번호 설정
	case bcnmafiamnglgn.AdmnStUse:
		// 사용중
	case bcnmafiamnglgn.AdmnStStop:
		// 정지
		encNew.SetTag("AdmnLgn-->Find(&adminInfo, adminInfo)").
			SetErrCode(bcnmafiamngcommon.ME000200018, bcnmafiamngcommon.ME000200018Caus, bcnmafiamngcommon.ME000200018Msg).
			Logs("adminInfo", adminInfo, "adminInfo.LgnId", adminInfo.LgnId)
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	case bcnmafiamnglgn.AdmnStDel:
		// 삭제
		encNew.SetTag("AdmnLgn-->Find(&adminInfo, adminInfo)").
			SetErrCode(bcnmafiamngcommon.ME000200019, bcnmafiamngcommon.ME000200019Caus, bcnmafiamngcommon.ME000200019Msg).
			Logs("adminInfo", adminInfo, "adminInfo.LgnId", adminInfo.LgnId)
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	default:
		// 삭제
		encNew.SetTag("AdmnLgn-->Find(&adminInfo, adminInfo)").
			SetErrCode(bcnmafiamngcommon.ME000200023, bcnmafiamngcommon.ME000200023Caus, bcnmafiamngcommon.ME000200023Msg).
			Logs("adminInfo", adminInfo, "adminInfo.LgnId", adminInfo.LgnId)
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	}

	// 토큰 생성
	token, encToken, tokenExpireDateTimeString, resultVal, errCd, errMsg := utility.MakeMngToken(db, utility.TokenTypeT, admnInfo.AdmnNo, admnInfo.AdmnRegId, pRequest.CntnIp, admnInfo.AuthGrpCd)
	utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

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
	crdValid = tx.Model(&adminInfo).Where("lgn_id = ?", pRequest.AdmnId).Update("nrst_condt", srvrTime)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		encNew.SetTag("AdmnLgn-->Update('nrst_condt', srvrTime)").
			SetErrCode(bcnmafiamngcommon.ME000200027, bcnmafiamngcommon.ME000200027Caus, bcnmafiamngcommon.ME000200027Msg).
			SetErr(err).
			Logs("pRequest.AdmnId", pRequest.AdmnId, "nrst_condt", srvrTime)
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		encNew.SetTag("AdmnLgn-->Update('nrst_condt', srvrTime)").
			SetErrCode(bcnmafiamngcommon.ME000200028, bcnmafiamngcommon.ME000200028Caus, bcnmafiamngcommon.ME000200028Msg).
			Logs("pRequest.AdmnId", pRequest.AdmnId, "nrst_condt", srvrTime)
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 관리자 접속로그 생성
	cartImg := dbmlmafiamng.AdmnCntnLog{
		AdmnRegId: admnInfo.AdmnRegId,
		CntnHr:    srvrTime,
		AdmnLogCd: "MG00400001",
	}

	crdValid = tx.Create(&cartImg)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("AdmnLgn-->Create(&cartImg)").
			SetErrCode(bcnmafiamngcommon.ME000200029, bcnmafiamngcommon.ME000200029Caus, bcnmafiamngcommon.ME000200029Msg).
			SetErr(err).
			Logs("cartImg", cartImg)
		tx.Rollback()
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("AdmnLgn-->Create(&cartImg)").
			SetErrCode(bcnmafiamngcommon.ME000200030, bcnmafiamngcommon.ME000200030Caus, bcnmafiamngcommon.ME000200030Msg).
			Logs("cartImg", cartImg)
		tx.Rollback()
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 최초 로그인 여부 회신
	if strings.Compare(admnInfo.AdmnStCd, bcnmafiamnglgn.AdmnStPwdSettp) == 0 {
		lgnReplyInfo.FstLgnYn = "Y"
	} else if strings.Compare(admnInfo.AdmnStCd, bcnmafiamnglgn.AdmnStUse) == 0 {
		lgnReplyInfo.FstLgnYn = "N"
	}

	// 토큰 저장
	rClient := utility.RedisInit()
	defer rClient.Close()
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:           token,
		RsaPrivateKey:       "",
		RsaPublicKey:        "",
		AppRsaPublicKey:     "",
		SessionAesKey:       "",
		TokenExpireDateTime: tokenExpireDateTimeString, // 토큰만료일시
	}
	err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
	if err != nil {
		encNew.SetTag("AdmnLgn-->SetKey(encToken, &newRedisTokenInfo, 0)").
			SetErrCode(bcnmafiamngcommon.ME000200026, bcnmafiamngcommon.ME000200026Caus, bcnmafiamngcommon.ME000200026Msg).
			Logs("newRedisTokenInfo", newRedisTokenInfo)
		tx.Rollback()
		return lgnReplyInfo, false, encNew.Code(), encNew.Msg()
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
					"lgn_pwd": utility.MakeHash(pFstLgnPwdChgReqInfo.ChgPwd),
					//"admn_st_cd": "MG00100003", // OTP 추가로 인하여 OTP 설정 후 회원상태코드 사용으로 변경됨
					"moddt":  srvrTime,
					"modifr": pMngTokenInfo.TokenAdmnRegId,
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
	token, encToken, tokenExpireDateTimeString, resultVal, errCd, errMsg := utility.MakeMngToken(db, utility.TokenTypeT, pMngTokenInfo.TokenAdmnNo, pMngTokenInfo.TokenAdmnRegId, pMngTokenInfo.TokenAdmnCntnIp, pMngTokenInfo.TokenAuthGrpCd)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

	// 토큰 저장
	rClient := utility.RedisInit()
	defer rClient.Close()
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:           token,
		RsaPrivateKey:       "",
		RsaPublicKey:        "",
		AppRsaPublicKey:     "",
		SessionAesKey:       "",
		TokenExpireDateTime: tokenExpireDateTimeString,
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

// AdmnGoglOtimpKyInq : W-MNG-LGI-01-004 관리자 Google OTP 키 조회
// @Summary :
// @Description :
func AdmnGoglOtimpKyInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pAppTokenInfo bmlmafiamngcommon.MngTokenInfo) (bmlmafiamnglgn.AdmnGoglOtimpKyInqReply, bool, string, string) {
	var (
		enc      *utility.ErrNCode
		err      error
		srvrTime time.Time
		crdValid *gorm.DB
		key      *otp.Key

		reply    bmlmafiamnglgn.AdmnGoglOtimpKyInqReply
		admnInfo dbmlmafiamng.AdmnInfo
	)

	if strings.Compare(pAdmnInfo.AdmnStCd, bcnmafiamnglgn.AdmnStPwdSettp) != 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnGoglOtimpKyInq --> totp.Generate()", bcnmafiamngcommon.ME000200015, bcnmafiamngcommon.ME000200015Caus, bcnmafiamngcommon.ME000200015Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	err = utility.RecastStruct(pAdmnInfo, &admnInfo)
	if err != nil {
		crdValid = db.Find(&admnInfo)
		if err = crdValid.Error; err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "AdmnGoglOtimpKyInq --> totp.Generate()", bcnmafiamngcommon.ME000200013, bcnmafiamngcommon.ME000200013Caus, bcnmafiamngcommon.ME000200013Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected != 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "AdmnGoglOtimpKyInq --> totp.Generate()", bcnmafiamngcommon.ME000200014, bcnmafiamngcommon.ME000200014Caus, bcnmafiamngcommon.ME000200014Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 3. OTP 키 생성
	key, err = totp.Generate(totp.GenerateOpts{
		Issuer:      bcnmafiamem.MafiaDomain,
		AccountName: pAdmnInfo.Eml,
		Algorithm:   otp.AlgorithmSHA512,
	})
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "AdmnGoglOtimpKyInq --> totp.Generate() pAdmnInfo.Eml", pAdmnInfo.Eml)
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnGoglOtimpKyInq --> totp.Generate()", bcnmafiamngcommon.ME000200009, bcnmafiamngcommon.ME000200009Caus, bcnmafiamngcommon.ME000200009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 5. key를 해당 사용자의 데이터베이스에 저장
	admnInfo.ChgGoglOtimpKy = key.Secret()
	admnInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	admnInfo.Modifr = sql.NullString{String: pAppTokenInfo.TokenAdmnRegId, Valid: true}
	crdValid = db.Updates(&admnInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "AdmnGoglOtimpKyInq --> Updates(&admnInfo) admnInfo", admnInfo)
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnGoglOtimpKyInq --> Updates(&mmbInfo)", bcnmafiamngcommon.ME000200007, bcnmafiamngcommon.ME000200007Caus, bcnmafiamngcommon.ME000200007Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnGoglOtimpKyInq --> Updates(&mmbInfo)", bcnmafiamngcommon.ME000200008, bcnmafiamngcommon.ME000200008Caus, bcnmafiamngcommon.ME000200008Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 8. 키 반환
	reply.GoglOtimpKy = key.Secret()

	return reply, true, "", ""
}

// AdmnOtimpCert : W-MNG-LGI-01-005 관리자 Google OTP 인증
// @Summary :
// @Description :
func AdmnOtimpCert(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pAppTokenInfo bmlmafiamngcommon.MngTokenInfo,
	pRequest *bmlmafiamnglgn.AdmnOtimpCertReq) (bmlmafiamnglgn.AdmnOtimpCertReply, bool, string, string) {
	var (
		reply bmlmafiamnglgn.AdmnOtimpCertReply

		enc      *utility.ErrNCode
		err      error
		srvrTime time.Time
		crdValid *gorm.DB
		valid    bool

		admnInfo dbmlmafiamng.AdmnInfo
	)

	if !(strings.Compare(pAdmnInfo.AdmnStCd, bcnmafiamnglgn.AdmnStPwdSettp) == 0 ||
		strings.Compare(pAdmnInfo.AdmnStCd, bcnmafiamnglgn.AdmnStUse) == 0) {
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnGoglOtimpKyInq --> pAdmnInfo.AdmnStCd", bcnmafiamngcommon.ME000200015, bcnmafiamngcommon.ME000200015Caus, bcnmafiamngcommon.ME000200015Msg, errors.New(pAdmnInfo.AdmnStCd))
		return reply, false, enc.Code(), enc.Msg()
	}

	err = utility.RecastStruct(pAdmnInfo, &admnInfo)
	if err != nil {
		crdValid = db.Find(&admnInfo)
		if err = crdValid.Error; err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "AdmnGoglOtimpKyInq --> RecastStruct(pAdmnInfo, &admnInfo)", bcnmafiamngcommon.ME000200013, bcnmafiamngcommon.ME000200013Caus, bcnmafiamngcommon.ME000200013Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected != 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "AdmnGoglOtimpKyInq --> RecastStruct(pAdmnInfo, &admnInfo)", bcnmafiamngcommon.ME000200014, bcnmafiamngcommon.ME000200014Caus, bcnmafiamngcommon.ME000200014Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, pAdmnInfo.ChgGoglOtimpKy)
	if !valid {
		code, _ := totp.GenerateCode(pAdmnInfo.ChgGoglOtimpKy, time.Now().UTC())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "AdmnOtimpCert --> totp.Validate() GenerateCode", code)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "AdmnOtimpCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "AdmnOtimpCert --> totp.Validate() pAdmnInfo.GoglOtimpKy", pAdmnInfo.ChgGoglOtimpKy)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "OTP Invalid passcode!")
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnOtimpCert --> totp.Validate()", bcnmafiamngcommon.ME000200010, bcnmafiamngcommon.ME000200010Caus, bcnmafiamngcommon.ME000200010Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// OTP 키 조회시 임시컬럼에 저장 후 인증완료되면 본래의 컬럼에 복제
	admnInfo.GoglOtimpKy = pAdmnInfo.ChgGoglOtimpKy
	admnInfo.GoglOtimpRegYn = bcnmafiamngmem.FlagY
	// -------------4. 회원상태 변경 저장
	admnInfo.AdmnStCd = bcnmafiamnglgn.AdmnStUse
	admnInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	admnInfo.Modifr = sql.NullString{String: pAppTokenInfo.TokenAdmnRegId, Valid: true}
	crdValid = db.Updates(&admnInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "AdmnOtimpCert --> Updates(&mmbInfo) mmbInfo", admnInfo)
		enc = enc.NewTxSuccess(pAdmnInfo, "Updates(&mmbInfo)", bcnmafiamngcommon.ME000200011, bcnmafiamngcommon.ME000200011Caus, bcnmafiamngcommon.ME000200011Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "Updates(&mmbInfo)", bcnmafiamngcommon.ME000200012, bcnmafiamngcommon.ME000200012Caus, bcnmafiamngcommon.ME000200012Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 토큰 생성
	token, encToken, tokenExpireDateTimeString, resultVal, errCd, errMsg := utility.MakeMngToken(db, utility.TokenTypeP, admnInfo.AdmnNo, admnInfo.AdmnRegId, pAppTokenInfo.TokenAdmnCntnIp, pAdmnInfo.AuthGrpCd)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

	// 토큰 저장
	rClient := utility.RedisInit()
	defer rClient.Close()
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:           token,
		RsaPrivateKey:       "",
		RsaPublicKey:        "",
		AppRsaPublicKey:     "",
		SessionAesKey:       "",
		TokenExpireDateTime: tokenExpireDateTimeString,
	}
	err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
	if err != nil {
		return reply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	reply.SessTkn = encToken

	return reply, true, "", ""
}

// AdmnLgnOtimpCert : W-MNG-LGI-01-006 관리자 로그인 Google OTP 인증
// @Summary :
// @Description :
func AdmnLgnOtimpCert(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pAppTokenInfo bmlmafiamngcommon.MngTokenInfo,
	pRequest *bmlmafiamnglgn.AdmnLgnOtimpCertReq) (bmlmafiamnglgn.AdmnLgnOtimpCertReply, bool, string, string) {
	var (
		reply bmlmafiamnglgn.AdmnLgnOtimpCertReply

		enc      *utility.ErrNCode
		err      error
		crdValid *gorm.DB
		valid    bool

		admnInfo dbmlmafiamng.AdmnInfo
	)

	switch pAdmnInfo.AdmnStCd {
	case bcnmafiamnglgn.AdmnStReg:
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnLgnOtimpCert --> pAdmnInfo.AdmnStCd", bcnmafiamngcommon.ME000200016, bcnmafiamngcommon.ME000200016Caus, bcnmafiamngcommon.ME000200016Msg, errors.New(pAdmnInfo.AdmnStCd))
		return reply, false, enc.Code(), enc.Msg()
	case bcnmafiamnglgn.AdmnStPwdSettp:
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnLgnOtimpCert --> pAdmnInfo.AdmnStCd", bcnmafiamngcommon.ME000200017, bcnmafiamngcommon.ME000200017Caus, bcnmafiamngcommon.ME000200017Msg, errors.New(pAdmnInfo.AdmnStCd))
		return reply, false, enc.Code(), enc.Msg()
	case bcnmafiamnglgn.AdmnStUse:
	case bcnmafiamnglgn.AdmnStStop:
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnLgnOtimpCert --> pAdmnInfo.AdmnStCd", bcnmafiamngcommon.ME000200018, bcnmafiamngcommon.ME000200018Caus, bcnmafiamngcommon.ME000200018Msg, errors.New(pAdmnInfo.AdmnStCd))
		return reply, false, enc.Code(), enc.Msg()
	case bcnmafiamnglgn.AdmnStDel:
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnLgnOtimpCert --> pAdmnInfo.AdmnStCd", bcnmafiamngcommon.ME000200019, bcnmafiamngcommon.ME000200019Caus, bcnmafiamngcommon.ME000200019Msg, errors.New(pAdmnInfo.AdmnStCd))
		return reply, false, enc.Code(), enc.Msg()
	}

	err = utility.RecastStruct(pAdmnInfo, &admnInfo)
	if err != nil {
		crdValid = db.Find(&admnInfo)
		if err = crdValid.Error; err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "AdmnLgnOtimpCert --> RecastStruct(pAdmnInfo, &admnInfo)", bcnmafiamngcommon.ME000200013, bcnmafiamngcommon.ME000200013Caus, bcnmafiamngcommon.ME000200013Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected != 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "AdmnLgnOtimpCert --> RecastStruct(pAdmnInfo, &admnInfo)", bcnmafiamngcommon.ME000200014, bcnmafiamngcommon.ME000200014Caus, bcnmafiamngcommon.ME000200014Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, pAdmnInfo.GoglOtimpKy)
	if !valid {
		code, _ := totp.GenerateCode(pAdmnInfo.GoglOtimpKy, time.Now().UTC())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "AdmnOtimpCert --> totp.Validate()", "valid", valid, "GenerateCode", code, "pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo, "pAdmnInfo.GoglOtimpKy", pAdmnInfo.GoglOtimpKy)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "OTP Invalid passcode!")
		enc = enc.NewTxSuccess(pAdmnInfo, "AdmnOtimpCert --> totp.Validate()", bcnmafiamngcommon.ME000200010, bcnmafiamngcommon.ME000200010Caus, bcnmafiamngcommon.ME000200010Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 토큰 생성
	token, encToken, tokenExpireDateTimeString, resultVal, errCd, errMsg := utility.MakeMngToken(db, utility.TokenTypeP, admnInfo.AdmnNo, admnInfo.AdmnRegId, pAppTokenInfo.TokenAdmnCntnIp, pAdmnInfo.AuthGrpCd)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

	// 토큰 저장
	rClient := utility.RedisInit()
	defer rClient.Close()
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:           token,
		RsaPrivateKey:       "",
		RsaPublicKey:        "",
		AppRsaPublicKey:     "",
		SessionAesKey:       "",
		TokenExpireDateTime: tokenExpireDateTimeString,
	}
	err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
	if err != nil {
		return reply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	reply.SessTkn = encToken

	return reply, true, "", ""
}
