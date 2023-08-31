package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiaevt "bcapi/com/bizmodels/mafia/evt"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiaevt "bcapi/database/dbmodels/mafia/evt"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/utility"
	"database/sql"
	"math"
	"strings"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func init() {
}

//SELECT
//ei.evnt_reg_id,
//ei.evnt_no,
//ei.evnt_title,
//ei.evnt_destn,
//ei.evnt_cd,
//ei.evnt_typ_cd,
//ei.evnt_st_cd,
//ei.evnt_strdt,
//ei.evnt_enddt,
//ei.evnt_prn_typ_cd,
//ei.evnt_page_url,
//ei.evnt_ctt,
//ei.regdt,
//ei.regr,
//ei.moddt,
//ei.modifr,
//ae.airdp_no,
//ae.blkchn_dv_cd,
//ae.coin_tkn_cd,
//ae.airdp_qnt,
//es.lnk_scrn_cd,
//tcmne.cart_reg_id,
//tcmne.cart_no,
//tve.vot_evnt_no,
//tve.vot_evnt_typ_cd,
//tve.vot_evnt_opto_typ_cd,
//tve.vot_evnt_item_cnt,
//tve.opto_no,
//tve.item_nm,
//tve.rcgn_value,
//tve.srt_seq
//FROM evnt_info ei
//LEFT OUTER JOIN airdp_evnt ae ON ei.evnt_reg_id = ae.evnt_reg_id AND ei.evnt_st_cd = ''
//LEFT OUTER JOIN evnt_scrn es ON ei.evnt_reg_id = es.evnt_reg_id
//LEFT OUTER JOIN (
//SELECT cmne.evnt_reg_id,
//cmne.cart_reg_id,
//ct.cart_no
//FROM cart_mmb_ntry_evnt cmne
//INNER JOIN cart ct ON cmne.cart_reg_id = cmne.cart_reg_id AND ct.cart_st_cd = ''
//) tcmne ON ei.evnt_reg_id = tcmne.evnt_reg_id
//LEFT OUTER JOIN (
//SELECT
//ve.evnt_reg_id,
//ve.vot_evnt_no,
//ve.vot_evnt_typ_cd,
//ve.vot_evnt_opto_typ_cd,
//ve.vot_evnt_item_cnt,
//veo.opto_no,
//veo.item_nm,
//veo.rcgn_value,
//veo.srt_seq
//FROM vot_evnt ve
//INNER JOIN vot_evnt_opto veo ON ve.evnt_reg_id = veo.evnt_reg_id
//) tve ON ei.evnt_reg_id = tve.evnt_reg_id

// EvntInq : 이벤트 조회
// @Summary :
// @Description :
func EvntInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pEvntInqReqInfo *bmlmafiaevt.EvntInqReqInfo) (bmlmafiaevt.EvntInqReplyInfo, bool, string, string) {
	var (
		evntInqReplyInfo    bmlmafiaevt.EvntInqReplyInfo      // 이벤트 조회 회신 정보
		evntInfo            dbmlmafiaevt.EvntInfo             // 이벤트 정보
		airdpEvntList       []bmlmafiaevt.AirdpEvntInfo       // 임시 에어드랍 이벤트 목록
		cartMmbNtryEvntList []bmlmafiaevt.CartMmbNtryEvntInfo // 임시 카르텔 회원 가입 이벤트 목록
		votEvntInfoTmp      bmlmafiaevt.VotEvntInfoTmp        // 임시 투표 이벤트 정보
		votEvntInfo         bmlmafiaevt.VotEvntInfo           // 투표 이벤트 정보
		votEvntOptoList     []bmlmafiaevt.VotEvntOptoInfo     // 임시 투표 선택지 목록
	)

	// 이벤트 조회
	d1 := db.Select(`
	ei.evnt_reg_id,
	ei.evnt_no,
	ei.evnt_title,
	ei.evnt_destn,
	ei.evnt_cd,
	ei.evnt_typ_cd,
	ei.evnt_st_cd,
	ei.evnt_strdt,
	ei.evnt_enddt,
	ei.evnt_prn_typ_cd,
	ei.evnt_page_url,
	ei.evnt_ctt
	`)
	d1 = d1.Table(`evnt_info ei`)
	d1 = d1.Where(`ei.evnt_st_cd = 'EV00300002'`)
	d1 = d1.Where(`now() BETWEEN ei.evnt_strdt AND ei.evnt_enddt`)
	d1 = d1.Where(`ei.evnt_cd = ?`, pEvntInqReqInfo.EvntCd)
	err := d1.Scan(&evntInfo).Error
	if err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->evntInfo", err.Error())
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 에어드랍 회신 정보
	dAirdpEvntList := db.Select("ae.airdp_no, ae.blkchn_dv_cd, ae.coin_tkn_cd, cc1.com_cd_nm as coin_tkn_nm, ae.airdp_qnt")
	dAirdpEvntList = dAirdpEvntList.Table("airdp_evnt ae")
	dAirdpEvntList = dAirdpEvntList.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc1 ON cc1.com_cd = ae.coin_tkn_cd")
	dAirdpEvntList = dAirdpEvntList.Where("evnt_reg_id = ?", evntInfo.EvntRegId)
	dAirdpEvntList = dAirdpEvntList.Order("evnt_reg_id, reg_seq")
	if err := dAirdpEvntList.Scan(&airdpEvntList).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->airdpEvntListTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->airdpEvntListTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 카르텔 자동 가입 회신 정보
	dCartMmbNtryEvntList := db.Select("ct.cart_no, ct.cart_nm")
	dCartMmbNtryEvntList = dCartMmbNtryEvntList.Table("cart_mmb_ntry_evnt cmne")
	dCartMmbNtryEvntList = dCartMmbNtryEvntList.Joins("INNER JOIN cart ct ON cmne.cart_reg_id = ct.cart_reg_id AND ct.cart_st_cd = 'CA00100002'")
	dCartMmbNtryEvntList = dCartMmbNtryEvntList.Where("cmne.evnt_reg_id = ?", evntInfo.EvntRegId)
	if err := dCartMmbNtryEvntList.Scan(&cartMmbNtryEvntList).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->cartMmbNtryEvntListTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->cartMmbNtryEvntListTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 투표 정보
	dVotEvntInfo := db.Select("ve.vot_evnt_no, ve.vot_evnt_typ_cd, ve.vot_evnt_opto_typ_cd, ve.vot_evnt_item_cnt")
	dVotEvntInfo = dVotEvntInfo.Table("vot_evnt ve")
	dVotEvntInfo = dVotEvntInfo.Where("ve.evnt_reg_id = ?", evntInfo.EvntRegId)
	if err := dVotEvntInfo.Find(&votEvntInfoTmp).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntInfoTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntInfoTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 투표 선택지 정보
	dVotEvntOptoList := db.Select("veo.opto_no, veo.item_nm, veo.rcgn_value")
	dVotEvntOptoList = dVotEvntOptoList.Table("vot_evnt_opto veo")
	dVotEvntOptoList = dVotEvntOptoList.Where("veo.evnt_reg_id = ?", evntInfo.EvntRegId)
	dVotEvntOptoList = dVotEvntOptoList.Order("reg_seq")
	if err := dVotEvntOptoList.Scan(&votEvntOptoList).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntOptoListTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntOptoListTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if len(airdpEvntList) == 0 {
		var airdpEvntListNull bmlmafiaevt.AirdpEvntInfo
		airdpEvntList = append(airdpEvntList, airdpEvntListNull)
	}

	if len(cartMmbNtryEvntList) == 0 {
		var cartMmbNtryEvntInfoEmpty bmlmafiaevt.CartMmbNtryEvntInfo
		cartMmbNtryEvntList = append(cartMmbNtryEvntList, cartMmbNtryEvntInfoEmpty)
	}

	if len(votEvntOptoList) == 0 {
		var votEvntOptoInfoEmpty bmlmafiaevt.VotEvntOptoInfo
		votEvntOptoList = append(votEvntOptoList, votEvntOptoInfoEmpty)
	}

	votEvntInfo.VotEvntNo = votEvntInfoTmp.VotEvntNo
	votEvntInfo.VotEvntTypCd = votEvntInfoTmp.VotEvntTypCd
	votEvntInfo.VotEvntOptoTypCd = votEvntInfoTmp.VotEvntOptoTypCd
	votEvntInfo.VotEvntItemCnt = votEvntInfoTmp.VotEvntItemCnt
	votEvntInfo.VotEvntOptoList = votEvntOptoList

	// 이벤트 회신 정보
	evntInfoTmp := bmlmafiaevt.EvntInfo{
		EvntPrnTypCd:        evntInfo.EvntPrnTypCd, //이벤트출력유형코드
		EvntPageUrl:         evntInfo.EvntPageUrl,  //이벤트페이지URL
		EvntCtt:             evntInfo.EvntCtt,      //이벤트내용
		AirdpEvntList:       airdpEvntList,         //에어드롭이벤트목록
		CartMmbNtryEvntList: cartMmbNtryEvntList,   //카르텔회원가입이벤트목록
		VotEvntInfo:         votEvntInfo,           //투표이벤트정보
	}
	evntInqReplyInfo.EvntInfo = evntInfoTmp

	return evntInqReplyInfo, true, "", ""
}

