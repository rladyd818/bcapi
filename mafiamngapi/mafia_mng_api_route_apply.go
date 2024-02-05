package mafiamngapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-contrib/requestid"

	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"

	"bcapi/lib/utility"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 패키지 로드시 초기화
func init() {

}

// MafiaMngAPIApplyRoutes : app api applies router to the gin Engine
func MafiaMngAPIApplyRoutes(r *gin.RouterGroup) {

	var mafiaMiddleware utility.RequestInfo

	// API Alive Check
	rgAliveApib := r.Group("/alive")
	{
		rgAliveApib.GET("/check/:token", func(c *gin.Context) {
			pToken := c.Param("token")
			if strings.Compare(pToken, "01rxMzNoOh93IXClzLEZR9R9PNDcVexK9sfqML4OvA01") == 0 {
				c.AbortWithStatus(200)
				return
			} else {
				utility.NewEnc(nil, bcncommon.SystemLogError).Loggingf("[400] /alive/check", "pToken", pToken)
				c.AbortWithStatus(400)
				return
			}
		})
	}

	// 로그인
	rgMngApiLg := r.Group("/lg").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgMngApiLg.POST("/adminlogin", AdmnLgnReq) // W-MNG-LGI-01-001	로그인
	}

	// 로그아웃
	rgMngApiLgn := r.Group("/lgn").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgMngApiLgn.POST("/adminlogout", AdmnLgoutReq) // W-MNG-LGI-01-003	관리자 로그아웃 요청
	}

	// 로그인 인가
	rgMngApiAuth := r.Group("/lgn").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(TValidator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgMngApiAuth.POST("/firstadminloginpaswdchg", FstLgnPwdChgReq)    // W-MNG-LGI-01-002	최초 관리자 로그인 비밀번호 변경
		rgMngApiAuth.POST("/admingogleotpkeyinquiry", admnGoglOtimpKyInq) // W-MNG-LGI-01-004 관리자 Google OTP 키 조회
		rgMngApiAuth.POST("/adminotpcertfc", admnOtimpCert)               // W-MNG-LGI-01-005 관리자 Google OTP 인증
		rgMngApiAuth.POST("/adminloginotpcertfc", admnLgnOtimpCert)       // W-MNG-LGI-01-006 관리자 로그인 Google OTP 인증
	}

	// 공통
	rgMngApiCom := r.Group("/com").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgMngApiCom.POST("/screenbasicinfoinquiryrequest", ScrnBascInfoInqReq) // 화면 기준정보 조회 요청
		rgMngApiCom.POST("/menuinquiry", AdmnMenuListInqReq)                   // W-MNG-COM-01-003	메뉴조회
		rgMngApiCom.POST("/boardlistinquiry", brdListInqReq)                   // W-MNG-COM-01-004	게시판 목록 조회
		rgMngApiCom.POST("/smartcontractlistinquiry", SmctrtListInqReq)        // W-MNG-COM-01-005	스마트컨트랙트 목록 조회
		rgMngApiCom.POST("/cartlistinq", CartListInqReq)                       // W-MNG-COM-01-006	카르텔 목록 조회
		rgMngApiCom.POST("/cartsrchinq", CartSrchInqReq)                       // W-MNG-COM-01-008	카르텔 검색 조회
	}

	// 공통 - 파일
	rgMngApiComFile := r.Group("/com").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(FileValidator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		//rgMngApiComFile.POST("/imgupload", ImgUpldReq)        // W-MNG-COM-01-002 이미지 업로드 요청
		rgMngApiComFile.POST("/appendixfilereg", ApndFileReg) // W-MNG-COM-01-007 첨부 파일 등록
	}

	// 회원관리
	rgMngApiMem := r.Group("/mem").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgMngApiMem.POST("/membermangementlistinquiry", mmbMgntListInq)                   // W-MNG-MEM-01-001	회원 관리 목록 조회
		rgMngApiMem.POST("/membermangementlistexceldownload", mmbMgntListExlDnld)         // W-MNG-MEM-01-002	회원 관리 목록 엑셀 다운로드
		rgMngApiMem.POST("/membermangementmemberdetilinfoinquiry", mmbMgntMmbDtlsInfoInq) // W-MNG-MEM-01-003	회원 관리 회원 상세 정보 조회
		rgMngApiMem.POST("/membermangementmemberinfosave", mmbMgntMmbInfoSave)            // W-MNG-MEM-01-004	회원 관리 회원 정보 저장
		// 마피아	카드
		rgMngApiMem.POST("/membermangementunioncardlistinquiry", mmbMgntUninCrdListInq)                // W-MNG-MEM-02-001	회원 관리 유니온 카드 목록 조회
		rgMngApiMem.POST("/membermangementunioncardtransactionlistinquiry", mmbMgntUninCrdTrscListInq) // W-MNG-MEM-02-002	회원 관리 유니온 카드 거래 목록 조회
		rgMngApiMem.POST("/memberunioncardgifttransactionlistinquiry", mmbUninCrdGftTrscListInq)       // W-MNG-MEM-02-003	회원 관리 유니온 카드 선물 거래 목록 조회
		rgMngApiMem.POST("/memberunioncardstakgparticularslistinquiry", mmbUninCrdStkHistListInq)      // W-MNG-MEM-02-004	회원 관리 유니온 카드 스테이킹 이력 목록 조회
		rgMngApiMem.POST("/memberunioncardstakgrewardlistinquiry", mmbUninCrdStkRwrdListInq)           // W-MNG-MEM-02-005	회원 관리 유니온 카드 스테이킹 보상 목록 조회
		// 카르텔
		rgMngApiMem.POST("/membermangementcartllistinquiry", mmbMgntCartListInq)          // W-MNG-MEM-03-001 회원 관리 카르텔 목록 조회
		rgMngApiMem.POST("/membermangementcartldetilinfoinquiry", mmbMgntCartDtlsInfoInq) // W-MNG-MEM-03-002 회원 관리 카르텔 상세 정보 조회
		// 게시글
		rgMngApiMem.POST("/membermangementbulletinarticleslistinquiry", mmbMgntBltnatclListInq)                       // W-MNG-MEM-04-001 회원 관리 게시글 목록 조회
		rgMngApiMem.POST("/membermangementbulletinarticlesdetilinfoinquiry", mmbMgntBltnatclDtlsInfoInq)              // W-MNG-MEM-04-002 회원 관리 게시글 상세 정보 조회
		rgMngApiMem.POST("/membermangementbulletinarticlesinfosave", mmbMgntBltnatclInfoSave)                         // W-MNG-MEM-04-003 회원 관리 게시글 정보 저장
		rgMngApiMem.POST("/membermangementbulletinarticlesmoving", mmbMgntBltnatclMvg)                                // W-MNG-MEM-04-004 회원 관리 게시글 이동
		rgMngApiMem.POST("/membermangementbulletinarticlesappendixfileinquiry", mmbMgntBltnatclApndFileInq)           // W-MNG-MEM-04-005 회원 관리 게시글 첨부 파일 조회
		rgMngApiMem.POST("/membermangementbulletinarticlescommentlistinquiry", mmbMgntBltnatclComentListInq)          // W-MNG-MEM-04-006 회원 관리 게시글 댓글 목록 조회
		rgMngApiMem.POST("/membermangementbulletinarticlesvoteinfoinquiry", mmbMgntBltnatclVotInfoInq)                // W-MNG-MEM-04-007 회원 관리 게시글 투표 정보 조회
		rgMngApiMem.POST("/membermangementcartlbulletinarticlesscoreparticularsinquiry", mmbMgntCartBltnatclScorHist) // W-MNG-MEM-05-001 회원 관리 카르텔 게시글 점수 취득 이력 목록 조회
		rgMngApiMem.POST("/cartlmemberauthorityinquiry", cartMmbAuthInq)                                              // W-MNG-MEM-05-002	카르텔 회원 권한 조회
		// 지갑
		rgMngApiMem.POST("/membermangementwalletlistinquiry", mmbMgntWltListInq)                // W-MNG-MEM-06-001 회원 관리 지갑 목록 조회
		rgMngApiMem.POST("/membermangementwalletdetilinfoinquiry", mmbMgntWltDtlsInfoInq)       // W-MNG-MEM-06-002 회원 관리 지갑 상세 정보 조회
		rgMngApiMem.POST("/membermangementwallettransactionlistinquiry", mmbMgntWltTrscListInq) // W-MNG-MEM-06-003 회원 관리 지갑 거래 목록 조회
		rgMngApiMem.POST("/mmbmgntextnwdrwwltlistinq", MmbMgntExtnWdrwWltListInqReq)            // W-MNG-MEM-06-004	회원 관리 외부 출금 지갑 목록 조회

		// 친구
		rgMngApiMem.POST("/membermangementmemberfriendlistinquiry", MmbMgntMmbFrndListInqReq)               // W-MNG-MEM-07-001 회원 관리 회원 친구 목록 조회 요청
		rgMngApiMem.POST("/membermangementblokfriendlistinquiry", MmbMgntBlkFrndListInqReq)                 // W-MNG-MEM-07-002 회원 관리 차단 친구 목록 조회 요청
		rgMngApiMem.POST("/membermangementcartlfriendinvitationlistinquiry", MmbMgntCartFrndIvtnListInqReq) // W-MNG-MEM-07-003 회원 관리 카르텔 친구 초대 목록 조회 요청

		// 접속기기
		rgMngApiMem.POST("/membermangementconnmachnylistinquiry", MmbMgntCntnMchryListInqReq)          // W-MNG-MEM-08-001	회원 관리 접속 기기 목록 조회 요청
		rgMngApiMem.POST("/membermangementconnmachnydetilinfoinquiry", MmbMgntCntnMchryDtlsInfoInqReq) // W-MNG-MEM-08-002	회원 관리 접속 기기 상세 정보 조회 요청
		rgMngApiMem.POST("/membermangementconnmachnydetilinfosave", MmbMgntCntnMchryDtlsInfoSaveReq)   // W-MNG-MEM-08-003	회원 관리 접속 기기 상세 정보 저장 요청

		// 약관동의
		rgMngApiMem.POST("/membermangementstipagreelistinquiry", MmbMgntStplAgrmListInqReq) // W-MNG-MEM-09-001 회원 관리 약관 동의 목록 조회 요청

		// 법정화폐 결제수단
		rgMngApiMem.POST("/legtpmtmetdlistinq", LegtPmtMetdListInqReq)         // W-MNG-MEM-10-001	법정화폐 결제 수단 목록 조회
		rgMngApiMem.POST("/legtpmtmetddtlsinfoinq", LegtPmtMetdDtlsInfoInqReq) // W-MNG-MEM-10-002	법정화폐 결제 수단 상세 정보 조회
		rgMngApiMem.POST("/legtpmtptcllistinq", LegtPmtPtclListInqReq)         // W-MNG-MEM-10-003	법정화폐 결제 내역 목록 조회

		// 구독 플랜
		rgMngApiMem.POST("/membermangementcartlsubscrpplanlistinquiry", MmbMgntCartSscrpPlanListInqReq)        // W-MNG-MEM-11-001 회원 관리 카르텔 구독 플랜 목록 조회
		rgMngApiMem.POST("/membermangementcartlsubscrpplandetilinquiry", MmbMgntCartSscrpPlanDtlsInqReq)       // W-MNG-MEM-11-002 회원 관리 카르렡 구독 플랜 상세 조회
		rgMngApiMem.POST("/membermangementcartlsubscrpplansave", MmbMgntCartSscrpPlanSaveReq)                  // W-MNG-MEM-11-003 회원 관리 카르텔 구독 플랜 저장
		rgMngApiMem.POST("/membermangementcartlsubscrpplanpaymentparticulars", MmbMgntCartSscrpPlanPmtPtclReq) // W-MNG-MEM-11-004 회원 관리 카르텔 구독 플랜 결제 내역
		rgMngApiMem.POST("/membermangementcartlsubscrpplanpaymentinfo", MmbMgntCartSscrpPlanPmtInfoReq)        // W-MNG-MEM-11-005 회원 관리 카르텔 구독 플랜 결제 정보
		rgMngApiMem.POST("/membermangementcartlsubscrpplanchgparticulars", MmbMgntCartSscrpPlanChgPtclReq)     // W-MNG-MEM-11-006 회원 관리 카르텔 구독 플랜 변경 내역
		rgMngApiMem.POST("/membermangementcartlsubscrpplanchginfo", MmbMgntCartSscrpPlanChgInfoReq)            // W-MNG-MEM-11-007 회원 관리 카르텔 구독 플랜 변경 정보

		// 포인트
		rgMngApiMem.POST("/memberpointinfoinquiryrequest", MmbPintInfoInqReq)                              // W-MNG-MEM-12-001 회원 포인트 정보 조회 요청
		rgMngApiMem.POST("/memberpointchangerequest", MmbPintChgReq)                                       // W-MNG-MEM-12-002 회원 포인트 수정 요청
		rgMngApiMem.POST("/memberpointchargpaymentlistinquiryrequest", MmbPintChagPmtListInqReq)           // W-MNG-MEM-12-003 회원 포인트 충전 결제 목록 조회 요청
		rgMngApiMem.POST("/memberpointchargpaymentdetilinquiryrequest", MmbPintChagPmtDtlsInqReq)          // W-MNG-MEM-12-004 회원 포인트 충전 결제 상세 조회 요청
		rgMngApiMem.POST("/memberpointchargpaymentcclrequest", MmbPintChagPmtCanReq)                       // W-MNG-MEM-12-005 회원 포인트 충전 결제 취소 요청
		rgMngApiMem.POST("/memberpointaccumulateparticularslistinquiryrequest", MmbPintAcmlPtclListInqReq) // W-MNG-MEM-12-006 회원 포인트 적립 내역 목록 조회
		rgMngApiMem.POST("/pointaccumulatedetilinfoinquiryrequest", PintAcmlDtlsInfoInqReq)                // W-MNG-MEM-12-007 포인트 적립 상세 정보 조회 요청
		rgMngApiMem.POST("/memberpointuseparticularslistinquiryrequest", MmbPintUsePtclListInqReq)         // W-MNG-MEM-12-008 회원 포인트 사용 내역 목록 조회 요청
		rgMngApiMem.POST("/pointusedetilinfoinquiryrequest", PintUseDtlsInfoInqReq)                        // W-MNG-MEM-12-009 포인트 사용 상세 정보 조회 요청
	}

	// NFT
	rgAppApiNft := r.Group("/nft").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiNft.POST("/maficardlistinquiry", MafCrdListInqReq)          // W-MNG-NFT-01-001	마피아 카드 목록 조회
		rgAppApiNft.POST("/maficarddetilinfoinquiry", MafCrdDtlsInfoInqReq) // W-MNG-NFT-01-002	마피아 카드 상세 정보 조회
		rgAppApiNft.POST("/maficardimgdelete", MafCrdImgDelReq)             // W-MNG-NFT-01-003 마피아 카드 이미지 삭제
		rgAppApiNft.POST("/maficardmintg", MafCrdMingReq)                   // W-MNG-NFT-01-004 마피아 카드 민팅
		rgAppApiNft.POST("/maficardreg", MafCrdRegReq)                      // W-MNG-NFT-01-005 마피아 카드 등록
		rgAppApiNft.POST("/maficardsl", MafCrdSaleReq)                      // W-MNG-NFT-01-006 마피아 카드 판매
		rgAppApiNft.POST("/maficardinfosave", MafCrdInfoSaveReq)            // W-MNG-NFT-01-007 마피아 카드 정보 저장
		rgAppApiNft.POST("/maficarddelete", MafCrdDelReq)                   // W-MNG-NFT-01-008 마피아 카드 삭제

		rgAppApiNft.POST("/maficardtransactionlistinquiry", MafCrdTrscListInqReq) // W-MNG-NFT-02-001 마피아 카드 거래 목록 조회

		rgAppApiNft.POST("/maficardgiftlistinquiry", MafCrdGftListInqReq) // W-MNG-NFT-03-001 마피아 카드 선물 목록 조회

		rgAppApiNft.POST("/maficardstakglistinquiry", MafCrdStkListInqReq) // W-MNG-NFT-04-001 마피아 카드 스테이킹 목록 조회

		rgAppApiNft.POST("/maficardstakgrewardlistinquiry", MafCrdStkRwrdListInqReq) // W-MNG-NFT-05-001 마피아 카드 스테이킹 보상 목록 조회

		// rgAppApiNft.POST("/unioncardmintg", StartMint)      // 유니온카드 민팅
		// rgAppApiNft.POST("/mafiacardmintg", StartMafiaMint) // 마피아카드 민팅
		// rgAppApiNft.POST("/unioncardimgchg", StartUnionImgChg) // 유니온카드 이미지 교체
		// rgAppApiNft.POST("/unioncardmemberairdrp", StartUninCrdAirdp) // 유니온카드 회원 에어드롭
		// rgAppApiNft.POST("/ticketnftcreation", StartYTiktNftCre) // 윤지성 티켓 NFT 생성
		// rgAppApiNft.POST("/cartynftprobabilitycreation", PolygonYNftMinttMingPrbtCre) // 윤지성 NFT 확률 정보 생성
		// rgAppApiNft.POST("/cartynftcreation", PolygonYNftMinttMingCre) // 윤지성 NFT 생성
		rgAppApiNft.POST("/mafianftPrbt", MafiaNftPrbt)          // 마피아 NFT 확률 정보 생성
		rgAppApiNft.POST("/newmafianftminting", NewMafiaNftMint) // 신 마피아 NFT 민팅

		rgAppApiNft.POST("/cartnftmaininfoinq", CartNftListInqReq)                 // W-MNG-NFT-02-001	카르텔 NFT 메인 정보 조회
		rgAppApiNft.POST("/cartnftdtlsinfoinq", CartNftDtlsInfoInqReq)             // W-MNG-NFT-02-002	카르텔 NFT 상세 정보 조회
		rgAppApiNft.POST("/cartnftinfosave", CartNftInfoSaveReq)                   // W-MNG-NFT-02-003	카르텔 NFT 정보 저장
		rgAppApiNft.POST("/cartnfttrsclistinq", CartNftTrscListInqReq)             // W-MNG-NFT-02-004	카르텔 NFT 거래 목록 조회
		rgAppApiNft.POST("/cartnfttrscdtlsinfoinq", CartNftTrscDtlsInfoInqReq)     // W-MNG-NFT-02-005	카르텔 NFT 거래 상세 정보 조회
		rgAppApiNft.POST("/cartnftgftlistinq", CartNftGftListInqReq)               // W-MNG-NFT-02-006	카르텔 NFT 선물 목록 조회
		rgAppApiNft.POST("/cartsaleprdlistinq", CartSalePrdListInqReq)             // W-MNG-NFT-02-007	카르텔 판매 상품 목록 조회
		rgAppApiNft.POST("/salersvmmblistinq", SaleRsvMmbListInqReq)               // W-MNG-NFT-02-008	판매 예약 회원 목록 조회
		rgAppApiNft.POST("/salersvmmblistreg", SaleRsvMmbListRegReq)               // W-MNG-NFT-02-009	판매 예약 회원 목록 등록
		rgAppApiNft.POST("/salersvregmmblistinq", SaleRsvRegMmbListInqReq)         // W-MNG-NFT-02-010	판매 예약 등록 회원 목록 조회
		rgAppApiNft.POST("/salersvregmmblistdel", SaleRsvRegMmbListDelReq)         // W-MNG-NFT-02-011	판매 예약 등록 회원 목록 삭제
		rgAppApiNft.POST("/salersvmmbexlreg", SaleRsvMmbExlRegReq)                 // W-MNG-NFT-02-012	판매 예약 회원 엑셀 등록
		rgAppApiNft.POST("/salersvupldmmblistinq", SaleRsvUpldMmbListInqReq)       // W-MNG-NFT-02-013	판매 예약 업로드 회원 목록 조회
		rgAppApiNft.POST("/salersvupldregmmblistdel", SaleRsvUpldRegMmbListDelReq) // W-MNG-NFT-02-014	판매 예약 업로드 등록 회원 목록 삭제
		rgAppApiNft.POST("/salersvupldmmblistreg", SaleRsvUpldMmbListRegReq)       // W-MNG-NFT-02-015	판매 예약 업로드 회원 목록 등록

		rgAppApiNft.POST("/cartlsmartcontractlistinquiry", CartSmctrtListInqReq)          // W-MNG-NFT-07-001 카르텔 스마트컨트랙트 목록 조회
		rgAppApiNft.POST("/cartlsmartcontractdetilinfoinquiry", CartSmctrtDtlsInfoInqReq) // W-MNG-NFT-07-002 카르텔 스마트컨트랙트 상세 정보 조회
		rgAppApiNft.POST("/cartlsmartcontractnewreg", CartSmctrtNewRegReq)                // W-MNG-NFT-07-003 카르텔 스마트컨트랙트 신규 등록
		rgAppApiNft.POST("/cartlsmartcontractsave", CartSmctrtSaveReq)                    // W-MNG-NFT-07-004 카르텔 스마트컨트랙트 저장
		rgAppApiNft.POST("/cartlsmartcontractdelete", CartSmctrtDelReq)                   // W-MNG-NFT-07-005 카르텔 스마트컨트랙트 삭제
	}

	// WLT
	rgAppApiWlt := r.Group("/wlt").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgAppApiWlt.POST("/memberwalletlistinquiry", MmbWltListInqReq)                         // W-MNG-WLT-01-001 회원 지갑 목록 조회
		rgAppApiWlt.POST("/memberwalletdetilinfoinquiry", MmbWltDtlsInfoInqReq)                // W-MNG-WLT-01-002 회원 지갑 상세 정보 조회
		rgAppApiWlt.POST("/memberwalletinfosave", MmbWltInfoSaveReq)                           // W-MNG-WLT-01-003 회원 지갑 정보 저장
		rgAppApiWlt.POST("/memberwallettransactionlistinquiry", MmbWltTrscListInqReq)          // W-MNG-WLT-01-004 회원 지갑 거래 목록 조회
		rgAppApiWlt.POST("/mmbwltextnwdrwwltlistinq", MmbWltTrscListInqReq)                    // W-MNG-WLT-01-005 회원 지갑 외부 출금 지갑 목록 조회
		rgAppApiWlt.POST("/memberwalletdeptwidallistinquiry", MmbWltDptwdlListInqReq)          // W-MNG-WLT-02-001 회원 지갑 입출금 목록 조회
		rgAppApiWlt.POST("/memberwalletdeptwidaldetilinfoinquiry", MmbWltDptwdlDtlsInfoInqReq) // W-MNG-WLT-02-002 회원 지갑 입출금 상세 정보 조회
		rgAppApiWlt.POST("/memberwalletdeptwidalwithdrawalprocess", MmbWltDptwdlWdrwProcReq)   // W-MNG-WLT-02-003 회원 지갑 입출금 출금처리
		rgAppApiWlt.POST("/memberwalletdeptwidalwithdrawalccl", MmbWltDptwdlWdrwCanReq)        // W-MNG-WLT-02-004 회원 지갑 입출금 출금취소
		// rgAppApiWlt.POST("/reapwalletbatchcreate", ReapWltBatchCreateReq)                      // Reap 지갑 일괄 생성 요청
		// rgAppApiWlt.POST("/polygonwalletbatchcreate", PolygonWltBatchCreateReq)                // Polygon 지갑 일괄 생성 요청
		// rgAppApiWlt.POST("/wltpswvrfcver", PolygonWltPswVrfcVerReq)                            // Polygon 지갑 암호 검증 버전
		// rgAppApiWlt.POST("/wltunfy", WltUnfyReq)                                               // 지갑 통합
	}

	// 카르텔
	rgMngApiCart := r.Group("/cart").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		// 보스 관리
		rgMngApiCart.POST("/bosslistinquiry", BosListInqReq)                   // W-MNG-CART-01-001	보스 목록 조회 요청
		rgMngApiCart.POST("/bossdetilinfoinquiry", BosDtlsInfoInqReq)          // W-MNG-CART-01-002	보스 상세 정보 조회 요청
		rgMngApiCart.POST("/bosscarddonation", BosCrdDonaReq)                  // W-MNG-CART-01-003	보스 카드 증여 요청
		rgMngApiCart.POST("/bossholdingcardlistinquiry", BosHoldCrdListInqReq) // W-MNG-CART-01-004	보스 보유 카드 목록 조회 요청
		rgMngApiCart.POST("/bossholdingcardwithdrawal", BosHoldCrdWthdReq)     // W-MNG-CART-01-005	보스 보유 카드 회수 요청
		rgMngApiCart.POST("/donationcardlistinquiry", DonaCrdListInqReq)       // W-MNG-CART-01-006	증여 카드 목록 조회 요청

		// 추천 카르텔 관리
		rgMngApiCart.POST("/recomtargetcartllistinquiry", RcmdTgtCartListInqReq) // W-MNG-CART-02-001 추천 대상 카르텔 목록 조회 요청
		rgMngApiCart.POST("/recomcartllistinquiry", RcmdCartListInqReq)          // W-MNG-CART-02-002 추천 카르텔 목록 조회 요청
		rgMngApiCart.POST("/recomcartlreg", RcmdCartRegReq)                      // W-MNG-CART-02-003 추천 카르텔 등록 요청
		rgMngApiCart.POST("/recomcartldelete", RcmdCartDelReq)                   // W-MNG-CART-02-004 추천 카르텔 삭제 요청

		// 댓글 신고 관리
		rgMngApiCart.POST("/commentdeclarationlistinquiry", ComentDclListInqReq)          // W-MNG-CART-03-001	댓글 신고 목록 조회 요청
		rgMngApiCart.POST("/commentdeclarationdetilinfoinquiry", ComentDclDtlsInfoInqReq) // W-MNG-CART-03-002	댓글 신고 상세정보 조회 요청
		rgMngApiCart.POST("/commentdeclarationsave", ComentDclSaveReq)                    // W-MNG-CART-03-003	댓글 신고 저장 요청

		// 카르텔 개설
		rgMngApiCart.POST("/cartlregrequest", CartRegReq) // W-MNG-CART-03-004	카르텔 개설 (임시 : 용어사전 url 수정필요)

		// 게시물 신고 관리
		rgMngApiCart.POST("/postdeclarationlistinquiry", PostDclListInqReq)          // W-MNG-CART-04-001 게시물 신고 목록 조회
		rgMngApiCart.POST("/postdeclarationdetilinfoinquiry", PostDclDtlsInfoInqReq) // W-MNG-CART-04-002 게시물 신고 상세 정보 조회

		// 카르텔 개설 관리
		rgMngApiCart.POST("/cartlopenrequestlistinquiry", CartOpenReqListInqReq)          // W-MNG-CART-05-001 카르텔 개설 요청 목록 조회
		rgMngApiCart.POST("/cartlopenrequestdetilinfoinquiry", CartOpenReqDtlsInfoInqReq) // W-MNG-CART-05-002 카르텔 개설 요청 상세정보 조회
		rgMngApiCart.POST("/cartlopenrequestsave", CartOpenReqSaveReq)                    // W-MNG-CART-05-003 카르텔 개설 요청 저장
		rgMngApiCart.POST("/cartlopenrequestprocess", CartOpenReqProcReq)                 // W-MNG-CART-05-004  카르텔 개설 요청 처리
		rgMngApiCart.POST("/cartlopenrequestnewreg", CartOpenReqNewRegReq)                // W-MNG-CART-05-005  카르텔 개설 요청 신규 등록

		// 카르텔 관리
		rgMngApiCart.POST("/cartllistinquiry", cartListInqReq)                                  // W-MNG-CART-06-001	카르텔 목록 조회
		rgMngApiCart.POST("/cartldetilinfoinquiry", cartDtlsInfoInqReq)                         // W-MNG-CART-06-002	카르텔 상세 정보 조회
		rgMngApiCart.POST("/cartldetilinfosave", cartDtlsInfoSaveReq)                           // W-MNG-CART-06-003	카르텔 상세 정보 저장
		rgMngApiCart.POST("/cartlmembergradepolicylistinquiry", cartMmbGrdPlcyListInq)          // W-MNG-CART-06-004	카르텔 회원 등급 정책 목록 조회
		rgMngApiCart.POST("/cartlmembergradepolicydetilinfoinquiry", cartMmbGrdPlcyDtlsInfoInq) // W-MNG-CART-06-005	카르텔 회원 등급 정책 상세 정보 조회
		rgMngApiCart.POST("/cartlmembergradedetilinfosave", cartMmbGrdDtlsInfoSave)             // W-MNG-CART-06-006	카르텔 회원 등급 정책 상세 정보 저장
		rgMngApiCart.POST("/cartlboardauthorityinfolistinquiry", cartBrdAuthInfoListInq)        // W-MNG-CART-06-007	카르텔 게시판 권한 정보 목록 조회
		rgMngApiCart.POST("/cartlboardauthoritydetilinfoinquiry", cartBrdAuthDtlsInfoInq)       // W-MNG-CART-06-008	카르텔 게시판 권한 상세 정보 조회
		rgMngApiCart.POST("/cartlboardauthorityinfosave", cartBrdAuthInfoSave)                  // W-MNG-CART-06-009	카르텔 게시판 권한 정보 저장
		rgMngApiCart.POST("/cartladminlistinquiry", cartAdminListInq)                           // W-MNG-CART-06-010	카르텔 운영자 목록 조회
		rgMngApiCart.POST("/cartladmindetilandauthorityinfoinquiry", cartAdminDtlsNAuthInfoInq) // W-MNG-CART-06-011	카르텔 운영자 상세 및 권한 정보 조회
		rgMngApiCart.POST("/cartladmindetilinfosave", cartAdminDtlsInfoSave)                    // W-MNG-CART-06-012	카르텔 운영자 상세 정보 저장
		rgMngApiCart.POST("/cartladminauthorityinfosave", cartAdminAuthInfoSave)                // W-MNG-CART-06-013	카르텔 운영자 권한 정보 저장
	}

	// 구독
	rgMngApiSsc := r.Group("/ssc").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		//  구독 결제 관리
		rgMngApiSsc.POST("/subscrppaymentlistinquiry", SscrpPmtListInqReq) // W-MNG-SSC-01-001 구독 결제 목록 조회
		rgMngApiSsc.POST("/subscrppaymentinfoinquiry", SscrpPmtInfoInqReq) // W-MNG-SSC-01-002 구독 결제 정보 조회
		rgMngApiSsc.POST("/subscrppaymentccl", SscrpPmtCanReq)             // W-MNG-SSC-01-003 구독 결제 취소
	}

	// 포인트
	rgMngApiPint := r.Group("/pint").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		// 포린트 충전 관리
		rgMngApiPint.POST("/pointchargpaymentlistinquiry", PintChagPmtListInqReq)  // W-MNG-PINT-01-001 포인트 충전 결제 목록 조회
		rgMngApiPint.POST("/pointchargpaymentdetilinquiry", PintChagPmtDtlsInqReq) // W-MNG-PINT-01-001 포인트 충전 결제 상세 조회
		rgMngApiPint.POST("/pointchargpaymentccl", PintChagPmtCanReq)              // W-MNG-PINT-01-001 포인트 충전 결제 취소
	}

	// 정산
	rgMngApiSet := r.Group("/set").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		// 구독 입금 관리
		rgMngApiSet.POST("/subscrpreceiveapplctlistinquiry", SscrpRcvApcListInqReq)          // W-MNG-SET-01-001 구독 입금 신청 목록 조회
		rgMngApiSet.POST("/subscrpreceiveapplctdetilinfoinquiry", SscrpRcvApcDtlsInfoInqReq) // W-MNG-SET-01-002 구독 입금 신청 상세 정보 조회
		rgMngApiSet.POST("/subscrpreceiveapplctsave", SscrpRcvApcSaveReq)                    // W-MNG-SET-01-003 구독 입금 신청 저장
		rgMngApiSet.POST("/subscrpreceivecomplprocess", SscrpRcvCpltProcReq)                 // W-MNG-SET-01-004 구독 입금 완료 처리
		rgMngApiSet.POST("/subscrpreceiverjtprocess", SscrpRcvRejProcReq)                    // W-MNG-SET-01-004 구독 입금 거부 처리

		// 후원 입금 관리
		rgMngApiSet.POST("/spnshreceiveapplctlistinquiry", SposRcvApcListInqReq)          // W-MNG-SET-02-001 후원 입금 신청 목록 조회
		rgMngApiSet.POST("/spnshreceiveapplctdetilinfoinquiry", SposRcvApcDtlsInfoInqReq) // W-MNG-SET-02-002 후원 입금 신청 상세 정보 조회
		rgMngApiSet.POST("/spnshreceiveapplctsave", SposRcvApcSaveReq)                    // W-MNG-SET-02-003 후원 입금 신청 저장
		rgMngApiSet.POST("/spnshreceivecomplprocess", SposRcvCpltProcReq)                 // W-MNG-SET-02-004 후원 입금 완료 처리
		rgMngApiSet.POST("/spnshreceiverjtprocess", SposRcvRejProcReq)                    // W-MNG-SET-02-004 후원 입금 거부 처리
	}

	// 공지사항
	rgMngApiNoti := r.Group("/noticemttrs").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgMngApiNoti.POST("/noticemttrslistinquiry", NotiMttrListInqReq)          // W-MNG-NOT-01-001 공지사항 목록 조회
		rgMngApiNoti.POST("/noticemttrsdetilinfoinquiry", NotiMttrDtlsInfoInqReq) // W-MNG-NOT-01-002 공지사항 상세 정보 조회
		rgMngApiNoti.POST("/noticemttrssave", NotiMttrSaveReq)                    // W-MNG-NOT-01-003 공지사항 저장
		rgMngApiNoti.POST("/noticemttrsdelete", NotiMttrDelReq)                   // W-MNG-NOT-01-004 공지사항 삭제
	}

	// FAQ
	rgMngApiFaq := r.Group("/faq").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		// FAQ 관리
		rgMngApiFaq.POST("/faqlistinquiry", FaqListInqReq)          // W-MNG-FAQ-01-001	FAQ 목록 조회 요청
		rgMngApiFaq.POST("/faqdetilinfoinquiry", FaqDtlsInfoInqReq) // W-MNG-FAQ-01-002	FAQ 상세 정보 조회 요청
		rgMngApiFaq.POST("/faqseqenchg", FaqSeqChgReq)              // W-MNG-FAQ-01-003	FAQ 순서 변경 요청
		rgMngApiFaq.POST("/faqsave", FaqSaveReq)                    // W-MNG-FAQ-01-004	FAQ 저장 요청
		rgMngApiFaq.POST("/faqdelete", FaqDelReq)                   // W-MNG-FAQ-01-005	FAQ 삭제 요청
		rgMngApiFaq.POST("/upperfaqlistinquiry", UprFaqListInqReq)  // W-MNG-FAQ-01-005 상위 FAQ 목록 조회 요청
	}

	// Event
	rgMngApiEvt := r.Group("/evt").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		// Event 관리
		rgMngApiEvt.POST("/eventlistinquiry", evntListInq)                                       // W-MNG-EVT-01-001	이벤트 목록 조회
		rgMngApiEvt.POST("/eventdetilinfoinquiry", evntDtlsInfoInq)                              // W-MNG-EVT-01-002	이벤트 상세 정보 조회
		rgMngApiEvt.POST("/eventsave", evntSave)                                                 // W-MNG-EVT-01-003	이벤트 저장
		rgMngApiEvt.POST("/eventdelete", evntDel)                                                // W-MNG-EVT-01-004	이벤트 삭제
		rgMngApiEvt.POST("/eventscreenlistinquiry", evntScrnListInq)                             // W-MNG-EVT-02-001	이벤트 화면 목록 조회
		rgMngApiEvt.POST("/eventsettupscreenlistinquiry", evntSettpScrnListAdd)                  // W-MNG-EVT-02-002	이벤트 설정 화면 목록 조회
		rgMngApiEvt.POST("/eventsettupscreenadd", evntSettpScrnAdd)                              // W-MNG-EVT-02-003	이벤트 설정 화면 추가
		rgMngApiEvt.POST("/eventsettupscreendelete", evntSettpScrnDel)                           // W-MNG-EVT-02-004	이벤트 설정 화면 삭제
		rgMngApiEvt.POST("/eventmemberentrycartllistinquiry", evntMmbNtryCartListInq)            // W-MNG-EVT-03-001	이벤트 회원 가입 카르텔 목록 조회
		rgMngApiEvt.POST("/eventmemberentrycartlsettuplistinquiry", evntMmbNtryCartSettpListInq) // W-MNG-EVT-03-002	이벤트 회원 가입 카르텔 설정 목록 조회
		rgMngApiEvt.POST("/eventmemberentrycartladd", evntMmbNtryCartAdd)                        // W-MNG-EVT-03-003	이벤트 회원 가입 카르텔 추가
		rgMngApiEvt.POST("/eventmemberentrycartldelete", evntMmbNtryCartDel)                     // W-MNG-EVT-03-004	이벤트 회원 가입 카르텔 삭제
		rgMngApiEvt.POST("/eventairdrplistinquiry", evntAirdpListInq)                            // W-MNG-EVT-04-001	이벤트 에어드롭 목록 조회
		rgMngApiEvt.POST("/eventairdrpsettupinfoinquiry", evntAirdpSettpInfoInq)                 // W-MNG-EVT-04-002	이벤트 에어드롭 설정 정보 조회
		rgMngApiEvt.POST("/eventairdrpsettupsave", evntAirdpSettpSave)                           // W-MNG-EVT-04-003	이벤트 에어드롭 설정 저장
		rgMngApiEvt.POST("/eventairdrpsettupdelete", evntAirdpSettpDel)                          // W-MNG-EVT-04-004	이벤트 에어드롭 설정 삭제
		rgMngApiEvt.POST("/eventvoteinfoinquiry", evntVotInfoInq)                                // W-MNG-EVT-05-001	이벤트 투표 정보 조회
		rgMngApiEvt.POST("/eventvoteinfosave", evntVotInfoSave)                                  // W-MNG-EVT-05-002	이벤트 투표 정보 저장
	}

	// rgUninCrdAutoStk := r.Group("/unioncardautomationstakg").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	// {
	//	rgUninCrdAutoStk.POST("/manualstk", UninCrdAutoStkReq) // 유니온카드 자동 스테이킹 작업
	// }

	rgMngApiStk := r.Group("/stk").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		rgMngApiStk.POST("/unincrdstkrwrdwitdrlistinq", UninCrdStkRwrdWitdrListInqReq) // W-MNG-STK-001	유니온 카드 스테이킹 보상 인출 목록 조회
		rgMngApiStk.POST("/stkrwrdhistlistinq", StkRwrdHistListInqReq)                 // W-MNG-STK-002	스테이킹 보상 이력 목록 조회
		rgMngApiStk.POST("/stkwitdrhistlistinq", StkWitdrHistListInqReq)               // W-MNG-STK-003	스테이킹 인출 이력 목록 조회

		// 스테이킹 정책 관리
		rgMngApiStk.POST("/stakgpolicylistinquiry", stkPlcyListInq)                    // W-MNG-STK-02-001	스테이킹 정책 목록 조회
		rgMngApiStk.POST("/stakgpolicydetilinfoinquiry", stkPlcyDtlsInfoInq)           // W-MNG-STK-02-002	스테이킹 정책 상세 정보 조회
		rgMngApiStk.POST("/stakgpolicyreg", stkPlcyReg)                                // W-MNG-STK-02-003	스테이킹 정책 등록
		rgMngApiStk.POST("/stakgpolicyinfosave", stkPlcyInfoSave)                      // W-MNG-STK-02-004	스테이킹 정책 정보 저장
		rgMngApiStk.POST("/stakgpolicyinfodelete", stkPlcyInfoDel)                     // W-MNG-STK-02-005	스테이킹 정책 삭제
		rgMngApiStk.POST("/stakgrewardpolicylistinquiry", stkRwrdPlcyListInq)          // W-MNG-STK-02-006	스테이킹 보상 정책 목록 조회
		rgMngApiStk.POST("/stakgrewardpolicydetilinfoinquiry", stkRwrdPlcyDtlsInfoInq) // W-MNG-STK-02-007	스테이킹 보상 정책 상세 정보 조회
		rgMngApiStk.POST("/stakgrewardpolicyreg", stkRwrdPlcyReg)                      // W-MNG-STK-02-008	스테이킹 보상 정책 등록
		rgMngApiStk.POST("/stakgrewardpolicysave", stkRwrdPlcySave)                    // W-MNG-STK-02-009	스테이킹 보상 정책 저장
		rgMngApiStk.POST("/stakgrewardpolicydelete", stkRwrdPlcyDel)                   // W-MNG-STK-02-010	스테이킹 보상 정책 삭제
		rgMngApiStk.POST("/smartcontractlistinquiry", smctrtListInq)                   // W-MNG-STK-02-011	스마트컨트랙트 목록 조회

		// 카르텔 스테이킹 정책 관리
		rgMngApiStk.POST("/cartlstakgpolicylistinquiry", cartStkPlcyListInq)                    // W-MNG-STK-03-001	카르텔 스테이킹 정책 목록 조회
		rgMngApiStk.POST("/cartlstakgpolicydetilinfoinquiry", cartStkPlcyDtlsInfoInq)           // W-MNG-STK-03-002	카르텔 스테이킹 정책 상세 정보 조회
		rgMngApiStk.POST("/cartlstakgpolicyreg", cartStkPlcyReg)                                // W-MNG-STK-03-003	카르텔 스테이킹 정책 등록
		rgMngApiStk.POST("/cartlstakgpolicyinfosave", cartStkPlcyInfoSave)                      // W-MNG-STK-03-004	카르텔 스테이킹 정책 정보 저장
		rgMngApiStk.POST("/cartlstakgpolicyinfodelete", cartStkPlcyInfoDel)                     // W-MNG-STK-03-005	카르텔 스테이킹 정책 삭제
		rgMngApiStk.POST("/cartlstakgrewardpolicylistinquiry", cartStkRwrdPlcyListInq)          // W-MNG-STK-03-006	카르텔 스테이킹 보상 정책 목록 조회
		rgMngApiStk.POST("/cartlstakgrewardpolicydetilinfoinquiry", cartStkRwrdPlcyDtlsInfoInq) // W-MNG-STK-03-007	카르텔 스테이킹 보상 정책 상세 정보 조회
		rgMngApiStk.POST("/cartlstakgrewardpolicyreg", cartStkRwrdPlcyReg)                      // W-MNG-STK-03-008	카르텔 스테이킹 보상 정책 등록
		rgMngApiStk.POST("/cartlstakgrewardpolicysave", cartStkRwrdPlcySave)                    // W-MNG-STK-03-009	카르텔 스테이킹 보상 정책 저장
		rgMngApiStk.POST("/cartlstakgrewardpolicydelete", cartStkRwrdPlcyDel)                   // W-MNG-STK-03-010	카르텔 스테이킹 보상 정책 삭제
		rgMngApiStk.POST("/cartlsmartcontractlistinquiry", cartSmctrtListInq)                   // W-MNG-STK-03-011	카르텔 스마트컨트랙트 목록 조회
		rgMngApiStk.POST("/cartlnftkindlistinquiry", cartNftKindListInq)                        // W-MNG-STK-03-012	카르텔 NFT 종류 목록 조회
	}

	// 관리자 판매 관리
	rgMngApiSale := r.Group("/sale").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		// 판매 관리
		rgMngApiSale.POST("/salemgntlistinq", SaleMgntListInqReq)
		rgMngApiSale.POST("/saledtlsinfoinq", SaleDtlsInfoInqReq)
		rgMngApiSale.POST("/saleinforeg", SaleInfoRegReq)
		rgMngApiSale.POST("/saleinfochg", SaleInfoChgReq)
		rgMngApiSale.POST("/saleinfodel", SaleInfoDelReq)

		// 판매 이미지
		rgMngApiSale.POST("/saleimglistinq", SaleImgListInqReq)
		rgMngApiSale.POST("/saleimgsave", SaleImgSaveReq)
		rgMngApiSale.POST("/saleimgdel", SaleImgDelReq)

		// 판매 가격
		rgMngApiSale.POST("/salepricelistinq", SalePriceListInqReq)
		rgMngApiSale.POST("/salepricesrtseqchg", SalePriceSrtSeqChgReq)
		rgMngApiSale.POST("/salepricedtlsinfoinq", SalePriceDtlsInfoInqReq)
		rgMngApiSale.POST("/salepriceinforeg", SalePriceInfoRegReq)
		rgMngApiSale.POST("/salepriceinfochg", SalePriceInfoChgReq)
		rgMngApiSale.POST("/salepriceinfodel", SalePriceInfoDelReq)

		// 판매 할인
		rgMngApiSale.POST("/saledclistinq", SaleDcListInqReq)
		rgMngApiSale.POST("/saledcdtlsinfoinq", SaleDcDtlsInfoInqReq)
		rgMngApiSale.POST("/saledcreg", SaleDcRegReq)
		rgMngApiSale.POST("/saledcchg", SaleDcChgReq)
		rgMngApiSale.POST("/saledcdel", SaleDcDelReq)

		// 판매 NFT
		rgMngApiSale.POST("/salenftlistinq", SaleNftListInqReq)
		rgMngApiSale.POST("/salenftreg", SaleNftRegReq)
		rgMngApiSale.POST("/saleregnftlistinq", SaleRegNftListInqReq)
		rgMngApiSale.POST("/saleregnftdel", SaleRegNftDelReq)
		rgMngApiSale.POST("/salenftsrchtrcnlistinq", SaleNftSrchTrcnListInqReq)

		// 판매 결제내역
		rgMngApiSale.POST("/slpaymentparticularslistinquiryrequest", SalePmtPtclListInqReq) // W-MNG-SALE-06-001 판매 결제 내역 목록 조회 요청
		rgMngApiSale.POST("/slpaymentdetilinfoinquiryrequest", SalePmtDtlsInfoInqReq)       // W-MNG-SALE-06-002 판매 결제 상세 정보 조회 요청
		rgMngApiSale.POST("/slpaymentcclrequest", SalePmtCanReq)                            // W-MNG-SALE-06-003 판매 결제 취소 요청

	}

	rgMngApiSys := r.Group("/sys").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	{
		// 관리자 등록 관리
		rgMngApiSys.POST("/adminlistinquiry", AdmnListInqReq)                        // W-MNG-SYS-01-001 관리자 목록 조회 요청
		rgMngApiSys.POST("/admindetilinfoinquiry", AdmnDtlsInfoInqReq)               // W-MNG-SYS-01-002 관리자 상세 정보 조회 요청
		rgMngApiSys.POST("/adminpaswdinitzt", AdmnPwdInitReq)                        // W-MNG-SYS-01-003 관리자 비밀번호 초기화 요청
		rgMngApiSys.POST("/adminnewreg", AdmnNewRegReq)                              // W-MNG-SYS-01-004 관리자 신규 등록 요청
		rgMngApiSys.POST("/admininfosave", AdmnInfoSaveReq)                          // W-MNG-SYS-01-005 관리자 정보 저장 요청
		rgMngApiSys.POST("/admininfodelete", AdmnInfoDelReq)                         // W-MNG-SYS-01-006 관리자 정보 삭제 요청
		rgMngApiSys.POST("/adminloginparticularslistinquiry", AdmnLgnPtclListInqReq) // W-MNG-SYS-01-007 관리자 로그인 내역 목록 조회 요청
		rgMngApiSys.POST("/adminauthoritygrouplistinquiry", AdmnAuthGrpListInqReq)   // W-MNG-SYS-01-008 관리자 권한 그룹 목록 조회 요청
		rgMngApiSys.POST("/adminapplyauthoritylistinquiry", AdmnApclAuthListInqReq)  // W-MNG-SYS-01-009 관리자 적용 권한 목록 조회 요청
		rgMngApiSys.POST("/adminauthorityreg", AdmnAuthRegReq)                       // W-MNG-SYS-01-010 관리자 권한 등록 요청
		rgMngApiSys.POST("/adminauthoritydelete", AdmnAuthDelReq)                    // W-MNG-SYS-01-011 관리자 권한 삭제 요청

		// 코인 시세 정보
		rgMngApiSys.POST("/coinmarkpinfolistinquiry", CoinMrkpInfoListInqReq) // W-MNG-SYS-04-001 코인 시세 정보 목록 조회 요청

		// 외부 출금 정책 관리
		rgMngApiSys.POST("/externalwithdrawalpolicylistinquiry", ExtnWdrwPlcyListInqReq)          // W-MNG-SYS-05-001 외부 출금 정책 목록 조회 요청
		rgMngApiSys.POST("/externalwithdrawalpolicydetilinfoinquiry", ExtnWdrwPlcyDtlsInfoInqReq) // W-MNG-SYS-05-002 외부 출금 정책 상세 정보 조회 요청
		rgMngApiSys.POST("/externalwithdrawalpolicyreg", ExtnWdrwPlcyRegReq)                      // W-MNG-SYS-05-003 외부 출금 정책 등록 요청
		rgMngApiSys.POST("/externalwithdrawalpolicysave", ExtnWdrwPlcySaveReq)                    // W-MNG-SYS-05-004 외부 출금 정책 저장 요청
		rgMngApiSys.POST("/externalwithdrawalpolicydelete", ExtnWdrwPlcyDelReq)                   // W-MNG-SYS-05-005 외부 출금 정책 삭제 요청

		// 앱 버전 관리
		rgMngApiSys.POST("/appversionlistinquiry", AppVerListInqReq)          // W-MNG-SYS-10-001 앱 버전 목록 조회 요청
		rgMngApiSys.POST("/appversiondetilinfoinquiry", AppVerDtlsInfoInqReq) // W-MNG-SYS-10-002 앱 버전 상세 정보 조회 요청
		rgMngApiSys.POST("/appversioncreation", AppVerCreReq)                 // W-MNG-SYS-10-003 앱 버전 생성 요청
		rgMngApiSys.POST("/appversionchange", AppVerChgReq)                   // W-MNG-SYS-10-004 앱 버전 수정 요청
		rgMngApiSys.POST("/appversiondelete", AppVerDelReq)                   // W-MNG-SYS-10-005 앱 버전 삭제 요청

		// 프로그램 관리
		rgMngApiSys.POST("/programlistinquiry", PgmListInqReq)          // W-MNG-SYS-02-001 프로그램 목록 조회 요청
		rgMngApiSys.POST("/programdetilinfoinquiry", PgmDtlsInfoInqReq) // W-MNG-SYS-02-002 프로그램 상세 정보 조회 요청
		rgMngApiSys.POST("/programcreation", PgmCreReq)                 // W-MNG-SYS-02-003 프로그램 생성 요청
		rgMngApiSys.POST("/programchange", PgmChgReq)                   // W-MNG-SYS-02-004 프로그램 수정 요청
		rgMngApiSys.POST("/programdelete", PgmDelReq)                   // W-MNG-SYS-02-005 프로그램 삭제 요청

		// 메뉴 관리
		rgMngApiSys.POST("/menulistinquiry", MenuListInqReq)                       // W-MNG-SYS-04-001 메뉴 목록 조회 요청
		rgMngApiSys.POST("/menudetilinfoinquiry", MenuDtlsInfoInqReq)              // W-MNG-SYS-04-002 메뉴 상세 정보 조회 요청
		rgMngApiSys.POST("/menusortseqenchg", MenuSrtSeqChgReq)                    // W-MNG-SYS-04-003 메뉴 정렬 순서 변경 요청
		rgMngApiSys.POST("/parentsmenulistinquiry", PrtsMenuListInqReq)            // W-MNG-SYS-04-004 부모 메뉴 목록 조회 요청
		rgMngApiSys.POST("/menucreation", MenuCreReq)                              // W-MNG-SYS-04-005 메뉴 생성 요청
		rgMngApiSys.POST("/menuchange", MenuChgReq)                                // W-MNG-SYS-04-006 메뉴 수정 요청
		rgMngApiSys.POST("/menudelete", MenuDelReq)                                // W-MNG-SYS-04-007 메뉴 삭제 요청
		rgMngApiSys.POST("/menuprogramlistinquiry", MenuPgmListInqReq)             // W-MNG-SYS-04-008 메뉴 프로그램 목록 조회 요청
		rgMngApiSys.POST("/menuprogramadd", MenuPgmAddReq)                         // W-MNG-SYS-04-009 메뉴 프로그램 추가 요청
		rgMngApiSys.POST("/menurelationprogramlistinquiry", MenuRelnPgmListInqReq) // W-MNG-SYS-04-010 메뉴 관련 프로그램 목록 조회 요청
		rgMngApiSys.POST("/menuprogramdelete", MenuPgmDelReq)                      // W-MNG-SYS-04-011 메뉴 프로그램 삭제 요청

		// 권한 그룹 관리
		rgMngApiSys.POST("/authoritygrouplistinquiry", AuthGrpListInqReq)                     // W-MNG-SYS-05-001 권한 그룹 목록 조회
		rgMngApiSys.POST("/authoritygroupdetilinfoinquiry", AuthGrpDtlsInfoInqReq)            // W-MNG-SYS-05-002 권한 그룹 상세 정보 조회
		rgMngApiSys.POST("/authoritygroupcreation", AuthGrpCreReq)                            // W-MNG-SYS-05-003 권한 그룹 생성
		rgMngApiSys.POST("/authoritygroupchange", AuthGrpChgReq)                              // W-MNG-SYS-05-004 권한 그룹 수정
		rgMngApiSys.POST("/authoritygroupdelete", AuthGrpDelReq)                              // W-MNG-SYS-05-005 권한 그룹 삭제
		rgMngApiSys.POST("/authoritygroupmenulistinquiry", AuthGrpMenuListInqReq)             // W-MNG-SYS-05-006 권한 그룹 메뉴 목록 조회
		rgMngApiSys.POST("/authoritygroupmenuadd", AuthGrpMenuAddReq)                         // W-MNG-SYS-05-007 권한 그룹 메뉴 추가
		rgMngApiSys.POST("/authoritygrouprelationmenulistinquiry", AuthGrpRelnMenuListInqReq) // W-MNG-SYS-05-008 권한 그룹 관련 메뉴 목록 조회
		rgMngApiSys.POST("/authoritygroupmenudelete", AuthGrpMenuDelReq)                      // W-MNG-SYS-05-009 권한 그룹 메뉴 삭제

	}
}

