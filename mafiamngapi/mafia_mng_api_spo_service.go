package mafiamngapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngpint "bcapi/com/bizconst/mafiamng/mngpint"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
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
