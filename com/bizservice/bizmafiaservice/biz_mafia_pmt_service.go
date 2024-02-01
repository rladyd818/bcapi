package bizmafiaservice

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiapmt "bcapi/com/bizconst/mafia/pmt"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiapmt "bcapi/com/bizmodels/mafia/pmt"
	"bcapi/lib/awssdk"
	"bcapi/lib/utility"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	dbmlmafiapmt "bcapi/database/dbmodels/mafia/pmt"

	"gorm.io/gorm"
)

// PmtMetdListInqReqInfo : 결제수단 목록 조회
// @Summary :
// @Description :
func PmtMetdListInqReqInfo(db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiapmt.PmtMetdListInqReply) {
	var ret bmlmafiapmt.PmtMetdListInqReply

	// 결제 수단 상태코드가 '사용'으로 되어있는 것만 조회
	dbMmbLegtPmtMetdInfo := db.Select("pmt_metd_no, pmt_metd_nm, pmt_metd_reg_no, rps_pmt_metd_yn as rps_pmt_yn, srt_seq")
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Table("mmb_legt_pmt_metd_info")
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Where("mmb_reg_id = ? AND pmt_metd_st_cd = ?", pMmbInfo.MmbRegId, bcnmafiapmt.PmtMetdStCdUse)
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Scopes(utility.MblePaginate(int(pPmtMetdListInq.PageNo), int(pPmtMetdListInq.Pagerecnum), "srt_seq ASC"))
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Scan(&ret.PmtMetdList)
	if err := dbMmbLegtPmtMetdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PmtMetdListInqReqInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001, err.Error())
		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, bmlmafiapmt.PmtMetdListInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.PmtMetdList == nil {
		ret.PmtMetdList = make([]bmlmafiapmt.PmtMetd, 0)
	}

	return true, "", "", ret
}

