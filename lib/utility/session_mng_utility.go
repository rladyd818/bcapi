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
	nowTimeString, err = convertTimeToLocationDateTimeString(time.Now(), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenSource, encToken, tokenExpireDateTimeString, false, "", err.Error()
	}

	// 세션만료시간
	expireDuration = time.Duration(SessionAdminExpireTime) * SessionAdminExpireTimeDuration

	// 발급하는 토큰의 만료시간
	tokenExpireDateTimeString, err = convertTimeToLocationDateTimeString(time.Now().Add(expireDuration), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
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

// MngTokenCheck : WebAppTokenCheck 앱 토큰 체크와 로직이 동일하지만 오류코드와 일부 상수, 함수명이 다름
// '다른부분!!!!!!' 으로 앱과 다른부분임을 표시함
func MngTokenCheck(pTkn string) (bmlmafiamngcommon.MngTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlmafiamngcommon.MngTokenInfo

		nowTime                   time.Time     // 현재시간
		expireTime                time.Time     // 토큰만료시간
		expireDuration            time.Duration // 연장할 시간
		tokenExpireDateTimeString string        // 연장된 시간 문자열

		aesDecVal, aesErr string // 토큰키 복호화 반환 정보
		errCd, errMsg     string // 보안토큰 문자열 구조체 변환 정보
		resultFlag        bool

		errLogEnc *ErrNCode
		err       error
	)

	errLogEnc = NewEnc(nil, bcncommon.SystemLogInfo)

	// 토큰이 없으면 오류
	if len(pTkn) < 1 {
		errLogEnc.SetTag("WebAppTokenCheck --> len(pTkn) > 0").
			SetErrCode(bcncommon.E000100001, "토큰 정보 없음", bcncommon.E000100001Msg).
			SetErr(nil).
			Logfs("pTkn", pTkn)
		return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
	}

	// Redis 보안토큰 조회
	var redisTokenInfo bmlmafiacommon.RedisTokenInfo
	redisTokenInfoData := &redisTokenInfo
	rClient := RedisInit()
	defer rClient.Close()

	// Redis 보안토큰 조회
	err = rClient.GetKey(pTkn, redisTokenInfoData)
	if err != nil {
		// 레디스에 조회하여 값이 없는 경우
		if err == redis.Nil {
			errLogEnc.SetTag("MngTokenCheck --> rClient.GetKey()").
				SetErrCode(bcncommon.E000100001, "Redis 보안토큰이 존재하지 않음", bcncommon.E000100001Msg).
				SetErr(err).
				Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		} else
		// 그 이외의 오류
		if err != nil {
			errLogEnc.SetTag("MngTokenCheck --> rClient.GetKey()").
				SetErrCode(bcncommon.E000100001, "Redis 보안토큰 조회 오류", bcncommon.E000100001Msg).
				SetErr(err).
				Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}
	}

	// 레디스토큰정보에 토큰정보 존재여부 확인
	if len(redisTokenInfoData.TokenInfo) < 1 {
		errLogEnc.SetTag("MngTokenCheck --> len(redisTokenInfoData.TokenInfo) < 1").
			SetErrCode(bcncommon.E000100012, "Redis 토큰 정보 없음", bcncommon.E000100012Msg).
			Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

		return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
	}

	{ // 토큰키의 복호화
		aesDecVal, aesErr = Ase256cbcDec(pTkn[1:], bcnmafiacommon.MngAesKey)
		if strings.Compare(aesErr, "err") == 0 {
			errLogEnc.SetTag("MngTokenCheck --> Ase256cbcDec()").
				SetErrCode(bcncommon.E000100013, "토큰 복호화 오류", bcncommon.E000100013Msg).
				SetErr(errors.New(aesErr)).
				Logfs("pTkn", pTkn)
			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		// 값이 없으면 오류
		if len(aesDecVal) < 1 {
			errLogEnc.SetTag("WebAppTokenCheck --> Ase256cbcDec()").
				SetErrCode(bcncommon.E000100001, "복호화 후 값이 없음", bcncommon.E000100001Msg).
				Logfs("pTkn", pTkn)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		// 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
		if strings.Compare(aesDecVal, redisTokenInfoData.TokenInfo) != 0 {
			errLogEnc.SetTag("WebAppTokenCheck --> strings.Compare(pTkn, redisTokenInfoData.TokenInfo) != 0").
				SetErrCode(bcncommon.E000100001, "Redis 보안토큰 오류 - 토큰발급시 발급된 토큰키가 레디스에 잘못 저장됨", bcncommon.E000100001Msg).
				SetErr(err).
				Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		// 보안토큰 문자열 구조체 변환
		// TODO 다른부분!!!!!!
		tokenInfo, resultFlag, errCd, errMsg = MngTokenInfoSplit(aesDecVal)
		if !resultFlag {
			errLogEnc.SetTag("MngTokenCheck --> TokenInfoSplit(aesDecVal)").
				SetErrCode(errCd, "요청토큰의 보안토큰 문자열을 구조체로 변환 실패", errMsg).
				SetErr(nil).
				Logfs("aesDecVal", aesDecVal)
			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}
	}

	{ // 토큰만료 검사 및 처리
		// 현재시간
		nowTime, err = getNowLocationDateTime(time.Now(), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
		if err != nil {
			errLogEnc.SetTag("MngTokenCheck-->getNowLocationDateTime()").
				SetErrCode(bcncommon.E000100004, "get now time failed", bcncommon.E000100004Msg).
				SetErr(err).
				Logfs("time.Now()", time.Now())

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		// 레디스에 만료시간이 없다면
		if len(redisTokenInfoData.TokenExpireDateTime) < 1 {

			var (
				tokenGenerationTime            time.Time // 토큰생성시간
				tokenFirstExpireDateTime       time.Time // 토큰 발행시간으로부터의 만료시간
				tokenFirstExpireDateTimeString string
			)

			// 발급시간을 기준으로 만료시간 초과를 체크하여 토큰만료처리
			// 토큰 발행시간
			tokenGenerationTime, err = convertStringToLocationDateTime(tokenInfo.TokenTimeStamp, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck --> convertStringToLocationDateTime(tokenInfo.TokenTimeStamp)").
					SetErrCode(bcncommon.E000100001, "레디스 토큰 만료시간 없을 때, 토큰 발급시간 조회 오류", bcncommon.E000100001Msg).
					Logfs("tokenGenerationTime", tokenGenerationTime)

				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 세션만료시간
			expireDuration = time.Duration(SessionAdminExpireTime) * SessionAdminExpireTimeDuration

			// 토큰 발행시간으로부터의 만료시간
			tokenFirstExpireDateTime, err = getNowLocationDateTime(tokenGenerationTime.Add(expireDuration), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck --> convertStringToLocationDateTime(tokenInfo.TokenTimeStamp)").
					SetErrCode(bcncommon.E000100001, "레디스 토큰 만료시간 없을 때, 토큰 발행시간으로부터의 만료시간 계산 오류", bcncommon.E000100001Msg).
					Logfs("tokenFirstExpireDateTime", tokenFirstExpireDateTime)

				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 토큰 발행시간으로부터의 만료시간 문자열 변환
			tokenFirstExpireDateTimeString, err = convertTimeToLocationDateTimeString(tokenFirstExpireDateTime, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck --> convertTimeToLocationDateTimeString(tokenFirstExpireDateTime)").
					SetErrCode(bcncommon.E000100001, "레디스 토큰 만료시간 없을 때, 토큰 발행시간으로부터의 만료시간 변환 오류", bcncommon.E000100001Msg).
					Logfs("tokenFirstExpireDateTimeString", tokenFirstExpireDateTimeString)

				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 토큰만료시간을 토큰최초생성시간으로부터의 만료시간으로 대입하여주고, 아래에서 만료여부를 검사 후 그 시간을 레디스에 저장해 줌
			redisTokenInfoData.TokenExpireDateTime = tokenFirstExpireDateTimeString
		}

		expireTime, err = convertStringToLocationDateTime(redisTokenInfoData.TokenExpireDateTime, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
		if err != nil {
			errLogEnc.SetTag("MngTokenCheck-->convertStringToLocationDateTime()").
				SetErrCode(bcncommon.E000100019, "get redis token expired time failed", bcncommon.E000100019Msg).
				SetErr(err).
				Logfs("redisTokenInfoData.TokenExpireDateTime", redisTokenInfoData.TokenExpireDateTime)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		PrintLog(nil, bcncommon.SystemLogDebug, "MngTokenCheck-->CHECK!! Expire", "nowTime", nowTime, "expireTime", expireTime, "nowTime.After(expireTime)", nowTime.Before(expireTime))
		// 만료시간 >= 현재시간 --> 토큰만료
		if nowTime.After(expireTime) {

			// 토큰 삭제 - 삭제 실패해도 무시
			err = rClient.DelKey(pTkn)
			if err != nil {
				PrintLog(nil, bcncommon.SystemLogDebug, "MngTokenCheck-->rClient.DelKey(pTkn)", "del redis token", err.Error())
			}

			return tokenInfo, false, bcncommon.E000100002, bcncommon.E000100002Msg
		}

		{ // 만료시간 < 현재시간 --> 토큰만료시간 갱신
			// 시간 연장 = 현재시간 + 세션만료시간
			// TODO 다른부분!!!!!!
			expireDuration = time.Duration(SessionAdminExpireTime) * SessionAdminExpireTimeDuration
			tokenExpireDateTimeString, err = convertTimeToLocationDateTimeString(time.Now().Add(expireDuration), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
			if err != nil {
				errLogEnc.SetTag("MngTokenCheck-->convertTimeToLocationDateTimeString()").
					SetErrCode(bcncommon.E000100017, "get redis token expire extend time string failed", bcncommon.E000100017Msg).
					SetErr(err).
					Logfs("SessionAdminExpireTime", SessionAdminExpireTime, "SessionAdminExpireTimeDuration", SessionAdminExpireTimeDuration, "expireDuration", expireDuration)

				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 연장된 토큰 만료시간 업데이트(덮어씌움)
			rClient := RedisInit()
			defer rClient.Close()
			newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
				TokenInfo:           redisTokenInfoData.TokenInfo,
				RsaPrivateKey:       "",
				RsaPublicKey:        "",
				AppRsaPublicKey:     "",
				SessionAesKey:       "",
				CurCntnHr:           "",
				TokenExpireDateTime: tokenExpireDateTimeString,
			}
			err = rClient.SetKey(pTkn, &newRedisTokenInfo, 0) //time.Minute*1
			if err != nil {
				errLogEnc.SetTag("MngTokenCheck-->rClient.SetKey()").
					SetErrCode(bcncommon.E000100017, "set redis token expired time failed", bcncommon.E000100017Msg).
					SetErr(err).
					Logfs("pTkn", pTkn, "newRedisTokenInfo", newRedisTokenInfo)

				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			{ // 저장된 만료시간 확인을 위한 레디스 조회
				err = rClient.GetKey(pTkn, redisTokenInfoData)
				if err != nil {
					errLogEnc.SetTag("MngTokenCheck-->rClient.GetKey()").
						SetErrCode(bcncommon.E000100005, "get redis token failed", bcncommon.E000100005Msg).
						SetErr(err).
						Logfs("pTkn", pTkn, "newRedisTokenInfo", newRedisTokenInfo)

					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}

				// 토큰만료시간 검증
				if strings.Compare(tokenExpireDateTimeString, redisTokenInfoData.TokenExpireDateTime) != 0 {
					errLogEnc.SetTag("WebAppTokenCheck --> strings.Compare(tokenExpireDateTimeString, redisTokenInfoData.TokenExpireDateTime) != 0").
						SetErrCode(bcncommon.E000100006, "Redis 보안토큰 검증 토큰만료시간 저장 오류", bcncommon.E000100006Msg).
						Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)
					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}

				// 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
				if strings.Compare(aesDecVal, redisTokenInfoData.TokenInfo) != 0 {
					errLogEnc.SetTag("WebAppTokenCheck --> strings.Compare(pTkn, redisTokenInfoData.TokenInfo) != 0").
						SetErrCode(bcncommon.E000100001, "Redis 보안토큰 검증 오류 - 토큰발급시 발급된 토큰키가 레디스에 잘못 저장됨", bcncommon.E000100001Msg).
						Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				} else {
					// 최종 검증깢 완료하여 정상 반환
					return tokenInfo, true, "", ""
				}
			}
		}
	}
}

// convertStringToLocationDateTime 시간 문자열로 location 적용한 시간 가져오기
func convertStringToLocationDateTime(t, location, format string) (time.Time, error) {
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

// convertTimeToLocationDateTimeString location 적용한 시간 가져오기
func convertTimeToLocationDateTimeString(t time.Time, location, format string) (string, error) {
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
	MngTknType TokenMngSplitIdx = iota
	AdmnNo
	AdmnRegId
	AdmnCntnIp
	AuthGrpCd
	MngTimestamp
)

// MngTokenInfoSplit : 토큰 split 처리하여 구조체로 리턴
func MngTokenInfoSplit(pToken string) (bmlmafiamngcommon.MngTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlmafiamngcommon.MngTokenInfo
		tokenTime time.Time
		err       error
	)

	spltVal := strings.Split(pToken, "||")
	tokenInfo.TokenType = strings.TrimSpace(spltVal[MngTknType])
	tokenInfo.TokenAdmnNo = strings.TrimSpace(spltVal[AdmnNo])
	tokenInfo.TokenAdmnRegId = strings.TrimSpace(spltVal[AdmnRegId])
	tokenInfo.TokenAdmnCntnIp = strings.TrimSpace(spltVal[AdmnCntnIp])
	tokenInfo.TokenAuthGrpCd = strings.TrimSpace(spltVal[AuthGrpCd])
	tokenInfo.TokenTimeStamp = strings.TrimSpace(spltVal[MngTimestamp])

	// 토큰 발행시간
	tokenTime, err = convertStringToLocationDateTime(tokenInfo.TokenTimeStamp, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenInfo, false, "", err.Error()
	}

	// 토큰 발행시간과의 차이
	tokenInfo.TokenTimeGap = tokenTime.Sub(time.Now())

	return tokenInfo, true, "", ""
}
