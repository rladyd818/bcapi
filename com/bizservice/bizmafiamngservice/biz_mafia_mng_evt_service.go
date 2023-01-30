package bizmafiamngservice

import (
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
	"bcapi/com/bizmodels/mafiamng/mngevt"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	dbmlmafiaevt "bcapi/database/dbmodels/mafia/evt"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

// EvntListInq : W-MNG-EVT-01-001	이벤트 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return reply mngevt.EvntListInqReply, result bool, resultCode string, resultMsg string
func EvntListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntListInqReq) (reply mngevt.EvntListInqReply, result bool, resultCode string, resultMsg string) {
	var (
		crdValid, mainQ *gorm.DB
		evntInfo        dbmlmafiaevt.EvntInfo
		err             error
		enc             *utility.ErrNCode

		escStr = bcnmafiamngmem.EscStr
	)

	mainQ = db.Model(&evntInfo).Where(`1=1`)
	// 이벤트 제목을 검색어로 필터링
	if len(pRequest.Srchw) > 0 {
		mainQ = mainQ.Where(`evnt_title like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	}
	if len(pRequest.EvntStCd) > 0 {
		mainQ = mainQ.Where(`evnt_st_cd = ?`, pRequest.EvntStCd)
	}
	if len(pRequest.EvntSrcdyDvCd) > 0 {
		if len(pRequest.EvntSrchStrdt) < 1 || len(pRequest.EvntSrchEnddt) < 1 {
			enc = enc.NewErrNCode("MmbMgntListInq --> utility.SimplyPaginationDefault()", bcnmafiamngcommon.ME001100001, bcnmafiamngcommon.ME001100001Caus, bcnmafiamngcommon.ME001100001Msg, err)
		}
		//mainQ = mainQ.Where()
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
		Table(`(?) ei`, mainQ)
	err = crdValid.Error

	return
}

// EvntDtlsInfoInq : W-MNG-EVT-01-002	이벤트 상세 정보 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntDtlsInfoInqReq
// @Return reply mngevt.EvntDtlsInfoInqReply, result bool, resultCode string, resultMsg string
func EvntDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntDtlsInfoInqReq) (reply mngevt.EvntDtlsInfoInqReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntSave : W-MNG-EVT-01-003	이벤트 저장
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntSaveReq
// @Return reply mngevt.EvntSaveReply, result bool, resultCode string, resultMsg string
func EvntSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntSaveReq) (reply mngevt.EvntSaveReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntDel : W-MNG-EVT-01-004	이벤트 삭제
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntDelReq
// @Return reply mngevt.EvntDelReply, result bool, resultCode string, resultMsg string
func EvntDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntDelReq) (reply mngevt.EvntDelReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntScrnListInq : W-MNG-EVT-02-001	이벤트 화면 목록 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntScrnListInqReq
// @Return reply mngevt.EvntScrnListInqReply, result bool, resultCode string, resultMsg string
func EvntScrnListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntScrnListInqReq) (reply mngevt.EvntScrnListInqReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntSettpScrnListInq : W-MNG-EVT-02-002	이벤트 설정 화면 목록 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntSettpScrnListInqReq
// @Return reply mngevt.EvntSettpScrnListInqReply, result bool, resultCode string, resultMsg string
func EvntSettpScrnListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntSettpScrnListInqReq) (reply mngevt.EvntSettpScrnListInqReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntSettpScrnAdd : W-MNG-EVT-02-003	이벤트 설정 화면 추가
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntSettpScrnAddReq
// @Return reply mngevt.EvntSettpScrnAddReply, result bool, resultCode string, resultMsg string
func EvntSettpScrnAdd(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntSettpScrnAddReq) (reply mngevt.EvntSettpScrnAddReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntSettpScrnDel : W-MNG-EVT-02-004	이벤트 설정 화면 삭제
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntSettpScrnDelReq
// @Return reply mngevt.EvntSettpScrnDelReply, result bool, resultCode string, resultMsg string
func EvntSettpScrnDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntSettpScrnDelReq) (reply mngevt.EvntSettpScrnDelReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntMmbNtryCartListInq : W-MNG-EVT-03-001	이벤트 회원 가입 카르텔 목록 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntMmbNtryCartListInqReq
// @Return reply mngevt.EvntMmbNtryCartListInqReply, result bool, resultCode string, resultMsg string
func EvntMmbNtryCartListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntMmbNtryCartListInqReq) (reply mngevt.EvntMmbNtryCartListInqReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntMmbNtryCartSettpListInq : W-MNG-EVT-03-002	이벤트 회원 가입 카르텔 설정 목록 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntMmbNtryCartSettpListInqReq
// @Return reply mngevt.EvntMmbNtryCartSettpListInqReply, result bool, resultCode string, resultMsg string
func EvntMmbNtryCartSettpListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntMmbNtryCartSettpListInqReq) (reply mngevt.EvntMmbNtryCartSettpListInqReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntMmbNtryCartAdd : W-MNG-EVT-03-003	이벤트 회원 가입 카르텔 추가
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntMmbNtryCartAddReq
// @Return reply mngevt.EvntMmbNtryCartAddReply, result bool, resultCode string, resultMsg string
func EvntMmbNtryCartAdd(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntMmbNtryCartAddReq) (reply mngevt.EvntMmbNtryCartAddReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntMmbNtryCartDel : W-MNG-EVT-03-004	이벤트 회원 가입 카르텔 삭제
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntMmbNtryCartDelReq
// @Return reply mngevt.EvntMmbNtryCartDelReply, result bool, resultCode string, resultMsg string
func EvntMmbNtryCartDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntMmbNtryCartDelReq) (reply mngevt.EvntMmbNtryCartDelReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntAirdpListInq : W-MNG-EVT-04-001	이벤트 에어드롭 목록 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntAirdpListInqReq
// @Return reply mngevt.EvntAirdpListInqReply, result bool, resultCode string, resultMsg string
func EvntAirdpListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntAirdpListInqReq) (reply mngevt.EvntAirdpListInqReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntAirdpSettpInfoInq : W-MNG-EVT-04-002	이벤트 에어드롭 설정 정보 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntAirdpSettpInfoInqReq
// @Return reply mngevt.EvntAirdpSettpInfoInqReply, result bool, resultCode string, resultMsg string
func EvntAirdpSettpInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntAirdpSettpInfoInqReq) (reply mngevt.EvntAirdpSettpInfoInqReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntAirdpSettpSave : W-MNG-EVT-04-003	이벤트 에어드롭 설정 저장
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntAirdpSettpSaveReq
// @Return reply mngevt.EvntAirdpSettpSaveReply, result bool, resultCode string, resultMsg string
func EvntAirdpSettpSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntAirdpSettpSaveReq) (reply mngevt.EvntAirdpSettpSaveReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntAirdpSettpDel : W-MNG-EVT-04-004	이벤트 에어드롭 설정 삭제
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntAirdpSettpDelReq
// @Return reply mngevt.EvntAirdpSettpDelReply, result bool, resultCode string, resultMsg string
func EvntAirdpSettpDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntAirdpSettpDelReq) (reply mngevt.EvntAirdpSettpDelReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntVotInfoInq : W-MNG-EVT-05-001	이벤트 투표 정보 조회
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntVotInfoInqReq
// @Return reply mngevt.EvntVotInfoInqReply, result bool, resultCode string, resultMsg string
func EvntVotInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntVotInfoInqReq) (reply mngevt.EvntVotInfoInqReply, result bool, resultCode string, resultMsg string) {

	return
}

// EvntVotInfoSave : W-MNG-EVT-05-002	이벤트 투표 정보 저장
// @Summary
// @Description
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.EvntVotInfoSaveReq
// @Return reply mngevt.EvntVotInfoSaveReply, result bool, resultCode string, resultMsg string
func EvntVotInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *mngevt.EvntVotInfoSaveReq) (reply mngevt.EvntVotInfoSaveReply, result bool, resultCode string, resultMsg string) {

	return
}
