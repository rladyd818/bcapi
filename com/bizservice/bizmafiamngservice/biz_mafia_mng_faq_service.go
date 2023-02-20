package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngfaq "bcapi/com/bizconst/mafiamng/mngfaq"
	bmlmafiamngfaq "bcapi/com/bizmodels/mafiamng/mngfaq"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	dbmlmafiafaq "bcapi/database/dbmodels/mafia/faq"
	"bcapi/lib/utility"
	"database/sql"
	"gorm.io/gorm"
	"strings"
)

func init() {
}

// FaqListInq : W-MNG-FAQ-01-001 FAQ 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbFrndListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntMmbFrndListReply
func FaqListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngfaq.FaqListReq) (bool, string, string, bmlmafiamngfaq.FaqListReply) {
	var (
		resp    bmlmafiamngfaq.FaqListReply
		faqList []bmlmafiamngfaq.FaqList
	)

	subQJoin := db.Select(`
				faq_reg_id,
				prts_faq_reg_id,
				faq_dv_cd,
				faq_no,
				title,
				ctt,
				srt_seq,
				regdt,
				moddt
			`).
		Table(`faq_info`).
		Where(`faq_dv_cd = 'CR00100002'`)

	subQParent := db.Select(`
				faq_reg_id,
				prts_faq_reg_id,
				faq_dv_cd,
				faq_no,
				title,
				ctt,
				srt_seq,
				regdt,
				moddt,
				ROW_NUMBER() OVER (PARTITION BY faq_dv_cd ORDER BY srt_seq) dvrn				
			`).
		Table(`faq_info`).
		Where(`faq_dv_cd = 'CR00100001'`)

	subQChind := db.Select(`
				p.faq_reg_id,
				p.prts_faq_reg_id,
				p.faq_dv_cd,
				p.faq_no,
				p.title,
				p.ctt,
				p.srt_seq,
				p.regdt,
				p.moddt,
				c.dvrn`).
		Table(`cte c`).
		Joins(`INNER JOIN (?) p ON c.faq_reg_id = p.prts_faq_reg_id`, subQJoin)

	// FAQ목록조회
	d1 := db.Raw(`WITH RECURSIVE CTE AS (
						? UNION ALL ?
					) SELECT
						faq_no,
						faq_dv_cd,
						title,
						srt_seq,
						CASE WHEN faq_dv_cd = 'CR00100001' THEN 1 ELSE 2 END as srt_lvl,
						regdt,
						moddt
					  FROM cte e WHERE (e.ctt LIKE ? OR e.title LIKE ?) ORDER BY dvrn, faq_dv_cd, srt_seq
				`, subQParent, subQChind, "%"+strings.TrimSpace(pRequest.Srchw)+"%", "%"+strings.TrimSpace(pRequest.Srchw)+"%")

	err := d1.Scan(&faqList).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqListInq-->FaqList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000001, err.Error())
		return false, bcnmafiamngcommon.ME001000001, bcnmafiamngcommon.ME001000001Msg, bmlmafiamngfaq.FaqListReply{}
	}

	resp.FaqList = faqList

	// null반환 방지 코드
	if resp.FaqList == nil {
		resp.FaqList = make([]bmlmafiamngfaq.FaqList, 0)
	}

	return true, "", "", resp
}

// FaqDtlsInfoInq : W-MNG-FAQ-01-002 FAQ 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbFrndListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntMmbFrndListReply
func FaqDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngfaq.FaqDtlsInfoReq) (bool, string, string, bmlmafiamngfaq.FaqDtlsInfoReply) {
	var (
		resp bmlmafiamngfaq.FaqDtlsInfoReply
	)

	subQuery := db.Select(`fi3.prts_faq_reg_id`).Table(`faq_info fi3`).Where(`fi3.faq_no = ?`, pRequest.FaqNo)

	// FAQ 상세정보조회
	d1 := db.Select(`
			fi.faq_no,
			fi.faq_dv_cd,
			CASE WHEN ISNULL(fi.prts_faq_reg_id) = 0 THEN (SELECT fi2.faq_no FROM faq_info fi2 WHERE fi2.faq_reg_id = (?)) ELSE '' END AS upr_faq_no,
			fi.title,
			fi.ctt,
			fi.regdt,
			fi.moddt
		`, subQuery)
	d1 = d1.Table(`faq_info fi`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CR001' AND use_yn = 'Y') cc1 ON cc1.com_cd = fi.faq_dv_cd`)
	d1 = d1.Where(`fi.faq_no = ?`, pRequest.FaqNo)
	err := d1.Find(&resp).Error

	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqDtlsInfoInq-->FaqDtlsInfo-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000002, err.Error())
		return false, bcnmafiamngcommon.ME001000002, bcnmafiamngcommon.ME001000002Msg, bmlmafiamngfaq.FaqDtlsInfoReply{}
	}

	return true, "", "", resp
}

