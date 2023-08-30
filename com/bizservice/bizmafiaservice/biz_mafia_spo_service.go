package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bcnmafiaspo "bcapi/com/bizconst/mafia/spo"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiapint "bcapi/com/bizmodels/mafia/pint"
	bmlmafiaspo "bcapi/com/bizmodels/mafia/spo"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	dbmlmafiaspo "bcapi/database/dbmodels/mafia/spo"
	"bcapi/lib/utility"
	"fmt"
	"gorm.io/gorm"
	"strconv"
	"strings"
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
	var cartMasterMmbRegId string
	dbCartMasterRegId := db.Select("mmb_reg_id").Table("mmb_ntry_cart_info mnci")
	dbCartMasterRegId = dbCartMasterRegId.Joins("JOIN cart_mmb_grd cmg ON mnci.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id")
	dbCartMasterRegId = dbCartMasterRegId.Where("cmg.cart_reg_id = ? AND cmg.cart_mmb_dv_cd = ?", cartNEntyV110.CartRegId, bcnmafiacart.CartMmbDvMaster)
	dbCartMasterRegId = dbCartMasterRegId.Group("cmg.cart_mmb_grd_reg_id")
	if err := dbCartMasterRegId.Scan(&cartMasterMmbRegId).Error; err != nil {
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
	ok, errCd, errMsg, masterHoldPint := GetCartMmbHoldSposPintInfo(db, pMmbInfo, cartMasterMmbRegId, cartNEntyV110.CartRegId)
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
		SposMmbRegId: cartMasterMmbRegId,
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
		MmbRegId:      cartMasterMmbRegId, // 카르텔 개설자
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
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND cart_reg_id = ? AND spos_hold_pint = ?`, pRequest.SposPint, cartMasterMmbRegId, pintRegId, cartNEntyV110.CartRegId, masterHoldPint.SposHoldPint)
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

	reply.Nick = pMmbInfo.Nick
	reply.CartNm = cartNEntyV110.CartNm
	reply.SposPint = strconv.FormatInt(spos.SposPint, 10)

	return true, "", "", reply
}

// GetCartMmbHoldSposPintInfo
// @Summary :
// @Description :
func GetCartMmbHoldSposPintInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pTrgtMmbRegId string, pCartRegId string) (bool, string, string, bmlmafiapint.CartMmbHoldSposPintInfo) {

	// 한 종류의 포인트(하트)만 존재하는 것으로 가정함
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
