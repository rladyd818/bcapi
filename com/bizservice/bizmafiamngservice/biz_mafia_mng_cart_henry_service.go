package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcart "bcapi/com/bizconst/mafiamng/mngcart"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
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

// CartInq : W-MNG-CART-06-001	카르텔 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartInqReq
// @Return bmlmafiamngcart.CartInqReply, bool, string, string
func CartInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartInqReq) (bmlmafiamngcart.CartInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartInqReply
		carts []bmlmafiamngcart.CartListForCartInqReq

		cart    dbmlmafiacart.Cart
		mmbInfo dbmlmafiamem.MmbInfo

		crdValid, subCartQry, subMiQry *gorm.DB
		sp                             *page.SimplyPageInfo

		enc *utility.ErrNCode
		err error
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
	subMiQry = db.Find(&mmbInfo)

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
	subCartQry = db.Find(&cart)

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

	crdValid = db.Select(`c.cart_nm			CartNm
							, miadm.nick			CartOpenMmbNm
							, c.cart_st_cd
							, ccicsc.com_cd_nm		CartStNm
							, c.cur_mmb_cnt			MmbCnt
							, c.cncrn_sphr_cd
							, ccicspc.com_cd_nm		CartCncrnSphrNm
							, c.cart_lvl_cd
							, ccilvl.srt_seq		CartLvl
							, concat(c.ntry_apv_yn, '(', if(c.ntry_apv_yn = 'Y', '필요', '불필요'), ')')	NtryApvYn
							, date_format(c.regdt, '%Y-%m-%d')	Regdt
							`).
		Table(`(?) c`, subCartQry).
		Joins(`inner join mmb_ntry_cart_info mnciadm on mnciadm.cart_reg_id = c.cart_reg_id`).
		Joins(`inner join cart_mmb_grd cmg on mnciadm.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id and cart_mmb_dv_cd = 'CA02500001'`, bcnmafiamngcart.CartMmbDvMaster).
		Joins(`inner join mmb_info miadm on miadm.mmb_reg_id = mnciadm.mmb_reg_id`).
		Joins(`inner join com_cd_info ccicsc on ccicsc.com_cd = c.cart_st_cd`).
		Joins(`inner join com_cd_info ccicspc on ccicspc.com_cd = c.cncrn_sphr_cd`).
		Joins(`inner join com_cd_info ccilvl on ccilvl.com_cd = c.cart_lvl_cd`).
		Joins(`inner join mmb_ntry_cart_info mnci on mnci.cart_reg_id = c.cart_reg_id`).
		Joins(`inner join (?) mi on mi.mmb_reg_id = mnci.mmb_reg_id`, subMiQry).
		Order(`c.regdt desc`)

	err, sp = page.NewSimplyPageBySize(pRequest.PageNo, pRequest.Pagerecnum).SimplyMustNewPagination(crdValid, &carts)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCartBltnatclScorHist --> Scan(&wltTrsc)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.CartList = carts
	reply.PageInfo = sp

	if len(reply.CartList) < 1 || reply.CartList == nil {
		reply.CartList = make([]bmlmafiamngcart.CartListForCartInqReq, 0)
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
		reply    bmlmafiamngcart.CartDtlsInfoInqReply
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
							, date_format(c.moddt, '%Y-%m-%d')	Moddt
							, date_format(c.regdt, '%Y-%m-%d')	Regdt
							`).
		Table(`(SELECT * FROM cart WHERE cart_no = ?) c`, pRequest.CartNo).
		Joins(`left join cart_img ci on ci.cart_reg_id = c.cart_reg_id and ci.img_resol_cd = ?`, bcnmafiamngcart.ImgSize1).
		Joins(`inner join mmb_ntry_cart_info mnciadm on mnciadm.cart_reg_id = c.cart_reg_id`).
		Joins(`inner join cart_mmb_grd cmg on mnciadm.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id and cart_mmb_dv_cd = 'CA02500001'`, bcnmafiamngcart.CartMmbDvMaster).
		Joins(`inner join mmb_info miadm on miadm.mmb_reg_id = mnciadm.mmb_reg_id`).
		Joins(`inner join com_cd_info ccicsc on ccicsc.com_cd = c.cart_st_cd`).
		Joins(`inner join com_cd_info ccicspc on ccicspc.com_cd = c.cncrn_sphr_cd`).
		Joins(`inner join com_cd_info ccilvl on ccilvl.com_cd = c.cart_lvl_cd`).
		Order(`mnciadm.ntry_aprdt desc`).
		// 개발에서 개설자가 2명이상인 경우가 있어 필터링
		Limit(1)
	crdValid = crdValid.Find(&reply)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCartBltnatclScorHist --> Scan(&wltTrsc)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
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

	cart.CartNo = pRequest.CartNo
	crdValid = db.Find(&cart, &cart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cart)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cart)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	cartImg.CartRegId = cart.CartRegId
	cartImg.ImgResolCd = bcnmafiamngcart.ImgSize1
	crdValid = db.Find(&cartImg, &cartImg)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cart)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cart)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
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
			enc = enc.NewTxSuccess(pAdmnInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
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
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cart)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cart)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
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
		destPath = path.Join(bmlmafiamngmem.FileUploadCartImg, cart.CartNo, targetPathSlice[len(targetPathSlice)-1])
		// 대상 파일들을 목적지 디렉토리로 복제
		_, err = s3.S3Info.CopyObject(targetPath, destPath)
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cart)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 대상 파일을 삭제 - 삭제 오류는 별도의 처리 하지 않음
		s3.S3Info.DeleteObject(pRequest.CartImgUrl)

		cartImg.ImgLogicPath = s3.S3Info.GetBucketDomainUri() + "/" + destPath
		cartImg.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		cartImg.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

		crdValid = tx.Updates(&cartImg)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cartImg)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected != 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoSave --> Updates(&cartImg)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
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
	)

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
	)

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
	)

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
	)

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
	)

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
	)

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
	)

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
	)

	return reply, true, "", ""
}

// CartAdminDtlsInfoSave : W-MNG-CART-06-012	카르텔 운영자 상세 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminDtlsInfoSaveReq
// @Return bmlmafiamngcart.CartAdminDtlsInfoSaveReply, bool, string, string
func CartAdminDtlsInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminDtlsInfoSaveReq) (bmlmafiamngcart.CartAdminDtlsInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartAdminDtlsInfoSaveReply
	)

	return reply, true, "", ""
}

// CartAdminAuthInfoSave : W-MNG-CART-06-013	카르텔 운영자 권한 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminAuthInfoSaveReq
// @Return bmlmafiamngcart.CartAdminAuthInfoSaveReply, bool, string, string
func CartAdminAuthInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartAdminAuthInfoSaveReq) (bmlmafiamngcart.CartAdminAuthInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartAdminAuthInfoSaveReply
	)

	return reply, true, "", ""
}