// EvntProc : 이벤트 처리
// @Summary :
// @Description :
func EvntProc(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pEvntProcReqInfo bmlmafiaevt.EvntProcReqInfo) (bool, string, string) {
	var (
		evntList []dbmlmafiaevt.EvntInfo
		isProcFg bool = false
	)

	// 이벤트 조회
	dEvntInfo := db.Select(`
	ei.evnt_reg_id,
	ei.evnt_no,
	ei.evnt_title,
	ei.evnt_destn,
	ei.evnt_cd,
	ei.evnt_typ_cd,
	ei.evnt_st_cd,
	ei.evnt_strdt,
	ei.evnt_enddt,
	ei.evnt_prn_typ_cd,
	ei.evnt_page_url,
	ei.evnt_ctt
	`)
	dEvntInfo = dEvntInfo.Table(`evnt_info ei`)
	dEvntInfo = dEvntInfo.Where(`ei.evnt_st_cd = 'EV00300002'`)
	dEvntInfo = dEvntInfo.Where(`now() BETWEEN ei.evnt_strdt AND ei.evnt_enddt`)
	dEvntInfo = dEvntInfo.Where(`ei.evnt_cd = ?`, pEvntProcReqInfo.EvntCd)
	err := dEvntInfo.Scan(&evntList).Error
	if err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->evntInfo", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->evntInfo:pEvntProcReqInfo.EvntCd", pEvntProcReqInfo.EvntCd)
		return false, bcnmafiacommon.E001500001, bcnmafiacommon.E001500001Msg
	}

	for _, evntInfo := range evntList {

		// 이벤트 참여 여부 체크
		var mmbCEvntPtcnCnt int64 = 0
		//dMmbEvntPtcnInfo := db.Table("mmb_evnt_ptcn_info")
		//dMmbEvntPtcnInfo = dMmbEvntPtcnInfo.Where("mmb_reg_id = ?", pEvntProcReqInfo.MmbRegId)
		//dMmbEvntPtcnInfo = dMmbEvntPtcnInfo.Where("evnt_reg_id = ?", evntInfo.EvntRegId)
		//if err := dMmbEvntPtcnInfo.Find(&mmbEvntPtcnInfo).Error; err != nil {
		//	utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->mmbEvntPtcnInfo", err.Error())
		//	utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->mmbEvntPtcnInfo:pEvntProcReqInfo.MmbRegId", pEvntProcReqInfo.MmbRegId)
		//	utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->mmbEvntPtcnInfo:evntInfo.EvntRegId", evntInfo.EvntRegId)
		//	return false, bcnmafiacommon.E001500001, bcnmafiacommon.E001500001Msg
		//}

		db.Table("mmb_evnt_ptcn_info").Where("mmb_reg_id = ?", pEvntProcReqInfo.MmbRegId).Where("evnt_reg_id", evntInfo.EvntRegId).Count(&mmbCEvntPtcnCnt)

		if mmbCEvntPtcnCnt <= 0 {

			// 회원 정보 조회
			var mmbInfo bmlmafiamem.MmbInfo
			dMmbInfo := db.Table("mmb_info")
			dMmbInfo = dMmbInfo.Where("mmb_st_cd = 'MB00500005'")
			dMmbInfo = dMmbInfo.Where("mmb_reg_id = ?", pEvntProcReqInfo.MmbRegId)
			if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
				utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->mmbInfo", err.Error())
				utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->mmbInfo:pEvntProcReqInfo.MmbRegId", pEvntProcReqInfo.MmbRegId)
				return false, bcnmafiacommon.E001500003, bcnmafiacommon.E001500003Msg
			}

			if len(mmbInfo.MmbRegId) <= 0 {
				utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->mmbInfo not found", mmbInfo.MmbRegId)
				return false, bcnmafiacommon.E001500003, bcnmafiacommon.E001500003Msg
			}

			//EV00200001		0	카르텔 회원 자동 가입
			//EV00200002		0	투표 + 카르텔 회원 자동 가입
			//EV00200003		0	에어드롭
			if strings.Compare(evntInfo.EvntTypCd, "EV00200001") == 0 || strings.Compare(evntInfo.EvntTypCd, "EV00200002") == 0 {

				var cartMmbNtryEvntList []dbmlmafiaevt.CartMmbNtryEvnt
				var cartRegIdList []string
				dCartMmbNtryEvntInfo := db.Table("cart_mmb_ntry_evnt")
				dCartMmbNtryEvntInfo = dCartMmbNtryEvntInfo.Where("evnt_reg_id = ?", evntInfo.EvntRegId)
				if err := dCartMmbNtryEvntInfo.Scan(&cartMmbNtryEvntList).Error; err != nil {
					utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->cartMmbNtryEvntList", err.Error())
					utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->cartMmbNtryEvntList:evntInfo.EvntRegId", evntInfo.EvntRegId)
					return false, bcnmafiacommon.E001500004, bcnmafiacommon.E001500004Msg
				}

				srvrTime, _ := utility.GetSrvrTime(db)
				var (
					mmbNtryCarts    []dbmlmafiacart.MmbNtryCartInfo
					mmbCartBrdBkmks []dbmlmafiacart.MmbCartBrdBkmk
					mmbCartBrdBkmk  dbmlmafiacart.MmbCartBrdBkmk
					cartBrds        []dbmlmafiacart.CartBrd
					cartBrd         dbmlmafiacart.CartBrd
					cartMmbGrd      dbmlmafiacart.CartMmbGrd

					mmbNtryCartsValid, cartUpdateValid *gorm.DB
				)
				for _, cartMmbNtryEvntInfo := range cartMmbNtryEvntList {
					var mmbCartCnt int64 = 0 // 카르텔 가입 여부 체크용

					// 카르텔 등록 여부 체크
					db.Table("mmb_ntry_cart_info").Where("mmb_reg_id = ?", mmbInfo.MmbRegId).Where("cart_reg_id = ?", cartMmbNtryEvntInfo.CartRegId).Count(&mmbCartCnt)

					if mmbCartCnt == 0 {
						// 카르텔 가입 회원의 '기본' 등급을 조회
						cartMmbGrd.CartRegId = cartMmbNtryEvntInfo.CartRegId
						cartMmbGrd.UseYn = bcnmafiacart.FlagY
						cartMmbGrd.BaseAuthYn = bcnmafiacart.FlagY
						cartMmbGrd.CartMmbDvCd = bcnmafiacart.CartMmbDvCommon
						cartUpdateValid = db.Find(&cartMmbGrd, &cartMmbGrd)
						err = cartUpdateValid.Error
						if err != nil {
							utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->Find(&cartMmbGrd, &cartMmbGrd)", err.Error())
							utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->Find(&cartMmbGrd, &cartMmbGrd):cartMmbGrd", cartMmbGrd)
							return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
						}
						if cartUpdateValid.RowsAffected < 1 {
							utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->Find(&cartMmbGrd, &cartMmbGrd)", cartUpdateValid.RowsAffected)
							utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->Find(&cartMmbGrd, &cartMmbGrd):cartMmbGrd", cartMmbGrd)
							return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
						}
						cartUpdateValid = nil

						var mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
						mmbNtryCartInfo.MmbRegId = mmbInfo.MmbRegId               // 회원 등록 ID
						mmbNtryCartInfo.CartRegId = cartMmbNtryEvntInfo.CartRegId // 카르텔 등록 ID
						mmbNtryCartInfo.CartNtryStCd = "CA00300004"               // 카르텔 가입 상태 코드 - 참여중
						mmbNtryCartInfo.NtryAprdt = &sql.NullTime{Time: srvrTime, Valid: true}
						mmbNtryCartInfo.NtryReqdt = srvrTime                         // 가입 요청일
						mmbNtryCartInfo.CartAcqsScor = 0                             // 카르텔 취득점수
						mmbNtryCartInfo.NotiNotcYn = bcnmafiacart.FlagY              // 공지글 알림 여부
						mmbNtryCartInfo.ComentNotcYn = bcnmafiacart.FlagY            // 댓글 알림 여부
						mmbNtryCartInfo.CartMmbGrdRegId = cartMmbGrd.CartMmbGrdRegId // 카르텔 회원 등급 코드 - 회원테이블의 회원등급으로 일치시킴. 가입 이후 카르텔관리자가 조정
						mmbNtryCarts = append(mmbNtryCarts, mmbNtryCartInfo)
						cartRegIdList = append(cartRegIdList, cartMmbNtryEvntInfo.CartRegId)

						// 카르텔 자동등록 게시판 조회
						cartBrd.CartRegId = cartMmbNtryEvntInfo.CartRegId
						// 게시판 사용중
						cartBrd.BrdStCd = bcnmafiacart.CartBrdUsing
						// 자동등록 게시판 여부
						cartBrd.AutoRegYn = bcnmafiacart.FlagY
						if err = db.Find(&cartBrds, &cartBrd).Error; err != nil {
							utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->Find(&cartBrd, &cartBrd)", err.Error())
							utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->Find(&cartBrd, &cartBrd):cartBrd", cartBrd)
							return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
						}
						if len(cartBrds) > 0 {
							for _, v := range cartBrds {
								mmbCartBrdBkmk.InitMmbCartBrdBkmk()
								mmbCartBrdBkmk.CartBrdRegId = v.CartBrdRegId
								mmbCartBrdBkmk.MmbRegId = mmbInfo.MmbRegId
								mmbCartBrdBkmk.BrdBkmkStCd = "CA03500002"
								mmbCartBrdBkmk.Regdt = srvrTime
								mmbCartBrdBkmk.Regr = mmbInfo.MmbRegId
								// 카르텔 게시판 즐겨찾기 자동등록 목록
								mmbCartBrdBkmks = append(mmbCartBrdBkmks, mmbCartBrdBkmk)
							}
						}
						cartMmbGrd = cartMmbGrd.InitCartMmbGrd()
						cartBrd.InitCartBrd()
					}
				}

				if len(mmbNtryCarts) > 0 {

					// 트랜잭션 Start
					tx := db.Begin()
					defer func() {
						if r := recover(); r != nil {
							tx.Rollback()
						}
					}()

					// 카르텔 자동가입으로 인한 가입정보 등록
					mmbNtryCartsValid = tx.Create(&mmbNtryCarts)
					if err := mmbNtryCartsValid.Error; err != nil {
						tx.Rollback()
						utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->tx.Create(&mmbNtryCarts)", err.Error())
						utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->tx.Create(&mmbNtryCarts):mmbNtryCarts", mmbNtryCarts)
						return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
					}
					if mmbNtryCartsValid.RowsAffected < int64(len(mmbNtryCarts)) {
						tx.Rollback()
						utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->mmbNtryCartsValid.RowsAffected", err.Error())
						utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->mmbNtryCartsValid.RowsAffected:mmbNtryCarts", mmbNtryCarts)
						return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
					}
					mmbNtryCartsValid = nil

					// 자동가입에 따라 카르텔에 회원수를 증가시킴
					cartUpdateValid = tx.Table("cart").Where("cart_reg_id IN ?", cartRegIdList).
						Updates(map[string]interface{}{
							"cur_mmb_cnt": gorm.Expr("cur_mmb_cnt + ?", 1),
							"moddt":       srvrTime,
							"modifr":      "",
						})
					cartUpdateValidErr := cartUpdateValid.Error
					if cartUpdateValidErr != nil {
						tx.Rollback()
						utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->Updates cart cur_mmb_cnt", cartUpdateValidErr.Error())
						utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->Updates cart cur_mmb_cnt:cartRegIdList", cartRegIdList)
						return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
					}
					if cartUpdateValid.RowsAffected < int64(len(cartRegIdList)) {
						tx.Rollback()
						utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->cartUpdateValid.RowsAffected", err.Error())
						utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->cartUpdateValid.RowsAffected:cartRegIdList", cartRegIdList)
						return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
					}
					cartUpdateValid = nil

					// 카르텔 게시판 즐겨찾기 등록
					if len(mmbCartBrdBkmks) > 0 {
						cartUpdateValid = tx.Create(&mmbCartBrdBkmks)
						if err = cartUpdateValid.Error; err != nil {
							tx.Rollback()
							utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->Create(&mmbCartBrdBkmks)", err.Error())
							utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->Create(&mmbCartBrdBkmks):mmbCartBrdBkmks", mmbCartBrdBkmks)
							return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
						}
						if cartUpdateValid.RowsAffected < int64(len(mmbCartBrdBkmks)) {
							tx.Rollback()
							utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->cartUpdateValid.RowsAffected", cartUpdateValid.RowsAffected)
							utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->cartUpdateValid.RowsAffected:mmbCartBrdBkmks", mmbCartBrdBkmks)
							return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
						}
					}
					cartUpdateValid = nil

					// 트랜잭션 COMMIT or 오류시 Rollback
					txErr := tx.Commit().Error
					if txErr != nil {
						tx.Rollback()
						utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->tx.Commit()", txErr.Error())
						return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
					}
				}
				isProcFg = true
			} else if strings.Compare(evntInfo.EvntTypCd, "EV00200003") == 0 {

				// 에어드롭 정보 조회
				var airdpEvnt dbmlmafiaevt.AirdpEvnt
				dAirdpEvntInfo := db.Table("airdp_evnt")
				dAirdpEvntInfo = dAirdpEvntInfo.Where("evnt_reg_id = ?", evntInfo.EvntRegId)
				if err := dAirdpEvntInfo.Find(&airdpEvnt).Error; err != nil {
					utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->dAirdpEvntInfo", err.Error())
					utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->dAirdpEvntInfo:evntInfo.EvntRegId", evntInfo.EvntRegId)
					return false, bcnmafiacommon.E001500006, bcnmafiacommon.E001500006Msg
				}

				// 회원 지갑 정보 조회
				var mmbWlt dbmlmafiawlt.MmbWlt // 회원지갑 정보
				dMmbWlt := db.Select("mmb_reg_id, wlt_reg_seq, blkchn_dv_cd, coin_tkn_cd, wlt_nm, wlt_st_cd, prvkey_file_path, wlt_addr, wlt_psw, hold_coin_qnt, biz_wlt_reg_id, extn_wdrw_tcnt, extn_wdrw_proc_st_cd, extn_wdrw_proc_st_chgday")
				dMmbWlt = dMmbWlt.Table("mmb_wlt")
				dMmbWlt = dMmbWlt.Where("blkchn_dv_cd = ?", airdpEvnt.BlkchnDvCd)
				dMmbWlt = dMmbWlt.Where("coin_tkn_cd = ?", airdpEvnt.CoinTknCd)
				dMmbWlt = dMmbWlt.Where("wlt_st_cd = 'WL00100001'")
				dMmbWlt = dMmbWlt.Where("mmb_reg_id = ?", mmbInfo.MmbRegId)
				if err := dMmbWlt.First(&mmbWlt).Error; err != nil {
					utility.PrintLog("", bcncommon.SystemLogError, "UninCrdMmbTrms-->nftCrd", err.Error())
					return false, bcnmafiacommon.E001500007, bcnmafiacommon.E001500007Msg
				}

				// 회원에게 에어드롭 지급
				srvrTime, _ := utility.GetSrvrTime(db)

				rcvCoinQnt, err := decimal.NewFromString(airdpEvnt.AirdpQnt)
				if err != nil {
					utility.PrintLog("", bcncommon.SystemLogError, "NewFromString-->nftCrd", err.Error())
					return false, bcnmafiacommon.E001500006, bcnmafiacommon.E001500006Msg
				}

				// 트랜잭션 Start
				tx := db.Begin()
				defer func() {
					if r := recover(); r != nil {
						tx.Rollback()
					}
				}()

				// 지갑 거래 정보 생성
				wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
					TrscRegId:     utility.MakeBizID("T", 5),
					BlkchnDvCd:    airdpEvnt.BlkchnDvCd,
					CoinTknCd:     airdpEvnt.CoinTknCd,
					WltTrscDvCd:   "WL00700004",
					TrmsDvCd:      bcnmafiacommon.SendTypeToken,
					TrmsStCd:      bcnmafiacommon.TxStatusS,
					WdrwMmbRegId:  "",
					WdrwWltAddr:   "",
					RcvMmbRegId:   mmbInfo.MmbRegId,
					RcvWltAddr:    mmbWlt.WltAddr,
					SmctrtAddr:    "",
					TrmsCoin:      rcvCoinQnt,
					TrmsCoinComm:  decimal.Zero,
					TrsnId:        "",
					MmbRegId:      mmbInfo.MmbRegId,
					WltTrscNo:     utility.MakeBizNumber("W", 19),
					WltRegSeq:     0,
					InoutDvCd:     "CM00600001",
					TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
					Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
					PlfrmTrmsComm: decimal.Zero,
				}

				// 지갑 거래 정보 저장
				wltTrscInfoValid := tx.Create(&wltTrscInfo)
				if err := wltTrscInfoValid.Error; err != nil {
					tx.Rollback()
					utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->wltTrscInfoValid", err.Error())
					utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->wltTrscInfoValid", wltTrscInfoValid)
					return false, bcnmafiacommon.E001500008, bcnmafiacommon.E001500008Msg
				}

				// 회원 지갑 보유 수량 변경
				dbWltInfoUpdateTransfer := db.Exec(`
				update mmb_wlt set hold_coin_qnt = hold_coin_qnt + ?, moddt = now() where mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?
				`, airdpEvnt.AirdpQnt, mmbInfo.MmbRegId, airdpEvnt.BlkchnDvCd, airdpEvnt.CoinTknCd)
				if err := dbWltInfoUpdateTransfer.Error; err != nil {
					tx.Rollback()
					utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->dbWltInfoUpdateTransfer", err.Error())
					return false, bcnmafiacommon.E001500006, bcnmafiacommon.E001500006Msg
				}

				// 트랜잭션 COMMIT or 오류시 Rollback
				txErr := tx.Commit().Error
				if txErr != nil {
					tx.Rollback()
					utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->tx.Commit()", txErr.Error())
					return false, bcnmafiacommon.E001500006, bcnmafiacommon.E001500006Msg
				}

				isProcFg = true
			}

			if isProcFg {
				// 회원 이벤트 참여 정보 생성
				srvrTime, _ := utility.GetSrvrTime(db)
				mmbEvntPtcnInfo := dbmlmafiaevt.MmbEvntPtcnInfo{
					MmbRegId:  mmbInfo.MmbRegId,   //회원등록ID
					EvntRegId: evntInfo.EvntRegId, //이벤트등록ID
					Regdt:     srvrTime,           //등록일
				}

				// 회원 이벤트 참여 정보 저장
				if err := db.Create(&mmbEvntPtcnInfo).Error; err != nil {
					utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->mmbEvntPtcnInfo", err.Error())
					utility.PrintLog("", bcncommon.SystemLogError, "EvntProc-->mmbEvntPtcnInfo", mmbEvntPtcnInfo)
					return false, bcnmafiacommon.E001500009, bcnmafiacommon.E001500009Msg
				}
			}
		}

	}

	return true, "", ""
}

