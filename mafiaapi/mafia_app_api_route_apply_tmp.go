// 소셜 인증 개발 완료 후 삭제할 파일
package mafiaapi

import (
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	"bytes"
	"encoding/json"
	"io"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func MafiaAppAPIApplyRoutesTmp(r *gin.RouterGroup) {

	//var mafiaMiddleware utility.RequestInfo
	//
	//// token
	//rgAthctknAPIs := r.Group("/tkn").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	//{
	//	rgAthctknAPIs.POST("/chktkn", checkToken)               // 토큰 정보 확인
	//	rgAthctknAPIs.POST("/chgsstm", changeSessionExpireTime) // 토큰만료시간 설정(초)
	//}
	//
	//// 로그인, 인증
	//rgAthctnAPIs := r.Group("/mem").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	//{
	//	// 통합 로그인 api 들 - 테스트용
	//	rgAthctnAPIs.GET("/auth/:provider/callback", calbkAthtcn)
	//	rgAthctnAPIs.GET("/logout/:provider", logout)
	//	rgAthctnAPIs.GET("/auth/:provider", cmpltUsrAthtcn)
	//	// 인증코드를 요청 후 콜백되는 함수
	//	// 인증코드 및 상태를 반환 - 받은 값으로 소셜인증API에 값을 채워 요청하면 엑세스토큰을 받을 수 있음
	//	// 콜백시 엑세스 토큰까지 발급 받아버리면 하나의 인증코드로 토큰을 여러번 받아 오류가 발생하기 때문에 토큰은 발급하지 않은 인증코드를 사용하여야 함
	//	rgAthctnAPIs.GET("/auth/:provider/callback1", getAuthCode)
	//	rgAthctnAPIs.GET("/test", reqAuth)
	//	rgAthctnAPIs.POST("/delmbr", delMbrReq)                                        // 회원 hard 삭제 - 테스트
	//	rgAthctnAPIs.POST("/cleanmbr", cleanCartReq)                                   // 삭제 회원의 카르텔 흔적 청소
	//	rgAthctnAPIs.POST("/revokeApple", revokeApple)                                 // 마피아 회원탈퇴시 소셜공급자에게 마피아와 연결된 개인정보 삭제 요청
	//	rgAthctnAPIs.POST("/joinforcetothemafiaofficial", joinForceToTheMafiaOfficial) // 마피아 카르텔 미가입자의 강제 가입
	//}
	//
	//rgAthAPIs := r.Group("/mem").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	//{
	//	rgAthAPIs.POST("/nunstoplogin", nunStopLogin) // 앱인증, 로그인소셜인증, 핀번호입력까지 일사천리 로그인
	//}
	//rgAthctnmAPIs := r.Group("/mem").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(Validator()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	//{
	//	rgAthctnmAPIs.POST("/socialcertfcfk", socCertFakeReq)         // MEM-02-001 소셜 인증 요청
	//	rgAthctnmAPIs.POST("/loginsocialcertfcfk", lgnSocCertFakeReq) // MEM-05-001 로그인 소셜 인증 요청
	//	rgAthctnmAPIs.POST("/test/panic", testPanic)                  // panic test
	//}
	//
	//rgAthtstAPIs := r.Group("/tsttmp").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	//{
	//	rgAthtstAPIs.POST("/testhttpstatus", testHttpStatus) // http status test
	//	rgAthtstAPIs.POST("/pushtest", PushTest)             // http status test
	//}
	//
	//rgMigrateAPIs := r.Group("/migr").Use(mafiaMiddleware.GinPostRequestLogMiddleware()).Use(mafiaMiddleware.GinPostResponseBodyLogMiddleware())
	//{
	//	rgMigrateAPIs.POST("/migratepostfilethumn", migratePostFileThumn)
	//}
}

// FakeValidator : Validator 개발버전 - 세션토큰을 지외한 회원정보 확인하는 미들웨어
func FakeValidator() gin.HandlerFunc {

	return func(c *gin.Context) {
		db := c.MustGet("db").(*gorm.DB)
		if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], "p") == 0 {
			var (
				tokenInfo bmlmafiacommon.WebAppTokenInfo
			)
			// tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			// utility.PrintLog(bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
			// utility.PrintLog(bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
			// utility.PrintLog(bcncommon.SystemLogDebug, "errCd", errCd)
			// utility.PrintLog(bcncommon.SystemLogDebug, "errMsg", errMsg)
			//
			// if !tokenCheck {
			//	utility.PrintLog(bcncommon.SystemLogInfo, "Validator()-->WebAppTokenCheck", "토큰이 유효하지 않습니다.")
			//	c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "토큰이 유효하지 않습니다."))
			// }

			// c.Request.Body 복사
			ByteBody, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(ByteBody))

			type D struct {
				MemberNumber string `json:"member_number"`
			}

			type WrapedD struct {
				D D
			}

			var wrapedD WrapedD
			err := json.Unmarshal(ByteBody, &wrapedD)
			if err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "Validator()-->Unmarshal", err.Error())
				c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", err.Error()))
				return
			}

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
					mi.gogl_otimp_ky,
					mi.chg_gogl_otimp_ky,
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
					gogl_otimp_ky,
					chg_gogl_otimp_ky,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn
		FROM mmb_info
		WHERE mmb_no = ?) mi`, wrapedD.D.MemberNumber)
			dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
			dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
			dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

			// 회원 정보 검색
			if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "GetMmbInfo-->mmbInfo", err.Error())
				//utility.PrintLog(nil, bcncommon.SystemLogDebug, bcncommon.E000100001, bcncommon.E000100001Msg)
			}

			if len(mmbInfo.MmbRegId) == 0 {
				c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "회원 정보 조회 실패 - 토큰의 회원등록아이디 : "+mmbInfo.MmbRegId))
				return
			}

			// 회원 정보 조회
			// resultFlag, errCd, errMsg, mmbInfo := GetMmbInfo(db, tokenInfo.TokenMmbRegID, wrapedD.D.MemberNumber)
			// if !resultFlag {
			//	utility.PrintLog(nil, bcncommon.SystemLogInfo, "Validator()-->GetMmbInfo resultFlag", resultFlag)
			//	utility.PrintLog(nil, bcncommon.SystemLogInfo, "Validator()-->GetMmbInfo errCd", errCd)
			//	utility.PrintLog(nil, bcncommon.SystemLogInfo, "Validator()-->GetMmbInfo errMsg", errMsg)
			//	utility.PrintLog(nil, bcncommon.SystemLogInfo, "Validator()-->GetMmbInfo mmbInfo", mmbInfo)
			//	c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "회원 정보 조회 실패 - 토큰의 회원등록아이디"+tokenInfo.TokenMmbRegID))
			//  return
			// }

			tokenInfo.TokenMmbRegID = mmbInfo.MmbRegId

			c.Set("tokenInfo", tokenInfo)
			c.Set("mmbInfo", mmbInfo)

		} else if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], bcnmafiamem.TokenTypeB) == 0 {
			tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "errCd", errCd)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "errMsg", errMsg)

			if !tokenCheck {
				utility.PrintLog(nil, bcncommon.SystemLogInfo, "Validator(middleware)-->WebAppTokenCheck", "토큰이 유효하지 않습니다.")
				c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "토큰이 유효하지 않습니다."))
				return
			}

			c.Set("tokenInfo", tokenInfo)

		} else if len(c.Request.Header.Get(bcncommon.HeaderA)) == 0 {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "Validator(middleware)-->WebAppTokenCheck", "토큰이 유효하지 않습니다.")
			c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "토큰이 유효하지 않습니다."))
			return
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "Validator(middleware)-->WebAppTokenCheck", "토큰이 유효하지 않습니다.")
			c.AbortWithStatusJSON(400, utility.MakeHResultInfo("", "토큰이 유효하지 않습니다."))
			return
		}
		c.Next()
	}
}
