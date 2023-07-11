package bizcomservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

var (
	useConfig = utility.GetConfig()
)

const EncSefCertInfoPrefix string = "Salted__"

func init() {
}

// GetComCdList : 공통코드 목록 조회
// @Summary :
// @Description :
// @Param
// @Return []dbmlcommon.SearchComGrpCdList, bool, string, string
func GetComCdList(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComGrpCd string) (bool, string, string, bmlcommon.ComCdInqReply) {

	var (
		errCd         string // 오류코드
		errMsg        string // 오류메시지
		comCdInqReply bmlcommon.ComCdInqReply
	)

	d := db.Select("com_cd,com_cd_nm")
	d = d.Table("com_cd_info")
	d = d.Where("com_cd_grp_id = ?", pComGrpCd)
	d = d.Where("use_yn = 'Y'")
	d = d.Order("srt_seq")
	if err := d.Scan(&comCdInqReply.ComCdList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetComCdList-->comCdInqReply", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, comCdInqReply
	}

	if comCdInqReply.ComCdList == nil {
		comCdInqReply.ComCdList = make([]bmlcommon.ComCdInfo, 0)
	}

	return true, errCd, errMsg, comCdInqReply
}

// GetMenuComCdList : 화면별 공통코드 목록 조회
// @Summary :
// @Description :
// @Param
// @Return []dbmlcommon.SearchComGrpCdList, bool, string, string
func GetMenuComCdList(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMenuCd string) (bool, string, string, []bmlcommon.ComGrpCdList) {

	var (
		errCd        string // 오류코드
		errMsg       string // 오류메시지
		comCdGrpList []bmlcommon.ComCdGrp
		comCdGrpInfo bmlcommon.ComCdGrp
		comGrpCdList []bmlcommon.ComGrpCdList
		comCdList    []bmlcommon.ComCdInfo
	)

	d := db.Select("com_cd_grp_id,com_cd_grp_nm")
	d = d.Table("com_cd_grp")

	switch pMenuCd {
	case "CM00400003":
		d = d.Where("com_cd_grp_id IN (?)", []string{"IC001", "IC002", "IC003"}) // 보험사관리
	default:
	}

	d = d.Where("use_yn = 'Y'")
	rows, err := d.Scan(&comCdGrpList).Rows()
	defer rows.Close()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetComCdList-->comCdGrpList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, comGrpCdList
	}

	for rows.Next() {
		if err := db.ScanRows(rows, &comCdGrpInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetComCdList-->comCdGrpList", err)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, comGrpCdList
		}
		d1 := db.Select("com_cd,com_cd_nm")
		d1 = d1.Table("com_cd_info")
		d1 = d1.Where("com_cd_grp_id = ?", comCdGrpInfo.ComCdGrpCd)
		d1 = d1.Where("use_yn = 'Y'")
		d1 = d1.Order("srt_seq")
		if err := d1.Scan(&comCdList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetComCdList-->comCdList", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, comGrpCdList
		}

		dummyComGrpCdList := bmlcommon.ComGrpCdList{
			ComCdGrpCd: comCdGrpInfo.ComCdGrpCd,
			ComCdGrpNm: comCdGrpInfo.ComCdGrpNm,
			ComCdList:  comCdList,
		}
		comGrpCdList = append(comGrpCdList, dummyComGrpCdList)
	}

	return true, errCd, errMsg, comGrpCdList
}

// SefCertReqNoIssu : 본인인증 요청번호 발급 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacommon.SefCertReqNoIssuReq
// @Return bmlmafiacommon.SefCertReqNoIssuReply, bool, string, string
func SefCertReqNoIssu(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlcommon.SefCertReqNoIssuReq) (bool, string, string, bmlcommon.SefCertReqNoIssuReply) {

	var (
		reply                bmlcommon.SefCertReqNoIssuReply
		sefCertReqNoIssuInfo bmlcommon.SefCertReqNoIssuInfo
	)

	req, err := http.NewRequest(http.MethodPost, "https://nice.reappay.net/check-pay-plus/request", nil)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertReqNoIssu->NewRequest", err)
		return false, bcncommon.E000100020, bcncommon.E000100001Msg, bmlcommon.SefCertReqNoIssuReply{}
	}

	req.Header.Add("Content-Type", "application/json; charset=utf-8")

	resData, res := utility.DoClient(req)
	defer res.Body.Close()

	if err := json.Unmarshal(resData, &sefCertReqNoIssuInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertReqNoIssu->Unmarshal", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlcommon.SefCertReqNoIssuReply{}
	}

	if !sefCertReqNoIssuInfo.ScssYn {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertReqNoIssu", bcncommon.E000100021Msg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlcommon.SefCertReqNoIssuReply{}
	}
	rClient := utility.RedisInit()
	defer rClient.Close()

	// 본인인증 요청번호를 레디스에 저장
	if err := rClient.SetKey(bcncommon.SmsSefCertRedisKeyPrefix+pMmbInfo.SessionToken, sefCertReqNoIssuInfo.SefCertReqNo, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertReqNoIssu->SetKey", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlcommon.SefCertReqNoIssuReply{}
	}

	reply.SefCertReqNo = sefCertReqNoIssuInfo.SefCertReqNo
	reply.CrypData = sefCertReqNoIssuInfo.CrypData

	return true, "", "", reply
}

