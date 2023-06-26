package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcart "bcapi/com/bizconst/mafiamng/mngcart"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
	bmlmafiamngcart "bcapi/com/bizmodels/mafiamng/mngcart"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"bcapi/lib/utility/file"
	"bcapi/lib/utility/page"
	"database/sql"
	"gorm.io/gorm"
	"path"
	"strings"
	"time"
)

// CartListInq : W-MNG-CART-06-001	카르텔 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartListInqReq
// @Return bmlmafiamngcart.CartListInqReply, bool, string, string
func CartListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartListInqReq) (bmlmafiamngcart.CartListInqReply, bool, string, string) {
	var (
		reply    bmlmafiamngcart.CartListInqReply
		cartList []bmlmafiamngcart.CartListForCartListInqReq

		cart     dbmlmafiacart.Cart
		carts    []dbmlmafiacart.Cart
		mmbInfo  dbmlmafiamem.MmbInfo
		mmbInfos []dbmlmafiamem.MmbInfo

		crdValid, subCartQry, subMiQry *gorm.DB
		sp                             *page.SimplyPageInfo

		enc *utility.ErrNCode
		err error

		srvrTime time.Time
	)

	if len(pRequest.Nick) > 0 {
		mmbInfo.Nick = pRequest.Nick
	}

	if len(pRequest.MmbNo) > 0 {
		mmbInfo.MmbNo = pRequest.MmbNo
	}

	if len(pRequest.Eml) > 0 {
		mmbInfo.Eml = pRequest.Eml
	}

	if len(pRequest.CphoneNo) > 0 {
		mmbInfo.CphoneNo = pRequest.CphoneNo
	}
	subMiQry = db.Find(&mmbInfos, &mmbInfo)

	if len(pRequest.CartNo) > 0 {
		cart.CartNo = pRequest.CartNo
	}

	if len(pRequest.CartNm) > 0 {
		cart.CartNm = pRequest.CartNm
	}

	if len(pRequest.CartStCd) > 0 {
		cart.CartStCd = pRequest.CartStCd
	}

	if len(pRequest.CartCncrnSphrCd) > 0 {
		cart.CncrnSphrCd = pRequest.CartCncrnSphrCd
	}

	if len(pRequest.NtryApvYn) > 0 {
		cart.NtryApvYn = pRequest.NtryApvYn
	}
	subCartQry = db

	// 카르텔 회원수 조건
	if pRequest.MmbCntSrchStr > 0 {
		// 회원수 마지막 값이 시작값보다 작은 수 인경우 임의로 동일값으로 처리
		if pRequest.MmbCntSrchEnd < pRequest.MmbCntSrchStr {
			pRequest.MmbCntSrchEnd = pRequest.MmbCntSrchStr
		}
		subCartQry = subCartQry.Where(`cur_mmb_cnt between ? and ?`, pRequest.MmbCntSrchStr, pRequest.MmbCntSrchEnd)
	}

	// TODO 시작, 끝 값이 정수인 경우 카르텔 레벨은 공통코드의 정렬순서와 동일한 것으로 간주하여 처리
	if pRequest.CartLvlSrchStr > 0 {
		if pRequest.CartLvlSrchEnd < pRequest.CartLvlSrchStr {
			pRequest.CartLvlSrchEnd = pRequest.CartLvlSrchStr
		}
		subCartQry = subCartQry.Where(`cart_lvl_cd in (select com_cd from com_cd_info where com_cd_grp_id = 'CA002' and (srt_seq > ? and srt_seq < ?))`,
			pRequest.CartLvlSrchStr, pRequest.CartLvlSrchEnd)
	}
	//기간 검색조건
	if len(pRequest.InqTrmStrdt) > 0 {
		// 종료일은 없는 경우 오늘날짜로 조회
		if len(pRequest.InqTrmEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.InqTrmEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}

		if strings.Compare(pRequest.CartInqTrmDvCd, bcnmafiamngmem.SrchDvPeriodRegdt) == 0 {
			subCartQry = subCartQry.Where(`date_format(regdt, ?) >= ? and date_format(regdt, ?) <= ?`,
				bcnmafiamngmem.DateSpecifiersYMD, pRequest.InqTrmStrdt, bcnmafiamngmem.DateSpecifiersYMD, pRequest.InqTrmEnddt)
		} else if strings.Compare(pRequest.CartInqTrmDvCd, bcnmafiamngmem.SrchDvPeriodModdt) == 0 {
			subCartQry = subCartQry.Where(`date_format(moddt, ?) >= ? and date_format(moddt, ?) <= ?`,
				bcnmafiamngmem.DateSpecifiersYMD, pRequest.InqTrmStrdt, bcnmafiamngmem.DateSpecifiersYMD, pRequest.InqTrmEnddt)
		}
	}
	subCartQry = subCartQry.Find(&carts, &cart)

	crdValid = db.Select(`c.cart_no			CartNo
							, c.cart_nm				CartNm
							, miadm.nick			CartOpenMmbNm
							, c.cart_st_cd
							, ccicsc.com_cd_nm		CartStNm
							, c.cur_mmb_cnt			MmbCnt
							, c.cncrn_sphr_cd
							, ccicspc.com_cd_nm		CartCncrnSphrNm
							, c.cart_lvl_cd
							, ccilvl.srt_seq		CartLvl
							, concat(c.ntry_apv_yn, '(', if(c.ntry_apv_yn = 'Y', ?, ?), ')')	NtryApvYn
							, date_format(c.regdt, ?)	Regdt
							`, bcnmafiamngcart.RtnNeed, bcnmafiamngcart.RtnNotNeed, bcnmafiamngmem.DateSpecifiersYMD).
		// 카르텔 : 카르텔 번호, 카르텔명, 카르텔상태, 카르텔관심분야, 승인여부, 회원수, 레벨의 조건이 포함된 카르텔
		Table(`(?) c`, subCartQry).
		// 카르텔 개설자 카르텔 가입 정보
		Joins(`inner join mmb_ntry_cart_info mnciadm on mnciadm.cart_reg_id = c.cart_reg_id`).
		// 카르텔 개설자 등급
		Joins(`inner join cart_mmb_grd cmg on cmg.cart_reg_id = c.cart_reg_id and mnciadm.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id and cart_mmb_dv_cd = ?`, bcnmafiamngcart.CartMmbDvMaster).
		// 카르텔 개설자 회원 정보
		Joins(`inner join mmb_info miadm on miadm.mmb_reg_id = mnciadm.mmb_reg_id`).
		// 카르텔 상태코드
		Joins(`inner join com_cd_info ccicsc on ccicsc.com_cd = c.cart_st_cd`).
		// 카르텔 관심분야
		Joins(`inner join com_cd_info ccicspc on ccicspc.com_cd = c.cncrn_sphr_cd`).
		// 카르텔 레벨
		Joins(`inner join com_cd_info ccilvl on ccilvl.com_cd = c.cart_lvl_cd`).
		// 카르텔 가입자로 검색시 카르텔가입회원정보
		Joins(`inner join mmb_ntry_cart_info mnci on mnci.cart_reg_id = c.cart_reg_id`).
		// 검색회원정보
		Joins(`inner join (?) mi on mi.mmb_reg_id = mnci.mmb_reg_id`, subMiQry).
		Group(`c.cart_reg_id`).
		// 신규 카르텔 순 정렬
		Order(`c.regdt desc`)

	err, sp = page.NewSimplyPageBySize(pRequest.PageNo, pRequest.Pagerecnum).SimplyMustNewPagination(crdValid, &cartList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartListInq --> Find(&cartList)", bcnmafiamngcommon.ME001700001, bcnmafiamngcommon.ME001700001Caus, bcnmafiamngcommon.ME001700001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.CartList = cartList
	reply.PageInfo = sp

	if len(reply.CartList) < 1 || reply.CartList == nil {
		reply.CartList = make([]bmlmafiamngcart.CartListForCartListInqReq, 0)
	}

	return reply, true, "", ""
}

// CartDtlsInfoInq : W-MNG-CART-06-002	카르텔 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoInqReq
// @Return bmlmafiamngcart.CartDtlsInfoInqReply, bool, string, string
func CartDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoInqReq) (bmlmafiamngcart.CartDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartDtlsInfoInqReply

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	crdValid = db.Select(`c.cart_no			CartNo
							, c.cart_nm				CartNm
							, miadm.nick			CartOpenMmbNm
							, c.cart_st_cd			CartStCd
							, ccicsc.com_cd_nm
							, c.cur_mmb_cnt			MmbCnt
							, c.cncrn_sphr_cd		CartCncrnSphrCd
							, ccicspc.com_cd_nm
							, c.cart_lvl_cd
							, ccilvl.srt_seq		CartLvl
							, concat(c.ntry_apv_yn, '(', if(c.ntry_apv_yn = 'Y', '필요', '불필요'), ')')	NtryApvYn
     						, ci.img_logic_path     CartImgUrl
							, ciw.img_logic_path 	CartWebImgUrl
							, cim.img_logic_path 	CartMbleImgUrl
							, cip.img_logic_path 	CartProfImgUrl
							, date_format(c.moddt, ?)	Moddt
							, date_format(c.regdt, ?)	Regdt
							`, bcnmafiamngmem.DateSpecifiersYMD, bcnmafiamngmem.DateSpecifiersYMD).
		// 카르텔 : 카르텔 번호
		Table(`(SELECT * FROM cart WHERE cart_no = ?) c`, pRequest.CartNo).
		// 카르텔 이미지 : 이미지사이즈
		Joins(`left join (select * from cart_img where img_resol_cd = ?) ci
					on ci.cart_reg_id = c.cart_reg_id`, bcnmafiamngcart.ImgSize1).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) ciw
					on ciw.cart_reg_id = c.cart_reg_id`, bcnmafiamngcart.ImgSize1920).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cim
					on cim.cart_reg_id = c.cart_reg_id`, bcnmafiamngcart.ImgSize375).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cip
					on cip.cart_reg_id = c.cart_reg_id`, bcnmafiamngcart.ImgSize60).
		// 카르텔 개설자 카르텔 가입 정보
		Joins(`inner join mmb_ntry_cart_info mnciadm on mnciadm.cart_reg_id = c.cart_reg_id`).
		// 카르텔 개설자 회원 등급
		Joins(`inner join cart_mmb_grd cmg on mnciadm.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id and cart_mmb_dv_cd = 'CA02500001'`, bcnmafiamngcart.CartMmbDvMaster).
		// 카르텔 개설자 회원 정보
		Joins(`inner join mmb_info miadm on miadm.mmb_reg_id = mnciadm.mmb_reg_id`).
		// 카르텔 상태
		Joins(`inner join com_cd_info ccicsc on ccicsc.com_cd = c.cart_st_cd`).
		// 카르텔 관심분야
		Joins(`inner join com_cd_info ccicspc on ccicspc.com_cd = c.cncrn_sphr_cd`).
		// 카르텔 레벨
		Joins(`inner join com_cd_info ccilvl on ccilvl.com_cd = c.cart_lvl_cd`).
		// 카르텔 가입일 정렬
		Order(`mnciadm.ntry_aprdt asc`).
		// 개발에서 개설자가 2명이상인 경우가 있어 필터링
		Limit(1)
	crdValid = crdValid.Find(&reply.CartDtlsInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoInq --> Find(&reply.CartDtlsInfo)", bcnmafiamngcommon.ME001700002, bcnmafiamngcommon.ME001700002Caus, bcnmafiamngcommon.ME001700002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카르텔 개설 요청정보 조회
	crdValid = db.Select(`cor.cart_open_req_no ReqNo
							, cor.cart_open_reqdt Reqdt
							, cor.mmb_reg_id
							, mi.nick RqsrNm
							, c.cart_nm CartNm
							, cor.cart_open_req_st_cd ReqStNm
							, c.cncrn_sphr_cd
							, ccisphr.com_cd_nm CncrnSphrNm
							, c.ntry_apv_yn NtryApvYn
							, cor.regdt Regdt
							`).
		// 카르텔 : 카르텔 번호
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 카르텔 개설 요청
		Joins(`left join (select * from cart_open_req) cor on cor.cart_open_req_reg_id = c.cart_open_req_reg_id`).
		// 카르텔 개설자 카르텔 가입 정보
		Joins(`inner join mmb_ntry_cart_info mnci on mnci.cart_reg_id = c.cart_reg_id and cor.mmb_reg_id = mnci.mmb_reg_id`).
		// 카르텔 개설자 회원정보
		Joins(`inner join mmb_info mi on mnci.mmb_reg_id = mi.mmb_reg_id`).
		// 카르텔 관심분야
		Joins(`inner join com_cd_info ccisphr on c.cncrn_sphr_cd = ccisphr.com_cd`)
	crdValid = crdValid.Find(&reply.CartOpenReqInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoInq --> Find(&reply.CartOpenReqInfo)", bcnmafiamngcommon.ME001700003, bcnmafiamngcommon.ME001700003Caus, bcnmafiamngcommon.ME001700003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// CartDtlsInfoSave : W-MNG-CART-06-003	카르텔 상세 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoSaveReq
// @Return bmlmafiamngcart.CartDtlsInfoSaveReply, bool, string, string
func CartDtlsInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoSaveReq) (bmlmafiamngcart.CartDtlsInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartDtlsInfoSaveReply

		cart    dbmlmafiacart.Cart
		cartImg dbmlmafiacart.CartImg

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr error
		enc        *utility.ErrNCode
		s3         *file.S3InfoForUpdateSingleDir

		targetPath, destPath string
		targetPathSlice      []string
	)

	// 카르텔 조회
	cart.CartNo = pRequest.CartNo
	crdValid = db.Find(&cart, &cart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Find(&cart, &cart)", bcnmafiamngcommon.ME001700004, bcnmafiamngcommon.ME001700004Caus, bcnmafiamngcommon.ME001700004Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Find(&cart, &cart)", bcnmafiamngcommon.ME001700006, bcnmafiamngcommon.ME001700006Caus, bcnmafiamngcommon.ME001700006Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 이미지 정보 조회
	cartImg.CartRegId = cart.CartRegId
	cartImg.ImgResolCd = bcnmafiamngcart.ImgSize1
	crdValid = db.Find(&cartImg, &cartImg)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Find(&cartImg, &cartImg)", bcnmafiamngcommon.ME001700005, bcnmafiamngcommon.ME001700005Caus, bcnmafiamngcommon.ME001700005Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Find(&cartImg, &cartImg)", bcnmafiamngcommon.ME001700007, bcnmafiamngcommon.ME001700007Caus, bcnmafiamngcommon.ME001700007Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 실제 파일 처리를 위한 s3 설정
	s3 = file.NewS3InfoForUpdateSingleDir(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// 트랜잭션 시작
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			if s3.IsBackup {
				s3.MoveFileRollback()
			}
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
			return
		}

		if enc != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				if s3.IsBackup {
					s3.MoveFileRollback()
				}
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			if s3.IsBackup {
				s3.MoveFileRollback()
			}
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiamngcommon.ME001109996, bcnmafiamngcommon.ME001109996Caus, bcnmafiamngcommon.ME001109996Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiamngcommon.ME001109995, bcnmafiamngcommon.ME001109995Caus, bcnmafiamngcommon.ME001109995Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	cart.CartNo = pRequest.CartNo
	cart.CartNm = pRequest.CartNm
	cart.CartStCd = pRequest.CartStCd
	cart.CncrnSphrCd = pRequest.CartCncrnSphrCd
	cart.NtryApvYn = pRequest.NtryApvYn
	cart.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cart.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

	crdValid = tx.Updates(&cart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Find(&cartImg, &cartImg)", bcnmafiamngcommon.ME001700008, bcnmafiamngcommon.ME001700008Caus, bcnmafiamngcommon.ME001700008Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Find(&cartImg, &cartImg)", bcnmafiamngcommon.ME001700009, bcnmafiamngcommon.ME001700009Caus, bcnmafiamngcommon.ME001700009Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청의 카르텔 이미지 경로가 DB와 다르면 업데이트 필요하며, s3에서 기존 파일을 삭제 후 업로드 하여야 함.
	if strings.Compare(pRequest.CartImgUrl, cartImg.ImgLogicPath) != 0 && strings.Compare(pRequest.CartImgUrl, "") != 0 {
		cartImg.CartRegId = cart.CartRegId
		cartImg.ImgResolCd = bcnmafiamngcart.ImgSize1

		// 기존 파일 삭제
		s3.S3Info.DeleteObject(cartImg.ImgLogicPath)
		// 삭제 성공 여부 체크하지 않음

		// 업로드된 임시 파일을 카르텔 이미지로 이동
		targetPath = strings.ReplaceAll(pRequest.CartImgUrl, s3.S3Info.GetBucketDomainUri()+"/", "")
		targetPathSlice = strings.Split(targetPath, "/")
		destPath = path.Join(bcnmafiamngmem.FileUploadCartImg, cart.CartNo, targetPathSlice[len(targetPathSlice)-1])

		cartImg.ImgLogicPath = s3.S3Info.GetBucketDomainUri() + "/" + destPath
		cartImg.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		cartImg.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

		crdValid = tx.Updates(&cartImg)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cartImg)", bcnmafiamngcommon.ME001700011, bcnmafiamngcommon.ME001700011Caus, bcnmafiamngcommon.ME001700011Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected != 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cartImg)", bcnmafiamngcommon.ME001700012, bcnmafiamngcommon.ME001700012Caus, bcnmafiamngcommon.ME001700012Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 대상 파일들을 목적지 디렉토리로 복제
		_, err = s3.S3Info.CopyObject(targetPath, destPath)
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> CopyObject(targetPath, destPath)", bcnmafiamngcommon.ME001700010, bcnmafiamngcommon.ME001700010Caus, bcnmafiamngcommon.ME001700010Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 대상 파일을 삭제 - 삭제 오류는 별도의 처리 하지 않음
		s3.S3Info.DeleteObject(pRequest.CartImgUrl)
	}

	return reply, true, "", ""
}

// CartMmbGrdPlcyListInq : W-MNG-CART-06-004	카르텔 회원 등급 정책 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartMmbGrdPlcyListInqReq
// @Return bmlmafiamngcart.CartMmbGrdPlcyListInqReply, bool, string, string
func CartMmbGrdPlcyListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartMmbGrdPlcyListInqReq) (bmlmafiamngcart.CartMmbGrdPlcyListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartMmbGrdPlcyListInqReply

		sp *page.SimplyPageInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	crdValid = db.Select(`cmg.cart_mmb_grd_no 	CartMmbGrdNo
								, cmg.cart_mmb_dv_cd
								, ccidv.com_cd_nm    	CartMmbDvNm
								, cmg.cart_mmb_grd_nm 	GrdNm
								, cmg.use_yn 			UseYn
								, cmg.base_auth_yn 		BaseAuthYn
								, cmg.auth_seq 			AuthSeq
								, cmg.nft_hold_qnt 		NftHoldQnt
								, cmg.scor 				Scor
								, cmg.regdt 			Regdt
								, cmg.regr
								, miregr.nick    		Regr
								, cmg.moddt 			Moddt
								, cmg.modifr
								, mimodifr.nick    		Modifr
								`).
		// 카르텔 : 카르텔 번호
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 카르텔 회원 등급
		Joins(`inner join cart_mmb_grd cmg on cmg.cart_reg_id = c.cart_reg_id`).
		// 카르텔 회원 구분코드
		Joins(`inner join com_cd_info ccidv on cmg.cart_mmb_dv_cd = ccidv.com_cd`).
		// 등록자
		Joins(`inner join mmb_info miregr on miregr.mmb_reg_id = cmg.regr`).
		// 수정자
		Joins(`left join mmb_info mimodifr on mimodifr.mmb_reg_id = cmg.modifr`).
		// 권한 순번 오른차순
		Order(`cmg.auth_seq asc`)

	err, sp = page.NewSimplyPageBySize(pRequest.PageNo, pRequest.Pagerecnum).SimplyMustNewPagination(crdValid, &reply.CartMmbGrdPlcyList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartMmbGrdPlcyListInq --> Find(&CartMmbGrdPlcyList)", bcnmafiamngcommon.ME001700013, bcnmafiamngcommon.ME001700013Caus, bcnmafiamngcommon.ME001700013Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	if len(reply.CartMmbGrdPlcyList) < 1 || reply.CartMmbGrdPlcyList == nil {
		reply.CartMmbGrdPlcyList = make([]bmlmafiamngcart.CartMmbGrdPlcyListForCartMmbGrdPlcyListInqReq, 0)
	}

	reply.PageInfo = sp

	return reply, true, "", ""
}

// CartMmbGrdPlcyDtlsInfoInq : W-MNG-CART-06-005	카르텔 회원 등급 정책 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartMmbGrdPlcyDtlsInfoInqReq
// @Return bmlmafiamngcart.CartMmbGrdPlcyDtlsInfoInqReply, bool, string, string
func CartMmbGrdPlcyDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartMmbGrdPlcyDtlsInfoInqReq) (bmlmafiamngcart.CartMmbGrdPlcyDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartMmbGrdPlcyDtlsInfoInqReply

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	crdValid = db.Select(`cmg.cart_mmb_grd_no 	CartMmbGrdNo
								, cmg.cart_mmb_grd_nm 	CartMmbGrdNm
								, cmg.cart_mmb_dv_cd	CartMmbDvCd
								, ccidv.com_cd_nm    	CartMmbDvNm
								, cmg.use_yn 			UseYn
								, cmg.base_auth_yn 		BaseAuthYn
								, cmg.auth_seq 			AuthSeq
								, cmg.nft_hold_qnt 		NftHoldQnt
								, cmg.scor 				Scor
								, cmg.regdt 			Regdt
								, cmg.moddt 			Moddt
								`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_mmb_grd where cart_mmb_grd_no = ?) cmg on cmg.cart_reg_id = c.cart_reg_id`, pRequest.CartMmbGrdNo).
		Joins(`inner join com_cd_info ccidv on cmg.cart_mmb_dv_cd = ccidv.com_cd`)

	crdValid = crdValid.Find(&reply)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartMmbGrdPlcyDtlsInfoInq --> Find(&reply)", bcnmafiamngcommon.ME001700014, bcnmafiamngcommon.ME001700014Caus, bcnmafiamngcommon.ME001700014Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// CartMmbGrdDtlsInfoSave : W-MNG-CART-06-006	카르텔 회원 등급 정책 상세 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartMmbGrdDtlsInfoSaveReq
