package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bcnmafiamngpint "bcapi/com/bizconst/mafiamng/mngpint"
	bmlmafiapint "bcapi/com/bizmodels/mafia/pint"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngspo "bcapi/com/bizmodels/mafiamng/mngspo"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	"bcapi/lib/utility"
	"database/sql"
	"errors"
	"fmt"
	"gorm.io/gorm"
)

// PintWdrwRejWithTx
// @Summary :  후원
// @Description : 외부에서 db.Begin()을 통해 생성된 트랜잭션을 받아서 동작함. 오류 발생 시 이 함수를 호출한 함수에서 Rollback(), err logging 필요
func PintWdrwRejWithTx(tx *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMmbRegId string, pCartRegId string, pWdrwPintAmt int64, pSposHoldPint int64, pPintWdrwReqRegId string) (bool, error) {

	// 파라미터로 받은 gorm.DB 객체가 db.Begin()을 통해 생성된 트랜잭션인지 확인
	if committer, ok := tx.Statement.ConnPool.(gorm.TxCommitter); !ok || committer == nil {
		return false, errors.New("param DB is not a tx instance")
	}

	var pintRegId string
	dbPintRegId := tx.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiamngpint.PintStUse, bcnmafiamngpint.PintDvCdPy).Find(&pintRegId)
	if err := dbPintRegId.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintWdrwRejWithTx->Find", err.Error())
		return false, errors.New("failed to find pint")
	}

	if dbPintRegId.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintWdrwRejWithTx", "pint is not unique, dbPint.RowsAffected: ", dbPintRegId.RowsAffected)
		return false, errors.New("failed to find pint")
	}

	acmlTime, _ := utility.GetSrvrTime(tx)

	// 1. pintAcml '적립완료' 생성
	pintAcml := dbmlmafiapint.PintAcml{
		PintAcmlRegId: utility.MakeBizID(bcnmafiamngpint.PrefixRegIdPintAcml, bcnmafiamngpint.SuffixRegId4),
		PintAcmlNo:    utility.MakeBizNumber(bcnmafiamngpint.PrefixNoPintAcml, bcnmafiamngpint.SuffixNo18),
		MmbRegId:      pMmbRegId, // 출금거부회원
		PintRegId:     pintRegId,
		PintAcmlStCd:  bcnmafiamngpint.PintAcmlStCdCplt,
		PintAcmlCd:    bcnmafiamngpint.PintAcmlCdWdrwRej, // 출금거부
		AcmlPint:      pWdrwPintAmt,                      // 적립포인트
		RelnKy:        pPintWdrwReqRegId,                 // 관련키
		CartRegId:     pCartRegId,
		PintAcmldt:    acmlTime,
	}

	if err := tx.Create(&pintAcml).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintWdrwRejWithTx->Create(&pintAcml)", err.Error())
		return false, errors.New("failed to create pint_acml")
	}

	// 2. pint '적립 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint 
		SET tot_acml_pint = tot_acml_pint + ?
		WHERE pint_reg_id = ?`, pWdrwPintAmt, pintRegId)
	if err := txPintUpdate.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintWdrwRejWithTx->Exec", err.Error())
		return false, errors.New("failed to update pint")
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintWdrwRejWithTx->Exec", fmt.Sprintf("txPintUpdate.RowsAffected: %d", txPintUpdate.RowsAffected))
		return false, errors.New("failed to update pint")
	}

	// 3. cart_mmb_hold_spos_pint '후원 포인트' 업데이트
	txCartMmbHoldSposPintUpdate := tx.Exec(`
		UPDATE cart_mmb_hold_spos_pint 
		SET spos_hold_pint = spos_hold_pint + ?,
		    moddt = NOW(),
		    modifr = ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND cart_reg_id = ? AND spos_hold_pint = ?`, pWdrwPintAmt, sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}, pMmbRegId, pintRegId, pCartRegId, pSposHoldPint)
	if err := txCartMmbHoldSposPintUpdate.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintWdrwRejWithTx->Exec", err.Error())
		return false, errors.New("failed to update mmb_hold_pint")
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txCartMmbHoldSposPintUpdate.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintWdrwRejWithTx->Exec", fmt.Sprintf("txMmbHoldPintUpdate.RowsAffected: %d", txCartMmbHoldSposPintUpdate.RowsAffected))
		return false, errors.New("failed to update mmb_hold_pint")
	}

	return true, nil
}

// GetCartMmbHoldSposPintInfo
// @Summary :
// @Description :
func GetCartMmbHoldSposPintInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pTrgtMmbRegId string, pCartRegId string) (bool, string, string, bmlmafiamngspo.CartMmbHoldSposPintInfo) {

	// 한 종류의 포인트(불렛)만 존재하는 것으로 가정함
	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id, p.pint_nm").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiamngpint.PintStUse, bcnmafiamngpint.PintDvCdPy).Find(&pint)
	if err := dbPint.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo->Find", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, bmlmafiamngspo.CartMmbHoldSposPintInfo{}
	}

	if dbPint.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo", "pint is not unique, dbPint.RowsAffected: ", dbPint.RowsAffected)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, bmlmafiamngspo.CartMmbHoldSposPintInfo{}
	}

	// mmb_hold_pint 테이블의 보유 포인트 조회
	ok, errCd, errMsg, cartMmbHoldSposPint := GetCartMmbHoldSposPint(db, pTrgtMmbRegId, pint.PintRegId, pCartRegId)
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo->GetMmbHoldPint", errCd, errMsg)
		return false, errCd, errMsg, bmlmafiamngspo.CartMmbHoldSposPintInfo{}
	}

	// pint_acml 테이블의 '적립완료' 포인트 조회(후원, 출금거부)
	ok, errCd, errMsg, acmlPintInfo := GetAcmlPintInfo(db, pTrgtMmbRegId, pint.PintRegId, []string{bcnmafiamngpint.PintAcmlCdSpos, bcnmafiamngpint.PintAcmlCdWdrwRej})
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo->GetAcmlPintInfo", errCd, errMsg)
		return false, errCd, errMsg, bmlmafiamngspo.CartMmbHoldSposPintInfo{}
	}

	// pint_use 테이블의 '사용완료' 포인트 조회(후원정산)
	ok, errCd, errMsg, usePintInfo := GetUsePintInfo(db, pTrgtMmbRegId, pint.PintRegId, []string{bcnmafiamngpint.PintUseCdSposPintSttl})
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo->GetUsePintInfo", errCd, errMsg)
		return false, errCd, errMsg, bmlmafiamngspo.CartMmbHoldSposPintInfo{}
	}

	// 회원의 보유 포인트 검증
	calcMmbHoldPintAmt := acmlPintInfo.TotPintAmt - usePintInfo.TotPintAmt
	if cartMmbHoldSposPint.SposHoldPint != calcMmbHoldPintAmt {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo", "incorrect point balance-> cartMmbHoldSposPintAmt: ", cartMmbHoldSposPint.SposHoldPint, " , totAcmlPint - totUsePint: ", calcMmbHoldPintAmt)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo", "totAcmlPint: ", acmlPintInfo.TotPintAmt, acmlPintInfo.ComCdAndPintAmtList)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "GetCartMmbHoldSposPintInfo", "totUsePint: ", usePintInfo.TotPintAmt, usePintInfo.ComCdAndPintAmtList)
		return false, bcnmafiacommon.E001900002, bcnmafiacommon.E001900002Msg, bmlmafiamngspo.CartMmbHoldSposPintInfo{}
	}

	cartMmbHoldSposPintInfo := bmlmafiamngspo.CartMmbHoldSposPintInfo{
		SposHoldPint: cartMmbHoldSposPint.SposHoldPint,
		PintNm:       pint.PintNm,
	}

	return true, "", "", cartMmbHoldSposPintInfo
}

// GetCartMmbHoldSposPint 카르텔 회원 보유 후원 포인트 수량 조회
// @Summary : cart_mmb_hold_spos_pint 에서 포인트 조회
// @Description :
func GetCartMmbHoldSposPint(db *gorm.DB, pMmbRegId string, pPintRegId string, pCartRegId string) (bool, string, string, bmlmafiapint.CartMmbHoldSposPintInfo) {

	// mmb_hold_pint 테이블에서 보유 포인트 조회
	var ret bmlmafiapint.CartMmbHoldSposPintInfo
	dbCartMmbHoldSposPint := db.Table("cart_mmb_hold_spos_pint cmhsp")
	dbCartMmbHoldSposPint = dbCartMmbHoldSposPint.Where("cmhsp.pint_reg_id = ? AND cmhsp.mmb_reg_id = ? AND cmhsp.cart_reg_id = ?", pPintRegId, pMmbRegId, pCartRegId)
	if err := dbCartMmbHoldSposPint.Find(&ret).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetCartMmbHoldSposPint->Find", err.Error(), fmt.Sprintf("pint_reg_id: %s", pPintRegId))
		return false, bcnmafiacommon.E001900002, bcnmafiacommon.E001900002Msg, ret
	}

	if dbCartMmbHoldSposPint.RowsAffected == 0 {
		srvrTime, _ := utility.GetSrvrTime(db)
		cartMmbHoldSposPint := dbmlmafiapint.CartMmbHoldSposPint{
			MmbRegId:     pMmbRegId,
			PintRegId:    pPintRegId,
			CartRegId:    pCartRegId,
			SposHoldPint: 0,
			Regdt:        srvrTime,
			Regr:         pMmbRegId,
		}
		if err := db.Create(&cartMmbHoldSposPint).Error; err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "MmbHoldPintInq->Create", err)
			return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, ret
		}
		ret.SposHoldPint = cartMmbHoldSposPint.SposHoldPint
	}

	return true, "", "", ret
}

// GetUsePintInfo
// @Summary : 사용완료 상태의 포인트사용정보를 반환
// @Description :
func GetUsePintInfo(db *gorm.DB, pMmbRegId string, pPintRegId string, pPintUseCdList []string) (bool, string, string, bmlmafiapint.PintUtlzRcrd) {

	var ret bmlmafiapint.PintUtlzRcrd
	suqQueryComCdList := db.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("com_cd_grp_id = ? AND com_cd IN (?) AND use_yn = 'Y'", bcnmafiapint.CdGrpPintUse, pPintUseCdList)
	dbUsePintInfo := db.Select(`
		cci.com_cd AS ComCd,
		cci.com_cd_nm AS ComCdNm,
		SUM(pu.use_pint) AS PintAmt`)
	dbUsePintInfo = dbUsePintInfo.Table("pint_use pu")
	dbUsePintInfo = dbUsePintInfo.Joins("JOIN (?) cci ON pu.pint_use_cd = cci.com_cd", suqQueryComCdList)
	dbUsePintInfo = dbUsePintInfo.Where("pu.pint_reg_id = ? AND pu.mmb_reg_id = ? AND pu.pint_use_st_cd = ?", pPintRegId, pMmbRegId, bcnmafiapint.PintUseStCdCplt)
	dbUsePintInfo = dbUsePintInfo.Group("cci.com_cd")
	if err := dbUsePintInfo.Scan(&ret.ComCdAndPintAmtList).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetUsePintInfo", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001, bmlmafiapint.PintUtlzRcrd{}
	}

	for _, usePintAmt := range ret.ComCdAndPintAmtList {
		ret.TotPintAmt += usePintAmt.PintAmt
	}

	if ret.ComCdAndPintAmtList == nil {
		ret.ComCdAndPintAmtList = make([]bmlmafiapint.ComCdAndPintAmt, 0)
	}

	return true, "", "", ret
}

// GetAcmlPintInfo
// @Summary : 적립완료 상태의 포인트적립정보를 반환
// @Description :
func GetAcmlPintInfo(db *gorm.DB, pMmbRegId string, pPintRegId string, pPintAcmlCdList []string) (bool, string, string, bmlmafiapint.PintUtlzRcrd) {

	var ret bmlmafiapint.PintUtlzRcrd
	suqQueryComCdList := db.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("com_cd_grp_id = ? AND com_cd IN (?) AND use_yn = 'Y'", bcnmafiapint.CdGrpPintAcml, pPintAcmlCdList)
	dbUsePintInfo := db.Select(`
		cci.com_cd AS ComCd,
		cci.com_cd_nm AS ComCdNm,
		SUM(pa.acml_pint) AS PintAmt`)
	dbUsePintInfo = dbUsePintInfo.Table("pint_acml pa")
	dbUsePintInfo = dbUsePintInfo.Joins("JOIN (?) cci ON pa.pint_acml_cd = cci.com_cd", suqQueryComCdList)
	dbUsePintInfo = dbUsePintInfo.Where("pa.pint_reg_id = ? AND pa.mmb_reg_id = ? AND pa.pint_acml_st_cd = ?", pPintRegId, pMmbRegId, bcnmafiapint.PintAcmlStCdCplt)
	dbUsePintInfo = dbUsePintInfo.Group("cci.com_cd")
	if err := dbUsePintInfo.Scan(&ret.ComCdAndPintAmtList).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetAcmlPintInfo", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001, bmlmafiapint.PintUtlzRcrd{}
	}

	for _, usePintAmt := range ret.ComCdAndPintAmtList {
		ret.TotPintAmt += usePintAmt.PintAmt
	}

	if ret.ComCdAndPintAmtList == nil {
		ret.ComCdAndPintAmtList = make([]bmlmafiapint.ComCdAndPintAmt, 0)
	}

	return true, "", "", ret
}
