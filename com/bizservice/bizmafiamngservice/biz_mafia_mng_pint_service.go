package bizmafiamngservice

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
	"strings"
)

// PintUseProcWithTx
// @Summary :  '포인트사용코드'에 따라 포인트 사용 처리
// @Description : 외부에서 db.Begin()을 통해 생성된 구조체를 받아서 동작함. 오류 발생 시 해당 함수를 호출한 함수에서 Rollback() 호출 필요
// 1. pint_use 			-> 사용 데이터 생성
// 2. pint 				-> 사용 포인트 증가 (string Exec)
// 3. mmb_hold_pint 	-> 보유 포인트 감소 (string Exec)
func PintUseProcWithTx(tx *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMmbRegId string, pMmbHoldPint int64, pUsePint int64, pPintUseCd string, pRelnKy string) (bool, error) {

	if strings.Compare(pPintUseCd, bcnmafiamngpint.PintUseCdSpos) == 0 {
		return false, errors.New("this func is not for sponsorship")
	}

	// 파라미터로 받은 gorm.DB 객체가 db.Begin()을 통해 생성된 트랜잭션인지 확인
	if committer, ok := tx.Statement.ConnPool.(gorm.TxCommitter); !ok || committer == nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintUseProcWithTx")
		return false, errors.New("param DB is not a tx instance")
	}

	var pintRegId string
	dbPintRegId := tx.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiamngpint.PintStUse, bcnmafiamngpint.PintDvCdPy).Find(&pintRegId)
	if err := dbPintRegId.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Find", err.Error())
		return false, errors.New("failed to find pint")
	}

	if dbPintRegId.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintUseProcWithTx", "pint is not unique, dbPint.RowsAffected: ", dbPintRegId.RowsAffected)
		return false, errors.New("failed to find pint")
	}

	// 1. pint_use 생성
	useTime, _ := utility.GetSrvrTime(tx)
	pintUse := dbmlmafiapint.PintUse{
		PintUseRegId: utility.MakeBizID(bcnmafiamngpint.PrefixRegIdPintUse, bcnmafiamngpint.SuffixRegId4),
		PintUseNo:    utility.MakeBizNumber(bcnmafiamngpint.PrefixNoPintUse, bcnmafiamngpint.SuffixNo18),
		PintRegId:    pintRegId,
		MmbRegId:     pMmbRegId,
		PintUseStCd:  bcnmafiamngpint.PintUseStCdCplt,
		PintUsedy:    useTime,
		UsePint:      pUsePint,   // 사용포인트
		PintUseCd:    pPintUseCd, // 포인트사용코드
		RelnKy:       pRelnKy,    // 관련키 - 포인트사용코드와 일치하는 정보의 등록ID
	}

	if err := tx.Create(&pintUse).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Create", err.Error())
		return false, errors.New("failed to create pint_use")
	}

	// 2. pint '사용 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint
		SET tot_use_pint = tot_use_pint + ?
		WHERE pint_reg_id = ?`, pUsePint, pintRegId)
	if err := txPintUpdate.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Exec", err.Error())
		return false, errors.New("failed to update pint")
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Exec", fmt.Sprintf("txPintUpdate.RowsAffected: %d", txPintUpdate.RowsAffected))
		return false, errors.New("failed to update pint")
	}

	// 3. mmb_hold_pint '보유 포인트' 업데이트
	txMmbHoldPintUpdate := tx.Exec(`
		UPDATE mmb_hold_pint
		SET hold_pint = hold_pint - ?,
		    moddt = NOW(),
		    modifr = ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND hold_pint = ?`, pUsePint, sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}, pMmbRegId, pintRegId, pMmbHoldPint)
	if err := txMmbHoldPintUpdate.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Exec", err.Error())
		return false, errors.New("failed to update mmb_hold_pint")
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txMmbHoldPintUpdate.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Exec", fmt.Sprintf("txMmbHoldPintUpdate.RowsAffected: %d", txMmbHoldPintUpdate.RowsAffected))
		return false, errors.New("failed to update mmb_hold_pint")
	}

	return true, nil
}

// PintAcmlProcWithTx
// @Summary :  '포인트적립코드'에 따라 포인트 적립 처리
// @Description : 외부에서 db.Begin()을 통해 생성된 구조체를 받아서 동작함. 오류 발생 시 해당 함수를 호출한 함수에서 Rollback() 호출 필요
// 1. pint_acml 		-> 적립 데이터 생성
// 2. pint 				-> 적립 포인트 증가 (string Exec)
// 3. mmb_hold_pint 	-> 보유 포인트 증가 (string Exec)
func PintAcmlProcWithTx(tx *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMmbRegId string, pMmbHoldPint int64, pAcmlPint int64, pPintAcmlCd string, pRelnKy string) (bool, error) {

	if strings.Compare(pPintAcmlCd, bcnmafiamngpint.PintAcmlCdSpos) == 0 {
		return false, errors.New("this func is not for sponsorship")
	}

	// 파라미터로 받은 gorm.DB 객체가 db.Begin()을 통해 생성된 트랜잭션인지 확인
	if committer, ok := tx.Statement.ConnPool.(gorm.TxCommitter); !ok || committer == nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx")
		return false, errors.New("param DB is not a tx instance")
	}

	var pintRegId string
	dbPintRegId := tx.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiamngpint.PintStUse, bcnmafiamngpint.PintDvCdPy).Find(&pintRegId)
	if err := dbPintRegId.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx->Find", err.Error())
		return false, errors.New("failed to find pint")
	}

	if dbPintRegId.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx", "pint is not unique, dbPint.RowsAffected: ", dbPintRegId.RowsAffected)
		return false, errors.New("failed to find pint")
	}

	acmlTime, _ := utility.GetSrvrTime(tx)
	// 1. pintAcml '적립완료' 생성
	pintAcml := dbmlmafiapint.PintAcml{
		PintAcmlRegId: utility.MakeBizID(bcnmafiamngpint.PrefixRegIdPintAcml, bcnmafiamngpint.SuffixRegId4),
		PintAcmlNo:    utility.MakeBizNumber(bcnmafiamngpint.PrefixNoPintAcml, bcnmafiamngpint.SuffixNo18),
		MmbRegId:      pMmbRegId,
		PintRegId:     pintRegId,
		PintAcmlStCd:  bcnmafiamngpint.PintAcmlStCdCplt,
		PintAcmlCd:    pPintAcmlCd, // 포인트적립코드
		AcmlPint:      pAcmlPint,   // 적립포인트
		RelnKy:        pRelnKy,     // 관련키
		PintAcmldt:    acmlTime,
	}

	if err := tx.Create(&pintAcml).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx->Create(&pintAcml)", err.Error())
		return false, errors.New("failed to create pint_acml")
	}

	// 3. pint '충전 포인트, 적립 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint 
		SET tot_acml_pint = tot_acml_pint + ?,
		    tot_chag_pint = tot_chag_pint + ? 
		WHERE pint_reg_id = ?`, pAcmlPint, pAcmlPint, pintRegId)
	if err := txPintUpdate.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx->Exec", err.Error())
		return false, errors.New("failed to update pint")
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx->Exec", fmt.Sprintf("txPintUpdate.RowsAffected: %d", txPintUpdate.RowsAffected))
		return false, errors.New("failed to update pint")
	}

	// 4. mmb_hold_pint '보유 포인트' 업데이트
	txMmbHoldPintUpdate := tx.Exec(`
		UPDATE mmb_hold_pint 
		SET hold_pint = hold_pint + ?,
		    moddt = NOW(),
		    modifr = ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND hold_pint = ?`, pAcmlPint, sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}, pMmbRegId, pintRegId, pMmbHoldPint)
	if err := txMmbHoldPintUpdate.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx->Exec", err.Error())
		return false, errors.New("failed to update mmb_hold_pint")
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txMmbHoldPintUpdate.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx->Exec", fmt.Sprintf("txMmbHoldPintUpdate.RowsAffected: %d", txMmbHoldPintUpdate.RowsAffected))
		return false, errors.New("failed to update mmb_hold_pint")
	}

	return true, nil
}
