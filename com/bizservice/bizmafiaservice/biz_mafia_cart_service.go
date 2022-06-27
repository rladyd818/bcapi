package bizmafiaservice

import (
	bmlcommon "bcapi/com/bizmodels/common"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	"bcapi/lib/utility"
)

func init() {
}

// BossListInquiry : 보스 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func BossListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pBossListInquiryReq *bmlmafiacart.BossListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlConcernListInquiry : 카르텔 관심사 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlConcernListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlConcernListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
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
	resultFlag, errCd, errMsg, mmbInfo := GetMmbInfo(db, pWebAppTokenInfo.TokenMmbRegID, pCartRegReq.MmbNo)
	utility.PrintLog(bcncommon.SystemLogDebug, "errCd=", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "errMsg=", errMsg)

	// 회원 정보가 있으면 카르텔 생성
	if resultFlag && len(mmbInfo.MmbRegId) > 0 {
		// 카르텔 개설 조건 체크
		// Star카드 보유 여부 체크
		db.Table("nft_crd").Where("cur_ownr_mmb_reg_id = ?", mmbInfo.MmbRegId).Where("nft_crd_dv_cd = 'NF00100001'").Where("nft_crd_grd_cd = 'NF00200002'").Where("nft_crd_st_cd IN ('NF00300004','NF00300005')").Count(&nftStarCrdCnt)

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
	} else {
		return false, bcnmafiacommon.E001200001, bcnmafiacommon.E001200001Msg
	}

	return true, "", ""
}

