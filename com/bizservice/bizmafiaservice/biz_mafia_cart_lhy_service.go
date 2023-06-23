package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strings"
)

func init() {
}

// CartReg : 카르텔 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pCartRegReq *bmlmafiacart.CartRegReq
// @Return bmlmafiacart.CartRegReply, bool, string, string
func CartReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartRegReq *bmlmafiacart.CartRegReq) (bmlmafiacart.CartRegReply, bool, string, string) {

	var (
		nftStarCrdCnt       int64 = 0 // nft 스타카드 보유 카운트
		nftStarCrdUseCnt    int64 = 0 // nft 스타카드 사용 카운트
		nftStarCrdNotUseCnt int64 = 0 // nft 스타카드 미사용 카운트
		cartRegReply        bmlmafiacart.CartRegReply
	)

	// 회원 정보가 있으면 카르텔 생성
	if len(pMmbInfo.MmbRegId) > 0 {
		// 카르텔 개설 조건 체크
		// Star카드 보유 여부 체크
		// S카드 이고, 카드를 보유중이거나 스테이킹중
		db.Table("nft_crd").Where("cur_ownr_mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("nft_crd_dv_cd = 'NF00100001'").Where("nft_crd_grd_cd = 'NF00200002'").Where("nft_crd_st_cd IN ('NF00300004','NF00300005')").Count(&nftStarCrdCnt)

		// 사용된 Star카드 카운트
		// 보유자 본인, 카르텔등록S카드이며, 카르텔상태가(등록, 운영, 정지)이고 카드를 보유중이거나 스테이킹중
		d1 := db.Table("nft_crd nc")
		d1 = d1.Joins("INNER JOIN cart c ON c.nft_crd_reg_id = nc.nft_crd_reg_id AND c.cart_st_cd IN('CA00100001', 'CA00100002', 'CA00100003')")
		d1 = d1.Where("cur_ownr_mmb_reg_id = ? AND nft_crd_st_cd IN ('NF00300004', 'NF00300005') AND nft_crd_dv_cd = 'NF00100001'", pMmbInfo.MmbRegId)
		d1 = d1.Count(&nftStarCrdUseCnt)

		// 보유 Star카드 - 사용된 Star카드 = 현재 사용 가능한 Star카드 수 체크
		nftStarCrdNotUseCnt = nftStarCrdCnt - nftStarCrdUseCnt

		// Star카드 보유 시 카르텔 생성
		if nftStarCrdCnt > 0 && nftStarCrdNotUseCnt > 0 {

			// 트랜잭션 Start
			tx := db.Begin()
			defer func() {
				if r := recover(); r != nil {
					tx.Rollback()
				}
			}()

			// DB 시간 조회
			srvrTime, _ := utility.GetSrvrTime(db)

			// 등록ID 생성
			cartRegId := utility.MakeBizID("C", 5)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "cartRegId=", cartRegId)

			// 카르텔 번호 생성
			var newCartNoInfo bmlmafiacart.NewCartNoInfo
			if err := db.Select("cnft.fn_get_biz_no(99999) as cart_no").Table("dummy").Find(&newCartNoInfo).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->cart max cart_no", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001200001, err.Error())
				return cartRegReply, false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg
			}

			// S카드 정보 조회
			var sNftCrd dbmlmafianft.NftCrd
			if err := db.Table("nft_crd").Where("cur_ownr_mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("nft_crd_dv_cd = 'NF00100001'").Where("nft_crd_grd_cd = 'NF00200002'").Where("nft_crd_st_cd IN ('NF00300004','NF00300005')").First(&sNftCrd).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->get scard info", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001200001, err.Error())
				return cartRegReply, false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg
			}

			// 카르텔 생성
			cart := dbmlmafiacart.Cart{
				CartRegId:   cartRegId,               // 카르텔등록ID
				CartNo:      newCartNoInfo.NewCartNo, // 카르텔번호
				CartNm:      pCartRegReq.CartNm,      // 카르텔명
				CartStCd:    "CA00100002",            // 카르텔상태코드
				CartCredt:   srvrTime,                // 카르텔생성일
				CurMmbCnt:   1,                       // 현재회원수
				CartDestn:   pCartRegReq.CartDestn,   // 카르텔설명
				CncrnSphrCd: pCartRegReq.CncrnSphrCd, // 관심분야코드
				CartLvlCd:   "CA00200001",            // 카르텔레벨코드
				NtryApvYn:   pCartRegReq.NtryApvYn,   // 가입승인여부
				NftCrdRegId: sNftCrd.NftCrdRegId,     // NFT카드등록ID
				Regdt:       srvrTime,                // 등록일
				Regr:        pMmbInfo.MmbRegId,       // 등록자
			}

			if err := tx.Create(&cart).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->dbmlmafiacart.Cart", err.Error())
				tx.Rollback()
				return cartRegReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 카르텔 이미지 정보 생성
			cartImg := dbmlmafiacart.CartImg{
				CartRegId:    cartRegId,              // 카르텔등록ID
				ImgResolCd:   "CM00300001",           // 이미지해상도코드
				ImgPhycPath:  "",                     // 이미지물리경로
				ImgLogicPath: pCartRegReq.CartImgUrl, // 이미지논리경로
				Regdt:        srvrTime,               // 등록일
				Regr:         pMmbInfo.MmbRegId,      // 등록자
			}

			if err := tx.Create(&cartImg).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->dbmlmafiacart.CartImg", err.Error())
				tx.Rollback()
				return cartRegReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 회원 가입 카르텔 정보 생성
			mmbNtryCart := dbmlmafiacart.MmbNtryCart{
				MmbRegId:     pMmbInfo.MmbRegId, // 회원등록ID
				CartRegId:    cartRegId,         // 카르텔등록ID
				CartNtryStCd: "CA00300004",      // 카르텔가입상태코드
				NtryReqdt:    srvrTime,          // 가입요청일
				CartAcqsScor: 0,                 // 카르텔취득점수
				// ActInfoRlseYn: "Y",               //활동정보공개여부
				NotiNotcYn:   "Y",          // 공지글알림여부
				ComentNotcYn: "Y",          // 댓글알림여부
				CartMmbGrdCd: "CA00400001", // 카르텔회원등급코드
				VistTcnt:     0,            // 방문횟수
			}

			if err := tx.Create(&mmbNtryCart).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->dbmlmafiacart.mmbNtryCart", err.Error())
				tx.Rollback()
				return cartRegReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 회원카르텔권한정보 생성
			cartAuthInfo := dbmlmafiacart.CartAuthInfo{
				MmbRegId:      pMmbInfo.MmbRegId, // 회원등록ID
				CartRegId:     cartRegId,         // 카르텔등록ID
				AllAuthYn:     "Y",               // 전체권한여부
				UndbosMgntYn:  "Y",               // 언더보스관리여부
				MmbMgntYn:     "Y",               // 회원관리여부
				NotiMttrRegYn: "Y",               // 공지사항등록여부
				BrdCreYn:      "Y",               // 게시판생성여부
				Regdt:         srvrTime,          // 등록일
				Regr:          pMmbInfo.MmbRegId, // 등록자
			}

			if err := tx.Create(&cartAuthInfo).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->dbmlmafiacart.cartAuthInfo", err.Error())
				tx.Rollback()
				return cartRegReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 기본 게시판 생성
			err := tx.Exec(`
				INSERT INTO cnft.cart_brd (
					cart_brd_reg_id,
					cart_reg_id,
					brd_typ_cd,
					brd_no,
					brd_nm,
					brd_st_cd,
					apnd_img_file_cnt,
					apnd_video_file_cnt,
					srt_seq,
					rlse_yn
				)
				SELECT
					cnft.fn_get_biz_reg_id('CB',6),
					?,
					brd_typ_cd,
					cnft.fn_get_biz_no(99999),
					brd_nm,
					'CA00800002',
					apnd_img_file_cnt,
					apnd_video_file_cnt,
					srt_seq,
					rlse_yn
				FROM cnft.cart_base_brd
			`, cartRegId).Error

			if err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->INSERT INTO cnft.cart_brd", err)
				return cartRegReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 기본 게시판 권한 생성
			err = tx.Exec(`
				INSERT INTO cnft.cart_brd_auth(
					cart_brd_reg_id,
					cart_mmb_grd_cd,
					reg,
					inq,
					chg,
					del,
					mvg,
					admn_auth_yn
				)
				SELECT distinctrow
					cb.cart_brd_reg_id,
					cbbas.cart_mmb_grd_cd,
					cbbas.reg,
					cbbas.inq,
					cbbas.chg,
					cbbas.del,
					cbbas.mvg,
					cbbas.admn_auth_yn
				FROM cart_brd cb
				INNER JOIN cart_base_brd_auth_settp cbbas on cbbas.brd_typ_cd = cb.brd_typ_cd
				WHERE cb.cart_reg_id = ?
			`, cartRegId).Error

			if err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->INSERT INTO cnft.cart_brd_auth", err)
				return cartRegReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 트랜잭션 COMMIT or 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->Commit Error", txErr.Error())
				return cartRegReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

		} else {
			return cartRegReply, false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg
		}
	} else {
		return cartRegReply, false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg
	}

	return cartRegReply, true, "", ""
}

