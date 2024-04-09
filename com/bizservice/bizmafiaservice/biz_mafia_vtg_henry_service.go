package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiavtg "bcapi/com/bizmodels/mafia/vtg"
	dbmlmafiacommon "bcapi/database/dbmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"database/sql"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
	"time"
)

// 접속구분코드/API경로명/이미지종류/화면별이미지크기적용사이즈를 정의한 맵
var CartVtgImgSizeMap = map[bcnmafiamem.CntnDv]map[bcnmafiacart.PathTail]map[bcnmafiacart.ImgType]bcnmafiacart.ImgApply{
	// 앱
	bcnmafiamem.SessionCntnDvApp: {
		// VTG-03-001 카르텔 투표 게시판 진행 목록 조회
		bcnmafiacart.PathtailCartlvoteboardprogresslistinquiry: {
			// 카르텔 투표 목록 메인 커버 이미지
			bcnmafiacart.ImgTypeCartVotListMainCover: bcnmafiacart.ImgApplyCartVotListMainCoverForBoth,
		},
		// VTG-03-002 카르텔 투표 게시판 종료 목록 조회
		bcnmafiacart.PathtailCartlvoteboardendlistinquiry: {
			// 카르텔 투표 목록 메인 커버 이미지
			bcnmafiacart.ImgTypeCartVotListMainCover: bcnmafiacart.ImgApplyCartVotListMainCoverForBoth,
		},
		// VTG-03-003 카르텔 투표 정보 조회
		bcnmafiacart.PathtailCartlvoteinfoinquiry: {
			// 카르텔 투표 메인 커버 이미지
			bcnmafiacart.ImgTypeCartVotListMainCover: bcnmafiacart.ImgApplyCartVotTopMainCoverForBoth,
			// 카르텔 투표 선택지 썸네일 이미지
			bcnmafiacart.ImgTypeCartVotOptoThumn: bcnmafiacart.ImgApplyCartVotOptoForBoth,
			// 카르텔 투표 선택지 첨부파일 미리보기 이미지
			bcnmafiacart.ImgTypeCartVotOptoImgPreview: bcnmafiacart.ImgTypeCartVotOptoImgPreviewForBoth,
		},
		// VTG-03-004 카르텔 투표 선택지 상세 정보 조회
		bcnmafiacart.PathtailCartlvotecartlvoteoptiopdetilinfoinquiryinfoinquiry: {
			// 카르텔 투표 선택지 이미지
			bcnmafiacart.ImgTypeCartVotListMainCover: bcnmafiacart.ImgApplyCartVotTopMainCoverForBoth,
			// 카르텔 투표 선택지 첨부파일 미리보기 이미지
			bcnmafiacart.ImgTypeCartVotOptoApndFilePreview: bcnmafiacart.ImgApplyCartVotOptoApndFilePreviewForBoth,
			// 카르텔 투표 선택지 SNS 시스템 썸네일 이미지
			bcnmafiacart.ImgTypeCartVotOptoSysThumn: bcnmafiacart.ImgApplyCartVotDetailSnsForBoth,
			// 카르텔 투표 선택지 선택 회원 프로필 이미지
			bcnmafiacart.ImgTypeCartVotMmbProfile: bcnmafiacart.ImgApplyCartVotMmbProfileForBoth,
		},
		// VTG-03-005 회원 카르텔 투표 선택지 선택 등록
		bcnmafiacart.PathtailMembercartlvoteoptiopchoicereg: {
			// 카르텔 투표 선택지 이미지
			bcnmafiacart.ImgTypeCartVotListMainCover: bcnmafiacart.ImgApplyCartVotTopMainCoverForBoth,
			// 카르텔 투표 선택지 썸네일 이미지
			bcnmafiacart.ImgTypeCartVotOptoThumn: bcnmafiacart.ImgApplyCartVotOptoForBoth,
		},
		// VTG-03-012 카르텔 투표 댓글 목록 조회
		bcnmafiacart.PathtailCartlvotecommentlistinquiry: {
			// 카르텔 투표 선택지 선택 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyCartVotMmbProfileForBoth,
		},
		// VTG-03-013	카르텔 투표 댓글 정보 조회
		bcnmafiacart.PathtailCartlvotecommentinfoinquiry: {
			// 카르텔 투표 선택지 선택 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyCartVotMmbProfileForBoth,
		},
	},
	// 웹
	bcnmafiamem.SessionCntnDvWeb: {
		// VTG-03-001 카르텔 투표 게시판 진행 목록 조회
		bcnmafiacart.PathtailCartlvoteboardprogresslistinquiry: {
			// 카르텔 투표 목록 메인 커버 이미지
			bcnmafiacart.ImgTypeCartVotListMainCover: bcnmafiacart.ImgApplyCartVotListMainCoverForBoth,
		},
		// VTG-03-002 카르텔 투표 게시판 종료 목록 조회
		bcnmafiacart.PathtailCartlvoteboardendlistinquiry: {
			// 카르텔 투표 목록 메인 커버 이미지
			bcnmafiacart.ImgTypeCartVotListMainCover: bcnmafiacart.ImgApplyCartVotListMainCoverForBoth,
		},
		// VTG-03-003 카르텔 투표 정보 조회
		bcnmafiacart.PathtailCartlvoteinfoinquiry: {
			// 카르텔 투표 메인 커버 이미지
			bcnmafiacart.ImgTypeCartVotListMainCover: bcnmafiacart.ImgApplyCartVotTopMainCoverForBoth,
			// 카르텔 투표 선택지 썸네일 이미지
			bcnmafiacart.ImgTypeCartVotOptoThumn: bcnmafiacart.ImgApplyCartVotOptoForBoth,
			// 카르텔 투표 선택지 첨부파일 미리보기 이미지
			bcnmafiacart.ImgTypeCartVotOptoApndFilePreview: bcnmafiacart.ImgApplyCartVotOptoApndFilePreviewForBoth,
		},
		// VTG-03-004 카르텔 투표 선택지 상세 정보 조회
		bcnmafiacart.PathtailCartlvotecartlvoteoptiopdetilinfoinquiryinfoinquiry: {
			// 카르텔 투표 선택지 이미지
			bcnmafiacart.ImgTypeCartVotListMainCover: bcnmafiacart.ImgApplyCartVotTopMainCoverForBoth,
			// 카르텔 투표 선택지 첨부파일 미리보기 이미지
			bcnmafiacart.ImgTypeCartVotOptoApndFilePreview: bcnmafiacart.ImgApplyCartVotOptoApndFilePreviewForBoth,
			// 카르텔 투표 선택지 SNS 시스템 썸네일 이미지
			bcnmafiacart.ImgTypeCartVotOptoSysThumn: bcnmafiacart.ImgApplyCartVotDetailSnsForBoth,
			// 카르텔 투표 선택지 선택 회원 프로필 이미지
			bcnmafiacart.ImgTypeCartVotMmbProfile: bcnmafiacart.ImgApplyCartVotMmbProfileForBoth,
		},
		// VTG-03-005 회원 카르텔 투표 선택지 선택 등록
		bcnmafiacart.PathtailMembercartlvoteoptiopchoicereg: {
			// 카르텔 투표 선택지 이미지
			bcnmafiacart.ImgTypeCartVotListMainCover: bcnmafiacart.ImgApplyCartVotTopMainCoverForBoth,
			// 카르텔 투표 선택지 썸네일 이미지
			bcnmafiacart.ImgTypeCartVotOptoThumn: bcnmafiacart.ImgApplyCartVotOptoForBoth,
		},
		// VTG-03-012 카르텔 투표 댓글 목록 조회
		bcnmafiacart.PathtailCartlvotecommentlistinquiry: {
			// 카르텔 투표 선택지 선택 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyCartVotMmbProfileForBoth,
		},
		// VTG-03-013	카르텔 투표 댓글 정보 조회
		bcnmafiacart.PathtailCartlvotecommentinfoinquiry: {
			// 카르텔 투표 선택지 선택 회원 프로필 이미지
			bcnmafiacart.ImgTypeProfileAtPostComent: bcnmafiacart.ImgApplyCartVotMmbProfileForBoth,
		},
	},
}