// FaqSeqChg : W-MNG-FAQ-01-003	FAQ 순서 변경
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbFrndListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntMmbFrndListReply
func FaqSeqChg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngfaq.FaqSeqChgReqInfo) (bool, string, string) {
	var (
		BeChgSeq int64 // 변경될 seq
		ChgSeq   int64 // 변경할 seq
	)

	// 변경할 FAQ seq 조회
	err := db.Select(`srt_seq`).Table(`faq_info`).Where(`faq_no = ? AND faq_dv_cd = ?`, pRequest.FaqNo, pRequest.FaqDvCd).Find(&ChgSeq).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSeqChg-->ChgSeq-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000003, err.Error())
		return false, bcnmafiamngcommon.ME001000003, bcnmafiamngcommon.ME001000003Msg
	}

	// 변경될 FAQ seq 조회
	err = db.Select(`srt_seq`).Table(`faq_info`).Where(`faq_no = ? AND faq_dv_cd = ?`, pRequest.ChgFaqNo, pRequest.FaqDvCd).Find(&BeChgSeq).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSeqChg-->BeChgSeq-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000004, err.Error())
		return false, bcnmafiamngcommon.ME001000004, bcnmafiamngcommon.ME001000004Msg
	}

	if ChgSeq > 0 && BeChgSeq > 0 {
		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 변경대상 seq로 업데이트
		err = tx.Table("faq_info").Where(`faq_no = ? AND faq_dv_cd = ?`, pRequest.FaqNo, pRequest.FaqDvCd).Update("srt_seq", BeChgSeq).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSeqChg-->ChgSeq to BeCHgSeq -->Update", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000005, err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME001000005, bcnmafiamngcommon.ME001000005Msg
		}

		// 변경전 seq로 업데이트
		err = tx.Table("faq_info").Where(`faq_no = ? AND faq_dv_cd = ?`, pRequest.ChgFaqNo, pRequest.FaqDvCd).Update("srt_seq", ChgSeq).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSeqChg-->BeCHgSeq to ChgSeq -->Update", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000006, err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME001000006, bcnmafiamngcommon.ME001000006Msg
		}

		// 트랜잭션 COMMIT and 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSeqChg->Commit", txErr)
			tx.Rollback()
			return false, bcnmafiamngcommon.ME001000007, bcnmafiamngcommon.ME001000007Msg
		}

	} else {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "ChgSeq: ", ChgSeq, "BeChgSeq: ", BeChgSeq)
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000007)
		return false, bcnmafiamngcommon.ME001000007, bcnmafiamngcommon.ME001000007Msg
	}
	return true, "", ""
}

