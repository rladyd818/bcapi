package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/utility"
	"database/sql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
	"time"
)

func init() {
}

// getCartNEntryNAdmnInfoNGrd 회원가입상태 확인 후 각종 정보 조회. 이 때 각 상태에 따른 오류 반환
// @Description : 각 테이블들의 생성자/생성일 및 수정자/수정일 정보는 조회하지 않았음에 유의
func getCartNEntryNAdmnInfoNGrd(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pCartNo string,
	pCart *dbmlmafiacart.Cart, pMmbNtryCartInfo *dbmlmafiacart.MmbNtryCartInfo,
	pMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo, pCartMmbGrd *dbmlmafiacart.CartMmbGrd,
	pSscrpPlan *dbmlmafiassc.SscrpPlan, pSscrpPmtInfo *dbmlmafiassc.SscrpPmtInfo) (encNew *utility.ErrNCode) {

	var cartNEntryV110 bmlmafiacart.CartNEntyV110

	cartNEntryV110, encNew = getCartNEntryV110(db, pMmbInfo, pCartNo)
	if encNew != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryNAdmnInfoNGrd --> getCartNBrdNEntryV110()", encNew.Error())
		return
	}

	utility.RecastStruct(cartNEntryV110, &pCart)
	utility.RecastStruct(cartNEntryV110, &pMmbNtryCartInfo)
	utility.RecastStruct(cartNEntryV110, &pMmbNtryCartAdminInfo)
	utility.RecastStruct(cartNEntryV110, &pCartMmbGrd)
	utility.RecastStruct(cartNEntryV110, &pSscrpPlan)
	utility.RecastStruct(cartNEntryV110, &pSscrpPmtInfo)

	// 이전 코드여서 getCartNEntryV110() 에서 nil 이므로 새로 생성하여 전달
	return utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
}

// getCartNBrdNBrdAuthNEntryNAdmnInfoNGrd 회원가입상태 확인 후 각종 정보 조회. 이 때 각 상태에 따른 오류 반환
// @Description : 각 테이블들의 생성자/생성일 및 수정자/수정일 정보는 조회하지 않았음에 유의
func getCartNBrdNBrdAuthNEntryNAdmnInfoNGrd(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pCartNo string, pCartBrdNo string,
	pCart *dbmlmafiacart.Cart, pMmbNtryCartInfo *dbmlmafiacart.MmbNtryCartInfo, pCartBrd *dbmlmafiacart.CartBrd,
	pMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo, pCartMmbGrd *dbmlmafiacart.CartMmbGrd, pCartBrdAuthInfo *dbmlmafiacart.CartBrdAuthInfo,
	pSscrpPlan *dbmlmafiassc.SscrpPlan, pSscrpPmtInfo *dbmlmafiassc.SscrpPmtInfo) (encNew *utility.ErrNCode) {

	var cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110

	cartNBrdNEntyV110, encNew = getCartNBrdNEntryV110(db, pMmbInfo, pCartNo, pCartBrdNo)
	if encNew != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNBrdAuthNEntryNAdmnInfoNGrd --> getCartNBrdNEntryV110()", encNew.Error())
		return
	}

	utility.RecastStruct(cartNBrdNEntyV110, &pCart)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartBrd)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartAdminInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartMmbGrd)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartBrdAuthInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pSscrpPlan)
	utility.RecastStruct(cartNBrdNEntyV110, &pSscrpPmtInfo)

	// 이전 코드여서 getCartNBrdNEntryV110() 에서 nil 이므로 새로 생성하여 전달
	return utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
}

