package bizmafiaservice

import (
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	"errors"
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
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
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

// CartlMainInfoInquiry : CART-02-001 카르텔 메인 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlMainInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlMainInfoInquiryReq) gin.H {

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
				(SELECT * FROM ` + mmbInfo.TableName() + ` WHERE mmb_no = "` + pRequest.MmbNo + `") mmb_info
				ON ` + mmbInfo.TableName() + `.mmb_reg_id = ` + mmbNtryCart.TableName() + `.mmb_reg_id
		`)).
		Joins(fmt.Sprintf(`JOIN ` + cart.TableName() + `
				ON ` + mmbNtryCart.TableName() + `.cart_reg_id = cart.cart_reg_id
		`)).
		Scan(&mmbCartLists).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select mmbNtryCart", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}
	cartlMainInfoInquiryReply.MmbCartList = mmbCartLists

	rslt = gin.H{
		bcncommon.CommonResultD: cartlMainInfoInquiryReply,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// RecomCartlListInquiry : CART-02-002 추천 카르텔 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func RecomCartlListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.RecomCartlListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlMainEntryRequest : CART-02-003 카르텔 가입 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlMainEntryRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlMainEntryRequestReq) gin.H {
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
		Where(fmt.Sprintf(`mmb_reg_id = (select mmb_reg_id from `+mmbInfo.TableName()+` where mmb_no = "`+pRequest.MmbNo+`")`)).
		Where(fmt.Sprintf(`cart_reg_id = (select cart_reg_id from `+cart.TableName()+` where cart_no = "`+pRequest.CartNo+`")`)).
		Update("ntry_reqdt", srvrTime).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select mmbNtryCart Update", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	cartlMainEntryRequestReply := bmlmafiacart.CartlMainEntryRequestReply{}
	err = db.Model(&mmbNtryCart).Find(&cartlMainEntryRequestReply).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select mmbNtryCart Select", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	rslt = gin.H{
		bcncommon.CommonResultD: cartlMainEntryRequestReply,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlInfoInquiry :  CART-03-001 카르텔 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlInfoInquiryReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	// cartel post schema
	cartPost := dbmlmafiacart.CartPost{}
	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// cartel board schema
	cartBrd := dbmlmafiacart.CartBrd{}
	// cartel post file schema
	cartPostFile := dbmlmafiacart.PostFile{}
	notiAndPostWithFileList := bmlmafiacart.NotiAndPostWithFileList{}

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry checkUseAuthCartl", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	err = db.Model(&cartPost).
		Joins(fmt.Sprintf(`join ` + cartBrd.TableName() + ` on ` + cartPost.TableName() + `.cart_brd_reg_id = ` + cartBrd.TableName() + `.cart_brd_reg_id
    		and ` + cartBrd.TableName() + `.brd_typ_cd = "` + bcnmafiacart.CartBrdTypeNoticemttrs + `" or ` + cartBrd.TableName() + `.brd_typ_cd = "` + bcnmafiacart.CartBrdTypeNormal + `"`)).
		Joins(fmt.Sprintf(`join (select * from ` + cart.TableName() + ` where cart_no = "` + pRequest.CartNo + `") ` + cart.TableName() + `
    		on ` + cartBrd.TableName() + `.cart_reg_id = ` + cart.TableName() + `.cart_reg_id`)).
		Joins(fmt.Sprintf(`right outer join ` + cartPostFile.TableName() + ` on ` + cartPost.TableName() + `.cart_post_reg_id = ` + cartPostFile.TableName() + `.cart_post_reg_id`)).
		Scan(&notiAndPostWithFileList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry notiAndPostWithFileList", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	rslt = gin.H{
		bcncommon.CommonResultD: notiAndPostWithFileList,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// checkUseAuthCartl 카르텔 이용 가능 여부 체크
func checkUseAuthCartl(db *gorm.DB, mmbNo string, cartNo string) error {
	var (
		err error
	)

	// member schema
	mmbInfo := dbmlmafiamem.MmbInfo{}
	// member entry cartel schema
	mmbNtryCart := dbmlmafiacart.MmbNtryCart{}
	// cartel schema
	cart := dbmlmafiacart.Cart{}

	// 맴버의 카르텔 잠여중 여부를 확인
	err = db.Model(&mmbNtryCart).
		Joins(fmt.Sprintf(`join ` + cart.TableName() + ` on ` + cart.TableName() + `.cart_reg_id = ` + mmbNtryCart.TableName() + `.cart_reg_id
			and ` + cart.TableName() + `.cart_no = "` + cartNo + `"`)).
		Joins(fmt.Sprintf(`join (select * from ` + mmbInfo.TableName() + ` where mmb_no = "` + mmbNo + `") mmb_info
			 on ` + mmbInfo.TableName() + `.mmb_reg_id = ` + mmbNtryCart.TableName() + `.mmb_reg_id`)).
		Find(&mmbNtryCart).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry mmbNtryCart", err.Error())
		return err
	}
	// 카르텔 가입 상태가 참여중인지 여부 확인
	checkMsgNtry := getMsgNoServiceOfCartNtrySt(mmbNtryCart.CartNtryStCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "checkMsgNtry", checkMsgNtry)
	if checkMsgNtry != "ok" {
		return errors.New(checkMsgNtry)
	}

	return err
}

// 카르텔 가입 상태에 따른 서비스 이용 불가 메시지
func getMsgNoServiceOfCartNtrySt(stCd string) string {
	var rtMsg string
	switch stCd {
	case bcnmafiacart.CartNtryStJoinReq: //가입신청
		rtMsg = "가입신청이 완료되었지만, 가입심사 후 이용 가능합니다. 가입심사를 기다려 주시기 바랍니다."
	case bcnmafiacart.CartNtryStJoinReview: //가입심사중
		rtMsg = "가입심사가 진행중입니다. 가입심사 완료 후 이용 가능합니다. 가입심사결과를 기다려 주시기 바랍니다."
	case bcnmafiacart.CartNtryStJoinReject: //가입불가
		rtMsg = "가입이 불가합니다. 가입을 원하시는 경우 고객센터에 문의 바랍니다."
	case bcnmafiacart.CartNtryStJoined: //참여중
		rtMsg = "ok"
	case bcnmafiacart.CartNtryStSuspended: //정지
		rtMsg = "카르텔 회원 활동이 정지된 상태입니다."
	case bcnmafiacart.CartNtryStWithdrawal: //탈퇴
		rtMsg = "탈퇴한 카르텔은 가입조건을 확인 후 재가입하여 이용하시기 바랍니다."
	case bcnmafiacart.CartNtryStBanned: //강제탈퇴
		rtMsg = "카르텔에서 강제탈퇴 되어 이용하실 수 없습니다."
	case "": // 미가입 카르텔
		rtMsg = "미가입 카르텔은 이용하실 수 없습니다."
	}
	return rtMsg
}

// PostListInquiry : CART-03-002 게시글 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func PostListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.PostListInquiryReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	// cartel post schema
	cartPost := dbmlmafiacart.CartPost{}
	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// cartel board schema
	cartBrd := dbmlmafiacart.CartBrd{}
	// cartel post file schema
	cartPostFile := dbmlmafiacart.PostFile{}
	notiAndPostWithFileList := bmlmafiacart.NotiAndPostWithFileList{}

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry checkUseAuthCartl", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	err = db.Model(&cartPost).
		Joins(fmt.Sprintf(`join ` + cartBrd.TableName() + ` on ` + cartPost.TableName() + `.cart_brd_reg_id = ` + cartBrd.TableName() + `.cart_brd_reg_id
    		and ` + cartBrd.TableName() + `.brd_typ_cd = "` + bcnmafiacart.CartBrdTypeNormal + `"`)).
		Joins(fmt.Sprintf(`join (select * from ` + cart.TableName() + ` where cart_no = "` + pRequest.CartNo + `") ` + cart.TableName() + `
    		on ` + cartBrd.TableName() + `.cart_reg_id = ` + cart.TableName() + `.cart_reg_id`)).
		Joins(fmt.Sprintf(`right outer join ` + cartPostFile.TableName() + ` on ` + cartPost.TableName() + `.cart_post_reg_id = ` + cartPostFile.TableName() + `.cart_post_reg_id`)).
		Scan(&notiAndPostWithFileList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry notiAndPostWithFileList", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	rslt = gin.H{
		bcncommon.CommonResultD: notiAndPostWithFileList,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CommentListInquiry : CART-03-003 댓글 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func CommentListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CommentListInquiryReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	// cartel post schema
	cartPost := dbmlmafiacart.CartPost{}
	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// cartel board schema
	cartBrd := dbmlmafiacart.CartBrd{}
	// cartel post comment schema
	postComent := dbmlmafiacart.PostComent{}

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry checkUseAuthCartl", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	err = db.Model(&postComent).
		Joins(fmt.Sprintf(`join (select * from ` + cartPost.TableName() + ` where bltn_no = "` + pRequest.BltnNo + `"/*게시번호*/) cart_post
 			on ` + cartPost.TableName() + `.cart_post_reg_id = ` + postComent.TableName() + `.cart_post_reg_id`)).
		Joins(fmt.Sprintf(`join ` + cartBrd.TableName() + `
    		on ` + cartBrd.TableName() + `.cart_brd_reg_id = ` + cartPost.TableName() + `.cart_brd_reg_id`)).
		Joins(fmt.Sprintf(`join (select * from ` + cart.TableName() + ` where cart_no = "` + pRequest.CartNo + `"/*카르텔 번호*/) cart
			on ` + cart.TableName() + `.cart_reg_id = ` + cartBrd.TableName() + `.cart_reg_id`)).
		Scan(&postComent).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentListInquiry postComent", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	rslt = gin.H{
		bcncommon.CommonResultD: postComent,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlMenuInquiry : CART-03-004 카르텔 메뉴 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlMenuInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlMenuInquiryReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	// member schema
	mmbInfo := dbmlmafiamem.MmbInfo{}
	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// cartel board schema
	cartBrd := dbmlmafiacart.CartBrd{}
	// member entry cartel schema
	mmbNtryCart := dbmlmafiacart.MmbNtryCart{}
	// nft card schema
	nftCrd := dbmlmafianft.NftCrd{}
	// nft card image schema
	nftCrdImg := dbmlmafianft.NftCrdImg{}
	cartlMenuInquiryReply := bmlmafiacart.CartlMenuInquiryReply{}

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry checkUseAuthCartl", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	// 회원의 카르텔 회원 등급, 닉네임, 프로필 카드 이미지
	err = db.Model(&mmbInfo).
		Where("mmb_no", pRequest.MmbNo).
		Joins(fmt.Sprintf(`join (select cart_reg_id, mmb_reg_id, cart_mmb_grd_cd from ` + mmbNtryCart.TableName() + `) ` + mmbNtryCart.TableName() + `
    		on ` + mmbNtryCart.TableName() + `.mmb_reg_id = ` + mmbInfo.TableName() + `.mmb_reg_id`)).
		Joins(fmt.Sprintf(`join ` + nftCrd.TableName() + `
    		on ` + nftCrd.TableName() + `.nft_crd_reg_id = ` + mmbInfo.TableName() + `.prof_nft_crd_reg_id
    		and ` + nftCrd.TableName() + `.cur_ownr_mmb_reg_id = ` + mmbInfo.TableName() + `.mmb_reg_id`)).
		Joins(fmt.Sprintf(`join ` + nftCrdImg.TableName() + `
    		on ` + nftCrdImg.TableName() + `.nft_crd_reg_id = ` + nftCrd.TableName() + `.nft_crd_reg_id`)).
		Scan(&cartlMenuInquiryReply).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuInquiry cartlMenuInquiryReply", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	// 카르텔의 게시판 목록
	err = db.Model(&cartBrd).
		Joins(fmt.Sprintf(`join (select * from ` + cart.TableName() + ` where cart_no = "` + pRequest.CartNo + `"/*카르텔 번호*/) cart
			on ` + cart.TableName() + `.cart_reg_id = ` + cartBrd.TableName() + `.cart_reg_id`)).
		Scan(&cartBrd).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuInquiry cartBrd", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}
	//cartlMenuInquiryReply.BrdList = bmlmafiacart.BrdList(cartBrd)

	rslt = gin.H{
		bcncommon.CommonResultD: cartlMenuInquiryReply,
	}
	rslt1 := gin.H{
		bcncommon.CommonResultD: cartBrd,
	}
	utility.ApndD(rslt, rslt1)
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlMenuBookmarkRegRequest : CART-03-005 카르텔 메뉴 즐겨찾기 등록/해제 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlMenuBookmarkRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlMenuBookmarkRegRequestReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	// member schema
	mmbInfo := dbmlmafiamem.MmbInfo{}
	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// cartel board schema
	cartBrd := dbmlmafiacart.CartBrd{}
	// member entry cartel schema
	mmbNtryCart := dbmlmafiacart.MmbNtryCart{}
	// 카르텔 게시판 즐겨찾기 스키마
	mmbCartBrdBkmk := dbmlmafiacart.MmbCartBrdBkmk{}

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry checkUseAuthCartl", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	// 해당 게시판 즐겨찾기 조회
	db = db.Model(&mmbCartBrdBkmk).
		Joins(fmt.Sprintf(`join (select * from ` + mmbInfo.TableName() + ` where mmb_no = "` + pRequest.MmbNo + `"/*회원번호*/) mmb_info
			on ` + mmbInfo.TableName() + `.mmb_reg_id = ` + mmbCartBrdBkmk.TableName() + `.mmb_reg_id`)).
		Joins(fmt.Sprintf(`join ` + mmbNtryCart.TableName() + ` on ` + mmbNtryCart.TableName() + `.mmb_reg_id = ` + mmbInfo.TableName() + `.mmb_reg_id`)).
		Joins(fmt.Sprintf(`join (select * from ` + cart.TableName() + ` where cart_no = "` + pRequest.CartNo + `"/*카르텔번호*/) ` + cart.TableName() + `
    		on ` + cart.TableName() + `.cart_reg_id = ` + mmbNtryCart.TableName() + `.cart_reg_id`)).
		Joins(fmt.Sprintf(`join (select * from ` + cartBrd.TableName() + ` where brd_no = "` + pRequest.BrdNo + `"/*게시판번호*/) ` + cartBrd.TableName() + `
			on ` + cartBrd.TableName() + `.cart_reg_id = ` + cart.TableName() + `.cart_reg_id`))

	//게시판즐겨찾기여부에 따라 삭제할지 추가할지 여부가 결정됨
	if pRequest.BrdBkmkYn != bcnmafiacart.FlagY {
		// 즐겨찾기 조회 삭제
		// TODO 조회한 것을 한 트랜젝션에 가능한지 확인 필요
		err = db.Find(&mmbCartBrdBkmk).Delete(&mmbCartBrdBkmk).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry Find mmbCartBrdBkmk", err.Error())
			return utility.MakeHResultInfo("", err.Error())
		}
		// 즐겨찾기 삭제
		//err = db.Delete(&mmbCartBrdBkmk).Error
		//if err != nil {
		//	utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry Delete mmbCartBrdBkmk", err.Error())
		//	return utility.MakeHResultInfo("", err.Error())
		//}
	} else {
		// 즐겨찾기 추가
		// TODO 조회한 것을 한 트랜젝션에 가능한지 확인 필요
		err = db.Find(&mmbCartBrdBkmk).Create(&mmbCartBrdBkmk).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry Find mmbCartBrdBkmk", err.Error())
			return utility.MakeHResultInfo("", err.Error())
		}
		// 즐겨찾기 추가
		//err = db.Create(&mmbCartBrdBkmk).Error
		//if err != nil {
		//	utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry Create mmbCartBrdBkmk", err.Error())
		//	return utility.MakeHResultInfo("", err.Error())
		//}
	}
	// 카르텔 번호로 게시판을 찾고 게시판의 등록 아이디로 즐겨찾기에서 중복이 있는지 확인 후 있으면 동일한 등록아이디를 업데이트하고 없다면 생성

	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlInvitationMemberListInquiry :  CART-04-001  카르텔 초대 회원 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlInvitationMemberListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlInvitationMemberListInquiryReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	// member schema
	mmbInfo := dbmlmafiamem.MmbInfo{}
	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// member entry cartel schema
	mmbNtryCart := dbmlmafiacart.MmbNtryCart{}
	// 회원 카르텔 친구 초대 스키마
	mmbCartFrndIvtn := dbmlmafiacart.MmbCartFrndIvtn{}
	mmbList := []bmlmafiacart.MmbList{}

	err = db.Model(&mmbCartFrndIvtn).
		Joins(fmt.Sprintf(`join (select * from ` + mmbInfo.TableName() + ` where mmb_no = "` + pRequest.MmbNo + `"/*회원번호*/) ` + mmbInfo.TableName() + `
    		on ` + mmbInfo.TableName() + `.mmb_reg_id = ` + mmbCartFrndIvtn.TableName() + `.mmb_reg_id`)).
		Joins(fmt.Sprintf(`join ` + mmbNtryCart.TableName() + `
    		on ` + mmbNtryCart.TableName() + `.mmb_reg_id = ` + mmbInfo.TableName() + `.mmb_reg_id`)).
		Joins(fmt.Sprintf(`join (select * from ` + cart.TableName() + ` where cart_no = "` + string(pRequest.CartNo) + `"/*카르텔번호*/) ` + cart.TableName() + `
    		on ` + cart.TableName() + `.cart_reg_id = ` + mmbNtryCart.TableName() + `.cart_reg_id`)).
		Scan(&mmbList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationMemberListInquiry mmbList", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	rslt = gin.H{
		bcncommon.CommonResultD: mmbList,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlInvitationRequest : CART-04-002 카르텔 초대 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlInvitationRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlInvitationRequestReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	// member schema
	mmbInfo := dbmlmafiamem.MmbInfo{}
	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// 회원 카르텔 친구 초대 스키마
	mmbCartFrndIvtn := dbmlmafiacart.MmbCartFrndIvtn{}
	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// TODO 요청자가 카르텔 회원인지 확인
	// TODO 초대된 회원이 같은 카르텔에 기존에 이미 가입되었던 적이 있다면 충돌이 발생할 수 있음.
	// TODO - 초대 회원 목록 조회 무엇을 뜻하는가?
	//    - 초대 승인 대기중인?
	//    - 초대 되었던 지금까지의 모든 목록?
	//    - 내가 초대한??
	err = db.Exec(fmt.Sprintf(`insert into `+mmbCartFrndIvtn.TableName()+`
			select (select mmb_reg_id from `+mmbInfo.TableName()+` where mmb_no = "?"/*초대회원번호*/) as mmb_reg_id,
					(select cart_reg_id from `+cart.TableName()+` where cart_no = "?"/*카르텔 등록번호*/) as cart_reg_id,
					`+srvrTime.String()+` as nrst_invdt`), pRequest.MmbNo, string(pRequest.CartNo)).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationRequest Exec", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlBoardListInquiry : CART-11-001 게시판 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlBoardListInquiryReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// cartel board schema
	cartBrd := dbmlmafiacart.CartBrd{}
	cartBrdList := []bmlmafiacart.CartBrdList{}

	err = db.Model(&cartBrd).
		Joins(fmt.Sprintf(`join (select * from ` + cart.TableName() + ` where cart_no = "` + string(pRequest.CartNo) + `"/*카르텔번호*/) ` + cart.TableName() + `
			on ` + cart.TableName() + `.cart_reg_id = ` + cartBrd.TableName() + `.cart_reg_id`)).
		Scan(&cartBrdList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardListInquiry cartBrdList", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	rslt = gin.H{
		bcncommon.CommonResultD: cartBrdList,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlBoardRegRequest : CART-11-002 게시판 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlBoardRegRequestReq) gin.H {
	// TODO 게시판을 등록하고 승인을 기다려야 하는지의 유무 확인 필요
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlBoardChangeRequest : CART-11-003 게시판 수정 오청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlBoardChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlBoardDeleteRequest : CART-11-004 게시판 삭제 오청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlBoardDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlBoardDeleteRequest : CART-11-004 게시판 삭제 오청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardauthoritypolicyinquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiacart.CartlBoardauthoritypolicyinquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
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
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// ApvWatgMmbListInq : 승인대기회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ApvWatgMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pApvWatgMmbListReq *bmlmafiamem.ApvWatgMmbListReq) (bool, string, string, bmlmafiamem.ApvWatgMmbListReply) {

	var apvWatgMmbListReply bmlmafiamem.ApvWatgMmbListReply
	var bsUbsCd bmlmafiamem.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pApvWatgMmbListReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스나 언더보스일 경우 승인대기목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.mmb_reg_id ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as cc1", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND cc1.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+pApvWatgMmbListReq.Srchw+"%")
		dbApvWatgMmbList = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList)
		if dbApvWatgMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", dbApvWatgMmbList.Error.Error())
			return false, "", "", bmlmafiamem.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiamem.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiamem.ApvWatgCartMmbList, 0)
		}

		apvWatgMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		apvWatgMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		apvWatgMmbListReply.PageInfo.Page = pageInfo.Page
		apvWatgMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		apvWatgMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", apvWatgMmbListReply

	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.mmb_reg_id ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as cc1", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND cc1.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+pApvWatgMmbListReq.Srchw+"%")
		dbApvWatgMmbList = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList)
		if dbApvWatgMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", dbApvWatgMmbList.Error.Error())
			return false, "", "", bmlmafiamem.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiamem.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiamem.ApvWatgCartMmbList, 0)
		}

		apvWatgMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		apvWatgMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		apvWatgMmbListReply.PageInfo.Page = pageInfo.Page
		apvWatgMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		apvWatgMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", apvWatgMmbListReply

	} else {

		return false, "", "권한이 없습니다.", apvWatgMmbListReply
	}
}

// CartMmbListInq : 카르텔회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiamem.CartMmbListReq) (bool, string, string, bmlmafiamem.CartMmbListReply) {

	var cartMmbListReply bmlmafiamem.CartMmbListReply
	var bsUbsCd bmlmafiamem.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartMmbListReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스나 언더보스일 경우 승인대기목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.mmb_reg_id ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg, mnc.cart_ntry_st_cd")
		dbCartMmbList = dbCartMmbList.Table("(?) as cc1", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartMmbListReq.CartNo, "%"+pCartMmbListReq.Srchw+"%")
		dbCartMmbList = dbCartMmbList.Scan(&cartMmbListReply.CartMmbList)
		if dbCartMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", dbCartMmbList.Error.Error())
			return false, "", "", bmlmafiamem.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiamem.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartMmbList == nil {
			cartMmbListReply.CartMmbList = make([]bmlmafiamem.CartMmblist, 0)
		}

		cartMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartMmbListReply.PageInfo.Page = pageInfo.Page
		cartMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartMmbListReply

	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.mmb_reg_id ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id, mnc.cart_ntry_st_cd").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg")
		dbCartMmbList = dbCartMmbList.Table("(?) as cc1", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartMmbListReq.CartNo)
		dbCartMmbList = dbCartMmbList.Where("LIKE '%?%'", pCartMmbListReq.Srchw)
		dbCartMmbList = dbCartMmbList.Scan(&cartMmbListReply.CartMmbList)
		if dbCartMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", dbCartMmbList.Error.Error())
			return false, "", "", bmlmafiamem.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiamem.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartMmbList == nil {
			cartMmbListReply.CartMmbList = make([]bmlmafiamem.CartMmblist, 0)
		}

		cartMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartMmbListReply.PageInfo.Page = pageInfo.Page
		cartMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartMmbListReply

	} else {
		return false, "", "권한이 없습니다", cartMmbListReply
	}

}

// MmbApv : 회원승인
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbApv(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiamem.MmbApvInfoReq) (bool, string, string) {

	dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id
		LEFT outer JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = NOW()
		WHERE mi.mmb_no = ?
		`, pCartMmbListReq.CartNo, pCartMmbListReq.ApvMmbNo)

	if dbMmbApv.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
		return false, "", ""
	}
	return true, "", ""
}

// MmbApvDel : 회원승인삭제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbApvDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiamem.MmbApvDelInfoReq) (bool, string, string) {

	//dbMmbApvDel
	return true, "", ""
}

// MmbStop : 회원정지
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbStop(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiamem.MmbStopInfoReq) (bool, string, string) {

	return true, "", ""
}

// MmbCmplsWtddt : 회원강제탈퇴
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbCmplsWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiamem.MmbCmplsWtddtInfoReq) (bool, string, string) {

	return true, "", ""
}
