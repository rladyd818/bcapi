// 향후 인증 개발 완료 후 삭제할 파일
package bizmafiaservice

import (
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"database/sql"
	"errors"
	"strings"
	"time"

	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

// LgnSocCertFk_v2 MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginSocialCertfc *bmlmafiamem.LgnSocCertReq
// @Return bmlmafiamem.LgnSocCertReply, bool, string, string
func LgnSocCertFk_v2(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pTokenKey string, db *gorm.DB, pRequest *bmlmafiamem.LgnSocCertFakeReq) (bmlmafiamem.LgnSocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		err error
		//user     User
		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		reply          bmlmafiamem.LgnSocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo
		mmbDvic   dbmlmafiamem.MmbDvic

		rClient  utility.RedisClient
		enc      *utility.ErrNCode
		pMmbInfo bmlmafiamem.MmbInfo
	)

	tokenType = bcnmafiamem.TokenTypeB

	// 회원등록아이디가 우선시됨.
	crdValid = db.Table(`(select * from mmb_info where if(? <> '' and ? is not null, mmb_reg_id = ?, if(? <> '' and ? is not null, mmb_no = ?, 1=1 and if(? <> '' and ? is not null, eml = ?, 1=1)))) mi`,
		pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbNo, pRequest.MmbNo, pRequest.MmbNo, pRequest.SocialUserEmail, pRequest.SocialUserEmail, pRequest.SocialUserEmail).
		Joins(`inner join (select * from mmb_soc_gear_info where if(? <> '' and ? is not null, mmb_reg_id = ?, 1=1)) msgi
					on msgi.mmb_reg_id = mi.mmb_reg_id and if(? <> '' and ? is not null, 1=1, if(? <> '' and ? is not null, msgi.mmb_soc_cert_cd = ?, 1=1))`,
			pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, providerLoginDvCd[pRequest.SocialPrvd], providerLoginDvCd[pRequest.SocialPrvd], providerLoginDvCd[pRequest.SocialPrvd]).
		Select(`msgi.soc_gear_ky, msgi.mmb_reg_id, msgi.mmb_soc_cert_cd, msgi.regdt, msgi.moddt`)
	err = crdValid.Find(&msgi).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> Find(&msgi)", "lgn1", "오류", "소셜가입정보조회", err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected > 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> Find(&msgi)", "lgn1", "오류", "소셜가입정보조회시 여러 회원이 조회됨", nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	enc = getMmbInfoNSocial(db, msgi.SocGearKy, msgi.MmbSocCertCd, &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(nil, "LgnSocCert --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 가입 단계를 체크
	enc = checkSignUpStep_v2(db, mmbInfo.MmbStCd, bcnmafiamem.StepAllCompl, mmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> checkSignUpStep", enc.Code(), enc.Msg())

		// 회원의 상태에 따른 처리
		switch mmbInfo.MmbStCd {
		case bcnmafiamem.Nothing:
			// 회원조회는 실패하지 않았는데, 회원상태코드가 없는 경우로 오류임.
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> checkSignUpStep()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatewithddt:
			if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
				// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
				enc = enc.NewTxSuccess(nil, "LgnSocCert --> checkSignUpStep()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, err)
			}
			// E000400013 탈퇴 후 7일 경과되지 않은 회원
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Step1Compl, bcnmafiamem.Step2Compl, bcnmafiamem.Step3Compl, bcnmafiamem.Step4Compl:
			// 상태코드 메시지
			err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
				Limit(1).Find(&comCdInfo).Error
			if err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			// -------------3-8. [Redis] 기존 앱세션토큰 삭제
			// -------------3-9. [Redis] 앱세션토큰 저장
			sessTkn, enc = deleteAndMakeAppSessionToken_v2(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
			if enc != nil {
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
				return reply, false, enc.Code(), enc.Msg()
			}

			reply.SessTkn = sessTkn
			reply.MmbStCd = mmbInfo.MmbStCd
			reply.MmbNtryStMsg = comCdInfo.RefnValue1
			return reply, true, "", ""
		case bcnmafiamem.StepAllCompl:
			// 정상회원이면 로그인 진행
		}
	}

	tokenType = bcnmafiamem.TokenTypeP

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(nil, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	pWebAppTokenInfo.TokenMmbRegID = mmbInfo.MmbRegId
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500003, bcnmafiacommon.E000500003Caus, bcnmafiacommon.E000500003Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			tx.Rollback()
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500004, bcnmafiacommon.E000500004Caus, bcnmafiacommon.E000500004Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500005, bcnmafiacommon.E000500005Caus, bcnmafiacommon.E000500005Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500006, bcnmafiacommon.E000500006Caus, bcnmafiacommon.E000500006Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// -------------3-6. [DB] 로그인 이력 저장
	enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> saveMmbLgnHist", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	//// 상태코드 메시지
	//err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
	//	Limit(1).Find(&comCdInfo).Error
	//if err != nil {
	//	tx.Rollback()
	//	utility.PrintLog(nil, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
	//	enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
	//	return reply, false, enc.Code(), enc.Msg()
	//}

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	// 핀번호 확인 요청에서 최종 p토큰이 생성됨
	sessTkn, enc = deleteAndMakeAppSessionToken_v2(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	//reply.MmbNtryStMsg = comCdInfo.RefnValue1

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewTxSuccess(nil, "LgnSocCert --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

func CheckToken(db *gorm.DB, pRequest *bmlmafiamem.CheckTokenReq) (bmlmafiamem.CheckTokenReply, bool, string, string) {
	var (
		mmbInfo bmlmafiamem.MmbInfo
		reply   bmlmafiamem.CheckTokenReply
	)

	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, pRequest.Token) // 토큰 체크
	//utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
	//utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
	//utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errCd", errCd)
	//utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)
	//
	//if !tokenCheck {
	//	utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "CheckToken()-->WebAppTokenCheck", "토큰 검증 오류")
	//	return reply, false, errCd, errMsg
	//}

	// 값이 존재하면 복호화
	aesDecVal, aesErr := utility.Ase256cbcDec(pRequest.Token[1:], bcnmafiacommon.AesKey)
	if strings.Compare(aesErr, "err") == 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "WebAppTokenCheck->Ase256cbcDec-->err : ", aesErr)
		utility.PrintLog(nil, bcncommon.SystemLogError, "WebAppTokenCheck->pTkn : ", pRequest.Token)
		return reply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 보안토큰 문자열 구조체 변환
	tokenInfoTmp, resultFlag, errCd, errMsg := utility.TokenInfoSplit(aesDecVal)
	if !resultFlag {
		utility.PrintLog(nil, bcncommon.SystemLogError, "WebAppTokenCheck-->resultFlag", resultFlag)
		utility.PrintLog(nil, bcncommon.SystemLogError, "WebAppTokenCheck-->errCd", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogError, "WebAppTokenCheck-->errMsg", errMsg)
		utility.PrintLog(nil, bcncommon.SystemLogError, "WebAppTokenCheck-->aesDecVal", aesDecVal)
		return reply, false, errCd, errMsg
	}

	err := utility.RecastStruct(tokenInfoTmp, &reply)
	if err != nil {
		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "CheckToken()-->RecastStruct", "토큰 응답 오류")
		return reply, false, err.Error(), ""
	}

	return reply, true, "", ""
}

// ChangeSessionExpireTime 세션 만료 시간 변경
func ChangeSessionExpireTime(pRequest *bmlmafiamem.ChangeSessionExpireTimeReq) (bmlmafiamem.ChangeSessionExpireTimeReply, bool, string, string) {
	//utility.SessionExpireSecondTime, _ = time.ParseDuration(pRequest.ExpireTimeSecond + "s")
	//return bmlmafiamem.ChangeSessionExpireTimeReply{
	//	ExpireTimeSecond: utility.SessionExpireSecondTime.String(),
	//}, true, "", ""
	return bmlmafiamem.ChangeSessionExpireTimeReply{}, true, "", ""
}
