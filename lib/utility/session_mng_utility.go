package utility

import (
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	"errors"
	"github.com/go-redis/redis"
	"strings"
	"time"

	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"

	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
)

var (
	// 토큰타입
	TokenTypeT = "t" // 인가 전 서비스 이용을 위한 인증용 토큰임. 회원 정보는 없어야 하는 API 에서만 사용됨.
	TokenTypeP = "p" // 서비스 이용을 위한 API 사용 인가된 토큰

	// 관리자 세션시간 관련
	SessionAdminExpireTime         int64         = 1         // 관리자 세션 만료시간
	SessionAdminExpireTimeDuration time.Duration = time.Hour // 관리자 세션 만료시간 단위
)

// MakeMngToken :pAdmnNo(관리자번호), pAdmnRegId(관리자등록ID), pAdmnCntnIp(관리자접속IP), pAuthGrpCd(권한그룹코드), pTimeStamp(접속시간)
func MakeMngToken(db *gorm.DB, pTknType string, pAdmnNo string, pAdmnRegId string, pAdmnCntnIp string, pAuthGrpCd string) (string, string, string, bool, string, string) {

	var (
		tokenSource               string        = ""
		encToken                  string        = ""
		nowTimeString             string        = "" // 현재시간
		tokenExpireDateTimeString string        = "" // 반환할 토큰 만료시간
		expireDuration            time.Duration      // 계산할 토큰 만료시간
		err                       error
	)

	// 현재시간
	nowTimeString, err = getNowLocationDateTimeString(time.Now(), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenSource, encToken, tokenExpireDateTimeString, false, "", err.Error()
	}

	// 현재시간 + 세션만료시간
	expireDuration = time.Duration(SessionAdminExpireTime) * SessionAdminExpireTimeDuration
	tokenExpireDateTimeString, err = getNowLocationDateTimeString(time.Now().Add(expireDuration), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenSource, encToken, tokenExpireDateTimeString, false, "", err.Error()
	}

	parts := []string{
		pTknType,      // 토큰타입[0]
		pAdmnNo,       // 관리자번호[1]
		pAdmnRegId,    // 관리자등록ID[2]
		pAdmnCntnIp,   // 관리자접속IP[3]
		pAuthGrpCd,    // 권한그룹코드[4]
		nowTimeString, // timestamp[5] (토큰 발행시간)
		"nil"}
	tokenSource = strings.Join(parts, "||")
	encToken = pTknType + Ase256cbcEnc(tokenSource, bcnmafiacommon.MngAesKey)

	PrintLog(nil, bcncommon.SystemLogDebug, "MakeMngToken-->tokenSource", tokenSource)
	PrintLog(nil, bcncommon.SystemLogDebug, "MakeMngToken-->encToken", encToken)

	return tokenSource, encToken, tokenExpireDateTimeString, true, "", ""
}

