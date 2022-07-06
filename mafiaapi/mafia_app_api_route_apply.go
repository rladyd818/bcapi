package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"bytes"
	"encoding/json"
	"io/ioutil"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 패키지 로드시 초기화
func init() {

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
	rgAppApiMem := r.Group("/mem").Use(Validator())
	{
		// 회원가입
		rgAppApiMem.POST("/memberstiplist", membersTipListReq)                                   // MEM-01-001 회원 약관 목록 조회
		rgAppApiMem.POST("/socialcertfc", socialCertfcReq)                                       // MEM-02-001 소셜 인증 요청
		rgAppApiMem.POST("/smsselfcertfcinfo", smsSelfCertfcInfoReq)                             // MEM-03-001 SMS 본인인증 정보 요청
		rgAppApiMem.POST("/smsselfcertfcresultconfirmation", smsSelfCertfcResultConfirmationReq) // MEM-03-003 SMS 본인인증 결과 확인 요청
		rgAppApiMem.POST("/concernspheresave", concernSphereSaveReq)                             // MEM-04-001 관심분야 저장 요청
		rgAppApiMem.POST("/nicknamesave", nicknameSaveReq)                                       // MEM-04-002 닉네임 저장 요청
		rgAppApiMem.POST("/pinnumbersave", pinNumberSaveReq)                                     // MEM-04-003 핀번호 저장 요청
		rgAppApiMem.POST("/loginsocialcertfc", loginSocialCertfcReq)                             // MEM-05-001 로그인 소셜 인증 요청
		rgAppApiMem.POST("/loginpinnumberconfirmation", loginPinNumberConfirmationReq)           // MEM-05-002 로그인 핀번호 확인 요청

		// 마이페이지
		rgAppApiMem.POST("/mypagmaininfoinquiry", MpagMainInfoInqReq) // 마이페이지메인정보조회요청

		// 프로필 변경
		rgAppApiMem.POST("/memberinfoinquiry", MmbInfoInqReq)     // 회원정보조회요청
		rgAppApiMem.POST("/nftcardlistinquiry", NftCrdListInqReq) // NFT카드목록조회요청
		rgAppApiMem.POST("/profleinfosave", ProfInfoSaveReq)      // 프로필정보저장요청

		// 친구
		rgAppApiMem.POST("/friendlistinquiry", FrndListInqReq) // 친구목록조회요청

		// 공지사항 알림
		rgAppApiMem.POST("/noticemttrsnotesettuprequest", NotiMttrNotcSettpReq) // 공지사항알림설정/해제 요청

		// 스테이킹 내역 알림
		rgAppApiMem.POST("/stakgparticularsnotesettuprequest", StkPtclNotcSettpReq) // 스테이킹내역알림설정/해제 요청

		// 공지글 알림
		rgAppApiMem.POST("/noticenotecartllistinquiry", NotiNotcCartListInqReq) // 공지글알림카르텔목록조회 요청
		rgAppApiMem.POST("/cartlnoticenotesettuprequest", NotiAtclNotcSettpReq) // 공지글알림설정/해제 요청

		// 댓글 알림
		rgAppApiMem.POST("/commentnotesettuprequest", ComentNotcSettpReq) // 댓글알림설정/해제 요청

		// 활동정보 공개
		rgAppApiMem.POST("/activityinforeleasesettuprequest", ActInfoRlseSettpReq) // 활동정보공개설정/해제 요청

		// 차단된 회원
		rgAppApiMem.POST("/blokmemberlistinquiry", BlkMmbListInqReq)        // 차단회원목록조회 요청
		rgAppApiMem.POST("/blokmemberreleasesettuprequest", BlkMmbSettpReq) // 차단회원설정/해제 요청

		// 공지 사항
		rgAppApiMem.POST("/noticemttrslistinquiry", NotiMttrListInqReq) // 공지사항목록조회 요청
		rgAppApiMem.POST("/noticemttrsinfoinquiry", NotiMttrInfoInqReq) // 공지사항정보조회 요청

		// FAQ
		rgAppApiMem.POST("/faqcatgylistinquiry", CtgrListInqReq) // 카테고리목록조회 요청
		rgAppApiMem.POST("/faqlistinquiry", FaqCtgrListInqReq)   // FAQ카테고리별FAQ목록조회 요청
		rgAppApiMem.POST("/faqinfoinquiry", FaqCtgrInfoInqReq)   // FAQ카테고리별FAQ정보조회 요청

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
		rgAppApiCart.POST("/cartlregrequest", CartRegReq) // CART-21-003 카르텔 등록 요청

		// 카르텔  메인  검색
		rgAppApiCart.POST("/cartlmainunifysearch", checkMemberJoined, cartlMainUnifySearchReq) // CART-01-001	카르텔  메인  통합  검색
		rgAppApiCart.POST("/allmemberlistsearch", checkMemberJoined, allMemberListSearchReq)   // CART-01-002	전체  회원  목록  검색
		rgAppApiCart.POST("/allcartllistinquiry", checkMemberJoined, allCartlListInquiryReq)   // CART-01-003	전체  카르텔  목록  조회
		// 카르텔  검색
		rgAppApiCart.POST("/cartlunifysearch", checkMemberJoined, cartlUnifySearchReq)   // CART-02-001	카르텔  통합  검색
		rgAppApiCart.POST("/cartlmembersearch", checkMemberJoined, cartlMemberSearchReq) // CART-02-002	카르텔  회원  검색
		rgAppApiCart.POST("/cartlpostsearch", checkMemberJoined, cartlPostSearchReq)     // CART-02-003	카르텔  게시물  검색
		// 카르텔 메인
		rgAppApiCart.POST("/cartlmaininfoinquiry", checkMemberJoined, cartlMainInfoInquiryReq)   // CART-03-001	카르텔  메인  정보  조회
		rgAppApiCart.POST("/recomcartllistinquiry", checkMemberJoined, recomCartlListInquiryReq) // CART-03-002	추천  카르텔  목록  조회
		rgAppApiCart.POST("/cartlentryrequest", checkMemberJoined, cartlEntryRequestReq)         // CART-03-003	카르텔  가입  요청
		// 카르텔 정보
		rgAppApiCart.POST("/cartlinfoinquiry", checkMemberJoined, cartlInfoInquiryReq)                       // CART-04-001	카르텔  정보  조회
		rgAppApiCart.POST("/bulletinarticleslistinquiry", checkMemberJoined, postListInquiryReq)             // CART-04-002	게시물  목록  조회
		rgAppApiCart.POST("/cartlmenuinquiry", checkMemberJoined, cartlMenuInquiryReq)                       // CART-04-003	카르텔  메뉴  조회
		rgAppApiCart.POST("/cartlmenubookmarkreg", checkMemberJoined, cartlMenuBookmarkRegReleaseRequestReq) // CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청
		// 카르텔 회원 초대
		rgAppApiCart.POST("/cartlinvitationmemberlistinquiry", checkMemberJoined, cartlInvitationMemberListInquiryReq) // CART-05-001	카르텔  초대  회원  목록  조회
		rgAppApiCart.POST("/cartlinvitationrequest", checkMemberJoined, cartlInvitationRequestReq)                     // CART-05-002	카르텔  초대  요청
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
		rgAppApiCart.POST("/boardlistinquiry", checkMemberJoined, cartlBoardListInquiryReq)                       // CART-10-001	게시판  목록  조회
		rgAppApiCart.POST("/boardreg", checkMemberJoined, cartlBoardRegRequestReq)                                // CART-10-002	게시판  등록  요청
		rgAppApiCart.POST("/boardchange", checkMemberJoined, cartlBoardChangeRequestReq)                          // CART-10-003	게시판  수정  요청
		rgAppApiCart.POST("/boarddelete", checkMemberJoined, cartlBoardDeleteRequestReq)                          // CART-10-004	게시판  삭제  요청
		rgAppApiCart.POST("/boardauthoritypolicyinquiry", checkMemberJoined, cartlBoardauthoritypolicyinquiryReq) // CART-10-005	게시판  권한  정책  조회
		// 게시판  공통
		// 댓글
		rgAppApiCart.POST("/commentlistinquiry", checkMemberJoined, commentListInquiryReq)               // CART-15-001	댓글  목록  조회
		rgAppApiCart.POST("/commentregrequest", checkMemberJoined, commentRegRequestReq)                 // CART-15-002	댓글  등록  요청
		rgAppApiCart.POST("/commentchangerequest", checkMemberJoined, commentChangeRequestReq)           // CART-15-003	댓글  수정  요청
		rgAppApiCart.POST("/commentdeleterequest", checkMemberJoined, commentDeleteRequestReq)           // CART-15-004	댓글  삭제  요청
		rgAppApiCart.POST("/commentdeclarationrequest", checkMemberJoined, commentDeclarationRequestReq) // CART-15-005	댓글  신고  요청
		// 공감
		rgAppApiCart.POST("/sympatyregchangerequest", checkMemberJoined, sympatyRegChangeRequestReq) // CART-16-001	공감  등록/수정  요청
		rgAppApiCart.POST("/sympatylistinquiry", sympatyListInquiryReq)                              // CART-16-002	공감  목록  조회
		// 게시판
		rgAppApiCart.POST("/regexclusiveuseboardlistinquiry", checkMemberJoined, regExclusiveUseBoardListInquiryReq) // CART-17-001	등록용  게시판  목록  조회
		rgAppApiCart.POST("/postinfoinquiry", checkMemberJoined, postInfoInquiryReq)                                 // CART-17-002	게시물  정보  조회
		rgAppApiCart.POST("/postregrequest", checkMemberJoined, postRegRequestReq)                                   // CART-17-003	게시물  등록  요청
		rgAppApiCart.POST("/postchangerequest", checkMemberJoined, postChangeRequestReq)                             // CART-17-004	게시물  수정  요청
		rgAppApiCart.POST("/postdeleterequest", checkMemberJoined, postDeleteRequestReq)                             // CART-17-005	게시물  삭제  요청
		rgAppApiCart.POST("/postmovingrequest", checkMemberJoined, postMovingRequestReq)                             // CART-17-006	게시물  이동  요청

		//회원관리

		// 회원 승인
		rgAppApiCart.POST("/approvalwaitingmemberinquiry", ApvWatgMmbListInqReq) // 승인 대기 회원 목록 조회 요청
		rgAppApiCart.POST("/cartlmemberlistinquiry", CartMmbListInqReq)          // 카르텔 회원 목록 조회 요청
		rgAppApiCart.POST("/cartlmemberapproval", CartMmbApvReq)                 // 카르텔 회원 승인 요청
		rgAppApiCart.POST("/cartlmemberapprovaldelete", CartMmbApvDelReq)        // 카르텔 회원 승인 삭제 요청
		//rgAppApiCart.POST("/boarddeleterequest", kkkkkk) // 회원 정지 기간 정책 조회 요청
		rgAppApiCart.POST("/cartlmemberstop", CartMmbStopReq)                    // 카르텔 회원 정지 요청
		rgAppApiCart.POST("/cartlmembercompulsorywithddt", CartMmbCmplsWtddtReq) // 카르텔회원 강제탈퇴 요청

		// 회원 정지
		//rgAppApiCart.POST("/approvalwaitingmemberinquiry", ApvWatgMmbListInqReq) // 정지 회원 목록 조회 요청
		//rgAppApiCart.POST("/cartlmemberlistinquiry", CartMmbListInqReq)          // 정지 해제 요청

		// 공지사항
		rgAppApiCart.POST("/noticemttrslistinquiry", checkMemberJoined, noticemttrsListInquiryReq)     // CART-19-001	공지사항  목록  조회
		rgAppApiCart.POST("/noticemttrsinfoinquiry", checkMemberJoined, noticemttrsInfoInquiryReq)     // CART-19-002	공지사항  정보  조회
		rgAppApiCart.POST("/noticemttrsregrequest", checkMemberJoined, noticemttrsRegRequestReq)       // CART-19-003	공지사항  등록  요청
		rgAppApiCart.POST("/noticemttrschangerequest", checkMemberJoined, noticemttrsChangeRequestReq) // CART-19-004	공지사항  수정  요청
		rgAppApiCart.POST("/noticemttrsdeleterequest", checkMemberJoined, noticemttrsDeleteRequestReq) // CART-19-005	공지사항  삭제  요청

		// 한줄응원
		rgAppApiCart.POST("/l1chrlistinquiry", checkMemberJoined, l1chrListInquiryReq)     // CART-20-001	한줄응원  목록  조회
		rgAppApiCart.POST("/l1chrinfoinquiry", checkMemberJoined, l1chrInfoInquiryReq)     // CART-20-002	한줄응원  정보  조회
		rgAppApiCart.POST("/l1chrregrequest", checkMemberJoined, l1chrRegRequestReq)       // CART-20-003	한줄응원  등록  요청
		rgAppApiCart.POST("/l1chrchangerequest", checkMemberJoined, l1chrChangeRequestReq) // CART-20-004	한줄응원  수정  요청
		rgAppApiCart.POST("/l1chrdeleterequest", checkMemberJoined, l1chrDeleteRequestReq) // CART-20-005	한줄응원  삭제  요청
	}

	// 앱 세션 토큰 발행
	rgAppApiTest := r.Group("/test")
	{
		rgAppApiTest.POST("/testappsessiontoken", TestAppSessTknCreReq) // COM-01-001 앱 세션 토큰 요청
	}
}