// VotEvntProc : 투표 이벤트 처리
// @Summary :
// @Description :
func VotEvntProc(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pVotEvntProcReqInfo *bmlmafiaevt.VotEvntProcReqInfo) (bool, string, string) {
	var (
		evntInfo dbmlmafiaevt.EvntInfo
	)

	// 이벤트 조회
	d1 := db.Select(`
	ei.evnt_reg_id,
	ei.evnt_no,
	ei.evnt_title,
	ei.evnt_destn,
	ei.evnt_cd,
	ei.evnt_typ_cd,
	ei.evnt_st_cd,
	ei.evnt_strdt,
	ei.evnt_enddt,
	ei.evnt_prn_typ_cd,
	ei.evnt_page_url,
	ei.evnt_ctt
	`)
	d1 = d1.Table(`evnt_info ei`)
	d1 = d1.Where(`ei.evnt_st_cd = 'EV00300002'`)
	d1 = d1.Where(`now() BETWEEN ei.evnt_strdt AND ei.evnt_enddt`)
	d1 = d1.Where(`ei.evnt_cd = ?`, pVotEvntProcReqInfo.EvntCd)
	err := d1.Scan(&evntInfo).Error
	if err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->evntInfo", err.Error())
		return false, bcnmafiacommon.E001500001, bcnmafiacommon.E001500001Msg
	}

	//EV00200001		0	카르텔 회원 자동 가입
	//EV00200002		0	투표 + 카르텔 회원 자동 가입
	switch evntInfo.EvntTypCd {
	case "EV00200002":
		srvrTime, _ := utility.GetSrvrTime(db)

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		var cntVot int64 = 1
		for _, votPtcnInfo := range pVotEvntProcReqInfo.VotPtcnList {

			mmbVotEvntPtcnRsltInfo := dbmlmafiaevt.MmbVotEvntPtcnRslt{
				MmbRegId:    pMmbInfo.MmbRegId,       //회원등록ID
				EvntRegId:   evntInfo.EvntRegId,      //이벤트등록ID
				RegSeq:      cntVot,                  //등록SEQ
				Votday:      srvrTime,                //투표일
				VotChoValue: votPtcnInfo.VotChoValue, //투표선택값
			}

			if err := tx.Create(&mmbVotEvntPtcnRsltInfo).Error; err != nil {
				utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->mmbVotEvntPtcnRsltInfo", mmbVotEvntPtcnRsltInfo)
				utility.PrintLog("", bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E001500010, bcnmafiacommon.E001500010Msg
			}

			cntVot++
		}

		// 회원 이벤트 참여 정보 생성
		srvrTime, _ = utility.GetSrvrTime(db)
		mmbEvntPtcnInfo := dbmlmafiaevt.MmbEvntPtcnInfo{
			MmbRegId:  pMmbInfo.MmbRegId,  //회원등록ID
			EvntRegId: evntInfo.EvntRegId, //이벤트등록ID
			Regdt:     srvrTime,           //등록일
		}

		// 회원 이벤트 참여 정보 저장
		if err := tx.Create(&mmbEvntPtcnInfo).Error; err != nil {
			utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->mmbEvntPtcnInfo", err.Error())
			utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->mmbEvntPtcnInfo", mmbEvntPtcnInfo)
			tx.Rollback()
			return false, bcnmafiacommon.E001500009, bcnmafiacommon.E001500009Msg
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->tx.Commit()", txErr.Error())
			return false, bcnmafiacommon.E001500010, bcnmafiacommon.E001500010Msg
		}

	default:
		utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->evntInfo.EvntTypCd not found")
		return false, bcnmafiacommon.E001500011, bcnmafiacommon.E001500011Msg
	}

	return true, "", ""
}