// MngTokenCheck :
func MngTokenCheck(pTkn string) (bmlmafiamngcommon.MngTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlmafiamngcommon.MngTokenInfo

		nowTime                   time.Time     // 현재시간
		expireTime                time.Time     // 토큰만료시간
		regTime                   time.Time     // 토큰발급시간
		regExpireTime             time.Time     // 토큰발급 후 최초 만료시간
		expireDuration            time.Duration // 연장할 시간
		tokenExpireDateTimeString string        // 연장된 시간 문자열

		errLogEnc *ErrNCode
		err       error
	)

	errLogEnc = NewEnc(nil, bcncommon.SystemLogDebug)

	if len(pTkn) > 0 {

		// Redis 보안토큰 조회
		var redisTokenInfo bmlmafiacommon.RedisTokenInfo
		redisTokenInfoData := &redisTokenInfo
		rClient := RedisInit()
		defer rClient.Close()

		// Redis 보안토큰 조회
		err = rClient.GetKey(pTkn, redisTokenInfoData)
		if err == redis.Nil {

			{ // 토큰 조회에 실패하였다면 토큰이 없는 경우임. 이 때는 요청정보의 토큰을 파싱하여 발행시간이 만료시간보다 큰 경우 오래된 토큰이므로 만료로 간주

				// 값이 존재하면 복호화
				aesDecVal, aesErr := Ase256cbcDec(pTkn[1:], bcnmafiacommon.MngAesKey)
				if strings.Compare(aesErr, "err") == 0 {
					errLogEnc.SetTag("WebAppTokenCheck --> Ase256cbcDec()").
						SetErrCode(bcncommon.E000100013, "토큰 복호화 오류", bcncommon.E000100013Msg).
						SetErr(errors.New(aesErr)).
						Logfs("pTkn", pTkn)
					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}

				// 보안토큰 문자열 구조체 변환
				tokenInfo, resultFlag, errCd, errMsg := MngTokenInfoSplit(aesDecVal)
				if !resultFlag {
					errLogEnc.SetTag("WebAppTokenCheck --> TokenInfoSplit(aesDecVal)").
						SetErrCode(errCd, "요청토큰의 보안토큰 문자열을 구조체로 변환 실패", errMsg).
						SetErr(nil).
						Logfs("aesDecVal", aesDecVal)
					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}

				// 현재시간
				nowTime, err = getNowLocationDateTime(time.Now(), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
				if err != nil {
					PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->getNowLocationDateTime()", "get now time failed", err.Error())
					return tokenInfo, false, bcncommon.E000100004, bcncommon.E000100004Msg
				}

				// 토큰발급시간
				regTime, err = convertLStringToocationDateTime(tokenInfo.TokenTimeStamp, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
				if err != nil {
					PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->convertLStringToocationDateTime()", "get redis token expired time failed", err.Error())
					return tokenInfo, false, bcncommon.E000100019, bcncommon.E000100019Msg
				}

				expireDuration = time.Duration(SessionAdminExpireTime) * SessionAdminExpireTimeDuration
				regExpireTime = regTime.Add(expireDuration)
				if nowTime.After(regExpireTime) {
					errLogEnc.SetTag("WebAppTokenCheck --> Ase256cbcDec()").
						SetErrCode(bcncommon.E000100002, "토큰이 레디스에 없어서 토큰정보의 발급시간에서 만료시간을 더한 시간을 초과한 경우 만료로 치부", bcncommon.E000100002Msg).
						SetErr(errors.New(aesErr)).
						Logfs("pTkn", pTkn)
					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}

			}

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()

		} else if err != nil {
			PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->rClient.GetKey(pTkn, redisTokenInfoData)", "get redis token failed", err.Error())
			errLogEnc.SetTag("MngTokenCheck --> rClient.GetKey()").
				SetErrCode(bcncommon.E000100001, "Redis 보안토큰 조회 오류", bcncommon.E000100001Msg).
				SetErr(err).
				Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		if len(redisTokenInfo.TokenInfo) <= 0 {
			PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck-->len(redisTokenInfo.TokenInfo) > 0", "Redis 토큰 정보 없음")
			return tokenInfo, false, bcncommon.E000100012, bcncommon.E000100012Msg
		} else {

			// 값이 존재하면 복호화
			aesDecVal, aesErr := Ase256cbcDec(pTkn[1:], bcnmafiacommon.MngAesKey)
			if strings.Compare(aesErr, "err") == 0 {
				errLogEnc.SetTag("WebAppTokenCheck --> Ase256cbcDec()").
					SetErrCode(bcncommon.E000100013, "토큰 복호화 오류", bcncommon.E000100013Msg).
					SetErr(errors.New(aesErr)).
					Logfs("pTkn", pTkn)
				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 보안토큰 문자열 구조체 변환
			tokenInfo, resultFlag, errCd, errMsg := MngTokenInfoSplit(aesDecVal)
			if !resultFlag {
				errLogEnc.SetTag("WebAppTokenCheck --> TokenInfoSplit(aesDecVal)").
					SetErrCode(errCd, "요청토큰의 보안토큰 문자열을 구조체로 변환 실패", errMsg).
					SetErr(nil).
					Logfs("aesDecVal", aesDecVal)
				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			{ // 토큰만료 검사 및 처리
				// 현재시간
				nowTime, err = getNowLocationDateTime(time.Now(), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
				if err != nil {
					PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->getNowLocationDateTime()", "get now time failed", err.Error())
					return tokenInfo, false, bcncommon.E000100004, bcncommon.E000100004Msg
				}

				expireTime, err = convertLStringToocationDateTime(redisTokenInfoData.TokenExpireDateTime, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
				if err != nil {
					PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->convertLStringToocationDateTime()", "get redis token expired time failed", err.Error())
					return tokenInfo, false, bcncommon.E000100019, bcncommon.E000100019Msg
				}

				PrintLog(nil, bcncommon.SystemLogDebug, "MngTokenCheck-->CHECK!! Expire", "nowTime", nowTime, "expireTime", expireTime, "nowTime.Before(expireTime)", nowTime.Before(expireTime))
				// 만료시간 < 현재시간 --> 토큰만료시간 갱신
				if nowTime.Before(expireTime) {

					// 시간 연장 = 현재시간 + 세션만료시간
					expireDuration = time.Duration(SessionAdminExpireTime) * SessionAdminExpireTimeDuration
					tokenExpireDateTimeString, err = getNowLocationDateTimeString(time.Now().Add(expireDuration), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
					if err != nil {
						PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->getNowLocationDateTimeString()", "get redis token expire extend time string failed", err.Error())
						return tokenInfo, false, bcncommon.E000100017, bcncommon.E000100017Msg
					}

					// 연장된 토큰 만료시간 업데이트(덮어씌움)
					rClient := RedisInit()
					defer rClient.Close()
					newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
						TokenInfo:           redisTokenInfo.TokenInfo,
						RsaPrivateKey:       "",
						RsaPublicKey:        "",
						AppRsaPublicKey:     "",
						SessionAesKey:       "",
						TokenExpireDateTime: tokenExpireDateTimeString,
					}
					err = rClient.SetKey(pTkn, &newRedisTokenInfo, 0) //time.Minute*1
					if err != nil {
						PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->rClient.SetKey(pTkn, &newRedisTokenInfo, 0)", "set redis token expired time failed", err.Error())
						return tokenInfo, false, bcncommon.E000100017, bcncommon.E000100017Msg
					}

					// 저장된 만료시간 확인을 위한 레디스 조회
					err = rClient.GetKey(pTkn, redisTokenInfoData)
					if err != nil {
						PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->rClient.GetKey(pTkn, redisTokenInfoData)", "get redis token failed", err.Error())
						return tokenInfo, false, bcncommon.E000100005, bcncommon.E000100005Msg
					}
					PrintLog(nil, bcncommon.SystemLogDebug, "MngTokenCheck-->EXTENDED TIME!!", "redisTokenInfoData", redisTokenInfoData)
					if strings.Compare(tokenExpireDateTimeString, redisTokenInfoData.TokenExpireDateTime) != 0 {
						errLogEnc.SetTag("WebAppTokenCheck --> strings.Compare(tokenExpireDateTimeString, redisTokenInfoData.TokenExpireDateTime) != 0").
							SetErrCode(bcncommon.E000100006, "토큰 복호화 오류", bcncommon.E000100006Msg).
							SetErr(errors.New(aesErr)).
							Logfs("pTkn", pTkn)
						return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
					}

				} else {
					// 만료시간 >= 현재시간 --> 토큰만료

					// 토큰 삭제
					err = rClient.DelKey(pTkn)
					if err != nil {
						PrintLog(nil, bcncommon.SystemLogDebug, "MngTokenCheck-->rClient.DelKey(pTkn)", "del redis token", err.Error())
					}

					return tokenInfo, false, bcncommon.E000100002, bcncommon.E000100002Msg
				}
			}

			if len(redisTokenInfo.TokenInfo) > 0 {
				return tokenInfo, true, "", ""
			} else {
				return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
		}
	} else {
		return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
}

// convertLStringToocationDateTime 시간 문자열로 location 적용한 시간 가져오기
func convertLStringToocationDateTime(t, location, format string) (time.Time, error) {
	var (
		loc   *time.Location
		rTime time.Time
		err   error
	)

	loc, err = time.LoadLocation(location)
	if err != nil {
		return rTime, err
	}

	rTime, err = time.ParseInLocation(format, t, loc)
	if err != nil {
		return rTime, err
	}

	return rTime, nil
}

// getNowLocationDateTime location 적용한 시간 가져오기
func getNowLocationDateTime(t time.Time, location, format string) (time.Time, error) {
	var (
		loc   *time.Location
		rTime time.Time
		err   error
	)

	loc, err = time.LoadLocation(location)
	if err != nil {
		return rTime, err
	}

	rTime, err = time.ParseInLocation(format, t.Format(format), loc)
	if err != nil {
		return rTime, err
	}

	return rTime, nil
}

// getNowLocationDateTimeString location 적용한 시간 가져오기
func getNowLocationDateTimeString(t time.Time, location, format string) (string, error) {
	var (
		loc   *time.Location
		rTime time.Time
		err   error
	)

	loc, err = time.LoadLocation(location)
	if err != nil {
		return "", err
	}

	rTime, err = time.ParseInLocation(format, t.Format(format), loc)
	if err != nil {
		return "", err
	}

	return rTime.Format(format), nil
}

// LogLevel log level
type TokenMngSplitIdx int

const (
	TknType TokenMngSplitIdx = iota
	AdmnNo
	AdmnRegId
	AdmnCntnIp
	AuthGrpCd
	Timestamp
)

// MngTokenInfoSplit : 토큰 split 처리하여 구조체로 리턴
func MngTokenInfoSplit(pToken string) (bmlmafiamngcommon.MngTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlmafiamngcommon.MngTokenInfo
		tokenTime time.Time
		err       error
	)

	spltVal := strings.Split(pToken, "||")
	tokenInfo.TokenType = strings.TrimSpace(spltVal[TknType])
	tokenInfo.TokenAdmnNo = strings.TrimSpace(spltVal[AdmnNo])
	tokenInfo.TokenAdmnRegId = strings.TrimSpace(spltVal[AdmnRegId])
	tokenInfo.TokenAdmnCntnIp = strings.TrimSpace(spltVal[AdmnCntnIp])
	tokenInfo.TokenAuthGrpCd = strings.TrimSpace(spltVal[AuthGrpCd])
	tokenInfo.TokenTimeStamp = strings.TrimSpace(spltVal[Timestamp])

	// 토큰 발행시간
	tokenTime, err = convertLStringToocationDateTime(tokenInfo.TokenTimeStamp, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenInfo, false, "", err.Error()
	}

	// 토큰 발행시간과의 차이
	tokenInfo.TokenTimeGap = tokenTime.Sub(time.Now())

	return tokenInfo, true, "", ""
}