// GetMmbInfo : 회원 정보 조회
func GetMmbInfo(db *gorm.DB, pTokenMmbRegID string, pMmbNo string) (bool, string, string, bmlmafiamem.MmbInfo) {
	var (
		mmbInfo bmlmafiamem.MmbInfo
	)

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
		utility.PrintLog(bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcncommon.E000100001, bcncommon.E000100001Msg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
	}

	if len(mmbInfo.MmbRegId) == 0 {
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
	}

	return true, "", "", mmbInfo
}

// Validator : 세션토큰 및 회원정보 확인하는 미들웨어
func Validator() gin.HandlerFunc {
	return func(c *gin.Context) {
		db := c.MustGet("db").(*gorm.DB)

		utility.PrintLog(bcncommon.SystemLogDebug, "Validator()->c.Request.Header.Get(bcncommon.HeaderA)[:1]", c.Request.Header.Get(bcncommon.HeaderA)[:1])

		// p 토큰 : 로그인 토큰으로 토큰 복호화 가능, 회원 정보 조회
		// b 토큰 : 비로그인 토큰으로 토큰 복호화 가능, 회원정보 조회 불가
		if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], "p") == 0 {
			tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			utility.PrintLog(bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
			utility.PrintLog(bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
			utility.PrintLog(bcncommon.SystemLogDebug, "errCd", errCd)
			utility.PrintLog(bcncommon.SystemLogDebug, "errMsg", errMsg)

			if !tokenCheck {
				utility.PrintLog(bcncommon.SystemLogInfo, "Validator()-->WebAppTokenCheck", "토큰이 유효하지 않습니다.")
				c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "토큰이 유효하지 않습니다."))
				return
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
				utility.PrintLog(bcncommon.SystemLogError, "Validator()-->Unmarshal", err.Error())
				c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", err.Error()))
				return
			}

			// 회원 정보 조회
			resultFlag, errCd, errMsg, mmbInfo := GetMmbInfo(db, tokenInfo.TokenMmbRegID, wrapedD.D.MemberNumber)
			if !resultFlag {
				utility.PrintLog(bcncommon.SystemLogInfo, "Validator()-->GetMmbInfo resultFlag", resultFlag)
				utility.PrintLog(bcncommon.SystemLogInfo, "Validator()-->GetMmbInfo errCd", errCd)
				utility.PrintLog(bcncommon.SystemLogInfo, "Validator()-->GetMmbInfo errMsg", errMsg)
				utility.PrintLog(bcncommon.SystemLogInfo, "Validator()-->GetMmbInfo mmbInfo", mmbInfo)
				c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "회원 정보 조회 실패 - 토큰의 회원등록아이디"+tokenInfo.TokenMmbRegID))
				return
			}

			c.Set("tokenInfo", tokenInfo)
			c.Set("mmbInfo", mmbInfo)

		} else if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], "b") == 0 {
			tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
			utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
			utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
			utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

			if !tokenCheck {
				utility.PrintLog(bcncommon.SystemLogInfo, "Validator(middleware)-->WebAppTokenCheck", "토큰이 유효하지 않습니다.")
				c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "토큰이 유효하지 않습니다."))
				return
			}

			c.Set("tokenInfo", tokenInfo)

		} else if len(c.Request.Header.Get(bcncommon.HeaderA)) == 0 {
			utility.PrintLog(bcncommon.SystemLogInfo, "Validator(middleware)-->WebAppTokenCheck", "토큰이 유효하지 않습니다.")
			c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "토큰이 유효하지 않습니다."))
			return
		} else {
			utility.PrintLog(bcncommon.SystemLogInfo, "Validator(middleware)-->WebAppTokenCheck", "토큰이 유효하지 않습니다.")
			c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "토큰이 유효하지 않습니다."))
			return
		}

		c.Next()
	}
}
