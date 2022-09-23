package mafiamngapi

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"

	"bcapi/lib/utility"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 패키지 로드시 초기화
func init() {

}

// MafiaMngAPIApplyRoutes : app api applies router to the gin Engine
func MafiaMngAPIApplyRoutes(r *gin.RouterGroup) {

	// 로그인
	rgMngApiLg := r.Group("/lg")
	{
		rgMngApiLg.POST("/adminlogin", AdmnLgnReq) // W-MNG-LGI-01-001	로그인
	}

	// 공통
	//rgAppApiCom := r.Group("/com").Use(Validator())
	//{
	//	rgAppApiCom.POST("/memberinfo", MmbInfoInqReq)                                  // COM-02-001 회원 정보 조회
	//}

	//// 회원
	//rgAppApiMem := r.Group("/mem").Use(Validator())
	//{
	//	// 회원가입
	//	rgAppApiMem.POST("/memberstiplist", mmbStplListReq) // MEM-01-001 회원 약관 목록 조회
	//}

	// NFT
	rgAppApiNft := r.Group("/nft").Use(Validator())
	{
		rgAppApiNft.POST("/maficardlistinquiry", MafCrdListReq) // W-MNG-NFT-01-001	마피아 카드 목록 조회
	}

	//// 카르텔
	//rgAppApiCart := r.Group("/cart").Use(Validator())
	//{
	//	// 카르텔 개설
	//	rgAppApiCart.POST("/cartlregrequest", CartRegReq) // CART-21-003 카르텔 등록 요청
	//}
}

// GetMngMemInfo : 관리자 정보 조회
func GetMngMemInfo(db *gorm.DB, pTokenMmbRegID string, pMmbNo string) (bool, string, string, bmlmafiamem.MmbInfo) {
	var (
		mmbInfo bmlmafiamem.MmbInfo
	)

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
				utility.PrintLog(bcncommon.SystemLogInfo, "Validator()-->WebAppTokenCheck", "p토큰이 유효하지 않습니다.")
				c.AbortWithStatus(400)
				return
			}

			// c.Request.Body 복사
			ByteBody, _ := ioutil.ReadAll(c.Request.Body)
			c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(ByteBody))

			utility.PrintLog(bcncommon.SystemLogDebug, "Validator()--> PATH", c.FullPath(), "\nValidator()-->ByteBody\n", string(ByteBody))

			type D struct {
				MemberNumber string `json:"member_number"`
			}

			type WrapedD struct {
				D D `json:"d"`
			}

			var wrapedD WrapedD
			err := json.Unmarshal(ByteBody, &wrapedD)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "Validator()-->Unmarshal", err.Error())
				c.AbortWithStatus(400)
				return
			}

			// 회원 정보 조회
			resultFlag, errCd, errMsg, mmbInfo := GetMngMemInfo(db, tokenInfo.TokenMmbRegID, wrapedD.D.MemberNumber)
			if !resultFlag {
				utility.PrintLog(bcncommon.SystemLogError, "Validator()-->GetMmbInfo resultFlag", resultFlag)
				utility.PrintLog(bcncommon.SystemLogError, "Validator()-->GetMmbInfo errCd", errCd)
				utility.PrintLog(bcncommon.SystemLogError, "Validator()-->GetMmbInfo errMsg", errMsg)
				utility.PrintLog(bcncommon.SystemLogError, "Validator()-->GetMmbInfo mmbInfo", mmbInfo)
				c.AbortWithStatus(400)
				return
			}

			c.Set("tokenInfo", tokenInfo)
			c.Set("mmbInfo", mmbInfo)

		} else if strings.Compare(c.Request.Header.Get(bcncommon.HeaderA)[:1], "b") == 0 {
			tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
			utility.PrintLog(bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
			utility.PrintLog(bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
			utility.PrintLog(bcncommon.SystemLogDebug, "errCd", errCd)
			utility.PrintLog(bcncommon.SystemLogDebug, "errMsg", errMsg)

			if !tokenCheck {
				utility.PrintLog(bcncommon.SystemLogInfo, "Validator()-->WebAppTokenCheck", "b토큰이 유효하지 않습니다.")
				c.AbortWithStatus(400)
				return
			}

			// c.Request.Body 복사
			ByteBody, _ := ioutil.ReadAll(c.Request.Body)
			c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(ByteBody))

			utility.PrintLog(bcncommon.SystemLogDebug, "Validator()--> PATH", c.FullPath(), "\nValidator()-->ByteBody\n", string(ByteBody))

			c.Set("tokenInfo", tokenInfo)
			utility.PrintLog(bcncommon.SystemLogDebug, "tokenInfo", c.MustGet("tokenInfo"))

		} else if len(c.Request.Header.Get(bcncommon.HeaderA)) == 0 {
			utility.PrintLog(bcncommon.SystemLogError, "Validator()-->HeaderA", "토큰이 유효하지 않습니다. 토큰 누락.")
			c.AbortWithStatus(400)
			return
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "Validator()-->HeaderA", "토큰이 유효하지 않습니다. 토큰 확인이 안되는 오류.")
			c.AbortWithStatus(400)
			return
		}

		c.Next()
	}
}
