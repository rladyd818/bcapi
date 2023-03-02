package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"database/sql"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

// SocCert_v2 MEM-02-001 소셜 인증 요청
// @Summary : 클라이언트에서 소셜공급자와 연동하여 엑세스토큰을 받고, 백앤드로 엑세스토큰을 던져 소셜공급자로부터 사용자를 조회한 후 회원가입
// @Description : 카카오, 구글은 엑세스토큰으로 사용자 조회를 하고, 애플은 인증코드로 id토큰을 받아서 디코딩하여 사용자정보를 획득함. 이 때 사용자의 소셜 유니크아이디를 DB에 저장 후 다른 서비스에서 소셜관련 연동시 키로 사용되어짐.
// @Param c *gin.Context, pTokenKey string, pHttpReqNRes *bmlmafiamem.HttpReqNRes, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.SocCertReq
// @Return bmlmafiamem.SocCertReply, bool, string, string
func SocCert_v2(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.SocCertReq) (
	bmlmafiamem.SocCertReply, bmlmafiamem.MmbInfo, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		srvrTime time.Time
		tx       *gorm.DB
		crdValid *gorm.DB

		reply          bmlmafiamem.SocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial
		bmlMmbInfo     bmlmafiamem.MmbInfo

		comCdInfo    dbmlcommon.ComCdInfo
		mmbInfo      dbmlmafiamem.MmbInfo
		msgi         dbmlmafiamem.MmbSocGearInfo
		mmbDvic      dbmlmafiamem.MmbDvic
		mmbStplAgrm  dbmlmafiamem.MmbStplAgrm
		mmbStplAgrms []dbmlmafiamem.MmbStplAgrm
		stpls        []dbmlmafiamem.StplInfo

		rClient    utility.RedisClient
		enc        *utility.ErrNCode
		err, txErr error

		user User
	)

	// 동의항목 확인 - 필수
	if len(pRequest.AgrmStplList) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E000400006, bcnmafiacommon.E000400006Caus, bcnmafiacommon.E000400006Msg, nil)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	// 가입단계에서의 토큰은 b토큰 - 회원가입이 완전히 끝나는 핀번호 저장이 완료되어야만 p토큰으로 발행함.
	tokenType = bcnmafiamem.TokenTypeB

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "서버 시간", srvrTime)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	// 소셜인증
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, pMmbInfo)
	if enc != nil {
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	// 소셜키(소셜아이디)로 회원을 조회
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SocCert --> getMmbInfoNSocial()", enc.Error())
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 이미 회원인 경우
	if len(mmbInfo.MmbRegId) > 0 {
		// 소셜인증요청시에는 가입상태코드가 비어 있어야 가입이 가능하므로 타겟단계는 nothing
		enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.Nothing, mmbInfo.Wtddt.Time, pMmbInfo)
		// 이미 회원이기 때문에 무조건 enc는 nil일 수 엇음
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SocCert --> checkSignUpStep()", enc.Code(), enc.Msg())

			// 회원의 상태에 따른 처리
			switch mmbInfo.MmbStCd {
			case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
				return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
			case bcnmafiamem.Memberstatewithddt:
				if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
					// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
				} else {
					// E000400013 탈퇴 후 7일 경과되지 않은 회원
					return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
				}
			case bcnmafiamem.Step1Socialcertfccompl, bcnmafiamem.Step4Smscompl, bcnmafiamem.Step2Concernsphereregcompl, bcnmafiamem.Step3Nicknameregcompl:
				// 상태코드 메시지
				err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
					Limit(1).Find(&comCdInfo).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
					enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
					return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
				}

				// -------------3-8. [Redis] 기존 앱세션토큰 삭제
				// -------------3-9. [Redis] 앱세션토큰 저장
				sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
				if enc != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken()", enc.Error())
					return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
				}

				reply.SessTkn = sessTkn
				reply.MmbStCd = mmbInfo.MmbStCd
				reply.MmbNtryStMsg = comCdInfo.RefnValue1

				return reply, bmlMmbInfo, true, "", ""
			case bcnmafiamem.Step5Pinnumbersettupcompl:
				// 회원가입이 완료된 경우 로그인을 안내해야 함.
				enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> checkSignUpStep()", bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Caus, bcnmafiacommon.E000400045Msg, err)
				return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
			default:
				// 이 경우는 있을 수 없으므로 오류 처리
				// bcnmafiamem.Nothing 포함
				enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> checkSignUpStep()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, errors.New(enc.Code()))
				return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
			}
		}
	}

	// -------------3-6. 회원 등록절차
	// -------------3-6-1. [DB] 회원등록 - 회원 정보 저장(*회원등록ID, *회원상태코드 :  MB00500001, *회원번호, 한글성명, 생년월일, 성별코드, 이메일)
	// 회원정보
	mmbInfo.InitMmbInfo()
	mmbInfo.MmbRegId = utility.MakeBizID("M", 5)
	mmbInfo.MmbNtryTypCd = cntnToMmbNtryDvCd[pWebAppTokenInfo.TokenCntnDvCd]
	mmbInfo.MmbStCd = bcnmafiamem.Step1Socialcertfccompl // 소셜인증완료
	mmbInfo.MmbNo = utility.MakeBizNumber("M", 19)
	mmbInfo.Nick = user.NickName
	mmbInfo.KornNm = user.Name
	mmbInfo.Eml = user.Email
	mmbInfo.MmbGrdCd = bcnmafiamem.MmbGrdCommon
	mmbInfo.ActInfoRlseYn = bcnmafiacart.FlagY
	mmbInfo.SysNotiNotcYn = bcnmafiacart.FlagY
	mmbInfo.GoglOtimpRegYn = bcnmafiacart.FlagN
	mmbInfo.StkNotcYn = bcnmafiacart.FlagY
	mmbInfo.Ntrydt = srvrTime

	crdValid = tx.Create(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400018, bcnmafiacommon.E000400018Caus, bcnmafiacommon.E000400018Msg, err)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400019, bcnmafiacommon.E000400019Caus, bcnmafiacommon.E000400019Msg, nil)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-6-2. [DB] 회원소셜정보등록 - 회원 소셜 연동 정보 저장(회원등록ID, 회원소셜인증코드 : MB00400001, 소셜연동키)
	// 회원소셜연동정보
	msgi.InitMmbSocGearInfo()
	msgi.MmbRegId = mmbInfo.MmbRegId
	msgi.MmbSocCertCd = providerLoginDvCd[user.Provider]
	msgi.SocGearKy = user.UserID // 소셜연동키 = 소셜사용자아이디
	msgi.Regdt = srvrTime

	crdValid = tx.Create(&msgi)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&msgi) msgi", msgi)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400020, bcnmafiacommon.E000400020Caus, bcnmafiacommon.E000400020Msg, err)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400021, bcnmafiacommon.E000400021Caus, bcnmafiacommon.E000400021Msg, nil)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 약관 목록 조회
	err = tx.Model(&stpls).Scan(&stpls).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "MmbStplList --> Find(&dbmlStplInfos, &dbmlStplInfos)", bcnmafiacommon.E000400047, bcnmafiacommon.E000400047Caus, bcnmafiacommon.E000400047Msg, err)
		return reply, bmlMmbInfo, false, enc.Code(), err.Error()
	}

	// 약관 동의항목 저장
	for _, v := range pRequest.AgrmStplList {
		mmbStplAgrm.InitMmbStplAgrm()
		mmbStplAgrm.MmbRegId = mmbInfo.MmbRegId
		for i := 0; i < len(stpls); i++ {
			// StplRegId 구하기
			if strings.Compare(stpls[i].StplNo, v.StplNo) == 0 {
				mmbStplAgrm.StplRegId = stpls[i].StplRegId
				break
			}
		}
		// 동의항목 유효성 검사 - 동의항목의 약관번호에 맞는 약관등록아이디가 없다면 오류 발생
		if len(mmbStplAgrm.StplRegId) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Compare(stpls[i].StplRegId, v.StplNo)", bcnmafiacommon.E000400009, bcnmafiacommon.E000400009Caus, bcnmafiacommon.E000400009Msg, nil)
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		}
		mmbStplAgrm.AgrmYn = bcnmafiacart.FlagY
		mmbStplAgrm.AgrmDtm = srvrTime
		mmbStplAgrms = append(mmbStplAgrms, mmbStplAgrm)
	}

	crdValid = tx.Create(&mmbStplAgrms)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbStplAgrms) mmbStplAgrms", mmbStplAgrms)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400007, bcnmafiacommon.E000400007Caus, bcnmafiacommon.E000400007Msg, err)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400008, bcnmafiacommon.E000400008Caus, bcnmafiacommon.E000400008Msg, nil)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)
	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400052, bcnmafiacommon.E000400052Caus, bcnmafiacommon.E000400052Msg, err)
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, err)
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보. 회원의 디바이스 상태코드를 사용중으로 변경
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400023, bcnmafiacommon.E000400023Caus, bcnmafiacommon.E000400023Msg, err)
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400024, bcnmafiacommon.E000400024Caus, bcnmafiacommon.E000400024Msg, nil)
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> 3")
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionToken", sessTkn)

	// -------------3-5-3. 기타 상태 메시지 반환
	err = tx.Model(&comCdInfo).
		Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Find(&comCdInfo) mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

	utility.RecastStruct(mmbInfo, &bmlMmbInfo)

	return reply, bmlMmbInfo, true, "", ""
}

