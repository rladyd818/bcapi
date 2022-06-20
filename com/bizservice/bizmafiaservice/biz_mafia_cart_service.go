package bizmafiaservice

import (
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"
)

func init() {
}

// CartReg : 카르텔 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pCartRegReq *bmlmafiacart.CartRegReq
// @Return bool, string, string
func CartReg(db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pCartRegReq *bmlmafiacart.CartRegReq) (bool, string, string) {

	var (
		nftStarCrdCnt int64 = 0 // nft 스타카드 보유 카운트
	)

	// 회원 정보 조회
	var mmbInfo bmlmafiamem.MmbInfo

	dMmbInfo := db.Select(`
					mi.mmb_reg_id,
					mi.mmb_st_cd,
					cc1.com_cd_nm as mmb_st_nm,
					mi.mmb_no,
					mi.nick,
					mi.st_msg,
					mi.korn_nm,
					mi.eng_nm,
					mi.birthdt,
					mi.gndr_cd,
					cc2.com_cd_nm as gndr_nm,
					mi.eml,
					mi.cphone_cnty_no,
					mi.cphone_no,
					mi.pin_no,
					mi.mmb_grd_cd,
					cc3.com_cd_nm as mmb_grd_nm,
					mi.prof_nft_crd_reg_id,
					mi.act_info_rlse_yn,
					mi.ntrydt,
					mi.wtddt,
					mi.inactdt,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn,
					mi.all_coment_notc_yn
				`)
	dMmbInfo = dMmbInfo.Table(`(SELECT
					mmb_reg_id,
					mmb_st_cd,
					mmb_no,
					nick,
					st_msg,
					korn_nm,
					eng_nm,
					birthdt,
					gndr_cd,
					eml,
					cphone_cnty_no,
					cphone_no,
					pin_no,
					mmb_grd_cd,
					prof_nft_crd_reg_id,
					act_info_rlse_yn,
					ntrydt,
					wtddt,
					inactdt,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn,
					all_coment_notc_yn
	FROM mmb_info
	WHERE mmb_reg_id = ?) mi`, pWebAppTokenInfo.TokenMmbRegID)
	dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
	dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
	dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")
	//dMmbInfo = dMmbInfo.Where("mi.mmb_reg_id = ?", pWebAppTokenInfo.TokenMmbRegID)
	dMmbInfo = dMmbInfo.Where("mi.mmb_no = ?", pCartRegReq.MmbNo)

	// 회원 정보 검색
	if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CartReg-->mmbInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 카르텔 개설 조건 체크
	// Star카드 보유 여부 체크
	db.Table("nft_crd").Where("cur_ownr_mmb_reg_id = ?", pWebAppTokenInfo.TokenMmbRegID).Where("nft_crd_dv_cd = 'NF00100001'").Where("nft_crd_grd_cd = 'NF00200002'").Where("nft_crd_st_cd IN ('NF00300004','NF00300005')").Count(&nftStarCrdCnt)

	// Star카드 보유 시 카르텔 생성
	if nftStarCrdCnt > 0 {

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
		utility.PrintLog(bcncommon.SystemLogDebug, "cartRegId=", cartRegId)

		// Max 카르텔 번호 조회
		var maxCartNoInfo bmlmafiacart.MaxCartNoInfo
		if err := db.Select("IFNULL(MAX(cart_no)+1,1) as cart_no").Table("cart").First(&maxCartNoInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartReg->cart max cart_no", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 카르텔 임시 이미지 가져오기

		// 카르텔 생성
		cart := dbmlmafiacart.Cart{
			CartRegId:   cartRegId,                      //카르텔등록ID
			CartNo:      maxCartNoInfo.MaxCartNo,        //카르텔번호
			CartNm:      pCartRegReq.CartNm,             //카르텔명
			CartStCd:    "CA00100001",                   //카르텔상태코드
			CartCredt:   srvrTime,                       //카르텔생성일
			CurMmbCnt:   0,                              //현재회원수
			CartDestn:   pCartRegReq.CartDestn,          //카르텔설명
			CncrnSphrCd: pCartRegReq.CncrnSphrCd,        //관심분야코드
			CartLvlCd:   "CA00200001",                   //카르텔레벨코드
			NtryApvYn:   pCartRegReq.NtryApvYn,          //가입승인여부
			Regdt:       srvrTime,                       //등록일
			Regr:        pWebAppTokenInfo.TokenMmbRegID, //등록자
		}

		if err := tx.Create(&cart).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "", err.Error())
			tx.Rollback()
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 카르텔 게시판 생성

		// 카르텔 게시판 권한 생성

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogError, "", txErr.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

	} else {
		return false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg
	}

	return true, "", ""
}