// FaqSave : W-MNG-FAQ-01-004 FAQ 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbFrndListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntMmbFrndListReply
func FaqSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngfaq.FaqSaveReqInfo) (bool, string, string) {

	var (
		uPerFaqId string // 부모 FAQ ID
	)

	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	// 부모 FAQ ID
	if pRequest.UprFaqNo > 0 {
		d2 := db.Select(`faq_reg_id`).Table(`faq_info`).Where(`faq_no = ?`, pRequest.UprFaqNo)
		err := d2.Find(&uPerFaqId).Error

		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSave-->uPerFaqId-->Find", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000008, err.Error())
			return false, bcnmafiamngcommon.ME001000008, bcnmafiamngcommon.ME001000008Msg
		}
	}

	// 수정 프로세스
	if pRequest.FaqNo > 0 {

		err := db.Table(`faq_info`).Where(`faq_no = ?`, pRequest.FaqNo).Updates(map[string]interface{}{
			"title":  pRequest.FaqTitle,   // FAQ제목
			"ctt":    pRequest.FaqCtt,     // FAQ내용
			"moddt":  srvrTime,            // 등록일
			"modifr": pAdmnInfo.AdmnRegId, // 등록자
		}).Error

		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSave->Update", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000009, err.Error())
			return false, bcnmafiamngcommon.ME001000009, bcnmafiamngcommon.ME001000009Msg
		}

		// FAQ 메뉴 등록 프로세스
	} else if strings.Compare("CR00100001", pRequest.FaqDvCd) == 0 {

		var (
			maxSeq int64 // 최대 시퀀스
			maxNo  int64 // MAX FAQ 번호
		)

		// 등록된 MAX FAQ 메뉴 SEQ
		d1 := db.Select(`MAX(srt_seq)`).Table(`faq_info`).Where(`faq_dv_cd`, pRequest.FaqDvCd)
		err := d1.Find(&maxSeq).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSave-->maxSeq-->Find", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000010, err.Error())
			return false, bcnmafiamngcommon.ME001000010, bcnmafiamngcommon.ME001000010Msg
		}

		// 등록된 최대 FAQ 번호
		d2 := db.Select(`MAX(faq_no)`).Table(`faq_info`)
		err = d2.Find(&maxNo).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSave->Update", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000011, err.Error())
			return false, bcnmafiamngcommon.ME001000011, bcnmafiamngcommon.ME001000011Msg
		}

		CreFaqMenu := dbmlmafiafaq.FaqInfo{
			FaqRegId:     utility.MakeBizID(bcnmafiamngfaq.PrefixRegIdFaqInfo, bcnmafiamngfaq.SuffixRegIdFaqInfo), // FAQ등록ID
			PrtsFaqRegId: "",                                                                                      // FAQ부모등록ID
			FaqDvCd:      pRequest.FaqDvCd,                                                                        // FAQ등급코드
			FaqNo:        maxNo + 1,                                                                               // FAQ번호
			Title:        pRequest.FaqTitle,                                                                       // FAQ제목
			Ctt:          "",                                                                                      // FAQ내용
			SrtSeq:       maxSeq + 1,
			Regdt:        srvrTime,            //등록일
			Regr:         pAdmnInfo.AdmnRegId, //등록자
			Moddt:        sql.NullTime{},      //수정일
			Modifr:       sql.NullString{},    //수정자
		}

		if err := db.Create(&CreFaqMenu).Error; err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSave-->CreFaqMenu--Create", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000012, err.Error())
			return false, bcnmafiamngcommon.ME001000012, bcnmafiamngcommon.ME001000012Msg
		}

		// FAQ 등록 프로세스
	} else if strings.Compare("CR00100002", pRequest.FaqDvCd) == 0 {

		var (
			maxSeq int64 // 최대 시퀀스
			maxNo  int64 // MAX FAQ 번호
		)

		// 등록된 MAX FAQ SEQ - 자식 FAQ의 MAX srtseq
		d1 := db.Select(`MAX(srt_seq)`).Table(`faq_info`).Where(`prts_faq_reg_id`, uPerFaqId)
		err := d1.Find(&maxSeq).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSave-->maxSeq-->Find", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000010, err.Error())
			return false, bcnmafiamngcommon.ME001000010, bcnmafiamngcommon.ME001000010Msg
		}

		// 등록된 최대 FAQ 번호
		d2 := db.Select(`MAX(faq_no)`).Table(`faq_info`)
		d2 = d2.Find(&maxNo)
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSave->Update", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000011, err.Error())
			return false, bcnmafiamngcommon.ME001000011, bcnmafiamngcommon.ME001000011Msg
		}

		CreFaq := dbmlmafiafaq.FaqInfo{
			FaqRegId:     utility.MakeBizID(bcnmafiamngfaq.PrefixRegIdFaqInfo, bcnmafiamngfaq.SuffixRegIdFaqInfo), // FAQ등록ID
			PrtsFaqRegId: uPerFaqId,                                                                               // FAQ부모등록ID
			FaqDvCd:      pRequest.FaqDvCd,                                                                        // FAQ등급코드
			FaqNo:        maxNo + 1,                                                                               // FAQ번호
			Title:        pRequest.FaqTitle,                                                                       // FAQ제목
			Ctt:          pRequest.FaqCtt,                                                                         // FAQ내용
			SrtSeq:       maxSeq + 1,                                                                              // 정렬순서
			Regdt:        srvrTime,                                                                                // 등록일
			Regr:         pAdmnInfo.AdmnRegId,                                                                     // 등록자
			Moddt:        sql.NullTime{},                                                                          // 수정일
			Modifr:       sql.NullString{},                                                                        // 수정자
		}

		if err := db.Create(&CreFaq).Error; err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqSave-->CreFaq--Create", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000013, err.Error())
			return false, bcnmafiamngcommon.ME001000013, bcnmafiamngcommon.ME001000013Msg
		}
	}
	return true, "", ""
}

