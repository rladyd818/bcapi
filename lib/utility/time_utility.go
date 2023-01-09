package utility

import (
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	"errors"
	"fmt"
	"time"
)

// GetCurTime : ruturn time layout string
// Format : "2006-01-02 08:30:00.000000000"  "2006-01-02 15:04:05.000000000" time.RFC1123
func GetCurTime(pFormatLayout string) string {
	dt := time.Now()
	retVal := dt.Format(pFormatLayout)
	return retVal
}

// GetSessionTime : ruturn time layout string
// Format : "2006-01-02 08:30:00.000000000"  "2006-01-02 15:04:05.000000000" time.RFC1123
func GetSessionTime(pFormatLayout string) string {
	dt := time.Now()
	dEndDt := dt.Add(time.Hour * 24)
	retVal := dEndDt.Format(pFormatLayout)
	return retVal
}

func GetKSTNow() (kstNow time.Time, err error) {
	var (
		layout = "2006-01-02 15:04:05.000"
		loc    *time.Location
	)

	loc, err = time.LoadLocation(bcnmafiacart.TmLocation)
	if err != nil {
		err = errors.New("time.LoadLocation(bcnmafiacart.TmLocation)" + err.Error())
		return
	}

	kstNow, err = time.ParseInLocation(layout, time.Now().String(), loc)
	if err != nil {
		err = errors.New("time.Parse(layout, tStr)" + err.Error())
		return
	}
	return
}

func unixMilli(t time.Time) int64 {
	return t.Round(time.Millisecond).UnixNano() / (int64(time.Millisecond) / int64(time.Nanosecond))
}

func makeTimestampMilli() int64 {
	return unixMilli(time.Now())
}

func nowAsUnixMilliseconds() {
	fmt.Println(time.Now().Round(time.Millisecond).UnixNano() / 1e6)
}

// GetCurTimeUTC : UTC 타임존 설정된 시간 조회
// func GetCurTimeUTC() time.Time {
// 	loc, err := time.LoadLocation("Indian/Antananarivo")
// 	if err != nil {
// 		return time.Now()
// 	}
// 	return string(time.Now().In(loc))
// }
