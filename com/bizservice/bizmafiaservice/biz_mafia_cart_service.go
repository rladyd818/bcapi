package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	"bcapi/lib/utility"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"time"
)

func init() {
}

// CartlMainUnifySearch : CART-01-001	카르텔  메인  통합  검색
// @Summary :
// @Description :
// @Param
// @Return
func CartlMainUnifySearch(db *gorm.DB, pRequest *bmlmafiacart.CartlMainUnifySearchReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// AllMemberListSearch : CART-01-002	전체  회원  목록  검색
// @Summary :
// @Description :
// @Param
// @Return
func AllMemberListSearch(db *gorm.DB, pRequest *bmlmafiacart.AllMemberListSearchReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// AllCartlListInquiry : CART-01-003	전체  카르텔  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func AllCartlListInquiry(db *gorm.DB, pRequest *bmlmafiacart.AllCartlListInquiryReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlUnifySearch : CART-02-001	카르텔  통합  검색
// @Summary :
// @Description :
// @Param
// @Return
func CartlUnifySearch(db *gorm.DB, pRequest *bmlmafiacart.CartlUnifySearchReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlMemberSearch : CART-02-002	카르텔  회원  검색
// @Summary :
// @Description :
// @Param
// @Return
func CartlMemberSearch(db *gorm.DB, pRequest *bmlmafiacart.CartlMemberSearchReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlPostSearch : CART-02-003	카르텔  게시물  검색
// @Summary :
// @Description :
// @Param
// @Return
func CartlPostSearch(db *gorm.DB, pRequest *bmlmafiacart.CartlPostSearchReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlMainInfoInquiry : CART-03-001	카르텔  메인  정보  조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlMainInfoInquiry(db *gorm.DB, pRequest *bmlmafiacart.CartlMainInfoInquiryReq) gin.H {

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
		RcmdCartSummaryList: []bmlmafiacart.RcmdCartSummary{},
		MmbCartList:         []bmlmafiacart.MmbCart{},
	}
	mmbCartLists := []bmlmafiacart.MmbCart{}
	//mmbCartList := bmlmafiacart.MmbCart{}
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

// RecomCartlListInquiry : CART-03-002	추천  카르텔  목록  조회
// @Summary :
// @Description : @휴버트(관리자에서 지정하거나 회원수 많은 카르텔 조건입니다. 지금은 회원수 많은 카르텔로 10개 조회해주세요
// @Param
// @Return
func RecomCartlListInquiry(db *gorm.DB, pRequest *bmlmafiacart.RecomCartlListInquiryReq) gin.H {
	// TODO 회원수 많은 카르텔로 10개 조회
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlEntryRequest : CART-03-003	카르텔  가입  요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlEntryRequest(db *gorm.DB, bmlmmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlEntryRequestReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	mmbNtryCart := dbmlmafiacart.MmbNtryCart{}
	cart := dbmlmafiacart.Cart{}
	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 카르텔 번호로 카르텔 조회
	cart.CartNo = pRequest.CartNo
	err = db.Model(&cart).Find(&cart).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest cart select", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}
	if cart.CartRegId != "" {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest cart select", "이미 가입된 회원. 카르텔명 : "+cart.CartNm)
		//return utility.MakeHResultInfo("", "이미 가입된 회원입니다.")
	} else {
		// 카르텔에 가입되어 있지 않을 때
		mmbNtryCart.MmbRegId = bmlmmbInfo.MmbRegId                // 회원 등록 ID
		mmbNtryCart.CartRegId = cart.CartRegId                    // 카르텔 등록 ID
		mmbNtryCart.CartNtryStCd = bcnmafiacart.CartNtryStJoinReq // 카르텔 가입 상태 코드
		mmbNtryCart.NtryReqdt = srvrTime                          // 가입 요청일
		mmbNtryCart.CartAcqsScor = string(0)                      // 카르텔 취득점수 TODO 값의 기준은?
		mmbNtryCart.ActInfoRlseYn = bcnmafiacart.FlagY            // 활동 정보 공개 여부 TODO 값의 기준은?
		mmbNtryCart.NotiNotcYn = bcnmafiacart.FlagY               // 공지글 알림 여부 TODO 값의 기준은?
		mmbNtryCart.ComentNotcYn = bcnmafiacart.FlagY             // 댓글 알림 여부 TODO 값의 기준은?
		mmbNtryCart.CartMmbGrdCd = bcnmafiacart.CartMmbLvCommon   // 카르텔 회원 등급 코드 TODO 판단 기준 로직 필요

		err = db.Model(&mmbNtryCart).Create(&mmbNtryCart).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest mmbNtryCart Create", err.Error())
			return utility.MakeHResultInfo("", err.Error())
		}
	}
	// 가입승인여부 반환
	// TODO 가입 요청하자마자 가입승인여부를 반환하는 이유는? 어떤 기준으로 여부를 판단하는가?
	cartlEntryRequestReply := bmlmafiacart.CartlEntryRequestReply{}
	err = db.Model(&mmbNtryCart).Find(&cartlEntryRequestReply).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest cartlEntryRequestReply Select", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	rslt = gin.H{
		bcncommon.CommonResultD: cartlEntryRequestReply,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlInfoInquiry : CART-04-001	카르텔  정보  조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlInfoInquiry(db *gorm.DB, pRequest *bmlmafiacart.CartlInfoInquiryReq) gin.H {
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

// PostListInquiry : CART-04-002	게시물  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func PostListInquiry(db *gorm.DB, pRequest *bmlmafiacart.PostListInquiryReq) gin.H {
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

// CartlMenuInquiry : CART-04-003	카르텔  메뉴  조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlMenuInquiry(db *gorm.DB, pRequest *bmlmafiacart.CartlMenuInquiryReq) gin.H {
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
	//cartlMenuInquiryReply.Brd = bmlmafiacart.Brd(cartBrd)

	rslt = gin.H{
		bcncommon.CommonResultD: cartlMenuInquiryReply,
	}
	rslt1 := gin.H{
		bcncommon.CommonResultD: cartBrd,
	}
	utility.ApndD(rslt, rslt1)
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlMenuBookmarkRegReleaseRequest : CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlMenuBookmarkRegReleaseRequest(db *gorm.DB, pRequest *bmlmafiacart.CartlMenuBookmarkRegReleaseRequestReq) gin.H {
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

// CartlInvitationMemberListInquiry : CART-05-001	카르텔  초대  회원  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlInvitationMemberListInquiry(db *gorm.DB, pRequest *bmlmafiacart.CartlInvitationMemberListInquiryReq) gin.H {
	var (
		rslt    gin.H
		err     error
		mmbList []bmlmafiacart.Mmb
	)

	// member schema
	mmbInfo := dbmlmafiamem.MmbInfo{}
	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// member entry cartel schema
	mmbNtryCart := dbmlmafiacart.MmbNtryCart{}
	// 회원 카르텔 친구 초대 스키마
	mmbCartFrndIvtn := dbmlmafiacart.MmbCartFrndIvtn{}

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

// CartlInvitationRequest : CART-05-002	카르텔  초대  요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlInvitationRequest(db *gorm.DB, pRequest *bmlmafiacart.CartlInvitationRequestReq) gin.H {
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

// CartlBoardListInquiry : CART-10-001 게시판 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardListInquiry(db *gorm.DB, pRequest *bmlmafiacart.CartlBoardListInquiryReq) gin.H {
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

// CartlBoardRegRequest : CART-10-002 게시판 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardRegRequest(db *gorm.DB, pRequest *bmlmafiacart.CartlBoardRegRequestReq) gin.H {
	// TODO 게시판을 등록하고 승인을 기다려야 하는지의 유무 확인 필요
	var (
		rslt gin.H
		err  error
	)

	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest checkUseAuthCartl", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	// 카르텔 번호로 등록아이디 찾기
	err = db.Model(&cart).Where("cart_no", pRequest.CartNo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest cart", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest cart", cart.CartNo, ", reg = ", cart.CartRegId)

	// 게시판 정보
	cartBrd := dbmlmafiacart.CartBrd{
		CartBrdRegId: utility.MakeBizID("CB", 4),     //카르텔게시판등록ID
		CartRegId:    cart.CartRegId,                 //카르텔등록ID
		BrdTypCd:     bcnmafiacart.CartBrdTypeNormal, //게시판유형코드
		BrdNm:        pRequest.BrdNm,                 //게시판명
		// TODO 번호 명명 규칙에 따른 수정 필요
		BrdNo:            utility.MakeBizID("CBN", 3), //게시판번호
		BrdStCd:          bcnmafiacart.CartBrdReg,     //게시판상태코드
		ApndImgFileCnt:   0,                           //첨부이미지파일수
		ApndVideoFileCnt: 0,                           //첨부동영상파일수
		SrtSeq:           0,                           //정렬순서
		RlseYn:           pRequest.BrdRlseYn,          //공개여부
	}

	// 게시판 및 권한 등록
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	// 카르텔 보드 생성
	err = tx.Model(&cartBrd).Create(&cartBrd).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest insert cart", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	// 회원등급별 권한 등록
	for _, reqBrdAuth := range pRequest.BrdAuth {
		// 게시판 권한
		cartBrdAuth := dbmlmafiacart.CartBrdAuth{
			CartBrdRegId: cartBrd.CartBrdRegId,    //카르텔게시판등록ID
			CartMmbGrdCd: reqBrdAuth.CartMmbGrdCd, //카르텔회원등급코드
			Reg:          reqBrdAuth.WritYn,       //등록
			Inq:          reqBrdAuth.RdYn,         //조회
			Chg:          reqBrdAuth.ChgYn,        //수정
			Del:          reqBrdAuth.DelYn,        //삭제
			Mvg:          reqBrdAuth.WritYn,       //이동
		}

		// 게시판 권한 생성
		err = tx.Model(&cartBrdAuth).Create(&cartBrdAuth).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest insert cart", err.Error())
			return utility.MakeHResultInfo("", err.Error())
		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", txErr.Error())
		tx.Rollback()
		return utility.MakeHResultInfo("", txErr.Error())
	}

	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlBoardChangeRequest : CART-10-003 게시판 수정 오청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardChangeRequest(db *gorm.DB, pRequest *bmlmafiacart.CartlBoardChangeRequestReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlBoardDeleteRequest : CART-10-004 게시판 삭제 오청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardDeleteRequest(db *gorm.DB, pRequest *bmlmafiacart.CartlBoardDeleteRequestReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CartlBoardauthoritypolicyinquiry : CART-10-005	게시판  권한  정책  조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardauthoritypolicyinquiry(db *gorm.DB, pRequest *bmlmafiacart.CartlBoardauthoritypolicyinquiryReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CommentListInquiry : CART-15-001	댓글  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func CommentListInquiry(db *gorm.DB, pRequest *bmlmafiacart.CommentListInquiryReq) gin.H {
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

// CommentRegRequest : CART-15-002	댓글  등록  요청
// @Summary :
// @Description :
// @Param
// @Return
func CommentRegRequest(db *gorm.DB, pRequest *bmlmafiacart.CommentRegRequestReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CommentChangeRequest : CART-15-003	댓글  수정  요청
// @Summary :
// @Description :
// @Param
// @Return
func CommentChangeRequest(db *gorm.DB, pRequest *bmlmafiacart.CommentChangeRequestReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CommentDeleteRequest : CART-15-004	댓글  삭제  요청
// @Summary :
// @Description :
// @Param
// @Return
func CommentDeleteRequest(db *gorm.DB, pRequest *bmlmafiacart.CommentDeleteRequestReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// CommentDeclarationRequest : CART-15-005	댓글  신고  요청
// @Summary :
// @Description :
// @Param
// @Return
func CommentDeclarationRequest(db *gorm.DB, pRequest *bmlmafiacart.CommentDeclarationRequestReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// SympatyRegChangeRequest : CART-16-001	공감  등록/수정  요청
// @Summary :
// @Description :
// @Param
// @Return
func SympatyRegChangeRequest(db *gorm.DB, pRequest *bmlmafiacart.SympatyRegChangeRequestReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// SympatyListInquiry : CART-16-002	공감  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func SympatyListInquiry(db *gorm.DB, pRequest *bmlmafiacart.SympatyListInquiryReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// RegExclusiveUseBoardListInquiry : CART-17-001	등록용  게시판  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func RegExclusiveUseBoardListInquiry(db *gorm.DB, pRequest *bmlmafiacart.RegExclusiveUseBoardListInquiryReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// PostInfoInquiry : CART-17-002	게시물  정보  조회
// @Summary :
// @Description :
// @Param
// @Return
func PostInfoInquiry(db *gorm.DB, pRequest *bmlmafiacart.PostInfoInquiryReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// PostRegRequest : CART-17-003	게시물  등록  요청
// @Summary :
// @Description :
// @Param
// @Return
func PostRegRequest(db *gorm.DB, mmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostRegRequestReq) gin.H {
	var (
		rslt gin.H
		err  error
	)

	cartNBrdNEnty := bmlmafiacart.CartNBrdNEnty{}

	// 1. 회원의 카르텔 맴버 확인 및 게시글 권한 확인
	cartNBrdNEnty, err = checkUseAuthCartlAndPostAuth(db, mmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo)
	if err != nil {
		return utility.MakeHResultInfo("", err.Error())
	}

	// 카르텔 맴버 확인
	if cartNBrdNEnty.CartRegId == "" {
		// 값이 없으면 맴버가 아님
		utility.PrintLog(bcncommon.SystemLogDebug, "회원이 카르텔 맴버가 아님")
		return utility.MakeHResultInfo("", "카르텔 맴버가 아닙니다. 먼저 카르텔에 가입 후 게시판 작성이 가능합니다.")
	}

	// 카르텔 가입 상태가 참여중인지 여부 확인
	msg := getMsgNoServiceOfCartNtrySt(cartNBrdNEnty.CartNtryStCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "checkMsgNtry", msg)
	if msg != "ok" {
		// 참여중이지 않음
		utility.PrintLog(bcncommon.SystemLogDebug, msg+" "+cartNBrdNEnty.CartNtryStCd)
		return utility.MakeHResultInfo("", msg)
	}

	// 해당 게시판의 권한 확인
	cartBrdAuth := dbmlmafiacart.CartBrdAuth{
		CartBrdRegId: cartNBrdNEnty.CartBrdRegId,
		CartMmbGrdCd: cartNBrdNEnty.CartMmbGrdCd,
	}
	err = db.Model(&cartBrdAuth).Find(&cartBrdAuth).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest cartBrdAuth", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	if cartBrdAuth.Reg == "N" {
		utility.PrintLog(bcncommon.SystemLogDebug, "cartBrdAuth.Reg", "게시판 등록 권한이 없음")
		return utility.MakeHResultInfo("", "게시판에 게시물을 등록할 수 있는 권한이 없습니다.")
	}

	// 2. 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 3. 게시물 등록
	cartPost := dbmlmafiacart.CartPost{
		CartPostRegId:     utility.MakeBizID("CC", 4),
		CartBrdRegId:      cartNBrdNEnty.CartBrdRegId,
		PrtsCartPostRegId: "",
		PostLvl:           0,
		MmbRegId:          mmbInfo.MmbRegId,
		BltnNo:            0,
		Title:             "",
		Ctt:               pRequest.PostCtt,
		PostStCd:          "",
		FileApndYn:        pRequest.FileApndYn,
		VotYn:             pRequest.VotYn,
		FileTotCnt:        int64(len(pRequest.PostFileList)),
		ComentTotCnt:      0,
		Regdt:             srvrTime,
		Regr:              mmbInfo.MmbRegId,
		//ComentWrtgYn:      pRequest., // TODO 요청에 댓글 작성 여부가 누락된듯
	}
	err = tx.Model(&cartPost).Create(&cartPost).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest cartPost create", "게시물 생성 실패")
		return utility.MakeHResultInfo("", err.Error())
	}

	// 4. 첨부파일 여부에 따른 첨부파일 등록
	if pRequest.FileApndYn == bcnmafiacart.FlagY {
		var regSeq int64
		for _, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile := dbmlmafiacart.PostFile{
				CartPostRegId: cartPost.CartPostRegId,
				RegSeq:        0,
				ApndFileDvCd:  v.ApndFileDvCd,
				FilePhycPath:  "",
				FileLogicPath: v.FileUrl,
				FileNm:        "",
				FileSz:        "",
				Regdt:         srvrTime,
				Regr:          mmbInfo.MmbRegId,
			}
			// 게시물 번호 가장 큰 수 조회
			row := tx.Model(&postFile).Select("max(req_seq)").Row()
			err = row.Scan(&regSeq)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postFile req_seq", "파일리스트 등록 실패 v.FileUrl : ", v.FileUrl)
				return utility.MakeHResultInfo("", err.Error())
			}
			// 게시물 첨부파일 순번 설정
			postFile.RegSeq = regSeq + 1
			// 게시물 첨부파일 등록
			err = tx.Model(&postFile).Create(&postFile).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postFile create", "파일리스트 등록 실패 v.FileUrl : ", v.FileUrl)
				return utility.MakeHResultInfo("", err.Error())
			}
		}
	}

	// 5. 투표여부에 따른 투표정보 등록
	if pRequest.VotYn == bcnmafiacart.FlagY {
		var startDt, endDt time.Time
		// 투표시작시간
		startDt, err = time.Parse(time.RFC3339, pRequest.VotInfo.VotStrdt)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest vot startDt", "투표시작시간 오류 : ", startDt)
			return utility.MakeHResultInfo("", err.Error())
		}
		// 투표종료시간
		endDt, err = time.Parse(time.RFC3339, pRequest.VotInfo.VotStrdt)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest vot endDt", "투표종료시간 오류 : ", endDt)
			return utility.MakeHResultInfo("", err.Error())
		}
		// 투표정보
		postVot := dbmlmafiacart.PostVot{
			PostVotRegId:  utility.MakeBizID("V", 5),
			CartPostRegId: cartPost.CartPostRegId,
			VotTitle:      pRequest.VotInfo.VotTitle,
			VotStrdt:      startDt,
			VotEnddt:      endDt,
			VotTypCd:      pRequest.VotInfo.VotTypCd,
			Regdt:         srvrTime,
			Regr:          mmbInfo.MmbRegId,
		}
		// 투표정보 등록
		err = tx.Model(&postVot).Create(&postVot).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVot create", err.Error())
			return utility.MakeHResultInfo("", err.Error())
		}
		// 투표항목
		var regSeq int64
		for i, v := range pRequest.VotList {
			postVotItem := dbmlmafiacart.PostVotItem{
				VotItemRegId: utility.MakeBizID("VC", 4),
				PostVotRegId: postVot.PostVotRegId,
				ItemNm:       v.VotItemNm,
				SrtSeq:       int64(i),
				Regdt:        srvrTime,
				VotItemNo:    string(i),
			}
			// 투표항목 등록
			err = tx.Model(&postVotItem).Create(&postVotItem).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVotItem create", err.Error())
				return utility.MakeHResultInfo("", err.Error())
			}
			// 투표항목의 첨부파일
			postVotItemFile := dbmlmafiacart.PostVotItemFile{
				VotItemRegId: postVotItem.VotItemRegId,
				Regdt:        srvrTime,
				Regr:         mmbInfo.MmbRegId,
			}
			// 투표항목의 첨부파일 순번 최대값 조회
			row := tx.Model(&postVotItemFile).Select("max(req_seq)").Row()
			err = row.Scan(&regSeq)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVotItemFile req_seq", "투표항목의 첨부파일 등록 실패 v.FileUrl : ", postVotItemFile.VotItemRegId)
				return utility.MakeHResultInfo("", err.Error())
			}
			// 투표항목의 첨부파일 등록
			err = tx.Model(&postVotItemFile).Create(&postVotItemFile).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVotItemFile create", err.Error())
				return utility.MakeHResultInfo("", err.Error())
			}
		}
	}
	// 6. 트랜잭션 종료
	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", txErr.Error())
		tx.Rollback()
		return utility.MakeHResultInfo("", txErr.Error())
	}

	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// 회원의 카르텔 맴버 확인 및 게시판 조회
func checkUseAuthCartlAndPostAuth(db *gorm.DB, pMmbRegId string, pMmbNo string, pCartNo string, pCartBrdNo string) (bmlmafiacart.CartNBrdNEnty, error) {
	var err error

	// cartel schema
	cart := dbmlmafiacart.Cart{}
	// cartel board schema
	cartBrd := dbmlmafiacart.CartBrd{}
	// 회원가입 카르텔 schema
	mmbNtryCart := dbmlmafiacart.MmbNtryCart{}
	// 카르텔, 보드, 회원가입 카르텔 조회결과
	cartNBrdNEnty := bmlmafiacart.CartNBrdNEnty{}

	// 회원등록아이디 또는 회원번호로 카르텔가입 확인하기
	db = db.Model(&mmbNtryCart)
	if pMmbRegId != "" && pMmbNo == "" {
		db = db.Where("mmb_reg_id", pMmbRegId)
	} else if pMmbRegId == "" && pMmbNo != "" {
		db = db.Where("mmb_no", pMmbNo)
	} else if pMmbRegId != "" && pMmbNo != "" {
		db = db.Where("mmb_no", pMmbNo).Where("mmb_reg_id", pMmbRegId)
	} else {
		utility.PrintLog(bcncommon.SystemLogDebug, "checkUseAuthCartlAndPostAuth pMmbRegId, pMmbNo", "회원등록아이디와 회원번호가 없습니다.")
		return cartNBrdNEnty, errors.New("회원등록아이디와 회원번호가 없습니다")
	}
	if err = db.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "checkUseAuthCartlAndPostAuth mmbNtryCart", err.Error())
		return cartNBrdNEnty, err
	}

	// 카르텔과 카르텔게시판 조회하기
	err = db.Joins(fmt.Sprintf(`join (select * from ` + cart.TableName() + ` where cart_no = "` + pCartNo + `"/*카르텔번호*/) ` + cart.TableName() + `
    		on ` + cart.TableName() + `.cart_reg_id = ` + mmbNtryCart.TableName() + `.cart_reg_id`)).
		Joins(fmt.Sprintf(`join (select * from ` + cartBrd.TableName() + ` where brd_no = "` + pCartBrdNo + `"/*카르텔게시판번호*/) ` + cartBrd.TableName() + `
    		on ` + cartBrd.TableName() + `.cart_reg_id = ` + mmbNtryCart.TableName() + `.cart_reg_id`)).
		Find(&cartNBrdNEnty).Error
	if err = db.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "checkUseAuthCartlAndPostAuth cartNBrdNEnty", err.Error())
		return cartNBrdNEnty, err
	}

	return cartNBrdNEnty, err
}

// PostChangeRequest : CART-17-004	게시물  수정  요청
// @Summary :
// @Description :
// @Param
// @Return
func PostChangeRequest(db *gorm.DB, pRequest *bmlmafiacart.PostChangeRequestReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// PostDeleteRequest : CART-17-005	게시물  삭제  요청
// @Summary :
// @Description :
// @Param
// @Return
func PostDeleteRequest(db *gorm.DB, pRequest *bmlmafiacart.PostDeleteRequestReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// PostMovingRequest : CART-17-006	게시물  이동  요청
// @Summary :
// @Description :
// @Param
// @Return
func PostMovingRequest(db *gorm.DB, pRequest *bmlmafiacart.PostMovingRequestReq) gin.H {
	var (
		rslt gin.H
	)
	rslt = gin.H{
		bcncommon.CommonResultD: nil,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsListInquiry : CART-19-001	공지사항  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsListInquiry(db *gorm.DB, pSocCertInfo *bmlmafiacart.NoticemttrsListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsInfoInquiry : CART-19-002	공지사항  정보  조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsInfoInquiry(db *gorm.DB, pSocCertInfo *bmlmafiacart.NoticemttrsInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsRegRequest : CART-19-003	공지사항  등록  요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsRegRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.NoticemttrsRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsChangeRequest : CART-19-004	공지사항  수정  요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsChangeRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.NoticemttrsChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsDeleteRequest : CART-19-005	공지사항  삭제  요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsDeleteRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.NoticemttrsDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// L1chrListInquiry : CART-20-001	한줄응원  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func L1chrListInquiry(db *gorm.DB, pSocCertInfo *bmlmafiacart.L1chrListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// L1chrInfoInquiry : CART-20-002	한줄응원  정보  조회
// @Summary :
// @Description :
// @Param
// @Return
func L1chrInfoInquiry(db *gorm.DB, pSocCertInfo *bmlmafiacart.L1chrInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// L1chrRegRequest : CART-20-003	한줄응원  등록  요청
// @Summary :
// @Description :
// @Param
// @Return
func L1chrRegRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.L1chrRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// L1chrChangeRequest : CART-20-004	한줄응원  수정  요청
// @Summary :
// @Description :
// @Param
// @Return
func L1chrChangeRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.L1chrChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// L1chrDeleteRequest : CART-20-005	한줄응원  삭제  요청
// @Summary :
// @Description :
// @Param
// @Return
func L1chrDeleteRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.L1chrDeleteRequestReq) gin.H {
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
func simplepagination_sample(db *gorm.DB, pBossListInquiryReq *bmlmafiacart.NoticemttrsListInquiryReq) gin.H {

	// 보스 목록 조회 DTO
	bossListInquiryReply := bmlmafiacart.NoticemttrsListInquiryReq{}

	var (
		err error
	)

	pagination := utility.InitSimplePagination(bmlcommon.PageInfoReq{
		PageNo:     pBossListInquiryReq.PageNo,
		Pagerecnum: pBossListInquiryReq.Pagerecnum,
	}, "mmb_info.korn_nm asc")

	var mmbInfos []dbmlmafiamem.MmbInfo
	err = db.Scopes(utility.SimplePaginate(&mmbInfos, &pagination, db)).Model(&mmbInfos).Scan(&mmbInfos).Error
	//pi := utility.SetPageInfo(pagination)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select member info", err.Error())
	}

	//bossListInquiryReply.BosList = []bmlmafiacart.Boss{}
	//for _, v := range mmbInfos {
	//	bossListInquiryReply.BosList = append(bossListInquiryReply.BosList, bmlmafiacart.Boss{
	//		MmbNo: v.MmbNo,
	//		MmbNm: v.KornNm,
	//	})
	//}
	//bossListInquiryReply.PageInfo = pi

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
func ApvWatgMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pApvWatgMmbListReq *bmlmafiacart.ApvWatgMmbListReq) (bool, string, string, bmlmafiacart.ApvWatgMmbListReply) {

	var apvWatgMmbListReply bmlmafiacart.ApvWatgMmbListReply
	var bsUbsCd bmlmafiacart.BsUnBs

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
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiacart.ApvWatgCartMmbList, 0)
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
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiacart.ApvWatgCartMmbList, 0)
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
func CartMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiacart.CartMmbListReq) (bool, string, string, bmlmafiacart.CartMmbListReply) {

	var cartMmbListReply bmlmafiacart.CartMmbListReply
	var bsUbsCd bmlmafiacart.BsUnBs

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
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartMmbList == nil {
			cartMmbListReply.CartMmbList = make([]bmlmafiacart.CartMmblist, 0)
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
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartMmbList == nil {
			cartMmbListReply.CartMmbList = make([]bmlmafiacart.CartMmblist, 0)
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

// CartMmbApv : 카르텔회원승인
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbApv(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvInfoReq *bmlmafiacart.MmbApvInfoReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs
	now := time.Now()

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbApvInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스나 언더보스일 경우 승인대기목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ?
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = ?
		`, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo, now)

		if dbMmbApv.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_c	art mnc
		INNER mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ?
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = ?
		`, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo, now)

		if dbMmbApv.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", ""
	}
}

// CartMmbApvDel : 카르텔회원승인삭제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbApvDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvDelInfoReq *bmlmafiacart.MmbApvDelInfoReq) (bool, string, string) {

	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 승인대기회원 삭제
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		subQuery1 := db.Select("mi.mmb_reg_id").Table("mmb_info mi").Where("mmb_no = ?", pMmbApvDelInfoReq.ApvMmbNo)
		subQuery2 := db.Select("c.cart_reg_id").Table("cart c").Where("c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
		dbMmbApvDel := db.Where("mmb_reg_id = (?) AND cart_reg_id = (?) AND cart_ntry_st_cd = 'CA00300001'", subQuery1, subQuery2).Delete(dbmlmafiacart.MmbNtryCart{})

		//에러
		if dbMmbApvDel.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApvDel-->Delete", dbMmbApvDel.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		//	언더보스일 경우 승인대기회원 삭제
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		subQuery1 := db.Select("mi.mmb_reg_id").Table("mmb_info mi").Where("mmb_no = ?", pMmbApvDelInfoReq.ApvMmbNo)
		subQuery2 := db.Select("c.cart_reg_id").Table("cart c").Where("c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
		dbMmbApvDel := db.Where("mmb_reg_id = (?) AND cart_reg_id = (?) AND cart_ntry_st_cd = 'CA00300001'", subQuery1, subQuery2).Delete(dbmlmafiacart.MmbNtryCart{})

		//에러
		if dbMmbApvDel.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApvDel-->Delete", dbMmbApvDel.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}

// CartMmbStop : 카르텔회원정지
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbStop(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbStopInfoReq *bmlmafiacart.MmbStopInfoReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs
	now := time.Now()
	var endDt time.Time

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbStopInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 해당 회원정지
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		switch pMmbStopInfoReq.CartStopTrmCd {
		case "CA01600001":
			endDt = now.AddDate(0, 0, 7)
		case "CA01600002":
			endDt = now.AddDate(0, 0, 15)
		case "CA01600003":
			endDt = now.AddDate(0, 0, 30)
		}

		dbMmbStop := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ? AND mnc.cart_ntry_st_cd = 'CA00300004'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300005',
		mnc.stop_strdt = ?,
		mnc.stp_enddt = ?
		`, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo, now, endDt)

		if dbMmbStop.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbStop-->Exec", dbMmbStop.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 해당회원 정지
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		switch pMmbStopInfoReq.CartStopTrmCd {
		case "CA01600001":
			endDt = now.AddDate(0, 0, 7)
		case "CA01600002":
			endDt = now.AddDate(0, 0, 15)
		case "CA01600003":
			endDt = now.AddDate(0, 0, 30)
		}
		dbMmbStop := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ? AND mnc.cart_ntry_st_cd = 'CA00300004'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300005',
		mnc.stop_strdt = ?,
		mnc.stop_enddt = ?

		`, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo, now, endDt)

		if dbMmbStop.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbStop-->Exec", dbMmbStop.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권합이 없습니다"
	}
}

// CartMmbCmplsWtddt : 카르텔회원강제탈퇴
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbCmplsWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbCmplsWtddtInfoReq *bmlmafiacart.MmbCmplsWtddtInfoReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbCmplsWtddtInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 해당 회원강제탈퇴
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ?
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300007',
		`, pMmbCmplsWtddtInfoReq.CartNo, pMmbCmplsWtddtInfoReq.WtddtMmbNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbCmplsWtddt-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 해당 회원강제탈퇴
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ?
		LEFT outer JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300007',
		`, pMmbCmplsWtddtInfoReq.CartNo, pMmbCmplsWtddtInfoReq.WtddtMmbNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbCmplsWtddt-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}
