package bizpubmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiavtg "bcapi/com/bizmodels/mafia/vtg"
	bmlpubmafiavtg "bcapi/com/bizmodels/pubmafia/vtg"
	"bcapi/com/bizservice/bizmafiaservice"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

// CartVotBrdListInq : VTG-01-001 카르텔 투표 게시판 목록 조회
// @Summary :
// @Description :
func CartVotBrdListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlpubmafiavtg.CartVotBrdListInqReq) (
	reply bmlmafiavtg.CartVotBrdListInqReply, yn bool, errCd string, errMsg string) {
	var (
		cartVotBrd  dbmlmafiacart.CartVotBrd
		cartVotBrds []dbmlmafiacart.CartVotBrd

		list      []bmlmafiavtg.MmbGrdCdNCartVotBrdList
		brdRlseYn string

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 비회원은 비공개인 투표는 볼 수 없음
	brdRlseYn = bcnmafiacart.FlagY

	crdValid = db.Select(`cvb.cart_vot_brd_no                                 BrdNo
							 , cvb.brd_nm                                           BrdNm
							 , cvb.srt_seq                                          BrdSrtSeq
							 , 'N' 	AdminAuthSettpYn
							 , cvb.rlse_yn                                          VotRlseSettpYn`).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and rlse_yn like ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, brdRlseYn).
		Order(`cvb.srt_seq`)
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

// CartVotBrdDtlsInq : VTG-01-006 카르텔 투표 게시판 상세 조회
// @Summary :
// @Description :
func CartVotBrdDtlsInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlpubmafiavtg.CartVotBrdDtlsInqReq) (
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

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	_, myDbmlCartVotBrd = bizmafiaservice.GetCartNVotBrd4Pub(db, *pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo)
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
	pRequest *bmlpubmafiavtg.CartVotBrdPrgrListInqReq) (
	reply bmlmafiavtg.CartVotBrdPrgrListInqReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart       dbmlmafiacart.Cart
		myDbmlCartVotBrd dbmlmafiacart.CartVotBrd

		cartVotThumnImg dbmlmafiacart.CartVotThumnImg
		votThumnImgList []bmlmafiavtg.VotThumnImgPatList4CartVotInfoInqReply

		cartVotBaseVos []bmlmafiavtg.CartVotBaseVo
		cartVotIngList bmlmafiavtg.CartVotIngList

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	myDbmlCart, myDbmlCartVotBrd = bizmafiaservice.GetCartNVotBrd4Pub(db, *pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 비공개 게시판인 경우 비회원은 조회 불가
	if bizmafiaservice.IsSameString(myDbmlCartVotBrd.RlseYn, bcnmafiacart.FlagN) {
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
							 , ''    		   	RqsrAuthGrdNo
							 , ''    		   	RqsrAuthGrdCd
							 , 'N'  				RqsrVotPtcnPosbYn
							 , ''  				RqsrVotPtcnUablRsn
							 , ''    		   	RqsrVotPtcnStNm
							 , 'N'   		    RqsrVotPtcnCpltYn
							 , ?     		   	RqsrVotPtcnDtm
							 , 'N' 				CartVotBrdMgntPosbYn`, nil).
		// 카르텔
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		// 미가입자는 공개 게시판만 조회
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ? and rlse_yn = ?) cvb
		           on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo, bcnmafiacart.FlagY).
		// 카르텔 투표
		Joins(`inner join (select * from cart_vot where cart_vot_st_cd = ? and (now() >= vot_strdt and now() <= vot_enddt)) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, bcnmafiacart.CartVotStIng).
		// 카르텔투표상태코드명
		Joins(`inner join com_cd_info votstcdcci
                    on votstcdcci.com_cd = cv.cart_vot_st_cd`).
		// 카르텔 투표 이미지 - 원본
		Joins(`left join (select * from cart_vot_thumn_img where img_resol_cd = ?) cvti
                   on cvti.cart_vot_reg_id = cv.cart_vot_reg_id`, bcnmafiacart.ImgSize1)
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
		cartVotIngList.CartVotBaseList.VotThumnImg.ImgResolCd = string(bizmafiaservice.CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotListMainCover])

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

	// 카르텔 투표 썸네일이 없는 경우
	if len(reply.CartVotList) < 1 || reply.CartVotList == nil {
		reply.CartVotList = make([]bmlmafiavtg.CartVotIngList, 0)
	}

	return reply, true, "", ""
}