// CrdtcrdRegReqJob : 신용카드 등록
// @Summary :
// @Description :
func CrdtcrdRegReqJob(db *gorm.DB, pCrdtcrdReg *bmlmafiapmt.CrdtcrdReg, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {
	// 회원이 가진 빌링키 카운트
	var srtSeq int64
	dbMmbLegtPmyMetdInfo := db.Select("COUNT(*)")
	dbMmbLegtPmyMetdInfo = dbMmbLegtPmyMetdInfo.Table("mmb_legt_pmt_metd_info")
	dbMmbLegtPmyMetdInfo = dbMmbLegtPmyMetdInfo.Where("mmb_reg_id = ? AND pmt_metd_dv_cd = ?", pMmbInfo.MmbRegId, pCrdtcrdReg.PmtMetdDvCd)
	dbMmbLegtPmyMetdInfo = dbMmbLegtPmyMetdInfo.Take(&srtSeq)
	if err := dbMmbLegtPmyMetdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002, err.Error())
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	rpsPmtMetd := "N"
	if srtSeq == 0 {
		rpsPmtMetd = "Y"
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 결제수단 기본정보 선 작성(등록상태)
	legtPmtMetdInfo := dbmlmafiapmt.MmbLegtPmtMetdInfo{
		PmtMetdRegId: utility.MakeBizID("PM", 4),
		MmbRegId:     pMmbInfo.MmbRegId,
		PmtMetdNo:    utility.MakeBizNumber("CM", 18),
		PmtMetdDvCd:  pCrdtcrdReg.PmtMetdDvCd,
		PmtMetdStCd:  bcnmafiapmt.PmtMetdStCdRegistered,
		PmtMetdRegNo: "",
		RpsPmtMetdYn: rpsPmtMetd,
		SrtSeq:       srtSeq + 1,
		Regdt:        srvrTime,
	}
	if err := db.Create(legtPmtMetdInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002, err.Error())
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	// aws secrets manager에서 저장된 key-value쌍 데이터들을 가져옴
	var secrets utility.Secrets
	smClient, err := awssdk.NewSecretsManagerClient()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->NewSecretsManagerClient")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002, err.Error())
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	value, err := smClient.GetSecretValue(bmlcommon.GetConfig().PgSecretName)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->GetSecretValue")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002, err.Error())
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	if err := json.Unmarshal([]byte(value), &secrets); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Unmarshal")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002, err.Error())
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	// pg사의 계정정보로 로그인 후 토큰발급
	err, loginRes := utility.Login(secrets)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Login err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002, err.Error())
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	if !utility.ResValidator(&loginRes).ResValid() {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Login response err", "loginRes.Status: ", loginRes.Status, "loginRes.Message: ", loginRes.Message)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002)
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	// 카드정보를 AES256/CBC/PKCS5Padding으로 암호화
	cardInfo := utility.CardInfo{
		CardNumber: pCrdtcrdReg.CrdNo,
		ExpireYy:   pCrdtcrdReg.ValdTrmYear,
		ExpireMm:   pCrdtcrdReg.ValdTrmMm,
		Password:   pCrdtcrdReg.Pwd,
		Birthday:   pCrdtcrdReg.PsnlBzCertInfo,
		Timestamp:  strconv.FormatInt(time.Now().UnixMilli(), 10),
	}
	err, encryptedData := utility.EncrypteCardInfo(secrets.ID, "billkeyregist", loginRes.Content.JTI, cardInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->EncrypteCardInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002, err.Error())
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	// 빌키등록 요청
	registInfo := utility.BillKeyRegistReq{
		CardNumber:    pCrdtcrdReg.CrdNo,
		ExpiryDate:    pCrdtcrdReg.ValdTrmMm + pCrdtcrdReg.ValdTrmYear,
		Password:      pCrdtcrdReg.Pwd,
		UserInfo:      pCrdtcrdReg.PsnlBzCertInfo,
		EncryptedData: encryptedData,
		EncryptYn:     "Y",
		Payload:       "",
	}
	err, registRes := utility.BillKeyApiRequest(loginRes.Content.AccessToken, "billkeyregist", registInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->BillKeyApiRequest")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002, err.Error())
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	if !utility.ResValidator(&registRes).ResValid() {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002)
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	legtPmtMetdInfo.PmtMetdNm = *registRes.Content.IssuerCardType
	legtPmtMetdInfo.PmtTkn = *registRes.Content.BillingToken
	legtPmtMetdInfo.PmtMetdStCd = bcnmafiapmt.PmtMetdStCdUse
	legtPmtMetdInfo.PmtMetdRegNo = *registRes.Content.MaskedCardNumber
	legtPmtMetdInfo.Moddt = sql.NullTime{Valid: true, Time: srvrTime}

	// 결제수단 업데이트 (사용)
	if err := db.Table("mmb_legt_pmt_metd_info").Updates(legtPmtMetdInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Updates")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600002, err.Error())
		return false, bcnmafiacommon.E001600002, bcnmafiacommon.E001600002Msg
	}

	return true, "", ""
}

// CrdtcrdDelReqJob : 신용카드 삭제
// @Summary :
// @Description :
func CrdtcrdDelReqJob(db *gorm.DB, pCrdtcrdDel *bmlmafiapmt.CrdtcrdDel, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {
	// 결제수단 정보 찾음
	var mmbLegtPmtMetdInfo dbmlmafiapmt.MmbLegtPmtMetdInfo
	dbInfo := db.Table("mmb_legt_pmt_metd_info")
	dbInfo = dbInfo.Where("mmb_reg_id = ? AND pmt_metd_no = ?", pMmbInfo.MmbRegId, pCrdtcrdDel.PmtMetdNo)
	dbInfo = dbInfo.Take(&mmbLegtPmtMetdInfo)
	if err := dbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600003, err.Error())
		return false, bcnmafiacommon.E001600003, bcnmafiacommon.E001600003Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 결제수단 상태 변경 (삭제, 대표카드 지움)
	dbBillkeyDelete := tx.Table("mmb_legt_pmt_metd_info")
	dbBillkeyDelete = dbBillkeyDelete.Where("mmb_reg_id = ? AND pmt_metd_no = ?", pMmbInfo.MmbRegId, pCrdtcrdDel.PmtMetdNo)
	dbBillkeyDelete = dbBillkeyDelete.Updates(map[string]interface{}{
		"pmt_metd_st_cd":  bcnmafiapmt.PmtMetdStCdDeleted,
		"rps_pmt_metd_yn": "N",
		"moddt":           srvrTime,
	})
	if err := dbBillkeyDelete.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Updates")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004, err.Error())
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	// '사용'상태로 등록되어있는 다른 신용카드가 있는지 확인
	var pmtMetdRemainInfo dbmlmafiapmt.MmbLegtPmtMetdInfo
	dbRemainInfo := tx.Table("mmb_legt_pmt_metd_info")
	dbRemainInfo = dbRemainInfo.Where("mmb_reg_id = ? AND pmt_metd_no != ? AND pmt_metd_st_cd = ?", pMmbInfo.MmbRegId, pCrdtcrdDel.PmtMetdNo, bcnmafiapmt.PmtMetdStCdUse)
	dbRemainInfo = dbRemainInfo.Order("srt_seq ASC").Limit(1).Find(&pmtMetdRemainInfo)
	if err := dbRemainInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600003, err.Error())
		return false, bcnmafiacommon.E001600003, bcnmafiacommon.E001600003Msg
	}

	// 삭제처리한 카드가 대표카드로 설정되어있는 경우
	if strings.Compare(mmbLegtPmtMetdInfo.RpsPmtMetdYn, "Y") == 0 && dbRemainInfo.RowsAffected > 0 {

		// '사용'상태로 등록되어 있는 카드중에 등록된 시기가 가장 빠른 카드를 대표카드로 재설정
		pmtMetdRemainInfo.RpsPmtMetdYn = "Y"
		if err := tx.Table("mmb_legt_pmt_metd_info").Updates(&pmtMetdRemainInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600003, err.Error())
			return false, bcnmafiacommon.E001600003, bcnmafiacommon.E001600003Msg
		}
	}

	// aws secrets manager에서 저장된 key-value쌍 데이터들을 가져옴
	var secrets utility.Secrets
	smClient, err := awssdk.NewSecretsManagerClient()
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->NewSecretsManagerClient")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004, err.Error())
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	value, err := smClient.GetSecretValue(bmlcommon.GetConfig().PgSecretName)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->GetSecretValue")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004, err.Error())
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	if err := json.Unmarshal([]byte(value), &secrets); err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Unmarshal")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004, err.Error())
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	// pg사의 계정정보로 로그인 후 토큰발급
	err, loginRes := utility.Login(secrets)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Login err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004, err.Error())
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	if !utility.ResValidator(&loginRes).ResValid() {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Login response err", "loginRes.Status: ", loginRes.Status, "loginRes.Message: ", loginRes.Message)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004)
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	// pg에 등록한 빌링키 등록취소
	cancelInfo := utility.BillKeyCancelReq{
		BillingToken: mmbLegtPmtMetdInfo.PmtTkn,
		Payload:      "",
	}
	err, cancelRes := utility.BillKeyApiRequest(loginRes.Content.AccessToken, "billkeycancel", cancelInfo)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->BillKeyApiRequest err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004, err.Error())
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	if !utility.ResValidator(&cancelRes).ResValid() {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->BillKeyApiRequest response err", "cancelRes.Status: ", cancelRes.Status, "cancelRes.Message: ", cancelRes.Message)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004)
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Commit")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004, err.Error())
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	return true, "", ""
}