// SscrpBrdReg : SSC-01-001 구독 게시판 등록 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpBrdReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBrdRegReq) (
	reply bmlmafiassc.SscrpBrdRegReply, yn bool, errCd string, errMsg string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlSscrpPmtInfo         dbmlmafiassc.SscrpPmtInfo

		cartBrd     dbmlmafiacart.CartBrd
		cartBaseBrd dbmlmafiacart.CartBaseBrd
		cartMmbGrd  dbmlmafiacart.CartMmbGrd
		cartMmbGrds []dbmlmafiacart.CartMmbGrd

		cartBrdAuthInfo  dbmlmafiacart.CartBrdAuthInfo
		cartBrdAuthInfos []dbmlmafiacart.CartBrdAuthInfo
		cartBaseBrdAuth  dbmlmafiacart.CartBaseBrdAuthSettpInfo
		cartBaseBrdAuths []dbmlmafiacart.CartBaseBrdAuthSettpInfo

		cartSscrpPlan          dbmlmafiassc.SscrpPlan
		cartSscrpPlans         []dbmlmafiassc.SscrpPlan
		cartSscrpPlanBascInfos []dbmlmafiassc.SscrpPlanBascInfo

		tx                  *gorm.DB
		srvrTime            time.Time
		err, txErr          error
		encNew              *utility.ErrNCode
		crdValid            *gorm.DB
		brdCount            int64
		countCartSscrpPlans int64
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	pRequest.SscrpBrdRlseYn = strings.ToUpper(pRequest.SscrpBrdRlseYn)
	pRequest.AdminSscrpBrdMgntAuthYn = strings.ToUpper(pRequest.AdminSscrpBrdMgntAuthYn)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회
	encNew = getCartNEntryNAdmnInfoNGrd(db, pMmbInfo, pRequest.CartNo, &myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlSscrpPlan, &myDbmlSscrpPmtInfo)
	if encNew.Err() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 기본게시판 설정 기본값 가져오기
	cartBaseBrd.BrdTypCd = bcnmafiacart.CartBrdTypeSscrp
	encNew.SetTag("SscrpBrdReg --> Find(&cartBaseBrd)").Logs(cartBaseBrd)
	crdValid = db.Find(&cartBaseBrd)
	err = crdValid.Error
	if err != nil {
		encNew = encNew.SetTag("SscrpBrdReg --> Find(&cartBaseBrd)").SetErrCode(bcnmafiacommon.E001701001, bcnmafiacommon.E001701001Caus, bcnmafiacommon.E001701001Msg).ErrorLog(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew = encNew.SetTag("SscrpBrdReg --> Find(&cartBaseBrd)").SetErrCode(bcnmafiacommon.E001701002, bcnmafiacommon.E001701002Caus, bcnmafiacommon.E001701002Msg).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil
	encNew.Logging("SscrpBrdReg --> Find(&cartBaseBrd)", cartBaseBrd)

	// 카르텔의 게시판 마지막 번호
	err = db.Select(`cb.srt_seq`).
		// 카르텔 : 카르텔 번호, 카르텔 사용중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiamngcommon.CartUsing).
		// 카르텔 게시판 : 게시판 사용중
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cb on cb.cart_reg_id = c.cart_reg_id`, bcnmafiamngcommon.CartBrdUsing).
		// 정렬순서가 가장 큰 것만 조회
		Order(`cb.srt_seq desc`).Limit(1).Find(&brdCount).Error
	if err != nil {
		encNew = encNew.SetTag("SscrpBrdReg --> Find(&brdCount)").SetErrCode(bcnmafiacommon.E001701003, bcnmafiacommon.E001701003Caus, bcnmafiacommon.E001701003Msg).ErrorLog(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	encNew.Logging("SscrpBrdReg --> brdCount", brdCount)

	// 카르텔 등급별 권한 기본값 가져오기
	// 기본 게시판 권한 설정 정보
	cartBaseBrdAuth.BrdTypCd = bcnmafiacart.CartBrdTypeSscrp
	err = db.Find(&cartBaseBrdAuths, cartBaseBrdAuth).Error
	if err != nil {
		encNew = encNew.SetTag("SscrpBrdReg --> Scan(&cartBaseBrdAuths)").
			SetErrCode(bcnmafiacommon.E001701004, bcnmafiacommon.E001701004Caus, bcnmafiacommon.E001701004Msg).Logs(cartBaseBrdAuths).ErrorLog(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	encNew.Logging("SscrpBrdReg --> Scan(&cartBaseBrdAuths)", cartBaseBrdAuths)

	// 카르텔회원그룹 조회
	cartMmbGrd.CartRegId = myDbmlCart.CartRegId
	crdValid = db.Find(&cartMmbGrds, cartMmbGrd)
	err = crdValid.Error
	if err != nil {
		encNew = encNew.SetTag("SscrpBrdReg --> Find(&cartMmbGrds, cartMmbGrd)").
			SetErrCode(bcnmafiacommon.E001201135, bcnmafiacommon.E001201135Caus, bcnmafiacommon.E001201135Msg).ErrorLog(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew = encNew.SetTag("SscrpBrdReg --> Find(&cartMmbGrds, cartMmbGrd)").
			SetErrCode(bcnmafiacommon.E001201136, bcnmafiacommon.E001201136Caus, bcnmafiacommon.E001201136Msg).Logs(myDbmlCart.CartNm + " 카르텔의 맴버 등급 설정 오류 - 맴버등급 조회 안됨")
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil
	encNew.Logging("SscrpBrdReg --> Find(&cartMmbGrds, cartMmbGrd)", cartMmbGrds)

	// 카르텔 구독 플랜 목록 조회
	cartSscrpPlan.CartRegId = myDbmlCart.CartRegId
	crdValid = db.Find(&cartSscrpPlans, cartSscrpPlan)
	err = crdValid.Error
	if err != nil {
		encNew = encNew.SetTag("SscrpBrdReg --> Find(&cartSscrpPlans, cartSscrpPlan)").
			SetErrCode(bcnmafiacommon.E001701005, bcnmafiacommon.E001701005Caus, bcnmafiacommon.E001701005Msg).ErrorLog(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	countCartSscrpPlans = crdValid.RowsAffected
	crdValid = nil
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpBrdReg --> Find(&cartSscrpPlans, cartSscrpPlan)", cartBaseBrdAuths)

	// 카르텔 구독 플랜이 없다면 카르텔구독플랜기본정보 모두를 조회
	if countCartSscrpPlans < 1 {
		err = db.Find(&cartSscrpPlanBascInfos).Error
		if err != nil {
			encNew = encNew.SetTag("SscrpBrdReg --> Find(&cartSscrpPlanBascInfos)").
				SetErrCode(bcnmafiacommon.E001701006, bcnmafiacommon.E001701006Caus, bcnmafiacommon.E001701006Msg).ErrorLog(err)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpBrdReg --> Find(&cartSscrpPlanBascInfos)", cartBaseBrdAuths)
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.Err() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			encNew = encNew.SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew = encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).ErrorLog(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시판 생성
	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시판 정보
	cartBrd.CartBrdRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdCarBrd, bcnmafiacart.SuffixRegIdCarBrd) //카르텔게시판등록ID
	cartBrd.CartRegId = myDbmlCart.CartRegId                                                                 //카르텔등록ID
	cartBrd.BrdTypCd = bcnmafiacart.CartBrdTypeSscrp                                                         //게시판유형코드
	cartBrd.BrdNm = pRequest.SscrpBrdNm                                                                      //게시판명
	cartBrd.BrdNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)              //게시판번호
	cartBrd.BrdStCd = bcnmafiacart.CartBrdUsing                                                              //게시판상태코드
	cartBrd.ApndImgFileCnt = cartBaseBrd.ApndImgFileCnt                                                      //첨부이미지파일수
	cartBrd.ApndVideoFileCnt = cartBaseBrd.ApndVideoFileCnt                                                  //첨부동영상파일수
	cartBrd.SrtSeq = brdCount + 1                                                                            //정렬순서 - 해당 카르텔 게시판의 수를 1만큼 증가시켜 등록함
	cartBrd.RlseYn = pRequest.SscrpBrdRlseYn                                                                 //공개여부
	cartBrd.AutoRegYn = bcnmafiacart.FlagN                                                                   // 자동등록여부
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpBrdReg --> Create(&cartBrd)", cartBrd)

	// 카르텔 보드 생성
	crdValid = tx.Create(&cartBrd)
	err = crdValid.Error
	if err != nil {
		encNew = encNew.SetTag("SscrpBrdReg --> Create(&cartBrd)").
			SetErrCode(bcnmafiacommon.E001701007, bcnmafiacommon.E001701007Caus, bcnmafiacommon.E001701007Msg).ErrorLog(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew = encNew.SetTag("SscrpBrdReg --> Create(&cartBrd)").
			SetErrCode(bcnmafiacommon.E001701008, bcnmafiacommon.E001701008Caus, bcnmafiacommon.E001701008Msg)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 카르텔 등급별 권한 생성 - 요청정보의 '운영자 권한 설정' 여부에 따라 구독게시판의 수정권한이 주어짐
	for _, v := range cartBaseBrdAuths {
		cartBrdAuthInfo.InitCartBrdAuthInfo()
		cartBrdAuthInfo.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
		cartBrdAuthInfo.CartMmbGrdRegId = getCartMmbGrdFromDvCd(cartMmbGrds, v.CartMmbDvCd).CartMmbGrdRegId
		// 운영자의 관리 권한이 참인 경우 모든 권한과 함께 관리자 권한을 부여함.
		if strings.Compare(pRequest.AdminSscrpBrdMgntAuthYn, bcnmafiacart.CartMmbDvAdmin) == 0 {
			cartBrdAuthInfo.Reg = pRequest.AdminSscrpBrdMgntAuthYn        //등록
			cartBrdAuthInfo.Inq = pRequest.AdminSscrpBrdMgntAuthYn        //조회
			cartBrdAuthInfo.Chg = pRequest.AdminSscrpBrdMgntAuthYn        //수정
			cartBrdAuthInfo.Del = pRequest.AdminSscrpBrdMgntAuthYn        //삭제
			cartBrdAuthInfo.Mvg = pRequest.AdminSscrpBrdMgntAuthYn        //이동
			cartBrdAuthInfo.AdmnAuthYn = pRequest.AdminSscrpBrdMgntAuthYn //관리자권한여부
		} else {
			cartBrdAuthInfo.Reg = strings.ToUpper(v.Reg)               //등록
			cartBrdAuthInfo.Inq = strings.ToUpper(v.Inq)               //조회
			cartBrdAuthInfo.Chg = strings.ToUpper(v.Chg)               //수정
			cartBrdAuthInfo.Del = strings.ToUpper(v.Del)               //삭제
			cartBrdAuthInfo.Mvg = strings.ToUpper(v.Mvg)               //이동
			cartBrdAuthInfo.AdmnAuthYn = strings.ToUpper(v.AdmnAuthYn) //관리자권한여부
		}
		cartBrdAuthInfo.Regdt = srvrTime
		cartBrdAuthInfo.Regr = pMmbInfo.MmbRegId

		cartBrdAuthInfos = append(cartBrdAuthInfos, cartBrdAuthInfo)
	}

	// 카르텔 등급별 게시판 권한 생성
	crdValid = tx.Create(&cartBrdAuthInfos)
	err = crdValid.Error
	if err != nil {
		encNew = encNew.SetTag("SscrpBrdReg --> Create(&cartBrdAuthInfos)").
			SetErrCode(bcnmafiacommon.E001701009, bcnmafiacommon.E001701009Caus, bcnmafiacommon.E001701009Msg).Logs(cartBrdAuthInfos).ErrorLog(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected != int64(len(cartBrdAuthInfos)) {
		encNew = encNew.SetTag("SscrpBrdReg --> Create(&cartBrdAuthInfos)").
			SetErrCode(bcnmafiacommon.E001701010, bcnmafiacommon.E001701010Caus, bcnmafiacommon.E001701010Msg).Logs(cartBrdAuthInfos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 카르텔 플랜이 없으면 카르텔 플랜 생성
	if countCartSscrpPlans < 1 {
		for _, w := range cartSscrpPlanBascInfos {
			utility.RecastStruct(w, &cartSscrpPlan)

			cartSscrpPlan.SscrpPlanRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdSscrpPlan, bcnmafiacart.SuffixRegId4)
			cartSscrpPlan.CartRegId = myDbmlCart.CartRegId
			cartSscrpPlan.SscrpPlanNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNo18)
			cartSscrpPlan.Regdt = srvrTime
			cartSscrpPlan.Regr = pMmbInfo.MmbRegId

			cartSscrpPlans = append(cartSscrpPlans, cartSscrpPlan)
		}

		// 카르텔 플랜 목록 생성
		crdValid = tx.Create(&cartSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew = encNew.SetTag("SscrpBrdReg --> Create(&cartSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701011, bcnmafiacommon.E001701011Caus, bcnmafiacommon.E001701011Msg).Logs(cartSscrpPlans).ErrorLog(err)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected != int64(len(cartSscrpPlans)) {
			encNew = encNew.SetTag("SscrpBrdReg --> Create(&cartSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701012, bcnmafiacommon.E001701012Caus, bcnmafiacommon.E001701012Msg).Logs(cartSscrpPlans)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	// 응답데이터
	reply.SscrpBrdNo = cartBrd.BrdNo

	return reply, true, "", ""
}

// SscrpBrdChg : SSC-01-002 구독 게시판 수정 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpBrdChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBrdChgReq) (
	reply bmlmafiassc.SscrpBrdChgReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlSscrpPmtInfo         dbmlmafiassc.SscrpPmtInfo

		cartBrdAdminGrdAuthInfo dbmlmafiacart.CartBrdAuthInfo

		cartBrdUpdateYN bool

		tx         *gorm.DB
		srvrTime   time.Time
		err, txErr error
		encNew     *utility.ErrNCode
		crdValid   *gorm.DB
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	pRequest.SscrpBrdRlseYn = strings.ToUpper(pRequest.SscrpBrdRlseYn)
	pRequest.AdminSscrpBrdMgntAuthYn = strings.ToUpper(pRequest.AdminSscrpBrdMgntAuthYn)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회
	encNew = getCartNBrdNBrdAuthNEntryNAdmnInfoNGrd(db, pMmbInfo, pRequest.CartNo, pRequest.SscrpBrdNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlSscrpPmtInfo)
	if encNew.Err() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 구독게시판 여부 확인
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		encNew = encNew.SetTag("SscrpBrdChg --> Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)").
			SetErrCode(bcnmafiacommon.E001701013, bcnmafiacommon.E001701013Caus, bcnmafiacommon.E001701013Msg).
			Logs("myDbmlCartBrd.BrdTypCd : " + myDbmlCartBrd.BrdTypCd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시판 수정 권한 여부 확인
	if strings.Compare(myDbmlCartMmbGrd.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) != 0 {
		// 개설자가 아니면 운영자 권한 확인
		if strings.Compare(myDbmlMmbNtryCartAdminInfo.CartSscrpBrdCreYn, bcnmafiacart.FlagN) == 0 {
			encNew = encNew.SetTag("SscrpBrdChg --> Compare(myDbmlMmbNtryCartAdminInfo.CartSscrpBrdCreYn, bcnmafiacart.FlagN)").
				SetErrCode(bcnmafiacommon.E001701014, bcnmafiacommon.E001701014Caus, bcnmafiacommon.E001701014Msg).
				Logs("myDbmlMmbNtryCartAdminInfo.CartSscrpBrdCreYn : " + myDbmlMmbNtryCartAdminInfo.CartSscrpBrdCreYn)
			return reply, false, encNew.Code(), encNew.Msg()
		}
	}

	// 변경사항이 있는지 여부 확인
	cartBrdUpdateYN = true // 게시판의 내용 변경여부 확인용
	if strings.Compare(pRequest.SscrpBrdNm, myDbmlCartBrd.BrdNm) == 0 {
		if strings.Compare(pRequest.SscrpBrdRlseYn, myDbmlCartBrd.RlseYn) == 0 {
			// 게시판의 내용은 변경사항이 없으므로 업데이트 하지 않도록 설정
			cartBrdUpdateYN = false
			// 구독 게시판의 운영자 관리 권한 설정여부를 확인
			// 운영자의 게시판 권한 정보를 조회하여 모든 권한이 참인지 확인
			crdValid = db.Select(`cbai.cart_brd_reg_id
							, cbai.cart_mmb_grd_reg_id
							, cbai.reg
							, cbai.inq
							, cbai.chg
							, cbai.del
							, cbai.mvg
							, cbai.admn_auth_yn
							, cbai.regdt
							, cbai.regr
							, cbai.moddt
							, cbai.modifr`).
				Table(`(select * from cart where cart_reg_id = ?) c`, myDbmlCart.CartRegId).
				Joins(`inner join (select * from cart_brd where cart_reg_id = ? and cart_brd_reg_id = ?) cb
									on cb.cart_reg_id = c.cart_reg_id`, myDbmlCart.CartRegId, myDbmlCartBrd.CartBrdRegId).
				// 카르텔 운영자 등급
				Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and cart_mmb_dv_cd = ? and use_yn = ?) cmg
									on cmg.cart_reg_id = c.cart_reg_id`,
					myDbmlCart.CartRegId, bcnmafiacart.CartMmbDvAdmin, bcnmafiacart.FlagY).
				// 구독 게시판의 운영자 등급의 권한 정보
				Joins(`inner join (select * from cart_brd_auth_info) cbai
									on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
										and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`).
				Find(&cartBrdAdminGrdAuthInfo)
			err = crdValid.Error
			if err != nil {
				encNew = encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
					SetErrCode(bcnmafiacommon.E001701015, bcnmafiacommon.E001701015Caus, bcnmafiacommon.E001701015Msg).Logs(cartBrdAdminGrdAuthInfo).ErrorLog(err)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			if crdValid.RowsAffected < 1 {
				encNew = encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
					SetErrCode(bcnmafiacommon.E001701016, bcnmafiacommon.E001701016Caus, bcnmafiacommon.E001701016Msg).Logs(cartBrdAdminGrdAuthInfo)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			encNew.Logging("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)", cartBrdAdminGrdAuthInfo)
			// 운영자 관리 권한 설정여부가 구독게시판운영자권한의 관리권한과 같으면 이미 설정된 상태이므로 변경사항이 없는 것임
			if strings.Compare(pRequest.AdminSscrpBrdMgntAuthYn, cartBrdAdminGrdAuthInfo.AdmnAuthYn) == 0 {
				encNew = encNew.SetTag("SscrpBrdChg --> Compare(pRequest.AdminSscrpBrdMgntAuthYn, cartBrdAdminGrdAuthInfo.AdmnAuthYn)").
					SetErrCode(bcnmafiacommon.E001701017, bcnmafiacommon.E001701017Caus, bcnmafiacommon.E001701017Msg).Logs("cartBrdAdminGrdAuthInfo.AdmnAuthYn = " + cartBrdAdminGrdAuthInfo.AdmnAuthYn)
				return reply, false, encNew.Code(), encNew.Msg()
			}
		}
	}

	// 게시판 수정

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.Err() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			encNew = encNew.SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew = encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).ErrorLog(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시판 업데이트 여부에 따라 실행
	if !cartBrdUpdateYN {
		// 게시판 정보
		myDbmlCartBrd.BrdNm = pRequest.SscrpBrdNm
		// 공개설정
		myDbmlCartBrd.RlseYn = pRequest.SscrpBrdRlseYn

		// 카르텔 보드 생성
		crdValid = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "cart_brd_reg_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"brd_nm", "rlse_yn"}),
		}).Create(&myDbmlCartBrd)
		err = crdValid.Error
		if err != nil {
			encNew = encNew.SetTag("SscrpBrdChg --> OnConflict(&myDbmlCartBrd)").
				SetErrCode(bcnmafiacommon.E001701018, bcnmafiacommon.E001701018Caus, bcnmafiacommon.E001701018Msg).Logs(myDbmlCartBrd).ErrorLog(err)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew = encNew.SetTag("SscrpBrdChg --> OnConflict(&myDbmlCartBrd)").
				SetErrCode(bcnmafiacommon.E001701019, bcnmafiacommon.E001701019Caus, bcnmafiacommon.E001701019Msg).Logs(myDbmlCartBrd)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	// 운영자 권한 설정
	cartBrdAdminGrdAuthInfo.Reg = pRequest.AdminSscrpBrdMgntAuthYn            //등록
	cartBrdAdminGrdAuthInfo.Inq = pRequest.AdminSscrpBrdMgntAuthYn            //조회
	cartBrdAdminGrdAuthInfo.Chg = pRequest.AdminSscrpBrdMgntAuthYn            //수정
	cartBrdAdminGrdAuthInfo.Del = pRequest.AdminSscrpBrdMgntAuthYn            //삭제
	cartBrdAdminGrdAuthInfo.Mvg = pRequest.AdminSscrpBrdMgntAuthYn            //이동
	cartBrdAdminGrdAuthInfo.AdmnAuthYn = pRequest.AdminSscrpBrdMgntAuthYn     //관리자권한여부
	cartBrdAdminGrdAuthInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true} //관리자권한여부
	cartBrdAdminGrdAuthInfo.Modifr = pMmbInfo.MmbRegId                        //관리자권한여부
	crdValid = tx.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&cartBrdAdminGrdAuthInfo)
	err = crdValid.Error
	if err != nil {
		encNew = encNew.SetTag("SscrpBrdChg --> OnConflict(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E001701020, bcnmafiacommon.E001701020Caus, bcnmafiacommon.E001701020Msg).Logs(cartBrdAdminGrdAuthInfo).ErrorLog(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew = encNew.SetTag("SscrpBrdChg --> OnConflict(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E001701021, bcnmafiacommon.E001701021Caus, bcnmafiacommon.E001701021Msg).Logs(cartBrdAdminGrdAuthInfo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// SscrpBrdDel : SSC-01-003 구독 게시판 삭제 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpBrdDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBrdDelReq) (
	reply bmlmafiassc.SscrpBrdDelReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostInfoInq : "SSC-02-001	구독 게시물 정보 조회"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostInfoInqReq) (
	reply bmlmafiassc.SscrpPostInfoInqReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostReg : "SSC-02-002	구독 게시물 등록 요청"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostRegReq) (
	reply bmlmafiassc.SscrpPostRegReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostChg : "SSC-02-003	구독 게시물 수정 요청"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostChgReq) (
	reply bmlmafiassc.SscrpPostChgReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostDel : "SSC-02-004	구독 게시물 삭제 요청"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostDelReq) (
	reply bmlmafiassc.SscrpPostDelReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostMvg : "SSC-02-005	구독 게시물 이동 요청"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostMvg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostMvgReq) (
	reply bmlmafiassc.SscrpPostMvgReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostCpy : "SSC-02-006	구독 게시물 복사 요청"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostCpy(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostCpyReq) (
	reply bmlmafiassc.SscrpPostCpyReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpBltnatclMvgSscrpBrdListInq : SSC-02-007 구독 게시글 이동 구독 게시판 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpBltnatclMvgSscrpBrdListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBltnatclMvgSscrpBrdListInqReq) (
	reply bmlmafiassc.SscrpBltnatclMvgSscrpBrdListInqReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostCpySscrpBrdListInq : SSC-02-008 구독 게시물 복사 구독 게시판 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostCpySscrpBrdListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostCpySscrpBrdListInqReq) (
	reply bmlmafiassc.SscrpPostCpySscrpBrdListInqReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostComentListInq : "SSC-03-001	구독 게시물 댓글 목록 조회"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostComentListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostComentListInqReq) (
	reply bmlmafiassc.SscrpPostComentListInqReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostComentInfoInq : "SSC-03-002	구독 게시물 댓글 정보 조회"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostComentInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostComentInfoInqReq) (
	reply bmlmafiassc.SscrpPostComentInfoInqReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}