// ExtnEvntInq : 외부 이벤트 조회 onus용
// @Summary :
// @Description :
func ExtnEvntInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pEvntInqReqInfo *bmlmafiaevt.ExtnEvntInqReqInfo) (bmlmafiaevt.ExtnEvntInqReplyInfo, bool, string, string) {
	var (
		evntInqReplyInfo   bmlmafiaevt.ExtnEvntInqReplyInfo  // 이벤트 조회 회신 정보
		evntInfo           dbmlmafiaevt.EvntInfo             // 이벤트 정보
		votEvntInfoTmp     bmlmafiaevt.VotEvntInfoTmp        // 임시 투표 이벤트 정보
		votEvntInfo        bmlmafiaevt.ExtnVotEvntInfo       // 투표 이벤트 정보
		votEvntOptoList    []dbmlmafiaevt.VotEvntOpto        // DB 투표 선택지 목록
		votEvntOptoRetList []bmlmafiaevt.ExtnVotEvntOptoInfo // 임시 투표 선택지 목록
	)

	// 이벤트 조회
	d1 := db.Select(`
	ei.evnt_reg_id,
	ei.evnt_no,
	ei.evnt_title,
	ei.evnt_destn,
	ei.evnt_cd,
	ei.evnt_typ_cd,
	ei.evnt_st_cd,
	ei.evnt_strdt,
	ei.evnt_enddt,
	ei.evnt_prn_typ_cd,
	ei.evnt_page_url,
	ei.evnt_ctt
	`)
	d1 = d1.Table(`evnt_info ei`)
	d1 = d1.Where(`ei.evnt_st_cd = 'EV00300002'`)
	d1 = d1.Where(`now() BETWEEN ei.evnt_strdt AND ei.evnt_enddt`)
	d1 = d1.Where(`ei.evnt_no = ?`, pEvntInqReqInfo.EvntNo)
	err := d1.Scan(&evntInfo).Error
	if err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->evntInfo", err.Error())
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 투표 정보
	dVotEvntInfo := db.Select("ve.vot_evnt_no, ve.vot_evnt_typ_cd, ve.vot_evnt_opto_typ_cd, ve.vot_evnt_item_cnt")
	dVotEvntInfo = dVotEvntInfo.Table("vot_evnt ve")
	dVotEvntInfo = dVotEvntInfo.Where("ve.evnt_reg_id = ?", evntInfo.EvntRegId)
	if err := dVotEvntInfo.Find(&votEvntInfoTmp).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntInfoTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntInfoTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 투표 선택지 정보
	dVotEvntOptoList := db.Select("evnt_reg_id, reg_seq, opto_no, item_nm, rcgn_value, srt_seq, vot_cnt")
	dVotEvntOptoList = dVotEvntOptoList.Table("vot_evnt_opto")
	dVotEvntOptoList = dVotEvntOptoList.Where("evnt_reg_id = ?", evntInfo.EvntRegId)
	dVotEvntOptoList = dVotEvntOptoList.Order("reg_seq")
	if err := dVotEvntOptoList.Scan(&votEvntOptoList).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntOptoListTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntOptoListTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if len(votEvntOptoList) == 0 {
	}

	// 총 투표 수 계산
	var totVotCnt int64 = 0
	for _, votEvntOptoInfo := range votEvntOptoList {
		totVotCnt = totVotCnt + votEvntOptoInfo.VotCnt
	}

	for _, votEvntOptoInfo := range votEvntOptoList {

		var votRt int64 = 0

		if votEvntOptoInfo.VotCnt > 0 {
			votRtTmp := (float64(votEvntOptoInfo.VotCnt) / float64(totVotCnt)) * 100
			votRt = int64(math.Round(votRtTmp))
		} else {
			votRt = 0
		}

		extnVotEvntOptoInfo := bmlmafiaevt.ExtnVotEvntOptoInfo{
			OptoNo:    votEvntOptoInfo.OptoNo,    //선택지번호
			ItemNm:    votEvntOptoInfo.ItemNm,    //항목명
			RcgnValue: votEvntOptoInfo.RcgnValue, //식별값
			VotRt:     votRt,                     //투표율
		}

		votEvntOptoRetList = append(votEvntOptoRetList, extnVotEvntOptoInfo)
	}

	votEvntInfo.VotEvntNo = votEvntInfoTmp.VotEvntNo
	votEvntInfo.VotEvntTypCd = votEvntInfoTmp.VotEvntTypCd
	votEvntInfo.VotEvntOptoTypCd = votEvntInfoTmp.VotEvntOptoTypCd
	votEvntInfo.VotEvntItemCnt = votEvntInfoTmp.VotEvntItemCnt
	votEvntInfo.VotEvntOptoList = votEvntOptoRetList

	// 이벤트 회신 정보
	evntInfoTmp := bmlmafiaevt.ExtnEvntInfo{
		VotEvntInfo: votEvntInfo, //투표이벤트정보
	}
	evntInqReplyInfo.EvntInfo = evntInfoTmp

	return evntInqReplyInfo, true, "", ""
}