// CartUndbosTgtrInq : 카르텔언더보스대상자조회요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosTgtrInqReq *bmlmafiacart.CartUndbosTgtrInqReq
// @Return bmlmafiacart.CartUndbosTgtrInqReply, bool, string, string
func CartUndbosTgtrInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosTgtrInqReq *bmlmafiacart.CartUndbosTgtrInqReq) (bmlmafiacart.CartUndbosTgtrInqReply, bool, string, string) {
	var (
		curUndbosList          []bmlmafiacart.CurUndbosList        // 현재언더보스정보
		undbosTgtrList         []bmlmafiacart.UndbosTgtrList       // 언더보스대상자목록
		cartUndbosTgtrInqReply bmlmafiacart.CartUndbosTgtrInqReply // 회신정보
	)

	// 현재 언더보스 조회
	d1 := db.Select(`
		mi.mmb_no as undbos_mmb_no,
		nci.img_logic_path as undbos_prof_nft_crd_img_url,
		mi.nick as undbos_nick
	`)
	d1 = d1.Table("mmb_info mi")
	d1 = d1.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_mmb_grd_cd = 'CA00400002' and mnc.cart_ntry_st_cd = 'CA00300004' and mi.mmb_st_cd = 'MB00500005'")
	d1 = d1.Joins("inner join cart crt on crt.cart_reg_id = mnc.cart_reg_id and crt.cart_no = ?", pCartUndbosTgtrInqReq.CartNo)
	d1 = d1.Joins("left outer join nft_crd nc on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id and nc.nft_crd_reg_id = mnc.undbos_nft_crd_reg_id")
	d1 = d1.Joins("left outer join nft_crd_img nci on nci.nft_crd_reg_id = nc.nft_crd_reg_id")

	// 정보 검색
	if err := d1.Scan(&curUndbosList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosTgtrInq-->curUndbosInfo", err.Error())
		return cartUndbosTgtrInqReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 정책 변경으로 인한 임시 주석 처리

	// // 현재 회원으로 가입된 회원 중 일반카드 4장 포함 이상 가지고 있는 회원
	// // 회원등급이 카포
	// d2 := db.Select(`
	//	mi.mmb_no,
	//	nci.img_logic_path as prof_nft_crd_img_url,
	//	mi.nick,
	//	cc1.com_cd_nm as cart_mmb_grd_nm
	// `)
	// d2 = d2.Table("mmb_info mi")
	// d2 = d2.Joins(`inner join (
	//						select
	//							cur_ownr_mmb_reg_id as mmb_reg_id,
	//							nft_crd_dv_cd,
	//							count(*) crd_cnt
	//						from nft_crd
	//						where nft_crd_st_cd in ('NF00300004','NF00300005')
	//						and nft_crd_dv_cd = 'NF00100003'
	//						group by cur_ownr_mmb_reg_id, nft_crd_dv_cd) mhc on mhc.mmb_reg_id = mi.mmb_reg_id and mi.mmb_st_cd = 'MB00500005' and mhc.crd_cnt > 3`)
	// d2 = d2.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_mmb_grd_cd = 'CA00400003'")
	// d2 = d2.Joins("inner join cart crt on crt.cart_reg_id = mnc.cart_reg_id and crt.cart_no = ?", pCartUndbosTgtrInqReq.CartNo)
	// d2 = d2.Joins("inner join (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA004' AND use_yn = 'Y') cc1 ON cc1.com_cd = mnc.cart_mmb_grd_cd")
	// d2 = d2.Joins("left outer join nft_crd nc on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id and nc.nft_crd_reg_id = mi.prof_nft_crd_reg_id")
	// d2 = d2.Joins("left outer join nft_crd_img nci on nci.nft_crd_reg_id = nc.nft_crd_reg_id")

	// // 닉네임 검색
	// if len(strings.TrimSpace(pCartUndbosTgtrInqReq.Srchw)) > 0 {
	//	d2 = d2.Where("mi.nick like ?", "%"+strings.TrimSpace(pCartUndbosTgtrInqReq.Srchw)+"%")
	// }
	//
	// // 페이징
	// d2.Scopes(utility.MblePaginate(pCartUndbosTgtrInqReq.PageNo, pCartUndbosTgtrInqReq.Pagerecnum, "mi.nick"))
	//
	// // 언더보스	대상자 목록 검색
	// if err := d2.Find(&undbosTgtrList).Error; err != nil {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosTgtrInq-->undbosTgtrList", err.Error())
	//	return cartUndbosTgtrInqReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	// }

	// // 현재 회원으로 가입된 회원 중 일반카드 4장 포함 이상 가지고 있는 회원

	// 현재 카르텔에 가입된 회원 중 보스, 언더보스를 제외한 회원
	d2 := db.Select(`
		mi.mmb_no,
		nci.img_logic_path as prof_nft_crd_img_url,
		mi.nick,
		cc1.com_cd_nm as cart_mmb_grd_nm
	`)
	d2 = d2.Table("mmb_info mi")
	d2 = d2.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_mmb_grd_cd = 'CA00400005' and mi.mmb_st_cd = 'MB00500005' and mnc.cart_ntry_st_cd = 'CA00300004'")
	d2 = d2.Joins("inner join cart crt on crt.cart_reg_id = mnc.cart_reg_id and crt.cart_no = ?", pCartUndbosTgtrInqReq.CartNo)
	d2 = d2.Joins("inner join (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA004' AND use_yn = 'Y') cc1 ON cc1.com_cd = mnc.cart_mmb_grd_cd")
	d2 = d2.Joins("left outer join nft_crd nc on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id and nc.nft_crd_reg_id = mi.prof_nft_crd_reg_id")
	d2 = d2.Joins("left outer join nft_crd_img nci on nci.nft_crd_reg_id = nc.nft_crd_reg_id")

	// 닉네임 검색
	if len(strings.TrimSpace(pCartUndbosTgtrInqReq.Srchw)) > 0 {
		d2 = d2.Where("mi.nick like ?", "%"+strings.TrimSpace(pCartUndbosTgtrInqReq.Srchw)+"%")
	}

	// 페이징
	d2.Scopes(utility.MblePaginate(pCartUndbosTgtrInqReq.PageNo, pCartUndbosTgtrInqReq.Pagerecnum, "mi.nick"))

	// 언더보스 대상자 목록 검색
	if err := d2.Find(&undbosTgtrList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosTgtrInq-->undbosTgtrList", err.Error())
		return cartUndbosTgtrInqReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	cartUndbosTgtrInqReply.CurUndbosList = curUndbosList
	cartUndbosTgtrInqReply.UndbosTgtrList = undbosTgtrList

	return cartUndbosTgtrInqReply, true, "", ""
}

// CartUndbosReg : 카르텔 언더보스 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosRegReq *bmlmafiacart.CartUndbosRegReq
// @Return bool, string, string
func CartUndbosReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosRegReq *bmlmafiacart.CartUndbosRegReq) (bool, string, string) {
	var (
		// genCrdCnt int64 = 0 // 일반카드 장 수
		// bosACrdCnt            int64                        = 0 // 보스 A카드 장 수
		// undbosACrdCnt         int64                        = 0 // 언더보스 A카드 장 수
		undbosCartAuthInfoCnt int64                        = 0 // 언더보스 회원 카르텔 권한 정보 카운트
		mmbCartAuthInfo       bmlmafiacart.MmbCartAuthInfo     // 회원 카르텔 권한 정보
		// bosNftCrd             dbmlmafianft.NftCrd              // 보스 NFT 카드 정보
		// bosMmbWlt             dbmlmafiawlt.MmbWlt              // 언더보스 회원 지갑 정보
		// undbosMmbWlt          dbmlmafiawlt.MmbWlt              // 언더보스 회원 지갑 정보
		cartBosInfo bmlmafiacart.CartBosInfo // 카르텔 보스 정보
	)

	// // 대상 회원 일반카드 보유 카드 수 조회
	// // 일반카드 보유 카드 수가 4장 이하면 오류
	// dGenCrdCnt := db.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_no = ? and mmb_st_cd = 'MB00500005') mi", pCartUndbosRegReq.UndbosMmbNo)
	// dGenCrdCnt = dGenCrdCnt.Joins("inner join nft_crd nc on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id and nc.nft_crd_dv_cd  = 'NF00100003' and nc.nft_crd_st_cd in ('NF00300004','NF00300005')")
	// dGenCrdCnt = dGenCrdCnt.Count(&genCrdCnt)

	// if genCrdCnt < 4 {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosReg-->genCrdCnt", genCrdCnt)
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosReg-->genCrdCnt", bcnmafiacommon.E001200003+":"+bcnmafiacommon.E001200003Msg)
	//	return false, bcnmafiacommon.E001200003, bcnmafiacommon.E001200003Msg
	// }

	// 카르텔 설정 보스 회원 정보 조회
	dCartBosInfo := db.Select(`
	mi.mmb_reg_id
	`)
	dCartBosInfo = dCartBosInfo.Table("mmb_info mi")
	dCartBosInfo = dCartBosInfo.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mi.mmb_st_cd = 'MB00500005' and mnc.cart_mmb_grd_cd = 'CA00400001'")
	dCartBosInfo = dCartBosInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartUndbosRegReq.CartNo)
	if err := dCartBosInfo.Find(&cartBosInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->undbosTgtrList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// // 보스 회원 정보 조회
	// resultFlag, errCd, errMsg, bosMmbInfo := GetMmbInfo(db, cartBosInfo.MmbRegId, "")
	// if !resultFlag {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->GetMmbInfo-->errCd", errCd)
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->GetMmbInfo-->errMsg", errMsg)
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
	// }

	// 언더보스 회원 정보 조회
	resultFlag, errCd, errMsg, undbosMmbInfo := GetMmbInfo(db, "", pCartUndbosRegReq.UndbosMmbNo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->GetMmbInfo-->errCd", errCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->GetMmbInfo-->errMsg", errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 권한 체크
	// 로그인 회원이 보스 또는 언더보스이며 언더보스 관리여부가 Y이고 임명 상태일 경우 변경 가능
	dMmbCartAuthInfo := db.Select(`
		ct.cart_reg_id,
		mnc.cart_mmb_grd_cd,
		mnc.undbos_appott_st_cd,
		cai.all_auth_yn,
		cai.undbos_mgnt_yn,
		cai.mmb_mgnt_yn,
		cai.noti_mttr_reg_yn,
		cai.brd_cre_yn
	`)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbRegId)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_ntry_st_cd = 'CA00300004'")
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartUndbosRegReq.CartNo)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart_auth_info cai on cai.mmb_reg_id = mi.mmb_reg_id and cai.cart_reg_id = mnc.cart_reg_id ")
	if err := dMmbCartAuthInfo.Find(&mmbCartAuthInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->undbosTgtrList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if strings.Compare(mmbCartAuthInfo.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(mmbCartAuthInfo.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(mmbCartAuthInfo.UndbosMgntYn, "Y") == 0 && strings.Compare(mmbCartAuthInfo.UndbosAppottStCd, "CA00500001") == 0) {

		// // 보스 회원 A카드 보유 수 조회
		// dBosACrdCnt := db.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", bosMmbInfo.MmbRegId)
		// dBosACrdCnt = dBosACrdCnt.Joins("inner join nft_crd nc on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id and nc.nft_crd_dv_cd  = 'NF00100002' and nc.nft_crd_st_cd in ('NF00300004','NF00300005')")
		// dBosACrdCnt = dBosACrdCnt.Count(&bosACrdCnt)
		//
		// // 언더보스 대상 회원 A카드 보유 수 조회
		// dUndbosACrdCnt := db.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_no = ? and mmb_st_cd = 'MB00500005') mi", pCartUndbosRegReq.UndbosMmbNo)
		// dUndbosACrdCnt = dUndbosACrdCnt.Joins("inner join nft_crd nc on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id and nc.nft_crd_dv_cd  = 'NF00100002' and nc.nft_crd_st_cd in ('NF00300004','NF00300005')")
		// dUndbosACrdCnt = dUndbosACrdCnt.Count(&undbosACrdCnt)
		//
		// // 보스나 언더보스가 A카드를 가지고 있으면 임명 처리
		// if bosACrdCnt > 0 || undbosACrdCnt > 0 {
		//
		//	// 보스 nft카드 정보 조회
		//	dBosNftCrd := db.Select(`
		//		nc.nft_crd_reg_id,
		//		nc.nft_crd_no,
		//		nc.nft_crd_dv_cd,
		//		nc.nft_crd_grd_cd,
		//		nc.nft_crd_aflt_cd,
		//		nc.nft_crd_nm,
		//		nc.nft_crd_destn,
		//		nc.nft_crd_st_cd,
		//		nc.blkchn_dv_cd,
		//		nc.smctrt_reg_id,
		//		nc.trsn_id,
		//		nc.nft_tkn_id,
		//		nc.cur_ownr_mmb_reg_id,
		//		nc.nft_crd_hold_dv_cd,
		//		nc.utlty_crd_mont_yn,
		//		nc.utlty_crd_istdt,
		//		nc.utlty_crd_mont_reledt,
		//		nc.biz_wlt_reg_id,
		//		nc.regdt,
		//		nc.regr,
		//		nc.moddt,
		//		nc.modifr
		//	`)
		//	dBosNftCrd = dBosNftCrd.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", bosMmbInfo.MmbRegId)
		//	dBosNftCrd = dBosNftCrd.Joins("inner join nft_crd nc on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id and nc.nft_crd_dv_cd  = 'NF00100002' and nc.nft_crd_st_cd in ('NF00300004','NF00300005')")
		//	if err := dBosNftCrd.Find(&bosNftCrd).Error; err != nil {
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->nftCrd", err.Error())
		//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
		//	}
		//
		//	// 보스 지갑 주소 조회
		//	dBosMmbWlt := db.Select(`
		//		mw.mmb_reg_id,
		//		mw.wlt_reg_seq,
		//		mw.blkchn_dv_cd,
		//		mw.coin_tkn_cd,
		//		mw.wlt_nm,
		//		mw.wlt_st_cd,
		//		mw.prvkey_file_path,
		//		mw.wlt_addr,
		//		mw.wlt_psw,
		//		mw.hold_coin_qnt,
		//		mw.regdt,
		//		mw.regr,
		//		mw.moddt,
		//		mw.modifr
		//	`)
		//	dBosMmbWlt = dBosMmbWlt.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", bosMmbInfo.MmbRegId)
		//	dBosMmbWlt = dBosMmbWlt.Joins("inner join mmb_wlt mw on mw.mmb_reg_id = mi.mmb_reg_id and mw.blkchn_dv_cd  = ? and mw.wlt_st_cd  = 'WL00100001'", bosNftCrd.BlkchnDvCd)
		//	if err := dBosMmbWlt.Find(&bosMmbWlt).Error; err != nil {
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->nftCrd", err.Error())
		//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
		//	}
		//
		//	// 언더보스 지갑 주소 조회
		//	dUndbosMmbWlt := db.Select(`
		//		mw.mmb_reg_id,
		//		mw.wlt_reg_seq,
		//		mw.blkchn_dv_cd,
		//		mw.coin_tkn_cd,
		//		mw.wlt_nm,
		//		mw.wlt_st_cd,
		//		mw.prvkey_file_path,
		//		mw.wlt_addr,
		//		mw.wlt_psw,
		//		mw.hold_coin_qnt,
		//		mw.regdt,
		//		mw.regr,
		//		mw.moddt,
		//		mw.modifr
		//	`)
		//	dUndbosMmbWlt = dUndbosMmbWlt.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", undbosMmbInfo.MmbRegId)
		//	dUndbosMmbWlt = dUndbosMmbWlt.Joins("inner join mmb_wlt mw on mw.mmb_reg_id = mi.mmb_reg_id and mw.blkchn_dv_cd  = ? and mw.wlt_st_cd  = 'WL00100001'", bosNftCrd.BlkchnDvCd)
		//	if err := dUndbosMmbWlt.Find(&undbosMmbWlt).Error; err != nil {
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->nftCrd", err.Error())
		//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
		//	}

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// // 보스 A카드 존재하고 언더보스 대상 회원이 보유한 A카드가 없으면 언더보스 대상 회원에게 양도 처리
		// if bosACrdCnt > 0 && undbosACrdCnt == 0 {
		//	srvrTime, _ := utility.GetSrvrTime(db)
		//
		//	// nft카드 정보 변경
		//	dNftCrd := tx.Table("nft_crd").Where("nft_crd_reg_id = ?", bosNftCrd.NftCrdRegId)
		//	err := dNftCrd.Updates(map[string]interface{}{
		//		"cur_ownr_mmb_reg_id": undbosMmbInfo.MmbRegId, // 현재 보유 회원 등록 id
		//		"nft_crd_hold_dv_cd":  "NF00900003",           // NFT카드보유구분코드
		//		"moddt":               srvrTime,               // 수정일
		//		"modifr":              pMmbInfo.MmbRegId,      // 수정자
		//	}).Error
		//	if err != nil {
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->Updates", err.Error())
		//		tx.Rollback()
		//		return false, "CM00000001", bcncommon.E000100001Msg
		//	}
		//
		//	// nft카드 거래 내역 생성
		//	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		//		NftTrscRegId:    utility.MakeBizID("N", 5), //NFT거래등록ID
		//		NftCrdRegId:     bosNftCrd.NftCrdRegId,     //NFT카드등록ID
		//		InoutDvCd:       "CM00600001",              //내외부구분코드
		//		TrscDvCd:        "NF00800003",              //거래구분코드
		//		TnsfMmbRegId:    bosMmbInfo.MmbRegId,       //양도회원등록ID
		//		TnsfWltAddr:     bosMmbWlt.WltAddr,         //양도지갑주소
		//		UdtkMmbRegId:    undbosMmbInfo.MmbRegId,    //양수회원등록ID
		//		UdtkWltAddr:     undbosMmbWlt.WltAddr,      //양수지갑주소
		//		Trddy:           srvrTime,                  //거래일
		//		TrscCpldt:       srvrTime,                  //거래완료일
		//		NftTrscStCd:     "NF00700008",              //NFT거래상태코드
		//		TrscBlkchnDvCd:  bosNftCrd.BlkchnDvCd,      //거래블록체인구분코드
		//		TrscCoinTknCd:   "",                        //거래코인토큰코드
		//		TrscCoinQnt:     decimal.NewFromFloat(0.0), //거래코인수량
		//		TrscCommCoinQnt: decimal.NewFromFloat(0.0), //거래수수료코인수량
		//		TrscAmt:         0,                         //거래금액
		//		NftTknId:        bosNftCrd.NftTknId,        //NFT토큰ID
		//		PchTrsnId:       "",                        //구매트랜잭션ID
		//	}
		//
		//	if err := tx.Create(&crdTrscData).Error; err != nil {
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->crdTrscData", err.Error())
		//		tx.Rollback()
		//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
		//	}
		// }
		//
		// // 보스가 A카드 없고 언더보스 대상 회원이 A카드를 가지고 있을 경우 NFT카드등록ID를 언더보스 대상 회원의 것으로 설정한다

		// 회원 가입 카르텔 정보에 언더보스 대상 회원에 대한 임명 정보 업데이트
		srvrTime, _ := utility.GetSrvrTime(db)
		dMmbNtryCart := tx.Table("mmb_ntry_cart").Where("mmb_reg_id = ?", undbosMmbInfo.MmbRegId).Where("cart_reg_id = ?", mmbCartAuthInfo.CartRegId)
		err := dMmbNtryCart.Updates(map[string]interface{}{
			"cart_mmb_grd_cd":     "CA00400002", // 카르텔회원등급코드
			"undbos_appott_st_cd": "CA00500001", // 언더보스임명상태코드
			"undbos_auth_regdt":   srvrTime,     // 언더보스권한등록일
			// "undbos_nft_crd_reg_id": bosNftCrd.NftCrdRegId, // 언더보스NFT카드등록ID
			"moddt":  srvrTime,          // 수정일
			"modifr": pMmbInfo.MmbRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->Updates", err.Error())
			tx.Rollback()
			return false, "CM00000001", bcncommon.E000100001Msg

		}

		// 언더보스 카르텔 권한 정보 존재 여부 카운트
		dCartAuthInfo := db.Table("cart_auth_info")
		dCartAuthInfo = dCartAuthInfo.Where("mmb_reg_id = ?", undbosMmbInfo.MmbRegId)
		dCartAuthInfo = dCartAuthInfo.Where("cart_reg_id = ?", mmbCartAuthInfo.CartRegId)
		dCartAuthInfo = dCartAuthInfo.Count(&undbosCartAuthInfoCnt)

		// 언더보스 카트텔 권한 정보 없으면 등록
		if undbosCartAuthInfoCnt <= 0 {
			srvrTime, _ := utility.GetSrvrTime(db)
			cartAuthInfo := dbmlmafiacart.CartAuthInfo{
				MmbRegId:      undbosMmbInfo.MmbRegId,    // 회원등록ID
				CartRegId:     mmbCartAuthInfo.CartRegId, // 카르텔등록ID
				AllAuthYn:     "N",                       // 전체권한여부
				UndbosMgntYn:  "N",                       // 언더보스관리여부
				MmbMgntYn:     "N",                       // 회원관리여부
				NotiMttrRegYn: "N",                       // 공지사항등록여부
				BrdCreYn:      "N",                       // 게시판생성여부
				Regdt:         srvrTime,                  // 등록일
				Regr:          pMmbInfo.MmbRegId,         // 등록자
			}

			if err := tx.Create(&cartAuthInfo).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg-->cartAuthInfo", err.Error())
				tx.Rollback()
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosReg->Commit Error", txErr.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// } else {
		//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosReg-->bosACrdCnt", bosACrdCnt)
		//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosReg-->undbosACrdCnt", undbosACrdCnt)
		//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosReg-->", bcnmafiacommon.E001200002+":"+bcnmafiacommon.E001200002Msg)
		//	return false, bcnmafiacommon.E001200002, bcnmafiacommon.E001200002Msg
		// }
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosReg-->mmbCartAuthInfo", mmbCartAuthInfo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosReg-->genCrdCnt", bcnmafiacommon.E001200003+":"+bcnmafiacommon.E001200003Msg)
		return false, bcnmafiacommon.E001200003, bcnmafiacommon.E001200003Msg
	}

	return true, "", ""
}

// CartUndbosDissl : 카르텔 언더보스 해임
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosDisslReq *bmlmafiacart.CartUndbosDisslReq
// @Return bool, string, string
func CartUndbosDissl(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosDisslReq *bmlmafiacart.CartUndbosDisslReq) (bool, string, string) {
	var (
		mmbCartAuthInfo       bmlmafiacart.MmbCartAuthInfo // 회원 카르텔 권한 정보
		undBosMmbCartAuthInfo bmlmafiacart.MmbCartAuthInfo // 언더보스 회원 카르텔 권한 정보
		// undBosNftCrd          dbmlmafianft.NftCrd          // 언더보스 NFT 카드 정보
		// bosMmbWlt             dbmlmafiawlt.MmbWlt          // 언더보스 회원 지갑 정보
		// undbosMmbWlt          dbmlmafiawlt.MmbWlt          // 언더보스 회원 지갑 정보
		cartBosInfo bmlmafiacart.CartBosInfo  // 카르텔 보스 정보
		mmbNtryCart dbmlmafiacart.MmbNtryCart // 원 가입 카르텔 정보
	)

	// 카르텔 설정 보스 회원 정보 조회
	dCartBosInfo := db.Select(`
	mi.mmb_reg_id
	`)
	dCartBosInfo = dCartBosInfo.Table("mmb_info mi")
	dCartBosInfo = dCartBosInfo.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mi.mmb_st_cd = 'MB00500005' and mnc.cart_mmb_grd_cd = 'CA00400001'")
	dCartBosInfo = dCartBosInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartUndbosDisslReq.CartNo)
	if err := dCartBosInfo.Find(&cartBosInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->cartBosInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// // 보스 회원 정보 조회
	// resultFlag, errCd, errMsg, bosMmbInfo := GetMmbInfo(db, cartBosInfo.MmbRegId, "")
	// if !resultFlag {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->bosMmbInfo-->GetMmbInfo-->errCd", errCd)
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->bosMmbInfo-->GetMmbInfo-->errMsg", errMsg)
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
	// }

	// 언더보스 회원 정보 조회
	resultFlag, errCd, errMsg, undbosMmbInfo := GetMmbInfo(db, "", pCartUndbosDisslReq.UndbosMmbNo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->undbosMmbInfo-->GetMmbInfo-->errCd", errCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->undbosMmbInfo-->GetMmbInfo-->errMsg", errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 언더보스 카르텔 회원 정보 조회
	dUndbosMmbCartAuthInfo := db.Select(`
		mnc.mmb_reg_id,
		mnc.cart_reg_id,
		mnc.cart_ntry_st_cd,
		mnc.ntry_reqdt,
		mnc.ntry_aprdt,
		mnc.stop_strdt,
		mnc.stop_enddt,
		mnc.stop_reledt,
		mnc.wtddt,
		mnc.cart_acqs_scor,
		mnc.noti_notc_yn,
		mnc.coment_notc_yn,
		mnc.cart_mmb_grd_cd,
		mnc.undbos_appott_st_cd,
		mnc.undbos_auth_regdt,
		mnc.undbos_auth_dtdissl,
		mnc.undbos_nft_crd_reg_id,
		mnc.vist_tcnt,
		mnc.moddt,
		mnc.modifr
	`)
	dUndbosMmbCartAuthInfo = dUndbosMmbCartAuthInfo.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", undbosMmbInfo.MmbRegId)
	dUndbosMmbCartAuthInfo = dUndbosMmbCartAuthInfo.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_ntry_st_cd = 'CA00300004'")
	dUndbosMmbCartAuthInfo = dUndbosMmbCartAuthInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartUndbosDisslReq.CartNo)
	if err := dUndbosMmbCartAuthInfo.Find(&undBosMmbCartAuthInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->undBosMmbCartAuthInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 해임 언더보스 권한 체크
	if strings.Compare(undBosMmbCartAuthInfo.CartMmbGrdCd, "CA00400002") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->mmbCartAuthInfo", undBosMmbCartAuthInfo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->undBosMmbCartAuthInfo", bcncommon.E000100001+":"+"언더보스 관리 권한이 없습니다")
		return false, bcncommon.E000100001, "언더보스 관리 권한이 없습니다"
	}

	// 회원 가입 카르텔 정보 조회
	dMmbNtryCart := db.Select(`
		mnc.mmb_reg_id,
		mnc.cart_reg_id,
		mnc.cart_ntry_st_cd,
		mnc.ntry_reqdt,
		mnc.ntry_aprdt,
		mnc.stop_strdt,
		mnc.stop_enddt,
		mnc.stop_reledt,
		mnc.wtddt,
		mnc.cart_acqs_scor,
		mnc.noti_notc_yn,
		mnc.coment_notc_yn,
		mnc.cart_mmb_grd_cd,
		mnc.undbos_appott_st_cd,
		mnc.undbos_auth_regdt,
		mnc.undbos_auth_dtdissl,
		mnc.undbos_nft_crd_reg_id,
		mnc.vist_tcnt,
		mnc.moddt,
		mnc.modifr
	`)
	dMmbNtryCart = dMmbNtryCart.Table("mmb_ntry_cart mnc")
	dMmbNtryCart = dMmbNtryCart.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartUndbosDisslReq.CartNo)
	dMmbNtryCart = dMmbNtryCart.Where("mnc.mmb_reg_id = ?", undbosMmbInfo.MmbRegId)

	if err := dMmbNtryCart.Find(&mmbNtryCart).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->mmbNtryCart", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 권한 체크
	// 로그인 회원이 보스 또는 언더보스이며 언더보스 관리여부가 Y이고 임명 상태일 경우 변경 가능
	dMmbCartAuthInfo := db.Select(`
		ct.cart_reg_id,
		mnc.cart_mmb_grd_cd,
		mnc.undbos_appott_st_cd,
		cai.all_auth_yn,
		cai.undbos_mgnt_yn,
		cai.mmb_mgnt_yn,
		cai.noti_mttr_reg_yn,
		cai.brd_cre_yn
	`)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbRegId)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_ntry_st_cd = 'CA00300004'")
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartUndbosDisslReq.CartNo)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart_auth_info cai on cai.mmb_reg_id = mi.mmb_reg_id and cai.cart_reg_id = mnc.cart_reg_id ")
	if err := dMmbCartAuthInfo.Find(&mmbCartAuthInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->mmbCartAuthInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if strings.Compare(mmbCartAuthInfo.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(mmbCartAuthInfo.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(mmbCartAuthInfo.UndbosMgntYn, "Y") == 0 && strings.Compare(mmbCartAuthInfo.UndbosAppottStCd, "CA00500001") == 0) {

		// // 언더보스 nft카드 정보 조회
		// dBosNftCrd := db.Select(`
		//		nc.nft_crd_reg_id,
		//		nc.nft_crd_no,
		//		nc.nft_crd_dv_cd,
		//		nc.nft_crd_grd_cd,
		//		nc.nft_crd_aflt_cd,
		//		nc.nft_crd_nm,
		//		nc.nft_crd_destn,
		//		nc.nft_crd_st_cd,
		//		nc.blkchn_dv_cd,
		//		nc.smctrt_reg_id,
		//		nc.trsn_id,
		//		nc.nft_tkn_id,
		//		nc.cur_ownr_mmb_reg_id,
		//		nc.nft_crd_hold_dv_cd,
		//		nc.utlty_crd_mont_yn,
		//		nc.utlty_crd_istdt,
		//		nc.utlty_crd_mont_reledt,
		//		nc.biz_wlt_reg_id,
		//		nc.regdt,
		//		nc.regr,
		//		nc.moddt,
		//		nc.modifr
		//	`)
		// dBosNftCrd = dBosNftCrd.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", undbosMmbInfo.MmbRegId)
		// dBosNftCrd = dBosNftCrd.Joins("inner join nft_crd nc on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id and nc.nft_crd_dv_cd  = 'NF00100002' and nc.nft_crd_st_cd in ('NF00300004','NF00300005') and nc.nft_crd_reg_id = ?", mmbNtryCart.UndbosNftCrdRegId)
		// if err := dBosNftCrd.Find(&undBosNftCrd).Error; err != nil {
		//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->undBosNftCrd", err.Error())
		//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
		// }
		//
		// // 보스 지갑 주소 조회
		// dBosMmbWlt := db.Select(`
		//		mw.mmb_reg_id,
		//		mw.wlt_reg_seq,
		//		mw.blkchn_dv_cd,
		//		mw.coin_tkn_cd,
		//		mw.wlt_nm,
		//		mw.wlt_st_cd,
		//		mw.prvkey_file_path,
		//		mw.wlt_addr,
		//		mw.wlt_psw,
		//		mw.hold_coin_qnt,
		//		mw.regdt,
		//		mw.regr,
		//		mw.moddt,
		//		mw.modifr
		//	`)
		// dBosMmbWlt = dBosMmbWlt.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", bosMmbInfo.MmbRegId)
		// dBosMmbWlt = dBosMmbWlt.Joins("inner join mmb_wlt mw on mw.mmb_reg_id = mi.mmb_reg_id and mw.blkchn_dv_cd  = ? and mw.wlt_st_cd  = 'WL00100001'", undBosNftCrd.BlkchnDvCd)
		// if err := dBosMmbWlt.Find(&bosMmbWlt).Error; err != nil {
		//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->bosMmbWlt", err.Error())
		//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
		// }
		//
		// // 언더보스 지갑 주소 조회
		// dUndbosMmbWlt := db.Select(`
		//		mw.mmb_reg_id,
		//		mw.wlt_reg_seq,
		//		mw.blkchn_dv_cd,
		//		mw.coin_tkn_cd,
		//		mw.wlt_nm,
		//		mw.wlt_st_cd,
		//		mw.prvkey_file_path,
		//		mw.wlt_addr,
		//		mw.wlt_psw,
		//		mw.hold_coin_qnt,
		//		mw.regdt,
		//		mw.regr,
		//		mw.moddt,
		//		mw.modifr
		//	`)
		// dUndbosMmbWlt = dUndbosMmbWlt.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", undbosMmbInfo.MmbRegId)
		// dUndbosMmbWlt = dUndbosMmbWlt.Joins("inner join mmb_wlt mw on mw.mmb_reg_id = mi.mmb_reg_id and mw.blkchn_dv_cd  = ? and mw.wlt_st_cd  = 'WL00100001'", undBosNftCrd.BlkchnDvCd)
		// if err := dUndbosMmbWlt.Find(&undbosMmbWlt).Error; err != nil {
		//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->undbosMmbWlt", err.Error())
		//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
		// }

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// // 언더보스 A카드가 임명으로 양도된 카드이면 보스에게 양도 처리
		// if strings.Compare(undBosNftCrd.NftCrdHoldDvCd, "NF00900003") == 0 {
		//	srvrTime, _ := utility.GetSrvrTime(db)
		//
		//	// nft카드 정보 변경
		//	dNftCrd := tx.Table("nft_crd").Where("nft_crd_reg_id = ?", undBosNftCrd.NftCrdRegId)
		//	err := dNftCrd.Updates(map[string]interface{}{
		//		"cur_ownr_mmb_reg_id": bosMmbInfo.MmbRegId, // 현재 보유 회원 등록 id
		//		"nft_crd_hold_dv_cd":  "NF00900004",        // NFT카드보유구분코드
		//		"moddt":               srvrTime,            // 수정일
		//		"modifr":              pMmbInfo.MmbRegId,   // 수정자
		//	}).Error
		//	if err != nil {
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->nft_crd-->Updates", err.Error())
		//		tx.Rollback()
		//		return false, "CM00000001", bcncommon.E000100001Msg
		//	}
		//
		//	// nft카드 거래 내역 생성
		//	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		//		NftTrscRegId:    utility.MakeBizID("N", 5), //NFT거래등록ID
		//		NftCrdRegId:     undBosNftCrd.NftCrdRegId,  //NFT카드등록ID
		//		InoutDvCd:       "CM00600001",              //내외부구분코드
		//		TrscDvCd:        "NF00800004",              //거래구분코드
		//		TnsfMmbRegId:    undbosMmbInfo.MmbRegId,    //양도회원등록ID
		//		TnsfWltAddr:     undbosMmbWlt.WltAddr,      //양도지갑주소
		//		UdtkMmbRegId:    bosMmbInfo.MmbRegId,       //양수회원등록ID
		//		UdtkWltAddr:     bosMmbWlt.WltAddr,         //양수지갑주소
		//		Trddy:           srvrTime,                  //거래일
		//		TrscCpldt:       srvrTime,                  //거래완료일
		//		NftTrscStCd:     "NF00700008",              //NFT거래상태코드
		//		TrscBlkchnDvCd:  undBosNftCrd.BlkchnDvCd,   //거래블록체인구분코드
		//		TrscCoinTknCd:   "",                        //거래코인토큰코드
		//		TrscCoinQnt:     decimal.NewFromFloat(0.0), //거래코인수량
		//		TrscCommCoinQnt: decimal.NewFromFloat(0.0), //거래수수료코인수량
		//		TrscAmt:         0,                         //거래금액
		//		NftTknId:        undBosNftCrd.NftTknId,     //NFT토큰ID
		//		PchTrsnId:       "",                        //구매트랜잭션ID
		//	}
		//
		//	if err := tx.Create(&crdTrscData).Error; err != nil {
		//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->crdTrscData", err.Error())
		//		tx.Rollback()
		//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
		//	}
		// }

		// // 언더보스 해임 후 등급 조회
		// resultFlag, errCd, errMsg, mmbGrdCd := GetMmbGrdCd(db, &undbosMmbInfo)
		// if !resultFlag {
		//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->GetMmbGrdCd->errCd", errCd)
		//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->GetMmbGrdCd->errMsg", errMsg)
		//	tx.Rollback()
		//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
		// }

		// 회원 가입 카르텔 정보에 언더보스 대상 회원에 대한 해임 정보 업데이트
		srvrTime, _ := utility.GetSrvrTime(db)
		dMmbNtryCart := tx.Table("mmb_ntry_cart").Where("mmb_reg_id = ?", undbosMmbInfo.MmbRegId).Where("cart_reg_id = ?", mmbCartAuthInfo.CartRegId)
		err := dMmbNtryCart.Updates(map[string]interface{}{
			// "cart_mmb_grd_cd":       mmbGrdCd.CartMmbGrdCd, // 카르텔회원등급코드
			"cart_mmb_grd_cd":       "CA00400005",      // 카르텔회원등급코드	-> 카드 보유 로직 주석 처리로 시민 등급으로 강제 설정
			"undbos_appott_st_cd":   "CA00500002",      // 언더보스임명상태코드
			"undbos_auth_regdt":     srvrTime,          // 언더보스권한등록일
			"undbos_nft_crd_reg_id": "",                // 언더보스NFT카드등록ID
			"moddt":                 srvrTime,          // 수정일
			"modifr":                pMmbInfo.MmbRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->dMmbNtryCart-->Updates", err.Error())
			tx.Rollback()
			return false, "CM00000001", bcncommon.E000100001Msg
		}

		dCartAuthInfo := tx.Table("cart_auth_info").Where("mmb_reg_id = ?", undbosMmbInfo.MmbRegId).Where("cart_reg_id = ?", mmbCartAuthInfo.CartRegId)
		err = dCartAuthInfo.Updates(map[string]interface{}{
			"all_auth_yn":      "N",               // 전체권한여부
			"undbos_mgnt_yn":   "N",               // 언더보스관리여부
			"mmb_mgnt_yn":      "N",               // 회원관리여부
			"noti_mttr_reg_yn": "N",               // 공지사항등록여부
			"brd_cre_yn":       "N",               // 게시판생성여부
			"moddt":            srvrTime,          // 수정일
			"modifr":           pMmbInfo.MmbRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->dCartAuthInfo-->Updates", err.Error())
			tx.Rollback()
			return false, "CM00000001", bcncommon.E000100001Msg
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl->Commit Error", txErr.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosDissl-->mmbCartAuthInfo", mmbCartAuthInfo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosDissl-->genCrdCnt", bcncommon.E000100001+":"+"언더보스 관리 권한이 없습니다")
		return false, bcncommon.E000100001, "언더보스 관리 권한이 없습니다"
	}
	return true, "", ""
}

// CartUndbosAuthPlcyInq : 카르텔 언더보스 권한 정책 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosAuthPlcyInqReq *bmlmafiacart.CartUndbosAuthPlcyInqReq
// @Return bmlmafiacart.CartUndbosAuthPlcyInqReply, bool, string, string
func CartUndbosAuthPlcyInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosAuthPlcyInqReq *bmlmafiacart.CartUndbosAuthPlcyInqReq) (bmlmafiacart.CartUndbosAuthPlcyInqReply, bool, string, string) {
	var (
		mmbCartAuthInfo            bmlmafiacart.MmbCartAuthInfo // 회원 카르텔 권한 정보
		undbosCartAuthInfo         dbmlmafiacart.CartAuthInfo   // 언더보스 카르텔 권한 정보
		cartUndbosAuthPlcyInqReply bmlmafiacart.CartUndbosAuthPlcyInqReply
	)

	// 권한 체크
	// 로그인 회원이 보스 또는 언더보스이며 언더보스 관리여부가 Y이고 임명 상태일 경우 변경 가능
	dMmbCartAuthInfo := db.Select(`
		ct.cart_reg_id,
		mnc.cart_mmb_grd_cd,
		mnc.undbos_appott_st_cd,
		cai.all_auth_yn,
		cai.undbos_mgnt_yn,
		cai.mmb_mgnt_yn,
		cai.noti_mttr_reg_yn,
		cai.brd_cre_yn
	`)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbRegId)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_ntry_st_cd = 'CA00300004'")
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartUndbosAuthPlcyInqReq.CartNo)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart_auth_info cai on cai.mmb_reg_id = mi.mmb_reg_id and cai.cart_reg_id = mnc.cart_reg_id ")
	if err := dMmbCartAuthInfo.Find(&mmbCartAuthInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->mmbCartAuthInfo", err.Error())
		return cartUndbosAuthPlcyInqReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if strings.Compare(mmbCartAuthInfo.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(mmbCartAuthInfo.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(mmbCartAuthInfo.UndbosMgntYn, "Y") == 0 && strings.Compare(mmbCartAuthInfo.UndbosAppottStCd, "CA00500001") == 0) {

		// 언더보스 회원 정보 조회
		resultFlag, errCd, errMsg, undbosMmbInfo := GetMmbInfo(db, "", pCartUndbosAuthPlcyInqReq.UndbosMmbNo)
		if !resultFlag {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->undbosMmbInfo-->GetMmbInfo-->errCd", errCd)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosDissl-->undbosMmbInfo-->GetMmbInfo-->errMsg", errMsg)
			return cartUndbosAuthPlcyInqReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 언더보스 카르텔 권한 정보 조회
		dMmbCartAuthInfo = db.Select(`
		cai.cart_reg_id,
		cai.all_auth_yn,
		cai.undbos_mgnt_yn,
		cai.mmb_mgnt_yn,
		cai.noti_mttr_reg_yn,
		cai.brd_cre_yn,
		cai.regdt,
		cai.regr,
		cai.moddt,
		cai.modifr
	`)
		dMmbCartAuthInfo = dMmbCartAuthInfo.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", undbosMmbInfo.MmbRegId)
		dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_ntry_st_cd = 'CA00300004'")
		dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartUndbosAuthPlcyInqReq.CartNo)
		dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart_auth_info cai on cai.mmb_reg_id = mi.mmb_reg_id and cai.cart_reg_id = mnc.cart_reg_id ")
		if err := dMmbCartAuthInfo.Find(&undbosCartAuthInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosAuthPlcyInq-->mmbCartAuthInfo", err.Error())
			return cartUndbosAuthPlcyInqReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 게시판 목록 조회--> 권한 정책 이슈 미해결로 구현 보류

		cartUndbosAuthPlcyInqReply.AllAuthYn = undbosCartAuthInfo.AllAuthYn
		cartUndbosAuthPlcyInqReply.UndbosMgntYn = undbosCartAuthInfo.UndbosMgntYn
		cartUndbosAuthPlcyInqReply.MmbMgntYn = undbosCartAuthInfo.MmbMgntYn
		cartUndbosAuthPlcyInqReply.NotiMttrRegYn = undbosCartAuthInfo.NotiMttrRegYn
		cartUndbosAuthPlcyInqReply.BrdCreYn = undbosCartAuthInfo.BrdCreYn

		// cartUndbosAuthPlcyInqReply.BrdDelAuthList = --> 권한 정책 이슈 미해결로 구현 보류

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosDissl-->mmbCartAuthInfo", mmbCartAuthInfo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosDissl-->genCrdCnt", bcncommon.E000100001+":"+"언더보스 관리 권한이 없습니다")
		return cartUndbosAuthPlcyInqReply, false, bcncommon.E000100001, "언더보스 관리 권한이 없습니다"
	}

	return cartUndbosAuthPlcyInqReply, true, "", ""
}

// CartUndbosAuthSave : 카르텔 언더보스 권한 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosAuthSaveReq *bmlmafiacart.CartUndbosAuthSaveReq
// @Return bool, string, string
func CartUndbosAuthSave(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosAuthSaveReq *bmlmafiacart.CartUndbosAuthSaveReq) (bool, string, string) {
	var (
		mmbCartAuthInfo bmlmafiacart.MmbCartAuthInfo // 회원 카르텔 권한 정보
	)

	// 권한 체크
	// 로그인 회원이 보스 또는 언더보스이며 언더보스 관리여부가 Y이고 임명 상태일 경우 변경 가능
	dMmbCartAuthInfo := db.Select(`
		ct.cart_reg_id,
		mnc.cart_mmb_grd_cd,
		mnc.undbos_appott_st_cd,
		cai.all_auth_yn,
		cai.undbos_mgnt_yn,
		cai.mmb_mgnt_yn,
		cai.noti_mttr_reg_yn,
		cai.brd_cre_yn
	`)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbRegId)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_ntry_st_cd = 'CA00300004'")
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pCartUndbosAuthSaveReq.CartNo)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart_auth_info cai on cai.mmb_reg_id = mi.mmb_reg_id and cai.cart_reg_id = mnc.cart_reg_id ")
	if err := dMmbCartAuthInfo.Find(&mmbCartAuthInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosAuthSave-->mmbCartAuthInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if strings.Compare(mmbCartAuthInfo.CartMmbGrdCd, "CA00400001") == 0 || (strings.Compare(mmbCartAuthInfo.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(mmbCartAuthInfo.UndbosMgntYn, "Y") == 0 && strings.Compare(mmbCartAuthInfo.UndbosAppottStCd, "CA00500001") == 0) {
		// 언더보스 회원 정보 조회
		resultFlag, errCd, errMsg, undbosMmbInfo := GetMmbInfo(db, "", pCartUndbosAuthSaveReq.UndbosMmbNo)
		if !resultFlag {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosAuthSave-->undbosMmbInfo-->GetMmbInfo-->errCd", errCd)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosAuthSave-->undbosMmbInfo-->GetMmbInfo-->errMsg", errMsg)
			return false, "CM00000001", bcncommon.E000100001Msg
		}

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		srvrTime, _ := utility.GetSrvrTime(db)
		dCartAuthInfo := tx.Table("cart_auth_info").Where("mmb_reg_id = ?", undbosMmbInfo.MmbRegId).Where("cart_reg_id = ?", mmbCartAuthInfo.CartRegId)
		err := dCartAuthInfo.Updates(map[string]interface{}{
			"all_auth_yn":      pCartUndbosAuthSaveReq.AllAuthYn,     // 전체권한여부
			"undbos_mgnt_yn":   pCartUndbosAuthSaveReq.UndbosMgntYn,  // 언더보스관리여부
			"mmb_mgnt_yn":      pCartUndbosAuthSaveReq.MmbMgntYn,     // 회원관리여부
			"noti_mttr_reg_yn": pCartUndbosAuthSaveReq.NotiMttrRegYn, // 공지사항등록여부
			"brd_cre_yn":       pCartUndbosAuthSaveReq.BrdCreYn,      // 게시판생성여부
			"moddt":            srvrTime,                             // 수정일
			"modifr":           pMmbInfo.MmbRegId,                    // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosAuthSave-->dCartAuthInfo-->Updates", err.Error())
			tx.Rollback()
			return false, "CM00000001", bcncommon.E000100001Msg
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartUndbosAuthSave->Commit Error", txErr.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosAuthSave-->mmbCartAuthInfo", mmbCartAuthInfo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUndbosAuthSave-->genCrdCnt", bcncommon.E000100001+":"+"언더보스 관리 권한이 없습니다")
		return false, bcncommon.E000100001, "언더보스 관리 권한이 없습니다"
	}

	return true, "", ""
}

// PostVotReq : 게시물 투표 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosAuthSaveReq *bmlmafiacart.CartUndbosAuthSaveReq
// @Return bool, string, string
func PostVotReq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pPostVotReq *bmlmafiacart.PostVotReq) (bool, string, string) {
	var (
		postVotAuthInfo bmlmafiacart.PostVotAuthInfo // 회원 카르텔 권한 정보
	)

	// 권한 체크
	// 로그인 회원이 해당 카르텔 회원인지 조회
	dMmbCartAuthInfo := db.Select(`
		mnc.mmb_reg_id,
		mnc.cart_reg_id,
		pv.post_vot_reg_id
		`)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_no = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbNo)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join mmb_ntry_cart_info mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_ntry_st_cd = 'CA00300004'")
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pPostVotReq.CartNo)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart_brd cb on cb.cart_reg_id  = ct.cart_reg_id and cb.brd_st_cd = 'CA00800002' and cb.brd_no = ?", pPostVotReq.BrdNo)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart_post cp on cp.cart_brd_reg_id = cb.cart_brd_reg_id and cp.post_st_cd = 'CA00900002' and cp.bltn_no = ?", pPostVotReq.BltnNo)
	dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join post_vot pv on pv.cart_post_reg_id = cp.cart_post_reg_id and pv.vot_st_cd = 'CA01500002' and pv.post_vot_no = ?", pPostVotReq.PostVotNo)
	if err := dMmbCartAuthInfo.Find(&postVotAuthInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PostVotReq-->dMmbCartAuthInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	// 회원 카르텔 투표 정보 생성
	mmbPostVot := dbmlmafiacart.MmbPostVot{
		MmbRegId:     postVotAuthInfo.MmbRegId,     // 회원등록ID
		CartRegId:    postVotAuthInfo.CartRegId,    // 카르텔등록ID
		PostVotRegId: postVotAuthInfo.PostVotRegId, // 게시물투표등록ID
		MmbVotStCd:   "CA01800002",                 // 회원투표상태코드
		Regdt:        srvrTime,                     // 등록일
	}

	if err := tx.Create(&mmbPostVot).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PostVotReq-->mmbPostVot", err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E001200004, bcnmafiacommon.E001200004Msg
	}

	// 투표 항목이 있으면 처리
	if len(pPostVotReq.VotItemList) > 0 {
		for _, voteItem := range pPostVotReq.VotItemList {

			var postVotInfo bmlmafiacart.PostVotInfo // 회원 카르텔 권한 정보

			dMmbCartAuthInfo := db.Select(`
			mnc.mmb_reg_id,
			mnc.cart_reg_id,
			pvi.vot_item_reg_id,
			pvi.post_vot_reg_id,
			pvi.vot_item_no,
			pvi.item_nm,
			pvi.srt_seq,
			pvi.vot_cnt,
			pvi.regdt,
			pvi.moddt	
			`)
			dMmbCartAuthInfo = dMmbCartAuthInfo.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_no = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbNo)
			dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join mmb_ntry_cart_info mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_ntry_st_cd = 'CA00300004'")
			dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", pPostVotReq.CartNo)
			dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart_brd cb on cb.cart_reg_id  = ct.cart_reg_id and cb.brd_st_cd = 'CA00800002' and cb.brd_no = ?", pPostVotReq.BrdNo)
			dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join cart_post cp on cp.cart_brd_reg_id = cb.cart_brd_reg_id and cp.post_st_cd = 'CA00900002' and cp.bltn_no = ?", pPostVotReq.BltnNo)
			dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join post_vot pv on pv.cart_post_reg_id = cp.cart_post_reg_id and pv.vot_st_cd = 'CA01500002' and pv.post_vot_no = ?", pPostVotReq.PostVotNo)
			dMmbCartAuthInfo = dMmbCartAuthInfo.Joins("inner join post_vot_item pvi on pvi.post_vot_reg_id = pv.post_vot_reg_id and pvi.vot_item_no = ?", voteItem)
			if err := dMmbCartAuthInfo.Find(&postVotInfo).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PostVotReq-->dMmbCartAuthInfo", err.Error())
				tx.Rollback()
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 가입된 카르텔의 게시판 게시물의 투표 항목인지 체크
			if strings.Compare(postVotInfo.VotItemNo, voteItem) == 0 {

				dPostVotItem := tx.Exec(`
			update post_vot_item set
			vot_cnt = vot_cnt + 1,
			moddt = now()
			where post_vot_reg_id = ?
			and vot_item_reg_id = ?
			`, postVotInfo.PostVotRegId, postVotInfo.VotItemRegId)
				if dPostVotItem.Error != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PostVotReq-->dPostVotItem-->Error", dPostVotItem.Error)
					tx.Rollback()
					return false, "CM00000001", bcncommon.E000100001Msg
				}

			} else {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostVotReq-->dMmbCartAuthInfo", dMmbCartAuthInfo)
				tx.Rollback()
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
		}
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PostVotReq-->len(pPostVotReq.VotItemList) > 0", bcnmafiacommon.E001200005+":"+bcnmafiacommon.E001200005Msg)
		tx.Rollback()
		return false, bcnmafiacommon.E001200005, bcnmafiacommon.E001200005Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PostVotReq->Commit Error", txErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

