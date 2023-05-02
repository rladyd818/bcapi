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
	"bcapi/lib/utility/page"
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
		sp              *page.SimplyPageInfo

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
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntListInq --> len(pRequest.EvntSrchStrdt) < 1 || len(pRequest.EvntSrchEnddt) < 1", bcnmafiamngcommon.ME001109999, bcnmafiamngcommon.ME001109999Caus, bcnmafiamngcommon.ME001109999Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 시작일 포멧 검사
		_, err = time.Parse(bcncommon.TimeFormatDay, pRequest.EvntSrchStrdt)
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntListInq --> time.Parse(bcncommon.TimeFormatDay, pRequest.EvntSrchStrdt)", bcnmafiamngcommon.ME001109998, bcnmafiamngcommon.ME001109998Caus, bcnmafiamngcommon.ME001109998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 종료일 포멧 검사
		_, err = time.Parse(bcncommon.TimeFormatDay, pRequest.EvntSrchEnddt)
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntListInq --> time.Parse(bcncommon.TimeFormatDay, pRequest.EvntSrchEnddt)", bcnmafiamngcommon.ME001109997, bcnmafiamngcommon.ME001109997Caus, bcnmafiamngcommon.ME001109997Msg, err)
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
                    on ccist.com_cd = ei.evnt_st_cd`).
		Order(`regdt desc`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &evntList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntListInq --> SimplyPagination()", bcnmafiamngcommon.ME001100001, bcnmafiamngcommon.ME001100001Caus, bcnmafiamngcommon.ME001100001Msg, err)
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
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntDtlsInfoInq --> Find(&reply)", bcnmafiamngcommon.ME001100002, bcnmafiamngcommon.ME001100002Caus, bcnmafiamngcommon.ME001100002Msg, err)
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
		crdValid = db.Find(&evntInfo, &evntInfo)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSave --> Find(&evntInfo)", bcnmafiamngcommon.ME001100002, bcnmafiamngcommon.ME001100002Caus, bcnmafiamngcommon.ME001100002Msg, err)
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
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSave --> time.Parse(bcncommon.TimeFormatDay, pRequest.EvntStrdt)", bcnmafiamngcommon.ME001109998, bcnmafiamngcommon.ME001109998Caus, bcnmafiamngcommon.ME001109998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 시작일
	evntInfo.EvntStrdt = dt

	// 날짜 포맷 검사
	dt, err = time.Parse(bcncommon.TimeFormatDay, pRequest.EvntEnddt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSave --> time.Parse(bcncommon.TimeFormatDay, pRequest.EvntEnddt)", bcnmafiamngcommon.ME001109997, bcnmafiamngcommon.ME001109997Caus, bcnmafiamngcommon.ME001109997Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 종료일
	evntInfo.EvntEnddt = dt

	evntInfo.EvntPrnTypCd = pRequest.EvntPrnTypCd

	// 이벤트출력유형코드에 따른 파일 유무 확인
	if strings.Compare(pRequest.EvntPrnTypCd, bcnmngevt.EvntPrnTypHtml) == 0 ||
		strings.Compare(pRequest.EvntPrnTypCd, bcnmngevt.EvntPrnTypHtml) == 0 {
		if len(pRequest.EvntPageUrl) < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSave --> time.Parse(bcncommon.TimeFormatDay, pRequest.EvntEnddt)", bcnmafiamngcommon.ME001100005, bcnmafiamngcommon.ME001100005Caus, bcnmafiamngcommon.ME001100005Msg, nil)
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
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// upsert
	crdValid = tx.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSave --> upsert(&evntInfo)", bcnmafiamngcommon.ME001100003, bcnmafiamngcommon.ME001100003Caus, bcnmafiamngcommon.ME001100003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSave --> upsert(&evntInfo)", bcnmafiamngcommon.ME001100004, bcnmafiamngcommon.ME001100004Caus, bcnmafiamngcommon.ME001100004Msg, nil)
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

		airdpEvnts          []dbmlmafiaevt.AirdpEvnt
		cartMmbNtryEvnts    []dbmlmafiaevt.CartMmbNtryEvnt
		evntScrns           []dbmlmafiaevt.EvntScrn
		mmbVotEvntPtcnRslts []dbmlmafiaevt.MmbVotEvntPtcnRslt
		votEvntOptos        []dbmlmafiaevt.VotEvntOpto
		votEvnt             dbmlmafiaevt.VotEvnt
		evntInfo            dbmlmafiaevt.EvntInfo

		crdValid, tx *gorm.DB
		err, txErr   error
		enc          *utility.ErrNCode
	)

	// 이벤트 조회
	evntInfo.EvntNo = pRequest.EvntNo
	crdValid = db.Find(&evntInfo, &evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntDel --> Find(&evntInfo)", bcnmafiamngcommon.ME001100013, bcnmafiamngcommon.ME001100013Caus, bcnmafiamngcommon.ME001100013Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntDel --> Find(&evntInfo)", bcnmafiamngcommon.ME001100014, bcnmafiamngcommon.ME001100014Caus, bcnmafiamngcommon.ME001100014Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 이벤트 화면 조회
	crdValid = db.
		Table(`evnt_scrn`).
		Joins(`inner join (select * from evnt_info where evnt_no = ?) ei
                    on evnt_scrn.evnt_reg_id = ei.evnt_reg_id`, pRequest.EvntNo)
	crdValid = crdValid.Find(&evntScrns)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntDel --> Find(&evntScrns)", bcnmafiamngcommon.ME001100006, bcnmafiamngcommon.ME001100006Caus, bcnmafiamngcommon.ME001100006Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 회원가입 이벤트 조회
	crdValid = db.
		Table(`cart_mmb_ntry_evnt`).
		Joins(`inner join (select * from evnt_info where evnt_no = ?) ei
                    on cart_mmb_ntry_evnt.evnt_reg_id = ei.evnt_reg_id`, pRequest.EvntNo)
	crdValid = crdValid.Find(&cartMmbNtryEvnts)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntDel --> Find(&cartMmbNtryEvnts)", bcnmafiamngcommon.ME001100011, bcnmafiamngcommon.ME001100011Caus, bcnmafiamngcommon.ME001100011Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 에어드롭 이벤트 조회
	crdValid = db.
		Table(`airdp_evnt`).
		Joins(`inner join (select * from evnt_info where evnt_no = ?) ei
                    on airdp_evnt.evnt_reg_id = ei.evnt_reg_id`, pRequest.EvntNo)
	crdValid = crdValid.Find(&airdpEvnts)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntDel --> Find(&airdpEvnts)", bcnmafiamngcommon.ME001100011, bcnmafiamngcommon.ME001100011Caus, bcnmafiamngcommon.ME001100011Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 투표 이벤트 조회
	// 이벤트 투표정보 조회
	crdValid = db.
		Table(`(select * from evnt_info where evnt_no = ?) ei`, pRequest.EvntNo).
		Joins(`inner join vot_evnt
    				on vot_evnt.evnt_reg_id = ei.evnt_reg_id`)
	crdValid = crdValid.Find(&votEvnt)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntDel --> Find(&evntVotInfoNOptoList)", bcnmafiamngcommon.ME001100032, bcnmafiamngcommon.ME001100032Caus, bcnmafiamngcommon.ME001100032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 이벤트 투표항목 조회
	crdValid = db.
		Table(`(select * from evnt_info where evnt_no = ?) ei`, pRequest.EvntNo).
		Joins(`inner join vot_evnt ve
    				on ve.evnt_reg_id = ei.evnt_reg_id`).
		Joins(`inner join vot_evnt_opto
                    on ve.evnt_reg_id = vot_evnt_opto.evnt_reg_id`)
	crdValid = crdValid.Find(&votEvntOptos)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntDel --> Find(&evntVotInfoNOptoList)", bcnmafiamngcommon.ME001100027, bcnmafiamngcommon.ME001100027Caus, bcnmafiamngcommon.ME001100027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 회원 투표 이벤트 참여 결과
	crdValid = db.
		Table(`mmb_vot_evnt_ptcn_rslt`).
		Joins(`inner join (select * from evnt_info where evnt_no = ?) ei
                    on mmb_vot_evnt_ptcn_rslt.evnt_reg_id = ei.evnt_reg_id`, pRequest.EvntNo)
	crdValid = crdValid.Find(&mmbVotEvntPtcnRslts)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntDel --> Find(&evntVotInfoNOptoList)", bcnmafiamngcommon.ME001100039, bcnmafiamngcommon.ME001100039Caus, bcnmafiamngcommon.ME001100039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원 투표 이벤트 참여 결과 삭제
	if len(mmbVotEvntPtcnRslts) > 0 {
		crdValid = tx.Delete(&mmbVotEvntPtcnRslts)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntDel --> Delete(&mmbVotEvntPtcnRslts)", bcnmafiamngcommon.ME001100046, bcnmafiamngcommon.ME001100046Caus, bcnmafiamngcommon.ME001100046Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < int64(len(mmbVotEvntPtcnRslts)) {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntDel --> Delete(&mmbVotEvntPtcnRslts)", bcnmafiamngcommon.ME001100047, bcnmafiamngcommon.ME001100047Caus, bcnmafiamngcommon.ME001100047Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}
	// 투표 이벤트 항목 삭제
	if len(votEvnt.VotEvntNo) > 0 {
		if len(votEvntOptos) > 0 {
			crdValid = tx.Delete(&votEvntOptos)
			err = crdValid.Error
			if err != nil {
				enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&votEvntOptos)", bcnmafiamngcommon.ME001100042, bcnmafiamngcommon.ME001100042Caus, bcnmafiamngcommon.ME001100042Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < int64(len(votEvntOptos)) {
				enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&votEvntOptos)", bcnmafiamngcommon.ME001100043, bcnmafiamngcommon.ME001100043Caus, bcnmafiamngcommon.ME001100043Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		}
		// 투표 이벤트 삭제
		crdValid = tx.Delete(&votEvnt, &votEvnt)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&votEvnt)", bcnmafiamngcommon.ME001100044, bcnmafiamngcommon.ME001100044Caus, bcnmafiamngcommon.ME001100044Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&votEvnt)", bcnmafiamngcommon.ME001100045, bcnmafiamngcommon.ME001100045Caus, bcnmafiamngcommon.ME001100045Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}
	// 에어드롭 이벤트 삭제
	if len(airdpEvnts) > 0 {
		crdValid = tx.Delete(&airdpEvnts)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&airdpEvnts)", bcnmafiamngcommon.ME001100023, bcnmafiamngcommon.ME001100023Caus, bcnmafiamngcommon.ME001100023Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < int64(len(airdpEvnts)) {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&airdpEvnts)", bcnmafiamngcommon.ME001100024, bcnmafiamngcommon.ME001100024Caus, bcnmafiamngcommon.ME001100024Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}
	// 카르텔 회원가입 이벤트 삭제
	if len(cartMmbNtryEvnts) > 0 {
		crdValid = tx.Delete(&cartMmbNtryEvnts)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&cartMmbNtryEvnts)", bcnmafiamngcommon.ME001100048, bcnmafiamngcommon.ME001100048Caus, bcnmafiamngcommon.ME001100048Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < int64(len(cartMmbNtryEvnts)) {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&cartMmbNtryEvnts)", bcnmafiamngcommon.ME001100049, bcnmafiamngcommon.ME001100049Caus, bcnmafiamngcommon.ME001100049Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}
	// 이벤트 화면 삭제
	if len(evntScrns) > 0 {
		crdValid = tx.Delete(&evntScrns)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&evntScrns)", bcnmafiamngcommon.ME001100040, bcnmafiamngcommon.ME001100040Caus, bcnmafiamngcommon.ME001100040Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < int64(len(evntScrns)) {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&evntScrns)", bcnmafiamngcommon.ME001100041, bcnmafiamngcommon.ME001100041Caus, bcnmafiamngcommon.ME001100041Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}
	// 이벤트 삭제
	crdValid = tx.Delete(&evntInfo, &evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&evntInfo)", bcnmafiamngcommon.ME001100050, bcnmafiamngcommon.ME001100050Caus, bcnmafiamngcommon.ME001100050Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&evntInfo)", bcnmafiamngcommon.ME001100051, bcnmafiamngcommon.ME001100051Caus, bcnmafiamngcommon.ME001100015Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
		return reply, false, enc.Code(), enc.Msg()
	}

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
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntScrnListInq --> Find(&comCdInfo)", bcnmafiamngcommon.ME001100004, bcnmafiamngcommon.ME001100004Caus, bcnmafiamngcommon.ME001100004Msg, err)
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
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnListInq --> Find(&settpScrnList)", bcnmafiamngcommon.ME001100006, bcnmafiamngcommon.ME001100006Caus, bcnmafiamngcommon.ME001100006Msg, err)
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
	crdValid = db.Find(&evntInfo, &evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnAdd --> Find(&comCdInfo)", bcnmafiamngcommon.ME001100002, bcnmafiamngcommon.ME001100002Caus, bcnmafiamngcommon.ME001100002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	for _, v := range pRequest.ScrnList {
		// 링크화면코드가 올바른지 검사
		comCdInfo.ComCd = v.ScrnCd
		crdValid = db.Find(&comCdInfo, &comCdInfo)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnAdd --> Find(&comCdInfo)", bcnmafiamngcommon.ME001100007, bcnmafiamngcommon.ME001100007Caus, bcnmafiamngcommon.ME001100007Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 조회되지 않아 오류 발생
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnAdd --> Find(&comCdInfo).RowsAffected", bcnmafiamngcommon.ME001100008, bcnmafiamngcommon.ME001100008Caus, bcnmafiamngcommon.ME001100008Msg, nil)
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
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnAdd --> len(evntScrns)", bcnmafiamngcommon.ME001100007, bcnmafiamngcommon.ME001100007Caus, bcnmafiamngcommon.ME001100007Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = tx.Create(&evntScrns)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnAdd --> Create(&evntScrns)", bcnmafiamngcommon.ME001100009, bcnmafiamngcommon.ME001100009Caus, bcnmafiamngcommon.ME001100009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < int64(len(pRequest.ScrnList)) {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnAdd --> Create(&evntScrns)", bcnmafiamngcommon.ME001100010, bcnmafiamngcommon.ME001100010Caus, bcnmafiamngcommon.ME001100010Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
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
	crdValid = db.Find(&evntInfo, &evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Find(&comCdInfo)", bcnmafiamngcommon.ME001100002, bcnmafiamngcommon.ME001100002Caus, bcnmafiamngcommon.ME001100002Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	for _, v := range pRequest.ScrnList {
		// 링크화면코드가 올바른지 검사
		comCdInfo.ComCd = v.ScrnCd
		crdValid = db.Find(&comCdInfo, &comCdInfo)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Find(&comCdInfo)", bcnmafiamngcommon.ME001100007, bcnmafiamngcommon.ME001100007Caus, bcnmafiamngcommon.ME001100007Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 조회되지 않아 오류 발생
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Find(&comCdInfo).RowsAffected", bcnmafiamngcommon.ME001100008, bcnmafiamngcommon.ME001100008Caus, bcnmafiamngcommon.ME001100008Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		evntScrns = append(evntScrns, dbmlmafiaevt.EvntScrn{
			EvntRegId: evntInfo.EvntRegId,
			LnkScrnCd: v.ScrnCd,
		})
		crdValid = nil
	}
	if len(evntScrns) < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> len(evntScrns)", bcnmafiamngcommon.ME001100007, bcnmafiamngcommon.ME001100007Caus, bcnmafiamngcommon.ME001100007Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = tx.Delete(&evntScrns)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&evntScrns)", bcnmafiamngcommon.ME001100040, bcnmafiamngcommon.ME001100040Caus, bcnmafiamngcommon.ME001100040Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < int64(len(pRequest.ScrnList)) {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntSettpScrnDel --> Delete(&evntScrns)", bcnmafiamngcommon.ME001100041, bcnmafiamngcommon.ME001100041Caus, bcnmafiamngcommon.ME001100041Msg, errors.New("RowsAffected : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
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
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartListInq --> Find(&cartList)", bcnmafiamngcommon.ME001100011, bcnmafiamngcommon.ME001100011Caus, bcnmafiamngcommon.ME001100011Msg, err)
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
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartListInq --> Find(&cartList)", bcnmafiamngcommon.ME001100011, bcnmafiamngcommon.ME001100011Caus, bcnmafiamngcommon.ME001100011Msg, err)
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

		evntInfo dbmlmafiaevt.EvntInfo
		cart     dbmlmafiacart.Cart

		cartMmbNtryEvnt  dbmlmafiaevt.CartMmbNtryEvnt
		cartMmbNtryEvnts []dbmlmafiaevt.CartMmbNtryEvnt

		crdValid, tx *gorm.DB
		err, txErr   error
		enc          *utility.ErrNCode
		srvrTime     time.Time
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 이벤트 조회
	evntInfo.EvntNo = pRequest.EvntNo
	crdValid = db.Find(&evntInfo, &evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartAdd --> Find(&evntInfo)", bcnmafiamngcommon.ME001100013, bcnmafiamngcommon.ME001100013Caus, bcnmafiamngcommon.ME001100013Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartAdd --> Find(&evntInfo)", bcnmafiamngcommon.ME001100014, bcnmafiamngcommon.ME001100014Caus, bcnmafiamngcommon.ME001100014Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 요청정보의 카르텔 번호 목록으로부터 카르텔을 조회하고 카르텔 등록아이디를 slice로 적재
	for _, v := range pRequest.CartList {
		cart.CartNo = v.CartNo
		crdValid = db.Find(&cart, &cart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartAdd --> Find(&cart)", bcnmafiamngcommon.ME001100011, bcnmafiamngcommon.ME001100011Caus, bcnmafiamngcommon.ME001100011Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartAdd --> Find(&cart)", bcnmafiamngcommon.ME001100012, bcnmafiamngcommon.ME001100012Caus, bcnmafiamngcommon.ME001100012Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 카르텔 회원 가입 이벤트 카르텔 설정 정보
		cartMmbNtryEvnt.EvntRegId = evntInfo.EvntRegId
		cartMmbNtryEvnt.CartRegId = cart.CartRegId
		cartMmbNtryEvnt.Regdt = srvrTime
		cartMmbNtryEvnt.Regr = pAdmnInfo.AdmnRegId

		cartMmbNtryEvnts = append(cartMmbNtryEvnts, cartMmbNtryEvnt)

		cart.InitCart()
		crdValid = nil
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 회원 가입 이벤트 카르텔 목록 저장
	crdValid = tx.Create(&cartMmbNtryEvnts)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartAdd --> Create(&cartMmbNtryEvnts)", bcnmafiamngcommon.ME001100015, bcnmafiamngcommon.ME001100015Caus, bcnmafiamngcommon.ME001100015Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 요청 수보다 작다면 오류
	if crdValid.RowsAffected < int64(len(pRequest.CartList)) {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartAdd --> Create(&cartMmbNtryEvnts)", bcnmafiamngcommon.ME001100016, bcnmafiamngcommon.ME001100016Caus, bcnmafiamngcommon.ME001100016Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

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

		evntInfo dbmlmafiaevt.EvntInfo
		cart     dbmlmafiacart.Cart

		cartMmbNtryEvnt  dbmlmafiaevt.CartMmbNtryEvnt
		cartMmbNtryEvnts []dbmlmafiaevt.CartMmbNtryEvnt

		crdValid, tx *gorm.DB
		err, txErr   error
		enc          *utility.ErrNCode
		srvrTime     time.Time
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 이벤트 조회
	evntInfo.EvntNo = pRequest.EvntNo
	crdValid = db.Find(&evntInfo, &evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartDel --> Find(&evntInfo)", bcnmafiamngcommon.ME001100013, bcnmafiamngcommon.ME001100013Caus, bcnmafiamngcommon.ME001100013Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartDel --> Find(&evntInfo)", bcnmafiamngcommon.ME001100014, bcnmafiamngcommon.ME001100014Caus, bcnmafiamngcommon.ME001100014Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 요청정보의 카르텔 번호 목록으로부터 카르텔을 조회하고 카르텔 등록아이디를 slice로 적재
	for _, v := range pRequest.CartList {
		cart.CartNo = v.CartNo
		crdValid = db.Find(&cart, &cart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartDel --> Find(&cart)", bcnmafiamngcommon.ME001100011, bcnmafiamngcommon.ME001100011Caus, bcnmafiamngcommon.ME001100011Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartDel --> Find(&cart)", bcnmafiamngcommon.ME001100012, bcnmafiamngcommon.ME001100012Caus, bcnmafiamngcommon.ME001100012Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 카르텔 회원 가입 이벤트 카르텔 설정 정보
		cartMmbNtryEvnt.EvntRegId = evntInfo.EvntRegId
		cartMmbNtryEvnt.CartRegId = cart.CartRegId
		cartMmbNtryEvnt.Regdt = srvrTime
		cartMmbNtryEvnt.Regr = pAdmnInfo.AdmnRegId

		cartMmbNtryEvnts = append(cartMmbNtryEvnts, cartMmbNtryEvnt)

		cart.InitCart()
		crdValid = nil
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 회원 가입 이벤트 카르텔 목록 저장
	crdValid = tx.Delete(&cartMmbNtryEvnts)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartDel --> Delete(&cartMmbNtryEvnts)", bcnmafiamngcommon.ME001100015, bcnmafiamngcommon.ME001100015Caus, bcnmafiamngcommon.ME001100015Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 요청 수보다 작다면 오류
	if crdValid.RowsAffected < int64(len(pRequest.CartList)) {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntMmbNtryCartDel --> Delete(&cartMmbNtryEvnts)", bcnmafiamngcommon.ME001100016, bcnmafiamngcommon.ME001100016Caus, bcnmafiamngcommon.ME001100016Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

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

		airdpList []bmlmngevt.AirdpListForEvntAirdpListInqReply

		crdValid *gorm.DB
		err      error
		enc      *utility.ErrNCode
		sp       *page.SimplyPageInfo
	)

	crdValid = db.Select(`ae.airdp_no     AirdpNo
							 , ae.blkchn_dv_cd
							 , ccib.com_cd_nm  BlkchnDvNm
							 , ae.coin_tkn_cd
							 , ccict.com_cd_nm CoinTknNm
							 , ae.airdp_qnt    AirdpQnt
							 , ae.regdt        Regdt
							 , ae.moddt        Moddt
						`).
		Table(`airdp_evnt ae`).
		Joins(`inner join (select * from evnt_info where evnt_no = ?) ei
                    on ae.evnt_reg_id = ei.evnt_reg_id`, pRequest.EvntNo).
		Joins(`inner join com_cd_info ccib
                    on ccib.com_cd = ae.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccict
                    on ccict.com_cd = ae.coin_tkn_cd`).
		Order(`ae.regdt desc`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &airdpList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpListInq --> Find(&airdpList)", bcnmafiamngcommon.ME001100017, bcnmafiamngcommon.ME001100017Caus, bcnmafiamngcommon.ME001100017Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(airdpList) < 1 || airdpList == nil {
		airdpList = make([]bmlmngevt.AirdpListForEvntAirdpListInqReply, 0)
	}

	reply.AirdpList = airdpList
	reply.PageInfo = sp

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

		crdValid *gorm.DB
		err      error
		enc      *utility.ErrNCode
	)

	crdValid = db.Select(`ae.airdp_no     AirdpNo
							 , ae.blkchn_dv_cd BlkchnDvCd
							 , ae.coin_tkn_cd  CoinTknCd
							 , ae.airdp_qnt    AirdpQnt
							 , ae.biz_wlt_reg_id
							 , bw.wlt_nm       BizWltNm
							 , ae.regdt        Regdt
							 , ae.moddt        Moddt
						`).
		Table(`(select * from airdp_evnt where airdp_no = ?) ae`, pRequest.AirdpNo).
		Joins(`inner join (select * from evnt_info where evnt_no = ?) ei
                    on ae.evnt_reg_id = ei.evnt_reg_id`, pRequest.EvntNo).
		Joins(`inner join com_cd_info ccib
                    on ccib.com_cd = ae.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccict
                    on ccict.com_cd = ae.coin_tkn_cd`).
		// TODO : 업무지갑명은 현재로서는 실시간으로 지갑배정을 할 수 없기에 무시하기로 함. 없무지갑 없이 조회되어도 무관함.
		Joins(`left join biz_wlt bw
                    on ae.biz_wlt_reg_id = bw.biz_wlt_reg_id`)
	crdValid = crdValid.Find(&reply)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpInfoInq --> Find(&reply)", bcnmafiamngcommon.ME001100018, bcnmafiamngcommon.ME001100018Caus, bcnmafiamngcommon.ME001100018Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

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

		airdpEvnt dbmlmafiaevt.AirdpEvnt
		evntInfo  dbmlmafiaevt.EvntInfo

		maxSeq       int64
		crdValid, tx *gorm.DB
		err, txErr   error
		enc          *utility.ErrNCode
		srvrTime     time.Time
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 이벤트 조회
	evntInfo.EvntNo = pRequest.EvntNo
	crdValid = db.Find(&evntInfo, &evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpSave --> Find(&evntInfo)", bcnmafiamngcommon.ME001100013, bcnmafiamngcommon.ME001100013Caus, bcnmafiamngcommon.ME001100013Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpSave --> Find(&evntInfo)", bcnmafiamngcommon.ME001100014, bcnmafiamngcommon.ME001100014Caus, bcnmafiamngcommon.ME001100014Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 에어드랍 번호가 있다면 기존 이벤트를 수정하는 로직으로 수행됨
	airdpEvnt.EvntRegId = evntInfo.EvntRegId
	if len(pRequest.AirdpNo) > 0 {
		airdpEvnt.AirdpNo = pRequest.AirdpNo
		// 수정을 위하여 기존 에어드랍을 조회
		crdValid = db.Find(&airdpEvnt, &airdpEvnt)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpSave --> Find(&airdpEvnt)", bcnmafiamngcommon.ME001100019, bcnmafiamngcommon.ME001100019Caus, bcnmafiamngcommon.ME001100019Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpSave --> Find(&airdpEvnt)", bcnmafiamngcommon.ME001100034, bcnmafiamngcommon.ME001100034Caus, bcnmafiamngcommon.ME001100034Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		airdpEvnt.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		airdpEvnt.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}
	} else {
		// 이벤트 번호가 없으므로, 이벤트 에어드랍 신규 등록 로직 수행
		// 에어드랍의 최대 시퀀스 구하기
		crdValid = db.Select(`max(reg_seq)`).
			Model(&airdpEvnt).
			Find(&maxSeq)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpSave --> Find(&maxSeq)", bcnmafiamngcommon.ME001100020, bcnmafiamngcommon.ME001100020Caus, bcnmafiamngcommon.ME001100020Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 에어드랍 시퀀스 생성
		if maxSeq > 0 {
			// 이전 에어드랍이 있으면 마지막 번호 + 1
			airdpEvnt.RegSeq = maxSeq + 1
		} else {
			// 이벤트에 에어드랍이 없다면 시작번호 1로 설정
			airdpEvnt.RegSeq = 1
		}
		// 에어드랍 번호 생성
		airdpEvnt.AirdpNo = utility.MakeBizNumber(bcnmngevt.PrefixNoAirDp, bcnmngevt.SuffixNoAirDp)
		airdpEvnt.Regdt = srvrTime
		airdpEvnt.Regr = pAdmnInfo.AdmnRegId
	}
	airdpEvnt.BlkchnDvCd = pRequest.BlkchnDvCd
	airdpEvnt.CoinTknCd = pRequest.CoinTknCd
	airdpEvnt.AirdpQnt = pRequest.AirdpQnt
	// TODO : 업무지갑은 실시간으로 줄 수 없기 때문에 무시하기로 함. 업무지갑 없이 에어드랍 저장
	crdValid = nil

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// upsert
	crdValid = tx.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&airdpEvnt)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpSave --> upsert(&airdpEvnt)", bcnmafiamngcommon.ME001100021, bcnmafiamngcommon.ME001100021Caus, bcnmafiamngcommon.ME001100021Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpSave --> upsert(&airdpEvnt)", bcnmafiamngcommon.ME001100022, bcnmafiamngcommon.ME001100022Caus, bcnmafiamngcommon.ME001100022Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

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

		airdpEvnt dbmlmafiaevt.AirdpEvnt
		evntInfo  dbmlmafiaevt.EvntInfo

		crdValid, tx *gorm.DB
		err, txErr   error
		enc          *utility.ErrNCode
	)

	// 이벤트 조회
	evntInfo.EvntNo = pRequest.EvntNo
	crdValid = db.Find(&evntInfo, &evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpDel --> Find(&evntInfo)", bcnmafiamngcommon.ME001100013, bcnmafiamngcommon.ME001100013Caus, bcnmafiamngcommon.ME001100013Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpDel --> Find(&evntInfo)", bcnmafiamngcommon.ME001100014, bcnmafiamngcommon.ME001100014Caus, bcnmafiamngcommon.ME001100014Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	airdpEvnt.EvntRegId = evntInfo.EvntRegId
	airdpEvnt.AirdpNo = pRequest.AirdpNo
	// 삭제를 위하여 기존 에어드랍을 조회
	crdValid = db.Find(&airdpEvnt, &airdpEvnt)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpDel --> Find(&airdpEvnt)", bcnmafiamngcommon.ME001100019, bcnmafiamngcommon.ME001100019Caus, bcnmafiamngcommon.ME001100019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpDel --> Find(&airdpEvnt)", bcnmafiamngcommon.ME001100034, bcnmafiamngcommon.ME001100034Caus, bcnmafiamngcommon.ME001100034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 에어드랍 삭제
	crdValid = tx.Delete(&airdpEvnt)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpDel --> Delete(&airdpEvnt)", bcnmafiamngcommon.ME001100023, bcnmafiamngcommon.ME001100023Caus, bcnmafiamngcommon.ME001100023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntAirdpSettpDel --> Delete(&airdpEvnt)", bcnmafiamngcommon.ME001100024, bcnmafiamngcommon.ME001100024Caus, bcnmafiamngcommon.ME001100024Msg, errors.New("삭제 개수 : "+strconv.Itoa(int(crdValid.RowsAffected))))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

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

		evntVotInfoNOptoList []bmlmngevt.EvntVotInfoNOptoListForEvntVotInfoInqReply
		itemList             []bmlmngevt.ItemListForEvntVotInfoInqReply
		item                 bmlmngevt.ItemListForEvntVotInfoInqReply

		crdValid *gorm.DB
		err      error
		enc      *utility.ErrNCode
	)

	// 이벤트 투표정보 조회
	crdValid = db.Select(`ve.vot_evnt_no          VotEvntNo
							 , ve.vot_evnt_typ_cd      VotEvntTypCd
							 , ve.vot_evnt_opto_typ_cd VotOptoTypCd
							 , ve.vot_evnt_item_cnt    ItemCnt
							 , veo.opto_no             ItemNo
							 , veo.item_nm             ItemNm
							 , veo.rcgn_value          RcgnValue
							 , veo.srt_seq             SrtSeq
							 , veo.reg_seq
						`).
		Table(`(select * from evnt_info where evnt_no = ?) ei`, pRequest.EvntNo).
		Joins(`inner join vot_evnt ve
    				on ve.evnt_reg_id = ei.evnt_reg_id`).
		Joins(`inner join vot_evnt_opto veo
                    on ve.evnt_reg_id = veo.evnt_reg_id`)
	crdValid = crdValid.Find(&evntVotInfoNOptoList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoInq --> Find(&evntVotInfoNOptoList)", bcnmafiamngcommon.ME001100025, bcnmafiamngcommon.ME001100025Caus, bcnmafiamngcommon.ME001100025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	if len(evntVotInfoNOptoList) > 0 {
		// 이벤트 투표 정보 및 선택지 반환
		for i, v := range evntVotInfoNOptoList {
			if i == 0 {
				reply.VotEvntNo = v.VotEvntNo
				reply.VotEvntTypCd = v.VotEvntTypCd
				reply.VotOptoTypCd = v.VotOptoTypCd
			}

			// 선택지 정보
			item.ItemNo = v.ItemNo
			item.ItemNm = v.ItemNm
			item.RcgnValue = v.RcgnValue
			item.SrtSeq = v.SrtSeq
			itemList = append(itemList, item)
		}
		reply.ItemCnt = int64(len(itemList))
		reply.Opto.ItemList = itemList
	}

	if len(reply.Opto.ItemList) < 1 || reply.Opto.ItemList == nil {
		reply.Opto.ItemList = make([]bmlmngevt.ItemListForEvntVotInfoInqReply, 0)
	}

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

		evntInfo           dbmlmafiaevt.EvntInfo
		votEvntOptos       []dbmlmafiaevt.VotEvntOpto
		votEvntOptosUpdOrg []dbmlmafiaevt.VotEvntOpto
		votEvntOptosDel    []dbmlmafiaevt.VotEvntOpto
		votEvntOpto        dbmlmafiaevt.VotEvntOpto
		votEvnt            dbmlmafiaevt.VotEvnt

		crdValid, tx  *gorm.DB
		err, txErr    error
		enc           *utility.ErrNCode
		srvrTime      time.Time
		maxOptoRegSeq int64
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 이벤트 조회
	evntInfo.EvntNo = pRequest.EvntNo
	crdValid = db.Find(&evntInfo, &evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Find(&evntInfo)", bcnmafiamngcommon.ME001100013, bcnmafiamngcommon.ME001100013Caus, bcnmafiamngcommon.ME001100013Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Find(&evntInfo)", bcnmafiamngcommon.ME001100036, bcnmafiamngcommon.ME001100036Caus, bcnmafiamngcommon.ME001100036Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 투표 정보 조회
	votEvnt.EvntRegId = evntInfo.EvntRegId
	crdValid = db.Find(&votEvnt, &votEvnt)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Find(&votEvnt)", bcnmafiamngcommon.ME001100025, bcnmafiamngcommon.ME001100025Caus, bcnmafiamngcommon.ME001100025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 요청정보의 항목 수 확인
	if int64(len(pRequest.Opto.ItemList)) != pRequest.ItemCnt {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> int64(len(pRequest.Opto.ItemList)) != pRequest.ItemCnt", bcnmafiamngcommon.ME001100038, bcnmafiamngcommon.ME001100038Caus, bcnmafiamngcommon.ME001100038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "EvntVotInfoSave --> len(votEvnt.VotEvntNo) > 0", len(votEvnt.VotEvntNo) > 0)

	// 투표 번호 유무에 따른 분기
	if len(votEvnt.VotEvntNo) > 0 {
		// 업데이트
		if len(pRequest.VotEvntNo) < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> len(pRequest.VotEvntNo)", bcnmafiamngcommon.ME001100026, bcnmafiamngcommon.ME001100026Caus, bcnmafiamngcommon.ME001100026Msg, errors.New("해당 이벤트를 조회한 투표번호 : "+votEvnt.VotEvntNo))
			return reply, false, enc.Code(), enc.Msg()
		}

		// 이벤트에 등록된 투표번호와 요청정보의 투표번호 비교
		if strings.Compare(votEvnt.VotEvntNo, pRequest.VotEvntNo) != 0 {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> strings.Compare(votEvnt.VotEvntNo, pRequest.VotEvntNo)", bcnmafiamngcommon.ME001100035, bcnmafiamngcommon.ME001100035Caus, bcnmafiamngcommon.ME001100035Msg, errors.New("해당 이벤트를 조회한 투표번호 : "+votEvnt.VotEvntNo))
			return reply, false, enc.Code(), enc.Msg()
		}

		// 업데이트할 투표 정보
		votEvnt.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		votEvnt.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

		// 선택지 목록 조회
		votEvntOpto.EvntRegId = evntInfo.EvntRegId
		crdValid = db.Find(&votEvntOptos, &votEvntOpto)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Find(&votEvntOpto)", bcnmafiamngcommon.ME001100027, bcnmafiamngcommon.ME001100027Caus, bcnmafiamngcommon.ME001100027Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		// 등록시퀀스 최대갑 구하기
		crdValid = db.Select(`max(reg_seq)`).Model(&votEvntOpto).Find(&maxOptoRegSeq)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Find(&votEvntOpto)", bcnmafiamngcommon.ME001100027, bcnmafiamngcommon.ME001100027Caus, bcnmafiamngcommon.ME001100027Msg, errors.New("등록시퀀스 최대갑 구하기 오류"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		// 기존의 선택항목을 모두 삭제할 선택항목에 추가
		votEvntOptosDel = votEvntOptos
		// 업데이트할 항목을 찾기 위해 복제
		votEvntOptosUpdOrg = votEvntOptos
		// 업데이트할 항목을 위해 비우기
		votEvntOptos = make([]dbmlmafiaevt.VotEvntOpto, 0)

		// 선택지 정보 업데이트
		var addYN bool // 업데이트 항목에 추가 하였는지의 여부
		for _, v := range pRequest.Opto.ItemList {
			addYN = false
			// 해당 항목 정보 업데이트
			if len(v.ItemNo) > 0 {
				for i := 0; i < len(votEvntOptosUpdOrg); i++ {
					// 동일 항목이 있다면 업데이트 이므로 업데이트할 votEvntOptos에 추가
					if strings.Compare(votEvntOptosUpdOrg[i].OptoNo, v.ItemNo) == 0 {
						votEvntOpto.InitVotEvntOpto()
						// 항목 구성
						votEvntOpto.EvntRegId = votEvntOptosUpdOrg[i].EvntRegId
						votEvntOpto.RegSeq = votEvntOptosUpdOrg[i].RegSeq
						votEvntOpto.OptoNo = v.ItemNo
						votEvntOpto.ItemNm = v.ItemNm
						votEvntOpto.RcgnValue = v.RcgnValue
						votEvntOpto.SrtSeq = v.SrtSeq
						votEvntOpto.Regdt = votEvntOptosUpdOrg[i].Regdt
						votEvntOpto.Regr = votEvntOptosUpdOrg[i].Regr
						votEvntOpto.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
						votEvntOpto.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

						votEvntOptos = append(votEvntOptos, votEvntOpto)

						addYN = true

						// 업데이트할 항목들은 삭제할 선택항목(slice)에서 제외
						copy(votEvntOptosDel[i:], votEvntOptosDel[i+1:])
						votEvntOptosDel[len(votEvntOptosDel)-1] = dbmlmafiaevt.VotEvntOpto{}
						votEvntOptosDel = votEvntOptosDel[:len(votEvntOptosDel)-1]

						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "EvntVotInfoSave --> votEvntOptos 업데이트할 항목", votEvntOpto.ItemNm)
						continue
					}
				}
			}
			// 없으면 항목 추가
			if !addYN {
				votEvntOpto.EvntRegId = votEvnt.EvntRegId
				// 등록 시퀀스는 최대값에서 계속 증가시킴
				maxOptoRegSeq = maxOptoRegSeq + 1
				votEvntOpto.RegSeq = maxOptoRegSeq
				votEvntOpto.OptoNo = utility.MakeBizNumber(bcnmngevt.PrefixNoVotOpto, bcnmngevt.SuffixNoVotOpto)
				votEvntOpto.ItemNm = v.ItemNm
				votEvntOpto.RcgnValue = v.RcgnValue
				votEvntOpto.SrtSeq = v.SrtSeq
				votEvntOpto.Regdt = srvrTime
				votEvntOpto.Regr = pAdmnInfo.AdmnRegId

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "EvntVotInfoSave --> votEvntOpto 업데이트시 추가할 항목", votEvntOpto.ItemNm)

				votEvntOptos = append(votEvntOptos, votEvntOpto)
			}
		}
	} else {
		// 투표 정보가 없다면 신규 저장
		// 해당 이벤트에 투표정보가 없으므로 신규 저장되어야 하지만 요청정보에 투표번호가 존재하기 때문에 오류. 이벤트에는 하나의 투표만 등록 가능함.
		if len(pRequest.VotEvntNo) > 0 {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> len(pRequest.VotEvntNo)", bcnmafiamngcommon.ME001100037, bcnmafiamngcommon.ME001100037Caus, bcnmafiamngcommon.ME001100037Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}

		votEvnt.EvntRegId = evntInfo.EvntRegId
		votEvnt.VotEvntNo = utility.MakeBizNumber(bcnmngevt.PrefixNoVotEvnt, bcnmngevt.SuffixNoVotEvnt)
		votEvnt.Regdt = srvrTime
		votEvnt.Regr = pAdmnInfo.AdmnRegId

		// 선택지 정보 신규 생성
		for _, v := range pRequest.Opto.ItemList {
			votEvntOpto.EvntRegId = evntInfo.EvntRegId
			votEvntOpto.OptoNo = utility.MakeBizNumber(bcnmngevt.PrefixNoVotOpto, bcnmngevt.SuffixNoVotOpto)
			votEvntOpto.ItemNm = v.ItemNm
			votEvntOpto.RcgnValue = v.RcgnValue
			votEvntOpto.SrtSeq = v.SrtSeq
			// 신규 등록이므로 동일한 값을 넣음
			votEvntOpto.RegSeq = v.SrtSeq
			votEvntOpto.Regdt = srvrTime
			votEvntOpto.Regr = pAdmnInfo.AdmnRegId

			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "EvntVotInfoSave --> votEvntOptos 신규 항목", votEvntOpto.ItemNm)

			votEvntOptos = append(votEvntOptos, votEvntOpto)
		}
	}
	// 이벤트 투표의 업데이트 또는 신규시의 공통정보
	votEvnt.VotEvntTypCd = pRequest.VotEvntTypCd
	votEvnt.VotEvntOptoTypCd = pRequest.VotOptoTypCd
	votEvnt.VotEvntItemCnt = int64(len(pRequest.Opto.ItemList))

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 이벤트 투표정보 upsert
	crdValid = tx.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&votEvnt)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Create(&votEvnt)", bcnmafiamngcommon.ME001100028, bcnmafiamngcommon.ME001100028Caus, bcnmafiamngcommon.ME001100028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Create(&votEvnt)", bcnmafiamngcommon.ME001100029, bcnmafiamngcommon.ME001100029Caus, bcnmafiamngcommon.ME001100029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	utility.SprintfLog(bcncommon.SystemLogDebug, "EvntVotInfoSave --> votEvntOptos", votEvntOptos)

	// 이벤트 투표 항목 정보 upsert
	crdValid = tx.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&votEvntOptos)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Create(&votEvntOptos)", bcnmafiamngcommon.ME001100030, bcnmafiamngcommon.ME001100030Caus, bcnmafiamngcommon.ME001100030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	//if crdValid.RowsAffected != int64(len(pRequest.Opto.ItemList)) {
	//	enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Create(&votEvntOptos)", bcnmafiamngcommon.ME001100031, bcnmafiamngcommon.ME001100031Caus, bcnmafiamngcommon.ME001100031Msg,
	//		errors.New("요청한 항목수 : "+strconv.Itoa(len(pRequest.Opto.ItemList))+
	//			", 추가할 항목수 : "+strconv.FormatInt(int64(len(votEvntOptos)), 10)+
	//			", 추가된 항목수 : "+strconv.FormatInt(crdValid.RowsAffected, 10)+
	//			" - 정렬 순번(sort_seqen)이 중복이 있거나, 누락되면(누락되어도 파라미터 필수 확인에서 integer는 걸러지지 않고 0으로 간주되는 오류가 있음) 저장 항목수가 올바르지 않을 수 있어 오류로 나올 수 있음"))
	//	return reply, false, enc.Code(), enc.Msg()
	//}
	crdValid = nil

	// 업데이트시의 제외된 항목 삭제
	if len(votEvntOptosDel) > 0 {
		crdValid = tx.Delete(&votEvntOptosDel)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Delete(&votEvntOptosDel)", bcnmafiamngcommon.ME001100030, bcnmafiamngcommon.ME001100030Caus, bcnmafiamngcommon.ME001100030Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected != int64(len(votEvntOptosDel)) {
			enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoSave --> Delete(&votEvntOptosDel)", bcnmafiamngcommon.ME001100031, bcnmafiamngcommon.ME001100031Caus, bcnmafiamngcommon.ME001100031Msg, errors.New("삭제할 항목수 : "+strconv.Itoa(len(votEvntOptosDel))+", 삭제된 항목수 : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	return reply, true, "", ""
}

// EvntVotInfoDel : W-MNG-EVT-05-003	이벤트 투표 정보 삭제
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntVotInfoDelReq
// @Return reply bmlmngevt.EvntVotInfoDelReply, result bool, resultCode string, resultMsg string
func EvntVotInfoDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmngevt.EvntVotInfoDelReq) (bmlmngevt.EvntVotInfoDelReply, bool, string, string) {
	var (
		reply bmlmngevt.EvntVotInfoDelReply

		evntInfo     dbmlmafiaevt.EvntInfo
		votEvntOptos []dbmlmafiaevt.VotEvntOpto
		votEvntOpto  dbmlmafiaevt.VotEvntOpto
		votEvnt      dbmlmafiaevt.VotEvnt

		crdValid, tx *gorm.DB
		err, txErr   error
		enc          *utility.ErrNCode
	)

	// 이벤트 조회
	evntInfo.EvntNo = pRequest.EvntNo
	crdValid = db.Find(&evntInfo, &evntInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoDel --> Find(&evntInfo)", bcnmafiamngcommon.ME001100013, bcnmafiamngcommon.ME001100013Caus, bcnmafiamngcommon.ME001100013Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoDel --> Find(&evntInfo)", bcnmafiamngcommon.ME001100014, bcnmafiamngcommon.ME001100014Caus, bcnmafiamngcommon.ME001100014Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 투표 정보 조회
	votEvnt.EvntRegId = evntInfo.EvntRegId
	crdValid = db.Find(&votEvnt, &votEvnt)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoDel --> Find(&votEvnt)", bcnmafiamngcommon.ME001100025, bcnmafiamngcommon.ME001100025Caus, bcnmafiamngcommon.ME001100025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoDel --> Find(&votEvnt)", bcnmafiamngcommon.ME001100032, bcnmafiamngcommon.ME001100032Caus, bcnmafiamngcommon.ME001100032Msg, nil)
	}
	crdValid = nil

	// 선택지 목록 조회
	votEvntOpto.EvntRegId = evntInfo.EvntRegId
	crdValid = db.Find(&votEvntOptos, &votEvntOpto)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoDel --> Find(&votEvntOpto)", bcnmafiamngcommon.ME001100027, bcnmafiamngcommon.ME001100027Caus, bcnmafiamngcommon.ME001100027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoDel --> Find(&votEvnt)", bcnmafiamngcommon.ME001100033, bcnmafiamngcommon.ME001100033Caus, bcnmafiamngcommon.ME001100033Msg, nil)
	}
	crdValid = nil

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 이벤트 투표 항목 정보 삭제
	votEvntOpto.EvntRegId = evntInfo.EvntRegId
	crdValid = tx.Delete(&votEvntOptos, &votEvntOpto)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoDel --> Delete(&votEvntOptos)", bcnmafiamngcommon.ME001100042, bcnmafiamngcommon.ME001100042Caus, bcnmafiamngcommon.ME001100042Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoDel --> Delete(&votEvntOptos)", bcnmafiamngcommon.ME001100043, bcnmafiamngcommon.ME001100043Caus, bcnmafiamngcommon.ME001100043Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 이벤트 투표정보 삭제
	crdValid = tx.Delete(&votEvnt)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoDel --> Delete(&votEvnt)", bcnmafiamngcommon.ME001100044, bcnmafiamngcommon.ME001100044Caus, bcnmafiamngcommon.ME001100044Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "EvntVotInfoDel --> Delete(&votEvnt)", bcnmafiamngcommon.ME001100045, bcnmafiamngcommon.ME001100045Caus, bcnmafiamngcommon.ME001100045Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}