// GetMngMemInfo : 관리자 정보 조회
func GetMngMemInfo(db *gorm.DB, pTokenAdmnRegID string, pAdmnNo string) (bmlmafiamnglgn.AdmnInfo, bool, string, string) {
	var (
		admnInfo bmlmafiamnglgn.AdmnInfo
	)

	// 관리자상태코드 : 사용
	dAdmnInfo := db.Select(`
			admn_reg_id, 
			admn_no, 
			admn_nm, 
			lgn_id, 
			lgn_pwd, 
			admn_st_cd, 
			eml, 
			cphone_no, 
			nrst_condt,
			gogl_otimp_reg_yn,
			gogl_otimp_ky,
			chg_gogl_otimp_ky,
			regdt,
			regr,
			moddt,
			modifr
			`)
	// 'MG00200001' as auth_grp_cd	`)
	dAdmnInfo = dAdmnInfo.Table(`(SELECT
					admn_reg_id, 
					admn_no, 
					admn_nm, 
					lgn_id, 
					lgn_pwd, 
					admn_st_cd, 
					eml, 
					cphone_no, 
					nrst_condt,
					gogl_otimp_reg_yn,
					gogl_otimp_ky,
					chg_gogl_otimp_ky,
					regdt,
					regr,
					moddt,
					modifr
		FROM admn_info
		WHERE admn_reg_id = ?
		AND admn_st_cd in('MG00100002', 'MG00100003')) ai`, pTokenAdmnRegID)
	dAdmnInfo = dAdmnInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MG001' AND use_yn = 'Y') cc1 ON cc1.com_cd = ai.admn_st_cd")
	dAdmnInfo = dAdmnInfo.Where("ai.admn_no = ?", pAdmnNo)

	// 회원 정보 검색
	if err := dAdmnInfo.Find(&admnInfo).Error; err != nil {
		utility.PrintLog(bmlmafiamnglgn.AdmnInfo{AdmnNo: pAdmnNo}, bcncommon.SystemLogError, "GetMngMmbInfo-->mmbInfo", err.Error())
		return admnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if len(admnInfo.AdmnRegId) == 0 {
		return admnInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return admnInfo, true, "", ""
}

func returnValidatorError(c *gin.Context, errCd, errMsg string) {
	// 정상 회신
	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
	})
	c.Abort()
}

