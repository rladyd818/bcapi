package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// CartReg : 카르텔 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pCartRegReq *bmlmafiacart.CartRegReq
// @Return bool, string, string
func CartReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartRegReq *bmlmafiacart.CartRegReq) (bool, string, string) {

	var (
		nftStarCrdCnt int64 = 0 // nft 스타카드 보유 카운트
	)

	// 회원 정보가 있으면 카르텔 생성
	if len(pMmbInfo.MmbRegId) > 0 {
		// 카르텔 개설 조건 체크
		// Star카드 보유 여부 체크
		db.Table("nft_crd").Where("cur_ownr_mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("nft_crd_dv_cd = 'NF00100001'").Where("nft_crd_grd_cd = 'NF00200002'").Where("nft_crd_st_cd IN ('NF00300004','NF00300005')").Count(&nftStarCrdCnt)

		nftStarCrdCnt = 1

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

			// 카르텔 번호 생성
			var newCartNoInfo bmlmafiacart.NewCartNoInfo
			if err := db.Select("cnft.fn_get_biz_no(999999999) as cart_no").Table("dummy").Find(&newCartNoInfo).Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "CartReg->cart max cart_no", err.Error())
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001200001, err.Error())
				return false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg
			}

			// 카르텔 생성
			cart := dbmlmafiacart.Cart{
				CartRegId:   cartRegId,               //카르텔등록ID
				CartNo:      newCartNoInfo.NewCartNo, //카르텔번호
				CartNm:      pCartRegReq.CartNm,      //카르텔명
				CartStCd:    "CA00100001",            //카르텔상태코드
				CartCredt:   srvrTime,                //카르텔생성일
				CurMmbCnt:   0,                       //현재회원수
				CartDestn:   pCartRegReq.CartDestn,   //카르텔설명
				CncrnSphrCd: pCartRegReq.CncrnSphrCd, //관심분야코드
				CartLvlCd:   "CA00200001",            //카르텔레벨코드
				NtryApvYn:   pCartRegReq.NtryApvYn,   //가입승인여부
				Regdt:       srvrTime,                //등록일
				Regr:        pMmbInfo.MmbRegId,       //등록자
			}

			if err := tx.Create(&cart).Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "CartReg->dbmlmafiacart.Cart", err.Error())
				tx.Rollback()
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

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
					cnft.fn_get_biz_no(999999999),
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
				utility.PrintLog(bcncommon.SystemLogError, "CartReg->INSERT INTO cnft.cart_brd", err)
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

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
				utility.PrintLog(bcncommon.SystemLogError, "CartReg->INSERT INTO cnft.cart_brd_auth", err)
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 트랜잭션 COMMIT or 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogError, "CartReg->Commit Error", txErr.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

		} else {
			return false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg
		}
	} else {
		return false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg
	}

	return true, "", ""
}
