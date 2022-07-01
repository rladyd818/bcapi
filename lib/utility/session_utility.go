package utility

import (
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bytes"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
)

// MakeToken : pTknType(토큰타입), pCntnDvCd(접속구분코드), pMmbSocCertCd(회원소셜인증코드), pMmbNo(회원번호), pMmbRegID(회원등록ID), pMmbCntnIP(회원접속IP), pUDID(앱UDID)
func MakeToken(
	db *gorm.DB,
	pTknType string,
	pCntnDvCd string,
	pMmbSocCertCd string,
	pMmbNo string,
	pMmbRegID string,
	pMmbCntnIP string,
	pUDID string) (string, string, bool, string, string) {

	var (
		tokenSource string = ""
		encToken    string = ""
	)

	//switch pCntnDvCd {
	//case "CM00500001":
	//	pCntnDvCd = "A"
	//case "CM00500002":
	//	pCntnDvCd = "W"
	//case "CM00500003":
	//	pCntnDvCd = "M"
	//default:
	//}

	var byteBuff bytes.Buffer
	byteBuff.WriteString(pTknType) //토큰타입[0]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pCntnDvCd) //접속구분코드[1]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbSocCertCd) //회원소셜인증코드[2]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbNo) //회원번호[3]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbRegID) //회원등록ID[4]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbCntnIP) //회원접속IP[5]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pUDID) //앱UDID[6]
	byteBuff.WriteString("||")
	byteBuff.WriteString(GetCurTime(bcncommon.TimeFormatMili)) //timestamp[7]
	byteBuff.WriteString("||")
	byteBuff.WriteString("nil")
	byteBuff.WriteString("||")
	tokenSource = byteBuff.String()
	byteBuff.Reset()
	encToken = pTknType + Ase256cbcEnc(tokenSource, bcnmafiacommon.AesKey)

	PrintLog(bcncommon.SystemLogInfo, "MakeToken-->tokenSource", tokenSource)
	PrintLog(bcncommon.SystemLogInfo, "MakeToken-->encToken", encToken)

	return tokenSource, encToken, true, "", ""
}

// GetAndCheckWebAppToken - WebAppTokenCheck wrapper
func GetAndCheckWebAppToken(c *gin.Context) bmlmafiacommon.GetAndCheckWebAppTokenInfo {
	db := c.MustGet("db").(*gorm.DB)
	var resultH gin.H

	tokenInfo, tokenCheck, errCd, errMsg := WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	//if db.Error != nil {
	//}
	//tokenInfo := bmlmafiacommon.WebAppTokenInfo{}
	//tokenCheck := false
	//errCd := ""
	//errMsg := ""

	// 세션토큰 체크
	if !tokenCheck {
		// 오류 회신
		resultH = MakeHResultInfo(errCd, errMsg+" - 옳바르지 않은 토큰입니다.")
		ErrWithPrintLog(bcncommon.SystemLogInfo, errors.New(fmt.Sprintf(`회원가입 단계라면 마지막으로 갱신된 앱세션토큰을 이용해야 합니다. 갱신 전의 이전 앱세션토큰은 사용할 수 없습니다.
				통상적으로 회원가입 해당 단계에 맞는 앱세션토큰이 아닌 토큰으로 잘못 사용하였을 경우 발생합니다. 예를 들어 '닉네임 저장요청' API를 호출할 경우 'SMS 본인인증 결과 확인요청' API에서 발급받은 앱세션토큰을 이용하여 요청하여야 하지만,
				그 이전 단계인 '소셜 인증요청' API에서 발급받았떤 앱세션토큰을 이용하는 경우 발생하는 오류입니다.`)))
		c.JSON(http.StatusOK, resultH)
	}

	return bmlmafiacommon.GetAndCheckWebAppTokenInfo{
		TokenCheck: tokenCheck,
		ResultH:    resultH,
		TokenInfo:  tokenInfo,
	}
}