// SefCertInfoReg : 본인인증 정보 등록 요청
// @Summary : NICE 본인인증 결과를 바탕으로 회원정보를 업데이트함
// @Description : 암호화된 NICE 본인인증 응답메시지를 AES256 키로 복호화한 뒤, 유효성 검사 후 회원정보 업데이트
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacommon.SefCertInfoRegReq
// @Return bool, string, string
func SefCertInfoReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlcommon.SefCertInfoRegReq) (bool, string, string) {

	var redisSefCertReqNo string

	rClient := utility.RedisInit()
	defer rClient.Close()

	// 세션토큰으로 본인인증요청번호 조회
	if err := rClient.GetKey(bcncommon.SmsSefCertRedisKeyPrefix+pMmbInfo.SessionToken, &redisSefCertReqNo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->GetKey", err)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}
	defer func() {
		// 본인인증용 레디스 키 삭제 -> "본인인증요청번호 발급 요청"부터 재시도 해야함
		if err := rClient.DelKey(bcncommon.SmsSefCertRedisKeyPrefix + pMmbInfo.SessionToken); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->DelKey", err)
		}
	}()

	// 동일한 세션에서 생성된 본인인증 요청이 아닌 경우 오류 반환
	if pRequest.SefCertReqNo != redisSefCertReqNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", bcncommon.E000100022Msg)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	decodedData, err := base64.StdEncoding.DecodeString(pRequest.SefCertInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->DecodeString", bcncommon.E000100020Msg)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	// NICE 본인인증 정보 복호화
	aesDecVal, err := SefCertDec(decodedData, []byte(useConfig.SmsSvcSitePwd))
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->Ase256cbcDec->SefCertDec", err)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	var sefCertInfo bmlcommon.SefCertInfo
	if err := json.Unmarshal(aesDecVal, &sefCertInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->Unmarshal", err)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	// NICE 본인인증 성공여부 확인
	if !sefCertInfo.ScssYn {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", fmt.Sprintf("sefCertInfo.ScssYn=%v\n, ", sefCertInfo.ScssYn))
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	// 복호화된 인증정보 중 본인인증 요청번호가 레디스의 본인인증 요청번호와 일치하는지 확인
	if sefCertInfo.SefCertReqNo != redisSefCertReqNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", bcncommon.E000100022, bcncommon.E000100022Msg)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", fmt.Sprintf("sefCertInfo.SefCertReqNo=%v\n, ", sefCertInfo.SefCertReqNo))
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", fmt.Sprintf("pRequest.SefCertReqNo=%v\n, ", pRequest.SefCertReqNo))
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	// 내외국인 구분코드 보정(0-내국인, 1-외국인)
	switch sefCertInfo.DomfgrDvCd {
	case "0":
		sefCertInfo.DomfgrDvCd = bcncommon.DomfgrDvCdDmst
	case "1":
		sefCertInfo.DomfgrDvCd = bcncommon.DomfgrDvCdFrnr
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", "invalid sefCertInfo", fmt.Sprintf("sefCertInfo.DomfgrDvCd=%s\n", sefCertInfo.DomfgrDvCd))
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	// 성별코드 보정(0-여자, 1-남자)
	switch sefCertInfo.GndrCd {
	case "0":
		sefCertInfo.GndrCd = bcncommon.GndrCdFeMale
	case "1":
		sefCertInfo.GndrCd = bcncommon.GndrCdMale
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", "invalid sefCertInfo", fmt.Sprintf("sefCertInfo.GndrCd=%s\n", sefCertInfo.GndrCd))
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	dbMmbSefCertInfoUpdate := db.Table("mmb_info").Where("mmb_no = ?", pRequest.MmbNo)
	dbMmbSefCertInfoUpdate = dbMmbSefCertInfoUpdate.UpdateColumns(map[string]interface{}{
		"ci":                 utility.MakeHash(sefCertInfo.Ci), // CI(hash)
		"gndr_cd":            sefCertInfo.GndrCd,               // 성별코드
		"birthdt":            sefCertInfo.Birthdt,              // 생년월일
		"korn_nm":            sefCertInfo.Nm,                   // 성명
		"domfgr_dv_cd":       sefCertInfo.DomfgrDvCd,           // 내외국인구분코드
		"sms_cphone_no":      sefCertInfo.CphoneNo,             // 휴대폰번호
		"cphone_sef_cert_yn": "Y",                              // 휴대폰본인인증여부
		"cphone_sef_certdt":  sql.NullTime{Time: srvrTime, Valid: true},
	})

	if err := dbMmbSefCertInfoUpdate.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->UpdateColumns", err)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	if dbMmbSefCertInfoUpdate.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", "dbMmbSefCertInfoUpdate.RowsAffected == 0")
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	return true, "", ""
}

// SefCertInfoVrfc : 본인 인증 정보 검증
// @Summary :
// @Description :
// NICE 본인인증 정보를 복호화한 뒤
//  1. 현재 회원세션에서 생성된 본인인증 요청인지 검증
//  2. 복호화된 CI의 해시값과 DB 회원정보의 CI 일치여부 검증
//
// @Param pMmbInfo bmlmafiamem.MmbInfo, pSefCertInfo string
// @Return bool, string, string
func SefCertInfoVrfc(pMmbInfo bmlmafiamem.MmbInfo, pSefCertInfo string) (bool, string, string) {

	// 본인인증을 진행하지 않은 회원일 경우 오류 메시지 반환
	if pMmbInfo.CphoneSefCertYn != "Y" {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg", "pMmbInfo.CphoneSefCertYn=", pMmbInfo.CphoneSefCertYn)
		return false, bcncommon.E000100023, bcncommon.E000100023Msg
	}

	// NICE 본인인증 정보 복호화
	aesDecVal, err := SefCertDec([]byte(pSefCertInfo), []byte(useConfig.SmsSvcSitePwd))
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->Ase256cbcDec", err)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	var sefCertInfo bmlcommon.SefCertInfo
	if err := json.Unmarshal(aesDecVal, &sefCertInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->Unmarshal", err)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	// NICE 본인인증 성공여부 확인
	if !sefCertInfo.ScssYn {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg", "sefCertInfo.ScssYn=", sefCertInfo.ScssYn)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	// 세션토큰으로 본인인증요청번호 조회
	var redisSefCertReqNo string
	if err := rClient.GetKey(bcncommon.SmsSefCertRedisKeyPrefix+pMmbInfo.SessionToken, &redisSefCertReqNo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->GetKey", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	defer func() {
		// 본인인증용 레디스 키 삭제 -> "본인인증요청번호 발급 요청"부터 재시도 해야함
		if err := rClient.DelKey(bcncommon.SmsSefCertRedisKeyPrefix + pMmbInfo.SessionToken); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->DelKey", err)
		}
	}()

	// 현재 세션으로 조회한 본인인증 요청번호와 NICE응답의 본인인증 요청번호가 다른 경우 오류 반환
	if sefCertInfo.SefCertReqNo != redisSefCertReqNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", fmt.Sprintf("sefCertInfo.SefCertReqNo=%v\n, ", sefCertInfo.SefCertReqNo))
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", fmt.Sprintf("redisSefCertReqNo=%v\n, ", redisSefCertReqNo))
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	hashCi := utility.MakeHash(sefCertInfo.Ci)

	// 복호화한 인증정보의 CI와 회원정보의 CI를 비교
	if pMmbInfo.Ci != hashCi {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", fmt.Sprintf("sefCertInfo.Ci=%v\n, ", hashCi))
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", fmt.Sprintf("pMmbInfo.Ci=%v\n, ", pMmbInfo.Ci))
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	return true, "", ""
}

func SefCertDec(data []byte, passphrase []byte) ([]byte, error) {
	// 암호화된 본인인증 정보가 "Salted__"로 시작하는지 확인
	if !strings.HasPrefix(string(data), EncSefCertInfoPrefix) {
		utility.PrintLog(nil, bcncommon.SystemLogError, "SefCertDec")
		return []byte{}, errors.New("invalid encrypted data")
	}

	// Salted__ 이후 8자리를 salt 값으로 할당
	var salt = data[8:16]

	// passphrase와 salt로 key와 iv 추출
	key, iv := utility.DeriveKeyAndIv(passphrase, salt)
	// fmt.Printf("derived key --------------------------------> %v\n", string(key))
	// fmt.Printf("derived iv ---------------------------------> %v\n", string(iv))
	// fmt.Printf("passphrase ---------------------------------> %v\n", string(passphrase))
	// fmt.Printf("passphrase[:16] ----------------------------> %v\n", string(passphrase[:16]))

	// AES256CBC, PKCS5 패딩방식으로 복호화
	slicedData := string(data)[16:]
	res := utility.AESCBCPKCS5Decrypt([]byte(slicedData), key, string(iv))

	return res, nil
}
