package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiaeoa "bcapi/com/bizmodels/mafia/eoa"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiaeoa "bcapi/database/dbmodels/mafia/eoa"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/utility"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"strings"
	"time"
)

func init() {
}

// @Summary : 유니온카드회원전송
// @Description :
// @Param db *gorm.DB, pUninCrdMmbTrmsReqInfo bmlmafiaeoa.UninCrdMmbTrmsReqInfo
// @Return bool, string, string
// http://localhost:8081//mafiaa/exapi/union/CO514897658423548951/M0140165690774975989/01084972201/NF00200041/619c05dc410ff83462f089a110c4df19393209b273e4135acf096efdd8ee1aa00b04659eafe554d6ae7f258a03c6179dbe775a10c74ec3911fc0383009c4140a3fa0619eeabdb65a0876a2831536c5e44b2c3bd96257b0e15eec28432973872c
//호출 URL : https://appapi.mafinft.com/mafiaa/exapi/union/{제휴사번호}/{회원번호}/{휴대폰번호}/{유니온카드등급코드}/{인증토큰}
//http method : GET
//제휴사번호 : CO514897658423548951
//회원번호 : 메타마피아 가입 회원 번호
//휴대폰번호 : 메타마피아 가입 시 등록한 휴대폰번호
//유니온카드등급코드 : CONSIGLIERE(91ab2bb7409f6c56f98dc76668d406f5f08f57c33fcf72438ff2357ff021fc163b6de423a4c35c74029aab0415c663c2)
//                ACCOUNTANT(0e8ee48db543e68d13f945244ed7905dc58c0853be0ef8197991c4f61ca6849539e16c150e028142a39491c725808563)
//                MADAM(01c573e7e6837accce88bba123420df32b6d06b256e87d24493b6124c8aabff5a817864f79c3584378e668da35223615)
//                SPY(c3fa498b2377be243c584a43d8b6b2376ef2f5d7b8457985712604d9c90f747d8d6aca00189189491c6a988b35fa4893)
//                * 위 () 안의 코드 전송
//인증토큰 : 473bfe8e875fa58c6ca9056f28ee5a047f20723023ccbd6ca44b832948b1f3ea
//Response Status Code : 200(정상처리), 400(오류발생)
//[오류 발생 유형]
//잘못된 정보 전송 시 오류 발생
//10분내에 같은 회원 처리 요청 시 오류 발생
//동일 회원의 중복된 유니온카드 처리 요청 시 오류 발생

//CONSIGLIERE(NF00200041), ACCOUNTANT(NF00200042), MADAM(NF00200043), SPY(NF00200044)