// CartOprTgtrInq : 카르텔운영대상자조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosTgtrInqReq *bmlmafiacart.CartUndbosTgtrInqReq
// @Return bmlmafiacart.CartUndbosTgtrInqReply, bool, string, string
func CartOprTgtrInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartOprTgtrInqReq) (bmlmafiacart.CartOprTgtrInqReply, bool, string, string) {
	var (
		curAdminList        []bmlmafiacart.CurAdminList      // 현재운영자목록
		oprTgtrList         []bmlmafiacart.OprTgtrList       // 운영대상자목록
		cartOprTgtrInqReply bmlmafiacart.CartOprTgtrInqReply // 회신정보
	)

	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOprTgtrInq-->cartAdminAuthInfo-->loginMmbAuth, loginMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205027, err.Error())
		return cartOprTgtrInqReply, false, bcnmafiacommon.E001205028, bcnmafiacommon.E001205028Msg
	}

	// 로그인 회원이 개설자 또는 운영자이며 운영자 관리여부가 Y이고 임명 상태일 경우 조회 가능
	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.CartAdminMgntYn, "Y") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0) {

		// 현재 운영자 조회
		d1 := db.Select(`
		mi.mmb_no as admin_mmb_no,
		mpi.file_logic_path as admin_prof_nft_crd_img_url,
		mi.nick as admin_nick
	`)
		d1 = d1.Table("mmb_info mi")
		d1 = d1.Joins("inner join mmb_ntry_cart_info mnci on mnci.mmb_reg_id = mi.mmb_reg_id and mnci.cart_ntry_st_cd = 'CA00300004' and mi.mmb_st_cd = 'MB00500005'")
		d1 = d1.Joins("inner join cart crt on crt.cart_reg_id = mnci.cart_reg_id and crt.cart_no = ?", pRequest.CartNo)
		d1 = d1.Joins("inner join cart_mmb_grd cmg on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id and cmg.cart_mmb_dv_cd = 'CA02500002'")
		d1 = d1.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'").Order("cmg.cart_mmb_dv_cd ASC, cmg.auth_seq DESC, mnci.ntry_aprdt DESC")

		// 정보 검색
		if err := d1.Scan(&curAdminList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOprTgtrInq-->curAdminList-->Scan", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205029, err.Error())
			return cartOprTgtrInqReply, false, bcnmafiacommon.E001205028, bcnmafiacommon.E001205028Msg
		}

		// 현재 카르텔에 가입된 회원 중 개설자, 운영자를 제외한 회원
		d2 := db.Select(`
		mi.mmb_no,
		mpi.file_logic_path as prof_nft_crd_img_url,
		mi.nick,
		cmg.cart_mmb_grd_nm
	`)
		d2 = d2.Table("mmb_info mi")
		d2 = d2.Joins("inner join mmb_ntry_cart_info mnci on mnci.mmb_reg_id = mi.mmb_reg_id and mi.mmb_st_cd = 'MB00500005' and mnci.cart_ntry_st_cd = 'CA00300004'")
		d2 = d2.Joins("inner join cart crt on crt.cart_reg_id = mnci.cart_reg_id and crt.cart_no = ?", pRequest.CartNo)
		d2 = d2.Joins("inner join cart_mmb_grd cmg on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id and cmg.cart_mmb_dv_cd = 'CA02500003'")
		d2 = d2.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")

		// 닉네임 검색
		if len(strings.TrimSpace(pRequest.Srchw)) > 0 {
			d2 = d2.Where("mi.nick like ?", "%"+strings.TrimSpace(pRequest.Srchw)+"%")
		}

		// 페이징
		d2.Scopes(utility.MblePaginate(pRequest.PageNo, pRequest.Pagerecnum, "mi.nick"))

		// 운영자 대상 목록 검색
		if err := d2.Scan(&oprTgtrList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOprTgtrInq-->oprTgtrList", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205028, err.Error())
			return cartOprTgtrInqReply, false, bcnmafiacommon.E001205028Msg, bcnmafiacommon.E001205028Msg
		}

		cartOprTgtrInqReply.CurAdminList = curAdminList
		cartOprTgtrInqReply.OprTgtrList = oprTgtrList

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartOprTgtrInqReply.CurAdminList == nil {
			cartOprTgtrInqReply.CurAdminList = make([]bmlmafiacart.CurAdminList, 0)
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartOprTgtrInqReply.OprTgtrList == nil {
			cartOprTgtrInqReply.OprTgtrList = make([]bmlmafiacart.OprTgtrList, 0)
		}
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartOprTgtrInq-->cartAuthInfo", resp)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartOprTgtrInq-->cartAuthInfo", bcncommon.E000100001+":"+bcnmafiacommon.E001205000Msg)
		return cartOprTgtrInqReply, false, bcnmafiacommon.E001205000, bcnmafiacommon.E001205000Msg
	}
	return cartOprTgtrInqReply, true, "", ""
}

