package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"bytes"
	"encoding/json"
	"io/ioutil"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 패키지 로드시 초기화
func init() {

}

// GetMmbInfo : 회원 정보 조회
func GetMmbInfo(db *gorm.DB, pTokenMmbRegID string, pMmbNo string) (bool, string, string, bmlmafiamem.MmbInfo) {
	var (
		mmbInfo bmlmafiamem.MmbInfo
	)

	if len(pTokenMmbRegID) > 0 && len(pMmbNo) > 0 {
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
		WHERE mmb_reg_id = ?) mi`, pTokenMmbRegID)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")
		dMmbInfo = dMmbInfo.Where("mi.mmb_no = ?", pMmbNo)

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartReg-->mmbInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
		}
	} else if len(pTokenMmbRegID) > 0 && len(pMmbNo) == 0 {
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
		WHERE mmb_reg_id = ?) mi`, pTokenMmbRegID)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartReg-->mmbInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
		}
	} else if len(pTokenMmbRegID) == 0 && len(pMmbNo) > 0 {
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
		WHERE mmb_no = ?) mi`, pMmbNo)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartReg-->mmbInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
		}
	}

	return true, "", "", mmbInfo
}

// 세션토큰 및 회원정보 확인하는 미들웨어
func Validator() gin.HandlerFunc {
	return func(c *gin.Context) {
		db := c.MustGet("db").(*gorm.DB)

		// b토큰을 담아서 요청이 왔을 때는
		if c.Request.Header.Get("b") != "" {
			c.Next()
		}

		tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
		utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
		utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
		utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

		if !tokenCheck {
			utility.PrintLog(bcncommon.SystemLogInfo, "Validator(middleware)-->WebAppTokenCheck", "토큰이 유효하지 않습니다.")
			c.AbortWithStatus(400)
		}

		// c.Request.Body 복사
		ByteBody, _ := ioutil.ReadAll(c.Request.Body)
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(ByteBody))

		type D struct {
			MemberNumber string `json:"member_number"`
		}

		type WrapedD struct {
			D D
		}

		var wrapedD WrapedD
		err := json.Unmarshal(ByteBody, &wrapedD)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "Validator(middleware)-->Unmarshal", err.Error())
			c.AbortWithStatus(400)
		}

		resultFlag, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", wrapedD.D.MemberNumber)
		if !resultFlag || mmbInfo.MmbRegId == "" {
			utility.PrintLog(bcncommon.SystemLogError, "Validator(middleware)-->GetMmbInfo resultFlag", resultFlag)
			utility.PrintLog(bcncommon.SystemLogError, "Validator(middleware)-->GetMmbInfo errCd", errCd)
			utility.PrintLog(bcncommon.SystemLogError, "Validator(middleware)-->GetMmbInfo errMsg", errMsg)
			utility.PrintLog(bcncommon.SystemLogError, "Validator(middleware)-->GetMmbInfo mmbInfo", mmbInfo)
			c.AbortWithStatus(400)
		} else if mmbInfo.MmbRegId == "" {
			utility.PrintLog(bcncommon.SystemLogError, "Validator(middleware)-->GetMmbInfo", "요청에 들어온 mmb_no('"+wrapedD.D.MemberNumber+"')에 해당하는 mmb_reg_id를 찾을 수 없습니다.")
			c.AbortWithStatus(400)
		}

		c.Set("mmbInfo", mmbInfo)
		c.Next()
	}
}

// getAndCheckWebAppToken : 앱토큰을 체크하고, 그 결과를 컨텍스트에 추가
func getAndCheckWebAppToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 세션토큰 체크
		webAppTokenInfo := utility.GetAndCheckWebAppToken(c)
		if !webAppTokenInfo.TokenCheck {
			c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "웹앱토큰 체크에 실패하였습니다."))
			return
		}
		c.Set("webAppTokenInfo", webAppTokenInfo)
		c.Next()
	}
}

// MafiaAppAPIApplyRoutes : app api applies router to the gin Engine
func MafiaAppAPIApplyRoutes(r *gin.RouterGroup) {

	// 앱 세션 토큰 발행
	rgAppApib := r.Group("/b")
	{
		rgAppApib.POST("/appsessiontoken", AppSessTknCreReq) // COM-01-001 앱 세션 토큰 요청
	}

	// 공통
	rgAppApiCom := r.Group("/com")
	{
		rgAppApiCom.POST("/commoncodeinquiry", ComCdInqReq) // COM-05-001 공통코드조회 요청
	}

	// 회원
	rgAppApiMem := r.Group("/mem")
	{
		// 회원가입
		rgAppApiMem.POST("/memberstiplist", membersTipListReq).Use(getAndCheckWebAppToken())                                   // MEM-01-001 회원 약관 목록 조회
		rgAppApiMem.POST("/socialcertfc", socialCertfcReq).Use(getAndCheckWebAppToken())                                       // MEM-02-001 소셜 인증 요청
		rgAppApiMem.POST("/smsselfcertfcinfo", smsSelfCertfcInfoReq).Use(getAndCheckWebAppToken())                             // MEM-03-001 SMS 본인인증 정보 요청
		rgAppApiMem.POST("/smsselfcertfcresultconfirmation", smsSelfCertfcResultConfirmationReq).Use(getAndCheckWebAppToken()) // MEM-03-003 SMS 본인인증 결과 확인 요청
		rgAppApiMem.POST("/concernspheresave", concernSphereSaveReq).Use(getAndCheckWebAppToken())                             // MEM-04-001 관심분야 저장 요청
		rgAppApiMem.POST("/nicknamesave", nicknameSaveReq).Use(getAndCheckWebAppToken())                                       // MEM-04-002 닉네임 저장 요청
		rgAppApiMem.POST("/pinnumbersave", pinNumberSaveReq).Use(getAndCheckWebAppToken())                                     // MEM-04-003 핀번호 저장 요청
		rgAppApiMem.POST("/loginsocialcertfc", loginSocialCertfcReq).Use(getAndCheckWebAppToken())                             // MEM-05-001 로그인 소셜 인증 요청
		rgAppApiMem.POST("/loginpinnumberconfirmation", loginPinNumberConfirmationReq).Use(getAndCheckWebAppToken())           // MEM-05-002 로그인 핀번호 확인 요청

		// 마이페이지
		rgAppApiMem.POST("/mypagmaininfoinquiry", MpagMainInfoInqReq).Use(Validator()) // 마이페이지메인정보조회요청

		// 프로필 변경
		rgAppApiMem.POST("/memberinfoinquiry", MmbInfoInqReq).Use(Validator())     // 회원정보조회요청
		rgAppApiMem.POST("/nftcardlistinquiry", NftCrdListInqReq).Use(Validator()) // NFT카드목록조회요청
		rgAppApiMem.POST("/profleinfosave", ProfInfoSaveReq).Use(Validator())      // 프로필정보저장요청

		// 친구
		rgAppApiMem.POST("/friendlistinquiry", FrndListInqReq).Use(Validator()) // 친구목록조회요청

		// 공지사항 알림
		rgAppApiMem.POST("/noticemttrsnotesettuprequest", NotiMttrNotcSettpReq).Use(Validator()) // 공지사항알림설정/해제 요청

		// 스테이킹 내역 알림
		rgAppApiMem.POST("/stakgparticularsnotesettuprequest", StkPtclNotcSettpReq).Use(Validator()) // 스테이킹내역알림설정/해제 요청

		// 공지글 알림
		rgAppApiMem.POST("/noticenotecartllistinquiry", NotiNotcCartListInqReq).Use(Validator()) // 공지글알림카르텔목록조회 요청
		rgAppApiMem.POST("/cartlnoticenotesettuprequest", NotiAtclNotcSettpReq).Use(Validator()) // 공지글알림설정/해제 요청

		// 댓글 알림
		rgAppApiMem.POST("/commentnotesettuprequest", ComentNotcSettpReq).Use(Validator()) // 댓글알림설정/해제 요청

		// 활동정보 공개
		rgAppApiMem.POST("/activityinforeleasesettuprequest", ActInfoRlseSettpReq).Use(Validator()) // 활동정보공개설정/해제 요청

		// 차단된 회원
		rgAppApiMem.POST("/blokmemberlistinquiry", BlkMmbListInqReq).Use(Validator())        // 차단회원목록조회 요청
		rgAppApiMem.POST("/blokmemberreleasesettuprequest", BlkMmbSettpReq).Use(Validator()) // 차단회원설정/해제 요청

		// 공지 사항
		rgAppApiMem.POST("/noticemttrslistinquiry", NotiMttrListInqReq).Use(Validator()) // 공지사항목록조회 요청
		rgAppApiMem.POST("/noticemttrsinfoinquiry", NotiMttrInfoInqReq).Use(Validator()) // 공지사항정보조회 요청

		// FAQ
		rgAppApiMem.POST("/faqcatgylistinquiry", CtgrListInqReq).Use(Validator()) // 카테고리목록조회 요청
		rgAppApiMem.POST("/faqlistinquiry", FaqCtgrListInqReq).Use(Validator())   // FAQ카테고리별FAQ목록조회 요청
		rgAppApiMem.POST("/faqinfoinquiry", FaqCtgrInfoInqReq).Use(Validator())   // FAQ카테고리별FAQ정보조회 요청

		// 회원 핀 번호 변경
		//rgAppApiMem.POST("/smsselfcertfcinfo", SmsSefCertInfoReq) // SMS 본인인증 정보 요청
		//rgAppApiMem.POST("/smsselfcertfcinfo", SmsSefCertInfoReq)  // SMS 본인인증 결과 통보
		//rgAppApiMem.POST("/smsselfcertfcresultconfirmation", SmsSefCertRsltCnfmReq) // SMS 본인인증 결과 확인 요청
		//rgAppApiMem.POST("/pinnumbersave", PinNoSaveReq)                            // 핀 번호 저장
		//rgAppApiMem.POST("/smsselfcertfcinfo", SmsSefCertInfoReq)                // 회원 로그아웃
		//rgAppApiMem.POST("/smsselfcertfcinfo", SmsSefCertInfoReq)                // 회원 탈퇴
		/*회원 로그아웃/탈퇴시 트랜잭션이 유효할 때 소셜 로그아웃 기능(bizmafiaservice.SocialLogout(c))을 추가 바랍니다. 함수에 필요한 인자는 컨텍스트(gin.Context) 입니다.*/
	}

	// 지갑
	rgAppApiWlt := r.Group("/wlt").Use(Validator())
	{
		rgAppApiWlt.POST("/klaytnaddressinfoinquiry", KlytAddrInfoInqReq) // klaytn 주소 정보 조회
		rgAppApiWlt.POST("/walletcreation", KlytWltCreReq)
		rgAppApiWlt.POST("/memberwalletlistinquiry", MmbWltListInqReq)
		rgAppApiWlt.POST("/memberwalletdeptwidallistinquiry", MmbWltDptwdlListInqReq)
		rgAppApiWlt.POST("/walletwithdrawalrequest", KlytWltWdrwReq)
		// rgAppApiWlt.POST("estimategas", EstimateGas)
	}

	// NFT
	rgAppApiNft := r.Group("/nft").Use(Validator())
	{
		rgAppApiNft.POST("/klaytnmafinftdetilinfoinquiry", KlytMafNftDtlsInfoInqReq) // klaytn 마피아 NFT 상세 정보 조회
		rgAppApiNft.POST("/giftlistinquiry", GftListInqReq)
		rgAppApiNft.POST("/nfttransactionlistinquiry", NftTrscListInqReq)
		rgAppApiNft.POST("/klaytnutiltynftinfoinquiry", KlytUtltyNftDtlsInfoInqReq)
		rgAppApiNft.POST("/nftmaininfoinquiry", NftMainInfoInqReq)
		rgAppApiNft.POST("/memberutiltynftcardlistinquiry", MmbUtltyNftCrdListInqReq)
		rgAppApiNft.POST("/memberutiltynftcardreg", MmbUtltyNftCrdRegReq)
		rgAppApiNft.POST("/giftrequest", KlytGftReq)
		rgAppApiNft.POST("/nfttransactionrequest", KlytNftTrscReq)
	}

	rgAppApiDrp := r.Group("/drp").Use(Validator())
	{
		rgAppApiDrp.POST("/mafinftcardslinfoinquiry", MafNftCrdSaleInfoInqReq)
		rgAppApiDrp.POST("/mafinftcardpurchaserequest", KlytMafNftCrdPchReq)
		rgAppApiDrp.POST("/utiltynftcardslinfoinquiry", UtltyNftCrdSaleInfoInqReq)
		rgAppApiDrp.POST("/utiltynftcardpurchaserequest", KlytUtltyNftCrdPchReq)
	}

	// Staking
	rgAppApiStk := r.Group("/stk").Use(Validator())
	{
		rgAppApiStk.POST("stakgrequest", KlytStkReq)
		rgAppApiStk.POST("stakgrelease", KlytStkRlsReq)
		rgAppApiStk.POST("stakgmaininfoinquiry", StkMainInfoInqReq)
		rgAppApiStk.POST("stakgnftlistinquiry", StkNftListInqReq)
		rgAppApiStk.POST("stakghistorylistinquiry", StkHistListInqReq)
	}

	// 카르텔
	rgAppApiCart := r.Group("/cart").Use(Validator())
	{
		// 카르텔 개설
		rgAppApiCart.POST("/bosslistinquiry", bossListInquiryReq) // CART-21-001 보스 목록 조회
		rgAppApiCart.POST("/cartlregrequest", CartRegReq)         // CART-21-003 카르텔 등록 요청

		// 카르텔  메인  검색
		rgAppApiCart.POST("/cartlmainunifysearch", cartlMainUnifySearchReq) // CART-01-001	카르텔  메인  통합  검색
		rgAppApiCart.POST("/allmemberlistsearch", allMemberListSearchReq)   // CART-01-002	전체  회원  목록  검색
		rgAppApiCart.POST("/allcartllistinquiry", allCartlListInquiryReq)   // CART-01-003	전체  카르텔  목록  조회
		// 카르텔  검색
		rgAppApiCart.POST("/cartlunifysearch", cartlUnifySearchReq)   // CART-02-001	카르텔  통합  검색
		rgAppApiCart.POST("/cartlmembersearch", cartlMemberSearchReq) // CART-02-002	카르텔  회원  검색
		rgAppApiCart.POST("/cartlpostsearch", cartlPostSearchReq)     // CART-02-003	카르텔  게시물  검색
		// 카르텔 메인
		rgAppApiCart.POST("/cartlmaininfoinquiry", cartlMainInfoInquiryReq)   // CART-03-001	카르텔  메인  정보  조회
		rgAppApiCart.POST("/recomcartllistinquiry", recomCartlListInquiryReq) // CART-03-002	추천  카르텔  목록  조회
		rgAppApiCart.POST("/cartlentryrequest", cartlEntryRequestReq)         // CART-03-003	카르텔  가입  요청
		// 카르텔 정보
		rgAppApiCart.POST("/cartlinfoinquiry", cartlInfoInquiryReq)                       // CART-04-001	카르텔  정보  조회
		rgAppApiCart.POST("/bulletinarticleslistinquiry", postListInquiryReq)             // CART-04-002	게시물  목록  조회
		rgAppApiCart.POST("/cartlmenuinquiry", cartlMenuInquiryReq)                       // CART-04-003	카르텔  메뉴  조회
		rgAppApiCart.POST("/cartlmenubookmarkreg", cartlMenuBookmarkRegReleaseRequestReq) // CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청
		// 카르텔 회원 초대
		rgAppApiCart.POST("/cartlinvitationmemberlistinquiry", cartlInvitationMemberListInquiryReq) // CART-05-001	카르텔  초대  회원  목록  조회
		rgAppApiCart.POST("/cartlinvitationrequest", cartlInvitationRequestReq)                     // CART-05-002	카르텔  초대  요청
		// 카르텔 설정
		//rgAppApiCart.POST("/commentnote", commentNoteReq) // CART-06-001	댓글  알림
		//rgAppApiCart.POST("/cartlwithddtrequest", cartlWithddtRequestReq) // CART-07-001	카르텔  탈퇴  요청
		//rgAppApiCart.POST("/cartlcloserequest", cartlCloseRequestReq) // CART-08-001	카르텔  폐쇄  요청
		// 카르텔 언더보스 관리
		//rgAppApiCart.POST("/cartlundrbostargeterinquiry", cartlUndrbosTargeterInquiryReq) // CART-09-001	카르텔  언더보스  대상자  조회
		//rgAppApiCart.POST("/cartlundrbosregrequest", cartlUndrbosRegRequestReq) // CART-09-002	카르텔  언더보스  등록  요청
		//rgAppApiCart.POST("/cartlundrbosdismsalrequest", cartlUndrbosDismsalRequestReq) // CART-09-003	카르텔  언더보스  해임  요청
		//rgAppApiCart.POST("/cartlundrbosauthoritypolicyinquiry", cartlUndrbosAuthorityPolicyInquiryReq) // CART-09-004	카르텔  언더보스  권한  정책 조회
		//rgAppApiCart.POST("/cartlundrbosauthoritysave", cartlUndrbosAuthoritySaveReq) // CART-09-005	카르텔  언더보스  권한  저장
		// 게시판 관리
		rgAppApiCart.POST("/boardlistinquiry", cartlBoardListInquiryReq)                       // CART-10-001	게시판  목록  조회
		rgAppApiCart.POST("/boardreg", cartlBoardRegRequestReq)                                // CART-10-002	게시판  등록  요청
		rgAppApiCart.POST("/boardchange", cartlBoardChangeRequestReq)                          // CART-10-003	게시판  수정  요청
		rgAppApiCart.POST("/boarddelete", cartlBoardDeleteRequestReq)                          // CART-10-004	게시판  삭제  요청
		rgAppApiCart.POST("/boardauthoritypolicyinquiry", cartlBoardauthoritypolicyinquiryReq) // CART-10-005	게시판  권한  정책  조회
		// 게시판  공통
		// 댓글
		rgAppApiCart.POST("/commentlistinquiry", commentListInquiryReq)               // CART-15-001	댓글  목록  조회
		rgAppApiCart.POST("/commentregrequest", commentRegRequestReq)                 // CART-15-002	댓글  등록  요청
		rgAppApiCart.POST("/commentchangerequest", commentChangeRequestReq)           // CART-15-003	댓글  수정  요청
		rgAppApiCart.POST("/commentdeleterequest", commentDeleteRequestReq)           // CART-15-004	댓글  삭제  요청
		rgAppApiCart.POST("/commentdeclarationrequest", commentDeclarationRequestReq) // CART-15-005	댓글  신고  요청
		// 공감
		rgAppApiCart.POST("/sympatyregchangerequest", sympatyRegChangeRequestReq) // CART-16-001	공감  등록/수정  요청
		rgAppApiCart.POST("/sympatylistinquiry", sympatyListInquiryReq)           // CART-16-002	공감  목록  조회
		// 게시판
		rgAppApiCart.POST("/regexclusiveuseboardlistinquiry", regExclusiveUseBoardListInquiryReq) // CART-17-001	등록용  게시판  목록  조회
		rgAppApiCart.POST("/postinfoinquiry", postInfoInquiryReq)                                 // CART-17-002	게시물  정보  조회
		rgAppApiCart.POST("/postregrequest", postRegRequestReq)                                   // CART-17-003	게시물  등록  요청
		rgAppApiCart.POST("/postchangerequest", postChangeRequestReq)                             // CART-17-004	게시물  수정  요청
		rgAppApiCart.POST("/postdeleterequest", postDeleteRequestReq)                             // CART-17-005	게시물  삭제  요청
		rgAppApiCart.POST("/postmovingrequest", postMovingRequestReq)                             // CART-17-006	게시물  이동  요청

		//회원관리

		// 회원 승인
		rgAppApiCart.POST("/approvalwaitingmemberinquiry", ApvWatgMmbListInqReq) // 승인 대기 회원 목록 조회 요청
		rgAppApiCart.POST("/cartlmemberlistinquiry", CartMmbListInqReq)          // 카르텔 회원 목록 조회 요청
		rgAppApiCart.POST("/cartlmemberapproval", MmbApvReq)                     // 회원 승인 요청
		rgAppApiCart.POST("/cartlmemberapprovaldelete", MmbApvDelReq)            // 회원 승인 삭제 요청
		//rgAppApiCart.POST("/boarddeleterequest", kkkkkk) // 회원 정지 기간 정책 조회 요청
		rgAppApiCart.POST("/cartlmemberstop", MmbStopReq)                    // 회원 정지 요청
		rgAppApiCart.POST("/cartlmembercompulsorywithddt", MmbCmplsWtddtReq) // 회원 강제탈퇴 요청

		// 회원 정지
		//rgAppApiCart.POST("/approvalwaitingmemberinquiry", ApvWatgMmbListInqReq) // 정지 회원 목록 조회 요청
		//rgAppApiCart.POST("/cartlmemberlistinquiry", CartMmbListInqReq)          // 정지 해제 요청

		// 공지사항
		rgAppApiCart.POST("/noticemttrslistinquiry", noticemttrsListInquiryReq)     // CART-19-001	공지사항  목록  조회
		rgAppApiCart.POST("/noticemttrsinfoinquiry", noticemttrsInfoInquiryReq)     // CART-19-002	공지사항  정보  조회
		rgAppApiCart.POST("/noticemttrsregrequest", noticemttrsRegRequestReq)       // CART-19-003	공지사항  등록  요청
		rgAppApiCart.POST("/noticemttrschangerequest", noticemttrsChangeRequestReq) // CART-19-004	공지사항  수정  요청
		rgAppApiCart.POST("/noticemttrsdeleterequest", noticemttrsDeleteRequestReq) // CART-19-005	공지사항  삭제  요청

		// 한줄응원
		rgAppApiCart.POST("/l1chrlistinquiry", l1chrListInquiryReq)     // CART-20-001	한줄응원  목록  조회
		rgAppApiCart.POST("/l1chrinfoinquiry", l1chrInfoInquiryReq)     // CART-20-002	한줄응원  정보  조회
		rgAppApiCart.POST("/l1chrregrequest", l1chrRegRequestReq)       // CART-20-003	한줄응원  등록  요청
		rgAppApiCart.POST("/l1chrchangerequest", l1chrChangeRequestReq) // CART-20-004	한줄응원  수정  요청
		rgAppApiCart.POST("/l1chrdeleterequest", l1chrDeleteRequestReq) // CART-20-005	한줄응원  삭제  요청
	}

	// 앱 세션 토큰 발행
	rgAppApiTest := r.Group("/test")
	{
		rgAppApiTest.POST("/testappsessiontoken", TestAppSessTknCreReq) // COM-01-001 앱 세션 토큰 요청
	}
}
