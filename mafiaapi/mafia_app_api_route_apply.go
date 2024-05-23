package mafiaapi

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/database"
	"bcapi/lib/utility"
	"bcapi/pubmafiaapi"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-contrib/requestid"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 패키지 로드시 초기화
func init() {

}

// MafiaAppPublicAPIApplyRoutes : app public api applies router to the gin Engin정
func MafiaAppPublicAPIApplyRoutes(r *gin.RouterGroup) {

	// 공통
	rgAppApiCom := r.Group("/com")
	{
		rgAppApiCom.POST("/commoncodeinquiry", pubmafiaapi.ComCdInqReq)                   // COM-05-001 공통코드조회 요청
		rgAppApiCom.POST("/appversioninfoinquiry", pubmafiaapi.AppVerInfoInqReq)          // COM-05-006 앱버전 정보조회 요청
		rgAppApiCom.POST("/eventinfoinquiry", pubmafiaapi.EvntInfoInqReq)                 // COM-05-007 이벤트 정보 조회
		rgAppApiCom.POST("/loginmainpopupinfoinquiry", pubmafiaapi.LgnMainPoupInfoInqReq) // COM-05-009 로그인 메인 팝업 정보 조회
		rgAppApiCom.POST("/externaleventinfoinquiry", pubmafiaapi.ExtnEvntInfoInqReq)     // COM-05-010 외부 이벤트 정보 조회 onus용
		rgAppApiCom.POST("/systemimglistinquiry", pubmafiaapi.SysImgListInq)              // COM-05-012 시스템 이미지 목록 조회
	}

	// 오픈 카르텔
	rgAppApiCart := r.Group("/cart")
	{
		// 카르텔  메인  검색
		rgAppApiCart.POST("/allcartpostlistinq", pubmafiaapi.AllCartPostListInq) // CART-01-004 전체 카르텔 게시물 목록 조회
		rgAppApiCart.POST("/allcartllistinquiry", pubmafiaapi.AllCartListInqReq) // CART-01-003 전체 카르텔 목록 조회

		// 카르텔 메인
		rgAppApiCart.POST("/recomcartllistinquiry", pubmafiaapi.RcmdCartListInqReq)               // CART-03-002 추천 카르텔 목록 조회
		rgAppApiCart.POST("/shrtplebulletinarticleslistinquiry", pubmafiaapi.ShtplPostListInqReq) // CART-03-004 숏플 게시물 목록 조회
		rgAppApiCart.POST("/mainvideosersinfolistinq", pubmafiaapi.MainVideoSersInfoListInq)      // CART-03-005 메인 동영상 시리즈 정보 목록 조회
		rgAppApiCart.POST("/mainvideoshrtepsodlistinq", pubmafiaapi.MainVideoShrtEpsodListInq)    // CART-03-006 메인 동영상 단편 에피소드 목록 조회
		rgAppApiCart.POST("/mainvideoepsodshrtlistinq", pubmafiaapi.MainVideoEpsodShrtListInq)    // CART-03-007 메인 동영상 에피소드 단편 목록 조회

		// 카르텔 정보
		rgAppApiCart.POST("/cartlinfoinquiry", pubmafiaapi.CartInfoInqReq)                            // CART-04-001 카르텔 정보 조회
		rgAppApiCart.POST("/bulletinarticleslistinquiry", pubmafiaapi.BltnAtclListInqReq)             // CART-04-002	게시물  목록  조회
		rgAppApiCart.POST("/cartlmenuinquiry", pubmafiaapi.CartMenuInqReq)                            // CART-04-003	카르텔  메뉴  조회
		rgAppApiCart.POST("/boardtypeclassfied bycartlmenuinquiry", pubmafiaapi.BrdTypCbyCartMenuInq) // CART-04-005 게시판 유형별 카르텔 메뉴 조회

		// 카르텔 회원 등급 관리
		rgAppApiCart.POST("/cartlmembergradelistinquiry", pubmafiaapi.CartMmbGrdListInqReq) // CART-09-006	카르텔 회원 등급 목록 조회 요청

		// 게시판 관리
		rgAppApiCart.POST("/boardauthoritypolicyinquiry", pubmafiaapi.BrdAuthPlcyInqReq) // CART-10-005	게시판  권한  정책  조회

		// 게시판
		rgAppApiCart.POST("/postinfoinquiry", pubmafiaapi.PostInfoInqReq)         // CART-17-002	게시물  정보  조회
		rgAppApiCart.POST("/boardinfoinquiry", pubmafiaapi.BrdInfoInqReq)         // CART-17-007 게시판 정보 조회
		rgAppApiCart.POST("/boardpostlistinquiry", pubmafiaapi.BrdPostListInqReq) // CART-17-008 게시판 게시물 목록 조회

		// 공지사항
		rgAppApiCart.POST("/noticemttrslistinquiry", pubmafiaapi.CartNotiMttrListInqReq) // CART-19-001	공지사항  목록  조회

		// 한줄응원
		rgAppApiCart.POST("/onelincheerlistinquiry", pubmafiaapi.OnlneCherListInqReq) // CART-20-001	한줄응원  목록  조회
	}

	// 구독
	rgAppApiSsc := r.Group("/ssc") //.Use(mafiaMiddleware.GinGetRequestLogMiddleware()).Use(GetValidator())
	{
		// 오픈 구독
		rgAppApiSsc.POST("/cartsscrpposbplanlistinq", pubmafiaapi.CartSscrpPosbPlanListInqReq) // SSC-06-003 카르텔 구독 가능 플랜 목록 조회
	}

	// 마피아TV
	rgAppApiMafiaTV := r.Group("/mtv")
	{
		rgAppApiMafiaTV.POST("/videosersinfolistinq", pubmafiaapi.VideoSersInfoListInq)           // MTV-01-001 동영상 시리즈 정보 목록 조회
		rgAppApiMafiaTV.POST("/videoshrtepsodlistinq", pubmafiaapi.VideoShrtEpsodListInq)         // MTV-01-002 동영상 단편 에피소드 목록 조회
		rgAppApiMafiaTV.POST("/videosersinfoepsodlistinq", pubmafiaapi.VideoSersInfoEpsodListInq) // MTV-01-003 동영상 시리즈 정보 에피소드 목록 조회
		rgAppApiMafiaTV.POST("/videosersepsodshrtlistinq", pubmafiaapi.VideoSersEpsodShrtListInq) // MTV-01-005 동영상 시리즈 에피소드 단편 목록 조회
		rgAppApiMafiaTV.POST("/videopostinfoinq", pubmafiaapi.VideoPostInfoInq)                   // MTV-01-006 동영상 게시물 정보 조회
	}

	rgAppApiCartVot := r.Group("/vtg")
	{
		// 카르텔 투표 게시판 관리
		rgAppApiCartVot.POST("/cartlvoteboardlistinquiry", pubmafiaapi.CartVotBrdListInqReq) // VTG-01-001 카르텔 투표 게시판 목록 조회
		rgAppApiCartVot.POST("/cartlvoteboarddetilinquiry", pubmafiaapi.CartVotBrdDtlsInq)   // VTG-01-006 카르텔 투표 게시판 상세 조회

		// 카르텔 투표 조회 및 진행
		rgAppApiCartVot.POST("/cartlvoteboardprogresslistinquiry", pubmafiaapi.CartVotBrdPrgrListInq) // VTG-03-001 카르텔 투표 게시판 진행 목록 조회
		rgAppApiCartVot.POST("/cartlvoteboardendlistinquiry", pubmafiaapi.CartVotBrdEndListInq)       // VTG-03-002 카르텔 투표 게시판 종료 목록 조회
		rgAppApiCartVot.POST("/cartlvoteinfoinquiry", pubmafiaapi.CartVotInfoInq)                     // VTG-03-003 카르텔 투표 정보 조회
	}

}