// TValidator : 로그인 절차의 세션토큰 및 관리자 정보 확인하는 미들웨어
func TValidator() gin.HandlerFunc {
	return func(c *gin.Context) {

		var admnInfo bmlmafiamnglgn.AdmnInfo
		admnInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)
		admnInfo.ReqPathTail = utility.GetTail(c.FullPath(), "/")

		db := c.MustGet("db").(*gorm.DB)

		// utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "Mng Validator()->c.Request.Header.Get(bcncommon.HeaderA)[:1]", c.Request.Header.Get(bcncommon.HeaderA)[:1])

		if len(c.Request.Header.Get(bcncommon.HeaderA)) == 0 {
			utility.PrintLog(admnInfo, bcncommon.SystemLogError, "Mng TValidator()-->HeaderA", "토큰이 유효하지 않습니다. 토큰 누락.")
			c.AbortWithStatus(400)
			return
		}

		switch c.Request.Header.Get(bcncommon.HeaderA)[:1] {
		case utility.TokenTypeP:
			// 인가된 토큰
			// 잘못된 접근
			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "TValidator()-->HeaderA", "헤더 토큰 : "+c.Request.Header.Get(bcncommon.HeaderA)[:1])
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100008, bcncommon.E000100008Msg),
			})
			c.Abort()
			return
		case utility.TokenTypeT:
			// 비인가 토큰 - 로그인 또는 비밀번호/OTP 등록 단계의 토큰
		default:
			// 잘못된 토큰
			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "TValidator()-->HeaderA", "헤더 토큰 : "+c.Request.Header.Get(bcncommon.HeaderA)[:1])
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100001, bcncommon.E000100001Msg),
			})
			c.Abort()
			return
		}

		if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], utility.TokenTypeT) != 0 {
			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "Mng TValidator()-->HeaderA", "헤더 토큰 : "+c.Request.Header.Get(bcncommon.HeaderA)[:1])
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100001, bcncommon.E000100001Msg),
			})
			c.Abort()
			return
		}

		tokenInfo, tokenCheck, errCd, errMsg := utility.MngTokenCheck(c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "errCd", errCd)
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)

		if !tokenCheck {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, "Mng TValidator()-->MngTokenCheck", "토큰이 유효하지 않습니다.")

			// TODO 추후 변경해야함. 인증 만료에 대한 명시적인 반환
			//switch errCd {
			//case bcncommon.E000100002,
			//	bcncommon.E000100004,
			//	bcncommon.E000100005,
			//	bcncommon.E000100006,
			//	bcncommon.E000100012,
			//	bcncommon.E000100013,
			//	bcncommon.E000100014,
			//	bcncommon.E000100016,
			//	bcncommon.E000100017,
			//	bcncommon.E000100018,
			//	bcncommon.E000100019,
			//	bcncommon.E000100052,
			//	bcncommon.E000100053,
			//	bcncommon.E000100054,
			//	bcncommon.E000100055,
			//	bcncommon.E000100056,
			//	bcncommon.E000100057,
			//	bcncommon.E000100058:
			//	c.AbortWithStatus(http.StatusUnauthorized)
			//default:
			//	returnValidatorError(c, errCd, errMsg)
			//}

			returnValidatorError(c, errCd, errMsg)

			return
		}

		// c.Request.Body 복사
		ByteBody, _ := io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(ByteBody))

		type D struct {
			AdmnNo string `json:"admin_number"`
		}

		type WrapedD struct {
			D D `json:"d"`
		}

		var wrapedD WrapedD
		err := json.Unmarshal(ByteBody, &wrapedD)
		if err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogError, "Mng TValidator()-->Unmarshal", err.Error())
			c.AbortWithStatus(400)
			return
		}

		// 관리자 정보 조회
		admnInfo, resultFlag, errCd, errMsg := GetMngMemInfo(db, tokenInfo.TokenAdmnRegId, wrapedD.D.AdmnNo)
		if !resultFlag {
			utility.PrintLog(admnInfo, bcncommon.SystemLogError, "Mng TValidator()-->GetMngMmbInfo resultFlag", resultFlag, "errCd", errCd, "errMsg", errMsg, "admnInfo", admnInfo)
			c.AbortWithStatus(400)
			return
		}

		// 관리자 정보 조회시 사라진 세션토큰 다시 입력
		admnInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		admnInfo.ReqId = requestid.Get(c)
		c.Set("tokenInfo", tokenInfo)
		c.Set("admnInfo", admnInfo)

		c.Next()
	}
}