// CartAdminReg: 카르텔 운영자 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartUndbosRegReq
// @Return bool, string, string
func CartAdminReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartAdminRegReq) (bool, string, string, bmlmafiacart.CartAdminRegReply) {
	var (
		res bmlmafiacart.CartAdminRegReply // 회신정보

		adminCartAuthInfoCnt int64 = 0 // 운영자 회원 카르텔 권한 정보 카운트
		adminGrdRegId        string
	)

	// 운영자 회원 정보 조회
	resultFlag, errCd, errMsg, adminMmbInfo := GetMmbInfo(db, "", pRequest.AdminMmbNo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminReg-->GetMmbInfo-->errCd", errCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminReg-->GetMmbInfo-->errMsg", errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, res
	}

	// 해당카르텔 운영자 등급 등록ID 조회
	d1 := db.Select("cmg.cart_mmb_grd_reg_id").Table("cart_mmb_grd cmg")
	d1 = d1.Joins("INNER JOIN cart c ON c.cart_reg_id = cmg.cart_reg_id AND c.cart_no = ?", pRequest.CartNo)
	d1 = d1.Where("cmg.cart_mmb_dv_cd = 'CA02500002' AND cmg.base_auth_yn = 'Y' AND cmg.use_yn = 'Y'")
	if err := d1.Find(&adminGrdRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminReg-->adminGrdRegId-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205030, err.Error())
		return false, bcnmafiacommon.E001205031, bcnmafiacommon.E001205031Msg, res
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 권한 체크
	// 로그인 회원이 개설자 또는 운영자이며 운영자 관리여부가 Y이고 임명 상태일 경우 변경 가능
	// 로그인한 회원의 권한체크
	resp, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminReg-->cartAdminAuthInfo-->loginMmbAuth, loginMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205027, err.Error())
		return false, bcnmafiacommon.E001205031, bcnmafiacommon.E001205031Msg, res
	}

	if strings.Compare(resp.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(resp.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(resp.CartAdminMgntYn, "Y") == 0 && strings.Compare(resp.AdminAppottStCd, "CA00500001") == 0) {

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 회원 가입 카르텔 정보에 운영자 대상 회원에 대한 임명 정보 업데이트
		dMmbNtryCart := tx.Table("mmb_ntry_cart_info").Where("mmb_reg_id = ?", adminMmbInfo.MmbRegId).Where("cart_reg_id = ?", resp.CartRegId)
		err := dMmbNtryCart.Updates(map[string]interface{}{
			"cart_mmb_grd_reg_id": adminGrdRegId,     // 카르텔회원등급등록ID
			"moddt":               srvrTime,          // 수정일
			"modifr":              pMmbInfo.MmbRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminReg-->mmbNtryCartInfo-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205032, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205031Msg, bcnmafiacommon.E001205031Msg, res

		}

		// 운영자 카르텔 권한 정보 존재 여부 카운트
		dCartAuthInfo := db.Table("mmb_ntry_cart_admin_info")
		dCartAuthInfo = dCartAuthInfo.Where("mmb_reg_id = ?", adminMmbInfo.MmbRegId)
		dCartAuthInfo = dCartAuthInfo.Where("cart_reg_id = ?", resp.CartRegId)
		dCartAuthInfo = dCartAuthInfo.Count(&adminCartAuthInfoCnt)

		// 카트텔 권한 정보 없으면 등록
		if adminCartAuthInfoCnt <= 0 {
			srvrTime, _ := utility.GetSrvrTime(db)
			cartAuthInfo := dbmlmafiacart.MmbNtryCartAdminInfo{
				MmbRegId:          adminMmbInfo.MmbRegId, // 회원등록ID
				CartRegId:         resp.CartRegId,        // 카르텔등록ID
				AdminAppottStCd:   "CA00500001",          // 운영자임명상태코드
				AdminAuthRegdt:    srvrTime,              // 운영자권한등록일
				CartAllAuthYn:     "N",                   // 전체권한여부
				CartAdminMgntYn:   "N",                   // 언더보스관리여부
				CartMmbMgntYn:     "N",                   // 회원관리여부
				CartNotiMttrRegYn: "N",                   // 공지사항등록여부
				CartBrdCreYn:      "N",                   // 게시판생성여부
				CartMmbGrdMgntYn:  "N",                   // 카르텔회원등급관리여부
				CartSscrpBrdCreYn: "N",                   // 카르텔구독게시판생성여부
				Regdt:             srvrTime,              // 등록일
				Regr:              pMmbInfo.MmbRegId,     // 등록자
			}

			if err := tx.Create(&cartAuthInfo).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminReg-->cartAuthInfo-->Create", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205033, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E001205031Msg, bcnmafiacommon.E001205031Msg, res
			}
		} else {
			dMmbNtryCart := tx.Table("mmb_ntry_cart_admin_info").Where("mmb_reg_id = ?", adminMmbInfo.MmbRegId).Where("cart_reg_id = ?", resp.CartRegId)
			err := dMmbNtryCart.Updates(map[string]interface{}{
				"admin_appott_st_cd": "CA00500001",      // 운영자등록상태코드
				"moddt":              srvrTime,          // 수정일
				"modifr":             pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminReg-->mmbNtryCartAdminInfo-->Updates", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205032, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E001205031, bcnmafiacommon.E001205031Msg, res

			}
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminReg->Commit Error", txErr.Error())
			return false, bcnmafiacommon.E001205031, bcnmafiacommon.E001205031Msg, res
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAdminReg-->mmbCartAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205034)
		return false, bcnmafiacommon.E001205034, bcnmafiacommon.E001205034Msg, res
	}

	return true, "", "", res
}

// CartAdminDissl : 카르텔 운영자 해임
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosDisslReq *bmlmafiacart.CartUndbosDisslReq
// @Return bool, string, string
func CartAdminDissl(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartAdminDisslReq) (bool, string, string, bmlmafiacart.CartAdminDisslReply, bmlmafiamem.MmbInfo) {
	var (
		res              bmlmafiacart.CartAdminDisslReply // 회신정보
		cartBaseGrdRegId string                           // 카르텔기본등급등록ID
	)

	// 해임 대상 운영자 회원 정보 조회
	resultFlag, errCd, errMsg, disslTgtAdminMmbInfo := GetMmbInfo(db, "", pRequest.AdminMmbNo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminDissl-->adminMmbInfo-->GetMmbInfo-->errCd", errCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminDissl-->adminMmbInfo-->GetMmbInfo-->errMsg", errMsg)
		return false, bcnmafiacommon.E001205035, bcnmafiacommon.E001205035Msg, res, disslTgtAdminMmbInfo
	}

	// 카르텔 기본 등급 등록 ID 조회
	d1 := db.Select("cmg.cart_mmb_grd_reg_id").Table("cart_mmb_grd cmg")
	d1 = d1.Where("cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?) AND base_auth_yn = 'Y' AND use_yn = 'Y' AND cmg.cart_mmb_dv_cd = 'CA02500003'", pRequest.CartNo)
	if err := d1.Find(&cartBaseGrdRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminDissl-->cartAuthInfo-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205036, err.Error())
		return false, bcnmafiacommon.E001205035, bcnmafiacommon.E001205035Msg, res, disslTgtAdminMmbInfo
	}

	// 로그인 회원 권한 체크
	loginMmbAuth, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminDissl-->loginMmbAuth, loginMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205027, err.Error())
		return false, bcnmafiacommon.E001205035, bcnmafiacommon.E001205035Msg, res, disslTgtAdminMmbInfo
	}

	// 해임 대상 운영자 정보
	disslTgtAdminInfo, err := cartAdminAuthInfo(db, pRequest.CartNo, disslTgtAdminMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminDissl-->disslTgtAdminInfo", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205037, err.Error())
		return false, bcnmafiacommon.E001205035, bcnmafiacommon.E001205035Msg, res, disslTgtAdminMmbInfo
	}

	// 해임 운영자 등록 체크
	if (strings.Compare(disslTgtAdminInfo.CartMmbDvCd, "CA02500002") != 0) && (strings.Compare(disslTgtAdminInfo.AdminAppottStCd, "CA00500001") != 0) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminDissl-->mmbCartAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminDissl-->adminMmbCartAuthInfo")
		return false, bcnmafiacommon.E001205038, bcnmafiacommon.E001205038Msg, res, disslTgtAdminMmbInfo
	}

	// 로그인 회원이 개설자 또는 운영자이며 운영자 관리여부가 Y이고 임명 상태일 경우 변경 가능
	if strings.Compare(loginMmbAuth.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(loginMmbAuth.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(loginMmbAuth.CartAdminMgntYn, "Y") == 0 && strings.Compare(loginMmbAuth.AdminAppottStCd, "CA00500001") == 0) {

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 회원 가입 카르텔 정보에 언더보스 대상 회원에 대한 해임 정보 업데이트
		srvrTime, _ := utility.GetSrvrTime(db)
		dMmbNtryCartInfo := tx.Table("mmb_ntry_cart_info").Where("mmb_reg_id = ?", disslTgtAdminMmbInfo.MmbRegId).Where("cart_reg_id = ?", loginMmbAuth.CartRegId)
		err := dMmbNtryCartInfo.Updates(map[string]interface{}{
			"cart_mmb_grd_reg_id": cartBaseGrdRegId,  // 카르텔회원등급등록ID
			"moddt":               srvrTime,          // 수정일
			"modifr":              pMmbInfo.MmbRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminDissl-->dMmbNtryCartInfo-->Updates", err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205035, bcnmafiacommon.E001205035Msg, res, disslTgtAdminMmbInfo
		}

		dCartAuthAdminInfo := tx.Table("mmb_ntry_cart_admin_info").Where("mmb_reg_id = ?", disslTgtAdminMmbInfo.MmbRegId).Where("cart_reg_id = ?", loginMmbAuth.CartRegId)
		err = dCartAuthAdminInfo.Updates(map[string]interface{}{
			"admin_appott_st_cd":    "CA00500002",      // 운영자임명상태코드
			"admin_auth_dtdissl":    srvrTime,          // 운영자권한해임일
			"cart_all_auth_yn":      "N",               // 전체권한여부
			"cart_admin_mgnt_yn":    "N",               // 언더보스관리여부
			"cart_mmb_mgnt_yn":      "N",               // 회원관리여부
			"cart_noti_mttr_reg_yn": "N",               // 공지사항등록여부
			"cart_brd_cre_yn":       "N",               // 게시판생성여부
			"cart_mmb_grd_mgnt_yn":  "N",               // 카르텔회원등급관리여부
			"cart_sscrp_brd_cre_yn": "N",               // 카르텔구독게시판생성여부
			"moddt":                 srvrTime,          // 수정일
			"modifr":                pMmbInfo.MmbRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminDissl-->dCartAuthInfo-->Updates", err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205035, bcnmafiacommon.E001205035Msg, res, disslTgtAdminMmbInfo
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminDissl->Commit Error", txErr.Error())
			return false, bcnmafiacommon.E001205035, bcnmafiacommon.E001205035Msg, res, disslTgtAdminMmbInfo
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAdminDissl-->mmbCartAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAdminDissl-->genCrdCnt", bcncommon.E000100001+":"+"언더보스 관리 권한이 없습니다")
		return false, bcnmafiacommon.E001205034, bcnmafiacommon.E001205034Msg, res, disslTgtAdminMmbInfo
	}
	return true, "", "", res, disslTgtAdminMmbInfo
}

// CartAdminAuthPlcyInq : 카르텔 운영자 권한 정책 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartUndbosAuthPlcyInqReq *bmlmafiacart.CartUndbosAuthPlcyInqReq
// @Return bmlmafiacart.CartUndbosAuthPlcyInqReply, bool, string, string
func CartAdminAuthPlcyInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartAdminAuthPlcyInqReq) (bmlmafiacart.CartAdminAuthPlcyInqReply, bool, string, string) {
	var (
		mmbCartAuthInfo           bmlmafiacart.MmbCartAuthInfo           // 회원 카르텔 권한 정보
		cartAdminAuthPlcyInqReply bmlmafiacart.CartAdminAuthPlcyInqReply // 회신정보
	)

	// 로그인 회원 권한 체크
	loginMmbAuth, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminAuthPlcyInq-->cartAdminAuthInfo-->loginMmbAuth, loginMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205027, err.Error())
		return cartAdminAuthPlcyInqReply, false, bcnmafiacommon.E001205039, bcnmafiacommon.E001205039Msg
	}

	// 로그인 회원이 개설자 또는 운영자이며 운영자 관리여부가 Y이고 임명 상태일 경우 조회 가능
	if strings.Compare(loginMmbAuth.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(loginMmbAuth.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(loginMmbAuth.CartAdminMgntYn, "Y") == 0 && strings.Compare(loginMmbAuth.AdminAppottStCd, "CA00500001") == 0) {

		// 운영자 회원 정보 조회
		resultFlag, errCd, errMsg, adminMmbInfo := GetMmbInfo(db, "", pRequest.AdminMmbNo)
		if !resultFlag {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminAuthPlcyInq-->adminMmbInfo-->GetMmbInfo-->errCd", errCd)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminAuthPlcyInq-->adminMmbInfo-->GetMmbInfo-->errMsg", errMsg)
			return cartAdminAuthPlcyInqReply, false, bcnmafiacommon.E001205039, bcnmafiacommon.E001205039Msg
		}

		// 운영자의 카르텔 권한 정보 조회
		adminCartAuthInfo, err := cartAdminAuthInfo(db, pRequest.CartNo, adminMmbInfo)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminAuthPlcyInq-->cartAdminAuthInfo", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205039, err.Error())
			return cartAdminAuthPlcyInqReply, false, bcnmafiacommon.E001205039, bcnmafiacommon.E001205039Msg
		}

		cartAdminAuthPlcyInqReply.CartAllAuthYn = adminCartAuthInfo.CartAllAuthYn
		cartAdminAuthPlcyInqReply.CartAdminMgntYn = adminCartAuthInfo.CartAdminMgntYn
		cartAdminAuthPlcyInqReply.CartMmbMgntYn = adminCartAuthInfo.CartMmbMgntYn
		cartAdminAuthPlcyInqReply.CartNotiMttrRegYn = adminCartAuthInfo.CartNotiMttrRegYn
		cartAdminAuthPlcyInqReply.CartBrdCreYn = adminCartAuthInfo.CartBrdCreYn
		cartAdminAuthPlcyInqReply.CartMmbGrdMgntYn = adminCartAuthInfo.CartMmbGrdMgntYn
		cartAdminAuthPlcyInqReply.CartSscrpBrdCreYn = adminCartAuthInfo.CartSscrpBrdCreYn

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAdminAuthPlcyInq-->mmbCartAuthInfo", mmbCartAuthInfo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAdminAuthPlcyInq-->genCrdCnt")
		return cartAdminAuthPlcyInqReply, false, bcnmafiacommon.E001205034, bcnmafiacommon.E001205034Msg
	}

	return cartAdminAuthPlcyInqReply, true, "", ""
}