// MafiaAppAPIApplyRoutes : app api applies router to the gin Engine
func MafiaAppAPIApplyRoutes(r *gin.RouterGroup) {

	var mafiaMiddleware utility.RequestInfo

	// API Alive Check
	rgAliveApib := r.Group("/alive")
	{
		rgAliveApib.GET("/check/:token", func(c *gin.Context) {
			pToken := c.Param("token")
			if strings.Compare(pToken, "01rxMzNoOh93IXClzLEZR9R9PNDcVexK9sfqML4OvA01") == 0 {
				// sqlDB 생성
				var gormManager database.GormManager
				ok := gormManager.SetSql(app.GetConfig().Rds.Master)
				if !ok {
					utility.PrintLog(nil, bcncommon.SystemLogError, "database.SetSql")
				}

				// gormDB 생성
				err := gormManager.Initialize(utility.GormLogLvl)
				if err != nil {
					utility.PrintLog(nil, bcncommon.SystemLogError, "alive check->database.Initialize", "db", gormManager.GetDB(), "err", err)
					c.AbortWithStatus(400)
					return
				}

				// srvrTime, timeErr := utility.GetSrvrTime(db)
				// if len(timeErr) > 0 {
				//	utility.PrintLog(bcncommon.SystemLogError, "alive check-->timeErr", timeErr)
				//	ResetDb(c)
				//	c.AbortWithStatus(400)
				//	return
				// }

				// utility.PrintLog(bcncommon.SystemLogDebug, "alive check-->srvrTime", srvrTime)

				c.AbortWithStatus(200)
				return
			} else {
				utility.NewEnc(nil, bcncommon.SystemLogError).Loggingf("[400] /alive/check", "pToken", pToken)
				c.AbortWithStatus(400)
				return
			}
		})
	}

	// 앱 세션 토큰 발행
	rgAppApib := r.Group("/b").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApib.POST("/appcertfc", AppSessTknCreReq) // COM-01-001 앱 세션 토큰 요청
	}

	// 외부 오픈 API
	rgExApib := r.Group("/exapi")
	{
		rgExApib.GET("/union/:copncomnumber/:membernumber/:mphonenumber/:nftcardgradecode/:certfctoken", UninCrdMmbTrmsReq)                             // 마피아 회원 유니온카드 전송
		rgExApib.GET("/union/v1/:copncomnumber/:membernumber/:mphonenumber/:nftcardgradecode/:certfctoken/:copncomrecognitionvalue", UninCrdMmbTrmsReq) // 마피아 회원 유니온카드 전송
	}

	// 공통
	rgAppApiCom := r.Group("/com").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiCom.POST("/memberinfo", MmbInfoInqReq)                                                                               // COM-02-001 회원 정보 조회
		rgAppApiCom.POST("/memberentrycartllist", MmbNtryCartListInqReq)                                                             // COM-02-002 회원 가입 카르텔 목록 조회
		rgAppApiCom.POST("/friendadd", FrndAddReq)                                                                                   // COM-02-003 친구 추가
		rgAppApiCom.POST("/frienddelete", FrndDelReq)                                                                                // COM-02-004 친구 삭제
		rgAppApiCom.POST("/memberblok", MmbBlkReq)                                                                                   // COM-02-005 회원 차단
		rgAppApiCom.POST("/friendnwpostnotesettup", FrndNpotNotcSettpReq)                                                            // COM-02-006 친구 새글 알림 설정
		rgAppApiCom.POST("/memberentrycartlpostlistinquiry", mmbNtryCartPostListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // COM-02-007 회원 가입 카르텔 게시물 목록 조회
		rgAppApiCom.POST("/membernrtnoteinquiry", MmbNrstNotcInqReq)                                                                 // COM-02-008 회원 최근 알림 조회
		rgAppApiCom.POST("/selfcertfcrequestnumberissuerequest", SefCertReqNoIssuReq)                                                // COM-02-009 본인 인증 요청 번호 발급 요청
		rgAppApiCom.POST("/selfcertfcinforegrequest", SefCertInfoRegReq)                                                             // COM-02-010 본인 인증 정보 등록 요청
		rgAppApiCom.POST("/commoncodeinquiry", ComCdInqReq)                                                                          // COM-05-001 공통코드조회 요청
		rgAppApiCom.POST("/transactiontranmsncommisinquiry", TrsnTrmsCommInqReq)                                                     // COM-05-002 트랜잭션 전송 수수료 조회
		rgAppApiCom.POST("/appversioninfoinquiry", AppVerInfoInqReq)                                                                 // COM-05-006 앱버전 정보조회 요청
		rgAppApiCom.POST("/eventinfoinquiry", EvntInfoInqReq)                                                                        // COM-05-007 이벤트 정보 조회
		rgAppApiCom.POST("/eventvoteprocessrequest", EvntVotProcReq)                                                                 // COM-05-008 이벤트 투표 처리 요청
		rgAppApiCom.POST("/loginmainpopupinfoinquiry", LgnMainPoupInfoInqReq)                                                        // COM-05-009 로그인 메인 팝업 정보 조회
		rgAppApiCom.POST("/externaleventinfoinquiry", ExtnEvntInfoInqReq)                                                            // COM-05-010 외부 이벤트 정보 조회 onus용
		rgAppApiCom.POST("/externaleventvoteprocessrequest", ExtnEvntVotProcReq)                                                     // COM-05-011 외부 이벤트 투표 처리 요청 onus용
		rgAppApiCom.POST("/systemimglistinquiry", sysImgListInq)                                                                     // COM-05-012 시스템 이미지 목록 조회
		// rgAppApiCom.POST("/elasticindexing", EsIdxing)                                  // COM-06-001 엘라스틱 서치 인덱싱
	}

	rgAppApiComFile := r.Group("/com").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(FileValidator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiComFile.POST("/appendixfileregurl", ApndFileRegUrlReq) // COM-05-003 첨부 파일 등록 URL 요청
		rgAppApiComFile.POST("/appendixfilereg", ApndFileReg)          // COM-05-004	첨부 파일 등록 (multipart/form-data)
	}

	// 레디스에 토큰정보가 없는 경우이기 때문에 Validator() 제외
	rgAppApiPinTkn := r.Group("/mem").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiPinTkn.POST("/lgnpinnopintkncnfm", lgnPinNoPinTknCnfmReq) // MEM-05-004 로그인 핀번호 핀토큰 확인 요청
	}

	// 회원 - 헤더에 T토큰 사용
	rgAppApiMemAuth := r.Group("/mem").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(TValidator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		// 회원가입
		rgAppApiMemAuth.POST("/concernspheresave", cncrnSphrSaveReq)                 // MEM-04-001 관심분야 저장 요청
		rgAppApiMemAuth.POST("/nicknamesave", nickSaveReq)                           // MEM-04-002 닉네임 저장 요청
		rgAppApiMemAuth.POST("/pinnumbersave", pin_NoSaveReq)                        // MEM-04-003 핀번호 저장 요청
		rgAppApiMemAuth.POST("/gogleotpkeyinquiry", goglOtimpKyInqReq)               // MEM-04-004 Google OTP 키 조회
		rgAppApiMemAuth.POST("/gogleotpcertfc", goglOtimpCertReq)                    // MEM-04-005 Google OTP 인증
		rgAppApiMemAuth.POST("/mphonecertfcnumberrequest", cphoneCertNoReq)          // MEM-04-006	휴대폰SMS 인증번호 요청
		rgAppApiMemAuth.POST("/mphonecertfcnumberconfirmation", cphoneCertNoCnfmReq) // MEM-04-007	휴대폰SMS 인증번호 확인
		rgAppApiMemAuth.POST("/loginpinnumberconfirmation", lgnPin_NoCnfmReq)        // MEM-05-002 로그인 핀번호 확인 요청

		// 핀 번호 분실
		rgAppApiMemAuth.POST("/pinnumberlostreggogleotpcertfc", pinNoLostRegGoglOtimpCertReq)     // MEM-22-002 핀 번호 분실 등록 구글 OTP 인증
		rgAppApiMemAuth.POST("/pinnumberlostsave", pinNoLostSaveReq)                              // MEM-22-003 핀번호 분실 저장
		rgAppApiMemAuth.POST("/pinnumberlostmphonecertfcnumberrequest", pinNoLostCphoneCertNoReq) // MEM-22-004	핀번호 분실 휴대폰 인증번호 요청
	}

	// IPFS
	rgIPFSApi := r.Group("/ipfs").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgIPFSApi.POST("/accountcre", AccountCreReq)
		rgIPFSApi.POST("/accountreg", AccountRegReq)
		rgIPFSApi.POST("/filednld", FileDnldReq)
		rgIPFSApi.POST("/accountownstnsf", AccountOwnsTnsfReq)
		rgIPFSApi.POST("/fileownsudtk", FileOwnsUdtkReq)
		rgIPFSApi.POST("/grpcrereq", GrpCreReq)
		rgIPFSApi.POST("/lnkrnw", LnkRnwReq)
	}

	rgIPFSApi2 := r.Group("/ipfs").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(FileValidator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgIPFSApi2.POST("/fileupld", FileUpldReq)
	}

	// 회원
	rgAppApiMem := r.Group("/mem").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		{ // 응답에 T토큰 발급
			rgAppApiMem.POST("/socialcertfc", socCertReq)                             // MEM-02-001 소셜 인증 요청
			rgAppApiMem.POST("/loginsocialcertfc", lgnSocCertReq)                     // MEM-05-001 로그인 소셜 인증 요청
			rgAppApiMem.POST("/pinnumberlostregsocialcertfc", pinNoLostRegSocCertReq) // MEM-22-001 핀 번호 분실 등록 소셜 인증
		}

		rgAppApiMem.POST("/memberstiplist", mmbStplListReq) // MEM-01-001 회원 약관 목록 조회

		rgAppApiMem.POST("/login", lgnReq) // MEM-05-003 ID/PWD 로그인 요청

		// 마이페이지
		rgAppApiMem.POST("/mypagmaininfoinquiry", MpagMainInfoInqReq) // MEM-06-001 마이페이지메인정보조회요청

		// 프로필 변경
		rgAppApiMem.POST("/mypagmemberinfoinquiry", MpagMmbInfoInqReq) // MEM-07-001 회원정보조회요청
		rgAppApiMem.POST("/nftcardlistinquiry", NftCrdListInqReq)      // MEM-07-002 NFT카드목록조회요청
		rgAppApiMem.POST("/profleinfosave", ProfInfoSaveReq)           // MEM-07-003 프로필정보저장요청
		rgAppApiMem.POST("/proflemaficardsettup", ProfMafCrdSettpReq)  // MEM-07-004 프로필 마피아 카드 설정

		// 친구
		rgAppApiMem.POST("/friendlistinquiry", FrndListInqReq) // MEM-08-001 친구 목록 조회 요청

		// 공지사항 알림
		rgAppApiMem.POST("/noticemttrsnotesettup", NotiMttrNotcSettpReq) // MEM-09-001 공지사항알림설정/해제 요청

		// 스테이킹 내역 알림
		rgAppApiMem.POST("/stakgparticularsnotesettup", StkPtclNotcSettpReq) // MEM-10-001 스테이킹내역알림설정/해제 요청

		// 공지글 알림
		rgAppApiMem.POST("/noticenotecartllistinquiry", NotiNotcCartListInqReq) // MEM-11-001 공지글알림카르텔목록조회 요청
		rgAppApiMem.POST("/cartlnoticenotesettup", NotiAtclNotcSettpReq)        // MEM-11-002 공지글알림설정/해제 요청

		// 댓글 알림
		rgAppApiMem.POST("/commentnotesettup", ComentNotcSettpReq)                 // MEM-12-001 댓글알림설정/해제 요청
		rgAppApiMem.POST("/commentnotecartllistinquiry", ComentNotcCartListInqReq) // MEM-12-002 댓글 알림 카르텔 목록 조회 요청

		// 활동정보 공개
		rgAppApiMem.POST("/activityinforeleasesettup", ActInfoRlseSettpReq) // MEM-13-001 활동정보공개설정/해제 요청

		// 차단된 회원
		rgAppApiMem.POST("/blokmemberlistinquiry", BlkMmbListInqReq) // MEM-14-001 차단회원목록조회 요청
		rgAppApiMem.POST("/blokmemberreleasesettup", BlkMmbSettpReq) // MEM-14-002 차단회원해제 요청

		// 공지 사항
		rgAppApiMem.POST("/noticemttrslistinquiry", NotiMttrListInqReq) // MEM-15-001 공지사항목록조회 요청
		rgAppApiMem.POST("/noticemttrsinfoinquiry", NotiMttrInfoInqReq) // MEM-15-002 공지사항정보조회 요청

		// FAQ
		rgAppApiMem.POST("/faqcatgylistinquiry", FaqCtgrListInqReq) // MEM-16-001 카테고리목록조회 요청
		rgAppApiMem.POST("/faqlistinquiry", FaqListInqReq)          // MEM-16-002 FAQ카테고리별FAQ목록조회 요청
		rgAppApiMem.POST("/faqinfoinquiry", FaqInfoInqReq)          // MEM-16-003 FAQ 정보 조회 요청

		// 회원 핀 번호 변경
		// 소셜 인증
		rgAppApiMem.POST("/pinnumberchgpincertfc", pinNoChgPinCertReq) // MEM-17-001 핀 번호 변경 핀 인증
		rgAppApiMem.POST("/pinnumberchgsave", pinNoChgSaveReq)         // MEM-17-002 핀번호 변경 저장

		rgAppApiMem.POST("/memberlogout", MmbLgoutReq)  // MEM-19-001	회원 로그아웃
		rgAppApiMem.POST("/memberwithddt", MmbWtddtReq) // MEM-20-001	회원 탈퇴
		// 회원 구글 OTP 변경
		rgAppApiMem.POST("/gogleotpchgsocialcertfcconfirmation", goglOtimpChgSocCertCnfmReq) // MEM-21-001 구글 OTP 변경 소셜 인증 확인
		rgAppApiMem.POST("/gogleotpchgpinnumberconfirmation", goglPtimpChgPinNoCnfmReq)      // MEM-21-002 구글 OTP 변경 핀번호 확인
		rgAppApiMem.POST("/gogleotpchgkeyinquiry", goglOtimpChgKyInqReq)                     // MEM-21-003 구글 OTP 변경 키 조회
		rgAppApiMem.POST("/gogleotpchgcertfc", goglOtimpChgCertReq)                          // MEM-21-004 구글 OTP 변경 인증

		rgAppApiMem.POST("/membernotelistinquiry", MmbNotcListInqReq) // MEM-23-001 회원 알림 목록 조회 요청

		// 신용카드관리
		rgAppApiMem.POST("/paymentmthdlistinquiry", PmtMetdListInqReq)           // MEM-24-001 결제수단 목록 조회
		rgAppApiMem.POST("/creditcardreg", CrdtcrdRegReq)                        // MEM-24-002 신용카드 등록
		rgAppApiMem.POST("/creditcarddelete", CrdtcrdDelReq)                     // MEM-24-003 신용카드 삭제
		rgAppApiMem.POST("/representationpaymentmthdsettup", RpsPmtMetdSettpReq) // MEM-24-004 대표 결제 수단 설정

		// 카르텔 개설
		rgAppApiMem.POST("/cartlopenrequest", CartOpenReq)                                    // MEM-25-001 카르텔 개설 요청
		rgAppApiMem.POST("/cartlopenrequestccl", CartOpenReqCan)                              // MEM-25-002 카르텔 개설 요청 취소
		rgAppApiMem.POST("/cartlopenrequestchange", CartOpenReqChg)                           // MEM-25-003 카르텔 개설 요청 수정
		rgAppApiMem.POST("/cartlopenrequestconfirmationlistinquiry", CartOpenReqCnfmListInq)  // MEM-25-004 카르텔 개설 요청 확인 목록 조회
		rgAppApiMem.POST("/cartlopenrequestconfirmationdetilinquiry", CartOpenReqCnfmDtlsInq) // MEM-25-005 카르텔 개설 요청 확인 상세 조회

		// UI 변경
		rgAppApiMem.POST("/uicolorsettup", UIColrSettpReq) // MEM-26-001 UI 색상 설정/변경 요청

		// 카르텔 투표 알림
		rgAppApiMem.POST("/cartlvotenotesettup", CartVotNotcSettpReq) // MEM-27-001 카르텔 투표 알림 설정 요청

		// 숏플 등록 관리
		rgAppApiMem.POST("/regshrtplecartllistinquiry", RegShtplCartListInqReq) // MEM-28-001 등록 숏플 카르텔 목록 조회 요청
		rgAppApiMem.POST("/regshrtplelistinquiry", RegShtplListInqReq)          // MEM-28-002 등록 숏플 목록 조회청 요청
		rgAppApiMem.POST("/membershrtpledetillistinquiry", mmbShtplDtlsListInq) // MEM-28-003 회원 숏플 상세목록 조회

		// 이메일 발송
		// rgAppApiMem.POST("/sendemail", SendEmailReq)                     // 이메일 전송 요청
		// rgAppApiMem.POST("/sendbulkemail", SendBulkEmailReq)             // 대량 이메일 전송 요청
		// rgAppApiMem.POST("/createemailtemplate", CreateEmailTemplateReq) // 이메일 템플릿 생성 요청
		// rgAppApiMem.POST("/deleteemailtemplate", DeleteEmailTemplateReq) // 이메일 템플릿 삭제 요청
		// rgAppApiMem.POST("/emailtemplatelist", EmailTemplateListReq)     // 이메일 템플릿 목록 요청
		// rgAppApiMem.POST("/emailtemplatecheck", EmailTemplateCheckReq)   // 이메일 템플릿 체크 요청

		// 엘라스틱 서치 테스트 API
		//rgAppApiMem.POST("/essearch", ESSearchReq) // 엘라스틱서치요청
	}

	// 지갑
	rgAppApiWlt := r.Group("/wlt").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiWlt.POST("/walletcreation", KlytWltCreReq)                            // WLT-01-001 지갑 생성
		rgAppApiWlt.POST("/memberwalletlistinquiry", MmbWltListInqReq)                // WLT-02-001 회원 지갑 목록 조회
		rgAppApiWlt.POST("/memberwalletdeptwidallistinquiry", MmbWltDptwdlListInqReq) // WLT-02-002 회원 지갑 입출금 목록 조회
		rgAppApiWlt.POST("/walletwithdrawalrequest", WltWdrwReq)                      // WLT-03-001 지갑 출금 요청
		rgAppApiWlt.POST("/dplytest", DplyTest)                                       // 배포테스트
	}

	// NFT
	rgAppApiNft := r.Group("/nft").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiNft.POST("/klaytnaddressinfoinquiry", KlytAddrInfoInqReq)                   // NFT-01-001 Klaytn 주소 정보 조회
		rgAppApiNft.POST("/addressinfoinquiry", AddrInfoInqReq)                             // NFT-01-002 주소 정보 조회
		rgAppApiNft.POST("/klaytnmafinftdetilinfoinquiry", KlytMafNftDtlsInfoInqReq)        // NFT-02-001 Klaytn 마피아 NFT 상세 정보 조회
		rgAppApiNft.POST("/mafinftdetilinfoinquiry", MafNftDtlsInfoInqReq)                  // NFT-02-001 마피아 NFT 상세 정보 조회
		rgAppApiNft.POST("/cartlnftdetilinfoinquiry", CartNftDtlsInfoInqReq)                // NFT-10-001 카르텔 NFT 상세 정보 조회
		rgAppApiNft.POST("/giftlistinquiry", GftListInqReq)                                 // NFT-02-002 선물 목록 조회
		rgAppApiNft.POST("/nfttransactionlistinquiry", NftTrscListInqReq)                   // NFT-02-003 NFT 거래 목록 조회
		rgAppApiNft.POST("/cartlnftgiftlistinquiry", CartNftGftListInqReq)                  // NFT-02-004 카르텔 NFT 선물 목록 조회
		rgAppApiNft.POST("/cartlnfttransactionlistinquiry", CartNftTrscListInqReq)          // NFT-02-007 카르텔 NFT 거래 목록 조회
		rgAppApiNft.POST("/utiltynftinfoinquiry", KlytUtltyNftDtlsInfoInqReq)               // NFT-03-001 유틸리티 NFT 상세 정보 조회
		rgAppApiNft.POST("/nftmaininfoinquiry", NftMainInfoInqReq)                          // NFT-05-001 NFT 메인 정보 조회
		rgAppApiNft.POST("/memberutiltynftcardlistinquiry", MmbUtltyNftCrdListInqReq)       // NFT-05-002 회원 유틸리티 NFT 카드 목록 조회
		rgAppApiNft.POST("/memberutiltynftcardreg", MmbUtltyNftCrdRegReq)                   // NFT-05-004 회원 유틸리티 NFT 카드 등록
		rgAppApiNft.POST("/giftrequest", GftReq)                                            // NFT-06-001 선물 요청
		rgAppApiNft.POST("/cartlnftgiftrequest", CartNftGftReq)                             // NFT-06-002 카르텔 NFT 선물 요청
		rgAppApiNft.POST("/nfttransactionrequest", NftTrscReq)                              // NFT-07-001 NFT 거래 요청
		rgAppApiNft.POST("/cartlnfttransactionrequest", CartNftTrscReq)                     // NFT-07-002 카르텔 NFT 거래 요청
		rgAppApiNft.POST("/nfttransactioncommisinquiryrequest", NftTrscCommInqReq)          // NFT-07-003 NFT 거래 수수료 조회 요청
		rgAppApiNft.POST("/cartlnfttransactioncommisinquiryrequest", CartNftTrscCommInqReq) // NFT-07-004 카르텔 NFT 거래 수수료 조회 요청
		rgAppApiNft.POST("/proflenftcardsave", ProfNftCrdSaveReq)                           // NFT-09-001 프로필 NFT 카드 저장
		rgAppApiNft.POST("/nftcardmintg", NftCrdMingReq)                                    // NFT-08-001 NFT 카드 민팅 요청
		rgAppApiNft.POST("/representationnftsettup", RpsNftSettpReq)                        // NFT-11-001 대표 NFT 설정 요청

		// 스왑
		rgAppApiNft.POST("/swappossiblenftlistinquiryrequest", SwpPosbNftListInqReq) // NFT-12-001 스왑 가능 NFT 목록 조회 요청
		rgAppApiNft.POST("/nftswapinfoinquiryrequest", NftSwpInfoInqReq)             // NFT-12-002 NFT 스왑 정보 조회 요청
		rgAppApiNft.POST("/nftswaprequest", NftSwpReq)                               // NFT-12-003 NFT 스왑 요청

		rgAppApiNft.POST("/nftpmtptcllistinqreq", NftPmtPtclListInqReq) // NFT-13-001 NFT 결제 내역 목록 조회 요청
		rgAppApiNft.POST("/nftpmtdtlsptclinqreq", NftPmtDtlsPtclInqReq) // NFT-13-002 NFT 결제 상세 내역 조회 요청

	}
	// Drops
	rgAppApiDrp := r.Group("/drp").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiDrp.POST("/mafinftcardslinfoinquiry", MafNftCrdSaleInfoInqReq)              // DRP-01-001 마피아 NFT 카드 판매 정보 조회
		rgAppApiDrp.POST("/mafinftcardpurchaseinfoinquiry", MafNftCrdPchInfoInqReq)         // DRP-01-002 마피아 NFT 카드 구매 정보 조회
		rgAppApiDrp.POST("/mafinftcardleglterpurchaseinfoinquiry", MafNftCrdLegtPchInfoInq) // DRP-01-005 마피아 NFT 카드 법정화폐 구매 정보 조회
		rgAppApiDrp.POST("/mafinftcardpurchase", MafNftCrdPchReq)                           // DRP-01-003 마피아 NFT 카드 구매 요청
		rgAppApiDrp.POST("/mafinftcardleglterpurchase", MafNftCrdLegtPchReq)                // DRP-01-005 마피아 NFT 카드 법정화폐 구매 요청
		rgAppApiDrp.POST("/utiltynftcardslinfoinquiry", UtltyNftCrdSaleInfoInqReq)          // DRP-03-001 유틸리티 NFT 카드 판매 정보 조회
		rgAppApiDrp.POST("/utiltynftcardpurchase", KlytUtltyNftCrdPchReq)                   // DRP-04-001 유틸리티 NFT 카드 구매 요청
		rgAppApiDrp.POST("/slnftcardlistinquiry", SaleNftCrdListInqReq)                     // DRP-05-001 판매 NFT 카드 목록 조회
		rgAppApiDrp.POST("/slnftcardinfoinquiry", SaleNftCrdInfoInqReq)                     // DRP-05-002 판매 NFT 카드 정보 조회
		rgAppApiDrp.POST("/slnftcardpurchase", KlytSaleNftCrdPchReq)                        // DRP-06-001 판매 NFT 카드 구매 요청
	}

	// Staking
	rgAppApiStk := r.Group("/stk").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiStk.POST("stakgrequest", KlytStkReq)                                    // STK-01-001 Klaytn 스테이킹 요청
		rgAppApiStk.POST("stakgrelease", KlytStkRlsReq)                                 // STK-02-001 Klaytn 스테이킹 해제
		rgAppApiStk.POST("stakgmaininfoinquiry", StkMainInfoInqReq)                     // STK-03-001 스테이킹 메인 정보 조회
		rgAppApiStk.POST("stakgnftlistinquiry", StkNftListInqReq)                       // STK-04-001 스테이킹 NFT 목록 조회
		rgAppApiStk.POST("stakghistorylistinquiry", StkHistListInqReq)                  // STK-05-001 스테이킹 이력 목록 조회
		rgAppApiStk.POST("stakgrewardwthdwlinfoinquiry", StkRwrdWitdrInfoInqReq)        // STK-06-001 스테이킹 보상 인출 정보 조회
		rgAppApiStk.POST("stakgrewardwthdwlrequest", StkRwrdWitdrReq)                   // STK-06-002 스테이킹 보상 인출 요청
		rgAppApiStk.POST("stakgrewardwthdwlparticularsinquiry", StkRwrdWitdrPtclInqReq) // STK-06-003 스테이킹 보상 인출 내역 조회
		rgAppApiStk.POST("cartnftstkreq", CartNftStkReq)                                // STK-07-001 카르텔 NFT 스테이킹 요청
		rgAppApiStk.POST("cartnftstkrls", CartNftStkRlsReq)                             // STK-07-002 카르텔 NFT 스테이킹 해제
		rgAppApiStk.POST("cartnftstkptcllistinq", CartNftStkPtclListInq)                // STK-07-003 카르텔 NFT 스테이킹 내역 목록 조회
		// rgAppApiStk.POST("cartnftstkmaininfoinq", CartNftStkMainInfoInqReq)             // STK-07-003 카르텔 NFT 스테이킹 메인 정보 조회
	}

	// 카르텔
	rgAppApiCart := r.Group("/cart").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		// 카르텔  메인  검색
		rgAppApiCart.POST("/cartlmainunifysearch", cartMainUnfySrchReq, MakeResponse) // CART-01-001	카르텔  메인  통합  검색
		rgAppApiCart.POST("/allmemberlistsearch", allMmbListSrchReq, MakeResponse)    // CART-01-002	전체  회원  목록  검색
		rgAppApiCart.POST("/allcartllistinquiry", allCartListInqReq, MakeResponse)    // CART-01-003	전체  카르텔  목록  조회
		rgAppApiCart.POST("/allcartpostlistinq", allCartPostListInq, MakeResponse)    // CART-01-004 전체 카르텔 게시물 목록 조회

		// 카르텔  검색
		rgAppApiCart.POST("/cartlunifysearch", cartUnfySrchReq, MakeResponse) // CART-02-001	카르텔  통합  검색
		rgAppApiCart.POST("/cartlmembersearch", cartMmbSrchReq, MakeResponse) // CART-02-002	카르텔  회원  검색
		rgAppApiCart.POST("/cartlpostsearch", cartPostSrchReq, MakeResponse)  // CART-02-003	카르텔  게시물  검색

		// 카르텔 메인
		rgAppApiCart.POST("/cartlmaininfoinquiry", cartMainInfoInqReq, MakeResponse)                 // CART-03-001	카르텔  메인  정보  조회
		rgAppApiCart.POST("/recomcartllistinquiry", rcmdCartListInqReq, MakeResponse)                // CART-03-002	추천  카르텔  목록  조회
		rgAppApiCart.POST("/cartlentryrequest", cartNtryReqReq, MakeResponse)                        // CART-03-003	카르텔  가입  요청
		rgAppApiCart.POST("/shrtplebulletinarticleslistinquiry", shtplBltnAtclListInq, MakeResponse) // CART-03-004 숏플 게시물 목록 조회
		rgAppApiCart.POST("/mainvideosersinfolistinq", mainVideoSersInfoListInq, MakeResponse)       // CART-03-005 메인 동영상 시리즈 정보 목록 조회
		rgAppApiCart.POST("/mainvideoshrtepsodlistinq", mainVideoShrtEpsodListInq, MakeResponse)     // CART-03-006 메인 동영상 단편 에피소드 목록 조회
		rgAppApiCart.POST("/mainvideoepsodshrtlistinq", mainVideoEpsodShrtListInq, MakeResponse)     // CART-03-007 메인 동영상 에피소드 단편 목록 조회
		rgAppApiCart.POST("/mmbcartlistinq", mmbCartListInq, MakeResponse)                           // CART-03-008 회원 카르텔 목록 조회

		// 카르텔 정보
		rgAppApiCart.POST("/cartlinfoinquiry", cartInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                            // CART-04-001	카르텔  정보  조회
		rgAppApiCart.POST("/bulletinarticleslistinquiry", bltnAtclListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)             // CART-04-002	게시물  목록  조회
		rgAppApiCart.POST("/cartlmenuinquiry", cartMenuInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                            // CART-04-003	카르텔  메뉴  조회
		rgAppApiCart.POST("/cartlmenubookmarkreg", cartMenuBkmkRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                    // CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청
		rgAppApiCart.POST("/boardtypeclassfied bycartlmenuinquiry", brdTypCbyCartMenuInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-04-005 게시판 유형별 카르텔 메뉴 조회

		// 카르텔 회원 초대
		rgAppApiCart.POST("/cartlinvitationmemberlistinquiry", cartIvtnMmbListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-05-001	카르텔  초대  회원  목록  조회
		rgAppApiCart.POST("/cartlinvitationrequest", cartIvtnReqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                  // CART-05-002	카르텔  초대  요청

		// 카르텔 설정
		// rgAppApiCart.POST("/commentnotesettup", CartComentNotcSettpReq) // CART-06-001	카르텔 댓글  알림 설정/해제 요청 // 다른곳에서 사용할듯
		rgAppApiCart.POST("/cartlwithddt", CartWtddtReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-07-001	카르텔  탈퇴  요청
		rgAppApiCart.POST("/cartlclose", CartClseReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)    // CART-08-001	카르텔  폐쇄  요청

		// 카르텔 언더보스 관리
		rgAppApiCart.POST("/cartlundrbostargeterinquiry", CartUndbosTgtrInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)            // CART-09-001	카르텔  언더보스  대상자  조회 요청
		rgAppApiCart.POST("/cartlundrbosreg", CartUndbosRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                            // CART-09-002	카르텔 언더보스 등록 요청
		rgAppApiCart.POST("/cartlundrbosdismsal", CartUndbosDisslReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                      // CART-09-003	카르텔 언더보스 해임 요청
		rgAppApiCart.POST("/cartlundrbosauthoritypolicyinquiry", CartUndbosAuthPlcyInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-09-004	카르텔 언더보스 권한 정책 조회
		rgAppApiCart.POST("/cartlundrbosauthoritysave", CartUndbosAuthSaveReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)             // CART-09-005	카르텔 언더보스 권한 저장

		// 카르텔 운영자 관리
		rgAppApiCart.POST("/cartloperatingtargeterinquiry", CartOprTgtrInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)          // CART-09-009 카르텔 운영 대상자 조회
		rgAppApiCart.POST("/cartladminreg", CartAdminRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                            // CART-09-010 카르텔 운영자 등록 요청
		rgAppApiCart.POST("/cartladmindismsal", CartAdminDisslReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                      // CART-09-011 카르텔 운영자 해임 요청
		rgAppApiCart.POST("/cartladminauthoritypolicyinquiry", CartAdminAuthPlcyInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-09-012 카르텔 운영자 권한 정책 조회
		rgAppApiCart.POST("/cartladminauthoritysave", CartAdminAuthSaveReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)             // CART-09-013 카르텔 운영자 권한 저장

		// 카르텔 회원 등급 관리
		rgAppApiCart.POST("/cartlmembergradelistinquiry", CartMmbGrdListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-09-006	카르텔 회원 등급 목록 조회 요청
		rgAppApiCart.POST("/cartlmembergradesave", CartMmbGrdSaveReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // CART-09-007	카르텔 회원 등급 저장 요청
		rgAppApiCart.POST("/cartlmembergradedelete", CartMmbGrdDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)          // CART-09-008	카르텔 회원 등급 삭제 요청

		// rgAppApiCart.POST("/imageresize", ResizeImageReq) // 테스트 이미지 리사이징

		// 게시판 관리
		rgAppApiCart.POST("/boardlistinquiry", brdListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                     // CART-10-001	게시판  목록  조회
		rgAppApiCart.POST("/boardreg", brdRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                 // CART-10-002	게시판  등록  요청
		rgAppApiCart.POST("/boardchange", brdChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                              // CART-10-003	게시판  수정  요청
		rgAppApiCart.POST("/boarddelete", brdDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                              // CART-10-004	게시판  삭제  요청
		rgAppApiCart.POST("/boardauthoritypolicyinquiry", brdAuthPlcyInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)      // CART-10-005	게시판  권한  정책  조회
		rgAppApiCart.POST("/boardlistindexnumberchangerequest", brdListIdxChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-10-006 게시판	목록	순번	수정	요청
		rgAppApiCart.POST("/boardactvtnstatesettup", BrdActvStSettpReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // CART-10-007 게시판 활성 상태 설정

		// 회원관리
		// 회원 승인
		rgAppApiCart.POST("/approvalwaitingmemberinquiry", ApvWatgMmbListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-11-001 승인 대기 회원 목록 조회 요청
		rgAppApiCart.POST("/cartlmemberlistinquiry", CartMmbListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)          // CART-11-002 카르텔 회원 목록 조회 요청
		rgAppApiCart.POST("/cartlmemberapproval", CartMmbApvReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                 // CART-11-003 카르텔 회원 승인 요청
		rgAppApiCart.POST("/cartlmemberapprovaldelete", CartMmbApvDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)        // CART-11-004 카르텔 회원 승인 삭제 요청
		rgAppApiCart.POST("/cartlmemberstop", CartMmbStopReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                    // CART-11-005 카르텔 회원 정지 요청
		rgAppApiCart.POST("/cartlmembercompulsorywithddt", CartMmbCmplsWtddtReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-11-006 카르텔회원 강제탈퇴 요청

		// 회원 정지
		rgAppApiCart.POST("/cartlstopmemberinquiry", CartStopMmbListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-12-001 카르텔 정지 회원 목록 조회 요청
		rgAppApiCart.POST("/stoprelease", CartStopMmbRlsReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                // CART-12-002 카르텔 정지 회원 해제 요청

		// 게시판  공통
		// 댓글
		rgAppApiCart.POST("/postcommentlistinquiry", postComentListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-15-001	댓글  목록  조회
		rgAppApiCart.POST("/postcommentreg", postComentRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)             // CART-15-002	댓글  등록  요청
		rgAppApiCart.POST("/postcommentchange", postComentChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)          // CART-15-003	댓글  수정  요청
		rgAppApiCart.POST("/postcommentdelete", postComentDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)          // CART-15-004	댓글  삭제  요청
		rgAppApiCart.POST("/postcommentdeclaration", postComentDclReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)     // CART-15-005	댓글  신고  요청
		rgAppApiCart.POST("/postcommentinfoinquiry", postComentInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-15-006	댓글 정보 조회

		// 공감
		rgAppApiCart.POST("/postsympatyregchange", postSymptyRegChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-16-001	공감  등록/수정  요청
		rgAppApiCart.POST("/postsympatyinquiry", postSymptyInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)      // CART-16-002	공감  목록  조회

		// 게시판
		rgAppApiCart.POST("/regboardinquiry", regBrdInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                     // CART-17-001	등록용  게시판  목록  조회
		rgAppApiCart.POST("/postinfoinquiry", postInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                   // CART-17-002	게시물  정보  조회
		rgAppApiCart.POST("/postreg", postRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                               // CART-17-003	게시물  등록  요청
		rgAppApiCart.POST("/postchange", postChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                            // CART-17-004	게시물  수정  요청
		rgAppApiCart.POST("/postdelete", postDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                            // CART-17-005	게시물  삭제  요청
		rgAppApiCart.POST("/postmoving", postMvgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                            // CART-17-006	게시물  이동  요청
		rgAppApiCart.POST("/boardinfoinquiry", brdInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                   // CART-17-007 게시판 정보 조회
		rgAppApiCart.POST("/boardpostlistinquiry", brdPostListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // CART-17-008 게시판 게시물 목록 조회
		rgAppApiCart.POST("/postdeclarationrequest", postDclReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                // CART-17-009	게시물 신고 요청
		rgAppApiCart.POST("/postappendixfiledeleterequest", postApndFileDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-17-010 게시물 첨부파일 삭제 요청
		rgAppApiCart.POST("/postvote", PostVotReq)                                                                           // CART-22-001	게시물 투표 요청

		// 공지사항
		rgAppApiCart.POST("/noticemttrslistinquiry", cartNotiMttrListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)               // CART-19-001	공지사항  목록  조회
		rgAppApiCart.POST("/noticemttrsinfoinquiry", cartNotiMttrInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)               // CART-19-002	공지사항  정보  조회
		rgAppApiCart.POST("/noticemttrsreg", cartNotiMttrRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                           // CART-19-003	공지사항  등록  요청
		rgAppApiCart.POST("/noticemttrschange", cartNotiMttrChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                        // CART-19-004	공지사항  수정  요청
		rgAppApiCart.POST("/noticemttrsdelete", cartNotiMttrDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                        // CART-19-005	공지사항  삭제  요청
		rgAppApiCart.POST("/noticemttrsappendixfiledeleterequest", notiMttrApndFileDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-19-006 공지사항 첨부파일 삭제 요청

		// 한줄응원
		rgAppApiCart.POST("/onelincheerlistinquiry", onlneCherListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-20-001	한줄응원  목록  조회
		rgAppApiCart.POST("/onelincheerinfoinquiry", onlneCherInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-20-002	한줄응원  정보  조회
		rgAppApiCart.POST("/onelincheerreg", onlneCherRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)             // CART-20-003	한줄응원  등록  요청
		rgAppApiCart.POST("/onelincheerchange", onlneCherChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)          // CART-20-004	한줄응원  수정  요청
		rgAppApiCart.POST("/onelincheerdelete", onlneCherDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)          // CART-20-005	한줄응원  삭제  요청

		// 카르텔 개설
		rgAppApiCart.POST("/cartlregrequest", CartRegReq, MakeResponse) // CART-21-003 카르텔 등록 요청
		rgAppApiCart.POST("/mmbcartopen", mmbCartOpen, MakeResponse)    // CART-21-004 회원 카르텔 개설 요청
		rgAppApiCart.POST("/cartopen", cartOpen, MakeResponse)          // CART-21-005 카르텔 개설

		// 카르텔 수정
		rgAppApiCart.POST("/cartlchange", CartChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                            // CART-23-001	카르텔 수정 요청
		rgAppApiCart.POST("/cartlentryapprovalconfirmation", CartNtryApvCnfmReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-23-002 카르텔 가입 승인 확인 요청

		rgAppApiCart.POST("/cartlsettupinfoinquiry", CartSettpInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)       // CART-24-001	카르텔 설정 정보 조회
		rgAppApiCart.POST("/cartlallmembersearch", CartAllMmbSrchReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // CART-25-001	카르텔 전체 회원 검색 요청
		rgAppApiCart.POST("/cartlmembergradeinfoinquiry", CartMmbGrdInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-25-002	카르텔 회원 등급정보 조회
		rgAppApiCart.POST("/cartlnoteinquiry", CartNotcInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                  // CART-26-001	카르텔 알림 조회 요청

		rgAppApiCart.POST("/cartlchttgroomopenrequest", CartChatRoomOpenReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                        // CART-28-001 카르텔 채팅 방 개설 요청
		rgAppApiCart.POST("/cartlchttgroominfoinquiryrequest", CartChatRoomInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)              // CART-28-002 카르텔 채팅 방 정보 조회 요청
		rgAppApiCart.POST("/cartlchttgroominfochangerequest", CartChatRoomInfoChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)               // CART-28-003 카르텔 채팅 방 정보 수정 요청
		rgAppApiCart.POST("/cartlchttgroomlistinquiryrequest", CartChatRoomListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)              // CART-28-004 카르텔 채팅 방 목록 조회 요청
		rgAppApiCart.POST("/cartlchttgroomparticipationrequest", CartChatRoomPtcnReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)               // CART-28-005 카르텔 채팅 방 참여 요청
		rgAppApiCart.POST("/stremgauthoritychgrequest", StrmAuthChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                             // CART-28-006 스트리밍 권한 변경 요청
		rgAppApiCart.POST("/chttgparticipationauthoritychgrequest", ChatUsrAuthChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)              // CART-28-007 채팅 사용자 권한 변경 요청
		rgAppApiCart.POST("/cartlchttgroominvitationrequest", CartChatRoomIvtnReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                  // CART-28-008 카르텔 채팅 방 초대 요청
		rgAppApiCart.POST("/cartlchttgroomendrequest", CartChatRoomEndReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                          // CART-28-009 카르텔 채팅 방 종료 요청
		rgAppApiCart.POST("/cartlchttgroomexitrequest", CartChatRoomExitReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                        // CART-28-010 카르텔 채팅 방 퇴장 요청
		rgAppApiCart.POST("/stremgstartrequest", StrmStrReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                        // CART-28-011 스트리밍 시작 요청
		rgAppApiCart.POST("/stremgendrequest", StrmEndReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                          // CART-28-012 스트리밍 종료 요청
		rgAppApiCart.POST("/chttgparticipationmembercompulsoryexitrequest", ChatPtcnMmbCmplsExtReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // CART-28-013 채팅 참여 회원 강제 퇴장 요청
		rgAppApiCart.POST("/chttgparticipationmemberlistinquiryrequest", ChatPtcnMmbListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)     // CART-28-014 채팅 참여 회원 목록 조회 요청
	}

	// 카르텔 구독
	rgAppApiSsc := r.Group("/ssc").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiSsc.POST("/subscrpboardreg", sscrpBrdReg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)    // SSC-01-001 구독 게시판 등록 요청
		rgAppApiSsc.POST("/subscrpboardchange", sscrpBrdChg, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SSC-01-002 구독 게시판 수정 요청
		rgAppApiSsc.POST("/subscrpboarddelete", sscrpBrdDel, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SSC-01-003 구독 게시판 삭제 요청

		rgAppApiSsc.POST("/subscrppostinfoinquiry", sscrpPostInfoInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                              // SSC-02-001	구독 게시물 정보 조회
		rgAppApiSsc.POST("/subscrppostreg", sscrpPostReg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                                          // SSC-02-002	구독 게시물 등록 요청
		rgAppApiSsc.POST("/subscrppostchange", sscrpPostChg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                                       // SSC-02-003	구독 게시물 수정 요청
		rgAppApiSsc.POST("/subscrppostdelete", sscrpPostDel, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                                       // SSC-02-004	구독 게시물 삭제 요청
		rgAppApiSsc.POST("/subscrppostmoving", sscrpPostMvg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                                       // SSC-02-005	구독 게시물 이동 요청
		rgAppApiSsc.POST("/subscrppostappendixfiledeleterequest", sscrpPostApndFileDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                         // SSC-02-006 구독 게시물 첨부파일 삭제 요청
		rgAppApiSsc.POST("/subscrpbulletinarticlesmovingsubscrpboardlistinquiry", sscrpBltnatclMvgSscrpBrdListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SSC-02-007 구독 게시글 이동 구독 게시판 목록 조회
		rgAppApiSsc.POST("/subscrppostcopysubscrpboardlistinquiry", sscrpPostCpySscrpBrdListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                   // SSC-02-008 구독 게시물 복사 구독 게시판 목록 조회
		rgAppApiSsc.POST("/sscrppostvideostrmheadrreq", setCookieMiddleware, sscrpPostVideoStrmHeadrReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // SSC-02-012 구독 게시물 동영상 스트리밍 헤더 요청

		rgAppApiSsc.POST("/subscrppostcommentlistinquiry", sscrpPostComentListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SSC-03-001	구독 게시물 댓글 목록 조회
		rgAppApiSsc.POST("/subscrppostcommentinfoinquiry", sscrpPostComentInfoInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SSC-03-002	구독 게시물 댓글 정보 조회

		// 구독 관리
		rgAppApiSsc.POST("/subscrpplansubscrpmemberlistinquiry", SscrpPlanSscrpMmbListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)        // SSC-05-001 구독 플랜 구독 멤버 목록 조회
		rgAppApiSsc.POST("/subscrpplansubscrpendmemberlistinquiry", SscrpPlanSscrpEndMmbListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)  // SSC-05-002 구독 플랜 구독 종료 멤버 목록 조회
		rgAppApiSsc.POST("/subscrpplanpaymentparticularslistinquiry", SscrpPlanPmtPtclListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)    // SSC-05-003 구독 플랜 결제 내역 목록 조회
		rgAppApiSsc.POST("/subscrpplanpaymentdetilparticularsinquiry", SscrpPlanPmtDtlsPtclInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)   // SSC-05-004 구독 플랜 결제 상세 내역 조회
		rgAppApiSsc.POST("/cartlsubscrpstatisticsinquiry", CartSscrpSttcInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                      // SSC-05-005 카르텔 구독 통계 조회
		rgAppApiSsc.POST("/cartlsubscrpparticularsinquiry", CartSscrpPtclInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                     // SSC-06-001 카르텔 구독 내역 조회
		rgAppApiSsc.POST("/cartlsubscrpplansubscrpparticularsinquiry", CartSscrpPlanSscrpPtclInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SSC-06-002 카르텔 구독 플랜 구독 내역 조회
		rgAppApiSsc.POST("/subscrpunifysubscrpparticularsinquiry", SscrpUnfySscrpPtclInqReq)                                                      // SSC-07-001 구독 통합 구독 내역 조회
		rgAppApiSsc.POST("/subscrpunifysubscrpendparticularsinquiry", SscrpUnfySscrpEndPtclInqReq)                                                // SSC-07-002 구독 통합 구독 종료 내역 조회

		// 구독 플랜 관리
		rgAppApiSsc.POST("/cartsscrpplanlistinq", CartSscrpPlanListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)
		rgAppApiSsc.POST("/cartsscrpplandtlsinfoinq", CartSscrpPlanDtlsInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)
		rgAppApiSsc.POST("/cartsscrpplancrebascinfoinq", CartSscrpPlanCreBascInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)
		rgAppApiSsc.POST("/cartsscrpplansave", CartSscrpPlanSaveReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)
		rgAppApiSsc.POST("/cartsscrpposbplanlistinq", CartSscrpPosbPlanListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)         // SSC-06-003 카르텔 구독 가능 플랜 목록 조회
		rgAppApiSsc.POST("/cartsscrpplanpchinfoinq", CartSscrpPlanPchInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // SSC-06-004 카르텔 구독 플랜 구매 정보 조회
		rgAppApiSsc.POST("/cartsscrpplanpmtmetdlistinq", CartSscrpPlanPmtMetdListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)   // SSC-06-005 카르텔 구독 플랜 결제 수단 목록 조회
		rgAppApiSsc.POST("/sscrpplancointknpriceinfoinq", SscrpPlanCoinTknPriceInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SSC-06-006 구독 플랜 코인 토큰 가격 정보 조회
		rgAppApiSsc.POST("/sscrpplanpintpriceinfoinq", SscrpPlanPintPriceInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)       // SSC-06-007 구독 플랜 포인트 가격 정보 조회
		rgAppApiSsc.POST("/cartsscrpplansttrmnypch", CartSscrpPlanSttrMnyPchReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // SSC-06-008 카르텔 구독 플랜 법정 화폐 구매
		rgAppApiSsc.POST("/cartsscrpplancointknpch", CartSscrpPlanCoinTknPchReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // SSC-06-009 카르텔 구독 플랜 코인 토큰 구매
		rgAppApiSsc.POST("/cartsscrpplanpintpch", CartSscrpPlanPintPchReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                 // SSC-06-010 카르텔 구독 플랜 포인트 구매
		rgAppApiSsc.POST("/cartsscrpplanupgrdinfoinq", CartSscrpPlanUpgrdInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)       // SSC-06-011 카르텔 구독 플랜 업그레이드 정보 조회
		rgAppApiSsc.POST("/cartsscrpplansttrmnyupgrd", CartSscrpPlanSttrMnyUpgrdReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)       // SSC-06-012 카르텔 구독 플랜 법정 화폐 업그레이드
		rgAppApiSsc.POST("/cartsscrpplancointknupgrd", CartSscrpPlanCoinTknUpgrdReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)       // SSC-06-013 카르텔 구독 플랜 코인 토큰 업그레이드
		rgAppApiSsc.POST("/cartsscrpplanpintupgrd", CartSscrpPlanPintUpgrdReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)             // SSC-06-014 카르텔 구독 플랜 포인트 업그레이드
	}

	// 구독 - Get 함수
	rgAppApiGetFunc := r.Group("/ssc").Use(mafiaMiddleware.GinGetRequestLogMiddleware()).Use(GetValidator())
	{
		rgAppApiGetFunc.GET("/subscrppostappendixfileurldownload", sscrpPostApndFileUrlDnld)       // SSC-02-009	구독 게시물 첨부파일 Url 다운로드 - contentType
		rgAppApiGetFunc.GET("/subscrppostappendixfileurldownloadblb", sscrpPostApndFileUrlDnldBlb) // SSC-02-010	구독 게시물 첨부파일 Url 다운로드 - blob
		rgAppApiGetFunc.GET("/subscrppostappendixfiledownload", sscrpPostApndFileDnld)             // SSC-02-011	구독 게시물 첨부파일 다운로드 - 파일 스트림
	}

	// 숏플
	rgAppApiShortPle := r.Group("/shtp").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiShortPle.POST("/shrtpleboardreg", shtplBrdReg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                          // SHTP-01-001 숏플 게시판 등록 요청
		rgAppApiShortPle.POST("/shrtplepostreg", shtplPostReg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                          // SHTP-02-001 숏플 게시물 등록 요청
		rgAppApiShortPle.POST("/shrtplepostchange", shtplPostChg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                       // SHTP-02-002 숏플 게시물 수정 요청
		rgAppApiShortPle.POST("/shrtplepostdelete", shtplPostDel, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                       // SHTP-02-003 숏플 게시물 삭제 요청
		rgAppApiShortPle.POST("/shrtplepostinfoinquiry", shtplPostInfoInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)              // SHTP-02-004 숏플 게시물 정보 조회
		rgAppApiShortPle.POST("/shrtplepostdeclarationrequest", shtplPostDclReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)        // SHTP-02-005 숏플 게시물 신고 요청
		rgAppApiShortPle.POST("/shrtplepostcommentlistinquiry", shtplPostComentListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SHTP-03-001 숏플 댓글 목록 조회
	}
	rgAppApiOpenShortPle := r.Group("/shtp").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiOpenShortPle.POST("/shrtplevideotransformresultprocess", shtplVideoTrnfRsltProc) // SHTP-04-001 숏플 동영상 변환 결과 처리
		rgAppApiOpenShortPle.POST("/shrtplevideotransformloggathering", shtplVideoTrnfLogGath)   // SHTP-04-002 숏플 동영상 변환 로그 수집
		rgAppApiOpenShortPle.POST("/shrtplevideotransformidupdate", shtplVideoTrnfIdUpdate)      // SHTP-04-003 숏플 동영상 변환 ID 업데이트
	}

	// 마피아TV
	rgAppApiMafiaTV := r.Group("/mtv").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiMafiaTV.POST("/videosersinfolistinq", videoSersInfoListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // MTV-01-001 동영상 시리즈 정보 목록 조회
		rgAppApiMafiaTV.POST("/videoshrtepsodlistinq", videoShrtEpsodListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)         // MTV-01-002 동영상 단편 에피소드 목록 조회
		rgAppApiMafiaTV.POST("/videosersinfoepsodlistinq", videoSersInfoEpsodListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // MTV-01-003 동영상 시리즈 정보 에피소드 목록 조회
		rgAppApiMafiaTV.POST("/videoepsodseqchg", videoEpsodSeqChg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                   // MTV-01-004 동영상 에피소드 순서변경
		rgAppApiMafiaTV.POST("/videosersepsodshrtlistinq", videoSersEpsodShrtListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // MTV-01-005 동영상 시리즈 에피소드 단편 목록 조회
		rgAppApiMafiaTV.POST("/videopostinfoinq", videoPostInfoInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                   // MTV-01-006 동영상 게시물 정보 조회
		rgAppApiMafiaTV.POST("/videopostreg", videoPostReg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                           // MTV-01-007 동영상 게시물 등록
		rgAppApiMafiaTV.POST("/videopostchg", videoPostChg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                           // MTV-01-008 동영상 게시물 수정
		rgAppApiMafiaTV.POST("/videoepsodsersmvg", videoEpsodSersMvg, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                 // MTV-01-009 동영상 에피소드 시리즈 이동
		rgAppApiMafiaTV.POST("/videopostdel", videoPostDel, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                           // MTV-01-010 동영상 게시물 삭제
		rgAppApiMafiaTV.POST("/videopostapndfiledel", videoPostApndFileDel, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // MTV-01-011 동영상 게시물 첨부파일 삭제
		rgAppApiMafiaTV.POST("/mgntvideolistinq", mgntVideoListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                   // MTV-01-012 관리 동영상 목록 조회
	}

	// 포인트
	rgAppApiPint := r.Group("/pint").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiPint.POST("/memberholdingpointinquiryrequest", MmbHoldPintInqReq)                    // PINT-01-001 회원 보유 포인트 조회 요청
		rgAppApiPint.POST("/pointunifyutilizationparticularsinquiryrequest", PintUnfyUtlzPtclInqReq) // PINT-01-002 포인트 통합 이용 내역 조회 요청
		rgAppApiPint.POST("/pointpaymentparticularslistinquiryrequest", PintPmtPtclListInqReq)       // PINT-01-003 포인트 결제 내역 목록 조회 요청
		rgAppApiPint.POST("/pointpaymentdetilparticularsinquiryrequest", PintPmtDtlsPtclInqReq)      // PINT-01-004 포인트 결제 상세 내역 조회 요청

		// 포인트 충전
		rgAppApiPint.POST("/pointcharginfolistinquiryrequest", PintChagInfoListInqReq)       // PINT-02-001 포인트 충전 정보 목록 조회 요청
		rgAppApiPint.POST("/pointleglterpurchaserequest", PintLegtPchReq)                    // PINT-02-002 포인트 법정화폐 구매 요청
		rgAppApiPint.POST("/pointiosinapppurchasestartrequest", PintIosIapPchStrReq)         // PINT-02-003 포인트 IOS 인앱 구매 시작 요청
		rgAppApiPint.POST("/pointiosinapppurchaseverificationrequest", PintIosIapPchVrfcReq) // PINT-02-004 포인트 IOS 인앱 구매 검증 요청
		rgAppApiPint.POST("/pointiosinapppurchasecomplrequest", PintIosIapPchCpltReq)        // PINT-02-005 포인트 IOS 인앱 구매 완료 요청

	}

	// 후원
	rgAppApiSpo := r.Group("/spo").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiSpo.POST("/spnshrequest", SposReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                  // SPO-01-001 후원 요청
		rgAppApiSpo.POST("/spnshparticularslistinquiryrequest", SposPtclListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SPO-01-002 후원 내역 목록 조회 요청
		rgAppApiSpo.POST("/spnshstatisticsinquiryrequest", SposSttcInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)          // SPO-01-003 후원 통계 조회 요청
	}

	// 정산
	rgAppApiSetKD := r.Group("/set").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiSetKD.POST("/sscrpsttlptcllistinq", SscrpSttlPtclListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SET-02-001 구독 정산 내역 목록
		rgAppApiSetKD.POST("/sscrpsttldtlsinfoinq", SscrpSttlDtlsInfoInqReq)                                              // SET-02-002 구독 정산 상세 정보 조회
		rgAppApiSetKD.POST("/sscrpsttlapc", SscrpSttlApcReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                 // SET-02-003 구독 정산 신청
		rgAppApiSetKD.POST("/sscrpsttlapccan", SscrpSttlApcCanReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // SET-02-004 구독 정산 신청 취소

		// 공통
		rgAppApiSetKD.POST("/sttlfininfoinq", SttlFinInfoInqReq)                                                        // SET-01-001 정산 금융 정보 조회
		rgAppApiSetKD.POST("/sttlfincolistinq", SttlFincoListInqReq)                                                    // SET-01-002 정산 금융사 목록 조회
		rgAppApiSetKD.POST("/sttlfininforeg", SttlFinInfoRegReq)                                                        // SET-01-003 정산 금융 정보 등록
		rgAppApiSetKD.POST("/sttlfininfochg", SttlFinInfoChgReq)                                                        // SET-01-004 정산 금융 정보 수정
		rgAppApiSetKD.POST("/sttlepctrvninfoinq", SttlEpctRvnInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)   // SET-01-005 정산 예상 수익 정보 조회
		rgAppApiSetKD.POST("/sttlcommbascinfoinq", SttlCommBascInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SET-01-006 정산 수수료 기준 정보 조회
		rgAppApiSetKD.POST("/sttltgtcartlistinq", SttlTgtCartListInqReq)                                                // SET-01-007 정산 대상 카르텔 목록 조회
	}

	rgAppApiSetLio := r.Group("/set").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiSetLio.POST("/spossttlptcllistinq", SposSttlPtclListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SET-03-001 후원 정산 내역 목록
		rgAppApiSetLio.POST("/spossttldtlsinfoinq", SposSttlDtlsInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // SET-03-002 후원 정산 상세 정보 조회
		rgAppApiSetLio.POST("/spossttlapc", SposSttlApcReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                 // SET-03-003 후원 정산 신청
		rgAppApiSetLio.POST("/spossttlapccan", SposSttlApcCanReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // SET-03-004 후원 정산 신청 취소
	}

	rgAppApiSetSale := r.Group("/sale").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiSetSale.POST("/nonprogressnftslinquiryrequest", NonPrgrNftSaleInqReq) // SALE-01-001 미 진행 NFT 판매 조회 요청
		rgAppApiSetSale.POST("/cartnftsalelistinq", CartNftSaleListInqReq)            // SALE-01-002 카르텔 NFT 판매 목록 조회
		rgAppApiSetSale.POST("/cartnftpchdtlsinfoinq", CartNftPchDtlsInfoInqReq)      // SALE-01-003 카르텔 NFT 구매 상세 정보 조회
		rgAppApiSetSale.POST("/cartnftpch", CartNftPchReq)                            // SALE-01-004 카르텔 NFT 구매
		rgAppApiSetSale.POST("/cartnftsalelistinqtemp", CartNftSaleListInqReqTemp)    // SALE-01-002 카르텔 NFT 판매 목록 조회2
		rgAppApiSetSale.POST("/cartnftiappchvrfc", CartNftIapPchVrfcReq)              // 인앱 구매 검증
	}

	rgAppApiCartVot := r.Group("/vtg").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		// 카르텔 투표 게시판 관리
		rgAppApiCartVot.POST("/cartlvoteboardlistinquiry", cartVotBrdListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // VTG-01-001 카르텔 투표 게시판 목록 조회
		rgAppApiCartVot.POST("/cartlvoteboardreg", cartVotBrdRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)             // VTG-01-002 카르텔 투표 게시판 등록
		rgAppApiCartVot.POST("/cartlvoteboardchange", cartVotBrdChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)          // VTG-01-003 카르텔 투표 게시판 수정
		rgAppApiCartVot.POST("/cartlvoteboarddelete", cartVotBrdDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)          // VTG-01-004 카르텔 투표 게시판 삭제
		rgAppApiCartVot.POST("/cartlvoteboardlistchg", cartVotBrdListChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)     // VTG-01-005 카르텔 투표 게시판 목록 변경
		rgAppApiCartVot.POST("/cartlvoteboarddetilinquiry", cartVotBrdDtlsInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)   // VTG-01-006 카르텔 투표 게시판 상세 조회
		// 카르텔 투표 게시물 관리
		rgAppApiCartVot.POST("/cartlvotebaseinforeg", CartVotBaseInfoRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                          // VTG-02-001 카르텔 투표 기본 정보 등록 요청
		rgAppApiCartVot.POST("/cartlvotebaseinfoinquiry", CartVotBaseInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                      // VTG-02-002 카르텔 투표 기본 정보 조회 요청
		rgAppApiCartVot.POST("/temporaryreservecartlvotebaseinfochange", TmpRsvCartVotBaseInfoChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // VTG-02-003 임시 예약 카르텔 투표 기본 정보 수정 요청
		rgAppApiCartVot.POST("/progresscartlvotebaseinfochange", PrgrCartVotBaseInfoChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // VTG-02-004 진행 카르텔 투표 기본 정보 수정 요청
		rgAppApiCartVot.POST("/cartlvoteoptiopreg", CartVotOptoRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                // VTG-02-005 카르텔 투표 선택지 등록 요청
		rgAppApiCartVot.POST("/cartlvoteoptioplistinquiry", CartVotOptoListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                    // VTG-02-006 카르텔 투표 선택지 목록 조회 요청
		rgAppApiCartVot.POST("/cartlvoteoptiopinfoinquiry", CartVotOptoInfoInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                    // VTG-02-007 카르텔 투표 선택지 정보 조회 요청
		rgAppApiCartVot.POST("/temporaryreservecartlvoteoptiopchange", TmpRsvCartVotOptoChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)       // VTG-02-008 임시 예약 카르텔 투표 선택지 수정 요청
		rgAppApiCartVot.POST("/progresscartlvoteoptiopchange", PrgrCartVotOptoChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                 // VTG-02-009 진행 카르텔 투표 선택지 수정 요청
		rgAppApiCartVot.POST("/cartlvoteoptiopdelete", CartVotOptoDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                             // VTG-02-010 카르텔 투표 선택지 삭제 요청
		rgAppApiCartVot.POST("/cartlvotetemporarysavereg", CartVotTmpSaveRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                      // VTG-02-011 카르텔 투표 임시 저장 등록 요청
		rgAppApiCartVot.POST("/cartlvotemangementprogresslistinquiry", CartVotMgntPrgrListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)     // VTG-02-012 카르텔 투표 관리 진행 목록 조회
		rgAppApiCartVot.POST("/cartlvotemangementreservelistinquiry", CartVotMgntRsvListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)       // VTG-02-013 카르텔 투표 관리 예약 목록 조회
		rgAppApiCartVot.POST("/cartlvotemangementendlistinquiry", CartVotMgntEndListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)           // VTG-02-014 카르텔 투표 관리 종료 목록 조회
		rgAppApiCartVot.POST("/cartlvotemangementtemporarylistinquiry", CartVotMgntTmpListInqReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)     // VTG-02-015 카르텔 투표 관리 임시 목록 조회
		rgAppApiCartVot.POST("/cartlvoteend", CartVotEndReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                          // VTG-02-016 카르텔 투표 종료 요청
		rgAppApiCartVot.POST("/cartlvotedelete", CartVotDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                       // VTG-02-017 카르텔 투표 삭제 요청
		rgAppApiCartVot.POST("/cartlvoteexposurehiddensettup", CartVotXpsHidSettpReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                 // VTG-02-018 카르텔 투표 노출 숨김 설정 요청
		rgAppApiCartVot.POST("/cartlvoteoptiopindexnumberchange", CartVotOptoIdxChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)               // VTG-02-019 카르텔 투표 선택지 순번 수정 요청

		// 카르텔 투표 조회 및 진행
		rgAppApiCartVot.POST("/cartlvoteboardprogresslistinquiry", cartVotBrdPrgrListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                    // VTG-03-001 카르텔 투표 게시판 진행 목록 조회
		rgAppApiCartVot.POST("/cartlvoteboardendlistinquiry", cartVotBrdEndListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                          // VTG-03-002 카르텔 투표 게시판 종료 목록 조회
		rgAppApiCartVot.POST("/cartlvoteinfoinquiry", cartVotInfoInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                        // VTG-03-003 카르텔 투표 정보 조회
		rgAppApiCartVot.POST("/cartlvotecartlvoteoptiopdetilinfoinquiryinfoinquiry", cartVotOptoDtlsInfoInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse) // VTG-03-004 카르텔 투표 선택지 상세 정보 조회
		rgAppApiCartVot.POST("/membercartlvoteoptiopchoicereg", mmbCartVotOptoChoRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                     // VTG-03-005 회원 카르텔 투표 선택지 선택 등록
		rgAppApiCartVot.POST("/cartlvotecommentreg", cartVotComentRegReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                    // VTG-03-006 카르텔 투표 댓글 등록
		rgAppApiCartVot.POST("/cartlvotecommentchange", cartVotComentChgReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                 // VTG-03-007 카르텔 투표 댓글 수정
		rgAppApiCartVot.POST("/cartlvotecommentdelete", cartVotComentDelReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                                 // VTG-03-008 카르텔 투표 댓글 삭제
		rgAppApiCartVot.POST("/cartlvotecommentdeclaration", cartVotComentDclReq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                            // VTG-03-009 카르텔 투표 댓글 신고
		rgAppApiCartVot.POST("/cartlvotememberlistsortmenuinquiry", cartVotMmbListSrtMenuInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                // VTG-03-010 카르텔 투표 회원 목록 정렬 메뉴 조회
		rgAppApiCartVot.POST("/usrcartlvoteboarddetilinquiry", usrCartVotBrdDtlsInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                         // VTG-03-011 사용자 카르텔 투표 게시판 상세 조회
		rgAppApiCartVot.POST("/cartlvotecommentlistinquiry", cartVotComentListInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                           // VTG-03-012 카르텔 투표 댓글 목록 조회
		rgAppApiCartVot.POST("/cartlvotecommentinfoinquiry", cartVotComentInfoInq, MakeDMapWithRefreshCartMmbGrd, MakeResponse)                           // VTG-03-013	카르텔 투표 댓글 정보 조회
	}

	// 테스트용
	// rgAppApiTest := r.Group("/test")
	// {
	// rgAppApiTest.POST("/pointchargprocess", PintChagProc) // 포인트 충전 처리
	// rgAppApiTest.POST("/creditcardpaymentcclrequest", CrdtcrdPmtCanReq) // 신용카드 결제 취소
	//	rgAppApiTest.POST("/testappsessiontoken", TestAppSessTknCreReq) // 테스트용 앱 세션 토큰 요청
	//	//rgAppApiTest.POST("/pushsend", PushTest)                        // 푸시테스트
	//	//rgAppApiTest.POST("/newpushsend", PushModuleTest)               // 푸시테스트
	//	//rgAppApiTest.POST("/bizwalletcreation", BizWltCreReq)           // 업무 지갑 생성
	//	//rgAppApiTest.POST("/eventinquiry", EvntInq)                   // 이벤트 조회
	//	//rgAppApiTest.POST("/eventprocessrequest", EvntProcReq)        // 이벤트 처리
	//	//rgAppApiTest.POST("/eventvoteprocessrequest", EvntVotProcReq) // 투표 이벤트 처리
	// }
}

// GetMmbInfo : 회원 정보 조회
func GetMmbInfo(db *gorm.DB, pTokenMmbRegID string, pMmbNo string, pMmbInfo *bmlmafiamem.MmbInfo) (bool, string, string) {

	// 회원상태코드 : 가입완료
	dMmbInfo := db.Select(`
					mi.mmb_reg_id,
					mi.mmb_st_cd,
					cc1.com_cd_nm as mmb_st_nm,
					mi.mmb_no,
					mi.nick,
					mi.st_msg,
					mi.korn_nm,
					mi.eng_nm,
					mi.domfgr_dv_cd,
					mi.birthdt,
					mi.gndr_cd,
					cc2.com_cd_nm as gndr_nm,
					mi.eml,
					mi.cphone_cnty_no,
					mi.cphone_no,
					mi.ci,
					mi.pin_no,
					mi.mmb_grd_cd,
					cc3.com_cd_nm as mmb_grd_nm,
					mi.prof_nft_crd_reg_id,
					mi.act_info_rlse_yn,
					mi.ntrydt,
					mi.wtddt,
					mi.inactdt,
					mi.gogl_otimp_ky,
					mi.chg_gogl_otimp_ky,
					mi.cphone_sef_cert_yn,
					mi.cphone_sef_certdt,
					mi.lgn_err_tcnt,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn
				`)
	dMmbInfo = dMmbInfo.Table(`(SELECT
					mmb_reg_id,
					mmb_st_cd,
					mmb_no,
					nick,
					st_msg,
					korn_nm,
					eng_nm,
					domfgr_dv_cd,
					birthdt,
					gndr_cd,
					eml,
					cphone_cnty_no,
					cphone_no,
					ci,
					pin_no,
					mmb_grd_cd,
					prof_nft_crd_reg_id,
					act_info_rlse_yn,
					ntrydt,
					wtddt,
					inactdt,
					gogl_otimp_ky,
					chg_gogl_otimp_ky,
					cphone_sef_cert_yn,
					cphone_sef_certdt,
					lgn_err_tcnt,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn
		FROM mmb_info
		WHERE mmb_reg_id = ?
		AND mmb_st_cd = 'MB00500005') mi`, pTokenMmbRegID)
	dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
	dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
	dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")
	dMmbInfo = dMmbInfo.Where("mi.mmb_no = ?", pMmbNo)

	// 회원 정보 검색
	if err := dMmbInfo.Find(&pMmbInfo).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "GetMmbInfo-->mmbInfo", err.Error(), bcncommon.E000100001, bcncommon.E000100001Msg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if len(pMmbInfo.MmbRegId) == 0 {
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

func returnValidatorError(c *gin.Context, errCd, errMsg string) {
	// 정상 회신
	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
	})
	c.Abort()
}

// TValidator : T토큰 미들웨어
func TValidator() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			db            *gorm.DB
			mmbInfo       bmlmafiamem.MmbInfo
			errCd, errMsg string
		)
		mmbInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)
		mmbInfo.ReqPathTail = utility.GetTail(c.FullPath(), "/")

		db = c.MustGet(bcnmafiacommon.CtxKyDB).(*gorm.DB)

		srvrTime, timeErr := utility.GetSrvrTime(db)
		if len(timeErr) > 0 {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogError, "TValidator()-->timeErr", timeErr)
			ResetDb(c)
			return
		}

		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "TValidator()-->srvrTime", srvrTime)

		if len(c.Request.Header.Get(bcncommon.HeaderA)) == 0 {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "TValidator()-->HeaderA", "헤더 토큰 정보 없음")
			returnValidatorError(c, bcncommon.E000100015, bcncommon.E000100015Msg)
			return
		}

		if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], utility.TokenTypeT) != 0 {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "TValidator()-->HeaderA", "헤더 토큰 : "+c.Request.Header.Get(bcncommon.HeaderA)[:1])
			returnValidatorError(c, bcncommon.E000100015, bcncommon.E000100015Msg)
			return
		}

		tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errCd", errCd)
		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)

		if !tokenCheck {
			switch errCd {
			case bcncommon.E000100002, // 인증만료
				bcncommon.E000100014: // redis 에 토큰이 없는 경우 멀티브라우저인 경우 다른 탭에서 로그아웃으로 삭제된 경우 이므로, 토큰만료로 처리
				c.AbortWithStatusJSON(http.StatusUnauthorized, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
			case bcncommon.E000100059, // 유효하지 않은 토큰 - 접속구분코드 누락
				bcncommon.E000100061, // 유효하지 않은 토큰 - 회원번호 누락
				bcncommon.E000100062, // 유효하지 않은 토큰 - 회원등록아이디 누락
				bcncommon.E000100063, // 유효하지 않은 토큰 - udid 누락
				bcncommon.E000100065: // 회원조회 실패
				c.AbortWithStatusJSON(http.StatusBadRequest, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
			case bcncommon.E000100012, // 레디스에서 가져온 토큰 내에 토큰정보가 없는 경우 - 토큰발급시의 오류
				bcncommon.E000100015, // redis 토큰 가져오기 오류
				bcncommon.E000100018, // 복호화 후 값이 없음 - 암호화가 규약대로 안되었거나 하는 등의 오류
				bcncommon.E000100052, // 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
				bcncommon.E000100053, // 복호화된 토큰의 파싱 오류
				bcncommon.E000100004, // 토큰만료 검사 및 처리시 현재시간 오류
				bcncommon.E000100013, // 토큰키복호화 오류
				bcncommon.E000100016, // redis 토큰 가져오기 오류
				bcncommon.E000100019, // 보안토큰의 만료시간 오류
				bcncommon.E000100054, // 토큰 발행시간 처리 오류
				bcncommon.E000100055, // 만료시간 계산 오류
				bcncommon.E000100056, // 만료시간 변환 오류
				bcncommon.E000100064: // 회원조회시 오류
				c.AbortWithStatusJSON(http.StatusInternalServerError, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
			case bcncommon.E000100017,
				bcncommon.E000100057,
				bcncommon.E000100005,
				bcncommon.E000100006,
				bcncommon.E000100058:
				// 토큰만료시간내일 경우 만료시간 연장의 오류는 정상처리 - 다음 요청에서 연장될 것임
			default:
				returnValidatorError(c, errCd, errMsg)
			}

			return
		}

		// 접속구분코드
		mmbInfo.CntnDvCd = tokenInfo.TokenCntnDvCd
		mmbInfo.MbleOsCd = tokenInfo.TokenMbleOsCd

		c.Set("tokenInfo", tokenInfo)
		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", c.MustGet("tokenInfo"))

		mmbInfo.ReqId = requestid.Get(c)

		c.Set("mmbInfo", mmbInfo)
		c.Next()
	}
}

// Validator : 세션토큰 및 회원정보 확인하는 미들웨어
func Validator() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			db            *gorm.DB
			mmbInfo       bmlmafiamem.MmbInfo
			errCd, errMsg string
		)
		mmbInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)
		mmbInfo.ReqPathTail = utility.GetTail(c.FullPath(), "/")

		db = c.MustGet(bcnmafiacommon.CtxKyDB).(*gorm.DB)

		srvrTime, timeErr := utility.GetSrvrTime(db)
		if len(timeErr) > 0 {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogError, "Validator()-->timeErr", timeErr)
			ResetDb(c)
			return
		}

		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Validator()-->srvrTime", srvrTime)

		if len(c.Request.Header.Get(bcncommon.HeaderA)) == 0 {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Validator()-->HeaderA", "헤더 토큰 정보 없음")
			returnValidatorError(c, bcncommon.E000100015, bcncommon.E000100015Msg)
			return
		}

		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Validator()->c.Request.Header.Get(bcncommon.HeaderA)[:1]", c.Request.Header.Get(bcncommon.HeaderA)[:1])

		// p 토큰 : 로그인 토큰으로 토큰 복호화 가능, 회원 정보 조회
		// b 토큰 : 비로그인 토큰으로 토큰 복호화 가능, 회원정보 조회 불가
		if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], utility.TokenTypeP) == 0 {
			var (
				tokenCheck, resultFlag bool
				tokenInfo              bmlmafiacommon.WebAppTokenInfo
			)
			tokenInfo, tokenCheck, errCd, errMsg = utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errCd", errCd)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)

			if !tokenCheck {
				switch errCd {
				case bcncommon.E000100002, // 인증만료
					bcncommon.E000100014: // redis 에 토큰이 없는 경우 멀티브라우저인 경우 다른 탭에서 로그아웃으로 삭제된 경우 이므로, 토큰만료로 처리
					c.AbortWithStatusJSON(http.StatusUnauthorized, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100059, // 유효하지 않은 토큰 - 접속구분코드 누락
					bcncommon.E000100061, // 유효하지 않은 토큰 - 회원번호 누락
					bcncommon.E000100062, // 유효하지 않은 토큰 - 회원등록아이디 누락
					bcncommon.E000100063, // 유효하지 않은 토큰 - udid 누락
					bcncommon.E000100065: // 회원조회 실패
					c.AbortWithStatusJSON(http.StatusBadRequest, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100012, // 레디스에서 가져온 토큰 내에 토큰정보가 없는 경우 - 토큰발급시의 오류
					bcncommon.E000100015, // redis 토큰 가져오기 오류
					bcncommon.E000100018, // 복호화 후 값이 없음 - 암호화가 규약대로 안되었거나 하는 등의 오류
					bcncommon.E000100052, // 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
					bcncommon.E000100053, // 복호화된 토큰의 파싱 오류
					bcncommon.E000100004, // 토큰만료 검사 및 처리시 현재시간 오류
					bcncommon.E000100013, // 토큰키복호화 오류
					bcncommon.E000100016, // redis 토큰 가져오기 오류
					bcncommon.E000100019, // 보안토큰의 만료시간 오류
					bcncommon.E000100054, // 토큰 발행시간 처리 오류
					bcncommon.E000100055, // 만료시간 계산 오류
					bcncommon.E000100056, // 만료시간 변환 오류
					bcncommon.E000100064: // 회원조회시 오류
					c.AbortWithStatusJSON(http.StatusInternalServerError, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100017,
					bcncommon.E000100057,
					bcncommon.E000100005,
					bcncommon.E000100006,
					bcncommon.E000100058:
					// 토큰만료시간내일 경우 만료시간 연장의 오류는 정상처리 - 다음 요청에서 연장될 것임
				default:
					returnValidatorError(c, errCd, errMsg)
				}

				return
			}

			// c.Request.Body 복사
			ByteBody, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(ByteBody))

			type D struct {
				MemberNumber string `json:"member_number"`
				CartNo       string `json:"cartl_number"`
			}

			type WrapedD struct {
				D D `json:"d"`
			}

			var wrapedD WrapedD
			err := json.Unmarshal(ByteBody, &wrapedD)
			if err != nil {
				utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Validator()-->Unmarshal", err.Error())
				returnValidatorError(c, bcncommon.E000100001, bcncommon.E000100001Msg)
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}
			// 인가를 위해서는 요청정보에 회원번호가 있어야만 함.
			if len(wrapedD.D.MemberNumber) < 1 {
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}

			// 회원 정보 조회
			resultFlag, errCd, errMsg = GetMmbInfo(db, tokenInfo.TokenMmbRegID, wrapedD.D.MemberNumber, &mmbInfo)
			if !resultFlag {
				// TODO 보안 오류 - 메일로 받아야할 보안이슈 : 토큰의 회원과 요청정보의 회원이 다름. 이는 의도적으로 해킹시도가 있어야만 발생함.
				utility.PrintLog(mmbInfo, bcncommon.SystemLogError, "Validator()-->[CRITICAL] This token does not belong to the member.", "resultFlag", resultFlag, "errCd", errCd, "errMsg", errMsg, "mmbInfo", mmbInfo)
				returnValidatorError(c, errCd, errMsg)
				return
			}

			// 로그인오류횟수 한도초과시 오류
			if mmbInfo.LgnErrTcnt.Int64 > 4 {
				returnValidatorError(c, bcncommon.E000100027, bcncommon.E000100027Msg)
				return
			}

			// GetMmbInfo 조회 후 없어진 세션토큰 채우기
			mmbInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)
			// 접속구분코드
			mmbInfo.CntnDvCd = tokenInfo.TokenCntnDvCd
			mmbInfo.MbleOsCd = tokenInfo.TokenMbleOsCd

			c.Set("tokenInfo", tokenInfo)

		} else if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], utility.TokenTypeB) == 0 {
			tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errCd", errCd)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)

			if !tokenCheck {
				switch errCd {
				case bcncommon.E000100002, // 인증만료
					bcncommon.E000100014: // redis 에 토큰이 없는 경우 멀티브라우저인 경우 다른 탭에서 로그아웃으로 삭제된 경우 이므로, 토큰만료로 처리
					c.AbortWithStatusJSON(http.StatusUnauthorized, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100059, // 유효하지 않은 토큰 - 접속구분코드 누락
					bcncommon.E000100061, // 유효하지 않은 토큰 - 회원번호 누락
					bcncommon.E000100062, // 유효하지 않은 토큰 - 회원등록아이디 누락
					bcncommon.E000100063, // 유효하지 않은 토큰 - udid 누락
					bcncommon.E000100065: // 회원조회 실패
					c.AbortWithStatusJSON(http.StatusBadRequest, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100012, // 레디스에서 가져온 토큰 내에 토큰정보가 없는 경우 - 토큰발급시의 오류
					bcncommon.E000100015, // redis 토큰 가져오기 오류
					bcncommon.E000100018, // 복호화 후 값이 없음 - 암호화가 규약대로 안되었거나 하는 등의 오류
					bcncommon.E000100052, // 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
					bcncommon.E000100053, // 복호화된 토큰의 파싱 오류
					bcncommon.E000100004, // 토큰만료 검사 및 처리시 현재시간 오류
					bcncommon.E000100013, // 토큰키복호화 오류
					bcncommon.E000100016, // redis 토큰 가져오기 오류
					bcncommon.E000100019, // 보안토큰의 만료시간 오류
					bcncommon.E000100054, // 토큰 발행시간 처리 오류
					bcncommon.E000100055, // 만료시간 계산 오류
					bcncommon.E000100056, // 만료시간 변환 오류
					bcncommon.E000100064: // 회원조회시 오류
					c.AbortWithStatusJSON(http.StatusInternalServerError, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100017,
					bcncommon.E000100057,
					bcncommon.E000100005,
					bcncommon.E000100006,
					bcncommon.E000100058:
					// 토큰만료시간내일 경우 만료시간 연장의 오류는 정상처리 - 다음 요청에서 연장될 것임
				default:
					returnValidatorError(c, errCd, errMsg)
				}

				return
			}

			// 요청정보에 회원번호가 있는 경우 토큰이 b토큰일 수 없기 때문에 인가되지 않은 토큰으로 처리해야 함

			// c.Request.Body 복사
			ByteBody, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(ByteBody))

			type D struct {
				MemberNumber string `json:"member_number"`
				CartNo       string `json:"cartl_number"`
			}

			type WrapedD struct {
				D D `json:"d"`
			}

			var wrapedD WrapedD
			err := json.Unmarshal(ByteBody, &wrapedD)
			if err != nil {
				utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Validator()-->Unmarshal", err.Error())
				returnValidatorError(c, bcncommon.E000100001, bcncommon.E000100001Msg)
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}
			// 요청정보에 회원번호가 있다는 것은 인가를 받아야만 사용할 수 있는 API 임
			if len(wrapedD.D.MemberNumber) > 0 {
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}

			// 접속구분코드
			mmbInfo.CntnDvCd = tokenInfo.TokenCntnDvCd
			mmbInfo.MbleOsCd = tokenInfo.TokenMbleOsCd
			mmbInfo.MmbRegId = ""
			mmbInfo.MmbNo = ""

			// 토큰의 회원정보 제거
			tokenInfo.TokenMmbSocCertCd = ""
			tokenInfo.TokenMmbNo = ""
			tokenInfo.TokenMmbRegID = ""
			tokenInfo.TokenMmbStCd = ""
			tokenInfo.TokenCphoneNo = ""

			c.Set("tokenInfo", tokenInfo)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", c.MustGet("tokenInfo"))

		} else {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogError, "Validator()-->HeaderA", "헤더 토큰 기타 오류")
			returnValidatorError(c, bcncommon.E000100001, bcncommon.E000100001Msg)
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}

		mmbInfo.ReqId = requestid.Get(c)
		c.Set("mmbInfo", mmbInfo)
		c.Next()
	}
}

// GetValidator : 세션토큰 및 회원정보 확인하는 미들웨어
func GetValidator() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			db            *gorm.DB
			mmbInfo       bmlmafiamem.MmbInfo
			errCd, errMsg string
		)
		mmbInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)
		mmbInfo.ReqPathTail = utility.GetTail(c.FullPath(), "/")

		db = c.MustGet(bcnmafiacommon.CtxKyDB).(*gorm.DB)

		srvrTime, timeErr := utility.GetSrvrTime(db)
		if len(timeErr) > 0 {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogError, "Validator()-->timeErr", timeErr)
			ResetDb(c)
			return
		}

		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Validator()-->srvrTime", srvrTime)

		if len(c.Request.Header.Get(bcncommon.HeaderA)) == 0 {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Validator()-->HeaderA", "헤더 토큰 정보 없음")
			returnValidatorError(c, bcncommon.E000100015, bcncommon.E000100015Msg)
			return
		}

		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Validator()->c.Request.Header.Get(bcncommon.HeaderA)[:1]", c.Request.Header.Get(bcncommon.HeaderA)[:1])

		// p 토큰 : 로그인 토큰으로 토큰 복호화 가능, 회원 정보 조회
		// b 토큰 : 비로그인 토큰으로 토큰 복호화 가능, 회원정보 조회 불가
		if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], utility.TokenTypeP) == 0 {
			var (
				tokenCheck, resultFlag bool
				tokenInfo              bmlmafiacommon.WebAppTokenInfo
				mmb                    bmlmafiacommon.QueryBindMmb
			)
			tokenInfo, tokenCheck, errCd, errMsg = utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errCd", errCd)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)

			if !tokenCheck {
				switch errCd {
				case bcncommon.E000100002, // 인증만료
					bcncommon.E000100014: // redis 에 토큰이 없는 경우 멀티브라우저인 경우 다른 탭에서 로그아웃으로 삭제된 경우 이므로, 토큰만료로 처리
					c.AbortWithStatusJSON(http.StatusUnauthorized, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100059, // 유효하지 않은 토큰 - 접속구분코드 누락
					bcncommon.E000100061, // 유효하지 않은 토큰 - 회원번호 누락
					bcncommon.E000100062, // 유효하지 않은 토큰 - 회원등록아이디 누락
					bcncommon.E000100063, // 유효하지 않은 토큰 - udid 누락
					bcncommon.E000100065: // 회원조회 실패
					c.AbortWithStatusJSON(http.StatusBadRequest, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100012, // 레디스에서 가져온 토큰 내에 토큰정보가 없는 경우 - 토큰발급시의 오류
					bcncommon.E000100015, // redis 토큰 가져오기 오류
					bcncommon.E000100018, // 복호화 후 값이 없음 - 암호화가 규약대로 안되었거나 하는 등의 오류
					bcncommon.E000100052, // 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
					bcncommon.E000100053, // 복호화된 토큰의 파싱 오류
					bcncommon.E000100004, // 토큰만료 검사 및 처리시 현재시간 오류
					bcncommon.E000100013, // 토큰키복호화 오류
					bcncommon.E000100016, // redis 토큰 가져오기 오류
					bcncommon.E000100019, // 보안토큰의 만료시간 오류
					bcncommon.E000100054, // 토큰 발행시간 처리 오류
					bcncommon.E000100055, // 만료시간 계산 오류
					bcncommon.E000100056, // 만료시간 변환 오류
					bcncommon.E000100064: // 회원조회시 오류
					c.AbortWithStatusJSON(http.StatusInternalServerError, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100017,
					bcncommon.E000100057,
					bcncommon.E000100005,
					bcncommon.E000100006,
					bcncommon.E000100058:
					// 토큰만료시간내일 경우 만료시간 연장의 오류는 정상처리 - 다음 요청에서 연장될 것임
				default:
					returnValidatorError(c, errCd, errMsg)
				}

				return
			}

			// 요청 파라미터를 구조체에 매핑
			if err := c.ShouldBindQuery(&mmb); err != nil {
				c.JSON(400, gin.H{
					"error": err.Error(),
				})
				return
			}
			// 인가를 위해서는 요청정보에 회원번호가 있어야만 함.
			if len(mmb.MmbNo) < 1 {
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}

			// 회원 정보 조회
			resultFlag, errCd, errMsg = GetMmbInfo(db, tokenInfo.TokenMmbRegID, mmb.MmbNo, &mmbInfo)
			if !resultFlag {
				// TODO 보안 오류 - 메일로 받아야할 보안이슈 : 토큰의 회원과 요청정보의 회원이 다름. 이는 의도적으로 해킹시도가 있어야만 발생함.
				utility.PrintLog(mmbInfo, bcncommon.SystemLogError, "Validator()-->GetMmbInfo", "resultFlag", resultFlag, "errCd", errCd, "errMsg", errMsg, "mmbInfo", mmbInfo)
				returnValidatorError(c, errCd, errMsg)
				return
			}

			// 로그인오류횟수 한도초과시 오류
			if mmbInfo.LgnErrTcnt.Int64 > 4 {
				returnValidatorError(c, bcncommon.E000100027, bcncommon.E000100027Msg)
				return
			}

			// GetMmbInfo 조회 후 없어진 세션토큰 채우기
			mmbInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)
			// 접속구분코드
			mmbInfo.CntnDvCd = tokenInfo.TokenCntnDvCd
			mmbInfo.MbleOsCd = tokenInfo.TokenMbleOsCd

			c.Set("tokenInfo", tokenInfo)

		} else if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], utility.TokenTypeB) == 0 {
			tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errCd", errCd)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)

			if !tokenCheck {
				switch errCd {
				case bcncommon.E000100002, // 인증만료
					bcncommon.E000100014: // redis 에 토큰이 없는 경우 멀티브라우저인 경우 다른 탭에서 로그아웃으로 삭제된 경우 이므로, 토큰만료로 처리
					c.AbortWithStatusJSON(http.StatusUnauthorized, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100059, // 유효하지 않은 토큰 - 접속구분코드 누락
					bcncommon.E000100061, // 유효하지 않은 토큰 - 회원번호 누락
					bcncommon.E000100062, // 유효하지 않은 토큰 - 회원등록아이디 누락
					bcncommon.E000100063, // 유효하지 않은 토큰 - udid 누락
					bcncommon.E000100065: // 회원조회 실패
					c.AbortWithStatusJSON(http.StatusBadRequest, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100012, // 레디스에서 가져온 토큰 내에 토큰정보가 없는 경우 - 토큰발급시의 오류
					bcncommon.E000100015, // redis 토큰 가져오기 오류
					bcncommon.E000100018, // 복호화 후 값이 없음 - 암호화가 규약대로 안되었거나 하는 등의 오류
					bcncommon.E000100052, // 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
					bcncommon.E000100053, // 복호화된 토큰의 파싱 오류
					bcncommon.E000100004, // 토큰만료 검사 및 처리시 현재시간 오류
					bcncommon.E000100013, // 토큰키복호화 오류
					bcncommon.E000100016, // redis 토큰 가져오기 오류
					bcncommon.E000100019, // 보안토큰의 만료시간 오류
					bcncommon.E000100054, // 토큰 발행시간 처리 오류
					bcncommon.E000100055, // 만료시간 계산 오류
					bcncommon.E000100056, // 만료시간 변환 오류
					bcncommon.E000100064: // 회원조회시 오류
					c.AbortWithStatusJSON(http.StatusInternalServerError, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100017,
					bcncommon.E000100057,
					bcncommon.E000100005,
					bcncommon.E000100006,
					bcncommon.E000100058:
					// 토큰만료시간내일 경우 만료시간 연장의 오류는 정상처리 - 다음 요청에서 연장될 것임
				default:
					returnValidatorError(c, errCd, errMsg)
				}

				return
			}

			// 요청정보에 회원번호가 있는 경우 토큰이 b토큰일 수 없기 때문에 인가되지 않은 토큰으로 처리해야 함
			var mmb bmlmafiacommon.QueryBindMmb

			// 요청 파라미터를 구조체에 매핑
			if err := c.ShouldBindQuery(&mmb); err != nil {
				c.JSON(400, gin.H{
					"error": err.Error(),
				})
				return
			}
			if len(mmb.MmbNo) > 0 {
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}

			// 접속구분코드
			mmbInfo.CntnDvCd = tokenInfo.TokenCntnDvCd
			mmbInfo.MbleOsCd = tokenInfo.TokenMbleOsCd
			mmbInfo.MmbRegId = ""
			mmbInfo.MmbNo = ""

			// 토큰의 회원정보 제거
			tokenInfo.TokenMmbSocCertCd = ""
			tokenInfo.TokenMmbNo = ""
			tokenInfo.TokenMmbRegID = ""
			tokenInfo.TokenMmbStCd = ""
			tokenInfo.TokenCphoneNo = ""

			c.Set("tokenInfo", tokenInfo)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", c.MustGet("tokenInfo"))

		} else {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogError, "Validator()-->HeaderA", "헤더 토큰 기타 오류")
			returnValidatorError(c, bcncommon.E000100001, bcncommon.E000100001Msg)
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}

		mmbInfo.ReqId = requestid.Get(c)
		c.Set("mmbInfo", mmbInfo)
		c.Next()
	}
}

// FileValidator : 파일용 세션토큰 및 회원정보 확인하는 미들웨어
func FileValidator() gin.HandlerFunc {
	return func(c *gin.Context) {
		var mmbInfo bmlmafiamem.MmbInfo
		mmbInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)
		mmbInfo.ReqPathTail = utility.GetTail(c.FullPath(), "/")

		db := c.MustGet(bcnmafiacommon.CtxKyDB).(*gorm.DB)

		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Validator()->c.Request.Header.Get(bcncommon.HeaderA)[:1]", c.Request.Header.Get(bcncommon.HeaderA)[:1])

		// p 토큰 : 로그인 토큰으로 토큰 복호화 가능, 회원 정보 조회
		// b 토큰 : 비로그인 토큰으로 토큰 복호화 가능, 회원정보 조회 불가
		if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], utility.TokenTypeP) == 0 {
			tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errCd", errCd)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)

			if !tokenCheck {
				switch errCd {
				case bcncommon.E000100002, // 인증만료
					bcncommon.E000100014: // redis 에 토큰이 없는 경우 멀티브라우저인 경우 다른 탭에서 로그아웃으로 삭제된 경우 이므로, 토큰만료로 처리
					c.AbortWithStatusJSON(http.StatusUnauthorized, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100059, // 유효하지 않은 토큰 - 접속구분코드 누락
					bcncommon.E000100061, // 유효하지 않은 토큰 - 회원번호 누락
					bcncommon.E000100062, // 유효하지 않은 토큰 - 회원등록아이디 누락
					bcncommon.E000100063, // 유효하지 않은 토큰 - udid 누락
					bcncommon.E000100065: // 회원조회 실패
					c.AbortWithStatusJSON(http.StatusBadRequest, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100012, // 레디스에서 가져온 토큰 내에 토큰정보가 없는 경우 - 토큰발급시의 오류
					bcncommon.E000100015, // redis 토큰 가져오기 오류
					bcncommon.E000100018, // 복호화 후 값이 없음 - 암호화가 규약대로 안되었거나 하는 등의 오류
					bcncommon.E000100052, // 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
					bcncommon.E000100053, // 복호화된 토큰의 파싱 오류
					bcncommon.E000100004, // 토큰만료 검사 및 처리시 현재시간 오류
					bcncommon.E000100013, // 토큰키복호화 오류
					bcncommon.E000100016, // redis 토큰 가져오기 오류
					bcncommon.E000100019, // 보안토큰의 만료시간 오류
					bcncommon.E000100054, // 토큰 발행시간 처리 오류
					bcncommon.E000100055, // 만료시간 계산 오류
					bcncommon.E000100056, // 만료시간 변환 오류
					bcncommon.E000100064: // 회원조회시 오류
					c.AbortWithStatusJSON(http.StatusInternalServerError, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100017,
					bcncommon.E000100057,
					bcncommon.E000100005,
					bcncommon.E000100006,
					bcncommon.E000100058:
					// 토큰만료시간내일 경우 만료시간 연장의 오류는 정상처리 - 다음 요청에서 연장될 것임
				default:
					returnValidatorError(c, errCd, errMsg)
				}

				return
			}

			// 인가를 위해서는 요청정보에 회원번호가 있어야만 함.
			if len(c.PostForm("member_number")) < 1 {
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}

			// 회원 정보 조회
			resultFlag, errCd, errMsg := GetMmbInfo(db, tokenInfo.TokenMmbRegID, c.PostForm("member_number"), &mmbInfo)
			if !resultFlag {
				// TODO 보안 오류 - 메일로 받아야할 보안이슈 : 토큰의 회원과 요청정보의 회원이 다름. 이는 의도적으로 해킹시도가 있어야만 발생함.
				utility.PrintLog(mmbInfo, bcncommon.SystemLogError, "Validator()-->[CRITICAL] This token does not belong to the member.", "resultFlag", resultFlag, "errCd", errCd, "errMsg", errMsg, "mmbInfo", mmbInfo)
				returnValidatorError(c, errCd, errMsg)
				return
			}

			// 로그인오류횟수 한도초과시 오류
			if mmbInfo.LgnErrTcnt.Int64 > 4 {
				returnValidatorError(c, bcncommon.E000100027, bcncommon.E000100027Msg)
				return
			}

			// GetMmbInfo 조회 후 없어진 세션토큰 채우기
			mmbInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

			// 접속구분코드
			mmbInfo.CntnDvCd = tokenInfo.TokenCntnDvCd
			mmbInfo.MbleOsCd = tokenInfo.TokenMbleOsCd

			c.Set("tokenInfo", tokenInfo)

		} else if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], utility.TokenTypeB) == 0 {
			tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errCd", errCd)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)

			if !tokenCheck {
				switch errCd {
				case bcncommon.E000100002, // 인증만료
					bcncommon.E000100014: // redis 에 토큰이 없는 경우 멀티브라우저인 경우 다른 탭에서 로그아웃으로 삭제된 경우 이므로, 토큰만료로 처리
					c.AbortWithStatusJSON(http.StatusUnauthorized, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100059, // 유효하지 않은 토큰 - 접속구분코드 누락
					bcncommon.E000100061, // 유효하지 않은 토큰 - 회원번호 누락
					bcncommon.E000100062, // 유효하지 않은 토큰 - 회원등록아이디 누락
					bcncommon.E000100063, // 유효하지 않은 토큰 - udid 누락
					bcncommon.E000100065: // 회원조회 실패
					c.AbortWithStatusJSON(http.StatusBadRequest, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100012, // 레디스에서 가져온 토큰 내에 토큰정보가 없는 경우 - 토큰발급시의 오류
					bcncommon.E000100015, // redis 토큰 가져오기 오류
					bcncommon.E000100018, // 복호화 후 값이 없음 - 암호화가 규약대로 안되었거나 하는 등의 오류
					bcncommon.E000100052, // 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
					bcncommon.E000100053, // 복호화된 토큰의 파싱 오류
					bcncommon.E000100004, // 토큰만료 검사 및 처리시 현재시간 오류
					bcncommon.E000100013, // 토큰키복호화 오류
					bcncommon.E000100016, // redis 토큰 가져오기 오류
					bcncommon.E000100019, // 보안토큰의 만료시간 오류
					bcncommon.E000100054, // 토큰 발행시간 처리 오류
					bcncommon.E000100055, // 만료시간 계산 오류
					bcncommon.E000100056, // 만료시간 변환 오류
					bcncommon.E000100064: // 회원조회시 오류
					c.AbortWithStatusJSON(http.StatusInternalServerError, utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, ""))
				case bcncommon.E000100017,
					bcncommon.E000100057,
					bcncommon.E000100005,
					bcncommon.E000100006,
					bcncommon.E000100058:
					// 토큰만료시간내일 경우 만료시간 연장의 오류는 정상처리 - 다음 요청에서 연장될 것임
				default:
					returnValidatorError(c, errCd, errMsg)
				}

				return
			}

			// 요청정보에 회원번호가 있는 경우 토큰이 b토큰일 수 없기 때문에 인가되지 않은 토큰으로 처리해야 함
			// 요청정보에 회원번호가 있다는 것은 인가를 받아야만 사용할 수 있는 API 임
			if len(c.PostForm("member_number")) > 0 {
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}

			// 접속구분코드
			mmbInfo.CntnDvCd = tokenInfo.TokenCntnDvCd
			mmbInfo.MmbRegId = ""
			mmbInfo.MmbNo = ""

			// 토큰의 회원정보 제거
			tokenInfo.TokenMmbSocCertCd = ""
			tokenInfo.TokenMmbNo = ""
			tokenInfo.TokenMmbRegID = ""
			tokenInfo.TokenMmbStCd = ""
			tokenInfo.TokenCphoneNo = ""

			c.Set("tokenInfo", tokenInfo)

		} else if len(c.Request.Header.Get(bcncommon.HeaderA)) == 0 {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Validator()-->HeaderA", "토큰이 유효하지 않습니다. 토큰 누락.")
			returnValidatorError(c, bcncommon.E000100015, bcncommon.E000100015Msg)
			return
		} else {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogError, "Validator()-->HeaderA", "토큰이 유효하지 않습니다. 토큰 확인이 안되는 오류.")
			returnValidatorError(c, bcncommon.E000100001, bcncommon.E000100001Msg)
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}

		mmbInfo.ReqId = requestid.Get(c)
		c.Set("mmbInfo", mmbInfo)
		c.Next()
	}
}

func setCookieMiddleware(c *gin.Context) {
	c.SetSameSite(http.SameSiteNoneMode)
	c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
	c.Header("Access-Control-Allow-Credentials", "true") // 해당 응답을 받은 클라이언트가 쿠키에 접근할 수 있도록 true 로 허용
	c.Header("Access-Control-Allow-Methods", "POST")
	c.Header("Access-Control-Allow-Headers", "a,v")
}