// ExtnVotEvntProc : 외부 투표 이벤트 처리 onus용
// @Summary :
// @Description :
func ExtnVotEvntProc(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pVotEvntProcReqInfo *bmlmafiaevt.ExtnVotEvntProcReqInfo) (bool, string, string) {
	var (
		evntInfo dbmlmafiaevt.EvntInfo
	)

	// 이벤트 조회
	d1 := db.Select(`
	ei.evnt_reg_id,
	ei.evnt_no,
	ei.evnt_title,
	ei.evnt_destn,
	ei.evnt_cd,
	ei.evnt_typ_cd,
	ei.evnt_st_cd,
	ei.evnt_strdt,
	ei.evnt_enddt,
	ei.evnt_prn_typ_cd,
	ei.evnt_page_url,
	ei.evnt_ctt
	`)
	d1 = d1.Table(`evnt_info ei`)
	d1 = d1.Where(`ei.evnt_st_cd = 'EV00300002'`)
	d1 = d1.Where(`now() BETWEEN ei.evnt_strdt AND ei.evnt_enddt`)
	d1 = d1.Where(`ei.evnt_no = ?`, pVotEvntProcReqInfo.EvntNo)
	err := d1.Scan(&evntInfo).Error
	if err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->evntInfo", err.Error())
		return false, bcnmafiacommon.E001500001, bcnmafiacommon.E001500001Msg
	}

	// 참여 여부 체크
	var mmbEvntPtcnInfoCnt int64 = 0
	dMmbEvntPtcnInfoCnt := db.Table("(select mmb_reg_id from mmb_evnt_ptcn_info where mmb_reg_id = ? and evnt_reg_id = ?) mi", pMmbInfo.MmbRegId, evntInfo.EvntRegId)
	dMmbEvntPtcnInfoCnt = dMmbEvntPtcnInfoCnt.Count(&mmbEvntPtcnInfoCnt)

	if mmbEvntPtcnInfoCnt > 0 {
		return false, bcnmafiacommon.E001500002, bcnmafiacommon.E001500002Msg
	} else {
		//EV00200001		0	카르텔 회원 자동 가입
		//EV00200002		0	투표 + 카르텔 회원 자동 가입
		switch evntInfo.EvntTypCd {
		case "EV00200002":
			srvrTime, _ := utility.GetSrvrTime(db)

			// 트랜잭션 Start
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					tx.Rollback()
				}
			}()

			var cntVot int64 = 1
			for _, votPtcnInfo := range pVotEvntProcReqInfo.VotPtcnList {

				mmbVotEvntPtcnRsltInfo := dbmlmafiaevt.MmbVotEvntPtcnRslt{
					MmbRegId:    pMmbInfo.MmbRegId,       //회원등록ID
					EvntRegId:   evntInfo.EvntRegId,      //이벤트등록ID
					RegSeq:      cntVot,                  //등록SEQ
					Votday:      srvrTime,                //투표일
					VotChoValue: votPtcnInfo.VotChoValue, //투표선택값
				}

				if err := tx.Create(&mmbVotEvntPtcnRsltInfo).Error; err != nil {
					utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->mmbVotEvntPtcnRsltInfo", mmbVotEvntPtcnRsltInfo)
					utility.PrintLog("", bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E001500010, bcnmafiacommon.E001500010Msg
				}

				// 투표 수 업데이트
				err := tx.Exec(`
				UPDATE cnft.vot_evnt_opto SET 
				vot_cnt=vot_cnt+1, moddt=now(), modifr=?
				WHERE evnt_reg_id=? AND opto_no=?
				`, pMmbInfo.MmbRegId, evntInfo.EvntRegId, votPtcnInfo.VotOptoNo).Error

				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->INSERT INTO cnft.cart_brd", err)
					return false, bcnmafiacommon.E001500010, bcnmafiacommon.E001500010Msg
				}

				cntVot++
			}

			// 회원 이벤트 참여 정보 생성
			srvrTime, _ = utility.GetSrvrTime(db)
			mmbEvntPtcnInfo := dbmlmafiaevt.MmbEvntPtcnInfo{
				MmbRegId:  pMmbInfo.MmbRegId,  //회원등록ID
				EvntRegId: evntInfo.EvntRegId, //이벤트등록ID
				Regdt:     srvrTime,           //등록일
			}

			// 회원 이벤트 참여 정보 저장
			if err := tx.Create(&mmbEvntPtcnInfo).Error; err != nil {
				utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->mmbEvntPtcnInfo", err.Error())
				utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->mmbEvntPtcnInfo", mmbEvntPtcnInfo)
				tx.Rollback()
				return false, bcnmafiacommon.E001500009, bcnmafiacommon.E001500009Msg
			}

			// 카르텔 등록 여부 체크
			var mmbCartCnt int64 = 0 // 카르텔 가입 여부 체크용
			var cartMmbNtryEvntInfo dbmlmafiaevt.CartMmbNtryEvnt

			dCartMmbNtryEvntInfo := db.Table("cart_mmb_ntry_evnt")
			dCartMmbNtryEvntInfo = dCartMmbNtryEvntInfo.Where("evnt_reg_id = ?", evntInfo.EvntRegId)
			if err := dCartMmbNtryEvntInfo.Scan(&cartMmbNtryEvntInfo).Error; err != nil {
				utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->cartMmbNtryEvntInfo", err.Error())
				utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->cartMmbNtryEvntInfo", cartMmbNtryEvntInfo)
				return false, bcnmafiacommon.E001500001, bcnmafiacommon.E001500001Msg
			}

			var cartRegIdTmp string = cartMmbNtryEvntInfo.CartRegId // 카르텔 등록 ID
			db.Table("mmb_ntry_cart_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", cartRegIdTmp).Count(&mmbCartCnt)
			if mmbCartCnt == 0 {

				var cartMmbGrd dbmlmafiacart.CartMmbGrd

				d2 := db.Select(`
						cart_mmb_grd_reg_id, cart_reg_id, cart_mmb_dv_cd, cart_mmb_grd_no, cart_mmb_grd_nm, use_yn, base_auth_yn, auth_seq, nft_hold_qnt, scor, regdt, regr, moddt, modifr
				`)
				d2 = d2.Table("cart_mmb_grd")
				d2 = d2.Where("cart_reg_id = ?", cartRegIdTmp)
				d2 = d2.Where("use_yn = 'Y'")
				d2 = d2.Where("base_auth_yn = 'Y'")
				d2 = d2.Where("cart_mmb_dv_cd = ?", bcnmafiacart.CartMmbDvCommon)
				err := d2.Find(&cartMmbGrd).Error
				if err != nil {
					utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->cartMmbGrd", err.Error())
					return false, bcnmafiacommon.E001500001, bcnmafiacommon.E001500001Msg
				}

				// 카르텔 자동가입으로 인한 가입정보 등록
				mmbNtryCarts := dbmlmafiacart.MmbNtryCartInfo{
					MmbRegId:        pMmbInfo.MmbRegId,                          //회원등록ID
					CartRegId:       cartRegIdTmp,                               //카르텔 등록 ID
					CartNtryStCd:    "CA00300004",                               //카르텔 가입 상태 코드 - 참여중
					NtryAprdt:       &sql.NullTime{Time: srvrTime, Valid: true}, //가입 승인일
					NtryReqdt:       srvrTime,                                   //가입 요청일
					CartAcqsScor:    0,                                          //카르텔 취득점수
					NotiNotcYn:      bcnmafiacart.FlagY,                         //공지글 알림 여부
					ComentNotcYn:    bcnmafiacart.FlagY,                         //댓글 알림 여부
					CartMmbGrdRegId: cartMmbGrd.CartMmbGrdRegId,                 //카르텔 회원 등급 코드
				}
				if err := tx.Create(&mmbNtryCarts).Error; err != nil {
					utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->mmbNtryCarts", err.Error())
					utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->mmbNtryCarts", mmbNtryCarts)
					tx.Rollback()
					return false, bcnmafiacommon.E001500009, bcnmafiacommon.E001500009Msg
				}

				// 자동가입에 따라 카르텔에 회원수를 증가시킴
				err = tx.Exec(`
					UPDATE cnft.cart SET
					cur_mmb_cnt = cur_mmb_cnt+1, moddt=now(), modifr=?
					WHERE cart_reg_id = ?
					`, pMmbInfo.MmbRegId, cartRegIdTmp).Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "VotEvntProc->UPDATE cnft.cart cur_mmb_cnt", err)
					return false, bcnmafiacommon.E001500010, bcnmafiacommon.E001500010Msg
				}

				// 카르텔 게시판 즐겨찾기 등록
				var cartBrds []dbmlmafiacart.CartBrd
				var cartBrd dbmlmafiacart.CartBrd
				var mmbCartBrdBkmks []dbmlmafiacart.MmbCartBrdBkmk
				var mmbCartBrdBkmk dbmlmafiacart.MmbCartBrdBkmk

				//cartBrd.CartRegId = cartRegIdTmp
				//cartBrd.BrdStCd = bcnmafiacart.CartBrdUsing
				//cartBrd.AutoRegYn = bcnmafiacart.FlagY
				//if err = db.Find(&cartBrds, &cartBrd).Error; err != nil {
				//	utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->Find(&cartBrd, &cartBrd)", err.Error())
				//	utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->Find(&cartBrd, &cartBrd):cartBrd", cartBrd)
				//	return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
				//}

				d1 := db.Select(`
				cb.cart_brd_reg_id, cb.cart_reg_id, cb.brd_typ_cd, cb.brd_no, cb.brd_nm, cb.brd_st_cd, cb.apnd_img_file_cnt, cb.apnd_video_file_cnt, cb.srt_seq, cb.rlse_yn, cb.auto_reg_yn
				`)
				d1 = d1.Table("cart_brd cb")
				d1 = d1.Where(" cb.brd_st_cd = 'CA00800002'")
				d1 = d1.Where(" cb.rlse_yn = 'Y'")
				d1 = d1.Where(" cb.auto_reg_yn = 'Y'")
				d1 = d1.Where(" cb.cart_reg_id = ?", cartRegIdTmp)
				d1 = d1.Where(" cb.cart_brd_reg_id not in (select cart_brd_reg_id from mmb_cart_brd_bkmk where mmb_reg_id = ? )", pMmbInfo.MmbRegId)

				// 정보 검색
				if err := d1.Scan(&cartBrds).Error; err != nil {
					tx.Rollback()
					utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->Find(&cartBrd, &cartBrd)", err.Error())
					utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->Find(&cartBrd, &cartBrd):cartBrd", cartBrd)
					return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
				}

				if len(cartBrds) > 0 {
					for _, v := range cartBrds {
						mmbCartBrdBkmk.InitMmbCartBrdBkmk()
						mmbCartBrdBkmk.CartBrdRegId = v.CartBrdRegId
						mmbCartBrdBkmk.MmbRegId = pMmbInfo.MmbRegId
						mmbCartBrdBkmk.BrdBkmkStCd = "CA03500002"
						mmbCartBrdBkmk.Regdt = srvrTime
						mmbCartBrdBkmk.Regr = pMmbInfo.MmbRegId
						// 카르텔 게시판 즐겨찾기 자동등록 목록
						mmbCartBrdBkmks = append(mmbCartBrdBkmks, mmbCartBrdBkmk)
					}
				}

				if len(mmbCartBrdBkmks) > 0 {
					cartUpdateValid := tx.Create(&mmbCartBrdBkmks)
					if err = cartUpdateValid.Error; err != nil {
						tx.Rollback()
						utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->Create(&mmbCartBrdBkmks)", err.Error())
						utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->Create(&mmbCartBrdBkmks):mmbCartBrdBkmks", mmbCartBrdBkmks)
						return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
					}
					if cartUpdateValid.RowsAffected < int64(len(mmbCartBrdBkmks)) {
						tx.Rollback()
						utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->cartUpdateValid.RowsAffected", cartUpdateValid.RowsAffected)
						utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->cartUpdateValid.RowsAffected:mmbCartBrdBkmks", mmbCartBrdBkmks)
						return false, bcnmafiacommon.E001500005, bcnmafiacommon.E001500005Msg
					}
				}
			}

			// 트랜잭션 COMMIT or 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->tx.Commit()", txErr.Error())
				return false, bcnmafiacommon.E001500010, bcnmafiacommon.E001500010Msg
			}

		default:
			utility.PrintLog("", bcncommon.SystemLogError, "VotEvntProc-->evntInfo.EvntTypCd not found")
			return false, bcnmafiacommon.E001500011, bcnmafiacommon.E001500011Msg
		}
	}

	return true, "", ""
}
