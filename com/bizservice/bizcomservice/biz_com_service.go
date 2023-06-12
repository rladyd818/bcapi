package bizcomservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"database/sql"
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
	"net/http"
)

var (
	useConfig = utility.GetConfig()
)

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
		comCdInfo     bmlcommon.ComCdInfo
	)

	d := db.Select("com_cd,com_cd_nm")
	d = d.Table("com_cd_info")
	d = d.Where("com_cd_grp_id = ?", pComGrpCd)
	d = d.Where("use_yn = 'Y'")
	d = d.Order("srt_seq")
	if err := d.Scan(&comCdInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetComCdList-->comCdInqReply", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, comCdInqReply
	}
	comCdInqReply.ComCdList = append(comCdInqReply.ComCdList, comCdInfo)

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
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlcommon.SefCertReqNoIssuReply{}
	}

	req.Header.Add("Content-Type", "application/json; charset=utf-8")

	resData, res := utility.DoClient(req)
	defer res.Body.Close()

	if err := json.Unmarshal(resData, &sefCertReqNoIssuInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertReqNoIssu->Unmarshal", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlcommon.SefCertReqNoIssuReply{}
	}

	if !sefCertReqNoIssuInfo.ScssYn {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertReqNoIssu->sefCertReqNoIssuInfo.ScssYn == false", bcncommon.E000100021Msg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlcommon.SefCertReqNoIssuReply{}
	}
	rClient := utility.RedisInit()
	defer rClient.Close()

	// 세션토큰, 본인인증 요청번호를 레디스에 저장
	if err := rClient.SetKey(bcncommon.SmsSefCertRedisKeyPrefix+pMmbInfo.SessionToken, sefCertReqNoIssuInfo.SefCertReqNo, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertReqNoIssu->SetKey", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, bmlcommon.SefCertReqNoIssuReply{}
	}

	reply.SefCertReqNo = sefCertReqNoIssuInfo.SefCertReqNo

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

	if err := rClient.GetKey(bcncommon.SmsSefCertRedisKeyPrefix+pMmbInfo.SessionToken, &redisSefCertReqNo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SefCertInfoReg->GetKey", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	defer func() {
		// 본인인증용 레디스 키 삭제 -> "본인인증요청번호 발급 요청"부터 재시도 해야함
		if err := rClient.DelKey(bcncommon.SmsSefCertRedisKeyPrefix + pMmbInfo.SessionToken); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg->DelKey", err)
		}
	}()

	if pRequest.SefCertReqNo != redisSefCertReqNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg->GetKey", bcncommon.E000100022Msg)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	strAesDecVal, aesErr := utility.Ase256cbcDec(pRequest.SefCertInfo, useConfig.SmsSvcSitePwd)
	if len(aesErr) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg->Ase256cbcDec", aesErr)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	var sefCertInfo bmlcommon.SefCertInfo
	if err := json.Unmarshal([]byte(strAesDecVal), &sefCertInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg->Unmarshal", err)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	// NICE 응답 메시지의
	if !sefCertInfo.ScssYn || sefCertInfo.SefCertReqNo != pRequest.SefCertReqNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", fmt.Sprintf("sefCertInfo.ScssYn=%v\n, ", sefCertInfo.ScssYn))
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", fmt.Sprintf("sefCertInfo.SefCertReqNo=%v\n, ", sefCertInfo.SefCertReqNo))
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", fmt.Sprintf("pRequest.SefCertReqNo=%v\n, ", pRequest.SefCertReqNo))
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	switch sefCertInfo.DomfgrDvCd {
	case "0":
		sefCertInfo.DomfgrDvCd = bcncommon.DomfgrDvCdDmst
	case "1":
		sefCertInfo.DomfgrDvCd = bcncommon.DomfgrDvCdFrnr
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg", "invalid sefCertInfo", fmt.Sprintf("sefCertInfo.DomfgrDvCd=%s\n", sefCertInfo.DomfgrDvCd))
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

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

	dbMmbSefCertInfoUpdate := db.Table("mmb_info").Where("mmb_no = ? AND cphone_no = ? AND cphone_sef_cert_yn = 'N'", pRequest.MmbNo, sefCertInfo.CphoneNo)
	dbMmbSefCertInfoUpdate = dbMmbSefCertInfoUpdate.UpdateColumns(map[string]interface{}{
		"ci":                 utility.MakeHash(sefCertInfo.Ci), // CI(hash)
		"gndr_cd":            sefCertInfo.GndrCd,               // 성별코드
		"birthdt":            sefCertInfo.Birthdt,              // 생년월일
		"domfgr_dv_cd":       sefCertInfo.DomfgrDvCd,           // 내외국인구분코드
		"cphone_sef_cert_yn": "Y",                              // 휴대폰본인인증여부
		"cphone_sef_certdt":  sql.NullTime{Time: srvrTime, Valid: true},
	})

	if err := dbMmbSefCertInfoUpdate.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg->UpdateColumns", err)
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	if dbMmbSefCertInfoUpdate.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SefCertInfoReg->UpdateColumns", "dbMmbSefCertInfoUpdate.RowsAffected == 0")
		return false, bcncommon.E000100020, bcncommon.E000100020Msg
	}

	return true, "", ""
}