func UninCrdMmbTrms(db *gorm.DB, pUninCrdMmbTrmsReqInfo bmlmafiaeoa.UninCrdMmbTrmsReqInfo) (bool, string, string) {

	var (
		coopcoInfo                 dbmlmafiaeoa.CoopcoInfo                                                            // 제휴사 정보
		newCoopcoMmbCntnHr         bmlmafiaeoa.CoopcoMmbCntnHr                                                        // 제휴사회원접속정보
		newCoopcoMmbNftTrmsLog     bmlmafiaeoa.CoopcoMmbNftTrmsLog                                                    // 제휴사회원nft전송로그
		nftCrd                     dbmlmafianft.NftCrd                                                                // NFT 카드 정보
		mmbWlt                     dbmlmafiawlt.MmbWlt                                                                // 회원지갑 정보
		saleNftCrd                 dbmlmafianft.SaleNftCrd                                                            // 판매 NFT 카드
		uninCrdMmbTrmsReqInfoMmbNo string                          = "EOA_UNINCRD_MEM" + pUninCrdMmbTrmsReqInfo.MmbNo // 제휴사유니온카드회원번호
		coopcoMmbNftTrmsHash       string                          = ""                                               // Redis 제휴사회원nft전송로그저장키
		spltCertTknDecVal          []string                                                                           // 인증토큰복호화배열값
		coopcoRegId                string                          = ""                                               // 제휴사등록id
		certTknExpdat              string                          = ""                                               // 인증토큰 만료일
		//uninCrdCnt                 int64                           = 0                                                // 기 발급 유니온카드 카운트
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 요청번호 생성
	reqNo := utility.MakeBizNumber("RN", 18)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "UninCrdMmbTrms-->reqNo=", reqNo)

	coopcoNftCrdIssuReqHist := dbmlmafiacommon.CoopcoNftCrdIssuReqHist{
		Reqdt:           srvrTime,                               //요청일
		ReqNo:           reqNo,                                  //요청번호
		CoopcoNo:        pUninCrdMmbTrmsReqInfo.CoopcoNo,        //제휴사번호
		MmbNo:           pUninCrdMmbTrmsReqInfo.MmbNo,           //회원번호
		CphoneNo:        pUninCrdMmbTrmsReqInfo.CphoneNo,        //휴대폰번호
		NftCrdGrdCd:     pUninCrdMmbTrmsReqInfo.NftCrdGrdCd,     //NFT카드등급코드
		CertTkn:         pUninCrdMmbTrmsReqInfo.CertTkn,         //인증토큰
		CoopcoRcgnValue: pUninCrdMmbTrmsReqInfo.CoopcoRcgnValue, //제휴사식별값
		NftCrdRegId:     "",                                     //NFT카드등록ID
	}
	if err := db.Create(&coopcoNftCrdIssuReqHist).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->coopcoNftCrdIssuReqHist create err", coopcoNftCrdIssuReqHist)
		utility.PrintLog(nil, bcncommon.E000100001, bcncommon.E000100001Msg, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// Redis Client 생성
	rClient := utility.RedisInit()
	defer rClient.Close()

	// 제휴사 정보 조회
	dCoopcoInfo := db.Select("coopco_reg_id, coopco_no, coopco_nm, coopco_st_cd, cert_edc_ky, cert_tkn, DATE_FORMAT(cert_tkn_expdat,'%Y-%m-%d %H:%i:%s.%f000') as cert_tkn_expdat")
	dCoopcoInfo = dCoopcoInfo.Table("coopco_info")
	dCoopcoInfo = dCoopcoInfo.Where("coopco_st_cd = 'CC00100002'")
	dCoopcoInfo = dCoopcoInfo.Where("cert_tkn_expdat >= now()")
	dCoopcoInfo = dCoopcoInfo.Where("coopco_no = ?", pUninCrdMmbTrmsReqInfo.CoopcoNo)
	//dCoopcoInfo = dCoopcoInfo.Where("cert_tkn = ?", pUninCrdMmbTrmsReqInfo.CertTkn)
	if err := dCoopcoInfo.Take(&coopcoInfo).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->coopcoInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 제휴사 토큰 유효성 체크
	certTknHash := utility.MakeHash(coopcoInfo.CertTkn)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "UninCrdMmbTrms-->test", certTknHash)

	if strings.Compare(certTknHash, pUninCrdMmbTrmsReqInfo.CertTkn) != 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->certTknHash", certTknHash+"!="+pUninCrdMmbTrmsReqInfo.CertTkn)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 제휴사 압복호화 키 복호화
	certEdcKyDec, aesErr := utility.Ase256cbcDec(coopcoInfo.CertEdcKy, bcnmafiacommon.AesKey)
	if strings.Compare(aesErr, "err") == 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->certEdcKyDec", aesErr)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 유니온 카드 등급 코드 복호화
	nftCrdGrdCdDec, aesErr := utility.Ase256cbcDec(pUninCrdMmbTrmsReqInfo.NftCrdGrdCd, certEdcKyDec)
	if strings.Compare(aesErr, "err") == 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->nftCrdGrdCdDec", nftCrdGrdCdDec)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	//aesEncVal := utility.Ase256cbcEnc(coopcoInfo.CoopcoRegId+"||"+coopcoInfo.CertTknExpdat, certEdcKyDec)
	//utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMmbTrms-->aesEncVal", aesEncVal)

	//aesEncVal := utility.Ase256cbcEnc("NF00200044", certEdcKyDec)
	//utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMmbTrms-->aesEncVal", aesEncVal)

	// Redis 제휴사회원nft전송로그저장키 생성
	coopcoMmbNftTrmsHash = utility.MakeHash(uninCrdMmbTrmsReqInfoMmbNo + nftCrdGrdCdDec)
	srvrTime, _ = utility.GetSrvrTime(db)
	curTimeUTC := srvrTime.UTC().Add(time.Hour * 9)

	// 제휴사 토큰 복호화
	certTknDec, aesErr1 := utility.Ase256cbcDec(coopcoInfo.CertTkn, certEdcKyDec)
	if strings.Compare(aesErr1, "err") == 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->certTknDec", aesErr1)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "UninCrdMmbTrms-->certTknDec", certTknDec)

	// 복호화된 제휴사 토큰 정보 추출
	if len(certTknDec) > 0 {
		spltCertTknDecVal = strings.Split(certTknDec, "||")
		coopcoRegId = strings.TrimSpace(spltCertTknDecVal[0])
		certTknExpdat = strings.TrimSpace(spltCertTknDecVal[1])
	} else {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->certTknDec", certTknDec)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if strings.Compare(coopcoRegId, coopcoInfo.CoopcoRegId) != 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->coopcoRegId Compare", coopcoRegId)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 제휴사 토큰 유효기간 체크
	if len(certTknExpdat) <= 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->coopcoRegId Compare", coopcoRegId)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	} else {
		certTknExpdatTime, err := time.Parse(bcncommon.TimeFormatMili, certTknExpdat) //"2006-01-02 15:04:05.000000000"
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->certTknExpdatTime : ", certTknExpdatTime)
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->certTknExpdatTime-->err : ", err)
		}

		certTknExpdatTimeUTC := certTknExpdatTime.UTC()

		coopcoMmbCntnHrCntnHrTimeGap := certTknExpdatTimeUTC.Sub(curTimeUTC)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "UninCrdMmbTrms->time.Since(certTknExpdatTimeUTC) : ", time.Since(certTknExpdatTimeUTC))
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTimeGap : ", coopcoMmbCntnHrCntnHrTimeGap)

		if coopcoMmbCntnHrCntnHrTimeGap.Minutes() <= 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTimeGap err : ", coopcoMmbCntnHrCntnHrTimeGap)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
	}

	// Redis 회원 접속 로그 조회 : 회원번호 등록된 정보 조회, 접속시간을 가져와서 전송 시간 차이 계산하여 10분 이내에 전송된 요청이면 오류 발생, 저장된 정보가 없으면 정상 처리
	err := rClient.GetKey(uninCrdMmbTrmsReqInfoMmbNo, &newCoopcoMmbCntnHr)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->newCoopcoMmbCntnHr : ", newCoopcoMmbCntnHr)
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->newCoopcoMmbCntnHr-->err : ", err)
	}

	// Redis 회원 접속 로그 접속 시간 제한 체크
	if len(newCoopcoMmbCntnHr.CntnHr) > 0 {
		coopcoMmbCntnHrCntnHrTime, err := time.Parse(bcncommon.TimeFormatMili, newCoopcoMmbCntnHr.CntnHr)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTime : ", coopcoMmbCntnHrCntnHrTime)
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTime-->err : ", err)
		}

		coopcoMmbCntnHrCntnHrTimeUTC := coopcoMmbCntnHrCntnHrTime.UTC()

		coopcoMmbCntnHrCntnHrTimeGap := coopcoMmbCntnHrCntnHrTimeUTC.Sub(curTimeUTC) * -1
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "UninCrdMmbTrms->time.Since(coopcoMmbCntnHrCntnHrTime) : ", time.Since(coopcoMmbCntnHrCntnHrTime))
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTimeGap : ", coopcoMmbCntnHrCntnHrTimeGap)

		// 10분 내에 접속한 요청은 비정상 요청으로 간주하고 오류 발생
		if coopcoMmbCntnHrCntnHrTimeGap.Minutes() <= 10 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTimeGap err : ", coopcoMmbCntnHrCntnHrTimeGap)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
	}

	// Redis 회원 접속 로그 없을 시 생성 또는 업데이트
	srvrTime, _ = utility.GetSrvrTime(db)
	newCoopcoMmbCntnHr.CntnHr = srvrTime.Format("2006-01-02 15:04:05.000000000")
	err = rClient.SetKey(uninCrdMmbTrmsReqInfoMmbNo, &newCoopcoMmbCntnHr, 0) //time.Minute*1
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->newCoopcoMmbCntnHr", newCoopcoMmbCntnHr)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// Redis nft 전송 로그 없을 시 생성
	if len(newCoopcoMmbNftTrmsLog.TrmsLogHr) > 0 {
		srvrTime, _ = utility.GetSrvrTime(db)
		newCoopcoMmbNftTrmsLog.MmbNo = uninCrdMmbTrmsReqInfoMmbNo
		newCoopcoMmbNftTrmsLog.NftCrdGrdCd = nftCrdGrdCdDec
		newCoopcoMmbNftTrmsLog.TrmsLogHr = srvrTime.Format("2006-01-02 15:04:05.000000000")

		err = rClient.SetKey(coopcoMmbNftTrmsHash, &newCoopcoMmbNftTrmsLog, 0) //time.Minute*1
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->coopcoMmbNftTrmsHash", coopcoMmbNftTrmsHash)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
	}

	// Redis nft 전송 로그 조회 : sha512(회원번호+nft카드등급코드) 등록된 정보 조회하여 중복된 요청인지 체크, 중복 시 오류 발생, 저장된 정보가 없으면 정상 처리
	err = rClient.GetKey(coopcoMmbNftTrmsHash, &newCoopcoMmbNftTrmsLog)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->newCoopcoMmbNftTrmsLog : ", newCoopcoMmbNftTrmsLog)
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->newCoopcoMmbNftTrmsLog-->err : ", err)
	}

	// 중복 유니온카드 지급에 대한 정책이 없어서 주석처리함
	//if len(newCoopcoMmbNftTrmsLog.TrmsLogHr) > 0 {
	//	coopcoMmbNftTrmsLogTime, err := time.Parse(bcncommon.TimeFormatMili, newCoopcoMmbNftTrmsLog.TrmsLogHr)
	//	if err != nil {
	//		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbNftTrmsLogTime : ", coopcoMmbNftTrmsLogTime)
	//		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbNftTrmsLogTime-->err : ", err)
	//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	//	}
	//	coopcoMmbNftTrmsLogTimeGap := coopcoMmbNftTrmsLogTime.Sub(srvrTime)
	//	utility.PrintLog(nil, bcncommon.SystemLogDebug, "UninCrdMmbTrms->coopcoMmbNftTrmsLogTimeGap : ", coopcoMmbNftTrmsLogTimeGap)
	//}

	// 회원 정보 조회
	resultFlag, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pUninCrdMmbTrmsReqInfo.MmbNo)
	if !resultFlag {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->GetMmbInfo-->errCd", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->GetMmbInfo-->errMsg", errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// DB 회원 휴대폰 번호와 요청정보 휴대폰 번호 같은지 체크
	if strings.Compare(pUninCrdMmbTrmsReqInfo.CphoneNo, mmbInfo.CphoneNo) != 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->cphoneno check err")
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	//// 기 지급 된 유니온 카드 조회
	//db.Table("nft_crd").Where("cur_ownr_mmb_reg_id = ?", mmbInfo.MmbRegId).Where("nft_crd_dv_cd = 'NF00100005'").Where("nft_crd_grd_cd = ?", nftCrdGrdCdDec).Where("nft_crd_st_cd = 'NF00300004'").Count(&uninCrdCnt)
	//
	//// 기 지급 된 유니온 카드 존재하면 오류
	//if uninCrdCnt > 0 {
	//	utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->uninCrdCnt", uninCrdCnt)
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
	//}

	// 요청된 nft카드등급코드에 해당하는 미사용 유니온 카드 조회
	dNftcrd := db.Select("nft_crd_reg_id, nft_crd_no, nft_crd_iss_no, nft_crd_iss_seq, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, nft_crd_nm, nft_crd_destn, nft_crd_st_cd, blkchn_dv_cd, smctrt_reg_id, trsn_id, nft_tkn_id, cur_ownr_mmb_reg_id, nft_crd_hold_dv_cd, utlty_crd_mont_yn, utlty_crd_istdt, utlty_crd_mont_reledt, biz_wlt_reg_id, cmbn_rcgn_value, cert_ky, sale_nft_crd_reg_id")
	dNftcrd = dNftcrd.Table("nft_crd")
	dNftcrd = dNftcrd.Where("nft_crd_st_cd = 'NF00300003'")
	dNftcrd = dNftcrd.Where("nft_crd_dv_cd = 'NF00100005'")
	dNftcrd = dNftcrd.Where("nft_crd_grd_cd = ?", nftCrdGrdCdDec)
	if err := dNftcrd.Order("RAND()").Limit(1).Take(&nftCrd).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->nftCrd", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 회원 지갑 정보 조회
	dMmbWlt := db.Select("mmb_reg_id, wlt_reg_seq, blkchn_dv_cd, coin_tkn_cd, wlt_nm, wlt_st_cd, prvkey_file_path, wlt_addr, wlt_psw, hold_coin_qnt, biz_wlt_reg_id, extn_wdrw_tcnt, extn_wdrw_proc_st_cd, extn_wdrw_proc_st_chgday")
	dMmbWlt = dMmbWlt.Table("mmb_wlt")
	dMmbWlt = dMmbWlt.Where("blkchn_dv_cd = 'BC00100001'")
	dMmbWlt = dMmbWlt.Where("coin_tkn_cd = 'BC00200002'")
	dMmbWlt = dMmbWlt.Where("wlt_st_cd = 'WL00100001'")
	dMmbWlt = dMmbWlt.Where("mmb_reg_id = ?", mmbInfo.MmbRegId)
	if err := dMmbWlt.First(&mmbWlt).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->nftCrd", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 판매 NFT 카드 정보 조회
	dSaleNftCrd := db.Select("sale_nft_crd_reg_id, nft_sale_no, nft_crd_dv_cd, nft_crd_grd_cd, sale_qnt, sale_cplt_qnt, nft_nm, nft_destn, sale_st_cd, sale_blkchn_dv_cd, sale_coin_tkn_cd, sale_coin_tkn_qnt, sale_legt_dv_cd, sale_legt_price, sale_img_url, regdt, regr, moddt, modifr")
	dSaleNftCrd = dSaleNftCrd.Table("sale_nft_crd")
	dSaleNftCrd = dSaleNftCrd.Where("sale_nft_crd_reg_id = ?", nftCrd.SaleNftCrdRegId)
	if err := dSaleNftCrd.First(&saleNftCrd).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->nftCrd", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// nft카드에 소유자 설정, nft 거래 정보 생성
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->Transaction rollback", pUninCrdMmbTrmsReqInfo)
		}
	}()

	srvrTime, _ = utility.GetSrvrTime(db)

	// nft카드 정보 변경
	dNftCrd := tx.Table("nft_crd").Where("nft_crd_reg_id = ?", nftCrd.NftCrdRegId)
	err = dNftCrd.Updates(map[string]interface{}{
		"cur_ownr_mmb_reg_id": mmbInfo.MmbRegId,    // 현재 보유 회원 등록 id
		"nft_crd_hold_dv_cd":  "NF00900006",        // NFT카드보유구분코드
		"nft_crd_st_cd":       "NF00300004",        // NFT카드상태코드
		"moddt":               srvrTime,            // 수정일
		"modifr":              bcncommon.SystemUsr, // 수정자
	}).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->nft_crd update", err.Error())
		return false, "CM00000001", bcncommon.E000100001Msg
	}

	// nft카드 거래 내역 생성
	nftTrscRegId := utility.MakeBizID("N", 5)
	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    nftTrscRegId,              //NFT거래등록ID
		NftCrdRegId:     nftCrd.NftCrdRegId,        //NFT카드등록ID
		InoutDvCd:       "CM00600001",              //내외부구분코드
		TrscDvCd:        "NF00800005",              //거래구분코드
		TnsfMmbRegId:    "",                        //양도회원등록ID
		TnsfWltAddr:     "",                        //양도지갑주소
		UdtkMmbRegId:    mmbInfo.MmbRegId,          //양수회원등록ID
		UdtkWltAddr:     mmbWlt.WltAddr,            //양수지갑주소
		Trddy:           srvrTime,                  //거래일
		NftTrscStCd:     "NF00700006",              //NFT거래상태코드
		TrscBlkchnDvCd:  "BC00100001",              //거래블록체인구분코드
		TrscCoinTknCd:   "",                        //거래코인토큰코드
		TrscCoinQnt:     decimal.NewFromFloat(0.0), //거래코인수량
		TrscCommCoinQnt: decimal.NewFromFloat(0.0), //거래수수료코인수량
		TrscAmt:         0,                         //거래금액
		NftTknId:        nftCrd.NftTknId,           //NFT토큰ID
		PchTrsnId:       "",                        //구매트랜잭션ID
	}
	if err := tx.Create(&crdTrscData).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->crdTrscData", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// NFT거래내역 거래완료일 설정
	srvrTime, _ = utility.GetSrvrTime(db)
	dMmbNtryCart := tx.Table("nft_crd_trsc_info").Where("nft_trsc_reg_id = ?", nftTrscRegId)
	err = dMmbNtryCart.Updates(map[string]interface{}{
		"trsc_cpldt": srvrTime, // 거래완료일
	}).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->nft_crd_trsc_info update", err.Error())
		return false, "CM00000001", bcncommon.E000100001Msg
	}

	// 판매 NFT 판매 수량 업데이트
	err = tx.Exec("update sale_nft_crd set sale_cplt_qnt = sale_cplt_qnt + 1, moddt = now() where sale_nft_crd_reg_id = ?", saleNftCrd.SaleNftCrdRegId).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->sale_nft_crd update", err.Error())
		return false, "CM00000001", bcncommon.E000100001Msg
	}
	//
	//// Redis 회원 접속 로그 조회 : 회원번호 등록된 정보 조회, 접속시간을 가져와서 전송 시간 차이 계산하여 10분 이내에 전송된 요청이면 오류 발생, 저장된 정보가 없으면 정상 처리
	//err = rClient.GetKey(uninCrdMmbTrmsReqInfoMmbNo, &newCoopcoMmbCntnHr)
	//if err != nil {
	//	tx.Rollback()
	//	utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->newCoopcoMmbCntnHr : ", newCoopcoMmbCntnHr)
	//	utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->newCoopcoMmbCntnHr-->err : ", err)
	//}
	//
	//// Redis 회원 접속 로그 접속 시간 제한 체크
	//if len(newCoopcoMmbCntnHr.CntnHr) > 0 {
	//	coopcoMmbCntnHrCntnHrTime, err := time.Parse(bcncommon.TimeFormatMili, newCoopcoMmbCntnHr.CntnHr)
	//	if err != nil {
	//		tx.Rollback()
	//		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTime : ", coopcoMmbCntnHrCntnHrTime)
	//		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTime-->err : ", err)
	//	}
	//
	//	coopcoMmbCntnHrCntnHrTimeUTC := coopcoMmbCntnHrCntnHrTime.UTC()
	//
	//	coopcoMmbCntnHrCntnHrTimeGap := coopcoMmbCntnHrCntnHrTimeUTC.Sub(curTimeUTC) * -1
	//	utility.PrintLog(nil, bcncommon.SystemLogDebug, "UninCrdMmbTrms->time.Since(coopcoMmbCntnHrCntnHrTime) : ", time.Since(coopcoMmbCntnHrCntnHrTime))
	//	utility.PrintLog(nil, bcncommon.SystemLogDebug, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTimeGap : ", coopcoMmbCntnHrCntnHrTimeGap)
	//
	//	// 10분 내에 접속한 요청은 비정상 요청으로 간주하고 오류 발생
	//	if coopcoMmbCntnHrCntnHrTimeGap.Minutes() <= 10 {
	//		tx.Rollback()
	//		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTimeGap err : ", coopcoMmbCntnHrCntnHrTimeGap)
	//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	//	}
	//}

	// 자동 스테이킹 추가

	var rwrdDataCnt int64
	dbCheckRwrdHoldStat := db.Select("COUNT(*)")
	dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Table("mmb_stk_rwrd_hold_stat")
	dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", mmbInfo.MmbRegId, bcnmafiacommon.CoinTknKlayMafi, nftCrd.BlkchnDvCd)
	dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Limit(1).Find(&rwrdDataCnt)
	if err := dbCheckRwrdHoldStat.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->mmb_stk_rwrd_hold_stat count", err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	srvrTime, errMsg = utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->mmb_stk_rwrd_hold_stat GetSrvrTime err", errMsg)
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	// 회원스테이킹보상보유현황 데이터가 없으면 생성
	if rwrdDataCnt == 0 {
		rwrdHoldStatInfo := dbmlmafiastk.MmbStkRwrdHoldStat{
			MmbRegId:    mmbInfo.MmbRegId,
			BlkchnDvCd:  nftCrd.BlkchnDvCd,
			CoinTknCd:   bcnmafiacommon.CoinTknKlayMafi,
			TotRwrdQnt:  decimal.Zero,
			TotWitdrQnt: decimal.Zero,
			Regdt:       srvrTime,
		}

		if err := tx.Create(&rwrdHoldStatInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->rwrdHoldStatInfo Create", err.Error())
			return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
		}
	}

	var regSeq int64
	dbSeqInfo := db.Raw("SELECT fn_get_mmb_nft_crd_stk_hist_seq()").Scan(&regSeq)
	if err := dbSeqInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->fn_get_mmb_nft_crd_stk_hist_seq", err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	stkHist := dbmlmafiastk.MmbNftCrdStkHist{
		MmbRegId:      mmbInfo.MmbRegId,
		NftCrdRegId:   nftCrd.NftCrdRegId,
		RegSeq:        regSeq,
		NftCrdStkStCd: "NF00400001",
		StkRegdt:      srvrTime,
		Regdt:         srvrTime,
	}

	dbStkHistInfo := tx.Omit("stk_reledt, moddt").Create(&stkHist)
	if err := dbStkHistInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->MmbNftCrdStkHist create", err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	nftCrdInfoUpdate := tx.Table("nft_crd").Where("nft_crd_reg_id = ?", nftCrd.NftCrdRegId).
		Updates(map[string]interface{}{
			"nft_crd_st_cd": "NF00300005",
		})
	nftCrdInfoUpdateValidErr := nftCrdInfoUpdate.Error
	if nftCrdInfoUpdateValidErr != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->Updates nft_crd nft_crd_st_cd", nftCrdInfoUpdateValidErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->Transaction rollback", pUninCrdMmbTrmsReqInfo)
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms->Commit Error", txErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	coopcoNftCrdIssuReqHistUpdateValid := db.Table("coopco_nft_crd_issu_req_hist").Where("req_no = ?", reqNo).
		Updates(map[string]interface{}{
			"nft_crd_reg_id": nftCrd.NftCrdRegId,
		})
	coopcoNftCrdIssuReqHistUpdateValidErr := coopcoNftCrdIssuReqHistUpdateValid.Error
	if coopcoNftCrdIssuReqHistUpdateValidErr != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->Updates coopco_nft_crd_issu_req_hist nft_crd_reg_id", coopcoNftCrdIssuReqHistUpdateValidErr.Error())
		utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->Updates coopco_nft_crd_issu_req_hist nft_crd_reg_id:reqNo", reqNo)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}