// RpsPmtMetdSettpReqJob : 대표 결제 수단 설정
// @Summary :
// @Description :
func RpsPmtMetdSettpReqJob(db *gorm.DB, pRpsPmtMetdSettp *bmlmafiapmt.RpsPmtMetdSettp, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {

	srvrTime, _ := utility.GetSrvrTime(db)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 기존에 등록된 대표 결제 수단은 등록해제
	if err := tx.Table("mmb_legt_pmt_metd_info").Where("mmb_reg_id = ? AND rps_pmt_metd_yn = 'Y'", pMmbInfo.MmbRegId).Updates(map[string]interface{}{
		"rps_pmt_metd_yn": "N",
		"moddt":           srvrTime,
	}).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Updates")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004, err.Error())
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	// 새롭게 대표 결제 수단으로 등록
	if err := tx.Table("mmb_legt_pmt_metd_info").Where("mmb_reg_id = ? AND pmt_metd_no = ?", pMmbInfo.MmbRegId, pRpsPmtMetdSettp.PmtMetdNo).Updates(map[string]interface{}{
		"rps_pmt_metd_yn": "Y",
		"moddt":           srvrTime,
	}).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Updates")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004, err.Error())
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdRegReqJob-->Commit")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600004, err.Error())
		return false, bcnmafiacommon.E001600004, bcnmafiacommon.E001600004Msg
	}

	return true, "", ""
}
