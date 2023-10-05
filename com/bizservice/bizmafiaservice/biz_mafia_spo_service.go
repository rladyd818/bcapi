package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bcnmafiaspo "bcapi/com/bizconst/mafia/spo"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiapint "bcapi/com/bizmodels/mafia/pint"
	bmlmafiaspo "bcapi/com/bizmodels/mafia/spo"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	dbmlmafiaspo "bcapi/database/dbmodels/mafia/spo"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"fmt"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"time"
)

// Spos : 후원
// @Summary : 후원자의 보유 포인트 감소, 카르텔 개설자의 보유 포인트 증가
// @Description :
func Spos(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaspo.SposReq) (bool, string, string, bmlmafiaspo.SposReply) {

	var reply bmlmafiaspo.SposReply

	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pRequest.Pin_No)
	if strings.Compare(pMmbInfo.PinNo, hashPinNo) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Spos", "incorrect pin number")
		return false, bcnmafiacommon.E002000001, bcnmafiacommon.E002000001Msg, reply
	}

	// 카르텔 가입상태 확인
	cartNEntyV110, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg(), reply
	}

	// 카르텔개설자 등록ID 조회
	var cartMasterMmbInfo bmlmafiamem.MmbInfo
	dbCartMasterRegId := db.Select("mi.mmb_no, mi.mmb_reg_id").Table("mmb_ntry_cart_info mnci")
	dbCartMasterRegId = dbCartMasterRegId.Joins("JOIN cart_mmb_grd cmg ON mnci.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id")
	dbCartMasterRegId = dbCartMasterRegId.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mnci.mmb_reg_id")
	dbCartMasterRegId = dbCartMasterRegId.Where("cmg.cart_reg_id = ? AND cmg.cart_mmb_dv_cd = ?", cartNEntyV110.CartRegId, bcnmafiacart.CartMmbDvMaster)
	dbCartMasterRegId = dbCartMasterRegId.Group("cmg.cart_mmb_grd_reg_id")
	if err := dbCartMasterRegId.Scan(&cartMasterMmbInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->Scan(&cartMasterMmbRegId)", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	if dbCartMasterRegId.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos", fmt.Sprintf("num of masters of cartel[%s] : %d", cartNEntyV110.CartRegId, dbCartMasterRegId.RowsAffected))
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 포인트 조회
	var pintRegId string
	dbPintRegId := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy).Find(&pintRegId)
	if err := dbPintRegId.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->Find", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	if dbPintRegId.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos", "pint is not unique, dbPint.RowsAffected: ", dbPintRegId.RowsAffected)
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 후원자의 포인트 조회 및 상태체크
	ok, errCd, errMsg, senderHoldPint := GetMmbHoldPintInfo(db, pMmbInfo, pMmbInfo.MmbRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}
	if strings.Compare(senderHoldPint.MmbHoldPintStCd, bcnmafiapint.MmbHoldPintStCdInProgress) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Spos", fmt.Sprintf("sender: %#v", senderHoldPint))
		return false, bcnmafiacommon.E002000003, bcnmafiacommon.E002000003Msg, reply
	}

	// 후원자의 보유 포인트가 부족한 경우
	if senderHoldPint.HoldPint < pRequest.SposPint {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Spos", fmt.Sprintf("insufficient point balance, HoldPint: %d < SposPint: %d", senderHoldPint.HoldPint, pRequest.SposPint))
		return false, bcnmafiacommon.E002000005, bcnmafiacommon.E002000005Msg, reply
	}

	// 카르텔 개설자의 후원 보유 포인트 조회
	ok, errCd, errMsg, masterHoldPint := GetCartMmbHoldSposPintInfo(db, pMmbInfo, cartMasterMmbInfo.MmbRegId, cartNEntyV110.CartRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->GetCartMmbHoldSposPintInfo", errCd, errMsg)
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	/*
		transaction {
			1. spos 					-> 후원 정보 생성
			2. pint_use 				-> 포인트 사용 생성
			3. pint_acml 				-> 포인트 적립 생성
			4. pint						-> 포인트 업데이트
			5. mmb_hold_pint 			-> sender 보유 포인트 업데이트
			6. cart_mmb_hold_spos_pint 	-> cartel master 후원 보유 포인트 업데이트
		}
	*/
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	// 1. spos 후원 정보 생성
	spos := dbmlmafiaspo.Spos{
		SposRegId:    utility.MakeBizID(bcnmafiaspo.PrefixRegIdSpos, bcnmafiaspo.SuffixRegId4),
		PintRegId:    pintRegId,
		SposMmbRegId: cartMasterMmbInfo.MmbRegId,
		MmbRegId:     pMmbInfo.MmbRegId,
		SposNo:       utility.MakeBizNumber(bcnmafiaspo.PrefixNoSpos, bcnmafiaspo.SuffixNo18),
		Sposdy:       srvrTime,
		SposPint:     pRequest.SposPint,
		CartRegId:    cartNEntyV110.CartRegId,
		SposMsg:      pRequest.SposMsg,
	}

	if err := tx.Create(&spos).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->Create(&spos)", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 2. pint_use '후원' 생성
	pintUse := dbmlmafiapint.PintUse{
		PintUseRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintUse, bcnmafiapint.SuffixRegId4),
		PintUseNo:    utility.MakeBizNumber(bcnmafiapint.PrefixNoPintUse, bcnmafiapint.SuffixNo18),
		PintRegId:    pintRegId,
		MmbRegId:     pMmbInfo.MmbRegId, // 후원자
		UsePint:      pRequest.SposPint,
		PintUseCd:    bcnmafiapint.PintUseCdSpos,   // 후원
		PintUseStCd:  bcnmafiapint.PintUseStCdCplt, // 사용완료
		CartRegId:    cartNEntyV110.CartRegId,
		PintUsedy:    srvrTime,
		RelnKy:       spos.SposRegId,
	}

	if err := tx.Create(&pintUse).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->Create(&pintUse)", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 3. pint_acml '후원' 생성
	pintAcml := dbmlmafiapint.PintAcml{
		PintAcmlRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintAcml, bcnmafiapint.SuffixRegId4),
		PintAcmlNo:    utility.MakeBizNumber(bcnmafiapint.PrefixNoPintAcml, bcnmafiapint.SuffixNo18),
		MmbRegId:      cartMasterMmbInfo.MmbRegId, // 카르텔 개설자
		PintRegId:     pintRegId,
		PintAcmlCd:    bcnmafiapint.PintAcmlCdSpos,   // 후원
		PintAcmlStCd:  bcnmafiapint.PintAcmlStCdCplt, // 적립완료
		AcmlPint:      pRequest.SposPint,
		CartRegId:     cartNEntyV110.CartRegId,
		PintAcmldt:    srvrTime,
		RelnKy:        spos.SposRegId,
	}

	if err := tx.Create(&pintAcml).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->Create(&pintAcml)", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 4. pint '적립 포인트, 사용 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint 
		SET tot_acml_pint = tot_acml_pint + ?,
		    tot_use_pint = tot_use_pint + ? 
		WHERE pint_reg_id = ?`, pRequest.SposPint, pRequest.SposPint, pintRegId)
	if err := txPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->Exec", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos", "txPintUpdate.RowsAffected != 1")
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 5. mmb_hold_pint '보유 포인트' 업데이트
	txMmbHoldPintUpdate := tx.Exec(`
		UPDATE mmb_hold_pint 
		SET hold_pint = hold_pint - ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND hold_pint = ?`, pRequest.SposPint, pMmbInfo.MmbRegId, pintRegId, senderHoldPint.HoldPint)
	if err := txMmbHoldPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->Exec", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txMmbHoldPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos", "txMmbHoldPintUpdate.RowsAffected != 1")
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 6. cart_mmb_hold_spos_pint '후원 포인트' 업데이트
	txCartMmbHoldSposPintUpdate := tx.Exec(`
		UPDATE cart_mmb_hold_spos_pint 
		SET spos_hold_pint = spos_hold_pint + ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND cart_reg_id = ? AND spos_hold_pint = ?`, pRequest.SposPint, cartMasterMmbInfo.MmbRegId, pintRegId, cartNEntyV110.CartRegId, masterHoldPint.SposHoldPint)
	if err := txMmbHoldPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->Exec", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txCartMmbHoldSposPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos", "txCartMmbHoldSposPintUpdate.RowsAffected != 1")
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg, reply
	}

	// 카르텔 개설자에게 Push 알람 전송
	var pushMsgData bmlmafiacommon.PushMsgAL00100012
	pushMsgData.CartNo = pRequest.CartNo
	pushMsgData.SposPint = strconv.FormatInt(spos.SposPint, 10)
	pushMsgData.SposMsg = spos.SposMsg

	resultFlag, errMsg, pushMsgReqInfo := utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "Spos->ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 발송
	resultFlag, errCd, errMsg = utility.MsgTrms(db, bcnmafiacart.NotcTyCdSpos, pMmbInfo.MmbRegId, cartMasterMmbInfo.MmbNo, cartMasterMmbInfo.MmbRegId, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogWarn, "Spos->MsgTrms", errCd, errMsg)
	}

	reply.Nick = pMmbInfo.Nick
	reply.CartNm = cartNEntyV110.CartNm
	reply.SposPint = strconv.FormatInt(spos.SposPint, 10)

	return true, "", "", reply
}

// SposPtclListInq : 후원 내역 목록 조회
// @Summary :
// @Description :
func SposPtclListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaspo.SposPtclListInqReq) (bool, string, string, bmlmafiaspo.SposPtclListInqReply) {
	var reply bmlmafiaspo.SposPtclListInqReply

	cartNEntyV110, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg(), reply
	}

	dbSposPtclList := db.Select(`
		s.spos_no AS SposNo,
		s.spos_pint AS SposPintQnt,
		mi.nick AS SposMmbNick,
		DATE_FORMAT(s.sposdy, '%Y.%m.%d %T') AS Sposdy,
		s.spos_msg AS SposMsg`)
	dbSposPtclList = dbSposPtclList.Table("spos s")
	dbSposPtclList = dbSposPtclList.Joins("JOIN (SELECT mmb_reg_id, nick FROM mmb_info) mi ON mi.mmb_reg_id = s.mmb_reg_id")
	dbSposPtclList = dbSposPtclList.Where("s.spos_mmb_reg_id = ? AND s.cart_reg_id = ?", pMmbInfo.MmbRegId, cartNEntyV110.CartRegId)
	dbSposPtclList = dbSposPtclList.Order("s.sposdy DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbSposPtclList, pRequest.PageNo, pRequest.Pagerecnum, &reply.SposPtclList)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposPtclListInq->Scan", err.Error())
		return false, bcnmafiacommon.E002000006, bcnmafiacommon.E002000006Msg, reply
	}

	reply.PageInfo = sp

	if reply.SposPtclList == nil {
		reply.SposPtclList = make([]bmlmafiaspo.SposPtcl, 0)
	}

	return true, "", "", reply
}

// SposSttcInq : 후원 통계 조회
// @Summary :
// @Description :
func SposSttcInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaspo.SposSttcInqReq) (bool, string, string, bmlmafiaspo.SposSttcInqReply) {
	var (
		reply bmlmafiaspo.SposSttcInqReply
	)

	cartNEntyV110, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg(), reply
	}

	// 통계 조회 대상 연월
	targetYyMm, err := time.Parse("2006-01", fmt.Sprintf("%s-%s", pRequest.SrchYy, pRequest.SrchMm))
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttcInq->time.Parse", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002000007, fmt.Sprintf("pRequest.SrchYy: %s, pRequest.SrchMm: %s", pRequest.SrchYy, pRequest.SrchMm))
		return false, bcnmafiacommon.E002000007, bcnmafiacommon.E002000007Msg, reply
	}

	// 총 누적 후원 불렛 수량 조회
	dbTotSposPint := db.Select("IFNULL(SUM(spos_pint), '0') AS TotCmltSposPint")
	dbTotSposPint = dbTotSposPint.Table("spos s")
	dbTotSposPint = dbTotSposPint.Where("spos_mmb_reg_id = ? AND cart_reg_id = ?", pMmbInfo.MmbRegId, cartNEntyV110.CartRegId)
	if err := dbTotSposPint.Take(&reply.TotCmltSposPint).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttcInq->Take(&reply.TotCmltSposPint)", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002000007, fmt.Sprintf("MmbRegId: %s, CartRegId: %s", pMmbInfo.MmbRegId, cartNEntyV110.CartRegId))
		return false, bcnmafiacommon.E002000007, bcnmafiacommon.E002000007Msg, reply
	}

	// 요청 연월 포함해 이전 8개월에 간 월별 후원 수량 조회 -
	dbSposSttcList := db.Raw(`
		WITH months AS (
			SELECT DATE_ADD(?, INTERVAL - (n-1) MONTH) AS yearmonth
			FROM (
    			SELECT 1 AS n UNION SELECT 2 UNION SELECT 3 UNION SELECT 4
    			UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8
  			) AS Numbers
		)

		SELECT 
			YEAR(months.yearmonth) AS Yy,
       		MONTH(months.yearmonth) AS Mm,
       		IFNULL(SUM(s.spos_pint), 0) AS SposPint
		FROM months
		LEFT JOIN (
				SELECT 
					sposdy, spos_pint 
				FROM spos 
				WHERE cart_reg_id = ? AND spos_mmb_reg_id = ?
		) s ON YEAR(s.sposdy) = YEAR(months.yearmonth) AND MONTH(s.sposdy) = MONTH(months.yearmonth)
		GROUP BY Yy, Mm
		ORDER BY Yy DESC, Mm DESC`, targetYyMm, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId)
	if err := dbSposSttcList.Scan(&reply.SposSttcList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttcInq->Scan(&reply.SposSttcList)", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002000008, fmt.Sprintf("MmbRegId: %s, CartRegId: %s, targetYyMm:%v", pMmbInfo.MmbRegId, cartNEntyV110.CartRegId, targetYyMm))
		return false, bcnmafiacommon.E002000008, bcnmafiacommon.E002000008Msg, reply
	}

	if len(reply.SposSttcList) == 0 {
		reply.SposSttcList = make([]bmlmafiaspo.SposSttc, 0)
	}

	return true, "", "", reply
}

// GetCartMmbHoldSposPintInfo
// @Summary :
// @Description :
func GetCartMmbHoldSposPintInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pTrgtMmbRegId string, pCartRegId string) (bool, string, string, bmlmafiapint.CartMmbHoldSposPintInfo) {

	// 한 종류의 포인트(불렛)만 존재하는 것으로 가정함
	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id, p.pint_nm").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy).Find(&pint)
	if err := dbPint.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo->Find", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, bmlmafiapint.CartMmbHoldSposPintInfo{}
	}

	if dbPint.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo", "pint is not unique, dbPint.RowsAffected: ", dbPint.RowsAffected)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, bmlmafiapint.CartMmbHoldSposPintInfo{}
	}

	// cart_mmb_hold_spos_pint 테이블의 보유 포인트 조회
	ok, errCd, errMsg, cartMmbHoldSposPint := GetCartMmbHoldSposPint(db, pTrgtMmbRegId, pint.PintRegId, pCartRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo->GetMmbHoldPint", errCd, errMsg)
		return false, errCd, errMsg, bmlmafiapint.CartMmbHoldSposPintInfo{}
	}

	// pint_acml 테이블의 '적립완료' 포인트 조회(후원, 출금거부)
	ok, errCd, errMsg, acmlPintInfo := GetAcmlPintInfo(db, pTrgtMmbRegId, pint.PintRegId, pCartRegId, []string{bcnmafiapint.PintAcmlCdSpos, bcnmafiapint.PintAcmlCdWdrwRej})
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo->GetAcmlPintInfo", errCd, errMsg)
		return false, errCd, errMsg, bmlmafiapint.CartMmbHoldSposPintInfo{}
	}

	// pint_use 테이블의 '사용완료' 포인트 조회(후원정산)
	ok, errCd, errMsg, usePintInfo := GetUsePintInfo(db, pTrgtMmbRegId, pint.PintRegId, pCartRegId, []string{bcnmafiapint.PintUseCdSposPintSttl})
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo->GetUsePintInfo", errCd, errMsg)
		return false, errCd, errMsg, bmlmafiapint.CartMmbHoldSposPintInfo{}
	}

	// 회원의 보유 포인트 검증
	calcMmbHoldPintAmt := acmlPintInfo.TotPintAmt - usePintInfo.TotPintAmt
	if cartMmbHoldSposPint.SposHoldPint != calcMmbHoldPintAmt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo", "incorrect point balance-> cartMmbHoldSposPintAmt: ", cartMmbHoldSposPint.SposHoldPint, " , totAcmlPint - totUsePint: ", calcMmbHoldPintAmt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo", "totAcmlPint: ", acmlPintInfo.TotPintAmt, acmlPintInfo.ComCdAndPintAmtList)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo", "totUsePint: ", usePintInfo.TotPintAmt, usePintInfo.ComCdAndPintAmtList)
		return false, bcnmafiacommon.E001900002, bcnmafiacommon.E001900002Msg, bmlmafiapint.CartMmbHoldSposPintInfo{}
	}

	cartMmbHoldSposPintInfo := bmlmafiapint.CartMmbHoldSposPintInfo{
		SposHoldPint: cartMmbHoldSposPint.SposHoldPint,
		PintNm:       pint.PintNm,
	}

	return true, "", "", cartMmbHoldSposPintInfo
}