// CartlOpenApprovalProcess : 카르텔 개설 승인 처리
// @Summary :
// @Description :
// @Param
// @Return
func CartlOpenApprovalProcess(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlOpenApprovalProcessReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlMainInfoInquiry : 카르텔 메인 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlMainInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlMainInfoInquiryReq) gin.H {

	var (
		rslt gin.H
		err  error
	)

	mmbInfo := dbmlmafiamem.MmbInfo{}
	mmbNtryCart := dbmlmafiacart.MmbNtryCart{}
	cart := dbmlmafiacart.Cart{}
	comCdInfo := dbmlcommon.ComCdInfo{}
	//mmbNtryCarts := []dbmlmafiacart.MmbNtryCart{}
	// 카르텔 메인 정보 조회 응답
	cartlMainInfoInquiryReply := bmlmafiacart.CartlMainInfoInquiryReply{
		RcmdCartSummaryList: []bmlmafiacart.RcmdCartSummaryList{},
		MmbCartList:         []bmlmafiacart.MmbCartList{},
	}
	mmbCartLists := []bmlmafiacart.MmbCartList{}
	//mmbCartList := bmlmafiacart.MmbCartList{}
	// TODO 추천카르텔 목록 조회 - 추천카르텔 DB 조회방법 설계상 확인 필요
	// 회원카르텔 목록
	err = db.Select(fmt.Sprintf(`*, ` + mmbNtryCart.TableName() + `.cart_ntry_st_cd AS cartl_entry_state_code
		, (SELECT com_cd_nm FROM ` + comCdInfo.TableName() + ` WHERE com_cd = ` + mmbNtryCart.TableName() + `.cart_ntry_st_cd) AS cart_ntry_st_nm`)).
		Model(&mmbNtryCart).
		Joins(fmt.Sprintf(`JOIN 
				(SELECT * FROM ` + mmbInfo.TableName() + ` WHERE mmb_no = "` + pSocCertInfo.MmbNo + `") mmb_info
				ON ` + mmbInfo.TableName() + `.mmb_reg_id = ` + mmbNtryCart.TableName() + `.mmb_reg_id
		`)).
		Joins(fmt.Sprintf(`JOIN ` + cart.TableName() + `
				ON ` + mmbNtryCart.TableName() + `.cart_reg_id = cart.cart_reg_id
		`)).
		Scan(&mmbCartLists).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select mmbNtryCart", err.Error())
	}
	cartlMainInfoInquiryReply.MmbCartList = mmbCartLists

	rslt = gin.H{
		bcncommon.CommonResultD: cartlMainInfoInquiryReply,
	}
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// RecomCartlListInquiry : 추천 카르텔 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func RecomCartlListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.RecomCartlListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlMainEntryRequest : 카르텔 가입 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlMainEntryRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlMainEntryRequestReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	mmbInfo := dbmlmafiamem.MmbInfo{}
	mmbNtryCart := dbmlmafiacart.MmbNtryCart{}
	cart := dbmlmafiacart.Cart{}
	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	err = db.Model(&mmbNtryCart).
		Where(fmt.Sprintf(`mmb_reg_id = (select mmb_reg_id from `+mmbInfo.TableName()+` where mmb_no = "`+pSocCertInfo.MmbNo+`")`)).
		Where(fmt.Sprintf(`cart_reg_id = (select cart_reg_id from `+cart.TableName()+` where cart_no = "`+pSocCertInfo.CartNo+`")`)).
		Update("ntry_reqdt", srvrTime).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select mmbNtryCart Update", err.Error())
	}

	cartlMainEntryRequestReply := bmlmafiacart.CartlMainEntryRequestReply{}
	err = db.Model(&mmbNtryCart).Find(&cartlMainEntryRequestReply).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select mmbNtryCart Select", err.Error())
	}

	rslt = gin.H{
		bcncommon.CommonResultD: cartlMainEntryRequestReply,
	}
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlInfoInquiry : 카르텔 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// PostListInquiry : 게시글 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func PostListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.PostListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CommentListInquiry : 댓글 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func CommentListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CommentListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlMenuInquiry : 카르텔 메뉴 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlMenuInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlMenuInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlMenuBookmarkRegRequest : 카르텔 메뉴 즐겨찾기 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlMenuBookmarkRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlMenuBookmarkRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlMenuBookmarkReleaseRequest : 카르텔 메뉴 즐겨찾기 해제 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlMenuBookmarkReleaseRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlMenuBookmarkReleaseRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlDetilMainSearchInfoInquiry : 카르텔 상세 메인 검색 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlDetilMainSearchInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlDetilMainSearchInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// PostSearchListInquiry : 게시글 검색 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func PostSearchListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.PostSearchListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlEntryRequest : 카르텔 가입 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlEntryRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlEntryRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlInvitationMemberListInquiry : 카르텔 초대 맴버 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlInvitationMemberListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlInvitationMemberListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlInvitationRequest : 카르텔 초대 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlInvitationRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlInvitationRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlBoardListInquiry : 게시판 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlBoardListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlBoardAuthorityListInquiry : 게시판 권한 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardAuthorityListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlBoardAuthorityListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlBoardRegRequest : 게시판 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlBoardRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlBoardChangeRequest : 게시판 수정 오청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlBoardChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// CartlBoardDeleteRequest : 게시판 삭제 오청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiacart.CartlBoardDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// simplepagination_sample
// {
//    "d": {
//        "page_number": 6,
//        "pagerecnum": 3
//    }
//}
func simplepagination_sample(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pBossListInquiryReq *bmlmafiacart.BossListInquiryReq) gin.H {

	// 보스 목록 조회 DTO
	bossListInquiryReply := bmlmafiacart.BossListInquiryReply{}

	var (
		err error
	)

	pagination := utility.InitSimplePagination(bmlcommon.PageInfoReq{
		PageNo:     pBossListInquiryReq.PageNo,
		Pagerecnum: pBossListInquiryReq.Pagerecnum,
	}, "mmb_info.korn_nm", "asc")

	var mmbInfos []dbmlmafiamem.MmbInfo
	err = db.Scopes(utility.SimplePaginate(&mmbInfos, &pagination, db)).Model(&mmbInfos).Scan(&mmbInfos).Error
	pi := utility.SetPageInfo(pagination)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select member info", err.Error())
	}

	bossListInquiryReply.BosList = []bmlmafiacart.BossInfo{}
	for _, v := range mmbInfos {
		bossListInquiryReply.BosList = append(bossListInquiryReply.BosList, bmlmafiacart.BossInfo{
			MmbNo: v.MmbNo,
			MmbNm: v.KornNm,
		})
	}
	bossListInquiryReply.PageInfo = pi

	rslt := gin.H{
		bcncommon.CommonResultD: bossListInquiryReply,
	}
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}