// CartAdminAuthSave : 카르텔 운영자 권한 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartAdminAuthSaveReq
// @Return bool, string, string
func CartAdminAuthSave(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartAdminAuthSaveReq) (bool, string, string, bmlmafiacart.CartAdminAuthSaveReply) {
	var (
		resp bmlmafiacart.CartAdminAuthSaveReply
	)

	// 로그인 회원 권한 체크
	loginMmbAuth, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminAuthSave-->cartAdminAuthInfo-->loginMmbAuth, loginMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205027, err.Error())
		return false, bcnmafiacommon.E001205040, bcnmafiacommon.E001205040Msg, resp
	}

	// 로그인 회원이 개설자 또는 운영자이며 운영자 관리여부가 Y이고 임명 상태일 경우 변경 가능
	if strings.Compare(loginMmbAuth.CartMmbDvCd, "CA02500001") == 0 || (strings.Compare(loginMmbAuth.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(loginMmbAuth.CartAdminMgntYn, "Y") == 0 && strings.Compare(loginMmbAuth.AdminAppottStCd, "CA00500001") == 0) {

		// 운영자 회원 정보 조회
		resultFlag, errCd, errMsg, adminMmbInfo := GetMmbInfo(db, "", pRequest.AdminMmbNo)
		if !resultFlag {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminAuthSave-->adminMmbInfo-->GetMmbInfo-->errCd", errCd)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminAuthSave-->adminMmbInfo-->GetMmbInfo-->errMsg", errMsg)
			return false, bcnmafiacommon.E001205040, bcnmafiacommon.E001205040Msg, resp
		}

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		srvrTime, _ := utility.GetSrvrTime(db)
		dMmbNtryCartadminInfo := tx.Table("mmb_ntry_cart_admin_info").Where("mmb_reg_id = ?", adminMmbInfo.MmbRegId).Where("cart_reg_id = ?", loginMmbAuth.CartRegId)
		err := dMmbNtryCartadminInfo.Updates(map[string]interface{}{
			"cart_all_auth_yn":      pRequest.CartAllAuthYn,     // 전체권한여부
			"cart_admin_mgnt_yn":    pRequest.CartAdminMgntYn,   // 운영자관리여부
			"cart_mmb_mgnt_yn":      pRequest.CartMmbMgntYn,     // 회원관리여부
			"cart_noti_mttr_reg_yn": pRequest.CartNotiMttrRegYn, // 공지사항등록여부
			"cart_brd_cre_yn":       pRequest.CartBrdCreYn,      // 게시판생성여부
			"cart_mmb_grd_mgnt_yn":  pRequest.CartMmbGrdMgntYn,  // 카르텔회원등급관리여부
			"cart_sscrp_brd_cre_yn": pRequest.CartSscrpBrdCreYn, // 카르텔구독게시판생성여부
			"moddt":                 srvrTime,                   // 수정일
			"modifr":                pMmbInfo.MmbRegId,          // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminAuthSave-->dMmbNtryCartadminInfo-->Updates", err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001205040, bcnmafiacommon.E001205040Msg, resp

		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartAdminAuthSave->Commit Error", txErr.Error())
			return false, bcnmafiacommon.E001205040, bcnmafiacommon.E001205040Msg, resp

		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAdminAuthSave-->mmbCartAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartAdminAuthSave-->genCrdCnt", bcncommon.E000100001+":"+"언더보스 관리 권한이 없습니다")
		return false, bcnmafiacommon.E001205034, bcnmafiacommon.E001205034Msg, resp
	}
	return true, "", "", resp
}