// CartVotBrdEndListInq : VTG-03-002 카르텔 투표 게시판 종료 목록 조회
// @Summary :
// @Description :
func CartVotBrdEndListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlpubmafiavtg.CartVotBrdEndListInqReq) (
	reply bmlmafiavtg.CartVotBrdEndListInqReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart       dbmlmafiacart.Cart
		myDbmlCartVotBrd dbmlmafiacart.CartVotBrd

		cartVotThumnImg dbmlmafiacart.CartVotThumnImg
		votThumnImgList []bmlmafiavtg.VotThumnImgPatList4CartVotInfoInqReply

		cartVotBaseVos []bmlmafiavtg.CartVotBaseVo
		cartVotEndList bmlmafiavtg.CartVotEndList

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	myDbmlCart, myDbmlCartVotBrd = bizmafiaservice.GetCartNVotBrd4Pub(db, *pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 비공개 게시판인 경우 비회원은 조회 불가
	if bizmafiaservice.IsSameString(myDbmlCartVotBrd.RlseYn, bcnmafiacart.FlagN) {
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
							 , ''                       RqsrAuthGrdNo
							 , ''                       RqsrAuthGrdCd
							 , 'N'  						RqsrVotPtcnPosbYn
							 , ''  						RqsrVotPtcnUablRsn
							 , ''       				RqsrVotPtcnStNm
							 , 'N'         				RqsrVotPtcnCpltYn
							 , ?                        RqsrVotPtcnDtm
							 , 'N' 						CartVotBrdMgntPosbYn`, nil).
		// 카르텔
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		// 미가입자는 공개 게시판만 조회
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ? and rlse_yn = ?) cvb
		           on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo, bcnmafiacart.FlagY).
		// 카르텔 투표
		Joins(`inner join (select * from cart_vot where cart_vot_st_cd = ?) cv
                    on cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id`, bcnmafiacart.CartVotStEnd).
		// 카르텔투표상태코드명
		Joins(`inner join com_cd_info votstcdcci
                    on votstcdcci.com_cd = cv.cart_vot_st_cd`).
		// 카르텔 투표 이미지 - 원본
		Joins(`left join (select * from cart_vot_thumn_img where img_resol_cd = ?) cvti
                   on cvti.cart_vot_reg_id = cv.cart_vot_reg_id`, bcnmafiacart.ImgSize1)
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
		cartVotEndList.CartVotBaseList.VotThumnImg.ImgResolCd = string(bizmafiaservice.CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotListMainCover])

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

	return reply, true, "", ""
}

// CartVotInfoInq : VTG-03-003 카르텔 투표 정보 조회
// @Summary :
// @Description :
func CartVotInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlpubmafiavtg.CartVotInfoInqReq) (
	reply bmlmafiavtg.CartVotInfoInqReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart dbmlmafiacart.Cart
		//myDbmlCartVot         dbmlmafiacart.CartVot
		myDbmlCartVotBrd dbmlmafiacart.CartVotBrd
		//myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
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

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	myDbmlCart, myDbmlCartVotBrd = bizmafiaservice.GetCartNVotBrd4Pub(db, *pMmbInfo, encNew, pRequest.CartNo, pRequest.CartVotBrdNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 비공개 게시판인 경우 비회원은 조회 불가
	if bizmafiaservice.IsSameString(myDbmlCartVotBrd.RlseYn, bcnmafiacart.FlagN) {
		encNew.SetTag("CartVotBrdPrgrListInq --> Find(&cartVotBaseVos)").
			SetErrCode(bcnmafiacommon.E002230018, bcnmafiacommon.E002230018Caus, bcnmafiacommon.E002230018Msg)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 카르텔 투표 정보
	votInfo = db.
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 미가입자는 공개 게시판만 조회
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ? and cart_vot_brd_no = ? and rlse_yn = ?) cvb
		           on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse, pRequest.CartVotBrdNo, bcnmafiacart.FlagY).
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
						, ''                                       RqsrAuthGrdNo
						, ''                                        RqsrAuthGrdCd
						, 'N'														RqsrVotPtcnGrdUablYn
						, 'N'          	RqsrVotPtcnCpltYn
						, 'N'									RqsrNftHoldYn
						, cvti.img_resol_cd											ImgResolCd
						, cvti.file_logic_path										VotOrgImgUrl
						`).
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
	reply.VotThumnImg.ImgResolCd = string(bizmafiaservice.CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotListMainCover])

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
									, 'N'	RqsrOptoChoYn
									, opto_ctt_use_yn                                   		OptoInfoUseYn`).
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
		cartVotOptoVo.OptoThumnImg.ImgResolCd = string(bizmafiaservice.CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotOptoThumn])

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
                     , if(cvc.del_yn = ?, '', cvc.coment)         Coment
                     , if(cvc.del_yn = ?, '', cvc.coment_img_url) ComentImgUrl
					 , cvc.del_yn 		  								ComentDelYn
					 , 'N'	BlkMmbYn
                     , cvc.regdt          								Regdt`,
		bcnmafiacart.FlagN, bcnmafiacart.FlagN).
		// 카르텔 투표 댓글
		Joins(`inner join cart_vot_coment cvc
						on cvc.cart_vot_reg_id = cv.cart_vot_reg_id`).
		// 카르텔 투표 자식 댓글을 위한 재귀
		Joins(`left join cart_vot_coment cvcs
						on cvcs.coment_reg_id = cvc.prts_coment_reg_id`).
		// 카르텔 투표 댓글 작성자
		Joins(`inner join mmb_info mir
						on mir.mmb_reg_id = cvc.mmb_reg_id`).
		// 댓글 작성자의 프로필
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
					on mmb_prof_img.mmb_reg_id = mir.mmb_reg_id`,
			bizmafiaservice.CartVtgImgSizeMap[bcnmafiamem.CntnDv(pMmbInfo.CntnDvCd)][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartVotMmbProfile])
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