func init() {
	// 모바일 웹 이미지는 앱 이미지와 동일
	CartVtgImgSizeMap[bcnmafiamem.SessionCntnDvMblWeb] = CartVtgImgSizeMap[bcnmafiamem.SessionCntnDvApp]
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회
func getCartNNtryNMmbGrd(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string) (
	cart dbmlmafiacart.Cart, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var (
		info     bmlmafiavtg.CartNNtryNMmbGrd
		crdValid *gorm.DB
		err      error
	)

	if encNew == nil {
		encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
		encNew.SetErr(errors.New("Error! enc is nil"))
		return
	}

	crdValid = db.Select(`
				c.cart_reg_id 				CartRegId
				, c.cart_no 				CartNo
				, c.cart_nm 				CartNm
				, c.cart_st_cd 				CartStCd
				, c.cart_credt 				CartCredt
				, c.cur_mmb_cnt 			CurMmbCnt
				, c.cart_destn 				CartDestn
				, c.cncrn_sphr_cd 			CncrnSphrCd
				, c.cart_lvl_cd 			CartLvlCd
				, c.ntry_apv_yn 			NtryApvYn
				, c.nft_crd_reg_id 			NftCrdRegId
				, c.cart_open_req_reg_id 	CartOpenReqRegId
				, c.sscrp_plan_comm_rt 		SscrpPlanCommRt
				, c.pint_wdrw_comm_rt 		PintWdrwCommRt

				, mnci.mmb_reg_id 			MmbRegId
				, mnci.cart_mmb_grd_reg_id 	CartMmbGrdRegId
				, mnci.cart_ntry_st_cd 		CartNtryStCd
				, mnci.ntry_reqdt 			NtryReqdt
				, mnci.ntry_aprdt 			NtryAprdt
				, mnci.stop_strdt 			StopStrdt
				, mnci.stop_enddt 			StopEnddt
				, mnci.stop_reledt 			StopReledt
				, mnci.wtddt 				CartWtddt
				, mnci.cart_acqs_scor 		CartAcqsScor
				, mnci.noti_notc_yn 		NotiNotcYn
				, mnci.coment_notc_yn 		ComentNotcYn
				, mnci.vist_tcnt 			VistTcnt
				, mnci.nrst_vistdt 			NrstVistdt
				, mnci.mmb_grd_ag_calc_yn 	MmbGrdAgCalcYn

				, mi.mmb_ntry_typ_cd 		MmbNtryTypCd
				, mi.mmb_st_cd 				MmbStCd
				, mi.mmb_no 				MmbNo
				, mi.nick 					Nick
				, mi.st_msg 				StMsg
				, mi.korn_nm 				KornNm
				, mi.eng_nm 				EngNm
				, mi.domfgr_dv_cd			DomfgrDvCd
				, mi.birthdt 				Birthdt
				, mi.gndr_cd 				GndrCd
				, mi.eml 					Eml
				, mi.lgn_pwd 				LgnPwd
				, mi.cphone_cnty_no 		CphoneCntyNo
				, mi.cphone_no 				CphoneNo
				, mi.ci 					Ci
				, mi.pin_no 				PinNo
				, mi.mmb_grd_cd 			MmbGrdCd
				, mi.prof_nft_crd_reg_id 	ProfNftCrdRegId
				, mi.act_info_rlse_yn 		ActInfoRlseYn
				, mi.sys_noti_notc_yn 		SysNotiNotcYn
				, mi.stk_notc_yn 			StkNotcYn
				, mi.sms_cphone_cert_day 	SmsCphoneCertDay
				, mi.sms_cphone_no 			SmsCphoneNo
				, mi.ntrydt 				Ntrydt
				, mi.wtddt 					Wtddt
				, mi.inactdt 				Inactdt
				, mi.gogl_otimp_reg_yn 		GoglOtimpRegYn
				, mi.gogl_otimp_ky 			GoglOtimpKy
				, mi.chg_gogl_otimp_ky 		ChgGoglOtimpKy
				, mi.cphone_sef_cert_yn 	CphoneSefCertYn
				, mi.cphone_sef_certdt 		CphoneSefCertdt
				, mi.lgn_err_tcnt 			LgnErrTcnt

				, micmg.cart_mmb_dv_cd 		CartMmbDvCd
				, micmg.cart_mmb_grd_no 	CartMmbGrdNo
				, micmg.cart_mmb_grd_nm 	CartMmbGrdNm
				, micmg.use_yn 				UseYn
				, micmg.base_auth_yn 		BaseAuthYn
				, micmg.auth_seq 			AuthSeq
				, micmg.nft_hold_qnt 		NftHoldQnt
				, micmg.scor 				Scor
				`).
		// 카르텔
		Table(`(select * from cart where cart_no = ?) c`, pCartNo).
		// 멤버 가입 카르텔 정보
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 회원 정보
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, pMmbInfo.MmbNo).
		// 요청자의 카르텔 멤버 그룹
		Joins(`left join (select * from cart_mmb_grd where use_yn = ?) micmg
                    on micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
						and micmg.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY)
	crdValid = crdValid.Find(&info).Order(`micmg.cart_mmb_dv_cd desc`)
	err = crdValid.Limit(1).Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210001, bcnmafiacommon.E002210001Caus, bcnmafiacommon.E002210001Msg).
			SetErr(err).
			Logs(info)
		return
	}
	crdValid = nil

	_ = utility.RecastStruct(info, &cart)
	_ = utility.RecastStruct(info, &mmbNtryCartInfo)
	_ = utility.RecastStruct(info, &mmbInfo)
	_ = utility.RecastStruct(info, &cartMmbGrd)

	if len(cart.CartRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210022, bcnmafiacommon.E002210022Caus, bcnmafiacommon.E002210022Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(mmbNtryCartInfo.CartRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210024, bcnmafiacommon.E002210024Caus, bcnmafiacommon.E002210024Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(mmbInfo.MmbRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210025, bcnmafiacommon.E002210025Caus, bcnmafiacommon.E002210025Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(cartMmbGrd.CartMmbGrdRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210026, bcnmafiacommon.E002210026Caus, bcnmafiacommon.E002210026Msg).
			SetErr(err).
			Logs(info)
		return
	}

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회 및 각 항목 체크 - 미가입도 오류 없이 조회됨
func getCartNNtryNMmbGrdWithCheckRead(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string) (
	cart dbmlmafiacart.Cart, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var enc *utility.ErrNCode

	cart, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getCartNNtryNMmbGrd(db, pMmbInfo, encNew, pCartNo)
	if encNew.ErrCode() != nil {
		return
	}

	// 카르텔 상태에 따른 오류 확인
	if enc = getErrorMsgForCartSt(*pMmbInfo, cart.CartStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartSt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 가입 상태에 따른 오류 확인
	if mmbNtryCartInfo.Wtddt == nil {
		mmbNtryCartInfo.Wtddt = &sql.NullTime{Time: time.Time{}, Valid: true}
	}
	// 카르텔 가입 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtrySt(db, *pMmbInfo, *mmbNtryCartInfo.Wtddt, mmbNtryCartInfo.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartNtrySt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회 및 각 항목 체크와 개설자 여부 확인
func getCartNNtryNMmbGrdWithCheckMaster(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string) (
	cart dbmlmafiacart.Cart, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var enc *utility.ErrNCode

	cart, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getCartNNtryNMmbGrd(db, pMmbInfo, encNew, pCartNo)
	if encNew.ErrCode() != nil {
		return
	}

	// 카르텔 상태에 따른 오류 확인
	if enc = getErrorMsgForCartSt(*pMmbInfo, cart.CartStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartSt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 가입 상태에 따른 오류 확인
	if mmbNtryCartInfo.Wtddt == nil {
		mmbNtryCartInfo.Wtddt = &sql.NullTime{Time: time.Time{}, Valid: true}
	}
	// 카르텔 가입 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtrySt(db, *pMmbInfo, *mmbNtryCartInfo.Wtddt, mmbNtryCartInfo.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartNtrySt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 개설자 여부 확인
	if !IsSameString(cartMmbGrd.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) {
		encNew.SetTag("getCartNNtryNMmbGrdWithCheckMaster --> !IsSame(cartMmbGrd.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster)").
			SetErrCode(bcnmafiacommon.E002210006, bcnmafiacommon.E002210006Caus, bcnmafiacommon.E002210006Msg).
			Logfs("cartMmbGrd.CartMmbDvCd", cartMmbGrd.CartMmbDvCd)
		return
	}

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회
func getCartNVotBrdNNtryNBrdAuth(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartVotBrdNo string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var (
		info     bmlmafiavtg.CartNVotBrdNNtryNBrdAuth
		crdValid *gorm.DB
		err      error
	)

	if encNew == nil {
		encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
		encNew.SetErr(errors.New("Error! enc is nil"))
		return
	}

	crdValid = db.Select(`
				c.cart_reg_id 				CartRegId
				, c.cart_no 				CartNo
				, c.cart_nm 				CartNm
				, c.cart_st_cd 				CartStCd
				, c.cart_credt 				CartCredt
				, c.cur_mmb_cnt 			CurMmbCnt
				, c.cart_destn 				CartDestn
				, c.cncrn_sphr_cd 			CncrnSphrCd
				, c.cart_lvl_cd 			CartLvlCd
				, c.ntry_apv_yn 			NtryApvYn
				, c.nft_crd_reg_id 			NftCrdRegId
				, c.cart_open_req_reg_id 	CartOpenReqRegId
				, c.sscrp_plan_comm_rt 		SscrpPlanCommRt
				, c.pint_wdrw_comm_rt 		PintWdrwCommRt

				, cvb.cart_vot_brd_reg_id	CartVotBrdRegId
				, cvb.cart_vot_brd_no		CartVotBrdNo
				, cvb.brd_nm				BrdNm
				, cvb.cart_vot_brd_st_cd	CartVotBrdStCd
				, cvb.rlse_yn				RlseYn
				, cvb.srt_seq				SrtSeq

				, mnci.mmb_reg_id 			MmbRegId
				, mnci.cart_mmb_grd_reg_id 	CartMmbGrdRegId
				, mnci.cart_ntry_st_cd 		CartNtryStCd
				, mnci.ntry_reqdt 			NtryReqdt
				, mnci.ntry_aprdt 			NtryAprdt
				, mnci.stop_strdt 			StopStrdt
				, mnci.stop_enddt 			StopEnddt
				, mnci.stop_reledt 			StopReledt
				, mnci.wtddt 				CartWtddt
				, mnci.cart_acqs_scor 		CartAcqsScor
				, mnci.noti_notc_yn 		NotiNotcYn
				, mnci.coment_notc_yn 		ComentNotcYn
				, mnci.vist_tcnt 			VistTcnt
				, mnci.nrst_vistdt 			NrstVistdt
				, mnci.mmb_grd_ag_calc_yn 	MmbGrdAgCalcYn

				, mi.mmb_ntry_typ_cd 		MmbNtryTypCd
				, mi.mmb_st_cd 				MmbStCd
				, mi.mmb_no 				MmbNo
				, mi.nick 					Nick
				, mi.st_msg 				StMsg
				, mi.korn_nm 				KornNm
				, mi.eng_nm 				EngNm
				, mi.domfgr_dv_cd			DomfgrDvCd
				, mi.birthdt 				Birthdt
				, mi.gndr_cd 				GndrCd
				, mi.eml 					Eml
				, mi.lgn_pwd 				LgnPwd
				, mi.cphone_cnty_no 		CphoneCntyNo
				, mi.cphone_no 				CphoneNo
				, mi.ci 					Ci
				, mi.pin_no 				PinNo
				, mi.mmb_grd_cd 			MmbGrdCd
				, mi.prof_nft_crd_reg_id 	ProfNftCrdRegId
				, mi.act_info_rlse_yn 		ActInfoRlseYn
				, mi.sys_noti_notc_yn 		SysNotiNotcYn
				, mi.stk_notc_yn 			StkNotcYn
				, mi.sms_cphone_cert_day 	SmsCphoneCertDay
				, mi.sms_cphone_no 			SmsCphoneNo
				, mi.ntrydt 				Ntrydt
				, mi.wtddt 					Wtddt
				, mi.inactdt 				Inactdt
				, mi.gogl_otimp_reg_yn 		GoglOtimpRegYn
				, mi.gogl_otimp_ky 			GoglOtimpKy
				, mi.chg_gogl_otimp_ky 		ChgGoglOtimpKy
				, mi.cphone_sef_cert_yn 	CphoneSefCertYn
				, mi.cphone_sef_certdt 		CphoneSefCertdt
				, mi.lgn_err_tcnt 			LgnErrTcnt

				, micmg.cart_mmb_dv_cd 		CartMmbDvCd
				, micmg.cart_mmb_grd_no 	CartMmbGrdNo
				, micmg.cart_mmb_grd_nm 	CartMmbGrdNm
				, micmg.use_yn 				UseYn
				, micmg.base_auth_yn 		BaseAuthYn
				, micmg.auth_seq 			AuthSeq
				, micmg.nft_hold_qnt 		NftHoldQnt
				, micmg.scor 				Scor
				`).
		// 카르텔
		Table(`(select * from cart where cart_no = ?) c`, pCartNo).
		// 카르텔 투표 게시판
		Joins(`left join (select * from cart_vot_brd where cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, pCartVotBrdNo).
		// 멤버 가입 카르텔 정보
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 회원 정보
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, pMmbInfo.MmbNo).
		// 요청자의 카르텔 멤버 그룹
		Joins(`left join (select * from cart_mmb_grd where use_yn = ?) micmg
                    on micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
						and micmg.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY).
		// 요청자의 카르텔 투표 게시판 관리 권한 - 테이블에 해당 등급이 존재한다면 권한이 있는 것
		Joins(`left join cart_vot_brd_auth cvba
                   on cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id
						and cvba.cart_mmb_dv_cd = micmg.cart_mmb_dv_cd`)
	crdValid = crdValid.Find(&info).Order(`micmg.cart_mmb_dv_cd desc`)
	err = crdValid.Limit(1).Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210001, bcnmafiacommon.E002210001Caus, bcnmafiacommon.E002210001Msg).
			SetErr(err).
			Logs(info)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210003, bcnmafiacommon.E002210003Caus, bcnmafiacommon.E002210003Msg).
			SetErr(err).
			Logs(info)
		return
	}
	crdValid = nil

	_ = utility.RecastStruct(info, &cart)
	_ = utility.RecastStruct(info, &cartVotBrd)
	_ = utility.RecastStruct(info, &mmbNtryCartInfo)
	_ = utility.RecastStruct(info, &mmbInfo)
	_ = utility.RecastStruct(info, &cartMmbGrd)

	if len(cart.CartRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210022, bcnmafiacommon.E002210022Caus, bcnmafiacommon.E002210022Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(cartVotBrd.CartVotBrdRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210023, bcnmafiacommon.E002210023Caus, bcnmafiacommon.E002210023Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(mmbNtryCartInfo.CartRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210024, bcnmafiacommon.E002210024Caus, bcnmafiacommon.E002210024Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(mmbInfo.MmbRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210025, bcnmafiacommon.E002210025Caus, bcnmafiacommon.E002210025Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(cartMmbGrd.CartMmbGrdRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210026, bcnmafiacommon.E002210026Caus, bcnmafiacommon.E002210026Msg).
			SetErr(err).
			Logs(info)
		return
	}

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회 및 각 항목 체크
func getCartNVotBrdNNtryNBrdAuthWithCheckRead(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartBrdNo string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var enc *utility.ErrNCode

	cart, cartVotBrd, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getCartNVotBrdNNtryNBrdAuth(db, pMmbInfo, encNew, pCartNo, pCartBrdNo)
	if encNew.ErrCode() != nil {
		return
	}

	// 카르텔 상태에 따른 오류 확인
	if enc = getErrorMsgForCartSt(*pMmbInfo, cart.CartStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartSt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 투표 게시판 상태 확인
	if !IsSameString(cartVotBrd.CartVotBrdStCd, bcnmafiacart.CartVotBrdStUse) {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210002, bcnmafiacommon.E002210002Caus, bcnmafiacommon.E002210002Msg).
			Logs(cart)
		return
	}

	// 카르텔 가입 상태에 따른 오류 확인
	if mmbNtryCartInfo.Wtddt == nil {
		mmbNtryCartInfo.Wtddt = &sql.NullTime{Time: time.Time{}, Valid: true}
	}
	// 카르텔 가입 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtrySt(db, *pMmbInfo, *mmbNtryCartInfo.Wtddt, mmbNtryCartInfo.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartNtrySt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회 및 각 항목 체크와 개설자 체크
func getCartNVotBrdNNtryNBrdAuthWithCheckMaster(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartBrdNo string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var enc *utility.ErrNCode

	cart, cartVotBrd, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getCartNVotBrdNNtryNBrdAuth(db, pMmbInfo, encNew, pCartNo, pCartBrdNo)
	if encNew.ErrCode() != nil {
		return
	}

	// 카르텔 상태에 따른 오류 확인
	if enc = getErrorMsgForCartSt(*pMmbInfo, cart.CartStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNVotBrdNNtryNBrdAuthWithCheckMaster --> getErrorMsgForCartSt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 가입 상태에 따른 오류 확인
	if mmbNtryCartInfo.Wtddt == nil {
		mmbNtryCartInfo.Wtddt = &sql.NullTime{Time: time.Time{}, Valid: true}
	}
	// 카르텔 가입 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtrySt(db, *pMmbInfo, *mmbNtryCartInfo.Wtddt, mmbNtryCartInfo.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNVotBrdNNtryNBrdAuthWithCheckMaster --> getErrorMsgForCartNtrySt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 개설자 여부 확인
	if !IsSameString(cartMmbGrd.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) {
		encNew.SetTag("getCartNVotBrdNNtryNBrdAuthWithCheckMaster --> !IsSame(cartMmbGrd.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster)").
			SetErrCode(bcnmafiacommon.E002210006, bcnmafiacommon.E002210006Caus, bcnmafiacommon.E002210006Msg).
			Logfs("cartMmbGrd.CartMmbDvCd", cartMmbGrd.CartMmbDvCd)
		return
	}

	// 카르텔 투표 게시판 상태 확인
	if !IsSameString(cartVotBrd.CartVotBrdStCd, bcnmafiacart.CartVotBrdStUse) {
		encNew.SetTag("getCartNVotBrdNNtryNBrdAuthWithCheckMaster --> !IsSame(cartVotBrd.CartVotBrdStCd, bcnmafiacart.CartVotBrdStUse)").
			SetErrCode(bcnmafiacommon.E002210002, bcnmafiacommon.E002210002Caus, bcnmafiacommon.E002210002Msg).
			Logs(cart)
		return
	}

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회 및 각 항목 체크
func getCartNVotBrdNNtryNGrdNBrdAuthWithCheckBrdAuth(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartBrdNo string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {

	cart, cartVotBrd, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getCartNVotBrdNNtryNBrdAuth(db, pMmbInfo, encNew, pCartNo, pCartBrdNo)
	if encNew.ErrCode() != nil {
		return
	}

	if !IsEmptyString(cartMmbGrd.CartMmbDvCd) {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210005, bcnmafiacommon.E002210005Caus, bcnmafiacommon.E002210005Msg).
			Logs(cart)
	}

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회
func getVotNAuth(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo, pCartVotBrdNo, pCartVotNo string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, cartVot dbmlmafiacart.CartVot, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var (
		info     bmlmafiavtg.CartNVotBrdNNtryNBrdAuth
		crdValid *gorm.DB
		err      error
	)

	if encNew == nil {
		encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
		encNew.SetErr(errors.New("Error! enc is nil"))
		return
	}

	crdValid = db.Select(`
				c.cart_reg_id 				CartRegId
				, c.cart_no 				CartNo
				, c.cart_nm 				CartNm
				, c.cart_st_cd 				CartStCd
				, c.cart_credt 				CartCredt
				, c.cur_mmb_cnt 			CurMmbCnt
				, c.cart_destn 				CartDestn
				, c.cncrn_sphr_cd 			CncrnSphrCd
				, c.cart_lvl_cd 			CartLvlCd
				, c.ntry_apv_yn 			NtryApvYn
				, c.nft_crd_reg_id 			NftCrdRegId
				, c.cart_open_req_reg_id 	CartOpenReqRegId
				, c.sscrp_plan_comm_rt 		SscrpPlanCommRt
				, c.pint_wdrw_comm_rt 		PintWdrwCommRt

				, cvb.cart_vot_brd_reg_id	CartVotBrdRegId
				, cvb.cart_vot_brd_no		CartVotBrdNo
				, cvb.brd_nm				BrdNm
				, cvb.cart_vot_brd_st_cd	CartVotBrdStCd
				, cvb.rlse_yn				RlseYn
				, cvb.srt_seq				SrtSeq

				, cv.cart_vot_reg_id 		CartVotRegId
				, cv.cart_vot_no			CartVotNo
				, cv.vot_title				VotTitle
				, cv.vot_ctt				VotCtt
				, cv.vot_strdt				VotStrdt
				, cv.vot_enddt				VotEnddt
				, cv.cart_vot_st_cd			CartVotStCd
				, cv.vot_ptcn_cnt			VotPtcnCnt
				, cv.plrty_cho_yn			PlrtyChoYn
				, cv.coment_wrtg_yn			ComentWrtgYn
				, cv.annym_vot_yn			AnnymVotYn
				, cv.vot_prtprt_mark_cd		VotPrtprtMarkCd

				, mnci.mmb_reg_id 			MmbRegId
				, mnci.cart_mmb_grd_reg_id 	CartMmbGrdRegId
				, mnci.cart_ntry_st_cd 		CartNtryStCd
				, mnci.ntry_reqdt 			NtryReqdt
				, mnci.ntry_aprdt 			NtryAprdt
				, mnci.stop_strdt 			StopStrdt
				, mnci.stop_enddt 			StopEnddt
				, mnci.stop_reledt 			StopReledt
				, mnci.wtddt 				CartWtddt
				, mnci.cart_acqs_scor 		CartAcqsScor
				, mnci.noti_notc_yn 		NotiNotcYn
				, mnci.coment_notc_yn 		ComentNotcYn
				, mnci.vist_tcnt 			VistTcnt
				, mnci.nrst_vistdt 			NrstVistdt
				, mnci.mmb_grd_ag_calc_yn 	MmbGrdAgCalcYn

				, mi.mmb_ntry_typ_cd 		MmbNtryTypCd
				, mi.mmb_st_cd 				MmbStCd
				, mi.mmb_no 				MmbNo
				, mi.nick 					Nick
				, mi.st_msg 				StMsg
				, mi.korn_nm 				KornNm
				, mi.eng_nm 				EngNm
				, mi.domfgr_dv_cd			DomfgrDvCd
				, mi.birthdt 				Birthdt
				, mi.gndr_cd 				GndrCd
				, mi.eml 					Eml
				, mi.lgn_pwd 				LgnPwd
				, mi.cphone_cnty_no 		CphoneCntyNo
				, mi.cphone_no 				CphoneNo
				, mi.ci 					Ci
				, mi.pin_no 				PinNo
				, mi.mmb_grd_cd 			MmbGrdCd
				, mi.prof_nft_crd_reg_id 	ProfNftCrdRegId
				, mi.act_info_rlse_yn 		ActInfoRlseYn
				, mi.sys_noti_notc_yn 		SysNotiNotcYn
				, mi.stk_notc_yn 			StkNotcYn
				, mi.sms_cphone_cert_day 	SmsCphoneCertDay
				, mi.sms_cphone_no 			SmsCphoneNo
				, mi.ntrydt 				Ntrydt
				, mi.wtddt 					Wtddt
				, mi.inactdt 				Inactdt
				, mi.gogl_otimp_reg_yn 		GoglOtimpRegYn
				, mi.gogl_otimp_ky 			GoglOtimpKy
				, mi.chg_gogl_otimp_ky 		ChgGoglOtimpKy
				, mi.cphone_sef_cert_yn 	CphoneSefCertYn
				, mi.cphone_sef_certdt 		CphoneSefCertdt
				, mi.lgn_err_tcnt 			LgnErrTcnt

				, micmg.cart_mmb_dv_cd 		CartMmbDvCd
				, micmg.cart_mmb_grd_no 	CartMmbGrdNo
				, micmg.cart_mmb_grd_nm 	CartMmbGrdNm
				, micmg.use_yn 				UseYn
				, micmg.base_auth_yn 		BaseAuthYn
				, micmg.auth_seq 			AuthSeq
				, micmg.nft_hold_qnt 		NftHoldQnt
				, micmg.scor 				Scor
				`).
		// 카르텔
		Table(`(select * from cart where cart_no = ?) c`, pCartNo).
		// 카르텔 투표 게시판
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, pCartVotBrdNo).
		// 멤버 가입 카르텔 정보
		Joins(`left join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 회원 정보
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, pMmbInfo.MmbNo).
		// 요청자의 카르텔 멤버 그룹
		Joins(`left join (select * from cart_mmb_grd where use_yn = ?) micmg
                    on micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
						and micmg.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY).
		// 요청자의 카르텔 투표 게시판 관리 권한 - 테이블에 해당 등급이 존재한다면 권한이 있는 것
		Joins(`left join cart_vot_brd_auth cvba
                   on cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id
						and cvba.cart_mmb_dv_cd = micmg.cart_mmb_dv_cd`).
		Joins(`inner join (select * from cart_vot where cart_vot_no = ?) cv
					on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, pCartVotNo)
	crdValid = crdValid.Find(&info).Order(`micmg.cart_mmb_dv_cd desc`)
	err = crdValid.Limit(1).Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210001, bcnmafiacommon.E002210001Caus, bcnmafiacommon.E002210001Msg).
			SetErr(err).
			Logs(info)
		return
	}
	crdValid = nil

	_ = utility.RecastStruct(info, &cart)
	_ = utility.RecastStruct(info, &cartVotBrd)
	_ = utility.RecastStruct(info, &cartVot)
	_ = utility.RecastStruct(info, &mmbNtryCartInfo)
	_ = utility.RecastStruct(info, &mmbInfo)
	_ = utility.RecastStruct(info, &cartMmbGrd)

	if len(cart.CartRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210022, bcnmafiacommon.E002210022Caus, bcnmafiacommon.E002210022Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(cartVotBrd.CartVotBrdRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210023, bcnmafiacommon.E002210023Caus, bcnmafiacommon.E002210023Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(cartVot.CartVotRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210027, bcnmafiacommon.E002210027Caus, bcnmafiacommon.E002210027Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if IsSameString(cartVot.CartVotStCd, "삭제코드") {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210028, bcnmafiacommon.E002210028Caus, bcnmafiacommon.E002210028Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(mmbNtryCartInfo.CartRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210024, bcnmafiacommon.E002210024Caus, bcnmafiacommon.E002210024Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(mmbInfo.MmbRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210025, bcnmafiacommon.E002210025Caus, bcnmafiacommon.E002210025Msg).
			SetErr(err).
			Logs(info)
		return
	}

	if len(cartMmbGrd.CartMmbGrdRegId) < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210026, bcnmafiacommon.E002210026Caus, bcnmafiacommon.E002210026Msg).
			SetErr(err).
			Logs(info)
		return
	}

	return
}

// getVotNAuthWithCheckDefault 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회
func getVotNAuthWithCheckDefault(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo, pCartVotBrdNo, pCartVotNo string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, cartVot dbmlmafiacart.CartVot, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {

	var enc *utility.ErrNCode

	cart, cartVotBrd, cartVot, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getVotNAuth(db, pMmbInfo, encNew, pCartNo, pCartVotBrdNo, pCartVotNo)

	// 회원가입 상태 확인
	if enc = checkSignUpStepV110(db, pMmbInfo.MmbStCd, bcnmafiamem.MmbStJoined, pMmbInfo.Wtddt.Time, *pMmbInfo); enc != nil {
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 상태에 따른 오류 확인
	if enc = getErrorMsgForCartSt(*pMmbInfo, cart.CartStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNVotBrdNNtryNBrdAuthWithCheckMaster --> getErrorMsgForCartSt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 가입 상태에 따른 오류 확인
	if mmbNtryCartInfo.Wtddt == nil {
		mmbNtryCartInfo.Wtddt = &sql.NullTime{Time: time.Time{}, Valid: true}
	}
	enc = getErrorMsgForCartNtrySt(db, *pMmbInfo, *mmbNtryCartInfo.Wtddt, mmbNtryCartInfo.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNVotBrdNNtryNBrdAuthWithCheckMaster --> getErrorMsgForCartNtrySt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 투표 게시판 상태 확인
	if !IsSameString(cartVotBrd.CartVotBrdStCd, bcnmafiacart.CartVotBrdStUse) {
		encNew.SetTag("getCartNVotBrdNNtryNBrdAuthWithCheckMaster --> !IsSame(cartVotBrd.CartVotBrdStCd, bcnmafiacart.CartVotBrdStUse)").
			SetErrCode(bcnmafiacommon.E002210002, bcnmafiacommon.E002210002Caus, bcnmafiacommon.E002210002Msg).
			Logs(cart)
		return
	}

	return
}

// getVotNAuthWithCheckOpenVot 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회. 비공개 게시판인 경우 비회원은 오류
func getVotNAuthWithCheckOpenVot(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo, pCartVotBrdNo, pCartVotNo string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, cartVot dbmlmafiacart.CartVot, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {

	cart, cartVotBrd, cartVot, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getVotNAuthWithCheckDefault(db, pMmbInfo, encNew, pCartNo, pCartVotBrdNo, pCartVotNo)

	if IsEmptyString(cartVot.CartVotRegId) {
		encNew.SetTag("getVotNAuthWithCheckVotSt --> IsEmptyString(cartVot.CartVotRegId)").
			SetErrCode(bcnmafiacommon.E002230002, bcnmafiacommon.E002230002Caus, bcnmafiacommon.E002230002Msg).
			Logfs("cartVot", cartVot)
		return
	}

	// 비공개 게시판인 경우 비회원은 오류
	if IsSameString(cartVotBrd.RlseYn, bcnmafiacart.FlagN) && len(mmbNtryCartInfo.MmbRegId) < 1 {
		encNew.SetTag("getVotNAuthWithCheckVotSt --> IsSame(cartVotBrd.RlseYn, bcnmafiacart.FlagN) && len(mmbNtryCartInfo.MmbRegId) < 1").
			SetErrCode(bcnmafiacommon.E002230018, bcnmafiacommon.E002230018Caus, bcnmafiacommon.E002230018Msg).
			Logfs("cartVotBrd", cartVotBrd, "mmbNtryCartInfo", mmbNtryCartInfo)
		return
	}

	return
}

// getVotNAuthWithCheckVotSt 투표를 조회할껀데, 상태에 따른 메시지. 임시저장, 예약(게시전), 진행중(게시됨), 종료
// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회
func getVotNAuthWithCheckVotSt(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo, pCartVotBrdNo, pCartVotNo string, pRequiredCartVotStCds []string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, cartVot dbmlmafiacart.CartVot, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {

	cart, cartVotBrd, cartVot, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getVotNAuthWithCheckOpenVot(db, pMmbInfo, encNew, pCartNo, pCartVotBrdNo, pCartVotNo)

	if !utility.StringInSlice(pRequiredCartVotStCds, cartVot.CartVotStCd) {
		// 투표 상태에 따른 오류
		switch cartVot.CartVotStCd {
		// 임시 저장
		case bcnmafiacart.CartVotStTmpSv:
			encNew.SetTag("getVotNAuthWithCheckVotSt --> !IsSame(cartVot.CartVotStCd, bcnmafiacart.CartVotStTmpSv)").
				SetErrCode(bcnmafiacommon.E002230003, bcnmafiacommon.E002230003Caus, bcnmafiacommon.E002230003Msg).
				Logfs("cartVot", cartVot)
			return
		// 투표 진행중
		case bcnmafiacart.CartVotStIng:
			// 진행중 투표는 후처리
		// 투표 숨김
		case bcnmafiacart.CartVotStHidden:
			encNew.SetTag("getVotNAuthWithCheckVotSt --> !IsSame(cartVot.CartVotStCd, bcnmafiacart.CartVotStTmpSv)").
				SetErrCode(bcnmafiacommon.E002230005, bcnmafiacommon.E002230005Caus, bcnmafiacommon.E002230005Msg).
				Logfs("cartVot", cartVot)
			return
		// 투표 삭제
		case bcnmafiacart.CartVotStDelete:
			encNew.SetTag("getVotNAuthWithCheckVotSt --> !IsSame(cartVot.CartVotStCd, bcnmafiacart.CartVotStTmpSv)").
				SetErrCode(bcnmafiacommon.E002230025, bcnmafiacommon.E002230025Caus, bcnmafiacommon.E002230025Msg).
				Logfs("cartVot", cartVot)
			return
		// 투표 종료
		case bcnmafiacart.CartVotStEnd:
			// 종료된 투표는 후처리
		}
	}

	return
}

// 투표 기간(시작 종료시간)에 따른 현재 투표 상태 가져오기
func getVoteStatusByVotingPeriod(encNew *utility.ErrNCode, pCurdt time.Time, pVotStrdt, pVotEnddt sql.NullTime) {
	// 현재시간이 시작시간과 비교시 작으면 전
	if utility.CompareDates(pCurdt, pVotStrdt.Time) == -1 {
		encNew.SetTag("getVotNAuthWithCheckVotSt --> utility.CompareDates(srvrTime, cartVot.VotStrdt) == -1").
			SetErrCode(bcnmafiacommon.E002230005, bcnmafiacommon.E002230005Caus, bcnmafiacommon.E002230005Msg).
			Logfs("pCurdt", pCurdt, "pVotStrdt", pVotStrdt, "pVotEnddt", pVotEnddt)
		return
	}

	// 현재시간이 투표종료시간보다 크면 후
	if utility.CompareDates(pCurdt, pVotEnddt.Time) == 1 {
		encNew.SetTag("getVotNAuthWithCheckVotSt --> utility.CompareDates(srvrTime, cartVot.VotEnddt) == 1").
			SetErrCode(bcnmafiacommon.E002230006, bcnmafiacommon.E002230006Caus, bcnmafiacommon.E002230006Msg).
			Logfs("pCurdt", pCurdt, "pVotStrdt", pVotStrdt, "pVotEnddt", pVotEnddt)
		return
	}

	// 그 이외에는 투표 진행중으로 투표 참여가능함
	encNew.SetTag("getVotNAuthWithCheckVotSt --> !(utility.CompareDates(pCurdt, pVotStrdt) == -1 && utility.CompareDates(pCurdt, pVotEnddt) == 1)").
		SetErrCode(bcnmafiacommon.E002230007, bcnmafiacommon.E002230007Caus, bcnmafiacommon.E002230007Msg).
		Logfs("pCurdt", pCurdt, "pVotStrdt", pVotStrdt, "pVotEnddt", pVotEnddt)
	return
}

// CartVotBrdListInq : VTG-01-001 카르텔 투표 게시판 목록 조회
// @Summary :
// @Description :
func CartVotBrdListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdListInqReq) (
	reply bmlmafiavtg.CartVotBrdListInqReply, yn bool, errCd string, errMsg string) {
	var (
		myDbmlCart            dbmlmafiacart.Cart
		myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd

		cartVotBrd  dbmlmafiacart.CartVotBrd
		cartVotBrds []dbmlmafiacart.CartVotBrd

		list      []bmlmafiavtg.MmbGrdCdNCartVotBrdList
		brdRlseYn string

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 투표 게시판 조회 권한을 확인
	myDbmlCart, myDbmlMmbNtryCartInfo, _, _ = getCartNNtryNMmbGrdWithCheckRead(db, pMmbInfo, encNew, pRequest.CartNo)
	// 맴버가 아니어도 공개게시판 조회 가능함
	//if encNew.ErrCode() != nil {
	//	return reply, false, encNew.Code(), encNew.Msg()
	//}

	//encNew.Loggingf("CartVotBrdReg --> getCartNNtryNMmbGrdWithCheckMaster()", "myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo, "mmbInfo", mmbInfo, "myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 비회원은 비공개인 투표는 볼 수 없음
	if len(myDbmlMmbNtryCartInfo.MmbRegId) < 1 {
		brdRlseYn = bcnmafiacart.FlagY
	} else {
		brdRlseYn = "%%"
	}

	crdValid = db.Select(`cvb.cart_vot_brd_no                                 BrdNo
							 , cvb.brd_nm                                           BrdNm
							 , cvb.srt_seq                                          BrdSrtSeq
							 , if(isnull(nullif(cvba.cart_mmb_dv_cd, '')), ?, ?) 	AdminAuthSettpYn
							 , cvb.rlse_yn                                          VotRlseSettpYn
							 , micmg.cart_mmb_dv_cd                                 MmbGrdCd
							 , micmg.cart_mmb_grd_no
							 , micmg.cart_mmb_grd_nm`,
		// 관리자 권한 설정 여부
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and rlse_yn like ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, brdRlseYn).
		// 요청자의 가입 카르텔 정보
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 요청자 회원정보
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
		// 카르텔 멤버 등급 : 사용중
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                    on micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 요청자 카르텔 멤버 등급 : 사용중, 운영자
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ? and cart_mmb_dv_cd = ?) admcmg
                    on admcmg.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY, bcnmafiacart.CartMmbDvAdmin).
		// 카르텔 투표 게시판 권한 : 투표게시판의 관리 권한 여부 확인
		Joins(`left join cart_vot_brd_auth cvba
					on cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id and cvba.cart_mmb_dv_cd = admcmg.cart_mmb_dv_cd`).
		Order(`cvb.srt_seq`)
	// 공개 설정에 따라서 사용자에게 나와야되니
	if len(pRequest.VotRlseSettpYn) > 0 {
		crdValid = crdValid.Where(`cvb.rlse_yn = ?`, pRequest.VotRlseSettpYn)
	}
	crdValid = crdValid.Find(&list)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210001, bcnmafiacommon.E002210001Caus, bcnmafiacommon.E002210001Msg).
			SetErr(err).
			Logs(cartVotBrd, cartVotBrds)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	if len(list) > 0 {
		reply.MmbGrdCd = list[0].MmbGrdCd
	}

	if len(list) < 1 || list == nil {
		list = make([]bmlmafiavtg.MmbGrdCdNCartVotBrdList, 0)
	}

	_ = utility.RecastStruct(list, &reply.CartVotBrdList)

	return reply, true, "", ""
}

// CartVotBrdReg : VTG-01-002 카르텔 투표 게시판 등록
// @Summary :
// @Description :
func CartVotBrdReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdRegReq) (
	reply bmlmafiavtg.CartVotBrdRegReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart dbmlmafiacart.Cart
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd

		cartVotBrd      dbmlmafiacart.CartVotBrd
		cartVotBrds     []dbmlmafiacart.CartVotBrd
		cartVotBrdAuth  dbmlmafiacart.CartVotBrdAuth
		cartVotBrdAuths []dbmlmafiacart.CartVotBrdAuth

		srvrTime time.Time
		brdCnt   int64

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error

		tx    *gorm.DB
		txErr error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 개설자 여부 확인
	myDbmlCart, _, _, _ = getCartNNtryNMmbGrdWithCheckMaster(db, pMmbInfo, encNew, pRequest.CartNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	//encNew.Loggingf("CartVotBrdReg --> getCartNNtryNMmbGrdWithCheckMaster()", "myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo, "mmbInfo", mmbInfo, "myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 카르텔 투표 게시판 목록 조회
	cartVotBrd.CartRegId = myDbmlCart.CartRegId
	cartVotBrd.CartVotBrdStCd = bcnmafiacart.CartVotBrdStUse
	crdValid = db.Find(&cartVotBrds, cartVotBrd)
	err = crdValid.Count(&brdCnt).Error
	crdValid = nil
	if err != nil {
		encNew.SetTag("CartVotBrdReg --> Count(&brdCnt)").
			SetErrCode(bcnmafiacommon.E002210005, bcnmafiacommon.E002210005Caus, bcnmafiacommon.E002210005Msg).
			SetErr(err).
			Logfs("cartVotBrd", cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 투표 게시판 정보
	cartVotBrd.CartVotBrdRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdCartVotBrd, bcnmafiacart.SuffixRegIdCartVotBrd)
	cartVotBrd.CartRegId = myDbmlCart.CartRegId
	cartVotBrd.CartVotBrdNo = utility.MakeBizNumber(bcnmafiacart.PrefixCartVotBrd, bcnmafiacart.SuffixNo17)
	cartVotBrd.BrdNm = pRequest.CartVotBrdNm
	cartVotBrd.CartVotBrdStCd = bcnmafiacart.CartVotBrdStUse
	cartVotBrd.RlseYn = pRequest.VotRlseSettpYn
	cartVotBrd.SrtSeq = brdCnt + 1
	cartVotBrd.Regdt = srvrTime
	cartVotBrd.Regr = pMmbInfo.MmbRegId

	// 투표 게시판 개설자 권한
	cartVotBrdAuth.CartVotBrdRegId = cartVotBrd.CartVotBrdRegId
	cartVotBrdAuth.CartMmbDvCd = bcnmafiacart.CartMmbDvMaster
	cartVotBrdAuth.Regdt = srvrTime
	cartVotBrdAuth.Regr = pMmbInfo.MmbRegId
	cartVotBrdAuths = append(cartVotBrdAuths, cartVotBrdAuth)
	// 투표 게시판 운영자 권한
	if IsSameString(pRequest.AdminAuthSettpYn, bcnmafiacart.FlagY) {
		cartVotBrdAuth.CartMmbDvCd = bcnmafiacart.CartMmbDvAdmin
		cartVotBrdAuths = append(cartVotBrdAuths, cartVotBrdAuth)
	}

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

	// 카르텔 투표 게시판 등록
	crdValid = tx.Create(&cartVotBrd)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdReg --> Create(&cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210008, bcnmafiacommon.E002210008Caus, bcnmafiacommon.E002210008Msg).
			SetErr(err).
			Logs(cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotBrdReg --> Create(&cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210009, bcnmafiacommon.E002210009Caus, bcnmafiacommon.E002210009Msg).
			Logs(cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 카르텔 투표 게시판 권한 등록
	crdValid = tx.Create(&cartVotBrdAuths)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdReg --> Create(&cartVotBrdAuths)").
			SetErrCode(bcnmafiacommon.E002210010, bcnmafiacommon.E002210010Caus, bcnmafiacommon.E002210010Msg).
			SetErr(err).
			Logs(cartVotBrdAuths)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < int64(len(cartVotBrdAuths)) {
		encNew.SetTag("CartVotBrdReg --> Create(&cartVotBrdAuths)").
			SetErrCode(bcnmafiacommon.E002210011, bcnmafiacommon.E002210011Caus, bcnmafiacommon.E002210011Msg).
			Logs(cartVotBrdAuths)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	reply.BrdNo = cartVotBrd.CartVotBrdNo

	return reply, true, "", ""
}

// CartVotBrdChg : VTG-01-003 카르텔 투표 게시판 수정
// @Summary :
// @Description :
func CartVotBrdChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdChgReq) (
	reply bmlmafiavtg.CartVotBrdChgReply, yn bool, errCd string, errMsg string) {

	var (
		//myDbmlCart            dbmlmafiacart.Cart
		myDbmlCartVotBrd dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd

		cartVotBrd     dbmlmafiacart.CartVotBrd
		cartVotBrdAuth dbmlmafiacart.CartVotBrdAuth

		srvrTime    time.Time
		isAuthAdmin bool // 운영자 관리 권한 여부

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error

		tx    *gorm.DB
		txErr error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 개설자 여부 확인
	_, myDbmlCartVotBrd, _, _, _ = getCartNVotBrdNNtryNBrdAuthWithCheckMaster(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	//encNew.Loggingf("CartVotBrdChg --> getCartNVotBrdNNtryNBrdAuthWithCheckMaster()", "myDbmlCart", myDbmlCart, "myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo, "mmbInfo", mmbInfo, "myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	cartVotBrd = myDbmlCartVotBrd

	// 카르텔 투표 게시판의 운영자 등급 권한 조회 - 조회되지 않으면 운영자 권한이 없는 것임
	cartVotBrdAuth.CartVotBrdRegId = cartVotBrd.CartVotBrdRegId
	cartVotBrdAuth.CartMmbDvCd = bcnmafiacart.CartMmbDvAdmin
	crdValid = db.Find(&cartVotBrdAuth)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdChg --> Find(&cartVotBrdAuth)").
			SetErrCode(bcnmafiacommon.E002210014, bcnmafiacommon.E002210014Caus, bcnmafiacommon.E002210014Msg).
			SetErr(err).
			Logfs("cartVotBrdAuth", cartVotBrdAuth)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 조회된 것이 있다라면 관리 운영자 권한이 있음
	if crdValid.RowsAffected > 0 {
		isAuthAdmin = true
	}
	crdValid = nil

	// 카르텔 투표 게시판 정보 변경 여부 확인 - 동일하면 더이상 처리하지 않고 오류 반환
	if IsSameString(cartVotBrd.BrdNm, pRequest.CartVotBrdNm) && IsSameString(cartVotBrd.RlseYn, pRequest.VotRlseSettpYn) {
		encNew.SetTag("CartVotBrdChg --> Find(&cartVotBrdAuth)").
			SetErrCode(bcnmafiacommon.E002210021, bcnmafiacommon.E002210021Caus, bcnmafiacommon.E002210021Msg).
			Logfs("cartVotBrd", cartVotBrd, "pRequest", pRequest)
		return reply, false, encNew.Code(), encNew.Msg()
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

	// 투표 게시판 정보 update
	cartVotBrd.BrdNm = pRequest.CartVotBrdNm
	cartVotBrd.RlseYn = pRequest.VotRlseSettpYn
	cartVotBrd.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartVotBrd.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Updates(&cartVotBrd)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdChg --> Updates(&cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210012, bcnmafiacommon.E002210012Caus, bcnmafiacommon.E002210012Msg).
			SetErr(err).
			Logfs("cartVotBrd", cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotBrdChg --> Updates(&cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210013, bcnmafiacommon.E002210013Caus, bcnmafiacommon.E002210013Msg).
			Logs(cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 요청정보에 운영자 관리 권한 허용일 경우
	if IsSameString(pRequest.AdminAuthSettpYn, bcnmafiacart.FlagY) {
		// 현재 운영자 관리 권한이 없는 경우에 관리 권한 추가
		if !isAuthAdmin {
			// 투표 게시판 개설자 권한
			cartVotBrdAuth.CartVotBrdRegId = cartVotBrd.CartVotBrdRegId
			cartVotBrdAuth.CartMmbDvCd = bcnmafiacart.CartMmbDvAdmin
			cartVotBrdAuth.Regdt = srvrTime
			cartVotBrdAuth.Regr = pMmbInfo.MmbRegId

			// 카르텔 투표 게시판 운영자 권한 등록
			crdValid = tx.Create(&cartVotBrdAuth)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("CartVotBrdChg --> Create(&cartVotBrdAuth)").
					SetErrCode(bcnmafiacommon.E002210015, bcnmafiacommon.E002210015Caus, bcnmafiacommon.E002210015Msg).
					SetErr(err).
					Logs(cartVotBrdAuth)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("CartVotBrdChg --> Create(&cartVotBrdAuth)").
					SetErrCode(bcnmafiacommon.E002210016, bcnmafiacommon.E002210016Caus, bcnmafiacommon.E002210016Msg).
					Logs(cartVotBrdAuth)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			crdValid = nil
		}
	} else {
		// 위에 조회해 놓은
		// 현재 운영자 관리 권한이 있는 경우 관리 권한 삭제
		if isAuthAdmin {
			crdValid = tx.Delete(&cartVotBrdAuth)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("CartVotBrdChg --> Delete(&cartVotBrdAuth)").
					SetErrCode(bcnmafiacommon.E002210017, bcnmafiacommon.E002210017Caus, bcnmafiacommon.E002210017Msg).
					SetErr(err).
					Logs(cartVotBrdAuth)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("CartVotBrdChg --> Delete(&cartVotBrdAuth)").
					SetErrCode(bcnmafiacommon.E002210018, bcnmafiacommon.E002210018Caus, bcnmafiacommon.E002210018Msg).
					Logs(cartVotBrdAuth)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			crdValid = nil
		}
	}

	return reply, true, "", ""
}

// CartVotBrdDel : VTG-01-004 카르텔 투표 게시판 삭제
// @Summary :
// @Description :
func CartVotBrdDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdDelReq) (
	reply bmlmafiavtg.CartVotBrdDelReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart       dbmlmafiacart.Cart
		myDbmlCartVotBrd dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd

		cartVotBrd        dbmlmafiacart.CartVotBrd
		cartVotBrds       []dbmlmafiacart.CartVotBrd
		cartVotUpdateBrds []dbmlmafiacart.CartVotBrd

		srvrTime time.Time

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
		seq      int64 = 1

		tx    *gorm.DB
		txErr error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 개설자 여부 확인
	myDbmlCart, myDbmlCartVotBrd, _, _, _ = getCartNVotBrdNNtryNBrdAuthWithCheckMaster(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	//encNew.Loggingf("CartVotBrdDel --> getCartNVotBrdNNtryNBrdAuthWithCheckMaster()", "myDbmlCart", myDbmlCart, "myDbmlCartVotBrd", myDbmlCartVotBrd, "myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo, "mmbInfo", mmbInfo, "myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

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
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 해당 게시판 상태코드 변경
	cartVotBrd.CartRegId = myDbmlCart.CartRegId
	cartVotBrd.CartVotBrdRegId = myDbmlCartVotBrd.CartVotBrdRegId
	cartVotBrd.SrtSeq = -1
	cartVotBrd.CartVotBrdStCd = bcnmafiacart.CartVotBrdStUnused
	crdValid = tx.Updates(&cartVotBrd)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdDel --> Updates(&cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210019, bcnmafiacommon.E002210019Caus, bcnmafiacommon.E002210019Msg).
			SetErr(err).
			Logs(cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotBrdDel --> Updates(&cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210020, bcnmafiacommon.E002210020Caus, bcnmafiacommon.E002210020Msg).
			Logs(cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 카르텔 투표 게시판 목록 조회
	cartVotBrd.InitCartVotBrd()
	cartVotBrd.CartRegId = myDbmlCart.CartRegId
	cartVotBrd.CartVotBrdStCd = bcnmafiacart.CartVotBrdStUse
	crdValid = tx.Find(&cartVotBrds, cartVotBrd)
	// 정렬순번 순으로 정렬
	err = crdValid.Order(`srt_seq asc`).Error
	if err != nil {
		encNew.SetTag("CartVotBrdDel --> Find(&cartVotBrds, cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210005, bcnmafiacommon.E002210005Caus, bcnmafiacommon.E002210005Msg).
			SetErr(err).
			Logfs("cartVotBrd", cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotBrdDel --> Find(&cartVotBrds, cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210007, bcnmafiacommon.E002210007Caus, bcnmafiacommon.E002210007Msg).
			Logfs("cartVotBrd", cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 게시판 정렬 순번 변경
	for _, brd := range cartVotBrds {
		if !IsSameString(pRequest.CartVotBrdNo, brd.CartVotBrdNo) {
			brd.SrtSeq = seq
			brd.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
			brd.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
			cartVotUpdateBrds = append(cartVotUpdateBrds, brd)
			seq = seq + 1
		}
	}

	crdValid = tx.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&cartVotUpdateBrds)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdDel --> Delete(&cartVotUpdateBrds)").
			SetErrCode(bcnmafiacommon.E002210012, bcnmafiacommon.E002210012Caus, bcnmafiacommon.E002210012Msg).
			SetErr(err).
			Logfs("cartVotUpdateBrds", cartVotUpdateBrds)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < int64(len(cartVotUpdateBrds)) {
		encNew.SetTag("CartVotBrdDel --> Delete(&cartVotUpdateBrds)").
			SetErrCode(bcnmafiacommon.E002210013, bcnmafiacommon.E002210013Caus, bcnmafiacommon.E002210013Msg).
			Logfs("cartVotUpdateBrds", cartVotUpdateBrds)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// CartVotBrdListChg : VTG-01-005 카르텔 투표 게시판 목록 변경
// @Summary :
// @Description :
func CartVotBrdListChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdListChgReq) (
	reply bmlmafiavtg.CartVotBrdListChgReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart dbmlmafiacart.Cart
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		myDbmlCartMmbGrd dbmlmafiacart.CartMmbGrd

		cartVotBrd        dbmlmafiacart.CartVotBrd
		cartVotBrds       []dbmlmafiacart.CartVotBrd
		cartVotUpdateBrds []dbmlmafiacart.CartVotBrd
		cartVotDeleteBrds []dbmlmafiacart.CartVotBrd

		cartVotBrdList []bmlmafiavtg.CartVotBrdList4CartVotBrdListChgReply

		srvrTime time.Time

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error

		tx    *gorm.DB
		txErr error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 개설자 여부 확인
	myDbmlCart, _, _, myDbmlCartMmbGrd = getCartNNtryNMmbGrdWithCheckMaster(db, pMmbInfo, encNew, pRequest.CartNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	//encNew.Loggingf("CartVotBrdListChg --> getCartNNtryNMmbGrdWithCheckMaster()", "myDbmlCart", myDbmlCart, "myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo, "mmbInfo", mmbInfo, "myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 카르텔 투표 게시판 목록 조회
	cartVotBrd.CartRegId = myDbmlCart.CartRegId
	cartVotBrd.CartVotBrdStCd = bcnmafiacart.CartVotBrdStUse
	crdValid = db.Find(&cartVotBrds, cartVotBrd)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdListChg --> Find(&cartVotBrds, cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210005, bcnmafiacommon.E002210005Caus, bcnmafiacommon.E002210005Msg).
			SetErr(err).
			Logfs("cartVotBrd", cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotBrdListChg --> Find(&cartVotBrds, cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210007, bcnmafiacommon.E002210007Caus, bcnmafiacommon.E002210007Msg).
			Logfs("cartVotBrd", cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 조회한 카르텔 투표 게시판 목록 기준으로
	for _, brd := range cartVotBrds {
		// 요청정보의 삭제 게시판 목록에 따라
		for _, brdNo := range pRequest.CartVotDelBrdNoList {
			// 게시판 번호가 동일할 경우 삭제 목록에 추가
			if IsSameString(brd.CartVotBrdNo, brdNo) {
				brd.SrtSeq = -1
				brd.CartVotBrdStCd = bcnmafiacart.CartVotBrdStUnused
				cartVotBrd.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
				cartVotBrd.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
				cartVotDeleteBrds = append(cartVotDeleteBrds, brd)
			}
		}
		// 요청정보의 수정할 게시판 목록에 따라
		for _, updateBrd := range pRequest.CartVotBrdList {
			// 게시판 번호가 동일할 경우 수정 목록에 추가
			if IsSameString(brd.CartVotBrdNo, updateBrd.BrdNo) {
				brd.SrtSeq = updateBrd.BrdSrtSeq
				cartVotBrd.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
				cartVotBrd.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
				cartVotUpdateBrds = append(cartVotUpdateBrds, brd)
			}
		}
	}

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
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	if len(cartVotDeleteBrds) > 0 {
		// 삭제할 게시판 업데이트
		crdValid = tx.Clauses(clause.OnConflict{
			UpdateAll: true,
		}).Create(&cartVotDeleteBrds)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("CartVotBrdListChg --> Create(&cartVotDeleteBrds)").
				SetErrCode(bcnmafiacommon.E002210019, bcnmafiacommon.E002210019Caus, bcnmafiacommon.E002210019Msg).
				SetErr(err).
				Logfs("cartVotDeleteBrds", cartVotDeleteBrds)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < int64(len(cartVotDeleteBrds)) {
			encNew.SetTag("CartVotBrdListChg --> Create(&cartVotDeleteBrds)").
				SetErrCode(bcnmafiacommon.E002210020, bcnmafiacommon.E002210020Caus, bcnmafiacommon.E002210020Msg).
				Logfs("cartVotDeleteBrds", cartVotDeleteBrds)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	// 순번 변경할 게시판 업데이트
	crdValid = tx.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&cartVotUpdateBrds)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdListChg --> Create(&cartVotUpdateBrds)").
			SetErrCode(bcnmafiacommon.E002210012, bcnmafiacommon.E002210012Caus, bcnmafiacommon.E002210012Msg).
			SetErr(err).
			Logfs("cartVotUpdateBrds", cartVotUpdateBrds)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected == 0 {
		encNew.SetTag("CartVotBrdListChg --> Create(&cartVotUpdateBrds)").
			Loggingf(bcnmafiacommon.E002210013, bcnmafiacommon.E002210013Caus, bcnmafiacommon.E002210013Msg, "cartVotUpdateBrds", cartVotUpdateBrds)
	}
	crdValid = nil

	reply.RqsrCartMmbGrdCd = myDbmlCartMmbGrd.CartMmbDvCd

	// 트랜잭션 커밋 - 하단 처리를 위해 변경값을 미리 적용 후 조회하게 함
	if err := tx.Commit().Error; err != nil {
		encNew.SetTag("CartVotBrdListChg --> Error committing transaction").
			SetErrCode(bcnmafiacommon.E002219999, bcnmafiacommon.E002219999Caus, bcnmafiacommon.E002219999Msg).
			SetErr(err).
			Logfs("cartVotUpdateBrds", cartVotUpdateBrds)
		return
	}

	// 카르텔 투표 게시판 목록 조회
	crdValid = db.Select(`cvb.cart_vot_brd_no                                  BrdNo
							 , cvb.brd_nm                                           BrdNm
							 , cvb.srt_seq                                          BrdSrtSeq
							 , if(isnull(nullif(cvba.cart_mmb_dv_cd, '')), ?, ?) 	AdminAuthSettpYn
							 , cvb.rlse_yn                                          VotRlseSettpYn`,
		// 관리자 권한 설정 여부
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse).
		// 요청자의 가입 카르텔 정보
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 요청자 회원정보
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
		// 카르텔 멤버 등급 : 사용중
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                    on micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 요청자 카르텔 멤버 등급 : 사용중, 운영자
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ? and cart_mmb_dv_cd = ?) admcmg
                    on admcmg.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY, bcnmafiacart.CartMmbDvAdmin).
		// 카르텔 투표 게시판 권한 : 투표게시판의 관리 권한 여부 확인
		Joins(`left join cart_vot_brd_auth cvba
					on cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id and cvba.cart_mmb_dv_cd = admcmg.cart_mmb_dv_cd`).
		Order(`cvb.srt_seq`)
	crdValid = crdValid.Find(&cartVotBrdList)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210001, bcnmafiacommon.E002210001Caus, bcnmafiacommon.E002210001Msg).
			SetErr(err).
			Logs(cartVotBrd, cartVotBrds)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	if len(cartVotBrdList) < 1 || cartVotBrdList == nil {
		cartVotBrdList = make([]bmlmafiavtg.CartVotBrdList4CartVotBrdListChgReply, 0)
	}

	reply.CartVotBrdList = cartVotBrdList

	return reply, true, "", ""
}

// CartVotBrdDtlsInq : VTG-01-006 카르텔 투표 게시판 상세 조회
// @Summary :
// @Description :
func CartVotBrdDtlsInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdDtlsInqReq) (
	reply bmlmafiavtg.CartVotBrdDtlsInqReply, yn bool, errCd string, errMsg string) {

	var (
		//myDbmlCart            dbmlmafiacart.Cart
		myDbmlCartVotBrd dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		myDbmlCartMmbGrd dbmlmafiacart.CartMmbGrd

		cartVotBrdAuth dbmlmafiacart.CartVotBrdAuth

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error

		isAuthAdmin string // 운영자 관리 권한 여부
	)

	isAuthAdmin = bcnmafiacart.FlagN
	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 개설자 여부 확인
	_, myDbmlCartVotBrd, _, _, myDbmlCartMmbGrd = getCartNVotBrdNNtryNBrdAuthWithCheckMaster(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	//encNew.Loggingf("CartVotBrdDtlsInq --> getCartNVotBrdNNtryNBrdAuthWithCheckMaster()", "myDbmlCart", myDbmlCart, "myDbmlCartVotBrd", myDbmlCartVotBrd, "myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo, "mmbInfo", mmbInfo, "myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 카르텔 투표 게시판 권한 목록 조회
	cartVotBrdAuth.CartVotBrdRegId = myDbmlCartVotBrd.CartVotBrdRegId
	cartVotBrdAuth.CartMmbDvCd = bcnmafiacart.CartMmbDvAdmin
	crdValid = db.Find(&cartVotBrdAuth)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdDtlsInq --> Find(&cartVotBrdAuths, cartVotBrdAuth)").
			SetErrCode(bcnmafiacommon.E002210014, bcnmafiacommon.E002210014Caus, bcnmafiacommon.E002210014Msg).
			SetErr(err).
			Logfs("cartVotBrdAuth", cartVotBrdAuth)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 조회된 것이 있다라면 관리 운영자 권한이 있음
	if crdValid.RowsAffected > 0 {
		isAuthAdmin = bcnmafiacart.FlagY
	}
	crdValid = nil

	reply.RqsrCartMmbGrdCd = myDbmlCartMmbGrd.CartMmbDvCd
	reply.CartVotBrdNm = myDbmlCartVotBrd.BrdNm
	reply.VotRlseSettpYn = myDbmlCartVotBrd.RlseYn
	reply.AdminAuthSettpYn = isAuthAdmin

	return reply, true, "", ""
}

// CartVotBrdPrgrListInq : VTG-03-001 카르텔 투표 게시판 진행 목록 조회
// @Summary :
// @Description :
func CartVotBrdPrgrListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdPrgrListInqReq) (
	reply bmlmafiavtg.CartVotBrdPrgrListInqReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart            dbmlmafiacart.Cart
		myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		myDbmlCartMmbGrd dbmlmafiacart.CartMmbGrd

		cartVotThumnImg dbmlmafiacart.CartVotThumnImg
		votThumnImgList []bmlmafiavtg.VotThumnImgPatList4CartVotInfoInqReply

		cartVotBaseVos []bmlmafiavtg.CartVotBaseVo
		cartVotIngList bmlmafiavtg.CartVotIngList

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 기본정보 조회
	myDbmlCart, myDbmlCartVotBrd, myDbmlMmbNtryCartInfo, _, myDbmlCartMmbGrd = getCartNVotBrdNNtryNBrdAuthWithCheckRead(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo)
	// 맴버가 아니어도 공개게시판 조회 가능함
	//if encNew.ErrCode() != nil {
	//	return reply, false, encNew.Code(), encNew.Msg()
	//}

	//encNew.Loggingf("CartVotBrdPrgrListInq --> getCartNVotBrdNNtryNBrdAuthWithCheckMaster()",
	//	"myDbmlCart", myDbmlCart,
	//	"myDbmlCartVotBrd", myDbmlCartVotBrd,
	//	"myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo,
	//	"mmbInfo", mmbInfo,
	//	"myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 비공개 게시판인 경우 비회원은 조회 불가
	if IsSameString(myDbmlCartVotBrd.RlseYn, bcnmafiacart.FlagN) && len(myDbmlMmbNtryCartInfo.MmbRegId) < 1 {
		encNew.SetTag("CartVotBrdPrgrListInq --> Find(&cartVotBaseVos)").
			SetErrCode(bcnmafiacommon.E002230018, bcnmafiacommon.E002230018Caus, bcnmafiacommon.E002230018Msg)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 카르텔 투표 게시판 진행 목록 조회 - 투표시작시간 <> 투표종료시간 이내의 항목만 조회
	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cv.regdt desc`)).
		Select(`cv.cart_vot_reg_id                                         CartVotRegId
							 , cv.cart_vot_no                                             	CartVotNo
							 , cv.cart_vot_st_cd                                          	CartVotStCd
							 , votstcdcci.com_cd_nm                                       	CartVotStCdNm
							 , cvti.img_resol_cd                                          	ImgResolCd
							 , cvti.file_logic_path                                       	VotOrgImgUrl
							 , cv.vot_title                                               	VotTitle
							 , cv.vot_ctt                                                 	VotCtt
							 , cv.vot_strdt                                               	VotStrdt
							 , cv.vot_enddt                                               	VotEnddt
							 , cv.vot_ptcn_cnt                                            	VotPtcnCnt
							 , micmg.cart_mmb_grd_no                                      	RqsrAuthGrdNo
							 , micmg.cart_mmb_dv_cd                                       	RqsrAuthGrdCd
							 , if(isnull(nullif(cva.cart_mmb_grd_reg_id, '')), ?, ?)  		RqsrVotPtcnPosbYn
							 , if(isnull(nullif(cva.cart_mmb_grd_reg_id, '')), ?, ?)  		RqsrVotPtcnUablRsn
							 , if(isnull(nullif(mcvpi.mmb_reg_id, '')), '', ?)       		RqsrVotPtcnStNm
							 , if(isnull(nullif(mcvpi.mmb_reg_id, '')), ?, ?)         		RqsrVotPtcnCpltYn
							 , mcvpi.regdt                                                	RqsrVotPtcnDtm
							 , if(isnull(nullif(cvba.cart_vot_brd_reg_id, '')), ?, ?) 	CartVotBrdMgntPosbYn`,
			// 요청자투표참여가능여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 요청자투표참여불가사유, 요청자투표참여가능메시지
			bcnmafiacart.CartVotPtcnUablRsnAuth, bcnmafiacart.CartVotPtcnAblMsg,
			// 요청자투표참여상태명
			bcnmafiacart.CartVotPtcnInvolvement,
			// 카르텔투표게시판관리가능여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 요청자투표참여완료여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
		//// 카르텔 투표 게시판 : 사용중
		//// 미가입자는 공개 게시판만 조회
		//Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ? and if(isnull(?), rlse_yn = ?, 1=1)) cvb
		//            on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo, myDbmlMmbNtryCartInfo.MmbRegId, bcnmafiacart.FlagY).
		// 카르텔 투표
		Joins(`inner join (select * from cart_vot where cart_vot_st_cd = ? and (now() >= vot_strdt and now() <= vot_enddt)) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, bcnmafiacart.CartVotStIng).
		// 카르텔투표상태코드명
		Joins(`inner join com_cd_info votstcdcci
                    on votstcdcci.com_cd = cv.cart_vot_st_cd`).
		// 카르텔 투표 이미지 - 원본
		Joins(`left join (select * from cart_vot_thumn_img where img_resol_cd = ?) cvti
                   on cvti.cart_vot_reg_id = cv.cart_vot_reg_id`, bcnmafiacart.ImgSize1).
		// 요청자의 카르텔 가입 정보
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 요청자 회원정보
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
		// 카르텔 회원 등급
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                   on micmg.cart_reg_id = cvb.cart_reg_id
                       and micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 요청자의 카르텔 투표 권한
		Joins(`left join cart_vot_auth cva
                    on cva.cart_vot_reg_id = cv.cart_vot_reg_id
                       and cva.cart_mmb_grd_reg_id = micmg.cart_mmb_grd_reg_id`, myDbmlCartMmbGrd.CartMmbGrdRegId).
		// 회원 카르텔 투표 참여 정보
		Joins(`left join (select * from mmb_cart_vot_ptcn_info where mmb_reg_id = ?) mcvpi
                   on mcvpi.mmb_reg_id = mnci.mmb_reg_id
                       and mcvpi.cart_vot_reg_id = cv.cart_vot_reg_id`, pMmbInfo.MmbRegId).
		// 카르텔 투표 게시판 관리 권한
		Joins(`left join cart_vot_brd_auth cvba
                   on cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id
                       and cvba.cart_mmb_dv_cd = micmg.cart_mmb_dv_cd`)
	crdValid = crdValid.Find(&cartVotBaseVos)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdPrgrListInq --> Find(&cartVotBaseVos)").
			SetErrCode(bcnmafiacommon.E002230001, bcnmafiacommon.E002230001Caus, bcnmafiacommon.E002230001Msg).
			SetErr(err).
			Logfs("cartVotBaseVos", cartVotBaseVos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 투표 목록 유무에 따른 분기
	if len(cartVotBaseVos) > 0 {
		for _, vo := range cartVotBaseVos {
			// 카르텔투표게시판관리가능여부
			reply.CartVotBrdMgntPosbYn = vo.CartVotBrdMgntPosbYn

			// 카르텔 투표 목록
			cartVotIngList = bmlmafiavtg.CartVotIngList{}
			cartVotIngList.CartVotNo = vo.CartVotNo
			cartVotIngList.CartVotStCd = vo.CartVotStCd
			cartVotIngList.CartVotStCdNm = vo.CartVotStCdNm
			cartVotIngList.VotOrgImg.ImgResolCd = vo.ImgResolCd
			cartVotIngList.VotOrgImg.VotOrgImgUrl = vo.VotOrgImgUrl
			cartVotIngList.VotTitle = vo.VotTitle
			cartVotIngList.VotCtt = vo.VotCtt
			cartVotIngList.VotStrdt = vo.VotStrdt
			cartVotIngList.VotEnddt = vo.VotEnddt
			cartVotIngList.VotPtcnCnt = vo.VotPtcnCnt
			cartVotIngList.RqsrVotPtcnPosbYn = vo.RqsrVotPtcnPosbYn
			cartVotIngList.RqsrVotPtcnUablRsn = vo.RqsrVotPtcnUablRsn
			cartVotIngList.CartVotBaseList.VotThumnImg.ImgResolCd = string(CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotListMainCover])

			votThumnImgList = nil
			// 카트렐 투표 썸네일 목록 조회
			cartVotThumnImg.CartVotRegId = vo.CartVotRegId
			crdValid = db.Select(`cart_vot_thumn_img.file_logic_path	VotThumnImgUrl
									, cart_vot_thumn_img.reg_seq			VotThumnImgIdx
									`).
				Model(&cartVotThumnImg).
				Where(`img_resol_cd = ?`,
					cartVotIngList.CartVotBaseList.VotThumnImg.ImgResolCd).
				Order(`reg_seq asc`).
				Find(&votThumnImgList, cartVotThumnImg)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("CartVotBrdPrgrListInq --> Find(&cartVotThumnImgs, cartVotThumnImg)").
					SetErrCode(bcnmafiacommon.E002230004, bcnmafiacommon.E002230004Caus, bcnmafiacommon.E002230004Msg).
					SetErr(err).
					Logfs("cartVotThumnImg", cartVotThumnImg)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			crdValid = nil

			// 카르텔 투표 썸네일이 없는 경우
			if len(votThumnImgList) < 1 || votThumnImgList == nil {
				votThumnImgList = make([]bmlmafiavtg.VotThumnImgPatList4CartVotInfoInqReply, 0)
			}

			cartVotIngList.CartVotBaseList.VotThumnImg.ImgPatCnt = int64(len(votThumnImgList))
			cartVotIngList.CartVotBaseList.VotThumnImg.VotThumnImgPatList = votThumnImgList

			// 카르텔 투표 목록 응답
			reply.CartVotList = append(reply.CartVotList, cartVotIngList)
		}
	} else {
		// 투표 목록이 없으므로 투표 게시판의 권한만 조회하여 반환
		reply.CartVotList = make([]bmlmafiavtg.CartVotIngList, 0)

		// 게시판 권한 조회
		crdValid = db.Select(`if(isnull(nullif(cvba.cart_vot_brd_reg_id, '')), ?, ?) CartVotBrdMgntPosbYn`,
			// 카르텔투표게시판관리가능여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY).
			// 카르텔
			Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
			// 카르텔 투표 게시판
			Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
			// 요청자의 카르텔 가입 정보
			Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
			// 요청자 회원정보
			Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
			// 카르텔 회원 등급
			Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                   on micmg.cart_reg_id = cvb.cart_reg_id
                       and micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 투표 게시판 관리 권한
			Joins(`left join cart_vot_brd_auth cvba
                   on cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id
                       and cvba.cart_mmb_dv_cd = micmg.cart_mmb_dv_cd`)
		crdValid = crdValid.Find(&reply.CartVotBrdMgntPosbYn)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("CartVotBrdPrgrListInq --> Find(&reply.CartVotBrdMgntPosbYn)").
				SetErrCode(bcnmafiacommon.E002230001, bcnmafiacommon.E002230001Caus, bcnmafiacommon.E002230001Msg).
				SetErr(err).
				Logfs("reply.CartVotBrdMgntPosbYn", reply.CartVotBrdMgntPosbYn)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	return reply, true, "", ""
}

// CartVotBrdEndListInq : VTG-03-002 카르텔 투표 게시판 종료 목록 조회
// @Summary :
// @Description :
func CartVotBrdEndListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdEndListInqReq) (
	reply bmlmafiavtg.CartVotBrdEndListInqReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart            dbmlmafiacart.Cart
		myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		myDbmlCartMmbGrd dbmlmafiacart.CartMmbGrd

		cartVotThumnImg dbmlmafiacart.CartVotThumnImg
		votThumnImgList []bmlmafiavtg.VotThumnImgPatList4CartVotInfoInqReply

		cartVotBaseVos []bmlmafiavtg.CartVotBaseVo
		cartVotEndList bmlmafiavtg.CartVotEndList

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 기본정보 조회
	myDbmlCart, myDbmlCartVotBrd, myDbmlMmbNtryCartInfo, _, myDbmlCartMmbGrd = getCartNVotBrdNNtryNBrdAuthWithCheckRead(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo)
	//if encNew.ErrCode() != nil {
	//	return reply, false, encNew.Code(), encNew.Msg()
	//}

	//encNew.Loggingf("CartVotBrdPrgrListInq --> getCartNVotBrdNNtryNBrdAuthWithCheckMaster()",
	//	"myDbmlCart", myDbmlCart,
	//	"myDbmlCartVotBrd", myDbmlCartVotBrd,
	//	"myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo,
	//	"mmbInfo", mmbInfo,
	//	"myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 비공개 게시판인 경우 비회원은 조회 불가
	if IsSameString(myDbmlCartVotBrd.RlseYn, bcnmafiacart.FlagN) && len(myDbmlMmbNtryCartInfo.MmbRegId) < 1 {
		encNew.SetTag("CartVotBrdPrgrListInq --> Find(&cartVotBaseVos)").
			SetErrCode(bcnmafiacommon.E002230018, bcnmafiacommon.E002230018Caus, bcnmafiacommon.E002230018Msg)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 카르텔 투표 게시판 진행 목록 조회 - 투표시작시간 <> 투표종료시간 이내의 항목만 조회
	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cv.regdt desc`)).
		Select(`cv.cart_vot_reg_id                                         CartVotRegId
							 , cv.cart_vot_no                                             	CartVotNo
							 , cv.cart_vot_st_cd                                          	CartVotStCd
							 , votstcdcci.com_cd_nm                                       	CartVotStCdNm
							 , cvti.img_resol_cd                                          	ImgResolCd
							 , cvti.file_logic_path                                       	VotOrgImgUrl
							 , cv.vot_title                                               	VotTitle
							 , cv.vot_ctt                                                 	VotCtt
							 , cv.vot_strdt                                               	VotStrdt
							 , cv.vot_enddt                                               	VotEnddt
							 , cv.vot_ptcn_cnt                                            	VotPtcnCnt
							 , micmg.cart_mmb_grd_no                                      	RqsrAuthGrdNo
							 , micmg.cart_mmb_dv_cd                                       	RqsrAuthGrdCd
							 , if(isnull(nullif(cva.cart_mmb_grd_reg_id, '')), ?, ?)  		RqsrVotPtcnPosbYn
							 , if(isnull(nullif(cva.cart_mmb_grd_reg_id, '')), ?, ?)  		RqsrVotPtcnUablRsn
							 , if(isnull(nullif(mcvpi.mmb_reg_id, '')), '', ?)       		RqsrVotPtcnStNm
							 , if(isnull(nullif(mcvpi.mmb_reg_id, '')), ?, ?)         		RqsrVotPtcnCpltYn
							 , mcvpi.regdt                                                	RqsrVotPtcnDtm
							 , if(isnull(nullif(cvba.cart_vot_brd_reg_id, '')), ?, ?) 	CartVotBrdMgntPosbYn`,
			// 요청자투표참여가능여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 요청자투표참여불가사유, 요청자투표참여가능메시지
			bcnmafiacart.CartVotPtcnUablRsnAuth, bcnmafiacart.CartVotPtcnAblMsg,
			// 요청자투표참여상태명
			bcnmafiacart.CartVotPtcnInvolvement,
			// 카르텔투표게시판관리가능여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 요청자투표참여완료여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
		//// 카르텔 투표 게시판 : 사용중
		//// 미가입자는 공개 게시판만 조회
		//Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ? and if(isnull(?), rlse_yn = ?, 1=1)) cvb
		//            on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo, myDbmlMmbNtryCartInfo.MmbRegId, bcnmafiacart.FlagY).
		// 카르텔 투표
		Joins(`inner join (select * from cart_vot where cart_vot_st_cd = ?) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, bcnmafiacart.CartVotStEnd).
		// 카르텔투표상태코드명
		Joins(`inner join com_cd_info votstcdcci
                    on votstcdcci.com_cd = cv.cart_vot_st_cd`).
		// 카르텔 투표 이미지 - 원본
		Joins(`left join (select * from cart_vot_thumn_img where img_resol_cd = ?) cvti
                   on cvti.cart_vot_reg_id = cv.cart_vot_reg_id`, bcnmafiacart.ImgSize1).
		// 요청자의 카르텔 가입 정보
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 요청자 회원정보
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
		// 카르텔 회원 등급
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                   on micmg.cart_reg_id = cvb.cart_reg_id
                       and micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 요청자의 카르텔 투표 권한
		Joins(`left join cart_vot_auth cva
                    on cva.cart_vot_reg_id = cv.cart_vot_reg_id
                       and cva.cart_mmb_grd_reg_id = micmg.cart_mmb_grd_reg_id`, myDbmlCartMmbGrd.CartMmbGrdRegId).
		// 회원 카르텔 투표 참여 정보
		Joins(`left join (select * from mmb_cart_vot_ptcn_info where mmb_reg_id = ?) mcvpi
                   on mcvpi.mmb_reg_id = mnci.mmb_reg_id
                       and mcvpi.cart_vot_reg_id = cv.cart_vot_reg_id`, pMmbInfo.MmbRegId).
		// 카르텔 투표 게시판 관리 권한
		Joins(`left join cart_vot_brd_auth cvba
                   on cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id
                       and cvba.cart_mmb_dv_cd = micmg.cart_mmb_dv_cd`)
	crdValid = crdValid.Find(&cartVotBaseVos)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdPrgrListInq --> Find(&cartVotBaseVos)").
			SetErrCode(bcnmafiacommon.E002230001, bcnmafiacommon.E002230001Caus, bcnmafiacommon.E002230001Msg).
			SetErr(err).
			Logfs("cartVotBaseVos", cartVotBaseVos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 투표 목록 유무에 따른 분기
	if len(cartVotBaseVos) > 0 {
		for _, vo := range cartVotBaseVos {
			// 카르텔투표게시판관리가능여부
			reply.CartVotBrdMgntPosbYn = vo.CartVotBrdMgntPosbYn

			// 카르텔 투표 목록
			cartVotEndList = bmlmafiavtg.CartVotEndList{}
			cartVotEndList.CartVotNo = vo.CartVotNo
			cartVotEndList.CartVotStCd = vo.CartVotStCd
			cartVotEndList.CartVotStCdNm = vo.CartVotStCdNm
			cartVotEndList.VotOrgImg.ImgResolCd = vo.ImgResolCd
			cartVotEndList.VotOrgImg.VotOrgImgUrl = vo.VotOrgImgUrl
			cartVotEndList.VotTitle = vo.VotTitle
			cartVotEndList.VotCtt = vo.VotCtt
			cartVotEndList.VotStrdt = vo.VotStrdt
			cartVotEndList.VotEnddt = vo.VotEnddt
			cartVotEndList.VotPtcnCnt = vo.VotPtcnCnt
			cartVotEndList.RqsrVotPtcnCpltYn = vo.RqsrVotPtcnCpltYn
			cartVotEndList.RqsrVotPtcnDtm = vo.RqsrVotPtcnDtm
			cartVotEndList.CartVotBaseList.VotThumnImg.ImgResolCd = string(CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotListMainCover])

			votThumnImgList = nil
			// 카트렐 투표 썸네일 목록 조회
			cartVotThumnImg.CartVotRegId = vo.CartVotRegId
			crdValid = db.Select(`cart_vot_thumn_img.file_logic_path	VotThumnImgUrl
									, cart_vot_thumn_img.reg_seq			VotThumnImgIdx
									`).
				Model(&cartVotThumnImg).
				Where(`img_resol_cd = ?`,
					cartVotEndList.CartVotBaseList.VotThumnImg.ImgResolCd).
				Order(`reg_seq asc`).
				Find(&votThumnImgList, cartVotThumnImg)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("CartVotBrdPrgrListInq --> Find(&cartVotThumnImgs, cartVotThumnImg)").
					SetErrCode(bcnmafiacommon.E002230004, bcnmafiacommon.E002230004Caus, bcnmafiacommon.E002230004Msg).
					SetErr(err).
					Logfs("cartVotThumnImg", cartVotThumnImg)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			crdValid = nil

			// 카르텔 투표 썸네일이 없는 경우
			if len(votThumnImgList) < 1 || votThumnImgList == nil {
				votThumnImgList = make([]bmlmafiavtg.VotThumnImgPatList4CartVotInfoInqReply, 0)
			}

			cartVotEndList.CartVotBaseList.VotThumnImg.ImgPatCnt = int64(len(votThumnImgList))
			cartVotEndList.CartVotBaseList.VotThumnImg.VotThumnImgPatList = votThumnImgList

			// 카르텔 투표 목록 응답
			reply.CartVotList = append(reply.CartVotList, cartVotEndList)
		}
	} else {
		// 투표 목록이 없으므로 투표 게시판의 권한만 조회하여 반환
		reply.CartVotList = make([]bmlmafiavtg.CartVotEndList, 0)

		// 게시판 권한 조회
		crdValid = db.Select(`if(isnull(nullif(cvba.cart_vot_brd_reg_id, '')), ?, ?) CartVotBrdMgntPosbYn`,
			// 카르텔투표게시판관리가능여부
			bcnmafiacart.FlagN, bcnmafiacart.FlagY).
			// 카르텔
			Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
			// 카르텔 투표 게시판
			Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
			// 요청자의 카르텔 가입 정보
			Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
			// 요청자 회원정보
			Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
			// 카르텔 회원 등급
			Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                   on micmg.cart_reg_id = cvb.cart_reg_id
                       and micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 투표 게시판 관리 권한
			Joins(`left join cart_vot_brd_auth cvba
                   on cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id
                       and cvba.cart_mmb_dv_cd = micmg.cart_mmb_dv_cd`)
		crdValid = crdValid.Find(&reply.CartVotBrdMgntPosbYn)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("CartVotBrdPrgrListInq --> Find(&reply.CartVotBrdMgntPosbYn)").
				SetErrCode(bcnmafiacommon.E002230001, bcnmafiacommon.E002230001Caus, bcnmafiacommon.E002230001Msg).
				SetErr(err).
				Logfs("reply.CartVotBrdMgntPosbYn", reply.CartVotBrdMgntPosbYn)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	return reply, true, "", ""
}

// CartVotInfoInq : VTG-03-003 카르텔 투표 정보 조회
// @Summary :
// @Description :
func CartVotInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotInfoInqReq) (
	reply bmlmafiavtg.CartVotInfoInqReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart dbmlmafiacart.Cart
		//myDbmlCartVot         dbmlmafiacart.CartVot
		//myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd

		cartVotBaseInfoVo           bmlmafiavtg.CartVotBaseInfoVo
		coments                     []bmlmafiacart.ComentForOnlneCherInfoInq
		cartVotOptos                []bmlmafiavtg.CartVotOptoVoList
		cartVotOptoVo               bmlmafiavtg.CartVotOptoList4CartVotInfoInqReply
		cartVotOptoThumnImgList     []bmlmafiavtg.OptoThumnImgPatList4CartVotInfoInqReply
		cartVotOptoThumnImgListCopy []bmlmafiavtg.OptoThumnImgPatList4CartVotInfoInqReply

		subQFrom, subQParent, subQChild *gorm.DB
		comments                        []bmlmafiacart.ComentForOnlneCherInfoInq

		votInfo, votBaseInfo, crdValid, allPtcn, optoVot, rnk, optoVotCntList *gorm.DB
		encNew                                                                *utility.ErrNCode
		err                                                                   error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	myDbmlCart, _, _, myDbmlMmbNtryCartInfo, _, _ = getVotNAuthWithCheckOpenVot(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo, pRequest.CartVotNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	//// 기본정보 조회 - 투표 진행 중만 조회
	//myDbmlCart, _, _, myDbmlMmbNtryCartInfo, _, _ = getVotNAuthWithCheckVotSt(
	//	db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo, pRequest.CartVotNo, []string{bcnmafiacart.CartVotStIng, bcnmafiacart.CartVotStEnd})
	//if encNew.ErrCode() != nil {
	//	// 투표 종료도 조회 가능하기 때문에 종료가 아닌 경우에만 오류
	//	if !IsSameString(encNew.Code(), bcnmafiacommon.E002230006) {
	//		return reply, false, encNew.Code(), encNew.Msg()
	//	}
	//}

	//encNew.Loggingf("CartVotInfoInq --> getVotNAuth()",
	//	"myDbmlCart", myDbmlCart,
	//	"myDbmlCartVotBrd", myDbmlCartVotBrd,
	//	"myDbmlCartVot", myDbmlCartVot,
	//	"myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo,
	//	"mmbInfo", mmbInfo,
	//	"myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 카르텔 투표 정보
	votInfo = db.
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		// 미가입자는 공개 게시판만 조회
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ? and if(isnull(?), rlse_yn = ?, 1=1)) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo, myDbmlMmbNtryCartInfo.MmbRegId, bcnmafiacart.FlagY).
		// 카르텔 투표 - 투표 상태코드가 어떻든 조회하면 됨
		Joins(`inner join (select * from cart_vot where cart_vot_no = ?) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, pRequest.CartVotNo)

	// 카르텔 투표 기본 정보 조회
	crdValid = votInfo.Session(&gorm.Session{})
	votBaseInfo = crdValid.Select(`cv.cart_vot_reg_id									CartVotRegId
						 , cv.cart_vot_no												CartVotNo
						 , cv.cart_vot_st_cd                                           CartVotStCd
						 , cv.vot_title                                                VotTitle
						 , cv.vot_ctt                                                  VotCtt
						 , cv.vot_strdt                                                VotStrdt
						 , cv.vot_enddt                                                VotEnddt
						 , cv.plrty_cho_yn                                             PlrtyChoYn
						 , cv.coment_wrtg_yn                                           ComentWrtgYn
						 , cv.annym_vot_yn                                             AnnymVotYn
						 , cv.vot_prtprt_mark_cd                                       VotPrtprtMarkCd
						 , ifnull(cv.vot_ptcn_cnt, 0)                                  VotPtcnCnt
						, micmg.cart_mmb_grd_no                                       RqsrAuthGrdNo
						, micmg.cart_mmb_dv_cd                                        RqsrAuthGrdCd
						-- 투표가 진행중이고 기간내일 때만 불가여부 확인 가능함
						, if(cv.cart_vot_st_cd = ? and now() >= cv.vot_strdt and now() <= cv.vot_enddt
							, if(isnull(nullif(micmg.cart_mmb_grd_reg_id, '')), ?, ?)
							, ?
							)														RqsrVotPtcnGrdUablYn
						, if(isnull(nullif(mcvpi.mmb_reg_id, '')), ?, ?)          	RqsrVotPtcnCpltYn
						, if(cn.nftcnt < 1, ?, ?)									RqsrNftHoldYn
						, cvti.img_resol_cd											ImgResolCd
						, cvti.file_logic_path										VotOrgImgUrl
						`,
		// 요청자투표참여등급불가여부 투표상태진행중이고, 기간내이면 투표 가능 등급인 경우를 확인
		bcnmafiacart.CartVotStIng, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagN,
		// 카르텔투표게시판관리가능여부
		bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		// 카르텔 nft 보유여부 - 1이하이면 N, 1이상이면 Y
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 요청자의 카르텔 가입 정보
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 카르텔 투표 권한
		Joins(`left join cart_vot_auth cva
                    on cva.cart_vot_reg_id = cv.cart_vot_reg_id
						and mnci.cart_mmb_grd_reg_id = cva.cart_mmb_grd_reg_id`).
		// 요청자 회원 정보
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
		// 요청자의 카르텔 등급
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                   on micmg.cart_reg_id = cvb.cart_reg_id
                       and micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
                       and cva.cart_mmb_grd_reg_id = micmg.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 요청자의 카르텔 투표 참여 정보
		Joins(`left join (select * from mmb_cart_vot_ptcn_info where mmb_reg_id = ?) mcvpi
                   on mcvpi.mmb_reg_id = mnci.mmb_reg_id
                       and mcvpi.cart_vot_reg_id = cv.cart_vot_reg_id`, pMmbInfo.MmbRegId).
		// 요청자의 카르텔 nft 보유 여부
		Joins(`left join (select cn.cart_reg_id, cn.cur_ownr_mmb_reg_id, count(*) nftcnt from (select * from cart_nft where cur_ownr_mmb_reg_id = ? and cart_reg_id = ? and cart_nft_st_cd = ?) cn
								 inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
								on mnci.cart_reg_id = cn.cart_reg_id
										and cn.cur_ownr_mmb_reg_id = mnci.mmb_reg_id) cn
					on cn.cart_reg_id = c.cart_reg_id
						and cn.cur_ownr_mmb_reg_id = mi.mmb_reg_id`,
			// 카르텔 nft - 카르텔 nft 소유자(요청자) 등록아이디, 카르텔 등록아이디, 카르텔 nft 상태 보유중
			pMmbInfo.MmbRegId, myDbmlCart.CartRegId, bcnmafiamem.NftCrdStHolding,
			myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId,
		).
		// 카르텔 투표 이미지 - 원본
		Joins(`inner join (select * from cart_vot_thumn_img where img_resol_cd = ?) cvti
                   on cvti.cart_vot_reg_id = cv.cart_vot_reg_id`, bcnmafiacart.ImgSize1)
	crdValid = votBaseInfo.Find(&cartVotBaseInfoVo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseInfo)").
			SetErrCode(bcnmafiacommon.E002230008, bcnmafiacommon.E002230008Caus, bcnmafiacommon.E002230008Msg).
			SetErr(err).
			Logfs("cartVotBaseInfoVo", cartVotBaseInfoVo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E002230009, bcnmafiacommon.E002230009Caus, bcnmafiacommon.E002230009Msg).
			Logfs("cartVotBaseInfoVo", cartVotBaseInfoVo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	_ = utility.RecastStruct(cartVotBaseInfoVo, &reply)
	_ = utility.RecastStruct(cartVotBaseInfoVo, &reply.CartVotBaseInfo)
	_ = utility.RecastStruct(cartVotBaseInfoVo, &reply.VotOrgImg)
	reply.VotThumnImg.ImgResolCd = string(CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotListMainCover])

	// 카르텔 투표 이미지 썸네일 조회
	crdValid = votInfo.Session(&gorm.Session{})
	crdValid = crdValid.Select(`cvtip.file_logic_path	VotThumnImgUrl
									, cvtip.reg_seq			VotThumnImgIdx`).
		// 카르텔 투표 이미지
		Joins(`inner join (select * from cart_vot_thumn_img where img_resol_cd = ?) cvtip
                   on cvtip.cart_vot_reg_id = cv.cart_vot_reg_id`,
			reply.VotThumnImg.ImgResolCd).
		Order(`cvtip.reg_seq asc`)
	crdValid = crdValid.Find(&reply.VotThumnImg.VotThumnImgPatList)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotList)").
			SetErrCode(bcnmafiacommon.E002230012, bcnmafiacommon.E002230012Caus, bcnmafiacommon.E002230012Msg).
			SetErr(err).
			Logfs("reply.VotThumnImg.VotThumnImgPatList", reply.VotThumnImg.VotThumnImgPatList)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 카르텔 투표 썸네일이 없는 경우
	if len(reply.VotThumnImg.VotThumnImgPatList) < 1 || reply.VotThumnImg.VotThumnImgPatList == nil {
		reply.VotThumnImg.VotThumnImgPatList = make([]bmlmafiavtg.VotThumnImgPatList4CartVotInfoInqReply, 0)
	}
	crdValid = nil

	reply.VotThumnImg.ImgPatCnt = int64(len(reply.VotThumnImg.VotThumnImgPatList))

	// 카르텔 투표 권한 등급 목록 조회
	crdValid = votInfo.Session(&gorm.Session{})
	crdValid = crdValid.Select(`if(isnull(nullif(cvaall.cart_vot_reg_id, '')), ?, ?)	VotPtcnPosbYn
									, cmg.cart_mmb_dv_cd  									CartMmbDvCd
									, cmg.cart_mmb_grd_no 									CartMmbGrdNo
									, cmg.cart_mmb_grd_nm 									CartMmbGrdNm`,
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 회원 등급
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
                    on cmg.cart_reg_id = cvb.cart_reg_id`,
			// 카르텔 등급 사용중
			myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 투표 가능 권한
		Joins(`left join cart_vot_auth cvaall
					on cvaall.cart_vot_reg_id = cv.cart_vot_reg_id
						and cvaall.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`).
		Order(`cmg.auth_seq asc`)
	crdValid = crdValid.Find(&reply.VotPtcnPosbAuthGrdList)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&votPtcnPosbAuthGrdList)").
			SetErrCode(bcnmafiacommon.E002230013, bcnmafiacommon.E002230013Caus, bcnmafiacommon.E002230013Msg).
			SetErr(err).
			Logfs("votPtcnPosbAuthGrdList", reply.VotPtcnPosbAuthGrdList)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 카르텔 투표 권한 등급이 없는 경우
	if len(reply.VotPtcnPosbAuthGrdList) < 1 || reply.VotPtcnPosbAuthGrdList == nil {
		reply.VotPtcnPosbAuthGrdList = make([]bmlmafiavtg.VotPtcnPosbAuthGrdList4CartVotInfoInqReply, 0)
	}

	// 투표의 모든 투표수
	crdValid = votInfo.Session(&gorm.Session{})
	allPtcn = crdValid.Select(`cv.cart_vot_reg_id, cvo.vot_cnt`).
		Joins(`inner join cart_vot_opto cvo
                    on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`)
	crdValid = nil

	// 선택지별 투표 수
	crdValid = votInfo.Session(&gorm.Session{})
	optoVotCntList = crdValid.Select(`cvo.cart_vot_opto_no              CartVotOptoNo,
     								ifnull(count(cvo.cart_vot_opto_no), 0) OptoVotCnt`).
		Joins(`inner join cart_vot_opto cvo
                    on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`).
		Joins(`inner join mmb_cart_vot_info mcvi
                   on mcvi.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`).
		Group(`cvo.cart_vot_opto_no`).
		Order(`OptoVotCnt desc`)
	crdValid = nil

	// 카르텔 투표 선택지 - for ranking
	crdValid = votInfo.Session(&gorm.Session{})
	optoVot = crdValid.Select(`cvo.cart_vot_opto_no`).
		Joins(`inner join cart_vot_opto cvo
                          on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`)
	crdValid = nil

	// 카르텔 투표 참여 수 - for ranking
	rnk = db.Select(`cvo.cart_vot_opto_no CartVotOptoNo
     					, ifnull(vono.OptoVotCnt, 0) OptoVotCnt`).
		Table(`(?) cvo`, optoVot).
		Joins(`left join (?) vono
					on cvo.cart_vot_opto_no = vono.CartVotOptoNo`, optoVotCntList)

	// 투표 선택지 조회
	crdValid = votInfo.Session(&gorm.Session{})
	crdValid = crdValid.Select(`cvo.cart_vot_opto_reg_id									CartVotOptoRegId
									, cvo.cart_vot_opto_no										CartVotOptoNo
									, cvo.opto_title                                    		OptoTitle
									, cvo.srt_seq                                       		SrtSeq
									, cvoti.img_resol_cd										ImgResolCd
									, cvoti.file_logic_path										OptoOrgImgUrl
									-- 선택지참여율
									 , if(isnull(rnk.OptoVotCnt), 0, ifnull(round((rnk.OptoVotCnt / allprt.allprtcnt) * 100, 1), 0)) OptoPrtprt
									 , if(isnull(rnk.OptoVotCnt), 0, rnk.OptoVotCnt)                                                 OptoVotCnt
									 , if(isnull(rnk.OptoVotCnt), 0, rnk.OptoRank)                                                   OptoRank
									, if(isnull(nullif(mmbcvi.cart_vot_opto_reg_id, '')), ?, ?)	RqsrOptoChoYn
									, opto_ctt_use_yn                                   		OptoInfoUseYn`,
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 투표 선택지
		Joins(`inner join cart_vot_opto cvo
                    on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`).
		// 카르텔 투표 선택지 썸네일 이미지 - 원본
		Joins(`left join (select * from cart_vot_opto_thumn_img where img_resol_cd = ?) cvoti
                   on cvoti.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`,
			bcnmafiacart.ImgSize1).
		// 카르텔 투표 모든 참여자 수
		Joins(`left join (select a.cart_vot_reg_id, sum(a.vot_cnt) allprtcnt
                    from (?) a) allprt
                   on allprt.cart_vot_reg_id = cv.cart_vot_reg_id`, allPtcn).
		// 선택지별 투표 순위
		Joins(`left join (select a.CartVotOptoNo
										, a.OptoVotCnt
										, rank() over (order by a.OptoVotCnt desc) OptoRank
								from (?) a) rnk
					on rnk.CartVotOptoNo = cvo.cart_vot_opto_no`, rnk).
		// 회원 카르텔 투표 정보 - 선택지 투표 여부 조회
		Joins(`left join (select * from mmb_cart_vot_info where mmb_reg_id = ?) mmbcvi
					on mmbcvi.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`, pMmbInfo.MmbRegId).
		Order(`cvo.srt_seq asc, cvoti.reg_seq asc`)
	crdValid = crdValid.Find(&cartVotOptos)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotOptos)").
			SetErrCode(bcnmafiacommon.E002230011, bcnmafiacommon.E002230011Caus, bcnmafiacommon.E002230011Msg).
			SetErr(err).
			Logfs("cartVotOptos", cartVotOptos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 투표 전택지가 없을 경우 투표할 수 없음
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotOptos)").
			SetErrCode(bcnmafiacommon.E002230015, bcnmafiacommon.E002230015Caus, bcnmafiacommon.E002230015Msg).
			SetErr(err).
			Logfs("cartVotOptos", cartVotOptos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 각 선택지별 썸네일 조회
	for _, v := range cartVotOptos {
		cartVotOptoVo.CartVotOptoNo = v.CartVotOptoNo
		cartVotOptoVo.OptoTitle = v.OptoTitle
		cartVotOptoVo.SrtSeq = v.SrtSeq
		cartVotOptoVo.OptoOrgImg.ImgResolCd = v.ImgResolCd
		cartVotOptoVo.OptoOrgImg.OptoOrgImgUrl = v.OptoOrgImgUrl
		cartVotOptoVo.OptoPrtprt = v.OptoPrtprt
		cartVotOptoVo.OptoVotCnt = v.OptoVotCnt
		cartVotOptoVo.OptoRank = v.OptoRank
		cartVotOptoVo.RqsrOptoChoYn = v.RqsrOptoChoYn
		cartVotOptoVo.OptoInfoUseYn = v.OptoInfoUseYn
		cartVotOptoVo.OptoThumnImg.ImgResolCd = string(CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotOptoThumn])

		// 복제를 위한 초기화
		cartVotOptoThumnImgListCopy = make([]bmlmafiavtg.OptoThumnImgPatList4CartVotInfoInqReply, 0)

		crdValid = votInfo.Session(&gorm.Session{})
		crdValid = crdValid.Select(`cvoti.file_logic_path OptoThumnImgUrl
										, cvoti.reg_seq 		OptoImgIdx`).
			// 카르텔 투표 선택지
			Joins(`inner join (select * from cart_vot_opto where cart_vot_opto_no = ? and srt_seq = ?) cvo
                    on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`, v.CartVotOptoNo, v.SrtSeq).
			// 카르텔 투표 선택지 썸네일 이미지 - 원본 아닌것
			Joins(`inner join (select * from cart_vot_opto_thumn_img where img_resol_cd = ?) cvoti
                   on cvoti.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`,
				cartVotOptoVo.OptoThumnImg.ImgResolCd).
			// 순번 정렬
			Order(`cvoti.reg_seq asc`)
		crdValid = crdValid.Find(&cartVotOptoThumnImgList)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("CartVotInfoInq --> Find(&cartVotOptoThumnImgList)").
				SetErrCode(bcnmafiacommon.E002230017, bcnmafiacommon.E002230017Caus, bcnmafiacommon.E002230017Msg).
				SetErr(err).
				Logfs("cartVotOptos", cartVotOptos)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil

		// 카르텔 투표 권한 등급이 없는 경우
		if len(cartVotOptoThumnImgList) < 1 || cartVotOptoThumnImgList == nil {
			cartVotOptoThumnImgList = make([]bmlmafiavtg.OptoThumnImgPatList4CartVotInfoInqReply, 0)
		}

		// cartVotOptoThumnImgList 값 복제
		_ = utility.RecastStruct(cartVotOptoThumnImgList, &cartVotOptoThumnImgListCopy)

		cartVotOptoVo.OptoThumnImg.ImgPatCnt = int64(len(cartVotOptoThumnImgListCopy))
		cartVotOptoVo.OptoThumnImg.OptoThumnImgPatList = cartVotOptoThumnImgListCopy

		reply.CartVotOptoList = append(reply.CartVotOptoList, cartVotOptoVo)
	}

	// 댓글목록 조회
	crdValid = votBaseInfo.Session(&gorm.Session{})
	subQFrom = crdValid.Select(`cvc.coment_no					ComentNo
                     , cvc.coment_reg_id
                     , cvc.prts_coment_reg_id
                     , cvcs.coment_no              						UprComentNo
                     , mir.mmb_no            							ComentMmbNo
                     , mir.mmb_st_cd            						ComentMmbStCd
                     , mir.nick              							ComentMmbNick
                     , cvc.coment_lvl     								ComentLvl
                     , mmb_prof_img.file_logic_path 					ComentMmbProfNftCrdImgUrl
                     , if(cvc.del_yn = ? or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', cvc.coment)         Coment
                     , if(cvc.del_yn = ? or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', cvc.coment_img_url) ComentImgUrl
					 , cvc.del_yn 		  								ComentDelYn
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)	BlkMmbYn
                     , cvc.regdt          								Regdt`,
		bcnmafiacart.FlagY,
		bcnmafiacart.FlagY,
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 투표 댓글
		Joins(`inner join cart_vot_coment cvc
						on cvc.cart_vot_reg_id = cv.cart_vot_reg_id`).
		// 카르텔 투표 자식 댓글을 위한 재귀
		Joins(`left join cart_vot_coment cvcs
						on cvcs.coment_reg_id = cvc.prts_coment_reg_id`).
		// 카르텔 투표 댓글 작성자
		Joins(`inner join mmb_info mir
						on mir.mmb_reg_id = cvc.mmb_reg_id`).
		// 카르텔 투표 댓글 작성자가 요청자의 차단자 확인
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         				on mb.blk_mmb_reg_id = mir.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 댓글 작성자의 프로필
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mir.mmb_reg_id`,
			CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotMmbProfile])
	// 댓글 목록 조회 - 먼저 테스트
	crdValid = subQFrom.Find(&coments)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&coments)").
			SetErrCode(bcnmafiacommon.E002230016, bcnmafiacommon.E002230016Caus, bcnmafiacommon.E002230016Msg).
			SetErr(err).
			Logfs("coments", coments)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 댓글이 존재 하는 경우 답글까지 조회
	if crdValid.RowsAffected > 0 {
		// 댓글 목록 조회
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

		// 답글 목록 조회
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

		// 댓글 및 답글 다계층 목록 조회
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
			encNew.SetTag("CartVotInfoInq --> Find(&comments)").
				SetErrCode(bcnmafiacommon.E002230020, bcnmafiacommon.E002230020Caus, bcnmafiacommon.E002230020Msg).
				SetErr(err).
				Logfs("cartVotOptos", cartVotOptos)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherInfoInq --> Scan(&comments)", comments)
		reply.ComentList = comments
	}

	// 답글이 없으면 빈 값 처리
	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForOnlneCherInfoInq, 0)
	}
	crdValid = nil

	return reply, true, "", ""
}

// CartVotOptoDtlsInfoInq : VTG-03-004 카르텔 투표 선택지 상세 정보 조회
// @Summary :
// @Description :
func CartVotOptoDtlsInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotOptoDtlsInfoInqReq) (
	reply bmlmafiavtg.CartVotOptoDtlsInfoInqReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart    dbmlmafiacart.Cart
		myDbmlCartVot dbmlmafiacart.CartVot
		//myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd

		//sysImgThumn         dbmlmafiacommon.SysImgThumn
		cartVotOptoDtlsInfo bmlmafiavtg.CartVotOptoDtlsInfoVo
		//cartVotOpto bmlmafiavtg.CartVotOptoVoList

		votInfo, crdValid, allPtcn, votOptoInfo, optoVot, rnk, optoVotCntList *gorm.DB
		encNew                                                                *utility.ErrNCode
		err                                                                   error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 기본정보 조회 - 투표 진행 중만 조회
	myDbmlCart, _, myDbmlCartVot, _, _, _ = getVotNAuthWithCheckVotSt(
		db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo, pRequest.CartVotNo, []string{bcnmafiacart.CartVotStIng, bcnmafiacart.CartVotStEnd})
	if encNew.ErrCode() != nil {
		// 투표 종료도 조회 가능하기 때문에 종료가 아닌 경우에만 오류
		if !IsSameString(encNew.Code(), bcnmafiacommon.E002230006) {
			return reply, false, encNew.Code(), encNew.Msg()
		}
	}

	//encNew.Loggingf("CartVotInfoInq --> getVotNAuth()",
	//	"myDbmlCart", myDbmlCart,
	//	"myDbmlCartVotBrd", myDbmlCartVotBrd,
	//	"myDbmlCartVot", myDbmlCartVot,
	//	"myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo,
	//	"mmbInfo", mmbInfo,
	//	"myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	votInfo = db.
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
		// 카르텔 투표
		Joins(`inner join (select * from cart_vot where cart_vot_no = ?) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, pRequest.CartVotNo)

	votOptoInfo = db.
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
		// 카르텔 투표
		Joins(`inner join (select * from cart_vot where cart_vot_no = ?) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, pRequest.CartVotNo).
		// 카르텔 투표 선택지
		Joins(`inner join (select * from cart_vot_opto where cart_vot_opto_no = ?) cvo
                    on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`, pRequest.CartVotOptoNo)

	// 투표의 모든 투표수
	crdValid = votInfo.Session(&gorm.Session{})
	allPtcn = crdValid.Select(`cv.cart_vot_reg_id, cvo.vot_cnt`).
		Joins(`inner join cart_vot_opto cvo
                    on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`)
	crdValid = nil

	// 선택지별 투표 수
	crdValid = votInfo.Session(&gorm.Session{})
	optoVotCntList = crdValid.Select(`cvo.cart_vot_opto_no              CartVotOptoNo,
     								ifnull(count(cvo.cart_vot_opto_no), 0) OptoVotCnt`).
		Joins(`inner join cart_vot_opto cvo
                    on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`).
		Joins(`inner join mmb_cart_vot_info mcvi
                   on mcvi.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`).
		Group(`cvo.cart_vot_opto_no`).
		Order(`OptoVotCnt desc`)
	crdValid = nil

	// 카르텔 투표 선택지 - for ranking
	crdValid = votInfo.Session(&gorm.Session{})
	optoVot = crdValid.Select(`cvo.cart_vot_opto_no`).
		Joins(`inner join cart_vot_opto cvo
                          on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`)
	crdValid = nil

	// 카르텔 투표 참여 수 - for ranking
	rnk = db.Select(`cvo.cart_vot_opto_no CartVotOptoNo
     					, ifnull(vono.OptoVotCnt, 0) OptoVotCnt`).
		Table(`(?) cvo`, optoVot).
		Joins(`left join (?) vono
					on cvo.cart_vot_opto_no = vono.CartVotOptoNo`, optoVotCntList)

	// 투표 선택지 조회
	crdValid = votInfo.Session(&gorm.Session{})
	crdValid = crdValid.Select(`cvo.cart_vot_opto_no									CartVotOptoNo
									, cvo.opto_title                                    		OptoTitle
									, cvo.opto_ctt_use_yn										OptoCttUseYn
									, cvo.opto_ctt                                    			OptoCtt
									, cvof.opto_apnd_file_cd                          			OptoApndFileCd
									, cvof.file_logic_path							 			OptoFileUrl
									, cv.vot_prtprt_mark_cd                           			VotPrtprtMarkCd
									, if(isnull(mnvi.cart_vot_opto_reg_id), ?, ?) 			RqsrOptoChoYn
									-- 선택지참여율
									 , if(isnull(rnk.OptoVotCnt), 0, ifnull(round((rnk.OptoVotCnt / allprt.allprtcnt) * 100, 1), 0)) OptoPrtprt
									 , if(isnull(rnk.OptoVotCnt), 0, rnk.OptoVotCnt)                                                 OptoPtcnMmbCnt`,
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 투표 선택지
		Joins(`inner join (select * from cart_vot_opto where cart_vot_opto_no = ?) cvo
                    on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`, pRequest.CartVotOptoNo).
		// 카르텔 투표 선택지 썸네일 이미지 - 원본
		Joins(`left join (select * from cart_vot_opto_thumn_img where img_resol_cd = ?) cvoti
                   on cvoti.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`,
			bcnmafiacart.ImgSize1).
		// 카르텔 투표 모든 참여자 수
		Joins(`left join (select a.cart_vot_reg_id, sum(a.vot_cnt) allprtcnt
                    from (?) a) allprt
                   on allprt.cart_vot_reg_id = cv.cart_vot_reg_id`, allPtcn).
		// 선택지별 투표 순위
		Joins(`left join (select a.CartVotOptoNo
										, a.OptoVotCnt
										, rank() over (order by a.OptoVotCnt desc) OptoRank
								from (?) a) rnk
					on rnk.CartVotOptoNo = cvo.cart_vot_opto_no`, rnk).
		// 카르텔 투표 선택지 첨부 파일
		Joins(`left join cart_vot_opto_file cvof
                    on cvof.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`).
		// 요청자의 회원 가입 카르텔 정보
		Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 요청자의 회원정보
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 요청자의 회원 카르텔 투표 정보
		Joins(`left join (select * from mmb_cart_vot_info where mmb_reg_id = ?) mnvi
                   on mnvi.mmb_reg_id = mi.mmb_reg_id
                    and mnvi.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`, pMmbInfo.MmbRegId).
		Order(`cvo.srt_seq asc, cvoti.reg_seq asc`)
	crdValid = crdValid.Find(&cartVotOptoDtlsInfo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotOptoDtlsInfo)").
			SetErrCode(bcnmafiacommon.E002230014, bcnmafiacommon.E002230014Caus, bcnmafiacommon.E002230014Msg).
			SetErr(err).
			Logfs("cartVotOptoDtlsInfo", cartVotOptoDtlsInfo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotOptoDtlsInfo)").
			SetErrCode(bcnmafiacommon.E002230021, bcnmafiacommon.E002230021Caus, bcnmafiacommon.E002230021Msg).
			Logfs("cartVotOptoDtlsInfo", cartVotOptoDtlsInfo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 선택지내용사용여부에 따른 별도의 처리는 하지 않음. 내용을 체크할지 어떤 것을 체크할지의 명확한 기준이 없음
	//// 선택지내용사용여부가 Y 인 경우 세보내용이 조회되지 않았으면 오류
	//if IsSameString(cartVotOptoDtlsInfo.OptoCttUseYn, bcnmafiacart.FlagY) && IsEmptyString(cartVotOptoDtlsInfo.OptoCtt) {
	//	encNew.SetTag("CartVotInfoInq --> Find(&cartVotOptoDtlsInfo)").
	//		SetErrCode(bcnmafiacommon.E002230021, bcnmafiacommon.E002230021Caus, bcnmafiacommon.E002230021Msg).
	//		Logfs("cartVotOptoDtlsInfo", cartVotOptoDtlsInfo)
	//	return reply, false, encNew.Code(), encNew.Msg()
	//}
	crdValid = nil

	_ = utility.RecastStruct(cartVotOptoDtlsInfo, &reply)
	reply.OptoThumnImg.ImgResolCd = string(CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotListMainCover])

	// 투표 선택지 썸네일 이미지 목록
	crdValid = votOptoInfo.Session(&gorm.Session{})
	crdValid = crdValid.Select(`cvoti.file_logic_path    OptoThumnImgUrl
									, cvoti.reg_seq            OptoImgIdx`).
		// 카르텔 투표 선택지 썸네일 이미지
		Joins(`inner join (select * from cart_vot_opto_thumn_img where img_resol_cd = ?) cvoti
                    on cvoti.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`,
			reply.OptoThumnImg.ImgResolCd).
		Order(`cvoti.reg_seq asc`)
	crdValid = crdValid.Find(&reply.OptoThumnImg.OptoThumnImgPatList)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&reply.OptoThumnImg.VotThumnImgPatList)").
			SetErrCode(bcnmafiacommon.E002230004, bcnmafiacommon.E002230004Caus, bcnmafiacommon.E002230004Msg).
			SetErr(err).
			Logfs("reply.OptoThumnImg.VotThumnImgPatList", reply.OptoThumnImg.OptoThumnImgPatList)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 없으면 빈 값 처리
	if len(reply.OptoThumnImg.OptoThumnImgPatList) < 1 || reply.OptoThumnImg.OptoThumnImgPatList == nil {
		reply.OptoThumnImg.OptoThumnImgPatList = make([]bmlmafiavtg.OptoThumnImgPatList4CartVotInfoInqReply, 0)
	}

	reply.OptoThumnImg.ImgPatCnt = int64(len(reply.OptoThumnImg.OptoThumnImgPatList))

	// 선택지내용사용여부가 Y 인 경우 첨부파일 및 소셜목록 조회
	if IsSameString(cartVotOptoDtlsInfo.OptoCttUseYn, bcnmafiacart.FlagY) {
		// 선택지첨부파일코드가 이미지인 경우
		if IsSameString(cartVotOptoDtlsInfo.OptoApndFileCd, bcnmafiacart.OptoApndFilePoto) {

			// 투표 선택지 첨부 썸네일 이미지 목록
			crdValid = votOptoInfo.Session(&gorm.Session{})
			crdValid = crdValid.Select(`cvofti.file_logic_path    OptoFileThumnImgUrl
										, cvofti.reg_seq            OptoFileThumnImgIdx`).
				// 카르텔 투표 선택지 첨부파일
				Joins(`inner join cart_vot_opto_file cvof
						on cvof.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`).
				// 카르텔 투표 선택지 첨부 파일 썸네일 이미지
				Joins(`inner join (select * from cart_vot_opto_file_thumn_img where img_resol_cd = ?) cvofti
                    	on cvofti.cart_vot_opto_file_reg_id = cvof.cart_vot_opto_file_reg_id`,
					CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotOptoApndFilePreview]).
				Order(`cvofti.reg_seq asc`)
			crdValid = crdValid.Find(&reply.OptoFileThumnImg.OptoFileThumnImgPatList)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("CartVotInfoInq --> Find(&reply.ApndThumnImgList)").
					SetErrCode(bcnmafiacommon.E002230022, bcnmafiacommon.E002230022Caus, bcnmafiacommon.E002230022Msg).
					SetErr(err).
					Logfs("reply.OptoFileThumnImg.OptoFileThumnImgPatList", reply.OptoFileThumnImg.OptoFileThumnImgPatList)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			// 투표 전택지가 없을 경우 투표할 수 없음
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("CartVotInfoInq --> Find(&reply.ApndThumnImgList)").
					SetErrCode(bcnmafiacommon.E002230023, bcnmafiacommon.E002230023Caus, bcnmafiacommon.E002230023Msg).
					Logfs("reply.OptoFileThumnImg.OptoFileThumnImgPatList", reply.OptoFileThumnImg.OptoFileThumnImgPatList)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			crdValid = nil

			if len(reply.OptoFileThumnImg.OptoFileThumnImgPatList) > 0 {
				reply.OptoFileThumnImg.ImgResolCd = string(CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotOptoApndFilePreview])
				reply.OptoFileThumnImg.ImgPatCnt = int64(len(reply.OptoFileThumnImg.OptoFileThumnImgPatList))
			}
		}

		// 소셜 목록 조회
		crdValid = votOptoInfo.Session(&gorm.Session{})
		crdValid = crdValid.Select(`cvosi.reg_seq        SrtSeq
									, sit.file_logic_path	SysImgUrl
									, sii.sys_img_no        SysImgNo
									, sii.sys_img_nm        SysImgNm
									, cvosi.lnk_url         LnkUrl
									`).
			// 카르텔 투표 선택지 소셜 정보
			Joins(`inner join cart_vot_opto_soc_info cvosi
                    on cvosi.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`).
			// 시스템 이미지 정보
			Joins(`inner join sys_img_info sii
                    on sii.sys_img_reg_id = cvosi.sys_img_reg_id`).
			// 시스템 이미지 썸네일
			Joins(`inner join (select * from sys_img_thumn where img_resol_cd = ?) sit
                    on sit.sys_img_reg_id = sii.sys_img_reg_id`,
				CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotOptoSysThumn])
		crdValid = crdValid.Find(&reply.OptoSocInfoList)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("CartVotInfoInq --> Find(&reply.OptoSocList)").
				SetErrCode(bcnmafiacommon.E002230024, bcnmafiacommon.E002230024Caus, bcnmafiacommon.E002230024Msg).
				SetErr(err).
				Logfs("reply.OptoSocInfoList", reply.OptoSocInfoList)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	// 없으면 빈 값 처리
	if len(reply.OptoFileThumnImg.OptoFileThumnImgPatList) < 1 || reply.OptoFileThumnImg.OptoFileThumnImgPatList == nil {
		reply.OptoFileThumnImg.OptoFileThumnImgPatList = make([]bmlmafiavtg.OptoFileThumnImgPatList4CartVotOptoDtlsInfoInqReply, 0)
	}

	// 없으면 빈 값 처리
	if len(reply.OptoSocInfoList) < 1 || reply.OptoSocInfoList == nil {
		reply.OptoSocInfoList = make([]bmlmafiavtg.OptoSocInfoList4CartVotOptoDtlsInfoInqReply, 0)
	}

	// 선택지 참여자 목록 조회
	crdValid = votOptoInfo.Session(&gorm.Session{})
	crdValid = crdValid.Select(`if(? = ?, ?, mi.mmb_no)                       MmbNo
									, if(? = ?, ?, mi.nick)                        	Nick
									, if(? = ?, ?, mpi.file_logic_path)             MmbProfNftCrdImgUrl
									, cmg.cart_mmb_grd_no                           MmbGrdNo
									, cmg.cart_mmb_grd_nm                           MmbGrdNm
									, mcvi.votday                                 	VotDtm`,
		// 익명투표여부
		myDbmlCartVot.AnnymVotYn, bcnmafiacart.FlagY, pRequest.AnnymProcChr,
		myDbmlCartVot.AnnymVotYn, bcnmafiacart.FlagY, pRequest.AnnymProcChr,
		myDbmlCartVot.AnnymVotYn, bcnmafiacart.FlagY, pRequest.AnnymProcChr).
		// 카르텔 투표 선택지 소셜 정보
		Joins(`inner join mmb_cart_vot_info mcvi
                    on mcvi.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id`).
		// 투표 선택지 참여자 카르텔 회원 정보
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ?) mnci
                    on mcvi.mmb_reg_id = mnci.mmb_reg_id`, myDbmlCart.CartRegId).
		// 투표 신턱지 참여자 회원 정보
		Joins(`inner join mmb_info mi
                    on mi.mmb_reg_id = mcvi.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
					on mpi.mmb_reg_id = mi.mmb_reg_id`,
			string(CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotMmbProfile])).
		// 요청자의 카르텔 멤버 그룹
		Joins(`inner join cart_mmb_grd cmg
                    on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`)

	// 정렬
	if IsSameString(pRequest.OptoPtcnMmbListSrtCd, bcnmafiacart.CartVotSrtHr) {
		// 보팅 시간순
		crdValid = crdValid.Order(`mcvi.votday asc`)
	} else {
		// 기본값
		// 보팅 참여자 닉네임순
		crdValid = crdValid.Order(`mi.nick asc`)
	}

	crdValid = crdValid.Find(&reply.OptoPtcnMmbList)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&reply.OptoPtcnMmbList)").
			SetErrCode(bcnmafiacommon.E002230026, bcnmafiacommon.E002230026Caus, bcnmafiacommon.E002230026Msg).
			SetErr(err).
			Logfs("reply.OptoPtcnMmbList", reply.OptoPtcnMmbList)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 없으면 빈 값 처리
	if len(reply.OptoPtcnMmbList) < 1 || reply.OptoPtcnMmbList == nil {
		reply.OptoPtcnMmbList = make([]bmlmafiavtg.OptoPtcnMmbList, 0)
	}

	return reply, true, "", ""
}

// MmbCartVotOptoChoReg : VTG-03-005 회원 카르텔 투표 선택지 선택 등록
// @Summary :
// @Description :
func MmbCartVotOptoChoReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.MmbCartVotOptoChoRegReq) (
	reply bmlmafiavtg.MmbCartVotOptoChoRegReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart    dbmlmafiacart.Cart
		myDbmlCartVot dbmlmafiacart.CartVot
		//myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd
		cartVotOptos []dbmlmafiacart.CartVotOpto

		mmbCartVotPtcnInfo dbmlmafiacart.MmbCartVotPtcnInfo
		mmbCartVotInfo     dbmlmafiacart.MmbCartVotInfo
		mmbCartVotInfos    []dbmlmafiacart.MmbCartVotInfo

		votInfo, crdValid, tx *gorm.DB
		encNew                *utility.ErrNCode
		err, txErr            error
		srvrTime              time.Time

		cartVotOptoNos []string
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 기본정보 조회 - 투표 진행 중만 조회
	myDbmlCart, _, myDbmlCartVot, _, _, _ = getVotNAuthWithCheckVotSt(
		db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo, pRequest.CartVotNo, []string{bcnmafiacart.CartVotStIng, bcnmafiacart.CartVotStEnd})
	if encNew.ErrCode() != nil {
		// 투표 종료도 조회 가능하기 때문에 종료가 아닌 경우에만 오류
		if !IsSameString(encNew.Code(), bcnmafiacommon.E002230006) {
			return reply, false, encNew.Code(), encNew.Msg()
		}
	}

	//encNew.Loggingf("MmbCartVotOptoChoReg --> getVotNAuth()",
	//	"myDbmlCart", myDbmlCart,
	//	"myDbmlCartVotBrd", myDbmlCartVotBrd,
	//	"myDbmlCartVot", myDbmlCartVot,
	//	"myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo,
	//	"mmbInfo", mmbInfo,
	//	"myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	for _, v := range pRequest.RqsrVotOptoChoList {
		cartVotOptoNos = append(cartVotOptoNos, v.OptoNo)
	}

	// 요청자가 선택한 카르텔 투표 선택지 번호 목록 조회
	votInfo = db.
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
		// 카르텔 투표
		Joins(`inner join (select * from cart_vot where cart_vot_no = ? and cart_vot_st_cd != ?) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, pRequest.CartVotNo, bcnmafiacart.CartVotStDelete).
		// 카르텔 투표 선택지
		Joins(`inner join (select * from cart_vot_opto where cart_vot_opto_no in (?)) cvo
                    on cvo.cart_vot_reg_id = cv.cart_vot_reg_id`, strings.Join(cartVotOptoNos, ","))
	crdValid = votInfo.Select(`cvo.cart_vot_opto_reg_id,
								cvo.cart_vot_reg_id,
								cvo.cart_vot_opto_no,
								cvo.opto_title,
								cvo.opto_ctt_use_yn,
								cvo.opto_ctt,
								cvo.vot_cnt,
								cvo.srt_seq,
								cvo.regdt,
								cvo.regr,
								cvo.moddt,
								cvo.modifr`)
	crdValid = crdValid.Find(&cartVotOptos)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("MmbCartVotOptoChoReg --> Find(&cartVotOptos)").
			SetErrCode(bcnmafiacommon.E002230027, bcnmafiacommon.E002230027Caus, bcnmafiacommon.E002230027Msg).
			SetErr(err).
			Logfs("cartVotOptos", cartVotOptos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("MmbCartVotOptoChoReg --> Find(&cartVotOptos)").
			SetErrCode(bcnmafiacommon.E002230028, bcnmafiacommon.E002230028Caus, bcnmafiacommon.E002230028Msg).
			SetErr(err).
			Logfs("cartVotOptos", cartVotOptos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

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

	// 선택지 등록할 목록 생성
	for _, v := range cartVotOptos {
		mmbCartVotInfo.InitMmbCartVotInfo()
		mmbCartVotInfo.CartVotOptoRegId = v.CartVotOptoRegId
		mmbCartVotInfo.MmbRegId = pMmbInfo.MmbRegId
		mmbCartVotInfo.Votday = srvrTime
		mmbCartVotInfos = append(mmbCartVotInfos, mmbCartVotInfo)

		// 각 선택지별 투표수 업데이트
		// 카르텔 투표 선택지의 투표수 업데이트
		v.VotCnt = v.VotCnt + 1
		v.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		v.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
		crdValid = tx.Updates(&v)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("MmbCartVotOptoChoReg --> Updates(&v)").
				SetErrCode(bcnmafiacommon.E002230039, bcnmafiacommon.E002230039Caus, bcnmafiacommon.E002230039Msg).
				SetErr(err).
				Logfs("v", v)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("MmbCartVotOptoChoReg --> Updates(&v)").
				SetErrCode(bcnmafiacommon.E002230040, bcnmafiacommon.E002230040Caus, bcnmafiacommon.E002230040Msg).
				Logfs("v", v)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	// 카르텔 투표 선택지 투표 정보 등록 - 선택지를 투표한 정보임 : 테이블명은 카르텔투표정보 이기 대문에 오해의 소지가 있음
	crdValid = tx.Create(&mmbCartVotInfos)
	err = crdValid.Error
	if err != nil {
		// 이미 등록한 경우 오류
		if utility.DupleCheckForMysqlErr(err) {
			encNew.SetTag("MmbCartVotOptoChoReg --> utility.DupleCheckForMysqlErr(err)").
				SetErrCode(bcnmafiacommon.E002230033, bcnmafiacommon.E002230033Caus, bcnmafiacommon.E002230033Msg).
				SetErr(err).
				Logfs("mmbCartVotInfos", mmbCartVotInfos)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		encNew.SetTag("MmbCartVotOptoChoReg --> Create(&mmbCartVotInfos)").
			SetErrCode(bcnmafiacommon.E002230029, bcnmafiacommon.E002230029Caus, bcnmafiacommon.E002230029Msg).
			SetErr(err).
			Logfs("mmbCartVotInfos", mmbCartVotInfos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < int64(len(mmbCartVotInfos)) {
		encNew.SetTag("MmbCartVotOptoChoReg --> Create(&mmbCartVotInfos)").
			SetErrCode(bcnmafiacommon.E002230030, bcnmafiacommon.E002230030Caus, bcnmafiacommon.E002230030Msg).
			Logfs("mmbCartVotInfos", mmbCartVotInfos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 회웤 카르텔 투표 참여 정보 등록
	mmbCartVotPtcnInfo.MmbRegId = pMmbInfo.MmbRegId
	mmbCartVotPtcnInfo.CartVotRegId = myDbmlCartVot.CartVotRegId
	mmbCartVotPtcnInfo.Regdt = srvrTime
	mmbCartVotPtcnInfo.Regr = pMmbInfo.MmbRegId
	crdValid = tx.Create(&mmbCartVotPtcnInfo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("MmbCartVotOptoChoReg --> Create(&mmbCartVotPtcnInfo)").
			SetErrCode(bcnmafiacommon.E002230036, bcnmafiacommon.E002230036Caus, bcnmafiacommon.E002230036Msg).
			SetErr(err).
			Logfs("myDbmlCartVot", myDbmlCartVot)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 보팅 참여 이력 조회
		mmbCartVotPtcnInfo.MmbRegId = pMmbInfo.MmbRegId
		mmbCartVotPtcnInfo.CartVotRegId = myDbmlCartVot.CartVotRegId
		crdValid = tx.Find(&mmbCartVotPtcnInfo, mmbCartVotPtcnInfo)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("MmbCartVotOptoChoReg --> Create(&mmbCartVotPtcnInfo)").
				SetErrCode(bcnmafiacommon.E002230036, bcnmafiacommon.E002230036Caus, bcnmafiacommon.E002230036Msg).
				SetErr(err).
				Logfs("myDbmlCartVot", myDbmlCartVot)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		// 참여 이력 존재함
		if crdValid.RowsAffected > 0 {
			encNew.SetTag("MmbCartVotOptoChoReg --> Create(&mmbCartVotPtcnInfo)").
				SetErrCode(bcnmafiacommon.E002230038, bcnmafiacommon.E002230038Caus, bcnmafiacommon.E002230038Msg).
				Logfs("myDbmlCartVot", myDbmlCartVot)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		// 참여 이력 생성 단순 실패 오류
		encNew.SetTag("MmbCartVotOptoChoReg --> Create(&mmbCartVotPtcnInfo)").
			SetErrCode(bcnmafiacommon.E002230037, bcnmafiacommon.E002230037Caus, bcnmafiacommon.E002230037Msg).
			Logfs("myDbmlCartVot", myDbmlCartVot)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 투표 수 업데이트
	myDbmlCartVot.VotPtcnCnt = myDbmlCartVot.VotPtcnCnt + 1
	myDbmlCartVot.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	myDbmlCartVot.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Updates(&myDbmlCartVot)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("MmbCartVotOptoChoReg --> Updates(&myDbmlCartVot)").
			SetErrCode(bcnmafiacommon.E002230034, bcnmafiacommon.E002230034Caus, bcnmafiacommon.E002230034Msg).
			SetErr(err).
			Logfs("myDbmlCartVot", myDbmlCartVot)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("MmbCartVotOptoChoReg --> Updates(&myDbmlCartVot)").
			SetErrCode(bcnmafiacommon.E002230035, bcnmafiacommon.E002230035Caus, bcnmafiacommon.E002230035Msg).
			Logfs("myDbmlCartVot", myDbmlCartVot)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// CartVotComentReg : VTG-03-006 카르텔 투표 댓글 등록
// @Summary :가
// @Description :
func CartVotComentReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentRegReq) (
	reply bmlmafiavtg.CartVotComentRegReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart dbmlmafiacart.Cart
		//myDbmlCartVot         dbmlmafiacart.CartVot
		//myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd
		comment    dbmlmafiacart.CartVotComent
		uprComment dbmlmafiacart.CartVotComent

		cartVotBaseInfoVo bmlmafiavtg.CartVotBaseInfoVo

		votBaseInfo, crdValid *gorm.DB
		tx                    *gorm.DB
		enc, encNew           *utility.ErrNCode
		err, txErr            error
		srvrTime              time.Time

		commentLvl int64
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 기본정보 조회 - 투표 진행 중만 조회
	myDbmlCart, _, _, _, _, _ = getVotNAuthWithCheckVotSt(
		db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo, pRequest.CartVotNo, []string{bcnmafiacart.CartVotStIng, bcnmafiacart.CartVotStEnd})
	if encNew.ErrCode() != nil {
		// 투표 종료도 조회 가능하기 때문에 종료가 아닌 경우에만 오류
		if !IsSameString(encNew.Code(), bcnmafiacommon.E002230006) {
			return reply, false, encNew.Code(), encNew.Msg()
		} else {
			encNew.SetErr(nil).SetErrCode("", "", "")
		}
	}

	//encNew.Loggingf("CartVotInfoInq --> getVotNAuth()",
	//	"myDbmlCart", myDbmlCart,
	//	"myDbmlCartVotBrd", myDbmlCartVotBrd,
	//	"myDbmlCartVot", myDbmlCartVot,
	//	"myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo,
	//	"mmbInfo", mmbInfo,
	//	"myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 카르텔 투표 기본 정보 조회
	votBaseInfo = db.Select(`cv.cart_vot_reg_id									CartVotRegId
						 , cv.cart_vot_no												CartVotNo
						 , cv.cart_vot_st_cd                                           CartVotStCd
						 , cv.vot_title                                                VotTitle
						 , cv.vot_ctt                                                  VotCtt
						 , cv.vot_strdt                                                VotStrdt
						 , cv.vot_enddt                                                VotEnddt
						 , cv.plrty_cho_yn                                             PlrtyChoYn
						 , cv.coment_wrtg_yn                                           ComentWrtgYn
						 , cv.annym_vot_yn                                             AnnymVotYn
						 , cv.vot_prtprt_mark_cd                                       VotPrtprtMarkCd
						 , ifnull(cv.vot_ptcn_cnt, 0)                                  VotPtcnCnt
						, micmg.cart_mmb_grd_no                                       RqsrAuthGrdNo
						, micmg.cart_mmb_dv_cd                                        RqsrAuthGrdCd
						-- 투표가 진행중이고 기간내일 때만 불가여부 확인 가능함
						, if(cv.cart_vot_st_cd = ? and now() >= cv.vot_strdt and now() <= cv.vot_enddt
							, if(isnull(nullif(micmg.cart_mmb_grd_reg_id, '')), ?, ?)
							, ?
							)														RqsrVotPtcnGrdUablYn
						, if(isnull(nullif(mcvpi.mmb_reg_id, '')), ?, ?)          	RqsrVotPtcnCpltYn
						, if(cn.nftcnt < 1, ?, ?)									RqsrNftHoldYn
						, cvti.img_resol_cd											ImgResolCd
						, cvti.file_logic_path										VotOrgImgUrl
						`,
		// 요청자투표참여등급불가여부 투표상태진행중이고, 기간내이면 투표 가능 등급인 경우를 확인
		bcnmafiacart.CartVotStIng, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagN,
		// 카르텔투표게시판관리가능여부
		bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		// 카르텔 nft 보유여부 - 1이하이면 N, 1이상이면 Y
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
		// 카르텔 투표 - 투표 상태코드가 어떻든 조회하면 됨
		Joins(`inner join (select * from cart_vot where cart_vot_no = ?) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, pRequest.CartVotNo).
		// 카르텔 투표 권한
		Joins(`inner join cart_vot_auth cva
                    on cva.cart_vot_reg_id = cv.cart_vot_reg_id`).
		// 요청자의 카르텔 가입 정보
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id
						and mnci.cart_mmb_grd_reg_id = cva.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 요청자 회원 정보
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
		// 요청자의 카르텔 등급
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                   on micmg.cart_reg_id = cvb.cart_reg_id
                       and micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
                       and cva.cart_mmb_grd_reg_id = micmg.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 요청자의 카르텔 투표 참여 정보
		Joins(`left join (select * from mmb_cart_vot_ptcn_info where mmb_reg_id = ?) mcvpi
                   on mcvpi.mmb_reg_id = mnci.mmb_reg_id
                       and mcvpi.cart_vot_reg_id = cv.cart_vot_reg_id`, pMmbInfo.MmbRegId).
		// 요청자의 카르텔 nft 보유 여부
		Joins(`left join (select cn.cart_reg_id, cn.cur_ownr_mmb_reg_id, count(*) nftcnt from (select * from cart_nft where cur_ownr_mmb_reg_id = ? and cart_reg_id = ? and cart_nft_st_cd = ?) cn
								 inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
								on mnci.cart_reg_id = cn.cart_reg_id
										and cn.cur_ownr_mmb_reg_id = mnci.mmb_reg_id) cn
					on cn.cart_reg_id = c.cart_reg_id
						and cn.cur_ownr_mmb_reg_id = mi.mmb_reg_id`,
			// 카르텔 nft - 카르텔 nft 소유자(요청자) 등록아이디, 카르텔 등록아이디, 카르텔 nft 상태 보유중
			pMmbInfo.MmbRegId, myDbmlCart.CartRegId, bcnmafiamem.NftCrdStHolding,
			myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId,
		).
		// 카르텔 투표 이미지 - 원본
		Joins(`inner join (select * from cart_vot_thumn_img where img_resol_cd = ?) cvti
                   on cvti.cart_vot_reg_id = cv.cart_vot_reg_id`, bcnmafiacart.ImgSize1)
	crdValid = votBaseInfo.Find(&cartVotBaseInfoVo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseInfo)").
			SetErrCode(bcnmafiacommon.E002230008, bcnmafiacommon.E002230008Caus, bcnmafiacommon.E002230008Msg).
			SetErr(err).
			Logfs("cartVotBaseInfoVo", cartVotBaseInfoVo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E002230009, bcnmafiacommon.E002230009Caus, bcnmafiacommon.E002230009Msg).
			Logfs("cartVotBaseInfoVo", cartVotBaseInfoVo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	if len(pRequest.UprComentNo) > 0 {
		// 상위댓글번호로 상위댓글등록아이디 조회
		err = db.Table(`(select * from cart_vot_coment where coment_no = ? and del_yn = ?) cart_vot_coment`, pRequest.UprComentNo, bcnmafiacart.FlagN).
			Limit(1).Find(&uprComment).Error
		if err != nil {
			encNew.SetTag("CartVotInfoInq --> Find(&uprComment)").
				SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).
				SetErr(err).
				Logfs("uprComment", uprComment)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if len(uprComment.ComentRegId) < 1 {
			encNew.SetTag("CartVotInfoInq --> Find(&uprComment)").
				SetErrCode(bcnmafiacommon.E001201067, bcnmafiacommon.E001201067Caus, bcnmafiacommon.E001201067Msg).
				Logfs("uprComment", uprComment)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		// 댓글 하위 답글은 동일 레빌(답글에 답글도 그 하위도 모두 동일)
		commentLvl = bcnmafiacart.ReplyCommentLevel
	}

	// 댓글 등록 비활성화 확인
	if IsSameString(cartVotBaseInfoVo.ComentWrtgYn, bcnmafiacart.FlagN) {
		encNew.SetTag("CartVotInfoInq --> IsSame(cartVotBaseInfoVo.ComentWrtgYn, bcnmafiacart.FlagN)").
			SetErrCode(bcnmafiacommon.E001201095, bcnmafiacommon.E001201095Caus, bcnmafiacommon.E001201095Msg).
			Logfs("uprComment", uprComment)
		return reply, false, encNew.Code(), encNew.Msg()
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

	// insert할 댓글 초기화
	comment.Init()
	comment.CartVotRegId = cartVotBaseInfoVo.CartVotRegId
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
		encNew.SetTag("CartVotInfoInq --> Find(&comment)").
			SetErrCode(bcnmafiacommon.E001201068, bcnmafiacommon.E001201068Caus, bcnmafiacommon.E001201068Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&comment)").
			SetErrCode(bcnmafiacommon.E001201069, bcnmafiacommon.E001201069Caus, bcnmafiacommon.E001201069Msg).
			Logfs("comment", comment)
	}
	crdValid = nil

	reply.ComentNo = comment.ComentNo

	return reply, true, "", ""
}

// CartVotComentChg : VTG-03-007 카르텔 투표 댓글 수정
// @Summary :
// @Description :
func CartVotComentChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentChgReq) (
	reply bmlmafiavtg.CartVotComentChgReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart dbmlmafiacart.Cart
		//myDbmlCartVot         dbmlmafiacart.CartVot
		//myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd
		comment dbmlmafiacart.CartVotComent

		cartVotBaseInfoVo bmlmafiavtg.CartVotBaseInfoVo
		prtsComentRegId   string

		votBaseInfo, crdValid *gorm.DB
		enc, encNew           *utility.ErrNCode
		err                   error
		srvrTime              time.Time
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 기본정보 조회 - 투표 진행 중만 조회
	myDbmlCart, _, _, _, _, _ = getVotNAuthWithCheckVotSt(
		db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo, pRequest.CartVotNo, []string{bcnmafiacart.CartVotStIng, bcnmafiacart.CartVotStEnd})
	if encNew.ErrCode() != nil {
		// 투표 종료도 조회 가능하기 때문에 종료가 아닌 경우에만 오류
		if !IsSameString(encNew.Code(), bcnmafiacommon.E002230006) {
			return reply, false, encNew.Code(), encNew.Msg()
		}
	}

	//encNew.Loggingf("CartVotInfoInq --> getVotNAuth()",
	//	"myDbmlCart", myDbmlCart,
	//	"myDbmlCartVotBrd", myDbmlCartVotBrd,
	//	"myDbmlCartVot", myDbmlCartVot,
	//	"myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo,
	//	"mmbInfo", mmbInfo,
	//	"myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 카르텔 투표 기본 정보 조회
	votBaseInfo = db.Select(`cv.cart_vot_reg_id									CartVotRegId
						 , cv.cart_vot_no												CartVotNo
						 , cv.cart_vot_st_cd                                           CartVotStCd
						 , cv.vot_title                                                VotTitle
						 , cv.vot_ctt                                                  VotCtt
						 , cv.vot_strdt                                                VotStrdt
						 , cv.vot_enddt                                                VotEnddt
						 , cv.plrty_cho_yn                                             PlrtyChoYn
						 , cv.coment_wrtg_yn                                           ComentWrtgYn
						 , cv.annym_vot_yn                                             AnnymVotYn
						 , cv.vot_prtprt_mark_cd                                       VotPrtprtMarkCd
						 , ifnull(cv.vot_ptcn_cnt, 0)                                  VotPtcnCnt
						, micmg.cart_mmb_grd_no                                       RqsrAuthGrdNo
						, micmg.cart_mmb_dv_cd                                        RqsrAuthGrdCd
						-- 투표가 진행중이고 기간내일 때만 불가여부 확인 가능함
						, if(cv.cart_vot_st_cd = ? and now() >= cv.vot_strdt and now() <= cv.vot_enddt
							, if(isnull(nullif(micmg.cart_mmb_grd_reg_id, '')), ?, ?)
							, ?
							)														RqsrVotPtcnGrdUablYn
						, if(isnull(nullif(mcvpi.mmb_reg_id, '')), ?, ?)          	RqsrVotPtcnCpltYn
						, if(cn.nftcnt < 1, ?, ?)									RqsrNftHoldYn
						, cvti.img_resol_cd											ImgResolCd
						, cvti.file_logic_path										VotOrgImgUrl
						`,
		// 요청자투표참여등급불가여부 투표상태진행중이고, 기간내이면 투표 가능 등급인 경우를 확인
		bcnmafiacart.CartVotStIng, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagN,
		// 카르텔투표게시판관리가능여부
		bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		// 카르텔 nft 보유여부 - 1이하이면 N, 1이상이면 Y
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
		// 카르텔 투표 - 투표 상태코드가 어떻든 조회하면 됨
		Joins(`inner join (select * from cart_vot where cart_vot_no = ?) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, pRequest.CartVotNo).
		// 카르텔 투표 권한
		Joins(`inner join cart_vot_auth cva
                    on cva.cart_vot_reg_id = cv.cart_vot_reg_id`).
		// 요청자의 카르텔 가입 정보
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id
						and mnci.cart_mmb_grd_reg_id = cva.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 요청자 회원 정보
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
		// 요청자의 카르텔 등급
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                   on micmg.cart_reg_id = cvb.cart_reg_id
                       and micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
                       and cva.cart_mmb_grd_reg_id = micmg.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 요청자의 카르텔 투표 참여 정보
		Joins(`left join (select * from mmb_cart_vot_ptcn_info where mmb_reg_id = ?) mcvpi
                   on mcvpi.mmb_reg_id = mnci.mmb_reg_id
                       and mcvpi.cart_vot_reg_id = cv.cart_vot_reg_id`, pMmbInfo.MmbRegId).
		// 요청자의 카르텔 nft 보유 여부
		Joins(`left join (select cn.cart_reg_id, cn.cur_ownr_mmb_reg_id, count(*) nftcnt from (select * from cart_nft where cur_ownr_mmb_reg_id = ? and cart_reg_id = ? and cart_nft_st_cd = ?) cn
								 inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
								on mnci.cart_reg_id = cn.cart_reg_id
										and cn.cur_ownr_mmb_reg_id = mnci.mmb_reg_id) cn
					on cn.cart_reg_id = c.cart_reg_id
						and cn.cur_ownr_mmb_reg_id = mi.mmb_reg_id`,
			// 카르텔 nft - 카르텔 nft 소유자(요청자) 등록아이디, 카르텔 등록아이디, 카르텔 nft 상태 보유중
			pMmbInfo.MmbRegId, myDbmlCart.CartRegId, bcnmafiamem.NftCrdStHolding,
			myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId,
		).
		// 카르텔 투표 이미지 - 원본
		Joins(`inner join (select * from cart_vot_thumn_img where img_resol_cd = ?) cvti
                   on cvti.cart_vot_reg_id = cv.cart_vot_reg_id`, bcnmafiacart.ImgSize1)
	crdValid = votBaseInfo.Find(&cartVotBaseInfoVo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseInfo)").
			SetErrCode(bcnmafiacommon.E002230008, bcnmafiacommon.E002230008Caus, bcnmafiacommon.E002230008Msg).
			SetErr(err).
			Logfs("cartVotBaseInfoVo", cartVotBaseInfoVo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E002230009, bcnmafiacommon.E002230009Caus, bcnmafiacommon.E002230009Msg).
			Logfs("cartVotBaseInfoVo", cartVotBaseInfoVo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 댓글등록아이디 조회, 권한 : 본인만 가능
	err = db.Table(`(select * from cart_vot_coment where coment_no = ?) cart_vot_coment`, pRequest.ComentNo).
		Joins(`inner join (select * from cart_vot where cart_vot_reg_id = ?) cv
					on cv.cart_vot_reg_id = cart_vot_coment.cart_vot_reg_id`, comment.CartVotRegId).
		Limit(1).Find(&comment).Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).
			SetErr(err).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if len(comment.ComentRegId) < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201070, bcnmafiacommon.E001201070Caus, bcnmafiacommon.E001201070Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if strings.Compare(comment.DelYn, bcnmafiacart.FlagY) == 0 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201071, bcnmafiacommon.E001201071Caus, bcnmafiacommon.E001201071Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if strings.Compare(comment.MmbRegId, pMmbInfo.MmbRegId) != 0 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201072, bcnmafiacommon.E001201072Caus, bcnmafiacommon.E001201072Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	comment.Coment, enc = getValidTrimCommentV110(pMmbInfo, pRequest.Coment)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	comment.ComentImgUrl = pRequest.ComentImgUrl
	comment.PrtsComentRegId = prtsComentRegId
	comment.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> Updates(&comment)", comment)
	crdValid = db.Updates(&comment)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Updates(&comment)").
			SetErrCode(bcnmafiacommon.E001201073, bcnmafiacommon.E001201073Caus, bcnmafiacommon.E001201073Msg).
			SetErr(err).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotInfoInq --> Updates(&comment)").
			SetErrCode(bcnmafiacommon.E001201074, bcnmafiacommon.E001201074Caus, bcnmafiacommon.E001201074Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// CartVotComentDel : VTG-03-008 카르텔 투표 댓글 삭제
// @Summary :
// @Description :
func CartVotComentDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentDelReq) (
	reply bmlmafiavtg.CartVotComentDelReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart dbmlmafiacart.Cart
		//myDbmlCartVot         dbmlmafiacart.CartVot
		//myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd
		comment dbmlmafiacart.CartVotComent

		cartVotBaseInfoVo bmlmafiavtg.CartVotBaseInfoVo

		votBaseInfo, crdValid *gorm.DB
		encNew                *utility.ErrNCode
		err                   error
		srvrTime              time.Time
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 기본정보 조회 - 투표 진행 중만 조회
	myDbmlCart, _, _, _, _, _ = getVotNAuthWithCheckVotSt(
		db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo, pRequest.CartVotNo, []string{bcnmafiacart.CartVotStIng, bcnmafiacart.CartVotStEnd})
	if encNew.ErrCode() != nil {
		// 투표 종료도 조회 가능하기 때문에 종료가 아닌 경우에만 오류
		if !IsSameString(encNew.Code(), bcnmafiacommon.E002230006) {
			return reply, false, encNew.Code(), encNew.Msg()
		}
	}

	//encNew.Loggingf("CartVotInfoInq --> getVotNAuth()",
	//	"myDbmlCart", myDbmlCart,
	//	"myDbmlCartVotBrd", myDbmlCartVotBrd,
	//	"myDbmlCartVot", myDbmlCartVot,
	//	"myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo,
	//	"mmbInfo", mmbInfo,
	//	"myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 카르텔 투표 기본 정보 조회
	votBaseInfo = db.Select(`cv.cart_vot_reg_id									CartVotRegId
						 , cv.cart_vot_no												CartVotNo
						 , cv.cart_vot_st_cd                                           CartVotStCd
						 , cv.vot_title                                                VotTitle
						 , cv.vot_ctt                                                  VotCtt
						 , cv.vot_strdt                                                VotStrdt
						 , cv.vot_enddt                                                VotEnddt
						 , cv.plrty_cho_yn                                             PlrtyChoYn
						 , cv.coment_wrtg_yn                                           ComentWrtgYn
						 , cv.annym_vot_yn                                             AnnymVotYn
						 , cv.vot_prtprt_mark_cd                                       VotPrtprtMarkCd
						 , ifnull(cv.vot_ptcn_cnt, 0)                                  VotPtcnCnt
						, micmg.cart_mmb_grd_no                                       RqsrAuthGrdNo
						, micmg.cart_mmb_dv_cd                                        RqsrAuthGrdCd
						-- 투표가 진행중이고 기간내일 때만 불가여부 확인 가능함
						, if(cv.cart_vot_st_cd = ? and now() >= cv.vot_strdt and now() <= cv.vot_enddt
							, if(isnull(nullif(micmg.cart_mmb_grd_reg_id, '')), ?, ?)
							, ?
							)														RqsrVotPtcnGrdUablYn
						, if(isnull(nullif(mcvpi.mmb_reg_id, '')), ?, ?)          	RqsrVotPtcnCpltYn
						, if(cn.nftcnt < 1, ?, ?)									RqsrNftHoldYn
						, cvti.img_resol_cd											ImgResolCd
						, cvti.file_logic_path										VotOrgImgUrl
						`,
		// 요청자투표참여등급불가여부 투표상태진행중이고, 기간내이면 투표 가능 등급인 경우를 확인
		bcnmafiacart.CartVotStIng, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagN,
		// 카르텔투표게시판관리가능여부
		bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		// 카르텔 nft 보유여부 - 1이하이면 N, 1이상이면 Y
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
		// 카르텔 투표 - 투표 상태코드가 어떻든 조회하면 됨
		Joins(`inner join (select * from cart_vot where cart_vot_no = ?) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, pRequest.CartVotNo).
		// 카르텔 투표 권한
		Joins(`inner join cart_vot_auth cva
                    on cva.cart_vot_reg_id = cv.cart_vot_reg_id`).
		// 요청자의 카르텔 가입 정보
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id
						and mnci.cart_mmb_grd_reg_id = cva.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 요청자 회원 정보
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
		// 요청자의 카르텔 등급
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                   on micmg.cart_reg_id = cvb.cart_reg_id
                       and micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
                       and cva.cart_mmb_grd_reg_id = micmg.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 요청자의 카르텔 투표 참여 정보
		Joins(`left join (select * from mmb_cart_vot_ptcn_info where mmb_reg_id = ?) mcvpi
                   on mcvpi.mmb_reg_id = mnci.mmb_reg_id
                       and mcvpi.cart_vot_reg_id = cv.cart_vot_reg_id`, pMmbInfo.MmbRegId).
		// 요청자의 카르텔 nft 보유 여부
		Joins(`left join (select cn.cart_reg_id, cn.cur_ownr_mmb_reg_id, count(*) nftcnt from (select * from cart_nft where cur_ownr_mmb_reg_id = ? and cart_reg_id = ? and cart_nft_st_cd = ?) cn
								 inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
								on mnci.cart_reg_id = cn.cart_reg_id
										and cn.cur_ownr_mmb_reg_id = mnci.mmb_reg_id) cn
					on cn.cart_reg_id = c.cart_reg_id
						and cn.cur_ownr_mmb_reg_id = mi.mmb_reg_id`,
			// 카르텔 nft - 카르텔 nft 소유자(요청자) 등록아이디, 카르텔 등록아이디, 카르텔 nft 상태 보유중
			pMmbInfo.MmbRegId, myDbmlCart.CartRegId, bcnmafiamem.NftCrdStHolding,
			myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId,
		).
		// 카르텔 투표 이미지 - 원본
		Joins(`inner join (select * from cart_vot_thumn_img where img_resol_cd = ?) cvti
                   on cvti.cart_vot_reg_id = cv.cart_vot_reg_id`, bcnmafiacart.ImgSize1)
	crdValid = votBaseInfo.Find(&cartVotBaseInfoVo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseInfo)").
			SetErrCode(bcnmafiacommon.E002230008, bcnmafiacommon.E002230008Caus, bcnmafiacommon.E002230008Msg).
			SetErr(err).
			Logfs("cartVotBaseInfoVo", cartVotBaseInfoVo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E002230009, bcnmafiacommon.E002230009Caus, bcnmafiacommon.E002230009Msg).
			Logfs("cartVotBaseInfoVo", cartVotBaseInfoVo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 댓글등록아이디 조회, 권한 : 본인만 가능
	err = db.Table(`(select * from cart_vot_coment where coment_no = ?) cart_vot_coment`, pRequest.ComentNo).
		Joins(`inner join (select * from cart_vot where cart_vot_reg_id = ?) cv
					on cv.cart_vot_reg_id = cart_vot_coment.cart_vot_reg_id`, comment.CartVotRegId).
		Limit(1).Find(&comment).Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).
			SetErr(err).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if len(comment.ComentRegId) < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201070, bcnmafiacommon.E001201070Caus, bcnmafiacommon.E001201070Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if strings.Compare(comment.DelYn, bcnmafiacart.FlagY) == 0 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201071, bcnmafiacommon.E001201071Caus, bcnmafiacommon.E001201071Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if strings.Compare(comment.MmbRegId, pMmbInfo.MmbRegId) != 0 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201072, bcnmafiacommon.E001201072Caus, bcnmafiacommon.E001201072Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 댓글 삭제
	comment.DelYn = bcnmafiacart.FlagY
	comment.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentChg --> Updates(&comment)", comment)
	crdValid = db.Updates(&comment)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Updates(&comment)").
			SetErrCode(bcnmafiacommon.E001201073, bcnmafiacommon.E001201073Caus, bcnmafiacommon.E001201073Msg).
			SetErr(err).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotInfoInq --> Updates(&comment)").
			SetErrCode(bcnmafiacommon.E001201074, bcnmafiacommon.E001201074Caus, bcnmafiacommon.E001201074Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// CartVotComentDcl : VTG-03-009 카르텔 투표 댓글 신고
// @Summary :
// @Description :
func CartVotComentDcl(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentDclReq) (
	reply bmlmafiavtg.CartVotComentDclReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart dbmlmafiacart.Cart
		//myDbmlCartVot         dbmlmafiacart.CartVot
		//myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd
		comment dbmlmafiacart.CartVotComent

		cartVotBaseInfoVo bmlmafiavtg.CartVotBaseInfoVo

		votBaseInfo, crdValid *gorm.DB
		encNew                *utility.ErrNCode
		err                   error
		//srvrTime              time.Time
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 기본정보 조회
	myDbmlCart, _, _, _, _, _ = getVotNAuthWithCheckOpenVot(
		db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo, pRequest.CartVotNo)
	if encNew.ErrCode() != nil {
		// 투표 종료도 조회 가능하기 때문에 종료가 아닌 경우에만 오류
		if !IsSameString(encNew.Code(), bcnmafiacommon.E002230006) {
			return reply, false, encNew.Code(), encNew.Msg()
		}
	}

	//encNew.Loggingf("CartVotInfoInq --> getVotNAuth()",
	//	"myDbmlCart", myDbmlCart,
	//	"myDbmlCartVotBrd", myDbmlCartVotBrd,
	//	"myDbmlCartVot", myDbmlCartVot,
	//	"myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo,
	//	"mmbInfo", mmbInfo,
	//	"myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 카르텔 투표 기본 정보 조회
	votBaseInfo = db.Select(`cv.cart_vot_reg_id									CartVotRegId
						 , cv.cart_vot_no												CartVotNo
						 , cv.cart_vot_st_cd                                           CartVotStCd
						 , cv.vot_title                                                VotTitle
						 , cv.vot_ctt                                                  VotCtt
						 , cv.vot_strdt                                                VotStrdt
						 , cv.vot_enddt                                                VotEnddt
						 , cv.plrty_cho_yn                                             PlrtyChoYn
						 , cv.coment_wrtg_yn                                           ComentWrtgYn
						 , cv.annym_vot_yn                                             AnnymVotYn
						 , cv.vot_prtprt_mark_cd                                       VotPrtprtMarkCd
						 , ifnull(cv.vot_ptcn_cnt, 0)                                  VotPtcnCnt
						, micmg.cart_mmb_grd_no                                       RqsrAuthGrdNo
						, micmg.cart_mmb_dv_cd                                        RqsrAuthGrdCd
						-- 투표가 진행중이고 기간내일 때만 불가여부 확인 가능함
						, if(cv.cart_vot_st_cd = ? and now() >= cv.vot_strdt and now() <= cv.vot_enddt
							, if(isnull(nullif(micmg.cart_mmb_grd_reg_id, '')), ?, ?)
							, ?
							)														RqsrVotPtcnGrdUablYn
						, if(isnull(nullif(mcvpi.mmb_reg_id, '')), ?, ?)          	RqsrVotPtcnCpltYn
						, if(cn.nftcnt < 1, ?, ?)									RqsrNftHoldYn
						, cvti.img_resol_cd											ImgResolCd
						, cvti.file_logic_path										VotOrgImgUrl
						`,
		// 요청자투표참여등급불가여부 투표상태진행중이고, 기간내이면 투표 가능 등급인 경우를 확인
		bcnmafiacart.CartVotStIng, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagN,
		// 카르텔투표게시판관리가능여부
		bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		// 카르텔 nft 보유여부 - 1이하이면 N, 1이상이면 Y
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo).
		// 카르텔 투표 - 투표 상태코드가 어떻든 조회하면 됨
		Joins(`inner join (select * from cart_vot where cart_vot_no = ?) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, pRequest.CartVotNo).
		// 카르텔 투표 권한
		Joins(`inner join cart_vot_auth cva
                    on cva.cart_vot_reg_id = cv.cart_vot_reg_id`).
		// 요청자의 카르텔 가입 정보
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id
						and mnci.cart_mmb_grd_reg_id = cva.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 요청자 회원 정보
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.MmbStJoined, pRequest.MmbNo).
		// 요청자의 카르텔 등급
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                   on micmg.cart_reg_id = cvb.cart_reg_id
                       and micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
                       and cva.cart_mmb_grd_reg_id = micmg.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 요청자의 카르텔 투표 참여 정보
		Joins(`left join (select * from mmb_cart_vot_ptcn_info where mmb_reg_id = ?) mcvpi
                   on mcvpi.mmb_reg_id = mnci.mmb_reg_id
                       and mcvpi.cart_vot_reg_id = cv.cart_vot_reg_id`, pMmbInfo.MmbRegId).
		// 요청자의 카르텔 nft 보유 여부
		Joins(`left join (select cn.cart_reg_id, cn.cur_ownr_mmb_reg_id, count(*) nftcnt from (select * from cart_nft where cur_ownr_mmb_reg_id = ? and cart_reg_id = ? and cart_nft_st_cd = ?) cn
								 inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
								on mnci.cart_reg_id = cn.cart_reg_id
										and cn.cur_ownr_mmb_reg_id = mnci.mmb_reg_id) cn
					on cn.cart_reg_id = c.cart_reg_id
						and cn.cur_ownr_mmb_reg_id = mi.mmb_reg_id`,
			// 카르텔 nft - 카르텔 nft 소유자(요청자) 등록아이디, 카르텔 등록아이디, 카르텔 nft 상태 보유중
			pMmbInfo.MmbRegId, myDbmlCart.CartRegId, bcnmafiamem.NftCrdStHolding,
			myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId,
		).
		// 카르텔 투표 이미지 - 원본
		Joins(`inner join (select * from cart_vot_thumn_img where img_resol_cd = ?) cvti
                   on cvti.cart_vot_reg_id = cv.cart_vot_reg_id`, bcnmafiacart.ImgSize1)
	crdValid = votBaseInfo.Find(&cartVotBaseInfoVo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseInfo)").
			SetErrCode(bcnmafiacommon.E002230008, bcnmafiacommon.E002230008Caus, bcnmafiacommon.E002230008Msg).
			SetErr(err).
			Logfs("cartVotBaseInfoVo", cartVotBaseInfoVo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E002230009, bcnmafiacommon.E002230009Caus, bcnmafiacommon.E002230009Msg).
			Logfs("cartVotBaseInfoVo", cartVotBaseInfoVo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 댓글등록아이디 조회, 권한 : 본인만 가능
	err = db.Table(`(select * from cart_vot_coment where coment_no = ?) cart_vot_coment`, pRequest.ComentNo).
		Joins(`inner join (select * from cart_vot where cart_vot_reg_id = ?) cv
					on cv.cart_vot_reg_id = cart_vot_coment.cart_vot_reg_id`, comment.CartVotRegId).
		Limit(1).Find(&comment).Error
	if err != nil {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).
			SetErr(err).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if len(comment.ComentRegId) < 1 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201070, bcnmafiacommon.E001201070Caus, bcnmafiacommon.E001201070Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if strings.Compare(comment.DelYn, bcnmafiacart.FlagY) == 0 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201071, bcnmafiacommon.E001201071Caus, bcnmafiacommon.E001201071Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if strings.Compare(comment.MmbRegId, pMmbInfo.MmbRegId) != 0 {
		encNew.SetTag("CartVotInfoInq --> Find(&cartVotBaseNAuthInfo)").
			SetErrCode(bcnmafiacommon.E001201072, bcnmafiacommon.E001201072Caus, bcnmafiacommon.E001201072Msg).
			Logfs("comment", comment)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	//// 회원 게시물 댓글 신고 schema
	//commentDcl.ComentRegId = comment.ComentRegId
	//commentDcl.MmbRegId = pMmbInfo.MmbRegId
	//// 게시물신고사유코드 검사
	//b, e := ExistComCd(db, bcnmafiacart.CdGrpIdComentDclRsn, pRequest.ComentDclRsnCd)
	//if !b {
	//	enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> pRequest.ComentDclRsnCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
	//	return reply, false, enc.Code(), enc.Msg()
	//}
	//commentDcl.ComentDclRsnCd = pRequest.ComentDclRsnCd
	//commentDcl.Rptdt = srvrTime
	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentDcl --> upsert(&commentDcl)", commentDcl)
	//// 댓글신고사유코드 upsert
	//crdValid = db.Clauses(clause.OnConflict{
	//	Columns:   []clause.Column{{Name: "coment_reg_id"}, {Name: "mmb_reg_id"}},
	//	DoUpdates: clause.AssignmentColumns([]string{"coment_dcl_rsn_cd"}),
	//}).Create(&commentDcl)
	//err = crdValid.Error
	//if err != nil {
	//	enc = enc.NewTxSuccess(pMmbInfo, "PostComentDcl --> upsert(&commentDcl)", bcnmafiacommon.E001201077, bcnmafiacommon.E001201077Caus, bcnmafiacommon.E001201077Msg, err)
	//	return reply, false, enc.Code(), enc.Msg()
	//}
	//if crdValid.RowsAffected < 1 {
	//	enc = enc.NewTxSuccess(pMmbInfo, "PostComentDcl --> upsert(&commentDcl)", bcnmafiacommon.E001201078, bcnmafiacommon.E001201078Caus, bcnmafiacommon.E001201078Msg, nil)
	//	return reply, false, enc.Code(), enc.Msg()
	//}
	//crdValid = nil

	return reply, true, "", ""
}

// CartVotMmbListSrtMenuInq : VTG-03-010 카르텔 투표 회원 목록 정렬 메뉴 조회
// @Summary :
// @Description :
func CartVotMmbListSrtMenuInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotMmbListSrtMenuInqReq) (
	reply bmlmafiavtg.CartVotMmbListSrtMenuInqReply, yn bool, errCd string, errMsg string) {

	var (
		comCdInfo dbmlmafiacommon.ComCdInfo

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	crdValid = db.Select(`com_cd    SrtCd
							 , srt_seq   SrtIdx
							 , com_cd_nm MenuNm`).
		Model(&comCdInfo).
		Where(`com_cd_grp_id = ?`, bcnmafiacart.CartVotMmbListSrtGrpCd).
		Order(`srt_seq asc`)
	crdValid = crdValid.Find(&reply.SrtMenuList)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotMmbListSrtMenuInq --> Find(&reply.SrtMenuList)").
			SetErrCode(bcnmafiacommon.E002230031, bcnmafiacommon.E002230031Caus, bcnmafiacommon.E002230031Msg).
			SetErr(err).
			Logfs("reply.SrtMenuList", reply.SrtMenuList)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 투표 전택지가 없을 경우 투표할 수 없음
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotMmbListSrtMenuInq --> Find(&reply.SrtMenuList)").
			SetErrCode(bcnmafiacommon.E002230032, bcnmafiacommon.E002230032Caus, bcnmafiacommon.E002230032Msg).
			SetErr(err).
			Logfs("reply.SrtMenuList", reply.SrtMenuList)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// UsrCartVotBrdDtlsInq : VTG-03-012 카르텔 투표 댓글 목록 조회
// @Summary :
// @Description :
func UsrCartVotBrdDtlsInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdDtlsInqReq) (
	reply bmlmafiavtg.CartVotBrdDtlsInqReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart dbmlmafiacart.Cart
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		myDbmlCartMmbGrd dbmlmafiacart.CartMmbGrd

		cartVotBrd     dbmlmafiacart.CartVotBrd
		cartVotBrdAuth dbmlmafiacart.CartVotBrdAuth

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error

		isAuthAdmin string // 운영자 관리 권한 여부
	)

	isAuthAdmin = bcnmafiacart.FlagN
	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 투표 게시판 조회 권한을 확인
	myDbmlCart, _, _, myDbmlCartMmbGrd = getCartNNtryNMmbGrdWithCheckRead(db, pMmbInfo, encNew, pRequest.CartNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 카르텔 투표 게시판 조회
	cartVotBrd.CartRegId = myDbmlCart.CartRegId
	cartVotBrd.CartVotBrdNo = pRequest.CartVotBrdNo
	crdValid = db.Find(&cartVotBrd, cartVotBrd)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdDtlsInq --> Find(&cartVotBrd, cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210004, bcnmafiacommon.E002210004Caus, bcnmafiacommon.E002210004Msg).
			SetErr(err).
			Logfs("cartVotBrd", cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("CartVotBrdDtlsInq --> Find(&cartVotBrd, cartVotBrd)").
			SetErrCode(bcnmafiacommon.E002210023, bcnmafiacommon.E002210023Caus, bcnmafiacommon.E002210023Msg).
			Logfs("cartVotBrd", cartVotBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	//encNew.Loggingf("CartVotBrdDtlsInq --> getCartNVotBrdNNtryNBrdAuthWithCheckMaster()", "myDbmlCart", myDbmlCart, "cartVotBrd", cartVotBrd, "myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo, "mmbInfo", mmbInfo, "myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	// 카르텔 투표 게시판 권한 목록 조회
	cartVotBrdAuth.CartVotBrdRegId = cartVotBrd.CartVotBrdRegId
	cartVotBrdAuth.CartMmbDvCd = bcnmafiacart.CartMmbDvAdmin
	crdValid = db.Find(&cartVotBrdAuth)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("CartVotBrdDtlsInq --> Find(&cartVotBrdAuths, cartVotBrdAuth)").
			SetErrCode(bcnmafiacommon.E002210014, bcnmafiacommon.E002210014Caus, bcnmafiacommon.E002210014Msg).
			SetErr(err).
			Logfs("cartVotBrdAuth", cartVotBrdAuth)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 조회된 것이 있다라면 관리 운영자 권한이 있음
	if crdValid.RowsAffected > 0 {
		isAuthAdmin = bcnmafiacart.FlagY
	}
	crdValid = nil

	reply.RqsrCartMmbGrdCd = myDbmlCartMmbGrd.CartMmbDvCd
	reply.CartVotBrdNm = cartVotBrd.BrdNm
	reply.VotRlseSettpYn = cartVotBrd.RlseYn
	reply.AdminAuthSettpYn = isAuthAdmin

	return reply, true, "", ""
}

// CartVotComentListInq : VTG-03-012 카르텔 투표 댓글 목록 조회
// @Summary : 댓글과 그의 대댓글이 연이어서 나오도록 정렬. 이 때 댓글은 시간역순이며, 대댓글들은 시간순.
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
func CartVotComentListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotComentListInqReq) (bmlmafiavtg.CartVotComentListInqReply, bool, string, string) {
	var (
		reply bmlmafiavtg.CartVotComentListInqReply

		//myDbmlCart            dbmlmafiacart.Cart
		//myDbmlCartVot         dbmlmafiacart.CartVot
		//myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 기본정보 조회 - 투표 진행 중만 조회
	_, _, _, _, _, _ = getVotNAuthWithCheckVotSt(
		db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo, pRequest.CartVotNo, []string{bcnmafiacart.CartVotStIng, bcnmafiacart.CartVotStEnd})
	if encNew.ErrCode() != nil {
		// 투표 종료도 조회 가능하기 때문에 종료가 아닌 경우에만 오류
		if !IsSameString(encNew.Code(), bcnmafiacommon.E002230006) {
			//encNew.Loggingf("!IsSame(encNew.Code(), bcnmafiacommon.E002230006)", myDbmlCart, myDbmlCartVotBrd, myDbmlCartVot, myDbmlMmbNtryCartInfo, mmbInfo, myDbmlCartMmbGrd)
			return reply, false, encNew.Code(), encNew.Msg()
		} else {
			encNew.SetErr(nil).SetErrCode("", "", "")
		}
	}

	// 게시물 조회
	reply.ComentList = CartVotCommentsInquiry(db, pMmbInfo, pRequest, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	return reply, true, "", ""
}

// CartVotCommentsInquiry 카르텔 투표 댓글 목록 조회
func CartVotCommentsInquiry(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotComentListInqReq,
	encNew *utility.ErrNCode) (reply []bmlmafiavtg.ComentList) {
	var (
		err        error
		subQFrom   *gorm.DB
		subQParent *gorm.DB
		subQChild  *gorm.DB
	)

	subQFrom = db.Select(`cvc.coment_no      				ComentNo
							, cvc.coment_reg_id
							, cvc.prts_coment_reg_id
							, cvcs.coment_no               			UprComentNo
							, mi.mmb_no            					ComentMmbNo
							, mi.mmb_st_cd							ComentMmbStCd
							, mi.nick              					ComentMmbNick
							, cvc.coment_lvl     					ComentLvl
							, mpi.file_logic_path 					ComentMmbProfNftCrdImgUrl
							, if(cvc.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', cvc.coment)         Coment
							, if(cvc.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', cvc.coment_img_url) ComentImgUrl
							, cvc.del_yn 		  					ComentDelYn
							, if(isnull(nullif(mb.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
							, cvc.regdt          					Regdt
							`).
		// 카르텔 투표 댓글
		Table(`cart_vot_coment cvc`).
		// 카르텔 투표 자식 댓글을 위한 재귀
		Joins(`left join cart_vot_coment cvcs
					on cvcs.coment_reg_id = cvc.prts_coment_reg_id`).
		// 카르텔 투표 - 투표 상태코드가 어떻든 조회하면 됨
		Joins(`inner join (select * from cart_vot where cart_vot_no = ?) cv
                    on cvc.cart_vot_reg_id = cv.cart_vot_reg_id`, pRequest.CartVotNo).
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_no = ?) cvb
    				on cvb.cart_vot_brd_reg_id = cv.cart_vot_brd_reg_id`, pRequest.CartVotBrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) c
					on c.cart_reg_id = cvb.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_info mi
					on mi.mmb_reg_id = cvc.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mi.mmb_reg_id`,
			string(CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent]))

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
		Scan(&reply).Error
	if err != nil {
		encNew.SetTag("PostCommentsInquiry --> Scan(&comments)").
			SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).
			SetErr(err)
		return
	}

	if len(reply) < 1 || reply == nil {
		reply = make([]bmlmafiavtg.ComentList, 0)
	}

	return
}

// CartVotComentInfoInq : VTG-03-013	카르텔 투표 댓글 정보 조회
// @Summary :
// @Description :
func CartVotComentInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotComentInfoInqReq) (bmlmafiavtg.CartVotComentInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiavtg.CartVotComentInfoInqReply

		//myDbmlCart            dbmlmafiacart.Cart
		//myDbmlCartVot         dbmlmafiacart.CartVot
		//myDbmlCartVotBrd      dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		//mmbInfo               dbmlmafiamem.MmbInfo
		//myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 기본정보 조회 - 투표 진행 중만 조회
	_, _, _, _, _, _ = getVotNAuthWithCheckVotSt(
		db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo, pRequest.CartVotNo, []string{bcnmafiacart.CartVotStIng, bcnmafiacart.CartVotStEnd})
	if encNew.ErrCode() != nil {
		// 투표 종료도 조회 가능하기 때문에 종료가 아닌 경우에만 오류
		if !IsSameString(encNew.Code(), bcnmafiacommon.E002230006) {
			//encNew.Loggingf("!IsSame(encNew.Code(), bcnmafiacommon.E002230006)", myDbmlCart, myDbmlCartVotBrd, myDbmlCartVot, myDbmlMmbNtryCartInfo, mmbInfo, myDbmlCartMmbGrd)
			return reply, false, encNew.Code(), encNew.Msg()
		} else {
			encNew.SetErr(nil).SetErrCode("", "", "")
		}
	}

	// 게시물 조회
	reply = CartVotCommentInquiry(db, pMmbInfo, pRequest, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	return reply, true, "", ""
}

func CartVotCommentInquiry(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotComentInfoInqReq,
	encNew *utility.ErrNCode) (reply bmlmafiavtg.ComentList) {
	var (
		err error
	)

	err = db.Select(`cvc.coment_no 										ComentNo
						, cvcs.coment_no 										UprComentNo
						, mi.mmb_no 											ComentMmbNo
						, mi.mmb_st_cd 											ComentMmbStCd
						, mi.nick 												ComentMmbNick
						, mpi.file_logic_path 									ComentMmbProfNftCrdImgUrl
						, cvc.coment_lvl 										ComentLvl
						, cvc.coment 											Coment
						, cvc.coment_img_url 									ComentImgUrl
					 	, cvc.del_yn 		  									ComentDelYn
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), 'N', 'Y') 	BlkMmbYn
						, cvc.regdt 											Regdt
						`).
		// 카르텔 투표 댓글
		Table(`(select * from cart_vot_coment where coment_no = ?) cvc`, pRequest.ComentNo).
		// 카르텔 투표 자식 댓글을 위한 재귀
		Joins(`left join cart_vot_coment cvcs
					on cvcs.coment_reg_id = cvc.prts_coment_reg_id`).
		// 카르텔 투표 - 투표 상태코드가 어떻든 조회하면 됨
		Joins(`inner join (select * from cart_vot where cart_vot_no = ?) cv
                    on cvc.cart_vot_reg_id = cv.cart_vot_reg_id`, pRequest.CartVotNo).
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_no = ?) cvb
    				on cvb.cart_vot_brd_reg_id = cv.cart_vot_brd_reg_id`, pRequest.CartVotBrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) c
					on c.cart_reg_id = cvb.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_ntry_cart_info
					on cvb.cart_reg_id = mmb_ntry_cart_info.cart_reg_id
					and mmb_ntry_cart_info.mmb_reg_id = cvc.mmb_reg_id`).
		Joins(`inner join mmb_info mi
					on mi.mmb_reg_id = mmb_ntry_cart_info.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mi.mmb_reg_id`,
			string(CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent])).
		Limit(1).Find(&reply).Error
	if err != nil {
		encNew.SetTag("PostCommentInquiry --> Find(&reply)").
			SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).
			SetErr(err)
		return
	}
	// 차단회원의 게시물은 조회 불가
	if strings.Compare(reply.BlkMmbYn, bcnmafiacart.FlagY) == 0 {
		encNew.SetTag("PostCommentInquiry --> Compare(reply.BlkMmbYn, bcnmafiacart.FlagY)").
			SetErrCode(bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg).Log()
		return
	}
	return
}
