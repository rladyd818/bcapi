package mafiamngapi

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"strings"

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

	// 로그인
	rgMngApiLg := r.Group("/lg")
	{
		rgMngApiLg.POST("/adminlogin", AdmnLgnReq) // W-MNG-LGI-01-001	로그인
	}

	// 공통
	rgAppApiCom := r.Group("/com").Use(Validator())
	{
		rgAppApiCom.POST("/screenbasicinfoinquiryrequest", ScrnBascInfoInqReq) // 화면 기준정보 조회 요청
	}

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
func GetMngMemInfo(db *gorm.DB, pTokenAdmnRegID string, pAdmnNo string) (bool, string, string, bmlmafiamngmnglgm.AdmnInfo) {
	var (
		admnInfo bmlmafiamnglgn.AdmnInfo
	)

	// 회원상태코드 : 가입완료
	dAdmnInfo := db.Select(`
			admn_reg_id, 
			admn_no, 
			admn_nm, 
			lgn_id, 
			lgn_pwd, 
			admn_st_cd, 
			eml, 
			cphone_no, 
			nrst_condt
				`)
	dAdmnInfo = dAdmnInfo.Table(`(SELECT
					admn_reg_id, 
					admn_no, 
					admn_nm, 
					lgn_id, 
					lgn_pwd, 
					admn_st_cd, 
					eml, 
					cphone_no, 
					nrst_condt
		FROM admn_info
		WHERE admn_reg_id = ?
		AND admn_st_cd = 'MG00100002') ai`, pTokenAdmnRegID)
	dAdmnInfo = dAdmnInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MG001' AND use_yn = 'Y') cc1 ON cc1.com_cd = ai.admn_st_cd")
	dAdmnInfo = dAdmnInfo.Where("ai.admn_no = ?", pAdmnNo)

	// 회원 정보 검색
	if err := dAdmnInfo.Find(&admnInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcncommon.E000100001, bcncommon.E000100001Msg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, admnInfo
	}

	if len(admnInfo.AdmnRegId) == 0 {
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, admnInfo
	}

	return true, "", "", admnInfo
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
