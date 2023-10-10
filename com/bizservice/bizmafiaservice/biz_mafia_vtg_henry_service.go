package bizmafiaservice

import (
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiavtg "bcapi/com/bizmodels/mafia/vtg"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// CartVotBrdListInq : VTG-01-001 카르텔 투표 게시판 목록 조회
// @Summary :
// @Description :
func CartVotBrdListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdListInqReq) (
	reply bmlmafiavtg.CartVotBrdListInqReply, yn bool, errCd string, errMsg string) {
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		cartVotBrd  dbmlmafiacart.CartVotBrd
		cartVotBrds []dbmlmafiacart.CartVotBrd

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시판 생성 권한을 확인
	getCartNEntryNAdmnInfoNGrd4Admin(db, pMmbInfo, encNew, pRequest.CartNo, bcnmafiacart.CartMngAuthTySscrpBrdCre,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 카르텔 투표 게시판 정보
	cartVotBrd.CartRegId = myDbmlCart.CartRegId
	cartVotBrd.CartVotBrdStCd = bcnmafiacart.CartVotBrdStUse
	// 카르텔 투표 게시판 목록 조회
	crdValid = db.Find(&cartVotBrds)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E001701015, bcnmafiacommon.E001701015Caus, bcnmafiacommon.E001701015Msg).
			SetErr(err).
			Logs(cartVotBrd, cartVotBrds)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return
}

// CartVotBrdReg : VTG-01-002 카르텔 투표 게시판 등록
// @Summary :
// @Description :
func CartVotBrdReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdRegReq) (
	reply bmlmafiavtg.CartVotBrdRegReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdChg : VTG-01-003 카르텔 투표 게시판 수정
// @Summary :
// @Description :
func CartVotBrdChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdChgReq) (
	reply bmlmafiavtg.CartVotBrdChgReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdDel : VTG-01-004 카르텔 투표 게시판 삭제
// @Summary :
// @Description :
func CartVotBrdDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdDelReq) (
	reply bmlmafiavtg.CartVotBrdDelReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdListChg : VTG-01-005 카르텔 투표 게시판 목록 변경
// @Summary :
// @Description :
func CartVotBrdListChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdListChgReq) (
	reply bmlmafiavtg.CartVotBrdListChgReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdDtlsInq : VTG-01-006 카르텔 투표 게시판 상세 조회
// @Summary :
// @Description :
func CartVotBrdDtlsInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdDtlsInqReq) (
	reply bmlmafiavtg.CartVotBrdDtlsInqReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBaseInfoReg : VTG-02-001 카르텔 투표 기본 정보 임시 저장
// @Summary :
// @Description :
func CartVotBaseInfoReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBaseInfoRegReq) (
	reply bmlmafiavtg.CartVotBaseInfoRegReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotTmpSave : VTG-02-002 카르텔 투표 선택지 임시 저장
// @Summary :
// @Description :
func CartVotTmpSave(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotTmpSaveReq) (
	reply bmlmafiavtg.CartVotTmpSaveReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotReg : VTG-02-003 카르텔 투표 등록
// @Summary :
// @Description :
func CartVotReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotRegReq) (
	reply bmlmafiavtg.CartVotRegReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdPrgrListInq : VTG-03-001 카르텔 투표 게시판 진행 목록 조회
// @Summary :
// @Description :
func CartVotBrdPrgrListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdPrgrListInqReq) (
	reply bmlmafiavtg.CartVotBrdPrgrListInqReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdEndListInq : VTG-03-002 카르텔 투표 게시판 종료 목록 조회
// @Summary :
// @Description :
func CartVotBrdEndListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdEndListInqReq) (
	reply bmlmafiavtg.CartVotBrdEndListInqReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotInfoInq : VTG-03-003 카르텔 투표 정보 조회
// @Summary :
// @Description :
func CartVotInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotInfoInqReq) (
	reply bmlmafiavtg.CartVotInfoInqReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotOptoDtlsInfoInq : VTG-03-004 카르텔 투표 선택지 상세 정보 조회
// @Summary :
// @Description :
func CartVotOptoDtlsInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotOptoDtlsInfoInqReq) (
	reply bmlmafiavtg.CartVotOptoDtlsInfoInqReply, yn bool, errCd string, errMsg string) {

	return
}

// MmbCartVotOptoChoReg : VTG-03-005 회원 카르텔 투표 선택지 선택 등록
// @Summary :
// @Description :
func MmbCartVotOptoChoReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.MmbCartVotOptoChoRegReq) (
	reply bmlmafiavtg.MmbCartVotOptoChoRegReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotComentReg : VTG-03-006 카르텔 투표 댓글 등록
// @Summary :
// @Description :
func CartVotComentReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentRegReq) (
	reply bmlmafiavtg.CartVotComentRegReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotComentChg : VTG-03-007 카르텔 투표 댓글 수정
// @Summary :
// @Description :
func CartVotComentChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentChgReq) (
	reply bmlmafiavtg.CartVotComentChgReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotComentDel : VTG-03-008 카르텔 투표 댓글 삭제
// @Summary :
// @Description :
func CartVotComentDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentDelReq) (
	reply bmlmafiavtg.CartVotComentDelReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotComentDcl : VTG-03-009 카르텔 투표 댓글 신고
// @Summary :
// @Description :
func CartVotComentDcl(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentDclReq) (
	reply bmlmafiavtg.CartVotComentDclReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotMmbListSrtMenuInq : VTG-03-010 카르텔 투표 회원 목록 정렬 메뉴 조회
// @Summary :
// @Description :
func CartVotMmbListSrtMenuInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotMmbListSrtMenuInqReq) (
	reply bmlmafiavtg.CartVotMmbListSrtMenuInqReply, yn bool, errCd string, errMsg string) {

	return
}
