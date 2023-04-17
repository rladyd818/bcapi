package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngsys "bcapi/com/bizmodels/mafiamng/mngsys"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"gorm.io/gorm"
	"strings"
)

var (
	authCnfgrn bmlcommon.SysUseConfig
)

func init() {
}

//// sendSMSSimpleCert 인증키 생성 후 인증번호를 발송
//// @Summary : SMS 간편인증시 인증키를 통하여 인증번호를 검증하기 위해 인증키를 생성하고 SMS를 발송하는 함수.
//// @Description : 인증키의 해시 문자열 반환
//// @Param pMmbRegId, pCphoneNo string
//// @Return authNumStr, authKey, authHashKeyStr string, enc *utility.ErrNCode
//func sendSMSSimpleCert(db *gorm.DB, pTokenKey string, pMmbRegId, pCphoneNo string, pMmbInfo bmlmafiamem.MmbInfo) (authHashKeyStr string, enc *utility.ErrNCode) {
//	var (
//		authHash            [64]byte
//		srvrTime            time.Time
//		authNumStr, authKey string // 인증번호, 인증키
//		timeStr             string
//		rClient             utility.RedisClient
//		err                 error
//	)
//
//	// 인증번호 검증방법
//	// 레디스에
//	// 키(토큰 + 인증키(휴대폰번호 + 회원등록아이디)) : 값(인증만료시간(전송시간 + 3분) + 인증번호)
//	// 저장 후 검증시 인증번호를 추출하여 비교
//
//	// 인증번호
//	authNumStr = utility.MakeNumRandom(6)
//	// 인증키 조합
//	authKey = pCphoneNo + pMmbRegId
//	// 인증키 해시 - 세션토큰을 조합한 이유는 다중로그인이 가능하기 때문
//	authHash = sha512.Sum512([]byte(pTokenKey + authKey))
//	// 인증키 해시 문자열
//	authHashKeyStr = hexutil.Encode(authHash[:])
//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "sendSMSSimpleCert --> 휴대폰 인증번호, 인증키, 인증키 해시 문자열 : ", authNumStr, authKey, authHashKeyStr)
//
//	// 회원에게 인증번호 전송
//	// 게이트웨이가 이중화되어 있어 매번 다른 IP로 나갈 수 있음. SMS 인증서버에서는 각 IP별 인증키를 1:1로 매핑되어 있는데, 이중화된 IP 중 어느것으로 나갈지 모르기 때문에 두개의 IP 모두를 시도함
//	enc = sendSmsForJoin(pMmbInfo, pCphoneNo, authCnfgrn.SmsSimpleInfo.Key.App, authNumStr)
//	if enc != nil {
//		enc = sendSmsForJoin(pMmbInfo, pCphoneNo, authCnfgrn.SmsSimpleInfo.Key.Mng, authNumStr)
//		if enc != nil {
//			authHashKeyStr = ""
//			return
//		}
//	}
//
//	// DB 시간 조회
//	srvrTime, _ = utility.GetSrvrTime(db)
//	// 3분 후의 시간
//	timeStr = srvrTime.Add(time.Minute * 3).Format(bcncommon.TimeFormatHHMMSECNOH)
//
//	// redis client
//	rClient = *utility.RedisInit()
//	defer rClient.Close()
//
//	// Redis 저장 = 인증키 해시 문자열 : 3분 후의 시간 + 인증번호
//	err = rClient.SetKey(authHashKeyStr, timeStr+authNumStr, 0) //time.Minute*1
//	if err != nil {
//		enc = enc.NewTxSuccess(pMmbInfo, "sendSMSSimpleCert --> SetKey(authHashKeyStr, authNumStr, 0)", bcnmafiacommon.E000400060, bcnmafiacommon.E000400060Caus, bcnmafiacommon.E000400060Msg, err)
//		authHashKeyStr = ""
//		return
//	}
//
//	return
//}

