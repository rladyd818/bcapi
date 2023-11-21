package bizmafiamngservice

import (
	bmlmafiamngtmp "bcapi/com/bizmodels/mafiamng/mngtmp"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"time"
)

// ChangeSessionExpireTime 세션 만료 시간 변경
func ChangeSessionExpireTime(db *gorm.DB, pRequest *bmlmafiamngtmp.ChangeSessionExpireTimeReq) (reply bmlmafiamngtmp.ChangeSessionExpireTimeReply, yn bool, errCd string, errMsg string) {
	//utility.SessionExpireSecondTime, _ = time.ParseDuration(pRequest.ExpireTimeSecond + "s")
	//return bmlmafiamem.ChangeSessionExpireTimeReply{
	//	ExpireTimeSecond: utility.SessionExpireSecondTime.String(),
	//}, true, "", ""
	var (
		err               error
		sessionExpireTime int64
	)

	sessionExpireTime, err = strconv.ParseInt(pRequest.ExpireTimeOfAdminToken, 0, 64)
	if err != nil {
		return
	}

	switch strings.ToLower(pRequest.ExpireTimeDurationOfAdminToken) {
	case "day":
		utility.SessionAdminExpireTimeDuration = 24 * time.Hour
	case "hour":
		utility.SessionAdminExpireTimeDuration = time.Hour
	case "minute":
		utility.SessionAdminExpireTimeDuration = time.Minute
	case "second":
		utility.SessionAdminExpireTimeDuration = time.Second
	default:
		utility.SessionAdminExpireTimeDuration = time.Hour
	}

	utility.SessionAdminExpireTime = sessionExpireTime

	reply.ExpireTimeOfAdminToken = strconv.FormatInt(utility.SessionAdminExpireTime, 10)
	reply.ExpireTimeDurationOfAdminToken = utility.SessionAdminExpireTimeDuration.String()

	return reply, true, "", ""
}
