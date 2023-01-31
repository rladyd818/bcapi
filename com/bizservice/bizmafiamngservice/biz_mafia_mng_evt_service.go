package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmngevt "bcapi/com/bizconst/mafiamng/mngevt"
	bcnmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
	bmlmngevt "bcapi/com/bizmodels/mafiamng/mngevt"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiaevt "bcapi/database/dbmodels/mafia/evt"
	"bcapi/lib/utility"
	"database/sql"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strconv"
	"strings"
	"time"
)

func init() {

}

var (
	// 이벤트기간검색구분코드에 따른 이벤트정보의 기간 컬럼명
	evntSrcdyDv = map[string]string{
		"EV00700001": "evnt_strdt",
		"EV00700002": "evnt_enddt",
	}
)

// EvntListInq : W-MNG-EVT-01-001	이벤트 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return reply bmlmngevt.EvntListInqReply, result bool, resultCode string, resultMsg string
func EvntListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntListInqReq) (bmlmngevt.EvntListInqReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntListInqReply

		crdValid, mainQ *gorm.DB
		evntInfo        dbmlmafiaevt.EvntInfo
		evntList        []bmlmngevt.EvntListForEvntListInqReply
		err             error
		enc             *utility.ErrNCode
		sp              *utility.SimplyPageInfo

		escStr = bcnmafiamngmem.EscStr
	)

	mainQ = db.Model(&evntInfo).Where(`1=1`)
	// 이벤트 제목을 검색어로 필터링
	if len(pRequest.Srchw) > 0 {
		mainQ = mainQ.Where(`evnt_title like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	}
	// 이벤트 상태코드에 따른 필터링
	if len(pRequest.EvntStCd) > 0 {
		mainQ = mainQ.Where(`evnt_st_cd = ?`, pRequest.EvntStCd)
	}
	// 이벤트기간검색구분코드에 따른 필터링
	if len(pRequest.EvntSrcdyDvCd) > 0 {
		// 기간 날짜 검사
		if len(pRequest.EvntSrchStrdt) < 1 || len(pRequest.EvntSrchEnddt) < 1 {
			enc = enc.NewErrNCode("EvntListInq --> len(pRequest.EvntSrchStrdt) < 1 || len(pRequest.EvntSrchEnddt) < 1", bcnmafiamngcommon.ME001109999, bcnmafiamngcommon.ME001109999Caus, bcnmafiamngcommon.ME001109999Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 시작일 포멧 검사
		_, err = time.Parse(bcncommon.TimeFormatDay, pRequest.EvntSrchStrdt)
		if err != nil {
			enc = enc.NewErrNCode("EvntListInq --> time.Parse(bcncommon.TimeFormatDay, pRequest.EvntSrchStrdt)", bcnmafiamngcommon.ME001109998, bcnmafiamngcommon.ME001109998Caus, bcnmafiamngcommon.ME001109998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 종료일 포멧 검사
		_, err = time.Parse(bcncommon.TimeFormatDay, pRequest.EvntSrchEnddt)
		if err != nil {
			enc = enc.NewErrNCode("EvntListInq --> time.Parse(bcncommon.TimeFormatDay, pRequest.EvntSrchEnddt)", bcnmafiamngcommon.ME001109997, bcnmafiamngcommon.ME001109997Caus, bcnmafiamngcommon.ME001109997Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 이벤트기간검색구분코드에 따른 쿼리 분기
		if strings.Compare(pRequest.EvntSrcdyDvCd, bcnmngevt.EvntSrcdyEnddt) == 0 {
			// 종료일 기간 검색
			mainQ = mainQ.Where(`date_format(evnt_enddt, '%Y-%m-%d') >= ? and date_format(evnt_enddt, '%Y-%m-%d') <= ?`, pRequest.EvntSrchStrdt, pRequest.EvntSrchEnddt)
		} else {
			// 시작일 기간 검색
			mainQ = mainQ.Where(`date_format(evnt_strdt, '%Y-%m-%d') >= ? and date_format(evnt_strdt, '%Y-%m-%d') <= ?`, pRequest.EvntSrchStrdt, pRequest.EvntSrchEnddt)
		}
	}

	crdValid = db.Select(`evnt_no         EvntNo
							 , evnt_title      EvntTitle
							 , evnt_cd
							 , ccie.com_cd_nm  EvntCdNm
							 , ccit.com_cd_nm  EvntTypNm
							 , ccist.com_cd_nm EvntStNm
							 , ei.evnt_strdt   EvntStrdt
							 , ei.evnt_enddt   EvntEnddt
							 , ei.regdt        Regdt
							 , ei.moddt        Moddt
						`).
		Table(`(?) ei`, mainQ).
		Joins(`inner join com_cd_info ccie
                    on ccie.com_cd = ei.evnt_cd`).
		Joins(`inner join com_cd_info ccit
                    on ccit.com_cd = ei.evnt_typ_cd`).
		Joins(`inner join com_cd_info ccist
                    on ccist.com_cd = ei.evnt_st_cd`)
	crdValid = crdValid.Find(&evntList).Order(`evnt_strdt desc`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &evntList)
	if err != nil {
		enc = enc.NewErrNCode("EvntListInq --> SimplyPagination()", bcnmafiamngcommon.ME001100001, bcnmafiamngcommon.ME001100001Caus, bcnmafiamngcommon.ME001100001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(evntList) < 1 || evntList == nil {
		evntList = make([]bmlmngevt.EvntListForEvntListInqReply, 0)
	}

	reply.EvntList = evntList
	reply.PageInfo = sp

	return reply, true, "", ""
}

// EvntDtlsInfoInq : W-MNG-EVT-01-002	이벤트 상세 정보 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntDtlsInfoInqReq
// @Return reply bmlmngevt.EvntDtlsInfoInqReply, result bool, resultCode string, resultMsg string
func EvntDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntDtlsInfoInqReq) (bmlmngevt.EvntDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntDtlsInfoInqReply

		evntInfo dbmlmafiaevt.EvntInfo
		crdValid *gorm.DB
		err      error
		enc      *utility.ErrNCode
	)

	crdValid = db.Select(`evnt_no         EvntNo
							 , evnt_title      EvntTitle
							 , evnt_destn      EvntDestn
							 , evnt_cd         EvntCd
							 , evnt_typ_cd     EvntTypCd
							 , evnt_st_cd      EvntStCd
							 , evnt_prn_typ_cd EvntPrnTypCd
							 , evnt_page_url   EvntPageUrl
							 , evnt_ctt        EvntCtt
							 , evnt_strdt      EvntStrdt
							 , evnt_enddt      EvntEnddt
							 , regdt           Regdt
							 , moddt           Moddt
						`).
		Model(&evntInfo).
		Where(`evnt_no = ?`, pRequest.EvntNo)
	crdValid = crdValid.Find(&reply)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("EvntDtlsInfoInq --> Find(&reply)", bcnmafiamngcommon.ME001100002, bcnmafiamngcommon.ME001100002Caus, bcnmafiamngcommon.ME001100002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// EvntSave : W-MNG-EVT-01-003	이벤트 저장
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntSaveReq
// @Return reply bmlmngevt.EvntSaveReply, result bool, resultCode string, resultMsg string
func EvntSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntSaveReq) (bmlmngevt.EvntSaveReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntSaveReply

		crdValid, tx *gorm.DB
		err, txErr   error
		evntInfo     dbmlmafiaevt.EvntInfo
		enc          *utility.ErrNCode
		srvrTime     time.Time
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 이벤트 번호가 있다면 기존 이벤트를 수정하는 로직으로 수행됨
	if len(pRequest.EvntNo) > 0 {
		evntInfo.EvntNo = pRequest.EvntNo
		crdValid = db.Find(&evntInfo)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("EvntSave --> Find(&evntInfo)", bcnmafiamngcommon.ME001100002, bcnmafiamngcommon.ME001100002Caus, bcnmafiamngcommon.ME001100002Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 수정일
		evntInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		// 수정자
		evntInfo.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}
	} else {
		// 이벤트 번호가 없으므로, 이벤트 신규 등록 로직 수행
		// 이벤트 등록아이디 생성
		evntInfo.EvntRegId = utility.MakeBizID(bcnmngevt.PrefixRegIdEvnt, bcnmngevt.SuffixRegIdEvnt)
		// 이벤트 번호 생성
		evntInfo.EvntNo = utility.MakeBizNumber(bcnmngevt.PrefixNoEvnt, bcnmngevt.SuffixNoEvnt)

		// 등록일시
		evntInfo.Regdt = srvrTime
		// 등록자
		evntInfo.Regr = pAdmnInfo.AdmnRegId
	}

	evntInfo.EvntTitle = pRequest.EvntTitle
	evntInfo.EvntDestn = pRequest.EvntDestn
	evntInfo.EvntCd = pRequest.EvntCd
	evntInfo.EvntTypCd = pRequest.EvntTypCd
	evntInfo.EvntStCd = pRequest.EvntStCd

	var dt time.Time

	// 날짜 포맷 검사
	dt, err = time.Parse(bcncommon.TimeFormatDay, pRequest.EvntStrdt)
	if err != nil {
		enc = enc.NewErrNCode("EvntSave --> time.Parse(bcncommon.TimeFormatDay, pRequest.EvntStrdt)", bcnmafiamngcommon.ME001109998, bcnmafiamngcommon.ME001109998Caus, bcnmafiamngcommon.ME001109998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 시작일
	evntInfo.EvntStrdt = dt

	// 날짜 포맷 검사
	dt, err = time.Parse(bcncommon.TimeFormatDay, pRequest.EvntEnddt)
	if err != nil {
		enc = enc.NewErrNCode("EvntSave --> time.Parse(bcncommon.TimeFormatDay, pRequest.EvntEnddt)", bcnmafiamngcommon.ME001109997, bcnmafiamngcommon.ME001109997Caus, bcnmafiamngcommon.ME001109997Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 종료일
	evntInfo.EvntEnddt = dt

	evntInfo.EvntPrnTypCd = pRequest.EvntPrnTypCd

	// 이벤트출력유형코드에 따른 파일 유무 확인
	if strings.Compare(pRequest.EvntPrnTypCd, bcnmngevt.EvntPrnTypHtml) == 0 ||
		strings.Compare(pRequest.EvntPrnTypCd, bcnmngevt.EvntPrnTypHtml) == 0 {
		if len(pRequest.EvntPageUrl) < 1 {
			enc = enc.NewErrNCode("EvntSave --> time.Parse(bcncommon.TimeFormatDay, pRequest.EvntEnddt)", bcnmafiamngcommon.ME001100005, bcnmafiamngcommon.ME001100005Caus, bcnmafiamngcommon.ME001100005Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
	}
	evntInfo.EvntPageUrl = pRequest.EvntPageUrl
	evntInfo.EvntCtt = pRequest.EvntCtt

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.Yn(), enc.Name(), enc.Error())
			if !enc.Yn() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewErrNCode("Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// upsert
	crdValid = db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("EvntSave --> upsert(&evntInfo)", bcnmafiamngcommon.ME001100003, bcnmafiamngcommon.ME001100003Caus, bcnmafiamngcommon.ME001100003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("EvntSave --> upsert(&evntInfo)", bcnmafiamngcommon.ME001100004, bcnmafiamngcommon.ME001100004Caus, bcnmafiamngcommon.ME001100004Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// EvntDel : W-MNG-EVT-01-004	이벤트 삭제
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntDelReq
// @Return reply bmlmngevt.EvntDelReply, result bool, resultCode string, resultMsg string
func EvntDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntDelReq) (bmlmngevt.EvntDelReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntDelReply

		//crdValid *gorm.DB
		//evntInfo        dbmlmafiaevt.EvntInfo
		//evntList        []bmlmngevt.EvntListForEvntListInqReply
		//err             error
		//enc             *utility.ErrNCode

	)

	// TODO : 이벤트 hard delete??? . 이벤트 상태코드에 삭제가 없음

	return reply, true, "", ""
}

// EvntScrnListInq : W-MNG-EVT-02-001	이벤트 화면 목록 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntScrnListInqReq
// @Return reply bmlmngevt.EvntScrnListInqReply, result bool, resultCode string, resultMsg string
func EvntScrnListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntScrnListInqReq) (bmlmngevt.EvntScrnListInqReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntScrnListInqReply

		scrnList []bmlmngevt.ScrnListForEvntScrnListInqReply

		comCdInfo dbmlcommon.ComCdInfo
		crdValid  *gorm.DB
		err       error
		enc       *utility.ErrNCode

		escStr = bcnmafiamngmem.EscStr
	)

	crdValid = db.Select(`com_cd_nm ScrnNm
							 , com_cd    ScrnCd
						`).
		Model(&comCdInfo).
		Where(`com_cd_grp_id = ?`, bcnmngevt.EvntScrnCdGrp)
	// 검색어 유무에 따른 처리 - 검색어가 없는 경우 like 쿼리를 빈값으로 처리하게 되면 null 인 것이 누락되기 때문에 검색어가 없는 경우 where 절 자체를 없애야 함.
	if len(pRequest.Srchw) > 0 {
		crdValid = crdValid.Where(`com_cd_nm like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	}
	crdValid = crdValid.Find(&scrnList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("EvntScrnListInq --> Find(&comCdInfo)", bcnmafiamngcommon.ME001100004, bcnmafiamngcommon.ME001100004Caus, bcnmafiamngcommon.ME001100004Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(scrnList) < 1 || scrnList == nil {
		scrnList = make([]bmlmngevt.ScrnListForEvntScrnListInqReply, 0)
	}

	reply.ScrnList = scrnList

	return reply, true, "", ""
}

// EvntSettpScrnListInq : W-MNG-EVT-02-002	이벤트 설정 화면 목록 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntSettpScrnListInqReq
// @Return reply bmlmngevt.EvntSettpScrnListInqReply, result bool, resultCode string, resultMsg string
func EvntSettpScrnListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntSettpScrnListInqReq) (bmlmngevt.EvntSettpScrnListInqReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntSettpScrnListInqReply

		settpScrnList []bmlmngevt.SettpScrnListForEvntSettpScrnListInqReply

		crdValid *gorm.DB
		err      error
		enc      *utility.ErrNCode
	)

	crdValid = db.Select(`cci.com_cd_nm  ScrnNm
							 , es.lnk_scrn_cd ScrnCd
							 , cci.com_cd
						`).
		Table(`evnt_scrn es`).
		Joins(`inner join (select * from evnt_info where evnt_no = ?) ei
                    on es.evnt_reg_id = ei.evnt_reg_id`, pRequest.EvntNo).
		Joins(`inner join com_cd_info cci
                    on cci.com_cd = es.lnk_scrn_cd`)
	crdValid = crdValid.Find(&settpScrnList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("EvntSettpScrnListInq --> Find(&settpScrnList)", bcnmafiamngcommon.ME001100006, bcnmafiamngcommon.ME001100006Caus, bcnmafiamngcommon.ME001100006Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(settpScrnList) < 1 || settpScrnList == nil {
		settpScrnList = make([]bmlmngevt.SettpScrnListForEvntSettpScrnListInqReply, 0)
	}

	reply.SettpScrnList = settpScrnList

	return reply, true, "", ""
}

// EvntSettpScrnAdd : W-MNG-EVT-02-003	이벤트 설정 화면 추가
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntSettpScrnAddReq
// @Return reply bmlmngevt.EvntSettpScrnAddReply, result bool, resultCode string, resultMsg string
func EvntSettpScrnAdd(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntSettpScrnAddReq) (bmlmngevt.EvntSettpScrnAddReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntSettpScrnAddReply

		comCdInfo dbmlcommon.ComCdInfo
		evntScrns []dbmlmafiaevt.EvntScrn
		evntInfo  dbmlmafiaevt.EvntInfo

		crdValid, tx *gorm.DB
		err, txErr   error
		enc          *utility.ErrNCode
		srvrTime     time.Time
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	evntInfo.EvntNo = pRequest.EvntNo
	crdValid = db.Find(&evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("EvntSettpScrnAdd --> Find(&comCdInfo)", bcnmafiamngcommon.ME001100002, bcnmafiamngcommon.ME001100002Caus, bcnmafiamngcommon.ME001100002Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	for _, v := range pRequest.ScrnList {
		// 링크화면코드가 올바른지 검사
		comCdInfo.ComCd = v.ScrnCd
		crdValid = db.Find(&comCdInfo)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("EvntSettpScrnAdd --> Find(&comCdInfo)", bcnmafiamngcommon.ME001100007, bcnmafiamngcommon.ME001100007Caus, bcnmafiamngcommon.ME001100007Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 조회되지 않아 오류 발생
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("EvntSettpScrnAdd --> Find(&comCdInfo).RowsAffected", bcnmafiamngcommon.ME001100008, bcnmafiamngcommon.ME001100008Caus, bcnmafiamngcommon.ME001100008Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		evntScrns = append(evntScrns, dbmlmafiaevt.EvntScrn{
			EvntRegId: evntInfo.EvntRegId,
			LnkScrnCd: v.ScrnCd,
			Regdt:     srvrTime,
			Regr:      pAdmnInfo.AdmnRegId,
		})
		crdValid = nil
	}
	if len(evntScrns) < 1 {
		enc = enc.NewErrNCode("EvntSettpScrnAdd --> len(evntScrns)", bcnmafiamngcommon.ME001100007, bcnmafiamngcommon.ME001100007Caus, bcnmafiamngcommon.ME001100007Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.Yn(), enc.Name(), enc.Error())
			if !enc.Yn() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewErrNCode("Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = db.Create(&evntScrns)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("EvntSettpScrnAdd --> Create(&evntScrns)", bcnmafiamngcommon.ME001100009, bcnmafiamngcommon.ME001100009Caus, bcnmafiamngcommon.ME001100009Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < int64(len(pRequest.ScrnList)) {
		enc = enc.NewErrNCode("EvntSettpScrnAdd --> Create(&evntScrns)", bcnmafiamngcommon.ME001100010, bcnmafiamngcommon.ME001100010Caus, bcnmafiamngcommon.ME001100010Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// EvntSettpScrnDel : W-MNG-EVT-02-004	이벤트 설정 화면 삭제
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntSettpScrnDelReq
// @Return reply bmlmngevt.EvntSettpScrnDelReply, result bool, resultCode string, resultMsg string
func EvntSettpScrnDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntSettpScrnDelReq) (bmlmngevt.EvntSettpScrnDelReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntSettpScrnDelReply

		comCdInfo dbmlcommon.ComCdInfo
		evntScrns []dbmlmafiaevt.EvntScrn
		evntInfo  dbmlmafiaevt.EvntInfo

		crdValid, tx *gorm.DB
		err, txErr   error
		enc          *utility.ErrNCode
	)

	evntInfo.EvntNo = pRequest.EvntNo
	crdValid = db.Find(&evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("EvntSettpScrnDel --> Find(&comCdInfo)", bcnmafiamngcommon.ME001100002, bcnmafiamngcommon.ME001100002Caus, bcnmafiamngcommon.ME001100002Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	for _, v := range pRequest.ScrnList {
		// 링크화면코드가 올바른지 검사
		comCdInfo.ComCd = v.ScrnCd
		crdValid = db.Find(&comCdInfo)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("EvntSettpScrnDel --> Find(&comCdInfo)", bcnmafiamngcommon.ME001100007, bcnmafiamngcommon.ME001100007Caus, bcnmafiamngcommon.ME001100007Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 조회되지 않아 오류 발생
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("EvntSettpScrnDel --> Find(&comCdInfo).RowsAffected", bcnmafiamngcommon.ME001100008, bcnmafiamngcommon.ME001100008Caus, bcnmafiamngcommon.ME001100008Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		evntScrns = append(evntScrns, dbmlmafiaevt.EvntScrn{
			EvntRegId: evntInfo.EvntRegId,
			LnkScrnCd: v.ScrnCd,
		})
		crdValid = nil
	}
	if len(evntScrns) < 1 {
		enc = enc.NewErrNCode("EvntSettpScrnDel --> len(evntScrns)", bcnmafiamngcommon.ME001100007, bcnmafiamngcommon.ME001100007Caus, bcnmafiamngcommon.ME001100007Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.Yn(), enc.Name(), enc.Error())
			if !enc.Yn() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewErrNCode("Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = db.Delete(&evntScrns)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("EvntSettpScrnDel --> Create(&evntScrns)", bcnmafiamngcommon.ME001100009, bcnmafiamngcommon.ME001100009Caus, bcnmafiamngcommon.ME001100009Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < int64(len(pRequest.ScrnList)) {
		enc = enc.NewErrNCode("EvntSettpScrnDel --> Create(&evntScrns)", bcnmafiamngcommon.ME001100010, bcnmafiamngcommon.ME001100010Caus, bcnmafiamngcommon.ME001100010Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// EvntMmbNtryCartListInq : W-MNG-EVT-03-001	이벤트 회원 가입 카르텔 목록 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntMmbNtryCartListInqReq
// @Return reply bmlmngevt.EvntMmbNtryCartListInqReply, result bool, resultCode string, resultMsg string
func EvntMmbNtryCartListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntMmbNtryCartListInqReq) (bmlmngevt.EvntMmbNtryCartListInqReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntMmbNtryCartListInqReply

		cartList []bmlmngevt.CartListForEvntMmbNtryCartListInqReply

		cart     dbmlmafiacart.Cart
		crdValid *gorm.DB
		err      error
		enc      *utility.ErrNCode

		escStr = bcnmafiamngmem.EscStr
	)

	crdValid = db.Select(`cart_nm CartNm
							 , cart_no CartNo
						`).
		Model(&cart).
		Where(`cart_st_cd = ?`, bcnmngevt.CartUsing)
	if len(pRequest.Srchw) > 0 {
		crdValid = crdValid.Where(`cart_nm like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	}
	crdValid = crdValid.Find(&cartList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("EvntMmbNtryCartListInq --> Find(&cartList)", bcnmafiamngcommon.ME001100011, bcnmafiamngcommon.ME001100011Caus, bcnmafiamngcommon.ME001100011Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(cartList) < 1 || cartList == nil {
		cartList = make([]bmlmngevt.CartListForEvntMmbNtryCartListInqReply, 0)
	}

	reply.CartList = cartList

	return reply, true, "", ""
}

// EvntMmbNtryCartSettpListInq : W-MNG-EVT-03-002	이벤트 회원 가입 카르텔 설정 목록 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntMmbNtryCartSettpListInqReq
// @Return reply bmlmngevt.EvntMmbNtryCartSettpListInqReply, result bool, resultCode string, resultMsg string
func EvntMmbNtryCartSettpListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntMmbNtryCartSettpListInqReq) (bmlmngevt.EvntMmbNtryCartSettpListInqReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntMmbNtryCartSettpListInqReply

		cartList []bmlmngevt.CartListForEvntMmbNtryCartSettpListInqReply

		crdValid *gorm.DB
		err      error
		enc      *utility.ErrNCode
	)

	crdValid = db.Select(`c.cart_nm CartNm
							 , c.cart_no CartNo
						`).
		Table(`cart_mmb_ntry_evnt cmne`).
		Joins(`
         inner join (select * from evnt_info where evnt_no = ?) ei
                    on cmne.evnt_reg_id = ei.evnt_reg_id`, pRequest.EvntNo).
		Joins(`inner join cart c
                    on c.cart_reg_id = cmne.cart_reg_id`)
	crdValid = crdValid.Find(&cartList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("EvntMmbNtryCartListInq --> Find(&cartList)", bcnmafiamngcommon.ME001100011, bcnmafiamngcommon.ME001100011Caus, bcnmafiamngcommon.ME001100011Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(cartList) < 1 || cartList == nil {
		cartList = make([]bmlmngevt.CartListForEvntMmbNtryCartSettpListInqReply, 0)
	}

	reply.CartList = cartList

	return reply, true, "", ""
}

// EvntMmbNtryCartAdd : W-MNG-EVT-03-003	이벤트 회원 가입 카르텔 추가
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntMmbNtryCartAddReq
// @Return reply bmlmngevt.EvntMmbNtryCartAddReply, result bool, resultCode string, resultMsg string
func EvntMmbNtryCartAdd(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntMmbNtryCartAddReq) (bmlmngevt.EvntMmbNtryCartAddReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntMmbNtryCartAddReply

		//crdValid *gorm.DB
		//evntInfo        dbmlmafiaevt.EvntInfo
		//evntList        []bmlmngevt.EvntListForEvntListInqReply
		//err             error
		//enc             *utility.ErrNCode

	)

	return reply, true, "", ""
}

// EvntMmbNtryCartDel : W-MNG-EVT-03-004	이벤트 회원 가입 카르텔 삭제
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntMmbNtryCartDelReq
// @Return reply bmlmngevt.EvntMmbNtryCartDelReply, result bool, resultCode string, resultMsg string
func EvntMmbNtryCartDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntMmbNtryCartDelReq) (bmlmngevt.EvntMmbNtryCartDelReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntMmbNtryCartDelReply

		//crdValid *gorm.DB
		//evntInfo        dbmlmafiaevt.EvntInfo
		//evntList        []bmlmngevt.EvntListForEvntListInqReply
		//err             error
		//enc             *utility.ErrNCode

	)

	return reply, true, "", ""
}

// EvntAirdpListInq : W-MNG-EVT-04-001	이벤트 에어드롭 목록 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntAirdpListInqReq
// @Return reply bmlmngevt.EvntAirdpListInqReply, result bool, resultCode string, resultMsg string
func EvntAirdpListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntAirdpListInqReq) (bmlmngevt.EvntAirdpListInqReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntAirdpListInqReply

		//crdValid *gorm.DB
		//evntInfo        dbmlmafiaevt.EvntInfo
		//evntList        []bmlmngevt.EvntListForEvntListInqReply
		//err             error
		//enc             *utility.ErrNCode

	)

	return reply, true, "", ""
}

// EvntAirdpSettpInfoInq : W-MNG-EVT-04-002	이벤트 에어드롭 설정 정보 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntAirdpSettpInfoInqReq
// @Return reply bmlmngevt.EvntAirdpSettpInfoInqReply, result bool, resultCode string, resultMsg string
func EvntAirdpSettpInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntAirdpSettpInfoInqReq) (bmlmngevt.EvntAirdpSettpInfoInqReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntAirdpSettpInfoInqReply

		//crdValid *gorm.DB
		//evntInfo        dbmlmafiaevt.EvntInfo
		//evntList        []bmlmngevt.EvntListForEvntListInqReply
		//err             error
		//enc             *utility.ErrNCode

	)

	return reply, true, "", ""
}

// EvntAirdpSettpSave : W-MNG-EVT-04-003	이벤트 에어드롭 설정 저장
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntAirdpSettpSaveReq
// @Return reply bmlmngevt.EvntAirdpSettpSaveReply, result bool, resultCode string, resultMsg string
func EvntAirdpSettpSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntAirdpSettpSaveReq) (bmlmngevt.EvntAirdpSettpSaveReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntAirdpSettpSaveReply

		//crdValid *gorm.DB
		//evntInfo        dbmlmafiaevt.EvntInfo
		//evntList        []bmlmngevt.EvntListForEvntListInqReply
		//err             error
		//enc             *utility.ErrNCode

	)

	return reply, true, "", ""
}

// EvntAirdpSettpDel : W-MNG-EVT-04-004	이벤트 에어드롭 설정 삭제
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntAirdpSettpDelReq
// @Return reply bmlmngevt.EvntAirdpSettpDelReply, result bool, resultCode string, resultMsg string
func EvntAirdpSettpDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntAirdpSettpDelReq) (bmlmngevt.EvntAirdpSettpDelReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntAirdpSettpDelReply

		//crdValid *gorm.DB
		//evntInfo        dbmlmafiaevt.EvntInfo
		//evntList        []bmlmngevt.EvntListForEvntListInqReply
		//err             error
		//enc             *utility.ErrNCode

	)

	return reply, true, "", ""
}

// EvntVotInfoInq : W-MNG-EVT-05-001	이벤트 투표 정보 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntVotInfoInqReq
// @Return reply bmlmngevt.EvntVotInfoInqReply, result bool, resultCode string, resultMsg string
func EvntVotInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntVotInfoInqReq) (bmlmngevt.EvntVotInfoInqReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntVotInfoInqReply

		//crdValid *gorm.DB
		//evntInfo        dbmlmafiaevt.EvntInfo
		//evntList        []bmlmngevt.EvntListForEvntListInqReply
		//err             error
		//enc             *utility.ErrNCode

	)

	return reply, true, "", ""
}

// EvntVotInfoSave : W-MNG-EVT-05-002	이벤트 투표 정보 저장
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntVotInfoSaveReq
// @Return reply bmlmngevt.EvntVotInfoSaveReply, result bool, resultCode string, resultMsg string
func EvntVotInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntVotInfoSaveReq) (bmlmngevt.EvntVotInfoSaveReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntVotInfoSaveReply

		//crdValid *gorm.DB
		//evntInfo        dbmlmafiaevt.EvntInfo
		//evntList        []bmlmngevt.EvntListForEvntListInqReply
		//err             error
		//enc             *utility.ErrNCode

	)

	return reply, true, "", ""
}