// Validator : 세션토큰 및 관리자 정보 확인하는 미들웨어
func Validator() gin.HandlerFunc {
	return func(c *gin.Context) {

		var admnInfo bmlmafiamnglgn.AdmnInfo
		admnInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)
		admnInfo.ReqPathTail = utility.GetTail(c.FullPath(), "/")

		db := c.MustGet("db").(*gorm.DB)

		// utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "Mng Validator()->c.Request.Header.Get(bcncommon.HeaderA)[:1]", c.Request.Header.Get(bcncommon.HeaderA)[:1])

		if len(c.Request.Header.Get(bcncommon.HeaderA)) == 0 {
			utility.PrintLog(admnInfo, bcncommon.SystemLogError, "Mng Validator()-->HeaderA", "토큰이 유효하지 않습니다. 토큰 누락.")
			c.AbortWithStatus(400)
			return
		}

		switch c.Request.Header.Get(bcncommon.HeaderA)[:1] {
		case utility.TokenTypeP:
			// 인가된 토큰
		case utility.TokenTypeT:
			// 비인가 토큰 - 로그인 또는 비밀번호/OTP 등록 단계의 토큰
			// 토큰 만료 반환하여 재로그인 유도
			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "TValidator()-->HeaderA", "헤더 토큰 : "+c.Request.Header.Get(bcncommon.HeaderA)[:1])
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100002, bcncommon.E000100002Msg),
			})
			c.Abort()
			return
		default:
			// 잘못된 토큰
			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "TValidator()-->HeaderA", "헤더 토큰 : "+c.Request.Header.Get(bcncommon.HeaderA)[:1])
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100001, bcncommon.E000100001Msg),
			})
			c.Abort()
			return
		}

		tokenInfo, tokenCheck, errCd, errMsg := utility.MngTokenCheck(c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "errCd", errCd)
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)

		if !tokenCheck {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, "Mng Validator()-->MngTokenCheck", "토큰이 유효하지 않습니다.")

			if strings.Compare(errCd, bcncommon.E000100002) == 0 {
				c.AbortWithStatus(http.StatusUnauthorized)
			} else {
				returnValidatorError(c, errCd, errMsg)
			}
			return
		}

		// c.Request.Body 복사
		ByteBody, _ := io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(ByteBody))

		type D struct {
			AdmnNo string `json:"admin_number"`
		}

		type WrapedD struct {
			D D `json:"d"`
		}

		var wrapedD WrapedD
		err := json.Unmarshal(ByteBody, &wrapedD)
		if err != nil {
			utility.PrintLog(admnInfo, bcncommon.SystemLogError, "Mng Validator()-->Unmarshal", err.Error())
			c.AbortWithStatus(400)
			return
		}

		// 관리자 정보 조회
		admnInfo, resultFlag, errCd, errMsg := GetMngMemInfo(db, tokenInfo.TokenAdmnRegId, wrapedD.D.AdmnNo)
		if !resultFlag {
			utility.PrintLog(admnInfo, bcncommon.SystemLogError, "Mng Validator()-->GetMngMmbInfo resultFlag", resultFlag, "errCd", errCd, "errMsg", errMsg, "admnInfo", admnInfo)
			c.AbortWithStatus(400)
			return
		}

		// 관리자 정보 조회시 사라진 세션토큰 다시 입력
		admnInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		admnInfo.ReqId = requestid.Get(c)
		c.Set("tokenInfo", tokenInfo)
		c.Set("admnInfo", admnInfo)

		c.Next()
	}
}