// @Return bmlmafiamngcart.CartMmbGrdDtlsInfoSaveReply, bool, string, string
func CartMmbGrdDtlsInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartMmbGrdDtlsInfoSaveReq) (bmlmafiamngcart.CartMmbGrdDtlsInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartMmbGrdDtlsInfoSaveReply

		cartMmbGrd dbmlmafiacart.CartMmbGrd

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	cartMmbGrd.CartMmbGrdNo = pRequest.CartMmbGrdNo
	crdValid = db.Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 카르텔 회원 등급 : 카르텔 회원 등급 번호
		Joins(`inner join (select * from cart_mmb_grd where cart_mmb_grd_no = ?) cart_mmb_grd on cart_mmb_grd.cart_reg_id = c.cart_reg_id`, pRequest.CartMmbGrdNo)
	crdValid = crdValid.Find(&cartMmbGrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartMmbGrdDtlsInfoSave --> Find(&cartMmbGrd)", bcnmafiamngcommon.ME001700015, bcnmafiamngcommon.ME001700015Caus, bcnmafiamngcommon.ME001700015Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	cartMmbGrd.CartMmbDvCd = pRequest.CartMmbDvCd
	cartMmbGrd.CartMmbGrdNo = pRequest.CartMmbGrdNo
	cartMmbGrd.UseYn = pRequest.UseYn
	cartMmbGrd.BaseAuthYn = pRequest.BaseAuthYn
	cartMmbGrd.AuthSeq = pRequest.AuthSeq
	cartMmbGrd.NftHoldQnt = pRequest.NftHoldQnt
	cartMmbGrd.Scor = pRequest.Scor
	cartMmbGrd.Modifr = pAdmnInfo.AdmnRegId
	srvrTime, _ := utility.GetSrvrTime(db)
	cartMmbGrd.Moddt = sql.NullTime{Time: srvrTime, Valid: true}

	crdValid = db.Updates(&cartMmbGrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartMmbGrdDtlsInfoSave --> Updates(&cartMmbGrd)", bcnmafiamngcommon.ME001700016, bcnmafiamngcommon.ME001700016Caus, bcnmafiamngcommon.ME001700016Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartMmbGrdDtlsInfoSave --> Updates(&cartMmbGrd)", bcnmafiamngcommon.ME001700017, bcnmafiamngcommon.ME001700017Caus, bcnmafiamngcommon.ME001700017Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// CartBrdAuthInfoListInq : W-MNG-CART-06-007	카르텔 게시판 권한 정보 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartBrdAuthInfoListInqReq
// @Return bmlmafiamngcart.CartBrdAuthInfoListInqReply, bool, string, string
func CartBrdAuthInfoListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartBrdAuthInfoListInqReq) (bmlmafiamngcart.CartBrdAuthInfoListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartBrdAuthInfoListInqReply

		sp *page.SimplyPageInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	crdValid = db.Select(`cmg.cart_mmb_grd_no 	MmbGrdNo
								, cmg.cart_mmb_grd_nm 	MmbGrdNm
								, cb.brd_no 			BrdNo
								, cb.brd_nm 			BrdNm
								, cbai.reg 				RegAuthYn
								, cbai.inq 				InqAuthYn
								, cbai.chg 				ChgAuthYn
								, cbai.del 				DelAuthYn
								, cbai.mvg 				MvgAuthYn
								, cbai.admn_auth_yn 	AdmnAuthYn
								, cbai.regdt 			Regdt
								, cbai.regr
								, mireg.nick    		RegrNm
								, cbai.moddt 			Moddt
								, cbai.modifr
								, mimod.nick 			ModifrNm
								`).
		// 카르텔 : 카르텔 번호, 카르텔 사용중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiamngcommon.CartUsing).
		// 카르텔 게시판 : 게시판 사용중
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cb on cb.cart_reg_id = c.cart_reg_id`, bcnmafiamngcommon.CartBrdUsing).
		// 카르텔 게시판 권한 정보
		Joins(`inner join cart_brd_auth_info cbai on cbai.cart_brd_reg_id = cb.cart_brd_reg_id`).
		// 카르텔 회원 등급
		Joins(`inner join cart_mmb_grd cmg on cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`).
		// 게시자
		Joins(`inner join mmb_info mireg on cbai.regr = mireg.mmb_reg_id`).
		// 수정자
		Joins(`inner join mmb_info mimod on cbai.modifr = mimod.mmb_reg_id`).
		// 카르텔 게시판 권한 정보 등록 역순, 카르텔 게시판 권한 순번 순, 카르텔 회원 등급 순번 순
		Order(`regdt desc, srt_seq asc, cmg.auth_seq asc`)

	err, sp = page.NewSimplyPageBySize(pRequest.PageNo, pRequest.Pagerecnum).SimplyMustNewPagination(crdValid, &reply.CartBrdAuthInfoList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartBrdAuthInfoListInq --> Find(&reply.CartBrdAuthInfoList)", bcnmafiamngcommon.ME001700018, bcnmafiamngcommon.ME001700018Caus, bcnmafiamngcommon.ME001700018Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	if len(reply.CartBrdAuthInfoList) < 1 || reply.CartBrdAuthInfoList == nil {
		reply.CartBrdAuthInfoList = make([]bmlmafiamngcart.CartBrdAuthInfoListForCartBrdAuthInfoListInqReq, 0)
	}

	reply.PageInfo = sp

	return reply, true, "", ""
}

// CartBrdAuthDtlsInfoInq : W-MNG-CART-06-008	카르텔 게시판 권한 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartBrdAuthDtlsInfoInqReq
// @Return bmlmafiamngcart.CartBrdAuthDtlsInfoInqReply, bool, string, string
func CartBrdAuthDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartBrdAuthDtlsInfoInqReq) (bmlmafiamngcart.CartBrdAuthDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartBrdAuthDtlsInfoInqReply

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	crdValid = db.Select(`cmg.cart_mmb_grd_no 	MmbGrdNo
								, cmg.cart_mmb_grd_nm 	MmbGrdNm
								, cb.brd_no 			BrdNo
								, cb.brd_nm 			BrdNm
								, cbai.reg 				RegAuthYn
								, cbai.inq 				InqAuthYn
								, cbai.chg 				ChgAuthYn
								, cbai.del 				DelAuthYn
								, cbai.mvg 				MvgAuthYn
								, cbai.admn_auth_yn 	AdmnAuthYn
								, cbai.regdt 			Regdt
								, cbai.regr
								, mireg.nick    		Regr
								, cbai.moddt 			Moddt
								, cbai.modifr
								, mimod.nick 			Modifr
								`).
		// 카르텔 : 카르텔 번호, 카르텔 사용중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiamngcommon.CartUsing).
		// 카르텔 게시판 : 게시판 번호, 게시판 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ?) cb on cb.cart_reg_id = c.cart_reg_id`, pRequest.BrdNo, bcnmafiamngcommon.CartBrdUsing).
		// 카르텔 게시판 권한 정보
		Joins(`inner join cart_brd_auth_info cbai on cbai.cart_brd_reg_id = cb.cart_brd_reg_id`).
		// 카르텔 회원 등급 : 카르텔 회원 등급 번호
		Joins(`inner join (select * from cart_mmb_grd where cart_mmb_grd_no = ?) cmg on cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, pRequest.MmbGrdNo).
		// 게시자
		Joins(`inner join mmb_info mireg on cbai.regr = mireg.mmb_reg_id`).
		// 수정자
		Joins(`inner join mmb_info mimod on cbai.modifr = mimod.mmb_reg_id`)

	crdValid = crdValid.Find(&reply)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartBrdAuthInfoListInq --> Find(&reply)", bcnmafiamngcommon.ME001700019, bcnmafiamngcommon.ME001700019Caus, bcnmafiamngcommon.ME001700019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// CartBrdAuthInfoSave : W-MNG-CART-06-009	카르텔 게시판 권한 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartBrdAuthInfoSaveReq
// @Return bmlmafiamngcart.CartBrdAuthInfoSaveReply, bool, string, string
func CartBrdAuthInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartBrdAuthInfoSaveReq) (bmlmafiamngcart.CartBrdAuthInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartBrdAuthInfoSaveReply

		cartBrdAuthInfo dbmlmafiacart.CartBrdAuthInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	// 카르텔 게시판 권한 정보 조회
	crdValid = db.Select(`cbai.cart_brd_reg_id
								, cbai.cart_mmb_grd_reg_id
								, cbai.reg 				RegAuthYn
								, cbai.inq 				InqAuthYn
								, cbai.chg 				ChgAuthYn
								, cbai.del 				DelAuthYn
								, cbai.mvg 				MvgAuthYn
								, cbai.admn_auth_yn 	AdmnAuthYn
								, cbai.regdt 			Regdt
								, cbai.regr
								, cbai.moddt 			Moddt
								, cbai.modifr
								`).
		// 카르텔 : 카르텔 번호, 카르텔 사용중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiamngcommon.CartUsing).
		// 카르텔 게시판 : 게시판 번호, 게시판 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ?) cb on cb.cart_reg_id = c.cart_reg_id`, pRequest.BrdNo, bcnmafiamngcommon.CartBrdUsing).
		// 카르텔 게시판 권한 정보
		Joins(`inner join cart_brd_auth_info cbai on cbai.cart_brd_reg_id = cb.cart_brd_reg_id`).
		// 카르텔 회원 등급 : 카르텔 회원 등급 번호
		Joins(`inner join (select * from cart_mmb_grd where cart_mmb_grd_no = ?) cmg on cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, pRequest.MmbGrdNo)

	crdValid = crdValid.Find(&cartBrdAuthInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartBrdAuthInfoSave --> Find(&cartBrdAuthInfo)", bcnmafiamngcommon.ME001700020, bcnmafiamngcommon.ME001700020Caus, bcnmafiamngcommon.ME001700020Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	cartBrdAuthInfo.Reg = pRequest.RegAuthYn
	cartBrdAuthInfo.Inq = pRequest.InqAuthYn
	cartBrdAuthInfo.Chg = pRequest.ChgAuthYn
	cartBrdAuthInfo.Del = pRequest.DelAuthYn
	cartBrdAuthInfo.Mvg = pRequest.MvgAuthYn
	cartBrdAuthInfo.AdmnAuthYn = pRequest.AdmnAuthYn
	cartBrdAuthInfo.Modifr = pAdmnInfo.AdmnRegId
	srvrTime, _ := utility.GetSrvrTime(db)
	cartBrdAuthInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}

	// 카르텔 게시판 권한 정보 업데이트
	crdValid = db.Updates(&cartBrdAuthInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartBrdAuthInfoSave --> Updates(&cartBrdAuthInfo)", bcnmafiamngcommon.ME001700021, bcnmafiamngcommon.ME001700021Caus, bcnmafiamngcommon.ME001700021Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartBrdAuthInfoSave --> Updates(&cartBrdAuthInfo)", bcnmafiamngcommon.ME001700022, bcnmafiamngcommon.ME001700022Caus, bcnmafiamngcommon.ME001700022Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// CartAdminListInq : W-MNG-CART-06-010	카르텔 운영자 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminListInqReq
// @Return bmlmafiamngcart.CartAdminListInqReply, bool, string, string
func CartAdminListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminListInqReq) (bmlmafiamngcart.CartAdminListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartAdminListInqReply

		sp *page.SimplyPageInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	crdValid = db.Select(`mi.mmb_no 				MmbNo
								, mi.nick 				Nick
								, mi.cphone_no 			CphoneNo
								, mi.eml 				Eml
								, cmg.cart_mmb_grd_nm 	MmbGrdNm
								, mnci.cart_ntry_st_cd
								, ccinsc.com_cd_nm    	NtryStNm
								, mncai.moddt 			Moddt
								, mncai.modifr
								, mimod.nick    		Modifr
								`).
		// 카르텔 : 카르텔 번호
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 회원 가입 카르텔 운영자 정보
		Joins(`inner join mmb_ntry_cart_admin_info mncai on mncai.cart_reg_id = c.cart_reg_id`).
		// 회원 가입 카르텔 정보 - 운영자
		Joins(`inner join mmb_ntry_cart_info mnci on mncai.mmb_reg_id = mnci.mmb_reg_id and mnci.cart_reg_id = c.cart_reg_id`).
		// 회원 정보 - 운영자
		Joins(`inner join mmb_info mi on mnci.mmb_reg_id = mi.mmb_reg_id`).
		// 카르텔 회원 등급
		Joins(`inner join cart_mmb_grd cmg on mncai.cart_reg_id = cmg.cart_reg_id and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`).
		// 카르텔 가입 상태 코드
		Joins(`inner join com_cd_info ccinsc on mnci.cart_ntry_st_cd = ccinsc.com_cd`).
		// 수정자 - 회원 가입 카르텔 운영자 정보의 수정자
		Joins(`left join mmb_info mimod on mimod.mmb_reg_id = mncai.modifr`)

	err, sp = page.NewSimplyPageBySize(pRequest.PageNo, pRequest.Pagerecnum).SimplyMustNewPagination(crdValid, &reply.CartAdminList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartAdminListInq --> Find(&reply.CartAdminList)", bcnmafiamngcommon.ME001700023, bcnmafiamngcommon.ME001700023Caus, bcnmafiamngcommon.ME001700023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	if len(reply.CartAdminList) < 1 || reply.CartAdminList == nil {
		reply.CartAdminList = make([]bmlmafiamngcart.CartAdminListForCartAdminListInqReq, 0)
	}

	reply.PageInfo = sp

	return reply, true, "", ""
}

// CartAdminDtlsNAuthInfoInq : W-MNG-CART-06-011	카르텔 운영자 상세 및 권한 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminDtlsNAuthInfoInqReq
// @Return bmlmafiamngcart.CartAdminDtlsNAuthInfoInqReply, bool, string, string
func CartAdminDtlsNAuthInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminDtlsNAuthInfoInqReq) (bmlmafiamngcart.CartAdminDtlsNAuthInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartAdminDtlsNAuthInfoInqReply

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	crdValid = db.Select(`mi.mmb_no 					MmbNo
								, mi.nick 					Nick
								, mi.cphone_no 				CphoneNo
								, mi.eml 					Eml
								, cmg.cart_mmb_grd_no 		CartMmbGrdNo
								, cmg.cart_mmb_grd_nm 		MmbGrdNm
								, mnci.cart_ntry_st_cd 		CartNtryStCd
								, mnci.ntry_reqdt 			NtryReqdt
								, mnci.ntry_aprdt 			NtryAprdt
								, mnci.wtddt 				Wtddt
								, mnci.stop_strdt 			StopStrdt
								, mnci.stop_enddt 			StopEnddt
								, mnci.stop_reledt 			StopReledt
								, mnci.noti_notc_yn 		NotiNotcYn
								, mnci.coment_notc_yn 		ComentNotcYn
								, mnci.cart_acqs_scor 		CartAcqsScor
								, mnci.vist_tcnt 			VistTcnt
								, mnci.nrst_vistdt 			NrstVistdt
								, mnci.mmb_grd_ag_calc_yn 	MmbGrdAgCalcYn
								, mncai.moddt 				Moddt
								, mncai.modifr
								, mimod.nick    			Modifr
								`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join mmb_ntry_cart_info mnci on mnci.cart_reg_id = c.cart_reg_id`).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) mi on mnci.mmb_reg_id = mi.mmb_reg_id`, pRequest.MmbNo).
		Joins(`inner join mmb_ntry_cart_admin_info mncai on mncai.cart_reg_id = c.cart_reg_id and mncai.mmb_reg_id = mi.mmb_reg_id and mncai.cart_reg_id = c.cart_reg_id`).
		Joins(`inner join cart_mmb_grd cmg on mncai.cart_reg_id = cmg.cart_reg_id and cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`).
		Joins(`left join mmb_info mimod on mimod.mmb_reg_id = mncai.modifr`)

	crdValid = crdValid.Find(&reply.CartAdminDtlsInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartAdminDtlsNAuthInfoInq --> Find(&reply.CartAdminDtlsInfo)", bcnmafiamngcommon.ME001700024, bcnmafiamngcommon.ME001700024Caus, bcnmafiamngcommon.ME001700024Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	crdValid = db.Select(`mncai.admin_appott_st_cd 		AdminAppottStCd
								, mncai.admin_auth_regdt 		CartAuthRegdt
								, mncai.cart_all_auth_yn 		CartAllAuthYn
								, mncai.cart_admin_mgnt_yn 		CartAdminMgntYn
								, mncai.cart_mmb_mgnt_yn 		CartMmbMgntYn
								, mncai.cart_noti_mttr_reg_yn 	CartNotiMttrRegYn
								, mncai.cart_brd_cre_yn 		CartBrdCreYn
								, mncai.cart_mmb_grd_mgnt_yn 	CartMmbGrdMgntYn
								, mncai.cart_sscrp_brd_cre_yn 	CartSscrpBrdCreYn
								, mncai.regdt					Regdt
								, mncai.moddt					Moddt
								`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join mmb_ntry_cart_info mnci on mnci.cart_reg_id = c.cart_reg_id`).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) mi on mnci.mmb_reg_id = mi.mmb_reg_id`, pRequest.MmbNo).
		Joins(`inner join mmb_ntry_cart_admin_info mncai on mncai.cart_reg_id = c.cart_reg_id and mncai.mmb_reg_id = mi.mmb_reg_id and mncai.cart_reg_id = c.cart_reg_id`)

	crdValid = crdValid.Find(&reply.CartAdminAuthInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartAdminDtlsNAuthInfoInq --> Find(&reply.CartAdminAuthInfo)", bcnmafiamngcommon.ME001700025, bcnmafiamngcommon.ME001700025Caus, bcnmafiamngcommon.ME001700025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// CartAdminDtlsInfoSave : W-MNG-CART-06-012	카르텔 운영자 상세 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminDtlsInfoSaveReq
// @Return bmlmafiamngcart.CartAdminDtlsInfoSaveReply, bool, string, string
func CartAdminDtlsInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminDtlsInfoSaveReq) (bmlmafiamngcart.CartAdminDtlsInfoSaveReply, bool, string, string) {
	var (
		reply           bmlmafiamngcart.CartAdminDtlsInfoSaveReply
		mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		cartMmbGrd      dbmlmafiacart.CartMmbGrd

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	crdValid = db.
		// 카르텔 : 카르텔 번호
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 회원 가입 카르텔 정보
		Joins(`inner join mmb_ntry_cart_info mmb_ntry_cart_info on mmb_ntry_cart_info.cart_reg_id = c.cart_reg_id`).
		// 회원 정보 : 회원 번호
		Joins(`inner join (select * from mmb_info where mmb_no = ?) mi
				on mmb_ntry_cart_info.mmb_reg_id = mi.mmb_reg_id`, pRequest.MmbNo)

	// 대상 운영자의 회원 가입 카르텔 정보 조회
	crdValid = crdValid.Find(&mmbNtryCartInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartAdminDtlsInfoSave --> Find(&mmbNtryCartInfo)", bcnmafiamngcommon.ME001700026, bcnmafiamngcommon.ME001700026Caus, bcnmafiamngcommon.ME001700026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	crdValid = db.
		// 카르텔 : 카르텔 번호
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 카르텔 회원 등급 : 카르텔 회원 등급 번호
		Joins(`inner join (select * from cart_mmb_grd where cart_mmb_grd_no = ?) cart_mmb_grd
				on c.cart_reg_id = cart_mmb_grd.cart_reg_id`, pRequest.CartMmbGrdNo)

	// 대상 운영자의 카르텔 회원 등급 등록 아이디를 가져오기 위한 대상 운영자의 카르텔 회원 등급을 조회
	crdValid = crdValid.Find(&cartMmbGrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartAdminDtlsInfoSave --> Find(&cartMmbGrd)", bcnmafiamngcommon.ME001700027, bcnmafiamngcommon.ME001700027Caus, bcnmafiamngcommon.ME001700027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	mmbNtryCartInfo.CartMmbGrdRegId = cartMmbGrd.CartMmbGrdRegId
	mmbNtryCartInfo.CartNtryStCd = pRequest.CartNtryStCd
	mmbNtryCartInfo.MmbGrdAgCalcYn = pRequest.MmbGrdAgCalcYn
	mmbNtryCartInfo.Modifr = &sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}
	srvrTime, _ := utility.GetSrvrTime(db)
	mmbNtryCartInfo.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}

	// 회원 가입 카르텔 정보 업데이트
	crdValid = db.Updates(&mmbNtryCartInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartAdminDtlsInfoSave --> Updates(&mmbNtryCartInfo)", bcnmafiamngcommon.ME001700028, bcnmafiamngcommon.ME001700028Caus, bcnmafiamngcommon.ME001700028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartAdminDtlsInfoSave --> Updates(&mmbNtryCartInfo)", bcnmafiamngcommon.ME001700029, bcnmafiamngcommon.ME001700029Caus, bcnmafiamngcommon.ME001700029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// CartAdminAuthInfoSave : W-MNG-CART-06-013	카르텔 운영자 권한 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminAuthInfoSaveReq
// @Return bmlmafiamngcart.CartAdminAuthInfoSaveReply, bool, string, string
func CartAdminAuthInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminAuthInfoSaveReq) (bmlmafiamngcart.CartAdminAuthInfoSaveReply, bool, string, string) {
	var (
		reply                bmlmafiamngcart.CartAdminAuthInfoSaveReply
		mmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	crdValid = db.
		// 카르텔 : 카르텔 번호
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 회원 가입 카르텔 정보
		Joins(`inner join mmb_ntry_cart_info mnci on mnci.cart_reg_id = c.cart_reg_id`).
		// 회원 정보 : 회원 번호
		Joins(`inner join (select * from mmb_info where mmb_no = ?) mi on mnci.mmb_reg_id = mi.mmb_reg_id`, pRequest.MmbNo).
		// 회원 가입 카르텔 운영자 정보
		Joins(`inner join mmb_ntry_cart_admin_info mmb_ntry_cart_admin_info
				on mmb_ntry_cart_admin_info.cart_reg_id = c.cart_reg_id
				and mmb_ntry_cart_admin_info.mmb_reg_id = mi.mmb_reg_id
				and mmb_ntry_cart_admin_info.cart_reg_id = c.cart_reg_id`)

	// 대상 운영자의 회원 가입 카르텔 운영자 정보 조회
	crdValid = crdValid.Find(&mmbNtryCartAdminInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartAdminAuthInfoSave --> Find(&mmbNtryCartAdminInfo)", bcnmafiamngcommon.ME001700030, bcnmafiamngcommon.ME001700030Caus, bcnmafiamngcommon.ME001700030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	mmbNtryCartAdminInfo.AdminAppottStCd = pRequest.AdminAppottStCd
	mmbNtryCartAdminInfo.CartAllAuthYn = pRequest.CartAllAuthYn
	mmbNtryCartAdminInfo.CartAdminMgntYn = pRequest.CartAdminMgntYn
	mmbNtryCartAdminInfo.CartMmbMgntYn = pRequest.CartMmbMgntYn
	mmbNtryCartAdminInfo.CartNotiMttrRegYn = pRequest.CartNotiMttrRegYn
	mmbNtryCartAdminInfo.CartBrdCreYn = pRequest.CartBrdCreYn
	mmbNtryCartAdminInfo.CartMmbGrdMgntYn = pRequest.CartMmbGrdMgntYn
	mmbNtryCartAdminInfo.CartSscrpBrdCreYn = pRequest.CartSscrpBrdCreYn
	mmbNtryCartAdminInfo.Modifr = pAdmnInfo.AdmnRegId
	srvrTime, _ := utility.GetSrvrTime(db)
	mmbNtryCartAdminInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}

	// 대상 운영자의 운영자 정보 변경
	crdValid = db.Updates(&mmbNtryCartAdminInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartAdminAuthInfoSave --> Updates(&mmbNtryCartAdminInfo)", bcnmafiamngcommon.ME001700031, bcnmafiamngcommon.ME001700031Caus, bcnmafiamngcommon.ME001700031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartAdminAuthInfoSave --> Updates(&mmbNtryCartAdminInfo)", bcnmafiamngcommon.ME001700032, bcnmafiamngcommon.ME001700032Caus, bcnmafiamngcommon.ME001700032Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}