// LgnSocCert_v2 MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginSocialCertfc *bmlmafiamem.LgnSocCertReq
// @Return bmlmafiamem.LgnSocCertReply, bool, string, string
func LgnSocCert_v2(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.LgnSocCertReq) (bmlmafiamem.LgnSocCertReply, bmlmafiamem.MmbInfo, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		err, txErr error
		user       User
		tx         *gorm.DB
		crdValid   *gorm.DB
		srvrTime   time.Time

		reply          bmlmafiamem.LgnSocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial
		bmlMmbInfo     bmlmafiamem.MmbInfo

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo
		mmbDvic   dbmlmafiamem.MmbDvic

		rClient utility.RedisClient
		enc     *utility.ErrNCode
	)

	tokenType = bcnmafiamem.TokenTypeB

	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, pMmbInfo)
	if enc != nil {
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	// 소셜키(소셜아이디)로 회원을 조회
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LgnSocCert --> getMmbInfoNSocial()", enc.Error())
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> getMmbInfoNSocial()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, errors.New("회원정보 없음"))
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	utility.RecastStruct(mmbInfo, &pMmbInfo)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 가입 단계를 체크
	enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.Step5Pinnumbersettupcompl, mmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LgnSocCert --> checkSignUpStep", enc.Code(), enc.Msg())

		// 회원의 상태에 따른 처리
		switch mmbInfo.MmbStCd {
		case bcnmafiamem.Nothing:
			// 회원조회는 실패하지 않았는데, 회원상태코드가 없는 경우로 오류임.
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> checkSignUpStep()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatewithddt:
			if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
				// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
				enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> checkSignUpStep()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, err)
			}
			// E000400013 탈퇴 후 7일 경과되지 않은 회원
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Step1Socialcertfccompl, bcnmafiamem.Step4Smscompl, bcnmafiamem.Step2Concernsphereregcompl, bcnmafiamem.Step3Nicknameregcompl:
			// 상태코드 메시지
			err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
				Limit(1).Find(&comCdInfo).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
				return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
			}

			// -------------3-8. [Redis] 기존 앱세션토큰 삭제
			// -------------3-9. [Redis] 앱세션토큰 저장
			sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
			if enc != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
				return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
			}

			reply.SessTkn = sessTkn
			reply.MmbStCd = mmbInfo.MmbStCd
			reply.MmbNtryStMsg = comCdInfo.RefnValue1
			return reply, bmlMmbInfo, true, "", ""
		case bcnmafiamem.Step5Pinnumbersettupcompl:
			// 정상회원이면 로그인 진행
		}
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	pWebAppTokenInfo.TokenMmbRegID = mmbInfo.MmbRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500003, bcnmafiacommon.E000500003Caus, bcnmafiacommon.E000500003Msg, err)
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500004, bcnmafiacommon.E000500004Caus, bcnmafiacommon.E000500004Msg, err)
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500005, bcnmafiacommon.E000500005Caus, bcnmafiacommon.E000500005Msg, err)
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500006, bcnmafiacommon.E000500006Caus, bcnmafiacommon.E000500006Msg, nil)
			return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// -------------3-6. [DB] 로그인 이력 저장
	enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LgnSocCert --> saveMmbLgnHist", enc.Error())
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	// 핀번호 확인 요청에서 최종 p토큰이 생성됨
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, bmlMmbInfo, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

	utility.RecastStruct(mmbInfo, &bmlMmbInfo)

	return reply, bmlMmbInfo, true, "", ""
}