// FaqDel : W-MNG-FAQ-01-005 FAQ 삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbFrndListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntMmbFrndListReply
func FaqDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngfaq.FaqDelReqInfo) (bool, string, string) {

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 단일 FAQ 삭제 프로세스
	if strings.Compare("CR00100002", pRequest.FaqDvCd) == 0 {

		err := tx.Table(`faq_info`).Where(`faq_no = ? AND faq_dv_cd = ?`, pRequest.FaqNo, pRequest.FaqDvCd).Delete(dbmlmafiafaq.FaqInfo{}).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqDel-->FAQ-->Delete", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000014, err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME001000014, bcnmafiamngcommon.ME001000014Msg
		}
		// FAQ 메뉴 삭제 프로세스
	} else if strings.Compare("CR00100001", pRequest.FaqDvCd) == 0 {

		var prtFaqId string

		d1 := tx.Select(`fi.faq_reg_id`).Table(`faq_info fi`).Where(`fi.faq_no = ? and fi.faq_dv_cd = ?`, pRequest.FaqNo, pRequest.FaqDvCd)
		err := d1.Find(&prtFaqId).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqDel-->prtFaqId-->Find", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000015, err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME001000015, bcnmafiamngcommon.ME001000015Msg
		}

		err = tx.Table(`faq_info`).Where(`faq_no = ? AND faq_dv_cd = ?`, pRequest.FaqNo, pRequest.FaqDvCd).Delete(dbmlmafiafaq.FaqInfo{}).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqDel-->prtsFAQ-->Delete", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000016, err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME001000016, bcnmafiamngcommon.ME001000016Msg
		}

		err = tx.Table(`faq_info`).Where(`faq_dv_cd = 'CR00100002' AND prts_faq_reg_id = ?`, prtFaqId).Delete(dbmlmafiafaq.FaqInfo{}).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "FaqDel-->FAQ-->Delete", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000016, err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME001000017, bcnmafiamngcommon.ME001000017Msg
		}
	}

	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogInfo, "FaqDel->Delete", txErr)
		tx.Rollback()
		return false, bcnmafiamngcommon.ME001000018, bcnmafiamngcommon.ME001000018Msg
	}

	return true, "", ""
}

// UprFaqListInq : W-MNG-FAQ-01-005 상위 FAQ 목록 조회 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbFrndListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntMmbFrndListReply
func UprFaqListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngfaq.UprFaqListReq) (bool, string, string, bmlmafiamngfaq.UprFaqListReply) {
	var (
		resp bmlmafiamngfaq.UprFaqListReply
	)

	d1 := db.Select(`
			fi.faq_no as faq_no,
			fi.title as title
		`).
		Table(`faq_info fi`).
		Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CR001' AND use_yn = 'Y') cc1 ON cc1.com_cd = fi.faq_dv_cd`).
		Where(`cc1.com_cd = 'CR00100001' ORDER BY srt_seq ASC`)
	err := d1.Scan(&resp.UprFaqList).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "UprFaqListInq-->UprFaqList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001000019, err.Error())
		return false, bcnmafiamngcommon.ME001000019, bcnmafiamngcommon.ME001000019Msg, bmlmafiamngfaq.UprFaqListReply{}
	}

	// null반환 방지 코드
	if resp.UprFaqList == nil {
		resp.UprFaqList = make([]bmlmafiamngfaq.UprFaqList, 0)
	}

	return true, "", "", resp
}