// AdmnListInq : W-MNG-SYS-01-001 관리자 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosListReq
// @Return bool, string, string, bmlmafiamngcart.BosListReply
func AdmnListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnListReq) (bool, string, string, bmlmafiamngsys.AdmnListReply) {
	var (
		resp bmlmafiamngsys.AdmnListReply
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 관리자 목록 조회
	d1 := db.Select(`
		ai.admn_no as admn_no,
		ai.admn_nm as admn_nm,
		ai.lgn_id as lgn_id,
		(SELECT cci.com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = ai.admn_st_cd and com_cd_grp_id = 'MG001' and cci.use_yn = "Y") AS admn_st_cd_nm,
		ai.eml as eml,
		ai.cphone_no as cphone_no,
		ai.nrst_condt as nrst_condt
	`)
	d1 = d1.Table(`admn_info ai`)

	if len(pRequest.AdmnNm) > 0 {
		d1.Where(`ai.admn_nm LIKE ?`, "%"+strings.TrimSpace(pRequest.AdmnNm)+"%")
	}

	if len(pRequest.LgnId) > 0 {
		d1.Where(`ai.lgn_id LIKE ?`, "%"+strings.TrimSpace(pRequest.LgnId)+"%")
	}

	if len(pRequest.Eml) > 0 {
		d1.Where(`ai.eml LIKE ?`, "%"+strings.TrimSpace(pRequest.Eml)+"%")
	}

	if len(pRequest.CphoneNo) > 0 {
		d1.Where(`ai.chone_no LIKE ?`, "%"+strings.TrimSpace(pRequest.CphoneNo)+"%")
	}

	if len(pRequest.AdmnStCd) > 0 {
		d1.Where(`ai.admn_st_cd = ?`, "%"+strings.TrimSpace(pRequest.AdmnStCd)+"%")
	}

	// 기간검색구분코드
	if len(pRequest.AdmnTrmSrchDvCd) > 0 {
		switch pRequest.AdmnTrmSrchDvCd {
		case "MG00500001":
			// 기간 검색
			if len(pRequest.Strdt) > 0 && len(pRequest.Enddt) > 0 {
				d1 = d1.Where(`ai.reqdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
			} else if len(pRequest.Strdt) == 0 || len(pRequest.Enddt) == 0 {
				d1 = d1.Where(`ai.reqdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
			}
		case "MG00500002":
			// 기간 검색
			if len(pRequest.Strdt) > 0 && len(pRequest.Enddt) > 0 {
				d1 = d1.Where(`ai.moddt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
			} else if len(pRequest.Strdt) == 0 || len(pRequest.Enddt) == 0 {
				d1 = d1.Where(`ai.moddt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
			}
		case "MG00500003":
			// 기간 검색
			if len(pRequest.Strdt) > 0 && len(pRequest.Enddt) > 0 {
				d1 = d1.Where(`ai.nrst_condt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
			} else if len(pRequest.Strdt) == 0 || len(pRequest.Enddt) == 0 {
				d1 = d1.Where(`ai.nrst_condt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
			}
		default:
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnListInq-->Scan")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205020)
			return false, bcnmafiacommon.E001205020, bcnmafiacommon.E001205020Msg, resp
		}
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.AdmnList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnListInq-->AdmnList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700001, err.Error())
		return false, bcnmafiamngcommon.ME000700001, bcnmafiamngcommon.ME000700001Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.AdmnList == nil {
		resp.AdmnList = make([]bmlmafiamngsys.AdmnList, 0)
	}

	return true, "", "", resp
}

// AdmnDtlsInfoInq : W-MNG-SYS-01-001 관리자 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosListReq
// @Return bool, string, string, bmlmafiamngcart.BosListReply
func AdmnDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnDtlsInfoReq) (bool, string, string, bmlmafiamngsys.AdmnDtlsInfoReply) {
	var (
		resp bmlmafiamngsys.AdmnDtlsInfoReply
	)

	// 관리자 기본 정보 조회
	d1 := db.Select(`
		ai.admn_no as admn_no,
		ai.admn_nm as admn_nm,
		ai.lgn_id as lgn_id,
		(SELECT cci.com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = ai.admn_st_cd and com_cd_grp_id = 'MG001' and cci.use_yn = "Y") AS admn_st_cd_nm,
		ai.eml as eml,
		ai.cphone_no as cphone_no,
		ai.nrst_condt as nrst_condt
	`)
	d1 = d1.Table(`admn_info ai`).Where(`ai.admn_no = ?`, pRequest.InqAdmnNo)
	err := d1.Find(&resp.AdminBasicInfo).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnDtlsInfoInq-->BasiInfo-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001500002, err.Error())
		return false, bcnmafiamngcommon.ME001500002, bcnmafiamngcommon.ME001500002Msg, resp
	}

	// 관리자 로그인 내역 조회
	d2 := db.Select(`
		acl.cntn_hr as cntn_hr,
		(SELECT cci.com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = acl.admn_log_cd and com_cd_grp_id = 'MG004' and cci.use_yn = "Y") AS admn_log_cd_nm
	`)
	d2 = d2.Table(`admn_cntn_log acl`).Where(`acl.admn_reg_id = (SELECT admn_reg_id FROM admn_info WHERE admn_no = ?)`, pRequest.InqAdmnNo)

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d2, pRequest.PageNo, pRequest.Pagerecnum, &resp.LgnPtcl)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnListInq-->AdmnList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700001, err.Error())
		return false, bcnmafiamngcommon.ME000700001, bcnmafiamngcommon.ME000700001Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.LgnPtcl == nil {
		resp.LgnPtcl = make([]bmlmafiamngsys.LgnPtcl, 0)
	}

	return true, "", "", resp
}

// AdmnPwdInitSmsCertReq : 관리자 비밀번호 초기화 휴대폰 sms 인증 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosListReq
// @Return bool, string, string, bmlmafiamngcart.BosListReply
func AdmnPwdInitSmsCertReq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnDtlsInfoReq) (bool, string, string, bmlmafiamngsys.AdmnDtlsInfoReply) {
	var (
		resp bmlmafiamngsys.AdmnDtlsInfoReply
	)

	//// 인증키 및 인증번호 생성 - 인증번호, 인증키, 인증키의 해시
	//authHashKeyStr, enc = sendSMSSimpleCert(db, pTokenKey, mmbInfo.MmbRegId, pRequest.CphoneNo, pMmbInfo)
	//if enc != nil {
	//	return reply, false, enc.Code(), enc.Msg()
	//}

	return true, "", "", resp
}