// FileValidator : 파일용 세션토큰 및 관리자정보 확인하는 미들웨어
func FileValidator() gin.HandlerFunc {
	return func(c *gin.Context) {
		var admnInfo bmlmafiamnglgn.AdmnInfo
		admnInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)
		admnInfo.ReqPathTail = utility.GetTail(c.FullPath(), "/")

		db := c.MustGet("db").(*gorm.DB)

		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "Mng Validator()->c.Request.Header.Get(bcncommon.HeaderA)[:1]", c.Request.Header.Get(bcncommon.HeaderA)[:1])

		if len(c.Request.Header.Get(bcncommon.HeaderA)) == 0 {
			utility.PrintLog(admnInfo, bcncommon.SystemLogError, "Mng Validator()-->HeaderA", "토큰이 유효하지 않습니다. 토큰 확인이 안되는 오류.")
			c.AbortWithStatus(400)
			return
		}

		tokenInfo, tokenCheck, errCd, errMsg := utility.MngTokenCheck(c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "errCd", errCd)
		utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)

		if !tokenCheck {
			utility.PrintLog(admnInfo, bcncommon.SystemLogInfo, "Mng FileValidator()-->MngTokenCheck", "토큰이 유효하지 않습니다.")
			returnValidatorError(c, errCd, errMsg)
			return
		}

		formAdmnNo := c.PostForm("admin_number")

		admnInfo, resultFlag, errCd, errMsg := GetMngMemInfo(db, tokenInfo.TokenAdmnRegId, formAdmnNo)
		if !resultFlag {
			utility.PrintLog(admnInfo, bcncommon.SystemLogError, "Mng Validator()-->GetMngMmbInfo resultFlag", resultFlag, "errCd", errCd, "errMsg", errMsg, "admnInfo", admnInfo)
			c.AbortWithStatus(400)
			return
		}

		admnInfo.ReqId = requestid.Get(c)

		c.Set("tokenInfo", tokenInfo)
		c.Set("admnInfo", admnInfo)

		c.Next()
	}
}