// WebAppTokenCheck :
func WebAppTokenCheck(db *gorm.DB, pTkn string) (bmlmafiacommon.WebAppTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlmafiacommon.WebAppTokenInfo
	)

	if len(pTkn) > 0 {
		// 값이 존재하면 복호화
		aesDecVal, aesErr := Ase256cbcDec(pTkn[1:], bcnmafiacommon.AesKey)
		if strings.Compare(aesErr, "err") == 0 {
			return tokenInfo, false, "", ""
		}

		// 보안토큰 문자열 구조체 변환
		tokenInfo, resultFlag, errCd, errMsg := TokenInfoSplit(aesDecVal)
		if !resultFlag {
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->resultFlag", resultFlag)
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->errCd", errCd)
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->errMsg", errMsg)
			return tokenInfo, false, errCd, errMsg
		}

		// Redis 보안토큰 조회
		var redisTokenInfo bmlmafiacommon.RedisTokenInfo
		redisTokenInfoData := &redisTokenInfo
		rClient := RedisInit()
		defer rClient.Close()
		err := rClient.GetKey(pTkn, redisTokenInfoData)
		if err != nil {
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->redisTokenInfoData", err.Error())
			return tokenInfo, false, "", ""
		}

		if len(redisTokenInfo.TokenInfo) > 0 {
			// 회원정보 조회
			if len(tokenInfo.TokenMmbRegID) > 20 {

				var mmbInfo bmlmafiamem.MmbInfo

				d1 := db.Select(`
					mmb_reg_id,
					mmb_st_cd,
					cc1.com_cd_nm as mmb_st_nm,
					mmb_no,
					nick,
					st_msg,
					korn_nm,
					eng_nm,
					birthdt,
					gndr_cd,
					cc2.com_cd_nm as gndr_nm,
					eml,
					cphone_cnty_no,
					cphone_no,
					pin_no,
					mmb_grd_cd,
					cc3.com_cd_nm as mmb_grd_nm,
					prof_nft_crd_reg_id,
					act_info_rlse_yn,
					ntrydt,
					wtddt,
					inactdt,
					moddt,
					modifr,
					sys_noti_notc,
					stk_notc,
					all_coment_notc
				`)
				d1 = d1.Table("mmb_info mi")
				d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
				d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
				d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")
				d1 = d1.Where("mi.mmb_reg_id = ?", "M20210525010203aBc1d")
				//d1 = d1.Where("mi.mmb_reg_id = ?", tokenInfo.TokenMmbRegID)

				// 정보 검색
				if err := d1.Find(&mmbInfo).Error; err != nil {
					PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck-->mmbInfo", err.Error())
					return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
				}
			}
			return tokenInfo, true, "", ""
		} else {
			return tokenInfo, false, "", ""
		}

	} else {
		return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

}

// TokenInfoSplit : 토큰 split 처리하여 구조체로 리턴
func TokenInfoSplit(pToken string) (bmlmafiacommon.WebAppTokenInfo, bool, string, string) {
	var tokenInfo bmlmafiacommon.WebAppTokenInfo

	spltVal := strings.Split(pToken, "||")
	tokenInfo.TokenType = strings.TrimSpace(spltVal[0])
	tokenInfo.TokenCntnDvCd = strings.TrimSpace(spltVal[1])
	tokenInfo.TokenMmbSocCertCd = strings.TrimSpace(spltVal[2])
	tokenInfo.TokenMmbNo = strings.TrimSpace(spltVal[3])
	tokenInfo.TokenMmbRegID = strings.TrimSpace(spltVal[4])
	tokenInfo.TokenMmbCntnIP = strings.TrimSpace(spltVal[5])
	tokenInfo.TokenUDID = strings.TrimSpace(spltVal[6])
	tokenInfo.TokenTimeStamp = strings.TrimSpace(spltVal[7])
	tokenTime, err := time.Parse(bcncommon.TimeFormatMili, tokenInfo.TokenTimeStamp)
	if err != nil {
		return tokenInfo, false, "", err.Error()
	}
	tokenInfo.TokenTimeGap = tokenTime.Sub(time.Now())

	return tokenInfo, true, "", ""
}
