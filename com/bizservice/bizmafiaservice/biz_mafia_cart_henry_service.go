package bizmafiaservice

import (
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	"bcapi/lib/utility/file"
	"database/sql"
	"errors"
	"github.com/aws/aws-sdk-go-v2/service/s3"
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
	// system config
	sysCnfgrn bmlcommon.SysUseConfig

	// 회원등급코드와 카르텔등급코드의 매핑
	mmbGrdCdToCartGrdCd = map[string]string{
		bcnmafiamem.MmbGrdCapo:     bcnmafiacart.CartMmbLvCapo,     // capo
		bcnmafiamem.MmbGrdGangster: bcnmafiacart.CartMmbLvGangster, // gangster
		bcnmafiamem.MmbGrdCommon:   bcnmafiacart.CartMmbLvCommon,   // common citizen
	}
)

func init() {
	// 설정 파일에서 각 공급자별 정보를 가져옴
	sysCnfgrn = utility.GetConfig()
}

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

// getJoinedYNCart
// @Summary : 공개 게시판 조회가 가능한지 여부를 카르텔 가입상태 코드로 검사하여 반환.
// @Description : 카르텔 가입상태가 활동중이 아닌 모든 상태는 비회원으로 치부함.
func getJoinedYNCart(pCartNtryStCd string) bool {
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

	// 게시판 상태에 따른 오류 확인
	enc = getErrorMsgForCartBrdSt(pMmbInfo, cartNBrdNEnty.CartBrdRegId, cartNBrdNEnty.BrdStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartBrdSt()", enc.Error())
		return cartNBrdNEnty, enc
	}

	return cartNBrdNEnty, enc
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
	case bcnmafiacart.CartPostTempSave:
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
		reply  bmlmafiacart.CartMainUnfySrchReply
		users  []bmlmafiacart.UsrSrchRsltForCartMainUnfySrch
		carts  []bmlmafiacart.CartSrchRsltForCartMainUnfySrch
		err    error
		enc    *utility.ErrNCode
		escStr = bcnmafiacart.EscStr
	)
	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 핀번호설정완료된 회원만 조회
	err = db.Select(`mmb_info.mmb_no				MmbNo
						, mmb_info.nick					Nick
						, nft_crd_img.img_logic_path	ProfNftCrdImgUrl
						`).
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ? escape ?) mmb_info`,
			bcnmafiamem.Pinnumbersettupcompl, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
                	on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1).
		Order(`mmb_info.nick asc`).
		Find(&users).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch --> Find(&users) pRequest.Srchw", pRequest.Srchw)
		//enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Find(&users)", bcnmafiacommon.E001201026, bcnmafiacommon.E001201026Caus, bcnmafiacommon.E001201026Msg, err)
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Find(&users)", bcnmafiacommon.E001201026, bcnmafiacommon.E001201026Caus, bcnmafiacommon.E001201026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch -->  --> Find(&users) mmbInfo", users)

	reply.UsrSrchRslt = users

	if len(reply.UsrSrchRslt) < 1 || reply.UsrSrchRslt == nil {
		reply.UsrSrchRslt = []bmlmafiacart.UsrSrchRsltForCartMainUnfySrch{}
	}

	// 운영중인 카르텔만 조회
	err = db.Select(`cart.cart_reg_id
						, cart.cart_no                            CartNo
						, cart.cart_nm                            CartNm
						, cart_img.img_logic_path                 CartImgUrl
						, count(cart_post.cart_post_reg_id)       AllAtclCnt
						, count(cart_post_new.cart_post_reg_id)   NpotCnt
						, if(mmb_ntry_cart.cart_ntry_st_cd = ? || mmb_ntry_cart.cart_ntry_st_cd = ?, "", mmb_ntry_cart.cart_ntry_st_cd) 	CartNtryStCd
						`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		Table(`(select * from cart where cart_st_cd = ? and cart_nm like ? escape ?) cart`,
			bcnmafiacart.CartUsing, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		// 요청자의 각 카르텔의 가입상태코드
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mmb_ntry_cart
					on mmb_ntry_cart.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		// 카르텔 이미지
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.ImgSize1).
		// 사용중인 게시판
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 카르텔 게시물 수를 위한 게시중인 게시물
		Joins(`left join (select * from cart_post where post_st_cd = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		//카르텔 신규 게시물 수를 위한 오늘 게시된 게시물
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cart_post_new
					on cart_post_new.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Group(`cart.cart_reg_id, cart.cart_no, cart.cart_nm, cart_img.img_logic_path, mmb_ntry_cart.cart_ntry_st_cd`).
		Order(`NpotCnt desc, AllAtclCnt desc, cart.cur_mmb_cnt desc, cart.regdt desc`).
		Scan(&carts).Error
	if err != nil {
		//enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Scan(&carts)", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Scan(&carts)", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch --> Scan(&carts)", carts)

	reply.CartSrchRslt = carts

	if len(reply.CartSrchRslt) < 1 || reply.CartSrchRslt == nil {
		reply.CartSrchRslt = make([]bmlmafiacart.CartSrchRsltForCartMainUnfySrch, 0)
	}

	return reply, true, "", ""
}

// AllMmbListSrch
// @Summary : CART-01-002	전체  회원  목록  검색
// @Description : 권한확인 필요 없음
// TODO: 차단 회원도 검색되어야 하는가?
func AllMmbListSrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllMmbListSrchReq) (bmlmafiacart.AllMmbListSrchReply, bool, string, string) {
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

	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mmb_info.nick asc`)).
		Select(`mmb_info.mmb_no				MmbNo
					, mmb_info.nick					Nick
					, nft_crd_img.img_logic_path	ProfNftCrdImgUrl
					`).
		// 핀번호설정까지 완료된 정상가입회원 조건
		// TODO: 정지, 휴면인 회원도 조회되어야 하는지?
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ? escape ?) mmb_info`,
			bcnmafiamem.Pinnumbersettupcompl, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
                	on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1).
		// 차단한 회원
		//Joins(`left join mmb_blk mb on mb.mmb_reg_id = mmb_info.mmb_reg_id`).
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

// AllCartListInq
// @Summary : CART-01-003	전체  카르텔  목록  조회
// @Description : 권한확인 필요 없음
func AllCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllCartListInqReq) (bmlmafiacart.AllCartListInqReply, bool, string, string) {
	var (
		reply  bmlmafiacart.AllCartListInqReply
		carts  []bmlmafiacart.CartForAllCartListInq
		err    error
		enc    *utility.ErrNCode
		escStr = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔만 조회.
	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `NpotCnt desc, AllAtclCnt desc, cart.cur_mmb_cnt desc, cart.regdt desc`)).
		Select(`cart.cart_reg_id
				, cart.cart_no							CartNo
				, cart.cart_nm							CartNm
				, cart_img.img_logic_path				CartImgUrl
				, count(cart_post.cart_post_reg_id)		AllAtclCnt
				, count(cart_post_new.cart_post_reg_id)	NpotCnt
				, if(mmb_ntry_cart.cart_ntry_st_cd = ? || mmb_ntry_cart.cart_ntry_st_cd = ?, "", mmb_ntry_cart.cart_ntry_st_cd) 	CartNtryStCd
				`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		// 카르텔상태 : 운영중
		Table(`(select * from cart where cart_st_cd = ? and cart_nm like ? escape ?) cart`,
			bcnmafiacart.CartUsing, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		// 요청자의 카르텔 가입상태
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mmb_ntry_cart
					on mmb_ntry_cart.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.ImgSize1).
		// 게시판 : 사용중
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 게시물 : 게시중
		Joins(`left join (select * from cart_post where post_st_cd = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시중인 새글수
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cart_post_new
					on cart_post_new.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Group(`cart.cart_reg_id, cart.cart_no, cart.cart_nm, cart_img.img_logic_path, mmb_ntry_cart.cart_ntry_st_cd`).
		Scan(&carts).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "AllCartListInq --> Scan(&carts) pRequest.Srchw", pRequest.Srchw)
		enc = enc.NewTxSuccess(pMmbInfo, "AllCartListInq", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch --> Scan(&carts)", carts)

	reply.CartList = carts

	if len(reply.CartList) < 1 || reply.CartList == nil {
		reply.CartList = make([]bmlmafiacart.CartForAllCartListInq, 0)
	}

	return reply, true, "", ""
}

// CartUnfySrch
// @Summary : CART-02-001	카르텔  통합  검색
// @Description :
func CartUnfySrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartUnfySrchReq) (bmlmafiacart.CartUnfySrchReply, bool, string, string) {
	var (
		reply          bmlmafiacart.CartUnfySrchReply
		cartNEnty      bmlmafiacart.CartNEnty
		users          []bmlmafiacart.UsrSrchRsltForCartUnfySrch
		postsNFiles    []bmlmafiacart.CartPostNFileForCartUnfySrch
		err            error
		enc            *utility.ErrNCode
		crdVaild, subQ *gorm.DB
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr         = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> cartNEnty", cartNEnty)

	// !!! 권한 체크 없이 권한에 따른 게시물을 조회해야 함. 각종 게시물 조회시 권한 테이블로 필터링

	// 카르텔 회원 검색. 회원의 상태 : 회원등록완료, 카르텔 가입상태 : 참여중, 카르텔 상태 : 운영중
	err = db.Select(`mi.mmb_no			MmbNo
					, mi.nick				Nick
					, nci.img_logic_path	ProfNftCrdImgUrl
					`).
		// 카르텔 운영중
		Table(`(select * from cart where cart_st_cd = ? and cart.cart_no = ?) c`, bcnmafiacart.CartUsing, pRequest.CartNo).
		// 카르텔가입상태 참여중
		Joins(`inner join (select * from mmb_ntry_cart where cart_ntry_st_cd = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartNtryStJoined).
		// TODO: 정지, 휴면 회원도 조회되어야 하는지?
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ? and nick like ? escape ?) mi
					on mnc.mmb_reg_id = mi.mmb_reg_id`, bcnmafiamem.Pinnumbersettupcompl, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		// 회원 프로필 이미지
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nci
					on nci.nft_crd_reg_id = mi.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1).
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

	// 카르텔 게시물 검색. 카르텔 상태 : 운영중, 게시판 상태 : 사용중, 게시물을 게시한 사람의 상태는 체크하지 않음
	// 공지사항은 차단 필터링하지 않음
	subQ = db.Select(`cart_post.cart_post_reg_id														CartPostRegId
					, nft_crd_img.img_logic_path															ProfNftCrdImgUrl
					, mmb_info.nick																			Nick
					, cart_brd.brd_no																		BrdNo
					, cart_brd.brd_typ_cd																	BrdTypCd
					, cart_post.bltn_no																		BltnNo
					, mmb_info.mmb_no																		PostMmbNo
					, mmb_info.mmb_st_cd																	PostMmbStCd
           			, mmb_blk.blk_mmb_reg_id
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)									BlkMmbYn
           			, cart_post.title
					, if(cart_brd.brd_typ_cd = ?
						, cart_post.ctt
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, ''))				Ctt
					, mps.sympty_icon_cd																	SymptyIconCd
					, mps_post.cnt																			SymptyCnt
					, cart_post.coment_tot_cnt																ComentCnt
					, cart_post.regdt																		Regdt
					, cart_post.vot_yn																		VotYn
					, cart_post.file_apnd_yn																FileApndYn
					, mmb_blk.blkfrddt																		BlockDate
					`, bcnmafiacart.FlagN, bcnmafiacart.FlagY, bcnmafiacart.CartBrdTypeNoticemttrs).
		// 카르텔 운영중
		Table(`(select * from cart where cart_st_cd = ? and cart.cart_no = ?) cart`, bcnmafiacart.CartUsing, pRequest.CartNo).
		// 게시판 : 사용중
		Joins(`inner join (select * from cart_brd where brd_st_cd = ? and rlse_yn like ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cart_post.cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cart_post.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY)
	}
	subQ = subQ.Order(`Regdt desc`)
	crdVaild = db.Select(`a.CartPostRegId	CartPostRegId
					, a.ProfNftCrdImgUrl			ProfNftCrdImgUrl
					, a.Nick						Nick
					, a.BrdNo						BrdNo
					, a.BrdTypCd					BrdTypCd
					, a.BltnNo						BltnNo
					, a.PostMmbNo					PostMmbNo
					, a.PostMmbStCd					PostMmbStCd
					, a.BlkMmbYn					BlkMmbYn
					, a.Ctt							Ctt
					, a.SymptyIconCd				SymptyIconCd
					, a.SymptyCnt					SymptyCnt
					, a.ComentCnt					ComentCnt
					, a.Regdt						Regdt
					, a.VotYn						VotYn
					, a.FileApndYn					FileApndYn
					, a.BlockDate					BlockDate
					, post_file.apnd_file_dv_cd		ApndFileDvCd
				   , if(a.BrdTypCd = ?
						, post_file.file_logic_path
						, if(isnull(nullif(a.blk_mmb_reg_id, '')), post_file.file_logic_path, ''))          FileUrl
				   , count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id)     FileTotal
				   , row_number() over (partition by a.CartPostRegId order by a.Regdt) FileSeq`, bcnmafiacart.CartBrdTypeNoticemttrs).
		Table(`(?) a`, subQ).
		// 게시물 첨부파일
		Joins(`left join post_file
                   on post_file.cart_post_reg_id = a.CartPostRegId`).
		Where(`a.title like ? escape ? or a.ctt like ? escape ? or a.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Order(`a.Regdt desc, post_file.reg_seq desc`)
	err = crdVaild.Scan(&postsNFiles).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> Scan(&postsNFiles) pRequest.CartNo", pRequest.CartNo, "pRequest.Srchw", pRequest.Srchw, "pMmbInfo.MmbRegId", pMmbInfo.MmbRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "CartUnfySrch --> Scan(&postsNFiles)", bcnmafiacommon.E001201028, bcnmafiacommon.E001201028Caus, bcnmafiacommon.E001201028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> Scan(&postsNFiles)", postsNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)
	for _, v := range postsNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			// 파일 순번이 1 일때만 게시물을 추가
			reply.CartPostSrchRslt = append(reply.CartPostSrchRslt, bmlmafiacart.CartPostSrchRsltForCartUnfySrch{
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				Nick:             v.Nick,
				BrdNo:            v.BrdNo,
				BrdTypCd:         v.BrdTypCd,
				BltnNo:           v.BltnNo,
				PostMmbNo:        v.PostMmbNo,
				PostMmbStCd:      v.PostMmbStCd,
				BlkMmbYn:         v.BlkMmbYn,
				Ctt:              v.Ctt,
				SymptyIconCd:     v.SymptyIconCd,
				SymptyCnt:        v.SymptyCnt,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
				VotYn:            v.VotYn,
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}
		// 첨부파일
		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.CartPostSrchRslt[postNum].PostFileList = append(reply.CartPostSrchRslt[postNum].PostFileList, bmlmafiacart.PostFileForCartUnfySrch{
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
			reply.CartPostSrchRslt[postNum].PostFileList = make([]bmlmafiacart.PostFileForCartUnfySrch, 0)
			postNum++
		}
	}

	if len(reply.CartPostSrchRslt) < 1 || reply.CartPostSrchRslt == nil {
		reply.CartPostSrchRslt = make([]bmlmafiacart.CartPostSrchRsltForCartUnfySrch, 0)
	}

	return reply, true, "", ""
}

// CartMmbSrch
// @Summary : CART-02-002	카르텔  회원  검색
// @Description :
func CartMmbSrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMmbSrchReq) (bmlmafiacart.CartMmbSrchReply, bool, string, string) {
	var (
		reply     bmlmafiacart.CartMmbSrchReply
		cartNEnty bmlmafiacart.CartNEnty
		cartMmbs  []bmlmafiacart.MmbForCartMmbSrch
		err       error
		enc       *utility.ErrNCode
		escStr    = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 맴버 여부 확인
	cartNEnty, enc = getCartNEntryWithCheckMember(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbSrch --> getCartNEntry()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbSrch --> cartNEnty", cartNEnty)

	// 카르텔 회원 검색.
	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mmb_info.nick asc`)).
		Select(`mmb_info.mmb_no 				MmbNo
					, mmb_info.nick 				Nick
					, nft_crd_img.img_logic_path 	ProfNftCrdImgUrl
					, mmb_ntry_cart.cart_mmb_grd_cd	CartMmbGrdCd
					, com_cd_info.com_cd_nm 		CartMmbGrdNm
					`).
		Table(`(select * from mmb_info where mmb_st_cd in (?, ?, ?)) mmb_info`, bcnmafiamem.Pinnumbersettupcompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		// 카르텔가입상태 : 활동중
		Joins(`inner join (select * from mmb_ntry_cart where cart_ntry_st_cd = ?) mmb_ntry_cart
					on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`, bcnmafiacart.CartNtryStJoined).
		Joins(`left join com_cd_info
					on com_cd_info.com_cd = mmb_ntry_cart.cart_mmb_grd_cd`).
		// 카르텔 상태 : 운영중
		Joins(`inner join (select * from cart where cart.cart_no = ? and cart_st_cd = ?) cart
	    			on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
                	on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1).
		Where(`mmb_info.nick like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Scan(&cartMmbs).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbSrch --> Scan(&cartMmbs) pRequest.Srchw", pRequest.Srchw)
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbSrch --> Scan(&cartMmbs)", bcnmafiacommon.E001201026, bcnmafiacommon.E001201026Caus, bcnmafiacommon.E001201026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbSrch --> Scan(&cartMmbs)", cartMmbs)

	reply.MmbList = cartMmbs

	if len(reply.MmbList) < 1 || reply.MmbList == nil {
		reply.MmbList = make([]bmlmafiacart.MmbForCartMmbSrch, 0)
	}

	return reply, true, "", ""
}

// CartPostSrch
// @Summary : CART-02-003	카르텔  게시물  검색
// @Description :
func CartPostSrch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartPostSrchReq) (bmlmafiacart.CartPostSrchReply, bool, string, string) {
	var (
		reply          bmlmafiacart.CartPostSrchReply
		cartNEnty      bmlmafiacart.CartNEnty
		postsNFiles    []bmlmafiacart.PostNFileForCartPostSrch
		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr         = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartPostSrch --> cartNEnty", cartNEnty)

	// !!! 퀀한 체크 없이 권한에 따른 게시물을 조회해야 함. 각종 게시물 조회시 권한 테이블로 필터링

	// 게시물 검색. 게시판상태 : 사용중, 게시물상태 : 게시중
	subQ = db.
		Select(`cart_post.cart_post_reg_id                                                           CartPostRegId
				, cart_brd.brd_typ_cd                                                                  BrdTypCd
				, cart_brd.brd_no                                                                      BrdNo
				, cart_post.bltn_no                                                                    BltnNo
				, mmb_info.mmb_no                                                                      MmbNo
				, mmb_info.mmb_st_cd                                                                   MmbStCd
				, nft_crd_img.img_logic_path                                                           ProfNftCrdImgUrl
				, mmb_blk.blk_mmb_reg_id
				, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                             	   BlkMmbYn
				, mmb_info.nick                                                                        Nick
				, cart_post.title
				, if(cart_brd.brd_typ_cd = ?
					, cart_post.ctt
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, ''))               Ctt
				, mps.sympty_icon_cd                                                                   SymptyIconCd
				, mps_post.cnt                                                                         SymptyCnt
				, cart_post.coment_tot_cnt                                                             ComentCnt
				, cart_post.regdt												                       Regdt
				, cart_post.vot_yn																	   VotYn
				, cart_post.file_apnd_yn                                                               FileApndYn
				, mmb_blk.blkfrddt                                                                     BlockDate
					`, bcnmafiacart.FlagN, bcnmafiacart.FlagY, bcnmafiacart.CartBrdTypeNoticemttrs).
		Table(`(select cart_reg_id from cart where cart.cart_no = ?) cart`, pRequest.CartNo).
		// 게시판 : 사용중
		Joins(`inner join (select * from cart_brd where brd_st_cd = ? and rlse_yn like ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cart_post.cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cart_post.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시자의 프로필 이미지
		Joins(`left join (select nft_crd_reg_id, img_resol_cd, img_logic_path from nft_crd_img where img_resol_cd = ?) nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY)
	}
	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `Regdt desc`)).
		Select(`a.CartPostRegId	CartPostRegId
						, a.BrdTypCd				BrdTypCd
						, a.BrdNo					BrdNo
						, a.BltnNo					BltnNo
						, a.MmbNo					MmbNo
						, a.MmbStCd					MmbStCd
						, a.ProfNftCrdImgUrl		ProfNftCrdImgUrl
						, a.BlkMmbYn				BlkMmbYn
						, a.Nick					Nick
						, a.Ctt						Ctt
						, a.SymptyIconCd			SymptyIconCd
						, a.SymptyCnt				SymptyCnt
						, a.ComentCnt				ComentCnt
						, a.Regdt					Regdt
						, a.VotYn					VotYn
						, a.FileApndYn				FileApndYn
						, a.BlockDate				BlockDate
						, post_file.apnd_file_dv_cd ApndFileDvCd
						, if(a.BrdTypCd = ?
							, post_file.file_logic_path
							, if(isnull(nullif(a.blk_mmb_reg_id, '')), post_file.file_logic_path, ''))      FileUrl
						, count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id)  FileTotal
						, row_number() over (partition by a.CartPostRegId order by a.Regdt) 				FileSeq
						`, bcnmafiacart.CartBrdTypeNoticemttrs).
		Table(`(?) a`, subQ).
		// 게시물 첨부파일
		Joins(`left join post_file
					on post_file.cart_post_reg_id = a.CartPostRegId`).
		Where(`a.title like ? escape ? or a.Ctt like ? escape ? or a.Nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Order(`a.Regdt desc, post_file.reg_seq desc`)
	err = crdValid.Scan(&postsNFiles).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartPostSrch --> Scan(&postsNFiles) pRequest.Srchw", pRequest.Srchw)
		enc = enc.NewTxSuccess(pMmbInfo, "CartPostSrch --> Scan(&postsNFiles)", bcnmafiacommon.E001201028, bcnmafiacommon.E001201028Caus, bcnmafiacommon.E001201028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartPostSrch --> Scan(&postsNFiles)", postsNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)
	for _, v := range postsNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			// 파일 순번이 1 일때만 게시물을 추가
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForCartPostSrch{
				BrdTypCd:         v.BrdTypCd,
				BrdNo:            v.BrdNo,
				BltnNo:           v.BltnNo,
				MmbNo:            v.MmbNo,
				MmbStCd:          v.MmbStCd,
				BlkMmbYn:         v.BlkMmbYn,
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				Nick:             v.Nick,
				Ctt:              v.Ctt,
				SymptyIconCd:     v.SymptyIconCd,
				SymptyCnt:        v.SymptyCnt,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
				VotYn:            v.VotYn,
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}
		// 첨부파일
		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForCartPostSrch{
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
			reply.PostList[postNum].PostFileList = make([]bmlmafiacart.PostFileForCartPostSrch, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartPostSrch, 0)
	}

	return reply, true, "", ""
}

// CartMainInfoInq
// @Summary : CART-03-001	카르텔  메인  정보  조회
// @Description : 권한확인 필요 없음. 카르텔 메인은 누구든 열람이 가능함.
func CartMainInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMainInfoInqReq) (bmlmafiacart.CartMainInfoInqReply, bool, string, string) {

	var (
		reply          bmlmafiacart.CartMainInfoInqReply
		mmbCartLists   []bmlmafiacart.MmbCartForCartMainInfoInq
		rcmdCarts      []bmlmafiacart.RcmdCartForCartMainInfoInq
		err            error
		enc            *utility.ErrNCode
		cartOpenPosbYn string
		crdValid, subQ *gorm.DB
	)

	// 추천 카르텔 목록. 카르텔상태 : 운영중
	err = db.Select(`cart.cart_no 			CartNo
						, cart_img.img_logic_path 	CartImgUrl
						, cart.cart_nm 				CartNm
						`).
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.ImgSize1).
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

	// 나의 카르텔의 점수를 위한 서브쿼리
	subQ = db.Select(`cart.cart_reg_id
							, sah.mmb_reg_id
							, sah.scor`).
		// 중단, 폐쇄가 아닌 카르텔
		Table(`(SELECT * FROM cart WHERE cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		// 각 카르텔의 회원점수
		Joins(`left join (select *, sum(acqs_scor) scor from mmb_cart_scor_acqs_hist where mmb_reg_id = ?) sah
					on sah.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId)
	// 카르텔 목록 및 나의 카르텔과 점수
	// 정렬 우선순위 : 가입한 카르텔의 회원점수가 가장 높은점수 > 카르텔 방문수 > 카르텔 가입순 > 카르텔명
	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mcsah.scor desc, mnc.vist_tcnt desc, mnc.ntry_reqdt desc, c.cart_nm asc`)).
		// 가입상태가 탈퇴, 강제탈퇴인 경우는 가입을 할 수 있도록 상태코드를 빈값으로 반환하도록 예외처리함
		Select(`c.cart_no 																		CartNo
					, ci.img_logic_path 																CartImgUrl
					, c.cart_nm 																		CartNm
					, if(mnc.cart_ntry_st_cd = ? || mnc.cart_ntry_st_cd = ?, "", mnc.cart_ntry_st_cd)	CartNtryStCd
					, if(mnc.cart_ntry_st_cd = ? || mnc.cart_ntry_st_cd = ?, "", (SELECT com_cd_nm FROM com_cd_info WHERE com_cd = mnc.cart_ntry_st_cd)) 			CartNtryStNm
					, mcsah.scor                                                                        scor
					`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		// 중단, 폐쇄가 아닌 카르텔
		Table(`(SELECT * FROM cart WHERE cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) ci
					on ci.cart_reg_id = c.cart_reg_id`, bcnmafiacart.ImgSize1).
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (?) mcsah
					on mcsah.cart_reg_id = c.cart_reg_id
					  and mcsah.mmb_reg_id = mnc.mmb_reg_id`, subQ)
	err = crdValid.Scan(&mmbCartLists).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainInfoInq --> Scan(&mmbCartLists)", bcnmafiacommon.E001201030, bcnmafiacommon.E001201030Caus, bcnmafiacommon.E001201030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainInfoInq --> Scan(&mmbCartLists)", mmbCartLists)

	reply.MmbCartList = mmbCartLists

	if len(reply.MmbCartList) < 1 || reply.MmbCartList == nil {
		reply.MmbCartList = make([]bmlmafiacart.MmbCartForCartMainInfoInq, 0)
	}

	// 회원의 카르텔 개설 가능여부
	cartOpenPosbYn, enc = getCartOpenPosbYN(db, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	reply.CartOpenPosbYn = cartOpenPosbYn

	return reply, true, "", ""
}

// RcmdCartListInq
// @Summary : CART-03-002	추천  카르텔  목록  조회
// @Description : rcmd_cart 테이블 조회 - 관리자가 지정한 카르텔
func RcmdCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.RcmdCartListInqReq) (bmlmafiacart.RcmdCartListInqReply, bool, string, string) {
	var (
		reply     bmlmafiacart.RcmdCartListInqReply
		rcmdCarts []bmlmafiacart.RcmdCartForRcmdCartListInq
		err       error
		enc       *utility.ErrNCode
	)

	// 추천카르텔.
	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cart.cart_nm asc`)).
		Select(`cart.cart_no 						CartNo
					, cart_img.img_logic_path 				CartImgUrl
					, cart.cart_nm 							CartNm
					, if(mnc.cart_ntry_st_cd = ? || mnc.cart_ntry_st_cd = ?, "", mnc.cart_ntry_st_cd) 	CartNtryStCd
					, if(mnc.cart_ntry_st_cd = ? || mnc.cart_ntry_st_cd = ?, "", cci.com_cd_nm) 	CartNtryStNm
					, count(cart_post.cart_post_reg_id)     AllAtclCnt
					, count(cart_post_new.cart_post_reg_id) NpotCnt
					, cart.ntry_apv_yn 						NtryApvYn
					`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		// 카르텔상태 : 운영중
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.ImgSize1).
		Joins(`inner join rcmd_cart
					on rcmd_cart.cart_reg_id = cart.cart_reg_id`).
		// 게시판 상태 : 사용중,
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 게시물 상태 : 게시중
		Joins(`left join (select * from cart_post where post_st_cd = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cart_post_new
					on cart_post_new.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join com_cd_info cci on cci.com_cd = mnc.cart_ntry_st_cd`).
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

// NtryCartForNewMmb
// @Summary : 신규 회원의 카르텔 가입
// @Description : 신규 마피아 회원 가입시 자동으로 특정 카르텔을 가입하는데 사용
func NtryCartForNewMmb(db *gorm.DB, pMmbInfo dbmlmafiamem.MmbInfo, pBmlMmbInfo bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {

	// 파라미터 체크
	if len(pMmbInfo.MmbRegId) < 1 ||
		len(pMmbInfo.MmbGrdCd) < 1 ||
		len(sysCnfgrn.CartRegIds) < 1 {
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
	for _, v := range sysCnfgrn.CartRegIds {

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
		reply       bmlmafiacart.CartNtryReqReply
		cartNEnty   bmlmafiacart.CartNEnty
		mmbNtryCart dbmlmafiacart.MmbNtryCart
		cart        dbmlmafiacart.Cart

		tx       *gorm.DB
		crdValid *gorm.DB

		err, txErr error
		srvrTime   time.Time
		enc        *utility.ErrNCode
	)

	// 카르텔 가입정보 확인
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)

	// 카르텔 정보
	cart.CartRegId = cartNEnty.CartRegId
	cart.CartNo = cartNEnty.CartNo
	cart.CartNm = cartNEnty.CartNm
	cart.CartStCd = cartNEnty.CartStCd
	cart.CartCredt = cartNEnty.CartCredt
	cart.CurMmbCnt = cartNEnty.CurMmbCnt
	cart.CartDestn = cartNEnty.CartDestn
	cart.CncrnSphrCd = cartNEnty.CncrnSphrCd
	cart.CartLvlCd = cartNEnty.CartLvlCd
	cart.NtryApvYn = cartNEnty.NtryApvYn
	cart.NftCrdRegId = cartNEnty.NftCrdRegId
	cart.Regdt = cartNEnty.Regdt
	cart.Regr = cartNEnty.Regr
	cart.Moddt = cartNEnty.Moddt
	cart.Modifr = cartNEnty.Modifr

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
	if len(cartNEnty.CartNtryStCd) > 0 {
		// 카르텔 가입정보가 있을 때
		// 카르텔 회원가입 정보의 상태에 따른 오류 확인
		enc = getErrorMsgForCartNtrySt(db, pMmbInfo, cartNEnty.Wtddt, cartNEnty.CartNtryStCd)
		if enc == nil {
			// 오류가 없다면 회원이므로 이미 회원임을 안내
			enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> getErrorMsgForCartNtrySt()", bcnmafiacommon.E001201035, bcnmafiacommon.E001201035Caus, bcnmafiacommon.E001201035Msg, nil)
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
				if strings.Compare(cartNEnty.NtryApvYn, bcnmafiacart.FlagN) == 0 {
					cartNtryStCd = bcnmafiacart.CartNtryStJoined // 카르텔 가입 상태 코드 - 참여중
					ntryAprdt = srvrTime
				} else {
					cartNtryStCd = bcnmafiacart.CartNtryStJoinReq // 카르텔 가입 상태 코드 - 가입신청
				}

				mmbNtryCart.MmbRegId = pMmbInfo.MmbRegId
				mmbNtryCart.CartRegId = cart.CartRegId
				mmbNtryCart.CartNtryStCd = cartNtryStCd
				mmbNtryCart.NtryReqdt = srvrTime
				mmbNtryCart.NtryAprdt = &sql.NullTime{Time: ntryAprdt, Valid: true}
				mmbNtryCart.StopStrdt = &sql.NullTime{}
				mmbNtryCart.StopEnddt = &sql.NullTime{}
				mmbNtryCart.StopReledt = &sql.NullTime{}
				mmbNtryCart.Wtddt = &sql.NullTime{}
				mmbNtryCart.CartAcqsScor = 0
				mmbNtryCart.NotiNotcYn = bcnmafiacart.FlagY
				mmbNtryCart.ComentNotcYn = bcnmafiacart.FlagY
				mmbNtryCart.CartMmbGrdCd = mmbGrdCdToCartGrdCd[pMmbInfo.MmbGrdCd]
				mmbNtryCart.UndbosAppottStCd = &sql.NullString{}
				mmbNtryCart.UndbosAuthRegdt = &sql.NullTime{}
				mmbNtryCart.UndbosAuthDtdissl = &sql.NullTime{}
				mmbNtryCart.UndbosNftCrdRegId = &sql.NullString{}
				mmbNtryCart.VistTcnt = 0
				mmbNtryCart.NrstVistdt = &sql.NullTime{}
				mmbNtryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
				mmbNtryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
				crdValid = tx.Updates(&mmbNtryCart)
				err = crdValid.Error
				if err != nil {
					enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> Updates(&mmbNtryCart)", bcnmafiacommon.E001201037, bcnmafiacommon.E001201037Caus, bcnmafiacommon.E001201037Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}
				if crdValid.RowsAffected < 1 {
					enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> Updates(&mmbNtryCart)", bcnmafiacommon.E001201038, bcnmafiacommon.E001201038Caus, bcnmafiacommon.E001201038Msg, nil)
					return reply, false, enc.Code(), enc.Msg()
				}
				crdValid = nil
			}
		}
	} else {
		// 카르텔에 가입되어 있지 않을 때
		// 카르텔 회원 등록 및 상태를 요청으로 설정
		mmbNtryCart.MmbRegId = pMmbInfo.MmbRegId // 회원 등록 ID
		mmbNtryCart.CartRegId = cart.CartRegId   // 카르텔 등록 ID
		// 카르텔 설정에 cart.ntry_apv_yn(가입승인여부)가 n이면 가입상태는 자동으로 CartNtryStJoined(참여중)
		if strings.Compare(cart.NtryApvYn, bcnmafiacart.FlagN) == 0 {
			mmbNtryCart.CartNtryStCd = bcnmafiacart.CartNtryStJoined // 카르텔 가입 상태 코드 - 참여중
			mmbNtryCart.NtryAprdt = &sql.NullTime{Time: srvrTime, Valid: true}
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : mmbNtryCart.NtryAprdt 승인일", mmbNtryCart.NtryAprdt.Time.String())
		} else {
			mmbNtryCart.CartNtryStCd = bcnmafiacart.CartNtryStJoinReq // 카르텔 가입 상태 코드 - 가입신청
		}
		mmbNtryCart.NtryReqdt = srvrTime                                  // 가입 요청일
		mmbNtryCart.CartAcqsScor = 0                                      // 카르텔 취득점수
		mmbNtryCart.NotiNotcYn = bcnmafiacart.FlagY                       // 공지글 알림 여부
		mmbNtryCart.ComentNotcYn = bcnmafiacart.FlagY                     // 댓글 알림 여부
		mmbNtryCart.CartMmbGrdCd = mmbGrdCdToCartGrdCd[pMmbInfo.MmbGrdCd] // 카르텔 회원 등급 코드 - 회원테이블의 회원등급으로 일치시킴. 가입 이후 카르텔관리자가 조정
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryReq --> Create(&mmbNtryCart)", mmbNtryCart)

		crdValid = tx.Create(&mmbNtryCart)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> Create(&mmbNtryCart)", bcnmafiacommon.E001201033, bcnmafiacommon.E001201033Caus, bcnmafiacommon.E001201033Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNtryReq --> Create(&mmbNtryCart)", bcnmafiacommon.E001201034, bcnmafiacommon.E001201034Caus, bcnmafiacommon.E001201034Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	reply.NtryApvYn = cartNEnty.NtryApvYn

	// 자동가입으로 인한 참여중상태라면 승인됨으로 변경
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNtryReq --> cartNEnty.NtryApvYn", cartNEnty.NtryApvYn, bcnmafiacart.CartNtryStJoined, strings.Compare(cartNEnty.NtryApvYn, bcnmafiacart.FlagY))
	// cart.NtryApvYn N이면, 가입승인이 필요 없다는 의미
	if strings.Compare(cartNEnty.NtryApvYn, bcnmafiacart.FlagN) == 0 {
		// 자동 승인됨에 따라 카르텔에 회원수를 증가시킴
		crdValid = tx.Model(&cart).Where(`cart_reg_id = ?`, cartNEnty.CartRegId).
			Updates(dbmlmafiacart.Cart{
				CurMmbCnt: cartNEnty.CurMmbCnt + 1,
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

// CartInfoInq : CART-04-001	카르텔  정보  조회
// @Summary :
// @Description : 가입되지 않은 마피아 회원(시민)도 조회 가능해야 함.
func CartInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartInfoInqReq) (bmlmafiacart.CartInfoInqReply, bool, string, string) {
	var (
		reply      bmlmafiacart.CartInfoInqReply
		cartNEnty  bmlmafiacart.CartNEnty
		cartInfo   bmlmafiacart.CartInfoForCartInfoInq
		notiMttrs  []bmlmafiacart.NotiMttrForCartInfoInq
		postNFiles []bmlmafiacart.PostNFilesForCartInfoInq
		ntryCart   dbmlmafiacart.MmbNtryCart
		//cart               dbmlmafiacart.Cart
		err                error
		txErr              error
		enc                *utility.ErrNCode
		crdValid, tx, subQ *gorm.DB
		srvrTime           time.Time
		rlseYn             = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

	// 카르텔의 정보
	// 가입상태가 탈퇴, 강제탈퇴인 경우는 가입을 할 수 있도록 상태코드를 빈값으로 반환하도록 예외처리함
	err = db.Select(`c.cart_nm 			CartNm
						, c.cart_destn 			CartDestn
						, if(mnc.cart_ntry_st_cd = ? || mnc.cart_ntry_st_cd = ?, "", mnc.cart_ntry_st_cd) 	CartNtryStCd
						, if(mnc.cart_ntry_st_cd = ? || mnc.cart_ntry_st_cd = ?, "", ccicnsc.com_cd_nm) 	CartNtryStNm
						, c.cart_lvl_cd
						, ccilvl.com_cd_nm 		CartLvlNm
						, c.cur_mmb_cnt 		CurMmbCnt
						, c.cncrn_sphr_cd 		CartCncrnSphrCd
						, ci.img_logic_path 	CartImgUrl
						, c.ntry_apv_yn 		NtryApvYn
						`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEnty.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart where cart_reg_id = ? and mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, cartNEnty.CartRegId, pMmbInfo.MmbRegId).
		Joins(`left join (select * from cart_img where cart_reg_id = ? and img_resol_cd = ?) ci
					on ci.cart_reg_id = c.cart_reg_id`, cartNEnty.CartRegId, bcnmafiacart.ImgSize1).
		Joins(`left join com_cd_info ccicnsc
					on ccicnsc.com_cd = mnc.cart_ntry_st_cd`).
		Joins(`left join com_cd_info ccilvl
					on ccilvl.com_cd = c.cart_lvl_cd`).
		Order(`c.cart_nm asc`).
		Limit(1).Find(&cartInfo).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Find(&cartInfo)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&cartInfo)", cartInfo)

	if len(cartInfo.CartNm) < 1 {
		return reply, true, "", ""
	}

	reply.CartInfoForCartInfoInq = cartInfo

	// 카르텔 공지사항 목록 조회 + 카르텔 정보. 카르텔상태 : 운영중, 게시판종류 : 공지사항, 게시물상태 : 게시중
	crdValid = db.Select(`cb.brd_typ_cd 												BrdTypCd
						, cb.brd_no 													BrdNo
						, cp.bltn_no 													BltnNo
						, mi.mmb_no 													PostMmbNo
						, mi.nick 														PostMmbNick
						, cp.title 														PostTitle
						, if (date_format(cp.regdt, '%Y-%m-%d') >= curdate(), 'Y', 'N')	NewPostYn
						, cp.regdt														NotiMttrRegdt
						, cp.vot_yn														VotYn
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEnty.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEnty.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join (select * from mmb_info) mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시판 권한 : 시민 - 가입하지 않은 사용자도 조회할 수 있기 때문
		Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = ?`, bcnmafiacart.FlagY, bcnmafiacart.CartMmbLvCommon).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
					on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Order(`NotiMttrRegdt desc`)
	err = crdValid.Scan(&notiMttrs).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&notiMttrs)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&notiMttrs)", notiMttrs)

	for _, v := range notiMttrs {
		// 공지사항 목록
		if len(v.BltnNo) > 0 {
			reply.NotiMttrList = append(reply.NotiMttrList, bmlmafiacart.NotiMttrForCartInfoInq{
				BrdTypCd:      v.BrdTypCd,
				BrdNo:         v.BrdNo,
				BltnNo:        v.BltnNo,
				PostMmbNo:     v.PostMmbNo,
				PostMmbNick:   v.PostMmbNick,
				PostTitle:     v.PostTitle,
				NewPostYn:     v.NewPostYn,
				NotiMttrRegdt: v.NotiMttrRegdt,
				VotYn:         v.VotYn,
			})
		}
	}

	if len(reply.NotiMttrList) < 1 || reply.NotiMttrList == nil {
		reply.NotiMttrList = make([]bmlmafiacart.NotiMttrForCartInfoInq, 0)
	}

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Select(`cb.brd_typ_cd                                                                    BrdTypCd
						, c.cart_no
						, cp.cart_post_reg_id
						, cb.brd_no                                                                        BrdNo
						, cp.bltn_no                                                                       BltnNo
						, nci.img_logic_path                                                               ProfNftCrdImgUrl
						, mi.mmb_no                                                                        PostMmbNo
						, mi.mmb_st_cd                                                                     PostMmbStCd
						, mi.nick                                                                          PostMmbNick
						, mmb_blk.blk_mmb_reg_id
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cp.ctt, '')                       Ctt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, cp.coment_tot_cnt                                                                ComentCnt
						, cp.regdt								                                           Regdt
						, cp.vot_yn								                                           VotYn
						, cp.file_apnd_yn                                                                  FileApndYn
						`, bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEnty.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd != ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEnty.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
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
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 이미지 사이즈
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nci
					on nci.nft_crd_reg_id = mi.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1).
		// 게시판 권한 : 시민 - 가입하지 않은 사용자도 조회할 수 있기 때문
		Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = ?`, bcnmafiacart.FlagY, bcnmafiacart.CartMmbLvCommon).
		Order(`Regdt desc`)
	crdValid = db.Select(`a.BrdTypCd		BrdTypCd
						, a.BrdNo				BrdNo
						, a.BltnNo				BltnNo
						, a.ProfNftCrdImgUrl	ProfNftCrdImgUrl
						, a.PostMmbNo			PostMmbNo
						, a.PostMmbStCd			PostMmbStCd
						, a.PostMmbNick			PostMmbNick
						, a.BlkMmbYn			BlkMmbYn
						, a.Ctt					Ctt
						, a.SymptyIconCd		SymptyIconCd
						, a.SymptyCnt			SymptyCnt
						, a.ComentCnt			ComentCnt
						, a.Regdt				Regdt
						, a.VotYn				VotYn
						, a.FileApndYn			FileApndYn
						, post_file.apnd_file_dv_cd                                                        	ApndFileDvCd
						, if(isnull(nullif(a.blk_mmb_reg_id, '')), post_file.file_logic_path, '')    		FileUrl
						, count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) 	FileTotal
						, row_number() over (partition by a.cart_post_reg_id order by a.Regdt)           	FileSeq`).
		Table(`(?) a`, subQ).
		// 게시물의 첨부파일
		Joins(`left join post_file
					on post_file.cart_post_reg_id = a.cart_post_reg_id`).
		Order(`a.Regdt desc, post_file.reg_seq desc`)

	err = crdValid.Scan(&postNFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)
	for _, v := range postNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			// 파일 순번이 1 일때만 게시물을 추가
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForCartInfoInq{
				BrdTypCd:         v.BrdTypCd,
				BrdNo:            v.BrdNo,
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
				VotYn:            v.VotYn,
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}

		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForCartInfoInq{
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
			reply.PostList[postNum].PostFileList = make([]bmlmafiacart.PostFileForCartInfoInq, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartInfoInq, 0)
	}

	// 가입한 사용자만 방문수 체크됨. 가입하지 않은 사용자는 체크 불가함.
	ntryCart.CartRegId = cartNEnty.CartRegId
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
		scoreInt, enc = GetScorAndAddHistory(tx, bcnmafiacart.VistScor, pMmbInfo, ntryCart.CartRegId, srvrTime)
		if enc != nil {
			return reply, false, enc.Code(), enc.Msg()
		}

		// 점수
		ntryCart.CartAcqsScor = ntryCart.CartAcqsScor + scoreInt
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

// BltnAtclListInq : CART-04-002	게시물  목록  조회
// @Summary :
// @Description :
func BltnAtclListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BltnAtclListInqReq) (bmlmafiacart.BltnAtclListInqReply, bool, string, string) {
	var (
		reply          bmlmafiacart.BltnAtclListInqReply
		cartNEnty      bmlmafiacart.CartNEnty
		postList       []bmlmafiacart.PostNFileForBltnAtclListInq
		postFileList   []bmlmafiacart.PostFileForBltnAtclListInq
		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> cartNEnty", cartNEnty)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.
		Select(`cp.cart_post_reg_id 											PostRegId
					, cb.brd_no 													BrdNo
					, cb.brd_typ_cd 												BrdTypCd
					, cp.bltn_no 													BltnNo
					, mmb_info.mmb_no 												PostMmbNo
					, mmb_info.mmb_st_cd											PostMmbStCd
					, mmb_info.nick 											 	PostMmbNick
           			, mmb_blk.blk_mmb_reg_id
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 		BlkMmbYn
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cp.ctt, '')	Ctt
					, mps.sympty_icon_cd 											SymptyIconCd
					, mps_post.cnt													SymptyCnt
					, cp.coment_tot_cnt 											ComentCnt
					, cp.regdt														Regdt
					, cp.vot_yn														VotYn
					, cp.file_apnd_yn 												FileApndYn
					`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEnty.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd != ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEnty.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cp.cart_post_reg_id`).
		// 게시물의 게시자 : 탈퇴하였더라도 조회되어야 함.
		Joins(`inner join (select * from mmb_info) mmb_info
					on mmb_info.mmb_reg_id = cp.mmb_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cp.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY)
	}
	subQ = subQ.Order(`Regdt desc`)
	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "Regdt desc")).
		Select(`a.PostRegId                                                                      PostRegId
							, a.BrdNo                                                                          BrdNo
							, a.BrdTypCd                                                                       BrdTypCd
							, a.BltnNo                                                                         BltnNo
							, a.PostMmbNo                                                                      PostMmbNo
							, a.PostMmbStCd                                                                    PostMmbStCd
							, a.PostMmbNick                                                                    PostMmbNick
							, a.BlkMmbYn                                                                       BlkMmbYn
							, a.Ctt                                                                            Ctt
							, a.SymptyIconCd                                                                   SymptyIconCd
							, a.SymptyCnt                                                                      SymptyCnt
							, a.ComentCnt                                                                      ComentCnt
							, a.Regdt                                                                          Regdt
							, a.VotYn                                                                          VotYn
							, a.FileApndYn                                                                     FileApndYn
							, post_file.apnd_file_dv_cd                                                        ApndFileDvCd
							, if(isnull(nullif(a.blk_mmb_reg_id, '')), post_file.file_logic_path, '')          FileUrl
							, count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) FileTotal
							, row_number() over (partition by a.PostRegId order by a.Regdt)                    FileSeq`).
		Table(`(?) a`, subQ).
		// 게시물의 첨부파일
		Joins(`left join post_file
					on post_file.cart_post_reg_id = a.PostRegId`).
		Order(`a.Regdt desc, post_file.reg_seq desc`)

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
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForBltnAtclListInq{
				BrdNo:        v.BrdNo,
				BrdTypCd:     v.BrdTypCd,
				BltnNo:       v.BltnNo,
				PostMmbNo:    v.PostMmbNo,
				PostMmbStCd:  v.PostMmbStCd,
				PostMmbNick:  v.PostMmbNick,
				BlkMmbYn:     v.BlkMmbYn,
				Ctt:          v.Ctt,
				SymptyIconCd: v.SymptyIconCd,
				SymptyCnt:    v.SymptyCnt,
				ComentCnt:    v.ComentCnt,
				Regdt:        v.Regdt,
				VotYn:        v.VotYn,
				PostFileList: postFileList,
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}

		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForBltnAtclListInq{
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
			reply.PostList[postNum].PostFileList = make([]bmlmafiacart.PostFileForBltnAtclListInq, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForBltnAtclListInq, 0)
	}

	return reply, true, "", ""
}

// CartMenuInq : CART-04-003	카르텔  메뉴  조회
// @Summary :
// @Description :
func CartMenuInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMenuInqReq) (bmlmafiacart.CartMenuInqReply, bool, string, string) {
	var (
		reply     bmlmafiacart.CartMenuInqReply
		cartNEnty bmlmafiacart.CartNEnty
		profile   bmlmafiacart.ProfileForCartMenuInq
		brdInfos  []bmlmafiacart.BrdInfoForCartMenuInq
		brdNAuths []bmlmafiacart.BrdNAuthForCartMenuInq
		err       error
		enc       *utility.ErrNCode
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, enc = getCartNEntryWithCheckMember(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> getCartNEntry()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> cartNEnty", cartNEnty)

	err = db.Select(`mmb_ntry_cart.cart_ntry_st_cd 	CartNtryStCd
						, nft_crd_img.img_logic_path 		ProfNftCrdImgUrl
						, mmb_info.nick 					Nick
						, mmb_ntry_cart.cart_mmb_grd_cd		CartMmbGrdCd
						, com_cd_info.com_cd_nm 			CartMmbGrdNm
						`).
		Table(`(select * from mmb_info where mmb_no = ? and mmb_st_cd = ?) mmb_info`, pRequest.MmbNo, bcnmafiamem.Pinnumbersettupcompl).
		Joins(`inner join (select * from mmb_ntry_cart) mmb_ntry_cart
    				on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`inner join cart c on c.cart_reg_id = mmb_ntry_cart.cart_reg_id and c.cart_no = ?`, pRequest.CartNo).
		Joins(`left join com_cd_info
					on com_cd_info.com_cd = mmb_ntry_cart.cart_mmb_grd_cd`).
		Joins(`left join nft_crd
					on nft_crd.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id
					and nft_crd.cur_ownr_mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
    				on nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id`, bcnmafiacart.ImgSize1).
		Order(`mmb_info.nick asc`).
		Limit(1).Scan(&profile).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&profile)", bcnmafiacommon.E001201042, bcnmafiacommon.E001201042Caus, bcnmafiacommon.E001201042Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&profile)", profile)

	reply.ProfNftCrdImgUrl = profile.ProfNftCrdImgUrl
	reply.Nick = profile.Nick
	reply.CartMmbGrdCd = profile.CartMmbGrdCd
	reply.CartMmbGrdNm = profile.CartMmbGrdNm

	// 카르텔의 게시판 목록
	err = db.Select(`cart_brd.brd_no 		BrdNo
						, cart_brd.brd_typ_cd 		BrdTypCd
						, com_cd_info.com_cd_nm 	BrdTypNm
						, cart_brd.brd_nm 			BrdNm
						, if(mmb_cart_brd_bkmk.cart_brd_reg_id is null, 'N', 'Y') 	BrdBkmkYn
						, cba.cart_mmb_grd_cd 		CartMmbGrdCd
						, cba.reg					RegYn
						, cba.inq		 			InqYn
						, cba.chg		 			ChgYn
						, cba.del	 				DelYn
						, cba.mvg	 				MvgYn
						, cba.admn_auth_yn	 		AdmnAuthYn
						`).
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) cart_brd`, cartNEnty.CartRegId, bcnmafiacart.CartBrdUsing).
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing). // 카르텔 번호
		Joins(`left join (select cart_brd_reg_id from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    				on mmb_cart_brd_bkmk.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cart_brd.brd_typ_cd`).
		Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ?) mmb_ntry_cart
    				on mmb_ntry_cart.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mmb_ntry_cart.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join (select * from cart_brd_auth where cart_mmb_grd_cd = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, cartNEnty.CartMmbGrdCd).
		Order(`cart_brd.srt_seq`).
		Scan(&brdInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&brds)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&brdInfos)", brdInfos)

	for _, v := range brdInfos {
		brdNAuths = append(brdNAuths, bmlmafiacart.BrdNAuthForCartMenuInq{
			BrdNo:     v.BrdNo,
			BrdTypCd:  v.BrdTypCd,
			BrdNm:     v.BrdNm,
			BrdBkmkYn: v.BrdBkmkYn,
			BrdAuth: bmlmafiacart.BrdAuthForCartMenuInq{
				CartMmbGrdCd: v.CartMmbGrdCd,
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
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForCartMenuInq, 0)
	}

	return reply, true, "", ""
}

// CartMenuBkmkReg : CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청
// @Summary :
// @Description :
func CartMenuBkmkReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMenuBkmkRegReq) (bmlmafiacart.CartMenuBkmkRegReply, bool, string, string) {
	var (
		reply          bmlmafiacart.CartMenuBkmkRegReply
		cartNBrdNEnty  bmlmafiacart.CartNBrdNEnty
		mmbCartBrdBkmk dbmlmafiacart.MmbCartBrdBkmk
		err            error
		enc            *utility.ErrNCode
		crdValid       *gorm.DB
		srvrTime       time.Time
	)

	pRequest.BrdBkmkYn = strings.ToUpper(pRequest.BrdBkmkYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> cartNBrdNEnty", cartNBrdNEnty)

	// 해당 게시판 즐겨찾기 조회
	err = db.Model(&mmbCartBrdBkmk).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) mmb_info
					on mmb_info.mmb_reg_id = mmb_cart_brd_bkmk.mmb_reg_id`, pRequest.MmbNo).
		Joins(`inner join mmb_ntry_cart on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`inner join (select * from cart where cart_no = ?) cart
    				on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id
					and cart_brd.cart_brd_reg_id = mmb_cart_brd_bkmk.cart_brd_reg_id`, pRequest.BrdNo).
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
	// Y 일 경우 등록요청
	switch pRequest.BrdBkmkYn {
	case bcnmafiacart.FlagY:
		// 이전에 즐겨찾기 등록이 되어 있지 않았다면,
		if len(mmbCartBrdBkmk.CartBrdRegId) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)

			mmbCartBrdBkmk.InitMmbCartBrdBkmk()
			mmbCartBrdBkmk.MmbRegId = pMmbInfo.MmbRegId
			mmbCartBrdBkmk.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
			mmbCartBrdBkmk.Regdt = srvrTime
			mmbCartBrdBkmk.Regr = pMmbInfo.MmbRegId
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> Create(&mmbCartBrdBkmk)", mmbCartBrdBkmk)
			crdValid = db.Create(&mmbCartBrdBkmk)
			err = crdValid.Error
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Create(&mmbCartBrdBkmk)", bcnmafiacommon.E001201044, bcnmafiacommon.E001201044Caus, bcnmafiacommon.E001201044Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Create(&mmbCartBrdBkmk)", bcnmafiacommon.E001201045, bcnmafiacommon.E001201045Caus, bcnmafiacommon.E001201045Msg, nil)
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		} else {
			// 이미 등록되어 있었다면
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg", bcnmafiacommon.E001201046, bcnmafiacommon.E001201046Caus, bcnmafiacommon.E001201046Msg, errors.New("이미 즐겨찾기 등록이 되어 있습니다."))
			return reply, false, enc.Code(), enc.Msg()
		}
	// 등록 해제
	case bcnmafiacart.FlagN:
		// 이전에 즐겨찾기 등록이 되어있지 않다면
		if len(mmbCartBrdBkmk.CartBrdRegId) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg", bcnmafiacommon.E001201047, bcnmafiacommon.E001201047Caus, bcnmafiacommon.E001201047Msg, errors.New("이전에 즐겨찾기 등록이 되어 있지 않았던 메뉴입니다."))
			return reply, false, enc.Code(), enc.Msg()
		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> Delete(&mmbCartBrdBkmk)", mmbCartBrdBkmk)
			crdValid = db.Limit(1).Find(&mmbCartBrdBkmk, &mmbCartBrdBkmk).Delete(&mmbCartBrdBkmk, &mmbCartBrdBkmk)
			err = crdValid.Error
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Delete(&mmbCartBrdBkmk)", bcnmafiacommon.E001201048, bcnmafiacommon.E001201048Caus, bcnmafiacommon.E001201048Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Delete(&mmbCartBrdBkmk)", bcnmafiacommon.E001201049, bcnmafiacommon.E001201049Caus, bcnmafiacommon.E001201049Msg, errors.New("회원의 카르텔 메뉴 즐겨찾기 삭제 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		}
	default:
	}

	return reply, true, "", ""
}

// CartIvtnMmbListInq : CART-05-001	카르텔  초대  회원  목록  조회
// @Summary : 친구 기준이 아닌 모든 회원을 기준으로 미가입자 + 탈퇴 및 강제탈퇴 회원이 목록으로 회신됨.
// @Description :
func CartIvtnMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartIvtnMmbListInqReq) (bmlmafiacart.CartIvtnMmbListInqReply, bool, string, string) {
	var (
		srvrTime  time.Time
		crdValid  *gorm.DB
		nonMmbsQ  *gorm.DB // 카르텔 비회원 조회 서브쿼리
		wtdBansQ  *gorm.DB // 카르텔 탈퇴 및 강제탈퇴 회원 조회 서브쿼리
		err       error
		enc       *utility.ErrNCode
		mmbList   []bmlmafiacart.MmbForCartIvtnMmbListInq
		reply     bmlmafiacart.CartIvtnMmbListInqReply
		cartNEnty bmlmafiacart.CartNEnty
		escStr    = bcnmafiacart.EscStr

		totListCnt  int64 // 목록 전체 수
		frndListCnt int64 // 친구 목록 수
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 맴버 여부 확인
	cartNEnty, enc = getCartNEntryWithCheckMember(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnMmbListInq --> getCartNEntry()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnMmbListInq --> cartNEnty", cartNEnty)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 카르텔 비회원 조회
	nonMmbsQ = db.Select(`mi.mmb_no 							MmbNo
								, nci.img_logic_path 				ProfNftCrdImgUrl
								, mi.nick 							Nick
								, if(mf.regdt is not null, ?, ?) 	FrndYn
								, if((mcfi.nrst_invdt is null or (mcfi.nrst_invdt is not null and ? > date_add(mcfi.nrst_invdt, interval 7 day))), ?, ?) IvtnPosbYn`,
		bcnmafiacart.FlagY, bcnmafiacart.FlagN, srvrTime, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		// 회원상태 정상, 정지, 휴면인 회원
		Table(`(select * from mmb_info where mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?) mi`,
			bcnmafiamem.Pinnumbersettupcompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nci
                		on nci.nft_crd_reg_id = mi.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1).
		Joins(`left join (select * from mmb_ntry_cart where cart_reg_id = ?) mnc
						on mnc.mmb_reg_id = mi.mmb_reg_id`, cartNEnty.CartRegId).
		Joins(`left join (select * from mmb_frnd where mmb_reg_id = ?) mf
						on mf.mmb_frnd_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_cart_frnd_ivtn where cart_reg_id = ? and ivtn_reg_mmb_reg_id = ?) mcfi
    					on mcfi.mmb_reg_id = mi.mmb_reg_id`, cartNEnty.CartRegId, pMmbInfo.MmbRegId).
		Where(`mnc.cart_reg_id is null and Nick like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	// 카르텔 탈퇴 및 강제탈퇴회원 조회 - 탈퇴 7일 체크는 가입초대시 하게됨.
	wtdBansQ = db.Select(`mi.mmb_no 							MmbNo
								, nci.img_logic_path 				ProfNftCrdImgUrl
								, mi.nick 							Nick
								, if(mf.regdt is not null, ?, ?) 	FrndYn
								, if((mcfi.nrst_invdt is null or (mcfi.nrst_invdt is not null and ? > date_add(mcfi.nrst_invdt, interval 7 day))), ?, ?) IvtnPosbYn`,
		bcnmafiacart.FlagY, bcnmafiacart.FlagN, srvrTime, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		// 회원상태 정상, 정지, 휴면인 회원
		Table(`(select * from mmb_info where mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?) mi`,
			bcnmafiamem.Pinnumbersettupcompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nci
                		on nci.nft_crd_reg_id = mi.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1).
		// 카르텔 탈퇴, 강제탉퇴
		Joins(`inner join (select * from mmb_ntry_cart where cart_reg_id = ? and (cart_ntry_st_cd = ? or cart_ntry_st_cd = ?)) mnc
						on mnc.mmb_reg_id = mi.mmb_reg_id`, cartNEnty.CartRegId, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		Joins(`left join (select * from mmb_frnd where mmb_reg_id = ?) mf
						on mf.mmb_frnd_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_cart_frnd_ivtn where cart_reg_id = ? and ivtn_reg_mmb_reg_id = ?) mcfi
    					on mcfi.mmb_reg_id = mi.mmb_reg_id`, cartNEnty.CartRegId, pMmbInfo.MmbRegId).
		Where(`Nick like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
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

// CartIvtnReq : CART-05-002	카르텔  초대  요청
// @Summary :
// @Description : 초대자는 초대대상자를 1주일에 한번만 초대 가능. 초대자는 초대대상이 다를 경우 날짜 제한없이 모두 초대 가능함. 가입대기인 회원은 초대 안됨. 초대 후 알림으로 메시지 전달됨.
func CartIvtnReq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartIvtnReqReq) (bmlmafiacart.CartIvtnReqReply, bool, string, string) {
	var (
		reply         bmlmafiacart.CartIvtnReqReply
		cartNEnty     bmlmafiacart.CartNEnty
		frndCartNEnty bmlmafiacart.CartNEnty // 초대 대상회원의 카르텔가입정보
		frndMmbInfo   bmlmafiamem.MmbInfo    // 초대 대상회원정보
		frndIvtn      dbmlmafiacart.MmbCartFrndIvtn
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
	cartNEnty, enc = getCartNEntryWithCheckMember(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> getCartNEntry()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> cartNEnty", cartNEnty)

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
	enc = checkSignUpStep(db, frndMmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, frndMmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> checkSignUpStep()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 초대자가 초대대상을 초대한 이력을 조회
	// 초대를 받은 회원
	frndIvtn.MmbRegId = frndMmbInfo.MmbRegId
	// 초대를 요청한 회원
	frndIvtn.IvtnRegMmbRegId = pMmbInfo.MmbRegId
	frndIvtn.CartRegId = cartNEnty.CartRegId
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

	// 초대할 회원의 카르텔 참여중 여부 및 정보 확인
	// 카르텔 맴버 여부 확인
	frndCartNEnty, enc = getCartNEntryWithCheckMember(db, frndMmbInfo, pRequest.CartNo)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> frndCartNEnty", frndCartNEnty)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartIvtnReq --> getCartNEntry()", enc.Msg(), frndCartNEnty.CartNtryStCd, len(frndCartNEnty.CartNtryStCd) < 1)

		// 초대할 대상 회원의 상태에 따른 오류 메시지 - getCartNEntryWithCheckMember의 오류 메시지는 요청자일 경우에 대한 메시지 내용이기에 맞지 않아 이곳에서 처리
		switch frndCartNEnty.CartNtryStCd {
		case bcnmafiacart.CartNtryStJoinReq:
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201124, bcnmafiacommon.E001201124Caus, bcnmafiacommon.E001201124Msg, nil)
		case bcnmafiacart.CartNtryStJoinReview:
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201125, bcnmafiacommon.E001201125Caus, bcnmafiacommon.E001201125Msg, nil)
		case bcnmafiacart.CartNtryStJoinReject:
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201126, bcnmafiacommon.E001201126Caus, bcnmafiacommon.E001201126Msg, nil)
		case bcnmafiacart.CartNtryStSuspended:
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201128, bcnmafiacommon.E001201128Caus, bcnmafiacommon.E001201128Msg, nil)
		case bcnmafiacart.CartNtryStWithdrawal:
			// 탈퇴 7일 경과하지 않았을 때
			if frndCartNEnty.Wtddt.Valid {
				if !nowIsAfterDays(db, frndCartNEnty.Wtddt.Time, 7) {
					enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201129, bcnmafiacommon.E001201129Caus,
						bcnmafiacommon.E001201129Msg, errors.New("탈퇴일 : "+frndCartNEnty.Wtddt.Time.String()+", "+getKoreanDateString(frndCartNEnty.Wtddt.Time)))
				}
			}
			// 탈퇴 7일 경과 후 재가입 가능 안내
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201131, bcnmafiacommon.E001201131Caus, bcnmafiacommon.E001201131Msg, errors.New("카르텔 탈퇴 7일 이후 회원"))
		case bcnmafiacart.CartNtryStBanned:
			// 탈퇴 7일 경과하지 않았을 때
			if frndCartNEnty.Wtddt.Valid {
				if !nowIsAfterDays(db, frndCartNEnty.Wtddt.Time, 7) {
					enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201130, bcnmafiacommon.E001201130Caus,
						bcnmafiacommon.E001201130Msg, errors.New("탈퇴일 : "+frndCartNEnty.Wtddt.Time.String()+", "+getKoreanDateString(frndCartNEnty.Wtddt.Time)))
				}
			}
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201131, bcnmafiacommon.E001201131Caus, bcnmafiacommon.E001201131Msg, errors.New("카르텔 강제탈퇴 7일 이후 회원"))
		case bcnmafiacart.CartNtryStJoined:
			enc = enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartNtrySt", bcnmafiacommon.E001201127, bcnmafiacommon.E001201127Caus, bcnmafiacommon.E001201127Msg, nil)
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
	frndIvtn.CartRegId = cartNEnty.CartRegId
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

	// 알림 : 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.CartNo = cartNEnty.CartNo
	pushMsgData.CartNm = cartNEnty.CartNm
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

// BrdListInq : CART-10-001 게시판 목록 조회
// @Summary :
// @Description :
func BrdListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdListInqReq) (bmlmafiacart.BrdListInqReply, bool, string, string) {
	var (
		reply       bmlmafiacart.BrdListInqReply
		cartNEnty   bmlmafiacart.CartNEnty
		cartBrdList []bmlmafiacart.BrdForBrdListInq
		brdNAuths   []bmlmafiacart.BrdNAuthForBrdListInq
		err         error
		enc         *utility.ErrNCode
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, enc = getCartNEntryWithCheckMember(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdListInq --> getCartNEntry()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdListInq --> cartNEnty", cartNEnty)

	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cart_brd.srt_seq ASC`)).
		Select(`cart_brd.brd_no 		BrdNo
					, cart_brd.brd_typ_cd 	BrdTypCd
					, cci.com_cd_nm 		BrdTypNm
					, cart_brd.brd_nm 		BrdNm
					, cba.cart_mmb_grd_cd 	CartMmbGrdCd
					, cba.reg             	RegYn
					, cba.inq             	InqYn
					, cba.chg             	ChgYn
					, cba.del             	DelYn
					, cba.mvg             	MvgYn
					, cba.admn_auth_yn    	AdmnAuthYn
					`).
		// 게시판 상태 : 사용중
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) cart_brd`, cartNEnty.CartRegId, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, cartNEnty.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from com_cd_info) cci
					on cci.com_cd = cart_brd.brd_typ_cd`).
		Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ?) mmb_ntry_cart
    				on mmb_ntry_cart.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mmb_ntry_cart.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join (select * from cart_brd_auth where cart_mmb_grd_cd = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, cartNEnty.CartMmbGrdCd).
		Find(&cartBrdList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdListInq --> Find(&cartBrdList)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	for _, v := range cartBrdList {
		brdNAuths = append(brdNAuths, bmlmafiacart.BrdNAuthForBrdListInq{
			BrdNo:    v.BrdNo,
			BrdTypCd: v.BrdTypCd,
			BrdTypNm: v.BrdTypNm,
			BrdNm:    v.BrdNm,
			BrdAuth: bmlmafiacart.BrdAuthForBrdListInq{
				CartMmbGrdCd: v.CartMmbGrdCd,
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
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForBrdListInq, 0)
	}

	return reply, true, "", ""
}

// BrdReg : CART-10-002 게시판 등록 요청
// @Summary :
// @Description :
func BrdReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdRegReq) (bmlmafiacart.BrdRegReply, bool, string, string) {
	var (
		reply            bmlmafiacart.BrdRegReply
		cartNEnty        bmlmafiacart.CartNEnty
		cart             dbmlmafiacart.Cart
		cartBrd          dbmlmafiacart.CartBrd
		cartBrdAuth      dbmlmafiacart.CartBrdAuth
		cartBrdAuths     []dbmlmafiacart.CartBrdAuth
		cartBaseBrdAuths []dbmlmafiacart.CartBaseBrdAuthSettp
		cartBaseBrd      dbmlmafiacart.CartBaseBrd

		tx       *gorm.DB
		crdValid *gorm.DB

		err, txErr error
		enc        *utility.ErrNCode
		brdCount   int64
	)

	pRequest.BrdRlseYn = strings.ToUpper(pRequest.BrdRlseYn)

	// 카르텔 관리자(보스, 언더보스) 여부 확인
	cartNEnty, enc = /*CART-10-002 게시판 등록 요청*/ getCartNEntryWithCheckBrdAdm(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> getCartNEntryWithCheckBrdAdm()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> cartNEnty", cartNEnty)

	// 카르텔 번호로 등록아이디 찾기
	cart.CartNo = pRequest.CartNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Find(&cart)", cart)
	err = db.Limit(1).Find(&cart, &cart).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cart)", bcnmafiacommon.E001201030, bcnmafiacommon.E001201030Caus, bcnmafiacommon.E001201030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Find(&cart)", cart)

	// 카르텔의 게시판 개수
	err = db.Model(&cart).Count(&brdCount).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Count(&brdCount)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> brdCount", brdCount)

	// 기본 게시판 설정 정보
	err = db.Model(&cartBaseBrd).Limit(1).Find(&cartBaseBrd).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartBaseBrd)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Find(&cartBaseBrd)", cartBaseBrd)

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

	// 게시판 정보
	cartBrd.CartBrdRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdCarBrd, bcnmafiacart.SuffixRegIdCarBrd) //카르텔게시판등록ID
	cartBrd.CartRegId = cart.CartRegId                                                                       //카르텔등록ID
	cartBrd.BrdTypCd = bcnmafiacart.CartBrdTypeNormal                                                        //게시판유형코드
	cartBrd.BrdNm = pRequest.BrdNm                                                                           //게시판명
	cartBrd.BrdNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)              //게시판번호
	cartBrd.BrdStCd = bcnmafiacart.CartBrdUsing                                                              //게시판상태코드
	cartBrd.ApndImgFileCnt = cartBaseBrd.ApndImgFileCnt                                                      //첨부이미지파일수
	cartBrd.ApndVideoFileCnt = cartBaseBrd.ApndVideoFileCnt                                                  //첨부동영상파일수
	cartBrd.SrtSeq = brdCount + 1                                                                            //정렬순서 - 해당 카르텔 게시판의 수를 1만큼 증가시켜 등록함
	if !(strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> pRequest.BrdRlseYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.BrdRlseYn : "+pRequest.BrdRlseYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	cartBrd.RlseYn = pRequest.BrdRlseYn //공개여부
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

	// 개별권한 --> 전체권한 --> 기본권한 의 우선순위로 적용 - 풀어서 말하자면 개별권한이 있다면 개별권한이 가장 우선순위가 되어 적용됨. 개별, 전체 권한이 없으면 기본권한설정이 적용됨
	// 요청에 개별 권한이 있다면
	if len(pRequest.BrdAuth) > 0 {
		for _, v := range pRequest.BrdAuth {
			cartBrdAuth.InitCartBrdAuth()
			cartBrdAuth.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
			cartBrdAuth.CartMmbGrdCd = v.CartMmbGrdCd
			// 보스는 무조건 Y
			if strings.Compare(v.CartMmbGrdCd, bcnmafiacart.CartMmbLvBoss) == 0 {
				cartBrdAuth.Reg = bcnmafiacart.FlagY
				cartBrdAuth.Inq = bcnmafiacart.FlagY
				cartBrdAuth.Chg = bcnmafiacart.FlagY
				cartBrdAuth.Del = bcnmafiacart.FlagY
				cartBrdAuth.Mvg = bcnmafiacart.FlagY
				cartBrdAuth.AdmnAuthYn = bcnmafiacart.FlagY
			} else {
				// 공개설정이 공개로 되어 있다면 모든 회원의 읽기 권한이 무조건 Y여야 함을 검사
				if strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 {
					// 카르텔 등급체계 변경으로 인하여 "갱스터, 카포"의 경우 권한 검사를 제외함.
					// TODO : 갱스터, 카포 등급 부활시 이 부분 해결되어야 함.
					if !(strings.Compare(v.CartMmbGrdCd, bcnmafiacart.CartMmbLvGangster) == 0 ||
						strings.Compare(v.CartMmbGrdCd, bcnmafiacart.CartMmbLvCapo) == 0) {
						if strings.Compare(v.InqYn, bcnmafiacart.FlagN) == 0 {
							enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> brdAuth.InqYn", bcnmafiacommon.E001201120, bcnmafiacommon.E001201120Caus, bcnmafiacommon.E001201120Msg, nil)
							return reply, false, enc.Code(), enc.Msg()
						}
					}
				}
				// 언더보스의 게시판 관리 권한이 설정되어 있을 경우 조회, 삭제 기능은 필수로 설정되어야 함을 체크. 삭제 기능 체크가 안되어 있는 경우 게시판 관리 설정이 되어 있는 경우 삭제를 할 수 있는 건지 없는 것인지 모호해짐
				if strings.Compare(v.CartMmbGrdCd, bcnmafiacart.CartMmbLvBoss) == 0 {
					// 관리자 권한이 Y 인 경우
					if strings.Compare(v.AdmnAuthYn, bcnmafiacart.FlagY) == 0 {
						// 조회, 삭제 기능이 N 이면 오류
						if strings.Compare(v.InqYn, bcnmafiacart.FlagN) == 0 ||
							strings.Compare(v.DelYn, bcnmafiacart.FlagN) == 0 {
							enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> brdAuth.InqYn", bcnmafiacommon.E001201123, bcnmafiacommon.E001201123Caus, bcnmafiacommon.E001201123Msg, nil)
							return reply, false, enc.Code(), enc.Msg()
						}
					}
				}
				cartBrdAuth.Reg = strings.ToUpper(v.RegYn)             //등록
				cartBrdAuth.Inq = strings.ToUpper(v.InqYn)             //조회
				cartBrdAuth.Chg = strings.ToUpper(v.ChgYn)             //수정
				cartBrdAuth.Del = strings.ToUpper(v.DelYn)             //삭제
				cartBrdAuth.Mvg = strings.ToUpper(v.MvgYn)             //이동
				cartBrdAuth.AdmnAuthYn = strings.ToUpper(v.AdmnAuthYn) //관리자권한여부
			}
			cartBrdAuths = append(cartBrdAuths, cartBrdAuth)
		}
	} else {
		// 기본 게시판 권한 설정 정보
		err = tx.Model(&cartBaseBrdAuths).Scan(&cartBaseBrdAuths).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Scan(&cartBaseBrdAuths)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Scan(&cartBaseBrdAuths)", cartBaseBrdAuths)

		for _, v := range cartBaseBrdAuths {
			cartBrdAuth.InitCartBrdAuth()
			cartBrdAuth.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
			// 기본 권한 설정 후 하단에서 개별등급권한 또는 전체권한으로 덮어씌움
			cartBrdAuth.CartMmbGrdCd = v.CartMmbGrdCd
			cartBrdAuth.Reg = v.Reg               //등록
			cartBrdAuth.Inq = v.Inq               //조회
			cartBrdAuth.Chg = v.Chg               //수정
			cartBrdAuth.Del = v.Del               //삭제
			cartBrdAuth.Mvg = v.Mvg               //이동
			cartBrdAuth.AdmnAuthYn = v.AdmnAuthYn //관리자권한여부

			cartBrdAuths = append(cartBrdAuths, cartBrdAuth)
		}
	}

	// 게시판 권한 한번에 생성
	crdValid = tx.Create(&cartBrdAuths)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Create(&cartBrdAuths)", cartBrdAuths)
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Create(&cartBrdAuths)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != int64(len(cartBrdAuths)) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Create(&cartBrdAuths)", cartBrdAuths)
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Create(&cartBrdAuths)", bcnmafiacommon.E001201058, bcnmafiacommon.E001201058Caus, bcnmafiacommon.E001201058Msg, errors.New("게시판의 권한 정책 등록 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// BrdChg : CART-10-003 게시판 수정 오청
// @Summary :
// @Description :
func BrdChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdChgReq) (bmlmafiacart.BrdChgReply, bool, string, string) {
	var (
		reply            bmlmafiacart.BrdChgReply
		cartNBrdNEnty    bmlmafiacart.CartNBrdNEnty
		cartBrd          dbmlmafiacart.CartBrd
		cartBrdAuth      dbmlmafiacart.CartBrdAuth
		cartBrdAuths     []dbmlmafiacart.CartBrdAuth
		cartBaseBrdAuths []dbmlmafiacart.CartBaseBrdAuthSettp

		tx       *gorm.DB
		crdValid *gorm.DB

		err, txErr error
		enc        *utility.ErrNCode
	)

	pRequest.BrdRlseYn = strings.ToUpper(pRequest.BrdRlseYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-10-003 게시판 수정 오청*/ getCartNBrdNEntryAfterCheckBrdAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> cartNBrdNEnty", cartNBrdNEnty)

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

	// 게시판 정보에 업데이트 할 사항이 있을 때만 업데이트
	if strings.Compare(cartNBrdNEnty.BrdNm, pRequest.BrdNm) != 0 || strings.Compare(cartNBrdNEnty.RlseYn, pRequest.BrdRlseYn) != 0 {
		// 게시판 정보
		cartBrd.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
		cartBrd.CartRegId = cartNBrdNEnty.CartRegId
		cartBrd.BrdTypCd = cartNBrdNEnty.BrdTypCd
		cartBrd.BrdNo = cartNBrdNEnty.BrdNo
		cartBrd.BrdNm = pRequest.BrdNm //게시판명
		cartBrd.BrdStCd = cartNBrdNEnty.BrdStCd
		cartBrd.ApndImgFileCnt = cartNBrdNEnty.ApndImgFileCnt
		cartBrd.ApndVideoFileCnt = cartNBrdNEnty.ApndVideoFileCnt
		cartBrd.SrtSeq = cartNBrdNEnty.SrtSeq
		if !(strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagN) == 0) {
			enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> pRequest.BrdRlseYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.BrdRlseYn : "+pRequest.BrdRlseYn))
			return reply, false, enc.Code(), enc.Msg()
		}
		cartBrd.RlseYn = pRequest.BrdRlseYn //공개여부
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

	// 요청에 개별 권한이 있다면
	if len(pRequest.BrdAuth) > 0 {
		for _, v := range pRequest.BrdAuth {
			cartBrdAuth.InitCartBrdAuth()
			cartBrdAuth.CartBrdRegId = cartNBrdNEnty.CartBrdRegId //카르텔게시판등록ID
			cartBrdAuth.CartMmbGrdCd = v.CartMmbGrdCd
			// 보스는 무조건 Y
			if strings.Compare(v.CartMmbGrdCd, bcnmafiacart.CartMmbLvBoss) == 0 {
				cartBrdAuth.Reg = bcnmafiacart.FlagY
				cartBrdAuth.Inq = bcnmafiacart.FlagY
				cartBrdAuth.Chg = bcnmafiacart.FlagY
				cartBrdAuth.Del = bcnmafiacart.FlagY
				cartBrdAuth.Mvg = bcnmafiacart.FlagY
				cartBrdAuth.AdmnAuthYn = bcnmafiacart.FlagY
			} else {
				// 공개설정이 공개로 되어 있다면 모든 회원의 읽기 권한이 무조건 Y여야 함을 검사
				if strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 {
					// 카르텔 등급체계 변경으로 인하여 "갱스터, 카포"의 경우 권한 검사를 제외함.
					// TODO : 갱스터, 카포 등급 부활시 이 부분 해결되어야 함.
					if !(strings.Compare(v.CartMmbGrdCd, bcnmafiacart.CartMmbLvGangster) == 0 ||
						strings.Compare(v.CartMmbGrdCd, bcnmafiacart.CartMmbLvCapo) == 0) {
						if strings.Compare(v.InqYn, bcnmafiacart.FlagN) == 0 {
							enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> v.InqYn", bcnmafiacommon.E001201120, bcnmafiacommon.E001201120Caus, bcnmafiacommon.E001201120Msg, nil)
							return reply, false, enc.Code(), enc.Msg()
						}
					}
				}
				// 언더보스의 게시판 관리 권한이 설정되어 있을 경우 조회, 삭제 기능은 필수로 설정되어야 함을 체크. 삭제 기능 체크가 안되어 있는 경우 게시판 관리 설정이 되어 있는 경우 삭제를 할 수 있는 건지 없는 것인지 모호해짐
				if strings.Compare(v.CartMmbGrdCd, bcnmafiacart.CartMmbLvBoss) == 0 {
					// 관리자 권한이 Y 인 경우
					if strings.Compare(v.AdmnAuthYn, bcnmafiacart.FlagY) == 0 {
						// 조회, 삭제 기능이 N 이면 오류
						if strings.Compare(v.InqYn, bcnmafiacart.FlagN) == 0 ||
							strings.Compare(v.DelYn, bcnmafiacart.FlagN) == 0 {
							enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> brdAuth.InqYn", bcnmafiacommon.E001201123, bcnmafiacommon.E001201123Caus, bcnmafiacommon.E001201123Msg, nil)
							return reply, false, enc.Code(), enc.Msg()
						}
					}
				}
				cartBrdAuth.Reg = strings.ToUpper(v.RegYn) //등록
				cartBrdAuth.Inq = strings.ToUpper(v.InqYn) //조회
				cartBrdAuth.Chg = strings.ToUpper(v.ChgYn) //수정
				cartBrdAuth.Del = strings.ToUpper(v.DelYn) //삭제
				cartBrdAuth.Mvg = strings.ToUpper(v.MvgYn) //이동
			}
			cartBrdAuth.AdmnAuthYn = strings.ToUpper(v.AdmnAuthYn) //관리자권한여부

			crdValid = tx.Updates(&cartBrdAuth)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> Updates(&cartBrdAuth)", cartBrdAuths)
				enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> Create(&cartBrdAuths)", bcnmafiacommon.E001201059, bcnmafiacommon.E001201059Caus, bcnmafiacommon.E001201059Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> Updates(&cartBrdAuth) 정보 동일")
			}
			crdValid = nil
		}
	} else {
		// 기본 게시판 권한 설정 정보
		err = tx.Model(&cartBaseBrdAuths).Scan(&cartBaseBrdAuths).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> Scan(&cartBaseBrdAuths)", bcnmafiacommon.E001201059, bcnmafiacommon.E001201059Caus, bcnmafiacommon.E001201059Msg, errors.New("기본 게시판 권한 설정 정보 조회 오류"))
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> len(cartBaseBrdAuths)", len(cartBaseBrdAuths))

		// 기본권한 설정
		for _, v := range cartBaseBrdAuths {
			cartBrdAuth.InitCartBrdAuth()
			cartBrdAuth.CartBrdRegId = cartNBrdNEnty.CartBrdRegId //카르텔게시판등록ID
			// 기본 권한 설정 후 하단에서 개별등급권한 또는 전체권한으로 덮어씌움
			cartBrdAuth.CartMmbGrdCd = v.CartMmbGrdCd
			cartBrdAuth.Reg = v.Reg               //등록
			cartBrdAuth.Inq = v.Inq               //조회
			cartBrdAuth.Chg = v.Chg               //수정
			cartBrdAuth.Del = v.Del               //삭제
			cartBrdAuth.Mvg = v.Mvg               //이동
			cartBrdAuth.AdmnAuthYn = v.AdmnAuthYn //관리자권한여부

			crdValid = tx.Updates(&cartBrdAuth)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> Updates(&cartBrdAuth)", cartBrdAuths)
				enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> Create(&cartBrdAuths)", bcnmafiacommon.E001201059, bcnmafiacommon.E001201059Caus, bcnmafiacommon.E001201059Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> Updates(&cartBrdAuth) 정보 동일")
			}
			crdValid = nil
		}
	}

	return reply, true, "", ""
}

// BrdDel : CART-10-004 게시판 삭제 오청
// @Summary :
// @Description :
func BrdDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdDelReq) (bmlmafiacart.BrdDelReply, bool, string, string) {
	var (
		reply         bmlmafiacart.BrdDelReply
		cartBrd       dbmlmafiacart.CartBrd
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		err           error
		enc           *utility.ErrNCode

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-10-004 게시판 삭제 오청*/ getCartNBrdNEntryAfterCheckBrdAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdDel --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdDel --> cartNBrdNEnty", cartNBrdNEnty)

	if len(cartNBrdNEnty.CartBrdRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel", bcnmafiacommon.E001201061, bcnmafiacommon.E001201061Caus, bcnmafiacommon.E001201061Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 공지사항, 한줄응원 게시판 삭제 불가능
	if strings.Compare(cartNBrdNEnty.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) == 0 || strings.Compare(cartNBrdNEnty.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel --> Compare()", bcnmafiacommon.E001201116, bcnmafiacommon.E001201116Caus, bcnmafiacommon.E001201116Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청자가 게시판의 권한자인지 확인
	if strings.Compare(cartNBrdNEnty.AdmnAuthYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel --> Compare()", bcnmafiacommon.E001201025, bcnmafiacommon.E001201025Caus, bcnmafiacommon.E001201025Msg, errors.New("게시판 삭제 권한이 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시판 조회
	cartBrd.CartRegId = cartNBrdNEnty.CartRegId
	cartBrd.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartBrd.BrdNo = pRequest.BrdNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdDel --> cartBrd", cartBrd)
	err = db.Limit(1).Find(&cartBrd, &cartBrd).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdDel --> Find(&cartBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdDel --> Find(&cartBrd)", cartBrd)

	// 동일값이어서 업데이트가 안 될 오류를 미리 체크
	if strings.Compare(cartBrd.BrdStCd, bcnmafiacart.CartBrdUnused) == 0 {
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

// BrdAuthPlcyInq : CART-10-005	게시판  권한  정책  조회
// @Summary :
// @Description :
func BrdAuthPlcyInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdAuthPlcyInqReq) (bmlmafiacart.BrdAuthPlcyInqReply, bool, string, string) {
	var (
		reply         bmlmafiacart.BrdAuthPlcyInqReply
		brdsAuth      []bmlmafiacart.BrdAuthForBrdAuthPlcyInq
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartBrdAuth   dbmlmafiacart.CartBrdAuth
		err           error
		enc           *utility.ErrNCode
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-10-005	게시판  권한  정책  조회*/ getCartNBrdNEntryAfterCheckBrdAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdAuthPlcyInq --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdAuthPlcyInq --> cartNBrdNEnty", cartNBrdNEnty)

	cartBrdAuth.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdAuthPlcyInq --> Scan(&brdsAuth) cartBrdAuth", cartBrdAuth)
	err = db.Select(`cart_brd_auth.cart_mmb_grd_cd 	CartMmbGrdCd
						, cart_brd_auth.reg 				RegYn
						, cart_brd_auth.inq 				InqYn
						, cart_brd_auth.chg 				ChgYn
						, cart_brd_auth.del 				DelYn
						, cart_brd_auth.mvg 				MvgYn
						, cart_brd_auth.admn_auth_yn 		AdmnAuthYn
						`).
		Model(&cartBrdAuth).
		Scan(&brdsAuth).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdAuthPlcyInq --> Scan(&brdsAuth)", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdAuthPlcyInq --> Scan(&brdsAuth) cartBrdAuth", cartBrdAuth)

	reply.BrdAuth = brdsAuth

	if len(reply.BrdAuth) < 1 || reply.BrdAuth == nil {
		reply.BrdAuth = make([]bmlmafiacart.BrdAuthForBrdAuthPlcyInq, 0)
	}

	return reply, true, "", ""
}

// BrdListIdxChg : CART-10-006	게시판 목록 순번 수정 요청
// @Summary :
// @Description :
func BrdListIdxChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdListIdxChgReq) (bmlmafiacart.BrdListIdxChgReply, bool, string, string) {
	var (
		reply      bmlmafiacart.BrdListIdxChgReply
		cartBrd    dbmlmafiacart.CartBrd
		cartBrds   []dbmlmafiacart.CartBrd
		cartNEnty  bmlmafiacart.CartNEnty
		err, txErr error
		enc        *utility.ErrNCode

		crdValid *gorm.DB
		tx       *gorm.DB
	)

	// 카르텔 관리자(보스, 언더보스) 여부 확인
	cartNEnty, enc = /*CART-10-006	게시판 목록 순번 수정 요청*/ getCartNEntryWithCheckBrdAdm(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdListIdxChg --> getCartNEntryWithCheckBrdAdm()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdListIdxChg --> cartNEnty", cartNEnty)

	// 요청자가 게시판의 권한자인지 확인
	if strings.Compare(cartNEnty.AdmnAuthYn, bcnmafiacart.FlagN) == 0 {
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
			}
		}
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

	// 게시판 목록 다시 조회하여 응답메시지 생성
	crdValid = tx.Select(`cart_brd.brd_no	BrdNo
							, cart_brd.brd_nm		BrdNm
							, cart_brd.brd_typ_cd	BrdTypCd
							, cart_brd.srt_seq		SrtSeq
							`).
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cart_brd on cart_brd.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		Order(`cart_brd.srt_seq`)
	err = crdValid.Find(&reply.BrdList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdListIdxChg --> Compare()", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, errors.New("카르텔의 게시판 목록 조회 오류"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	reply.CartNo = pRequest.CartNo

	return reply, true, "", ""
}

// BrdActvStSettp : 게시판활성상태설정
// @Summary : MAF_102 종모양 이미지 on/off
// @Description : 친구가 새글작성시 알림
func BrdActvStSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdActvStSettpReqInfo) (bool, string, string) {

	//// 요청으로 들어온 알림여부 값 체크
	//if strings.Compare(notcYn, "Y") != 0 && strings.Compare(notcYn, "N") != 0 {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "notcYn-->Compare", "'notcYn' is not Y or N")
	//	return false, bcnmafiacommon.E000700005, bcnmafiacommon.E000700005Msg
	//}
	if strings.Compare(pRequest.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) != 0 && strings.Compare(pRequest.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "BrdActvStSettp-->BrdTypCd-->Compare")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001201151)
		return false, bcnmafiacommon.E001201151, bcnmafiacommon.E001201151Msg
	}

	// 게시판 활성 상태 업데이트
	d1 := db.Table(`cart_brd`).Where(`brd_no = ? AND brd_typ_cd = ? AND cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)`, pRequest.BrdNo, pRequest.BrdTypCd, pRequest.CartNo)
	err := d1.Update(`brd_st_cd`, pRequest.BrdStCd).Error
	// 에러
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "BrdActvStSettp-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001201152, err.Error())
		return false, bcnmafiacommon.E001201152, bcnmafiacommon.E001201152Msg
	}

	return true, "", ""
}

// PostComentListInq : CART-15-001	댓글  목록  조회
// @Summary : 댓글과 그의 대댓글이 연이어서 나오도록 정렬. 이 때 댓글은 시간역순이며, 대댓글들은 시간순.
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentListInqReq) (bmlmafiacart.PostComentListInqReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostComentListInqReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		comments      []bmlmafiacart.ComentForPostComentListInq
		postComent    dbmlmafiacart.PostComent
		err           error
		enc           *utility.ErrNCode
		subQFrom      *gorm.DB
		subQParent    *gorm.DB
		subQChild     *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-15-001	댓글  목록  조회*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentListInq --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentListInq --> cartNBrdNEnty", cartNBrdNEnty)

	subQFrom = db.Select(`post_coment.coment_no      ComentNo
							, post_coment.coment_reg_id
							, post_coment.prts_coment_reg_id
							, pc.coment_no               			UprComentNo
							, mmb_info.mmb_no            			ComentMmbNo
							, mmb_info.mmb_st_cd					ComentMmbStCd
							, mmb_info.nick              			ComentMmbNick
							, post_coment.coment_lvl     			ComentLvl
							, nft_crd_img.img_logic_path 			ComentMmbProfNftCrdImgUrl
							, if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
							, if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
							, post_coment.del_yn 		  			ComentDelYn
							, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
							, post_coment.regdt          			Regdt
							`).
		Model(&postComent).
		Joins(`left join post_coment pc
					on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 					on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    				on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`)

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

	if pRequest.PageNo == 0 {
		pRequest.PageNo = 1
	}
	switch {
	case pRequest.Pagerecnum > bcnmafiacommon.MaxPaginateListCnt:
		pRequest.Pagerecnum = bcnmafiacommon.MaxPaginateListCnt
	case pRequest.Pagerecnum <= 0:
		pRequest.Pagerecnum = bcnmafiacommon.DfltListCnt
	}
	offset := (pRequest.PageNo - 1) * pRequest.Pagerecnum

	err = db.Raw(`with recursive cte (ComentNo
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
				) select * from cte order by ordstr, ComentLvl, Regdt limit ? offset ?`, subQParent, subQChild, pRequest.Pagerecnum, offset).
		Scan(&comments).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentListInq --> Scan(&comments)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.ComentList = comments

	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForPostComentListInq, 0)
	}

	return reply, true, "", ""
}

// PostComentReg : CART-15-002	댓글  등록  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentRegReq) (bmlmafiacart.PostComentRegReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostComentRegReply
		postNBlk      bmlmafiacart.PostNBlk
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		comment       dbmlmafiacart.PostComent
		uprComment    dbmlmafiacart.PostComent
		post          dbmlmafiacart.CartPost
		srvrTime      time.Time
		err, txErr    error
		enc           *utility.ErrNCode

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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-15-002	댓글  등록  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> cartNBrdNEnty", cartNBrdNEnty)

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
						, mnc.cart_ntry_st_cd		CartNtryStCd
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
		Joins(`inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_reg_id = c.cart_reg_id`).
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
	if enc = getErrorMsgForCartPostSt(pMmbInfo, postNBlk.CartPostRegId, postNBlk.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> getErrorMsgForCartPostSt()", enc.Error())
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
	comment.Coment, enc = getValidTrimComment(pMmbInfo, pRequest.Coment)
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
	post.Title = &sql.NullString{String: postNBlk.Title, Valid: true}
	post.Ctt = postNBlk.Ctt
	post.PostStCd = postNBlk.PostStCd
	post.FileApndYn = postNBlk.FileApndYn
	post.VotYn = postNBlk.VotYn
	post.FileTotCnt = postNBlk.FileTotCnt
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
	if getJoinedYNCart(postNBlk.CartNtryStCd) {
		// 알림 : 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
		pushMsgData.CartNm = postNBlk.CartNm
		pushMsgData.BrdNm = postNBlk.BrdNm
		pushMsgData.BltnatclTitle = getPushTitle(post.Title.String, post.Ctt)
		pushMsgData.WrtrNick = pMmbInfo.Nick
		pushMsgData.CartNo = pRequest.CartNo
		pushMsgData.BrdNo = pRequest.BrdNo
		pushMsgData.BrdTypCd = cartNBrdNEnty.BrdTypCd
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> getJoinedYNCart(postNBlk.CartNtryStCd)", "해당 게시물의 작성자가 참여중인 카르텔 회원이 아니므로 알림 발송하지 않음")
	}

	return reply, true, "", ""
}

// PostComentChg : CART-15-003	댓글  수정  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentChgReq) (bmlmafiacart.PostComentChgReply, bool, string, string) {
	var (
		reply           bmlmafiacart.PostComentChgReply
		cartNBrdNEnty   bmlmafiacart.CartNBrdNEnty
		comment         dbmlmafiacart.PostComent
		post            dbmlmafiacart.CartPost
		srvrTime        time.Time
		err             error
		enc             *utility.ErrNCode
		prtsComentRegId string

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-15-003	댓글  수정  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> cartNBrdNEnty", cartNBrdNEnty)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	post.BltnNo = pRequest.BltnNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> Find(&post)", post)
	err = db.
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
		Limit(1).Find(&post, &post).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentChg --> Find(&post)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> Find(&post)", post)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, post.CartPostRegId, post.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> getErrorMsgForCartPostSt()", enc.Error())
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

	comment.Coment, enc = getValidTrimComment(pMmbInfo, pRequest.Coment)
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

// PostComentDel : CART-15-004	댓글  삭제  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentDelReq) (bmlmafiacart.PostComentDelReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostComentDelReply
		commentInfo   bmlmafiacart.CommentInfoForPostComentDel
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		postComment   dbmlmafiacart.PostComent
		post          dbmlmafiacart.CartPost
		srvrTime      time.Time
		err, txErr    error
		enc           *utility.ErrNCode

		tx       *gorm.DB
		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-15-004	댓글  삭제  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> cartNBrdNEnty", cartNBrdNEnty)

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
						, mnc.cart_mmb_grd_cd
						`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, pRequest.BltnNo).
		Joins(`inner join (select * from post_coment where coment_no = ?) pc
					on pc.cart_post_reg_id = cp.cart_post_reg_id`, pRequest.ComentNo).
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId). // 요청자의 회원등록아이디 - 관리자 권한 확인용
		Scan(&commentInfo).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Scan(&commentInfo)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> Scan(&commentInfo)", commentInfo)

	if len(commentInfo.ComentRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Scan(&commentInfo)", bcnmafiacommon.E001201070, bcnmafiacommon.E001201070Caus, bcnmafiacommon.E001201070Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	if strings.Compare(commentInfo.DelYn, bcnmafiacart.FlagY) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentDel --> Scan(&commentInfo)", bcnmafiacommon.E001201071, bcnmafiacommon.E001201071Caus, bcnmafiacommon.E001201071Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청자 본인의 댓글이 아니면 삭제 불가
	if !(strings.Compare(commentInfo.MmbRegId, pMmbInfo.MmbRegId) == 0) {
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
	postComment.ComentRegId = commentInfo.ComentRegId
	postComment.ComentNo = commentInfo.ComentNo
	postComment.PrtsComentRegId = commentInfo.PrtsComentRegId
	postComment.CartPostRegId = commentInfo.CartPostRegId
	postComment.ComentLvl = commentInfo.ComentLvl
	postComment.MmbRegId = commentInfo.MmbRegId
	postComment.Coment = commentInfo.Coment
	postComment.DelYn = bcnmafiacart.FlagY
	postComment.Regdt = commentInfo.Regdt
	postComment.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	postComment.ComentImgUrl = commentInfo.ComentImgUrl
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
	post.CartPostRegId = commentInfo.CartPostRegId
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
	post.CartPostRegId = commentInfo.CartPostRegId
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

// PostComentDcl : CART-15-005	댓글  신고  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func PostComentDcl(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentDclReq) (bmlmafiacart.PostComentDclReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostComentDclReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		commentDcl    dbmlmafiacart.MmbPostComentDcl
		comment       dbmlmafiacart.PostComent
		srvrTime      time.Time
		err           error
		enc           *utility.ErrNCode

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-15-005	댓글  신고  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDcl --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDcl --> cartNBrdNEnty", cartNBrdNEnty)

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

// PostComentInfoInq : CART-15-006	댓글 정보 조회
// @Summary :
// @Description :
func PostComentInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentInfoInqReq) (bmlmafiacart.PostComentInfoInqReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostComentInfoInqReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		post          dbmlmafiacart.CartPost
		err           error
		enc           *utility.ErrNCode
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-15-006	댓글 정보 조회*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentInfoInq --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentInfoInq --> cartNBrdNEnty", cartNBrdNEnty)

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
	if enc = getErrorMsgForCartPostSt(pMmbInfo, post.CartPostRegId, post.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentInfoInq --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	err = db.Select(`post_coment.coment_no 									ComentNo
						, pc.coment_no 												UprComentNo
						, mmb_info.mmb_no 											ComentMmbNo
						, mmb_info.mmb_st_cd 										ComentMmbStCd
						, mmb_info.nick 											ComentMmbNick
						, post_coment.coment_lvl 									ComentLvl
						, post_coment.coment 										Coment
						, nft_crd_img.img_logic_path 								ComentMmbProfNftCrdImgUrl
						, post_coment.coment_img_url 								ComentImgUrl
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 	BlkMmbYn
						, post_coment.regdt 										Regdt
						`).
		Table(`(select * from post_coment where coment_no = ?) post_coment`, pRequest.ComentNo).
		Joins(`left join post_coment pc
					on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 					on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    				on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_ntry_cart
					on cart_brd.cart_reg_id = mmb_ntry_cart.cart_reg_id
					and mmb_ntry_cart.mmb_reg_id = post_coment.mmb_reg_id`).
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_ntry_cart.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Limit(1).Find(&reply).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentInfoInq --> Find(&reply)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 차단회원의 게시물은 조회 불가
	if strings.Compare(reply.BlkMmbYn, bcnmafiacart.FlagY) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentInfoInq --> Compare()", bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// PostSymptyRegChg : CART-16-001	공감  등록/수정  요청
// @Summary :
// @Description :
func PostSymptyRegChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostSymptyRegChgReq) (bmlmafiacart.PostSymptyRegChgReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostSymptyRegChgReply
		postNBlk      bmlmafiacart.PostNBlk
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		sympty        dbmlmafiacart.MmbPostSympty
		srvrTime      time.Time
		err           error
		enc           *utility.ErrNCode

		crdValid *gorm.DB

		pushMsgData    bmlmafiacommon.PushMsgAL00100008
		pushMsgReqInfo map[string]string
		resultFlag     bool
		errCd, errMsg  string
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-16-001	공감  등록/수정  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> cartNBrdNEnty", cartNBrdNEnty)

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
	if enc = getErrorMsgForCartPostSt(pMmbInfo, postNBlk.CartPostRegId, postNBlk.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> getErrorMsgForCartPostSt()", enc.Error())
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
			if getJoinedYNCart(postNBlk.CartNtryStCd) {
				// 알림 : 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
				pushMsgData.CartNm = postNBlk.CartNm
				pushMsgData.BrdNm = postNBlk.BrdNm
				pushMsgData.BltnatclTitle = getPushTitle(postNBlk.Title, postNBlk.Ctt)
				pushMsgData.WrtrNick = pMmbInfo.Nick
				pushMsgData.CartNo = pRequest.CartNo
				pushMsgData.BrdNo = pRequest.BrdNo
				pushMsgData.BrdTypCd = cartNBrdNEnty.BrdTypCd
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
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> getJoinedYNCart(postNBlk.CartNtryStCd)", "해당 게시물의 작성자가 참여중인 카르텔 회원이 아니므로 알림 발송하지 않음")
			}
		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> getJoinedYNCart(postNBlk.CartNtryStCd)", "자신의 글에는 알림 발송하지 않음")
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

// PostSymptyInq : CART-16-002	공감  목록  조회
// @Summary :
// @Description :
func PostSymptyInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostSymptyInqReq) (bmlmafiacart.PostSymptyInqReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostSymptyInqReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		symptyList    []bmlmafiacart.SymptyForPostSymptyInq
		err           error
		enc           *utility.ErrNCode
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-16-002	공감  목록  조회*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyInq --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyInq --> cartNBrdNEnty", cartNBrdNEnty)

	err = db.Select(`mi.mmb_no                MmbNo
						 , nci.img_logic_path     MmbProfNftCrdImgUrl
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
		Joins(`left join nft_crd_img nci
					on nci.nft_crd_reg_id = mi.prof_nft_crd_reg_id`).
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

// RegBrdInq : CART-17-001	등록용  게시판  목록  조회
// @Summary :
// @Description : 관리자 권한이 있는 경우에만 조회 가능
func RegBrdInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.RegBrdInqReq) (bmlmafiacart.RegBrdInqReply, bool, string, string) {
	var (
		reply     bmlmafiacart.RegBrdInqReply
		cartNEnty bmlmafiacart.CartNEnty
		brds      []bmlmafiacart.BrdForRegBrdInq
		err       error
		enc       *utility.ErrNCode
	)

	// 카르텔 관리자(보스, 언더보스) 여부 확인
	cartNEnty, enc = /*CART-17-001	등록용  게시판  목록  조회*/ getCartNEntryWithCheckBrdAdm(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "RegBrdInq --> getCartNEntryWithCheckBrdAdm()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "RegBrdInq --> cartNEnty", cartNEnty)

	// 게시판 상태코드가 '등록'인 게시판 목록을 조회
	err = db.Select(`cart_brd.brd_no 											BrdNo
						, cart_brd.brd_typ_cd 										BrdTypCd
						, com_cd_info.com_cd_nm 									BrdTypNm
						, cart_brd.brd_nm 											BrdNm
						, if(mmb_cart_brd_bkmk.cart_brd_reg_id is null, 'N', 'Y') 	BrdBkmkYn
						`).
		// 현재 관리자 페이지가 없기 때문에 생성되자마자 등록 상태가 아닌 사용 상태임. 추후 관리자 페이지가 구현되면 절차가 바뀔 수 있음.
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) cart_brd`, cartNEnty.CartRegId, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and (cart_st_cd = ? || cart_st_cd = ?)) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartReg, bcnmafiacart.CartUsing).
		Joins(`left join (select cart_brd_reg_id from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    				on mmb_cart_brd_bkmk.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cart_brd.brd_typ_cd`).
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId). // 요청자의 회원등록아이디 - 관리자 권한 확인용
		Order(`cart_brd.srt_seq`).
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

// PostInfoInq : CART-17-002	게시물  정보  조회
// @Summary :
// @Description :
func PostInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostInfoInqReq) (bmlmafiacart.PostInfoInqReply, bool, string, string) {
	var (
		reply      bmlmafiacart.PostInfoInqReply
		cartNEnty  bmlmafiacart.CartNEnty
		post       bmlmafiacart.PostInfoForPostInfoInq
		votsNItems []bmlmafiacart.VotNItemForPostInfoInq
		symptyList []bmlmafiacart.SymptyForPostInfoInq
		comments   []bmlmafiacart.ComentForPostInfoInq
		postFiles  []bmlmafiacart.PostFileForPostInfoInq

		cardBrd    dbmlmafiacart.CartBrd
		postFile   dbmlmafiacart.PostFile
		postComent dbmlmafiacart.PostComent

		err            error
		enc            *utility.ErrNCode
		votPtcnPpleCnt int64 = 0

		crdValid   *gorm.DB
		subQFrom   *gorm.DB
		subQParent *gorm.DB
		subQChild  *gorm.DB
		rlseYn     = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> cartNEnty", cartNEnty)

	// 게시물이 조회되지 않은 경우 게시판 공개여부 확인 확인
	cardBrd.CartRegId = cartNEnty.CartRegId
	cardBrd.BrdNo = pRequest.BrdNo
	crdValid = db.Find(&cardBrd, &cardBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) && strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Compare(cardBrd.RlseYn, bcnmafiacart.FlagN)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	crdValid = db.Select(`cart_post.cart_post_reg_id
						, cart_post.post_st_cd 												CartPostStCd
						, cart_brd.brd_no 												BrdNo
						, cart_brd.brd_typ_cd 												BrdTypCd
						, cart_post.bltn_no 												BltnNo
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, '')	PostCtt
						, mmb_info.mmb_no 													PostMmbNo
						, mmb_info.mmb_st_cd 												PostMmbStCd
						, nft_crd_img.img_logic_path 										PostMmbProfNftCrdImgUrl
						, mmb_info.nick 													PostMmbNick
						, cart_post.regdt													PostRegdt
						, cart_post.file_apnd_yn 											FileApndYn
						, cart_post.vot_yn 													VotYn
						, cart_post.file_tot_cnt 											FileTotCnt
						, cart_post.coment_tot_cnt 											ComentTotCnt
						, cart_post.coment_wrtg_yn 											ComentWrtgYn
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 			BlkMmbYn
						`).
		Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ? and rlse_yn like ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 회원의 상태는 필터링 하지 않음
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Joins(`left join post_vot
					on post_vot.cart_post_reg_id = cart_post.cart_post_reg_id`)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY)
	}
	err = crdValid.Find(&post).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Find(&post)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Find(&post)", post)
	crdValid = nil

	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, post.CartPostRegId, post.CartPostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	// 차단회원의 게시물은 조회 불가
	if strings.Compare(post.BlkMmbYn, bcnmafiacart.FlagY) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Compare()", bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.BrdNo = post.BrdNo                                     //게시판번호
	reply.BrdTypCd = post.BrdTypCd                               //게시판유형코드
	reply.BltnNo = post.BltnNo                                   //게시번호
	reply.PostCtt = post.PostCtt                                 //게시물내용
	reply.PostMmbNo = post.PostMmbNo                             //게시물회원번호
	reply.PostMmbStCd = post.PostMmbStCd                         //게시물회원상태코드
	reply.PostMmbProfNftCrdImgUrl = post.PostMmbProfNftCrdImgUrl //게시물회원프로필NFT카드이미지URL
	reply.PostMmbNick = post.PostMmbNick                         //게시물회원닉네임
	reply.PostRegdt = post.PostRegdt                             //게시물등록일
	reply.FileApndYn = post.FileApndYn                           //파일첨부여부
	reply.VotYn = post.VotYn                                     //투표여부
	reply.FileTotCnt = post.FileTotCnt                           //파일총수
	reply.ComentTotCnt = post.ComentTotCnt                       //댓글총수
	reply.ComentWrtgYn = post.ComentWrtgYn                       //댓글작성여부

	// 게시물 첨부파일목록
	postFile.CartPostRegId = post.CartPostRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&postFiles)", postFile)
	err = db.Select(`pf.apnd_file_dv_cd 														PostApndFileDvCd
							, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), pf.file_logic_path, '')	PostFileUrl
							, pf.file_nm 															PostFileNm
							`).
		Table(`(select * from post_file where cart_post_reg_id = ?) pf`, post.CartPostRegId).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where cart_post_reg_id = ? and post_st_cd = ?) cp
					on cp.cart_post_reg_id = pf.cart_post_reg_id`, post.CartPostRegId, bcnmafiacart.CartPosting).
		Joins(`inner join (select * from mmb_info) mmb_info
					on mmb_info.mmb_reg_id = cp.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Scan(&postFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Scan(&postFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&postFiles)", postFiles)

	reply.PostFileList = postFiles

	if len(reply.PostFileList) < 1 || reply.PostFileList == nil {
		reply.PostFileList = make([]bmlmafiacart.PostFileForPostInfoInq, 0)
	}

	if strings.Compare(post.VotYn, bcnmafiacart.FlagY) == 0 {
		// 투표정보와 항목목록 조회
		err = db.Select(`post_vot.post_vot_no 							PostVotNo
						, post_vot.vot_title 								VotTitle
						, post_vot.vot_enddt 								VotEndDtm
						, post_vot.vot_typ_cd 								VotTypCd
						, post_vot_item.vot_item_no 						VotItemNo
						, post_vot_item.item_nm 							VotItemNm
						, post_vot_item.vot_cnt 							VotCnt
						, post_vot_item_file.file_logic_path 				VotImgUrl
						, if(mpv.post_vot_reg_id is not null, 'Y', 'N') 	VotCpltYn
						`).
			Table(`(select * from post_vot where cart_post_reg_id = ?) post_vot`, post.CartPostRegId).
			Joins(`inner join post_vot_item
					on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id`).
			Joins(`left join post_vot_item_file
					on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`).
			Joins(`left join (select distinct post_vot_reg_id from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ?) mpv
					on post_vot.post_vot_reg_id = mpv.post_vot_reg_id`, cartNEnty.CartRegId, pMmbInfo.MmbRegId).
			Order(`post_vot.moddt desc, post_vot.regdt desc, post_vot_item.srt_seq asc, post_vot_item_file.reg_seq asc`).
			Scan(&votsNItems).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Scan(&votsNItems)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&votsNItems)", votsNItems)

		for i, v := range votsNItems {
			if i == 0 {
				reply.VotInfo.PostVotNo = v.PostVotNo
				reply.VotInfo.VotTitle = v.VotTitle
				reply.VotInfo.VotEndDtm = v.VotEndDtm
				reply.VotInfo.VotTypCd = v.VotTypCd
				reply.VotInfo.VotCpltYn = v.VotCpltYn
			}
			reply.VotList = append(reply.VotList, bmlmafiacart.VotItemForPostInfoInq{
				VotItemNo: v.VotItemNo,
				VotItemNm: v.VotItemNm,
				VotCnt:    v.VotCnt,
				VotImgUrl: v.VotImgUrl,
			})
			votPtcnPpleCnt = votPtcnPpleCnt + v.VotCnt
		}
	}

	if len(reply.VotList) < 1 || reply.VotList == nil {
		reply.VotList = make([]bmlmafiacart.VotItemForPostInfoInq, 0)
	}

	reply.VotPtcnPpleCnt = votPtcnPpleCnt //투표참여인원수

	// 공감목록 조회
	err = db.Select(`mmb_info.mmb_no 					SymptyMmbNo
						, nft_crd_img.img_logic_path 		SymptyMmbProfNftCrdImgUrl
						, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
						`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, post.CartPostRegId). // 게시물등록아이디
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Order(`mmb_post_sympty.regdt desc`).
		Scan(&symptyList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Scan(&symptyList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&symptyList)", symptyList)

	reply.SymptyList = symptyList

	if len(reply.SymptyList) < 1 || reply.SymptyList == nil {
		reply.SymptyList = make([]bmlmafiacart.SymptyForPostInfoInq, 0)
	}

	if post.ComentTotCnt > 0 {
		subQFrom = db.Select(`post_coment.coment_no      ComentNo
                     , post_coment.coment_reg_id
                     , post_coment.prts_coment_reg_id
                     , pc.coment_no               				UprComentNo
                     , mmb_info.mmb_no            				ComentMmbNo
                     , mmb_info.mmb_st_cd          				ComentMmbStCd
                     , mmb_info.nick              				ComentMmbNick
                     , post_coment.coment_lvl     				ComentLvl
                     , nft_crd_img.img_logic_path 				ComentMmbProfNftCrdImgUrl
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
					 , post_coment.del_yn 		  				ComentDelYn
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
                     , post_coment.regdt          				Regdt
					 `).
			Model(&postComent).
			Joins(`left join post_coment pc
						on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
			Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 						on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ?) cart
						on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
			Joins(`inner join mmb_info
						on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
			Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         				on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`left join nft_crd_img
						on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`)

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
			enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Scan(&comments)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&comments)", comments)
	}

	reply.ComentList = comments

	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForPostInfoInq, 0)
	}

	return reply, true, "", ""
}

// PostReg : CART-17-003	게시물  등록  요청
// @Summary :
// @Description :
func PostReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostRegReq) (bmlmafiacart.PostRegReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostRegReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		ntryCart      dbmlmafiacart.MmbNtryCart

		tx               *gorm.DB
		crdValid         *gorm.DB
		srvrTime, kstNow time.Time

		err, txErr error
		enc        *utility.ErrNCode

		pushMsgData      bmlmafiacommon.PushMsgAL00100002
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.VotYn = strings.ToUpper(pRequest.VotYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-17-003	게시물  등록  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> cartNBrdNEnty", cartNBrdNEnty)

	// 트랜잭션 시작
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
			return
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

	// 요청정보 검사
	if !(strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> pRequest.FileApndYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.FileApndYn : "+pRequest.FileApndYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	if !(strings.Compare(pRequest.VotYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.VotYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> pRequest.VotYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.VotYn : "+pRequest.VotYn))
		return reply, false, enc.Code(), enc.Msg()
	}

	//-- 게시물 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = &sql.NullString{}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Create(&cartPost)", cartPost)

	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&cartPost)", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&cartPost)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	//-- 첨부파일 여부에 따른 첨부파일 등록
	if strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 {
		var postFile dbmlmafiacart.PostFile
		for i, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			// 첨부파일구분코드 검사
			b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
			if !b {
				enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> v.PostApndFileDvCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
				return reply, false, enc.Code(), enc.Msg()
			}
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			postFile.FileLogicPath = v.PostFileUrl
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			// 게시물 첨부파일 등록
			crdValid = tx.Create(&postFile)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Create(&postFile)", postFile)
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postFile)", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postFile)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg, errors.New("게시물 등록시 첨부파일 등록 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		}
	}

	//-- 투표여부에 따른 투표정보 등록
	if strings.Compare(pRequest.VotYn, bcnmafiacart.FlagY) == 0 {
		// 투표정보 검사
		if len(pRequest.VotInfo.VotTitle) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표제목", err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(pRequest.VotList) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표항목", err)
			return reply, false, enc.Code(), enc.Msg()
		}

		var (
			endDt           time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)
		// 투표종료시간
		endDt, err = convVotDtToKST(pRequest.VotInfo.VotEnddt)
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Parse()", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		kstNow, err = utility.GetUTCNowToKSTNow()
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> utility.GetKSTNow()", bcnmafiacommon.E001201134, bcnmafiacommon.E001201134Caus, bcnmafiacommon.E001201134Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> endDt.String()", endDt.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> time.Now().String()", kstNow.String())
		// 투표종료시간이 현재시간보다 이후가 아닌 경우 오류
		if kstNow.After(endDt) {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> endDt.After(kstNow)", bcnmafiacommon.E001201133, bcnmafiacommon.E001201133Caus, bcnmafiacommon.E001201133Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 투표정보
		postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
		postVot.CartPostRegId = cartPost.CartPostRegId
		postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
		postVot.VotTitle = pRequest.VotInfo.VotTitle
		postVot.VotEnddt = endDt
		// 투표유형코드 검사
		b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)
		if !b {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> pRequest.VotInfo.VotTypCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
			return reply, false, enc.Code(), enc.Msg()
		}
		postVot.VotTypCd = pRequest.VotInfo.VotTypCd
		postVot.VotStCd = bcnmafiacart.VotInProgress
		postVot.Regdt = srvrTime
		postVot.Regr = pMmbInfo.MmbRegId
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Create(&postVot)", postVot)
		// 투표정보 등록
		crdValid = tx.Create(&postVot)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVot)", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVot)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg, errors.New("게시물 등록시 투표정보 등록 실패"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		//-- 투표항목
		for i, v := range pRequest.VotList {
			// 투표정보 검사
			switch {
			case len(v.VotItemNm) < 1:
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표항목명", err)
				return reply, false, enc.Code(), enc.Msg()
			}
			// 투표항목 정보
			postVotItem.InitPostVotItem()
			postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
			postVotItem.PostVotRegId = postVot.PostVotRegId
			postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
			postVotItem.ItemNm = v.VotItemNm
			postVotItem.SrtSeq = int64(i)
			postVotItem.Regdt = srvrTime
			// 투표항목 등록
			crdValid = tx.Create(&postVotItem)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Create(&postVotItem)", postVotItem)
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVotItem)", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVotItem)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg, errors.New("게시물 등록시 투표항목 등록 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil

			if len(v.VotImgUrl) > 0 {
				// 투표항목의 첨부파일
				postVotItemFile.InitPostVotItemFile()
				postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
				postVotItemFile.RegSeq = int64(i)
				postVotItemFile.FileNm = v.VotItemNm
				postVotItemFile.FileLogicPath = v.VotImgUrl
				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Create(&postVotItemFile)
				err = crdValid.Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Create(&postVotItemFile)", postVotItemFile)
					enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVotItemFile)", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}
				if crdValid.RowsAffected < 1 {
					enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVotItemFile)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg, errors.New("게시물 등록시 투표항목의 첨부파일 등록 실패"))
					return reply, false, enc.Code(), enc.Msg()
				}
				crdValid = nil
			}
		}
	}

	var scoreInt int64 // 카르텔 점수
	scoreInt, enc = GetScorAndAddHistory(tx, bcnmafiacart.PostRegScor, pMmbInfo, cartNBrdNEnty.CartRegId, srvrTime)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	ntryCart.CartRegId = cartNBrdNEnty.CartRegId
	ntryCart.MmbRegId = cartNBrdNEnty.MmbRegId
	// 점수
	ntryCart.CartAcqsScor = cartNBrdNEnty.CartAcqsScor + scoreInt
	ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
	ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Updates(&ntryCart)", ntryCart)
	crdValid = tx.Updates(&ntryCart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Updates(&ntryCart)", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Updates(&ntryCart)", bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg, errors.New("서버 오류 - 회원의 카르텔 방문에 따른 방문수 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.FrndNick = pMmbInfo.Nick
	pushMsgData.CartNm = cartNBrdNEnty.CartNm
	pushMsgData.BrdNm = cartNBrdNEnty.BrdNm
	pushMsgData.BltnatclTitle = getPushTitle(cartPost.Title.String, cartPost.Ctt)
	pushMsgData.CartNo = cartNBrdNEnty.CartNo
	pushMsgData.BrdNo = cartNBrdNEnty.BrdNo
	pushMsgData.BrdTypCd = cartNBrdNEnty.BrdTypCd
	pushMsgData.BltnNo = cartPost.BltnNo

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
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.Pinnumbersettupcompl).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Scan(&pushIds)", bcnmafiacommon.E001300003, bcnmafiacommon.E001300003Msg)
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

	reply.BrdNo = cartNBrdNEnty.BrdNo
	reply.BrdTypCd = cartNBrdNEnty.BrdTypCd
	reply.BltnNo = cartPost.BltnNo
	return reply, true, "", ""
}

// PostChg : CART-17-004	게시물  수정  요청
// @Summary :
// @Description :
func PostChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostChgReq) (bmlmafiacart.PostChgReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostChgReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		postFile      dbmlmafiacart.PostFile

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr error
		enc        *utility.ErrNCode
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-17-004	게시물  수정  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> cartNBrdNEnty", cartNBrdNEnty)

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	// 게시물 상태 : 게시중
	err = db.Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cart_post`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart where cart_reg_id = ? and mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, cartNBrdNEnty.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth where chg = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY).
		Find(&cartPost).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Find(&cartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	if strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// TODO upsert시 moddt 가 달라지는데, 과연 이 과정이 필요한지 다시 확인 필요.

	// upsert 전 이미 동일한 값으로 등록되어 있는지 확인. 값이 같을 경우 crdValid.RowsAffected = 0 으로 오류 발생하기 전에 체크
	if strings.Compare(cartPost.Ctt, pRequest.PostCtt) == 0 && strings.Compare(cartPost.FileApndYn, pRequest.FileApndYn) == 0 && cartPost.FileTotCnt == int64(len(pRequest.PostFileList)) {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg", bcnmafiacommon.E001201997, bcnmafiacommon.E001201997Caus, bcnmafiacommon.E001201997Msg, nil)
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

	if strings.Compare(cartPost.FileApndYn, bcnmafiacart.FlagY) == 0 {
		// 첨부파일 목록 삭제
		postFile.InitPostFile()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> Delete(&postFile)", postFile)
		crdValid = tx.Where(`cart_post_reg_id = ?`, cartPost.CartPostRegId).Delete(&postFile)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Delete(&postFile)", bcnmafiacommon.E001201084, bcnmafiacommon.E001201084Caus, bcnmafiacommon.E001201084Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Delete(&postFile)", bcnmafiacommon.E001201085, bcnmafiacommon.E001201085Caus, bcnmafiacommon.E001201085Msg, errors.New("게시물 수정시 첨부파일 목록 삭제 실패"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	//-- 게시물 수정
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	//cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	//cartPost.Title = ""
	cartPost.Ctt = pRequest.PostCtt
	//cartPost.PostStCd = bcnmafiacart.CartPosting
	if !(strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> pRequest.FileApndYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.FileApndYn : "+pRequest.FileApndYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	cartPost.FileApndYn = pRequest.FileApndYn
	//cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	//cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 수단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> Updates(&cartPost)", cartPost)

	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Updates(&cartPost)", bcnmafiacommon.E001201084, bcnmafiacommon.E001201084Caus, bcnmafiacommon.E001201084Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Updates(&cartPost)", bcnmafiacommon.E001201085, bcnmafiacommon.E001201085Caus, bcnmafiacommon.E001201085Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	//-- 첨부파일 여부에 따른 첨부파일 등록
	if strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 {
		for i, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			// 첨부파일구분코드 검사
			b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
			if !b {
				enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> v.PostApndFileDvCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
				return reply, false, enc.Code(), enc.Msg()
			}
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			postFile.FileLogicPath = v.PostFileUrl
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			// 게시물 첨부파일 등록
			crdValid = tx.Create(&postFile)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> Create(&postFile)", postFile)
				enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Create(&postFile)", bcnmafiacommon.E001201084, bcnmafiacommon.E001201084Caus, bcnmafiacommon.E001201084Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Create(&postFile)", bcnmafiacommon.E001201085, bcnmafiacommon.E001201085Caus, bcnmafiacommon.E001201085Msg, errors.New("게시물 수정시 첨부파일 등록 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		}
	}

	// !! 게시물의 투표 등록, 수정, 삭제 불가함. 게시글 등록과 함께 투표가 시작되므로 본문내용만 변경 가능함.

	reply.BrdNo = cartNBrdNEnty.BrdNo
	reply.BrdTypCd = cartNBrdNEnty.BrdTypCd
	reply.BltnNo = cartPost.BltnNo

	return reply, true, "", ""
}

// PostDel : CART-17-005	게시물  삭제  요청
// @Summary :
// @Description :
func PostDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostDelReq) (bmlmafiacart.PostDelReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostDelReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		srvrTime      time.Time
		err           error
		enc           *utility.ErrNCode

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-17-005	게시물  삭제  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> cartNBrdNEnty", cartNBrdNEnty)

	// 게시물 조회
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	err = db.Limit(1).Find(&cartPost, &cartPost).
		Joins(`left join (select * from mmb_ntry_cart where cart_reg_id = ? and mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, cartNBrdNEnty.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth where del = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY).
		Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Find(&cartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 자신의 글인지 확인
	if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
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

// PostMvg : CART-17-006	게시물  이동  요청
// @Summary :
// @Description :
func PostMvg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostMvgReq) (bmlmafiacart.PostMvgReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostMvgReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		regIds        bmlmafiacart.RegIdsForPostMvg
		post          *dbmlmafiacart.CartPost
		brdNm         string // 이동할 게시판종류명
		err, txErr    error
		enc           *utility.ErrNCode

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	// TODO : 게시물 이동에 대한 별도의 권한설정 UI가 없으므로 수정권한으로 판단하도록 함. 추후 이동권한을 별도로 설정하는 경우 변경해야 함. bcnmafiacart.AuthTyChg --> bcnmafiacart.AuthTyMvg
	cartNBrdNEnty, enc = /*CART-17-006	게시물  이동  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> cartNBrdNEnty", cartNBrdNEnty)

	// 현재 게시물의 각종 등록아이디와 이동할 게시판등록아이디 가져오기
	err = db.Select(`cart_brd.cart_brd_reg_id 	CartRegId
						, cb.cart_brd_reg_id 			CartBrdRegId
						, cart_post.cart_post_reg_id 	CartPostRegId
						, cart_post.post_st_cd 			CartPostStCd
						, cb.cart_brd_reg_id 			MvgBrdRegId
						`).
		Table(`(select * from cart where cart_no = ?) cart`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, pRequest.BltnNo).
		Joins(`left join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_reg_id = cart.cart_reg_id`, pRequest.MvgBrdNo).
		Joins(`left join (select * from mmb_ntry_cart where cart_reg_id = ? and mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, cartNBrdNEnty.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		// TODO : 게시물 이동에 대한 별도의 권한설정 UI가 없으므로 수정권한으로 판단하도록 함. 추후 이동권한을 별도로 설정하는 경우 변경해야 함. chg = ? --> PostMvg = ?
		Joins(`inner join (select * from cart_brd_auth where chg = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY).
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
	if enc = getErrorMsgForCartPostSt(pMmbInfo, regIds.CartPostRegId, regIds.CartPostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 이동 대상 게시판이 한줄응원, 공지사항이면 안됨
	err = db.Select(`com_cd_info.com_cd_nm`).
		Table(`(select brd_typ_cd from cart_brd where brd_no = ?) cart_brd`, pRequest.BrdNo).
		Joins(`inner join (select * from com_cd_info where com_cd = ? or com_cd = ?) com_cd_info
					on com_cd_info.com_cd = cart_brd.brd_typ_cd`, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdTypeSingleLine).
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
	//post.CartBrdRegId = regIds.MvgBrdRegId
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

	err = tx.Select(`cart_brd.brd_no 	MvgBrdNo
						, cart_brd.brd_typ_cd 	MvgBrdTypCd
						, cart_post.bltn_no 	BltnNo
						`).
		Table(`(select * from cart_post where cart_post_reg_id = ?) cart_post`, regIds.CartPostRegId).
		Joins(`inner join cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`).
		Find(&reply).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostMvg --> Find(&replyNos)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// BrdInfoInq : CART-17-007 게시판 정보 조회
// @Summary :
// @Description :
func BrdInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdInfoInqReq) (bmlmafiacart.BrdInfoInqReply, bool, string, string) {
	var (
		reply         bmlmafiacart.BrdInfoInqReply
		brdInfo       bmlmafiacart.BrdForBrdInfoInq
		brdAuth       bmlmafiacart.BrdAuthForBrdInfoInq
		cartNEnty     bmlmafiacart.CartNEnty
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cardBrd       dbmlmafiacart.CartBrd
		crdValid      *gorm.DB
		enc           *utility.ErrNCode
		err           error
		rlseYn        = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdInfoInq --> cartNEnty", cartNEnty)

	// 게시물이 조회되지 않은 경우 게시판 공개여부 확인 확인
	cardBrd.CartRegId = cartNEnty.CartRegId
	cardBrd.BrdNo = pRequest.BrdNo
	crdValid = db.Find(&cardBrd, &cardBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) && strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdInfoInq --> Find(&reply) cartNBrdNEnty.CartBrdRegId", cardBrd.CartBrdRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "BrdInfoInq --> Find(&reply)", bcnmafiacommon.E001201001, bcnmafiacommon.E001201001Caus, bcnmafiacommon.E001201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdInfoInq --> Find(&reply)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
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
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
		cartNBrdNEnty, enc = /*CART-17-006	게시물  이동  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdInfoInq --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdInfoInq --> cartNBrdNEnty", cartNBrdNEnty)

		err = db.Select(`cba.cart_mmb_grd_cd CartMmbGrdCd
							, cba.reg				RegYn
							, cba.inq		 		InqYn
							, cba.chg		 		ChgYn
							, cba.del	 			DelYn
							, cba.mvg	 			MvgYn
							, cba.admn_auth_yn	 	AdmnAuthYn
							`).
			Table(`(select * from cart_brd where brd_st_cd = ? and brd_no = ?) cart_brd`,
				bcnmafiacart.CartBrdUsing, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing). // 카르텔 번호
			Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ?) mmb_ntry_cart
    				on mmb_ntry_cart.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
			Joins(`inner join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mmb_ntry_cart.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`inner join (select * from cart_brd_auth where cart_mmb_grd_cd = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, cartNBrdNEnty.CartMmbGrdCd).
			Limit(1).Find(&brdAuth).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Find(&brdAuth)", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Find(&brdAuth)", brdAuth)

		reply.BrdAuth = brdAuth
	} else {
		// 카르텔 미가입자이면 공개일 때 시민권한 반환하고, 비공개일 때는 접근 불가
		// 공개 게시판이라면 일반 등급에서 조회 권한만 Y로 전달
		// TODO : 강제 임의 설정
		reply.BrdAuth.CartMmbGrdCd = bcnmafiacart.CartMmbLvCommon
		reply.BrdAuth.RegYn = bcnmafiacart.FlagN
		reply.BrdAuth.InqYn = bcnmafiacart.FlagY
		reply.BrdAuth.ChgYn = bcnmafiacart.FlagN
		reply.BrdAuth.DelYn = bcnmafiacart.FlagN
		reply.BrdAuth.MvgYn = bcnmafiacart.FlagN
		reply.BrdAuth.AdmnAuthYn = bcnmafiacart.FlagN
	}

	return reply, true, "", ""
}

// BrdPostListInq : CART-17-008 게시판 게시물 목록 조회
// @Summary :
// @Description :
func BrdPostListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdPostListInqReq) (bmlmafiacart.BrdPostListInqReply, bool, string, string) {
	var (
		reply          bmlmafiacart.BrdPostListInqReply
		cartNEnty      bmlmafiacart.CartNEnty
		postNFiles     []bmlmafiacart.PostNFileForBrdPostListInq
		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr         = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdPostListInq --> cartNEnty", cartNEnty)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.
		Select(`cp.cart_post_reg_id 											PostRegId
					, cb.brd_no 													BrdNo
					, cb.brd_typ_cd 												BrdTypCd
					, cp.bltn_no 													BltnNo
					, mi.mmb_no 													PostMmbNo
					, mi.mmb_st_cd 													PostMmbStCd
					, mi.nick 														PostMmbNick
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 		BlkMmbYn
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cp.ctt, '') 	Ctt
					, nci.img_logic_path 											ProfNftCrdImgUrl
					, mps.sympty_icon_cd 											SymptyIconCd
					, mps_post.cnt													SymptyCnt
					, cp.coment_tot_cnt 											ComentCnt
					, cp.file_apnd_yn 												FileApndYn
					, cp.regdt														Regdt
					, cp.vot_yn														VotYn
					`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEnty.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and brd_typ_cd != ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cartNEnty.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cp.cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cp.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nci
					on nci.nft_crd_reg_id = mi.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY)
	}
	subQ = subQ.Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "Regdt desc")).
		Select(`a.PostRegId                                                                      PostRegId
							, a.BrdNo                                                                          BrdNo
							, a.BrdTypCd                                                                       BrdTypCd
							, a.BltnNo                                                                         BltnNo
							, a.PostMmbNo                                                                      PostMmbNo
							, a.PostMmbStCd                                                                    PostMmbStCd
							, a.PostMmbNick                                                                    PostMmbNick
							, a.BlkMmbYn                                                                       BlkMmbYn
							, a.Ctt                                                                            Ctt
							, a.ProfNftCrdImgUrl                                                               ProfNftCrdImgUrl
							, a.SymptyIconCd                                                                   SymptyIconCd
							, a.SymptyCnt                                                                      SymptyCnt
							, a.ComentCnt                                                                      ComentCnt
							, a.FileApndYn                                                                     FileApndYn
							, a.Regdt                                                                          Regdt
							, a.VotYn                                                                          VotYn
							, post_file.apnd_file_dv_cd                                                        ApndFileDvCd
							, post_file.file_logic_path                                                        FileUrl
							, count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) FileTotal
							, row_number() over (partition by a.PostRegId order by a.Regdt)                    FileSeq`).
		Table(`(?) a`, subQ).
		// 첨부파일
		Joins(`left join post_file
					on post_file.cart_post_reg_id = a.PostRegId`).
		Order(`a.Regdt desc, post_file.reg_seq desc`)
	err = crdValid.Scan(&postNFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdPostListInq --> Scan(&postList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdPostListInq --> Scan(&postNFiles)", postNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)

	for _, v := range postNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForBrdPostListInq{
				BrdNo:            v.BrdNo,
				BrdTypCd:         v.BrdTypCd,
				BltnNo:           v.BltnNo,
				PostMmbNo:        v.PostMmbNo,
				PostMmbStCd:      v.PostMmbStCd,
				PostMmbNick:      v.PostMmbNick,
				BlkMmbYn:         v.BlkMmbYn,
				Ctt:              v.Ctt,
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				SymptyIconCd:     v.SymptyIconCd,
				SymptyCnt:        v.SymptyCnt,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
				VotYn:            v.VotYn,
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}
		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForBrdPostListInq{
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
			reply.PostList[postNum].PostFileList = make([]bmlmafiacart.PostFileForBrdPostListInq, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForBrdPostListInq, 0)
	}

	return reply, true, "", ""
}

// PostDcl : CART-17-009	게시물 신고 요청
// @Summary :
// @Description :
func PostDcl(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostDclReq) (bmlmafiacart.PostDclReply, bool, string, string) {

	var (
		reply         bmlmafiacart.PostDclReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty

		mmbPostDcl dbmlmafiacart.MmbPostDcl
		cartPost   dbmlmafiacart.CartPost

		srvrTime time.Time
		enc      *utility.ErrNCode
		err      error

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-17-006	게시물  이동  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> cartNBrdNEnty", cartNBrdNEnty)

	// 게시물 조회
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> Find(&cartPost)", cartPost)
	err = db.Limit(1).Find(&cartPost, &cartPost).
		Joins(`left join (select * from mmb_ntry_cart where cart_reg_id = ? and mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, cartNBrdNEnty.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth where del = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY).
		Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDcl --> Find(&cartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostSt(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> getErrorMsgForCartPostSt()", enc.Error())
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

// CartNotiMttrListInq : CART-19-001	공지사항  목록  조회
// @Summary :
// @Description :
func CartNotiMttrListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrListInqReq) (bmlmafiacart.CartNotiMttrListInqReply, bool, string, string) {
	var (
		reply          bmlmafiacart.CartNotiMttrListInqReply
		cartNEnty      bmlmafiacart.CartNEnty
		postsNFiles    []bmlmafiacart.PostNFileForCartNotiMttrListInq
		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr         = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrListInq --> cartNEnty", cartNEnty)

	// 공지사항 목록 조회
	subQ = db.
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEnty.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEnty.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join (select * from mmb_info) mmb_info
					on mmb_info.mmb_reg_id = cp.mmb_reg_id`)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnc
					on mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY).
			Select(`cp.cart_post_reg_id 	CartPostRegId
					, cb.brd_no 			BrdNo
					, cb.brd_typ_cd 		BrdTypCd
					, cp.bltn_no 			BltnNo
					, mmb_info.mmb_no 		PostMmbNo
					, cp.title 				PostTitle
					, cp.ctt 				PostCtt
					, cp.file_apnd_yn 		FileApndYn
					, cp.coment_tot_cnt 	ComentCnt
					, cp.regdt				Regdt
					, cp.vot_yn				VotYn
					, cba.cart_mmb_grd_cd 	CartMmbGrdCd
					, cba.reg				RegYn
					, cba.inq		 		InqYn
					, cba.chg		 		ChgYn
					, cba.del	 			DelYn
					, cba.mvg	 			MvgYn
					, cba.admn_auth_yn	 	AdmnAuthYn
					`)
	} else {
		// 회원이 아닌 경우 권한 정보가 없음
		subQ = subQ.Select(`cp.cart_post_reg_id 	CartPostRegId
					, cb.brd_no 			BrdNo
					, cb.brd_typ_cd 		BrdTypCd
					, cp.bltn_no 			BltnNo
					, mmb_info.mmb_no 		PostMmbNo
					, cp.title 				PostTitle
					, cp.ctt 				PostCtt
					, cp.file_apnd_yn 		FileApndYn
					, cp.coment_tot_cnt 	ComentCnt
					, cp.regdt				Regdt
					, cp.vot_yn				VotYn
					`)
	}
	subQ = subQ.Where(`cp.title like ? escape ? or cp.ctt like ? escape ? or mmb_info.nick like ? escape ?`,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
		Table(`(?) a`, subQ).
		// 첨부파일
		Joins(`left join post_file
					on post_file.cart_post_reg_id = a.CartPostRegId`).
		Order(`a.Regdt desc, post_file.reg_seq desc`)
	// 가입회원이면 권한 정보를 포함
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		crdValid = crdValid.Select(`a.CartPostRegId                                                     CartPostRegId
							, a.BrdNo                                                                          BrdNo
							, a.BrdTypCd                                                                       BrdTypCd
							, a.BltnNo                                                                         BltnNo
							, a.PostMmbNo                                                                      PostMmbNo
							, a.PostTitle                                                                      PostTitle
							, a.PostCtt                                                                        PostCtt
							, a.FileApndYn                                                                     FileApndYn
							, a.ComentCnt                                                                      ComentCnt
							, a.Regdt                                                                          Regdt
							, a.VotYn                                                                          VotYn
							, post_file.apnd_file_dv_cd                                                        ApndFileDvCd
							, post_file.file_logic_path                                                        FileUrl
							, count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) FileTotal
							, row_number() over (partition by a.CartPostRegId order by a.Regdt)                FileSeq
							, a.CartMmbGrdCd
							, a.RegYn
							, a.InqYn
							, a.ChgYn
							, a.DelYn
							, a.MvgYn
							, a.AdmnAuthYn
							`)
	} else {
		// 회원이 아닌 경우 권한 정보가 없음
		crdValid = crdValid.Select(`a.CartPostRegId                                                     CartPostRegId
							, a.BrdNo                                                                          BrdNo
							, a.BrdTypCd                                                                       BrdTypCd
							, a.BltnNo                                                                         BltnNo
							, a.PostMmbNo                                                                      PostMmbNo
							, a.PostTitle                                                                      PostTitle
							, a.PostCtt                                                                        PostCtt
							, a.FileApndYn                                                                     FileApndYn
							, a.ComentCnt                                                                      ComentCnt
							, a.Regdt                                                                          Regdt
							, a.VotYn                                                                          VotYn
							, post_file.apnd_file_dv_cd                                                        ApndFileDvCd
							, post_file.file_logic_path                                                        FileUrl
							, count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) FileTotal
							, row_number() over (partition by a.CartPostRegId order by a.Regdt)                FileSeq
							`)
	}

	err = crdValid.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `Regdt desc`)).Scan(&postsNFiles).Error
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
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForCartNotiMttrListInq{
				BrdNo:     v.BrdNo,
				BrdTypCd:  v.BrdTypCd,
				BltnNo:    v.BltnNo,
				PostMmbNo: v.PostMmbNo,
				PostTitle: v.PostTitle,
				PostCtt:   v.PostCtt,
				ComentCnt: v.ComentCnt,
				Regdt:     v.Regdt,
				VotYn:     v.VotYn,
				BrdAuth: bmlmafiacart.BrdAuthForCartNotiMttrListInq{
					CartMmbGrdCd: v.CartMmbGrdCd,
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
		reply.PostList = make([]bmlmafiacart.PostForCartNotiMttrListInq, 0)
	}

	return reply, true, "", ""
}

// CartNotiMttrInfoInq : CART-19-002	공지사항  정보  조회
// @Summary :
// @Description :
func CartNotiMttrInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrInfoInqReq) (bmlmafiacart.CartNotiMttrInfoInqReply, bool, string, string) {
	var (
		reply            bmlmafiacart.CartNotiMttrInfoInqReply
		cartNEnty        bmlmafiacart.CartNEnty
		noticemttr       bmlmafiacart.NoticemttrsInfoForCartNotiMttrInfoInq
		votsNItems       []bmlmafiacart.VotNItemForCartNotiMttrInfoInq
		symptyList       []bmlmafiacart.SymptyForCartNotiMttrInfoInq
		comments         []bmlmafiacart.ComentForCartNotiMttrInfoInq
		noticemttrsFiles []bmlmafiacart.PostFileForCartNotiMttrInfoInq

		cardBrd    dbmlmafiacart.CartBrd
		postFile   dbmlmafiacart.PostFile
		postComent dbmlmafiacart.PostComent

		err            error
		enc            *utility.ErrNCode
		votPtcnPpleCnt int64 = 0

		crdValid   *gorm.DB
		subQFrom   *gorm.DB
		subQParent *gorm.DB
		subQChild  *gorm.DB
		rlseYn     = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> cartNEnty", cartNEnty)

	// 게시물이 조회되지 않은 경우 게시판 공개여부 확인 확인
	cardBrd.CartRegId = cartNEnty.CartRegId
	cardBrd.BrdNo = pRequest.BrdNo
	crdValid = db.Find(&cardBrd, &cardBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) && strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Compare(cardBrd.RlseYn, bcnmafiacart.FlagN)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> cardBrd", cardBrd)

	// 게시판 종류 확인
	if strings.Compare(cardBrd.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Compare()", bcnmafiacommon.E001201113, bcnmafiacommon.E001201113Caus, bcnmafiacommon.E001201113Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = db.Select(`cart_post.cart_post_reg_id 		CartPostRegId
								, cart_post.post_st_cd 			CartPostStCd
								, cart_brd.brd_no 				BrdNo
								, cart_brd.brd_typ_cd 			BrdTypCd
								, cart_brd.brd_st_cd 			BrdStCd
								, cart_post.bltn_no 			BltnNo
								, cart_post.title 				PostTitle
								, cart_post.ctt 				PostCtt
								, mmb_info.mmb_no 				PostMmbNo
								, nft_crd_img.img_logic_path 	PostMmbProfNftCrdImgUrl
								, mmb_info.nick 				PostMmbNick
								, cart_post.regdt				PostRegdt
								, cart_post.file_apnd_yn 		FileApndYn
								, cart_post.vot_yn 				VotYn
								, cart_post.file_tot_cnt 		FileTotCnt
								, cart_post.coment_tot_cnt 		ComentTotCnt
								, cart_post.coment_wrtg_yn 		ComentWrtgYn
								`).
		// 게시물 상태 : 게시중
		Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_brd.brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Joins(`left join post_vot
					on post_vot.cart_post_reg_id = cart_post.cart_post_reg_id`)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY)
	}
	err = crdValid.Find(&noticemttr).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Find(&noticemttr)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Find(&noticemttr)", noticemttr)

	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, noticemttr.CartPostRegId, noticemttr.CartPostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(noticemttr.CartPostRegId) < 1 {
		return reply, true, "", ""
	}

	reply.BrdNo = noticemttr.BrdNo                                     //게시판번호
	reply.BrdTypCd = noticemttr.BrdTypCd                               //게시판유형코드
	reply.BltnNo = noticemttr.BltnNo                                   //게시번호
	reply.PostTitle = noticemttr.PostTitle                             //게시물제목
	reply.PostCtt = noticemttr.PostCtt                                 //게시물내용
	reply.PostMmbNo = noticemttr.PostMmbNo                             //게시물회원번호
	reply.PostMmbProfNftCrdImgUrl = noticemttr.PostMmbProfNftCrdImgUrl //게시물회원프로필NFT카드이미지URL
	reply.PostMmbNick = noticemttr.PostMmbNick                         //게시물회원닉네임
	reply.PostRegdt = noticemttr.PostRegdt                             //게시물등록일
	reply.FileApndYn = noticemttr.FileApndYn                           //파일첨부여부
	reply.VotYn = noticemttr.VotYn                                     //투표여부
	reply.FileTotCnt = noticemttr.FileTotCnt                           //파일총수
	reply.ComentTotCnt = noticemttr.ComentTotCnt                       //댓글총수
	reply.ComentWrtgYn = noticemttr.ComentWrtgYn                       //댓글작성여부

	// 게시물 첨부파일목록
	postFile.CartPostRegId = noticemttr.CartPostRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Scan(&noticemttrsFiles)", postFile)
	err = db.Select(`post_file.apnd_file_dv_cd PostApndFileDvCd, post_file.file_logic_path PostFileUrl, post_file.file_nm PostFileNm`).
		Model(&postFile).Scan(&noticemttrsFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&noticemttrsFiles)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Scan(&noticemttrsFiles)", noticemttrsFiles)

	reply.PostFileList = noticemttrsFiles
	if len(reply.PostFileList) < 1 || reply.PostFileList == nil {
		reply.PostFileList = make([]bmlmafiacart.PostFileForCartNotiMttrInfoInq, 0)
	}

	// 투표정보와 항목목록 조회
	err = db.Select(`post_vot.post_vot_no 						PostVotNo
						, post_vot.vot_title 							VotTitle
						, post_vot.vot_enddt 							VotEndDtm
						, post_vot.vot_typ_cd 							VotTypCd
						, post_vot_item.vot_item_no 					VotItemNo
						, post_vot_item.item_nm 						VotItemNm
						, post_vot_item.vot_cnt 						VotCnt
						, post_vot_item_file.file_logic_path 			VotImgUrl
						, if(mpv.post_vot_reg_id is not null, 'Y', 'N')	VotCpltYn
						`).
		Table(`(select * from post_vot where cart_post_reg_id = ?) post_vot`, noticemttr.CartPostRegId).
		Joins(`inner join post_vot_item
					on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id`).
		Joins(`left join post_vot_item_file
					on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`).
		Joins(`left join (select distinct post_vot_reg_id from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ?) mpv
					on post_vot.post_vot_reg_id = mpv.post_vot_reg_id`, cartNEnty.CartRegId, pMmbInfo.MmbRegId).
		Scan(&votsNItems).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&votsNItems)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Scan(&votsNItems)", votsNItems)

	for i, v := range votsNItems {
		if i == 0 {
			reply.VotInfo.PostVotNo = v.PostVotNo
			reply.VotInfo.VotTitle = v.VotTitle
			reply.VotInfo.VotEndDtm = v.VotEndDtm
			reply.VotInfo.VotTypCd = v.VotTypCd
			reply.VotInfo.VotCpltYn = v.VotCpltYn
		}
		reply.VotList = append(reply.VotList, bmlmafiacart.VotForCartNotiMttrInfoInq{
			VotItemNo: v.VotItemNo,
			VotItemNm: v.VotItemNm,
			VotCnt:    v.VotCnt,
			VotImgUrl: v.VotImgUrl,
		})
		votPtcnPpleCnt = votPtcnPpleCnt + v.VotCnt
	}
	if len(reply.VotList) < 1 || reply.VotList == nil {
		reply.VotList = make([]bmlmafiacart.VotForCartNotiMttrInfoInq, 0)
	}

	reply.VotPtcnPpleCnt = votPtcnPpleCnt //투표참여인원수

	// 공감목록 조회
	err = db.Select(`mmb_info.mmb_no 					SymptyMmbNo
						, nft_crd_img.img_logic_path 		SymptyMmbProfNftCrdImgUrl
						, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
						`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, noticemttr.CartPostRegId).
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Scan(&symptyList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&symptyList)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Scan(&symptyList)", symptyList)

	reply.SymptyList = symptyList

	if len(reply.SymptyList) < 1 || reply.SymptyList == nil {
		reply.SymptyList = make([]bmlmafiacart.SymptyForCartNotiMttrInfoInq, 0)
	}

	if noticemttr.ComentTotCnt > 0 {
		// 댓글목록 조회
		subQFrom = db.Select(`post_coment.coment_no      ComentNo
                     , post_coment.coment_reg_id
                     , post_coment.prts_coment_reg_id
                     , pc.coment_no               				UprComentNo
                     , mmb_info.mmb_no            				ComentMmbNo
                     , mmb_info.mmb_st_cd           			ComentMmbStCd
                     , mmb_info.nick              				ComentMmbNick
                     , post_coment.coment_lvl     				ComentLvl
                     , nft_crd_img.img_logic_path ComentMmbProfNftCrdImgUrl
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
					 , post_coment.del_yn 		  				ComentDelYn
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
                     , post_coment.regdt          				Regdt`).
			Model(&postComent).
			Joins(`left join post_coment pc
						on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
			Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 						on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ?) cart
						on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
			Joins(`inner join mmb_info on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
			Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         				on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`left join nft_crd_img
						on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`)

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
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&comments)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Scan(&comments)", comments)
	}

	reply.ComentList = comments

	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForCartNotiMttrInfoInq, 0)
	}

	return reply, true, "", ""
}

// CartNotiMttrReg : CART-19-003	공지사항  등록  요청
// @Summary :
// @Description :
func CartNotiMttrReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrRegReq) (bmlmafiacart.CartNotiMttrRegReply, bool, string, string) {

	var (
		reply         bmlmafiacart.CartNotiMttrRegReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		ntryCart      dbmlmafiacart.MmbNtryCart

		tx               *gorm.DB
		crdValid         *gorm.DB
		srvrTime, kstNow time.Time

		err, txErr error
		enc        *utility.ErrNCode

		pushMsgData      bmlmafiacommon.PushMsgAL00100006
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.VotYn = strings.ToUpper(pRequest.VotYn)
	pRequest.ComentWrtgYn = strings.ToUpper(pRequest.ComentWrtgYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-19-003	공지사항  등록  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> cartNBrdNEnty", cartNBrdNEnty)

	// 게시판 종류 확인
	if strings.Compare(cartNBrdNEnty.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Compare()", bcnmafiacommon.E001201113, bcnmafiacommon.E001201113Caus, bcnmafiacommon.E001201113Msg, nil)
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

	// 요청정보 검사
	if !(strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> pRequest.FileApndYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.FileApndYn : "+pRequest.FileApndYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	if !(strings.Compare(pRequest.VotYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.VotYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> pRequest.VotYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.VotYn : "+pRequest.VotYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	if !(strings.Compare(pRequest.ComentWrtgYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.ComentWrtgYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> pRequest.ComentWrtgYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.VotYn : "+pRequest.ComentWrtgYn))
		return reply, false, enc.Code(), enc.Msg()
	}

	//-- 공지사항 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdNoticemttrs, bcnmafiacart.SuffixRegIdNoticemttrs)
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = &sql.NullString{String: pRequest.PostTitle, Valid: true}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = pRequest.ComentWrtgYn
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&cartPost)", cartPost)

	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg", bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg, errors.New("공지사항 등록 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	//-- 첨부파일 여부에 따른 첨부파일 등록
	if strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 {
		var postFile dbmlmafiacart.PostFile
		for i, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			// 첨부파일구분코드 검사
			b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
			if !b {
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> v.PostApndFileDvCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
				return reply, false, enc.Code(), enc.Msg()
			}
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			postFile.FileLogicPath = v.PostFileUrl
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			// 게시물 첨부파일 등록
			crdValid = tx.Create(&postFile)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postFile)", postFile)
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postFile)", postFile)
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg", bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg, errors.New("공지사항 등록시 첨부파일 등록 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		}
	}

	//-- 투표여부에 따른 투표정보 등록
	if strings.Compare(pRequest.VotYn, bcnmafiacart.FlagY) == 0 {
		// 투표정보 검사
		if len(pRequest.VotInfo.VotTitle) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표제목", err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(pRequest.VotList) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표항목", err)
			return reply, false, enc.Code(), enc.Msg()
		}

		var (
			endDt           time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)

		// 투표종료시간
		endDt, err = convVotDtToKST(pRequest.VotInfo.VotEnddt)
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Parse()", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		kstNow, err = utility.GetUTCNowToKSTNow()
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> utility.GetKSTNow()", bcnmafiacommon.E001201134, bcnmafiacommon.E001201134Caus, bcnmafiacommon.E001201134Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> endDt.String()", endDt.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> time.Now().String()", kstNow.String())
		// 투표종료시간이 현재시간보다 이후가 아닌 경우 오류
		if kstNow.After(endDt) {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> endDt.After(kstNow)", bcnmafiacommon.E001201133, bcnmafiacommon.E001201133Caus, bcnmafiacommon.E001201133Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 투표정보
		postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
		postVot.CartPostRegId = cartPost.CartPostRegId
		postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
		postVot.VotTitle = pRequest.VotInfo.VotTitle
		postVot.VotEnddt = endDt
		// 투표유형코드 검사
		b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)
		if !b {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> pRequest.VotInfo.VotTypCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
			return reply, false, enc.Code(), enc.Msg()
		}
		postVot.VotTypCd = pRequest.VotInfo.VotTypCd
		postVot.VotStCd = bcnmafiacart.VotInProgress
		postVot.Regdt = srvrTime
		postVot.Regr = pMmbInfo.MmbRegId
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVot)", postVot)
		// 투표정보 등록
		crdValid = tx.Create(&postVot)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVot)", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVot)", bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg, errors.New("공지사항 등록시 투표정보 등록 실패"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		//-- 투표항목
		for i, v := range pRequest.VotList {
			// 투표정보 검사
			switch {
			case len(v.VotItemNm) < 1:
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표항목명", err)
				return reply, false, enc.Code(), enc.Msg()
			}
			// 투표항목 정보
			postVotItem.InitPostVotItem()
			postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
			postVotItem.PostVotRegId = postVot.PostVotRegId
			postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
			postVotItem.ItemNm = v.VotItemNm
			postVotItem.SrtSeq = int64(i)
			postVotItem.Regdt = srvrTime
			// 투표항목 등록
			crdValid = tx.Create(&postVotItem)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVotItem)", postVotItem)
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVotItem)", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVotItem)", postVotItem)
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVotItem)", bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg, errors.New("공지사항 등록시 투표항목 등록 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil

			if len(v.VotImgUrl) > 0 {
				// 투표항목의 첨부파일
				postVotItemFile.InitPostVotItemFile()
				postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
				postVotItemFile.RegSeq = int64(i)
				postVotItemFile.FileNm = v.VotItemNm
				postVotItemFile.FileLogicPath = v.VotImgUrl
				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Create(&postVotItemFile)
				err = crdValid.Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVotItemFile)", postVotItemFile)
					enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVotItemFile)", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}
				if crdValid.RowsAffected < 1 {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVotItemFile)", postVotItemFile)
					enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVotItemFile)", bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg, errors.New("공지사항 등록시시 투표항목의 첨부파일 등록 실패"))
					return reply, false, enc.Code(), enc.Msg()
				}
				crdValid = nil
			}
		}
	}

	var scoreInt int64 // 카르텔 점수
	scoreInt, enc = GetScorAndAddHistory(tx, bcnmafiacart.PostRegScor, pMmbInfo, cartNBrdNEnty.CartRegId, srvrTime)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	ntryCart.CartRegId = cartNBrdNEnty.CartRegId
	ntryCart.MmbRegId = cartNBrdNEnty.MmbRegId
	// 점수
	ntryCart.CartAcqsScor = cartNBrdNEnty.CartAcqsScor + scoreInt
	ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
	ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Updates(&ntryCart)", ntryCart)
	crdValid = tx.Updates(&ntryCart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Updates(&ntryCart)", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Updates(&ntryCart)", bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg, errors.New("서버 오류 - 회원의 카르텔 방문에 따른 방문수 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	pushMsgData.CartNm = cartNBrdNEnty.CartNm
	pushMsgData.NotiTitle = cartPost.Title.String
	pushMsgData.Regdt = cartPost.Regdt.Format(bcncommon.TimeFormatDay)
	pushMsgData.CartNo = cartNBrdNEnty.CartNo
	pushMsgData.BrdNo = cartNBrdNEnty.BrdNo
	pushMsgData.BrdTypCd = cartNBrdNEnty.BrdTypCd
	pushMsgData.BltnNo = cartPost.BltnNo

	// 새 공지글 등록자의 카르텔 회원 조회
	err = db.Select(`receiver_mi.mmb_reg_id 	MmbRegId
							, sender_mi.mmb_reg_id 	SndgMmbRegId
     						, receiver_md.push_id   PushId
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 카르텔에 가입된 회원 찾기
		Joins(`inner join (select * from mmb_ntry_cart where noti_notc_yn = ?) receiver_mnc
					on receiver_mnc.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY).
		// 게시자를 제외한 정상회원만 조회
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ? and mmb_reg_id != ?) receiver_mi
					on receiver_mi.mmb_reg_id = receiver_mnc.mmb_reg_id`, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo.MmbRegId).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ?) sender_mnc
					on sender_mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) sender_mi
					on sender_mi.mmb_reg_id = sender_mnc.mmb_reg_id`, pMmbInfo.MmbNo).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg -> Scan(&pushMsgTrmsInfos)", bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg, err)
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

	reply.BltnNo = cartPost.BltnNo

	return reply, true, "", ""
}

// CartNotiMttrChg : CART-19-004	공지사항  수정  요청
// @Summary :
// @Description :
func CartNotiMttrChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrChgReq) (bmlmafiacart.CartNotiMttrChgReply, bool, string, string) {
	var (
		reply         bmlmafiacart.CartNotiMttrChgReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		postFile      dbmlmafiacart.PostFile

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr error
		enc        *utility.ErrNCode
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.ComentWrtgYn = strings.ToUpper(pRequest.ComentWrtgYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-19-004	공지사항  수정  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> cartNBrdNEnty", cartNBrdNEnty)

	// 게시판 종류 확인
	if strings.Compare(cartNBrdNEnty.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Compare()", bcnmafiacommon.E001201113, bcnmafiacommon.E001201113Caus, bcnmafiacommon.E001201113Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	crdValid = db.Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cart_post`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, cartNBrdNEnty.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart where cart_reg_id = ? and mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, cartNBrdNEnty.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth where chg = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY).
		Find(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Find(&cartPost)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> Find(&cartPost)", cartPost)

	if len(cartPost.CartPostRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Find(&cartPost)", bcnmafiacommon.E001201066, bcnmafiacommon.E001201066Caus, bcnmafiacommon.E001201066Msg, errors.New("게시판에 권한이 없거나, 해당 게시물이 존재하지 않습니다."))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 자신의 글인지 확인
	if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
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

	if strings.Compare(cartPost.FileApndYn, bcnmafiacart.FlagY) == 0 {
		// 첨부파일 목록 삭제
		postFile.InitPostFile()
		crdValid = tx.Where(`cart_post_reg_id = ?`, cartPost.CartPostRegId).Delete(&postFile)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Delete(&postFile)", bcnmafiacommon.E001201098, bcnmafiacommon.E001201098Caus, bcnmafiacommon.E001201098Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Delete(&postFile)", bcnmafiacommon.E001201099, bcnmafiacommon.E001201099Caus, bcnmafiacommon.E001201099Msg, errors.New("공지사항 수정시 첨부파일 목록 삭제 실패"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	//-- 공지사항 등록
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdNoticemttrs, bcnmafiacart.SuffixRegIdNoticemttrs)
	//cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = &sql.NullString{String: pRequest.PostTitle, Valid: true}
	cartPost.Ctt = pRequest.PostCtt
	//cartPost.PostStCd = bcnmafiacart.CartPosting
	if !(strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> pRequest.FileApndYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.FileApndYn : "+pRequest.FileApndYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	cartPost.FileApndYn = pRequest.FileApndYn
	//cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	cartPost.ComentWrtgYn = pRequest.ComentWrtgYn
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> Updates(&cartPost)", cartPost)

	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Updates(&cartPost)", bcnmafiacommon.E001201098, bcnmafiacommon.E001201098Caus, bcnmafiacommon.E001201098Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Updates(&cartPost)", bcnmafiacommon.E001201099, bcnmafiacommon.E001201099Caus, bcnmafiacommon.E001201099Msg, errors.New("공지사항 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	//-- 첨부파일 여부에 따른 첨부파일 등록
	if strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 {
		for i, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			// 첨부파일구분코드 검사
			b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
			if !b {
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> v.PostApndFileDvCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
				return reply, false, enc.Code(), enc.Msg()
			}
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			postFile.FileLogicPath = v.PostFileUrl
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			// 게시물 첨부파일 등록
			crdValid = tx.Create(&postFile)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> Find(&postFile)", postFile)
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Find(&postFile)", bcnmafiacommon.E001201098, bcnmafiacommon.E001201098Caus, bcnmafiacommon.E001201098Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> Find(&postFile)", postFile)
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Find(&postFile)", bcnmafiacommon.E001201099, bcnmafiacommon.E001201099Caus, bcnmafiacommon.E001201099Msg, errors.New("공지사항 수정시 첨부파일 등록 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		}
	}

	// !! 게시물의 투표 등록, 수정, 삭제 불가함. 게시글 등록과 함께 투표가 시작되므로 본문내용만 변경 가능함.

	reply.BrdNo = cartNBrdNEnty.BrdNo
	reply.BrdTypCd = cartNBrdNEnty.BrdTypCd
	reply.BltnNo = cartPost.BltnNo
	if err != nil {
		return reply, true, "", err.Error()
	} else {
		return reply, true, "", ""
	}
}

// CartNotiMttrDel : CART-19-005	공지사항  삭제  요청
// @Summary :
// @Description :
func CartNotiMttrDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrDelReq) (bmlmafiacart.CartNotiMttrDelReply, bool, string, string) {
	var (
		reply         bmlmafiacart.CartNotiMttrDelReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		srvrTime      time.Time
		err           error
		enc           *utility.ErrNCode

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-19-005	공지사항  삭제  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrDel --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrDel --> cartNBrdNEnty", cartNBrdNEnty)

	// 게시판 종류 확인
	if strings.Compare(cartNBrdNEnty.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrDel --> Compare()", bcnmafiacommon.E001201113, bcnmafiacommon.E001201113Caus, bcnmafiacommon.E001201113Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	crdValid = db.Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, cartNBrdNEnty.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart where cart_reg_id = ? and mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, cartNBrdNEnty.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth where del = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY).
		Find(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrDel Find(&cartPost)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrDel --> Find(&cartPost)", cartPost)

	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrDel --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 자신의 글인지 확인
	if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrDel --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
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

// OnlneCherListInq : CART-20-001	한줄응원  목록  조회
// @Summary :
// @Description :
func OnlneCherListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherListInqReq) (bmlmafiacart.OnlneCherListInqReply, bool, string, string) {
	var (
		reply     bmlmafiacart.OnlneCherListInqReply
		cartNEnty bmlmafiacart.CartNEnty
		posts     []bmlmafiacart.PostForOnlneCherListInq
		err       error
		enc       *utility.ErrNCode
		crdValid  *gorm.DB
		rlseYn    = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr    = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherListInq --> cartNEnty", cartNEnty)

	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `Regdt desc`)).
		Select(`cart_brd.brd_no 													BrdNo
					, cart_brd.brd_typ_cd 												BrdTypCd
					, cart_post.bltn_no 												BltnNo
					, mmb_info.mmb_no 													PostMmbNo
					, mmb_info.mmb_st_cd 												PostMmbStCd
					, mmb_info.nick 													PostMmbNick
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 			BlkMmbYn
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, '')	PostCtt
					, cart_post.coment_tot_cnt 											ComentCnt
					, nci.img_logic_path 												PostMmbProfNftCrdImgUrl
					, mps.sympty_icon_cd 												SymptyIconCd
					, mps_post.cnt														SymptyCnt
					, cart_post.regdt													Regdt
					`).
		// 게시물 상태 : 게시중
		Table(`(select * from cart_post where post_st_cd = ?) cart_post`, bcnmafiacart.CartPosting).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cart_post.cart_post_reg_id`).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_brd.brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cart_brd
              		on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`,
			bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
              		on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cart_post.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자
		Joins(`inner join (select * from mmb_info) mmb_info 
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nci
					on nci.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY)
	}
	crdValid = crdValid.Where(`cart_post.ctt like ? escape ? or mmb_info.nick like ? escape ?`,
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

// OnlneCherInfoInq : CART-20-002	한줄응원  정보  조회
// @Summary :
// @Description :
func OnlneCherInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherInfoInqReq) (bmlmafiacart.OnlneCherInfoInqReply, bool, string, string) {
	var (
		reply         bmlmafiacart.OnlneCherInfoInqReply
		cartNEnty     bmlmafiacart.CartNEnty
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
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherInfoInq --> cartNEnty", cartNEnty)

	// 게시물이 조회되지 않은 경우 게시판 공개여부 확인 확인
	cardBrd.CartRegId = cartNEnty.CartRegId
	cardBrd.BrdNo = pRequest.BrdNo
	crdValid = db.Find(&cardBrd, &cardBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !getJoinedYNCart(cartNEnty.CartNtryStCd) && strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Compare(cardBrd.RlseYn, bcnmafiacart.FlagN)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 게시판 종류 확인
	if strings.Compare(cardBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Compare()", bcnmafiacommon.E001201109, bcnmafiacommon.E001201109Caus, bcnmafiacommon.E001201109Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = db.Select(`cart_post.cart_post_reg_id 										CartPostRegId
								, cart_post.post_st_cd 												CartPostStCd
								, cart_brd.brd_no 													BrdNo
								, cart_brd.brd_typ_cd 												BrdTypCd
								, cart_post.bltn_no 												BltnNo
								, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, '')	PostCtt
								, mmb_info.mmb_no 													PostMmbNo
								, mmb_info.mmb_st_cd 												PostMmbStCd
								, nft_crd_img.img_logic_path 										PostMmbProfNftCrdImgUrl
								, mmb_info.nick 													PostMmbNick
								, cart_post.regdt													PostRegdt
								, cart_post.coment_tot_cnt 											ComentTotCnt
								, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 			BlkMmbYn
								`).
		// 게시물 상태 : 게시중
		Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cart_post`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_brd.brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEnty.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY)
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
	if enc = getErrorMsgForCartPostSt(pMmbInfo, onlneCherInfo.CartPostRegId, onlneCherInfo.CartPostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherInfoInq --> getErrorMsgForCartPostSt()", enc.Error())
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
	err = db.Select(`mmb_info.mmb_no 					SymptyMmbNo
						, nft_crd_img.img_logic_path 		SymptyMmbProfNftCrdImgUrl
						, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
						`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, onlneCherInfo.CartPostRegId). // 게시물등록아이디
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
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
                     , mmb_info.mmb_no            				ComentMmbNo
                     , mmb_info.mmb_st_cd            			ComentMmbStCd
                     , mmb_info.nick              				ComentMmbNick
                     , post_coment.coment_lvl     				ComentLvl
                     , nft_crd_img.img_logic_path 				ComentMmbProfNftCrdImgUrl
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
					 , post_coment.del_yn 		  				ComentDelYn
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
                     , post_coment.regdt          				Regdt`).
			Model(&postComent).
			Joins(`left join post_coment pc
						on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
			Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 						on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ?) cart
						on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
			Joins(`inner join mmb_info
						on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
			Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         				on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`left join nft_crd_img
						on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`)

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

// OnlneCherReg : CART-20-003	한줄응원  등록  요청
// @Summary :
// @Description :
func OnlneCherReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherRegReq) (bmlmafiacart.OnlneCherRegReply, bool, string, string) {
	var (
		reply         bmlmafiacart.OnlneCherRegReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		ntryCart      dbmlmafiacart.MmbNtryCart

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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-20-003	한줄응원  등록  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherReg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherReg --> cartNBrdNEnty", cartNBrdNEnty)

	// 한줄응원 게시판여부 확인
	if cartNBrdNEnty.BrdTypCd != bcnmafiacart.CartBrdTypeSingleLine {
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

	//-- 한줄응원 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = &sql.NullString{}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = bcnmafiacart.FlagN
	cartPost.VotYn = bcnmafiacart.FlagN
	cartPost.FileTotCnt = 0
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
	scoreInt, enc = GetScorAndAddHistory(tx, bcnmafiacart.PostRegScor, pMmbInfo, cartNBrdNEnty.CartRegId, srvrTime)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	ntryCart.CartRegId = cartNBrdNEnty.CartRegId
	ntryCart.MmbRegId = cartNBrdNEnty.MmbRegId
	// 점수
	ntryCart.CartAcqsScor = cartNBrdNEnty.CartAcqsScor + scoreInt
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
	pushMsgData.CartNm = cartNBrdNEnty.CartNm
	pushMsgData.BrdNm = cartNBrdNEnty.BrdNm
	pushMsgData.BltnatclTitle = getPushTitle(cartPost.Title.String, cartPost.Ctt)
	pushMsgData.CartNo = cartNBrdNEnty.CartNo
	pushMsgData.BrdNo = cartNBrdNEnty.BrdNo
	pushMsgData.BrdTypCd = cartNBrdNEnty.BrdTypCd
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
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.Pinnumbersettupcompl).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherReg -> Scan(&pushMsgTrmsInfos)", bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg, err)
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

	reply.BrdNo = cartNBrdNEnty.BrdNo
	reply.BrdTypCd = cartNBrdNEnty.BrdTypCd
	reply.BltnNo = cartPost.BltnNo

	return reply, true, "", ""
}

// OnlneCherChg : CART-20-004	한줄응원  수정  요청
// @Summary :
// @Description :
func OnlneCherChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherChgReq) (bmlmafiacart.OnlneCherChgReply, bool, string, string) {
	var (
		reply         bmlmafiacart.OnlneCherChgReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		srvrTime      time.Time
		err           error
		enc           *utility.ErrNCode

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-20-004	한줄응원  수정  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherChg --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherChg --> cartNBrdNEnty", cartNBrdNEnty)

	// 게시판 종류 확인
	if strings.Compare(cartNBrdNEnty.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherChg", bcnmafiacommon.E001201109, bcnmafiacommon.E001201109Caus, bcnmafiacommon.E001201109Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	err = db.Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, cartNBrdNEnty.CartRegId, bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart where cart_reg_id = ? and mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, cartNBrdNEnty.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth where chg = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY).
		Find(&cartPost).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherChg --> Find(&cartPost)", bcnmafiacommon.E001201102, bcnmafiacommon.E001201102Caus, bcnmafiacommon.E001201102Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherChg --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherChg --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 자신의 글인지 확인
	if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherChg --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	//-- 한줄응원 등록
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	//cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	//cartPost.Title = ""
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	// 한줄응원에는 다음 주석들의 내용이 포함되지 않음
	//cartPost.FileApndYn = pRequest.FileApndYn
	//cartPost.VotYn = pRequest.VotYn
	//cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	//cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 수단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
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

	reply.BrdNo = cartNBrdNEnty.BrdNo
	reply.BrdTypCd = cartNBrdNEnty.BrdTypCd
	reply.BltnNo = cartPost.BltnNo

	return reply, true, "", ""
}

// OnlneCherDel : CART-20-005	한줄응원  삭제  요청
// @Summary :
// @Description :
func OnlneCherDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnlneCherDelReq) (bmlmafiacart.OnlneCherDelReply, bool, string, string) {
	var (
		reply         bmlmafiacart.OnlneCherDelReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		srvrTime      time.Time
		err           error
		enc           *utility.ErrNCode

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, enc = /*CART-20-005	한줄응원  삭제  요청*/ getCartNBrdNEntryAfterCheckPostAuth(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherDel --> getCartNBrdNEntryAfterCheckPostAuth()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherDel --> cartNBrdNEnty", cartNBrdNEnty)

	// 게시판 종류 확인
	if strings.Compare(cartNBrdNEnty.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherDel", bcnmafiacommon.E001201109, bcnmafiacommon.E001201109Caus, bcnmafiacommon.E001201109Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	err = db.Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, cartNBrdNEnty.CartRegId, bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart where cart_reg_id = ? and mmb_reg_id = ?) mnc
					on mnc.cart_reg_id = cart.cart_reg_id`, cartNBrdNEnty.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth where del = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id
					and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY).
		Find(&cartPost).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherDel --> Find(&cartPost)", bcnmafiacommon.E001201102, bcnmafiacommon.E001201102Caus, bcnmafiacommon.E001201102Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherDel --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherDel --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 자신의 글인지 확인
	if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherDel --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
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

// ImgSizeMap 접속구분코드별 이미지 종류에 따른 이미지 해상도 매핑 - 접속구분코드:경로꼬리:이미지 종류(회원프로필/사용자확인프로필/마이프로필/카르텔상단배경/카르텔메인배너/게시물목록/가입카르텔목록/게시물목록회원프로필/댓글프로필/좋아요프로필)
// ex) string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent])
var ImgSizeMap = map[string]map[bcnmafiacart.PathTail]map[bcnmafiacart.ImgType]bcnmafiacart.ImgApply{
	// 웹
	bcnmafiamem.CntnDvWeb: {
		// CART-01-001	카르텔  메인  통합  검색
		bcnmafiacart.PathtailCartlmainunifysearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForPc,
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
		},
		// CART-02-001	카르텔  통합  검색
		bcnmafiacart.PathtailCartlunifysearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도 - 설계미비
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
		},
		// CART-03-001	카르텔  메인  정보  조회
		bcnmafiacart.PathtailCartlmaininfoinquiry: {
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForPc,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
		},
		// CART-03-002	추천  카르텔  목록  조회
		bcnmafiacart.PathtailRecomcartllistinquiry: {
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForPc,
		},
		// CART-04-001	카르텔  정보  조회
		bcnmafiacart.PathtailCartlinfoinquiry: {
			// 카르텔홈	상단 배경 이미지
			bcnmafiacart.ImgTypeTopBackgroundAtCartHome: bcnmafiacart.ImgApplyTopBackgroundAtCartHomeForPc,
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForPc,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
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
		},
		// CART-15-006	댓글 정보 조회
		bcnmafiacart.PathtailPostcommentinfoinquiry: {
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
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
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
		},
		// CART-17-008 게시판 게시물 목록 조회
		bcnmafiacart.PathtailBoardpostlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
		},
		// CART-19-002	공지사항  정보  조회
		bcnmafiacart.PathtailNoticemttrsinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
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
		},
		// COM-02-007	회원 가입 카르텔 게시물 목록 조회
		bcnmafiacart.PathtailMemberentrycartlpostlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
		},
	},
	// 앱
	bcnmafiamem.CntnDvApp: {
		// CART-01-001	카르텔  메인  통합  검색
		bcnmafiacart.PathtailCartlmainunifysearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForMobile,
		},
		// CART-01-002	전체  회원  목록  검색
		bcnmafiacart.PathtailAllmemberlistsearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
		},
		// CART-01-003	전체  카르텔  목록  조회
		bcnmafiacart.PathtailAllcartllistinquiry: {
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForMobile,
		},
		// CART-02-001	카르텔  통합  검색
		bcnmafiacart.PathtailCartlunifysearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 첨부파일의 해상도 - 설계미비
		},
		// CART-02-002	카르텔  회원  검색
		bcnmafiacart.PathtailCartlmembersearch: {
			// 사용자 확인 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtMmbChk: bcnmafiacart.ImgApplyProfileAtMemberForBoth,
		},
		// CART-02-002	카르텔  회원  검색
		bcnmafiacart.PathtailCartlpostsearch: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
		},
		// CART-03-001	카르텔  메인  정보  조회
		bcnmafiacart.PathtailCartlmaininfoinquiry: {
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForMobile,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
		},
		// CART-03-002	추천  카르텔  목록  조회
		bcnmafiacart.PathtailRecomcartllistinquiry: {
			// 가입 카르텔 목록 이미지 - 카르텔 목록 이미지가 없어서 대체함.
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForMobile,
		},
		// CART-04-001	카르텔  정보  조회
		bcnmafiacart.PathtailCartlinfoinquiry: {
			// 카르텔홈	상단 배경 이미지
			bcnmafiacart.ImgTypeTopBackgroundAtCartHome: bcnmafiacart.ImgApplyTopBackgroundAtCartHomeForMobile,
			// 가입 카르텔 목록 이미지
			bcnmafiacart.ImgTypeCartNtryList: bcnmafiacart.ImgApplyCartNtryListForMobile,
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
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
		},
		// CART-15-006	댓글 정보 조회
		bcnmafiacart.PathtailPostcommentinfoinquiry: {
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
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
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
		},
		// CART-17-008 게시판 게시물 목록 조회
		bcnmafiacart.PathtailBoardpostlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
		},
		// CART-19-002	공지사항  정보  조회
		bcnmafiacart.PathtailNoticemttrsinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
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
		},
		// COM-02-007	회원 가입 카르텔 게시물 목록 조회
		bcnmafiacart.PathtailMemberentrycartlpostlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
		},
	},
}

// ImgSizeMapV120
var ImgSizeMapV120 = map[string]map[bcnmafiacart.PathTail]map[bcnmafiacart.ImgType]bcnmafiacart.ImgApply{
	// 웹
	bcnmafiamem.CntnDvWeb: {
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
		},
		// CART-19-002	공지사항  정보  조회
		bcnmafiacart.PathtailNoticemttrsinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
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
		},
		// SSC-02-001	구독 게시물 정보 조회
		bcnmafiacart.PathtailSubscrppostinfoinquiry: {
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForPc,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
		// SSC-02-002	구독 게시물 등록 요청 (CART-17-003	게시물  등록  요청, CART-17-004	게시물  수정  요청, SSC-02-003	구독 게시물 수정 요청 함께 사용)
		bcnmafiacart.PathtailSubscrppostreg: {
			// 게시물 목록 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostListFile: bcnmafiacart.ImgApplyApndAtPostListFileForPc,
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
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForPc,
		},
	},
	// 앱
	bcnmafiamem.CntnDvApp: {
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
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
		},
		// CART-17-008 게시판 게시물 목록 조회
		bcnmafiacart.PathtailBoardpostlistinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
		},
		// CART-19-002	공지사항  정보  조회
		bcnmafiacart.PathtailNoticemttrsinfoinquiry: {
			// 게시물 목록 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostList: bcnmafiacart.ImgApplyProfileAtPostListForBoth,
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
			// 좋아요 목록 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostSympaty: bcnmafiacart.ImgApplyProfileAtPostSympatyForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyProfileAtPostComentForBoth,
			// 댓글 작성 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComentImg: bcnmafiacart.ImgApplyProfileAtPostComentForMobile,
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
		},
		// SSC-02-001	구독 게시물 정보 조회
		bcnmafiacart.PathtailSubscrppostinfoinquiry: {
			// 게시물 상세 페이지 등록 이미지
			bcnmafiacart.ImgTypeApndAtPostDetailFile: bcnmafiacart.ImgApplyApndAtPostDetailFileForMobile,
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
	},
}

func init() {
	// 모바일 웹 이미지는 앱 이미지와 동일
	ImgSizeMap[bcnmafiamem.CntnDvMblWeb] = ImgSizeMap[bcnmafiamem.CntnDvApp]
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
		return refreshCartMmbGrd, false, enc.Code(), enc.Msg()
	}
	// 운영자는 등급과 무관
	if strings.Compare(cartNEntyV110.CartMmbDvCd, bcnmafiacart.CartMmbDvAdmin) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> CartMmbDvMaster", bcnmafiacommon.E001201150, bcnmafiacommon.E001201150Caus, bcnmafiacommon.E001201150Msg, nil)
		return refreshCartMmbGrd, false, enc.Code(), enc.Msg()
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
		return refreshCartMmbGrd, false, enc.Code(), enc.Msg()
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

		sscrpYN bool // 구독 적용 여부
	)

	// 회원가입상태 확인
	enc = checkJoined(db, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> checkJoined()", enc.Error())
		return cartNBrdNEntyV110, enc
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	if strings.Compare(useConfig.SystemMode, bcncommon.SystemModeLocal) == 0 ||
		strings.Compare(useConfig.SystemMode, bcncommon.SystemModeDev) == 0 {
		sscrpYN = true
	}

	crdValid = db
	if sscrpYN {
		crdValid = crdValid.Select(`c.cart_reg_id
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
							`)
	} else {
		crdValid = crdValid.Select(`c.cart_reg_id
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
							`)
	}

	crdValid = crdValid.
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
					and mncai.mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.AdminAppottStY)
	if sscrpYN {
		crdValid = crdValid.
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
				pCartNo, bcnmafiacart.SscrpPlanStSale, pMmbInfo.MmbRegId, bcnmafiacart.MmbSscrpStSubscribing,
				bcnmafiacart.DBDateTimeFormat, srvrTime, bcnmafiacart.DBDateTimeFormat,
				bcnmafiacart.DBDateTimeFormat, srvrTime, bcnmafiacart.DBDateTimeFormat)
	}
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

		sscrpYN bool // 구독 적용 여부
	)

	// 회원의 가입상태 확인
	enc = checkJoined(db, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuthV110 --> checkJoined()", enc.Error())
		return cartNEntyV110, enc
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	if strings.Compare(useConfig.SystemMode, bcncommon.SystemModeLocal) == 0 ||
		strings.Compare(useConfig.SystemMode, bcncommon.SystemModeDev) == 0 {
		sscrpYN = true
	}

	crdValid = db
	if sscrpYN {
		crdValid = crdValid.Select(`c.cart_reg_id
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
							`)
	} else {
		crdValid = crdValid.Select(`c.cart_reg_id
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
							`)
	}

	crdValid = crdValid.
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
					and mncai.mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.AdminAppottStY)
	if sscrpYN {
		crdValid = crdValid.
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
				pCartNo, bcnmafiacart.SscrpPlanStSale, pMmbInfo.MmbRegId, bcnmafiacart.MmbSscrpStSubscribing,
				bcnmafiacart.DBDateTimeFormat, srvrTime, bcnmafiacart.DBDateTimeFormat,
				bcnmafiacart.DBDateTimeFormat, srvrTime, bcnmafiacart.DBDateTimeFormat)
	}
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
	case bcnmafiacart.CartPostTempSave:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartPostSt", bcnmafiacommon.E001201017, bcnmafiacommon.E001201017Caus, bcnmafiacommon.E001201017Msg, nil)
	case bcnmafiacart.CartPostDeleted:
		return enc.NewTxSuccess(pMmbInfo, "getErrorMsgForCartPostSt", bcnmafiacommon.E001201018, bcnmafiacommon.E001201018Caus, bcnmafiacommon.E001201018Msg, nil)
	}

	return enc
}

// 게시물 첨부파일 처리를 위한 임시 경로
type tmpPostFileUrl struct {
	orgUrl     string // 임시파일의 원본
	targetPath string // 임시파일 임시디렉토리의 경로
	destUrl    string // 임시파일들의 최종 게시물파일 경로
	destPath   string // 임시파일들의 최종 게시물파일 경로
}

func changePostFiles(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, /*s3 *file.S3InfoForUpdateSingleDir,*/
	cartPost dbmlmafiacart.CartPost, postFiles []dbmlmafiacart.PostFile, pRequestFileApndYn string, pRequestPostFiles []bmlmafiacart.PostFileForPostChg, isMovedFiles *bool) (enc *utility.ErrNCode) {
	// 요청파일목록에 신규로 추가된 파일들 처리를 위한 구조체
	var (
		s3Info                    *utility.S3Info
		err                       error
		orgDir, backupDir         []string
		exists, movedFiles        bool
		orgDirPath, backupDirPath string
		destPostFile              dbmlmafiacart.PostFile   // 최종파일
		destPostFiles             []dbmlmafiacart.PostFile // 최종 파일 목록
		deletePostFileUrls        []string                 // 삭제해야할 원본파일들 경로 목록 - 요청파일목록에 없어진 파일들
		tmpPostFileUrls           []tmpPostFileUrl
		tmpPostFileUrl            tmpPostFileUrl
		srvrTime                  time.Time

		crdValid *gorm.DB
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	s3Info = utility.NewS3InfoByKey(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// 첨부파일여부 확인
	if strings.Compare(pRequestFileApndYn, bcnmafiacart.FlagN) == 0 {
		// 첨부파일을 모두 삭제

		// 첨부파일 목록에서 삭제할 파일목록 생성
		for _, v := range postFiles {
			deletePostFileUrls = append(deletePostFileUrls, v.FileLogicPath)
		}

		// 삭제
		if len(deletePostFileUrls) > 0 {
			// DB에서 파일경로
			crdValid = tx.Delete(&postFiles)
			err = crdValid.Error
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> Delete(&postFiles)", bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg, err)
				return
			}
			if crdValid.RowsAffected != int64(len(deletePostFileUrls)) {
				enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> Delete(&postFiles)", bcnmafiacommon.E001201156, bcnmafiacommon.E001201156Caus, bcnmafiacommon.E001201156Msg, nil)
				return
			}
			crdValid = nil

			// 파일삭제
			s3Info.DeleteObjects(deletePostFileUrls)
		}
		return
	} else if strings.Compare(pRequestFileApndYn, bcnmafiacart.FlagY) == 0 {
		// 아래 첨부파일 처리 진행
	} else {
		enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> pRequestFileApndYn", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg, errors.New("첨부파일여부 : "+pRequestFileApndYn))
		return
	}

	// 1. 모든 파일 백업
	// 원본 디렉토리
	orgDir = []string{bcnmafiamem.FileUploadPostFile, cartPost.BltnNo}
	// TODO 마지막에 / 슬러시를 조인해야하는 것이 과연 맞나? 확인 필요
	orgDirPath = strings.Join(orgDir, "/")
	// 백업 디렉토리
	backupDir = append(orgDir, bcnmafiacart.BackupDirName)
	// TODO 마지막에 / 슬러시를 조인해야하는 것이 과연 맞나? 확인 필요
	backupDirPath = strings.Join(backupDir, "/")

	// 원본 파일을 백업
	err = s3Info.CopyAllFilesDir(orgDirPath, backupDirPath)
	if err != nil {
		return
	}

	// 2. 디비파일목록에서 요청파일목록 기준으로 삭제할 파일목록을 생성
	for _, v := range postFiles {
		for _, w := range pRequestPostFiles {
			if strings.Compare(v.FileLogicPath, w.PostFileUrl) == 0 &&
				strings.Compare(v.ApndFileDvCd, w.PostApndFileDvCd) == 0 {
				exists = true
				break
			}
			// 요청파일목록에 없으면 디비파일을 삭제할 목록으로 추가
			if !exists {
				deletePostFileUrls = append(deletePostFileUrls, v.FileLogicPath)
			}
		}
	}

	// 3. 요청첨부파일 목록을 복제하여 최종파일목록을 생성
	var (
		tmpPath  string
		tmpPaths []string
		destPath string
	)
	for i, x := range pRequestPostFiles {
		destPostFile.ApndFileDvCd = x.PostApndFileDvCd
		destPostFile.FileLogicPath = x.PostFileUrl
		// 4. 최종파일목록의 첨부파일 중 임시디렉토리 파일들을 최종경로로 변경하고 임시디렉토리 파일을 최종경로로 이동할 파일목록을 생성
		// 버킷경로 제거하여 순수 디렉토리 경로만 남김
		tmpPath = strings.ReplaceAll(x.PostFileUrl, s3Info.GetBucketDomainUri(), "")
		// tmpPath 는 앞에 / 가 있으므로 0번지에는 빈값이 들어감
		tmpPaths = strings.Split(tmpPath, "/")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> tmpPaths", tmpPaths)

		// 요청정보의 경로로 임시디렉토리인지 원본인지 확인
		if strings.Compare(tmpPaths[2], cartPost.BltnNo) == 0 {
			// 게시물번호이면 기존 파일이므로 그대로 진행
			destPath = x.PostFileUrl
		} else if strings.Compare(tmpPaths[2], x.PostApndFileDvCd) == 0 {
			// 첨부파일구분코드이면 임시파일이므로
			// 최종 저장되어야 하는 경로로 변경
			tmpPostFileUrl.orgUrl = x.PostFileUrl
			destPath = s3Info.GetBucketDomainUri() + "/" + orgDirPath + "/" + tmpPaths[len(tmpPaths)-1]
			tmpPostFileUrl.targetPath = strings.ReplaceAll(x.PostFileUrl, s3Info.GetBucketDomainUri()+"/", "")
			tmpPostFileUrl.destUrl = destPath
			tmpPostFileUrl.destPath = orgDirPath + "/" + tmpPaths[len(tmpPaths)-1]
			tmpPostFileUrls = append(tmpPostFileUrls, tmpPostFileUrl)
		} else {
			// 요청정보 오류임
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> i", i)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> x.PostFileUrl", x.PostFileUrl)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> tmpPaths[1]", tmpPaths[2])
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> cartPost.BltnNo", cartPost.BltnNo)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> x.PostApndFileDvCd", x.PostApndFileDvCd)
			enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> pRequestPostFiles", bcnmafiacommon.E001201157, bcnmafiacommon.E001201157Caus, bcnmafiacommon.E001201157Msg, nil)
			return
		}
		destPostFile.FileLogicPath = destPath
		destPostFile.CartPostRegId = cartPost.CartPostRegId
		destPostFile.RegSeq = int64(i)
		destPostFile.Regdt = srvrTime
		destPostFile.Regr = pMmbInfo.MmbRegId
		destPostFiles = append(destPostFiles, destPostFile)
	}

	// 5. 최종파일목록을 디비에 저장
	// 5-1. 디비에서 파일목록 삭제
	if len(postFiles) > 0 {
		crdValid = tx.Delete(&postFiles)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> Delete(&postFiles)", bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg, err)
			return
		}
		if crdValid.RowsAffected != int64(len(deletePostFileUrls)) {
			enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> Delete(&postFiles)", bcnmafiacommon.E001201156, bcnmafiacommon.E001201156Caus, bcnmafiacommon.E001201156Msg, nil)
			return
		}
		crdValid = nil
	}

	// 5-2. 디비 파일목록 저장
	if len(destPostFiles) > 0 {
		crdValid = tx.Create(&destPostFiles)
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> Create(&destPostFile)", destPostFile)
			enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> Create(&destPostFile)", bcnmafiacommon.E001201158, bcnmafiacommon.E001201158Caus, bcnmafiacommon.E001201158Msg, err)
			return
		}
		if crdValid.RowsAffected != int64(len(destPostFiles)) {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> Create(&destPostFile)", destPostFile)
			enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> Create(&destPostFile)", bcnmafiacommon.E001201085, bcnmafiacommon.E001201085Caus, bcnmafiacommon.E001201085Msg, errors.New("공지사항 수정시 첨부파일 등록 실패"))
			return
		}
		crdValid = nil
	}

	// 오류시 디비 롤백
	// 6. 2번 태깅된 파일들 삭제
	// 오류시 첨부파일 모두 삭제하고 백업파일로 복구, 디비 롤백
	if len(deletePostFileUrls) > 0 {
		s3Info.DeleteObjects(deletePostFileUrls)
	}
	// 7. 5의 임시파일들 목록에 의해 파일들 이동
	// 오류시 첨부파일 모두 삭제하고 백업파일로 복구, 디비 롤백
	if len(tmpPostFileUrls) > 0 {
		var out *s3.CopyObjectOutput
		for _, y := range tmpPostFileUrls {
			// 해당 파일 존재 유무 확인
			_, _, _, exists, err = s3Info.ExistsObject(tmpPostFileUrl.orgUrl)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> ExistsObject(tmpPostFileUrl.orgUrl) tmpPostFileUrl.orgUrl", tmpPostFileUrl.orgUrl)
				enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> ExistsObject(z.FileLogicPath)", bcnmafiacommon.E001201160, bcnmafiacommon.E001201160Caus, bcnmafiacommon.E001201160Msg, err)
				return
			}
			// 대상 파일들을 목적지 디렉토리로 복제
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> CopyObject(y.targetPath, y.destUrl) y.targetPath", y.targetPath)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> CopyObject(y.targetPath, y.destUrl) y.destUrl", y.destUrl)
			out, err = s3Info.CopyObject(y.targetPath, y.destPath)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> CopyObject(y.targetPath, y.destUrl) out", out)
				enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> CopyObject(y.targetPath, y.destUrl)", bcnmafiacommon.E001201159, bcnmafiacommon.E001201159Caus, bcnmafiacommon.E001201159Msg, err)
				return
			}
			// 대상 파일을 삭제 - 삭제 오류는 별도의 처리 하지 않음
			s3Info.DeleteObject(y.targetPath)
		}
	}

	movedFiles = true
	isMovedFiles = &movedFiles

	// 8. 최종 파일 검증
	for _, z := range destPostFiles {
		// 해당 파일 존재 유무 확인
		_, _, _, exists, err = s3Info.ExistsObject(z.FileLogicPath)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> ExistsObject(z.FileLogicPath) z.FileLogicPath", z.FileLogicPath)
			enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> ExistsObject(z.FileLogicPath)", bcnmafiacommon.E001201160, bcnmafiacommon.E001201160Caus, bcnmafiacommon.E001201160Msg, err)
			return
		}
		if !exists {
			err = errors.New("not exists file")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "changePostFiles --> ExistsObject(z.FileLogicPath) z.FileLogicPath", z.FileLogicPath)
			enc = enc.NewTxSuccess(pMmbInfo, "changePostFiles --> ExistsObject(z.FileLogicPath)", bcnmafiacommon.E001201161, bcnmafiacommon.E001201161Caus, bcnmafiacommon.E001201161Msg, err)
			return
		}
	}

	// 9. 백업 제거
	s3Info.DeleteObject(backupDirPath)

	return
}

func changePostFilesRollback(cartPost dbmlmafiacart.CartPost) (enc *utility.ErrNCode) {
	var (
		s3Info         *utility.S3Info
		filesInTargets []string
		err            error
		orgDir         []string
		orgDirPath     string
	)

	s3Info = utility.NewS3InfoByKey(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// 원본 디렉토리
	orgDir = []string{bcnmafiamem.FileUploadPostFile, cartPost.BltnNo}
	orgDirPath = strings.Join(orgDir, "/")

	filesInTargets, err = s3Info.GetItems(orgDirPath + "/")
	if filesInTargets == nil || err != nil {
		return
	}

	s3Info.DeleteObjects(filesInTargets)

	// 백업 -> 원본
	err = s3Info.CopyAllFilesDir(orgDirPath+"/"+bcnmafiacart.BackupDirName, orgDirPath)
	if err != nil {
		return
	}

	return
}

func changePostFiles1(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, s3 *file.S3InfoForUpdateSingleDir,
	cartPost dbmlmafiacart.CartPost, postFiles []dbmlmafiacart.PostFile, pRequestPostFiles []bmlmafiacart.PostFileForPostChg) (enc *utility.ErrNCode) {
	var (
		postFile        dbmlmafiacart.PostFile
		actionPostFiles []bmlmafiacart.DBPostFileForPostChg

		err error

		crdValid *gorm.DB
		srvrTime time.Time
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	// 첨부파일 수정규칙
	// 1. DB첨부파일이 요청정보의 첨부파일 중 하나와 일치한다면 유지 (ActionTypeKeep)
	// 2. DB첨부파일이 요청정보의 첨부파일 중 하나라도 일치하는 것이 없다면 삭제 (ActionTypeDel) - 수정일 수도 있지만, 요청정보에 수정한다는 정보가 없기 때문에 삭제하고 신규등록
	// 3. 요청정보의 첨부파일이 DB첨부파일과 일치하는 항목이 있다면 유지 (1번과 같은항목임 - ActionTypeKeep)
	// 4. 요청정보의 첨부파일이 DB첨부파일과 일치하는 것이 없다면 신규 추가 (ActionTypeMove - s3 에서는 임시파일로 파일 저장되어 있기 때문임)

	var added bool
	// 기존 게시물 첨부파일을 요청의 첨부파일과 일치하는 항목들과 일치하지 않는 항목 분류
	for _, v := range postFiles {
		added = false
		for _, w := range pRequestPostFiles {
			// 1. 동일 경로가 있다면 ActionTypeKeep
			if strings.Compare(v.FileLogicPath, w.PostFileUrl) == 0 &&
				strings.Compare(v.ApndFileDvCd, w.PostApndFileDvCd) == 0 {
				actionPostFiles = append(actionPostFiles, bmlmafiacart.DBPostFileForPostChg{
					Action:   string(file.ActionTypeKeep),
					PostFile: v,
				})
				added = true
			}
		}
		// 2. 일치하는 경로가 없다면 ActionTypeDel
		if !added {
			actionPostFiles = append(actionPostFiles, bmlmafiacart.DBPostFileForPostChg{
				Action:   string(file.ActionTypeDel),
				PostFile: v,
			})
		}
	}

	// 요청정보의 첨부파일이 db의 첨부파일에 포함되지 않은 것들은 모두 신규 추가임 - 수정일 수도 있겠지만, 수정여부를 요청정보에서 받지 않기 때문에 무조건 신규추가임
	for _, x := range pRequestPostFiles {
		added = false
		for _, y := range postFiles {
			// 3. 동일 경로가 있다면 ActionTypeKeep - 위에서 actionPostFiles 추가하였기에 여기서는 중복 추가하지 않음
			if strings.Compare(x.PostFileUrl, y.FileLogicPath) == 0 &&
				strings.Compare(x.PostApndFileDvCd, y.ApndFileDvCd) == 0 {
				added = true
			}
		}
		// 4. 일치하는 것이 없다면 ActionTypeMove
		if !added {
			actionPostFiles = append(actionPostFiles, bmlmafiacart.DBPostFileForPostChg{
				Action:             string(file.ActionTypeMove),
				PostFileForPostChg: x,
			})
		}
	}

	// 기존의 첨부파일 목록 삭제
	crdValid = tx.Delete(&postFiles)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Updates(&cartPost)", bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg, err)
		return
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Updates(&cartPost)", bcnmafiacommon.E001201156, bcnmafiacommon.E001201156Caus, bcnmafiacommon.E001201156Msg, nil)
		return
	}
	crdValid = nil

	postFiles = []dbmlmafiacart.PostFile{}

	// 병합된 첨부파일 각 액션에 해당하는 처리
	for i, z := range actionPostFiles {
		switch z.Action {
		case string(file.ActionTypeMove):
			// 첨부파일 신규
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			// 첨부파일구분코드 검사
			b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, z.PostFileForPostChg.PostApndFileDvCd)
			if !b {
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> v.PostApndFileDvCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
				return
			}
			postFile.ApndFileDvCd = z.PostFileForPostChg.PostApndFileDvCd

			// s3 파일의 목적지 경로만 받음 - 파일 처리는 없음
			postFile.FileLogicPath, err = s3.MakeDestUrlMoveFileBefore(file.FilAction(z.Action), z.PostFileForPostChg.PostFileUrl, "", bcnmafiamem.FileUploadPostFile, cartPost.BltnNo)
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "AwsS3UploadLocalFile --> os.Open", bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg, err)
				return
			}

			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId

			postFiles = append(postFiles, postFile)
		case string(file.ActionTypeDel):
			// 첨부파일 삭제
			_, err = s3.MakeDestUrlMoveFileBefore(file.FilAction(z.Action), z.PostFile.FileLogicPath, "")
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "AwsS3UploadLocalFile --> os.Open", bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg, err)
				return
			}
		case string(file.ActionTypeKeep):
			// 첨부파일 유지
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			postFile.ApndFileDvCd = z.PostFile.ApndFileDvCd

			// s3 파일의 목적지 경로만 받음 - 파일 처리는 없음
			postFile.FileLogicPath, err = s3.MakeDestUrlMoveFileBefore(file.FilAction(z.Action), z.PostFile.FileLogicPath, "", bcnmafiamem.FileUploadPostFile, cartPost.BltnNo)
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "AwsS3UploadLocalFile --> os.Open", bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg, err)
				return
			}

			postFile.Regdt = cartPost.Regdt
			postFile.Regr = cartPost.Regr

			postFiles = append(postFiles, postFile)
		}
		postFile.InitPostFile()
	}

	// 게시물 첨부파일 등록
	if len(postFiles) > 0 {
		crdValid = tx.Clauses(clause.OnConflict{
			UpdateAll: true,
		}).Create(&postFiles)
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> Find(&postFile)", postFile)
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Find(&postFile)", bcnmafiacommon.E001201098, bcnmafiacommon.E001201098Caus, bcnmafiacommon.E001201098Msg, err)
			return
		}
		if crdValid.RowsAffected < int64(len(postFiles)) {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> Find(&postFile)", postFile)
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Find(&postFile)", bcnmafiacommon.E001201099, bcnmafiacommon.E001201099Caus, bcnmafiacommon.E001201099Msg, errors.New("공지사항 수정시 첨부파일 등록 실패"))
			return
		}
		crdValid = nil
	}

	// s3 파일 처리
	var successS3 bool
	successS3, err = s3.MoveFiles()
	if err != nil || !successS3 {
		enc = enc.NewTxSuccess(pMmbInfo, "AwsS3UploadL항ocalFile --> os.Open", bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg, err)
		return
	}

	return
}

// CartMainUnfySrchV110
// @Summary : CART-01-001	카르텔  메인  통합  검색
// @Description : 권한확인 필요 없음
func CartMainUnfySrchV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMainUnfySrchReq) (bmlmafiacart.CartMainUnfySrchReply, bool, string, string) {
	var (
		reply  bmlmafiacart.CartMainUnfySrchReply
		users  []bmlmafiacart.UsrSrchRsltForCartMainUnfySrch
		carts  []bmlmafiacart.CartSrchRsltForCartMainUnfySrch
		err    error
		enc    *utility.ErrNCode
		escStr = bcnmafiacart.EscStr
	)
	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 핀번호설정완료된 회원만 조회
	err = db.Select(`mmb_info.mmb_no				MmbNo
						, mmb_info.nick					Nick
						, mmb_prof_img.file_logic_path	ProfNftCrdImgUrl
						`).
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ? escape ?) mmb_info`,
			bcnmafiamem.StepAllCompl, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                	on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		Order(`mmb_info.nick asc`).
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

	// 운영중인 카르텔만 조회
	err = db.Select(`cart.cart_reg_id
						, cart.cart_no                            CartNo
						, cart.cart_nm                            CartNm
						, cart_img.img_logic_path                 CartImgUrl
						, count(cart_post.cart_post_reg_id)       AllAtclCnt
						, count(cart_post_new.cart_post_reg_id)   NpotCnt
						, if(mmb_ntry_cart_info.cart_ntry_st_cd = ? || mmb_ntry_cart_info.cart_ntry_st_cd = ?, "", mmb_ntry_cart_info.cart_ntry_st_cd) 	CartNtryStCd
						`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		Table(`(select * from cart where cart_st_cd = ? and cart_nm like ? escape ?) cart`,
			bcnmafiacart.CartUsing, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		// 요청자의 각 카르텔의 가입상태코드
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mmb_ntry_cart_info
					on mmb_ntry_cart_info.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		// 카르텔 이미지
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`, string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 사용중인 게시판
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 카르텔 게시물 수를 위한 게시중인 게시물
		Joins(`left join (select * from cart_post where post_st_cd = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		//카르텔 신규 게시물 수를 위한 오늘 게시된 게시물
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cart_post_new
					on cart_post_new.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Group(`cart.cart_reg_id, cart.cart_no, cart.cart_nm, cart_img.img_logic_path, mmb_ntry_cart_info.cart_ntry_st_cd`).
		Order(`NpotCnt desc, AllAtclCnt desc, cart.cur_mmb_cnt desc, cart.regdt desc`).
		Scan(&carts).Error
	if err != nil {
		//enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Scan(&carts)", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Scan(&carts)", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch --> Scan(&carts)", carts)

	reply.CartSrchRslt = carts

	if len(reply.CartSrchRslt) < 1 || reply.CartSrchRslt == nil {
		reply.CartSrchRslt = make([]bmlmafiacart.CartSrchRsltForCartMainUnfySrch, 0)
	}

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
	err = db.Select(`mmb_info.mmb_no				MmbNo
						, mmb_info.nick					Nick
						, mmb_prof_img.file_logic_path	ProfNftCrdImgUrl
						`).
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ? escape ?) mmb_info`,
			bcnmafiamem.StepAllCompl, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                	on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		Order(`mmb_info.nick asc`).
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
						, count(cart_post.cart_post_reg_id)       AllAtclCnt
						, count(cart_post_new.cart_post_reg_id)   NpotCnt
						, if(mmb_ntry_cart_info.cart_ntry_st_cd = ? || mmb_ntry_cart_info.cart_ntry_st_cd = ?, "", mmb_ntry_cart_info.cart_ntry_st_cd) 	CartNtryStCd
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
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mmb_ntry_cart_info
					on mmb_ntry_cart_info.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		// 카르텔 이미지
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`, string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 사용중인 게시판
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 카르텔 게시물 수를 위한 게시중인 게시물
		Joins(`left join (select * from cart_post where post_st_cd = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		//카르텔 신규 게시물 수를 위한 오늘 게시된 게시물
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cart_post_new
					on cart_post_new.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Joins(`left join (?) a
					on mmb_ntry_cart_info.mmb_reg_id = a.mmb_reg_id
                       and a.cart_reg_id = cart.cart_reg_id`, subQ).
		Group(`cart.cart_reg_id, cart.cart_no, cart.cart_nm, cart_img.img_logic_path, mmb_ntry_cart_info.cart_ntry_st_cd`).
		Order(`NpotCnt desc, AllAtclCnt desc, cart.cur_mmb_cnt desc, cart.regdt desc`).
		Scan(&carts).Error
	if err != nil {
		//enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Scan(&carts)", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainUnfySrch --> Scan(&carts)", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch --> Scan(&carts)", carts)

	utility.RecastStruct(carts, &reply.CartSrchRslt)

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

	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mmb_info.nick asc`)).
		Select(`mmb_info.mmb_no				MmbNo
					, mmb_info.nick					Nick
					, mmb_prof_img.file_logic_path	ProfNftCrdImgUrl
					`).
		// 핀번호설정까지 완료된 정상가입회원 조건
		// TODO: 정지, 휴면인 회원도 조회되어야 하는지?
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ? escape ?) mmb_info`,
			bcnmafiamem.StepAllCompl, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                	on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		// 차단한 회원
		//Joins(`left join mmb_blk mb on mb.mmb_reg_id = mmb_info.mmb_reg_id`).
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
		reply    bmlmafiacart.AllCartListInqReply
		carts    []bmlmafiacart.CartForAllCartListInq
		err      error
		enc      *utility.ErrNCode
		crdValid *gorm.DB
		escStr   = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	crdValid = db.Select(`distinct c.cart_reg_id
                    , c.cart_no
                    , c.cart_nm
                    , c.cur_mmb_cnt
                    , c.regdt
                    , ci.img_logic_path
                    , mnci.cart_ntry_st_cd`).
		// 카르텔상태 : 운영중
		Table(`(select * from cart where cart_st_cd = ? and cart_nm like ? escape ?) c`,
			bcnmafiacart.CartUsing, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) ci
                         on ci.cart_reg_id = c.cart_reg_id`, string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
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
				`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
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
		Group(`a.cart_reg_id, a.cart_no, a.cart_nm`).
		Scan(&carts).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "AllCartListInq --> Scan(&carts) pRequest.Srchw", pRequest.Srchw)
		enc = enc.NewTxSuccess(pMmbInfo, "AllCartListInq", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainUnfySrch --> Scan(&carts)", carts)

	reply.CartList = carts

	if len(reply.CartList) < 1 || reply.CartList == nil {
		reply.CartList = make([]bmlmafiacart.CartForAllCartListInq, 0)
	}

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

	utility.RecastStruct(carts, &reply.CartList)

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
		reply          bmlmafiacart.CartUnfySrchReplyV110
		cartNEntyV110  bmlmafiacart.CartNEntyV110
		users          []bmlmafiacart.UsrSrchRsltForCartUnfySrch
		postsNFiles    []bmlmafiacart.CartPostNFileForCartUnfySrchV110
		err            error
		enc            *utility.ErrNCode
		crdVaild, subQ *gorm.DB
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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
					on nci.mmb_reg_id = mi.mmb_reg_id`, string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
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

	// 카르텔 게시물 검색. 카르텔 상태 : 운영중, 게시판 상태 : 사용중, 게시물을 게시한 사람의 상태는 체크하지 않음
	subQ = db.
		Select(`c.cart_reg_id
				   , cp.cart_post_reg_id
				   , mi.nick
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
				   , cp.title
				   , cp.ctt
				   , mi.mmb_reg_id
				   , mi.mmb_no
				   , mpi.file_logic_path
				   , mi.mmb_st_cd
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn`).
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
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
			//		on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
			//		and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}
	subQ = subQ.
		Where(`cp.title like ? escape ? or cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Order(`cp.regdt desc`)

	crdVaild = db.
		Select(`a.cart_post_reg_id                                                   										CartPostRegId
					 , a.file_logic_path                                                    										ProfNftCrdImgUrl
					 , a.Nick                                                               										Nick
					 , a.brd_no                                                             										BrdNo
					 , a.brd_typ_cd                                                         										BrdTypCd
					 , a.bltn_no                                                            										BltnNo
					 , a.mmb_no                                                             										PostMmbNo
					 , a.mmb_st_cd                                                          										PostMmbStCd
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  											BlkMmbYn
					 , a.title
					 , if(a.brd_typ_cd = ?, a.ctt, if(isnull(nullif(mb.blk_mmb_reg_id, '')), a.ctt, ''))    						Ctt
					 , mps.sympty_icon_cd                                                   										SymptyIconCd
					 , mps_post.cnt                                                         										SymptyCnt
					 , a.coment_tot_cnt                                                     										ComentCnt
					 , a.Regdt                                                              										Regdt
					 , a.vot_yn                                                             										VotYn
					 , if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))      														MmbVotStCd
					 , if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))             												MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)									VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)								VotStNm
					 , a.file_apnd_yn                                                       										FileApndYn
					 , mb.blkfrddt                                                          										BlockDate
					 , pf.apnd_file_dv_cd                                                   										ApndFileDvCd
					 , if(a.brd_typ_cd = ?, pf.file_logic_path, if(isnull(nullif(mb.blk_mmb_reg_id, '')), pf.file_logic_path, ''))	FileUrl
					 , count(pf.cart_post_reg_id) over (partition by pf.cart_post_reg_id)   										FileTotal
					 , row_number() over (partition by a.cart_post_reg_id order by a.Regdt) 										FileSeq
					`,
			// 차단회원
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 게시판유형코드
			bcnmafiacart.CartBrdTypeNoticemttrs,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			bcnmafiacart.CartBrdTypeNoticemttrs).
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
		// 게시물 첨부파일
		Joins(`left join post_file pf
                   on pf.cart_post_reg_id = a.cart_post_reg_id`).
		Order(`a.regdt desc, pf.reg_seq asc`)
	err = crdVaild.Scan(&postsNFiles).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> Scan(&postsNFiles) pRequest.CartNo", pRequest.CartNo, "pRequest.Srchw", pRequest.Srchw, "pMmbInfo.MmbRegId", pMmbInfo.MmbRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "CartUnfySrch --> Scan(&postsNFiles)", bcnmafiacommon.E001201028, bcnmafiacommon.E001201028Caus, bcnmafiacommon.E001201028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> Scan(&postsNFiles)", postsNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)
	for _, v := range postsNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			// 파일 순번이 1 일때만 게시물을 추가
			reply.CartPostSrchRslt = append(reply.CartPostSrchRslt, bmlmafiacart.CartPostSrchRsltForCartUnfySrchV110{
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				Nick:             v.Nick,
				BrdNo:            v.BrdNo,
				BrdTypCd:         v.BrdTypCd,
				BltnNo:           v.BltnNo,
				PostMmbNo:        v.PostMmbNo,
				PostMmbStCd:      v.PostMmbStCd,
				BlkMmbYn:         v.BlkMmbYn,
				Ctt:              v.Ctt,
				SymptyIconCd:     v.SymptyIconCd,
				SymptyCnt:        v.SymptyCnt,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
				PostListVotInfo: bmlmafiacart.PostListVotInfo{
					VotYn:      v.VotYn,
					MmbVotStCd: v.MmbVotStCd,
					MmbVotStNm: v.MmbVotStNm,
					VotStCd:    v.VotStCd,
					VotStNm:    v.VotStNm,
				},
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}
		// 첨부파일
		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.CartPostSrchRslt[postNum].PostFileList = append(reply.CartPostSrchRslt[postNum].PostFileList, bmlmafiacart.PostFileForCartUnfySrch{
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
			reply.CartPostSrchRslt[postNum].PostFileList = make([]bmlmafiacart.PostFileForCartUnfySrch, 0)
			postNum++
		}
	}

	if len(reply.CartPostSrchRslt) < 1 || reply.CartPostSrchRslt == nil {
		reply.CartPostSrchRslt = make([]bmlmafiacart.CartPostSrchRsltForCartUnfySrchV110, 0)
	}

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

		err                     error
		enc                     *utility.ErrNCode
		crdVaild, postQ, sscrpQ *gorm.DB
		rlseYn                  = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr                  = bcnmafiacart.EscStr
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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

	sscrpQ = db.Select(`sp.cart_reg_id
                         , psp.sscrp_plan_reg_id
                         , psp.cart_post_reg_id
                         , msp.mmb_reg_id
						, sp.sscrp_plan_no
						, sp.sscrp_plan_nm
						, sp.sscrp_plan_lvl
						, sp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where cart_reg_id = ?) sp
				on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`, cartNEntyV110.CartRegId).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
				on psp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id
			`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)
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
				   , cp.ctt
				   , mi.mmb_reg_id
				   , mi.mmb_no
				   , mpi.file_logic_path
				   , mi.mmb_st_cd
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
					, '' MmbPostSscrpYn
					, '' SscrpPlanNo
					, '' SscrpPlanNm
					, 0 SscrpPlanLvl
					, '' SscrpPlanStCd
					, '' MmbSscrpStCd
					, ? MmbSscrpStrdt
					, ? MmbSscrpEnddt`,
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
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		postQ = postQ.
			Select(`c.cart_reg_id
				   , cp.cart_post_reg_id
				   , mi.nick
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
				   , cp.title
				   , cp.ctt
				   , mi.mmb_reg_id
				   , mi.mmb_no
				   , mpi.file_logic_path
				   , mi.mmb_st_cd
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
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

	crdVaild = db.
		Select(`a.cart_post_reg_id                                                   										CartPostRegId
					 , a.file_logic_path                                                    										ProfNftCrdImgUrl
					 , a.Nick                                                               										Nick
					 , a.brd_no                                                             										BrdNo
					 , a.brd_typ_cd                                                         										BrdTypCd
					 , a.bltn_no                                                            										BltnNo
					 , a.mmb_no                                                             										PostMmbNo
					 , a.mmb_st_cd                                                          										PostMmbStCd
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  											BlkMmbYn
					 , a.title
					 , if(a.brd_typ_cd = ?, a.ctt, if(isnull(nullif(mb.blk_mmb_reg_id, '')), a.ctt, ''))    						Ctt
					 , mps.sympty_icon_cd                                                   										SymptyIconCd
					 , mps_post.cnt                                                         										SymptyCnt
					 , a.coment_tot_cnt                                                     										ComentCnt
					 , a.Regdt                                                              										Regdt
					 , a.vot_yn                                                             										VotYn
					 , if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))      														MmbVotStCd
					 , if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))             												MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)									VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)								VotStNm
					 , a.file_apnd_yn                                                       										FileApndYn
					 , mb.blkfrddt                                                          										BlockDate
					, a.MmbPostSscrpYn MmbPostSscrpYn
					, a.SscrpPlanNo SscrpPlanNo
					, a.SscrpPlanNm SscrpPlanNm
					, a.SscrpPlanLvl SscrpPlanLvl
					, a.SscrpPlanStCd SscrpPlanStCd
					, a.MmbSscrpStCd MmbSscrpStCd
					, a.MmbSscrpStrdt MmbSscrpStrdt
					, a.MmbSscrpEnddt MmbSscrpEnddt
					`,
			// 차단회원
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 게시판유형코드
			bcnmafiacart.CartBrdTypeNoticemttrs,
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
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		Order(`a.regdt desc`)
	err = crdVaild.Scan(&postNPlans).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> Scan(&postsNFiles) pRequest.CartNo", pRequest.CartNo, "pRequest.Srchw", pRequest.Srchw, "pMmbInfo.MmbRegId", pMmbInfo.MmbRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "CartUnfySrch --> Scan(&postsNFiles)", bcnmafiacommon.E001201028, bcnmafiacommon.E001201028Caus, bcnmafiacommon.E001201028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> Scan(&postsNFiles)", postNPlans)

	// 게시물
	utility.RecastStruct(postNPlans, &reply.CartPostSrchRslt)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSame(v.FileApndYn, bcnmafiacart.FlagY) {
			postFiles = PostFilesInquiry(db, pMmbInfo, encNew, bmlmafiacart.PostInfoInqReq{
				MmbNo:  pRequest.MmbNo,
				CartNo: pRequest.CartNo,
				BrdNo:  v.BrdNo,
				BltnNo: v.BltnNo,
			}, v.CartPostRegId, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile])
			for i, w := range reply.CartPostSrchRslt {
				if reply.CartPostSrchRslt[i].PostFileList == nil {
					reply.CartPostSrchRslt[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
				}
				if IsSame(v.BltnNo, w.BltnNo) {
					reply.CartPostSrchRslt[i].PostFileList = postFiles
					continue
				}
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
	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mmb_info.nick asc`)).
		Select(`mmb_info.mmb_no 					MmbNo
					, mmb_info.nick 					Nick
					, mmb_prof_img.file_logic_path 		ProfNftCrdImgUrl
					, cmg.cart_mmb_grd_no 				CartMmbGrdNo
					, cmg.cart_mmb_grd_nm 				CartMmbGrdNm
					`).
		Table(`(select * from mmb_info where mmb_st_cd in (?, ?, ?)) mmb_info`, bcnmafiamem.StepAllCompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt).
		// 카르텔가입상태 : 활동중
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_ntry_st_cd = ?) mmb_ntry_cart_info
					on mmb_ntry_cart_info.mmb_reg_id = mmb_info.mmb_reg_id`, bcnmafiacart.CartNtryStJoined).
		// 카르텔 상태 : 운영중
		Joins(`inner join (select * from cart where cart.cart_no = ? and cart_st_cd = ?) cart
	    			on cart.cart_reg_id = mmb_ntry_cart_info.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`inner join cart_mmb_grd cmg
					on cmg.cart_mmb_grd_reg_id = mmb_ntry_cart_info.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mmb_ntry_cart_info.cart_reg_id
					and cmg.use_yn = ?`, bcnmafiacart.FlagY).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                	on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
		Where(`mmb_info.nick like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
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
		reply          bmlmafiacart.CartPostSrchReplyV110
		cartNEntyV110  bmlmafiacart.CartNEntyV110
		postsNFiles    []bmlmafiacart.PostNFileForCartPostSrchV110
		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartPostSrch --> cartNEntyV110", cartNEntyV110)

	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cart_post.regdt desc`)).
		Select(`cart.cart_reg_id
				   , cart_post.cart_post_reg_id
				   , cart_brd.cart_brd_reg_id
				   , cart_brd.brd_typ_cd
				   , cart_brd.brd_no
				   , cart_post.mmb_reg_id
				   , cart_post.bltn_no
				   , cart_post.title
				   , if(cart_brd.brd_typ_cd = ?
				, cart_post.ctt
				, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, '')) Ctt
				   , cart_post.coment_tot_cnt
				   , cart_post.regdt
				   , cart_post.vot_yn
				   , cart_post.file_apnd_yn
				   , mmb_info.mmb_no
				   , mmb_info.mmb_st_cd
				   , mmb_info.nick
				   , mmb_prof_img.file_logic_path
				   , mmb_blk.blk_mmb_reg_id
				   , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)        BlkMmbYn
				   , mmb_blk.blkfrddt
					`,
			// 공지사항
			bcnmafiacart.CartBrdTypeNoticemttrs,
			// 차단회원
			bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		Table(`(select cart_reg_id from cart where cart.cart_no = ?) cart`, pRequest.CartNo).
		// 게시판 : 사용중
		Joins(`inner join (select * from cart_brd where brd_st_cd = ? and rlse_yn like ?) cart_brd
						on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cart_post
						on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join mmb_info
						on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select mmb_reg_id, img_resol_cd, file_logic_path from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
						on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
		    			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               CartPostRegId
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.brd_no                                                                         BrdNo
					 , a.bltn_no                                                                        BltnNo
					 , a.mmb_no                                                                         MmbNo
					 , a.mmb_st_cd                                                                      MmbStCd
					 , a.file_logic_path                                                                ProfNftCrdImgUrl
					 , a.blk_mmb_reg_id
					 , a.BlkMmbYn                                                                       BlkMmbYn
					 , a.nick                                                                           Nick
					 , a.Ctt                                                                            Ctt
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
					 , a.blkfrddt                                                                       BlockDate
					 , post_file.apnd_file_dv_cd                                                        ApndFileDvCd
					 , if(a.brd_typ_cd = ?
					, post_file.file_logic_path
					, if(isnull(nullif(a.blk_mmb_reg_id, '')), post_file.file_logic_path, ''))          FileUrl
					 , count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) FileTotal
					 , row_number() over (partition by a.cart_post_reg_id order by a.regdt)             FileSeq
					`,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 공지사항
			bcnmafiacart.CartBrdTypeNoticemttrs).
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
		// 게시물 첨부파일
		Joins(`left join post_file
					on post_file.cart_post_reg_id = a.cart_post_reg_id`).
		Where(`a.title like ? escape ? or a.Ctt like ? escape ? or a.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Order(`a.regdt desc, post_file.reg_seq asc`)
	err = crdValid.Scan(&postsNFiles).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartPostSrch --> Scan(&postsNFiles) pRequest.Srchw", pRequest.Srchw)
		enc = enc.NewTxSuccess(pMmbInfo, "CartPostSrch --> Scan(&postsNFiles)", bcnmafiacommon.E001201028, bcnmafiacommon.E001201028Caus, bcnmafiacommon.E001201028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartPostSrch --> Scan(&postsNFiles)", postsNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)
	for _, v := range postsNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			// 파일 순번이 1 일때만 게시물을 추가
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForCartPostSrchV110{
				BrdTypCd:         v.BrdTypCd,
				BrdNo:            v.BrdNo,
				BltnNo:           v.BltnNo,
				MmbNo:            v.MmbNo,
				MmbStCd:          v.MmbStCd,
				BlkMmbYn:         v.BlkMmbYn,
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				Nick:             v.Nick,
				Ctt:              v.Ctt,
				SymptyIconCd:     v.SymptyIconCd,
				SymptyCnt:        v.SymptyCnt,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
				PostListVotInfo: bmlmafiacart.PostListVotInfo{
					VotYn:      v.VotYn,
					MmbVotStCd: v.MmbVotStCd,
					MmbVotStNm: v.MmbVotStNm,
					VotStCd:    v.VotStCd,
					VotStNm:    v.VotStNm,
				},
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}
		// 첨부파일
		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForCartPostSrch{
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
			reply.PostList[postNum].PostFileList = make([]bmlmafiacart.PostFileForCartPostSrch, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartPostSrchV110, 0)
	}

	return reply, true, "", ""
}

// CartPostSrchV120
// @Summary : CART-02-003	카르텔  게시물  검색
// @Description :
func CartPostSrchV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartPostSrchReq) (bmlmafiacart.CartPostSrchReplyV120, bool, string, string) {
	var (
		reply                  bmlmafiacart.CartPostSrchReplyV120
		cartNEntyV110          bmlmafiacart.CartNEntyV110
		postNPlans             []bmlmafiacart.PostNFileForCartPostSrchV120
		postFiles              []bmlmafiacart.PostFileForPostInfoInqV120
		err                    error
		enc                    *utility.ErrNCode
		crdValid, subQ, sscrpQ *gorm.DB
		rlseYn                 = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr                 = bcnmafiacart.EscStr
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartPostSrch --> cartNEntyV110", cartNEntyV110)

	sscrpQ = db.Select(`sp.cart_reg_id
                         , psp.sscrp_plan_reg_id
                         , psp.cart_post_reg_id
                         , msp.mmb_reg_id
						, sp.sscrp_plan_no
						, sp.sscrp_plan_nm
						, sp.sscrp_plan_lvl
						, sp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where cart_reg_id = ?) sp
				on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`, cartNEntyV110.CartRegId).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
				on psp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id
			`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cart_post.regdt desc`)).
		Select(`cart.cart_reg_id
				   , cart_post.cart_post_reg_id
				   , cart_brd.cart_brd_reg_id
				   , cart_brd.brd_typ_cd
				   , cart_brd.brd_no
				   , cart_post.mmb_reg_id
				   , cart_post.bltn_no
				   , cart_post.title
				   , if(cart_brd.brd_typ_cd = ?
				, cart_post.ctt
				, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, '')) Ctt
				   , cart_post.coment_tot_cnt
				   , cart_post.regdt
				   , cart_post.vot_yn
				   , cart_post.file_apnd_yn
				   , mmb_info.mmb_no
				   , mmb_info.mmb_st_cd
				   , mmb_info.nick
				   , mmb_prof_img.file_logic_path
				   , mmb_blk.blk_mmb_reg_id
				   , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)        BlkMmbYn
				   , mmb_blk.blkfrddt
					, '' MmbPostSscrpYn
					, '' SscrpPlanNo
					, '' SscrpPlanNm
					, 0 SscrpPlanLvl
					, '' SscrpPlanStCd
					, '' MmbSscrpStCd
					, ? MmbSscrpStrdt
					, ? MmbSscrpEnddt
					`,
			// 공지사항
			bcnmafiacart.CartBrdTypeNoticemttrs,
			// 차단회원
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil).
		Table(`(select cart_reg_id from cart where cart.cart_no = ?) cart`, pRequest.CartNo).
		// 게시판 : 사용중
		Joins(`inner join (select * from cart_brd where brd_st_cd = ? and rlse_yn like ?) cart_brd
						on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cart_post
						on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join mmb_info
						on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select mmb_reg_id, img_resol_cd, file_logic_path from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
						on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
		    			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Select(`cart.cart_reg_id
				   , cart_post.cart_post_reg_id
				   , cart_brd.cart_brd_reg_id
				   , cart_brd.brd_typ_cd
				   , cart_brd.brd_no
				   , cart_post.mmb_reg_id
				   , cart_post.bltn_no
				   , cart_post.title
				   , if(cart_brd.brd_typ_cd = ?
				, cart_post.ctt
				, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, '')) Ctt
				   , cart_post.coment_tot_cnt
				   , cart_post.regdt
				   , cart_post.vot_yn
				   , cart_post.file_apnd_yn
				   , mmb_info.mmb_no
				   , mmb_info.mmb_st_cd
				   , mmb_info.nick
				   , mmb_prof_img.file_logic_path
				   , mmb_blk.blk_mmb_reg_id
				   , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)        BlkMmbYn
				   , mmb_blk.blkfrddt
					, if(cart_brd.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
					, pp.sscrp_plan_no                           SscrpPlanNo
					, pp.sscrp_plan_nm                           SscrpPlanNm
					, pp.sscrp_plan_lvl                          SscrpPlanLvl
					, pp.sscrp_plan_st_cd                        SscrpPlanStCd
					, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
					, pp.strdt                                   MmbSscrpStrdt
					, pp.enddt                                   MmbSscrpEnddt
					`,
			// 공지사항
			bcnmafiacart.CartBrdTypeNoticemttrs,
			// 차단회원
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
			// 게시물에 대한 나의 구독
			Joins(`left join (?) pp
					on pp.cart_reg_id = cart.cart_reg_id
						and pp.cart_post_reg_id = cart_post.cart_post_reg_id`, sscrpQ)
	}

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               CartPostRegId
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.brd_no                                                                         BrdNo
					 , a.bltn_no                                                                        BltnNo
					 , a.mmb_no                                                                         MmbNo
					 , a.mmb_st_cd                                                                      MmbStCd
					 , a.file_logic_path                                                                ProfNftCrdImgUrl
					 , a.blk_mmb_reg_id
					 , a.BlkMmbYn                                                                       BlkMmbYn
					 , a.nick                                                                           Nick
					 , a.Ctt                                                                            Ctt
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
					 , a.blkfrddt                                                                       BlockDate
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
	utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSame(v.FileApndYn, bcnmafiacart.FlagY) {
			postFiles = PostFilesInquiry(db, pMmbInfo, encNew, bmlmafiacart.PostInfoInqReq{
				MmbNo:  pRequest.MmbNo,
				CartNo: pRequest.CartNo,
				BrdNo:  v.BrdNo,
				BltnNo: v.BltnNo,
			}, v.CartPostRegId, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile])
			for i, w := range reply.PostList {
				if reply.PostList[i].PostFileList == nil {
					reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
				}
				if IsSame(v.BltnNo, w.BltnNo) {
					reply.PostList[i].PostFileList = postFiles
					continue
				}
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
		reply             bmlmafiacart.CartMainInfoInqReplyV110
		mmbCartLists      []bmlmafiacart.MmbCartForCartMainInfoInq
		rcmdCarts         []bmlmafiacart.RcmdCartForCartMainInfoInq
		ntryCartNrstPosts []bmlmafiacart.NtryCartNrstPost
		err               error
		enc               *utility.ErrNCode
		crdValid, subQ    *gorm.DB
		bkmkBrdQ          *gorm.DB // 즐겨찾기 된 게시판
	)

	// 추천 카르텔 목록. 카르텔상태 : 운영중
	err = db.Select(`cart.cart_no 			CartNo
						, cart_img.img_logic_path 	CartImgUrl
						, cart.cart_nm 				CartNm
						`).
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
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
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 각 카르텔의 회원점수
		Joins(`left join (select *, sum(acqs_scor) scor from mmb_cart_scor_acqs_hist where mmb_reg_id = ?) sah
					on sah.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		Group(`c.cart_reg_id`)
	// 카르텔 목록 및 나의 카르텔과 점수
	// 정렬 우선순위 : 가입한 카르텔의 회원점수가 가장 개설한 카르텔 > 높은점수 > 카르텔 방문수 > 카르텔 가입순 > 카르텔명 ---> 마피아 오피셜 카르텔의 카르텔 번호 하드코딩
	crdValid = db.Select(`c.cart_no 																		CartNo
							, c.img_logic_path 																CartImgUrl
							, c.cart_nm 																		CartNm
							, if(mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, '', mnci.cart_ntry_st_cd)	CartNtryStCd
							, if(mnci.cart_ntry_st_cd = ? || mnci.cart_ntry_st_cd = ?, '', (SELECT com_cd_nm FROM com_cd_info WHERE com_cd =  mnci.cart_ntry_st_cd)) 			CartNtryStNm
							`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		// 가입카르텔 : 활동중, 정지
		Table(`(select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd in (?, ?)) mnci`,
			pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined, bcnmafiacart.CartNtryStSuspended).
		// 나의 카르텔의 점수를 위한 서브쿼리
		Joins(`inner join (?) c on mnci.cart_reg_id = c.cart_reg_id`, subQ).
		// 카르텔 회원 등급 조회 - 개설한 카르텔 우선순위로 정렬을 위함
		Joins(`inner join (select * from cart_mmb_grd where use_yn = ?) cmg
                    on cmg.cart_reg_id = c.cart_reg_id
                        and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		// 운영의 마피아 카르텔 하드코딩
		Order(`field(cart_no, '6438789573547059417e') desc, cmg.cart_mmb_dv_cd asc, c.scor desc, mnci.vist_tcnt desc,
         mnci.ntry_reqdt desc, c.cart_nm asc`)
	err = crdValid.Scan(&mmbCartLists).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMainInfoInq --> Scan(&mmbCartLists)", bcnmafiacommon.E001201030, bcnmafiacommon.E001201030Caus, bcnmafiacommon.E001201030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainInfoInq --> Scan(&mmbCartLists)", mmbCartLists)
	crdValid = nil
	subQ = nil

	reply.MmbCartList = mmbCartLists

	if len(reply.MmbCartList) < 1 || reply.MmbCartList == nil {
		reply.MmbCartList = make([]bmlmafiacart.MmbCartForCartMainInfoInq, 0)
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
		Joins(`inner join (select * from mmb_cart_brd_bkmk where mmb_reg_id = ?) mcbb
					on mcbb.cart_brd_reg_id = cb.cart_brd_reg_id`, pMmbInfo.MmbRegId)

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
           , cp.vot_yn`).
		// 회원가입 완료 대상자
		Table(`(select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ?) mi`,
			pMmbInfo.MmbRegId, bcnmafiamem.StepAllCompl).
		// 카르텔 가입 완료 대상자
		Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = 'CA00300004') mnci
		                     on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
		// 카르텔 : 운영중
		Joins(`inner join (select * from cart where cart_st_cd = ?) c
		                     on c.cart_reg_id = mnci.cart_reg_id`, bcnmafiacart.CartUsing).
		// 게시판 : 즐겨찾기 된 게시판
		Joins(`inner join (?) cb
		                     on cb.cart_reg_id = c.cart_reg_id`, bkmkBrdQ).
		// 게시물 : 정상 게시
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
		                     on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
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
					 , if(a.brd_typ_cd = ?
					, a.ctt
					, if(isnull(nullif(mb.blk_mmb_reg_id, '')), a.ctt, ''))                 Ctt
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
					 , pf.apnd_file_dv_cd                                                   ApndFileDvCd
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), pf.file_logic_path, '')    FileUrl
					 , count(pf.cart_post_reg_id) over (partition by pf.cart_post_reg_id)   FileTotal
					 , row_number() over (partition by a.cart_post_reg_id order by a.regdt) FileSeq
			`,
			// 차단 맴버
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 게시물 제목 : 게시판 종류가 공지사항인 경우만 존재
			bcnmafiacart.CartBrdTypeNoticemttrs,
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
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 차단회원확인
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		                    on mb.blk_mmb_reg_id = micp.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 권한등급
		Joins(`inner join (select * from cart_mmb_grd where use_yn = ?) cmg
		                     on cmg.cart_mmb_grd_reg_id = a.cart_mmb_grd_reg_id
		                         and cmg.cart_reg_id = a.cart_reg_id`, bcnmafiacart.FlagY).
		// 게시판의 권한정보
		Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
		                     on cbai.cart_brd_reg_id = a.cart_brd_reg_id
		                         and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Joins(`left join post_file pf
								on pf.cart_post_reg_id = a.cart_post_reg_id`).
		Order(`a.regdt desc, pf.reg_seq asc`)

	err = crdValid.Find(&ntryCartNrstPosts).Limit(10).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201148, bcnmafiacommon.E001201148Caus, bcnmafiacommon.E001201148Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainInfoInq --> Find(&ntryCartNrstPosts)", ntryCartNrstPosts)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)
	for _, v := range ntryCartNrstPosts {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			// 파일 순번이 1 일때만 게시물을 추가
			reply.NtryCartNrstPostList = append(reply.NtryCartNrstPostList, bmlmafiacart.NtryCartNrstPostForCartMainInfoInq{
				CartNo:           v.CartNo,
				CartNm:           v.CartNm,
				BrdTypCd:         v.BrdTypCd,
				BrdNo:            v.BrdNo,
				BrdNm:            v.BrdNm,
				BltnNo:           v.BltnNo,
				MmbNo:            v.MmbNo,
				MmbStCd:          v.MmbStCd,
				BlkMmbYn:         v.BlkMmbYn,
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				Nick:             v.Nick,
				Ctt:              v.Ctt,
				SymptyIconCd:     v.SymptyIconCd,
				SymptyCnt:        v.SymptyCnt,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
				PostListVotInfo: bmlmafiacart.PostListVotInfo{
					VotYn:      v.VotYn,
					MmbVotStCd: v.MmbVotStCd,
					MmbVotStNm: v.MmbVotStNm,
					VotStCd:    v.VotStCd,
					VotStNm:    v.VotStNm,
				},
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}

		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.NtryCartNrstPostList[postNum].PostFileList = append(reply.NtryCartNrstPostList[postNum].PostFileList, bmlmafiacart.PostFileForCartPostSrch{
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
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "postNum", postNum)
			reply.NtryCartNrstPostList[postNum].PostFileList = make([]bmlmafiacart.PostFileForCartPostSrch, 0)
			postNum++
		}
	}

	if len(reply.NtryCartNrstPostList) < 1 || reply.NtryCartNrstPostList == nil {
		reply.NtryCartNrstPostList = make([]bmlmafiacart.NtryCartNrstPostForCartMainInfoInq, 0)
	}

	return reply, true, "", ""
}

// CartMainInfoInqV120
// @Summary : CART-03-001	카르텔  메인  정보  조회
// @Description : 권한확인 필요 없음. 카르텔 메인은 누구든 열람이 가능함.
func CartMainInfoInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartMainInfoInqReqV110) (bmlmafiacart.CartMainInfoInqReplyV120, bool, string, string) {

	var (
		reply                     bmlmafiacart.CartMainInfoInqReplyV120
		mmbCartPlanLists          []bmlmafiacart.MmbCartNPlanForCartMainInfoInqV120
		mmbCartLists              []bmlmafiacart.MmbCartForCartMainInfoInqV120
		rcmdCarts                 []bmlmafiacart.RcmdCartForCartMainInfoInq
		postNPlans                []bmlmafiacart.NtryCartNrstPostV120
		postFiles                 []bmlmafiacart.PostFileForPostInfoInqV120
		err                       error
		enc                       *utility.ErrNCode
		crdValid, subQ, sscrpQ    *gorm.DB
		bkmkBrdQ, sscrpBrdQ, brdQ *gorm.DB // 즐겨찾기 된 게시판
	)

	// 추천 카르텔 목록. 카르텔상태 : 운영중
	err = db.Select(`cart.cart_no 			CartNo
						, cart_img.img_logic_path 	CartImgUrl
						, cart.cart_nm 				CartNm
						`).
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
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
	// 정렬 우선순위 : 가입한 카르텔의 회원점수가 가장 개설한 카르텔 > 높은점수 > 카르텔 방문수 > 카르텔 가입순 > 카르텔명 ---> 마피아 오피셜 카르텔의 카르텔 번호 하드코딩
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

	utility.RecastStruct(mmbCartPlanLists, &reply.MmbCartList)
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
		Joins(`inner join (select * from mmb_cart_brd_bkmk where mmb_reg_id = ?) mcbb
					on mcbb.cart_brd_reg_id = cb.cart_brd_reg_id`, pMmbInfo.MmbRegId)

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
		Table(`(select * from cart_brd where brd_st_cd = 'CA00800002' and brd_typ_cd = 'CA00700005') cb`)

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

	sscrpQ = db.Select(`sp.cart_reg_id
                         , psp.sscrp_plan_reg_id
                         , psp.cart_post_reg_id
                         , msp.mmb_reg_id
						, sp.sscrp_plan_no
						, sp.sscrp_plan_nm
						, sp.sscrp_plan_lvl
						, sp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join sscrp_plan sp
				on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
				on psp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id
			`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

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
           , cp.sscrp_post_inq_yn
           , cp.regdt
           , cp.vot_yn
           , cbai.admn_auth_yn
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
					 , if(a.sscrp_post_inq_yn = ?,
							if(a.MmbPostSscrpYn = ? and a.admn_auth_yn = ?,
								if(isnull(nullif(mb.blk_mmb_reg_id, '')), a.ctt, ''),
								?),
							if(isnull(nullif(mb.blk_mmb_reg_id, '')),
								a.ctt,
								'')
							)														        Ctt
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
			// 구독 게시물 공개 여부가 노이면 플랜 가입여부에 따라 공개 또는 비공개.
			bcnmafiacart.FlagN,
			// 구독 플랜 가입자이면
			bcnmafiacart.FlagY,
			// 관리자 권한을 가지고 있다면 (개설자 또는 운영자에 해당)
			bcnmafiacart.FlagY,
			// 비공개 게시물의 멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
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
	utility.RecastStruct(postNPlans, &reply.NtryCartNrstPostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSame(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			// TODO 향후 첨부파일 조회해서 블러처리 필요.
			if !IsSame(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) && len(v.Ctt) > 0 {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew, bmlmafiacart.PostInfoInqReq{
					MmbNo:  pRequest.MmbNo,
					CartNo: v.CartNo,
					BrdNo:  v.BrdNo,
					BltnNo: v.BltnNo,
				}, v.CartPostRegId, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile])
				for i, w := range reply.NtryCartNrstPostList {
					if reply.NtryCartNrstPostList[i].PostFileList == nil {
						reply.NtryCartNrstPostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSame(v.BltnNo, w.BltnNo) {
						reply.NtryCartNrstPostList[i].PostFileList = postFiles
						continue
					}
				}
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
					, count(cart_post.cart_post_reg_id)     AllAtclCnt
					, count(cart_post_new.cart_post_reg_id) NpotCnt
					, cart.ntry_apv_yn 						NtryApvYn
					`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		// 카르텔상태 : 운영중
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		Joins(`inner join rcmd_cart
					on rcmd_cart.cart_reg_id = cart.cart_reg_id`).
		// 게시판 상태 : 사용중,
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 게시물 상태 : 게시중
		Joins(`left join (select * from cart_post where post_st_cd = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cart_post_new
					on cart_post_new.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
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

// CartInfoInqV110 : CART-04-001	카르텔  정보  조회
// @Summary :
// @Description : 가입되지 않은 마피아 회원(시민)도 조회 가능해야 함.
func CartInfoInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartInfoInqReq) (bmlmafiacart.CartInfoInqReplyV110, bool, string, string) {
	var (
		reply              bmlmafiacart.CartInfoInqReplyV110
		cartNEntyV110      bmlmafiacart.CartNEntyV110
		cartInfo           bmlmafiacart.CartInfoForCartInfoInqV110
		cartChatRoom       bmlmafiacart.CartChatRoom
		cartInfoNChatRooms []bmlmafiacart.CartInfoForCartInfoNChatRoomInqV110
		notiMttrs          []bmlmafiacart.NotiMttrForCartInfoInqV110
		postNFiles         []bmlmafiacart.PostNFilesForCartInfoInqV110
		ntryCart           dbmlmafiacart.MmbNtryCartInfo
		//cart               dbmlmafiacart.Cart
		err                error
		txErr              error
		enc                *utility.ErrNCode
		crdValid, tx, subQ *gorm.DB
		srvrTime           time.Time
		rlseYn             = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		cartAcqsScor       int64
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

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
						`, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned, bcnmafiacart.CartNtryStWithdrawal, bcnmafiacart.CartNtryStBanned).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 채팅방 : 오픈 채팅방, 카르텔 채팅방 상태 사용중
		Joins(`left join (select * from cart_chat where cart_reg_id = ? and cart_chat_room_dv_cd = ? and cart_chat_room_st_cd = ?) cc
					on cc.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.CartChatDvCdOpen, bcnmafiacart.CartChatUsing).
		Joins(`left join (select * from cart_img where cart_reg_id = ? and img_resol_cd = ?) ciw
					on ciw.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId,
			string(ImgSizeMap[bcnmafiamem.CntnDvWeb][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeTopBackgroundAtCartHome])).
		Joins(`left join (select * from cart_img where cart_reg_id = ? and img_resol_cd = ?) cim
					on cim.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId,
			string(ImgSizeMap[bcnmafiamem.CntnDvApp][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeTopBackgroundAtCartHome])).
		Joins(`left join (select * from cart_img where cart_reg_id = ? and img_resol_cd = ?) cip
					on cip.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		Joins(`left join com_cd_info ccicnsc
					on ccicnsc.com_cd = mnci.cart_ntry_st_cd`).
		Joins(`left join com_cd_info ccilvl
					on ccilvl.com_cd = c.cart_lvl_cd`).
		Order(`cc.srt_seq asc`).
		Find(&cartInfoNChatRooms).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Find(&cartInfo)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&cartInfo)", cartInfo)

	if len(cartInfoNChatRooms) < 1 {
		return reply, true, "", ""
	}

	for i, u := range cartInfoNChatRooms {
		if i == 0 {
			utility.RecastStruct(u, &reply.CartInfoForCartInfoInqV110)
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
					on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Order(`NotiMttrRegdt desc`)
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

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.
		Select(`cb.brd_typ_cd                                                                    BrdTypCd
						, c.cart_no
						, cp.cart_post_reg_id
						, cb.brd_no                                                                        BrdNo
						, cp.bltn_no                                                                       BltnNo
						, nci.file_logic_path                                                               ProfNftCrdImgUrl
						, mi.mmb_no                                                                        PostMmbNo
						, mi.mmb_st_cd                                                                     PostMmbStCd
						, mi.nick                                                                          PostMmbNick
						, mmb_blk.blk_mmb_reg_id
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cp.ctt, '')                       Ctt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, cp.coment_tot_cnt                                                                ComentCnt
						, cp.regdt								                                           Regdt
						, cp.vot_yn								                                           VotYn
						, if(cp.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(cp.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, ccivsc.com_cd_nm)		VotStNm
						, cp.file_apnd_yn                                                                  FileApndYn
						`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.VotEnded, bcnmafiacart.VotEndedNm,
		).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd != ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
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
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 이미지 사이즈
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
					on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시판 권한 : 시민 - 가입하지 않은 사용자도 조회할 수 있기 때문
		//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cba
		//			on cba.cart_brd_reg_id = cb.cart_brd_reg_id
		//			and cba.cart_mmb_grd_cd = ?`, bcnmafiacart.FlagY, bcnmafiacart.CartMmbLvCommon).
		Order(`Regdt desc`)
	crdValid = db.Select(`a.BrdTypCd		BrdTypCd
						, a.BrdNo				BrdNo
						, a.BltnNo				BltnNo
						, a.ProfNftCrdImgUrl	ProfNftCrdImgUrl
						, a.PostMmbNo			PostMmbNo
						, a.PostMmbStCd			PostMmbStCd
						, a.PostMmbNick			PostMmbNick
						, a.BlkMmbYn			BlkMmbYn
						, a.Ctt					Ctt
						, a.SymptyIconCd		SymptyIconCd
						, a.SymptyCnt			SymptyCnt
						, a.ComentCnt			ComentCnt
						, a.Regdt				Regdt
						, a.VotYn				VotYn
						, a.MmbVotStCd			MmbVotStCd
						, a.MmbVotStNm			MmbVotStNm
						, a.VotStCd				VotStCd
						, a.VotStNm				VotStNm
						, a.FileApndYn			FileApndYn
						, post_file.apnd_file_dv_cd                                                        	ApndFileDvCd
						, if(isnull(nullif(a.blk_mmb_reg_id, '')), post_file.file_logic_path, '')    		FileUrl
						, count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) 	FileTotal
						, row_number() over (partition by a.cart_post_reg_id order by a.Regdt)           	FileSeq`).
		Table(`(?) a`, subQ).
		// 게시물의 첨부파일
		Joins(`left join post_file
					on post_file.cart_post_reg_id = a.cart_post_reg_id`).
		Order(`a.Regdt desc, post_file.reg_seq asc`)

	err = crdValid.Scan(&postNFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)
	for _, v := range postNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			// 파일 순번이 1 일때만 게시물을 추가
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForCartInfoInqV110{
				BrdTypCd:         v.BrdTypCd,
				BrdNo:            v.BrdNo,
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
				PostListVotInfo: bmlmafiacart.PostListVotInfo{
					VotYn:      v.VotYn,
					MmbVotStCd: v.MmbVotStCd,
					MmbVotStNm: v.MmbVotStNm,
					VotStCd:    v.VotStCd,
					VotStNm:    v.VotStNm,
				},
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}

		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForCartInfoInq{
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
			reply.PostList[postNum].PostFileList = make([]bmlmafiacart.PostFileForCartInfoInq, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartInfoInqV110, 0)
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
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartInfoInq --> GetScorAndAddHistoryV110", enc.TxSucess(), enc.Name(), enc.Error())
			//return reply, false, enc.Code(), enc.Msg()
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

// CartInfoInqV120 : CART-04-001	카르텔  정보  조회
// @Summary :
// @Description : 가입되지 않은 마피아 회원(시민)도 조회 가능해야 함.
func CartInfoInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartInfoInqReq) (bmlmafiacart.CartInfoInqReplyV120, bool, string, string) {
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
		//cart               dbmlmafiacart.Cart
		err                            error
		txErr                          error
		enc                            *utility.ErrNCode
		crdValid, tx /*subQ,*/, sscrpQ *gorm.DB
		srvrTime                       time.Time
		rlseYn                         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		cartAcqsScor                   int64
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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
			utility.RecastStruct(u, &reply)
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
					on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Order(`NotiMttrRegdt desc`)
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

	sscrpQ = db.Select(`sp.cart_reg_id
                         , psp.sscrp_plan_reg_id
                         , psp.cart_post_reg_id
                         , msp.mmb_reg_id
						, sp.sscrp_plan_no
						, sp.sscrp_plan_nm
						, sp.sscrp_plan_lvl
						, sp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join sscrp_plan sp
				on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
				on psp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id
			`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	crdValid = db.
		Select(`cb.brd_typ_cd                                                                    BrdTypCd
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
						, mmb_blk.blk_mmb_reg_id
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cp.ctt, '')                       Ctt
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
					, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
					, pp.sscrp_plan_no                           SscrpPlanNo
					, pp.sscrp_plan_nm                           SscrpPlanNm
					, pp.sscrp_plan_lvl                          SscrpPlanLvl
					, pp.sscrp_plan_st_cd                        SscrpPlanStCd
					, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
					, pp.strdt                                   MmbSscrpStrdt
					, pp.enddt                                   MmbSscrpEnddt
						`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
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
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd != ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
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
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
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
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ).
		Order(`Regdt desc`)

	// 미가입 맴버이면 구독 확인 안함
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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
						, mmb_blk.blk_mmb_reg_id
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
						, if(cp.sscrp_post_inq_yn = ?, ?, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cp.ctt, ''))                       Ctt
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
						, '' MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독 게시물 공개가 아니면
			bcnmafiacart.FlagN,
			// 미가입자는 조회불가능하므로 구독플랜가입멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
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
						, mmb_blk.blk_mmb_reg_id
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
						, if(cp.sscrp_post_inq_yn = ?
								, if(if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) != ?, ?, cp.ctt)
								, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cp.ctt, '')
							)														                       Ctt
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
						, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독 게시물 공개가 아니면
			bcnmafiacart.FlagN,

			// --구독여부 확인
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// --구독여부 확인 끝

			// 구독 플랜가입이 아니면
			bcnmafiacart.FlagY,
			// 미가입자는 조회불가능하므로 구독플랜가입멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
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

	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSame(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			// TODO 향후 첨부파일 조회해서 블러처리 필요.
			if !IsSame(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) && len(v.Ctt) > 0 {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew, bmlmafiacart.PostInfoInqReq{
					MmbNo:  pRequest.MmbNo,
					CartNo: pRequest.CartNo,
					BrdNo:  v.BrdNo,
					BltnNo: v.BltnNo,
				}, v.CartPostRegId, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile])
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSame(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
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
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartInfoInq --> GetScorAndAddHistoryV110", enc.TxSucess(), enc.Name(), enc.Error())
			//return reply, false, enc.Code(), enc.Msg()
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
		reply          bmlmafiacart.BltnAtclListInqReplyV110
		cartNEntyV110  bmlmafiacart.CartNEntyV110
		postList       []bmlmafiacart.PostNFileForBltnAtclListInqV110
		postFileList   []bmlmafiacart.PostFileForBltnAtclListInq
		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> cartNEntyV110", cartNEntyV110)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		Select(`cp.cart_post_reg_id
           , c.cart_reg_id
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
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd != ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting)
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
			//		on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
			//		and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               PostRegId
					 , a.brd_no                                                                         BrdNo
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.bltn_no                                                                        BltnNo
					 , mmb_info.mmb_no                                                                  PostMmbNo
					 , mmb_info.mmb_st_cd                                                               PostMmbStCd
					 , mmb_info.nick                                                                    PostMmbNick
					 , mmb_blk.blk_mmb_reg_id
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	BlkMmbYn
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), a.ctt, '')                        Ctt
					 , mmb_info.mmb_no                                                                  PostMmbNo
					 , mmb_info.mmb_st_cd                                                               PostMmbStCd
					 , mmb_info.nick                                                                    PostMmbNick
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
					 , post_file.apnd_file_dv_cd                                                        ApndFileDvCd
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), post_file.file_logic_path, '')    FileUrl
					 , count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) FileTotal
					 , row_number() over (partition by a.cart_post_reg_id order by a.regdt)             FileSeq
					`,
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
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
		// 게시물의 게시자 : 탈퇴하였더라도 조회되어야 함.
		Joins(`inner join (select * from mmb_info) mmb_info
						on mmb_info.mmb_reg_id = a.mmb_reg_id`).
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
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForBltnAtclListInqV110{
				BrdNo:        v.BrdNo,
				BrdTypCd:     v.BrdTypCd,
				BltnNo:       v.BltnNo,
				PostMmbNo:    v.PostMmbNo,
				PostMmbStCd:  v.PostMmbStCd,
				PostMmbNick:  v.PostMmbNick,
				BlkMmbYn:     v.BlkMmbYn,
				Ctt:          v.Ctt,
				SymptyIconCd: v.SymptyIconCd,
				SymptyCnt:    v.SymptyCnt,
				ComentCnt:    v.ComentCnt,
				Regdt:        v.Regdt,
				PostListVotInfo: bmlmafiacart.PostListVotInfo{
					VotYn:      v.VotYn,
					MmbVotStCd: v.MmbVotStCd,
					MmbVotStNm: v.MmbVotStNm,
					VotStCd:    v.VotStCd,
					VotStNm:    v.VotStNm,
				},
				PostFileList: postFileList,
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}

		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForBltnAtclListInq{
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
			reply.PostList[postNum].PostFileList = make([]bmlmafiacart.PostFileForBltnAtclListInq, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForBltnAtclListInqV110, 0)
	}

	return reply, true, "", ""
}

// BltnAtclListInqV120 : CART-04-002	게시물  목록  조회
// @Summary :
// @Description :
func BltnAtclListInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BltnAtclListInqReq) (bmlmafiacart.BltnAtclListInqReplyV120, bool, string, string) {
	var (
		reply                  bmlmafiacart.BltnAtclListInqReplyV120
		cartNEntyV110          bmlmafiacart.CartNEntyV110
		postList               []bmlmafiacart.PostNFileForBltnAtclListInqV120
		postNPlan              bmlmafiacart.NtryCartNrstPostV120
		postNPlans             []bmlmafiacart.NtryCartNrstPostV120
		postFiles              []bmlmafiacart.PostFileForPostInfoInqV120
		err                    error
		enc                    *utility.ErrNCode
		crdValid, subQ, sscrpQ *gorm.DB
		rlseYn                 = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> cartNEntyV110", cartNEntyV110)

	sscrpQ = db.Select(`sp.cart_reg_id
                         , psp.sscrp_plan_reg_id
                         , psp.cart_post_reg_id
                         , msp.mmb_reg_id
						, sp.sscrp_plan_no
						, sp.sscrp_plan_nm
						, sp.sscrp_plan_lvl
						, sp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join sscrp_plan sp
				on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
				on psp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id
			`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		Select(`cp.cart_post_reg_id
				   , c.cart_reg_id
				   , cp.cart_brd_reg_id
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
				   , cp.ctt
				   , cp.coment_tot_cnt
				   , cp.mmb_reg_id
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
				   , cp.sscrp_post_inq_yn
					, '' MmbPostSscrpYn
					, '' SscrpPlanNo
					, '' SscrpPlanNm
					, 0 SscrpPlanLvl
					, '' SscrpPlanStCd
					, '' MmbSscrpStCd
					, ? MmbSscrpStrdt
					, ? MmbSscrpEnddt`,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd != ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = c.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ)
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Select(`cp.cart_post_reg_id
				   , c.cart_reg_id
				   , cp.cart_brd_reg_id
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
				   , cp.ctt
				   , cp.coment_tot_cnt
				   , cp.mmb_reg_id
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
				   , cp.sscrp_post_inq_yn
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
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
			//		on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
			//		and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               PostRegId
					 , a.brd_no                                                                         BrdNo
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.bltn_no                                                                        BltnNo
					 , mmb_info.mmb_no                                                                  PostMmbNo
					 , mmb_info.mmb_st_cd                                                               PostMmbStCd
					 , mmb_info.nick                                                                    PostMmbNick
					 , mmb_blk.blk_mmb_reg_id
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	BlkMmbYn
					 , if(a.sscrp_post_inq_yn = ?
							, if(a.MmbPostSscrpYn = ?
									, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), a.ctt, '')
									, ?)
							, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), a.ctt, '')
						)														                        Ctt
					 , mmb_info.mmb_no                                                                  PostMmbNo
					 , mmb_info.mmb_st_cd                                                               PostMmbStCd
					 , mmb_info.nick                                                                    PostMmbNick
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
					, a.MmbPostSscrpYn
					, a.SscrpPlanNo
					, a.SscrpPlanNm
					, a.SscrpPlanLvl
					, a.SscrpPlanStCd
					, a.MmbSscrpStCd
					, a.MmbSscrpStrdt
					, a.MmbSscrpEnddt`,
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시물공개여부가 노이면(공개하지 않으면)
			bcnmafiacart.FlagN,
			// 구독자일 때
			bcnmafiacart.FlagY,
			// 구독안내멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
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
		// 게시물의 게시자 : 탈퇴하였더라도 조회되어야 함.
		Joins(`inner join (select * from mmb_info) mmb_info
						on mmb_info.mmb_reg_id = a.mmb_reg_id`).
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

	// 게시물
	utility.RecastStruct(postList, &reply.PostList)
	// 조회된 정보가 달라 수동 컨버팅
	for _, pl := range postList {
		postNPlan.CartPostRegId = pl.PostRegId
		postNPlan.BrdNo = pl.BrdNo
		postNPlan.BltnNo = pl.BltnNo
		postNPlans = append(postNPlans, postNPlan)
	}

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSame(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			// TODO 향후 첨부파일 조회해서 블러처리 필요.
			if !IsSame(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) && len(v.Ctt) > 0 {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew, bmlmafiacart.PostInfoInqReq{
					MmbNo:  pRequest.MmbNo,
					CartNo: pRequest.CartNo,
					BrdNo:  v.BrdNo,
					BltnNo: v.BltnNo,
				}, v.CartPostRegId, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile])
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSame(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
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
		reply         bmlmafiacart.CartMenuInqReplyV110
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		profile       bmlmafiacart.ProfileForCartMenuInqV110
		brdInfos      []bmlmafiacart.BrdInfoForCartMenuInqV110
		brdNAuths     []bmlmafiacart.BrdNAuthForCartMenuInqV110
		err           error
		enc           *utility.ErrNCode
		subQ          *gorm.DB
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

	err = db.Select(`mmb_ntry_cart_info.cart_ntry_st_cd 	CartNtryStCd
						, mmb_prof_img.file_logic_path 		ProfNftCrdImgUrl
						, mmb_info.nick 					Nick
						, mmb_ntry_cart_info.cart_mmb_grd_reg_id	CartMmbGrdRegId
						, cmg.cart_mmb_grd_no 				CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 				CartMmbGrdNm
						`).
		Table(`(select * from mmb_info where mmb_no = ? and mmb_st_cd = ?) mmb_info`, pRequest.MmbNo, bcnmafiamem.StepAllCompl).
		Joins(`left join (?) mmb_ntry_cart_info
    				on mmb_ntry_cart_info.mmb_reg_id = mmb_info.mmb_reg_id`, subQ).
		Joins(`left join cart_mmb_grd cmg
					on mmb_ntry_cart_info.cart_reg_id = cmg.cart_reg_id
					and cmg.cart_mmb_grd_reg_id = mmb_ntry_cart_info.cart_mmb_grd_reg_id
					and cmg.use_yn = ?`, bcnmafiacart.FlagY).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
    				on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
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
	err = db.Select(`cart_brd.brd_no 		BrdNo
						, cart_brd.brd_typ_cd 		BrdTypCd
						, com_cd_info.com_cd_nm 	BrdTypNm
						, cart_brd.brd_st_cd 		BrdStCd
						, cart_brd.brd_nm 			BrdNm
						, if(mmb_cart_brd_bkmk.cart_brd_reg_id is null, 'N', 'Y') 	BrdBkmkYn
						, cbai.cart_mmb_grd_reg_id 	CartMmbGrdRegId
						, cmg.cart_mmb_grd_no 		CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 		CartMmbGrdNm
						, cbai.reg					RegYn
						, cbai.inq		 			InqYn
						, cbai.chg		 			ChgYn
						, cbai.del	 				DelYn
						, cbai.mvg	 				MvgYn
						, cbai.admn_auth_yn	 		AdmnAuthYn
						`).
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) cart_brd`, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdUsing).
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing). // 카르텔 번호
		Joins(`left join (select cart_brd_reg_id from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    				on mmb_cart_brd_bkmk.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cart_brd.brd_typ_cd`).
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mmb_ntry_cart_info
    				on mmb_ntry_cart_info.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mmb_ntry_cart_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mmb_ntry_cart_info.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mmb_ntry_cart_info.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
		Joins(`left join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Order(`cart_brd.srt_seq`).
		Scan(&brdInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&brds)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&brdInfos)", brdInfos)

	for _, v := range brdInfos {
		brdNAuths = append(brdNAuths, bmlmafiacart.BrdNAuthForCartMenuInqV110{
			BrdNo:     v.BrdNo,
			BrdTypCd:  v.BrdTypCd,
			BrdStCd:   v.BrdStCd,
			BrdNm:     v.BrdNm,
			BrdBkmkYn: v.BrdBkmkYn,
			BrdAuth: bmlmafiacart.BrdAuthForCartMenuInqV110{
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
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForCartMenuInqV110, 0)
	}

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
		//brdNAuths     []bmlmafiacart.BrdNAuthForCartMenuInqV120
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

	err = db.Select(`mmb_ntry_cart_info.cart_ntry_st_cd 	CartNtryStCd
						, mmb_prof_img.file_logic_path 		ProfNftCrdImgUrl
						, mmb_info.nick 					Nick
						, mmb_ntry_cart_info.cart_mmb_grd_reg_id	CartMmbGrdRegId
						, cmg.cart_mmb_grd_no 				CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 				CartMmbGrdNm
						`).
		Table(`(select * from mmb_info where mmb_no = ? and mmb_st_cd = ?) mmb_info`, pRequest.MmbNo, bcnmafiamem.StepAllCompl).
		Joins(`left join (?) mmb_ntry_cart_info
    				on mmb_ntry_cart_info.mmb_reg_id = mmb_info.mmb_reg_id`, subQ).
		Joins(`left join cart_mmb_grd cmg
					on mmb_ntry_cart_info.cart_reg_id = cmg.cart_reg_id
					and cmg.cart_mmb_grd_reg_id = mmb_ntry_cart_info.cart_mmb_grd_reg_id
					and cmg.use_yn = ?`, bcnmafiacart.FlagY).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
    				on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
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
	err = db.Select(`cart_brd.brd_no 		BrdNo
						, cart_brd.brd_typ_cd 		BrdTypCd
						, com_cd_info.com_cd_nm 	BrdTypNm
						, cart_brd.brd_st_cd 		BrdStCd
						, cart_brd.brd_nm 			BrdNm
						, cart_brd.rlse_yn 			BrdRlseYn
						, if(mmb_cart_brd_bkmk.cart_brd_reg_id is null, 'N', 'Y') 	BrdBkmkYn
						, cbai.cart_mmb_grd_reg_id 	CartMmbGrdRegId
						, cmg.cart_mmb_grd_no 		CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 		CartMmbGrdNm
						, cbai.reg					RegYn
						, cbai.inq		 			InqYn
						, cbai.chg		 			ChgYn
						, cbai.del	 				DelYn
						, cbai.mvg	 				MvgYn
						, cbai.admn_auth_yn	 		AdmnAuthYn
						`).
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) cart_brd`, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdUsing).
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing). // 카르텔 번호
		Joins(`left join (select cart_brd_reg_id from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    				on mmb_cart_brd_bkmk.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cart_brd.brd_typ_cd`).
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mmb_ntry_cart_info
    				on mmb_ntry_cart_info.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mmb_ntry_cart_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mmb_ntry_cart_info.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mmb_ntry_cart_info.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
		Joins(`left join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Order(`cart_brd.srt_seq`).
		Scan(&brdInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&brds)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&brdInfos)", brdInfos)

	utility.RecastStruct(brdInfos, &reply.BrdList)

	for i, v := range brdInfos {
		utility.RecastStruct(v, &reply.BrdList[i].BrdAuth)
	}

	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForCartMenuInqV120, 0)
	}

	return reply, true, "", ""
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 해당 게시판 즐겨찾기 조회
	err = db.Model(&mmbCartBrdBkmk).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) mmb_info
					on mmb_info.mmb_reg_id = mmb_cart_brd_bkmk.mmb_reg_id`, pRequest.MmbNo).
		Joins(`inner join mmb_ntry_cart_info on mmb_ntry_cart_info.mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`inner join (select * from cart where cart_no = ?) cart
    				on cart.cart_reg_id = mmb_ntry_cart_info.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id
					and cart_brd.cart_brd_reg_id = mmb_cart_brd_bkmk.cart_brd_reg_id`, pRequest.BrdNo).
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
	// Y 일 경우 등록요청
	switch pRequest.BrdBkmkYn {
	case bcnmafiacart.FlagY:
		// 이전에 즐겨찾기 등록이 되어 있지 않았다면,
		if len(mmbCartBrdBkmk.CartBrdRegId) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)

			mmbCartBrdBkmk.InitMmbCartBrdBkmk()
			mmbCartBrdBkmk.MmbRegId = pMmbInfo.MmbRegId
			mmbCartBrdBkmk.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
			mmbCartBrdBkmk.Regdt = srvrTime
			mmbCartBrdBkmk.Regr = pMmbInfo.MmbRegId
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> Create(&mmbCartBrdBkmk)", mmbCartBrdBkmk)
			crdValid = db.Create(&mmbCartBrdBkmk)
			err = crdValid.Error
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Create(&mmbCartBrdBkmk)", bcnmafiacommon.E001201044, bcnmafiacommon.E001201044Caus, bcnmafiacommon.E001201044Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Create(&mmbCartBrdBkmk)", bcnmafiacommon.E001201045, bcnmafiacommon.E001201045Caus, bcnmafiacommon.E001201045Msg, nil)
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		} else {
			// 이미 등록되어 있었다면
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg", bcnmafiacommon.E001201046, bcnmafiacommon.E001201046Caus, bcnmafiacommon.E001201046Msg, errors.New("이미 즐겨찾기 등록이 되어 있습니다."))
			return reply, false, enc.Code(), enc.Msg()
		}
	// 등록 해제
	case bcnmafiacart.FlagN:
		// 이전에 즐겨찾기 등록이 되어있지 않다면
		if len(mmbCartBrdBkmk.CartBrdRegId) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg", bcnmafiacommon.E001201047, bcnmafiacommon.E001201047Caus, bcnmafiacommon.E001201047Msg, errors.New("이전에 즐겨찾기 등록이 되어 있지 않았던 메뉴입니다."))
			return reply, false, enc.Code(), enc.Msg()
		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuBkmkReg --> Delete(&mmbCartBrdBkmk)", mmbCartBrdBkmk)
			crdValid = db.Limit(1).Find(&mmbCartBrdBkmk, &mmbCartBrdBkmk).Delete(&mmbCartBrdBkmk, &mmbCartBrdBkmk)
			err = crdValid.Error
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Delete(&mmbCartBrdBkmk)", bcnmafiacommon.E001201048, bcnmafiacommon.E001201048Caus, bcnmafiacommon.E001201048Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "CartMenuBkmkReg --> Delete(&mmbCartBrdBkmk)", bcnmafiacommon.E001201049, bcnmafiacommon.E001201049Caus, bcnmafiacommon.E001201049Msg, errors.New("회원의 카르텔 메뉴 즐겨찾기 삭제 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		}
	default:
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
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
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
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtMmbChk])).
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
		reply         bmlmafiacart.BrdListInqReplyV110
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		cartBrdList   []bmlmafiacart.BrdForBrdListInqV110
		brdNAuths     []bmlmafiacart.BrdNAuthForBrdListInqV110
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

	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cart_brd.srt_seq ASC`)).
		Select(`cart_brd.brd_no 			BrdNo
					, cart_brd.brd_typ_cd 		BrdTypCd
					, ccityp.com_cd_nm 			BrdTypNm
					, cart_brd.brd_st_cd 		BrdStCd
					, ccist.com_cd_nm 			BrdStNm
					, cart_brd.brd_nm 			BrdNm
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
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd <> ?) cart_brd`, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdDeleted).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from com_cd_info) ccityp
					on ccityp.com_cd = cart_brd.brd_typ_cd`).
		Joins(`left join (select * from com_cd_info) ccist
					on ccist.com_cd = cart_brd.brd_st_cd`).
		Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
    				on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
		Joins(`inner join (select * from cart_brd_auth_info) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`).
		Find(&cartBrdList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdListInq --> Find(&cartBrdList)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	for _, v := range cartBrdList {
		brdNAuths = append(brdNAuths, bmlmafiacart.BrdNAuthForBrdListInqV110{
			BrdNo:    v.BrdNo,
			BrdTypCd: v.BrdTypCd,
			BrdTypNm: v.BrdTypNm,
			BrdStCd:  v.BrdStCd,
			BrdStNm:  v.BrdStNm,
			BrdNm:    v.BrdNm,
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
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForBrdListInqV110, 0)
	}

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

	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cart_brd.srt_seq ASC`)).
		Select(`cart_brd.brd_no 			BrdNo
					, cart_brd.brd_typ_cd 		BrdTypCd
					, ccityp.com_cd_nm 			BrdTypNm
					, cart_brd.brd_st_cd 		BrdStCd
					, ccist.com_cd_nm 			BrdStNm
					, cart_brd.brd_nm 			BrdNm
					, cart_brd.rlse_yn 			BrdRlseYn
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
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd <> ?) cart_brd`, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdDeleted).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 명
		Joins(`left join (select * from com_cd_info) ccityp
					on ccityp.com_cd = cart_brd.brd_typ_cd`).
		// 게시판 명
		Joins(`left join (select * from com_cd_info) ccist
					on ccist.com_cd = cart_brd.brd_st_cd`).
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
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`).
		// 카르텔 맴버 등급 : 운영자
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and cart_mmb_dv_cd = ? and use_yn = ?) cmgadm
                    on cmgadm.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.CartMmbDvAdmin, bcnmafiacart.FlagY).
		// 카르텔 게시판 권한 정보 : 운영자
		Joins(`inner join (select * from cart_brd_auth_info) cbaiadm
                    on cbaiadm.cart_brd_reg_id = cart_brd.cart_brd_reg_id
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
// @Description :
func BrdRegV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdRegReqV110) (bmlmafiacart.BrdRegReplyV110, bool, string, string) {
	var (
		reply            bmlmafiacart.BrdRegReplyV110
		cartNEntyV110    bmlmafiacart.CartNEntyV110
		cart             dbmlmafiacart.Cart
		cartBrd          dbmlmafiacart.CartBrd
		cartBrdAuthInfo  dbmlmafiacart.CartBrdAuthInfo
		cartBrdAuthInfos []dbmlmafiacart.CartBrdAuthInfo
		cartBaseBrdAuths []dbmlmafiacart.CartBaseBrdAuthSettpInfo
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
	err = db.Model(&cartBaseBrd).Limit(1).Find(&cartBaseBrd).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartBaseBrd)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Find(&cartBaseBrd)", cartBaseBrd)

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
	cartBrd.CartBrdRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdCarBrd, bcnmafiacart.SuffixRegIdCarBrd) //카르텔게시판등록ID
	cartBrd.CartRegId = cart.CartRegId                                                                       //카르텔등록ID
	cartBrd.BrdTypCd = bcnmafiacart.CartBrdTypeNormal                                                        //게시판유형코드
	cartBrd.BrdNm = pRequest.BrdNm                                                                           //게시판명
	cartBrd.BrdNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)              //게시판번호
	cartBrd.BrdStCd = bcnmafiacart.CartBrdUsing                                                              //게시판상태코드
	cartBrd.ApndImgFileCnt = cartBaseBrd.ApndImgFileCnt                                                      //첨부이미지파일수
	cartBrd.ApndVideoFileCnt = cartBaseBrd.ApndVideoFileCnt                                                  //첨부동영상파일수
	cartBrd.SrtSeq = brdCount + 1                                                                            //정렬순서 - 해당 카르텔 게시판의 수를 1만큼 증가시켜 등록함
	if !(strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> pRequest.BrdRlseYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.BrdRlseYn : "+pRequest.BrdRlseYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	cartBrd.RlseYn = pRequest.BrdRlseYn //공개여부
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
			cartBrdAuthInfo.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
			// 카르텔맴버그룹번호로부터 카르텔맴버그룹등록아이디 가져오기
			cartMmbGrd = getCartMmbGrdFromGrdNo(cartMmbGrds, v.CartMmbGrdNo)
			cartBrdAuthInfo.CartMmbGrdRegId = cartMmbGrd.CartMmbGrdRegId

			// 개설자는 모두 Y
			if strings.Compare(cartMmbGrd.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) == 0 {
				cartBrdAuthInfo.Reg = bcnmafiacart.FlagY        //등록
				cartBrdAuthInfo.Inq = bcnmafiacart.FlagY        //조회
				cartBrdAuthInfo.Chg = bcnmafiacart.FlagY        //수정
				cartBrdAuthInfo.Del = bcnmafiacart.FlagY        //삭제
				cartBrdAuthInfo.Mvg = bcnmafiacart.FlagY        //이동
				cartBrdAuthInfo.AdmnAuthYn = bcnmafiacart.FlagY //관리자권한여부
			} else {
				cartBrdAuthInfo.Reg = strings.ToUpper(v.RegYn)             //등록
				cartBrdAuthInfo.Inq = strings.ToUpper(v.InqYn)             //조회
				cartBrdAuthInfo.Chg = strings.ToUpper(v.ChgYn)             //수정
				cartBrdAuthInfo.Del = strings.ToUpper(v.DelYn)             //삭제
				cartBrdAuthInfo.Mvg = strings.ToUpper(v.MvgYn)             //이동
				cartBrdAuthInfo.AdmnAuthYn = strings.ToUpper(v.AdmnAuthYn) //관리자권한여부

				// 관리권한이 있는 경우 조회, 삭제 기능은 무조건 Y. 삭제 기능 체크가 안되어 있는 경우 게시판 관리 설정이 되어 있는 경우 삭제를 할 수 있는 건지 없는 것인지 모호해짐
				if strings.Compare(v.AdmnAuthYn, bcnmafiacart.FlagY) == 0 {
					cartBrdAuthInfo.Inq = bcnmafiacart.FlagY //조회
					cartBrdAuthInfo.Chg = bcnmafiacart.FlagY //수정
					cartBrdAuthInfo.Del = bcnmafiacart.FlagY //삭제
					cartBrdAuthInfo.Mvg = bcnmafiacart.FlagY //이동
				}

				// 공개설정이 되어 있는 경우 읽기는 무조건 Y
				if strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 {
					cartBrdAuthInfo.Inq = bcnmafiacart.FlagY //조회
				}
			}
			cartBrdAuthInfo.Regdt = srvrTime
			cartBrdAuthInfo.Regr = pMmbInfo.MmbRegId

			cartBrdAuthInfos = append(cartBrdAuthInfos, cartBrdAuthInfo)
		}
	} else {
		// 기본 게시판 권한 설정 정보
		err = tx.Scan(&cartBaseBrdAuths).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Scan(&cartBaseBrdAuths)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Scan(&cartBaseBrdAuths)", cartBaseBrdAuths)

		for _, v := range cartBaseBrdAuths {
			cartBrdAuthInfo.InitCartBrdAuthInfo()
			cartBrdAuthInfo.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
			// 기본 권한 설정 후 하단에서 개별등급권한 또는 전체권한으로 덮어씌움
			cartBrdAuthInfo.CartMmbGrdRegId = getCartMmbGrdFromDvCd(cartMmbGrds, v.CartMmbDvCd).CartMmbGrdRegId
			cartBrdAuthInfo.Reg = v.Reg               //등록
			cartBrdAuthInfo.Inq = v.Inq               //조회
			cartBrdAuthInfo.Chg = v.Chg               //수정
			cartBrdAuthInfo.Del = v.Del               //삭제
			cartBrdAuthInfo.Mvg = v.Mvg               //이동
			cartBrdAuthInfo.AdmnAuthYn = v.AdmnAuthYn //관리자권한여부
			cartBrdAuthInfo.Regdt = srvrTime
			cartBrdAuthInfo.Regr = pMmbInfo.MmbRegId

			cartBrdAuthInfos = append(cartBrdAuthInfos, cartBrdAuthInfo)
		}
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
		reply             bmlmafiacart.BrdChgReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartBrd           dbmlmafiacart.CartBrd
		cartBrdAuthInfo   dbmlmafiacart.CartBrdAuthInfo
		cartBaseBrdAuth   dbmlmafiacart.CartBaseBrdAuthSettpInfo
		cartBaseBrdAuths  []dbmlmafiacart.CartBaseBrdAuthSettpInfo
		cartMmbGrd        dbmlmafiacart.CartMmbGrd
		cartMmbGrds       []dbmlmafiacart.CartMmbGrd

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr error
		enc        *utility.ErrNCode
	)

	pRequest.BrdRlseYn = strings.ToUpper(pRequest.BrdRlseYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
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
		cartBrd.BrdNm = pRequest.BrdNm //게시판명
		cartBrd.BrdStCd = cartNBrdNEntyV110.BrdStCd
		cartBrd.ApndImgFileCnt = cartNBrdNEntyV110.ApndImgFileCnt
		cartBrd.ApndVideoFileCnt = cartNBrdNEntyV110.ApndVideoFileCnt
		cartBrd.SrtSeq = cartNBrdNEntyV110.SrtSeq
		if !(strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagN) == 0) {
			enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> pRequest.BrdRlseYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.BrdRlseYn : "+pRequest.BrdRlseYn))
			return reply, false, enc.Code(), enc.Msg()
		}
		cartBrd.RlseYn = pRequest.BrdRlseYn //공개여부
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

	crdValid = tx.Model(&cartMmbGrd).Where(`cart_reg_id = ?`, cartNBrdNEntyV110.CartRegId).Find(&cartMmbGrds)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartMmbGrds)", bcnmafiacommon.E001201135, bcnmafiacommon.E001201135Caus, bcnmafiacommon.E001201135Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartMmbGrds)", bcnmafiacommon.E001201136, bcnmafiacommon.E001201136Caus, bcnmafiacommon.E001201136Msg, errors.New(cartNBrdNEntyV110.CartNm+" 카르텔의 맴버 등급 설정 오류 - 맴버등급 조회 안됨"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 등급별 권한 설정
	// 개별권한 --> 전체권한 --> 기본권한 의 우선순위로 적용 - 풀어서 말하자면 개별권한이 있다면 개별권한이 가장 우선순위가 되어 적용됨. 개별, 전체 권한이 없으면 기본권한설정이 적용됨
	// 요청에 개별 권한이 있다면
	if len(pRequest.BrdAuth) > 0 {
		for _, v := range pRequest.BrdAuth {
			cartBrdAuthInfo.InitCartBrdAuthInfo()
			cartBrdAuthInfo.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
			// 카르텔맴버그룹번호로부터 카르텔맴버그룹등록아이디 가져오기
			cartMmbGrd = getCartMmbGrdFromGrdNo(cartMmbGrds, v.CartMmbGrdNo)
			cartBrdAuthInfo.CartMmbGrdRegId = cartMmbGrd.CartMmbGrdRegId

			// 개설자는 모두 Y
			if strings.Compare(cartMmbGrd.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) == 0 {
				cartBrdAuthInfo.Reg = bcnmafiacart.FlagY        //등록
				cartBrdAuthInfo.Inq = bcnmafiacart.FlagY        //조회
				cartBrdAuthInfo.Chg = bcnmafiacart.FlagY        //수정
				cartBrdAuthInfo.Del = bcnmafiacart.FlagY        //삭제
				cartBrdAuthInfo.Mvg = bcnmafiacart.FlagY        //이동
				cartBrdAuthInfo.AdmnAuthYn = bcnmafiacart.FlagY //관리자권한여부
			} else {
				cartBrdAuthInfo.Reg = strings.ToUpper(v.RegYn)             //등록
				cartBrdAuthInfo.Inq = strings.ToUpper(v.InqYn)             //조회
				cartBrdAuthInfo.Chg = strings.ToUpper(v.ChgYn)             //수정
				cartBrdAuthInfo.Del = strings.ToUpper(v.DelYn)             //삭제
				cartBrdAuthInfo.Mvg = strings.ToUpper(v.MvgYn)             //이동
				cartBrdAuthInfo.AdmnAuthYn = strings.ToUpper(v.AdmnAuthYn) //관리자권한여부

				// 관리권한이 있는 경우 조회, 삭제 기능은 무조건 Y. 삭제 기능 체크가 안되어 있는 경우 게시판 관리 설정이 되어 있는 경우 삭제를 할 수 있는 건지 없는 것인지 모호해짐
				if strings.Compare(v.AdmnAuthYn, bcnmafiacart.FlagY) == 0 {
					cartBrdAuthInfo.Inq = bcnmafiacart.FlagY //조회
					cartBrdAuthInfo.Chg = bcnmafiacart.FlagY //수정
					cartBrdAuthInfo.Del = bcnmafiacart.FlagY //삭제
					cartBrdAuthInfo.Mvg = bcnmafiacart.FlagY //이동
				}

				// 공개설정이 되어 있는 경우 읽기는 무조건 Y
				if strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 {
					cartBrdAuthInfo.Inq = bcnmafiacart.FlagY //조회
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
	} else {
		// 기본 게시판 권한 설정 정보
		//cartBaseBrdAuth.CartMmbDvCd = cartNBrdNEntyV110.CartMmbDvCd
		cartBaseBrdAuth.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
		err = tx.Find(&cartBaseBrdAuth, &cartBaseBrdAuths).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> Find(&cartBaseBrdAuth, &cartBaseBrdAuths)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> Find(&cartBaseBrdAuth, &cartBaseBrdAuths)", cartBaseBrdAuths)

		for _, v := range cartBaseBrdAuths {
			cartBrdAuthInfo.InitCartBrdAuthInfo()
			cartBrdAuthInfo.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
			// 기본 권한 설정 후 하단에서 개별등급권한 또는 전체권한으로 덮어씌움
			cartBrdAuthInfo.CartMmbGrdRegId = getCartMmbGrdFromDvCd(cartMmbGrds, v.CartMmbDvCd).CartMmbGrdRegId
			cartBrdAuthInfo.Reg = v.Reg               //등록
			cartBrdAuthInfo.Inq = v.Inq               //조회
			cartBrdAuthInfo.Chg = v.Chg               //수정
			cartBrdAuthInfo.Del = v.Del               //삭제
			cartBrdAuthInfo.Mvg = v.Mvg               //이동
			cartBrdAuthInfo.AdmnAuthYn = v.AdmnAuthYn //관리자권한여부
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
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
                        and cmg.cart_reg_id = cb.cart_reg_id`, cartNBrdNEntyV110.CartRegId, bcnmafiacart.FlagY).
		Find(&cartBrdAuthInfoForBrdChgs)
	err = crdValid.Error
	if err != nil {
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
		cartBrd.BrdNm = pRequest.BrdNm //게시판명
		cartBrd.BrdStCd = cartNBrdNEntyV110.BrdStCd
		cartBrd.ApndImgFileCnt = cartNBrdNEntyV110.ApndImgFileCnt
		cartBrd.ApndVideoFileCnt = cartNBrdNEntyV110.ApndVideoFileCnt
		cartBrd.SrtSeq = cartNBrdNEntyV110.SrtSeq
		if !(strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagN) == 0) {
			enc = enc.NewTxSuccess(pMmbInfo, "BrdChg --> pRequest.BrdRlseYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.BrdRlseYn : "+pRequest.BrdRlseYn))
			return reply, false, enc.Code(), enc.Msg()
		}
		cartBrd.RlseYn = pRequest.BrdRlseYn //공개여부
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
				if IsSame(v.CartMmbGrdNo, w.CartMmbGrdNo) {
					// 변경사항 비교를 위해 요청정보와 동일한 구조체로 변환
					utility.RecastStruct(w, &brdAuthForBrdChg)
					// 변경사항이 있는지 확인 후 다르다면 요청정보의 정보로 업데이트
					if !IsSame(v, brdAuthForBrdChg) {
						cartBrdAuthInfo.InitCartBrdAuthInfo()
						cartBrdAuthInfo.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
						// 카르텔맴버그룹번호로부터 카르텔맴버그룹등록아이디 가져오기
						cartBrdAuthInfo.CartMmbGrdRegId = w.CartMmbGrdRegId

						// 개설자는 모두 Y
						if strings.Compare(w.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) == 0 {
							cartBrdAuthInfo.Reg = bcnmafiacart.FlagY        //등록
							cartBrdAuthInfo.Inq = bcnmafiacart.FlagY        //조회
							cartBrdAuthInfo.Chg = bcnmafiacart.FlagY        //수정
							cartBrdAuthInfo.Del = bcnmafiacart.FlagY        //삭제
							cartBrdAuthInfo.Mvg = bcnmafiacart.FlagY        //이동
							cartBrdAuthInfo.AdmnAuthYn = bcnmafiacart.FlagY //관리자권한여부
						} else {
							cartBrdAuthInfo.Reg = strings.ToUpper(v.RegYn)             //등록
							cartBrdAuthInfo.Inq = strings.ToUpper(v.InqYn)             //조회
							cartBrdAuthInfo.Chg = strings.ToUpper(v.ChgYn)             //수정
							cartBrdAuthInfo.Del = strings.ToUpper(v.DelYn)             //삭제
							cartBrdAuthInfo.Mvg = strings.ToUpper(v.MvgYn)             //이동
							cartBrdAuthInfo.AdmnAuthYn = strings.ToUpper(v.AdmnAuthYn) //관리자권한여부

							// 관리권한이 있는 경우 조회, 삭제 기능은 무조건 Y. 삭제 기능 체크가 안되어 있는 경우 게시판 관리 설정이 되어 있는 경우 삭제를 할 수 있는 건지 없는 것인지 모호해짐
							if strings.Compare(v.AdmnAuthYn, bcnmafiacart.FlagY) == 0 {
								cartBrdAuthInfo.Inq = bcnmafiacart.FlagY //조회
								cartBrdAuthInfo.Chg = bcnmafiacart.FlagY //수정
								cartBrdAuthInfo.Del = bcnmafiacart.FlagY //삭제
								cartBrdAuthInfo.Mvg = bcnmafiacart.FlagY //이동
							}

							// 공개설정이 되어 있는 경우 읽기는 무조건 Y
							if strings.Compare(pRequest.BrdRlseYn, bcnmafiacart.FlagY) == 0 {
								cartBrdAuthInfo.Inq = bcnmafiacart.FlagY //조회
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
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

	// 공지사항, 한줄응원, 스토리 게시판 삭제 불가능
	if strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) == 0 ||
		strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) == 0 ||
		strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeStory) == 0 {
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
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
			}
		}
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

	// 게시판 목록 다시 조회하여 응답메시지 생성
	crdValid = tx.Select(`cart_brd.brd_no	BrdNo
							, cart_brd.brd_nm		BrdNm
							, cart_brd.brd_typ_cd	BrdTypCd
							, cart_brd.srt_seq		SrtSeq
							`).
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cart_brd on cart_brd.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		Order(`cart_brd.srt_seq`)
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
		reply             bmlmafiacart.PostComentListInqReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		comments          []bmlmafiacart.ComentForPostComentListInq
		postComent        dbmlmafiacart.PostComent
		err               error
		enc               *utility.ErrNCode
		subQFrom          *gorm.DB
		subQParent        *gorm.DB
		subQChild         *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-001	댓글  목록  조회*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentListInq --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentListInq --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	subQFrom = db.Select(`post_coment.coment_no      ComentNo
							, post_coment.coment_reg_id
							, post_coment.prts_coment_reg_id
							, pc.coment_no               			UprComentNo
							, mmb_info.mmb_no            			ComentMmbNo
							, mmb_info.mmb_st_cd					ComentMmbStCd
							, mmb_info.nick              			ComentMmbNick
							, post_coment.coment_lvl     			ComentLvl
							, mmb_prof_img.file_logic_path 			ComentMmbProfNftCrdImgUrl
							, if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
							, if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
							, post_coment.del_yn 		  			ComentDelYn
							, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
							, post_coment.regdt          			Regdt
							`).
		Model(&postComent).
		Joins(`left join post_coment pc
					on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 					on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    				on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                		on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent]))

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

	if pRequest.PageNo == 0 {
		pRequest.PageNo = 1
	}
	switch {
	case pRequest.Pagerecnum > bcnmafiacommon.MaxPaginateListCnt:
		pRequest.Pagerecnum = bcnmafiacommon.MaxPaginateListCnt
	case pRequest.Pagerecnum <= 0:
		pRequest.Pagerecnum = bcnmafiacommon.DfltListCnt
	}
	offset := (pRequest.PageNo - 1) * pRequest.Pagerecnum

	err = db.Raw(`with recursive cte (ComentNo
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
				) select * from cte order by ordstr, ComentLvl, Regdt limit ? offset ?`, subQParent, subQChild, pRequest.Pagerecnum, offset).
		Scan(&comments).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentListInq --> Scan(&comments)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.ComentList = comments

	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForPostComentListInq, 0)
	}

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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-001	댓글  목록  조회*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-002	댓글  등록  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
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
	post.Title = &sql.NullString{String: postNBlk.Title, Valid: true}
	post.Ctt = postNBlk.Ctt
	post.PostStCd = postNBlk.PostStCd
	post.FileApndYn = postNBlk.FileApndYn
	post.VotYn = postNBlk.VotYn
	post.FileTotCnt = postNBlk.FileTotCnt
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
	if getJoinedYNCart(postNBlk.CartNtryStCd) {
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentReg --> getJoinedYNCart(postNBlk.CartNtryStCd)", "해당 게시물의 작성자가 참여중인 카르텔 회원이 아니므로 알림 발송하지 않음")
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-003	댓글  수정  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	post.BltnNo = pRequest.BltnNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> Find(&post)", post)
	err = db.
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-004	댓글  삭제  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDel --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-005	댓글  신고  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDcl --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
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
		reply             bmlmafiacart.PostComentInfoInqReplyV110
		postComentInfo    bmlmafiacart.PostComentInfoForPostComentInfoInq
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		post              dbmlmafiacart.CartPost
		err               error
		enc               *utility.ErrNCode
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-006	댓글 정보 조회*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentInfoInq --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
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

	err = db.Select(`post_coment.coment_no 									ComentNo
						, pc.coment_no 												UprComentNo
						, mmb_info.mmb_no 											ComentMmbNo
						, mmb_info.mmb_st_cd 										ComentMmbStCd
						, mmb_info.nick 											ComentMmbNick
						, post_coment.coment_lvl 									ComentLvl
						, post_coment.coment 										Coment
						, mmb_prof_img.file_logic_path 								ComentMmbProfNftCrdImgUrl
						, post_coment.coment_img_url 								ComentImgUrl
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 	BlkMmbYn
						, post_coment.regdt 										Regdt
						`).
		Table(`(select * from post_coment where coment_no = ?) post_coment`, pRequest.ComentNo).
		Joins(`left join post_coment pc
					on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 					on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    				on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_ntry_cart_info
					on cart_brd.cart_reg_id = mmb_ntry_cart_info.cart_reg_id
					and mmb_ntry_cart_info.mmb_reg_id = post_coment.mmb_reg_id`).
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_ntry_cart_info.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                		on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent])).
		Limit(1).Find(&postComentInfo).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentInfoInq --> Find(&postComentInfo)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 차단회원의 게시물은 조회 불가
	if strings.Compare(reply.BlkMmbYn, bcnmafiacart.FlagY) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentInfoInq --> Compare()", bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.PostComentInfoForPostComentInfoInq = postComentInfo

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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-15-006	댓글 정보 조회*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentInfoInq --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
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

	utility.RecastStruct(postComentInfo, &reply.PostComentInfoForPostComentInfoInq)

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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-16-001	공감  등록/수정  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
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
			if getJoinedYNCart(postNBlk.CartNtryStCd) {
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
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> getJoinedYNCart(postNBlk.CartNtryStCd)", "해당 게시물의 작성자가 참여중인 카르텔 회원이 아니므로 알림 발송하지 않음")
			}
		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyRegChg --> getJoinedYNCart(postNBlk.CartNtryStCd)", "자신의 글에는 알림 발송하지 않음")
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-16-002	공감  목록  조회*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostSymptyInq --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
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
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostSympaty])).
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
						, if(mmb_cart_brd_bkmk.cart_brd_reg_id is null, 'N', 'Y') 	BrdBkmkYn
						`).
		// 현재 관리자 페이지가 없기 때문에 생성되자마자 등록 상태가 아닌 사용 상태임. 추후 관리자 페이지가 구현되면 절차가 바뀔 수 있음.
		// 일반, story 게시판으로의 이동만 가능
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) cb`,
			cartNEntyV110.CartRegId, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and (cart_st_cd = ? || cart_st_cd = ?)) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartReg, bcnmafiacart.CartUsing).
		Joins(`left join (select cart_brd_reg_id from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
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
		reply         bmlmafiacart.PostInfoInqReplyV110
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		post          bmlmafiacart.PostInfoForPostInfoInqV110
		votsNItems    []bmlmafiacart.VotNItemForPostInfoInq
		symptyList    []bmlmafiacart.SymptyForPostInfoInq
		comments      []bmlmafiacart.ComentForPostInfoInq
		postFiles     []bmlmafiacart.PostFileForPostInfoInq

		cardBrd    dbmlmafiacart.CartBrd
		postFile   dbmlmafiacart.PostFile
		postComent dbmlmafiacart.PostComent
		postVot    dbmlmafiacart.PostVot

		err            error
		enc            *utility.ErrNCode
		votPtcnPpleCnt int64 = 0

		srvrTime, votEndDtm time.Time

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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> cartNEntyV110", cartNEntyV110)

	// 게시물이 조회되지 않은 경우 게시판 공개여부 확인 확인
	cardBrd.CartRegId = cartNEntyV110.CartRegId
	cardBrd.BrdNo = pRequest.BrdNo
	crdValid = db.Find(&cardBrd, &cardBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) && strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Compare(cardBrd.RlseYn, bcnmafiacart.FlagN)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	crdValid = db.
		Select(`cart_post.cart_post_reg_id
						, cart_post.post_st_cd 												CartPostStCd
						, cart_brd.brd_no 													BrdNo
						, cart_brd.brd_typ_cd 												BrdTypCd
						, cart_post.bltn_no 												BltnNo
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, '')	PostCtt
						, mmb_info.mmb_no 													PostMmbNo
						, mmb_info.mmb_st_cd 												PostMmbStCd
						, mmb_prof_img.file_logic_path 										PostMmbProfNftCrdImgUrl
						, mmb_info.nick 													PostMmbNick
						, cart_post.regdt													PostRegdt
						, cart_post.file_apnd_yn 											FileApndYn
						, cart_post.vot_yn 													VotYn
						, if(cart_post.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))								MmbVotStCd
						, if(cart_post.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))								MmbVotStNm
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, pv.vot_st_cd)				VotStCd
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, ccivsc.com_cd_nm)			VotStNm
						, cart_post.file_tot_cnt 											FileTotCnt
						, cart_post.coment_tot_cnt 											ComentTotCnt
						, cart_post.coment_wrtg_yn 											ComentWrtgYn
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?) 				BlkMmbYn
						`,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.VotEnded, bcnmafiacart.VotEndedNm,
			// 차단회원
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
		Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ? and rlse_yn like ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = cart_post.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = cart.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		// 회원의 상태는 필터링 하지 않음
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                		on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Joins(`left join post_vot
					on post_vot.cart_post_reg_id = cart_post.cart_post_reg_id`)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}
	err = crdValid.Find(&post).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Find(&post)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Find(&post)", post)
	crdValid = nil

	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, post.CartPostRegId, post.CartPostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	// 차단회원의 게시물은 조회 불가
	if strings.Compare(post.BlkMmbYn, bcnmafiacart.FlagY) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Compare()", bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.BrdNo = post.BrdNo                                     //게시판번호
	reply.BrdTypCd = post.BrdTypCd                               //게시판유형코드
	reply.BltnNo = post.BltnNo                                   //게시번호
	reply.PostCtt = post.PostCtt                                 //게시물내용
	reply.PostMmbNo = post.PostMmbNo                             //게시물회원번호
	reply.PostMmbStCd = post.PostMmbStCd                         //게시물회원상태코드
	reply.PostMmbProfNftCrdImgUrl = post.PostMmbProfNftCrdImgUrl //게시물회원프로필NFT카드이미지URL
	reply.PostMmbNick = post.PostMmbNick                         //게시물회원닉네임
	reply.PostRegdt = post.PostRegdt                             //게시물등록일
	reply.FileApndYn = post.FileApndYn                           //파일첨부여부
	reply.PostListVotInfo = bmlmafiacart.PostListVotInfo{
		VotYn:      post.VotYn,      //투표여부
		MmbVotStCd: post.MmbVotStCd, // 회원투표상태코드
		MmbVotStNm: post.MmbVotStNm, // 회원투표상태명
		VotStCd:    post.VotStCd,    // 투표상태코드
		VotStNm:    post.VotStNm,    // 투표상태명
	}
	reply.FileTotCnt = post.FileTotCnt     //파일총수
	reply.ComentTotCnt = post.ComentTotCnt //댓글총수
	reply.ComentWrtgYn = post.ComentWrtgYn //댓글작성여부

	// 게시물 첨부파일목록
	postFile.CartPostRegId = post.CartPostRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&postFiles)", postFile)
	err = db.Select(`pf.apnd_file_dv_cd 														PostApndFileDvCd
							, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), pf.file_logic_path, '')	PostFileUrl
							, pf.file_nm 															PostFileNm
							`).
		Table(`(select * from post_file where cart_post_reg_id = ?) pf`, post.CartPostRegId).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where cart_post_reg_id = ? and post_st_cd = ?) cp
					on cp.cart_post_reg_id = pf.cart_post_reg_id`, post.CartPostRegId, bcnmafiacart.CartPosting).
		Joins(`inner join (select * from mmb_info) mmb_info
					on mmb_info.mmb_reg_id = cp.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Order(`pf.reg_seq`).
		Find(&postFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Scan(&postFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&postFiles)", postFiles)

	reply.PostFileList = postFiles

	if len(reply.PostFileList) < 1 || reply.PostFileList == nil {
		reply.PostFileList = make([]bmlmafiacart.PostFileForPostInfoInq, 0)
	}

	if strings.Compare(post.VotYn, bcnmafiacart.FlagY) == 0 {
		// 투표정보와 항목목록 조회
		err = db.Select(`post_vot.post_vot_no 						PostVotNo
						, post_vot.post_vot_reg_id 							PostVotRegId
						, post_vot.cart_post_reg_id 						CartPostRegId
						, post_vot.vot_title 								VotTitle
						, post_vot.vot_enddt 								VotEndDtm
						, post_vot.vot_typ_cd 								VotTypCd
						, post_vot.vot_st_cd 								VotStCd
						, post_vot_item.vot_item_no 						VotItemNo
						, post_vot_item.item_nm 							VotItemNm
						, post_vot_item.vot_cnt 							VotCnt
						, post_vot_item_file.file_logic_path 				VotImgUrl
						, if(mpv.post_vot_reg_id is not null, 'Y', 'N') 	VotCpltYn
						`).
			Table(`(select * from post_vot where cart_post_reg_id = ?) post_vot`, post.CartPostRegId).
			Joins(`inner join post_vot_item
					on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id`).
			Joins(`left join post_vot_item_file
					on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`).
			Joins(`left join (select distinct post_vot_reg_id from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ?) mpv
					on post_vot.post_vot_reg_id = mpv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId).
			Order(`post_vot.moddt desc, post_vot.regdt desc, post_vot_item.srt_seq asc, post_vot_item_file.reg_seq asc`).
			Scan(&votsNItems).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Scan(&votsNItems)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&votsNItems)", votsNItems)

		for i, v := range votsNItems {
			if i == 0 {
				reply.VotInfo.PostVotNo = v.PostVotNo
				reply.VotInfo.VotTitle = v.VotTitle
				reply.VotInfo.VotEndDtm = v.VotEndDtm
				reply.VotInfo.VotTypCd = v.VotTypCd
				reply.VotInfo.VotCpltYn = v.VotCpltYn
			}
			reply.VotList = append(reply.VotList, bmlmafiacart.VotItemForPostInfoInq{
				VotItemNo: v.VotItemNo,
				VotItemNm: v.VotItemNm,
				VotCnt:    v.VotCnt,
				VotImgUrl: v.VotImgUrl,
			})
			votPtcnPpleCnt = votPtcnPpleCnt + v.VotCnt
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)
		// 투표종료일시
		votEndDtm, err = time.Parse(time.RFC3339, reply.VotInfo.VotEndDtm)
		// 종료일시가 값이 없어도 오류
		if err != nil || len(reply.VotInfo.VotEndDtm) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> time.Parse(reply.VotInfo.VotEndDtm)", bcnmafiacommon.E001201145, bcnmafiacommon.E001201145Caus, bcnmafiacommon.E001201145Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 투표상태코드를 갱신 : 투표종료일이 지난 경우
		if srvrTime.After(votEndDtm) {
			// 투표상태코드가 종료가 아닌 경우 종료로 업데이트
			if strings.Compare(votsNItems[0].VotStCd, bcnmafiacart.VotEnded) != 0 {
				// 게시물투표 업데이트
				postVot.PostVotRegId = votsNItems[0].PostVotRegId
				postVot.CartPostRegId = votsNItems[0].CartPostRegId
				postVot.VotTitle = votsNItems[0].VotTitle
				postVot.VotTypCd = votsNItems[0].VotTypCd
				postVot.VotStCd = bcnmafiacart.VotEnded
				crdValid = db.Updates(&postVot)
				if err != nil {
					enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Updates(&postVot)", bcnmafiacommon.E001201146, bcnmafiacommon.E001201146Caus, bcnmafiacommon.E001201146Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}
				if crdValid.RowsAffected < 1 {
					enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Updates(&postVot)", bcnmafiacommon.E001201147, bcnmafiacommon.E001201147Caus, bcnmafiacommon.E001201147Msg, nil)
					return reply, false, enc.Code(), enc.Msg()
				}
			}
		}
	}

	if len(reply.VotList) < 1 || reply.VotList == nil {
		reply.VotList = make([]bmlmafiacart.VotItemForPostInfoInq, 0)
	}

	reply.VotPtcnPpleCnt = votPtcnPpleCnt //투표참여인원수

	// 공감목록 조회
	err = db.Select(`mmb_info.mmb_no 					SymptyMmbNo
						, mmb_prof_img.file_logic_path 		SymptyMmbProfNftCrdImgUrl
						, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
						`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, post.CartPostRegId). // 게시물등록아이디
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                		on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostSympaty])).
		Order(`mmb_post_sympty.regdt desc`).
		Scan(&symptyList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Scan(&symptyList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&symptyList)", symptyList)

	reply.SymptyList = symptyList

	if len(reply.SymptyList) < 1 || reply.SymptyList == nil {
		reply.SymptyList = make([]bmlmafiacart.SymptyForPostInfoInq, 0)
	}

	if post.ComentTotCnt > 0 {
		subQFrom = db.Select(`post_coment.coment_no      ComentNo
                     , post_coment.coment_reg_id
                     , post_coment.prts_coment_reg_id
                     , pc.coment_no               				UprComentNo
                     , mmb_info.mmb_no            				ComentMmbNo
                     , mmb_info.mmb_st_cd          				ComentMmbStCd
                     , mmb_info.nick              				ComentMmbNick
                     , post_coment.coment_lvl     				ComentLvl
                     , mmb_prof_img.file_logic_path 				ComentMmbProfNftCrdImgUrl
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
					 , post_coment.del_yn 		  				ComentDelYn
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
                     , post_coment.regdt          				Regdt
					 `).
			Model(&postComent).
			Joins(`left join post_coment pc
						on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
			Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 						on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ?) cart
						on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
			Joins(`inner join mmb_info
						on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
			Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         				on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                		on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
				string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent]))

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
			enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Scan(&comments)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&comments)", comments)
	}

	reply.ComentList = comments

	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForPostInfoInq, 0)
	}

	return reply, true, "", ""
}

// PostInfoInqV120 : CART-17-002	게시물  정보  조회
// @Summary :
// @Description :
func PostInfoInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostInfoInqReq) (bmlmafiacart.PostInfoInqReplyV120, bool, string, string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		reply bmlmafiacart.PostInfoInqReplyV120

		post           bmlmafiacart.PostInfoForPostInfoInqV120
		postFiles      []bmlmafiacart.PostFileForPostInfoInqV120
		sympties       []bmlmafiacart.SymptyForPostInfoInq
		coments        []bmlmafiacart.ComentForPostInfoInq
		postSscrpPlans []bmlmafiassc.PostSscrpPlanList4SscrpPostInfoInqReply
		votInfo        bmlmafiacart.VotInfoForPostInfoInq
		vots           []bmlmafiacart.VotItemForPostInfoInq

		req bmlmafiacart.PostInfoInqReq

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	utility.RecastStruct(pRequest, &req)

	post, postFiles, sympties, coments, postSscrpPlans, vots = PostInquiry(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, req, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
	encNew.Logging("InqPostInfo()", postFiles, sympties, coments, postSscrpPlans, vots)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	utility.RecastStruct(post, &reply)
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
		reply             bmlmafiacart.PostRegReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartPost          dbmlmafiacart.CartPost
		ntryCart          dbmlmafiacart.MmbNtryCartInfo

		tx               *gorm.DB
		crdValid         *gorm.DB
		srvrTime, kstNow time.Time

		err, txErr error
		enc        *utility.ErrNCode
		s3         *file.S3InfoForUpdateSingleDir

		pushMsgData      bmlmafiacommon.PushMsgAL00100002
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.VotYn = strings.ToUpper(pRequest.VotYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-17-003	게시물  등록  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 트랜잭션 시작
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
			return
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

	// 요청정보 검사
	if !(strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> pRequest.FileApndYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.FileApndYn : "+pRequest.FileApndYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	if !(strings.Compare(pRequest.VotYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.VotYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> pRequest.VotYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.VotYn : "+pRequest.VotYn))
		return reply, false, enc.Code(), enc.Msg()
	}

	//-- 게시물 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = &sql.NullString{}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Create(&cartPost)", cartPost)

	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&cartPost)", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&cartPost)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3 = file.NewS3InfoForUpdateSingleDir(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	//-- 첨부파일 여부에 따른 첨부파일 등록
	if strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 {

		var postFile dbmlmafiacart.PostFile
		for i, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			// 첨부파일구분코드 검사
			b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
			if !b {
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> v.PostApndFileDvCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
				return reply, false, enc.Code(), enc.Msg()
			}
			postFile.ApndFileDvCd = v.PostApndFileDvCd

			// upload file
			postFile.FileLogicPath, err = s3.S3Info.MoveObjectName(v.PostFileUrl, "", bcnmafiamem.FileUploadPostFile, cartPost.BltnNo)
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> os.Open", bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			// 게시물 첨부파일 등록
			crdValid = tx.Create(&postFile)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Create(&postFile)", postFile)
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postFile)", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postFile)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg, errors.New("게시물 등록시 첨부파일 등록 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		}
	}

	//-- 투표여부에 따른 투표정보 등록
	if strings.Compare(pRequest.VotYn, bcnmafiacart.FlagY) == 0 {
		// 투표정보 검사
		if len(pRequest.VotInfo.VotTitle) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표제목", err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(pRequest.VotList) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표항목", err)
			return reply, false, enc.Code(), enc.Msg()
		}

		var (
			endDt           time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)
		// 투표종료시간
		endDt, err = convVotDtToKST(pRequest.VotInfo.VotEnddt)
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Parse()", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		kstNow, err = utility.GetUTCNowToKSTNow()
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> utility.GetKSTNow()", bcnmafiacommon.E001201134, bcnmafiacommon.E001201134Caus, bcnmafiacommon.E001201134Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> endDt.String()", endDt.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> time.Now().String()", kstNow.String())
		// 투표종료시간이 현재시간보다 이후가 아닌 경우 오류
		if kstNow.After(endDt) {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> endDt.After(kstNow)", bcnmafiacommon.E001201133, bcnmafiacommon.E001201133Caus, bcnmafiacommon.E001201133Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 투표정보
		postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
		postVot.CartPostRegId = cartPost.CartPostRegId
		postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
		postVot.VotTitle = pRequest.VotInfo.VotTitle
		postVot.VotEnddt = endDt
		// 투표유형코드 검사
		b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)
		if !b {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> pRequest.VotInfo.VotTypCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
			return reply, false, enc.Code(), enc.Msg()
		}
		postVot.VotTypCd = pRequest.VotInfo.VotTypCd
		postVot.VotStCd = bcnmafiacart.VotInProgress
		postVot.Regdt = srvrTime
		postVot.Regr = pMmbInfo.MmbRegId
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Create(&postVot)", postVot)
		// 투표정보 등록
		crdValid = tx.Create(&postVot)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVot)", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVot)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg, errors.New("게시물 등록시 투표정보 등록 실패"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		//-- 투표항목
		for i, v := range pRequest.VotList {
			// 투표정보 검사
			switch {
			case len(v.VotItemNm) < 1:
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표항목명", err)
				return reply, false, enc.Code(), enc.Msg()
			}
			// 투표항목 정보
			postVotItem.InitPostVotItem()
			postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
			postVotItem.PostVotRegId = postVot.PostVotRegId
			postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
			postVotItem.ItemNm = v.VotItemNm
			postVotItem.SrtSeq = int64(i)
			postVotItem.Regdt = srvrTime
			// 투표항목 등록
			crdValid = tx.Create(&postVotItem)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Create(&postVotItem)", postVotItem)
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVotItem)", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVotItem)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg, errors.New("게시물 등록시 투표항목 등록 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil

			if len(v.VotImgUrl) > 0 {
				// 투표항목의 첨부파일
				postVotItemFile.InitPostVotItemFile()
				postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
				postVotItemFile.RegSeq = int64(i)
				postVotItemFile.FileNm = v.VotItemNm

				// upload file
				postVotItemFile.FileLogicPath, err = s3.S3Info.MoveObjectName(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, cartNBrdNEntyV110.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
				if err != nil {
					enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> s3.S3Info.MoveObjectName", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}

				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Create(&postVotItemFile)
				err = crdValid.Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Create(&postVotItemFile)", postVotItemFile)
					enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVotItemFile)", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}
				if crdValid.RowsAffected < 1 {
					enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Create(&postVotItemFile)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg, errors.New("게시물 등록시 투표항목의 첨부파일 등록 실패"))
					return reply, false, enc.Code(), enc.Msg()
				}
				crdValid = nil
			}
		}
	}

	var scoreInt int64 // 카르텔 점수
	scoreInt, enc = GetScorAndAddHistoryV110(tx, bcnmafiacart.PostRegScor, pMmbInfo, cartNBrdNEntyV110.CartRegId, srvrTime)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PostReg --> GetScorAndAddHistoryV110", enc.TxSucess(), enc.Name(), enc.Error())
		//return reply, false, enc.Code(), enc.Msg()
	}

	ntryCart.CartRegId = cartNBrdNEntyV110.CartRegId
	ntryCart.MmbRegId = cartNBrdNEntyV110.MmbRegId
	// 점수
	ntryCart.CartAcqsScor = cartNBrdNEntyV110.CartAcqsScor + scoreInt
	ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
	ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Updates(&ntryCart)", ntryCart)
	crdValid = tx.Updates(&ntryCart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Updates(&ntryCart)", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostReg --> Updates(&ntryCart)", bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg, errors.New("서버 오류 - 회원의 카르텔 방문에 따른 방문수 업데이트 실패"))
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> Scan(&pushIds)", bcnmafiacommon.E001300003, bcnmafiacommon.E001300003Msg)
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

	reply.BrdNo = cartNBrdNEntyV110.BrdNo
	reply.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
	reply.BltnNo = cartPost.BltnNo
	return reply, true, "", ""
}

// PostRegV120 : CART-17-003	게시물  등록  요청
// @Summary :
// @Description :
func PostRegV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostRegReq) (bmlmafiacart.PostRegReplyV110, bool, string, string) {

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

		s3 *file.S3InfoForUpdateSingleDir
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3 = file.NewS3InfoForUpdateSingleDir(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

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
			encNew.SetTag("Commit").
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

	utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostRegistration(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, s3, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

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

// PostChgV110 : CART-17-004	게시물  수정  요청
// @Summary :
// @Description :
func PostChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostChgReq) (bmlmafiacart.PostChgReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.PostChgReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartPost          dbmlmafiacart.CartPost
		postFile          dbmlmafiacart.PostFile
		postFiles         []dbmlmafiacart.PostFile

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr   error
		enc          *utility.ErrNCode
		isMovedFiles bool
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-17-004	게시물  수정  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	// 게시물 상태 : 게시중
	err = db.Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cart_post`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where chg = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Find(&cartPost).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Find(&cartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 자신의 글인지 확인
	if strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시물의 첨부파일 조회 - 첨부파일 동일 여부 확인 및 첨부파일 변경시 사용
	postFile.InitPostFile()
	postFile.CartPostRegId = cartPost.CartPostRegId
	crdValid = db.Find(&postFiles, &postFile)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Find(&postFile)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// upsert 전 이미 동일한 값으로 등록되어 있는지 확인. 값이 같을 경우 crdValid.RowsAffected = 0 으로 오류 발생하기 전에 체크
	if strings.Compare(cartPost.Ctt, pRequest.PostCtt) == 0 &&
		strings.Compare(cartPost.FileApndYn, pRequest.FileApndYn) == 0 &&
		cartPost.FileTotCnt == int64(len(pRequest.PostFileList)) {
		// 첨부파일 동일 여부 검사
		var sameCnt int
		// 요청의 첨부파일과 동일한 파일을 카운팅
		for _, v := range pRequest.PostFileList {
			for _, w := range postFiles {
				if strings.Compare(w.FileLogicPath, v.PostFileUrl) == 0 {
					sameCnt++
					break
				}
			}
		}
		// 게시물의 첨부파일 수와 동일하면 변경된 사항이 없으므로 오류
		if sameCnt == len(postFiles) {
			enc = enc.NewTxSuccess(pMmbInfo, "PostChg", bcnmafiacommon.E001201997, bcnmafiacommon.E001201997Caus, bcnmafiacommon.E001201997Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 트랜잭션 시작
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			if isMovedFiles {
				changePostFilesRollback(cartPost)
			}
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				if isMovedFiles {
					changePostFilesRollback(cartPost)
				}
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			if isMovedFiles {
				changePostFilesRollback(cartPost)
			}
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

	//-- 게시물 수정
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	//cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	//cartPost.Title = ""
	cartPost.Ctt = pRequest.PostCtt
	//cartPost.PostStCd = bcnmafiacart.CartPosting
	if !(strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> pRequest.FileApndYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.FileApndYn : "+pRequest.FileApndYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	cartPost.FileApndYn = pRequest.FileApndYn
	//cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	//cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 수단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> Updates(&cartPost)", cartPost)

	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Updates(&cartPost)", bcnmafiacommon.E001201084, bcnmafiacommon.E001201084Caus, bcnmafiacommon.E001201084Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Updates(&cartPost)", bcnmafiacommon.E001201085, bcnmafiacommon.E001201085Caus, bcnmafiacommon.E001201085Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	//-- 첨부파일 여부에 따른 첨부파일 등록
	enc = changePostFiles(tx, pMmbInfo, cartPost, postFiles, pRequest.FileApndYn, pRequest.PostFileList, &isMovedFiles)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// !! 게시물의 투표 등록, 수정, 삭제 불가함. 게시글 등록과 함께 투표가 시작되므로 본문내용만 변경 가능함.

	reply.BrdNo = cartNBrdNEntyV110.BrdNo
	reply.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
	reply.BltnNo = cartPost.BltnNo

	return reply, true, "", ""
}

// PostChgV120 : CART-17-004	게시물  수정  요청
// @Summary :
// @Description :
func PostChgV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostChgReqV120) (bmlmafiacart.PostChgReplyV110, bool, string, string) {
	var (
		reply bmlmafiacart.PostChgReplyV110

		cartPost dbmlmafiacart.CartPost

		commonReq   bmlmafiassc.PostEditReq
		commonReply bmlmafiassc.PostEditReply
		encNew      *utility.ErrNCode

		isMovedFiles bool

		err   error
		tx    *gorm.DB
		txErr error
		s3    *file.S3InfoForUpdateSingleDir
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3 = file.NewS3InfoForUpdateSingleDir(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			if isMovedFiles {
				changePostFilesRollback(cartPost)
			}
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				if isMovedFiles {
					changePostFilesRollback(cartPost)
				}
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			if isMovedFiles {
				changePostFilesRollback(cartPost)
			}
			encNew.SetTag("Commit").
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

	utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEdit(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, s3, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	cartPost = *commonReply.DbmlCartPost

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo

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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-17-006	게시물  이동  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyMvg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostMvg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 현재 게시물의 각종 등록아이디와 이동할 게시판등록아이디 가져오기
	err = db.Select(`cart_brd.cart_brd_reg_id 	CartRegId
						, cb.cart_brd_reg_id 			CartBrdRegId
						, cart_post.cart_post_reg_id 	CartPostRegId
						, cart_post.post_st_cd 			CartPostStCd
						, cb.cart_brd_reg_id 			MvgBrdRegId
						`).
		Table(`(select * from cart where cart_no = ?) cart`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, pRequest.BltnNo).
		Joins(`left join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_reg_id = cart.cart_reg_id`, pRequest.MvgBrdNo).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		// TODO : 게시물 이동에 대한 별도의 권한설정 UI가 없으므로 수정권한으로 판단하도록 함. 추후 이동권한을 별도로 설정하는 경우 변경해야 함. chg = ? --> PostMvg = ?
		Joins(`inner join (select * from cart_brd_auth_info where chg = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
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

	// 이동 대상 게시판이 한줄응원, 공지사항이면 안됨
	err = db.Select(`com_cd_info.com_cd_nm`).
		Table(`(select brd_typ_cd from cart_brd where brd_no = ?) cart_brd`, pRequest.BrdNo).
		Joins(`inner join (select * from com_cd_info where com_cd = ? or com_cd = ?) com_cd_info
					on com_cd_info.com_cd = cart_brd.brd_typ_cd`, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdTypeSingleLine).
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
	//post.CartBrdRegId = regIds.MvgBrdRegId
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

	err = tx.Select(`cart_brd.brd_no 	MvgBrdNo
						, cart_brd.brd_typ_cd 	MvgBrdTypCd
						, cart_post.bltn_no 	BltnNo
						`).
		Table(`(select * from cart_post where cart_post_reg_id = ?) cart_post`, regIds.CartPostRegId).
		Joins(`inner join cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`).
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) && strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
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
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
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
			Table(`(select * from cart_brd where brd_st_cd = ? and brd_no = ?) cart_brd`,
				bcnmafiacart.CartBrdUsing, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing). // 카르텔 번호
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mmb_ntry_cart_info
    				on mmb_ntry_cart_info.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
			Joins(`inner join (select * from mmb_info where mmb_reg_id = ?) mi
					on mi.mmb_reg_id = mmb_ntry_cart_info.mmb_reg_id`, pMmbInfo.MmbRegId).
			// 카르텔 회원의 그룹에 따른 게시판 권한
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mmb_ntry_cart_info.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mmb_ntry_cart_info.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			Joins(`inner join (select * from cart_brd_auth_info) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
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
			//Table(`(select * from cart_base_brd_auth_settp_info where brd_typ_cd = ? and cart_mmb_dv_cd = ?) cbbasi`,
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
			//return reply, false, enc.Code(), enc.Msg()
		}
	}

	return reply, true, "", ""
}

// BrdPostListInqV110 : CART-17-008 게시판 게시물 목록 조회
// @Summary :
// @Description :
func BrdPostListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdPostListInqReq) (bmlmafiacart.BrdPostListInqReplyV110, bool, string, string) {
	var (
		reply          bmlmafiacart.BrdPostListInqReplyV110
		cartNEntyV110  bmlmafiacart.CartNEntyV110
		postNFiles     []bmlmafiacart.PostNFileForBrdPostListInqV110
		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdPostListInq --> cartNEntyV110", cartNEntyV110)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cp.regdt desc")).
		Select(`c.cart_reg_id
				   , cb.cart_brd_reg_id
				   , cp.cart_post_reg_id
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
				   , cp.mmb_reg_id
				   , cp.coment_tot_cnt
				   , cp.file_apnd_yn
				   , cp.regdt
				   , cp.vot_yn
				   , cp.ctt
				   , mi.mmb_no
				   , mi.mmb_st_cd
				   , mi.nick
				   , nci.file_logic_path`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and brd_typ_cd != ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		subQ = subQ.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
						on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
						on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
						and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               PostRegId
					 , a.brd_no                                                                         BrdNo
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.bltn_no                                                                        BltnNo
					 , a.mmb_no                                                                         PostMmbNo
					 , a.mmb_st_cd                                                                      PostMmbStCd
					 , a.nick                                                                           PostMmbNick
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	BlkMmbYn
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), a.ctt, '')                        Ctt
					 , a.file_logic_path                                                                ProfNftCrdImgUrl
					 , mps.sympty_icon_cd                                                               SymptyIconCd
					 , mps_post.cnt                                                                     SymptyCnt
					 , a.coment_tot_cnt                                                                 ComentCnt
					 , a.file_apnd_yn                                                                   FileApndYn
					 , a.Regdt                                                                          Regdt
					 , a.vot_yn                                                                         VotYn
					 , if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))                  				MmbVotStCd
					 , if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))                         		MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)		VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm
					 , post_file.apnd_file_dv_cd                                                        ApndFileDvCd
					 , post_file.file_logic_path                                                        FileUrl
					 , count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) FileTotal
					 , row_number() over (partition by a.cart_post_reg_id order by a.regdt)             FileSeq
					`,
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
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
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
		    			on mmb_blk.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 첨부파일
		Joins(`left join post_file
					on post_file.cart_post_reg_id = a.cart_post_reg_id`).
		Order(`a.regdt desc, post_file.reg_seq asc`)

	err = crdValid.Scan(&postNFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdPostListInq --> Scan(&postList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdPostListInq --> Scan(&postNFiles)", postNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)

	for _, v := range postNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForBrdPostListInqV110{
				BrdNo:            v.BrdNo,
				BrdTypCd:         v.BrdTypCd,
				BltnNo:           v.BltnNo,
				PostMmbNo:        v.PostMmbNo,
				PostMmbStCd:      v.PostMmbStCd,
				PostMmbNick:      v.PostMmbNick,
				BlkMmbYn:         v.BlkMmbYn,
				Ctt:              v.Ctt,
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				SymptyIconCd:     v.SymptyIconCd,
				SymptyCnt:        v.SymptyCnt,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
				PostListVotInfo: bmlmafiacart.PostListVotInfo{
					VotYn:      v.VotYn,
					MmbVotStCd: v.MmbVotStCd,
					MmbVotStNm: v.MmbVotStNm,
					VotStCd:    v.VotStCd,
					VotStNm:    v.VotStNm,
				},
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}
		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForBrdPostListInq{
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
			reply.PostList[postNum].PostFileList = make([]bmlmafiacart.PostFileForBrdPostListInq, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForBrdPostListInqV110, 0)
	}

	return reply, true, "", ""
}

// BrdPostListInqV120 : CART-17-008 게시판 게시물 목록 조회
// @Summary :
// @Description :
func BrdPostListInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.BrdPostListInqReq) (bmlmafiacart.BrdPostListInqReplyV120, bool, string, string) {
	var (
		reply                  bmlmafiacart.BrdPostListInqReplyV120
		cartNEntyV110          bmlmafiacart.CartNEntyV110
		postNPlans             []bmlmafiacart.NtryMmbCartNrstPostV120
		postFiles              []bmlmafiacart.PostFileForPostInfoInqV120
		err                    error
		enc                    *utility.ErrNCode
		crdValid, subQ, sscrpQ *gorm.DB
		rlseYn                 = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr                 = bcnmafiacart.EscStr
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdPostListInq --> cartNEntyV110", cartNEntyV110)

	sscrpQ = db.Select(`sp.cart_reg_id
                         , psp.sscrp_plan_reg_id
                         , psp.cart_post_reg_id
                         , msp.mmb_reg_id
						, sp.sscrp_plan_no
						, sp.sscrp_plan_nm
						, sp.sscrp_plan_lvl
						, sp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join sscrp_plan sp
				on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
				on psp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id
			`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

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
						, cp.ctt
						, cp.file_apnd_yn
						, cp.sscrp_post_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and brd_typ_cd != ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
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
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
		    			on mmb_blk.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

	// 미가입 맴버이면 구독 확인 안함
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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
						, mmb_blk.blk_mmb_reg_id
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
						, if(a.sscrp_post_inq_yn = ?, ?, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), a.ctt, ''))                       Ctt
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
						, '' MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독 게시물 공개가 아니면
			bcnmafiacart.FlagN,
			// 미가입자는 조회불가능하므로 구독플랜가입멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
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
						, mmb_blk.blk_mmb_reg_id
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
						, if(a.sscrp_post_inq_yn = ?
								, if(if(a.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) != ?, ?, a.ctt)
								, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), a.ctt, '')
							)														                       Ctt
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
						, if(a.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독 게시물 공개가 아니면
			bcnmafiacart.FlagN,

			// --구독여부 확인
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// --구독여부 확인 끝

			// 구독 플랜가입이 아니면
			bcnmafiacart.FlagY,
			// 미가입자는 조회불가능하므로 구독플랜가입멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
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
	utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if IsSame(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			// TODO 향후 첨부파일 조회해서 블러처리 필요.
			if !IsSame(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) && len(v.Ctt) > 0 {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew, bmlmafiacart.PostInfoInqReq{
					MmbNo:  pRequest.MmbNo,
					CartNo: pRequest.CartNo,
					BrdNo:  v.BrdNo,
					BltnNo: v.BltnNo,
				}, v.CartPostRegId, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile])
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSame(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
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
// @Description :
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-17-006	게시물  이동  요청*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> cartNBrdNEntyV110", cartNBrdNEntyV110)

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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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
		Joins(`inner join (select * from mmb_info) mmb_info
					on mmb_info.mmb_reg_id = cp.mmb_reg_id`)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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
					   , mmb_info.mmb_no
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
					   , mmb_info.mmb_no
					   , cp.title
					   , cp.ctt
					   , cp.file_apnd_yn
					   , cp.coment_tot_cnt
					   , cp.regdt
					   , cp.vot_yn`)
	}
	subQ = subQ.Where(`cp.title like ? escape ? or cp.ctt like ? escape ? or mmb_info.nick like ? escape ?`,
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
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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

// CartNotiMttrInfoInqV110 : CART-19-002	공지사항  정보  조회
// @Summary :
// @Description :
func CartNotiMttrInfoInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrInfoInqReq) (bmlmafiacart.CartNotiMttrInfoInqReplyV110, bool, string, string) {
	var (
		reply            bmlmafiacart.CartNotiMttrInfoInqReplyV110
		cartNEntyV110    bmlmafiacart.CartNEntyV110
		noticemttr       bmlmafiacart.NoticemttrsInfoForCartNotiMttrInfoInqV110
		votsNItems       []bmlmafiacart.VotNItemForCartNotiMttrInfoInq
		symptyList       []bmlmafiacart.SymptyForCartNotiMttrInfoInq
		comments         []bmlmafiacart.ComentForCartNotiMttrInfoInq
		noticemttrsFiles []bmlmafiacart.PostFileForCartNotiMttrInfoInq

		cardBrd    dbmlmafiacart.CartBrd
		postFile   dbmlmafiacart.PostFile
		postComent dbmlmafiacart.PostComent
		postVot    dbmlmafiacart.PostVot

		err            error
		enc            *utility.ErrNCode
		votPtcnPpleCnt int64 = 0

		srvrTime, votEndDtm time.Time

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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> cartNEntyV110", cartNEntyV110)

	// 게시물이 조회되지 않은 경우 게시판 공개여부 확인 확인
	cardBrd.CartRegId = cartNEntyV110.CartRegId
	cardBrd.BrdNo = pRequest.BrdNo
	crdValid = db.Find(&cardBrd, &cardBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) && strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Compare(cardBrd.RlseYn, bcnmafiacart.FlagN)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> cardBrd", cardBrd)

	// 게시판 종류 확인
	if strings.Compare(cardBrd.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Compare()", bcnmafiacommon.E001201113, bcnmafiacommon.E001201113Caus, bcnmafiacommon.E001201113Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = db.
		Select(`cart_post.cart_post_reg_id 		CartPostRegId
								, cart_post.post_st_cd 			CartPostStCd
								, cart_brd.brd_no 				BrdNo
								, cart_brd.brd_typ_cd 			BrdTypCd
								, cart_brd.brd_st_cd 			BrdStCd
								, cart_post.bltn_no 			BltnNo
								, cart_post.title 				PostTitle
								, cart_post.ctt 				PostCtt
								, mmb_info.mmb_no 				PostMmbNo
								, mmb_prof_img.file_logic_path 	PostMmbProfNftCrdImgUrl
								, mmb_info.nick 				PostMmbNick
								, cart_post.regdt				PostRegdt
								, cart_post.file_apnd_yn 		FileApndYn
								, if(cart_post.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))								MmbVotStCd
								, if(cart_post.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))								MmbVotStNm
								, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, pv.vot_st_cd)				VotStCd
								, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, ccivsc.com_cd_nm)			VotStNm
								, cart_post.file_tot_cnt 		FileTotCnt
								, cart_post.coment_tot_cnt 		ComentTotCnt
								, cart_post.coment_wrtg_yn 		ComentWrtgYn
								`,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.VotEnded, bcnmafiacart.VotEndedNm,
		).
		// 게시물 상태 : 게시중
		Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_brd.brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = cart_post.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = cart.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		Joins(`left join mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Joins(`left join post_vot
					on post_vot.cart_post_reg_id = cart_post.cart_post_reg_id`)
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}
	err = crdValid.Find(&noticemttr).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Find(&noticemttr)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Find(&noticemttr)", noticemttr)

	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, noticemttr.CartPostRegId, noticemttr.CartPostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(noticemttr.CartPostRegId) < 1 {
		return reply, true, "", ""
	}

	reply.BrdNo = noticemttr.BrdNo                                     //게시판번호
	reply.BrdTypCd = noticemttr.BrdTypCd                               //게시판유형코드
	reply.BltnNo = noticemttr.BltnNo                                   //게시번호
	reply.PostTitle = noticemttr.PostTitle                             //게시물제목
	reply.PostCtt = noticemttr.PostCtt                                 //게시물내용
	reply.PostMmbNo = noticemttr.PostMmbNo                             //게시물회원번호
	reply.PostMmbProfNftCrdImgUrl = noticemttr.PostMmbProfNftCrdImgUrl //게시물회원프로필NFT카드이미지URL
	reply.PostMmbNick = noticemttr.PostMmbNick                         //게시물회원닉네임
	reply.PostRegdt = noticemttr.PostRegdt                             //게시물등록일
	reply.FileApndYn = noticemttr.FileApndYn                           //파일첨부여부
	reply.PostListVotInfo = bmlmafiacart.PostListVotInfo{
		VotYn:      noticemttr.VotYn,      //투표여부
		MmbVotStCd: noticemttr.MmbVotStCd, // 회원투표상태코드
		MmbVotStNm: noticemttr.MmbVotStNm, // 회원투표상태명
		VotStCd:    noticemttr.VotStCd,    // 투표상태코드
		VotStNm:    noticemttr.VotStNm,    // 투표상태명
	}
	reply.FileTotCnt = noticemttr.FileTotCnt     //파일총수
	reply.ComentTotCnt = noticemttr.ComentTotCnt //댓글총수
	reply.ComentWrtgYn = noticemttr.ComentWrtgYn //댓글작성여부

	// 게시물 첨부파일목록
	postFile.CartPostRegId = noticemttr.CartPostRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Scan(&noticemttrsFiles)", postFile)
	err = db.Select(`post_file.apnd_file_dv_cd PostApndFileDvCd, post_file.file_logic_path PostFileUrl, post_file.file_nm PostFileNm`).
		Model(&postFile).Order(`post_file.reg_seq`).Scan(&noticemttrsFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&noticemttrsFiles)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Scan(&noticemttrsFiles)", noticemttrsFiles)

	reply.PostFileList = noticemttrsFiles
	if len(reply.PostFileList) < 1 || reply.PostFileList == nil {
		reply.PostFileList = make([]bmlmafiacart.PostFileForCartNotiMttrInfoInq, 0)
	}

	if strings.Compare(noticemttr.VotYn, bcnmafiacart.FlagY) == 0 {
		// 투표정보와 항목목록 가조회
		err = db.Select(`post_vot.post_vot_no 							PostVotNo
						, post_vot.post_vot_reg_id 							PostVotRegId
						, post_vot.cart_post_reg_id 						CartPostRegId
						, post_vot.vot_title 								VotTitle
						, post_vot.vot_enddt 								VotEndDtm
						, post_vot.vot_typ_cd 								VotTypCd
						, post_vot.vot_st_cd 								VotStCd
						, post_vot_item.vot_item_no 						VotItemNo
						, post_vot_item.item_nm 							VotItemNm
						, post_vot_item.vot_cnt 							VotCnt
						, post_vot_item_file.file_logic_path 				VotImgUrl
						, if(mpv.post_vot_reg_id is not null, 'Y', 'N')		VotCpltYn
						`).
			Table(`(select * from post_vot where cart_post_reg_id = ?) post_vot`, noticemttr.CartPostRegId).
			Joins(`inner join post_vot_item
					on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id`).
			Joins(`left join post_vot_item_file
					on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`).
			Joins(`left join (select distinct post_vot_reg_id from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ?) mpv
					on post_vot.post_vot_reg_id = mpv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId).
			Scan(&votsNItems).Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&votsNItems)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Scan(&votsNItems)", votsNItems)

		for i, v := range votsNItems {
			if i == 0 {
				reply.VotInfo.PostVotNo = v.PostVotNo
				reply.VotInfo.VotTitle = v.VotTitle
				reply.VotInfo.VotEndDtm = v.VotEndDtm
				reply.VotInfo.VotTypCd = v.VotTypCd
				reply.VotInfo.VotCpltYn = v.VotCpltYn
			}
			reply.VotList = append(reply.VotList, bmlmafiacart.VotForCartNotiMttrInfoInq{
				VotItemNo: v.VotItemNo,
				VotItemNm: v.VotItemNm,
				VotCnt:    v.VotCnt,
				VotImgUrl: v.VotImgUrl,
			})
			votPtcnPpleCnt = votPtcnPpleCnt + v.VotCnt
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)
		// 투표종료일시
		votEndDtm, err = time.Parse(time.RFC3339, reply.VotInfo.VotEndDtm)
		// 종료일시가 값이 없어도 오류
		if err != nil || len(reply.VotInfo.VotEndDtm) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> time.Parse(reply.VotInfo.VotEndDtm)", bcnmafiacommon.E001201145, bcnmafiacommon.E001201145Caus, bcnmafiacommon.E001201145Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 투표상태코드를 갱신 : 투표종료일이 지난 경우
		if srvrTime.After(votEndDtm) {
			// 투표상태코드가 종료가 아닌 경우 종료로 업데이트
			if strings.Compare(votsNItems[0].VotStCd, bcnmafiacart.VotEnded) != 0 {
				// 게시물투표 업데이트
				postVot.PostVotRegId = votsNItems[0].PostVotRegId
				postVot.CartPostRegId = votsNItems[0].CartPostRegId
				postVot.VotTitle = votsNItems[0].VotTitle
				postVot.VotTypCd = votsNItems[0].VotTypCd
				postVot.VotStCd = bcnmafiacart.VotEnded
				crdValid = db.Updates(&postVot)
				if err != nil {
					enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Updates(&postVot)", bcnmafiacommon.E001201146, bcnmafiacommon.E001201146Caus, bcnmafiacommon.E001201146Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}
				if crdValid.RowsAffected < 1 {
					enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Updates(&postVot)", bcnmafiacommon.E001201147, bcnmafiacommon.E001201147Caus, bcnmafiacommon.E001201147Msg, nil)
					return reply, false, enc.Code(), enc.Msg()
				}
			}
		}
	}

	if len(reply.VotList) < 1 || reply.VotList == nil {
		reply.VotList = make([]bmlmafiacart.VotForCartNotiMttrInfoInq, 0)
	}

	reply.VotPtcnPpleCnt = votPtcnPpleCnt //투표참여인원수

	// 공감목록 조회
	err = db.Select(`mmb_info.mmb_no 					SymptyMmbNo
						, mmb_prof_img.file_logic_path 		SymptyMmbProfNftCrdImgUrl
						, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
						`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, noticemttr.CartPostRegId).
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostSympaty])).
		Scan(&symptyList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&symptyList)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Scan(&symptyList)", symptyList)

	reply.SymptyList = symptyList

	if len(reply.SymptyList) < 1 || reply.SymptyList == nil {
		reply.SymptyList = make([]bmlmafiacart.SymptyForCartNotiMttrInfoInq, 0)
	}

	if noticemttr.ComentTotCnt > 0 {
		// 댓글목록 조회
		subQFrom = db.Select(`post_coment.coment_no      ComentNo
                     , post_coment.coment_reg_id
                     , post_coment.prts_coment_reg_id
                     , pc.coment_no               				UprComentNo
                     , mmb_info.mmb_no            				ComentMmbNo
                     , mmb_info.mmb_st_cd           			ComentMmbStCd
                     , mmb_info.nick              				ComentMmbNick
                     , post_coment.coment_lvl     				ComentLvl
                     , mmb_prof_img.file_logic_path ComentMmbProfNftCrdImgUrl
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
					 , post_coment.del_yn 		  				ComentDelYn
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
                     , post_coment.regdt          				Regdt`).
			Model(&postComent).
			Joins(`left join post_coment pc
						on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
			Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 						on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ?) cart
						on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
			Joins(`inner join mmb_info on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
			Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         				on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
				string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent]))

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
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&comments)", bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrInfoInq --> Scan(&comments)", comments)
	}

	reply.ComentList = comments

	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForCartNotiMttrInfoInq, 0)
	}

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

		post           bmlmafiacart.PostInfoForPostInfoInqV120
		postFiles      []bmlmafiacart.PostFileForPostInfoInqV120
		sympties       []bmlmafiacart.SymptyForPostInfoInq
		coments        []bmlmafiacart.ComentForPostInfoInq
		postSscrpPlans []bmlmafiassc.PostSscrpPlanList4SscrpPostInfoInqReply
		votInfo        bmlmafiacart.VotInfoForPostInfoInq
		vots           []bmlmafiacart.VotItemForPostInfoInq

		req bmlmafiacart.PostInfoInqReq

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	utility.RecastStruct(pRequest, &req)

	post, postFiles, sympties, coments, postSscrpPlans, vots = PostInquiry(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNoticemttrs, req, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
	encNew.Logging("InqPostInfo()", postFiles, sympties, coments, postSscrpPlans, vots)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	utility.RecastStruct(post, &reply)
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
		reply             bmlmafiacart.CartNotiMttrRegReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartPost          dbmlmafiacart.CartPost
		ntryCart          dbmlmafiacart.MmbNtryCartInfo

		tx               *gorm.DB
		crdValid         *gorm.DB
		srvrTime, kstNow time.Time

		err, txErr error
		enc        *utility.ErrNCode
		s3         *file.S3InfoForUpdateSingleDir

		pushMsgData      bmlmafiacommon.PushMsgAL00100006
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.VotYn = strings.ToUpper(pRequest.VotYn)
	pRequest.ComentWrtgYn = strings.ToUpper(pRequest.ComentWrtgYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-19-003	공지사항  등록  요청*/ getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyNotiMttr)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시판 종류 확인
	if strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Compare()", bcnmafiacommon.E001201113, bcnmafiacommon.E001201113Caus, bcnmafiacommon.E001201113Msg, nil)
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

	// 요청정보 검사
	if !(strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> pRequest.FileApndYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.FileApndYn : "+pRequest.FileApndYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	if !(strings.Compare(pRequest.VotYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.VotYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> pRequest.VotYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.VotYn : "+pRequest.VotYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	if !(strings.Compare(pRequest.ComentWrtgYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.ComentWrtgYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> pRequest.ComentWrtgYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.VotYn : "+pRequest.ComentWrtgYn))
		return reply, false, enc.Code(), enc.Msg()
	}

	//-- 공지사항 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdNoticemttrs, bcnmafiacart.SuffixRegIdNoticemttrs)
	cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = &sql.NullString{String: pRequest.PostTitle, Valid: true}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = pRequest.ComentWrtgYn
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&cartPost)", cartPost)

	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg", bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg, errors.New("공지사항 등록 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	s3 = file.NewS3InfoForUpdateSingleDir(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	//-- 첨부파일 여부에 따른 첨부파일 등록
	if strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 {

		var postFile dbmlmafiacart.PostFile
		for i, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			// 첨부파일구분코드 검사
			b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
			if !b {
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> v.PostApndFileDvCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
				return reply, false, enc.Code(), enc.Msg()
			}
			postFile.ApndFileDvCd = v.PostApndFileDvCd

			// upload file
			postFile.FileLogicPath, err = s3.S3Info.MoveObjectName(v.PostFileUrl, "", bcnmafiamem.FileUploadPostFile, cartPost.BltnNo)
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> os.Open", bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			// 게시물 첨부파일 등록
			crdValid = tx.Create(&postFile)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postFile)", postFile)
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postFile)", postFile)
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg", bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg, errors.New("공지사항 등록시 첨부파일 등록 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		}
	}

	//-- 투표여부에 따른 투표정보 등록
	if strings.Compare(pRequest.VotYn, bcnmafiacart.FlagY) == 0 {
		// 투표정보 검사
		if len(pRequest.VotInfo.VotTitle) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표제목", err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(pRequest.VotList) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표항목", err)
			return reply, false, enc.Code(), enc.Msg()
		}

		var (
			endDt           time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)

		// 투표종료시간
		endDt, err = convVotDtToKST(pRequest.VotInfo.VotEnddt)
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Parse()", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		kstNow, err = utility.GetUTCNowToKSTNow()
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> utility.GetKSTNow()", bcnmafiacommon.E001201134, bcnmafiacommon.E001201134Caus, bcnmafiacommon.E001201134Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> endDt.String()", endDt.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> time.Now().String()", kstNow.String())
		// 투표종료시간이 현재시간보다 이후가 아닌 경우 오류
		if kstNow.After(endDt) {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> endDt.After(kstNow)", bcnmafiacommon.E001201133, bcnmafiacommon.E001201133Caus, bcnmafiacommon.E001201133Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 투표정보
		postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
		postVot.CartPostRegId = cartPost.CartPostRegId
		postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
		postVot.VotTitle = pRequest.VotInfo.VotTitle
		postVot.VotEnddt = endDt
		// 투표유형코드 검사
		b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)
		if !b {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> pRequest.VotInfo.VotTypCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
			return reply, false, enc.Code(), enc.Msg()
		}
		postVot.VotTypCd = pRequest.VotInfo.VotTypCd
		postVot.VotStCd = bcnmafiacart.VotInProgress
		postVot.Regdt = srvrTime
		postVot.Regr = pMmbInfo.MmbRegId
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVot)", postVot)
		// 투표정보 등록
		crdValid = tx.Create(&postVot)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVot)", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVot)", bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg, errors.New("공지사항 등록시 투표정보 등록 실패"))
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		//-- 투표항목
		for i, v := range pRequest.VotList {
			// 투표정보 검사
			switch {
			case len(v.VotItemNm) < 1:
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> check vot params", bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg+"투표항목명", err)
				return reply, false, enc.Code(), enc.Msg()
			}
			// 투표항목 정보
			postVotItem.InitPostVotItem()
			postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
			postVotItem.PostVotRegId = postVot.PostVotRegId
			postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
			postVotItem.ItemNm = v.VotItemNm
			postVotItem.SrtSeq = int64(i)
			postVotItem.Regdt = srvrTime
			// 투표항목 등록
			crdValid = tx.Create(&postVotItem)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVotItem)", postVotItem)
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVotItem)", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVotItem)", postVotItem)
				enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVotItem)", bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg, errors.New("공지사항 등록시 투표항목 등록 실패"))
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil

			if len(v.VotImgUrl) > 0 {
				// 투표항목의 첨부파일
				postVotItemFile.InitPostVotItemFile()
				postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
				postVotItemFile.RegSeq = int64(i)
				postVotItemFile.FileNm = v.VotItemNm

				// upload file
				postVotItemFile.FileLogicPath, err = s3.S3Info.MoveObjectName(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, cartNBrdNEntyV110.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
				if err != nil {
					enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> s3.S3Info.MoveObjectName", bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}

				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Create(&postVotItemFile)
				err = crdValid.Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVotItemFile)", postVotItemFile)
					enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVotItemFile)", bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}
				if crdValid.RowsAffected < 1 {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVotItemFile)", postVotItemFile)
					enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Create(&postVotItemFile)", bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg, errors.New("공지사항 등록시시 투표항목의 첨부파일 등록 실패"))
					return reply, false, enc.Code(), enc.Msg()
				}
				crdValid = nil
			}
		}
	}

	var scoreInt int64 // 카르텔 점수
	scoreInt, enc = GetScorAndAddHistoryV110(tx, bcnmafiacart.PostRegScor, pMmbInfo, cartNBrdNEntyV110.CartRegId, srvrTime)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNotiMttrReg --> GetScorAndAddHistoryV110", enc.TxSucess(), enc.Name(), enc.Error())
		//return reply, false, enc.Code(), enc.Msg()
	}

	ntryCart.CartRegId = cartNBrdNEntyV110.CartRegId
	ntryCart.MmbRegId = cartNBrdNEntyV110.MmbRegId
	// 점수
	ntryCart.CartAcqsScor = cartNBrdNEntyV110.CartAcqsScor + scoreInt
	ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
	ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Updates(&ntryCart)", ntryCart)
	crdValid = tx.Updates(&ntryCart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Updates(&ntryCart)", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg --> Updates(&ntryCart)", bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg, errors.New("서버 오류 - 회원의 카르텔 방문에 따른 방문수 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	pushMsgData.CartNm = cartNBrdNEntyV110.CartNm
	pushMsgData.NotiTitle = cartPost.Title.String
	pushMsgData.Regdt = cartPost.Regdt.Format(bcncommon.TimeFormatDay)
	pushMsgData.CartNo = cartNBrdNEntyV110.CartNo
	pushMsgData.BrdNo = cartNBrdNEntyV110.BrdNo
	pushMsgData.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
	pushMsgData.BltnNo = cartPost.BltnNo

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
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrReg -> Scan(&pushMsgTrmsInfos)", bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg, err)
		enc = enc.SetTxCommitYn(true)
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

	reply.BltnNo = cartPost.BltnNo

	return reply, true, "", ""
}

// CartNotiMttrRegV120 : CART-19-003	공지사항  등록  요청
// @Summary :
// @Description :
func CartNotiMttrRegV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrRegReq) (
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

		s3 *file.S3InfoForUpdateSingleDir
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3 = file.NewS3InfoForUpdateSingleDir(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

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
			encNew.SetTag("Commit").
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

	utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostRegistration(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNoticemttrs, s3, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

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

// CartNotiMttrChgV110 : CART-19-004	공지사항  수정  요청
// @Summary :
// @Description :
func CartNotiMttrChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartNotiMttrChgReq) (bmlmafiacart.CartNotiMttrChgReplyV110, bool, string, string) {
	var (
		reply             bmlmafiacart.CartNotiMttrChgReplyV110
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartPost          dbmlmafiacart.CartPost
		postFile          dbmlmafiacart.PostFile
		postFiles         []dbmlmafiacart.PostFile

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr   error
		enc          *utility.ErrNCode
		isMovedFiles bool
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.ComentWrtgYn = strings.ToUpper(pRequest.ComentWrtgYn)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-19-004	공지사항  수정  요청*/ getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyNotiMttr)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시판 종류 확인
	if strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Compare()", bcnmafiacommon.E001201113, bcnmafiacommon.E001201113Caus, bcnmafiacommon.E001201113Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	crdValid = db.Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cart_post`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ?) cb
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id`, cartNBrdNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where chg = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Find(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Find(&cartPost)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> Find(&cartPost)", cartPost)

	if len(cartPost.CartPostRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Find(&cartPost)", bcnmafiacommon.E001201066, bcnmafiacommon.E001201066Caus, bcnmafiacommon.E001201066Msg, errors.New("게시판에 권한이 없거나, 해당 게시물이 존재하지 않습니다."))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 자신의 글인지 확인
	if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시물의 첨부파일 조회 - 첨부파일 동일 여부 확인 및 첨부파일 변경시 사용
	postFile.InitPostFile()
	postFile.CartPostRegId = cartPost.CartPostRegId
	crdValid = db.Find(&postFiles, &postFile)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostChg --> Find(&postFile)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// upsert 전 이미 동일한 값으로 등록되어 있는지 확인. 값이 같을 경우 crdValid.RowsAffected = 0 으로 오류 발생하기 전에 체크
	if strings.Compare(cartPost.Ctt, pRequest.PostCtt) == 0 &&
		strings.Compare(cartPost.FileApndYn, pRequest.FileApndYn) == 0 &&
		cartPost.FileTotCnt == int64(len(pRequest.PostFileList)) {
		// 첨부파일 동일 여부 검사
		var sameCnt int
		// 요청의 첨부파일과 동일한 파일을 카운팅
		for _, v := range pRequest.PostFileList {
			for _, w := range postFiles {
				if strings.Compare(w.FileLogicPath, v.PostFileUrl) == 0 {
					sameCnt++
					break
				}
			}
		}
		// 게시물의 첨부파일 수와 동일하면 변경된 사항이 없으므로 오류
		if sameCnt == len(postFiles) {
			enc = enc.NewTxSuccess(pMmbInfo, "PostChg", bcnmafiacommon.E001201997, bcnmafiacommon.E001201997Caus, bcnmafiacommon.E001201997Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 트랜잭션 시작
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			if isMovedFiles {
				changePostFilesRollback(cartPost)
			}
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				if isMovedFiles {
					changePostFilesRollback(cartPost)
				}
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			if isMovedFiles {
				changePostFilesRollback(cartPost)
			}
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

	//-- 공지사항 등록
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdNoticemttrs, bcnmafiacart.SuffixRegIdNoticemttrs)
	//cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = &sql.NullString{String: pRequest.PostTitle, Valid: true}
	cartPost.Ctt = pRequest.PostCtt
	//cartPost.PostStCd = bcnmafiacart.CartPosting
	if !(strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagY) == 0 || strings.Compare(pRequest.FileApndYn, bcnmafiacart.FlagN) == 0) {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> pRequest.FileApndYn", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, errors.New("pRequest.FileApndYn : "+pRequest.FileApndYn))
		return reply, false, enc.Code(), enc.Msg()
	}
	cartPost.FileApndYn = pRequest.FileApndYn
	//cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	cartPost.ComentWrtgYn = pRequest.ComentWrtgYn
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrChg --> Updates(&cartPost)", cartPost)

	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Updates(&cartPost)", bcnmafiacommon.E001201098, bcnmafiacommon.E001201098Caus, bcnmafiacommon.E001201098Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrChg --> Updates(&cartPost)", bcnmafiacommon.E001201099, bcnmafiacommon.E001201099Caus, bcnmafiacommon.E001201099Msg, errors.New("공지사항 업데이트 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	//-- 첨부파일 여부에 따른 첨부파일 등록
	enc = changePostFiles(tx, pMmbInfo, cartPost, postFiles, pRequest.FileApndYn, pRequest.PostFileList, &isMovedFiles)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// !! 게시물의 투표 등록, 수정, 삭제 불가함. 게시글 등록과 함께 투표가 시작되므로 본문내용만 변경 가능함.

	reply.BrdNo = cartNBrdNEntyV110.BrdNo
	reply.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
	reply.BltnNo = cartPost.BltnNo
	if err != nil {
		return reply, true, "", err.Error()
	} else {
		return reply, true, "", ""
	}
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

		cartPost dbmlmafiacart.CartPost

		isMovedFiles bool

		err   error
		tx    *gorm.DB
		txErr error
		s3    *file.S3InfoForUpdateSingleDir
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3 = file.NewS3InfoForUpdateSingleDir(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			if isMovedFiles {
				changePostFilesRollback(cartPost)
			}
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				if isMovedFiles {
					changePostFilesRollback(cartPost)
				}
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			if isMovedFiles {
				changePostFilesRollback(cartPost)
			}
			encNew.SetTag("Commit").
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

	utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEdit(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNoticemttrs, s3, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	cartPost = *commonReply.DbmlCartPost

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo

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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherListInq --> cartNEntyV110", cartNEntyV110)

	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `Regdt desc`)).
		Select(`cart_brd.brd_no 													BrdNo
					, cart_brd.brd_typ_cd 												BrdTypCd
					, cart_post.bltn_no 												BltnNo
					, mmb_info.mmb_no 													PostMmbNo
					, mmb_info.mmb_st_cd 												PostMmbStCd
					, mmb_info.nick 													PostMmbNick
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 			BlkMmbYn
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, '')	PostCtt
					, cart_post.coment_tot_cnt 											ComentCnt
					, nci.file_logic_path 												PostMmbProfNftCrdImgUrl
					, mps.sympty_icon_cd 												SymptyIconCd
					, mps_post.cnt														SymptyCnt
					, cart_post.regdt													Regdt
					`).
		// 게시물 상태 : 게시중
		Table(`(select * from cart_post where post_st_cd = ?) cart_post`, bcnmafiacart.CartPosting).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cart_post.cart_post_reg_id`).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_brd.brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cart_brd
              		on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`,
			bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
              		on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cart_post.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자
		Joins(`inner join (select * from mmb_info) mmb_info 
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
					on nci.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}
	crdValid = crdValid.Where(`cart_post.ctt like ? escape ? or mmb_info.nick like ? escape ?`,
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) && strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Compare(cardBrd.RlseYn, bcnmafiacart.FlagN)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 게시판 종류 확인
	if strings.Compare(cardBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSingleLine) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Compare()", bcnmafiacommon.E001201109, bcnmafiacommon.E001201109Caus, bcnmafiacommon.E001201109Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = db.Select(`cart_post.cart_post_reg_id 										CartPostRegId
								, cart_post.post_st_cd 												CartPostStCd
								, cart_brd.brd_no 													BrdNo
								, cart_brd.brd_typ_cd 												BrdTypCd
								, cart_post.bltn_no 												BltnNo
								, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, '')	PostCtt
								, mmb_info.mmb_no 													PostMmbNo
								, mmb_info.mmb_st_cd 												PostMmbStCd
								, mmb_prof_img.file_logic_path 										PostMmbProfNftCrdImgUrl
								, mmb_info.nick 													PostMmbNick
								, cart_post.regdt													PostRegdt
								, cart_post.coment_tot_cnt 											ComentTotCnt
								, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 			BlkMmbYn
								`).
		// 게시물 상태 : 게시중
		Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cart_post`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_brd.brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))
	// 가입회원이면 권한 확인 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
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
	err = db.Select(`mmb_info.mmb_no 					SymptyMmbNo
						, mmb_prof_img.file_logic_path 		SymptyMmbProfNftCrdImgUrl
						, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
						`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, onlneCherInfo.CartPostRegId). // 게시물등록아이디
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostSympaty])).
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
                     , mmb_info.mmb_no            				ComentMmbNo
                     , mmb_info.mmb_st_cd            			ComentMmbStCd
                     , mmb_info.nick              				ComentMmbNick
                     , post_coment.coment_lvl     				ComentLvl
                     , mmb_prof_img.file_logic_path 				ComentMmbProfNftCrdImgUrl
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
					 , post_coment.del_yn 		  				ComentDelYn
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
                     , post_coment.regdt          				Regdt`).
			Model(&postComent).
			Joins(`left join post_coment pc
						on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
			Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 						on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ?) cart
						on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
			Joins(`inner join mmb_info
						on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
			Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         				on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
				string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent]))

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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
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

	//-- 한줄응원 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = &sql.NullString{}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = bcnmafiacart.FlagN
	cartPost.VotYn = bcnmafiacart.FlagN
	cartPost.FileTotCnt = 0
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "OnlneCherReg --> GetScorAndAddHistoryV110", enc.TxSucess(), enc.Name(), enc.Error())
		//return reply, false, enc.Code(), enc.Msg()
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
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

	//-- 한줄응원 등록
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	//cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	//cartPost.Title = ""
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	// 한줄응원에는 다음 주석들의 내용이 포함되지 않음
	//cartPost.FileApndYn = pRequest.FileApndYn
	//cartPost.VotYn = pRequest.VotYn
	//cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	//cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 수단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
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
