package bizmafiaservice

import (
	"bcapi/app"
	bmlmafiamtv "bcapi/com/bizmodels/mafia/mtv"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	// 회원등급코드와 카르텔등급코드의 매핑
	mmbGrdCdToCartGrdCd = map[string]string{
		bcnmafiamem.MmbGrdCapo:     bcnmafiacart.CartMmbLvCapo,     // capo
		bcnmafiamem.MmbGrdGangster: bcnmafiacart.CartMmbLvGangster, // gangster
		bcnmafiamem.MmbGrdCommon:   bcnmafiacart.CartMmbLvCommon,   // common citizen
	}
)

// convVotDtToKST : 투표시간 포맷 변경
// @Summary : 클라이언트로부터 받은 데이터 시간포맷("2022-09-15 am:01:00")으로부터 KST로 변환
// @Description :
func convVotDtToKST(pDt string) (kst time.Time, err error) {
	var (
		adt     []string
		t       int
		tStr    string
		hourStr string
		layout  = "2006-01-02 15:04:05.000"
		loc     *time.Location
	)

	// 일과 시의 분할정
	adt = strings.Split(pDt, bcnmafiacart.DtFmtSpaceStr)
	if len(adt) != 2 {
		err = errors.New("앱으로부터의 잘못된 일시 포맷")
		return
	}

	tStr = adt[0]

	// 시간 파싱
	adt = strings.Split(adt[1], bcnmafiacart.TmFmtDivStr)
	if len(adt) != 3 {
		err = errors.New("앱으로부터의 잘못된 시간 포맷")
		return
	}

	// 24시 계산
	t, err = strconv.Atoi(adt[1])
	if err != nil {
		err = errors.New("시간 --> int 변환 오류" + err.Error())
		return
	}
	// PM 인 경우 12시간 추가
	if strings.Compare(adt[0], bcnmafiacart.PM) == 0 {
		// 오후 1~11시까지는 12시간을 보정하여 24시간으로 산정
		if t < bcnmafiacart.Add12PM {
			hourStr = strconv.Itoa(t + bcnmafiacart.Add12PM)
		} else if t > bcnmafiacart.Add12PM {
			err = errors.New("올바르지 않은 시간 - PM일 때 12보다 클 수 없음")
			return
		} else {
			hourStr = strconv.Itoa(t)
		}
	} else if strings.Compare(adt[0], bcnmafiacart.AM) == 0 {
		if t == bcnmafiacart.Add12PM {
			hourStr = bcnmafiacart.DtSecondDefaultStr
		} else if t > bcnmafiacart.Add12PM {
			err = errors.New("올바르지 않은 시간 - AM일 때 12보다 클 수 없음")
			return
		} else if t < 10 {
			// 한자리 시간에는 앞에 0을 붙여 두자리 문자열로
			hourStr = bcnmafiacart.HourZero + strconv.Itoa(t)
		} else {
			hourStr = strconv.Itoa(t)
		}
	}

	loc, err = time.LoadLocation(bcnmafiacart.TmLocation)
	if err != nil {
		err = errors.New("time.LoadLocation(bcnmafiacart.TmLocation)" + err.Error())
		return
	}

	// yyyy-mm-dd
	tStr = tStr + bcnmafiacart.DtFmtSpaceStr +
		hourStr + bcnmafiacart.TmFmtDivStr +
		adt[2] + bcnmafiacart.TmFmtDivStr +
		bcnmafiacart.DtSecondDefaultStr + bcnmafiacart.DtMiliSecondDefaultStr

	_, err = time.Parse(layout, tStr)
	if err != nil {
		err = errors.New("time.Parse(layout, tStr)" + err.Error())
		return
	}

	kst, err = time.ParseInLocation(layout, tStr, loc)
	if err != nil {
		err = errors.New("time.Parse(layout, tStr)" + err.Error())
		return
	}

	return
}

// GetScorAndAddHistory 카르텔 활동에 따른 점수를 조회하고 히스토리를 저장한 후 점수를 반환하여 해당 서비스에서 점수를 반영 저장함.
// @Summary :
// @Description :
func GetScorAndAddHistory(tx *gorm.DB, pScorDvCd string, pMmbInfo bmlmafiamem.MmbInfo, pCartRegId string, pSrvrTime time.Time) (rScoreInt int64, enc *utility.ErrNCode) {
	// 점수 등록
	var (
		comCdInfo           dbmlcommon.ComCdInfo
		mmbCartScorAcqsHist dbmlmafiacart.MmbCartScorAcqsHist

		crdValid *gorm.DB
		err      error
	)

	// 점수구분에 해당하는 부여할 점수를 공통코드에서 가져옴
	comCdInfo.ComCd = pScorDvCd
	crdValid = tx.Limit(1).Find(&comCdInfo, &comCdInfo)
	err = crdValid.Error
	if err != nil {
		return rScoreInt, enc.NewTxSuccess(pMmbInfo, "GetScorAndAddHistory --> Find(&point)", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
	}
	if crdValid.RowsAffected < 1 {
		return rScoreInt, enc.NewTxSuccess(pMmbInfo, "GetScorAndAddHistory --> Find(&point)", bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg, errors.New("서버 오류 - 점수가져오기 실패"))
	}
	crdValid = nil

	rScoreInt, _ = strconv.ParseInt(comCdInfo.RefnValue1, 10, 64)

	// 히스토리 저장
	mmbCartScorAcqsHist.MmbRegId = pMmbInfo.MmbRegId
	mmbCartScorAcqsHist.CartRegId = pCartRegId
	mmbCartScorAcqsHist.Acqtdt = pSrvrTime
	mmbCartScorAcqsHist.ScorAcqsCd = pScorDvCd
	mmbCartScorAcqsHist.AcqsScor = rScoreInt
	crdValid = tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "mmb_reg_id, cart_reg_id, acqtdt"}},
		DoUpdates: clause.AssignmentColumns([]string{"scor_acqs_cd", "acqs_scor"}),
	}).Create(&mmbCartScorAcqsHist)
	err = crdValid.Error
	if err != nil {
		return rScoreInt, enc.NewTxSuccess(pMmbInfo, "GetScorAndAddHistory --> upsert(&mmbCartScorAcqsHist)", bcnmafiacommon.E001201117, bcnmafiacommon.E001201117Caus, bcnmafiacommon.E001201117Msg, err)
	}
	if crdValid.RowsAffected < 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetScorAndAddHistory --> upsert(&mmbCartScorAcqsHist)", mmbCartScorAcqsHist)
		return rScoreInt, enc.NewTxSuccess(pMmbInfo, "GetScorAndAddHistory --> upsert(&mmbCartScorAcqsHist)", bcnmafiacommon.E001201118, bcnmafiacommon.E001201118Caus, bcnmafiacommon.E001201118Msg, nil)
	}
	crdValid = nil

	return rScoreInt, enc
}

// ExistComCd 공통코드 검사
func ExistComCd(db *gorm.DB, targetGrpCd string, comCd string) (bool, error) {
	var (
		crdValid  *gorm.DB
		comCdInfo dbmlcommon.ComCdInfo
		comCds    []string
		err       error
	)

	comCdInfo.ComCdGrpCd = targetGrpCd
	crdValid = db.Select(`com_cd`).Model(&comCdInfo).Scan(&comCds)
	err = crdValid.Error
	if err != nil {
		return false, err
	}
	if crdValid.RowsAffected < 1 || len(comCds) < 1 {
		return false, errors.New("wrong code group")
	}
	// 코드 검사
	if !utility.ContainsStringInSlice(comCds, comCd) {
		return false, errors.New("not exist code")
	}
	return true, err
}

// getPushTitle 알림 제목 - 게시물 제목이 없는 경우 게시물 내용으로 대체
func getPushTitle(pTitle, pCtt string) (rtnStr string) {
	rtnStr = pTitle
	if len(pTitle) < 1 {
		rtnStr = pCtt
	}
	if len(rtnStr) > 10 {
		rtnStr = utility.ShortTaleString(rtnStr, 10)
	}
	return
}

// getValidTrimComment 댓글의 유효한 문자열 확인
// @Summary :
// @Description : 앞뒤 공백을 제거한 후 댓글로 허용되지 않는 문자열을 검사
func getValidTrimComment(pMmbInfo bmlmafiamem.MmbInfo, pComment string) (comment string, enc *utility.ErrNCode) {
	comment = strings.TrimSpace(pComment)
	if len(comment) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "getValidTrimComment --> TrimSpace(pComment)", bcnmafiacommon.E001201121, bcnmafiacommon.E001201121Caus, bcnmafiacommon.E001201121Msg, nil)
	}
	return
}

// isJoinedCart
// @Summary : 공개 게시판 조회가 가능한지 여부를 카르텔 가입상태 코드로 검사하여 반환.
// @Description : 카르텔 가입상태가 활동중이 아닌 모든 상태는 비회원으로 치부함.
func isJoinedCart(pCartNtryStCd string) bool {
	return strings.Compare(pCartNtryStCd, bcnmafiacart.CartNtryStJoined) == 0
}

// getCartNBrdNEntry
// @Summary : 카르텔, 게시판, 카르텔가입정보를 조회.
// @Description : 회원가입상태, 카르텔 상태, 카르텔 가입상태, 게시판 상태를 체크함.
func getCartNBrdNEntry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNo string, pCartBrdNo string) (
	cartNBrdNEnty bmlmafiacart.CartNBrdNEnty, enc *utility.ErrNCode) {
	var (
		err error

		cart     dbmlmafiacart.Cart
		cartBrd  dbmlmafiacart.CartBrd
		crdValid *gorm.DB
	)

	// 회원가입상태 확인
	enc = checkSignUpStep(db, pMmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> checkSignUpStep()", enc.Error())
		return cartNBrdNEnty, enc
	}

	crdValid = db.Select(`c.cart_reg_id
							, c.cart_no
							, c.cart_nm
							, c.cart_st_cd
							, c.cart_credt
							, c.cur_mmb_cnt
							, c.cart_destn
							, c.cncrn_sphr_cd
							, c.cart_lvl_cd
							, c.ntry_apv_yn
							, cb.cart_brd_reg_id
							, cb.brd_typ_cd
							, cb.brd_no
							, cb.brd_nm
							, cb.brd_st_cd
							, cb.apnd_img_file_cnt
							, cb.apnd_video_file_cnt
							, cb.srt_seq
							, cb.rlse_yn
							, mnc.mmb_reg_id
							, mnc.cart_ntry_st_cd
							, mnc.ntry_reqdt
							, mnc.ntry_aprdt
							, mnc.stop_strdt
							, mnc.stop_enddt
							, mnc.stop_reledt
							, mnc.wtddt
							, mnc.cart_acqs_scor
							, mnc.noti_notc_yn
							, mnc.coment_notc_yn
							, mnc.cart_mmb_grd_cd
							, mnc.undbos_appott_st_cd
							, mnc.undbos_auth_regdt
							, mnc.undbos_auth_dtdissl
							, mnc.undbos_nft_crd_reg_id
							, mnc.vist_tcnt
							, mnc.nrst_vistdt
							, cba.reg
							, cba.inq
							, cba.chg
							, cba.del
							, cba.mvg
							, cba.admn_auth_yn
							, mi.mmb_st_cd
							, mi.wtddt MmbWtddt
							`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_no = ?) c`, pCartNo).
		Joins(`left join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_reg_id = c.cart_reg_id`, pCartBrdNo).
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 게시판 이용(CRUD)의 권한
		Joins(`left join cart_brd_auth cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? and mmb_no = ? and (mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?)) mi
					on mi.mmb_reg_id = mnc.mmb_reg_id`, pMmbInfo.MmbRegId, pMmbInfo.MmbNo, bcnmafiamem.Pinnumbersettupcompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		Order(`ntry_aprdt desc`).
		Limit(1).Find(&cartNBrdNEnty)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth --> Find(&cartNBrdNEnty)", bcnmafiacommon.E001201001, bcnmafiacommon.E001201001Caus, bcnmafiacommon.E001201001Msg, err)
		return cartNBrdNEnty, enc
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> Find(&cartNBrdNEnty)", cartNBrdNEnty)
	if len(cartNBrdNEnty.CartRegId) < 1 {
		// 카르텔 정보조회
		cart.CartNo = pCartNo
		crdValid = db.Limit(1).Find(&cart, &cart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth --> Find(&cart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
			return cartNBrdNEnty, enc
		}
		if crdValid.RowsAffected < 1 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> Find(&cart) pCartNo", pCartNo)
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth --> Find(&cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, nil)
			return cartNBrdNEnty, enc
		}
	}

	// 게시판 정보 조회
	if len(cartNBrdNEnty.CartBrdRegId) < 1 {
		crdValid = db.Select(`cb.cart_brd_reg_id
							, cb.cart_reg_id
							, cb.brd_typ_cd
							, cb.brd_no
							, cb.brd_nm
							, cb.brd_st_cd
							, cb.apnd_img_file_cnt
							, cb.apnd_video_file_cnt
							, cb.srt_seq
							, cb.rlse_yn
							`).
			Table(`(select * from cart where cart_no = ?) c`, pCartNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cb
						on cb.cart_reg_id = c.cart_reg_id`, pCartBrdNo).
			Limit(1).Find(&cartBrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth --> Find(&cartBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
			return cartNBrdNEnty, enc
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> Find(&cartBrd)", cartBrd)
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201013, bcnmafiacommon.E001201013Caus, bcnmafiacommon.E001201013Msg, nil)
			return cartNBrdNEnty, enc
		}
	}

	// 카르텔 상태에 따른 오류 확인
	enc = getErrorMsgForCartSt(pMmbInfo, cartNBrdNEnty.CartStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartSt()", enc.Error())
		return cartNBrdNEnty, enc
	}

	// 공개 게시판은 가입상태 확인하지 않음
	if IsFalseString(cartNBrdNEnty.RlseYn) {
		// 카르텔 회원여부 확인
		if len(cartNBrdNEnty.CartNtryStCd) < 1 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201006, bcnmafiacommon.E001201006Caus, bcnmafiacommon.E001201006Msg, nil)
		}

		// 카르텔 회원가입 정보의 상태에 따른 오류 확인
		enc = getErrorMsgForCartNtrySt(db, pMmbInfo, cartNBrdNEnty.Wtddt, cartNBrdNEnty.CartNtryStCd)
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartNtrySt()", enc.Error())
			return cartNBrdNEnty, enc
		}
	}

	// 게시판 상태에 따른 오류 확인
	enc = getErrorMsgForCartBrdSt(pMmbInfo, cartNBrdNEnty.CartBrdRegId, cartNBrdNEnty.BrdStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartBrdSt()", enc.Error())
		return cartNBrdNEnty, enc
	}

	return cartNBrdNEnty, enc
}

// getCartNBrd
// @Summary : 카르텔, 게시판 조회.
// @Description : 회원가입상태, 카르텔 상태, 카르텔 가입상태, 게시판 상태를 체크함.
func getCartNBrd(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNo string, pCartBrdNo string) (
	cartNBrd bmlmafiacart.CartNBrd, enc *utility.ErrNCode) {
	var (
		err error

		cart     dbmlmafiacart.Cart
		cartBrd  dbmlmafiacart.CartBrd
		crdValid *gorm.DB
	)

	// 회원가입상태 확인
	enc = checkSignUpStep(db, pMmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrd --> checkSignUpStep()", enc.Error())
		return cartNBrd, enc
	}

	crdValid = db.Select(`c.cart_reg_id
							, c.cart_no
							, c.cart_nm
							, c.cart_st_cd
							, c.cart_credt
							, c.cur_mmb_cnt
							, c.cart_destn
							, c.cncrn_sphr_cd
							, c.cart_lvl_cd
							, c.ntry_apv_yn
							, cb.cart_brd_reg_id
							, cb.brd_typ_cd
							, cb.brd_no
							, cb.brd_nm
							, cb.brd_st_cd
							, cb.apnd_img_file_cnt
							, cb.apnd_video_file_cnt
							, cb.srt_seq
							, cb.rlse_yn
							`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_no = ?) c`, pCartNo).
		Joins(`left join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_reg_id = c.cart_reg_id`, pCartBrdNo).
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 게시판 이용(CRUD)의 권한
		Joins(`left join cart_brd_auth cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? and mmb_no = ? and (mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?)) mi
					on mi.mmb_reg_id = mnc.mmb_reg_id`, pMmbInfo.MmbRegId, pMmbInfo.MmbNo, bcnmafiamem.Pinnumbersettupcompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		Order(`ntry_aprdt desc`).
		Limit(1).Find(&cartNBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrd --> Find(&cartNBrd)", bcnmafiacommon.E001201001, bcnmafiacommon.E001201001Caus, bcnmafiacommon.E001201001Msg, err)
		return cartNBrd, enc
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrd --> Find(&cartNBrd)", cartNBrd)
	if len(cartNBrd.CartRegId) < 1 {
		// 카르텔 정보조회
		cart.CartNo = pCartNo
		crdValid = db.Limit(1).Find(&cart, &cart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrd --> Find(&cart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
			return cartNBrd, enc
		}
		if crdValid.RowsAffected < 1 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrd --> Find(&cart) pCartNo", pCartNo)
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrd --> Find(&cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, nil)
			return cartNBrd, enc
		}
	}

	// 게시판 정보 조회
	if len(cartNBrd.CartBrdRegId) < 1 {
		crdValid = db.Select(`cb.cart_brd_reg_id
							, cb.cart_reg_id
							, cb.brd_typ_cd
							, cb.brd_no
							, cb.brd_nm
							, cb.brd_st_cd
							, cb.apnd_img_file_cnt
							, cb.apnd_video_file_cnt
							, cb.srt_seq
							, cb.rlse_yn
							`).
			Table(`(select * from cart where cart_no = ?) c`, pCartNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cb
						on cb.cart_reg_id = c.cart_reg_id`, pCartBrdNo).
			Limit(1).Find(&cartBrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrd --> Find(&cartBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
			return cartNBrd, enc
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrd --> Find(&cartBrd)", cartBrd)
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrd", bcnmafiacommon.E001201013, bcnmafiacommon.E001201013Caus, bcnmafiacommon.E001201013Msg, nil)
			return cartNBrd, enc
		}
	}

	// 카르텔 상태에 따른 오류 확인
	enc = getErrorMsgForCartSt(pMmbInfo, cartNBrd.CartStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrd --> getErrorMsgForCartSt()", enc.Error())
		return cartNBrd, enc
	}

	// 게시판 상태에 따른 오류 확인
	enc = getErrorMsgForCartBrdSt(pMmbInfo, cartNBrd.CartBrdRegId, cartNBrd.BrdStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrd --> getErrorMsgForCartBrdSt()", enc.Error())
		return cartNBrd, enc
	}

	return cartNBrd, enc
}

// getCartNBrdNEntryAfterCheckBrdAuth
// @Summary : 카르텔, 게시판, 카르텔 가입정보를 조회하고 게시판 수정, 삭제의 권한을 체크
// @Description : 게시판 번호를 파라미터로 하기 때문에 게시판 번호를 요청으로 받는 곳에서 사용해야 함. 게시판 관리 권한 확인을 위하여 카르텔 권한정보를 조회함.
func getCartNBrdNEntryAfterCheckBrdAuth(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNo string, pCartBrdNo string) (
	cartNBrdNEnty bmlmafiacart.CartNBrdNEnty, enc *utility.ErrNCode) {
	var (
		cartAuthInfo dbmlmafiacart.CartAuthInfo
		crdValid     *gorm.DB
		err          error
	)

	// 카르텔, 게시판, 카르텔 가입정보 조회
	cartNBrdNEnty, enc = getCartNBrdNEntry(db, pMmbInfo, pCartNo, pCartBrdNo)
	if enc != nil {
		return cartNBrdNEnty, enc
	}

	// 카르텔 권한정보를 조회 - 게시판 생성 권한 확인을 위함. 게시판 생성권한이 곧 게시판 수정/삭제의 권한임.
	cartAuthInfo.MmbRegId = pMmbInfo.MmbRegId
	cartAuthInfo.CartRegId = cartNBrdNEnty.CartRegId
	crdValid = db.Find(&cartAuthInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckBrdAuth", bcnmafiacommon.E001201013, bcnmafiacommon.E001201013Caus, bcnmafiacommon.E001201013Msg, errors.New("CartAuthInfo 게시판 생성 여부 조회 오류"))
		return cartNBrdNEnty, enc
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckBrdAuth", bcnmafiacommon.E001201122, bcnmafiacommon.E001201122Caus, bcnmafiacommon.E001201122Msg, errors.New("CartAuthInfo 게시판 생성 여부 조회 결과 없음"))
		return cartNBrdNEnty, enc
	}

	// 게시판 생성 권한을 체크하여 권한이 없으면 오류안내 - 게시판 생성 권한이 부여되었다는 것은 게시판 수정/삭제가 가능하다고 치부
	if strings.Compare(cartAuthInfo.BrdCreYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckBrdAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("CartAuthInfo 게시판 생성 여부 조회 결과 No"))
		return cartNBrdNEnty, enc
	}

	return cartNBrdNEnty, enc
}

// getCartNBrdNEntryAfterCheckPostAuth
// @Summary : 카르텔, 게시판, 카르텔 가입정보를 조회하고 게시물에 대한 권한을 체크
// @Description : 회원의 게시물 권한 + 타인의 게시물 이동, 삭제 권한을 함께 체크.
// 등록 - 회원의 게시판 권한(cart_brd_auth.reg) 확인
// 수정 - 회원의 게시판 권한(cart_brd_auth.chg) 확인 + 자신의 글인지 확인. 타인의 글 수정 불가
// 삭제 - 회원의 게시판 권한(cart_brd_auth.del) 확인 + 자신의 글인지 확인. 타인의 글인 경우 회원의 게시판 관리자 권한(cart_brd_auth.admn_auth_yn) 확인
// 이동 - 회원의 게시판 권한(cart_brd_auth.mvg) 확인 + 회원의 게시판 관리자 권한(cart_brd_auth.admn_auth_yn) 확인
// 조회 - 회원의 게시판 권한(cart_brd_auth.inq) 확인
func getCartNBrdNEntryAfterCheckPostAuth(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNo string, pCartBrdNo string, pAction string) (
	cartNBrdNEnty bmlmafiacart.CartNBrdNEnty, enc *utility.ErrNCode) {

	// 카르텔, 게시판, 카르텔 가입정보 조회
	cartNBrdNEnty, enc = getCartNBrdNEntry(db, pMmbInfo, pCartNo, pCartBrdNo)
	if enc != nil {
		return cartNBrdNEnty, enc
	}

	// 게시판 권한 확인 - 카르텔 회원등급이 관리자인 경우 관리자 권한으로 체크하고, 나머지는 게시판 권한으로 체크
	switch pAction {
	case bcnmafiacart.AuthTyAdm:
		// 값이 nil 인 경우 관리자가 아님. 관리자는 N 또는 Y의 값을 항상 가짐
		if len(cartNBrdNEnty.AdmnAuthYn) < 1 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
		}
		if strings.Compare(cartNBrdNEnty.AdmnAuthYn, bcnmafiacart.FlagN) == 0 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, nil)
		}
	case bcnmafiacart.AuthTyReg:
		if len(cartNBrdNEnty.Reg) < 1 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
		}
		if strings.Compare(cartNBrdNEnty.Reg, bcnmafiacart.FlagN) == 0 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201020, bcnmafiacommon.E001201020Caus, bcnmafiacommon.E001201020Msg, nil)
		}
	case bcnmafiacart.AuthTyInq:
		if len(cartNBrdNEnty.Inq) < 1 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
		}
		if strings.Compare(cartNBrdNEnty.Inq, bcnmafiacart.FlagN) == 0 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg, nil)
		}
	case bcnmafiacart.AuthTyChg:
		if len(cartNBrdNEnty.Chg) < 1 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
		}
		if strings.Compare(cartNBrdNEnty.Chg, bcnmafiacart.FlagN) == 0 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201022, bcnmafiacommon.E001201022Caus, bcnmafiacommon.E001201022Msg, nil)
		}
	case bcnmafiacart.AuthTyDel:
		// 관리자 권한이 우선시 되므로 관리 권한이 있다면 등급권한 무시됨. 그러므로 관리자 권한이 있다면 에러 없이 반환되며, 관리자 권한이 없다면 등급 권한을 체크함.
		if strings.Compare(cartNBrdNEnty.AdmnAuthYn, bcnmafiacart.FlagY) != 0 {
			if len(cartNBrdNEnty.Del) < 1 {
				return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			}
			if strings.Compare(cartNBrdNEnty.Del, bcnmafiacart.FlagN) == 0 {
				return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201023, bcnmafiacommon.E001201023Caus, bcnmafiacommon.E001201023Msg, nil)
			}
		}
	case bcnmafiacart.AuthTyMvg:
		if len(cartNBrdNEnty.Mvg) < 1 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
		}
		if strings.Compare(cartNBrdNEnty.Mvg, bcnmafiacart.FlagN) == 0 {
			return cartNBrdNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201024, bcnmafiacommon.E001201024Caus, bcnmafiacommon.E001201024Msg, nil)
		}
	}

	return cartNBrdNEnty, enc
}

// getCartNEntryWithCheckBrdAdm
// @Summary : 보스와 언더보스만 할 수 있는 기능에 대한 권한 체크임.
// @Description : 게시판을 생성,수정,삭제 하는 기능에만 해당
func getCartNEntryWithCheckBrdAdm(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNo string) (
	cartNEnty bmlmafiacart.CartNEnty, enc *utility.ErrNCode) {
	var (
		err error

		cart     dbmlmafiacart.Cart
		crdValid *gorm.DB
	)

	// 회원의 가입상태 확인
	enc = checkSignUpStep(db, pMmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryWithCheckBrdAdm --> checkSignUpStep()", enc.Error())
		return cartNEnty, enc
	}

	crdValid = db.Select(`c.cart_reg_id
							, c.cart_no
							, c.cart_nm
							, c.cart_st_cd
							, c.cart_credt
							, c.cur_mmb_cnt
							, c.cart_destn
							, c.cncrn_sphr_cd
							, c.cart_lvl_cd
							, c.ntry_apv_yn
							, mnc.mmb_reg_id
							, mnc.cart_ntry_st_cd
							, mnc.ntry_reqdt
							, mnc.ntry_aprdt
							, mnc.stop_strdt
							, mnc.stop_enddt
							, mnc.stop_reledt
							, mnc.wtddt
							, mnc.cart_acqs_scor
							, mnc.noti_notc_yn
							, mnc.coment_notc_yn
							, mnc.cart_mmb_grd_cd
							, mnc.undbos_appott_st_cd
							, mnc.undbos_auth_regdt
							, mnc.undbos_auth_dtdissl
							, mnc.undbos_nft_crd_reg_id
							, mnc.vist_tcnt
							, mnc.nrst_vistdt
							, mi.mmb_no
							, mi.mmb_st_cd
							, mi.wtddt MmbWtddt
							`).
		Table(`(select * from cart where cart_no = ?) c`, pCartNo).
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mnc
					on c.cart_reg_id = mnc.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? or mmb_no = ? and (mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?)) mi
                   on mnc.mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId, pMmbInfo.MmbNo, bcnmafiamem.Pinnumbersettupcompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		Find(&cartNEnty)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return cartNEnty, enc
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryWithCheckBrdAdm --> Find(&cartNEnty)", cartNEnty)
	if len(cartNEnty.CartRegId) < 1 {
		cart.CartNo = pCartNo
		crdValid = db.Limit(1).Find(&cart, &cart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
			return cartNEnty, enc
		}
		if crdValid.RowsAffected < 1 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryWithCheckBrdAdm --> Find(&cart) pCartNo", pCartNo)
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNEntryWithCheckBrdAdm", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, nil)
			return cartNEnty, enc
		}
	}

	// 카르텔 상태에 따른 오류 확인
	enc = getErrorMsgForCartSt(pMmbInfo, cartNEnty.CartStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryWithCheckBrdAdm --> getErrorMsgForCartSt()", enc.Error())
		return cartNEnty, enc
	}

	// 카르텔 회원여부 확인
	if len(cartNEnty.CartNtryStCd) < 1 {
		return cartNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNEntryWithCheckBrdAdm --> len(cartNEnty.CartNtryStCd) < 1", bcnmafiacommon.E001201006, bcnmafiacommon.E001201006Caus, bcnmafiacommon.E001201006Msg, nil)
	}

	// 카르텔 회원가입 정보의 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtrySt(db, pMmbInfo, cartNEnty.Wtddt, cartNEnty.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryWithCheckBrdAdm --> getErrorMsgForCartNtrySt()", enc.Error())
		return cartNEnty, enc
	}

	// 보스, 언더보스 권한 확인
	if !(strings.Compare(cartNEnty.CartMmbGrdCd, bcnmafiacart.CartMmbLvBoss) == 0 || strings.Compare(cartNEnty.CartMmbGrdCd, bcnmafiacart.CartMmbLvUnder) == 0) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryWithCheckBrdAdm --> Compare() cartNEnty.CartMmbGrdCd", cartNEnty.CartMmbGrdCd)
		enc = enc.NewTxSuccess(pMmbInfo, "getCartNEntryWithCheckBrdAdm --> Compare()", bcnmafiacommon.E001201025, bcnmafiacommon.E001201025Caus, bcnmafiacommon.E001201025Msg, nil)
		return cartNEnty, enc
	}

	return cartNEnty, enc
}

// getCartNEntryWithCheckMember
// @Summary : 카르텔을 조회하면서 카르텔회원정보도 함께 조회한 후 카르텔 회원 상태에 따른 오류를 반환
// @Description :
func getCartNEntryWithCheckMember(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNo string) (cartNEnty bmlmafiacart.CartNEnty, enc *utility.ErrNCode) {
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pCartNo)

	// 카르텔 회원여부 확인
	if len(cartNEnty.CartNtryStCd) < 1 {
		return cartNEnty, enc.NewTxSuccess(pMmbInfo, "getCartNEntryWithCheckMember --> len(cartNEnty.CartNtryStCd) < 1", bcnmafiacommon.E001201006, bcnmafiacommon.E001201006Caus, bcnmafiacommon.E001201006Msg, nil)
	}

	// 카르텔 회원가입 정보의 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtrySt(db, pMmbInfo, cartNEnty.Wtddt, cartNEnty.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryWithCheckMember --> getErrorMsgForCartNtrySt()", enc.Error())
		return cartNEnty, enc
	}
	return
}

// getCartNEntry
// @Summary : 카르텔을 조회하면서 카르텔회원정보도 함께 조회
// @Description : 카르텔 가입여부 상관 없이 순수하게 카르텔과 카르텔가입정보 조회
func getCartNEntry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNo string) (cartNEnty bmlmafiacart.CartNEnty, enc *utility.ErrNCode) {
	var (
		err error

		cart     dbmlmafiacart.Cart
		crdValid *gorm.DB
	)

	// 회원의 가입상태 확인
	enc = checkSignUpStep(db, pMmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> checkSignUpStep()", enc.Error())
		return cartNEnty, enc
	}

	crdValid = db.Select(`c.cart_reg_id
							, c.cart_no
							, c.cart_nm
							, c.cart_st_cd
							, c.cart_credt
							, c.cur_mmb_cnt
							, c.cart_destn
							, c.cncrn_sphr_cd
							, c.cart_lvl_cd
							, c.ntry_apv_yn
							, mnc.mmb_reg_id
							, mnc.cart_ntry_st_cd
							, mnc.ntry_reqdt
							, mnc.ntry_aprdt
							, mnc.stop_strdt
							, mnc.stop_enddt
							, mnc.stop_reledt
							, mnc.wtddt
							, mnc.cart_acqs_scor
							, mnc.noti_notc_yn
							, mnc.coment_notc_yn
							, mnc.cart_mmb_grd_cd
							, mnc.undbos_appott_st_cd
							, mnc.undbos_auth_regdt
							, mnc.undbos_auth_dtdissl
							, mnc.undbos_nft_crd_reg_id
							, mnc.vist_tcnt
							, mi.mmb_no
							, mi.mmb_st_cd
							, mi.wtddt MmbWtddt
							`).
		Table(`(select * from cart where cart_no = ?) c`, pCartNo).
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? or mmb_no = ? and (mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?)) mi
					on mi.mmb_reg_id = mnc.mmb_reg_id`,
			pMmbInfo.MmbRegId, pMmbInfo.MmbNo, bcnmafiamem.Pinnumbersettupcompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		Order(`ntry_aprdt desc`).
		Limit(1).Find(&cartNEnty)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return cartNEnty, enc
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntry --> Find(&cartNEnty)", cartNEnty)
	// 카르텔만 조회
	// 카르텔 등록아이디가 조회되지 않았다면, 요청한 카르텔이 존재하는지 확인
	if len(cartNEnty.CartRegId) < 1 {
		cart.CartNo = pCartNo
		crdValid = db.Limit(1).Find(&cart, &cart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
			return cartNEnty, enc
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuth --> Find(&cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, nil)
			return cartNEnty, enc
		}
	}

	// 카르텔 상태에 따른 오류 확인
	if enc = getErrorMsgForCartSt(pMmbInfo, cartNEnty.CartStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartSt()", enc.Error())
		return cartNEnty, enc
	}

	return cartNEnty, enc
}

// getErrorMsgForCartSt
// @Summary : 카르텔의 상태에 따른 오류 메시지
// @Description : 이미 카르텔이 정상적으로 존재할 때 호출되어야 하는 함수. 카르텔 상태 오류 - 카르텔 상태가 없는 경우는 이 함수 사용할 수 없음
func getErrorMsgForCartSt(pMmbInfo bmlmafiamem.MmbInfo, pCartStCd string) (enc *utility.ErrNCode) {
	// 카르텔의 상태
	switch pCartStCd {
	case bcnmafiacart.CartReg:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartSt", bcnmafiacommon.E001201003, bcnmafiacommon.E001201003Caus, bcnmafiacommon.E001201003Msg, nil)
	case bcnmafiacart.CartSuspend:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartSt", bcnmafiacommon.E001201004, bcnmafiacommon.E001201004Caus, bcnmafiacommon.E001201004Msg, nil)
	case bcnmafiacart.CartLockOut:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartSt", bcnmafiacommon.E001201005, bcnmafiacommon.E001201005Caus, bcnmafiacommon.E001201005Msg, nil)
	case bcnmafiacart.CartUsing:
	}

	return enc
}

// getErrorMsgForCartNtrySt
// @Summary : 카르텔 가입정보의 가입상태 및 승인여부에 따른 오류 메시지
// @Description : 카르텔 가입상태코드가 존재할 때에만 호출되어야 함.
func getErrorMsgForCartNtrySt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, wtddt sql.NullTime, pCartNtryStCd string) (enc *utility.ErrNCode) {
	// 카르텔 가입상태코드
	switch pCartNtryStCd {
	case bcnmafiacart.CartNtryStJoinReq:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201007, bcnmafiacommon.E001201007Caus, bcnmafiacommon.E001201007Msg, nil)
	case bcnmafiacart.CartNtryStJoinReview:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201008, bcnmafiacommon.E001201008Caus, bcnmafiacommon.E001201008Msg, nil)
	case bcnmafiacart.CartNtryStJoinReject:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201009, bcnmafiacommon.E001201009Caus, bcnmafiacommon.E001201009Msg, nil)
	case bcnmafiacart.CartNtryStSuspended:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201010, bcnmafiacommon.E001201010Caus, bcnmafiacommon.E001201010Msg, nil)
	case bcnmafiacart.CartNtryStWithdrawal:
		// 탈퇴 7일 경과하지 않았을 때
		if wtddt.Valid {
			if !nowIsAfterDays(db, wtddt.Time, 7) {
				return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201011, bcnmafiacommon.E001201011Caus,
					bcnmafiacommon.E001201011Msg, errors.New("탈퇴일 : "+wtddt.Time.String()+", "+getKoreanDateString(wtddt.Time)))
			}
		}
		// 탈퇴 7일 경과 후 재가입 가능 안내
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201006, bcnmafiacommon.E001201006Caus, bcnmafiacommon.E001201006Msg, errors.New("카르텔 탈퇴 7일 이후 회원"))
	case bcnmafiacart.CartNtryStBanned:
		// 탈퇴 7일 경과하지 않았을 때
		if wtddt.Valid {
			if !nowIsAfterDays(db, wtddt.Time, 7) {
				return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201011, bcnmafiacommon.E001201011Caus,
					bcnmafiacommon.E001201011Msg, errors.New("탈퇴일 : "+wtddt.Time.String()+", "+getKoreanDateString(wtddt.Time)))
			}
		}
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201006, bcnmafiacommon.E001201006Caus, bcnmafiacommon.E001201006Msg, errors.New("카르텔 강제탈퇴 7일 이후 회원"))
	case bcnmafiacart.CartNtryStJoined:
	}

	return enc
}

// getErrorMsgForCartPostSt 게시판 상태에 따른 오류 메시지
func getErrorMsgForCartBrdSt(pMmbInfo bmlmafiamem.MmbInfo, pBrdRegId string, pBrdStCd string) (enc *utility.ErrNCode) {
	if len(pBrdRegId) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartBrdSt", bcnmafiacommon.E001201013, bcnmafiacommon.E001201013Caus, bcnmafiacommon.E001201013Msg, nil)
	}

	switch pBrdStCd {
	case bcnmafiacart.CartBrdReg:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartBrdSt", bcnmafiacommon.E001201014, bcnmafiacommon.E001201014Caus, bcnmafiacommon.E001201014Msg, nil)
	case bcnmafiacart.CartBrdUnused:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartBrdSt", bcnmafiacommon.E001201015, bcnmafiacommon.E001201015Caus, bcnmafiacommon.E001201015Msg, nil)
	}

	return enc
}

// getErrorMsgForCartPostSt 게시물 상태에 따른 오류 메시지
func getErrorMsgForCartPostSt(pMmbInfo bmlmafiamem.MmbInfo, pPostRegId string, pPostStCd string) (enc *utility.ErrNCode) {
	if len(pPostRegId) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartPostSt", bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg, nil)
	}

	switch pPostStCd {
	case bcnmafiacart.CartPostConvertingMedia:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartPostSt", bcnmafiacommon.E001201017, bcnmafiacommon.E001201017Caus, bcnmafiacommon.E001201017Msg, nil)
	case bcnmafiacart.CartPostDeleted:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartPostSt", bcnmafiacommon.E001201018, bcnmafiacommon.E001201018Caus, bcnmafiacommon.E001201018Msg, nil)
	}

	return enc
}

// getCartOpenPosbYN 회원의 카르텔 개설 가능여부
func getCartOpenPosbYN(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo) (yn string, enc *utility.ErrNCode) {
	var (
		crdValid *gorm.DB
		subQry   *gorm.DB
		err      error
	)

	subQry = db.Select(`nc.nft_crd_reg_id, c.cart_reg_id`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) mi`, pMmbInfo.MmbRegId).
		// nft 카드가 홀딩,스테이킹 중인 S카드를 보유하고 있어야 함.
		Joins(`inner join (select * from nft_crd where nft_crd_st_cd IN (?, ?) AND nft_crd_dv_cd = ?) nc
                    on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id`, bcnmafiamem.NftCrdStHolding, bcnmafiamem.NftCrdStStaking, bcnmafiamem.NftCrdGrdS).
		Joins(`left join (select * from cart where cart_st_cd <> ?) c
                    on c.nft_crd_reg_id = nc.nft_crd_reg_id`, bcnmafiacart.CartLockOut)
	crdValid = db.Select(`if(count(a.nft_crd_reg_id) > 0, ?, ?)`, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		Table(`(?) a`, subQry).
		Where(`a.cart_reg_id is null`)
	err = crdValid.Find(&yn).Error
	if err != nil {
		db.Rollback()
		enc = enc.NewTxSuccess(pMmbInfo, "getCartOpenPosbYN() -- > Find(&yn)", bcnmafiacommon.E001201002, bcnmafiacommon.E001201002Caus, bcnmafiacommon.E001201002Msg, err)
	}

	return
}

// CartMainUnfySrch
// @Summary : CART-01-001	카르텔  메인  통합  검색
// @Description : 권한확인 필요 없음
func CartMainUnfySrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMainUnfySrchReq) (bmlmafiacart.CartMainUnfySrchReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartMainUnfySrchReply
	)
	return reply, true, "", ""
}

// AllMmbListSrch
// @Summary : CART-01-002	전체  회원  목록  검색
// @Description : 권한확인 필요 없음
// TODO: 차단 회원도 검색되어야 하는가?
func AllMmbListSrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllMmbListSrchReq) (bmlmafiacart.AllMmbListSrchReply, bool, string, string) {
	var (
		reply bmlmafiacart.AllMmbListSrchReply
	)

	return reply, true, "", ""
}

// AllCartListInq
// @Summary : CART-01-003	전체  카르텔  목록  조회
// @Description : 권한확인 필요 없음
func AllCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllCartListInqReq) (bmlmafiacart.AllCartListInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.AllCartListInqReply
	)

	return reply, true, "", ""
}

// CartUnfySrch
// @Summary : CART-02-001	카르텔  통합  검색
// @Description :
func CartUnfySrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartUnfySrchReq) (bmlmafiacart.CartUnfySrchReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartUnfySrchReply
	)

	return reply, true, "", ""
}

// CartMmbSrch
// @Summary : CART-02-002	카르텔  회원  검색
// @Description :
func CartMmbSrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMmbSrchReq) (bmlmafiacart.CartMmbSrchReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartMmbSrchReply
	)

	return reply, true, "", ""
}

// CartPostSrch
// @Summary : CART-02-003	카르텔  게시물  검색
// @Description :
func CartPostSrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartPostSrchReq) (bmlmafiacart.CartPostSrchReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartPostSrchReply
	)

	return reply, true, "", ""
}

// CartMainInfoInq
// @Summary : CART-03-001	카르텔  메인  정보  조회
// @Description : 권한확인 필요 없음. 카르텔 메인은 누구든 열람이 가능함.
func CartMainInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMainInfoInqReq) (bmlmafiacart.CartMainInfoInqReply, bool, string, string) {

	var (
		reply bmlmafiacart.CartMainInfoInqReply
	)

	return reply, true, "", ""
}

// RcmdCartListInq
// @Summary : CART-03-002	추천  카르텔  목록  조회
// @Description : rcmd_cart 테이블 조회 - 관리자가 지정한 카르텔
func RcmdCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.RcmdCartListInqReq) (bmlmafiacart.RcmdCartListInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.RcmdCartListInqReply
	)

	return reply, true, "", ""
}

// NtryCartForNewMmb
// @Summary : 신규 회원의 카르텔 가입
// @Description : 신규 마피아 회원 가입시 자동으로 특정 카르텔을 가입하는데 사용
func NtryCartForNewMmb(db *gorm.DB, pMmbInfo dbmlmafiamem.MmbInfo, pBmlMmbInfo bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {

	// 파라미터 체크
	if len(pMmbInfo.MmbRegId) < 1 ||
		len(pMmbInfo.MmbGrdCd) < 1 ||
		len(app.GetConfig().CartRegIds) < 1 {
		return
	}

	var (
		crdValid, tx *gorm.DB
		mmbNtryCart  dbmlmafiacart.MmbNtryCart
		mmbNtryCarts []dbmlmafiacart.MmbNtryCart
		cart         dbmlmafiacart.Cart
		carts        []dbmlmafiacart.Cart

		cartNEnty bmlmafiacart.CartNEnty
		srvrTime  time.Time

		err, txErr error
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 여러 카르텔에 대한 자동가입
	for _, v := range app.GetConfig().CartRegIds {

		// for 문 내에서의 참조값들 초기화
		cartNEnty.InitCartNEnty()
		cart.InitCart()
		mmbNtryCart.InitMmbNtryCart()
		enc = nil
		crdValid = nil

		// 카르텔의 가입상태 확인 - 로그인에서도 호출되기 때문. 혹시 가입절차에서 가입되지 않았을 경우를 대비함
		crdValid = db.Select(`c.cart_reg_id
							, c.cart_no
							, c.cart_nm
							, c.cart_st_cd
							, c.cart_credt
							, c.cur_mmb_cnt
							, c.cart_destn
							, c.cncrn_sphr_cd
							, c.cart_lvl_cd
							, c.ntry_apv_yn
							, c.nft_crd_reg_id
							, c.regdt
							, c.regr
							, c.moddt
							, c.modifr
							, mnc.mmb_reg_id
							, mnc.cart_ntry_st_cd
							, mnc.ntry_reqdt
							, mnc.ntry_aprdt
							, mnc.stop_strdt
							, mnc.stop_enddt
							, mnc.stop_reledt
							, mnc.wtddt
							, mnc.cart_acqs_scor
							, mnc.noti_notc_yn
							, mnc.coment_notc_yn
							, mnc.cart_mmb_grd_cd
							, mnc.undbos_appott_st_cd
							, mnc.undbos_auth_regdt
							, mnc.undbos_auth_dtdissl
							, mnc.undbos_nft_crd_reg_id
							, mnc.vist_tcnt
							, mi.mmb_no
							, mi.mmb_st_cd
							, mi.wtddt MmbWtddt
							`).
			Table(`(select * from cart where cart_reg_id = ?) c`, v).
			Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ? and cart_reg_id = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, v).
			Joins(`left join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mnc.mmb_reg_id`, pMmbInfo.MmbRegId).
			Limit(1).Find(&cartNEnty)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pBmlMmbInfo, "NtryCartForNewMmb --> Find(&cartNEnty)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
			continue
		}
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "NtryCartForNewMmb --> Find(&cartNEnty)", cartNEnty)

		crdValid = nil

		// 카르텔만 조회
		// 카르텔 등록아이디가 조회되지 않았다면, 요청한 카르텔이 존재하는지 확인
		if len(cartNEnty.CartRegId) < 1 {
			cart.CartNo = v
			crdValid = db.Limit(1).Find(&cart, &cart)
			err = crdValid.Error
			if err != nil {
				enc = enc.NewTxSuccess(pBmlMmbInfo, "NtryCartForNewMmb --> Find(&cart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
				continue
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewTxSuccess(pBmlMmbInfo, "NtryCartForNewMmb --> Find(&cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, nil)
				continue
			}
			crdValid = nil
		}

		// 카르텔 상태에 따른 오류 확인
		if enc = getErrorMsgForCartSt(pBmlMmbInfo, cartNEnty.CartStCd); enc != nil {
			utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "NtryCartForNewMmb --> getErrorMsgForCartSt()", enc.Error())
			continue
		}

		// 카르텔에 이미 가입중이라면 다시 등록하지 않고 빠져나옴
		if len(cartNEnty.CartNtryStCd) > 0 {
			enc = enc.NewTxSuccess(pBmlMmbInfo, "NtryCartForNewMmb --> Create(&mmbNtryCart)", bcnmafiacommon.E001201132, bcnmafiacommon.E001201132Caus, bcnmafiacommon.E001201132Msg, errors.New("이미 카르텔에 자동가입됨."))
			continue
		}

		cart.CartRegId = cartNEnty.CartRegId
		cart.CartNo = cartNEnty.CartNo
		cart.CartNm = cartNEnty.CartNm
		cart.CartStCd = cartNEnty.CartStCd
		cart.CartCredt = cartNEnty.CartCredt
		// 카르텔 회원 수 증가
		cart.CurMmbCnt = cartNEnty.CurMmbCnt + 1
		cart.CartDestn = cartNEnty.CartDestn
		cart.CncrnSphrCd = cartNEnty.CncrnSphrCd
		cart.CartLvlCd = cartNEnty.CartLvlCd
		cart.NtryApvYn = cartNEnty.NtryApvYn
		cart.NftCrdRegId = cartNEnty.NftCrdRegId
		cart.Regdt = cartNEnty.Regdt
		cart.Regr = cartNEnty.Regr
		cart.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		cart.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
		carts = append(carts, cart)

		// 카르텔 회원 등록 및 상태를 요청으로 설정
		mmbNtryCart.MmbRegId = pMmbInfo.MmbRegId                 // 회원 등록 ID
		mmbNtryCart.CartRegId = cart.CartRegId                   // 카르텔 등록 ID
		mmbNtryCart.CartNtryStCd = bcnmafiacart.CartNtryStJoined // 카르텔 가입 상태 코드 - 참여중
		mmbNtryCart.NtryAprdt = &sql.NullTime{Time: srvrTime, Valid: true}
		mmbNtryCart.NtryReqdt = srvrTime                                  // 가입 요청일
		mmbNtryCart.CartAcqsScor = 0                                      // 카르텔 취득점수
		mmbNtryCart.NotiNotcYn = bcnmafiacart.FlagY                       // 공지글 알림 여부
		mmbNtryCart.ComentNotcYn = bcnmafiacart.FlagY                     // 댓글 알림 여부
		mmbNtryCart.CartMmbGrdCd = mmbGrdCdToCartGrdCd[pMmbInfo.MmbGrdCd] // 카르텔 회원 등급 코드 - 회원테이블의 회원등급으로 일치시킴. 가입 이후 카르텔관리자가 조정
		mmbNtryCarts = append(mmbNtryCarts, mmbNtryCart)
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pBmlMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pBmlMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return
	}

	if len(mmbNtryCarts) > 0 {
		// 카르텔 자동가입으로 인한 가입정보 등록
		crdValid = tx.Create(&mmbNtryCarts)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pBmlMmbInfo, "NtryCartForNewMmb --> Create(&mmbNtryCarts)", bcnmafiacommon.E001201994, bcnmafiacommon.E001201994Caus, bcnmafiacommon.E001201994Msg, err)
			return
		}
		if crdValid.RowsAffected < int64(len(mmbNtryCarts)) {
			enc = enc.NewTxSuccess(pBmlMmbInfo, "NtryCartForNewMmb --> Create(&mmbNtryCarts)", bcnmafiacommon.E001201994, bcnmafiacommon.E001201994Caus, bcnmafiacommon.E001201994Msg, errors.New("회원의 카르텔 자동가입 정보 등록 실패"))
			return
		}
		crdValid = nil
	}

	if len(carts) > 0 {
		// 자동가입에 따라 카르텔에 회원수를 증가시킴
		crdValid = tx.Model(&carts).Clauses(clause.Returning{}).
			Updates(map[string]interface{}{
				"cur_mmb_cnt": gorm.Expr("cur_mmb_cnt + ?", 1),
				"moddt":       srvrTime,
				"modifr":      pMmbInfo.MmbRegId,
			})
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pBmlMmbInfo, "NtryCartForNewMmb --> Updates(&carts)", bcnmafiacommon.E001201994, bcnmafiacommon.E001201994Caus, bcnmafiacommon.E001201994Msg, err)
			return
		}
		if crdValid.RowsAffected < int64(len(carts)) {
			enc = enc.NewTxSuccess(pBmlMmbInfo, "NtryCartForNewMmb --> Updates(&carts)", bcnmafiacommon.E001201994, bcnmafiacommon.E001201994Caus, bcnmafiacommon.E001201994Msg, errors.New("회원의 카르텔 자동가입에 따른 회원수 업데이트 실패"))
			return
		}
		crdValid = nil
	}

	return
}

// CartNtryReq : CART-03-003	카르텔  가입  요청
// @Summary :
// @Description :
func CartNtryReq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNtryReqReq) (bmlmafiacart.CartNtryReqReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartNtryReqReply
	)

	return reply, true, "", ""
}

// CartInfoInq : CART-04-001	카르텔  정보  조회
// @Summary :
// @Description : 가입되지 않은 마피아 회원(시민)도 조회 가능해야 함.
func CartInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartInfoInqReq) (bmlmafiacart.CartInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartInfoInqReply
	)

	return reply, true, "", ""
}

// BltnAtclListInq : CART-04-002	게시물  목록  조회
// @Summary :
// @Description :
func BltnAtclListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BltnAtclListInqReq) (bmlmafiacart.BltnAtclListInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.BltnAtclListInqReply
	)

	return reply, true, "", ""
}

// CartMenuInq : CART-04-003	카르텔  메뉴  조회
// @Summary :
// @Description :
func CartMenuInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMenuInqReq) (bmlmafiacart.CartMenuInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartMenuInqReply
	)

	return reply, true, "", ""
}

// CartMenuBkmkReg : CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청
// @Summary :
// @Description :
func CartMenuBkmkReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMenuBkmkRegReq) (bmlmafiacart.CartMenuBkmkRegReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartMenuBkmkRegReply
	)

	return reply, true, "", ""
}

// CartIvtnMmbListInq : CART-05-001	카르텔  초대  회원  목록  조회
// @Summary : 친구 기준이 아닌 모든 회원을 기준으로 미가입자 + 탈퇴 및 강제탈퇴 회원이 목록으로 회신됨.
// @Description :
func CartIvtnMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartIvtnMmbListInqReq) (bmlmafiacart.CartIvtnMmbListInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartIvtnMmbListInqReply
	)

	return reply, true, "", ""
}

// CartIvtnReq : CART-05-002	카르텔  초대  요청
// @Summary :
// @Description : 초대자는 초대대상자를 1주일에 한번만 초대 가능. 초대자는 초대대상이 다를 경우 날짜 제한없이 모두 초대 가능함. 가입대기인 회원은 초대 안됨. 초대 후 알림으로 메시지 전달됨.
func CartIvtnReq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartIvtnReqReq) (bmlmafiacart.CartIvtnReqReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartIvtnReqReply
	)

	return reply, true, "", ""
}

// BrdListInq : CART-10-001 게시판 목록 조회
// @Summary :
// @Description :
func BrdListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdListInqReq) (bmlmafiacart.BrdListInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.BrdListInqReply
	)

	return reply, true, "", ""
}

// BrdReg : CART-10-002 게시판 등록 요청
// @Summary :
// @Description :
func BrdReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdRegReq) (bmlmafiacart.BrdRegReply, bool, string, string) {
	var (
		reply bmlmafiacart.BrdRegReply
	)

	return reply, true, "", ""
}

// BrdChg : CART-10-003 게시판 수정 오청
// @Summary :
// @Description :
func BrdChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdChgReq) (bmlmafiacart.BrdChgReply, bool, string, string) {
	var (
		reply bmlmafiacart.BrdChgReply
	)

	return reply, true, "", ""
}

// BrdDel : CART-10-004 게시판 삭제 오청
// @Summary :
// @Description :
func BrdDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdDelReq) (bmlmafiacart.BrdDelReply, bool, string, string) {
	var (
		reply bmlmafiacart.BrdDelReply
	)

	return reply, true, "", ""
}

// BrdAuthPlcyInq : CART-10-005	게시판  권한  정책  조회
// @Summary :
// @Description :
func BrdAuthPlcyInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdAuthPlcyInqReq) (bmlmafiacart.BrdAuthPlcyInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.BrdAuthPlcyInqReply
	)

	return reply, true, "", ""
}

// BrdListIdxChg : CART-10-006	게시판 목록 순번 수정 요청
// @Summary :
// @Description :
func BrdListIdxChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdListIdxChgReq) (bmlmafiacart.BrdListIdxChgReply, bool, string, string) {
	var (
		reply bmlmafiacart.BrdListIdxChgReply
	)

	return reply, true, "", ""
}

// BrdActvStSettp : CART-10-007 게시판 활성 상태 설정
// @Summary :
// @Description :
func BrdActvStSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdActvStSettpReqInfo) (bool, string, string) {

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdActvStSettp-->cartAdminAuthInfo-->loginMmbAuth, loginMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, bcnmafiacommon.E001205027, err.Error())
		return false, bcnmafiacommon.E001205027, bcnmafiacommon.E001201151Msg
	}

	// 로그인 회원이 개설자 또는 운영자(게시판 관리여부 Y)가 아닐때 조회 금지
	if !(strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.CartBrdCreYn, "Y") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0)) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdActvStSettp-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdActvStSettp-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
	}

	// 공지사항이나 한줄응원이 아닐시 수정 불가
	if !(strings.Compare(pRequest.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) == 0 || strings.Compare(pRequest.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) == 0) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdActvStSettp-->BrdTypCd-->Compare")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, bcnmafiacommon.E001201151)
		return false, bcnmafiacommon.E001201151, bcnmafiacommon.E001201151Msg
	}

	// 게시판 활성 상태 업데이트
	d1 := db.Table(`cart_brd`).Where(`brd_no = ? AND brd_typ_cd = ? AND cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)`, pRequest.BrdNo, pRequest.BrdTypCd, pRequest.CartNo)
	err = d1.Update(`brd_st_cd`, pRequest.BrdStCd).Error
	// 에러
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdActvStSettp-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, bcnmafiacommon.E001201152, err.Error())
		return false, bcnmafiacommon.E001201152, bcnmafiacommon.E001201152Msg
	}

	return true, "", ""
}

// PostComentListInq : CART-15-001	댓글  목록  조회
// @Summary : 댓글과 그의 대댓글이 연이어서 나오도록 정렬. 이 때 댓글은 시간역순이며, 대댓글들은 시간순.
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentListInqReq) (bmlmafiacart.PostComentListInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostComentListInqReply
	)

	return reply, true, "", ""
}

// PostComentReg : CART-15-002	댓글  등록  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentRegReq) (bmlmafiacart.PostComentRegReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostComentRegReply
	)

	return reply, true, "", ""
}

// PostComentChg : CART-15-003	댓글  수정  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentChgReq) (bmlmafiacart.PostComentChgReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostComentChgReply
	)

	return reply, true, "", ""
}

// PostComentDel : CART-15-004	댓글  삭제  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentDelReq) (bmlmafiacart.PostComentDelReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostComentDelReply
	)

	return reply, true, "", ""
}

// PostComentDcl : CART-15-005	댓글  신고  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentDcl(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentDclReq) (bmlmafiacart.PostComentDclReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostComentDclReply
	)

	return reply, true, "", ""
}

// PostComentInfoInq : CART-15-006	댓글 정보 조회
// @Summary :
// @Description :
func PostComentInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentInfoInqReq) (bmlmafiacart.PostComentInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostComentInfoInqReply
	)

	return reply, true, "", ""
}

// PostSymptyRegChg : CART-16-001	공감  등록/수정  요청
// @Summary :
// @Description :
func PostSymptyRegChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostSymptyRegChgReq) (bmlmafiacart.PostSymptyRegChgReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostSymptyRegChgReply
	)

	return reply, true, "", ""
}

// PostSymptyInq : CART-16-002	공감  목록  조회
// @Summary :
// @Description :
func PostSymptyInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostSymptyInqReq) (bmlmafiacart.PostSymptyInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostSymptyInqReply
	)

	return reply, true, "", ""
}

// RegBrdInq : CART-17-001	등록용  게시판  목록  조회
// @Summary :
// @Description : 관리자 권한이 있는 경우에만 조회 가능
func RegBrdInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.RegBrdInqReq) (bmlmafiacart.RegBrdInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.RegBrdInqReply
	)

	return reply, true, "", ""
}

// PostInfoInq : CART-17-002	게시물  정보  조회
// @Summary :
// @Description :
func PostInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostInfoInqReq) (bmlmafiacart.PostInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostInfoInqReply
	)

	return reply, true, "", ""
}

// PostReg : CART-17-003	게시물  등록  요청
// @Summary :
// @Description :
func PostReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostRegReq) (bmlmafiacart.PostRegReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostRegReply
	)
	return reply, true, "", ""
}

// PostChg : CART-17-004	게시물  수정  요청
// @Summary :
// @Description :
func PostChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostChgReq) (bmlmafiacart.PostChgReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostChgReply
	)

	return reply, true, "", ""
}

// PostDel : CART-17-005	게시물  삭제  요청
// @Summary :
// @Description :
func PostDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostDelReq) (bmlmafiacart.PostDelReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostDelReply
	)

	return reply, true, "", ""
}

// PostMvg : CART-17-006	게시물  이동  요청
// @Summary :
// @Description :
func PostMvg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostMvgReq) (bmlmafiacart.PostMvgReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostMvgReply
	)

	return reply, true, "", ""
}

// BrdInfoInq : CART-17-007 게시판 정보 조회
// @Summary :
// @Description :
func BrdInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdInfoInqReq) (bmlmafiacart.BrdInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.BrdInfoInqReply
	)

	return reply, true, "", ""
}

// BrdPostListInq : CART-17-008 게시판 게시물 목록 조회
// @Summary :
// @Description :
func BrdPostListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdPostListInqReq) (bmlmafiacart.BrdPostListInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.BrdPostListInqReply
	)

	return reply, true, "", ""
}

// PostDcl : CART-17-009	게시물 신고 요청
// @Summary :
// @Description :
func PostDcl(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostDclReq) (bmlmafiacart.PostDclReply, bool, string, string) {

	var (
		reply bmlmafiacart.PostDclReply
	)

	return reply, true, "", ""
}

// CartNotiMttrListInq : CART-19-001	공지사항  목록  조회
// @Summary :
// @Description :
func CartNotiMttrListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrListInqReq) (bmlmafiacart.CartNotiMttrListInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartNotiMttrListInqReply
	)

	return reply, true, "", ""
}

// CartNotiMttrInfoInq : CART-19-002	공지사항  정보  조회
// @Summary :
// @Description :
func CartNotiMttrInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrInfoInqReq) (bmlmafiacart.CartNotiMttrInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartNotiMttrInfoInqReply
	)

	return reply, true, "", ""
}

// CartNotiMttrReg : CART-19-003	공지사항  등록  요청
// @Summary :
// @Description :
func CartNotiMttrReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrRegReq) (bmlmafiacart.CartNotiMttrRegReply, bool, string, string) {

	var (
		reply bmlmafiacart.CartNotiMttrRegReply
	)

	return reply, true, "", ""
}

// CartNotiMttrChg : CART-19-004	공지사항  수정  요청
// @Summary :
// @Description :
func CartNotiMttrChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrChgReq) (bmlmafiacart.CartNotiMttrChgReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartNotiMttrChgReply
	)
	return reply, true, "", ""
}

// CartNotiMttrDel : CART-19-005	공지사항  삭제  요청
// @Summary :
// @Description :
func CartNotiMttrDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrDelReq) (bmlmafiacart.CartNotiMttrDelReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartNotiMttrDelReply
	)

	return reply, true, "", ""
}

// OnlneCherListInq : CART-20-001	한줄응원  목록  조회
// @Summary :
// @Description :
func OnlneCherListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherListInqReq) (bmlmafiacart.OnlneCherListInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.OnlneCherListInqReply
	)

	return reply, true, "", ""
}

// OnlneCherInfoInq : CART-20-002	한줄응원  정보  조회
// @Summary :
// @Description :
func OnlneCherInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherInfoInqReq) (bmlmafiacart.OnlneCherInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.OnlneCherInfoInqReply
	)

	return reply, true, "", ""
}

// OnlneCherReg : CART-20-003	한줄응원  등록  요청
// @Summary :
// @Description :
func OnlneCherReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherRegReq) (bmlmafiacart.OnlneCherRegReply, bool, string, string) {
	var (
		reply bmlmafiacart.OnlneCherRegReply
	)

	return reply, true, "", ""
}

// OnlneCherChg : CART-20-004	한줄응원  수정  요청
// @Summary :
// @Description :
func OnlneCherChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherChgReq) (bmlmafiacart.OnlneCherChgReply, bool, string, string) {
	var (
		reply bmlmafiacart.OnlneCherChgReply
	)

	return reply, true, "", ""
}

// OnlneCherDel : CART-20-005	한줄응원  삭제  요청
// @Summary :
// @Description :
func OnlneCherDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherDelReq) (bmlmafiacart.OnlneCherDelReply, bool, string, string) {
	var (
		reply bmlmafiacart.OnlneCherDelReply
	)

	return reply, true, "", ""
}

//
//
//
//
//
// V110
//
//
//
//
//

// ImgSizeMapV120
var ImgSizeMapV120 = map[string]map[bcnmafiacart.PathTail]map[bcnmafiacart.ImgType]bcnmafiacart.ImgApply{
	// 웹
	bcnmafiamem.CntnDvWeb: {
		// MEM-28-003 회원 숏플 상세목록 조회
		bcnmafiacart.PathtailMembershrtpledetillistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-01-001	카르텔  메인  통합  검색
		bcnmafiacart.PathtailCartlmainunifysearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForPc,
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartSearchList: bcnmafiacart.ImgApplyProfileAtCartSearchListForBoth,
		},
		// CART-01-002	전체  회원  목록  검색
		bcnmafiacart.PathtailAllmemberlistsearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
		},
		// CART-01-003	전체  카르텔  목록  조회
		bcnmafiacart.PathtailAllcartllistinquiry: {
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForPc,
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartSearchList: bcnmafiacart.ImgApplyProfileAtCartSearchListForBoth,
		},
		// CART-02-001	카르텔  통합  검색
		bcnmafiacart.PathtailCartlunifysearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-02-002	카르텔  회원  검색
		bcnmafiacart.PathtailCartlmembersearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
		},
		// CART-02-003	카르텔  게시물  검색
		bcnmafiacart.PathtailCartlpostsearch: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-03-001	카르텔  메인  정보  조회
		bcnmafiacart.PathtailCartlmaininfoinquiry: {
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForPc,
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartSearchList: bcnmafiacart.ImgApplyProfileAtCartSearchListForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-03-002	추천  카르텔  목록  조회
		bcnmafiacart.PathtailRecomcartllistinquiry: {
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForPc,
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartSearchList: bcnmafiacart.ImgApplyProfileAtCartSearchListForBoth,
		},
		// CART-03-004 숏플 게시물 목록 조회
		bcnmafiacart.PathtailShrtplebulletinarticleslistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-03-005 메인 동영상 시리즈 정보 목록 조회
		bcnmafiacart.PathtailMainvideosersinfolistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-03-006 메인 동영상 단편 에피소드 목록 조회
		bcnmafiacart.PathtailMainvideoshrtepsodlistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-03-007 메인 동영상 에피소드 단편 목록 조회
		bcnmafiacart.PathtailMainvideoepsodshrtlistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-04-001	카르텔  정보  조회
		bcnmafiacart.PathtailCartlinfoinquiry: {
			// 카르텔홈	상단 배경 이미지
			bcnmafiacart.ImgTypeTopBackgroundAtCartHome: bcnmafiacart.ImgApplyTopBackgroundAtCartHomeForPc,
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForPc,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-04-002	게시물 목록 조회
		bcnmafiacart.PathtailBulletinarticleslistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-04-003	카르텔  메뉴  조회
		bcnmafiacart.PathtailCartlmenuinquiry: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMmbChkForBoth,
		},
		// CART-05-001	카르텔  초대  회원  목록  조회
		bcnmafiacart.PathtailCartlinvitationmemberlistinquiry: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMmbChkForBoth,
		},
		// CART-15-001	댓글  목록  조회
		bcnmafiacart.PathtailPostcommentlistinquiry: {
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// CART-15-006	댓글 정보 조회
		bcnmafiacart.PathtailPostcommentinfoinquiry: {
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// CART-16-002	공감  목록  조회
		bcnmafiacart.PathtailPostsympatyinquiry: {
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
		},
		// CART-17-002	게시물  정보  조회
		bcnmafiacart.PathtailPostinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// CART-17-008 게시판 게시물 목록 조회
		bcnmafiacart.PathtailBoardpostlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-17-010 게시물 첨부파일 삭제 요청
		bcnmafiacart.Postappendixfiledeleterequest: {
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
		},
		// CART-19-001	공지사항  목록  조회
		bcnmafiacart.Noticemttrslistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// CART-19-002	공지사항  정보  조회
		bcnmafiacart.PathtailNoticemttrsinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// CART-19-006 공지사항 첨부파일 삭제 요청
		bcnmafiacart.Noticemttrsappendixfiledeleterequest: {
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
		},
		// CART-20-001	한줄응원  목록  조회
		bcnmafiacart.PathtailOnelincheerlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
		},
		// CART-20-002	한줄응원  정보  조회
		bcnmafiacart.PathtailOnelincheerinfoinquiry: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMmbChkForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// COM-02-007	회원 가입 카르텔 게시물 목록 조회
		bcnmafiacart.PathtailMemberentrycartlpostlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// SSC-02-001	구독 게시물 정보 조회
		bcnmafiacart.PathtailSubscrppostinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// SSC-02-002	구독 게시물 등록 요청 (CART-17-003	게시물  등록  요청, CART-17-004	게시물  수정  요청, SSC-02-003	구독 게시물 수정 요청 함께 사용)
		bcnmafiacart.PathtailSubscrppostreg: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// SSC-02-006 구독 게시물 첨부파일 삭제 요청
		bcnmafiacart.Subscrppostappendixfiledeleterequest: {
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
		},
		// SSC-03-001	구독 게시물 댓글 목록 조회
		bcnmafiacart.PathtailSubscrppostcommentlistinquiry: {
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// SSC-03-002	구독 게시물 댓글 정보 조회
		bcnmafiacart.PathtailSubscrppostcommentinfoinquiry: {
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// SHTP-02-004 숏플 게시물 정보 조회
		bcnmafiacart.PathtailShrtplepostinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// SHTP-02-001 숏플 게시물 등록 요청
		bcnmafiacart.PathtailSshrtplepostreg: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// SHTP-02-002 숏플 게시물 수정 요청
		bcnmafiacart.PathtailShrtplepostchange: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// MTV-01-001 동영상 시리즈 정보 목록 조회
		bcnmafiacart.PathtailVideosersinfolistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// MTV-01-002 동영상 단편 에피소드 목록 조회
		bcnmafiacart.PathtailVideoshrtepsodlistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// MTV-01-003 동영상 시리즈 정보 에피소드 목록 조회
		bcnmafiacart.PathtailVideosersinfoepsodlistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// MTV-01-005 동영상 시리즈 에피소드 단편 목록 조회
		bcnmafiacart.PathtailVideosersepsodshrtlistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
		// MTV-01-006 동영상 게시물 정보 조회
		bcnmafiacart.PathtailVideopostinfoinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// MTV-01-011 동영상 게시물 첨부파일 삭제
		bcnmafiacart.PathtailVideopostapndfiledel: {
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
		},
		// MTV-01-012 관리 동영상 목록 조회
		bcnmafiacart.PathtailMgntvideolistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
		},
	},
	// 앱
	bcnmafiamem.CntnDvApp: {
		// MEM-28-003 회원 숏플 상세목록 조회
		bcnmafiacart.PathtailMembershrtpledetillistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-01-001	카르텔  메인  통합  검색
		bcnmafiacart.PathtailCartlmainunifysearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyProfileAtCartSearchListForBoth,
		},
		// CART-01-002	전체  회원  목록  검색
		bcnmafiacart.PathtailAllmemberlistsearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
		},
		// CART-01-003	전체  카르텔  목록  조회
		bcnmafiacart.PathtailAllcartllistinquiry: {
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForMobile,
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartSearchList: bcnmafiacart.ImgApplyProfileAtCartSearchListForBoth,
		},
		// CART-02-001	카르텔  통합  검색
		bcnmafiacart.PathtailCartlunifysearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-02-002	카르텔  회원  검색
		bcnmafiacart.PathtailCartlmembersearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
		},
		// CART-02-003	카르텔 게시물 검색
		bcnmafiacart.PathtailCartlpostsearch: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-03-001	카르텔  메인  정보  조회
		bcnmafiacart.PathtailCartlmaininfoinquiry: {
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForMobile,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-03-002	추천  카르텔  목록  조회
		bcnmafiacart.PathtailRecomcartllistinquiry: {
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyProfileAtCartSearchListForBoth,
		},
		// CART-03-004 숏플 게시물 목록 조회
		bcnmafiacart.PathtailShrtplebulletinarticleslistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-03-005 메인 동영상 시리즈 정보 목록 조회
		bcnmafiacart.PathtailMainvideosersinfolistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-03-006 메인 동영상 단편 에피소드 목록 조회
		bcnmafiacart.PathtailMainvideoshrtepsodlistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-03-007 메인 동영상 에피소드 단편 목록 조회
		bcnmafiacart.PathtailMainvideoepsodshrtlistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-04-001	카르텔  정보  조회
		bcnmafiacart.PathtailCartlinfoinquiry: {
			// 카르텔홈	상단 배경 이미지
			bcnmafiacart.ImgTypeTopBackgroundAtCartHome: bcnmafiacart.ImgApplyTopBackgroundAtCartHomeForMobile,
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForMobile,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-04-002	게시물 목록 조회
		bcnmafiacart.PathtailBulletinarticleslistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-04-003	카르텔  메뉴  조회
		bcnmafiacart.PathtailCartlmenuinquiry: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMmbChkForBoth,
		},
		// CART-05-001	카르텔  초대  회원  목록  조회
		bcnmafiacart.PathtailCartlinvitationmemberlistinquiry: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMmbChkForBoth,
		},
		// CART-15-001	댓글  목록  조회
		bcnmafiacart.PathtailPostcommentlistinquiry: {
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// CART-15-006	댓글 정보 조회
		bcnmafiacart.PathtailPostcommentinfoinquiry: {
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// CART-16-002	공감  목록  조회
		bcnmafiacart.PathtailPostsympatyinquiry: {
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
		},
		// CART-17-002	게시물  정보  조회
		bcnmafiacart.PathtailPostinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// CART-17-003	게시물 등록 요청
		bcnmafiacart.PathtailPostreg: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// CART-17-004	게시물 수정 요청
		bcnmafiacart.PathtailPostchange: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// CART-17-008 게시판 게시물 목록 조회
		bcnmafiacart.PathtailBoardpostlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-17-010 게시물 첨부파일 삭제 요청
		bcnmafiacart.Postappendixfiledeleterequest: {
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
		},
		// CART-19-001	공지사항  목록  조회
		bcnmafiacart.Noticemttrslistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// CART-19-002	공지사항  정보  조회
		bcnmafiacart.PathtailNoticemttrsinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// CART-19-003	 공지사항 등록 요청
		bcnmafiacart.PathtailNoticemttrsreg: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// CART-19-004	 공지사항 수정 요청
		bcnmafiacart.PathtailNoticemttrschange: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// CART-19-006 공지사항 첨부파일 삭제 요청
		bcnmafiacart.Noticemttrsappendixfiledeleterequest: {
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
		},
		// CART-20-001	한줄응원  목록  조회
		bcnmafiacart.PathtailOnelincheerlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
		},
		// CART-20-002	한줄응원  정보  조회
		bcnmafiacart.PathtailOnelincheerinfoinquiry: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMmbChkForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// COM-02-007	회원 가입 카르텔 게시물 목록 조회
		bcnmafiacart.PathtailMemberentrycartlpostlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// SSC-02-001	구독 게시물 정보 조회
		bcnmafiacart.PathtailSubscrppostinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// SSC-02-002	구독 게시물 등록 요청 (CART-17-003	게시물  등록  요청, CART-17-004	게시물  수정  요청, SSC-02-003	구독 게시물 수정 요청 함께 사용)
		bcnmafiacart.PathtailSubscrppostreg: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// SSC-02-003	구독 게시물 수정 요청
		bcnmafiacart.PathtailSubscrppostchange: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// SSC-02-006 구독 게시물 첨부파일 삭제 요청
		bcnmafiacart.Subscrppostappendixfiledeleterequest: {
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
		},
		// SSC-03-001	구독 게시물 댓글 목록 조회
		bcnmafiacart.PathtailSubscrppostcommentlistinquiry: {
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// SSC-03-002	구독 게시물 댓글 정보 조회
		bcnmafiacart.PathtailSubscrppostcommentinfoinquiry: {
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// SHTP-02-004 숏플 게시물 정보 조회
		bcnmafiacart.PathtailShrtplepostinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// SHTP-02-001 숏플 게시물 등록 요청
		bcnmafiacart.PathtailSshrtplepostreg: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// SHTP-02-002 숏플 게시물 수정 요청
		bcnmafiacart.PathtailShrtplepostchange: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// MTV-01-001 동영상 시리즈 정보 목록 조회
		bcnmafiacart.PathtailVideosersinfolistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// MTV-01-002 동영상 단편 에피소드 목록 조회
		bcnmafiacart.PathtailVideoshrtepsodlistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// MTV-01-003 동영상 시리즈 정보 에피소드 목록 조회
		bcnmafiacart.PathtailVideosersinfoepsodlistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// MTV-01-005 동영상 시리즈 에피소드 단편 목록 조회
		bcnmafiacart.PathtailVideosersepsodshrtlistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
		// MTV-01-006 동영상 게시물 정보 조회
		bcnmafiacart.PathtailVideopostinfoinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지
			bcnmafiacart.ImgTypeApndAtPostEditThumnbFile: bcnmafiacart.ImgApplyApndAtPostEditThumnbFileForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// MTV-01-011 동영상 게시물 첨부파일 삭제
		bcnmafiacart.PathtailVideopostapndfiledel: {
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
		},
		// MTV-01-012 관리 동영상 목록 조회
		bcnmafiacart.PathtailMgntvideolistinq: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForMobile,
		},
	},
}

func init() {
	// 모바일 웹 이미지는 앱 이미지와 동일
	ImgSizeMapV120[bcnmafiamem.CntnDvMblWeb] = ImgSizeMapV120[bcnmafiamem.CntnDvApp]
}

// 주1.
// 게시판 권한의 종류
// - 게시판 자체의 CRUD는 '회원가입 카르텔 운영자 정보' 테이블에서 운영자의 '게시판 생성' 권한으로 판단
// - 게시판 내의 게시물에 대해 CRUD 등을 관리하는 것은 '카르텔 게시판 권한 정보' 테이블을 기준으로 함.
// 주2.
// 게시물의 투표 상태코드
// - 게시물 목록을 조회시 종료날짜를 기준으로 투표상태코드를 종료상태로 로직처리하여 목록을 반환해주고,
// - 게시물을 상세보기 했을 때 투표가 있는 경우 투표종료일을 확인해서 투표상태코드를 종료로 업데이트하기로 함.
// - 배치에서 투표상태코드를 처리할 수도 있겠지만, 로드를 줄이기 위해 게시물볼 때 하기로 결정했음.

// CartMmbGrdInfoInq
// @Summary : CART-25-002	카르텔 회원 등급정보 조회
// @Description : 해당 카르텔의 점수제도를 조회, 맴버의 정보(카르텔 NFT 보유수량 및 카르텔 점수)를 토대로 카르텔 등급을 재산정 후 업데이트.
// 운영자가 등급체계를 변경한 경우 카르텔가입정보 테이블에 모든회원들의 등급이 일괄 반영되지 않고 카르텔 번호를 요청정보로하는 모든 API에서 등급을 갱신하도록 서비스를 추가하도록 설계함.
func CartMmbGrdInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMmbGrdInfoInqReq) (refreshCartMmbGrd bmlmafiacart.CartMmbGrdInfoInqReply, result bool, errCd string, errMsg string) {
	var (
		cartMmbGrdInfos            []bmlmafiacart.CartMmbGrdInfo
		resultNftQntCartMmbGrdInfo bmlmafiacart.CartMmbGrdInfo
		resultScorCartMmbGrdInfo   bmlmafiacart.CartMmbGrdInfo
		resultCartMmbGrdInfo       bmlmafiacart.CartMmbGrdInfo
		cartNEntyV110              bmlmafiacart.CartNEntyV110

		mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo

		mmbCartNftQntNScor bmlmafiacart.MmbCartNftQntNScor

		crdValid, subQueryNftQnt, subQueryScor *gorm.DB

		pushMsgData    bmlmafiacommon.PushMsgAL00100010
		pushMsgReqInfo map[string]string
		resultFlag     bool

		enc *utility.ErrNCode
		err error
	)

	// 등급변경 여부의 기본값 : N
	refreshCartMmbGrd.ChgYn = bcnmafiacart.FlagN

	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> 등급변경 확인 실패", enc.Error())
		return refreshCartMmbGrd, false, enc.Code(), enc.Msg()
	}

	// 변경되지 않았더라도 기존의 등급정보를 회신
	refreshCartMmbGrd.ChgCartMmbDvCd = cartNEntyV110.CartMmbDvCd
	refreshCartMmbGrd.ChgCartMmbGrdNo = cartNEntyV110.CartMmbGrdNo
	refreshCartMmbGrd.ChgCartMmbGrdNm = cartNEntyV110.CartMmbGrdNm

	// 카르텔 회원가입 정보의 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtryStV110(db, pMmbInfo, cartNEntyV110.Wtddt, cartNEntyV110.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> getErrorMsgForCartNtryStV110()", enc.Error())
		return refreshCartMmbGrd, false, enc.Code(), enc.Msg()
	}

	// 개설자는 등급과 무관
	if strings.Compare(cartNEntyV110.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> CartMmbDvMaster", bcnmafiacommon.E001201149, bcnmafiacommon.E001201149Caus, bcnmafiacommon.E001201149Msg, nil)
		// 변동이 없으므로 정상처리하고 반환
		return refreshCartMmbGrd, true, enc.Code(), enc.Msg()
	}
	// 운영자는 등급과 무관
	if strings.Compare(cartNEntyV110.CartMmbDvCd, bcnmafiacart.CartMmbDvAdmin) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> CartMmbDvMaster", bcnmafiacommon.E001201150, bcnmafiacommon.E001201150Caus, bcnmafiacommon.E001201150Msg, nil)
		// 변동이 없으므로 정상처리하고 반환
		return refreshCartMmbGrd, true, enc.Code(), enc.Msg()
	}

	// 카르텔의 등급 체계 조회 - 등급 기준 조회 목적
	crdValid = db.Select(`cmg.cart_mmb_grd_reg_id
					, cmg.cart_reg_id
					, cmg.cart_mmb_dv_cd
					, cmg.cart_mmb_grd_no
					, cmg.cart_mmb_grd_nm
					, cmg.use_yn
					, cmg.base_auth_yn
					, cmg.auth_seq
					, cmg.nft_hold_qnt
					, cmg.scor
					, cmg.regdt
					, cmg.regr
					, cmg.moddt
					, cmg.modifr
					, c.cart_no
					`).
		// bcnmafiacart.CartMmbDvCommon의 base auth 일 수 있으므로 포함시켜서 조회하여야 함.
		//Table(`(select * from cart_mmb_grd where use_yn = ? and base_auth_yn = ? and cart_mmb_dv_cd = ? and cart_reg_id = ?) cmg`,
		//	bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.CartMmbDvCommon, cartNEntyV110.CartRegId).
		Table(`(select * from cart_mmb_grd where use_yn = ? and cart_mmb_dv_cd = ? and cart_reg_id = ?) cmg`,
			bcnmafiacart.FlagY, bcnmafiacart.CartMmbDvCommon, cartNEntyV110.CartRegId).
		Joins(`inner join (select * from cart where cart_reg_id = ? and cart_st_cd = ?) c
    			on c.cart_reg_id = cmg.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.CartUsing).
		Order(`cmg.auth_seq desc`).
		Find(&cartMmbGrdInfos)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> Find(&cartMmbGrdInfos)", bcnmafiacommon.E001201137, bcnmafiacommon.E001201137Caus, bcnmafiacommon.E001201137Msg, err)
		return refreshCartMmbGrd, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> Find(&cartMmbGrdInfos)", bcnmafiacommon.E001201138, bcnmafiacommon.E001201138Caus, bcnmafiacommon.E001201138Msg, nil)
		return refreshCartMmbGrd, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> cartMmbGrdInfos", cartMmbGrdInfos)

	// 맴버의 카르텔 점수 조회 서브쿼리
	mmbNtryCartInfo.CartRegId = cartNEntyV110.CartRegId
	mmbNtryCartInfo.MmbRegId = pMmbInfo.MmbRegId
	subQueryScor = db.Select(`cart_acqs_scor`).Model(&mmbNtryCartInfo)

	// 맴버가 보유한 카르텔 NFT 수량 조회 서브쿼리
	subQueryNftQnt = db.Select(`count(*)`).
		Table(`(select * from cart_nft where cart_reg_id = ? and cur_ownr_mmb_reg_id = ? and (cart_nft_st_cd = ? or cart_nft_st_cd = ?)) cn`,
			cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiamem.NftCrdStHolding, bcnmafiamem.NftCrdStStaking).
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ?) mi
				on mi.mmb_reg_id = cn.cur_ownr_mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.StepAllCompl).
		Joins(`inner join (select * from cart where cart_reg_id = ? and cart_st_cd = ?) c
    			on c.cart_reg_id = cn.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.CartUsing).
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
				on mnci.cart_reg_id = cn.cart_reg_id
				and mnci.mmb_reg_id = cn.cur_ownr_mmb_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined)

	// 맴버가 보유한 카르텔 NFT 수량, 맴버의 카르텔 점수
	crdValid = db.Raw(`select (?) cartl_nft_qnt, (?) cartl_scor`, subQueryNftQnt, subQueryScor)
	err = crdValid.Find(&mmbCartNftQntNScor).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> select (?) cartl_nft_qnt, (?) cartl_scor", bcnmafiacommon.E001201139, bcnmafiacommon.E001201139Caus, bcnmafiacommon.E001201139Msg, err)
		return refreshCartMmbGrd, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> mmbCartNftQntNScor", mmbCartNftQntNScor)

	// cart_mmb_grd 의 auth_seq 는 ui 상에 보이는 순번임
	// 등급을 등수로 따지자면, 개설자, 운영자를 제외하고, auth_seq 3번은 카르텔 가입시 기본 등급이 되며, 나머지 일반등급들은 카르텔 카드수와 점수로 등수를 정하게 됨.
	// 등수는 등급이 높을수록 등수가 높음
	var (
		nftOk  bool
		scorOk bool
	)
	for _, v := range cartMmbGrdInfos {
		// 운영자, 개설자는 제외
		if v.AuthSeq > 2 {
			// 맴버의 nft카드와 점수가 해당 등급보다 크면 그 등급에 해당함.
			if !nftOk && mmbCartNftQntNScor.CartNftQnt >= v.NftHoldQnt {
				resultNftQntCartMmbGrdInfo = v
				nftOk = true
			}
			if !scorOk && mmbCartNftQntNScor.CartScor >= v.Scor {
				resultScorCartMmbGrdInfo = v
				scorOk = true
			}
		}
	}

	// 점수와 카르텔 nft 카드 수에 해당하는 등급 중 작은 등급을 최종 등급으로 설정
	if resultNftQntCartMmbGrdInfo.AuthSeq <= resultScorCartMmbGrdInfo.AuthSeq {
		resultCartMmbGrdInfo = resultNftQntCartMmbGrdInfo
	} else {
		resultCartMmbGrdInfo = resultScorCartMmbGrdInfo
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> resultCartMmbGrdInfo", resultCartMmbGrdInfo)

	// 이전 등급과의 비교
	if strings.Compare(cartNEntyV110.CartMmbGrdRegId, resultCartMmbGrdInfo.CartMmbGrdRegId) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> compare grade", bcnmafiacommon.E001201142, bcnmafiacommon.E001201142Caus, bcnmafiacommon.E001201142Msg, nil)
		// 변동이 없으므로 정상처리하고 반환
		return refreshCartMmbGrd, true, enc.Code(), enc.Msg()
	}

	// 카르텔 등급 갱신
	mmbNtryCartInfo.CartRegId = cartNEntyV110.CartRegId
	mmbNtryCartInfo.MmbRegId = pMmbInfo.MmbRegId
	mmbNtryCartInfo.CartMmbGrdRegId = resultCartMmbGrdInfo.CartMmbGrdRegId
	crdValid = db.Updates(mmbNtryCartInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> Find(&cartNfts)", bcnmafiacommon.E001201140, bcnmafiacommon.E001201140Caus, bcnmafiacommon.E001201140Msg, err)
		return refreshCartMmbGrd, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> Find(&cartNfts)", bcnmafiacommon.E001201141, bcnmafiacommon.E001201141Caus, bcnmafiacommon.E001201141Msg, nil)
		return refreshCartMmbGrd, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카르텔 등급 갱신 여부
	refreshCartMmbGrd.ChgYn = bcnmafiacart.FlagY
	refreshCartMmbGrd.ChgCartMmbDvCd = resultCartMmbGrdInfo.CartMmbDvCd
	refreshCartMmbGrd.ChgCartMmbGrdNo = resultCartMmbGrdInfo.CartMmbGrdNo
	refreshCartMmbGrd.ChgCartMmbGrdNm = resultCartMmbGrdInfo.CartMmbGrdNm

	// 알림 : 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.CartNo = cartNEntyV110.CartNo
	pushMsgData.CartNm = cartNEntyV110.CartNm
	pushMsgData.Nick = pMmbInfo.Nick
	pushMsgData.BefAuthNm = cartNEntyV110.CartMmbGrdNm
	pushMsgData.AfAuthNm = resultCartMmbGrdInfo.CartMmbGrdNm

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 발송
	resultFlag, errCd, errMsg = utility.MsgTrms(db, bcnmafiacart.NotcTyCdCartMmbGrdRnw, pMmbInfo.MmbRegId, pMmbInfo.MmbNo, pMmbInfo.MmbRegId, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> MsgMassTrms", errCd, errMsg)
	}

	return refreshCartMmbGrd, true, "", ""
}

// GetScorAndAddHistoryV110 카르텔 활동에 따른 점수를 조회하고 히스토리를 저장한 후 점수를 반환하여 해당 서비스에서 점수를 반영 저장함.
// @Summary :
// @Description :
func GetScorAndAddHistoryV110(tx *gorm.DB, pScorDvCd string, pMmbInfo *bmlmafiamem.MmbInfo, pCartRegId string, pSrvrTime time.Time) (rScoreInt int64, enc *utility.ErrNCode) {
	// 점수 등록
	var (
		comCdInfo           dbmlcommon.ComCdInfo
		mmbCartScorAcqsHist dbmlmafiacart.MmbCartScorAcqsHist

		crdValid *gorm.DB
		err      error
	)

	// 점수구분에 해당하는 부여할 점수를 공통코드에서 가져옴
	comCdInfo.ComCd = pScorDvCd
	crdValid = tx.Limit(1).Find(&comCdInfo, &comCdInfo)
	err = crdValid.Error
	if err != nil {
		return rScoreInt, enc.NewTxSuccess(pMmbInfo, "GetScorAndAddHistory --> Find(&point)", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
	}
	if crdValid.RowsAffected < 1 {
		return rScoreInt, enc.NewTxSuccess(pMmbInfo, "GetScorAndAddHistory --> Find(&point)", bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg, errors.New("서버 오류 - 점수가져오기 실패"))
	}
	crdValid = nil

	rScoreInt, _ = strconv.ParseInt(comCdInfo.RefnValue1, 10, 64)

	// 히스토리 저장
	mmbCartScorAcqsHist.MmbRegId = pMmbInfo.MmbRegId
	mmbCartScorAcqsHist.CartRegId = pCartRegId
	mmbCartScorAcqsHist.Acqtdt = pSrvrTime
	mmbCartScorAcqsHist.ScorAcqsCd = pScorDvCd
	mmbCartScorAcqsHist.AcqsScor = rScoreInt
	crdValid = tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "mmb_reg_id, cart_reg_id, acqtdt"}},
		DoUpdates: clause.AssignmentColumns([]string{"scor_acqs_cd", "acqs_scor"}),
	}).Create(&mmbCartScorAcqsHist)
	err = crdValid.Error
	if err != nil {
		return rScoreInt, enc.NewTxSuccess(pMmbInfo, "GetScorAndAddHistory --> upsert(&mmbCartScorAcqsHist)", bcnmafiacommon.E001201117, bcnmafiacommon.E001201117Caus, bcnmafiacommon.E001201117Msg, err)
	}
	if crdValid.RowsAffected < 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetScorAndAddHistory --> upsert(&mmbCartScorAcqsHist)", mmbCartScorAcqsHist)
		return rScoreInt, enc.NewTxSuccess(pMmbInfo, "GetScorAndAddHistory --> upsert(&mmbCartScorAcqsHist)", bcnmafiacommon.E001201118, bcnmafiacommon.E001201118Caus, bcnmafiacommon.E001201118Msg, nil)
	}
	crdValid = nil

	return rScoreInt, enc
}

// getValidTrimCommentV110 댓글의 유효한 문자열 확인
// @Summary :
// @Description : 앞뒤 공백을 제거한 후 댓글로 허용되지 않는 문자열을 검사
func getValidTrimCommentV110(pMmbInfo *bmlmafiamem.MmbInfo, pComment string) (comment string, enc *utility.ErrNCode) {
	comment = strings.TrimSpace(pComment)
	if len(comment) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "getValidTrimComment --> TrimSpace(pComment)", bcnmafiacommon.E001201121, bcnmafiacommon.E001201121Caus, bcnmafiacommon.E001201121Msg, nil)
	}
	return
}

// getCartNBrdNEntryV110
// @Summary : 카르텔, 게시판, 카르텔가입정보를 조회.
// @Description : 회원가입상태, 카르텔 상태, 카르텔 가입상태, 게시판 상태를 체크함.
func getCartNBrdNEntryV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pCartNo string, pCartBrdNo string) (
	cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110, enc *utility.ErrNCode) {
	var (
		err error

		cart     dbmlmafiacart.Cart
		cartBrd  dbmlmafiacart.CartBrd
		crdValid *gorm.DB
		srvrTime time.Time
	)

	// 회원가입상태 확인
	enc = checkJoined(db, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> checkJoined()", enc.Error())
		return cartNBrdNEntyV110, enc
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	crdValid = db.Select(`c.cart_reg_id
							, c.cart_no
							, c.cart_nm
							, c.cart_st_cd
							, c.cart_credt
							, c.cur_mmb_cnt
							, c.cart_destn
							, c.cncrn_sphr_cd
							, c.cart_lvl_cd
							, c.ntry_apv_yn
							, cb.cart_brd_reg_id
							, cb.brd_typ_cd
							, cb.brd_no
							, cb.brd_nm
							, cb.brd_st_cd
							, cb.apnd_img_file_cnt
							, cb.apnd_video_file_cnt
							, cb.srt_seq
							, cb.rlse_yn
							, cb.auto_reg_yn
							, mnci.mmb_reg_id
							, mnci.cart_mmb_grd_reg_id
							, mnci.cart_ntry_st_cd
							, mnci.ntry_reqdt
							, mnci.ntry_aprdt
							, mnci.stop_strdt
							, mnci.stop_enddt
							, mnci.stop_reledt
							, mnci.wtddt
							, mnci.cart_acqs_scor
							, mnci.noti_notc_yn
							, mnci.coment_notc_yn
							, mnci.vist_tcnt
							, mnci.nrst_vistdt
							, cmg.cart_mmb_dv_cd
							, cmg.cart_mmb_grd_no
							, cmg.cart_mmb_grd_nm
							, cmg.use_yn
							, cmg.base_auth_yn
							, cmg.auth_seq
							, cmg.nft_hold_qnt
							, cmg.scor
							, cbai.reg
							, cbai.inq
							, cbai.chg
							, cbai.del
							, cbai.mvg
							, cbai.admn_auth_yn
							, mncai.admin_appott_st_cd
							, mncai.admin_auth_regdt
							, mncai.admin_auth_dtdissl
							, mncai.cart_all_auth_yn
							, mncai.cart_admin_mgnt_yn
							, mncai.cart_mmb_mgnt_yn
							, mncai.cart_noti_mttr_reg_yn
							, mncai.cart_brd_cre_yn
							, mncai.cart_mmb_grd_mgnt_yn
							, mi.mmb_no
							, mi.mmb_st_cd
							, mi.wtddt						MmbWtddt
							, a.sscrp_plan_reg_id
							, a.sscrp_plan_no
							, a.sscrp_plan_nm
							, a.sscrp_plan_destn
							, a.sscrp_plan_lvl
							, a.sscrp_plan_st_cd
							, a.sscrp_mms_cnt
							, a.sscrp_amt
							, a.mmb_sscrp_st_cd
							, a.strdt
							, a.enddt
							, a.sscrp_plan_chg_cd
							`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_no = ?) c`, pCartNo).
		Joins(`left join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_reg_id = c.cart_reg_id`, pCartBrdNo).
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 게시판 이용(CRUD)의 권한
		//Joins(`left join cart_brd_auth_info cbai
		//			on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
		//			and cbai.cart_mmb_grd_reg_id= mnci.cart_mmb_grd_reg_id`).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`left join (select * from cart_mmb_grd where use_yn = ?) cmg
					on cmg.cart_reg_id = c.cart_reg_id
					and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, bcnmafiacart.FlagY).
		Joins(`left join (select * from cart_brd_auth_info) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? and mmb_no = ? and (mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?)) mi
					on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, pMmbInfo.MmbNo, bcnmafiamem.StepAllCompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		Order(`ntry_aprdt desc`).
		Joins(`left join (select * from mmb_ntry_cart_admin_info where mmb_reg_id = ? and admin_appott_st_cd = ?) mncai
					on mncai.cart_reg_id = c.cart_reg_id
					and mncai.mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.AdminAppottStY).
		// 회원구독플랜
		Joins(`left join (select
								c.cart_reg_id
								, msp.mmb_reg_id
								, sp.sscrp_plan_reg_id
								, sp.sscrp_plan_no
								, sp.sscrp_plan_nm
								, sp.sscrp_plan_destn
								, sp.sscrp_plan_lvl
								, sp.sscrp_plan_st_cd
								, sp.sscrp_mms_cnt
								, sp.sscrp_amt
								, msp.mmb_sscrp_st_cd
								, msp.strdt
								, msp.enddt
								, msp.sscrp_plan_chg_cd
								from (select * from cart where cart_no = ?) c
								inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
										on sp.cart_reg_id = c.cart_reg_id
								inner join (select * from mmb_sscrp_plan
												where mmb_reg_id = ? and mmb_sscrp_st_cd = ? and
                                              			(date_format(strdt, ?) < date_format(?, ?) and
														date_format(enddt, ?) > date_format(?, ?))) msp
										on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id) a
					on a.mmb_reg_id = mi.mmb_reg_id
						and a.cart_reg_id = c.cart_reg_id`,
			pCartNo, bcnmafiacart.SscrpPlanStSale, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, srvrTime, bcnmafiacart.DBDateTimeFormat,
			bcnmafiacart.DBDateTimeFormat, srvrTime, bcnmafiacart.DBDateTimeFormat)
	crdValid = crdValid.Limit(1).Find(&cartNBrdNEntyV110)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110 --> Find(&cartNBrdNEntyV110)", bcnmafiacommon.E001201001, bcnmafiacommon.E001201001Caus, bcnmafiacommon.E001201001Msg, err)
		return cartNBrdNEntyV110, enc
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> Find(&cartNBrdNEntyV110)", cartNBrdNEntyV110)

	if len(cartNBrdNEntyV110.CartRegId) < 1 {
		// 카르텔 정보조회
		cart.CartNo = pCartNo
		crdValid = db.Limit(1).Find(&cart, &cart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110 --> Find(&cart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
			return cartNBrdNEntyV110, enc
		}
		if crdValid.RowsAffected < 1 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> Find(&cart) pCartNo", pCartNo)
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110 --> Find(&cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, nil)
			return cartNBrdNEntyV110, enc
		}
	}

	// 게시판 정보 조회
	if len(cartNBrdNEntyV110.CartBrdRegId) < 1 {
		crdValid = db.Select(`cb.cart_brd_reg_id
							, cb.cart_reg_id
							, cb.brd_typ_cd
							, cb.brd_no
							, cb.brd_nm
							, cb.brd_st_cd
							, cb.apnd_img_file_cnt
							, cb.apnd_video_file_cnt
							, cb.srt_seq
							, cb.rlse_yn
							`).
			Table(`(select * from cart where cart_no = ?) c`, pCartNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cb
						on cb.cart_reg_id = c.cart_reg_id`, pCartBrdNo).
			Limit(1).Find(&cartBrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110 --> Find(&cartBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
			return cartNBrdNEntyV110, enc
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> Find(&cartBrd)", cartBrd)
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201013, bcnmafiacommon.E001201013Caus, bcnmafiacommon.E001201013Msg, nil)
			return cartNBrdNEntyV110, enc
		}
	}

	// 카르텔 상태에 따른 오류 확인
	enc = getErrorMsgForCartStV110(pMmbInfo, cartNBrdNEntyV110.CartStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> getErrorMsgForCartStV110()", enc.Error())
		return cartNBrdNEntyV110, enc
	}

	// 공개 게시판은 가입상태 확인하지 않음
	if IsSameString(cartNBrdNEntyV110.RlseYn, bcnmafiacart.FlagN) {
		// 카르텔 회원여부 확인
		if len(cartNBrdNEntyV110.CartNtryStCd) < 1 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201006, bcnmafiacommon.E001201006Caus, bcnmafiacommon.E001201006Msg, nil)
		}

		// 카르텔 회원가입 정보의 상태에 따른 오류 확인
		enc = getErrorMsgForCartNtryStV110(db, pMmbInfo, cartNBrdNEntyV110.Wtddt, cartNBrdNEntyV110.CartNtryStCd)
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> getErrorMsgForCartNtryStV110()", enc.Error())
			return cartNBrdNEntyV110, enc
		}
	}

	// 게시판 상태에 따른 오류 확인
	enc = getErrorMsgForCartBrdStV110(pMmbInfo, cartNBrdNEntyV110.CartBrdRegId, cartNBrdNEntyV110.BrdStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> getErrorMsgForCartBrdStV110()", enc.Error())
		return cartNBrdNEntyV110, enc
	}

	return cartNBrdNEntyV110, enc
}

// getCartNBrdNEntryAfterCheckPostAuthV110
// @Summary : 카르텔, 게시판, 카르텔 가입정보를 조회하고 게시물에 대한 권한을 체크
// @Description : 회원의 게시물 권한 + 타인의 게시물 이동, 삭제 권한을 함께 체크.
// 등록 - 회원의 게시판 권한(cart_brd_auth_info.reg) 확인
// 수정 - 회원의 게시판 권한(cart_brd_auth_info.chg) 확인 + 자신의 글인지 확인. 타인의 글 수정 불가
// 삭제 - 회원의 게시판 권한(cart_brd_auth_info.del) 확인 + 자신의 글인지 확인. 타인의 글인 경우 회원의 게시판 관리자 권한(cart_brd_auth_info.admn_auth_yn) 확인
// 이동 - 회원의 게시판 권한(cart_brd_auth_info.mvg) 확인 + 회원의 게시판 관리자 권한(cart_brd_auth_info.admn_auth_yn) 확인
// 조회 - 회원의 게시판 권한(cart_brd_auth_info.inq) 확인
func getCartNBrdNEntryAfterCheckPostAuthV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pCartNo string, pCartBrdNo string, pAction string) (
	cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110, enc *utility.ErrNCode) {

	// 카르텔, 게시판, 카르텔 가입정보 조회
	cartNBrdNEntyV110, enc = getCartNBrdNEntryV110(db, pMmbInfo, pCartNo, pCartBrdNo)
	if enc != nil {
		return cartNBrdNEntyV110, enc
	}

	// 개설자이면 모든 권한을 가졌기 때문에 더 이상 권한 체크하지 않음.
	if strings.Compare(cartNBrdNEntyV110.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) == 0 {
		return
	}

	// 게시판 권한 확인 - 카르텔 회원등급이 관리자인 경우 관리자 권한으로 체크하고, 나머지는 게시판 권한으로 체크
	switch pAction {
	case bcnmafiacart.AuthTyAdm:
		// 값이 nil 인 경우 관리자가 아님. 관리자는 N 또는 Y의 값을 항상 가짐
		if len(cartNBrdNEntyV110.AdmnAuthYn) < 1 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
		}
		if strings.Compare(cartNBrdNEntyV110.AdmnAuthYn, bcnmafiacart.FlagN) == 0 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, nil)
		}
	case bcnmafiacart.AuthTyReg:
		if len(cartNBrdNEntyV110.Reg) < 1 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
		}
		if strings.Compare(cartNBrdNEntyV110.Reg, bcnmafiacart.FlagN) == 0 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201020, bcnmafiacommon.E001201020Caus, bcnmafiacommon.E001201020Msg, nil)
		}
	case bcnmafiacart.AuthTyInq:
		if len(cartNBrdNEntyV110.Inq) < 1 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
		}
		if strings.Compare(cartNBrdNEntyV110.Inq, bcnmafiacart.FlagN) == 0 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg, nil)
		}
	case bcnmafiacart.AuthTyChg:
		if len(cartNBrdNEntyV110.Chg) < 1 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
		}
		if strings.Compare(cartNBrdNEntyV110.Chg, bcnmafiacart.FlagN) == 0 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201022, bcnmafiacommon.E001201022Caus, bcnmafiacommon.E001201022Msg, nil)
		}
	case bcnmafiacart.AuthTyDel:
		// 관리자 권한이 우선시 되므로 관리 권한이 있다면 등급권한 무시됨. 그러므로 관리자 권한이 있다면 에러 없이 반환되며, 관리자 권한이 없다면 등급 권한을 체크함.
		if strings.Compare(cartNBrdNEntyV110.AdmnAuthYn, bcnmafiacart.FlagY) != 0 {
			if len(cartNBrdNEntyV110.Del) < 1 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			}
			if strings.Compare(cartNBrdNEntyV110.Del, bcnmafiacart.FlagN) == 0 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201023, bcnmafiacommon.E001201023Caus, bcnmafiacommon.E001201023Msg, nil)
			}
		}
	case bcnmafiacart.AuthTyMvg:
		if len(cartNBrdNEntyV110.Mvg) < 1 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
		}
		if strings.Compare(cartNBrdNEntyV110.Mvg, bcnmafiacart.FlagN) == 0 {
			return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201024, bcnmafiacommon.E001201024Caus, bcnmafiacommon.E001201024Msg, nil)
		}
	}

	return cartNBrdNEntyV110, enc
}

// getCartNBrdOrEntryForOpenPostComment
// @Summary : 댓글/공감을 위한 개방된 게시물용 카르텔, 게시판, 가입정보 조회
// @Description : 가입정보는 개방된 게시물이 아닌 경우(즉, 숏플, 마피아티비)에 조회됨
func getCartNBrdOrEntryForOpenPostComment(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pCartNo string, pCartBrdNo string, pAction string) (
	cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110, enc *utility.ErrNCode) {

	var cartNBrd bmlmafiacart.CartNBrd

	// getCartNBrd 후 게시판 종류에 따라 분기
	cartNBrd, enc = /*CART-17-006	게시물  이동  요청*/ getCartNBrd(db, *pMmbInfo, pCartNo, pCartBrdNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return
	}

	switch cartNBrd.BrdTypCd {
	case bcnmafiacart.CartBrdTypeShortPle, bcnmafiacart.CartBrdTypeVideo:
		// 모두 허용하므로 오류 반환이 없음
		_ = utility.RecastStruct(cartNBrd, &cartNBrdNEntyV110)
	default:

		// 카르텔, 게시판, 카르텔 가입정보 조회
		cartNBrdNEntyV110, enc = getCartNBrdNEntryV110(db, pMmbInfo, pCartNo, pCartBrdNo)
		if enc != nil {
			return
		}

		// 개설자이면 모든 권한을 가졌기 때문에 더 이상 권한 체크하지 않음.
		if strings.Compare(cartNBrdNEntyV110.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) == 0 {
			return
		}

		// 게시판 권한 확인 - 카르텔 회원등급이 관리자인 경우 관리자 권한으로 체크하고, 나머지는 게시판 권한으로 체크
		switch pAction {
		case bcnmafiacart.AuthTyAdm:
			// 값이 nil 인 경우 관리자가 아님. 관리자는 N 또는 Y의 값을 항상 가짐
			if len(cartNBrdNEntyV110.AdmnAuthYn) < 1 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			}
			if strings.Compare(cartNBrdNEntyV110.AdmnAuthYn, bcnmafiacart.FlagN) == 0 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, nil)
			}
		case bcnmafiacart.AuthTyReg:
			if len(cartNBrdNEntyV110.Reg) < 1 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			}
			if strings.Compare(cartNBrdNEntyV110.Reg, bcnmafiacart.FlagN) == 0 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201020, bcnmafiacommon.E001201020Caus, bcnmafiacommon.E001201020Msg, nil)
			}
		case bcnmafiacart.AuthTyInq:
			if len(cartNBrdNEntyV110.Inq) < 1 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			}
			if strings.Compare(cartNBrdNEntyV110.Inq, bcnmafiacart.FlagN) == 0 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg, nil)
			}
		case bcnmafiacart.AuthTyChg:
			if len(cartNBrdNEntyV110.Chg) < 1 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			}
			if strings.Compare(cartNBrdNEntyV110.Chg, bcnmafiacart.FlagN) == 0 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201022, bcnmafiacommon.E001201022Caus, bcnmafiacommon.E001201022Msg, nil)
			}
		case bcnmafiacart.AuthTyDel:
			// 관리자 권한이 우선시 되므로 관리 권한이 있다면 등급권한 무시됨. 그러므로 관리자 권한이 있다면 에러 없이 반환되며, 관리자 권한이 없다면 등급 권한을 체크함.
			if strings.Compare(cartNBrdNEntyV110.AdmnAuthYn, bcnmafiacart.FlagY) != 0 {
				if len(cartNBrdNEntyV110.Del) < 1 {
					return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
				}
				if strings.Compare(cartNBrdNEntyV110.Del, bcnmafiacart.FlagN) == 0 {
					return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201023, bcnmafiacommon.E001201023Caus, bcnmafiacommon.E001201023Msg, nil)
				}
			}
		case bcnmafiacart.AuthTyMvg:
			if len(cartNBrdNEntyV110.Mvg) < 1 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			}
			if strings.Compare(cartNBrdNEntyV110.Mvg, bcnmafiacart.FlagN) == 0 {
				return cartNBrdNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201024, bcnmafiacommon.E001201024Caus, bcnmafiacommon.E001201024Msg, nil)
			}
		}
	}

	return cartNBrdNEntyV110, enc
}

// getCartNBrdNEntryNAdmnInfo
// @Summary : 카르텔, 게시판, 카르텔 가입정보, 운영자정보 조회 후 특정 관리권한 체크
// @Description : 게시판 번호를 파라미터로 하기 때문에 게시판 번호를 요청으로 받는 곳에서 사용해야 함. 게시판 관리 권한 확인을 위하여 카르텔 권한정보를 조회함.
func getCartNBrdNEntryNAdmnInfo(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pCartNo string, pCartBrdNo string, pCartMngAuthTy string) (cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110, enc *utility.ErrNCode) {

	// 카르텔, 게시판, 카르텔 가입정보 조회
	cartNBrdNEntyV110, enc = getCartNBrdNEntryV110(db, pMmbInfo, pCartNo, pCartBrdNo)
	if enc != nil {
		return
	}

	// 개설자이면 모든 권한을 가졌기 때문에 더 이상 권한 체크하지 않음.
	if strings.Compare(cartNBrdNEntyV110.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) == 0 {
		return
	}

	// 운영자 임명 상태 확인
	if len(cartNBrdNEntyV110.AdminAppottStCd) < 1 || strings.Compare(cartNBrdNEntyV110.AdminAppottStCd, bcnmafiacart.AdminAppottStN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("운영자 임명상태코드 없음"))
		return
	}

	// 관리권한별 체크
	switch pCartMngAuthTy {
	case bcnmafiacart.CartMngAuthTyAll:
		if strings.Compare(cartNBrdNEntyV110.CartAllAuthYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 전체권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTyAdmn:
		if strings.Compare(cartNBrdNEntyV110.CartAdminMgntYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 운영자 관리 권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTyMmb:
		if strings.Compare(cartNBrdNEntyV110.CartMmbMgntYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 회원 관리 권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTyNotiMttr:
		if strings.Compare(cartNBrdNEntyV110.CartNotiMttrRegYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 공지사항 등록 권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTyBrdCre:
		if strings.Compare(cartNBrdNEntyV110.CartBrdCreYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 게시판 생성 권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTyMmbGrd:
		if strings.Compare(cartNBrdNEntyV110.CartMmbGrdMgntYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 맴버 등급 관리 권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTySscrpBrdCre:
		if strings.Compare(cartNBrdNEntyV110.CartSscrpBrdCreYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 구독 게시판 생성 권한 없음"))
			return
		}
	}

	return
}

// getCartNEntryNAdmnInfo
// @Summary : 카르텔, 카르텔가입정보, 운영자정보 조회 후 특정 관리권한 체크
// @Description :
func getCartNEntryNAdmnInfo(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pCartNo string, pCartMngAuthTy string) (
	cartNEntyV110 bmlmafiacart.CartNEntyV110, enc *utility.ErrNCode) {

	cartNEntyV110, enc = getCartNEntryWithCheckMemberV110(db, pMmbInfo, pCartNo)
	if enc != nil {
		return
	}

	// 개설자이면 모든 권한을 가졌기 때문에 더 이상 권한 체크하지 않음.
	if strings.Compare(cartNEntyV110.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) == 0 {
		return
	}

	// 운영자 임명 상태 확인
	if len(cartNEntyV110.AdminAppottStCd) < 1 || strings.Compare(cartNEntyV110.AdminAppottStCd, bcnmafiacart.AdminAppottStN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("운영자 임명상태코드 없음"))
		return
	}

	// 관리권한별 체크
	switch pCartMngAuthTy {
	case bcnmafiacart.CartMngAuthTyAll:
		if strings.Compare(cartNEntyV110.CartAllAuthYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 전체권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTyAdmn:
		if strings.Compare(cartNEntyV110.CartAdminMgntYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 운영자 관리 권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTyMmb:
		if strings.Compare(cartNEntyV110.CartMmbMgntYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 회원 관리 권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTyNotiMttr:
		if strings.Compare(cartNEntyV110.CartNotiMttrRegYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 공지사항 등록 권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTyBrdCre:
		if strings.Compare(cartNEntyV110.CartBrdCreYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 게시판 생성 권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTyMmbGrd:
		if strings.Compare(cartNEntyV110.CartMmbGrdMgntYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 맴버 등급 관리 권한 없음"))
			return
		}
	case bcnmafiacart.CartMngAuthTySscrpBrdCre:
		if strings.Compare(cartNEntyV110.CartSscrpBrdCreYn, bcnmafiacart.FlagN) == 0 {
			enc = enc.NewTxSuccess(pMmbInfo, "checkCartMngAuth", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, errors.New("카르텔 구독 게시판 생성 권한 없음"))
			return
		}
	}

	return
}

// getCartNEntryWithCheckMemberV110
// @Summary : 카르텔을 조회하면서 카르텔회원정보도 함께 조회한 후 카르텔 회원 상태에 따른 오류를 반환
// @Description :
func getCartNEntryWithCheckMemberV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pCartNo string) (cartNEntyV110 bmlmafiacart.CartNEntyV110, enc *utility.ErrNCode) {
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pCartNo)
	if enc != nil {
		return
	}

	// 카르텔 회원여부 확인
	if len(cartNEntyV110.CartNtryStCd) < 1 {
		return cartNEntyV110, enc.NewTxSuccess(pMmbInfo, "getCartNEntryWithCheckMemberV110 --> len(cartNEntyV110.CartNtryStCd) < 1", bcnmafiacommon.E001201006, bcnmafiacommon.E001201006Caus, bcnmafiacommon.E001201006Msg, nil)
	}

	// 카르텔 회원가입 정보의 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtryStV110(db, pMmbInfo, cartNEntyV110.Wtddt, cartNEntyV110.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryWithCheckMemberV110 --> getErrorMsgForCartNtryStV110()", enc.Error())
		return cartNEntyV110, enc
	}
	return
}

// getCartNEntryV110
// @Summary : 카르텔을 조회하면서 카르텔회원정보도 함께 조회
// @Description : 카르텔 가입여부 상관 없이 순수하게 카르텔과 카르텔가입정보 조회
func getCartNEntryV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pCartNo string) (cartNEntyV110 bmlmafiacart.CartNEntyV110, enc *utility.ErrNCode) {
	var (
		err error

		cart     dbmlmafiacart.Cart
		crdValid *gorm.DB
		srvrTime time.Time
	)

	// 회원의 가입상태 확인
	enc = checkJoined(db, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> checkJoined()", enc.Error())
		return cartNEntyV110, enc
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	crdValid = db.Select(`c.cart_reg_id
							, c.cart_no
							, c.cart_nm
							, c.cart_st_cd
							, c.cart_credt
							, c.pint_wdrw_comm_rt
							, c.cur_mmb_cnt
							, c.cart_destn
							, c.cncrn_sphr_cd
							, c.cart_lvl_cd
							, c.ntry_apv_yn
							, c.nft_crd_reg_id
							, mnci.mmb_reg_id
							, mnci.cart_mmb_grd_reg_id
							, mnci.cart_ntry_st_cd
							, mnci.ntry_reqdt
							, mnci.ntry_aprdt
							, mnci.stop_strdt
							, mnci.stop_enddt
							, mnci.stop_reledt
							, mnci.wtddt
							, mnci.cart_acqs_scor
							, mnci.noti_notc_yn
							, mnci.coment_notc_yn
							, mnci.vist_tcnt
							, mnci.nrst_vistdt
							, cmg.cart_mmb_dv_cd
							, cmg.cart_mmb_grd_no
							, cmg.cart_mmb_grd_nm
							, cmg.use_yn
							, cmg.base_auth_yn
							, cmg.auth_seq
							, cmg.nft_hold_qnt
							, cmg.scor
							, mncai.admin_appott_st_cd
							, mncai.admin_auth_regdt
							, mncai.admin_auth_dtdissl
							, mncai.cart_all_auth_yn
							, mncai.cart_admin_mgnt_yn
							, mncai.cart_mmb_mgnt_yn
							, mncai.cart_noti_mttr_reg_yn
							, mncai.cart_brd_cre_yn
							, mncai.cart_mmb_grd_mgnt_yn
							, mi.mmb_no
							, mi.mmb_st_cd
							, mi.wtddt						MmbWtddt
							, a.sscrp_plan_reg_id
							, a.sscrp_plan_no
							, a.sscrp_plan_nm
							, a.sscrp_plan_destn
							, a.sscrp_plan_lvl
							, a.sscrp_plan_st_cd
							, a.sscrp_mms_cnt
							, a.sscrp_amt
							, a.mmb_sscrp_st_cd
							, a.strdt
							, a.enddt
							, a.sscrp_plan_chg_cd
							`).
		Table(`(select * from cart where cart_no = ?) c`, pCartNo).
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from cart_mmb_grd where use_yn = ?) cmg
                    on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? or mmb_no = ? and (mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?)) mi
					on mi.mmb_reg_id = mnci.mmb_reg_id`,
			pMmbInfo.MmbRegId, pMmbInfo.MmbNo, bcnmafiamem.StepAllCompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		Joins(`left join (select * from mmb_ntry_cart_admin_info where mmb_reg_id = ? and admin_appott_st_cd = ?) mncai
					on mncai.cart_reg_id = c.cart_reg_id
					and mncai.mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.AdminAppottStY).
		// 회원구독플랜
		Joins(`left join (select
								c.cart_reg_id
								, msp.mmb_reg_id
								, sp.sscrp_plan_reg_id
								, sp.sscrp_plan_no
								, sp.sscrp_plan_nm
								, sp.sscrp_plan_destn
								, sp.sscrp_plan_lvl
								, sp.sscrp_plan_st_cd
								, sp.sscrp_mms_cnt
								, sp.sscrp_amt
								, msp.mmb_sscrp_st_cd
								, msp.strdt
								, msp.enddt
								, msp.sscrp_plan_chg_cd
								from (select * from cart where cart_no = ?) c
								inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
										on sp.cart_reg_id = c.cart_reg_id
								inner join (select * from mmb_sscrp_plan
												where mmb_reg_id = ? and mmb_sscrp_st_cd = ? and
                                              			(date_format(strdt, ?) < date_format(?, ?) and
														date_format(enddt, ?) > date_format(?, ?))) msp
										on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id) a
					on a.mmb_reg_id = mi.mmb_reg_id
						and a.cart_reg_id = c.cart_reg_id`,
			pCartNo, bcnmafiacart.SscrpPlanStSale, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, srvrTime, bcnmafiacart.DBDateTimeFormat,
			bcnmafiacart.DBDateTimeFormat, srvrTime, bcnmafiacart.DBDateTimeFormat)
	crdValid = crdValid.Find(&cartNEntyV110)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return cartNEntyV110, enc
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryV110 --> Find(&cartNEntyV110)", cartNEntyV110)
	// 카르텔만 조회
	// 카르텔 등록아이디가 조회되지 않았다면, 요청한 카르텔이 존재하는지 확인
	if len(cartNEntyV110.CartRegId) < 1 {
		cart.CartNo = pCartNo
		crdValid = db.Limit(1).Find(&cart, &cart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
			return cartNEntyV110, enc
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110 --> Find(&cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, nil)
			return cartNEntyV110, enc
		}
	}

	// 카르텔 상태에 따른 오류 확인
	if enc = getErrorMsgForCartStV110(pMmbInfo, cartNEntyV110.CartStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> getErrorMsgForCartStV110()", enc.Error())
		return cartNEntyV110, enc
	}

	return cartNEntyV110, enc
}

// getErrorMsgForCartSt
// @Summary : 카르텔의 상태에 따른 오류 메시지
// @Description : 이미 카르텔이 정상적으로 존재할 때 호출되어야 하는 함수. 카르텔 상태 오류 - 카르텔 상태가 없는 경우는 이 함수 사용할 수 없음
func getErrorMsgForCartStV110(pMmbInfo *bmlmafiamem.MmbInfo, pCartStCd string) (enc *utility.ErrNCode) {
	// 카르텔의 상태
	switch pCartStCd {
	case bcnmafiacart.CartReg:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartSt", bcnmafiacommon.E001201003, bcnmafiacommon.E001201003Caus, bcnmafiacommon.E001201003Msg, nil)
	case bcnmafiacart.CartSuspend:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartSt", bcnmafiacommon.E001201004, bcnmafiacommon.E001201004Caus, bcnmafiacommon.E001201004Msg, nil)
	case bcnmafiacart.CartLockOut:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartSt", bcnmafiacommon.E001201005, bcnmafiacommon.E001201005Caus, bcnmafiacommon.E001201005Msg, nil)
	case bcnmafiacart.CartUsing:
	}

	return enc
}

// getErrorMsgForCartNtryStV110
// @Summary : 카르텔 가입정보의 가입상태 및 승인여부에 따른 오류 메시지
// @Description : 카르텔 가입상태코드가 존재할 때에만 호출되어야 함.
func getErrorMsgForCartNtryStV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, wtddt *sql.NullTime, pCartNtryStCd string) (enc *utility.ErrNCode) {
	// 카르텔 가입상태코드
	switch pCartNtryStCd {
	case bcnmafiacart.CartNtryStJoinReq:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201007, bcnmafiacommon.E001201007Caus, bcnmafiacommon.E001201007Msg, nil)
	case bcnmafiacart.CartNtryStJoinReview:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201008, bcnmafiacommon.E001201008Caus, bcnmafiacommon.E001201008Msg, nil)
	case bcnmafiacart.CartNtryStJoinReject:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201009, bcnmafiacommon.E001201009Caus, bcnmafiacommon.E001201009Msg, nil)
	case bcnmafiacart.CartNtryStSuspended:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201010, bcnmafiacommon.E001201010Caus, bcnmafiacommon.E001201010Msg, nil)
	case bcnmafiacart.CartNtryStWithdrawal:
		// 탈퇴 7일 경과하지 않았을 때
		if wtddt.Valid {
			if !nowIsAfterDays(db, wtddt.Time, 7) {
				return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201011, bcnmafiacommon.E001201011Caus,
					bcnmafiacommon.E001201011Msg, errors.New("탈퇴일 : "+wtddt.Time.String()+", "+getKoreanDateString(wtddt.Time)))
			}
		}
		// 탈퇴 7일 경과 후 재가입 가능 안내
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201006, bcnmafiacommon.E001201006Caus, bcnmafiacommon.E001201006Msg, errors.New("카르텔 탈퇴 7일 이후 회원"))
	case bcnmafiacart.CartNtryStBanned:
		// 탈퇴 7일 경과하지 않았을 때
		if wtddt.Valid {
			if !nowIsAfterDays(db, wtddt.Time, 7) {
				return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201011, bcnmafiacommon.E001201011Caus,
					bcnmafiacommon.E001201011Msg, errors.New("탈퇴일 : "+wtddt.Time.String()+", "+getKoreanDateString(wtddt.Time)))
			}
		}
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201006, bcnmafiacommon.E001201006Caus, bcnmafiacommon.E001201006Msg, errors.New("카르텔 강제탈퇴 7일 이후 회원"))
	case bcnmafiacart.CartNtryStJoined:
	}

	return enc
}

// getErrorMsgForCartPostStV110 게시판 상태에 따른 오류 메시지
func getErrorMsgForCartBrdStV110(pMmbInfo *bmlmafiamem.MmbInfo, pBrdRegId string, pBrdStCd string) (enc *utility.ErrNCode) {
	if len(pBrdRegId) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartBrdSt", bcnmafiacommon.E001201013, bcnmafiacommon.E001201013Caus, bcnmafiacommon.E001201013Msg, nil)
	}

	switch pBrdStCd {
	case bcnmafiacart.CartBrdReg:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartBrdSt", bcnmafiacommon.E001201014, bcnmafiacommon.E001201014Caus, bcnmafiacommon.E001201014Msg, nil)
	case bcnmafiacart.CartBrdUnused:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartBrdSt", bcnmafiacommon.E001201015, bcnmafiacommon.E001201015Caus, bcnmafiacommon.E001201015Msg, nil)
	}

	return enc
}

// getErrorMsgForCartPostStV110 게시물 상태에 따른 오류 메시지
func getErrorMsgForCartPostStV110(pMmbInfo *bmlmafiamem.MmbInfo, pPostRegId string, pPostStCd string) (enc *utility.ErrNCode) {
	if len(pPostRegId) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartPostSt", bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg, nil)
	}

	switch pPostStCd {
	case bcnmafiacart.CartPostConvertingMedia:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartPostSt", bcnmafiacommon.E001201017, bcnmafiacommon.E001201017Caus, bcnmafiacommon.E001201017Msg, nil)
	case bcnmafiacart.CartPostDeleted:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartPostSt", bcnmafiacommon.E001201018, bcnmafiacommon.E001201018Caus, bcnmafiacommon.E001201018Msg, nil)
	case bcnmafiacart.CartPostFailedConvertMedia:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartPostSt", bcnmafiacommon.E001201184, bcnmafiacommon.E001201184Caus, bcnmafiacommon.E001201184Msg, nil)
	case bcnmafiacart.CartPostReged:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartPostSt", bcnmafiacommon.E001201187, bcnmafiacommon.E001201187Caus, bcnmafiacommon.E001201187Msg, nil)
	}

	return enc
}

// CartMainUnfySrchV110
// @Summary : CART-01-001	카르텔  메인  통합  검색
// @Description : 권한확인 필요 없음
func CartMainUnfySrchV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMainUnfySrchReq) (bmlmafiacart.CartMainUnfySrchReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartMainUnfySrchReply
	)

	return reply, true, "", ""
}

// CartMainUnfySrchV120
// @Summary : CART-01-001	카르텔  메인  통합  검색
// @Description : 권한확인 필요 없음
func CartMainUnfySrchV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMainUnfySrchReq) (bmlmafiacart.CartMainUnfySrchReplyV120, bool, string, string) {
	var (
		reply  bmlmafiacart.CartMainUnfySrchReplyV120
		users  []bmlmafiacart.UsrSrchRsltForCartMainUnfySrch
		carts  []bmlmafiacart.CartsForCartMainUnfySrchV120
		err    error
		enc    *utility.ErrNCode
		escStr = bcnmafiacart.EscStr
		subQ   *gorm.DB
	)
	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 핀번호설정완료된 회원만 조회
	err = db.Select(`mi.mmb_no				MmbNo
						, mi.nick					Nick
						, mmb_prof_img.file_logic_path	ProfNftCrdImgUrl
						`).
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ? escape ?) mi`,
			bcnmafiamem.StepAllCompl, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                	on mmb_prof_img.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		Order(`mi.nick asc`).
		Find(&users).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch --> Find(&users) pRequest.Srchw", pRequest.Srchw)
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Find(&users)", bcnmafiacommon.E001201026, bcnmafiacommon.E001201026Caus, bcnmafiacommon.E001201026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch -->  --> Find(&users) mmbInfo", users)

	reply.UsrSrchRslt = users

	if len(reply.UsrSrchRslt) < 1 || reply.UsrSrchRslt == nil {
		reply.UsrSrchRslt = []bmlmafiacart.UsrSrchRsltForCartMainUnfySrch{}
	}

	// 카르텔 구독 플랜 및 요청자의 구독 플랜 정보 조회
	subQ = db.Select(`msp.sscrp_plan_reg_id
							, msp.mmb_reg_id
							, sp.cart_reg_id
							, sp.sscrp_plan_no
							, sp.sscrp_plan_nm
							, sp.sscrp_plan_lvl
							, sp.sscrp_plan_st_cd
							, msp.mmb_sscrp_st_cd
							, msp.strdt
							, msp.enddt`).
		Table(`(select * from sscrp_plan where sscrp_plan_st_cd = ?) sp`, bcnmafiacart.SscrpPlanStSale).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
                                        on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id
						`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

	// 운영중인 카르텔만 조회
	err = db.Select(`cart.cart_reg_id
						, cart.cart_no                            CartNo
						, cart.cart_nm                            CartNm
						, cart_img.img_logic_path                 CartImgUrl
						, count(cp.cart_post_reg_id)       AllAtclCnt
						, count(cp_new.cart_post_reg_id)   NpotCnt
						, if(mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, "", mnci.cart_ntry_st_cd) 	CartNtryStCd
						, if(isnull(a.sscrp_plan_reg_id), ?, ?) MmbCartSscrpYn
						, a.sscrp_plan_no                           SscrpPlanNo
						, a.sscrp_plan_nm                           SscrpPlanNm
						, a.sscrp_plan_lvl                          SscrpPlanLvl
						, a.sscrp_plan_st_cd                        SscrpPlanStCd
						, a.mmb_sscrp_st_cd                         MmbSscrpStCd
						, a.strdt                                   MmbSscrpStrdt
						, a.enddt                                   MmbSscrpEnddt
						`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		Table(`(select * from cart where cart_st_cd = ? and cart_nm like ? escape ?) cart`,
			bcnmafiacart.CartUsing, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		// 요청자의 각 카르텔의 가입상태코드
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		// 카르텔 이미지
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`, string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 사용중인 게시판
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cb
					on cb.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 카르텔 게시물 수를 위한 게시중인 게시물
		Joins(`left join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		//카르텔 신규 게시물 수를 위한 오늘 게시된 게시물
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cp_new
					on cp_new.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Joins(`left join (?) a
					on mnci.mmb_reg_id = a.mmb_reg_id
                       and a.cart_reg_id = cart.cart_reg_id`, subQ).
		Group(`cart.cart_reg_id, cart.cart_no, cart.cart_nm, cart_img.img_logic_path, mnci.cart_ntry_st_cd`).
		Order(`NpotCnt desc, AllAtclCnt desc, cart.cur_mmb_cnt desc, cart.regdt desc`).
		Scan(&carts).Error
	if err != nil {
		// enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Scan(&carts)", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Scan(&carts)", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch --> Scan(&carts)", carts)

	_ = utility.RecastStruct(carts, &reply.CartSrchRslt)

	if len(reply.CartSrchRslt) < 1 || reply.CartSrchRslt == nil {
		reply.CartSrchRslt = make([]bmlmafiacart.CartSrchRsltForCartMainUnfySrchV120, 0)
	}

	return reply, true, "", ""
}

// AllMmbListSrchV110
// @Summary : CART-01-002	전체  회원  목록  검색
// @Description : 권한확인 필요 없음
// TODO: 차단 회원도 검색되어야 하는가?
func AllMmbListSrchV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllMmbListSrchReq) (bmlmafiacart.AllMmbListSrchReply, bool, string, string) {
	var (
		reply  bmlmafiacart.AllMmbListSrchReply
		mmbs   []bmlmafiacart.MmbForAllMmbListSrch
		err    error
		enc    *utility.ErrNCode
		escStr = bcnmafiacart.EscStr
	)
	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mi.nick asc`)).
		Select(`mi.mmb_no				MmbNo
					, mi.nick					Nick
					, mmb_prof_img.file_logic_path	ProfNftCrdImgUrl
					`).
		// 핀번호설정까지 완료된 정상가입회원 조건
		// TODO: 정지, 휴면인 회원도 조회되어야 하는지?
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ? escape ?) mi`,
			bcnmafiamem.StepAllCompl, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                	on mmb_prof_img.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		// 차단한 회원
		// Joins(`left join mmb_blk mb on mb.mmb_reg_id = mi.mmb_reg_id`).
		Find(&mmbs).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch", bcnmafiacommon.E001201026, bcnmafiacommon.E001201026Caus, bcnmafiacommon.E001201026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "AllMmbListSrch --> Find(&mmbs)", mmbs)

	reply.MmbList = mmbs

	if len(reply.MmbList) < 1 || reply.MmbList == nil {
		reply.MmbList = make([]bmlmafiacart.MmbForAllMmbListSrch, 0)
	}

	return reply, true, "", ""
}

// AllCartListInqV110
// @Summary : CART-01-003	전체  카르텔  목록  조회
// @Description : 권한확인 필요 없음
func AllCartListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllCartListInqReq) (bmlmafiacart.AllCartListInqReply, bool, string, string) {
	var (
		reply bmlmafiacart.AllCartListInqReply
	)

	return reply, true, "", ""
}

// AllCartListInqV120
// @Summary : CART-01-003	전체  카르텔  목록  조회
// @Description : 권한확인 필요 없음
func AllCartListInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllCartListInqReq) (bmlmafiacart.AllCartListInqReplyV120, bool, string, string) {
	var (
		reply          bmlmafiacart.AllCartListInqReplyV120
		carts          []bmlmafiacart.CartsForCartMainUnfySrchV120
		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		escStr         = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 구독 플랜 및 요청자의 구독 플랜 정보 조회
	subQ = db.Select(`msp.sscrp_plan_reg_id
							, msp.mmb_reg_id
							, sp.cart_reg_id
							, sp.sscrp_plan_no
							, sp.sscrp_plan_nm
							, sp.sscrp_plan_lvl
							, sp.sscrp_plan_st_cd
							, msp.mmb_sscrp_st_cd
							, msp.strdt
							, msp.enddt`).
		Table(`(select * from sscrp_plan where sscrp_plan_st_cd = ?) sp`, bcnmafiacart.SscrpPlanStSale).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
                                        on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id
						`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

	crdValid = db.Select(`distinct c.cart_reg_id
                    , c.cart_no
                    , c.cart_nm
                    , c.cur_mmb_cnt
                    , c.regdt
                    , ci.img_logic_path
					, mnci.mmb_reg_id
                    , mnci.cart_ntry_st_cd`).
		// 카르텔상태 : 운영중
		Table(`(select * from cart where cart_st_cd = ? and cart_nm like ? escape ?) c`,
			bcnmafiacart.CartUsing, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) ci
                         on ci.cart_reg_id = c.cart_reg_id`, string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 요청자의 카르텔 가입상태
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
                         on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId)

	// 카르텔만 조회.
	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `AllAtclCnt desc, NpotCnt desc, cart_reg_id desc`)).
		Select(`a.cart_reg_id
				, a.cart_no                                                                 CartNo
				, a.cart_nm                                                                 CartNm
				, a.img_logic_path                                                          CartImgUrl
				, count(cp.cart_post_reg_id)                                                AllAtclCnt
				, count(cpn.cart_post_reg_id)                                               NpotCnt
				, if(a.cart_ntry_st_cd = ? || a.cart_ntry_st_cd = ?, '', a.cart_ntry_st_cd) CartNtryStCd
				, if(isnull(b.sscrp_plan_reg_id), ?, ?) MmbCartSscrpYn
				, b.sscrp_plan_no                           SscrpPlanNo
				, b.sscrp_plan_nm                           SscrpPlanNm
				, b.sscrp_plan_lvl                          SscrpPlanLvl
				, b.sscrp_plan_st_cd                        SscrpPlanStCd
				, b.mmb_sscrp_st_cd                         MmbSscrpStCd
				, b.strdt                                   MmbSscrpStrdt
				, b.enddt                                   MmbSscrpEnddt
				`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔상태 : 운영중
		Table(`(?) a`,
			crdValid).
		// 게시판 : 사용중
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cb
					on cb.cart_reg_id = a.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 게시물 : 게시중
		Joins(`left join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시중인 새글수
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cpn
					on cpn.cart_brd_reg_id = cb.cart_brd_reg_id
					and cpn.cart_post_reg_id = cp.cart_post_reg_id`, bcnmafiacart.CartPosting).
		Joins(`left join (?) b
					on a.mmb_reg_id = b.mmb_reg_id
                       and b.cart_reg_id = a.cart_reg_id`, subQ).
		Group(`a.cart_reg_id, a.cart_no, a.cart_nm`).
		Scan(&carts).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "AllCartListInq --> Scan(&carts) pRequest.Srchw", pRequest.Srchw)
		enc = enc.NewTxSuccess(pMmbInfo, "AllCartListInq", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch --> Scan(&carts)", carts)

	_ = utility.RecastStruct(carts, &reply.CartList)

	if len(reply.CartList) < 1 || reply.CartList == nil {
		reply.CartList = make([]bmlmafiacart.CartForAllCartListInqV120, 0)
	}

	return reply, true, "", ""
}

// CartUnfySrchV110
// @Summary : CART-02-001	카르텔  통합  검색
// @Description :
func CartUnfySrchV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartUnfySrchReq) (bmlmafiacart.CartUnfySrchReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.CartUnfySrchReplyV110
	)

	return reply, true, "", ""
}

// CartUnfySrchV120
// @Summary : CART-02-001	카르텔  통합  검색
// @Description :
func CartUnfySrchV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartUnfySrchReq) (bmlmafiacart.CartUnfySrchReplyV120, bool, string, string) {
	var (
		reply         bmlmafiacart.CartUnfySrchReplyV120
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		users         []bmlmafiacart.UsrSrchRsltForCartUnfySrch
		postNPlans    []bmlmafiacart.CartPostNFileForCartUnfySrchV120
		postFiles     []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, postQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ       *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> cartNEntyV110", cartNEntyV110)

	// 카르텔 회원 검색. 회원의 상태 : 회원등록완료, 카르텔 가입상태 : 참여중, 카르텔 상태 : 운영중
	err = db.Select(`mi.mmb_no			MmbNo
					, mi.nick				Nick
					, nci.file_logic_path	ProfNftCrdImgUrl
					`).
		// 카르텔 운영중
		Table(`(select * from cart where cart_st_cd = ? and cart.cart_no = ?) c`, bcnmafiacart.CartUsing, pRequest.CartNo).
		// 카르텔가입상태 참여중
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartNtryStJoined).
		// TODO: 정지, 휴면 회원도 조회되어야 하는지?
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ? and nick like ? escape ?) mi
					on mnci.mmb_reg_id = mi.mmb_reg_id`, bcnmafiamem.StepAllCompl, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		// 회원 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
					on nci.mmb_reg_id = mi.mmb_reg_id`, string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		Order(`mi.nick asc`).
		Find(&users).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartUnfySrch --> Find(&users)", bcnmafiacommon.E001201026, bcnmafiacommon.E001201026Caus, bcnmafiacommon.E001201026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> Find(&users)", users)

	reply.UsrSrchRslt = users

	if len(reply.UsrSrchRslt) < 1 || reply.UsrSrchRslt == nil {
		reply.UsrSrchRslt = make([]bmlmafiacart.UsrSrchRsltForCartUnfySrch, 0)
	}

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	// 개설자이면 구독중으로, 운영권한이 설정된 경우 운영자도 함께 구독중으로 설정되어야 함. 프론트의 요청사항임.
	// 카르텔 게시물 검색. 카르텔 상태 : 운영중, 게시판 상태 : 사용중, 게시물을 게시한 사람의 상태는 체크하지 않음
	postQ = db.
		Select(`c.cart_reg_id
				   , cp.cart_post_reg_id
				   , mi.nick
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
				   , cp.title
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(cb.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(cp.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, cp.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, cp.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt 
				   , mi.mmb_reg_id
				   , mi.mmb_no
				   , mpi.file_logic_path
				   , mi.mmb_st_cd
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
           			, ? admn_auth_yn
				   , cp.sscrp_post_inq_yn
				   , cp.sscrp_coment_inq_yn
					, ? MmbPostSscrpYn
					, '' SscrpPlanNo
					, '' SscrpPlanNm
					, 0 SscrpPlanLvl
					, '' SscrpPlanStCd
					, '' MmbSscrpStCd
					, ? MmbSscrpStrdt
					, ? MmbSscrpEnddt`,
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 관리권한여부
			bcnmafiacart.FlagN,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil).
		// 카르텔 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ? and cart_no = ?) c`, cartNEntyV110.CartRegId, bcnmafiacart.CartUsing, pRequest.CartNo).
		// 게시판 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join mmb_info mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
					on mpi.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = cp.mmb_reg_id`, pMmbInfo.MmbRegId)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		postQ = postQ.
			Select(`c.cart_reg_id
				   , cp.cart_post_reg_id
				   , mi.nick
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
				   , cp.title
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(cb.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, cp.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(cp.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, cp.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, cp.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, cp.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
				   , mi.mmb_reg_id
				   , mi.mmb_no
				   , mpi.file_logic_path
				   , mi.mmb_st_cd
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
           			, cbai.admn_auth_yn
				   , cp.sscrp_post_inq_yn
				   , cp.sscrp_coment_inq_yn
					, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
					, pp.sscrp_plan_no                           SscrpPlanNo
					, pp.sscrp_plan_nm                           SscrpPlanNm
					, pp.sscrp_plan_lvl                          SscrpPlanLvl
					, pp.sscrp_plan_st_cd                        SscrpPlanStCd
					, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
					, pp.strdt                                   MmbSscrpStrdt
					, pp.enddt                                   MmbSscrpEnddt`,
				bcnmafiacart.FlagN, bcnmafiacart.FlagY,
				// 구독게시판
				bcnmafiacart.CartBrdTypeSscrp,
				// 구독게시글 내용 공개
				bcnmafiacart.FlagY,
				// 요청자가 운영자, 개설자 인지 여부
				bcnmafiacart.FlagY,
				// 플랜구독자가 아니면 구독멘트
				bcnmafiacart.SscrpPostNeedJoinPlan,
				// 차단된 게시물 안내
				bcnmafiacart.BlkPost,
				// 구독게시판이 아니면 항상 빈값
				bcnmafiacart.CartBrdTypeSscrp,
				// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
				bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
			//		on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
			//		and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
			// 카르텔 회원 등급 : 사용중
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
			// 게시물에 대한 나의 구독
			Joins(`left join (?) pp
					on pp.cart_reg_id = c.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ)
	}
	postQ = postQ.
		Where(`cp.title like ? escape ? or cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Order(`cp.regdt desc`)

	crdValid = db.
		Select(`a.cart_post_reg_id                                                   				CartPostRegId
					 , a.file_logic_path                                                    				ProfNftCrdImgUrl
					 , a.Nick                                                               				Nick
					 , a.brd_no                                                             				BrdNo
					 , a.brd_typ_cd                                                         				BrdTypCd
					 , a.bltn_no                                                            				BltnNo
					 , a.mmb_no                                                             				PostMmbNo
					 , a.mmb_st_cd                                                          				PostMmbStCd
					 , a.title
					 , a.BlkMmbYn
					 , a.Ctt
					 , mps.sympty_icon_cd                                                   				SymptyIconCd
					 , mps_post.cnt                                                         				SymptyCnt
					 , a.coment_tot_cnt                                                     				ComentCnt
					 , a.Regdt                                                              				Regdt
					 , a.vot_yn                                                             				VotYn
					 , if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))      								MmbVotStCd
					 , if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))             						MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
					 , a.file_apnd_yn                                                       				FileApndYn
					 , a.BlockDate
				   , a.sscrp_post_inq_yn 	BdyRlseYn
				   , a.sscrp_coment_inq_yn 	ComentRlseYn
					, a.MmbPostSscrpYn MmbPostSscrpYn
					, a.SscrpPlanNo SscrpPlanNo
					, a.SscrpPlanNm SscrpPlanNm
					, a.SscrpPlanLvl SscrpPlanLvl
					, a.SscrpPlanStCd SscrpPlanStCd
					, a.MmbSscrpStCd MmbSscrpStCd
					, a.MmbSscrpStrdt MmbSscrpStrdt
					, a.MmbSscrpEnddt MmbSscrpEnddt
					`,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm).
		Table(`(?) a`, postQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = a.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		Order(`a.regdt desc`)
	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> Scan(&postsNFiles) pRequest.CartNo", pRequest.CartNo, "pRequest.Srchw", pRequest.Srchw, "pMmbInfo.MmbRegId", pMmbInfo.MmbRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "CartUnfySrch --> Scan(&postsNFiles)", bcnmafiacommon.E001201028, bcnmafiacommon.E001201028Caus, bcnmafiacommon.E001201028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> Scan(&postsNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.CartPostSrchRslt)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.CartPostSrchRslt {
					if reply.CartPostSrchRslt[i].PostFileList == nil {
						reply.CartPostSrchRslt[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.CartPostSrchRslt[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.CartPostSrchRslt) < 1 || reply.CartPostSrchRslt == nil {
		reply.CartPostSrchRslt = make([]bmlmafiacart.CartPostSrchRsltForCartUnfySrchV120, 0)
	}

	return reply, true, "", ""
}

// CartMmbSrchV110
// @Summary : CART-02-002	카르텔  회원  검색
// @Description :
func CartMmbSrchV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMmbSrchReq) (bmlmafiacart.CartMmbSrchReplyV110, bool, string, string) {
	var (
		reply         bmlmafiacart.CartMmbSrchReplyV110
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		cartMmbs      []bmlmafiacart.MmbForCartMmbSrchV110
		err           error
		enc           *utility.ErrNCode
		escStr        = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 맴버 여부 확인
	cartNEntyV110, enc = getCartNEntryWithCheckMemberV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbSrch --> getCartNEntryV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbSrch --> cartNEntyV110", cartNEntyV110)

	// 카르텔 회원 검색.
	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mi.nick asc`)).
		Select(`mi.mmb_no 					MmbNo
					, mi.nick 					Nick
					, mmb_prof_img.file_logic_path 		ProfNftCrdImgUrl
					, cmg.cart_mmb_grd_no 				CartMmbGrdNo
					, cmg.cart_mmb_grd_nm 				CartMmbGrdNm
					`).
		Table(`(select * from mmb_info where mmb_st_cd in (?, ?, ?)) mi`, bcnmafiamem.StepAllCompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		// 카르텔가입상태 : 활동중
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_ntry_st_cd = ?) mnci
					on mnci.mmb_reg_id = mi.mmb_reg_id`, bcnmafiacart.CartNtryStJoined).
		// 카르텔 상태 : 운영중
		Joins(`inner join (select * from cart where cart.cart_no = ? and cart_st_cd = ?) cart
	    			on cart.cart_reg_id = mnci.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`inner join cart_mmb_grd cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id
					and cmg.use_yn = ?`, bcnmafiacart.FlagY).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                	on mmb_prof_img.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		Where(`mi.nick like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Scan(&cartMmbs).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbSrch --> Scan(&cartMmbs) pRequest.Srchw", pRequest.Srchw)
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbSrch --> Scan(&cartMmbs)", bcnmafiacommon.E001201026, bcnmafiacommon.E001201026Caus, bcnmafiacommon.E001201026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbSrch --> Scan(&cartMmbs)", cartMmbs)

	reply.MmbList = cartMmbs

	if len(reply.MmbList) < 1 || reply.MmbList == nil {
		reply.MmbList = make([]bmlmafiacart.MmbForCartMmbSrchV110, 0)
	}

	return reply, true, "", ""
}

// CartPostSrchV110
// @Summary : CART-02-003	카르텔  게시물  검색
// @Description :
func CartPostSrchV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartPostSrchReq) (bmlmafiacart.CartPostSrchReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.CartPostSrchReplyV110
	)

	return reply, true, "", ""
}

// CartPostSrchV120
// @Summary : CART-02-003	카르텔  게시물  검색
// @Description :
func CartPostSrchV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartPostSrchReq) (bmlmafiacart.CartPostSrchReplyV120, bool, string, string) {
	var (
		reply         bmlmafiacart.CartPostSrchReplyV120
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		postNPlans    []bmlmafiacart.PostNFileForCartPostSrchV120
		postFiles     []bmlmafiacart.PostFileForPostInfoInqV120
		err           error
		enc           *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ      *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartPostSrch --> cartNEntyV110", cartNEntyV110)

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		Select(`cart.cart_reg_id
				   , cp.cart_post_reg_id
				   , cb.cart_brd_reg_id
				   , cb.brd_typ_cd
				   , cb.brd_no
				   , cp.mmb_reg_id
				   , cp.bltn_no
				   , cp.title
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(cb.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(cp.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, cp.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, cp.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt 
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
				   , mi.mmb_no
				   , mi.mmb_st_cd
				   , mi.nick
				   , mmb_prof_img.file_logic_path
					, cp.sscrp_post_inq_yn
					, cp.sscrp_coment_inq_yn
					, ?																	AdminAuthYn
					, ? MmbPostSscrpYn
					, '' SscrpPlanNo
					, '' SscrpPlanNm
					, 0 SscrpPlanLvl
					, '' SscrpPlanStCd
					, '' MmbSscrpStCd
					, ? MmbSscrpStrdt
					, ? MmbSscrpEnddt
					`,
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 관리권한여부
			bcnmafiacart.FlagN,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil).
		Table(`(select cart_reg_id from cart where cart.cart_no = ?) cart`, pRequest.CartNo).
		// 게시판 : 사용중
		Joins(`inner join (select * from cart_brd where brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join mmb_info mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select mmb_reg_id, img_resol_cd, file_logic_path from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
						on mmb_prof_img.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = cp.mmb_reg_id`, pMmbInfo.MmbRegId)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Select(`cart.cart_reg_id
				   , cp.cart_post_reg_id
				   , cb.cart_brd_reg_id
				   , cb.brd_typ_cd
				   , cb.brd_no
				   , cp.mmb_reg_id
				   , cp.bltn_no
				   , cp.title
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(cb.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, cp.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(cp.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, cp.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, cp.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, cp.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
				   , mi.mmb_no
				   , mi.mmb_st_cd
				   , mi.nick
				   , mmb_prof_img.file_logic_path
				   , cp.sscrp_post_inq_yn
				   , cp.sscrp_coment_inq_yn
						, cbai.admn_auth_yn																	AdminAuthYn
					, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
					, pp.sscrp_plan_no                           SscrpPlanNo
					, pp.sscrp_plan_nm                           SscrpPlanNm
					, pp.sscrp_plan_lvl                          SscrpPlanLvl
					, pp.sscrp_plan_st_cd                        SscrpPlanStCd
					, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
					, pp.strdt                                   MmbSscrpStrdt
					, pp.enddt                                   MmbSscrpEnddt
					`,
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독게시글 내용 공개
			bcnmafiacart.FlagY,
			// 요청자가 운영자, 개설자 인지 여부
			bcnmafiacart.FlagY,
			// 플랜구독자가 아니면 구독멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 차단된 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 카르텔 회원 등급 : 사용중
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
			// 게시물에 대한 나의 구독
			Joins(`left join (?) pp
					on pp.cart_reg_id = cart.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ)
	}

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               CartPostRegId
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.brd_no                                                                         BrdNo
					 , a.bltn_no                                                                        BltnNo
					 , a.mmb_no                                                                         MmbNo
					 , a.mmb_st_cd                                                                      MmbStCd
					 , a.file_logic_path                                                                ProfNftCrdImgUrl
					 , a.nick                                                                           Nick
					 , a.title
					 , a.BlkMmbYn
					 , a.Ctt
					 , mps.sympty_icon_cd                                                               SymptyIconCd
					 , mps_post.cnt                                                                     SymptyCnt
					 , a.coment_tot_cnt                                                                 ComentCnt
					 , a.Regdt                                                                          Regdt
					 , a.vot_yn                                                                         VotYn
					 , if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))                  				MmbVotStCd
					 , if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))                         		MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd) 		VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm) 	VotStNm
					 , a.file_apnd_yn                                                                   FileApndYn
					 , a.BlockDate
				     , a.sscrp_post_inq_yn 	BdyRlseYn
				     , a.sscrp_coment_inq_yn 	ComentRlseYn
				     , a.AdminAuthYn
					 , a.MmbPostSscrpYn MmbPostSscrpYn
					 , a.SscrpPlanNo SscrpPlanNo
					 , a.SscrpPlanNm SscrpPlanNm
					 , a.SscrpPlanLvl SscrpPlanLvl
					 , a.SscrpPlanStCd SscrpPlanStCd
					 , a.MmbSscrpStCd MmbSscrpStCd
					 , a.MmbSscrpStrdt MmbSscrpStrdt
					 , a.MmbSscrpEnddt MmbSscrpEnddt
					 `,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm).
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
						on mpv.cart_reg_id = a.cart_reg_id
						and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
		     			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		Where(`a.title like ? escape ? or a.Ctt like ? escape ? or a.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Order(`a.regdt desc`)
	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartPostSrch --> Scan(&postsNFiles) pRequest.Srchw", pRequest.Srchw)
		enc = enc.NewTxSuccess(pMmbInfo, "CartPostSrch --> Scan(&postsNFiles)", bcnmafiacommon.E001201028, bcnmafiacommon.E001201028Caus, bcnmafiacommon.E001201028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartPostSrch --> Scan(&postsNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartPostSrchV120, 0)
	}

	return reply, true, "", ""
}

// CartMainInfoInqV110
// @Summary : CART-03-001	카르텔  메인  정보  조회
// @Description : 권한확인 필요 없음. 카르텔 메인은 누구든 열람이 가능함.
func CartMainInfoInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMainInfoInqReqV110) (bmlmafiacart.CartMainInfoInqReplyV110, bool, string, string) {

	var (
		reply bmlmafiacart.CartMainInfoInqReplyV110
	)

	return reply, true, "", ""
}

// CartMainInfoInqV120
// @Summary : CART-03-001	카르텔  메인  정보  조회
// @Description : 권한확인 필요 없음. 카르텔 메인은 누구든 열람이 가능함. 가입한 카르텔이 없다면 목록이 업을 수 있음
func CartMainInfoInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMainInfoInqReqV110) (bmlmafiacart.CartMainInfoInqReplyV120, bool, string, string) {

	var (
		reply            bmlmafiacart.CartMainInfoInqReplyV120
		mmbCartPlanLists []bmlmafiacart.MmbCartNPlanForCartMainInfoInqV120
		mmbCartLists     []bmlmafiacart.MmbCartForCartMainInfoInqV120
		rcmdCarts        []bmlmafiacart.RcmdCartForCartMainInfoInq
		postNPlans       []bmlmafiacart.NtryCartNrstPostV120
		postFiles        []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		crdValid, subQ, sscrpQ    *gorm.DB
		bkmkBrdQ, sscrpBrdQ, brdQ *gorm.DB // 즐겨찾기 된 게시판
		mspQ, mmspQ, pspQ         *gorm.DB

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan
	)

	// 추천 카르텔 목록. 카르텔상태 : 운영중
	err = db.Select(`cart.cart_no 			CartNo
						, cart_img.img_logic_path 	CartImgUrl
						, cart.cart_nm 				CartNm
						`).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		// 카르텔 이미지
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 추천 카르텔
		Joins(`inner join rcmd_cart
					on rcmd_cart.cart_reg_id = cart.cart_reg_id`).
		Order(`rcmd_cart.srt_seq asc`).
		Find(&rcmdCarts).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainInfoInq --> Find(&rcmdCarts)", bcnmafiacommon.E001201029, bcnmafiacommon.E001201029Caus, bcnmafiacommon.E001201029Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainInfoInq --> Find(&rcmdCarts)", rcmdCarts)

	reply.RcmdCartList = rcmdCarts

	if len(reply.RcmdCartList) < 1 || reply.RcmdCartList == nil {
		reply.RcmdCartList = make([]bmlmafiacart.RcmdCartForCartMainInfoInq, 0)
	}

	sscrpQ = db.Select(`msp.sscrp_plan_reg_id
							, msp.mmb_reg_id
							, sp.cart_reg_id
							, sp.sscrp_plan_no
							, sp.sscrp_plan_nm
							, sp.sscrp_plan_lvl
							, sp.sscrp_plan_st_cd
							, msp.mmb_sscrp_st_cd
							, msp.strdt
							, msp.enddt`).
		Table(`(select * from sscrp_plan where sscrp_plan_st_cd = ?) sp`, bcnmafiacart.SscrpPlanStSale).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
                                        on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id
						`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

	// 나의 카르텔의 점수를 위한 서브쿼리
	subQ = db.Select(`c.cart_reg_id
                          , c.cart_no
                          , c.cart_nm
                          , ci.img_logic_path
                          , sah.mmb_reg_id
                          , sum(sah.acqs_scor) scor`).
		// 중단, 폐쇄가 아닌 카르텔
		Table(`(SELECT * FROM cart WHERE cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 카르텔 이미지
		Joins(`left join (select * from cart_img where img_resol_cd = ?) ci
					on ci.cart_reg_id = c.cart_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 각 카르텔의 회원점수
		Joins(`left join (select *, sum(acqs_scor) scor from mmb_cart_scor_acqs_hist where mmb_reg_id = ?) sah
					on sah.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		Group(`c.cart_reg_id`)

	// 카르텔 목록 및 나의 카르텔과 점수
	// 정렬 우선순위 : '마피아 카르텔'(카르텔번호 하드코딩) > 개설한 카르텔 > 가입한 카르텔의 회원점수가 가장 높은 카르텔 > 카르텔 방문수 > 카르텔 가입순 > 카르텔명
	crdValid = db.Select(`c.cart_no 																		CartNo
							, c.img_logic_path 																CartImgUrl
							, c.cart_nm 																		CartNm
							, if(mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, '', mnci.cart_ntry_st_cd)	CartNtryStCd
							, if(mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, '', (SELECT com_cd_nm FROM com_cd_info WHERE com_cd =  mnci.cart_ntry_st_cd)) 			CartNtryStNm
						, if(isnull(a.sscrp_plan_reg_id), ?, ?) MmbCartSscrpYn
						, a.sscrp_plan_no                           SscrpPlanNo
						, a.sscrp_plan_nm                           SscrpPlanNm
						, a.sscrp_plan_lvl                          SscrpPlanLvl
						, a.sscrp_plan_st_cd                        SscrpPlanStCd
						, a.mmb_sscrp_st_cd                         MmbSscrpStCd
						, a.strdt                                   MmbSscrpStrdt
						, a.enddt                                   MmbSscrpEnddt
							`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned,
		// 플랜유무
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 가입카르텔 : 활동중, 정지
		Table(`(select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd in (?, ?)) mnci`,
			pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined, bcnmafiacart.CartNtryStSuspended).
		// 나의 카르텔의 점수를 위한 서브쿼리
		Joins(`inner join (?) c on mnci.cart_reg_id = c.cart_reg_id`, subQ).
		// 카르텔 회원 등급 조회 - 개설한 카르텔 우선순위로 정렬을 위함
		Joins(`inner join (select * from cart_mmb_grd where use_yn = ?) cmg
                    on cmg.cart_reg_id = c.cart_reg_id
                        and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Joins(`left join (?) a
					on a.mmb_reg_id = mnci.mmb_reg_id
                       and a.cart_reg_id = mnci.cart_reg_id`, sscrpQ).
		// 운영의 마피아 카르텔 하드코딩
		Order(`field(cart_no, '6438789573547059417e') desc, cmg.cart_mmb_dv_cd asc, c.scor desc, mnci.vist_tcnt desc,
         mnci.ntry_reqdt desc, c.cart_nm asc`)
	err = crdValid.Scan(&mmbCartPlanLists).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainInfoInq --> Scan(&mmbCartLists)", bcnmafiacommon.E001201030, bcnmafiacommon.E001201030Caus, bcnmafiacommon.E001201030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainInfoInq --> Scan(&mmbCartLists)", mmbCartLists)
	crdValid = nil
	subQ = nil

	_ = utility.RecastStruct(mmbCartPlanLists, &reply.MmbCartList)
	for i, v := range mmbCartPlanLists {
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.SscrpPlanNo = v.SscrpPlanNo
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.SscrpPlanNm = v.SscrpPlanNm
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.SscrpPlanLvl = v.SscrpPlanLvl
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.SscrpPlanStCd = v.SscrpPlanStCd
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.MmbSscrpStCd = v.MmbSscrpStCd
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.MmbSscrpStrdt = v.MmbSscrpStrdt
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.MmbSscrpEnddt = v.MmbSscrpEnddt
	}

	if len(reply.MmbCartList) < 1 || reply.MmbCartList == nil {
		reply.MmbCartList = make([]bmlmafiacart.MmbCartForCartMainInfoInqV120, 0)
	}

	// 즐겨찾기 된 게시판
	bkmkBrdQ = db.Select(`cb.cart_brd_reg_id
								,cart_reg_id
								,brd_typ_cd
								,brd_no
								,brd_nm
								,brd_st_cd
								,apnd_img_file_cnt
								,apnd_video_file_cnt
								,srt_seq
								,rlse_yn`).
		// 사용중인 게시판
		// 회원가입시 마피아오피셜>마피아스토리 게시판이 강제로 즐겨찾기 됨
		// 프론트에서 각 카르텔의 공지사항, 한줄응원 게시판은 즐겨찾기 할 수 없게 이미 활성화 되어 있고, 마우스 이벤트 비활성화 처리 되어 있음
		Table(`(select * from cart_brd where brd_st_cd = ?) cb`,
			bcnmafiacart.CartBrdUsing).
		// 북마크 게시판
		Joins(`inner join (select * from mmb_cart_brd_bkmk where mmb_reg_id = ? and brd_bkmk_st_cd = ?) mcbb
					on mcbb.cart_brd_reg_id = cb.cart_brd_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartBrdBkmkStY)

	sscrpBrdQ = db.Select(`cb.cart_brd_reg_id
								,cart_reg_id
								,brd_typ_cd
								,brd_no
								,brd_nm
								,brd_st_cd
								,apnd_img_file_cnt
								,apnd_video_file_cnt
								,srt_seq
								,rlse_yn`).
		Table(`(select * from cart_brd where brd_st_cd = ? and brd_typ_cd = ?) cb`, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeSscrp)

	brdQ = db.Select(`cart_brd_reg_id
								,cart_reg_id
								,brd_typ_cd
								,brd_no
								,brd_nm
								,brd_st_cd
								,apnd_img_file_cnt
								,apnd_video_file_cnt
								,srt_seq
								,rlse_yn`).
		Table(`((?) union (?)) cb`, bkmkBrdQ, sscrpBrdQ)

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	// 가입한 카르텔의 북마크 게시판에 대한 최근 게시글
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.NrstPostListPage.PageNo), int(pRequest.NrstPostListPage.Pagerecnum), `cp.regdt desc`)).
		Select(`c.cart_reg_id
           , c.cart_no
           , c.cart_nm
           , cb.cart_brd_reg_id
           , cb.brd_typ_cd
           , cb.brd_no
           , cb.brd_nm
           , cp.cart_post_reg_id
           , cp.bltn_no
           , cp.ctt
           , cp.file_apnd_yn
           , cp.mmb_reg_id
           , mnci.cart_mmb_grd_reg_id
           , cp.coment_tot_cnt
           , cp.regdt
           , cp.vot_yn
           , cbai.admn_auth_yn
			, cp.sscrp_post_inq_yn
			, cp.sscrp_coment_inq_yn
			, pp.sscrp_plan_reg_id
			, cbai.admn_auth_yn																	AdminAuthYn
			, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
			, pp.sscrp_plan_no                           SscrpPlanNo
			, pp.sscrp_plan_nm                           SscrpPlanNm
			, pp.sscrp_plan_lvl                          SscrpPlanLvl
			, pp.sscrp_plan_st_cd                        SscrpPlanStCd
			, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
			, pp.strdt                                   MmbSscrpStrdt
			, pp.enddt                                   MmbSscrpEnddt`,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
		// 회원가입 완료 대상자
		Table(`(select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ?) mi`,
			pMmbInfo.MmbRegId, bcnmafiamem.StepAllCompl).
		// 카르텔 가입 완료 대상자
		Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
		                     on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
		// 카르텔 : 운영중
		Joins(`inner join (select * from cart where cart_st_cd = ?) c
		                     on c.cart_reg_id = mnci.cart_reg_id`, bcnmafiacart.CartUsing).
		// 게시판 : 즐겨찾기 된 게시판 + 구독 게시판
		Joins(`inner join (?) cb
		                     on cb.cart_reg_id = c.cart_reg_id`, brdQ).
		// 게시물 : 정상 게시
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
		                     on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 권한등급
		Joins(`inner join (select * from cart_mmb_grd where use_yn = ?) cmg
		                     on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
		                         and cmg.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY).
		// 게시판의 권한정보
		Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
		                     on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
		                         and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		// 게시물에 대한 나의 구독 : 비구독자는 공개게시물인 경우만 내용을 볼 수 있음
		Joins(`left join (?) pp
					on pp.cart_reg_id = mnci.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ).
		Order(`cp.regdt desc`)

	crdValid = db.
		Select(`a.cart_reg_id                                                        CartRegId
					 , a.cart_no                                                            CartNo
					 , a.cart_nm                                                            CartNm
					 , a.cart_brd_reg_id                                                    CartBrdRegId
					 , a.brd_typ_cd                                                         BrdTypCd
					 , a.brd_no                                                             BrdNo
					 , a.brd_nm                                                             BrdNm
					 , a.cart_post_reg_id                                                   CartPostRegId
					 , a.bltn_no                                                            BltnNo
					 , micp.mmb_no                                                          MmbNo
					 , micp.mmb_st_cd                                                       MmbStCd
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  	BlkMmbYn
					 , nci.file_logic_path                                                  ProfNftCrdImgUrl
					 , micp.nick                                                            Nick
						, mb.blk_mmb_reg_id
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(a.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(a.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
					 , a.file_apnd_yn                                                       FileApndYn
					 , mps.sympty_icon_cd                                                   SymptyIconCd
					 , mps_post.cnt                                                         SymptyCnt
					 , a.coment_tot_cnt                                                     ComentCnt
					 , a.regdt                                                              Regdt
					 , a.vot_yn                                                             VotYn
					 , if(a.vot_yn = ?, '', ifnull(mpv.mmb_vot_st_cd, ?))      				MmbVotStCd
					 , if(a.vot_yn = ?, '', ifnull(ccimvsc.com_cd_nm, ?))             		MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd) 		VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm
				     , a.sscrp_post_inq_yn 	BdyRlseYn
				     , a.sscrp_coment_inq_yn 	ComentRlseYn
					 , a.AdminAuthYn
					 , a.MmbPostSscrpYn MmbPostSscrpYn
					 , a.SscrpPlanNo SscrpPlanNo
					 , a.SscrpPlanNm SscrpPlanNm
					 , a.SscrpPlanLvl SscrpPlanLvl
					 , a.SscrpPlanStCd SscrpPlanStCd
					 , a.MmbSscrpStCd MmbSscrpStCd
					 , a.MmbSscrpStrdt MmbSscrpStrdt
					 , a.MmbSscrpEnddt MmbSscrpEnddt
			`,
			// 차단 맴버
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독게시글 내용 공개
			bcnmafiacart.FlagY,
			// 요청자가 운영자, 개설자 인지 여부
			bcnmafiacart.FlagY,
			// 플랜구독자가 아니면 구독멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 차단된 게시물 안내
			bcnmafiacart.BlkPost,
			// 맴버투표상태코드
			bcnmafiacart.FlagN, bcnmafiacart.MmbVotStNotYet,
			// 맴버투표상태코드명
			bcnmafiacart.FlagN, bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태코드
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			// 투표상태코드명
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		).
		Table(`(?) a`, subQ).
		// 게시물 투표
		Joins(`left join (select * from post_vot) pv
		                    on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물 투표 참여함
		Joins(`left join (select * from mmb_post_vot where mmb_reg_id = ? and mmb_vot_st_cd = 'CA01800002') mpv
		                    on mpv.cart_reg_id = a.cart_reg_id
		                        and mpv.post_vot_reg_id = pv.post_vot_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원투표상태코드
		Joins(`left join com_cd_info ccimvsc
		                    on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표상태코드
		Joins(`left join com_cd_info ccivsc
		                    on pv.vot_st_cd = ccivsc.com_cd`).
		// 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		                    on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`inner join mmb_info micp
		                     on micp.mmb_reg_id = a.mmb_reg_id`).
		// 나의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
		                    on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시자 프로필 이미지
		Joins(`left join (select mmb_reg_id, img_resol_cd, file_logic_path from mmb_prof_img where img_resol_cd = ?) nci
		                    on nci.mmb_reg_id = micp.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 차단회원확인
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		                    on mb.blk_mmb_reg_id = micp.mmb_reg_id`, pMmbInfo.MmbRegId).
		Order(`a.regdt desc`)

	err = crdValid.Find(&postNPlans).Limit(10).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201148, bcnmafiacommon.E001201148Caus, bcnmafiacommon.E001201148Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainInfoInq --> Find(&ntryCartNrstPosts)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.NtryCartNrstPostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.NtryCartNrstPostList {
					if reply.NtryCartNrstPostList[i].PostFileList == nil {
						reply.NtryCartNrstPostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.NtryCartNrstPostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.NtryCartNrstPostList) < 1 || reply.NtryCartNrstPostList == nil {
		reply.NtryCartNrstPostList = make([]bmlmafiacart.NtryCartNrstPostForCartMainInfoInqV120, 0)
	}

	return reply, true, "", ""
}

// CartMainInfoInqV121
// @Summary : CART-03-001	카르텔  메인  정보  조회
// @Description : 모든 카르텔의 스토리 게시판이 목록에 추가됨
func CartMainInfoInqV121(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMainInfoInqReqV110) (bmlmafiacart.CartMainInfoInqReplyV120, bool, string, string) {

	var (
		reply            bmlmafiacart.CartMainInfoInqReplyV120
		mmbCartPlanLists []bmlmafiacart.MmbCartNPlanForCartMainInfoInqV120
		mmbCartLists     []bmlmafiacart.MmbCartForCartMainInfoInqV120
		rcmdCarts        []bmlmafiacart.RcmdCartForCartMainInfoInq
		postNPlans       []bmlmafiacart.NtryCartNrstPostV120
		postFiles        []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		crdValid, subQ, sscrpQ    *gorm.DB
		bkmkBrdQ, sscrpBrdQ, brdQ *gorm.DB // 즐겨찾기 된 게시판
		mspQ, mmspQ, pspQ         *gorm.DB
		myPostQ, stryPostQ        *gorm.DB

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan
	)

	// 추천 카르텔 목록. 카르텔상태 : 운영중
	err = db.Select(`cart.cart_no 			CartNo
						, cart_img.img_logic_path 	CartImgUrl
						, cart.cart_nm 				CartNm
						`).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		// 카르텔 이미지
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 추천 카르텔
		Joins(`inner join rcmd_cart
					on rcmd_cart.cart_reg_id = cart.cart_reg_id`).
		Order(`rcmd_cart.srt_seq asc`).
		Find(&rcmdCarts).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainInfoInq --> Find(&rcmdCarts)", bcnmafiacommon.E001201029, bcnmafiacommon.E001201029Caus, bcnmafiacommon.E001201029Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainInfoInq --> Find(&rcmdCarts)", rcmdCarts)

	reply.RcmdCartList = rcmdCarts

	if len(reply.RcmdCartList) < 1 || reply.RcmdCartList == nil {
		reply.RcmdCartList = make([]bmlmafiacart.RcmdCartForCartMainInfoInq, 0)
	}

	sscrpQ = db.Select(`msp.sscrp_plan_reg_id
							, msp.mmb_reg_id
							, sp.cart_reg_id
							, sp.sscrp_plan_no
							, sp.sscrp_plan_nm
							, sp.sscrp_plan_lvl
							, sp.sscrp_plan_st_cd
							, msp.mmb_sscrp_st_cd
							, msp.strdt
							, msp.enddt`).
		Table(`(select * from sscrp_plan where sscrp_plan_st_cd = ?) sp`, bcnmafiacart.SscrpPlanStSale).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
                                        on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id
						`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

	// 나의 카르텔의 점수를 위한 서브쿼리
	subQ = db.Select(`c.cart_reg_id
                          , c.cart_no
                          , c.cart_nm
                          , ci.img_logic_path
                          , sah.mmb_reg_id
                          , sum(sah.acqs_scor) scor`).
		// 중단, 폐쇄가 아닌 카르텔
		Table(`(SELECT * FROM cart WHERE cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 카르텔 이미지
		Joins(`left join (select * from cart_img where img_resol_cd = ?) ci
					on ci.cart_reg_id = c.cart_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 각 카르텔의 회원점수
		Joins(`left join (select *, sum(acqs_scor) scor from mmb_cart_scor_acqs_hist where mmb_reg_id = ?) sah
					on sah.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		Group(`c.cart_reg_id`)

	// 카르텔 목록 및 나의 카르텔과 점수
	// 정렬 우선순위 : '마피아 카르텔'(카르텔번호 하드코딩) > 개설한 카르텔 > 가입한 카르텔의 회원점수가 가장 높은 카르텔 > 카르텔 방문수 > 카르텔 가입순 > 카르텔명
	crdValid = db.Select(`c.cart_no 																		CartNo
							, c.img_logic_path 																CartImgUrl
							, c.cart_nm 																		CartNm
							, if(mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, '', mnci.cart_ntry_st_cd)	CartNtryStCd
							, if(mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, '', (SELECT com_cd_nm FROM com_cd_info WHERE com_cd =  mnci.cart_ntry_st_cd)) 			CartNtryStNm
						, if(isnull(a.sscrp_plan_reg_id), ?, ?) MmbCartSscrpYn
						, a.sscrp_plan_no                           SscrpPlanNo
						, a.sscrp_plan_nm                           SscrpPlanNm
						, a.sscrp_plan_lvl                          SscrpPlanLvl
						, a.sscrp_plan_st_cd                        SscrpPlanStCd
						, a.mmb_sscrp_st_cd                         MmbSscrpStCd
						, a.strdt                                   MmbSscrpStrdt
						, a.enddt                                   MmbSscrpEnddt
							`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned,
		// 플랜유무
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 가입카르텔 : 활동중, 정지
		Table(`(select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd in (?, ?)) mnci`,
			pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined, bcnmafiacart.CartNtryStSuspended).
		// 나의 카르텔의 점수를 위한 서브쿼리
		Joins(`inner join (?) c on mnci.cart_reg_id = c.cart_reg_id`, subQ).
		// 카르텔 회원 등급 조회 - 개설한 카르텔 우선순위로 정렬을 위함
		Joins(`inner join (select * from cart_mmb_grd where use_yn = ?) cmg
                    on cmg.cart_reg_id = c.cart_reg_id
                        and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Joins(`left join (?) a
					on a.mmb_reg_id = mnci.mmb_reg_id
                       and a.cart_reg_id = mnci.cart_reg_id`, sscrpQ).
		// 운영의 마피아 카르텔 하드코딩
		Order(`field(cart_no, '6438789573547059417e') desc, cmg.cart_mmb_dv_cd asc, c.scor desc, mnci.vist_tcnt desc,
         mnci.ntry_reqdt desc, c.cart_nm asc`)
	err = crdValid.Scan(&mmbCartPlanLists).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainInfoInq --> Scan(&mmbCartLists)", bcnmafiacommon.E001201030, bcnmafiacommon.E001201030Caus, bcnmafiacommon.E001201030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainInfoInq --> Scan(&mmbCartLists)", mmbCartLists)
	crdValid = nil
	subQ = nil

	_ = utility.RecastStruct(mmbCartPlanLists, &reply.MmbCartList)
	for i, v := range mmbCartPlanLists {
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.SscrpPlanNo = v.SscrpPlanNo
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.SscrpPlanNm = v.SscrpPlanNm
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.SscrpPlanLvl = v.SscrpPlanLvl
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.SscrpPlanStCd = v.SscrpPlanStCd
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.MmbSscrpStCd = v.MmbSscrpStCd
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.MmbSscrpStrdt = v.MmbSscrpStrdt
		reply.MmbCartList[i].MmbCartSscrpPlanInfo.MmbSscrpEnddt = v.MmbSscrpEnddt
	}

	if len(reply.MmbCartList) < 1 || reply.MmbCartList == nil {
		reply.MmbCartList = make([]bmlmafiacart.MmbCartForCartMainInfoInqV120, 0)
	}

	// 즐겨찾기 된 게시판
	bkmkBrdQ = db.Select(`cb.cart_brd_reg_id
								,cart_reg_id
								,brd_typ_cd
								,brd_no
								,brd_nm
								,brd_st_cd
								,apnd_img_file_cnt
								,apnd_video_file_cnt
								,srt_seq
								,rlse_yn`).
		// 사용중인 게시판
		// 회원가입시 마피아오피셜>마피아스토리 게시판이 강제로 즐겨찾기 됨
		// 프론트에서 각 카르텔의 공지사항, 한줄응원 게시판은 즐겨찾기 할 수 없게 이미 활성화 되어 있고, 마우스 이벤트 비활성화 처리 되어 있음
		Table(`(select * from cart_brd where brd_st_cd = ?) cb`,
			bcnmafiacart.CartBrdUsing).
		// 북마크 게시판
		Joins(`inner join (select * from mmb_cart_brd_bkmk where mmb_reg_id = ? and brd_bkmk_st_cd = ?) mcbb
					on mcbb.cart_brd_reg_id = cb.cart_brd_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartBrdBkmkStY)

	sscrpBrdQ = db.Select(`cb.cart_brd_reg_id
								,cart_reg_id
								,brd_typ_cd
								,brd_no
								,brd_nm
								,brd_st_cd
								,apnd_img_file_cnt
								,apnd_video_file_cnt
								,srt_seq
								,rlse_yn`).
		Table(`(select * from cart_brd where brd_st_cd = ? and brd_typ_cd = ?) cb`, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeSscrp)

	brdQ = db.Select(`cart_brd_reg_id
								,cart_reg_id
								,brd_typ_cd
								,brd_no
								,brd_nm
								,brd_st_cd
								,apnd_img_file_cnt
								,apnd_video_file_cnt
								,srt_seq
								,rlse_yn`).
		Table(`((?) union (?)) cb`, bkmkBrdQ, sscrpBrdQ)

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	// 가입한 카르텔의 북마크 게시판에 대한 최근 게시글
	myPostQ = db.
		Select(`c.cart_reg_id
			, c.cart_no
			, c.cart_nm
			, cb.cart_brd_reg_id
			, cb.brd_typ_cd
			, cb.brd_no
			, cb.brd_nm
			, cp.cart_post_reg_id
			, cp.bltn_no
			, cp.ctt
			, cp.file_apnd_yn
			, cp.mmb_reg_id
			, mnci.cart_mmb_grd_reg_id
			, cp.coment_tot_cnt
			, cp.regdt
			, cp.vot_yn
			, cbai.admn_auth_yn
			, cp.sscrp_post_inq_yn
			, cp.sscrp_coment_inq_yn
			, pp.sscrp_plan_reg_id
			, cbai.admn_auth_yn							 AdminAuthYn
			, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
			, pp.sscrp_plan_no                           SscrpPlanNo
			, pp.sscrp_plan_nm                           SscrpPlanNm
			, pp.sscrp_plan_lvl                          SscrpPlanLvl
			, pp.sscrp_plan_st_cd                        SscrpPlanStCd
			, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
			, pp.strdt                                   MmbSscrpStrdt
			, pp.enddt                                   MmbSscrpEnddt`,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
		// 회원가입 완료 대상자
		Table(`(select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ?) mi`,
			pMmbInfo.MmbRegId, bcnmafiamem.StepAllCompl).
		// 카르텔 가입 완료 대상자
		Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
		                     on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
		// 카르텔 : 운영중
		Joins(`inner join (select * from cart where cart_st_cd = ?) c
		                     on c.cart_reg_id = mnci.cart_reg_id`, bcnmafiacart.CartUsing).
		// 게시판 : 즐겨찾기 된 게시판 + 구독 게시판
		Joins(`inner join (?) cb
		                     on cb.cart_reg_id = c.cart_reg_id`, brdQ).
		// 게시물 : 정상 게시
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
		                     on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 권한등급
		Joins(`inner join (select * from cart_mmb_grd where use_yn = ?) cmg
		                     on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
		                         and cmg.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY).
		// 게시판의 권한정보
		Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
		                     on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
		                         and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		// 게시물에 대한 나의 구독 : 비구독자는 공개게시물인 경우만 내용을 볼 수 있음
		Joins(`left join (?) pp
					on pp.cart_reg_id = mnci.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ).
		Order(`cp.regdt desc`)

	// 모든 카르텔의 스토리 게시물
	stryPostQ = db.Select(`c.cart_reg_id
			, c.cart_no
			, c.cart_nm
			, cb.cart_brd_reg_id
			, cb.brd_typ_cd
			, cb.brd_no
			, cb.brd_nm
			, cp.cart_post_reg_id
			, cp.bltn_no
			, cp.ctt
			, cp.file_apnd_yn
			, cp.mmb_reg_id
			, ''						cart_mmb_grd_reg_id
			, cp.coment_tot_cnt
			, cp.regdt
			, cp.vot_yn
			, ''						admn_auth_yn
			, ''						sscrp_post_inq_yn
			, ''						sscrp_coment_inq_yn
			, ''						sscrp_plan_reg_id
			, ''						AdminAuthYn
			, '' 						MmbPostSscrpYn
			, ''                        SscrpPlanNo
			, ''                        SscrpPlanNm
			, 0                         SscrpPlanLvl
			, ''                        SscrpPlanStCd
			, ''                        MmbSscrpStCd
			, ?                         MmbSscrpStrdt
			, ?                         MmbSscrpEnddt`,
		// MmbSscrpStrdt, MmbSscrpEnddt
		nil, nil).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 게시판 상태 : 사용중, 스토리 게시판 유형
		Joins(`left join (select * from cart_brd where brd_st_cd = ? and brd_typ_cd = ?) cb
					on cb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeStory).
		// 게시물 : 정상 게시
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
		                     on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting)

	// 북마크 게시물 + 스토리 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.NrstPostListPage.PageNo), int(pRequest.NrstPostListPage.Pagerecnum), `x.regdt desc`)).
		Select(`x.cart_reg_id
			, x.cart_no
			, x.cart_nm
			, x.cart_brd_reg_id
			, x.brd_typ_cd
			, x.brd_no
			, x.brd_nm
			, x.cart_post_reg_id
			, x.bltn_no
			, x.ctt
			, x.file_apnd_yn
			, x.mmb_reg_id
			, x.cart_mmb_grd_reg_id
			, x.coment_tot_cnt
			, x.regdt
			, x.vot_yn
			, x.admn_auth_yn
			, x.sscrp_post_inq_yn
			, x.sscrp_coment_inq_yn
			, x.sscrp_plan_reg_id
			, x.AdminAuthYn
			, x.MmbPostSscrpYn
			, x.SscrpPlanNo
			, x.SscrpPlanNm
			, x.SscrpPlanLvl
			, x.SscrpPlanStCd
			, x.MmbSscrpStCd
			, x.MmbSscrpStrdt
			, x.MmbSscrpEnddt`,
		).
		Table(`((?) union (?)) x`, myPostQ, stryPostQ)

	crdValid = db.
		Select(`a.cart_reg_id                                                        CartRegId
					 , a.cart_no                                                            CartNo
					 , a.cart_nm                                                            CartNm
					 , a.cart_brd_reg_id                                                    CartBrdRegId
					 , a.brd_typ_cd                                                         BrdTypCd
					 , a.brd_no                                                             BrdNo
					 , a.brd_nm                                                             BrdNm
					 , a.cart_post_reg_id                                                   CartPostRegId
					 , a.bltn_no                                                            BltnNo
					 , micp.mmb_no                                                          MmbNo
					 , micp.mmb_st_cd                                                       MmbStCd
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  	BlkMmbYn
					 , nci.file_logic_path                                                  ProfNftCrdImgUrl
					 , micp.nick                                                            Nick
						, mb.blk_mmb_reg_id
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(a.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(a.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
					 , a.file_apnd_yn                                                       FileApndYn
					 , mps.sympty_icon_cd                                                   SymptyIconCd
					 , mps_post.cnt                                                         SymptyCnt
					 , a.coment_tot_cnt                                                     ComentCnt
					 , a.regdt                                                              Regdt
					 , a.vot_yn                                                             VotYn
					 , if(a.vot_yn = ?, '', ifnull(mpv.mmb_vot_st_cd, ?))      				MmbVotStCd
					 , if(a.vot_yn = ?, '', ifnull(ccimvsc.com_cd_nm, ?))             		MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd) 		VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm
				     , a.sscrp_post_inq_yn 	BdyRlseYn
				     , a.sscrp_coment_inq_yn 	ComentRlseYn
					 , a.AdminAuthYn
					 , a.MmbPostSscrpYn MmbPostSscrpYn
					 , a.SscrpPlanNo SscrpPlanNo
					 , a.SscrpPlanNm SscrpPlanNm
					 , a.SscrpPlanLvl SscrpPlanLvl
					 , a.SscrpPlanStCd SscrpPlanStCd
					 , a.MmbSscrpStCd MmbSscrpStCd
					 , a.MmbSscrpStrdt MmbSscrpStrdt
					 , a.MmbSscrpEnddt MmbSscrpEnddt
			`,
			// 차단 맴버
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독게시글 내용 공개
			bcnmafiacart.FlagY,
			// 요청자가 운영자, 개설자 인지 여부
			bcnmafiacart.FlagY,
			// 플랜구독자가 아니면 구독멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 차단된 게시물 안내
			bcnmafiacart.BlkPost,
			// 맴버투표상태코드
			bcnmafiacart.FlagN, bcnmafiacart.MmbVotStNotYet,
			// 맴버투표상태코드명
			bcnmafiacart.FlagN, bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태코드
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			// 투표상태코드명
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		).
		Table(`(?) a`, subQ).
		// 게시물 투표
		Joins(`left join (select * from post_vot) pv
		                    on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물 투표 참여함
		Joins(`left join (select * from mmb_post_vot where mmb_reg_id = ? and mmb_vot_st_cd = 'CA01800002') mpv
		                    on mpv.cart_reg_id = a.cart_reg_id
		                        and mpv.post_vot_reg_id = pv.post_vot_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원투표상태코드
		Joins(`left join com_cd_info ccimvsc
		                    on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표상태코드
		Joins(`left join com_cd_info ccivsc
		                    on pv.vot_st_cd = ccivsc.com_cd`).
		// 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		                    on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`inner join mmb_info micp
		                     on micp.mmb_reg_id = a.mmb_reg_id`).
		// 나의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
		                    on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시자 프로필 이미지
		Joins(`left join (select mmb_reg_id, img_resol_cd, file_logic_path from mmb_prof_img where img_resol_cd = ?) nci
		                    on nci.mmb_reg_id = micp.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 차단회원확인
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		                    on mb.blk_mmb_reg_id = micp.mmb_reg_id`, pMmbInfo.MmbRegId).
		Order(`a.regdt desc`)

	err = crdValid.Find(&postNPlans).Limit(10).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201148, bcnmafiacommon.E001201148Caus, bcnmafiacommon.E001201148Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainInfoInq --> Find(&ntryCartNrstPosts)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.NtryCartNrstPostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.NtryCartNrstPostList {
					if reply.NtryCartNrstPostList[i].PostFileList == nil {
						reply.NtryCartNrstPostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.NtryCartNrstPostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.NtryCartNrstPostList) < 1 || reply.NtryCartNrstPostList == nil {
		reply.NtryCartNrstPostList = make([]bmlmafiacart.NtryCartNrstPostForCartMainInfoInqV120, 0)
	}

	return reply, true, "", ""
}

// RcmdCartListInqV110
// @Summary : CART-03-002	추천  카르텔  목록  조회
// @Description : rcmd_cart 테이블 조회 - 관리자가 지정한 카르텔
func RcmdCartListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.RcmdCartListInqReq) (bmlmafiacart.RcmdCartListInqReplyV110, bool, string, string) {
	var (
		reply     bmlmafiacart.RcmdCartListInqReplyV110
		rcmdCarts []bmlmafiacart.RcmdCartForRcmdCartListInq
		err       error
		enc       *utility.ErrNCode
	)

	// 추천카르텔.
	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cart.cart_nm asc`)).
		Select(`cart.cart_no 						CartNo
					, cart_img.img_logic_path 				CartImgUrl
					, cart.cart_nm 							CartNm
					, if(mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, "", mnci.cart_ntry_st_cd) 	CartNtryStCd
					, if(mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, "", cci.com_cd_nm) 	CartNtryStNm
					, count(cp.cart_post_reg_id)     AllAtclCnt
					, count(cp_new.cart_post_reg_id) NpotCnt
					, cart.ntry_apv_yn 						NtryApvYn
					`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		// 카르텔상태 : 운영중
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		Joins(`inner join rcmd_cart
					on rcmd_cart.cart_reg_id = cart.cart_reg_id`).
		// 게시판 상태 : 사용중,
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cb
					on cb.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 게시물 상태 : 게시중
		Joins(`left join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cp_new
					on cp_new.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join com_cd_info cci on cci.com_cd = mnci.cart_ntry_st_cd`).
		Group(`cart.cart_no, cart_img.img_logic_path, cart.cart_nm, cart.ntry_apv_yn`).
		Order(`rcmd_cart.srt_seq asc`).
		Scan(&rcmdCarts).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "RcmdCartListInq --> Scan(&rcmdCarts)", bcnmafiacommon.E001201029, bcnmafiacommon.E001201029Caus, bcnmafiacommon.E001201029Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "RcmdCartListInq --> Scan(&rcmdCarts)", rcmdCarts)

	reply.RcmdCartList = rcmdCarts

	if len(reply.RcmdCartList) < 1 || reply.RcmdCartList == nil {
		reply.RcmdCartList = make([]bmlmafiacart.RcmdCartForRcmdCartListInq, 0)
	}

	return reply, true, "", ""
}

// CartNtryReqV110 : CART-03-003	카르텔  가입  요청
// @Summary :
// @Description : 카르텔 메인정보 조회시 즐겨찾기 등록된 게시판의 최근글 노출시 조회 조건에 즐겨찾기가 포함되어 있기에 가입하면서 '일반게시판'은 기본 즐겨찾기 되도록 함.
func CartNtryReqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNtryReqReq) (bmlmafiacart.CartNtryReqReply, bool, string, string) {
	var (
		reply           bmlmafiacart.CartNtryReqReply
		cartNEntyV110   bmlmafiacart.CartNEntyV110
		mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		cart            dbmlmafiacart.Cart
		cartMmbGrd      dbmlmafiacart.CartMmbGrd

		tx       *gorm.DB
		crdValid *gorm.DB

		err, txErr error
		srvrTime   time.Time
		enc        *utility.ErrNCode
	)

	// 카르텔 가입정보 확인
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)

	// 카르텔 정보
	cart.CartRegId = cartNEntyV110.CartRegId
	cart.CartNo = cartNEntyV110.CartNo
	cart.CartNm = cartNEntyV110.CartNm
	cart.CartStCd = cartNEntyV110.CartStCd
	cart.CartCredt = cartNEntyV110.CartCredt
	cart.CurMmbCnt = cartNEntyV110.CurMmbCnt
	cart.CartDestn = cartNEntyV110.CartDestn
	cart.CncrnSphrCd = cartNEntyV110.CncrnSphrCd
	cart.CartLvlCd = cartNEntyV110.CartLvlCd
	cart.NtryApvYn = cartNEntyV110.NtryApvYn
	cart.NftCrdRegId = cartNEntyV110.NftCrdRegId
	cart.Regdt = cartNEntyV110.Regdt
	cart.Regr = cartNEntyV110.Regr
	cart.Moddt = cartNEntyV110.Moddt
	cart.Modifr = cartNEntyV110.Modifr

	// 카르텔 가입 회원의 '기본' 등급을 조회
	cartMmbGrd.CartRegId = cartNEntyV110.CartRegId
	cartMmbGrd.UseYn = bcnmafiacart.FlagY
	cartMmbGrd.BaseAuthYn = bcnmafiacart.FlagY
	cartMmbGrd.CartMmbDvCd = bcnmafiacart.CartMmbDvCommon
	crdValid = db.Find(&cartMmbGrd, &cartMmbGrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartMmbGrds)", bcnmafiacommon.E001201135, bcnmafiacommon.E001201135Caus, bcnmafiacommon.E001201135Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartMmbGrds)", bcnmafiacommon.E001201136, bcnmafiacommon.E001201136Caus, bcnmafiacommon.E001201136Msg, errors.New(cartNEntyV110.CartNm+" 카르텔의 맴버 등급 설정 오류 - 맴버등급 조회 안됨"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입 여부에 따른 분기
	if len(cartNEntyV110.CartNtryStCd) > 0 {
		// 카르텔 가입정보가 있을 때
		// 카르텔 회원가입 정보의 상태에 따른 오류 확인
		enc = getErrorMsgForCartNtryStV110(db, pMmbInfo, cartNEntyV110.Wtddt, cartNEntyV110.CartNtryStCd)
		if enc == nil {
			// 오류가 없다면 회원이므로 이미 회원임을 안내
			enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> getErrorMsgForCartNtryStV110()", bcnmafiacommon.E001201035, bcnmafiacommon.E001201035Caus, bcnmafiacommon.E001201035Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		} else {
			// 탈퇴 후 7일이 경과한 오류코드인 bcnmafiacommon.E001201006 코드일 때 가입이 가능
			if strings.Compare(enc.Code(), bcnmafiacommon.E001201006) != 0 {
				// 기타 오류코드는 회원가입이 불가하므로 오류 그대로 반환
				return reply, false, enc.Code(), enc.Msg()
			} else {
				// 카르텔 탈퇴회원인 경우 7일 경과되었다면 재가입 처리
				// 롤백 되지 않도록 오류코드 제거
				enc = nil

				var (
					cartNtryStCd string    // 카르텔 가입 상태 코드
					ntryAprdt    time.Time // 가입 승인일
				)
				// 카르텔 설정에 cart.ntry_apv_yn(가입승인여부)가 n이면 가입상태는 자동으로 CartNtryStJoined(참여중)
				if strings.Compare(cartNEntyV110.NtryApvYn, bcnmafiacart.FlagN) == 0 {
					cartNtryStCd = bcnmafiacart.CartNtryStJoined // 카르텔 가입 상태 코드 - 참여중
					ntryAprdt = srvrTime
				} else {
					cartNtryStCd = bcnmafiacart.CartNtryStJoinReq // 카르텔 가입 상태 코드 - 가입신청
				}

				// 기존 가입정보의 값들을 모두 초기화
				mmbNtryCartInfo.CartRegId = cart.CartRegId
				mmbNtryCartInfo.MmbRegId = pMmbInfo.MmbRegId
				mmbNtryCartInfo.CartMmbGrdRegId = cartMmbGrd.CartMmbGrdRegId // 카르텔 가입시 기본 회원등급의 등록아이디
				mmbNtryCartInfo.CartNtryStCd = cartNtryStCd
				mmbNtryCartInfo.NtryReqdt = srvrTime
				mmbNtryCartInfo.NtryAprdt = &sql.NullTime{Time: ntryAprdt, Valid: true}
				mmbNtryCartInfo.StopStrdt = &sql.NullTime{}
				mmbNtryCartInfo.StopEnddt = &sql.NullTime{}
				mmbNtryCartInfo.StopReledt = &sql.NullTime{}
				mmbNtryCartInfo.Wtddt = &sql.NullTime{}
				mmbNtryCartInfo.CartAcqsScor = 0
				mmbNtryCartInfo.NotiNotcYn = bcnmafiacart.FlagY
				mmbNtryCartInfo.ComentNotcYn = bcnmafiacart.FlagY
				mmbNtryCartInfo.VistTcnt = 0
				mmbNtryCartInfo.NrstVistdt = &sql.NullTime{}
				mmbNtryCartInfo.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
				mmbNtryCartInfo.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
				crdValid = tx.Updates(&mmbNtryCartInfo)
				err = crdValid.Error
				if err != nil {
					enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> Updates(&mmbNtryCartInfo)", bcnmafiacommon.E001201037, bcnmafiacommon.E001201037Caus, bcnmafiacommon.E001201037Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}
				if crdValid.RowsAffected < 1 {
					enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> Updates(&mmbNtryCartInfo)", bcnmafiacommon.E001201038, bcnmafiacommon.E001201038Caus, bcnmafiacommon.E001201038Msg, nil)
					return reply, false, enc.Code(), enc.Msg()
				}
				crdValid = nil
			}
		}
	} else {
		// 카르텔에 가입되어 있지 않을 때
		// 카르텔 회원 등록 및 상태를 요청으로 설정
		mmbNtryCartInfo.CartRegId = cart.CartRegId                   // 카르텔 등록 ID
		mmbNtryCartInfo.MmbRegId = pMmbInfo.MmbRegId                 // 회원 등록 ID
		mmbNtryCartInfo.CartMmbGrdRegId = cartMmbGrd.CartMmbGrdRegId // 카르텔 가입시 기본 회원등급의 등록아이디
		// 카르텔 설정에 cart.ntry_apv_yn(가입승인여부)가 n이면 가입상태는 자동으로 CartNtryStJoined(참여중)
		if strings.Compare(cart.NtryApvYn, bcnmafiacart.FlagN) == 0 {
			mmbNtryCartInfo.CartNtryStCd = bcnmafiacart.CartNtryStJoined // 카르텔 가입 상태 코드 - 참여중
			mmbNtryCartInfo.NtryAprdt = &sql.NullTime{Time: srvrTime, Valid: true}
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : mmbNtryCartInfo.NtryAprdt 승인일", mmbNtryCartInfo.NtryAprdt.Time.String())
		} else {
			mmbNtryCartInfo.CartNtryStCd = bcnmafiacart.CartNtryStJoinReq // 카르텔 가입 상태 코드 - 가입신청
		}
		mmbNtryCartInfo.NtryReqdt = srvrTime              // 가입 요청일
		mmbNtryCartInfo.CartAcqsScor = 0                  // 카르텔 취득점수
		mmbNtryCartInfo.NotiNotcYn = bcnmafiacart.FlagY   // 공지글 알림 여부
		mmbNtryCartInfo.ComentNotcYn = bcnmafiacart.FlagY // 댓글 알림 여부
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryReq --> Create(&mmbNtryCartInfo)", mmbNtryCartInfo)

		crdValid = tx.Create(&mmbNtryCartInfo)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> Create(&mmbNtryCartInfo)", bcnmafiacommon.E001201033, bcnmafiacommon.E001201033Caus, bcnmafiacommon.E001201033Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> Create(&mmbNtryCartInfo)", bcnmafiacommon.E001201034, bcnmafiacommon.E001201034Caus, bcnmafiacommon.E001201034Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	reply.NtryApvYn = cartNEntyV110.NtryApvYn

	// 자동가입으로 인한 참여중상태라면 승인됨으로 변경
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryReq --> cartNEntyV110.NtryApvYn", cartNEntyV110.NtryApvYn, bcnmafiacart.CartNtryStJoined, strings.Compare(cartNEntyV110.NtryApvYn, bcnmafiacart.FlagY))
	// cart.NtryApvYn N이면, 가입승인이 필요 없다는 의미
	if strings.Compare(cartNEntyV110.NtryApvYn, bcnmafiacart.FlagN) == 0 {
		// 자동 승인됨에 따라 카르텔에 회원수를 증가시킴
		crdValid = tx.Model(&cart).Where(`cart_reg_id = ?`, cartNEntyV110.CartRegId).
			Updates(dbmlmafiacart.Cart{
				CurMmbCnt: cartNEntyV110.CurMmbCnt + 1,
				Moddt:     sql.NullTime{Time: srvrTime, Valid: true},
				Modifr:    sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
			})
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> upsert(&cart)", bcnmafiacommon.E001201033, bcnmafiacommon.E001201033Caus, bcnmafiacommon.E001201033Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> upsert(&cart)", bcnmafiacommon.E001201034, bcnmafiacommon.E001201034Caus, bcnmafiacommon.E001201034Msg, errors.New("회원의 카르텔가입에 따른 회원수 업데이트 실패"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	return reply, true, "", ""
}

// ShtplBltnAtclListInq : CART-03-004 숏플 게시물 목록 조회
// @Summary :
// @Description :
func ShtplBltnAtclListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.ShtplBltnAtclListInqReq) (
	reply bmlmafiacart.ShtplBltnAtclListInqReply, yn bool, errCd string, errMsg string) {
	var (
		postList     []bmlmafiacart.PostNFile4ShtplBltnAtclListInqReply
		postFileList []bmlmafiacart.PostFileList4ShtplBltnAtclListInqReply

		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		Select(`cp.cart_post_reg_id
           , c.cart_reg_id
           , c.cart_no
           , c.cart_nm
           , cp.cart_brd_reg_id
           , cb.brd_no
           , cb.brd_typ_cd
           , cp.bltn_no
           , cp.ctt
           , cp.coment_tot_cnt
           , cp.mmb_reg_id
           , cp.regdt
           , cp.vot_yn
           , cp.file_apnd_yn`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_st_cd = ? and if(isnull(nullif(?, '')), 1=1, cart_no = ?)) c`, bcnmafiacart.CartUsing, pRequest.CartNo, pRequest.CartNo).
		// 게시판 종류 : 숏플
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			bcnmafiacart.CartBrdTypeShortPle, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting)

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               PostRegId
					 , a.cart_no                                                                        CartNo
					 , a.cart_nm                                                                        CartNm
					 , a.brd_no                                                                         BrdNo
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.bltn_no                                                                        BltnNo
					 , mmb_info.mmb_no                                                                  PostMmbNo
					 , mmb_info.mmb_st_cd                                                               PostMmbStCd
					 , mmb_info.nick                                                                    PostMmbNick
					 , mmb_blk.blk_mmb_reg_id
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	BlkMmbYn
					, nci.file_logic_path                                                               ProfNftCrdImgUrl
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), a.ctt, '')                        Ctt
					 , mmb_info.mmb_no                                                                  PostMmbNo
					 , mmb_info.mmb_st_cd                                                               PostMmbStCd
					 , mmb_info.nick                                                                    PostMmbNick
					 , mps.sympty_icon_cd                                                               SymptyIconCd
					 , mps_post.cnt                                                                     SymptyCnt
					 , a.coment_tot_cnt                                                                 ComentCnt
					 , a.regdt                                                                          Regdt
					 , post_file.apnd_file_dv_cd                                                        ApndFileDvCd
					 , post_file.reg_seq                                                        		RegSeq
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), post_file.file_logic_path, '')    FileUrl
					 , count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) FileTotal
					 , row_number() over (partition by a.cart_post_reg_id order by a.regdt)             FileSeq
					`,
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
		Table(`(?) a`, subQ).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물의 게시자 : 탈퇴하였더라도 조회되어야 함.
		Joins(`inner join (select * from mmb_info) mmb_info
						on mmb_info.mmb_reg_id = a.mmb_reg_id`).
		// 이미지 사이즈
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
					on nci.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
		    			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 첨부파일
		Joins(`left join post_file
						on post_file.cart_post_reg_id = a.cart_post_reg_id`).
		Order(`a.regdt desc, post_file.reg_seq asc`)
	err = crdValid.Scan(&postList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BltnAtclListInq --> Scan(&postList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BltnAtclListInq --> Scan(&postList)", postList)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)

	for _, v := range postList {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			reply.PostList = append(reply.PostList, bmlmafiacart.PostList4ShtplBltnAtclListInqReply{
				CartNo:           v.CartNo,
				CartNm:           v.CartNm,
				BrdNo:            v.BrdNo,
				BrdTypCd:         v.BrdTypCd,
				BltnNo:           v.BltnNo,
				PostMmbNo:        v.PostMmbNo,
				PostMmbStCd:      v.PostMmbStCd,
				PostMmbNick:      v.PostMmbNick,
				BlkMmbYn:         v.BlkMmbYn,
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				Ctt:              v.Ctt,
				SymptyIconCd:     v.SymptyIconCd,
				SymptyCnt:        v.SymptyCnt,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
				PostFileList:     postFileList,
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}

		// 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileList4ShtplBltnAtclListInqReply{
					PostApndFileDvCd: v.ApndFileDvCd,
					PostApndFileIdx:  v.RegSeq,
					PostFileUrl:      v.FileUrl,
				})
				fileNum--
			}
			// 첨부파일이 모두 등록되면 게시물 번호를 증가
			if fileNum == 0 {
				postNum++
			}
		} else {
			// 첨부파일이 존재하지 않을 경우 첨부파일 목록을 비우고 게시물 번호 증가
			reply.PostList[postNum].PostFileList = make([]bmlmafiacart.PostFileList4ShtplBltnAtclListInqReply, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostList4ShtplBltnAtclListInqReply, 0)
	}

	return reply, true, "", ""
}

// ShtplBltnAtclListInqV110 : CART-03-004 숏플 게시물 목록 조회
// @Summary :
// @Description :
func ShtplBltnAtclListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.ShtplBltnAtclListInqReq) (
	reply bmlmafiacart.ShtplBltnAtclListInqReplyV110, yn bool, errCd string, errMsg string) {
	var (
		postList  []bmlmafiacart.PostNFile4ShtplBltnAtclListInqReplyV110
		postFiles []bmlmafiacart.PostFileForPostInfoInqV120

		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		Select(`cp.cart_post_reg_id
           , c.cart_reg_id
           , c.cart_no
           , c.cart_nm
           , cp.cart_brd_reg_id
           , cb.brd_no
           , cb.brd_typ_cd
           , cp.bltn_no
           , cp.ctt
           , cp.coment_tot_cnt
           , cp.mmb_reg_id
           , cp.regdt
           , cp.vot_yn
           , cp.file_apnd_yn`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_st_cd = ? and if(isnull(nullif(?, '')), 1=1, cart_no = ?)) c`,
			bcnmafiacart.CartUsing, pRequest.CartNo, pRequest.CartNo).
		// 게시판 종류 : 숏플
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			bcnmafiacart.CartBrdTypeShortPle, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting)

	crdValid = db.
		Select(`a.cart_post_reg_id                                           CartPostRegId
					 , a.cart_no                                                    CartNo
					 , a.cart_nm                                                    CartNm
					 , a.brd_no                                                     BrdNo
					 , a.brd_typ_cd                                                 BrdTypCd
					 , a.bltn_no                                                    BltnNo
					 , mmb_info.mmb_no                                              PostMmbNo
					 , mmb_info.mmb_st_cd                                           PostMmbStCd
					 , mmb_info.nick                                                PostMmbNick
					 , mmb_blk.blk_mmb_reg_id
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)         BlkMmbYn
					, nci.file_logic_path                                           ProfNftCrdImgUrl
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), a.ctt, '')    Ctt
					 , mmb_info.mmb_no                                              PostMmbNo
					 , mmb_info.mmb_st_cd                                           PostMmbStCd
					 , mmb_info.nick                                                PostMmbNick
					 , mps.sympty_icon_cd                                           SymptyIconCd
					 , mps_post.cnt                                                 SymptyCnt
					 , a.coment_tot_cnt                                             ComentCnt
					 , a.regdt                                                      Regdt
					 , a.file_apnd_yn                                               FileApndYn
					`,
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
		Table(`(?) a`, subQ).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물의 게시자 : 탈퇴하였더라도 조회되어야 함.
		Joins(`inner join (select * from mmb_info) mmb_info
						on mmb_info.mmb_reg_id = a.mmb_reg_id`).
		// 이미지 사이즈
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
					on nci.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
		    			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Order(`a.regdt desc`)
	err = crdValid.Scan(&postList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BltnAtclListInq --> Scan(&postList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BltnAtclListInq --> Scan(&postList)", postList)

	_ = utility.RecastStruct(postList, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postList {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiryForOpenCartPost(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn), // 차단회원여부
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostList4ShtplBltnAtclListInqReplyV110, 0)
	}

	return reply, true, "", ""
}

// MainVideoSersInfoListInq : CART-03-005 메인 동영상 시리즈 정보 목록 조회
// @Summary :
// @Description :
func MainVideoSersInfoListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.MainVideoSersInfoListInqReq) (
	bmlmafiacart.MainVideoSersInfoListInqReply, bool, string, string) {
	var (
		reply      bmlmafiacart.MainVideoSersInfoListInqReply
		postNPlans []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles  []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ       *gorm.DB
		mspQ, mmspQ, pspQ, sersPostQ *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	{ // 요청정보 체크
		// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
		if len(pRequest.Srchw) < 1 {
			escStr = ""
		}

		// 기본 페이지정보
		if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
			pRequest.PageNo = 1
			pRequest.Pagerecnum = 10
		}
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	sersPostQ = db.Select(`cp.bltn_no
								, cp.cart_brd_reg_id
								, cp.cart_post_reg_id
								, cp.coment_tot_cnt
								, cp.coment_wrtg_yn
								, cp.ctt
								, cp.file_apnd_yn
								, cp.file_tot_cnt
								, cp.inq_cnt
								, cp.mmb_reg_id
								, cp.moddt
								, cp.modifr
								, cp.post_lvl
								, cp.post_rps_ctgr_cd
								, cp.post_st_cd
								, cp.prts_cart_post_reg_id
								, cp.regdt
								, cp.regr
								, cp.srt_seq
								, cp.sscrp_coment_inq_yn
								, cp.sscrp_post_inq_yn
								, cp.title
								, cp.vot_yn
								`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		Joins(`inner join (select * from cart_post where post_st_cd = ? and post_rps_ctgr_cd = ? and post_lvl = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting, bcnmafiacart.PostCatgyMTVSers, 1).
		Joins(`inner join (select * from cart_post where post_st_cd = ? and post_rps_ctgr_cd = ? and post_lvl = ?) cps
						on cps.prts_cart_post_reg_id = cp.cart_post_reg_id
							and cps.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting, bcnmafiacart.PostCatgyMTVSers, 2).
		Group(`cp.prts_cart_post_reg_id, cp.title`)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cp.regdt desc")).
		Select(`cb.brd_typ_cd
						, c.cart_reg_id
						, c.cart_no
						, c.cart_nm
						, cb.cart_brd_reg_id
						, cb.brd_nm
						, cp.cart_post_reg_id
						, cb.brd_no
						, cp.bltn_no
						, nci.file_logic_path
						, mi.mmb_reg_id
						, mi.mmb_no
						, mi.mmb_st_cd
						, mi.nick
						, cp.title
						, cp.ctt
						, cp.inq_cnt
						, cp.file_apnd_yn
					   , cp.sscrp_post_inq_yn
					   , cp.sscrp_coment_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						, cp.post_lvl
						, cp.post_rps_ctgr_cd
						, cp.srt_seq
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중, 시리즈, 레빌1
		Joins(`inner join (?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, sersPostQ).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
						on mpv.cart_reg_id = a.cart_reg_id
						and mpv.post_vot_reg_id = pv.post_vot_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
		     			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

	crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
						, a.post_lvl																	PostLvl
						, a.post_rps_ctgr_cd															CtgrCd
						, a.srt_seq																		SrtSeq
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		// 구독게시판
		bcnmafiacart.CartBrdTypeSscrp,
		// 구독 게시물 공개인지 확인
		bcnmafiacart.FlagY,
		// 카르텔 가입 후 구독 멘트
		bcnmafiacart.SscrpPostNeedJoinPlanNCart,
		// 차단회원의 게시물 안내
		bcnmafiacart.BlkPost,
		// 구독게시판
		bcnmafiacart.CartBrdTypeSscrp,
		// 구독 게시물 공개인지 확인
		bcnmafiacart.FlagY,
		// 카르텔 가입 후 구독 멘트
		bcnmafiacart.SscrpPostNeedJoinPlanNCart,
		// 차단회원의 게시물 안내
		bcnmafiacart.BlkPost,
		// 회원투표상태코드 : 투표전
		bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
		bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		// 회원게시물구독여부
		bcnmafiacart.FlagN,
		// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
		nil, nil,
	)

	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostListForMainVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

// MainVideoShrtEpsodListInq : CART-03-006 메인 동영상 단편 에피소드 목록 조회
// @Summary :
// @Description :
func MainVideoShrtEpsodListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.MainVideoSersInfoListInqReq) (
	bmlmafiacart.MainVideoSersInfoListInqReply, bool, string, string) {
	var (
		reply      bmlmafiacart.MainVideoSersInfoListInqReply
		postNPlans []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles  []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ      *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	{ // 요청정보 체크
		// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
		if len(pRequest.Srchw) < 1 {
			escStr = ""
		}

		// 기본 페이지정보
		if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
			pRequest.PageNo = 1
			pRequest.Pagerecnum = 10
		}
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cp.regdt desc")).
		Select(`cb.brd_typ_cd
						, c.cart_reg_id
						, c.cart_no
						, c.cart_nm
						, cb.cart_brd_reg_id
						, cb.brd_nm
						, cp.cart_post_reg_id
						, cb.brd_no
						, cp.bltn_no
						, prtscp.bltn_no			PrtsPostNo
						, nci.file_logic_path
						, mi.mmb_reg_id
						, mi.mmb_no
						, mi.mmb_st_cd
						, mi.nick
						, cp.title
						, cp.ctt
						, cp.inq_cnt
						, cp.file_apnd_yn
					   , cp.sscrp_post_inq_yn
					   , cp.sscrp_coment_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						, cp.post_lvl
						, cp.post_rps_ctgr_cd
						, cp.srt_seq
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중, (시리즈, 레빌2) 또는 단편
		Joins(`inner join (select * from cart_post where post_st_cd = ? and ((post_rps_ctgr_cd = ? and post_lvl = ?) or post_rps_ctgr_cd = ?)) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting, bcnmafiacart.PostCatgyMTVSers, 2, bcnmafiacart.PostCatgyMTVShrt).
		// 부모게시물
		Joins(`left join cart_post prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
						on mpv.cart_reg_id = a.cart_reg_id
						and mpv.post_vot_reg_id = pv.post_vot_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
		     			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

	crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.PrtsPostNo 																	PrtsPostNo
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
						, a.post_lvl																	PostLvl
						, a.post_rps_ctgr_cd															CtgrCd
						, a.srt_seq																		SrtSeq
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		// 구독게시판
		bcnmafiacart.CartBrdTypeSscrp,
		// 구독 게시물 공개인지 확인
		bcnmafiacart.FlagY,
		// 카르텔 가입 후 구독 멘트
		bcnmafiacart.SscrpPostNeedJoinPlanNCart,
		// 차단회원의 게시물 안내
		bcnmafiacart.BlkPost,
		// 구독게시판
		bcnmafiacart.CartBrdTypeSscrp,
		// 구독 게시물 공개인지 확인
		bcnmafiacart.FlagY,
		// 카르텔 가입 후 구독 멘트
		bcnmafiacart.SscrpPostNeedJoinPlanNCart,
		// 차단회원의 게시물 안내
		bcnmafiacart.BlkPost,
		// 회원투표상태코드 : 투표전
		bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
		bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		// 회원게시물구독여부
		bcnmafiacart.FlagN,
		// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
		nil, nil,
	)

	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostListForMainVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

// MainVideoEpsodShrtListInq : CART-03-007 메인 동영상 에피소드 단편 목록 조회
// @Summary :
// @Description :
func MainVideoEpsodShrtListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.MainVideoEpsodShrtListInqReq) (
	bmlmafiacart.MainVideoEpsodShrtListInqReply, bool, string, string) {
	var (
		reply      bmlmafiacart.MainVideoEpsodShrtListInqReply
		postNPlans []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles  []bmlmafiacart.PostFileForPostInfoInqV120

		err         error
		enc, encNew *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ      *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	{ // 요청정보 체크
		// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
		if len(pRequest.Srchw) < 1 {
			escStr = ""
		}

		// 기본 페이지정보
		if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
			pRequest.PageNo = 1
			pRequest.Pagerecnum = 10
		}
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cp.regdt desc")).
		Select(`cb.brd_typ_cd
						, c.cart_reg_id
						, c.cart_no
						, c.cart_nm
						, cb.cart_brd_reg_id
						, cb.brd_nm
						, cp.cart_post_reg_id
						, cb.brd_no
						, cp.bltn_no
						, prtscp.bltn_no		PrtsPostNo
						, nci.file_logic_path
						, mi.mmb_reg_id
						, mi.mmb_no
						, mi.mmb_st_cd
						, mi.nick
						, cp.title
						, cp.ctt
						, cp.inq_cnt
						, cp.file_apnd_yn
					   , cp.sscrp_post_inq_yn
					   , cp.sscrp_coment_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						, cp.post_lvl
						, cp.post_rps_ctgr_cd
						, cp.srt_seq
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 부모게시물 번호, 상태 게시중, 시리즈, 레빌1, 작성자 본인
		Joins(`inner join (select * from cart_post where post_st_cd = ? and post_rps_ctgr_cd = ? and if(? = '' or ? is null, 1=1, post_lvl = ?)) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`,
			bcnmafiacart.CartPosting,
			pRequest.CtgrCd,
			pRequest.PostLvl, pRequest.PostLvl, pRequest.PostLvl).
		// 자식게시물
		Joins(`left join cart_post prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
						on mpv.cart_reg_id = a.cart_reg_id
						and mpv.post_vot_reg_id = pv.post_vot_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
		     			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

	crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.PrtsPostNo 											PrtsPostNo
						, a.title	 												PostTitle
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, a.post_lvl 												PostLvl
						, a.post_rps_ctgr_cd 										CtgrCd
						, a.srt_seq 												SrtSeq
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		// 구독게시판
		bcnmafiacart.CartBrdTypeSscrp,
		// 구독 게시물 공개인지 확인
		bcnmafiacart.FlagY,
		// 카르텔 가입 후 구독 멘트
		bcnmafiacart.SscrpPostNeedJoinPlanNCart,
		// 차단회원의 게시물 안내
		bcnmafiacart.BlkPost,
		// 구독게시판
		bcnmafiacart.CartBrdTypeSscrp,
		// 구독 게시물 공개인지 확인
		bcnmafiacart.FlagY,
		// 카르텔 가입 후 구독 멘트
		bcnmafiacart.SscrpPostNeedJoinPlanNCart,
		// 차단회원의 게시물 안내
		bcnmafiacart.BlkPost,
		// 회원투표상태코드 : 투표전
		bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
		bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		// 회원게시물구독여부
		bcnmafiacart.FlagN,
		// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
		nil, nil,
	)

	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	for _, v := range postNPlans {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PrtsPostNPost, 0)
	}

	subQ = nil
	crdValid = nil
	postNPlans = make([]bmlmafiamtv.PostForVideoSersInfoListInqReply, 0)

	if len(reply.PostList) > 0 {

		for j, p := range reply.PostList {
			// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
			subQ = db.
				Select(`cb.brd_typ_cd
						, c.cart_reg_id
						, c.cart_no
						, c.cart_nm
						, cb.cart_brd_reg_id
						, cb.brd_nm
						, cp.cart_post_reg_id
						, cb.brd_no
						, cp.bltn_no
						, prtscp.bltn_no		PrtsPostNo
						, nci.file_logic_path
						, mi.mmb_reg_id
						, mi.mmb_no
						, mi.mmb_st_cd
						, mi.nick
						, cp.title
						, cp.ctt
						, cp.inq_cnt
						, cp.file_apnd_yn
					   , cp.sscrp_post_inq_yn
					   , cp.sscrp_coment_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						, cp.post_lvl
						, cp.post_rps_ctgr_cd
						, cp.srt_seq
						`).
				// 카르텔 상태 운영중
				Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
				// 게시판 종류 공지사항이 아닌 게시판
				Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
					// 동영상
					bcnmafiacart.CartBrdTypesVideo,
					bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
				// 게시물 부모게시물 번호, 상태 게시중, 시리즈, 레빌1, 작성자 본인
				Joins(`inner join (select * from cart_post where post_st_cd = ? and post_rps_ctgr_cd = ? and post_lvl = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting, p.CtgrCd, p.PostLvl+1).
				// 자식게시물
				Joins(`left join cart_post prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`).
				// 게시물의 게시자
				Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
				// 게시자의 프로필 이미지
				Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
					string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
				Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
					utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
					utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
				Order(`cp.srt_seq asc`)

			crdValid = db.
				Table(`(?) a`, subQ).
				// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
				Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
				// 회원의 게시물 투표 : 투표함
				Joins(`left join (select * from mmb_post_vot where mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
						on mpv.cart_reg_id = a.cart_reg_id
						and mpv.post_vot_reg_id = pv.post_vot_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
				// 회원 투표 상태
				Joins(`left join com_cd_info ccimvsc
		     			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
				// 투표 상태
				Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
				// 게시물의 공감수
				Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
				// 게시물에 대한 요청자의 공감
				Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
				// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
				Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
				// 게시물에 대한 나의 구독
				Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

			crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.PrtsPostNo 											PrtsPostNo
						, a.title	 												PostTitle
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, a.post_lvl 												PostLvl
						, a.post_rps_ctgr_cd 										CtgrCd
						, a.srt_seq 												SrtSeq
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
				// 구독게시판
				bcnmafiacart.CartBrdTypeSscrp,
				// 구독 게시물 공개인지 확인
				bcnmafiacart.FlagY,
				// 카르텔 가입 후 구독 멘트
				bcnmafiacart.SscrpPostNeedJoinPlanNCart,
				// 차단회원의 게시물 안내
				bcnmafiacart.BlkPost,
				// 구독게시판
				bcnmafiacart.CartBrdTypeSscrp,
				// 구독 게시물 공개인지 확인
				bcnmafiacart.FlagY,
				// 카르텔 가입 후 구독 멘트
				bcnmafiacart.SscrpPostNeedJoinPlanNCart,
				// 차단회원의 게시물 안내
				bcnmafiacart.BlkPost,
				// 회원투표상태코드 : 투표전
				bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
				bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
				// 투표상태 : 종료
				bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
				bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
				// 회원게시물구독여부
				bcnmafiacart.FlagN,
				// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
				nil, nil,
			)

			err = crdValid.Scan(&postNPlans).Error
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

			// 게시물
			_ = utility.RecastStruct(postNPlans, &reply.PostList[j].PostList)

			// 게시물 첨부파일
			for _, v := range postNPlans {
				if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
					// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
					if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
						IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
						postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
							v.CartPostRegId, // 게시물등록아이디
							ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
							IsTrueString(v.BlkMmbYn),    // 차단회원여부
							v.BrdTypCd,                  // 게시판구분코드
							IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
							IsTrueString(v.AdminAuthYn), // 운영자 여부
							v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
						)
						for k, w := range reply.PostList[j].PostList {
							if reply.PostList[j].PostList[k].PostFileList == nil {
								reply.PostList[j].PostList[k].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
							}
							if IsSameString(v.BltnNo, w.BltnNo) {
								reply.PostList[j].PostList[k].PostFileList = postFiles
								continue
							}
						}
					} else {
						postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
				}
			}

			if len(reply.PostList[j].PostList) < 1 || reply.PostList[j].PostList == nil {
				reply.PostList[j].PostList = make([]bmlmafiacart.PostListForMainVideoSersInfoListInqReply, 0)
			}
		}
	}

	return reply, true, "", ""
}

// CartInfoInqV110 : CART-04-001	카르텔  정보  조회
// @Summary :
// @Description : 가입되지 않은 마피아 회원(시민)도 조회 가능해야 함.
func CartInfoInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartInfoInqReq) (bmlmafiacart.CartInfoInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.CartInfoInqReplyV110
	)

	return reply, true, "", ""
}

// CartInfoInqV120 : CART-04-001	카르텔  정보  조회
// @Summary :
// @Description : 가입되지 않은 마피아 회원(시민)도 조회 가능해야 함.
func CartInfoInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartInfoInqReq) (bmlmafiacart.CartInfoInqReplyV120, bool, string, string) {
	var reply bmlmafiacart.CartInfoInqReplyV120

	return reply, true, "", ""
}

// CartInfoInqV121 : CART-04-001	카르텔  정보  조회
// @Summary :
// @Description : 가입되지 않은 마피아 회원(시민)도 조회 가능해야 함.
func CartInfoInqV121(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartInfoInqReqV121) (bmlmafiacart.CartInfoInqReplyV120, bool, string, string) {
	var (
		reply                  bmlmafiacart.CartInfoInqReplyV120
		cartNEntyV110          bmlmafiacart.CartNEntyV110
		cartInfo               bmlmafiacart.CartInfoForCartInfoInqV110
		cartChatRoom           bmlmafiacart.CartChatRoom
		cartInfoPlanNChatRooms []bmlmafiacart.CartInfoForCartInfoNPlanNChatRoomInqV120
		notiMttrs              []bmlmafiacart.NotiMttrForCartInfoInqV110
		postNPlans             []bmlmafiacart.NtryMmbCartNrstPostV120
		postFiles              []bmlmafiacart.PostFileForPostInfoInqV120
		ntryCart               dbmlmafiacart.MmbNtryCartInfo
		// cart               dbmlmafiacart.Cart
		err          error
		txErr        error
		enc          *utility.ErrNCode
		srvrTime     time.Time
		rlseYn       = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		cartAcqsScor int64

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, tx, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ    *gorm.DB
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

	// 회원이 가입한 카르텔 구독 플랜
	sscrpQ = db.Select(`msp.sscrp_plan_reg_id
							, msp.mmb_reg_id
							, sp.cart_reg_id
							, sp.sscrp_plan_no
							, sp.sscrp_plan_nm
							, sp.sscrp_plan_lvl
							, sp.sscrp_plan_st_cd
							, msp.mmb_sscrp_st_cd
							, msp.strdt
							, msp.enddt`).
		Table(`(select * from sscrp_plan where sscrp_plan_st_cd = ?) sp`, bcnmafiacart.SscrpPlanStSale).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
                                        on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id
						`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

	// 카르텔의 정보
	// 가입상태가 탈퇴, 강제탈퇴인 경우는 가입을 할 수 있도록 상태코드를 빈값으로 반환하도록 예외처리함
	err = db.Select(`c.cart_nm 			CartNm
						, c.cart_destn 			CartDestn
						, if( mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, "", mnci.cart_ntry_st_cd) 	CartNtryStCd
						, if( mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, "", ccicnsc.com_cd_nm) 	CartNtryStNm
						, c.cart_lvl_cd
						, ccilvl.com_cd_nm 		CartLvlNm
						, c.cur_mmb_cnt 		CurMmbCnt
						, c.cncrn_sphr_cd 		CartCncrnSphrCd
						, ciw.img_logic_path 	CartWebImgUrl
						, cim.img_logic_path 	CartMbleImgUrl
						, cip.img_logic_path 	CartProfImgUrl
						, c.ntry_apv_yn 		NtryApvYn
						, cc.cart_chat_room_no  CartChatRoomNo
						, if(isnull(sp.sscrp_plan_reg_id), ?, if(isnull(pp.sscrp_plan_reg_id), if(isnull(cmg.cart_mmb_grd_reg_id), ?, ?), ?)) CartSscrpPlanNtryPosbYn
						, if(isnull(pp.sscrp_plan_reg_id), ?, ?) MmbCartSscrpYn
						, ifnull(datediff(pp.enddt, curdate()), 0) MmbCartSscrpRmndDayCnt
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
						`,
		// 카르텔 가입상태코드
		bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned,
		// 카르텔 가입상태명
		bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned,
		// 카르텔 구독플랜가입가능여부 (개설자, 구독자는 플랜 구매할 필요 없음)
		// 1. 카르텔의 플랜이 없으면 가입불가능.
		// 2. 요청자가 이미 구독중인 플랜이 있다면 구독 불가능.
		// 3. 개설자이면 항상 노
		bcnmafiacart.FlagN,
		bcnmafiacart.FlagY, bcnmafiacart.FlagN,
		bcnmafiacart.FlagY,
		// 플랜유무
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 회원가입카르텔정보
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 채팅방 : 오픈 채팅방, 카르텔 채팅방 상태 사용중
		Joins(`left join (select * from cart_chat where cart_reg_id = ? and cart_chat_room_dv_cd = ? and cart_chat_room_st_cd = ?) cc
					on cc.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.CartChatDvCdOpen, bcnmafiacart.CartChatUsing).
		// 카르텔 백그라운드 이미지 : 웹
		Joins(`left join (select * from cart_img where cart_reg_id = ? and img_resol_cd = ?) ciw
					on ciw.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId,
			string(ImgSizeMapV120[bcnmafiamem.CntnDvWeb][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeTopBackgroundAtCartHome])).
		// 카르텔 백그라운드 이미지 : 모바일
		Joins(`left join (select * from cart_img where cart_reg_id = ? and img_resol_cd = ?) cim
					on cim.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId,
			string(ImgSizeMapV120[bcnmafiamem.CntnDvApp][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeTopBackgroundAtCartHome])).
		// 카르텔 프로필 이미지 : 공통
		Joins(`left join (select * from cart_img where cart_reg_id = ? and img_resol_cd = ?) cip
					on cip.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 카르텔 가입상태명
		Joins(`left join com_cd_info ccicnsc
					on ccicnsc.com_cd = mnci.cart_ntry_st_cd`).
		// 카르텔 등급명
		Joins(`left join com_cd_info ccilvl
					on ccilvl.com_cd = c.cart_lvl_cd`).
		// 회원이 가입한 카르텔 구독 플랜
		Joins(`left join (?) pp
					on pp.mmb_reg_id = mnci.mmb_reg_id
                       and pp.cart_reg_id = mnci.cart_reg_id`, sscrpQ).
		// 카르텔의 구독플랜 : 판매중, 조회할 카르텔 레벨 1(해당 카르텔의 구독플랜이 있는지만 확인하기 위한 용도)
		Joins(`left join (select * from sscrp_plan where sscrp_plan_st_cd = ? and cart_reg_id = ? and sscrp_plan_lvl = ?) sp
					on c.cart_reg_id = sp.cart_reg_id`, bcnmafiacart.SscrpPlanStSale, cartNEntyV110.CartRegId, 1).
		// 카르텔 개설자 등급 조회
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and cart_mmb_dv_cd = ? and use_yn = ?) cmg
					on cmg.cart_reg_id = c.cart_reg_id
						and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartMmbDvMaster, bcnmafiacart.FlagY).
		Order(`cc.srt_seq asc`).
		Find(&cartInfoPlanNChatRooms).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Find(&cartInfo)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&cartInfo)", cartInfo)

	if len(cartInfoPlanNChatRooms) < 1 {
		return reply, true, "", ""
	}

	for i, u := range cartInfoPlanNChatRooms {
		if i == 0 {
			_ = utility.RecastStruct(u, &reply)
		}
		cartChatRoom.CartChatRoomNo = u.CartChatRoomNo
		reply.CartChatRoomList = append(reply.CartChatRoomList, cartChatRoom)
	}

	// 카르텔 공지사항 목록 조회 + 카르텔 정보. 카르텔상태 : 운영중, 게시판종류 : 공지사항, 게시물상태 : 게시중
	crdValid = db.
		Select(`cb.brd_typ_cd 												BrdTypCd
						, cb.brd_no 													BrdNo
						, cp.bltn_no 													BltnNo
						, mi.mmb_no 													PostMmbNo
						, mi.nick 														PostMmbNick
						, cp.title 														PostTitle
						, if (date_format(cp.regdt, '%Y-%m-%d') >= curdate(), ?, ?)		NewPostYn
						, cp.regdt														NotiMttrRegdt
						, cp.vot_yn														VotYn
						, if(cp.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))								MmbVotStCd
						, if(cp.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))								MmbVotStNm
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, pv.vot_st_cd)				VotStCd
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, ccivsc.com_cd_nm)			VotStNm
						`, bcnmafiacart.FlagY, bcnmafiacart.FlagN,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.VotEnded, bcnmafiacart.VotEndedNm,
		).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = cp.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = c.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 게시자
		Joins(`inner join (select * from mmb_info) mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시판 권한 : 시민 - 가입하지 않은 사용자도 조회할 수 있기 때문
		//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cba
		//			on cba.cart_brd_reg_id = cb.cart_brd_reg_id
		//			and cba.cart_mmb_grd_cd = ?`, bcnmafiacart.FlagY, bcnmafiacart.CartMmbLvCommon).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
					on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId)

	// 페이지 정보가 있으면 적용
	if !utility.IsStructEmpty(pRequest.NotiMttrListPage) {
		crdValid = crdValid.Scopes(utility.MblePaginate(int(pRequest.NotiMttrListPage.PageNo), int(pRequest.NotiMttrListPage.Pagerecnum), `cp.regdt desc`))
	} else {
		crdValid = crdValid.Order(`cp.regdt desc`)
	}
	err = crdValid.Scan(&notiMttrs).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&notiMttrs)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&notiMttrs)", notiMttrs)

	for _, v := range notiMttrs {
		// 공지사항 목록
		if len(v.BltnNo) > 0 {
			reply.NotiMttrList = append(reply.NotiMttrList, bmlmafiacart.NotiMttrForCartInfoInqV110{
				BrdTypCd:      v.BrdTypCd,
				BrdNo:         v.BrdNo,
				BltnNo:        v.BltnNo,
				PostMmbNo:     v.PostMmbNo,
				PostMmbNick:   v.PostMmbNick,
				PostTitle:     v.PostTitle,
				NewPostYn:     v.NewPostYn,
				NotiMttrRegdt: v.NotiMttrRegdt,
				PostListVotInfo: bmlmafiacart.PostListVotInfo{
					VotYn:      v.VotYn,
					MmbVotStCd: v.MmbVotStCd,
					MmbVotStNm: v.MmbVotStNm,
					VotStCd:    v.VotStCd,
					VotStNm:    v.VotStNm,
				},
			})
		}
	}

	if len(reply.NotiMttrList) < 1 || reply.NotiMttrList == nil {
		reply.NotiMttrList = make([]bmlmafiacart.NotiMttrForCartInfoInqV110, 0)
	}

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	crdValid = db.
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and (brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ?) and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEntyV110.CartRegId,
			// 한줄응원, 일반, 스토리, 구독
			bcnmafiacart.CartBrdTypesSingleLine, bcnmafiacart.CartBrdTypesNormal, bcnmafiacart.CartBrdTypesStory, bcnmafiacart.CartBrdTypesSscrp,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = cp.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = c.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cp.cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`left join mmb_info mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cp.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 이미지 사이즈
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
					on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시판 권한 : 시민 - 가입하지 않은 사용자도 조회할 수 있기 때문
		//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cba
		//			on cba.cart_brd_reg_id = cb.cart_brd_reg_id
		//			and cba.cart_mmb_grd_cd = ?`, bcnmafiacart.FlagY, bcnmafiacart.CartMmbLvCommon).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = c.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ)

	// 미가입 맴버이면 구독 확인 안함
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		crdValid = crdValid.Select(`cb.brd_typ_cd                                                                    BrdTypCd
						, c.cart_reg_id 																CartRegId
						, c.cart_no 																		CartNo
						, c.cart_nm 																		CartNm
						, cb.cart_brd_reg_id 																CartBrdRegId
						, cb.brd_nm 																		BrdNm
						, cp.cart_post_reg_id 																CartPostRegId
						, cb.brd_no                                                                         BrdNo
						, cp.bltn_no                                                                       BltnNo
						, nci.file_logic_path                                                               ProfNftCrdImgUrl
						, mi.mmb_no                                                                        PostMmbNo
						, mi.mmb_st_cd                                                                     PostMmbStCd
						, mi.nick                                                                          PostMmbNick
						, mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(cb.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(cp.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, cp.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, cp.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt 
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, cp.coment_tot_cnt                                                                ComentCnt
						, cp.regdt								                                           Regdt
						, cp.vot_yn								                                           VotYn
						, if(cp.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(cp.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, cp.file_apnd_yn                                                                  FileApndYn
				   , cp.sscrp_post_inq_yn 	BdyRlseYn
				   , cp.sscrp_coment_inq_yn 	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil,
		)
	} else {
		// 카르텔 맴버이면 권한 및 구독 조회
		crdValid = crdValid.Select(`cb.brd_typ_cd                                                                    BrdTypCd
						, c.cart_reg_id 																CartRegId
						, c.cart_no 																		CartNo
						, c.cart_nm 																		CartNm
						, cb.cart_brd_reg_id 																CartBrdRegId
						, cb.brd_nm 																		BrdNm
						, cp.cart_post_reg_id 																CartPostRegId
						, cb.brd_no                                                                         BrdNo
						, cp.bltn_no                                                                       BltnNo
						, nci.file_logic_path                                                               ProfNftCrdImgUrl
						, mi.mmb_no                                                                        PostMmbNo
						, mi.mmb_st_cd                                                                     PostMmbStCd
						, mi.nick                                                                          PostMmbNick
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(cb.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, cp.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(cp.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, cp.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, cp.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, cp.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
						, mps.sympty_icon_cd                                                               	SymptyIconCd
						, mps_post.cnt                                                                     	SymptyCnt
						, cp.coment_tot_cnt                                                                	ComentCnt
						, cp.regdt								                                           	Regdt
						, cp.vot_yn								                                        	VotYn
						, if(cp.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))								MmbVotStCd
						, if(cp.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))								MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, cp.file_apnd_yn                                                                   FileApndYn
					   , cp.sscrp_post_inq_yn 																BdyRlseYn
					   , cp.sscrp_coment_inq_yn 															ComentRlseYn
						, cbai.admn_auth_yn																	AdminAuthYn
						, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독게시글 내용 공개
			bcnmafiacart.FlagY,
			// 요청자가 운영자, 개설자 인지 여부
			bcnmafiacart.FlagY,
			// 플랜구독자가 아니면 구독멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 차단된 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

	// 페이지 정보가 있으면 적용
	if !utility.IsStructEmpty(pRequest.PostListPage) {
		crdValid = crdValid.Scopes(utility.MblePaginate(int(pRequest.PostListPage.PageNo), int(pRequest.PostListPage.Pagerecnum), `cp.regdt desc`))
	} else {
		crdValid = crdValid.Order(`cp.regdt desc`)
	}
	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			// 비공개 게시물이어도 첨부파일이 나와야 한다고 하ㅕ 수정함
			if !( /*IsSame(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||*/
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartInfoInqV120, 0)
	}

	// 가입한 사용자만 방문수 체크됨. 가입하지 않은 사용자는 체크 불가함.
	ntryCart.CartRegId = cartNEntyV110.CartRegId
	ntryCart.MmbRegId = pMmbInfo.MmbRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&ntryCart)", ntryCart)
	err = db.Limit(1).Find(&ntryCart).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&ntryCart) ntryCart.CartRegId, ntryCart.MmbRegId", ntryCart.CartRegId, pMmbInfo.MmbRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Find(&ntryCart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&ntryCart)", ntryCart)
	// 참여중 일 때 방문수 기록되므로 참여중인지 확인
	if strings.Compare(ntryCart.CartNtryStCd, bcnmafiacart.CartNtryStJoined) == 0 {
		// 최근방문일 검사
		if ntryCart.NrstVistdt != nil && ntryCart.NrstVistdt.Valid {
			// 당일방문 기록이 없다면 방문 증가 처리 하기 위함.
			// 당일 방문기록이 있다면 프로세스 종료 : 최근방문일+1일이 오늘과 크거나 같지 않다면 방문회수를 갱신하지 않고 응답 반환
			if !nowIsAfterDays(db, ntryCart.NrstVistdt.Time, 1) {
				return reply, true, "", ""
			}
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)

		// DB 트랜잭션 시작
		tx = db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
			}

			if enc != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
				if !enc.TxSucess() {
					tx.Rollback()
					return
				}
			}

			txErr = tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
				return
			}
		}()

		if err = tx.Error; err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		var scoreInt int64 // 카르텔 점수
		scoreInt, enc = GetScorAndAddHistoryV110(tx, bcnmafiacart.VistScor, pMmbInfo, ntryCart.CartRegId, srvrTime)
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> GetScorAndAddHistoryV110", enc.TxSucess(), enc.Name(), enc.Error())
			// return reply, false, enc.Code(), enc.Msg()
		}

		// 카르텔 점수 반영
		cartAcqsScor = ntryCart.CartAcqsScor + scoreInt

		// 점수
		ntryCart.CartAcqsScor = cartAcqsScor
		// 방문회수 증가
		ntryCart.VistTcnt = ntryCart.VistTcnt + 1
		// 최근방문일시는 사실상 방문카운팅한 시간임
		ntryCart.NrstVistdt = &sql.NullTime{Time: srvrTime, Valid: true}
		ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
		ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Updates(&ntryCart)", ntryCart)
		crdValid = tx.Updates(&ntryCart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Updates(&ntryCart)", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Updates(&ntryCart)", bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg, errors.New("서버 오류 - 회원의 카르텔 방문에 따른 방문수 업데이트 실패"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	return reply, true, "", ""
}

// CartInfoInqV122 : CART-04-001	카르텔  정보  조회
// @Summary : 응답에 신규등록 공지사항/게시물 여부와 갯수 추가
// @Description : 가입되지 않은 마피아 회원(시민)도 조회 가능해야 함.
func CartInfoInqV122(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartInfoInqReqV121) (bmlmafiacart.CartInfoInqReplyV122, bool, string, string) {
	var (
		reply                  bmlmafiacart.CartInfoInqReplyV122
		cartNEntyV110          bmlmafiacart.CartNEntyV110
		cartInfo               bmlmafiacart.CartInfoForCartInfoInqV110
		cartChatRoom           bmlmafiacart.CartChatRoom
		cartInfoPlanNChatRooms []bmlmafiacart.CartInfoForCartInfoNPlanNChatRoomInqV120
		notiMttrs              []bmlmafiacart.NotiMttrForCartInfoInqV122
		postNPlans             []bmlmafiacart.NtryMmbCartNrstPostV122
		postFiles              []bmlmafiacart.PostFileForPostInfoInqV120
		ntryCart               dbmlmafiacart.MmbNtryCartInfo
		// cart               dbmlmafiacart.Cart
		err          error
		txErr        error
		enc          *utility.ErrNCode
		srvrTime     time.Time
		rlseYn       = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		cartAcqsScor int64

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, tx, sscrpQ, postQ *gorm.DB
		mspQ, mmspQ, pspQ           *gorm.DB
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

	// 회원이 가입한 카르텔 구독 플랜
	sscrpQ = db.Select(`msp.sscrp_plan_reg_id
							, msp.mmb_reg_id
							, sp.cart_reg_id
							, sp.sscrp_plan_no
							, sp.sscrp_plan_nm
							, sp.sscrp_plan_lvl
							, sp.sscrp_plan_st_cd
							, msp.mmb_sscrp_st_cd
							, msp.strdt
							, msp.enddt`).
		Table(`(select * from sscrp_plan where sscrp_plan_st_cd = ?) sp`, bcnmafiacart.SscrpPlanStSale).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
                                        on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id
						`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

	// 카르텔의 정보
	// 가입상태가 탈퇴, 강제탈퇴인 경우는 가입을 할 수 있도록 상태코드를 빈값으로 반환하도록 예외처리함
	err = db.Select(`c.cart_nm 			CartNm
						, c.cart_destn 			CartDestn
						, if( mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, "", mnci.cart_ntry_st_cd) 	CartNtryStCd
						, if( mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, "", ccicnsc.com_cd_nm) 	CartNtryStNm
						, c.cart_lvl_cd
						, ccilvl.com_cd_nm 		CartLvlNm
						, c.cur_mmb_cnt 		CurMmbCnt
						, c.cncrn_sphr_cd 		CartCncrnSphrCd
						, ciw.img_logic_path 	CartWebImgUrl
						, cim.img_logic_path 	CartMbleImgUrl
						, cip.img_logic_path 	CartProfImgUrl
						, c.ntry_apv_yn 		NtryApvYn
						, cc.cart_chat_room_no  CartChatRoomNo
						, if(isnull(sp.sscrp_plan_reg_id), ?, if(isnull(pp.sscrp_plan_reg_id), if(isnull(cmg.cart_mmb_grd_reg_id), ?, ?), ?)) CartSscrpPlanNtryPosbYn
						, if(isnull(pp.sscrp_plan_reg_id), ?, ?) MmbCartSscrpYn
						, ifnull(datediff(pp.enddt, curdate()), 0) MmbCartSscrpRmndDayCnt
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
						`,
		// 카르텔 가입상태코드
		bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned,
		// 카르텔 가입상태명
		bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned,
		// 카르텔 구독플랜가입가능여부 (개설자, 구독자는 플랜 구매할 필요 없음)
		// 1. 카르텔의 플랜이 없으면 가입불가능.
		// 2. 요청자가 이미 구독중인 플랜이 있다면 구독 불가능.
		// 3. 개설자이면 항상 노
		bcnmafiacart.FlagN,
		bcnmafiacart.FlagY, bcnmafiacart.FlagN,
		bcnmafiacart.FlagY,
		// 플랜유무
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 회원가입카르텔정보
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 채팅방 : 오픈 채팅방, 카르텔 채팅방 상태 사용중
		Joins(`left join (select * from cart_chat where cart_reg_id = ? and cart_chat_room_dv_cd = ? and cart_chat_room_st_cd = ?) cc
					on cc.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.CartChatDvCdOpen, bcnmafiacart.CartChatUsing).
		// 카르텔 백그라운드 이미지 : 웹
		Joins(`left join (select * from cart_img where cart_reg_id = ? and img_resol_cd = ?) ciw
					on ciw.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId,
			string(ImgSizeMapV120[bcnmafiamem.CntnDvWeb][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeTopBackgroundAtCartHome])).
		// 카르텔 백그라운드 이미지 : 모바일
		Joins(`left join (select * from cart_img where cart_reg_id = ? and img_resol_cd = ?) cim
					on cim.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId,
			string(ImgSizeMapV120[bcnmafiamem.CntnDvApp][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeTopBackgroundAtCartHome])).
		// 카르텔 프로필 이미지 : 공통
		Joins(`left join (select * from cart_img where cart_reg_id = ? and img_resol_cd = ?) cip
					on cip.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 카르텔 가입상태명
		Joins(`left join com_cd_info ccicnsc
					on ccicnsc.com_cd = mnci.cart_ntry_st_cd`).
		// 카르텔 등급명
		Joins(`left join com_cd_info ccilvl
					on ccilvl.com_cd = c.cart_lvl_cd`).
		// 회원이 가입한 카르텔 구독 플랜
		Joins(`left join (?) pp
					on pp.mmb_reg_id = mnci.mmb_reg_id
                       and pp.cart_reg_id = mnci.cart_reg_id`, sscrpQ).
		// 카르텔의 구독플랜 : 판매중, 조회할 카르텔 레벨 1(해당 카르텔의 구독플랜이 있는지만 확인하기 위한 용도)
		Joins(`left join (select * from sscrp_plan where sscrp_plan_st_cd = ? and cart_reg_id = ? and sscrp_plan_lvl = ?) sp
					on c.cart_reg_id = sp.cart_reg_id`, bcnmafiacart.SscrpPlanStSale, cartNEntyV110.CartRegId, 1).
		// 카르텔 개설자 등급 조회
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and cart_mmb_dv_cd = ? and use_yn = ?) cmg
					on cmg.cart_reg_id = c.cart_reg_id
						and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartMmbDvMaster, bcnmafiacart.FlagY).
		Order(`cc.srt_seq asc`).
		Find(&cartInfoPlanNChatRooms).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Find(&cartInfo)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&cartInfo)", cartInfo)

	if len(cartInfoPlanNChatRooms) < 1 {
		return reply, true, "", ""
	}

	for i, u := range cartInfoPlanNChatRooms {
		if i == 0 {
			_ = utility.RecastStruct(u, &reply)
		}
		cartChatRoom.CartChatRoomNo = u.CartChatRoomNo
		reply.CartChatRoomList = append(reply.CartChatRoomList, cartChatRoom)
	}

	// 공지사항 활성 여부 - 기본값 비활성
	reply.NotiMttrActvYn = bcnmafiacart.FlagN

	// 카르텔 비회원인 경우 신규정보 제공하지 않기 때문에 카르텔 가입자이면 공지사항 조회
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		var cartBrd dbmlmafiacart.CartBrd
		// 공지사항 게시판 조회
		crdValid = db.Select(`cb.cart_brd_reg_id
								, cb.cart_reg_id
								, cb.brd_typ_cd
								, cb.brd_no
								, cb.brd_nm
								, cb.brd_st_cd
								, cb.apnd_img_file_cnt
								, cb.apnd_video_file_cnt
								, cb.srt_seq
								, cb.rlse_yn
								, cb.auto_reg_yn`).
			Table(`(select * from cart_brd where brd_typ_cd = ?) cb`, bcnmafiacart.CartBrdTypeNoticemttrs).
			Joins(`inner join (select * from cart where cart.cart_no = ? and cart_st_cd = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing)
		crdValid = crdValid.Find(&cartBrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Find(&cartBrd)", bcnmafiacommon.E001201164, bcnmafiacommon.E001201164Caus, bcnmafiacommon.E001201164Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		// 공지사항 활성화일 때만 조회
		if IsSameString(cartBrd.BrdStCd, bcnmafiacart.CartBrdUsing) {

			// 공지사항 활성
			reply.NotiMttrActvYn = bcnmafiacart.FlagY

			// 신규 공지사항 수 조회
			crdValid = db.Table(`(select * from cart_post where post_st_cd = ?) cp`, bcnmafiacart.CartPosting).
				Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ?) cb
                    on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing).
				Joins(`inner join (select * from cart where cart.cart_no = ? and cart_st_cd = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
				Joins(`left join (select mnci.mmb_reg_id, mnci.nrst_vistdt, mnci.cart_reg_id
								from mmb_ntry_cart_info mnci
										 inner join (select * from mmb_info where mmb_no = ?) mi
													on mi.mmb_reg_id = mnci.mmb_reg_id) a
                   on a.cart_reg_id = c.cart_reg_id`, pRequest.MmbNo).
				Where(`cp.regdt > a.nrst_vistdt`)
			crdValid = crdValid.Count(&reply.NewRegNotiMttrCnt)
			err = crdValid.Error
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Count(&reply.NewRegNotiMttrCnt)", bcnmafiacommon.E001201120, bcnmafiacommon.E001201120Caus, bcnmafiacommon.E001201120Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil

			// 카르텔 공지사항 목록 조회 + 카르텔 정보. 카르텔상태 : 운영중, 게시판종류 : 공지사항, 게시물상태 : 게시중
			crdValid = db.
				Select(`cb.brd_typ_cd 											BrdTypCd
						, cb.brd_no 											BrdNo
						, cp.bltn_no 											BltnNo
						, mi.mmb_no 											PostMmbNo
						, mi.nick 												PostMmbNick
						, cp.title 												PostTitle
						, if(cp.regdt > a.nrst_vistdt, ?, ?)					NewPostYn
						, cp.regdt												NotiMttrRegdt
						, cp.vot_yn												VotYn
						, if(cp.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))	MmbVotStCd
						, if(cp.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))	MmbVotStNm
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, pv.vot_st_cd)				VotStCd
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, ccivsc.com_cd_nm)			VotStNm
						`,
					// 신규등록공지사항 여부 - 요청회원의 마지막 접속일로부터 신규 등록된 공지사항인지의 여부
					bcnmafiacart.FlagY, bcnmafiacart.FlagN,
					// 회원투표상태코드 : 투표전
					bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
					bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
					// 투표상태 : 종료
					bcnmafiacart.VotEnded, bcnmafiacart.VotEndedNm,
				).
				// 카르텔 상태 운영중
				Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
				// 게시판 종류 공지사항 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
				Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
					cartNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
				// 게시물 상태 게시중
				Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
				// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
				Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = cp.cart_post_reg_id`).
				// 회원의 게시물 투표 : 투표함
				Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = c.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
				// 회원 투표 상태
				Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
				// 투표 상태
				Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
				// 게시물의 게시자
				Joins(`inner join (select * from mmb_info) mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
				// 게시판 권한 : 시민 - 가입하지 않은 사용자도 조회할 수 있기 때문
				//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cba
				//			on cba.cart_brd_reg_id = cb.cart_brd_reg_id
				//			and cba.cart_mmb_grd_cd = ?`, bcnmafiacart.FlagY, bcnmafiacart.CartMmbLvCommon).
				// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
				Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
					on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
				Joins(`left join (select mnci.mmb_reg_id, mnci.nrst_vistdt, mnci.cart_reg_id
								from mmb_ntry_cart_info mnci
										 inner join (select * from mmb_info where mmb_no = ?) mi
													on mi.mmb_reg_id = mnci.mmb_reg_id) a
                   on a.cart_reg_id = c.cart_reg_id`, pRequest.MmbNo)

			// 페이지 정보가 있으면 적용
			if !utility.IsStructEmpty(pRequest.NotiMttrListPage) {
				crdValid = crdValid.Scopes(utility.MblePaginate(int(pRequest.NotiMttrListPage.PageNo), int(pRequest.NotiMttrListPage.Pagerecnum), `cp.regdt desc`))
			} else {
				crdValid = crdValid.Order(`cp.regdt desc`)
			}
			err = crdValid.Scan(&notiMttrs).Error
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&notiMttrs)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&notiMttrs)", notiMttrs)

			for _, v := range notiMttrs {
				// 공지사항 목록
				if len(v.BltnNo) > 0 {
					reply.NotiMttrList = append(reply.NotiMttrList, bmlmafiacart.NotiMttrForCartInfoInqV122{
						BrdTypCd:      v.BrdTypCd,
						BrdNo:         v.BrdNo,
						BltnNo:        v.BltnNo,
						PostMmbNo:     v.PostMmbNo,
						PostMmbNick:   v.PostMmbNick,
						PostTitle:     v.PostTitle,
						NewPostYn:     v.NewPostYn,
						NotiMttrRegdt: v.NotiMttrRegdt,
						PostListVotInfo: bmlmafiacart.PostListVotInfo{
							VotYn:      v.VotYn,
							MmbVotStCd: v.MmbVotStCd,
							MmbVotStNm: v.MmbVotStNm,
							VotStCd:    v.VotStCd,
							VotStNm:    v.VotStNm,
						},
					})
				}
			}
		}
	}

	if len(reply.NotiMttrList) < 1 || reply.NotiMttrList == nil {
		reply.NotiMttrList = make([]bmlmafiacart.NotiMttrForCartInfoInqV122, 0)
	}
	crdValid = nil

	postQ = db.
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and (brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ?) and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEntyV110.CartRegId,
			// 한줄응원, 일반, 스토리, 구독
			bcnmafiacart.CartBrdTypesSingleLine, bcnmafiacart.CartBrdTypesNormal, bcnmafiacart.CartBrdTypesStory, bcnmafiacart.CartBrdTypesSscrp,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting)

	// 신규 게시물 수 조회
	postQ = postQ.Session(&gorm.Session{})
	crdValid = postQ.
		Joins(`left join (select mnci.mmb_reg_id, mnci.nrst_vistdt, mnci.cart_reg_id
								from mmb_ntry_cart_info mnci
										 inner join (select * from mmb_info where mmb_no = ?) mi
													on mi.mmb_reg_id = mnci.mmb_reg_id) a
                   on a.cart_reg_id = c.cart_reg_id`, pRequest.MmbNo).
		Where(`cp.regdt > a.nrst_vistdt`)
	crdValid = crdValid.Count(&reply.NewRegPostCnt)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Count(&reply.NewRegPostCnt)", bcnmafiacommon.E001201123, bcnmafiacommon.E001201123Caus, bcnmafiacommon.E001201123Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	crdValid = postQ.
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = cp.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = c.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cp.cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`left join mmb_info mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cp.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 이미지 사이즈
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
					on mpi.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시판 권한 : 시민 - 가입하지 않은 사용자도 조회할 수 있기 때문
		//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cba
		//			on cba.cart_brd_reg_id = cb.cart_brd_reg_id
		//			and cba.cart_mmb_grd_cd = ?`, bcnmafiacart.FlagY, bcnmafiacart.CartMmbLvCommon).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = c.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ)

	// 미가입 맴버이면 구독 확인 안함
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		crdValid = crdValid.Select(`cb.brd_typ_cd                                                                    BrdTypCd
						, c.cart_reg_id 																CartRegId
						, c.cart_no 																		CartNo
						, c.cart_nm 																		CartNm
						, cb.cart_brd_reg_id 																CartBrdRegId
						, cb.brd_nm 																		BrdNm
						, cp.cart_post_reg_id 																CartPostRegId
						, cb.brd_no                                                                         BrdNo
						, cp.bltn_no                                                                       BltnNo
						, ?																					NewBltnYn
						, mpi.file_logic_path                                                               ProfNftCrdImgUrl
						, mi.mmb_no                                                                        PostMmbNo
						, mi.mmb_st_cd                                                                     PostMmbStCd
						, mi.nick                                                                          PostMmbNick
						, mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(cb.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(cp.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, cp.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, cp.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt 
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, cp.coment_tot_cnt                                                                ComentCnt
						, cp.regdt								                                           Regdt
						, cp.vot_yn								                                           VotYn
						, if(cp.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(cp.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, cp.file_apnd_yn                                                                  FileApndYn
					   , cp.sscrp_post_inq_yn 	BdyRlseYn
					   , cp.sscrp_coment_inq_yn 	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`,
			// 신규등록여부 - 카르텔 미가입자이므로 항상 N
			bcnmafiacart.FlagN,
			// 차단회원여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil,
		)
	} else {
		// 카르텔 맴버이면 권한 및 구독 조회
		crdValid = crdValid.Select(`cb.brd_typ_cd                                                                    BrdTypCd
						, c.cart_reg_id 																CartRegId
						, c.cart_no 																		CartNo
						, c.cart_nm 																		CartNm
						, cb.cart_brd_reg_id 																CartBrdRegId
						, cb.brd_nm 																		BrdNm
						, cp.cart_post_reg_id 																CartPostRegId
						, cb.brd_no                                                                         BrdNo
						, cp.bltn_no                                                                       BltnNo
						, if(cp.regdt > a.nrst_vistdt, ?, ?)												NewBltnYn
						, mpi.file_logic_path                                                               ProfNftCrdImgUrl
						, mi.mmb_no                                                                        PostMmbNo
						, mi.mmb_st_cd                                                                     PostMmbStCd
						, mi.nick                                                                          PostMmbNick
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(cb.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, cp.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(cp.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, cp.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, cp.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, cp.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
						, mps.sympty_icon_cd                                                               	SymptyIconCd
						, mps_post.cnt                                                                     	SymptyCnt
						, cp.coment_tot_cnt                                                                	ComentCnt
						, cp.regdt								                                           	Regdt
						, cp.vot_yn								                                        	VotYn
						, if(cp.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))								MmbVotStCd
						, if(cp.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))								MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, cp.file_apnd_yn                                                                   FileApndYn
					   , cp.sscrp_post_inq_yn 																BdyRlseYn
					   , cp.sscrp_coment_inq_yn 															ComentRlseYn
						, cbai.admn_auth_yn																	AdminAuthYn
						, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
			`,
			// 신규등록여부 - 요청회원의 마지막 접속일로부터 신규 등록된 게시물인지의 여부
			bcnmafiacart.FlagY, bcnmafiacart.FlagN,
			// 차단회원여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독게시글 내용 공개
			bcnmafiacart.FlagY,
			// 요청자가 운영자, 개설자 인지 여부
			bcnmafiacart.FlagY,
			// 플랜구독자가 아니면 구독멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 차단된 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
			// 카르텔 가입 정보
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 카르텔 회원 등급
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
			// 회원 최근 방문일시
			Joins(`left join (select mnci.mmb_reg_id, mnci.nrst_vistdt, mnci.cart_reg_id
								from mmb_ntry_cart_info mnci
										 inner join (select * from mmb_info where mmb_no = ?) mi
													on mi.mmb_reg_id = mnci.mmb_reg_id) a
                   on a.cart_reg_id = c.cart_reg_id`, pRequest.MmbNo)
	}

	// 페이지 정보가 있으면 적용
	if !utility.IsStructEmpty(pRequest.PostListPage) {
		crdValid = crdValid.Scopes(utility.MblePaginate(int(pRequest.PostListPage.PageNo), int(pRequest.PostListPage.Pagerecnum), `cp.regdt desc`))
	} else {
		crdValid = crdValid.Order(`cp.regdt desc`)
	}
	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			// 비공개 게시물이어도 첨부파일이 나와야 한다고 하ㅕ 수정함
			if !( /*IsSame(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||*/
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartInfoInqV122, 0)
	}

	// 가입한 사용자만 방문수 체크됨. 가입하지 않은 사용자는 체크 불가함.
	ntryCart.CartRegId = cartNEntyV110.CartRegId
	ntryCart.MmbRegId = pMmbInfo.MmbRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&ntryCart)", ntryCart)
	err = db.Limit(1).Find(&ntryCart).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&ntryCart) ntryCart.CartRegId, ntryCart.MmbRegId", ntryCart.CartRegId, pMmbInfo.MmbRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Find(&ntryCart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&ntryCart)", ntryCart)
	// 참여중 일 때 방문수 기록되므로 참여중인지 확인
	if strings.Compare(ntryCart.CartNtryStCd, bcnmafiacart.CartNtryStJoined) == 0 {
		// 최근방문일 검사
		if ntryCart.NrstVistdt != nil && ntryCart.NrstVistdt.Valid {
			// 당일방문 기록이 없다면 방문 증가 처리 하기 위함.
			// 당일 방문기록이 있다면 프로세스 종료 : 최근방문일+1일이 오늘과 크거나 같지 않다면 방문회수를 갱신하지 않고 응답 반환
			if !nowIsAfterDays(db, ntryCart.NrstVistdt.Time, 1) {
				return reply, true, "", ""
			}
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)

		// DB 트랜잭션 시작
		tx = db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
			}

			if enc != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
				if !enc.TxSucess() {
					tx.Rollback()
					return
				}
			}

			txErr = tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
				return
			}
		}()

		if err = tx.Error; err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		var scoreInt int64 // 카르텔 점수
		scoreInt, enc = GetScorAndAddHistoryV110(tx, bcnmafiacart.VistScor, pMmbInfo, ntryCart.CartRegId, srvrTime)
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> GetScorAndAddHistoryV110", enc.TxSucess(), enc.Name(), enc.Error())
			// return reply, false, enc.Code(), enc.Msg()
		}

		// 카르텔 점수 반영
		cartAcqsScor = ntryCart.CartAcqsScor + scoreInt

		// 점수
		ntryCart.CartAcqsScor = cartAcqsScor
		// 방문회수 증가
		ntryCart.VistTcnt = ntryCart.VistTcnt + 1
		// 최근방문일시는 사실상 방문카운팅한 시간임
		ntryCart.NrstVistdt = &sql.NullTime{Time: srvrTime, Valid: true}
		ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
		ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Updates(&ntryCart)", ntryCart)
		crdValid = tx.Updates(&ntryCart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Updates(&ntryCart)", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Updates(&ntryCart)", bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg, errors.New("서버 오류 - 회원의 카르텔 방문에 따른 방문수 업데이트 실패"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	return reply, true, "", ""
}

// BltnAtclListInqV110 : CART-04-002	게시물  목록  조회
// @Summary :
// @Description :
func BltnAtclListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BltnAtclListInqReq) (bmlmafiacart.BltnAtclListInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.BltnAtclListInqReplyV110
	)

	return reply, true, "", ""
}

// BltnAtclListInqV120 : CART-04-002	게시물  목록  조회
// @Summary :
// @Description :
func BltnAtclListInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BltnAtclListInqReq) (bmlmafiacart.BltnAtclListInqReplyV120, bool, string, string) {
	var (
		reply         bmlmafiacart.BltnAtclListInqReplyV120
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		postList      []bmlmafiacart.PostNFileForBltnAtclListInqV120
		postFiles     []bmlmafiacart.PostFileForPostInfoInqV120
		err           error
		enc           *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ      *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		Select(`cp.cart_post_reg_id
				   , c.cart_reg_id
				   , cp.cart_brd_reg_id
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
						, ?																					NewBltnYn
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(cb.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(cp.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, cp.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, cp.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title 
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(cb.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(cp.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, cp.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, cp.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt 
				   , mi.mmb_reg_id
				   , mi.nick
				   , mi.mmb_no
				   , mpi.file_logic_path
				   , mi.mmb_st_cd
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
				   , cp.sscrp_post_inq_yn
				   , cp.sscrp_coment_inq_yn
					, ? admn_auth_yn
					, ? MmbPostSscrpYn
					, '' SscrpPlanNo
					, '' SscrpPlanNm
					, 0 SscrpPlanLvl
					, '' SscrpPlanStCd
					, '' MmbSscrpStCd
					, ? MmbSscrpStrdt
					, ? MmbSscrpEnddt`,
			// 신규등록여부 - 카르텔 미가입자이므로 항상 N
			bcnmafiacart.FlagN,
			// 차단회원여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 관리권한여부
			bcnmafiacart.FlagN,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and (brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ?) and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			cartNEntyV110.CartRegId,
			// 한줄응원, 일반, 스토리, 구독
			bcnmafiacart.CartBrdTypesSingleLine, bcnmafiacart.CartBrdTypesNormal, bcnmafiacart.CartBrdTypesStory, bcnmafiacart.CartBrdTypesSscrp, bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join mmb_info mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
					on mpi.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = cp.mmb_reg_id`, pMmbInfo.MmbRegId)
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Select(`cp.cart_post_reg_id
				   , c.cart_reg_id
				   , cp.cart_brd_reg_id
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
						, if(cp.regdt > a.nrst_vistdt, ?, ?)												NewBltnYn
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(cb.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, cp.title
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(cp.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, cp.title
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, cp.title
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, cp.title
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Title
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(cb.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, cp.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(cp.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, cp.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, cp.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, cp.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
				   , mi.mmb_reg_id
				   , mi.nick
				   , mi.mmb_no
				   , mpi.file_logic_path
				   , mi.mmb_st_cd
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
				   , cp.sscrp_post_inq_yn
				   , cp.sscrp_coment_inq_yn
				   , cbai.admn_auth_yn
					, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
					, pp.sscrp_plan_no                           SscrpPlanNo
					, pp.sscrp_plan_nm                           SscrpPlanNm
					, pp.sscrp_plan_lvl                          SscrpPlanLvl
					, pp.sscrp_plan_st_cd                        SscrpPlanStCd
					, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
					, pp.strdt                                   MmbSscrpStrdt
					, pp.enddt                                   MmbSscrpEnddt`,
			// 신규등록여부 - 요청회원의 마지막 접속일로부터 신규 등록된 게시물인지의 여부
			bcnmafiacart.FlagY, bcnmafiacart.FlagN,
			// 차단회원여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독게시글 내용 공개
			bcnmafiacart.FlagY,
			// 요청자가 운영자, 개설자 인지 여부
			bcnmafiacart.FlagY,
			// 플랜구독자가 아니면 구독멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 차단된 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독게시글 내용 공개
			bcnmafiacart.FlagY,
			// 요청자가 운영자, 개설자 인지 여부
			bcnmafiacart.FlagY,
			// 플랜구독자가 아니면 구독멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 차단된 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
			//		on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
			//		and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
			// 카르텔 회원 등급 : 사용중
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
			// 게시물에 대한 나의 구독
			Joins(`left join (?) pp
					on pp.cart_reg_id = c.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ).
			// 회원 최근 방문일시
			Joins(`left join (select mnci.mmb_reg_id, mnci.nrst_vistdt, mnci.cart_reg_id
								from mmb_ntry_cart_info mnci
										 inner join (select * from mmb_info where mmb_no = ?) mi
													on mi.mmb_reg_id = mnci.mmb_reg_id) a
                   on a.cart_reg_id = c.cart_reg_id`, pRequest.MmbNo)
	}

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               CartPostRegId
					 , a.brd_no                                                                         BrdNo
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.bltn_no                                                                        BltnNo
					 , a.NewBltnYn                                                                		NewBltnYn
					 , a.file_logic_path                                                                ProfNftCrdImgUrl
					 , a.BlkMmbYn
					 , a.Title
					 , a.Ctt
					 , a.mmb_no                                                                  PostMmbNo
					 , a.mmb_st_cd                                                               PostMmbStCd
					 , a.nick                                                                    PostMmbNick
					 , mps.sympty_icon_cd                                                               SymptyIconCd
					 , mps_post.cnt                                                                     SymptyCnt
					 , a.coment_tot_cnt                                                                 ComentCnt
					 , a.regdt                                                                          Regdt
					 , a.vot_yn                                                                         VotYn
					 , if(a.vot_yn = ?, '', ifnull(mpv.mmb_vot_st_cd, ?))                 				MmbVotStCd
					 , if(a.vot_yn = ?, '', ifnull(ccimvsc.com_cd_nm, ?))                         		MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)		VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm
					 , a.file_apnd_yn                                                                   FileApndYn
					, a.sscrp_post_inq_yn BdyRlseYn
					, a.sscrp_coment_inq_yn ComentRlseYn
						, a.admn_auth_yn																	AdminAuthYn
					, a.MmbPostSscrpYn
					, a.SscrpPlanNo
					, a.SscrpPlanNm
					, a.SscrpPlanLvl
					, a.SscrpPlanStCd
					, a.MmbSscrpStCd
					, a.MmbSscrpStrdt
					, a.MmbSscrpEnddt`,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태코드
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			// 투표상태코드명
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		).
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
						on mpv.cart_reg_id = a.cart_reg_id
						and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
		     			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		Order(`a.regdt desc`)
	err = crdValid.Scan(&postList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BltnAtclListInq --> Scan(&postList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BltnAtclListInq --> Scan(&postList)", postList)

	// 게시물
	_ = utility.RecastStruct(postList, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postList {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForBltnAtclListInqV120, 0)
	}

	return reply, true, "", ""
}

// CartMenuInqV110 : CART-04-003	카르텔  메뉴  조회
// @Summary :
// @Description :
func CartMenuInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMenuInqReq) (bmlmafiacart.CartMenuInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.CartMenuInqReplyV110
	)

	return reply, true, "", ""
}

// CartMenuInqV120 : CART-04-003	카르텔  메뉴  조회
// @Summary :
// @Description : 회원 맞춤형 메뉴 조회. 응답에 게시판 공개여부가 추가됨
func CartMenuInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMenuInqReq) (bmlmafiacart.CartMenuInqReplyV120, bool, string, string) {
	var (
		reply         bmlmafiacart.CartMenuInqReplyV120
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		profile       bmlmafiacart.ProfileForCartMenuInqV110
		brdInfos      []bmlmafiacart.BrdInfoForCartMenuInqV120
		// brdNAuths     []bmlmafiacart.BrdNAuthForCartMenuInqV120
		err  error
		enc  *utility.ErrNCode
		subQ *gorm.DB
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> cartNEntyV110", cartNEntyV110)

	subQ = db.Select(`c.cart_reg_id
						, mnci.mmb_reg_id
						, mnci.cart_mmb_grd_reg_id
						, mnci.cart_ntry_st_cd`).
		Table(`(select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci`, cartNEntyV110.MmbRegId).
		Joins(`inner join (select * from cart where cart_no = ?) c
                                        on c.cart_reg_id = mnci.cart_reg_id`, pRequest.CartNo)

	err = db.Select(`mnci.cart_ntry_st_cd 	CartNtryStCd
						, mmb_prof_img.file_logic_path 		ProfNftCrdImgUrl
						, mi.nick 					Nick
						, mnci.cart_mmb_grd_reg_id	CartMmbGrdRegId
						, cmg.cart_mmb_grd_no 				CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 				CartMmbGrdNm
						`).
		Table(`(select * from mmb_info where mmb_no = ? and mmb_st_cd = ?) mi`, pRequest.MmbNo, bcnmafiamem.StepAllCompl).
		Joins(`left join (?) mnci
    				on mnci.mmb_reg_id = mi.mmb_reg_id`, subQ).
		Joins(`left join cart_mmb_grd cmg
					on mnci.cart_reg_id = cmg.cart_reg_id
					and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.use_yn = ?`, bcnmafiacart.FlagY).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
    				on mmb_prof_img.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		Limit(1).Find(&profile).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&profile)", bcnmafiacommon.E001201042, bcnmafiacommon.E001201042Caus, bcnmafiacommon.E001201042Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&profile)", profile)

	reply.ProfNftCrdImgUrl = profile.ProfNftCrdImgUrl
	reply.Nick = profile.Nick
	reply.CartMmbGrdNo = profile.CartMmbGrdNo
	reply.CartMmbGrdNm = profile.CartMmbGrdNm

	// 카르텔의 게시판 목록
	err = db.Select(`cb.brd_no 				BrdNo
						, cb.srt_seq 				BrdSrtSeq
						, cb.brd_typ_cd 			BrdTypCd
						, com_cd_info.com_cd_nm 	BrdTypNm
						, cb.brd_st_cd 				BrdStCd
						, cb.brd_nm 				BrdNm
						, cb.rlse_yn 				BrdRlseYn
						, if(mmb_cart_brd_bkmk.brd_bkmk_st_cd = ?, ?, ?) 	BrdBkmkYn
						, cbai.cart_mmb_grd_reg_id 	CartMmbGrdRegId
						, cmg.cart_mmb_grd_no 		CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 		CartMmbGrdNm
						, cbai.reg					RegYn
						, cbai.inq		 			InqYn
						, cbai.chg		 			ChgYn
						, cbai.del	 				DelYn
						, cbai.mvg	 				MvgYn
						, cbai.admn_auth_yn	 		AdmnAuthYn
						`,
		bcnmafiacart.CartBrdBkmkStY, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) cb`, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdUsing).
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing). // 카르텔 번호
		Joins(`left join (select * from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    				on mmb_cart_brd_bkmk.cart_brd_reg_id = cb.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cb.brd_typ_cd`).
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
    				on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
		Joins(`left join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Order(`cb.srt_seq`).
		Scan(&brdInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&brds)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&brdInfos)", brdInfos)

	_ = utility.RecastStruct(brdInfos, &reply.BrdList)

	for i, v := range brdInfos {
		_ = utility.RecastStruct(v, &reply.BrdList[i].BrdAuth)
	}

	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForCartMenuInqV120, 0)
	}

	return reply, true, "", ""
}

// CartMenuInqV121 : CART-04-003	카르텔  메뉴  조회
// @Summary :
// @Description : 회원 맞춤형 메뉴 조회. 응답에 게시판 공개여부가 추가됨. 숏플 게시판 제거함
func CartMenuInqV121(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMenuInqReq) (bmlmafiacart.CartMenuInqReplyV120, bool, string, string) {
	var (
		reply         bmlmafiacart.CartMenuInqReplyV120
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		profile       bmlmafiacart.ProfileForCartMenuInqV110
		brdInfos      []bmlmafiacart.BrdInfoForCartMenuInqV120
		// brdNAuths     []bmlmafiacart.BrdNAuthForCartMenuInqV120
		err  error
		enc  *utility.ErrNCode
		subQ *gorm.DB
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> cartNEntyV110", cartNEntyV110)

	subQ = db.Select(`c.cart_reg_id
						, mnci.mmb_reg_id
						, mnci.cart_mmb_grd_reg_id
						, mnci.cart_ntry_st_cd`).
		Table(`(select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci`, cartNEntyV110.MmbRegId).
		Joins(`inner join (select * from cart where cart_no = ?) c
                                        on c.cart_reg_id = mnci.cart_reg_id`, pRequest.CartNo)

	err = db.Select(`mnci.cart_ntry_st_cd 	CartNtryStCd
						, mmb_prof_img.file_logic_path 		ProfNftCrdImgUrl
						, mi.nick 					Nick
						, mnci.cart_mmb_grd_reg_id	CartMmbGrdRegId
						, cmg.cart_mmb_grd_no 				CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 				CartMmbGrdNm
						`).
		Table(`(select * from mmb_info where mmb_no = ? and mmb_st_cd = ?) mi`, pRequest.MmbNo, bcnmafiamem.StepAllCompl).
		Joins(`left join (?) mnci
    				on mnci.mmb_reg_id = mi.mmb_reg_id`, subQ).
		Joins(`left join cart_mmb_grd cmg
					on mnci.cart_reg_id = cmg.cart_reg_id
					and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.use_yn = ?`, bcnmafiacart.FlagY).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
    				on mmb_prof_img.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		Limit(1).Find(&profile).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&profile)", bcnmafiacommon.E001201042, bcnmafiacommon.E001201042Caus, bcnmafiacommon.E001201042Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&profile)", profile)

	reply.ProfNftCrdImgUrl = profile.ProfNftCrdImgUrl
	reply.Nick = profile.Nick
	reply.CartMmbGrdNo = profile.CartMmbGrdNo
	reply.CartMmbGrdNm = profile.CartMmbGrdNm

	// 카르텔의 게시판 목록
	err = db.Select(`cb.brd_no 				BrdNo
						, cb.srt_seq 				BrdSrtSeq
						, cb.brd_typ_cd 			BrdTypCd
						, com_cd_info.com_cd_nm 	BrdTypNm
						, cb.brd_st_cd 				BrdStCd
						, cb.brd_nm 				BrdNm
						, cb.rlse_yn 				BrdRlseYn
						, if(mmb_cart_brd_bkmk.brd_bkmk_st_cd = ?, ?, ?) 	BrdBkmkYn
						, cbai.cart_mmb_grd_reg_id 	CartMmbGrdRegId
						, cmg.cart_mmb_grd_no 		CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 		CartMmbGrdNm
						, cbai.reg					RegYn
						, cbai.inq		 			InqYn
						, cbai.chg		 			ChgYn
						, cbai.del	 				DelYn
						, cbai.mvg	 				MvgYn
						, cbai.admn_auth_yn	 		AdmnAuthYn
						`,
		bcnmafiacart.CartBrdBkmkStY, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ? and brd_typ_cd != ?) cb`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeShortPle).
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing). // 카르텔 번호
		Joins(`left join (select * from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    				on mmb_cart_brd_bkmk.cart_brd_reg_id = cb.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cb.brd_typ_cd`).
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
    				on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
		Joins(`left join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Order(`cb.srt_seq`).
		Scan(&brdInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&brds)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&brdInfos)", brdInfos)

	_ = utility.RecastStruct(brdInfos, &reply.BrdList)

	for i, v := range brdInfos {
		_ = utility.RecastStruct(v, &reply.BrdList[i].BrdAuth)
	}

	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForCartMenuInqV120, 0)
	}

	return reply, true, "", ""
}

var bkmkStYN = map[string]bcnmafiacart.CartBrdBkmkSt{
	bcnmafiacart.FlagN: bcnmafiacart.CartBrdBkmkStN,
	bcnmafiacart.FlagY: bcnmafiacart.CartBrdBkmkStY,
}

// CartMenuBkmkRegV110 : CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청
// @Summary :
// @Description :
func CartMenuBkmkRegV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMenuBkmkRegReq) (bmlmafiacart.CartMenuBkmkRegReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.CartMenuBkmkRegReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		mmbCartBrdBkmk    dbmlmafiacart.MmbCartBrdBkmk
		err               error
		enc               *utility.ErrNCode
		crdValid          *gorm.DB
		srvrTime          time.Time
	)

	pRequest.BrdBkmkYn = strings.ToUpper(pRequest.BrdBkmkYn)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 해당 게시판 즐겨찾기 조회
	err = db.Model(&mmbCartBrdBkmk).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) mi
					on mi.mmb_reg_id = mmb_cart_brd_bkmk.mmb_reg_id`, pRequest.MmbNo).
		Joins(`inner join mmb_ntry_cart_info mnci on mnci.mmb_reg_id = mi.mmb_reg_id`).
		Joins(`inner join (select * from cart where cart_no = ?) cart
    				on cart.cart_reg_id = mnci.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_reg_id = cart.cart_reg_id
					and cb.cart_brd_reg_id = mmb_cart_brd_bkmk.cart_brd_reg_id`, pRequest.BrdNo).
		Find(&mmbCartBrdBkmk).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Find(&mmbCartBrdBkmk)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> Find(&mmbCartBrdBkmk)", mmbCartBrdBkmk)

	if !(strings.Compare(pRequest.BrdBkmkYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.BrdBkmkYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> pRequest.BrdBkmkYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.BrdBkmkYn : "+pRequest.BrdBkmkYn))
		return reply, false, enc.Code(), enc.Msg()
	}

	if IsSameString(pRequest.BrdBkmkYn, bcnmafiacart.FlagY) {
		if IsSameString(mmbCartBrdBkmk.BrdBkmkStCd, string(bkmkStYN[bcnmafiacart.FlagY])) {
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg", bcnmafiacommon.E001201046, bcnmafiacommon.E001201046Caus, bcnmafiacommon.E001201046Msg, errors.New("이미 즐겨찾기 등록이 되어 있습니다."))
			return reply, false, enc.Code(), enc.Msg()
		}
	} else {
		if IsSameString(mmbCartBrdBkmk.BrdBkmkStCd, string(bkmkStYN[bcnmafiacart.FlagN])) {
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg", bcnmafiacommon.E001201047, bcnmafiacommon.E001201047Caus, bcnmafiacommon.E001201047Msg, errors.New("이전에 즐겨찾기 등록이 되어 있지 않았던 메뉴입니다."))
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 북마크설정
	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	mmbCartBrdBkmk.InitMmbCartBrdBkmk()
	mmbCartBrdBkmk.MmbRegId = pMmbInfo.MmbRegId
	mmbCartBrdBkmk.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	mmbCartBrdBkmk.BrdBkmkStCd = string(bkmkStYN[pRequest.BrdBkmkYn])
	mmbCartBrdBkmk.Regdt = srvrTime
	mmbCartBrdBkmk.Regr = pMmbInfo.MmbRegId

	// upsert
	crdValid = db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&mmbCartBrdBkmk)
	err = crdValid.Error
	if err != nil {
		if IsSameString(pRequest.BrdBkmkYn, bcnmafiacart.FlagY) {
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Create(&mmbCartBrdBkmk)", bcnmafiacommon.E001201044, bcnmafiacommon.E001201044Caus, bcnmafiacommon.E001201044Msg, err)
		} else {
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Delete(&mmbCartBrdBkmk)", bcnmafiacommon.E001201048, bcnmafiacommon.E001201048Caus, bcnmafiacommon.E001201048Msg, err)
		}
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		if IsSameString(pRequest.BrdBkmkYn, bcnmafiacart.FlagY) {
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Create(&mmbCartBrdBkmk)", bcnmafiacommon.E001201045, bcnmafiacommon.E001201045Caus, bcnmafiacommon.E001201045Msg, nil)
		} else {
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Delete(&mmbCartBrdBkmk)", bcnmafiacommon.E001201049, bcnmafiacommon.E001201049Caus, bcnmafiacommon.E001201049Msg, errors.New("회원의 카르텔 메뉴 즐겨찾기 삭제 실패"))
		}
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// BrdTypCbyCartMenuInq : CART-04-005 게시판 유형별 카르텔 메뉴 조회
// @Summary :
// @Description : 회원 맞춤형 메뉴 조회. 응답에 게시판 공개여부가 추가됨
func BrdTypCbyCartMenuInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdTypCbyCartMenuInqReq) (bmlmafiacart.CartMenuInqReplyV120, bool, string, string) {
	var (
		reply         bmlmafiacart.CartMenuInqReplyV120
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		profile       bmlmafiacart.ProfileForCartMenuInqV110
		brdInfos      []bmlmafiacart.BrdInfoForCartMenuInqV120
		// brdNAuths     []bmlmafiacart.BrdNAuthForCartMenuInqV120

		err      error
		enc      *utility.ErrNCode
		subQ     *gorm.DB
		brdQStrs []string // 게시판 쿼리
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> cartNEntyV110", cartNEntyV110)

	subQ = db.Select(`c.cart_reg_id
						, mnci.mmb_reg_id
						, mnci.cart_mmb_grd_reg_id
						, mnci.cart_ntry_st_cd`).
		Table(`(select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci`, cartNEntyV110.MmbRegId).
		Joins(`inner join (select * from cart where cart_no = ?) c
                                        on c.cart_reg_id = mnci.cart_reg_id`, pRequest.CartNo)

	err = db.Select(`mnci.cart_ntry_st_cd 	CartNtryStCd
						, mmb_prof_img.file_logic_path 		ProfNftCrdImgUrl
						, mi.nick 					Nick
						, mnci.cart_mmb_grd_reg_id	CartMmbGrdRegId
						, cmg.cart_mmb_grd_no 				CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 				CartMmbGrdNm
						`).
		Table(`(select * from mmb_info where mmb_no = ? and mmb_st_cd = ?) mi`, pRequest.MmbNo, bcnmafiamem.StepAllCompl).
		Joins(`left join (?) mnci
    				on mnci.mmb_reg_id = mi.mmb_reg_id`, subQ).
		Joins(`left join cart_mmb_grd cmg
					on mnci.cart_reg_id = cmg.cart_reg_id
					and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.use_yn = ?`, bcnmafiacart.FlagY).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
    				on mmb_prof_img.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		Limit(1).Find(&profile).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&profile)", bcnmafiacommon.E001201042, bcnmafiacommon.E001201042Caus, bcnmafiacommon.E001201042Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&profile)", profile)

	reply.ProfNftCrdImgUrl = profile.ProfNftCrdImgUrl
	reply.Nick = profile.Nick
	reply.CartMmbGrdNo = profile.CartMmbGrdNo
	reply.CartMmbGrdNm = profile.CartMmbGrdNm

	subQ = nil
	// 게시판 유형별 union 서브 쿼리 생성
	if len(pRequest.BrdTypCdList) > 0 {
		for _, v := range pRequest.BrdTypCdList {
			if v.InqLim == 0 {
				v.InqLim = 1
			}
			if len(v.SrtTrcn) == 0 || !(IsSameString(strings.ToLower(v.SrtTrcn), "desc") || IsSameString(strings.ToLower(v.SrtTrcn), "asc")) {
				v.SrtTrcn = "desc"
			}
			brdQStrs = append(brdQStrs, fmt.Sprintf("(select * from cart_brd where cart_reg_id = '%s' and brd_st_cd = '%s' and brd_typ_cd = '%s' order by srt_seq %s limit %d)",
				cartNEntyV110.CartRegId, bcnmafiacart.CartBrdUsing, v.BrdTypCd, v.SrtTrcn, v.InqLim))
		}
		subQ = db.Raw(strings.Join(brdQStrs, " union "))
	} else {
		// 게시판 유형 코드 목록이 없으면 모두 조회
		subQ = db.Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) a`, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdUsing)
	}

	// 카르텔의 게시판 목록
	err = db.Select(`cb.brd_no 				BrdNo
						, cb.srt_seq 				BrdSrtSeq
						, cb.brd_typ_cd 			BrdTypCd
						, com_cd_info.com_cd_nm 	BrdTypNm
						, cb.brd_st_cd 				BrdStCd
						, cb.brd_nm 				BrdNm
						, cb.rlse_yn 				BrdRlseYn
						, if(mmb_cart_brd_bkmk.brd_bkmk_st_cd = ?, ?, ?) 	BrdBkmkYn
						, cbai.cart_mmb_grd_reg_id 	CartMmbGrdRegId
						, cmg.cart_mmb_grd_no 		CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 		CartMmbGrdNm
						, cbai.reg					RegYn
						, cbai.inq		 			InqYn
						, cbai.chg		 			ChgYn
						, cbai.del	 				DelYn
						, cbai.mvg	 				MvgYn
						, cbai.admn_auth_yn	 		AdmnAuthYn
						`,
		bcnmafiacart.CartBrdBkmkStY, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		Table(`(?) cb`, subQ).
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing). // 카르텔 번호
		Joins(`left join (select * from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    				on mmb_cart_brd_bkmk.cart_brd_reg_id = cb.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cb.brd_typ_cd`).
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
    				on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
		Joins(`left join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Scan(&brdInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&brds)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&brdInfos)", brdInfos)

	_ = utility.RecastStruct(brdInfos, &reply.BrdList)

	for i, v := range brdInfos {
		_ = utility.RecastStruct(v, &reply.BrdList[i].BrdAuth)
	}

	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForCartMenuInqV120, 0)
	}

	return reply, true, "", ""
}

// CartIvtnMmbListInqV110 : CART-05-001	카르텔  초대  회원  목록  조회
// @Summary : 친구 기준이 아닌 모든 회원을 기준으로 미가입자 + 탈퇴 및 강제탈퇴 회원이 목록으로 회신됨.
// @Description :
func CartIvtnMmbListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartIvtnMmbListInqReq) (bmlmafiacart.CartIvtnMmbListInqReplyV110, bool, string, string) {
	var (
		srvrTime      time.Time
		crdValid      *gorm.DB
		nonMmbsQ      *gorm.DB // 카르텔 비회원 조회 서브쿼리
		wtdBansQ      *gorm.DB // 카르텔 탈퇴 및 강제탈퇴 회원 조회 서브쿼리
		err           error
		enc           *utility.ErrNCode
		mmbList       []bmlmafiacart.MmbForCartIvtnMmbListInq
		reply         bmlmafiacart.CartIvtnMmbListInqReplyV110
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		escStr        = bcnmafiacart.EscStr

		totListCnt  int64 // 목록 전체 수
		frndListCnt int64 // 친구 목록 수
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 맴버 여부 확인
	cartNEntyV110, enc = getCartNEntryWithCheckMemberV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnMmbListInq --> getCartNEntryV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnMmbListInq --> cartNEntyV110", cartNEntyV110)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 카르텔 비회원 조회
	nonMmbsQ = db.Select(`mi.mmb_no 							MmbNo
								, nci.file_logic_path 				ProfNftCrdImgUrl
								, mi.nick 							Nick
								, if(mf.regdt is not null, ?, ?) 	FrndYn
								, if((mcfi.nrst_invdt is null or (mcfi.nrst_invdt is not null and ? > date_add(mcfi.nrst_invdt, interval 7 day))), ?, ?) IvtnPosbYn`,
		bcnmafiacart.FlagY, bcnmafiacart.FlagN, srvrTime, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		// 회원상태 정상, 정지, 휴면인 회원
		Table(`(select * from mmb_info where mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?) mi`,
			bcnmafiamem.StepAllCompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
                		on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ?) mnci
						on mnci.mmb_reg_id = mi.mmb_reg_id`, cartNEntyV110.CartRegId).
		Joins(`left join (select * from mmb_frnd where mmb_reg_id = ?) mf
						on mf.mmb_frnd_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_cart_frnd_ivtn where cart_reg_id = ? and ivtn_reg_mmb_reg_id = ?) mcfi
    					on mcfi.mmb_reg_id = mi.mmb_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 차단 친구 제외
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
						on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Where(`mb.blkfrddt is null and mnci.cart_reg_id is null and Nick like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	// 카르텔 탈퇴 및 강제탈퇴회원 조회 - 탈퇴 7일 체크는 가입초대시 하게됨.
	wtdBansQ = db.Select(`mi.mmb_no 							MmbNo
								, nci.file_logic_path 				ProfNftCrdImgUrl
								, mi.nick 							Nick
								, if(mf.regdt is not null, ?, ?) 	FrndYn
								, if((mcfi.nrst_invdt is null or (mcfi.nrst_invdt is not null and ? > date_add(mcfi.nrst_invdt, interval 7 day))), ?, ?) IvtnPosbYn`,
		bcnmafiacart.FlagY, bcnmafiacart.FlagN, srvrTime, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		// 회원상태 정상, 정지, 휴면인 회원
		Table(`(select * from mmb_info where mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?) mi`,
			bcnmafiamem.StepAllCompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
                		on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		// 카르텔 탈퇴, 강제탉퇴
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and (cart_ntry_st_cd = ? or cart_ntry_st_cd = ?)) mnci
						on mnci.mmb_reg_id = mi.mmb_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		Joins(`left join (select * from mmb_frnd where mmb_reg_id = ?) mf
						on mf.mmb_frnd_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_cart_frnd_ivtn where cart_reg_id = ? and ivtn_reg_mmb_reg_id = ?) mcfi
    					on mcfi.mmb_reg_id = mi.mmb_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 차단 친구 제외
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
						on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Where(`mb.blkfrddt is null and Nick like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	crdValid = db.Raw(`? union ?`, nonMmbsQ, wtdBansQ)

	crdValid = crdValid.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `FrndYn desc, Nick asc`))

	err = crdValid.Scan(&mmbList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnMmbListInq --> Scan(&mmbList)", bcnmafiacommon.E001201050, bcnmafiacommon.E001201050Caus, bcnmafiacommon.E001201050Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnMmbListInq --> Scan(&mmbList)", mmbList)

	// 목록 전체 수
	err = db.Table(`(? union ?) a`, nonMmbsQ, wtdBansQ).Count(&totListCnt).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnMmbListInq --> Count(&totListCnt)", bcnmafiacommon.E001201050, bcnmafiacommon.E001201050Caus, bcnmafiacommon.E001201050Msg, errors.New("초대 가능회원 전체 목록 수"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 친구 목록 수
	err = db.Table(`(? union ?) a`, nonMmbsQ, wtdBansQ).Where(`a.FrndYn = ?`, bcnmafiacart.FlagY).Count(&frndListCnt).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnMmbListInq --> Count(&frndListCnt)", bcnmafiacommon.E001201050, bcnmafiacommon.E001201050Caus, bcnmafiacommon.E001201050Msg, errors.New("초대 가능 친구 목록 수"))
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.AllListCnt = strconv.FormatInt(totListCnt, 10)
	reply.FrndListCnt = strconv.FormatInt(frndListCnt, 10)
	reply.MmbListCnt = strconv.FormatInt(totListCnt-frndListCnt, 10)
	reply.MmbList = mmbList
	if len(reply.MmbList) < 1 || reply.MmbList == nil {
		reply.MmbList = make([]bmlmafiacart.MmbForCartIvtnMmbListInq, 0)
	}

	return reply, true, "", ""
}

// CartIvtnReqV110 : CART-05-002	카르텔  초대  요청
// @Summary :
// @Description : 초대자는 초대대상자를 1주일에 한번만 초대 가능. 초대자는 초대대상이 다를 경우 날짜 제한없이 모두 초대 가능함. 가입대기인 회원은 초대 안됨. 초대 후 알림으로 메시지 전달됨.
func CartIvtnReqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartIvtnReqReq) (bmlmafiacart.CartIvtnReqReplyV110, bool, string, string) {
	var (
		reply         bmlmafiacart.CartIvtnReqReplyV110
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		frndCartNEnty bmlmafiacart.CartNEntyV110 // 초대 대상회원의 카르텔가입정보
		frndMmbInfo   *bmlmafiamem.MmbInfo       // 초대 대상회원정보
		frndIvtn      dbmlmafiacart.MmbCartFrndIvtn
		mmbBlk        dbmlmafiamem.MmbBlk
		err           error
		enc           *utility.ErrNCode
		srvrTime      time.Time
		crdValid      *gorm.DB

		pushMsgData    bmlmafiacommon.PushMsgAL00100004
		pushMsgReqInfo map[string]string
		resultFlag     bool
		errCd, errMsg  string
	)

	// 초대자의 카르텔 맴버 여부 확인
	cartNEntyV110, enc = getCartNEntryWithCheckMemberV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> getCartNEntryV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> cartNEntyV110", cartNEntyV110)

	// 초대 대상 회원정보 조회
	crdValid = db.Limit(1).Table(`mmb_info`).Find(&frndMmbInfo, dbmlmafiamem.MmbInfo{MmbNo: pRequest.IvtnMmbNo})
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnReq --> Find(&frndMmbInfo)", bcnmafiacommon.E001201050, bcnmafiacommon.E001201050Caus, bcnmafiacommon.E001201050Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnReq --> Find(&frndMmbInfo)", bcnmafiacommon.E001201050, bcnmafiacommon.E001201050Caus, bcnmafiacommon.E001201050Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 초대 대상 회원의 가입상태 확인
	enc = checkJoined(db, bcnmafiamem.StepAllCompl, frndMmbInfo)
	if enc != nil {
		// TODO 오류메시지가 대상자가 아닌 조회자 기준의 메시지로 출력되고 있음
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> checkJoined()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 초대대상 회원의 차단여부 확인
	mmbBlk.MmbRegId = pMmbInfo.MmbRegId
	mmbBlk.BlkMmbRegId = frndMmbInfo.MmbRegId
	crdValid = db.Find(&mmbBlk, &mmbBlk)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnReq --> Find(&mmbBlk, &mmbBlk)", bcnmafiacommon.E001201143, bcnmafiacommon.E001201143Caus, bcnmafiacommon.E001201143Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 조회가 되었다면 차단회원임.
	if crdValid.RowsAffected > 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnReq --> Find(&mmbBlk, &mmbBlk)", bcnmafiacommon.E001201144, bcnmafiacommon.E001201144Caus, bcnmafiacommon.E001201144Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 초대자가 초대대상을 초대한 이력을 조회
	// 초대를 받은 회원
	frndIvtn.MmbRegId = frndMmbInfo.MmbRegId
	// 초대를 요청한 회원
	frndIvtn.IvtnRegMmbRegId = pMmbInfo.MmbRegId
	frndIvtn.CartRegId = cartNEntyV110.CartRegId
	crdValid = db.Limit(1).Find(&frndIvtn, &frndIvtn)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnReq --> Find(&frndIvtn)", bcnmafiacommon.E001201051, bcnmafiacommon.E001201051Caus, bcnmafiacommon.E001201051Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> Find(&frndIvtn)", frndIvtn)
	if crdValid.RowsAffected > 0 {
		// 초대자가 7일 이내 초대대상자를 초대 했었는지 여부 확인.
		if !nowIsAfterDays(db, frndIvtn.NrstInvdt, 7) {
			err = errors.New("초대 후 7일이 경과되지 않아 더이상 초대할 수 없습니다. 마지막 초대일에서 7일이 경과한 후 이용 바랍니다. 마지막 초대일 :" + frndIvtn.NrstInvdt.String())
			enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnReq --> !nowIsAfterDays(7)", bcnmafiacommon.E001201052, bcnmafiacommon.E001201052Caus,
				bcnmafiacommon.E001201052Msg+getKoreanDateString(frndIvtn.NrstInvdt), errors.New("마지막 초대일 : "+frndIvtn.NrstInvdt.String()+", "+getKoreanDateString(frndIvtn.NrstInvdt)))
			return reply, false, enc.Code(), enc.Msg()
		}
	}
	crdValid = nil

	// 초대할 회원의 카르텔 참여중 여부 및 정보 확인
	// 카르텔 맴버 여부 확인
	frndCartNEnty, enc = getCartNEntryWithCheckMemberV110(db, frndMmbInfo, pRequest.CartNo)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> frndCartNEnty", frndCartNEnty)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> getCartNEntryV110()", enc.Msg(), frndCartNEnty.CartNtryStCd, len(frndCartNEnty.CartNtryStCd) < 1)

		// 초대할 대상 회원의 상태에 따른 오류 메시지 - getCartNEntryWithCheckMemberV110의 오류 메시지는 요청자일 경우에 대한 메시지 내용이기에 맞지 않아 이곳에서 처리
		switch frndCartNEnty.CartNtryStCd {
		case bcnmafiacart.CartNtryStJoinReq:
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201124, bcnmafiacommon.E001201124Caus, bcnmafiacommon.E001201124Msg, nil)
		case bcnmafiacart.CartNtryStJoinReview:
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201125, bcnmafiacommon.E001201125Caus, bcnmafiacommon.E001201125Msg, nil)
		case bcnmafiacart.CartNtryStJoinReject:
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201126, bcnmafiacommon.E001201126Caus, bcnmafiacommon.E001201126Msg, nil)
		case bcnmafiacart.CartNtryStSuspended:
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201128, bcnmafiacommon.E001201128Caus, bcnmafiacommon.E001201128Msg, nil)
		case bcnmafiacart.CartNtryStWithdrawal:
			// 탈퇴 7일 경과하지 않았을 때
			if frndCartNEnty.Wtddt.Valid {
				if !nowIsAfterDays(db, frndCartNEnty.Wtddt.Time, 7) {
					enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201129, bcnmafiacommon.E001201129Caus,
						bcnmafiacommon.E001201129Msg, errors.New("탈퇴일 : "+frndCartNEnty.Wtddt.Time.String()+", "+getKoreanDateString(frndCartNEnty.Wtddt.Time)))
				}
			}
			// 탈퇴 7일 경과 후 재가입 가능 안내
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201131, bcnmafiacommon.E001201131Caus, bcnmafiacommon.E001201131Msg, errors.New("카르텔 탈퇴 7일 이후 회원"))
		case bcnmafiacart.CartNtryStBanned:
			// 탈퇴 7일 경과하지 않았을 때
			if frndCartNEnty.Wtddt.Valid {
				if !nowIsAfterDays(db, frndCartNEnty.Wtddt.Time, 7) {
					enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201130, bcnmafiacommon.E001201130Caus,
						bcnmafiacommon.E001201130Msg, errors.New("탈퇴일 : "+frndCartNEnty.Wtddt.Time.String()+", "+getKoreanDateString(frndCartNEnty.Wtddt.Time)))
				}
			}
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201131, bcnmafiacommon.E001201131Caus, bcnmafiacommon.E001201131Msg, errors.New("카르텔 강제탈퇴 7일 이후 회원"))
		case bcnmafiacart.CartNtryStJoined:
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtryStV110", bcnmafiacommon.E001201127, bcnmafiacommon.E001201127Caus, bcnmafiacommon.E001201127Msg, nil)
		}
		// 가입정보가 없거나 탈퇴/강제탈퇴 7일 이후일 때에만 초대 가능
		if !(len(frndCartNEnty.CartNtryStCd) < 1 || strings.Compare(enc.Code(), bcnmafiacommon.E001201131) == 0) {
			return reply, false, enc.Code(), enc.Msg()
		}
	} else {
		// 초대 대상 회원이 이미 기존 회원임
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnReq", bcnmafiacommon.E001201056, bcnmafiacommon.E001201056Caus, bcnmafiacommon.E001201056Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 초대 등록
	// 초대를 받은 회원
	frndIvtn.MmbRegId = frndMmbInfo.MmbRegId
	// 초대를 요청한 회원
	frndIvtn.IvtnRegMmbRegId = pMmbInfo.MmbRegId
	frndIvtn.CartRegId = cartNEntyV110.CartRegId
	frndIvtn.NrstInvdt = srvrTime
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> Create(&frndIvtn)", frndIvtn)
	// 일주일 후 재초대가 가능하므로 upsert
	crdValid = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "mmb_reg_id, cart_reg_id, ivtn_reg_mmb_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{"nrst_invdt": srvrTime}),
	}).Create(&frndIvtn)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnReq --> Create(&frndIvtn)", bcnmafiacommon.E001201055, bcnmafiacommon.E001201055Caus, bcnmafiacommon.E001201055Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartIvtnReq --> Create(&frndIvtn)", bcnmafiacommon.E001201110, bcnmafiacommon.E001201110Caus, bcnmafiacommon.E001201110Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 알림 : 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.CartNo = cartNEntyV110.CartNo
	pushMsgData.CartNm = cartNEntyV110.CartNm
	pushMsgData.IvtnMmbNick = frndMmbInfo.Nick

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 발송
	resultFlag, errCd, errMsg = utility.MsgTrms(db, bcnmafiacart.NotcTyCdCartIvtn, pMmbInfo.MmbRegId, frndMmbInfo.MmbNo, frndMmbInfo.MmbRegId, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> MsgMassTrms", errCd, errMsg)
	}

	return reply, true, "", ""
}

// BrdListInqV110 : CART-10-001 게시판 목록 조회
// @Summary :
// @Description :
func BrdListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdListInqReq) (bmlmafiacart.BrdListInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.BrdListInqReplyV110
	)

	return reply, true, "", ""
}

// BrdListInqV120 : CART-10-001 게시판 목록 조회
// @Summary :
// @Description :
func BrdListInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdListInqReq) (bmlmafiacart.BrdListInqReplyV120, bool, string, string) {
	var (
		reply         bmlmafiacart.BrdListInqReplyV120
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		cartBrdList   []bmlmafiacart.BrdForBrdListInqV120
		brdNAuths     []bmlmafiacart.BrdNAuthForBrdListInqV120
		err           error
		enc           *utility.ErrNCode
	)

	// 카르텔 맴버 여부 확인
	cartNEntyV110, enc = getCartNEntryWithCheckMemberV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdListInq --> getCartNEntryV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdListInq --> cartNEntyV110", cartNEntyV110)

	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cb.srt_seq ASC`)).
		Select(`cb.brd_no 			BrdNo
					, cb.brd_typ_cd 		BrdTypCd
					, ccityp.com_cd_nm 			BrdTypNm
					, cb.brd_st_cd 		BrdStCd
					, ccist.com_cd_nm 			BrdStNm
					, cb.brd_nm 			BrdNm
					, cb.rlse_yn 			BrdRlseYn
					, if(cbaiadm.admn_auth_yn = 'Y', 'Y', 'N')                  SscrpBrdAdminAuthSettpYn
					, cmg.cart_mmb_grd_no 		CartMmbGrdNo
					, cmg.cart_mmb_grd_nm 		CartMmbGrdNm
					, cbai.reg             		RegYn
					, cbai.inq             		InqYn
					, cbai.chg             		ChgYn
					, cbai.del             		DelYn
					, cbai.mvg             		MvgYn
					, cbai.admn_auth_yn    		AdmnAuthYn
					`).
		// 게시판 상태 : 사용중
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd <> ?) cb`, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdDeleted).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 명
		Joins(`left join (select * from com_cd_info) ccityp
					on ccityp.com_cd = cb.brd_typ_cd`).
		// 게시판 명
		Joins(`left join (select * from com_cd_info) ccist
					on ccist.com_cd = cb.brd_st_cd`).
		// 카르텔 가입정보 : 요청자
		Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
    				on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		// 회원정보 : 요청자
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 카르텔 맴버 등급 : 요청자
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
		// 카르텔 게시판 권한 정보 : 요청자
		Joins(`inner join (select * from cart_brd_auth_info) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`).
		// 카르텔 맴버 등급 : 운영자
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and cart_mmb_dv_cd = ? and use_yn = ?) cmgadm
                    on cmgadm.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.CartMmbDvAdmin, bcnmafiacart.FlagY).
		// 카르텔 게시판 권한 정보 : 운영자
		Joins(`inner join (select * from cart_brd_auth_info) cbaiadm
                    on cbaiadm.cart_brd_reg_id = cb.cart_brd_reg_id
                        and cbaiadm.cart_mmb_grd_reg_id = cmgadm.cart_mmb_grd_reg_id`).
		Find(&cartBrdList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdListInq --> Find(&cartBrdList)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	for _, v := range cartBrdList {
		brdNAuths = append(brdNAuths, bmlmafiacart.BrdNAuthForBrdListInqV120{
			BrdNo:                    v.BrdNo,
			BrdTypCd:                 v.BrdTypCd,
			BrdTypNm:                 v.BrdTypNm,
			BrdStCd:                  v.BrdStCd,
			BrdStNm:                  v.BrdStNm,
			BrdNm:                    v.BrdNm,
			BrdRlseYn:                v.BrdRlseYn,
			SscrpBrdAdminAuthSettpYn: v.SscrpBrdAdminAuthSettpYn,
			BrdAuth: bmlmafiacart.BrdAuthForBrdListInqV110{
				CartMmbGrdNo: v.CartMmbGrdNo,
				CartMmbGrdNm: v.CartMmbGrdNm,
				RegYn:        v.RegYn,
				InqYn:        v.InqYn,
				ChgYn:        v.ChgYn,
				DelYn:        v.DelYn,
				MvgYn:        v.MvgYn,
				AdmnAuthYn:   v.AdmnAuthYn,
			},
		})
	}

	reply.BrdList = brdNAuths

	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForBrdListInqV120, 0)
	}

	return reply, true, "", ""
}

// 해당 카르텔맴버등급의 등급등록아이디, 등급명 찾기
func getCartMmbGrdFromGrdNo(pCartMmbGrds []dbmlmafiacart.CartMmbGrd, pCartMmbGrdNo string) (rCartMmbGrd dbmlmafiacart.CartMmbGrd) {
	for _, v := range pCartMmbGrds {
		if strings.Compare(v.CartMmbGrdNo, pCartMmbGrdNo) == 0 {
			return v
		}
	}
	return
}

// 해당 카르텔맴버등급의 등급등록아이디, 등급명 찾기
func getCartMmbGrdFromDvCd(pCartMmbGrds []dbmlmafiacart.CartMmbGrd, pCartMmbDvCd string) (rCartMmbGrd dbmlmafiacart.CartMmbGrd) {
	for _, v := range pCartMmbGrds {
		if strings.Compare(v.CartMmbDvCd, pCartMmbDvCd) == 0 {
			return v
		}
	}
	return
}

// BrdRegV110 : CART-10-002 게시판 등록 요청
// @Summary :
// @Description : 게시판유형코드를 요청정보로 부터 받고 있기 때문에 이제부터는 게시판기본정보만 가져올 수 있다면 모두 생성가능해짐
func BrdRegV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdRegReqV110) (bmlmafiacart.BrdRegReplyV110, bool, string, string) {
	var (
		reply            bmlmafiacart.BrdRegReplyV110
		cartNEntyV110    bmlmafiacart.CartNEntyV110
		cart             dbmlmafiacart.Cart
		cartBrd          dbmlmafiacart.CartBrd
		cartBrdAuthInfo  dbmlmafiacart.CartBrdAuthInfo
		cartBrdAuthInfos []dbmlmafiacart.CartBrdAuthInfo
		cartBaseBrd      dbmlmafiacart.CartBaseBrd
		cartMmbGrd       dbmlmafiacart.CartMmbGrd
		cartMmbGrds      []dbmlmafiacart.CartMmbGrd

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr error
		enc        *utility.ErrNCode
		brdCount   int64
	)

	pRequest.BrdRlseYn = strings.ToUpper(pRequest.BrdRlseYn)

	// 카르텔 관리자(보스, 언더보스) 여부 확인
	cartNEntyV110, enc = /*CART-10-002 게시판 등록 요청*/ getCartNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, bcnmafiacart.CartMngAuthTyBrdCre)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> getCartNEntryNAdmnInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> cartNEntyV110", cartNEntyV110)

	// 카르텔 번호로 등록아이디 찾기
	cart.CartNo = pRequest.CartNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Find(&cart)", cart)
	err = db.Limit(1).Find(&cart, &cart).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cart)", bcnmafiacommon.E001201030, bcnmafiacommon.E001201030Caus, bcnmafiacommon.E001201030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Find(&cart)", cart)

	// 카르텔의 게시판 마지막 번호
	err = db.Select(`cb.srt_seq`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cb on cb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		Order(`cb.srt_seq desc`).Limit(1).Find(&brdCount).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Count(&brdCount)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> brdCount", brdCount)

	// 기본 게시판 설정 정보
	cartBaseBrd.BrdTypCd = pRequest.BrdTypCd
	// 요청정보에 게시판 유형코드가 없다면 기본값을 일반게시판임
	if len(pRequest.BrdTypCd) < 1 {
		cartBaseBrd.BrdTypCd = bcnmafiacart.CartBrdTypeNormal
	}
	crdValid = db.Find(&cartBaseBrd, cartBaseBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartBaseBrd)", bcnmafiacommon.E001201185, bcnmafiacommon.E001201185Caus, bcnmafiacommon.E001201185Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartBaseBrd)", bcnmafiacommon.E001201186, bcnmafiacommon.E001201186Caus, bcnmafiacommon.E001201186Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Find(&cartBaseBrd)", cartBaseBrd)
	crdValid = nil

	// 기본값 설정
	_ = utility.RecastStruct(cartBaseBrd, &cartBrd)

	// 게시판 및 권한 등록
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시판 정보
	cartBrd.CartBrdRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdCarBrd, bcnmafiacart.SuffixRegIdCarBrd) // 카르텔게시판등록ID
	cartBrd.CartRegId = cart.CartRegId                                                                       // 카르텔등록ID
	cartBrd.BrdTypCd = cartBaseBrd.BrdTypCd                                                                  // 게시판유형코드
	cartBrd.BrdNm = pRequest.BrdNm                                                                           // 게시판명
	cartBrd.BrdNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)              // 게시판번호
	cartBrd.BrdStCd = bcnmafiacart.CartBrdUsing                                                              // 게시판상태코드
	cartBrd.ApndImgFileCnt = cartBaseBrd.ApndImgFileCnt                                                      // 첨부이미지파일수
	cartBrd.ApndVideoFileCnt = cartBaseBrd.ApndVideoFileCnt                                                  // 첨부동영상파일수
	cartBrd.SrtSeq = brdCount + 1                                                                            // 정렬순서 - 해당 카르텔 게시판의 수를 1만큼 증가시켜 등록함
	if !(strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> pRequest.BrdRlseYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.BrdRlseYn : "+pRequest.BrdRlseYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	cartBrd.RlseYn = pRequest.BrdRlseYn // 공개여부
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Create(&cartBrd)", cartBrd)

	// 카르텔 보드 생성
	crdValid = tx.Create(&cartBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Create(&cartBrd)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Create(&cartBrd)", bcnmafiacommon.E001201058, bcnmafiacommon.E001201058Caus, bcnmafiacommon.E001201058Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	crdValid = tx.Model(&cartMmbGrd).Where(`cart_reg_id = ?`, cartNEntyV110.CartRegId).Find(&cartMmbGrds)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartMmbGrds)", bcnmafiacommon.E001201135, bcnmafiacommon.E001201135Caus, bcnmafiacommon.E001201135Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartMmbGrds)", bcnmafiacommon.E001201136, bcnmafiacommon.E001201136Caus, bcnmafiacommon.E001201136Msg, errors.New(cartNEntyV110.CartNm+" 카르텔의 맴버 등급 설정 오류 - 맴버등급 조회 안됨"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 등급별 권한 설정
	// 개별권한 --> 전체권한 --> 기본권한 의 우선순위로 적용 - 풀어서 말하자면 개별권한이 있다면 개별권한이 가장 우선순위가 되어 적용됨. 개별, 전체 권한이 없으면 기본권한설정이 적용됨
	// 요청에 개별 권한이 있다면
	if len(pRequest.BrdAuth) > 0 {
		for _, v := range pRequest.BrdAuth {
			cartBrdAuthInfo.InitCartBrdAuthInfo()
			cartBrdAuthInfo.CartBrdRegId = cartBrd.CartBrdRegId // 카르텔게시판등록ID
			// 카르텔맴버그룹번호로부터 카르텔맴버그룹등록아이디 가져오기
			cartMmbGrd = getCartMmbGrdFromGrdNo(cartMmbGrds, v.CartMmbGrdNo)
			cartBrdAuthInfo.CartMmbGrdRegId = cartMmbGrd.CartMmbGrdRegId

			// 개설자는 모두 Y
			if strings.Compare(cartMmbGrd.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) == 0 {
				cartBrdAuthInfo.Reg = bcnmafiacart.FlagY        // 등록
				cartBrdAuthInfo.Inq = bcnmafiacart.FlagY        // 조회
				cartBrdAuthInfo.Chg = bcnmafiacart.FlagY        // 수정
				cartBrdAuthInfo.Del = bcnmafiacart.FlagY        // 삭제
				cartBrdAuthInfo.Mvg = bcnmafiacart.FlagY        // 이동
				cartBrdAuthInfo.AdmnAuthYn = bcnmafiacart.FlagY // 관리자권한여부
			} else {
				cartBrdAuthInfo.Reg = strings.ToUpper(v.RegYn)             // 등록
				cartBrdAuthInfo.Inq = strings.ToUpper(v.InqYn)             // 조회
				cartBrdAuthInfo.Chg = strings.ToUpper(v.ChgYn)             // 수정
				cartBrdAuthInfo.Del = strings.ToUpper(v.DelYn)             // 삭제
				cartBrdAuthInfo.Mvg = strings.ToUpper(v.MvgYn)             // 이동
				cartBrdAuthInfo.AdmnAuthYn = strings.ToUpper(v.AdmnAuthYn) // 관리자권한여부

				// 관리권한이 있는 경우 조회, 삭제 기능은 무조건 Y. 삭제 기능 체크가 안되어 있는 경우 게시판 관리 설정이 되어 있는 경우 삭제를 할 수 있는 건지 없는 것인지 모호해짐
				if strings.Compare(v.AdmnAuthYn, bcnmafiacart.FlagY) == 0 {
					cartBrdAuthInfo.Inq = bcnmafiacart.FlagY // 조회
					cartBrdAuthInfo.Chg = bcnmafiacart.FlagY // 수정
					cartBrdAuthInfo.Del = bcnmafiacart.FlagY // 삭제
					cartBrdAuthInfo.Mvg = bcnmafiacart.FlagY // 이동
				}

				// 공개설정이 되어 있는 경우 읽기는 무조건 Y
				if strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 {
					cartBrdAuthInfo.Inq = bcnmafiacart.FlagY // 조회
				}
			}
			cartBrdAuthInfo.Regdt = srvrTime
			cartBrdAuthInfo.Regr = pMmbInfo.MmbRegId

			cartBrdAuthInfos = append(cartBrdAuthInfos, cartBrdAuthInfo)
		}
	} else {
		// 기본 게시판 권한 설정 정보
		crdValid = tx.Select(`? 						CartBrdRegId
							 , cmg.cart_mmb_grd_reg_id  CartMmbGrdRegId
							 , cbbasi.reg            	Reg
							 , cbbasi.inq            	Inq
							 , cbbasi.chg            	Chg
							 , cbbasi.del            	Del
							 , cbbasi.mvg            	Mvg
							 , cbbasi.admn_auth_yn   	AdmnAuthYn
							 , now()                 	Regdt
							 , ?                  	 	Regr`,
			cartBrd.CartBrdRegId,
			// 등록자
			pMmbInfo.MmbRegId).
			// 카르텔 : 운영중
			Table(`(select * from cart where cart_no = ? and cart_st_cd = ? and cart_reg_id = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing, cart.CartRegId).
			// 카르텔 회원 등급 : 사용중
			Joins(`inner join (select * from cart_mmb_grd where use_yn = ? and cart_reg_id = ?) cmg
                    on cmg.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY, cart.CartRegId).
			// 카르텔 기본 게시판 권한 설정 정보 : 숏플
			Joins(`left join (select * from cart_base_brd_auth_settp_info where brd_typ_cd = ?) cbbasi
					on cbbasi.cart_mmb_dv_cd = cmg.cart_mmb_dv_cd`, bcnmafiacart.CartBrdTypeShortPle)
		crdValid = crdValid.Find(&cartBrdAuthInfos)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "ShtplBrdReg --> Find(&cartBrdAuthInfos)", bcnmafiacommon.E001201182, bcnmafiacommon.E001201182Caus, bcnmafiacommon.E001201182Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "ShtplBrdReg --> Find(&cartBrdAuthInfos)", bcnmafiacommon.E001201183, bcnmafiacommon.E001201183Caus, bcnmafiacommon.E001201183Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplBrdReg --> Scan(&cartBrdAuthInfos)", cartBrdAuthInfos)
	}

	// 게시판 권한 한번에 생성
	crdValid = tx.Create(&cartBrdAuthInfos)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Create(&cartBrdAuthInfos)", cartBrdAuthInfos)
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Create(&cartBrdAuthInfos)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != int64(len(cartBrdAuthInfos)) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Create(&cartBrdAuthInfos)", cartBrdAuthInfos)
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Create(&cartBrdAuthInfos)", bcnmafiacommon.E001201058, bcnmafiacommon.E001201058Caus, bcnmafiacommon.E001201058Msg, errors.New("게시판의 권한 정책 등록 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// BrdChgV110 : CART-10-003 게시판 수정 오청
// @Summary :
// @Description :
func BrdChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdChgReqV110) (bmlmafiacart.BrdChgReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.BrdChgReplyV110
	)

	return reply, true, "", ""
}

// BrdChgV120 : CART-10-003 게시판 수정 오청
// @Summary :
// @Description :
func BrdChgV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdChgReqV110) (bmlmafiacart.BrdChgReplyV110, bool, string, string) {
	var (
		reply                     bmlmafiacart.BrdChgReplyV110
		cartNBrdNEntyV110         bmlmafiacart.CartNBrdNEntyV110
		brdAuthForBrdChg          bmlmafiacart.BrdAuthForBrdChgV110
		cartBrd                   dbmlmafiacart.CartBrd
		cartBrdAuthInfo           dbmlmafiacart.CartBrdAuthInfo
		cartBrdAuthInfoForBrdChgs []bmlmafiacart.CartBrdAuthInfoForBrdChg

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr error
		enc        *utility.ErrNCode
	)

	pRequest.BrdRlseYn = strings.ToUpper(pRequest.BrdRlseYn)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-10-003 게시판 수정 오청*/ getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyBrdCre)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 스토리 게시판인 경우 "스토리"라는 말미는 고정이고 앞에 수식어를 변경할 수 있음
	if strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeStory) == 0 {
		if !strings.Contains(pRequest.BrdNm, bcnmafiacart.CartBrdNmTailStory) {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> pRequest.BrdNm", pRequest.BrdNm)
			enc = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("BrdChg --> pRequest.BrdNm").SetErrCode(bcnmafiacommon.E001201154, bcnmafiacommon.E001201154Caus, bcnmafiacommon.E001201154Msg).Log()
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 게시판의 등급별 권한 목록을 조회
	cartBrdAuthInfo.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	crdValid = db.Select(`cbai.cart_mmb_grd_reg_id
								, cbai.cart_brd_reg_id
								, cmg.cart_mmb_grd_no
								, cmg.cart_mmb_dv_cd
								, cmg.cart_mmb_grd_nm
								, cmg.auth_seq
								, cbai.reg
								, cbai.inq
								, cbai.chg
								, cbai.del
								, cbai.mvg
								, cbai.admn_auth_yn
								, cbai.moddt
								, cbai.modifr
								, cbai.regdt
								, cbai.regr
								`).
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_no = ?) cb`, cartNBrdNEntyV110.CartRegId, pRequest.BrdNo).
		Joins(`inner join (select * from cart_brd_auth_info) cbai
                    on cbai.cart_brd_reg_id = cb.cart_brd_reg_id`).
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
                    on cmg.cart_mmb_grd_reg_id = cbai.cart_mmb_grd_reg_id
                        and cmg.cart_reg_id = cb.cart_reg_id`, cartNBrdNEntyV110.CartRegId, bcnmafiacart.FlagY)
	crdValid = crdValid.Find(&cartBrdAuthInfoForBrdChgs)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartBrdAuthInfoForBrdChgs)", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartBrdAuthInfoForBrdChgs)", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 게시판 및 권한 등록
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시판 정보에 업데이트 할 사항이 있을 때만 업데이트
	if strings.Compare(cartNBrdNEntyV110.BrdNm, pRequest.BrdNm) != 0 || strings.Compare(cartNBrdNEntyV110.RlseYn, pRequest.BrdRlseYn) != 0 {
		// 게시판 정보
		cartBrd.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
		cartBrd.CartRegId = cartNBrdNEntyV110.CartRegId
		cartBrd.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
		cartBrd.BrdNo = cartNBrdNEntyV110.BrdNo
		cartBrd.BrdNm = pRequest.BrdNm // 게시판명
		cartBrd.BrdStCd = cartNBrdNEntyV110.BrdStCd
		cartBrd.ApndImgFileCnt = cartNBrdNEntyV110.ApndImgFileCnt
		cartBrd.ApndVideoFileCnt = cartNBrdNEntyV110.ApndVideoFileCnt
		cartBrd.SrtSeq = cartNBrdNEntyV110.SrtSeq
		if !(strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagN) == 0) {
			enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> pRequest.BrdRlseYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.BrdRlseYn : "+pRequest.BrdRlseYn))
			return reply, false, enc.Code(), enc.Msg()
		}
		cartBrd.RlseYn = pRequest.BrdRlseYn // 공개여부
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> Updates(&cartBrd)", cartBrd)

		// 카르텔 보드 업데이트
		crdValid = tx.Updates(&cartBrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> Updates(&cartBrd)", bcnmafiacommon.E001201059, bcnmafiacommon.E001201059Caus, bcnmafiacommon.E001201059Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> Updates(&cartBrd)", bcnmafiacommon.E001201060, bcnmafiacommon.E001201060Caus, bcnmafiacommon.E001201060Msg, errors.New("게시판 정보 수정 실패"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// 등급별 권한 설정
	// 개별권한 --> 전체권한 --> 기본권한 의 우선순위로 적용 - 풀어서 말하자면 개별권한이 있다면 개별권한이 가장 우선순위가 되어 적용됨. 개별, 전체 권한이 없으면 기본권한설정이 적용됨
	// 요청에 개별 권한이 있다면
	if len(pRequest.BrdAuth) > 0 {
		// 요청정보의 수정할 게시판 권한정보를 기준으로
		for _, v := range pRequest.BrdAuth {
			// 기존 게시판의 권한 정보를 비교
			for _, w := range cartBrdAuthInfoForBrdChgs {
				// 등급번호가 같을 때
				if IsSameString(v.CartMmbGrdNo, w.CartMmbGrdNo) {
					// 변경사항 비교를 위해 요청정보와 동일한 구조체로 변환
					_ = utility.RecastStruct(w, &brdAuthForBrdChg)
					// 변경사항이 있는지 확인 후 다르다면 요청정보의 정보로 업데이트
					if !IsSame(v, brdAuthForBrdChg) {
						cartBrdAuthInfo.InitCartBrdAuthInfo()
						cartBrdAuthInfo.CartBrdRegId = cartBrd.CartBrdRegId // 카르텔게시판등록ID
						// 카르텔맴버그룹번호로부터 카르텔맴버그룹등록아이디 가져오기
						cartBrdAuthInfo.CartMmbGrdRegId = w.CartMmbGrdRegId

						// 개설자는 모두 Y
						if strings.Compare(w.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) == 0 {
							cartBrdAuthInfo.Reg = bcnmafiacart.FlagY        // 등록
							cartBrdAuthInfo.Inq = bcnmafiacart.FlagY        // 조회
							cartBrdAuthInfo.Chg = bcnmafiacart.FlagY        // 수정
							cartBrdAuthInfo.Del = bcnmafiacart.FlagY        // 삭제
							cartBrdAuthInfo.Mvg = bcnmafiacart.FlagY        // 이동
							cartBrdAuthInfo.AdmnAuthYn = bcnmafiacart.FlagY // 관리자권한여부
						} else {
							cartBrdAuthInfo.Reg = strings.ToUpper(v.RegYn)             // 등록
							cartBrdAuthInfo.Inq = strings.ToUpper(v.InqYn)             // 조회
							cartBrdAuthInfo.Chg = strings.ToUpper(v.ChgYn)             // 수정
							cartBrdAuthInfo.Del = strings.ToUpper(v.DelYn)             // 삭제
							cartBrdAuthInfo.Mvg = strings.ToUpper(v.MvgYn)             // 이동
							cartBrdAuthInfo.AdmnAuthYn = strings.ToUpper(v.AdmnAuthYn) // 관리자권한여부

							// 관리권한이 있는 경우 조회, 삭제 기능은 무조건 Y. 삭제 기능 체크가 안되어 있는 경우 게시판 관리 설정이 되어 있는 경우 삭제를 할 수 있는 건지 없는 것인지 모호해짐
							if strings.Compare(v.AdmnAuthYn, bcnmafiacart.FlagY) == 0 {
								cartBrdAuthInfo.Inq = bcnmafiacart.FlagY // 조회
								cartBrdAuthInfo.Chg = bcnmafiacart.FlagY // 수정
								cartBrdAuthInfo.Del = bcnmafiacart.FlagY // 삭제
								cartBrdAuthInfo.Mvg = bcnmafiacart.FlagY // 이동
							}

							// 공개설정이 되어 있는 경우 읽기는 무조건 Y
							if strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 {
								cartBrdAuthInfo.Inq = bcnmafiacart.FlagY // 조회
							}
						}
						cartBrdAuthInfo.Regdt = srvrTime
						cartBrdAuthInfo.Regr = pMmbInfo.MmbRegId

						crdValid = tx.Updates(&cartBrdAuthInfo)
						err = crdValid.Error
						if err != nil {
							utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> Updates(&cartBrdAuthInfo)", cartBrdAuthInfo)
							enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> Create(&cartBrdAuthInfo)", bcnmafiacommon.E001201059, bcnmafiacommon.E001201059Caus, bcnmafiacommon.E001201059Msg, err)
							return reply, false, enc.Code(), enc.Msg()
						}
						if crdValid.RowsAffected < 1 {
							utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> Updates(&cartBrdAuthInfo) 정보 동일")
						}
						crdValid = nil
					}
				}
			}
		}
	}

	return reply, true, "", ""
}

// BrdDelV110 : CART-10-004 게시판 삭제 오청
// @Summary :
// @Description :
func BrdDelV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdDelReq) (bmlmafiacart.BrdDelReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.BrdDelReplyV110
		cartBrd           dbmlmafiacart.CartBrd
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		err               error
		enc               *utility.ErrNCode

		crdValid *gorm.DB
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-10-004 게시판 삭제 오청*/ getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyBrdCre)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdDel --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdDel --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	if len(cartNBrdNEntyV110.CartBrdRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel", bcnmafiacommon.E001201061, bcnmafiacommon.E001201061Caus, bcnmafiacommon.E001201061Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 일반 게시판만 삭제 가능
	if strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeNormal) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel --> Compare()", bcnmafiacommon.E001201116, bcnmafiacommon.E001201116Caus, bcnmafiacommon.E001201116Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청자가 게시판의 권한자인지 확인
	if strings.Compare(cartNBrdNEntyV110.AdmnAuthYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel --> Compare()", bcnmafiacommon.E001201025, bcnmafiacommon.E001201025Caus, bcnmafiacommon.E001201025Msg, errors.New("게시판 삭제 권한이 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시판 조회
	cartBrd.CartRegId = cartNBrdNEntyV110.CartRegId
	cartBrd.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	cartBrd.BrdNo = pRequest.BrdNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdDel --> cartBrd", cartBrd)
	err = db.Limit(1).Find(&cartBrd, &cartBrd).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel --> Find(&cartBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdDel --> Find(&cartBrd)", cartBrd)

	// 동일값이어서 업데이트가 안 될 오류를 미리 체크
	if strings.Compare(cartBrd.BrdStCd, bcnmafiacart.CartBrdDeleted) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel --> Compare(BrdStCd)", bcnmafiacommon.E001201997, bcnmafiacommon.E001201997Caus, bcnmafiacommon.E001201997Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시판 스키마에 삭제코드 적용
	cartBrd.BrdStCd = bcnmafiacart.CartBrdDeleted
	crdValid = db.Updates(&cartBrd)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdDel --> Updates(&cartBrd)", cartBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel --> Updates(&cartBrd)", bcnmafiacommon.E001201062, bcnmafiacommon.E001201062Caus, bcnmafiacommon.E001201062Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel --> Updates(&cartBrd)", bcnmafiacommon.E001201063, bcnmafiacommon.E001201063Caus, bcnmafiacommon.E001201063Msg, errors.New("게시판 삭제 상태코드 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// BrdAuthPlcyInqV110 : CART-10-005	게시판  권한  정책  조회
// @Summary :
// @Description :
func BrdAuthPlcyInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdAuthPlcyInqReq) (bmlmafiacart.BrdAuthPlcyInqReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.BrdAuthPlcyInqReplyV110
		brdAuths          []bmlmafiacart.BrdAuthForBrdAuthPlcyInqV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartBrdAuthInfo   dbmlmafiacart.CartBrdAuthInfo
		err               error
		enc               *utility.ErrNCode
		crdValid          *gorm.DB
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-10-005	게시판  권한  정책  조회*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdAuthPlcyInq --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdAuthPlcyInq --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	crdValid = db.Select(`cmg.cart_mmb_dv_cd CartMmbDvCd
						, cmg.cart_mmb_grd_no CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 	CartMmbGrdNm
						, cmg.base_auth_yn 		BaseAuthYn
						, if(cmg.auth_seq = 3, (select max(auth_seq) + 1 from cart_mmb_grd where cart_reg_id = ?), cmg.auth_seq) auth_seq
						, cbai.reg 				RegYn
						, cbai.inq 				InqYn
						, cbai.chg 				ChgYn
						, cbai.del 				DelYn
						, cbai.mvg 				MvgYn
						, cbai.admn_auth_yn 	AdmnAuthYn
						`, cartNBrdNEntyV110.CartRegId).
		Table(`(select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg`, cartNBrdNEntyV110.CartRegId, bcnmafiacart.FlagY).
		Joins(`inner join (select * from cart_brd_auth_info where cart_brd_reg_id = ?) cbai
						on cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, cartNBrdNEntyV110.CartBrdRegId).
		// 등급 순번 정렬 - 등급 3은 최하위 등급으로 강제 설정
		Order(`auth_seq asc`)

	// 강제설정으로 인하여 3번이 빠진 1, 2, 4, 5.... 로 반환되는 것을 3이 포함된 순차번호로 반환하기 위해 번호를 다시 부여
	crdValid = db.Select(`a.CartMmbDvCd
							, a.CartMmbGrdNo
							, a.CartMmbGrdNm
							, a.BaseAuthYn
							, row_number() over (order by a.auth_seq) 	RowNum
							, a.RegYn
							, a.InqYn
							, a.ChgYn
							, a.DelYn
							, a.MvgYn
							, a.AdmnAuthYn
							`).
		Table(`(?) a`, crdValid)
	err = crdValid.Find(&brdAuths).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdAuthPlcyInq --> Scan(&brdAuths)", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdAuthPlcyInq --> Scan(&brdAuths) cartBrdAuthInfo", cartBrdAuthInfo)

	reply.BrdAuths = brdAuths

	if len(reply.BrdAuths) < 1 || reply.BrdAuths == nil {
		reply.BrdAuths = make([]bmlmafiacart.BrdAuthForBrdAuthPlcyInqV110, 0)
	}

	return reply, true, "", ""
}

// BrdListIdxChgV110 : CART-10-006	게시판 목록 순번 수정 요청
// @Summary :
// @Description :
func BrdListIdxChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdListIdxChgReq) (bmlmafiacart.BrdListIdxChgReplyV110, bool, string, string) {
	var (
		reply         bmlmafiacart.BrdListIdxChgReplyV110
		cartBrd       dbmlmafiacart.CartBrd
		cartBrds      []dbmlmafiacart.CartBrd
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		err, txErr    error
		enc           *utility.ErrNCode

		crdValid *gorm.DB
		tx       *gorm.DB
	)

	// 카르텔 관리자(보스, 언더보스) 여부 확인
	cartNEntyV110, enc = /*CART-10-006	게시판 목록 순번 수정 요청*/ getCartNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, bcnmafiacart.CartMngAuthTyBrdCre)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> getCartNEntryNAdmnInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> cartNEntyV110", cartNEntyV110)

	// 요청자가 게시판의 권한자인지 확인
	if strings.Compare(cartNEntyV110.CartBrdCreYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdListIdxChg --> Compare()", bcnmafiacommon.E001201025, bcnmafiacommon.E001201025Caus, bcnmafiacommon.E001201025Msg, errors.New("게시판 관리 권한이 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시판 목록 조회
	crdValid = db.Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cart_brd on cart_brd.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		Order(`cart_brd.srt_seq`)
	err = crdValid.Find(&cartBrds).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdListIdxChg --> Compare()", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, errors.New("카르텔의 게시판 목록 조회 오류"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	for _, v := range pRequest.BrdList {
		// 위에서 조회한 게시판과 일치하는 게시판 가져오기
		for _, w := range cartBrds {
			if strings.Compare(w.BrdNo, v.BrdNo) == 0 {
				cartBrd = w
				// 게시판에 변경된 순번 적용
				cartBrd.SrtSeq = v.SrtSeq
				// 업데이트
				crdValid = tx.Updates(cartBrd)
				err = crdValid.Error
				if err != nil {
					enc = enc.NewTxSuccess(pMmbInfo, "BrdListIdxChg --> Updates(cartBrd)", bcnmafiacommon.E001201111, bcnmafiacommon.E001201111Caus, bcnmafiacommon.E001201111Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}
				crdValid = nil
			}
		}
	}

	// 게시판 목록 다시 조회하여 응답메시지 생성
	crdValid = tx.Select(`cb.brd_no	BrdNo
							, cb.brd_nm		BrdNm
							, cb.brd_typ_cd	BrdTypCd
							, cb.srt_seq		SrtSeq
							`).
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cb on cb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		Order(`cb.srt_seq`)
	err = crdValid.Find(&reply.BrdList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdListIdxChg --> Compare()", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, errors.New("카르텔의 게시판 목록 조회 오류"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	reply.CartNo = pRequest.CartNo

	return reply, true, "", ""
}

// PostComentListInqV110 : CART-15-001	댓글  목록  조회
// @Summary : 댓글과 그의 대댓글이 연이어서 나오도록 정렬. 이 때 댓글은 시간역순이며, 대댓글들은 시간순.
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentListInqReq) (bmlmafiacart.PostComentListInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.PostComentListInqReplyV110
	)

	return reply, true, "", ""
}

// PostComentListInqV120 : CART-15-001	댓글  목록  조회
// @Summary : 댓글과 그의 대댓글이 연이어서 나오도록 정렬. 이 때 댓글은 시간역순이며, 대댓글들은 시간순.
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentListInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentListInqReq) (bmlmafiacart.PostComentListInqReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.PostComentListInqReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		enc               *utility.ErrNCode
		encNew            *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-001	댓글  목록  조회*/ getCartNBrdOrEntryForOpenPostComment(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentListInq --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentListInq --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시물 조회
	reply.ComentList = PostCommentsInquiry(db, pMmbInfo, pRequest, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	return reply, true, "", ""
}

// PostComentRegV110 : CART-15-002	댓글  등록  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentRegV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentRegReq) (bmlmafiacart.PostComentRegReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.PostComentRegReplyV110
		postNBlk          bmlmafiacart.PostNBlk
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		comment           dbmlmafiacart.PostComent
		uprComment        dbmlmafiacart.PostComent
		post              dbmlmafiacart.CartPost
		srvrTime          time.Time
		err, txErr        error
		enc               *utility.ErrNCode

		crdValid *gorm.DB
		tx       *gorm.DB

		commentLvl int

		pushMsgData    bmlmafiacommon.PushMsgAL00100007
		pushMsgReqInfo map[string]string
		resultFlag     bool
		errCd, errMsg  string
	)

	// 게시물 댓글의 기본 레벨값
	commentLvl = bcnmafiacart.TopCommentLevel

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-002	댓글  등록  요청*/ getCartNBrdOrEntryForOpenPostComment(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> getCartNBrdOrEntryForOpenPostComment()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	err = db.Select(`cp.cart_post_reg_id 		CartPostRegId
						, cp.cart_brd_reg_id 		CartBrdRegId
						, c.cart_nm 				CartNm
						, cb.brd_no 				BrdNo
						, cb.brd_typ_cd 			BrdTypCd
						, cb.brd_nm 				BrdNm
						, cp.prts_cart_post_reg_id 	PrtsCartPostRegId
						, cp.post_lvl 				PostLvl
						, cp.mmb_reg_id 			MmbRegId
						, mnci.cart_ntry_st_cd		CartNtryStCd
						, cp.bltn_no 				BltnNo
						, cp.title 					Title
						, cp.ctt 					Ctt
						, cp.post_st_cd 			PostStCd
						, cp.file_apnd_yn 			FileApndYn
						, cp.vot_yn 				VotYn
						, cp.file_tot_cnt 			FileTotCnt
						, cp.coment_tot_cnt 		ComentTotCnt
						, cp.coment_wrtg_yn 		ComentWrtgYn
						, cp.regdt 					Regdt
						, cp.regr 					Regr
						, cp.moddt 					Moddt
						, cp.modifr 				Modifr
						, mb.blk_mmb_reg_id 		BlkMmbRegId
						, mb.blkfrddt 				Blkfrddt
						`).
		Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cp`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_info mi on mi.mmb_reg_id = cp.mmb_reg_id`).
		Joins(`inner join mmb_ntry_cart_info mnci on mnci.mmb_reg_id = mi.mmb_reg_id and mnci.cart_reg_id = c.cart_reg_id`).
		// 차단된 회원을 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
					on mb.blk_mmb_reg_id = cp.mmb_reg_id`, pMmbInfo.MmbRegId).
		Limit(1).Find(&postNBlk).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> Find(&postNBlk)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> Find(&postNBlk)", postNBlk)
	if len(postNBlk.CartPostRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg", bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 차단된 회원은 댓글을 달 수 없음 - 내가 게시자를 차단한 경우 댓글을 달 수 없음. 반대로 나는 게시자를 차단하지 않았지만, 게시자가 나를 차단했을 때는 댓글 작성이 가능하지만, 게시자는 나의 댓글을 볼 수는 없음.
	if len(postNBlk.BlkMmbRegId) > 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg", bcnmafiacommon.E001201114, bcnmafiacommon.E001201114Caus, bcnmafiacommon.E001201114Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, postNBlk.CartPostRegId, postNBlk.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(pRequest.UprComentNo) > 0 {
		// 상위댓글번호로 상위댓글등록아이디 조회
		err = db.Table(`(select * from post_coment where coment_no = ? and del_yn = ?) post_coment`, pRequest.UprComentNo, bcnmafiacart.FlagN).
			Limit(1).Find(&uprComment).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> Find(&uprComment)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(uprComment.ComentRegId) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> Find(&uprComment)", bcnmafiacommon.E001201067, bcnmafiacommon.E001201067Caus, bcnmafiacommon.E001201067Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 댓글 하위 답글은 동일 레빌(답글에 답글도 그 하위도 모두 동일)
		commentLvl = bcnmafiacart.ReplyCommentLevel
	}

	// 댓글 등록 비활성화 확인
	if strings.Compare(postNBlk.ComentWrtgYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> Compare()", bcnmafiacommon.E001201095, bcnmafiacommon.E001201095Caus, bcnmafiacommon.E001201095Msg, errors.New("댓글 등록 비활성화된 게시물"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 시작
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// insert할 댓글 초기화
	comment.InitPostComment()
	comment.CartPostRegId = postNBlk.CartPostRegId
	comment.Coment, enc = getValidTrimCommentV110(pMmbInfo, pRequest.Coment)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	comment.ComentImgUrl = pRequest.ComentImgUrl
	comment.ComentNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	comment.ComentRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdComment, bcnmafiacart.SuffixRegIdComment)
	comment.ComentLvl = commentLvl
	comment.MmbRegId = pMmbInfo.MmbRegId
	comment.DelYn = bcnmafiacart.FlagN
	comment.PrtsComentRegId = uprComment.ComentRegId
	comment.Regdt = srvrTime
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> Create(&comment)", comment)
	crdValid = tx.Create(&comment)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> Create(&comment)", bcnmafiacommon.E001201068, bcnmafiacommon.E001201068Caus, bcnmafiacommon.E001201068Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> Create(&comment)", bcnmafiacommon.E001201069, bcnmafiacommon.E001201069Caus, bcnmafiacommon.E001201069Msg, errors.New("댓글 등록 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	post.CartPostRegId = postNBlk.CartPostRegId
	post.CartBrdRegId = postNBlk.CartBrdRegId
	post.PrtsCartPostRegId = postNBlk.PrtsCartPostRegId
	post.PostLvl = postNBlk.PostLvl
	post.MmbRegId = postNBlk.MmbRegId
	post.BltnNo = postNBlk.BltnNo
	post.Title = sql.NullString{String: postNBlk.Title, Valid: true}
	post.Ctt = postNBlk.Ctt
	post.PostStCd = postNBlk.PostStCd
	post.FileApndYn = postNBlk.FileApndYn
	post.VotYn = postNBlk.VotYn
	post.FileTotCnt = sql.NullInt64{Int64: postNBlk.FileTotCnt, Valid: true}
	// cart_post에 댓글 수 증가
	post.ComentTotCnt = postNBlk.ComentTotCnt + 1
	post.ComentWrtgYn = postNBlk.ComentWrtgYn
	post.Regdt = postNBlk.Regdt
	post.Regr = postNBlk.Regr
	post.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	post.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> Updates(&post)", post)
	crdValid = tx.Updates(&post)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> Updates(&post)", bcnmafiacommon.E001201068, bcnmafiacommon.E001201068Caus, bcnmafiacommon.E001201068Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> Updates(&post)", bcnmafiacommon.E001201069, bcnmafiacommon.E001201069Caus, bcnmafiacommon.E001201069Msg, errors.New("댓글 등록시 게시물의 총댓글 수 증가 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	reply.ComentNo = comment.ComentNo

	// 자신의 글에 대한 알림은 제외함.
	if strings.Compare(postNBlk.MmbRegId, pMmbInfo.MmbRegId) == 0 {
		return reply, true, "", ""
	}

	// 게시물의 게시자가 카르텔 회원인 경우에만 알림
	if isJoinedCart(postNBlk.CartNtryStCd) {
		// 알림 : 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
		pushMsgData.CartNm = postNBlk.CartNm
		pushMsgData.BrdNm = postNBlk.BrdNm
		pushMsgData.BltnatclTitle = getPushTitle(post.Title.String, post.Ctt)
		pushMsgData.WrtrNick = pMmbInfo.Nick
		pushMsgData.CartNo = pRequest.CartNo
		pushMsgData.BrdNo = pRequest.BrdNo
		pushMsgData.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
		pushMsgData.BltnNo = post.BltnNo

		resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
		if !resultFlag {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> ConvertStructToMap(pushMsgData)", errMsg)
		}

		// Push 발송
		resultFlag, errCd, errMsg = utility.MsgTrms(db, bcnmafiacart.NotcTyCdCartNewComent, pMmbInfo.MmbRegId, "", postNBlk.MmbRegId, pushMsgReqInfo)
		if !resultFlag {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> MsgMassTrms", errCd, errMsg)
		}
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> isJoinedCart(postNBlk.CartNtryStCd)", "해당 게시물의 작성자가 참여중인 카르텔 회원이 아니므로 알림 발송하지 않음")
	}

	return reply, true, "", ""
}

// PostComentChgV110 : CART-15-003	댓글  수정  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentChgReq) (bmlmafiacart.PostComentChgReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.PostComentChgReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		comment           dbmlmafiacart.PostComent
		post              dbmlmafiacart.CartPost
		srvrTime          time.Time
		err               error
		enc               *utility.ErrNCode
		prtsComentRegId   string

		crdValid *gorm.DB
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-003	댓글  수정  요청*/ getCartNBrdOrEntryForOpenPostComment(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> getCartNBrdOrEntryForOpenPostComment()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	post.BltnNo = pRequest.BltnNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> Find(&post)", post)
	err = db.
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
		Limit(1).Find(&post, &post).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentChg --> Find(&post)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> Find(&post)", post)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, post.CartPostRegId, post.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	// 댓글등록아이디 조회, 권한 : 본인만 가능
	err = db.Table(`(select * from post_coment where coment_no = ?) post_coment`, pRequest.ComentNo).
		Joins(`inner join (select * from cart_post where cart_post_reg_id = ?) cp
					on cp.cart_post_reg_id = post_coment.cart_post_reg_id`, post.CartPostRegId).
		Limit(1).Find(&comment).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentChg --> Find(&comment)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(comment.ComentRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentChg --> Find(&comment)", bcnmafiacommon.E001201070, bcnmafiacommon.E001201070Caus, bcnmafiacommon.E001201070Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if strings.Compare(comment.DelYn, bcnmafiacart.FlagY) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentChg --> Find(&comment)", bcnmafiacommon.E001201071, bcnmafiacommon.E001201071Caus, bcnmafiacommon.E001201071Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if strings.Compare(comment.MmbRegId, pMmbInfo.MmbRegId) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentChg --> Find(&comment)", bcnmafiacommon.E001201072, bcnmafiacommon.E001201072Caus, bcnmafiacommon.E001201072Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	comment.Coment, enc = getValidTrimCommentV110(pMmbInfo, pRequest.Coment)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	comment.ComentImgUrl = pRequest.ComentImgUrl
	comment.PrtsComentRegId = prtsComentRegId
	comment.Regdt = srvrTime
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> Updates(&comment)", comment)
	crdValid = db.Updates(&comment)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> Updates(&comment)", bcnmafiacommon.E001201073, bcnmafiacommon.E001201073Caus, bcnmafiacommon.E001201073Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> Updates(&comment)", bcnmafiacommon.E001201074, bcnmafiacommon.E001201074Caus, bcnmafiacommon.E001201074Msg, errors.New("댓글 수정 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// PostComentDelV110 : CART-15-004	댓글  삭제  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentDelV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentDelReq) (bmlmafiacart.PostComentDelReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.PostComentDelReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		postComment       dbmlmafiacart.PostComent
		post              dbmlmafiacart.CartPost
		srvrTime          time.Time
		err, txErr        error
		enc               *utility.ErrNCode

		tx       *gorm.DB
		crdValid *gorm.DB
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-004	댓글  삭제  요청*/ getCartNBrdOrEntryForOpenPostComment(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> getCartNBrdOrEntryForOpenPostComment()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 댓글 조회
	err = db.Select(`pc.coment_reg_id
						, pc.coment_no
						, pc.prts_coment_reg_id
						, pc.cart_post_reg_id
						, pc.coment_lvl
						, pc.mmb_reg_id
						, pc.coment
						, pc.del_yn
						, pc.regdt
						, pc.moddt
						, pc.coment_img_url
						`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, pRequest.BltnNo).
		Joins(`inner join (select * from post_coment where coment_no = ?) pc
					on pc.cart_post_reg_id = cp.cart_post_reg_id`, pRequest.ComentNo).
		Scan(&postComment).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Scan(&postComment)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> Scan(&postComment)", postComment)

	if len(postComment.ComentRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Scan(&postComment)", bcnmafiacommon.E001201070, bcnmafiacommon.E001201070Caus, bcnmafiacommon.E001201070Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	if strings.Compare(postComment.DelYn, bcnmafiacart.FlagY) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Scan(&postComment)", bcnmafiacommon.E001201071, bcnmafiacommon.E001201071Caus, bcnmafiacommon.E001201071Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청자 본인의 댓글이 아니면 삭제 불가
	if !(strings.Compare(postComment.MmbRegId, pMmbInfo.MmbRegId) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg", bcnmafiacommon.E001201072, bcnmafiacommon.E001201072Caus, bcnmafiacommon.E001201072Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 시작
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 댓글 삭제
	postComment.DelYn = bcnmafiacart.FlagY
	postComment.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> Updates(&postComment)", postComment)

	crdValid = tx.Updates(&postComment)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Updates(&postComment)", bcnmafiacommon.E001201075, bcnmafiacommon.E001201075Caus, bcnmafiacommon.E001201075Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Updates(&postComment)", bcnmafiacommon.E001201076, bcnmafiacommon.E001201076Caus, bcnmafiacommon.E001201076Msg, errors.New("댓글 삭제 상태코드 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 게시물 조회
	post.CartPostRegId = postComment.CartPostRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> Find(&post)", post)
	post.BltnNo = pRequest.BltnNo
	err = tx.Limit(1).Find(&post, &post).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Find(&post)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> Find(&post)", post)
	if len(post.CartPostRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Find(&post)", bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// cart_post에 댓글 수 증가
	post.CartPostRegId = postComment.CartPostRegId
	post.ComentTotCnt = post.ComentTotCnt - 1
	post.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	post.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> Updates(&post)", post)
	crdValid = tx.Updates(&post)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Updates(&post)", bcnmafiacommon.E001201075, bcnmafiacommon.E001201075Caus, bcnmafiacommon.E001201075Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Updates(&post)", bcnmafiacommon.E001201076, bcnmafiacommon.E001201076Caus, bcnmafiacommon.E001201076Msg, errors.New("댓글 등록시 게시물의 총댓글 수 증가 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// PostComentDclV110 : CART-15-005	댓글  신고  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentDclV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentDclReq) (bmlmafiacart.PostComentDclReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.PostComentDclReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		commentDcl        dbmlmafiacart.MmbPostComentDcl
		comment           dbmlmafiacart.PostComent
		srvrTime          time.Time
		err               error
		enc               *utility.ErrNCode

		crdValid *gorm.DB
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-005	댓글  신고  요청*/ getCartNBrdOrEntryForOpenPostComment(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDcl --> getCartNBrdOrEntryForOpenPostComment()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDcl --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 댓글번호로 댓글등록아이디 가져오기
	comment.ComentNo = pRequest.ComentNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDcl --> Find(&comment)", comment)
	err = db.Limit(1).Find(&comment, &comment).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentListInq", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDcl --> Find(&comment)", comment)

	if len(comment.ComentRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg", bcnmafiacommon.E001201070, bcnmafiacommon.E001201070Caus, bcnmafiacommon.E001201070Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 삭제된 댓글은 수정할 수 없음
	if strings.Compare(comment.DelYn, bcnmafiacart.FlagY) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg", bcnmafiacommon.E001201071, bcnmafiacommon.E001201071Caus, bcnmafiacommon.E001201071Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원 게시물 댓글 신고 schema
	commentDcl.ComentRegId = comment.ComentRegId
	commentDcl.MmbRegId = pMmbInfo.MmbRegId
	// 게시물신고사유코드 검사
	b, e := ExistComCd(db, bcnmafiacart.CdGrpIdComentDclRsn, pRequest.ComentDclRsnCd)
	if !b {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> pRequest.ComentDclRsnCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
		return reply, false, enc.Code(), enc.Msg()
	}
	commentDcl.ComentDclRsnCd = pRequest.ComentDclRsnCd
	commentDcl.Rptdt = srvrTime
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDcl --> upsert(&commentDcl)", commentDcl)
	// 댓글신고사유코드 upsert
	crdValid = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "coment_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"coment_dcl_rsn_cd"}),
	}).Create(&commentDcl)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDcl --> upsert(&commentDcl)", bcnmafiacommon.E001201077, bcnmafiacommon.E001201077Caus, bcnmafiacommon.E001201077Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDcl --> upsert(&commentDcl)", bcnmafiacommon.E001201078, bcnmafiacommon.E001201078Caus, bcnmafiacommon.E001201078Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// PostComentInfoInqV110 : CART-15-006	댓글 정보 조회
// @Summary :
// @Description :
func PostComentInfoInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentInfoInqReq) (bmlmafiacart.PostComentInfoInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.PostComentInfoInqReplyV110
	)

	return reply, true, "", ""
}

// PostComentInfoInqV120 : CART-15-006	댓글 정보 조회
// @Summary :
// @Description :
func PostComentInfoInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentInfoInqReq) (bmlmafiacart.PostComentInfoInqReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.PostComentInfoInqReplyV110
		postComentInfo    bmlmafiacart.PostComentInfoInqReply
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		post              dbmlmafiacart.CartPost
		err               error
		enc               *utility.ErrNCode
		encNew            *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-006	댓글 정보 조회*/ getCartNBrdOrEntryForOpenPostComment(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentInfoInq --> getCartNBrdOrEntryForOpenPostComment()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentInfoInq --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	err = db.Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cart_post`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
		Limit(1).Find(&post).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentInfoInq --> Find(&post)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentInfoInq --> Find(&post)", post)
	if len(post.CartPostRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentInfoInq --> Find(&post)", bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, post.CartPostRegId, post.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentInfoInq --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시물 조회
	postComentInfo = PostCommentInquiry(db, pMmbInfo, pRequest, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(postComentInfo, &reply.PostComentInfoForPostComentInfoInq)

	return reply, true, "", ""
}

// PostSymptyRegChgV110 : CART-16-001	공감  등록/수정  요청
// @Summary :
// @Description :
func PostSymptyRegChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostSymptyRegChgReq) (bmlmafiacart.PostSymptyRegChgReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.PostSymptyRegChgReplyV110
		postNBlk          bmlmafiacart.PostNBlk
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		sympty            dbmlmafiacart.MmbPostSympty
		srvrTime          time.Time
		err               error
		enc               *utility.ErrNCode

		crdValid *gorm.DB

		pushMsgData    bmlmafiacommon.PushMsgAL00100008
		pushMsgReqInfo map[string]string
		resultFlag     bool
		errCd, errMsg  string
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-16-001	공감  등록/수정  요청*/ getCartNBrdOrEntryForOpenPostComment(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> getCartNBrdOrEntryForOpenPostComment()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	err = db.Select(`cp.cart_post_reg_id 		CartPostRegId
						, cp.cart_brd_reg_id 		CartBrdRegId
						, c.cart_nm 				CartNm
						, cb.brd_no 				BrdNo
						, cb.brd_typ_cd 				BrdTypCd
						, cb.brd_nm 				BrdNm
						, cp.prts_cart_post_reg_id 	PrtsCartPostRegId
						, cp.post_lvl 				PostLvl
						, cp.mmb_reg_id 			MmbRegId
						, cp.bltn_no 				BltnNo
						, cp.title 					Title
						, cp.ctt 					Ctt
						, cp.post_st_cd 			PostStCd
						, cp.file_apnd_yn 			FileApndYn
						, cp.vot_yn 				VotYn
						, cp.file_tot_cnt 			FileTotCnt
						, cp.coment_tot_cnt 		ComentTotCnt
						, cp.coment_wrtg_yn 		ComentWrtgYn
						, cp.regdt 					Regdt
						, cp.regr 					Regr
						, cp.moddt 					Moddt
						, cp.modifr 				Modifr
						, mb.blk_mmb_reg_id 		BlkMmbRegId
						, mb.blkfrddt 				Blkfrddt
						`).
		Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cp`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
		// 차단된 회원은 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
					on mb.blk_mmb_reg_id = cp.mmb_reg_id`, pMmbInfo.MmbRegId).
		Limit(1).Find(&postNBlk).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostSymptyRegChg --> Find(&postNBlk)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> Find(&postNBlk)", postNBlk)
	if len(postNBlk.CartPostRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostSymptyRegChg --> Find(&postNBlk)", bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 차단된 회원은 댓글을 달 수 없음
	if len(postNBlk.BlkMmbRegId) > 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostSymptyRegChg --> Find(&postNBlk)", bcnmafiacommon.E001201115, bcnmafiacommon.E001201115Caus, bcnmafiacommon.E001201115Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, postNBlk.CartPostRegId, postNBlk.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// upsert 전 이미 동일한 값으로 등록되어 있는지 확인. 값이 같을 경우 crdValid.RowsAffected = 0 으로 오류 발생하기 전에 체크
	sympty.CartPostRegId = postNBlk.CartPostRegId
	sympty.MmbRegId = pMmbInfo.MmbRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> Find(&sympty)", sympty)
	crdValid = db.Find(&sympty)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostSymptyRegChg --> Find(&sympty)", bcnmafiacommon.E001201079, bcnmafiacommon.E001201079Caus, bcnmafiacommon.E001201079Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> Find(&sympty)", sympty)
	if strings.Compare(sympty.SymptyIconCd, pRequest.SymptyIconCd) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostSymptyRegChg --> Compare()", bcnmafiacommon.E001201088, bcnmafiacommon.E001201088Caus, bcnmafiacommon.E001201088Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	// TODO : 감정 변경시에도 계속 알려야 하는지 확인 필요
	// 등록된 공감이 없을 때, 즉 최초 공감 등록시에만 알림. 수정시에는 알림이 없음.
	if crdValid.RowsAffected < 1 {
		// 자신의 글에 대한 알림은 제외하므로 자신의 글이 아닌 경우에만 알림
		if strings.Compare(postNBlk.MmbRegId, pMmbInfo.MmbRegId) != 0 {
			// 공감 등록자가 게시물 작성자에게 알림
			// 게시물의 게시자가 카르텔 회원인 경우에만 알림
			if isJoinedCart(postNBlk.CartNtryStCd) {
				// 알림 : 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
				pushMsgData.CartNm = postNBlk.CartNm
				pushMsgData.BrdNm = postNBlk.BrdNm
				pushMsgData.BltnatclTitle = getPushTitle(postNBlk.Title, postNBlk.Ctt)
				pushMsgData.WrtrNick = pMmbInfo.Nick
				pushMsgData.CartNo = pRequest.CartNo
				pushMsgData.BrdNo = pRequest.BrdNo
				pushMsgData.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
				pushMsgData.BltnNo = pRequest.BltnNo

				resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
				if !resultFlag {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> ConvertStructToMap(pushMsgData)", errMsg)
				}

				// Push 발송
				resultFlag, errCd, errMsg = utility.MsgTrms(db, bcnmafiacart.NotcTyCdCartNewSympty, pMmbInfo.MmbRegId, "", postNBlk.MmbRegId, pushMsgReqInfo)
				if !resultFlag {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> MsgMassTrms", errCd, errMsg)
				}
			} else {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> isJoinedCart(postNBlk.CartNtryStCd)", "해당 게시물의 작성자가 참여중인 카르텔 회원이 아니므로 알림 발송하지 않음")
			}
		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> isJoinedCart(postNBlk.CartNtryStCd)", "자신의 글에는 알림 발송하지 않음")
		}
	}
	crdValid = nil

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 등록할 테이블 스키마 데이터
	sympty.InitMmbPostSympty()
	sympty.CartPostRegId = postNBlk.CartPostRegId
	sympty.MmbRegId = pMmbInfo.MmbRegId
	// 공감아이콘코드 검사
	b, e := ExistComCd(db, bcnmafiacart.CdGrpIdSymptyIcon, pRequest.SymptyIconCd)
	if !b {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> pRequest.SymptyIconCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
		return reply, false, enc.Code(), enc.Msg()
	}
	sympty.SymptyIconCd = pRequest.SymptyIconCd
	sympty.Regdt = srvrTime
	sympty.Regr = pMmbInfo.MmbRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> upsert(&sympty)", sympty)
	// upsert 공감아이콘
	crdValid = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "cart_post_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"sympty_icon_cd"}),
	}).Create(&sympty)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostSymptyRegChg --> upsert(&sympty)", bcnmafiacommon.E001201079, bcnmafiacommon.E001201079Caus, bcnmafiacommon.E001201079Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 이미 값이 동일한 경우 upsert되지 않아 rows 가 0이 됨
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostSymptyRegChg --> upsert(&sympty)", bcnmafiacommon.E001201080, bcnmafiacommon.E001201080Caus, bcnmafiacommon.E001201080Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// PostSymptyInqV110 : CART-16-002	공감  목록  조회
// @Summary :
// @Description :
func PostSymptyInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostSymptyInqReq) (bmlmafiacart.PostSymptyInqReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.PostSymptyInqReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		symptyList        []bmlmafiacart.SymptyForPostSymptyInq
		err               error
		enc               *utility.ErrNCode
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-16-002	공감  목록  조회*/ getCartNBrdOrEntryForOpenPostComment(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyInq --> getCartNBrdOrEntryForOpenPostComment()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyInq --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	err = db.Select(`mi.mmb_no                MmbNo
						 , nci.file_logic_path     MmbProfNftCrdImgUrl
						 , mi.nick                  Nick
						 , mps.sympty_icon_cd SymptyIconCd
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ?) cb
                    on c.cart_reg_id = cb.cart_reg_id`, pRequest.BrdNo, bcnmafiacart.CartBrdUsing).
		Joins(`inner join (select * from cart_post where bltn_no = ? and post_st_cd = ?) cp
                    on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		Joins(`inner join mmb_post_sympty mps
                    on cp.cart_post_reg_id = mps.cart_post_reg_id`).
		Joins(`inner join mmb_info mi
                    on mps.mmb_reg_id = mi.mmb_reg_id`).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
                		on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostSympaty])).
		Order(`mps.regdt desc`).
		Scan(&symptyList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostSymptyInq --> Scan(&symptyList)", bcnmafiacommon.E001201081, bcnmafiacommon.E001201081Caus, bcnmafiacommon.E001201081Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyInq --> Scan(&symptyList)", symptyList)

	reply.SymptyList = symptyList

	if len(reply.SymptyList) < 1 || reply.SymptyList == nil {
		reply.SymptyList = make([]bmlmafiacart.SymptyForPostSymptyInq, 0)
	}

	return reply, true, "", ""
}

// RegBrdInqV110 : CART-17-001	등록용  게시판  목록  조회
// @Summary : 화면번호 66 게시글 이동시 이동할 대상 게시판 목록임. 공지사항과 한줄응원은 UI상에서 항상 등록된 것으로 되어 있어 등록기능이 없다보니 항상 즐겨찾기 여부는 'N'임.
// @Description : 게시판의 목록을 조회하는 것 자체는 권한을 확인하지 않고 조회할 수 있게 변경함. 과거에는 게시판의 등록/이동을 위한 기능으로 생각하여 권한체크가 있었음. 권한 개편 이후로는 게시판에 대한 행위 자체의 API 에서 권한을 검증하고 있으므로 여기서는 권한 체크하지 않도록 함.
func RegBrdInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.RegBrdInqReq) (bmlmafiacart.RegBrdInqReplyV110, bool, string, string) {
	var (
		reply         bmlmafiacart.RegBrdInqReplyV110
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		brds          []bmlmafiacart.BrdForRegBrdInq
		err           error
		enc           *utility.ErrNCode
	)

	// 게시물의 이동버튼에서 이미 권한 확인을 하기 때문에 여기서 권한 체크하지 않음
	cartNEntyV110, enc = getCartNEntryWithCheckMemberV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "RegBrdInqV110 --> getCartNEntryV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "RegBrdInqV110 --> cartNEntyV110", cartNEntyV110)

	// 게시판 상태코드가 '등록'인 게시판 목록을 조회
	err = db.Select(`cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, com_cd_info.com_cd_nm 									BrdTypNm
						, cb.brd_nm 												BrdNm
						, if(mmb_cart_brd_bkmk.brd_bkmk_st_cd = ?, ? ,?) 	BrdBkmkYn
						`,
		bcnmafiacart.CartBrdBkmkStY, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		// 현재 관리자 페이지가 없기 때문에 생성되자마자 등록 상태가 아닌 사용 상태임. 추후 관리자 페이지가 구현되면 절차가 바뀔 수 있음.
		// 일반, story 게시판으로의 이동만 가능
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) cb`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and (cart_st_cd = ? || cart_st_cd = ?)) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartReg, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    				on mmb_cart_brd_bkmk.cart_brd_reg_id = cb.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cb.brd_typ_cd`).
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_ntry_st_cd = 'CA00300004' and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 카르텔 회원 권한
		Joins(`inner join (select * from cart_mmb_grd) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`).
		// 게시판의 쓰기 권한 확인
		Joins(`inner join (select * from cart_brd_auth_info where reg = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Order(`cb.srt_seq`).
		Scan(&brds).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "RegBrdInq --> Scan(&brds)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "RegBrdInq --> Scan(&brds)", brds)

	reply.BrdList = brds

	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.BrdForRegBrdInq, 0)
	}

	return reply, true, "", ""
}

// PostInfoInqV110 : CART-17-002	게시물  정보  조회
// @Summary :
// @Description :
func PostInfoInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostInfoInqReq) (bmlmafiacart.PostInfoInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.PostInfoInqReplyV110
	)

	return reply, true, "", ""
}

// PostInfoInqV120 : CART-17-002	게시물  정보  조회
// @Summary :
// @Description :
func PostInfoInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostInfoInqReq) (bmlmafiacart.PostInfoInqReplyV120, bool, string, string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		reply bmlmafiacart.PostInfoInqReplyV120

		post      bmlmafiacart.PostInfoForPostInfoInqV120
		postFiles []bmlmafiacart.PostFileForPostInfoInqV120
		sympties  []bmlmafiacart.SymptyForPostInfoInq
		coments   []bmlmafiacart.ComentForPostInfoInq
		// postSscrpPlans []bmlmafiassc.PostSscrpPlanList4SscrpPostInfoInqReply
		votInfo bmlmafiacart.VotInfoForPostInfoInq
		vots    []bmlmafiacart.VotItemForPostInfoInq

		req bmlmafiacart.PostInfoInqReq

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	_ = utility.RecastStruct(pRequest, &req)

	post, postFiles, sympties, coments, _, votInfo, vots = PostInquiry(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, req, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
	// encNew.Logging("InqPostInfo()", postFiles, sympties, coments, postSscrpPlans, vots)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(post, &reply)
	reply.PostFileList = postFiles
	reply.SymptyList = sympties
	reply.ComentList = coments
	reply.VotInfo = votInfo
	reply.VotList = vots

	return reply, true, "", ""
}

// PostRegV110 : CART-17-003	게시물  등록  요청
// @Summary :
// @Description :
func PostRegV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostRegReq) (bmlmafiacart.PostRegReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.PostRegReplyV110
	)
	return reply, true, "", ""
}

// PostRegV120 : CART-17-003	게시물  등록  요청
// @Summary :
// @Description :
func PostRegV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostRegReqV120) (bmlmafiacart.PostRegReplyV110, bool, string, string) {

	var (
		reply       bmlmafiacart.PostRegReplyV110
		commonReq   bmlmafiassc.PostRegistrationReq
		commonReply bmlmafiassc.PostRegistrationReply
		encNew      *utility.ErrNCode

		pushMsgData      bmlmafiacommon.PushMsgAL00100002
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string

		err   error
		tx    *gorm.DB
		txErr error

		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostRegistration(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		err = DeletePostTempFile(s3Info, commonReq.PostFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	// 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.FrndNick = pMmbInfo.Nick
	pushMsgData.CartNm = commonReply.DbmlCart.CartNm
	pushMsgData.BrdNm = commonReply.DbmlCartBrd.BrdNm
	pushMsgData.BltnatclTitle = getPushTitle(commonReply.DbmlCartPost.Title.String, commonReply.DbmlCartPost.Ctt)
	pushMsgData.CartNo = commonReply.DbmlCart.CartNo
	pushMsgData.BrdNo = commonReply.BrdNo
	pushMsgData.BrdTypCd = commonReply.BrdTypCd
	pushMsgData.BltnNo = commonReply.BltnNo

	// 새글 등록자의 친구목록 조회
	err = db.Select(`receiver_mi.mmb_reg_id 	MmbRegId
							, sender_mi.mmb_reg_id 	SndgMmbRegId
     						, receiver_md.push_id   PushId
							`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) sender_mi`, pMmbInfo.MmbRegId).
		// 나를 친구로 등록하고 알림 받기를 설정한 회원조회
		Joins(`inner join (select * from mmb_frnd where mmb_frnd_reg_id = ? and notc_yn = ?) receiver_mf
					on sender_mi.mmb_reg_id = receiver_mf.mmb_frnd_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.FlagY).
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ?) receiver_mi
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.StepAllCompl).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Scan(&pushMsgTrmsInfos)").
			SetErrCode(bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg).
			SetTxCommitYn(true).
			SetErr(err).Log()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg -> Scan(&pushMsgTrmsInfos)", pushMsgTrmsInfos)

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 대량 발송
	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdFrnd, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> MsgMassTrms", errCd, errMsg)
	}

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo

	return reply, true, "", ""
}

// PostRegV130 : CART-17-003	게시물  등록  요청
// @Summary :
// @Description :
func PostRegV130(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostRegReqV130) (bmlmafiacart.PostRegReplyV130, bool, string, string) {

	var (
		reply         bmlmafiacart.PostRegReplyV130
		commonReq     bmlmafiassc.PostRegistrationReqV130
		commonReqV100 bmlmafiassc.PostRegistrationReq
		commonReply   bmlmafiassc.PostRegistrationForStreamingReply
		encNew        *utility.ErrNCode

		pushMsgData      bmlmafiacommon.PushMsgAL00100002
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string

		err   error
		tx    *gorm.DB
		txErr error

		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostRegistrationForStreaming(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		_ = utility.RecastStruct(commonReq, &commonReqV100)
		err = DeletePostTempFile(s3Info, commonReqV100.PostFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	// 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.FrndNick = pMmbInfo.Nick
	pushMsgData.CartNm = commonReply.DbmlCart.CartNm
	pushMsgData.BrdNm = commonReply.DbmlCartBrd.BrdNm
	pushMsgData.BltnatclTitle = getPushTitle(commonReply.DbmlCartPost.Title.String, commonReply.DbmlCartPost.Ctt)
	pushMsgData.CartNo = commonReply.DbmlCart.CartNo
	pushMsgData.BrdNo = commonReply.BrdNo
	pushMsgData.BrdTypCd = commonReply.BrdTypCd
	pushMsgData.BltnNo = commonReply.BltnNo

	// 새글 등록자의 친구목록 조회
	err = db.Select(`receiver_mi.mmb_reg_id 	MmbRegId
							, sender_mi.mmb_reg_id 	SndgMmbRegId
     						, receiver_md.push_id   PushId
							`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) sender_mi`, pMmbInfo.MmbRegId).
		// 나를 친구로 등록하고 알림 받기를 설정한 회원조회
		Joins(`inner join (select * from mmb_frnd where mmb_frnd_reg_id = ? and notc_yn = ?) receiver_mf
					on sender_mi.mmb_reg_id = receiver_mf.mmb_frnd_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.FlagY).
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ?) receiver_mi
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.StepAllCompl).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Scan(&pushMsgTrmsInfos)").
			SetErrCode(bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg).
			SetTxCommitYn(true).
			SetErr(err).Log()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg -> Scan(&pushMsgTrmsInfos)", pushMsgTrmsInfos)

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 대량 발송
	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdFrnd, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> MsgMassTrms", errCd, errMsg)
	}

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo
	reply.StrmVideoFileList = commonReply.StrmVideoFileList

	return reply, true, "", ""
}

// PostChgV110 : CART-17-004	게시물  수정  요청
// @Summary :
// @Description :
func PostChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostChgReq) (bmlmafiacart.PostChgReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.PostChgReplyV110
	)

	return reply, true, "", ""
}

// PostChgV120 : CART-17-004	게시물  수정  요청
// @Summary :
// @Description :
func PostChgV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostChgReqV120) (bmlmafiacart.PostChgReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.PostChgReplyV110

		commonReq   bmlmafiassc.PostEditReq
		commonReply bmlmafiassc.PostEditReply
		encNew      *utility.ErrNCode

		err    error
		tx     *gorm.DB
		txErr  error
		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEdit(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		var postFileList []bmlmafiacart.PostFileForPostRegV120
		_ = utility.RecastStruct(commonReq.PostFileList, &postFileList)
		err = DeletePostTempFile(s3Info, postFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo

	return reply, true, "", ""
}

// PostChgV130 : CART-17-004	게시물  수정  요청
// @Summary :
// @Description :
func PostChgV130(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostChgReqV130) (bmlmafiacart.PostChgReplyV130, bool, string, string) {
	var (
		reply bmlmafiacart.PostChgReplyV130

		commonReq   bmlmafiassc.PostEditReqV130
		commonReply bmlmafiassc.PostEditForStreamingReply
		encNew      *utility.ErrNCode

		err    error
		tx     *gorm.DB
		txErr  error
		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEditForStreaming(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		var postFileList []bmlmafiacart.PostFileForPostRegV120
		_ = utility.RecastStruct(commonReq.PostFileList, &postFileList)
		err = DeletePostTempFile(s3Info, postFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo
	reply.StrmVideoFileList = commonReply.StrmVideoFileList

	return reply, true, "", ""
}

// PostDelV110 : CART-17-005	게시물  삭제  요청
// @Summary :
// @Description :
func PostDelV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostDelReq) (bmlmafiacart.PostDelReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.PostDelReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartPost          dbmlmafiacart.CartPost
		srvrTime          time.Time
		err               error
		enc               *utility.ErrNCode

		crdValid *gorm.DB
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-17-005	게시물  삭제  요청*/ getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시물 조회
	cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	err = db.Limit(1).Find(&cartPost, &cartPost).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where del = ?) cbai
					on cbai.cart_brd_reg_id = cp.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Find(&cartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시판 권한 확인
	_, enc = getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyBrdCre)
	if enc != nil {
		// 자신의 글인지 확인
		if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
			enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시물 스키마에 삭제코드 적용
	cartPost.PostStCd = bcnmafiacart.CartPostDeleted
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Updates(&cartPost)", cartPost)
	crdValid = db.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Updates(&cartPost)", bcnmafiacommon.E001201086, bcnmafiacommon.E001201086Caus, bcnmafiacommon.E001201086Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Updates(&cartPost)", bcnmafiacommon.E001201087, bcnmafiacommon.E001201087Caus, bcnmafiacommon.E001201087Msg, errors.New("게시물 삭제시 상태코드 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// PostMvgV110 : CART-17-006	게시물  이동  요청
// @Summary :
// @Description :
func PostMvgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostMvgReq) (bmlmafiacart.PostMvgReplyV110, bool, string, string) {
	var (
		reply                 bmlmafiacart.PostMvgReplyV110
		post4PostMvgReplyV110 bmlmafiacart.Post4PostMvgReplyV110
		cartNBrdNEntyV110     bmlmafiacart.CartNBrdNEntyV110
		regIds                bmlmafiacart.RegIdsForPostMvg
		post                  *dbmlmafiacart.CartPost
		brdNm                 string // 이동할 게시판종류명
		err, txErr            error
		enc                   *utility.ErrNCode

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-17-006	게시물  이동  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyMvg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 현재 게시물의 각종 등록아이디와 이동할 게시판등록아이디 가져오기
	err = db.Select(`cb.cart_brd_reg_id 	CartRegId
						, cb.cart_brd_reg_id 			CartBrdRegId
						, cp.cart_post_reg_id 	CartPostRegId
						, cp.post_st_cd 			CartPostStCd
						, cb.cart_brd_reg_id 			MvgBrdRegId
						`).
		Table(`(select * from cart where cart_no = ?) cart`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_reg_id = cart.cart_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, pRequest.BltnNo).
		Joins(`left join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_reg_id = cart.cart_reg_id`, pRequest.MvgBrdNo).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		// TODO : 게시물 이동에 대한 별도의 권한설정 UI가 없으므로 수정권한으로 판단하도록 함. 추후 이동권한을 별도로 설정하는 경우 변경해야 함. chg = ? --> PostMvg = ?
		Joins(`inner join (select * from cart_brd_auth_info where chg = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Find(&regIds).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostMvg --> Find(&regIds)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> Find(&regIds)", regIds)

	if len(regIds.CartPostRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostMvg --> Find(&regIds)", bcnmafiacommon.E001201066, bcnmafiacommon.E001201066Caus, bcnmafiacommon.E001201066Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, regIds.CartPostRegId, regIds.CartPostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 이동 대상 게시판이 한줄응원, 공지사항이면 안됨. TODO 숏츠도 안될 것임
	err = db.Select(`com_cd_info.com_cd_nm`).
		Table(`(select brd_typ_cd from cart_brd where brd_no = ?) cb`, pRequest.BrdNo).
		Joins(`inner join (select * from com_cd_info where com_cd = ? or com_cd = ?) com_cd_info
					on com_cd_info.com_cd = cb.brd_typ_cd`, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdTypeSingleLine).
		Find(&brdNm).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostMvg --> Find(&brdNm)", bcnmafiacommon.E001201090, bcnmafiacommon.E001201090Caus, bcnmafiacommon.E001201090Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> Find(&brdNm)", brdNm)

	if len(brdNm) > 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostMvg --> Find(&brdNm)", bcnmafiacommon.E001201091, bcnmafiacommon.E001201091Caus, bcnmafiacommon.E001201091Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 시작
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시판 이동 업데이트
	// post.CartBrdRegId = regIds.MvgBrdRegId
	crdValid = tx.Model(&post).Where("cart_post_reg_id", regIds.CartPostRegId).UpdateColumns(dbmlmafiacart.CartPost{
		CartBrdRegId: regIds.MvgBrdRegId,
		Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:       sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
	})
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> UpdateColumns(post) regIds.MvgBrdRegId", regIds.MvgBrdRegId)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostMvg --> UpdateColumns(post)", bcnmafiacommon.E001201092, bcnmafiacommon.E001201092Caus, bcnmafiacommon.E001201092Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostMvg --> UpdateColumns(post)", bcnmafiacommon.E001201093, bcnmafiacommon.E001201093Caus, bcnmafiacommon.E001201093Msg, errors.New("게시물 이동시 게시물의 게시판 등록아이디 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	err = tx.Select(`cb.brd_no 	MvgBrdNo
						, cb.brd_typ_cd 	MvgBrdTypCd
						, cp.bltn_no 	BltnNo
						`).
		Table(`(select * from cart_post where cart_post_reg_id = ?) cp`, regIds.CartPostRegId).
		Joins(`inner join cart_brd
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`).
		Find(&post4PostMvgReplyV110).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostMvg --> Find(&replyNos)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.MvgBrdNo = post4PostMvgReplyV110.MvgBrdNo
	reply.MvgBrdTypCd = post4PostMvgReplyV110.MvgBrdTypCd
	reply.BltnNo = post4PostMvgReplyV110.BltnNo

	return reply, true, "", ""
}

// BrdInfoInqV110 : CART-17-007 게시판 정보 조회
// @Summary : 해당 맴버의 등급의 권한정보만을 반환. 권한정보는 배열이 아닌 해당 등급의 단건만 반환
// @Description : 비회원 조회 가능
func BrdInfoInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdInfoInqReq) (bmlmafiacart.BrdInfoInqReplyV110, bool, string, string) {
	var (
		reply                    bmlmafiacart.BrdInfoInqReplyV110
		brdInfo                  bmlmafiacart.BrdForBrdInfoInq
		brdAuth                  bmlmafiacart.BrdAuthForBrdInfoInqV110
		cartNEntyV110            bmlmafiacart.CartNEntyV110
		cartNBrdNEntyV110        bmlmafiacart.CartNBrdNEntyV110
		cardBrd                  dbmlmafiacart.CartBrd
		cartBaseBrdAuthSettpInfo dbmlmafiacart.CartBaseBrdAuthSettpInfo
		crdValid                 *gorm.DB
		enc                      *utility.ErrNCode
		err                      error
		rlseYn                   = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdInfoInq --> cartNEntyV110", cartNEntyV110)

	// 게시물이 조회되지 않은 경우 게시판 공개여부 확인 확인
	cardBrd.CartRegId = cartNEntyV110.CartRegId
	cardBrd.BrdNo = pRequest.BrdNo
	crdValid = db.Find(&cardBrd, &cardBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201013, bcnmafiacommon.E001201013Caus, bcnmafiacommon.E001201013Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) && strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Compare(cardBrd.RlseYn, bcnmafiacart.FlagN)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	crdValid = db.Select(`cb.brd_typ_cd 	BrdTypCd
						, ccityp.com_cd_nm 	BrdTypNm
						, cb.brd_nm 		BrdNm
						, cb.brd_st_cd 		BrdStCd
						, ccist.com_cd_nm 	BrdStNm
						, cb.rlse_yn 		RlseYn
						`).
		Table(`(select * from cart_brd where cart_brd_reg_id = ? and rlse_yn like ?) cb`,
			cardBrd.CartBrdRegId, utility.GetLikeSearchSrchw(rlseYn, "")).
		Joins(`left join com_cd_info ccityp
					on ccityp.com_cd = cb.brd_typ_cd`).
		Joins(`left join com_cd_info ccist
					on ccist.com_cd = cb.brd_st_cd`).
		Find(&brdInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdInfoInq --> Find(&brdInfo) cartNBrdNEntyV110.CartBrdRegId", cardBrd.CartBrdRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "BrdInfoInq --> Find(&brdInfo)", bcnmafiacommon.E001201001, bcnmafiacommon.E001201001Caus, bcnmafiacommon.E001201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdInfoInq --> Find(&brdInfo)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	reply.BrdTypCd = brdInfo.BrdTypCd
	reply.BrdTypNm = brdInfo.BrdTypNm
	reply.BrdNm = brdInfo.BrdNm
	reply.BrdStCd = brdInfo.BrdStCd
	reply.BrdStNm = brdInfo.BrdStNm
	reply.RlseYn = brdInfo.RlseYn

	// 카르텔 가입자이면 공개여부와 관계 없이 권한 조회
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
		cartNBrdNEntyV110, enc = /*CART-17-007 게시판 정보 조회*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdInfoInq --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdInfoInq --> cartNBrdNEntyV110", cartNBrdNEntyV110)

		err = db.Select(`cmg.cart_mmb_grd_no CartMmbGrdNo
							, cmg.cart_mmb_grd_nm	CartMmbGrdNm
							, cbai.reg				RegYn
							, cbai.inq		 		InqYn
							, cbai.chg		 		ChgYn
							, cbai.del	 			DelYn
							, cbai.mvg	 			MvgYn
							, cbai.admn_auth_yn	 	AdmnAuthYn
							`).
			Table(`(select * from cart_brd where brd_st_cd = ? and brd_no = ?) cb`,
				bcnmafiacart.CartBrdUsing, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing). // 카르텔 번호
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
    				on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
			Joins(`inner join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId).
			// 카르텔 회원의 그룹에 따른 게시판 권한
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			Joins(`inner join (select * from cart_brd_auth_info) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`).
			Find(&brdAuth).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Find(&brdAuth)", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Find(&brdAuth)", brdAuth)

		reply.BrdAuth = brdAuth
	} else {
		// 카르텔 미가입자이면 공개일 때 시민권한 반환하고, 비공개일 때는 접근 불가
		if strings.Compare(reply.RlseYn, bcnmafiacart.FlagY) == 0 {
			// 일반 회원등급의 기본권한정보를 조회
			err = db.Select(`CartMmbGrdNo
							, RegYn
							, InqYn
							, ChgYn
							, DelYn
							, MvgYn
							, AdmnAuthYn
							`).
				Model(&cartBaseBrdAuthSettpInfo).
				Where(`brd_typ_cd = ? and cart_mmb_dv_cd = ?`, brdInfo.BrdTypCd, bcnmafiacart.CartMmbDvCommon).Error
			// Table(`(select * from cart_base_brd_auth_settp_info where brd_typ_cd = ? and cart_mmb_dv_cd = ?) cbbasi`,
			//	brdInfo.BrdTypCd, bcnmafiacart.CartMmbDvCommon).Error
		} else {
			// 모두 권한 없음으로 설정
			reply.BrdAuth.CartMmbGrdNo = ""
			reply.BrdAuth.RegYn = bcnmafiacart.FlagN
			reply.BrdAuth.InqYn = bcnmafiacart.FlagN
			reply.BrdAuth.ChgYn = bcnmafiacart.FlagN
			reply.BrdAuth.DelYn = bcnmafiacart.FlagN
			reply.BrdAuth.MvgYn = bcnmafiacart.FlagN
			reply.BrdAuth.AdmnAuthYn = bcnmafiacart.FlagN

			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq -> RlseYn=N", bcnmafiacommon.E001201153, bcnmafiacommon.E001201153Caus, bcnmafiacommon.E001201153Msg, nil)
			// TODO 에러로 처리하고 싶은데 프론트의 확인이 필요함.
			// return reply, false, enc.Code(), enc.Msg()
		}
	}

	return reply, true, "", ""
}

// BrdPostListInqV110 : CART-17-008 게시판 게시물 목록 조회
// @Summary :
// @Description :
func BrdPostListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdPostListInqReq) (bmlmafiacart.BrdPostListInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.BrdPostListInqReplyV110
	)

	return reply, true, "", ""
}

// BrdPostListInqV120 : CART-17-008 게시판 게시물 목록 조회
// @Summary :
// @Description :
func BrdPostListInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdPostListInqReq) (bmlmafiacart.BrdPostListInqReplyV120, bool, string, string) {
	var (
		reply         bmlmafiacart.BrdPostListInqReplyV120
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		postNPlans    []bmlmafiacart.NtryMmbCartNrstPostV120
		postFiles     []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ      *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cp.regdt desc")).
		Select(`cb.brd_typ_cd
						, c.cart_reg_id
						, c.cart_no
						, c.cart_nm
						, cb.cart_brd_reg_id
						, cb.brd_nm
						, cp.cart_post_reg_id
						, cb.brd_no
						, cp.bltn_no
						, nci.file_logic_path
						, mi.mmb_reg_id
						, mi.mmb_no
						, mi.mmb_st_cd
						, mi.nick
						, cp.title
						, cp.ctt
						, cp.file_apnd_yn
					   , cp.sscrp_post_inq_yn
					   , cp.sscrp_coment_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and (brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ?) and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cartNEntyV110.CartRegId,
			// 한줄응원, 일반, 스토리, 구독, 숏플
			bcnmafiacart.CartBrdTypesSingleLine, bcnmafiacart.CartBrdTypesNormal, bcnmafiacart.CartBrdTypesStory, bcnmafiacart.CartBrdTypesSscrp, bcnmafiacart.CartBrdTypesShortPle, bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
						on mpv.cart_reg_id = a.cart_reg_id
						and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
		     			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

	// 미가입 맴버이면 구독 확인 안함
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil,
		)
	} else {
		// 카르텔 맴버이면 권한 및 구독 조회
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.title
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.title
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.title
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.title
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Title
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, cbai.admn_auth_yn																	AdminAuthYn
						, if(a.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독게시글 내용 공개
			bcnmafiacart.FlagY,
			// 요청자가 운영자, 개설자 인지 여부
			bcnmafiacart.FlagY,
			// 플랜구독자가 아니면 구독멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 차단된 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독게시글 내용 공개
			bcnmafiacart.FlagY,
			// 요청자가 운영자, 개설자 인지 여부
			bcnmafiacart.FlagY,
			// 플랜구독자가 아니면 구독멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 차단된 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = a.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = a.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartInfoInqV120, 0)
	}

	return reply, true, "", ""
}

// PostDclV110 : CART-17-009	게시물 신고 요청
// @Summary :
// @Description : 카르텔 맴버가 아니어도 신고 가능
func PostDclV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostDclReq) (bmlmafiacart.PostDclReplyV110, bool, string, string) {

	var (
		reply             bmlmafiacart.PostDclReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110

		mmbPostDcl dbmlmafiacart.MmbPostDcl
		cartPost   dbmlmafiacart.CartPost

		srvrTime time.Time
		enc      *utility.ErrNCode
		err      error

		crdValid *gorm.DB
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = getCartNBrdOrEntryForOpenPostComment(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentListInq --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentListInq --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시물 조회
	cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> Find(&cartPost)", cartPost)
	err = db.Limit(1).Find(&cartPost, &cartPost).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where del = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDcl --> Find(&cartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	mmbPostDcl.CartPostRegId = cartPost.CartPostRegId
	mmbPostDcl.MmbRegId = pMmbInfo.MmbRegId
	// 게시물신고사유코드 검사
	b, e := ExistComCd(db, bcnmafiacart.CdGrpIdPostDclRsn, pRequest.PostDclRsnCd)
	if !b {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> pRequest.PostDclRsnCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
		return reply, false, enc.Code(), enc.Msg()
	}
	mmbPostDcl.PostDclRsnCd = pRequest.PostDclRsnCd
	mmbPostDcl.Rptdt = srvrTime
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> upsert(&mmbPostDcl)", mmbPostDcl)
	// 댓글신고사유코드를 변경하여 신고할 경우를 대응하기 위한 upsert
	crdValid = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "cart_post_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"post_dcl_rsn_cd"}),
	}).Create(&mmbPostDcl)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDcl --> upsert(&mmbPostDcl)", bcnmafiacommon.E001201053, bcnmafiacommon.E001201053Caus, bcnmafiacommon.E001201053Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDcl --> upsert(&mmbPostDcl)", bcnmafiacommon.E001201054, bcnmafiacommon.E001201054Caus, bcnmafiacommon.E001201054Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// PostApndFileDel : CART-17-010 게시물 첨부파일 삭제 요청
// @Summary :
// @Description :
func PostApndFileDel(tx *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostApndFileDelReq, encNew *utility.ErrNCode) (
	reply bmlmafiacart.PostInfoInqReq, success bool, errCd string, errMsg string) {
	var (
		err    error
		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	PostFileDelForOpenPost(tx, &pMmbInfo, encNew, s3Info, *pRequest)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	err = utility.RecastStruct(pRequest, &reply)
	if err != nil {
		encNew.SetTag("RecastStruct(pRequest, &reply)").
			SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	return reply, true, "", ""
}

// CartNotiMttrListInqV110 : CART-19-001	공지사항  목록  조회
// @Summary :
// @Description :
func CartNotiMttrListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrListInqReq) (bmlmafiacart.CartNotiMttrListInqReplyV110, bool, string, string) {
	var (
		reply          bmlmafiacart.CartNotiMttrListInqReplyV110
		cartNEntyV110  bmlmafiacart.CartNEntyV110
		postsNFiles    []bmlmafiacart.PostNFileForCartNotiMttrListInqV110
		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		selectQ        string
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr         = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrListInq --> cartNEntyV110", cartNEntyV110)

	// 공지사항 목록 조회
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEntyV110.CartRegId,
			// 공지사항
			bcnmafiacart.CartBrdTypesNoticemttrs,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join (select * from mmb_info) mi
					on mi.mmb_reg_id = cp.mmb_reg_id`)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
			Select(`c.cart_reg_id
					   , cp.cart_post_reg_id
					   , cb.brd_no
					   , cb.brd_typ_cd
					   , cp.bltn_no
					   , mi.mmb_no
					   , cp.title
					   , cp.ctt
					   , cp.file_apnd_yn
					   , cp.coment_tot_cnt
					   , cp.regdt
					   , cp.vot_yn
					   , cbai.cart_mmb_grd_reg_id CartMmbGrdRegId
					   , cmg.cart_mmb_grd_no      CartMmbGrdNo
					   , cmg.cart_mmb_grd_nm      CartMmbGrdNm
					   , cbai.reg                 RegYn
					   , cbai.inq                 InqYn
					   , cbai.chg                 ChgYn
					   , cbai.del                 DelYn
					   , cbai.mvg                 MvgYn
					   , cbai.admn_auth_yn        AdmnAuthYn`)
	} else {
		// 회원이 아닌 경우 권한 정보가 없음
		subQ = subQ.
			Select(`c.cart_reg_id
					   , cp.cart_post_reg_id
					   , cb.brd_no
					   , cb.brd_typ_cd
					   , cp.bltn_no
					   , mi.mmb_no
					   , cp.title
					   , cp.ctt
					   , cp.file_apnd_yn
					   , cp.coment_tot_cnt
					   , cp.regdt
					   , cp.vot_yn`)
	}
	subQ = subQ.Where(`cp.title like ? escape ? or cp.ctt like ? escape ? or mi.nick like ? escape ?`,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = a.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		// 첨부파일
		Joins(`left join post_file
					on post_file.cart_post_reg_id = a.cart_post_reg_id`).
		Order(`a.regdt desc, post_file.reg_seq asc`)
	// 가입회원이면 권한 정보를 포함
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		selectQ = `a.cart_post_reg_id                                                   			CartPostRegId
				 , a.brd_no                                                                         BrdNo
				 , a.brd_typ_cd                                                                     BrdTypCd
				 , a.bltn_no                                                                        BltnNo
				 , a.mmb_no                                                                         PostMmbNo
				 , a.title                                                                          PostTitle
				 , a.ctt                                                                            PostCtt
				 , a.file_apnd_yn                                                                   FileApndYn
				 , a.coment_tot_cnt                                                                 ComentCnt
				 , a.regdt                                                                          Regdt
				 , a.vot_yn                                                                         VotYn
				 , if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))                  				MmbVotStCd
				 , if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))                         		MmbVotStNm
				 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)		VotStCd
				 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm
				 , post_file.apnd_file_dv_cd                                                        ApndFileDvCd
				 , post_file.file_logic_path                                                        FileUrl
				 , count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) FileTotal
				 , row_number() over (partition by a.cart_post_reg_id order by a.regdt)             FileSeq
				 , a.CartMmbGrdRegId
				 , a.CartMmbGrdNo
				 , a.CartMmbGrdNm
				 , a.RegYn
				 , a.InqYn
				 , a.ChgYn
				 , a.DelYn
				 , a.MvgYn
				 , a.AdmnAuthYn`
	} else {
		// 회원이 아닌 경우 권한 정보가 없음
		selectQ = `a.cart_post_reg_id                                                    			CartPostRegId
				 , a.brd_no                                                                         BrdNo
				 , a.brd_typ_cd                                                                     BrdTypCd
				 , a.bltn_no                                                                        BltnNo
				 , a.mmb_no                                                                         PostMmbNo
				 , a.title                                                                          PostTitle
				 , a.ctt                                                                            PostCtt
				 , a.file_apnd_yn                                                                   FileApndYn
				 , a.coment_tot_cnt                                                                 ComentCnt
				 , a.regdt                                                                          Regdt
				 , a.vot_yn                                                                         VotYn
				 , if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))                  				MmbVotStCd
				 , if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))                         		MmbVotStNm
				 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)		VotStCd
				 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm
				 , post_file.apnd_file_dv_cd                                                        ApndFileDvCd
				 , post_file.file_logic_path                                                        FileUrl
				 , count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) FileTotal
				 , row_number() over (partition by a.cart_post_reg_id order by a.regdt)             FileSeq`
	}
	crdValid = crdValid.Select(selectQ,
		// 회원투표상태코드 : 투표전
		bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
		bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm)

	err = crdValid.Scan(&postsNFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&postsNFiles)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrListInq --> Scan(&postsNFiles)", postsNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)
	for _, v := range postsNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			// 파일 순번이 1 일때만 게시물을 추가
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForCartNotiMttrListInqV110{
				BrdNo:     v.BrdNo,
				BrdTypCd:  v.BrdTypCd,
				BltnNo:    v.BltnNo,
				PostMmbNo: v.PostMmbNo,
				PostTitle: v.PostTitle,
				PostCtt:   v.PostCtt,
				ComentCnt: v.ComentCnt,
				Regdt:     v.Regdt,
				PostListVotInfo: bmlmafiacart.PostListVotInfo{
					VotYn:      v.VotYn,
					MmbVotStCd: v.MmbVotStCd,
					MmbVotStNm: v.MmbVotStNm,
					VotStCd:    v.VotStCd,
					VotStNm:    v.VotStNm,
				},
				BrdAuth: bmlmafiacart.BrdAuthForCartNotiMttrListInqV110{
					CartMmbGrdNo: v.CartMmbGrdNo,
					CartMmbGrdNm: v.CartMmbGrdNm,
					RegYn:        v.RegYn,
					InqYn:        v.InqYn,
					ChgYn:        v.ChgYn,
					DelYn:        v.DelYn,
					MvgYn:        v.MvgYn,
					AdmnAuthYn:   v.AdmnAuthYn,
				},
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}
		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForCartNotiMttrListInq{
					ApndFileDvCd: v.ApndFileDvCd,
					FileUrl:      v.FileUrl,
				})
				fileNum--
			}
			// 첨부파일이 모두 등록되면 게시물 번호를 증가
			if fileNum == 0 {
				postNum++
			}
		} else {
			// 첨부파일이 존재하지 않을 경우 첨부파일 목록을 비우고 게시물 번호 증가
			reply.PostList[postNum].PostFileList = make([]bmlmafiacart.PostFileForCartNotiMttrListInq, 0)
			postNum++
		}
	}
	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartNotiMttrListInqV110, 0)
	}

	return reply, true, "", ""
}

// CartNotiMttrListInqV120 : CART-19-001	공지사항  목록  조회
// @Summary :
// @Description :
func CartNotiMttrListInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrListInqReq) (bmlmafiacart.CartNotiMttrListInqReplyV120, bool, string, string) {
	var (
		reply          bmlmafiacart.CartNotiMttrListInqReplyV120
		cartNEntyV110  bmlmafiacart.CartNEntyV110
		postFiles      []bmlmafiacart.PostFileForPostInfoInqV120
		postsNFiles    []bmlmafiacart.PostNFileForCartNotiMttrListInqV120
		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		selectQ        string
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr         = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrListInq --> cartNEntyV110", cartNEntyV110)

	// 공지사항 목록 조회
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join (select * from mmb_info) mi
					on mi.mmb_reg_id = cp.mmb_reg_id`)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
			Select(`c.cart_reg_id
					   , cp.cart_post_reg_id
					   , cb.brd_no
					   , cb.brd_typ_cd
					   , cp.bltn_no
					   , mi.mmb_no
					   , cp.title
					   , cp.ctt
					   , cp.file_apnd_yn
					   , cp.coment_tot_cnt
					   , cp.regdt
					   , cp.vot_yn
					   , cbai.cart_mmb_grd_reg_id CartMmbGrdRegId
					   , cmg.cart_mmb_grd_no      CartMmbGrdNo
					   , cmg.cart_mmb_grd_nm      CartMmbGrdNm
					   , cbai.reg                 RegYn
					   , cbai.inq                 InqYn
					   , cbai.chg                 ChgYn
					   , cbai.del                 DelYn
					   , cbai.mvg                 MvgYn
					   , cbai.admn_auth_yn        AdmnAuthYn`)
	} else {
		// 회원이 아닌 경우 권한 정보가 없음
		subQ = subQ.
			Select(`c.cart_reg_id
					   , cp.cart_post_reg_id
					   , cb.brd_no
					   , cb.brd_typ_cd
					   , cp.bltn_no
					   , mi.mmb_no
					   , cp.title
					   , cp.ctt
					   , cp.file_apnd_yn
					   , cp.coment_tot_cnt
					   , cp.regdt
					   , cp.vot_yn`)
	}
	subQ = subQ.Where(`cp.title like ? escape ? or cp.ctt like ? escape ? or mi.nick like ? escape ?`,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = a.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`)
	// 가입회원이면 권한 정보를 포함
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		selectQ = `a.cart_post_reg_id                                                   			CartPostRegId
				 , a.brd_no                                                                         BrdNo
				 , a.brd_typ_cd                                                                     BrdTypCd
				 , a.bltn_no                                                                        BltnNo
				 , a.mmb_no                                                                         PostMmbNo
				 , a.title                                                                          PostTitle
				 , a.ctt                                                                            PostCtt
				 , a.file_apnd_yn                                                                   FileApndYn
				 , a.coment_tot_cnt                                                                 ComentCnt
				 , a.regdt                                                                          Regdt
				 , a.vot_yn                                                                         VotYn
				 , if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))                  				MmbVotStCd
				 , if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))                         		MmbVotStNm
				 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)		VotStCd
				 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm
				 , a.CartMmbGrdRegId
				 , a.CartMmbGrdNo
				 , a.CartMmbGrdNm
				 , a.RegYn
				 , a.InqYn
				 , a.ChgYn
				 , a.DelYn
				 , a.MvgYn
				 , a.AdmnAuthYn`
	} else {
		// 회원이 아닌 경우 권한 정보가 없음
		selectQ = `a.cart_post_reg_id                                                    			CartPostRegId
				 , a.brd_no                                                                         BrdNo
				 , a.brd_typ_cd                                                                     BrdTypCd
				 , a.bltn_no                                                                        BltnNo
				 , a.mmb_no                                                                         PostMmbNo
				 , a.title                                                                          PostTitle
				 , a.ctt                                                                            PostCtt
				 , a.file_apnd_yn                                                                   FileApndYn
				 , a.coment_tot_cnt                                                                 ComentCnt
				 , a.regdt                                                                          Regdt
				 , a.vot_yn                                                                         VotYn
				 , if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))                  				MmbVotStCd
				 , if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))                         		MmbVotStNm
				 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)		VotStCd
				 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm`
	}
	crdValid = crdValid.Select(selectQ,
		// 회원투표상태코드 : 투표전
		bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
		bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm)

	err = crdValid.Scan(&postsNFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&postsNFiles)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrListInq --> Scan(&postsNFiles)", postsNFiles)

	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postsNFiles {
		if IsTrueString(v.FileApndYn) {
			postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
				v.CartPostRegId, // 게시물등록아이디
				ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
				false,      // 차단회원여부
				v.BrdTypCd, // 게시판구분코드
				true,       // 게시물 내용 공개 여부 - 미구현
				false,      // 운영자 여부
				"",         // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
			)

			if len(postFiles) < 1 || postFiles == nil {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
		reply.PostList = append(reply.PostList, bmlmafiacart.PostForCartNotiMttrListInqV120{
			BrdNo:     v.BrdNo,
			BrdTypCd:  v.BrdTypCd,
			BltnNo:    v.BltnNo,
			PostMmbNo: v.PostMmbNo,
			PostTitle: v.PostTitle,
			PostCtt:   v.PostCtt,
			ComentCnt: v.ComentCnt,
			Regdt:     v.Regdt,
			PostListVotInfo: bmlmafiacart.PostListVotInfo{
				VotYn:      v.VotYn,
				MmbVotStCd: v.MmbVotStCd,
				MmbVotStNm: v.MmbVotStNm,
				VotStCd:    v.VotStCd,
				VotStNm:    v.VotStNm,
			},
			PostFileList: postFiles,
			BrdAuth: bmlmafiacart.BrdAuthForCartNotiMttrListInqV110{
				CartMmbGrdNo: v.CartMmbGrdNo,
				CartMmbGrdNm: v.CartMmbGrdNm,
				RegYn:        v.RegYn,
				InqYn:        v.InqYn,
				ChgYn:        v.ChgYn,
				DelYn:        v.DelYn,
				MvgYn:        v.MvgYn,
				AdmnAuthYn:   v.AdmnAuthYn,
			},
		})
	}

	return reply, true, "", ""
}

// CartNotiMttrInfoInqV110 : CART-19-002	공지사항  정보  조회
// @Summary :
// @Description :
func CartNotiMttrInfoInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrInfoInqReq) (bmlmafiacart.CartNotiMttrInfoInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.CartNotiMttrInfoInqReplyV110
	)

	return reply, true, "", ""
}

// CartNotiMttrInfoInqV120 : CART-19-002	공지사항  정보  조회
// @Summary :
// @Description :
func CartNotiMttrInfoInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrInfoInqReq) (
	bmlmafiacart.CartNotiMttrInfoInqReplyV120, bool, string, string) {
	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		reply bmlmafiacart.CartNotiMttrInfoInqReplyV120

		post      bmlmafiacart.PostInfoForPostInfoInqV120
		postFiles []bmlmafiacart.PostFileForPostInfoInqV120
		sympties  []bmlmafiacart.SymptyForPostInfoInq
		coments   []bmlmafiacart.ComentForPostInfoInq
		// postSscrpPlans []bmlmafiassc.PostSscrpPlanList4SscrpPostInfoInqReply
		votInfo bmlmafiacart.VotInfoForPostInfoInq
		vots    []bmlmafiacart.VotItemForPostInfoInq

		req bmlmafiacart.PostInfoInqReq

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	_ = utility.RecastStruct(pRequest, &req)

	post, postFiles, sympties, coments, _, votInfo, vots = PostInquiry(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNoticemttrs, req, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
	// encNew.Logging("InqPostInfo()", postFiles, sympties, coments, postSscrpPlans, vots)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(post, &reply)
	reply.PostFileList = postFiles
	reply.SymptyList = sympties
	reply.ComentList = coments
	reply.VotInfo = votInfo
	reply.VotList = vots

	return reply, true, "", ""
}

// CartNotiMttrRegV110 : CART-19-003	공지사항  등록  요청
// @Summary :
// @Description :
func CartNotiMttrRegV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrRegReq) (bmlmafiacart.CartNotiMttrRegReplyV110, bool, string, string) {

	var (
		reply bmlmafiacart.CartNotiMttrRegReplyV110
	)

	return reply, true, "", ""
}

// CartNotiMttrRegV120 : CART-19-003	공지사항  등록  요청
// @Summary :
// @Description :
func CartNotiMttrRegV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrRegReqV120) (
	bmlmafiacart.CartNotiMttrRegReplyV110, bool, string, string) {
	var (
		reply       bmlmafiacart.CartNotiMttrRegReplyV110
		commonReq   bmlmafiassc.PostRegistrationReq
		commonReply bmlmafiassc.PostRegistrationReply
		encNew      *utility.ErrNCode

		pushMsgData      bmlmafiacommon.PushMsgAL00100006
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string

		err   error
		tx    *gorm.DB
		txErr error

		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostRegistration(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNoticemttrs, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		err = DeletePostTempFile(s3Info, commonReq.PostFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	pushMsgData.CartNm = commonReply.DbmlCart.CartNm
	pushMsgData.NotiTitle = commonReply.DbmlCartPost.Title.String
	pushMsgData.Regdt = commonReply.DbmlCartPost.Regdt.Format(bcncommon.TimeFormatDay)
	pushMsgData.CartNo = commonReply.DbmlCart.CartNo
	pushMsgData.BrdNo = commonReply.BrdNo
	pushMsgData.BrdTypCd = commonReply.BrdTypCd
	pushMsgData.BltnNo = commonReply.BltnNo

	// 새 공지글 등록자의 카르텔 회원 조회
	err = db.Select(`receiver_mi.mmb_reg_id 	MmbRegId
							, sender_mi.mmb_reg_id 	SndgMmbRegId
     						, receiver_md.push_id   PushId
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 카르텔에 가입된 회원 찾기
		Joins(`inner join (select * from mmb_ntry_cart_info where noti_notc_yn = ?) receiver_mnci
					on receiver_mnci.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY).
		// 게시자를 제외한 정상회원만 조회
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ? and mmb_reg_id != ?) receiver_mi
					on receiver_mi.mmb_reg_id = receiver_mnci.mmb_reg_id`, bcnmafiamem.StepAllCompl, pMmbInfo.MmbRegId).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) sender_mnci
					on sender_mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) sender_mi
					on sender_mi.mmb_reg_id = sender_1mnci.mmb_reg_id`, pMmbInfo.MmbNo).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Scan(&pushMsgTrmsInfos)").
			SetErrCode(bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg).
			SetTxCommitYn(true).
			SetErr(err).Log()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg -> Scan(&pushMsgTrmsInfos)", pushMsgTrmsInfos)

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 대량 발송
	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdCartNotc, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> MsgMassTrms", errCd, errMsg)
	}

	reply.BltnNo = commonReply.BltnNo

	return reply, true, "", ""
}

// CartNotiMttrRegV130 : CART-19-003	공지사항  등록  요청
// @Summary :
// @Description :
func CartNotiMttrRegV130(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrRegReqV130) (
	bmlmafiacart.CartNotiMttrRegReplyV130, bool, string, string) {
	var (
		reply         bmlmafiacart.CartNotiMttrRegReplyV130
		commonReq     bmlmafiassc.PostRegistrationReqV130
		commonReqV100 bmlmafiassc.PostRegistrationReq
		commonReply   bmlmafiassc.PostRegistrationForStreamingReply
		encNew        *utility.ErrNCode

		pushMsgData      bmlmafiacommon.PushMsgAL00100006
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string

		err   error
		tx    *gorm.DB
		txErr error

		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostRegistrationForStreaming(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNoticemttrs, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		_ = utility.RecastStruct(commonReq, &commonReqV100)
		err = DeletePostTempFile(s3Info, commonReqV100.PostFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	pushMsgData.CartNm = commonReply.DbmlCart.CartNm
	pushMsgData.NotiTitle = commonReply.DbmlCartPost.Title.String
	pushMsgData.Regdt = commonReply.DbmlCartPost.Regdt.Format(bcncommon.TimeFormatDay)
	pushMsgData.CartNo = commonReply.DbmlCart.CartNo
	pushMsgData.BrdNo = commonReply.BrdNo
	pushMsgData.BrdTypCd = commonReply.BrdTypCd
	pushMsgData.BltnNo = commonReply.BltnNo

	// 새 공지글 등록자의 카르텔 회원 조회
	err = db.Select(`receiver_mi.mmb_reg_id 	MmbRegId
							, sender_mi.mmb_reg_id 	SndgMmbRegId
     						, receiver_md.push_id   PushId
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 카르텔에 가입된 회원 찾기
		Joins(`inner join (select * from mmb_ntry_cart_info where noti_notc_yn = ?) receiver_mnci
					on receiver_mnci.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY).
		// 게시자를 제외한 정상회원만 조회
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ? and mmb_reg_id != ?) receiver_mi
					on receiver_mi.mmb_reg_id = receiver_mnci.mmb_reg_id`, bcnmafiamem.StepAllCompl, pMmbInfo.MmbRegId).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) sender_mnci
					on sender_mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) sender_mi
					on sender_mi.mmb_reg_id = sender_1mnci.mmb_reg_id`, pMmbInfo.MmbNo).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Scan(&pushMsgTrmsInfos)").
			SetErrCode(bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg).
			SetTxCommitYn(true).
			SetErr(err).Log()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg -> Scan(&pushMsgTrmsInfos)", pushMsgTrmsInfos)

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 대량 발송
	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdCartNotc, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> MsgMassTrms", errCd, errMsg)
	}

	reply.BltnNo = commonReply.BltnNo
	reply.StrmVideoFileList = commonReply.StrmVideoFileList

	return reply, true, "", ""
}

// CartNotiMttrChgV110 : CART-19-004	공지사항  수정  요청
// @Summary :
// @Description :
func CartNotiMttrChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrChgReq) (bmlmafiacart.CartNotiMttrChgReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.CartNotiMttrChgReplyV110
	)
	return reply, true, "", ""
}

// CartNotiMttrChgV120 : CART-19-004	공지사항  수정  요청
// @Summary :
// @Description :
func CartNotiMttrChgV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrChgReqV120) (bmlmafiacart.CartNotiMttrChgReplyV110, bool, string, string) {
	var (
		reply       bmlmafiacart.CartNotiMttrChgReplyV110
		commonReq   bmlmafiassc.PostEditReq
		commonReply bmlmafiassc.PostEditReply
		encNew      *utility.ErrNCode

		err    error
		tx     *gorm.DB
		txErr  error
		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEdit(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNoticemttrs, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		var postFileList []bmlmafiacart.PostFileForPostRegV120
		_ = utility.RecastStruct(commonReq.PostFileList, &postFileList)
		err = DeletePostTempFile(s3Info, postFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo

	return reply, true, "", ""
}

// CartNotiMttrChgV130 : CART-19-004	공지사항  수정  요청
// @Summary :
// @Description :
func CartNotiMttrChgV130(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrChgReqV130) (bmlmafiacart.CartNotiMttrChgReplyV130, bool, string, string) {
	var (
		reply       bmlmafiacart.CartNotiMttrChgReplyV130
		commonReq   bmlmafiassc.PostEditReqV130
		commonReply bmlmafiassc.PostEditForStreamingReply
		encNew      *utility.ErrNCode

		err    error
		tx     *gorm.DB
		txErr  error
		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEditForStreaming(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNoticemttrs, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		var postFileList []bmlmafiacart.PostFileForPostRegV120
		_ = utility.RecastStruct(commonReq.PostFileList, &postFileList)
		err = DeletePostTempFile(s3Info, postFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo
	reply.StrmVideoFileList = commonReply.StrmVideoFileList

	return reply, true, "", ""
}

// CartNotiMttrDelV110 : CART-19-005	공지사항  삭제  요청
// @Summary :
// @Description :
func CartNotiMttrDelV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrDelReq) (bmlmafiacart.CartNotiMttrDelReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.CartNotiMttrDelReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartPost          dbmlmafiacart.CartPost
		srvrTime          time.Time
		err               error
		enc               *utility.ErrNCode

		crdValid *gorm.DB
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-19-005	공지사항  삭제  요청*/ getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyNotiMttr)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrDel --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrDel --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시판 종류 확인
	if strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrDel --> Compare()", bcnmafiacommon.E001201113, bcnmafiacommon.E001201113Caus, bcnmafiacommon.E001201113Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	crdValid = db.Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, cartNBrdNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where del = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Find(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrDel Find(&cartPost)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrDel --> Find(&cartPost)", cartPost)

	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrDel --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시판 권한 확인
	_, enc = getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyBrdCre)
	if enc != nil {
		// 자신의 글인지 확인
		if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrDel --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시물 스키마에 삭제코드 적용
	cartPost.PostStCd = bcnmafiacart.CartPostDeleted
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrDel --> Updates(&cartPost)", cartPost)
	crdValid = db.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrDel --> Updates(&cartPost)", bcnmafiacommon.E001201100, bcnmafiacommon.E001201100Caus, bcnmafiacommon.E001201100Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrDel --> Updates(&cartPost)", bcnmafiacommon.E001201101, bcnmafiacommon.E001201101Caus, bcnmafiacommon.E001201101Msg, errors.New("공지사항 삭제시 상태코드 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// NotiMttrApndFileDel : CART-19-006 공지사항 첨부파일 삭제 요청
// @Summary :
// @Description :
func NotiMttrApndFileDel(tx *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.NotiMttrApndFileDelReq, encNew *utility.ErrNCode) (
	reply bmlmafiacart.CartNotiMttrInfoInqReq, success bool, errCd string, errMsg string) {
	var (
		err    error
		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	PostFileDel(tx, &pMmbInfo, encNew, s3Info, *pRequest)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	err = utility.RecastStruct(pRequest, &reply)
	if err != nil {
		encNew.SetTag("RecastStruct(pRequest, &reply)").
			SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	return reply, true, "", ""
}

// OnlneCherListInqV110 : CART-20-001	한줄응원  목록  조회
// @Summary :
// @Description :
func OnlneCherListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherListInqReq) (bmlmafiacart.OnlneCherListInqReplyV110, bool, string, string) {
	var (
		reply         bmlmafiacart.OnlneCherListInqReplyV110
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		posts         []bmlmafiacart.PostForOnlneCherListInq
		err           error
		enc           *utility.ErrNCode
		crdValid      *gorm.DB
		rlseYn        = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr        = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherListInq --> cartNEntyV110", cartNEntyV110)

	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `Regdt desc`)).
		Select(`cb.brd_no 													BrdNo
					, cb.brd_typ_cd 												BrdTypCd
					, cp.bltn_no 												BltnNo
					, mi.mmb_no 													PostMmbNo
					, mi.mmb_st_cd 												PostMmbStCd
					, mi.nick 													PostMmbNick
					, if(isnull(nullif(mb.blk_mmb_reg_id, '')), 'N', 'Y') 			BlkMmbYn
					, if(isnull(nullif(mb.blk_mmb_reg_id, '')), cp.ctt, '')	PostCtt
					, cp.coment_tot_cnt 											ComentCnt
					, nci.file_logic_path 												PostMmbProfNftCrdImgUrl
					, mps.sympty_icon_cd 												SymptyIconCd
					, mps_post.cnt														SymptyCnt
					, cp.regdt													Regdt
					`).
		// 게시물 상태 : 게시중
		Table(`(select * from cart_post where post_st_cd = ?) cp`, bcnmafiacart.CartPosting).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cp.cart_post_reg_id`).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
              		on cb.cart_brd_reg_id = cp.cart_brd_reg_id`,
			bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
              		on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cp.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자
		Joins(`inner join (select * from mmb_info) mi 
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
					on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}
	crdValid = crdValid.Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	err = crdValid.Scan(&posts).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Scan(&posts)", bcnmafiacommon.E001201102, bcnmafiacommon.E001201102Caus, bcnmafiacommon.E001201102Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherListInq --> Scan(&posts)", posts)

	reply.PostList = posts

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForOnlneCherListInq, 0)
	}

	return reply, true, "", ""
}

// OnlneCherInfoInqV110 : CART-20-002	한줄응원  정보  조회
// @Summary :
// @Description :
func OnlneCherInfoInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherInfoInqReq) (bmlmafiacart.OnlneCherInfoInqReplyV110, bool, string, string) {
	var (
		reply         bmlmafiacart.OnlneCherInfoInqReplyV110
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		onlneCherInfo bmlmafiacart.OnlneCherInfoForOnlneCherInfoInq
		comments      []bmlmafiacart.ComentForOnlneCherInfoInq
		symptyList    []bmlmafiacart.SymptyForOnlneCherInfoInq
		cardBrd       dbmlmafiacart.CartBrd
		postComent    dbmlmafiacart.PostComent

		err error
		enc *utility.ErrNCode

		crdValid   *gorm.DB
		subQFrom   *gorm.DB
		subQParent *gorm.DB
		subQChild  *gorm.DB
		rlseYn     = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherInfoInq --> cartNEntyV110", cartNEntyV110)

	// 게시물이 조회되지 않은 경우 게시판 공개여부 확인 확인
	cardBrd.CartRegId = cartNEntyV110.CartRegId
	cardBrd.BrdNo = pRequest.BrdNo
	crdValid = db.Find(&cardBrd, &cardBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) && strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Compare(cardBrd.RlseYn, bcnmafiacart.FlagN)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 게시판 종류 확인
	if strings.Compare(cardBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Compare()", bcnmafiacommon.E001201109, bcnmafiacommon.E001201109Caus, bcnmafiacommon.E001201109Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = db.Select(`cp.cart_post_reg_id 										CartPostRegId
								, cp.post_st_cd 												CartPostStCd
								, cb.brd_no 													BrdNo
								, cb.brd_typ_cd 												BrdTypCd
								, cp.bltn_no 												BltnNo
								, if(isnull(nullif(mb.blk_mmb_reg_id, '')), cp.ctt, '')	PostCtt
								, mi.mmb_no 													PostMmbNo
								, mi.mmb_st_cd 												PostMmbStCd
								, mmb_prof_img.file_logic_path 										PostMmbProfNftCrdImgUrl
								, mi.nick 													PostMmbNick
								, cp.regdt													PostRegdt
								, cp.coment_tot_cnt 											ComentTotCnt
								, if(isnull(nullif(mb.blk_mmb_reg_id, '')), 'N', 'Y') 			BlkMmbYn
								`).
		// 게시물 상태 : 게시중
		Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cp`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join mmb_info mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}
	err = crdValid.Scan(&onlneCherInfo).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Scan(&onlneCherInfo)", bcnmafiacommon.E001201102, bcnmafiacommon.E001201102Caus, bcnmafiacommon.E001201102Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherInfoInq --> onlneCherInfo", onlneCherInfo)
	// 차단회원의 게시물은 조회 불가
	if strings.Compare(onlneCherInfo.BlkMmbYn, bcnmafiacart.FlagY) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Compare", bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, onlneCherInfo.CartPostRegId, onlneCherInfo.CartPostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherInfoInq --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	reply.BrdNo = onlneCherInfo.BrdNo
	reply.BrdTypCd = onlneCherInfo.BrdTypCd
	reply.BltnNo = onlneCherInfo.BltnNo
	reply.PostCtt = onlneCherInfo.PostCtt
	reply.PostMmbNo = onlneCherInfo.PostMmbNo
	reply.PostMmbStCd = onlneCherInfo.PostMmbStCd
	reply.PostMmbProfNftCrdImgUrl = onlneCherInfo.PostMmbProfNftCrdImgUrl
	reply.PostMmbNick = onlneCherInfo.PostMmbNick
	reply.PostRegdt = onlneCherInfo.PostRegdt
	reply.ComentTotCnt = onlneCherInfo.ComentTotCnt

	// 공감목록 조회
	err = db.Select(`mi.mmb_no 					SymptyMmbNo
						, mmb_prof_img.file_logic_path 		SymptyMmbProfNftCrdImgUrl
						, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
						`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, onlneCherInfo.CartPostRegId). // 게시물등록아이디
		Joins(`inner join mmb_info mi
					on mi.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostSympaty])).
		Scan(&symptyList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Scan(&symptyList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherInfoInq --> Scan(&symptyList)", symptyList)

	reply.SymptyList = symptyList

	if len(reply.SymptyList) < 1 || reply.SymptyList == nil {
		reply.SymptyList = make([]bmlmafiacart.SymptyForOnlneCherInfoInq, 0)
	}

	if onlneCherInfo.ComentTotCnt > 0 {
		// 댓글목록 조회
		subQFrom = db.Select(`post_coment.coment_no      ComentNo
                     , post_coment.coment_reg_id
                     , post_coment.prts_coment_reg_id
                     , pc.coment_no              				UprComentNo
                     , mi.mmb_no            				ComentMmbNo
                     , mi.mmb_st_cd            			ComentMmbStCd
                     , mi.nick              				ComentMmbNick
                     , post_coment.coment_lvl     				ComentLvl
                     , mmb_prof_img.file_logic_path 				ComentMmbProfNftCrdImgUrl
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
					 , post_coment.del_yn 		  				ComentDelYn
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
                     , post_coment.regdt          				Regdt`).
			Model(&postComent).
			Joins(`left join post_coment pc
						on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
			Joins(`inner join (select * from cart_post where bltn_no = ?) cp
 						on cp.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cb
    					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ?) cart
						on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
			Joins(`inner join mmb_info
						on mi.mmb_reg_id = post_coment.mmb_reg_id`).
			Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         				on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mi.mmb_reg_id`,
				string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent]))

		subQParent = db.Select(`a.ComentNo
               , a.coment_reg_id
               , a.prts_coment_reg_id
               , a.UprComentNo
               , a.ComentMmbNo
               , a.ComentMmbStCd
               , a.ComentMmbNick
               , a.ComentLvl
               , a.ComentMmbProfNftCrdImgUrl
               , a.Coment
               , a.ComentImgUrl
			   , a.ComentDelYn
               , a.BlkMmbYn
               , a.Regdt
               , ROW_NUMBER() OVER (PARTITION BY a.ComentLvl ORDER BY a.Regdt asc) AS ordstr`).
			Table(`(?) a`, subQFrom).
			Where(`a.ComentLvl = ?`, bcnmafiacart.TopCommentLevel)

		subQChild = db.Select(`p.ComentNo
               , p.coment_reg_id
               , p.prts_coment_reg_id
               , p.UprComentNo
               , p.ComentMmbNo
               , p.ComentMmbStCd
               , p.ComentMmbNick
               , p.ComentLvl
               , p.ComentMmbProfNftCrdImgUrl
               , p.Coment
               , p.ComentImgUrl
			   , p.ComentDelYn
               , p.BlkMmbYn
               , p.Regdt
               , c.ordstr`).
			Table(`cte c`).
			Joins(`inner join (?) p on c.coment_reg_id = p.prts_coment_reg_id`, subQFrom)

		err = db.Scopes(utility.MblePaginate(1, 10, `ordstr, ComentLvl, Regdt`)).
			Raw(`with recursive cte (ComentNo
					, coment_reg_id
					, prts_coment_reg_id
					, UprComentNo
					, ComentMmbNo
					, ComentMmbStCd
					, ComentMmbNick
					, ComentLvl
					, ComentMmbProfNftCrdImgUrl
					, Coment
					, ComentImgUrl
					, ComentDelYn
					, BlkMmbYn
					, Regdt
					, ordstr
				) as (
					(?) union all (?)
				) select * from cte order by ordstr, ComentLvl, Regdt`, subQParent, subQChild).
			Scan(&comments).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Scan(&comments)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherInfoInq --> Scan(&comments)", comments)
		reply.ComentList = comments
	}

	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForOnlneCherInfoInq, 0)
	}

	return reply, true, "", ""
}

// OnlneCherRegV110 : CART-20-003	한줄응원  등록  요청
// @Summary :
// @Description :
func OnlneCherRegV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherRegReq) (bmlmafiacart.OnlneCherRegReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.OnlneCherRegReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartPost          dbmlmafiacart.CartPost
		ntryCart          dbmlmafiacart.MmbNtryCartInfo

		srvrTime   time.Time
		err, txErr error
		enc        *utility.ErrNCode

		crdValid *gorm.DB
		tx       *gorm.DB

		pushMsgData      bmlmafiacommon.PushMsgAL00100002
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-20-003	한줄응원  등록  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherReg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherReg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 한줄응원 게시판여부 확인
	if cartNBrdNEntyV110.BrdTypCd != bcnmafiacart.CartBrdTypeSingleLine {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherReg", bcnmafiacommon.E001201109, bcnmafiacommon.E001201109Caus, bcnmafiacommon.E001201109Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 시작
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// -- 한줄응원 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = sql.NullString{}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = bcnmafiacart.FlagN
	cartPost.VotYn = bcnmafiacart.FlagN
	cartPost.FileTotCnt = sql.NullInt64{Int64: 0, Valid: true}
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 수단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherReg --> Create(&cartPost)", cartPost)

	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherReg --> Create(&cartPost)", bcnmafiacommon.E001201103, bcnmafiacommon.E001201103Caus, bcnmafiacommon.E001201103Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherReg --> Create(&cartPost)", bcnmafiacommon.E001201104, bcnmafiacommon.E001201104Caus, bcnmafiacommon.E001201104Msg, errors.New("한줄응원 등록 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	var scoreInt int64 // 카르텔 점수
	scoreInt, enc = GetScorAndAddHistoryV110(tx, bcnmafiacart.PostRegScor, pMmbInfo, cartNBrdNEntyV110.CartRegId, srvrTime)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherReg --> GetScorAndAddHistoryV110", enc.TxSucess(), enc.Name(), enc.Error())
		// return reply, false, enc.Code(), enc.Msg()
	}

	ntryCart.CartRegId = cartNBrdNEntyV110.CartRegId
	ntryCart.MmbRegId = cartNBrdNEntyV110.MmbRegId
	// 점수
	ntryCart.CartAcqsScor = cartNBrdNEntyV110.CartAcqsScor + scoreInt
	ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
	ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherReg --> Updates(&ntryCart)", ntryCart)
	crdValid = tx.Updates(&ntryCart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherReg --> Updates(&ntryCart)", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherReg --> Updates(&ntryCart)", bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg, errors.New("서버 오류 - 회원의 카르텔 방문에 따른 방문수 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.FrndNick = pMmbInfo.Nick
	pushMsgData.CartNm = cartNBrdNEntyV110.CartNm
	pushMsgData.BrdNm = cartNBrdNEntyV110.BrdNm
	pushMsgData.BltnatclTitle = getPushTitle(cartPost.Title.String, cartPost.Ctt)
	pushMsgData.CartNo = cartNBrdNEntyV110.CartNo
	pushMsgData.BrdNo = cartNBrdNEntyV110.BrdNo
	pushMsgData.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
	pushMsgData.BltnNo = cartPost.BltnNo

	// 새글 등록자의 친구목록 조회
	err = db.Select(`receiver_mi.mmb_reg_id MmbRegId
							, sender_mi.mmb_reg_id SndgMmbRegId
     						, receiver_md.push_id   PushId
							`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) sender_mi`, pMmbInfo.MmbRegId).
		// 나를 친구로 등록하고 알림 받기를 설정한 회원조회
		Joins(`inner join (select * from mmb_frnd where mmb_frnd_reg_id = ? and notc_yn = ?) receiver_mf
					on sender_mi.mmb_reg_id = receiver_mf.mmb_frnd_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.FlagY).
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ?) receiver_mi
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.StepAllCompl).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherReg -> Scan(&pushMsgTrmsInfos)", bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg, err)
		enc = enc.SetTxCommitYn(true)
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherReg -> Scan(&pushMsgTrmsInfos)", pushMsgTrmsInfos)

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherReg --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 대량 발송
	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdFrnd, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherReg --> MsgMassTrms", errCd, errMsg)
	}

	reply.BrdNo = cartNBrdNEntyV110.BrdNo
	reply.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
	reply.BltnNo = cartPost.BltnNo

	return reply, true, "", ""
}

// OnlneCherChgV110 : CART-20-004	한줄응원  수정  요청
// @Summary :
// @Description :
func OnlneCherChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherChgReq) (bmlmafiacart.OnlneCherChgReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.OnlneCherChgReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartPost          dbmlmafiacart.CartPost
		srvrTime          time.Time
		err               error
		enc               *utility.ErrNCode

		crdValid *gorm.DB
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-20-004	한줄응원  수정  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherChg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherChg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시판 종류 확인
	if strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherChg", bcnmafiacommon.E001201109, bcnmafiacommon.E001201109Caus, bcnmafiacommon.E001201109Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	err = db.Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, cartNBrdNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where chg = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Find(&cartPost).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherChg --> Find(&cartPost)", bcnmafiacommon.E001201102, bcnmafiacommon.E001201102Caus, bcnmafiacommon.E001201102Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherChg --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherChg --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 자신의 글인지 확인
	if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherChg --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// -- 한줄응원 등록
	// cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	// cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	// cartPost.PrtsCartPostRegId = ""
	// cartPost.PostLvl = 0
	// cartPost.MmbRegId = pMmbInfo.MmbRegId
	// cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	// cartPost.Title = ""
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	// 한줄응원에는 다음 주석들의 내용이 포함되지 않음
	// cartPost.FileApndYn = pRequest.FileApndYn
	// cartPost.VotYn = pRequest.VotYn
	// cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	// cartPost.ComentTotCnt = 0
	// cartPost.Regdt = srvrTime
	// cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	// cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 수단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherChg --> Updates(&cartPost)", cartPost)

	crdValid = db.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherChg --> Updates(&cartPost)", bcnmafiacommon.E001201105, bcnmafiacommon.E001201105Caus, bcnmafiacommon.E001201105Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherChg --> Updates(&cartPost)", bcnmafiacommon.E001201106, bcnmafiacommon.E001201106Caus, bcnmafiacommon.E001201106Msg, errors.New("한줄응원 수정 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	reply.BrdNo = cartNBrdNEntyV110.BrdNo
	reply.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
	reply.BltnNo = cartPost.BltnNo

	return reply, true, "", ""
}

// OnlneCherDelV110 : CART-20-005	한줄응원  삭제  요청
// @Summary :
// @Description :
func OnlneCherDelV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherDelReq) (bmlmafiacart.OnlneCherDelReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.OnlneCherDelReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartPost          dbmlmafiacart.CartPost
		srvrTime          time.Time
		err               error
		enc               *utility.ErrNCode

		crdValid *gorm.DB
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-20-005	한줄응원  삭제  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherDel --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherDel --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시판 종류 확인
	if strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherDel", bcnmafiacommon.E001201109, bcnmafiacommon.E001201109Caus, bcnmafiacommon.E001201109Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	err = db.Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, cartNBrdNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where del = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Find(&cartPost).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherDel --> Find(&cartPost)", bcnmafiacommon.E001201102, bcnmafiacommon.E001201102Caus, bcnmafiacommon.E001201102Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherDel --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherDel --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시판 권한 확인
	_, enc = getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyBrdCre)
	if enc != nil {
		// 자신의 글인지 확인
		if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
			enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherDel --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 한줄응원 게시물 스키마에 삭제코드 적용
	cartPost.PostStCd = bcnmafiacart.CartPostDeleted
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherDel --> Updates(&cartPost)", cartPost)
	crdValid = db.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherDel --> Updates(&cartPost)", bcnmafiacommon.E001201107, bcnmafiacommon.E001201107Caus, bcnmafiacommon.E001201107Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherDel --> Updates(&cartPost)", bcnmafiacommon.E001201108, bcnmafiacommon.E001201108Caus, bcnmafiacommon.E001201108Msg, errors.New("한줄응원 상태 삭제 코드 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}
