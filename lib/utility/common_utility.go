package utility

import (
	"bytes"
	"crypto/sha512"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-sql-driver/mysql"
	"io"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"github.com/gin-gonic/gin"

	"github.com/gochain/gochain/v3/common/hexutil"
	logrus "github.com/sirupsen/logrus"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"github.com/hako/durafmt"
)

// 환경설정
const charset = "abcdefghijklmnopqrstuvwxyz" + "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const numberset = "0123456789"

var seededRand *rand.Rand = rand.New(rand.NewSource(time.Now().UnixNano()))

// MakeFileLogName :
func MakeFileLogName(pLogType string) string {
	var byteBuff bytes.Buffer
	var retVal string = ""
	curTime := GetCurTime("20060102") // 2006_01_21_15_04_05

	switch pLogType {
	case "SYS_LOG":
		byteBuff.WriteString("log")
		byteBuff.WriteString(curTime)
		retVal = byteBuff.String()
		byteBuff.Reset()
	case "ERR_LOG":
		byteBuff.WriteString("err")
		byteBuff.WriteString(curTime)
		retVal = byteBuff.String()
		byteBuff.Reset()
	case "API_LOG":
		byteBuff.WriteString("api")
		byteBuff.WriteString(curTime)
		retVal = byteBuff.String()
		byteBuff.Reset()
	default:
	}
	return retVal
}

// MakeFileLogPathName :
func MakeFileLogPathName(pLogType string, pLogPath string, pLogFileName string) string {
	var byteBuff bytes.Buffer
	var retVal string = ""
	switch pLogType {
	case "SYS_LOG":
		byteBuff.WriteString(pLogPath)
		byteBuff.WriteString("/")
		byteBuff.WriteString(pLogFileName)
		retVal = byteBuff.String()
		byteBuff.Reset()
	case "ERR_LOG":
		byteBuff.WriteString(pLogPath)
		byteBuff.WriteString("/")
		byteBuff.WriteString(pLogFileName)
		retVal = byteBuff.String()
		byteBuff.Reset()
	case "API_LOG":
		byteBuff.WriteString(pLogPath)
		byteBuff.WriteString("/")
		byteBuff.WriteString(pLogFileName)
		retVal = byteBuff.String()
		byteBuff.Reset()
	default:
	}
	return retVal
}

func GetTail(str string, div string) string {
	if str == "" {
		return ""
	}
	funcStrs := strings.Split(str, div)
	return funcStrs[len(funcStrs)-1]
}

func GetPathWithOutQueryParam(fullPath string) string {
	if fullPath == "" {
		return ""
	}
	funcStrs := strings.Split(fullPath, "?")

	path := funcStrs[0]

	return path
}

// SprintfLog example:
// SprintfLog(bcncommon.SystemLogDebug, "회원등록아이디 = %s, 회원등록번호 = %s", mmbInfo.MmbRegId, mmbInfo.MmbNo)
func SprintfLog(pLogMode bcncommon.SystemLogMode, format string, a ...any) {
	PrintLog(nil, pLogMode, format, a...)
	s := fmt.Sprintln(a...)
	_, err := io.WriteString(os.Stdout, s)
	if err != nil {
		fmt.Println("err WriteString failed")
	}
}

// InfoLog :
func InfoLog(args ...interface{}) {
	logrus.Info(args...)
}

// DebugLog :
func DebugLog(args ...interface{}) {
	logrus.Debug(args...)
}

// TraceLog :
func TraceLog(args ...interface{}) {
	logrus.Trace(args...)
}

// WarnLog :
func WarnLog(args ...interface{}) {
	logrus.Warn(args...)
}

// ErrorLog :
func ErrorLog(args ...interface{}) {
	logrus.Error(args...)
}

// BytesToString :
func BytesToString(b []byte) string {
	bh := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	sh := reflect.StringHeader{bh.Data, bh.Len}
	return *(*string)(unsafe.Pointer(&sh))
}

// MakeResultDetailInfo : API 회신
func MakeResultDetailInfo(pResultDivCd string, pResultCd string, pResultMessage string) bmlcommon.ComResultDetailInfo {
	var resultDeatilinfo bmlcommon.ComResultDetailInfo
	resultDeatilinfo = bmlcommon.ComResultDetailInfo{
		ResultDivCD:   pResultDivCd,
		ResultCD:      pResultCd,
		ResultMessage: pResultMessage,
	}
	return resultDeatilinfo
}

// GetSrvrTime: 서버시각 가져오기
// @Summary
// @Description
func GetSrvrTime(db *gorm.DB) (time.Time, string) {
	type dummy struct {
		SrvrTime time.Time `json:"-" gorm:"column:srvr_time"`
	}

	var reDb dummy
	var errMessage string = ""

	// row := db.Select("NOW() srvr_time").Table("dummy")
	// dummy 테이블로 인식되는 오류로 아래와 같이 수정함.
	row := db.Raw("select now() srvr_time")

	if err := row.Take(&reDb).Error; err != nil {
		PrintLog(nil, bcncommon.SystemLogInfo, "Error", err.Error())
		errMessage = err.Error()
	}

	return reDb.SrvrTime, errMessage
}

// CompareDates 두 시간을 비교하여 이전, 이후, 같음을 각각 -1, 1, 0 으로 반환
func CompareDates(date1, date2 time.Time) int {
	if date1.Before(date2) {
		return -1 // date1이 date2보다 이전
	} else if date1.After(date2) {
		return 1 // date1이 date2보다 이후
	}
	return 0 // date1과 date2가 같음
}

// GetMemScrtNoCre : 회원 보안번호 생성
// @Summary
// @Description
func GetMemScrtNoCre(db *gorm.DB, pNoLength int) (bool, string, string, string) {

	// db sequence 조회

	// 랜덤 문자/숫자 생성 : pNoLength - db sequence length

	// db sequence 랜덤 결합

	// db 중복 체크

	return true, "", "", MakeBizID("M", pNoLength)
}

// GetDbTimeTerm : 날짜와 날짜사이 차이 계산
// @Summary
// @Description
func GetDbTimeTerm(db *gorm.DB, pStrDateTime string, pEndDateTime string) (bmlcommon.DbTimeTerm, bool) {

	var (
		dbTimeTerm bmlcommon.DbTimeTerm
	)

	d := db.Select(`
	TIMESTAMPDIFF(SECOND, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_second,
	TIMESTAMPDIFF(MINUTE, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_minute,
	TIMESTAMPDIFF(HOUR, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_hour,
	TIMESTAMPDIFF(DAY, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_day,
	TIMESTAMPDIFF(WEEK, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_week,
	TIMESTAMPDIFF(MONTH, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_month,
	TIMESTAMPDIFF(QUARTER, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_quarter,
	TIMESTAMPDIFF(YEAR, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_year
	`)
	d = d.Table("dummy")
	if err := d.First(&dbTimeTerm).Error; err != nil {
		return dbTimeTerm, false
	}

	return dbTimeTerm, true
}

// MakeID :
func MakeID(pDivCd string) string {
	var byteBuff bytes.Buffer
	byteBuff.WriteString(pDivCd)
	byteBuff.WriteString(GetCurTime("20060102150405"))
	byteBuff.WriteString(RandomString(2, 5))
	retVal := byteBuff.String()
	return retVal
}

// CurDBtimeNumber :
func CurDBtimeNumber() string {
	var byteBuff bytes.Buffer
	byteBuff.WriteString(GetCurTime("20060102150405"))
	retVal := byteBuff.String()
	return retVal
}

// RandomString :
func RandomString(pDiv int, pLength int) string {
	var refChar string = ""

	switch pDiv {
	case 1:
		refChar = "0123456789"
	case 2:
		refChar = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	default:
		refChar = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	}

	var letters = []rune(refChar)

	retVal := make([]rune, pLength)
	for i := range retVal {
		retVal[i] = letters[rand.Intn(len(letters))]
	}

	PrintLog(nil, bcncommon.SystemLogInfo, "retVal", string(retVal))

	return string(retVal)
}

// CustumRandomString :
func CustumRandomString(pRendomChar string, pLength int) string {

	var letters = []rune(pRendomChar)

	retVal := make([]rune, pLength)
	for i := range retVal {
		retVal[i] = letters[rand.Intn(len(letters))]
	}

	return string(retVal)
}

// StringWithCharset :
func StringWithCharset(length int, charset string) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

// MakeStrRandom :
func MakeStrRandom(length int) string {
	return StringWithCharset(length, charset)
}

// NumberSet :
func NumberSet(length int, numberset string) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = numberset[seededRand.Intn(len(numberset))]
	}
	return string(b)
}

// MakeNumRandom :
func MakeNumRandom(length int) string {
	return NumberSet(length, numberset)
}

// RemoveLastNRunes 문자열의 마지막 n 글자를 제거하는 함수
func RemoveLastNRunes(s string, n int) string {
	// 제거할 글자 수 계산
	removedCount := 0
	for i := len(s); i > 0 && removedCount < n; {
		_, size := utf8.DecodeLastRuneInString(s[:i])
		i -= size
		removedCount++
	}
	return s[:len(s)-removedCount]
}

// TrimStringByBytes 바이트에 맞춰 뒤를 자르는 함수
func TrimStringByBytes(s string, limit int) string {
	// 문자열을 바이트 슬라이스로 변환
	bytes := []byte(s)

	// 문자열이 주어진 바이트 제한을 초과하는 경우 처리
	if len(bytes) > limit {
		// 주어진 바이트 제한까지 슬라이스하여 반환
		return string(bytes[:limit])
	}

	// 바이트 제한 이내인 경우에는 원래 문자열 그대로 반환
	return s
}

// TrimStringByCharacters 글자에 맞춰 뒤를 자르는 함수
func TrimStringByCharacters(s string, limit int) string {
	// 주어진 문자열의 길이를 문자 단위로 계산
	runeCount := utf8.RuneCountInString(s)

	// 문자 개수가 주어진 글자 제한을 초과하는 경우 처리
	if runeCount > limit {
		// 주어진 글자 제한까지 슬라이스하여 반환
		return string([]rune(s)[:limit])
	}

	// 글자 제한 이내인 경우에는 원래 문자열 그대로 반환
	return s
}

func stripSpaces(str string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			// if the character is a space, drop it
			return -1
		}
		// else keep it in the string
		return r
	}, str)
}

func stripChars(str, chr string) string {
	return strings.Map(func(r rune) rune {
		if strings.IndexRune(chr, r) < 0 {
			return r
		}
		return -1
	}, str)
}

func SpaceMap(str string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, str)
}

func SpaceFieldsJoin(str string) string {
	return strings.Join(strings.Fields(str), "")
}

func SpaceStringsBuilder(str string) string {
	var b strings.Builder
	b.Grow(len(str))
	for _, ch := range str {
		if !unicode.IsSpace(ch) {
			b.WriteRune(ch)
		}
	}
	return b.String()
}

// KornAmtTrnf : 금액을 한글금액 단위로 변환
func KornAmtTrnf(pAmt string) (string, string) {
	var (
		shortAmt  string
		kornAmtNm string
	)

	switch len(pAmt) {
	case 1:
		shortAmt = pAmt // 1
		kornAmtNm = "원"
	case 2:
		shortAmt = pAmt // 10
		kornAmtNm = "원"
	case 3:
		shortAmt = pAmt[:1] // 100
		kornAmtNm = "원"
	case 4:
		shortAmt = pAmt[:1] // 1,000
		kornAmtNm = "원"
	case 5:
		shortAmt = pAmt[:1] // 10,000
		kornAmtNm = "만원"
	case 6:
		shortAmt = pAmt[:2] // 100,000
		kornAmtNm = "만원"
	case 7:
		shortAmt = pAmt[:3] // 1,000,000
		kornAmtNm = "만원"
	case 8:
		shortAmt = pAmt[:4] // 10,000,000
		kornAmtNm = "만원"
	case 9:
		amt, _ := strconv.Atoi(pAmt[1:2])
		if amt > 0 {
			shortAmt = pAmt[:1] + "억" + pAmt[1:2] // 10,000,000
			kornAmtNm = "천만원"
		} else {
			shortAmt = pAmt[:1] // 10,000,000
			kornAmtNm = "억원"
		}
	case 10:
		shortAmt = pAmt[:2] // 1,000,000,000
		kornAmtNm = "억원"
	default:
	}

	runStr := []rune(kornAmtNm)

	return shortAmt, string(runStr)
}

func PackArgs(paras []string) [][]byte {
	var args [][]byte
	for _, k := range paras {
		args = append(args, []byte(k))
	}
	return args
}

func PackByteArgs(paras [][]byte) [][]byte {
	var args [][]byte
	for _, k := range paras {
		args = append(args, k)
	}
	return args
}

// MakeHResultInfo : 기본 응답
func MakeHResultInfo(errCd string, errMsg string) gin.H {
	return gin.H{bcncommon.CommonResulInfo: MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg)}
}

// MakeHResultCustomInfo : 기본 응답에서 성공구분코드를 커스텀
func MakeHResultCustomInfo(resultDv bcncommon.CommonResultType, errCd string, errMsg string) gin.H {
	return gin.H{bcncommon.CommonResulInfo: MakeResultDetailInfo(string(resultDv), errCd, errMsg)}
}

// MakeHashForSignup target string to hash with member reg id
func MakeHashForSignup(mmbRegId string, target string) string {
	// 핀번호 Hash : SHA512 HASH( SMS본인인증세션토큰->회원등록ID + SMS본인인증세션토큰->핀번호)
	pinHash := sha512.Sum512([]byte(mmbRegId + target))
	return hexutil.Encode(pinHash[:])[2:]
}

// RecastStruct recast struct a to b
func RecastStruct(a, b interface{}) error {
	js, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return json.Unmarshal(js, &b)
}

// IsStructEmpty 구조체가 비어 있는지 확인하는 함수
func IsStructEmpty(s interface{}) bool {
	val := reflect.ValueOf(s)

	// 구조체가 아닌 경우 또는 nil인 경우
	if val.Kind() != reflect.Struct {
		return false
	}

	// 구조체의 각 필드를 반복하면서 제로 값인지 확인
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		zero := reflect.Zero(field.Type())

		if !reflect.DeepEqual(field.Interface(), zero.Interface()) {
			return false
		}
	}

	return true
}

// ConvertStructToMap : struct to map
func ConvertStructToMap(pData ...interface{}) (bool, string, map[string]string) {
	var unMarshVal map[string]string // struct to map 변환용

	// struct to byte
	bMarshVal, err := json.Marshal(&pData[0])
	if err != nil {
		return false, err.Error(), nil
	}

	// byte to map
	err = json.Unmarshal(bMarshVal, &unMarshVal)
	if err != nil {
		return false, err.Error(), nil
	}

	return true, "", unMarshVal
}

// MatchRegexString input 문자열이 regex 정규식에 부합하는지 여부 확인. mismatch 문자열 'mis' 반환
func MatchRegexString(regex string, input string) (yn bool, mis string) {
	r, _ := regexp.Compile(regex)
	for _, v := range input {
		if !r.MatchString(string(v)) {
			mis = mis + string(v)
		}
	}
	if len(mis) > 0 {
		yn = false
		return
	}
	yn = true
	return
}

// ContainsString checks if a string is present in a string
func ContainsString(s string, str rune) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}

	return false
}

// ContainsStringInSlice checks if a string is present in a slice
func ContainsStringInSlice(s []string, str string) bool {
	for _, v := range s {
		if strings.Compare(v, str) == 0 {
			return true
		}
	}

	return false
}

// GetLikeSearchSrchw : like 검색어 만들기 - escape 포함
func GetLikeSearchSrchw(pSrchw string, escStr string) string {
	var rtnStr = "%" + escStr + pSrchw + "%"
	// escape 문자열이 없는 경우
	if len(pSrchw) < 1 || len(escStr) < 1 {
		rtnStr = "%" + pSrchw + "%"
	}
	return rtnStr
}

// ShortTaleString 말미 줄임
func ShortTaleString(s string, maxLen int) string {
	b := []byte(s)  // 대상문자열을 바이트로 변환
	idxs := []int{} // 각 문자의 바이트스트링 인덱스
	idx := 0        // 현재 문자의 바이트스트링 인덱스
	for i := 0; i <= maxLen; i++ {
		_, size := utf8.DecodeRune(b[idx:])
		// maxLen 보다 글자수가 많으면 중단
		if i == maxLen && size > 0 {
			idx = idxs[i-4]
			return s[:idx] + "..."
		}
		idx += size
		idxs = append(idxs, idx)
	}
	return s[:idx]
}

// InsertCharAfterMax 함수는 주어진 문자열(input)이 최대 길이(maxLength)를 초과하는 경우,
// 문자열을 최대 길이로 자르고 지정한 특정 문자(char)를 뒤에 추가하여 반환합니다.
func InsertCharAfterMax(input string, maxLength int, char string) string {
	if utf8.RuneCountInString(input) >= maxLength {
		runes := []rune(input)

		// 추가할 문자의 바이트 길이를 고려하여 최대 길이 조정
		maxLength -= utf8.RuneLen([]rune(char)[0])

		// 문자열을 최대 길이로 자르고 지정한 특정 문자 추가
		return string(runes[:maxLength]) + char
	}

	// 문자열의 길이가 최대 길이 미만인 경우 그대로 반환
	return input
}

// Percent returns a values percent of the total
func Percent(val, total int) float64 {
	if total == 0 {
		return float64(0)
	}
	return (float64(val) / float64(total)) * 100
}

// FormatDuration converts seconds into a duration string
func FormatDuration(secs int) string {
	vals := regexp.MustCompile(`\d+`)
	matches := vals.FindAllString(DurationStr(secs), -1)
	switch len(matches) {
	case 3:
		return fmt.Sprintf("%sh %2sm %2ss", matches[0], matches[1], matches[2])
	case 2:
		return fmt.Sprintf("%sm %2ss", matches[0], matches[1])
	case 1:
		return fmt.Sprintf("%ss", matches[0])
	default:
		return ""
	}
}

// DurationStr returns seconds as a duration string, i.e. 9h10m30s
func DurationStr(secs int) string {
	return (time.Duration(secs) * time.Second).String()
}

// DurationStrLong returns a human readable format for the duration
func DurationStrLong(secs int) string {
	d, err := durafmt.ParseString(DurationStr(secs))
	if err != nil {
		return ""
	}
	return d.String()
}

// RightPad2Len :
func RightPad2Len(s string, padStr string, overallLen int) string {
	var padCountInt = 1 + ((overallLen - len(padStr)) / len(padStr))
	var retStr = s + strings.Repeat(padStr, padCountInt)
	return retStr[:overallLen]
}

// LeftPad2Len :
func LeftPad2Len(s string, padStr string, overallLen int) string {
	var padCountInt = 1 + ((overallLen - len(padStr)) / len(padStr))
	var retStr = strings.Repeat(padStr, padCountInt) + s
	return retStr[(len(retStr) - overallLen):]
}

// StringInSlice :
func StringInSlice(list []string, a string) bool {
	for _, b := range list {
		if b == a {
			return true
		}
	}
	return false
}

// Map applys a func to a string array
func Map(vs []string, f func(string) string) []string {
	vsm := make([]string, len(vs))
	for i, v := range vs {
		vsm[i] = f(v)
	}
	return vsm
}

// UcFirst Uppercase first letter
func UcFirst(str string) string {
	for i, v := range str {
		return string(unicode.ToUpper(v)) + str[i+1:]
	}
	return ""
}

// PathEscape : 도메인을 제외한 path의 문자열들을 슬래쉬 제외하여 PathEscape
func PathEscape(pathStr string) string {
	var escapeKeySlice []string
	keySlice := strings.Split(pathStr, "/")
	for _, v := range keySlice {
		escapeKeySlice = append(escapeKeySlice, url.PathEscape(v))
	}
	return strings.Join(escapeKeySlice, "/")
}

// PathEscape : 도메인을 제외한 path의 문자열들을 슬래쉬 제외하여 PathEscape
func PathEscapeEmpty(pathStr string) string {
	var escapeKeySlice []string
	keySlice := strings.Split(pathStr, "/")
	for _, v := range keySlice {
		if v != "" {
			escapeKeySlice = append(escapeKeySlice, url.PathEscape(v))
		}
	}
	return strings.Join(escapeKeySlice, "/")
}

// PathUnescape : 도메인을 제외한 path의 문자열들을 슬래쉬 제외하여 PathUnescape
func PathUnescape(pathStr string) (escapeKey string, err error) {
	var (
		escapeKeySlice []string
	)
	keySlice := strings.Split(pathStr, "/")
	for _, v := range keySlice {
		escapeKey, err = url.PathUnescape(v)
		if err != nil {
			return
		}
		escapeKeySlice = append(escapeKeySlice, escapeKey)
	}
	escapeKey = strings.Join(escapeKeySlice, "/")
	return
}

// GetFilePathFromURL 함수는 파일 URL을 받아 파일명을 제외한 디렉토리 경로를 반환합니다.
func GetFilePathFromURL(fileURL string) (string, error) {
	// URL 파싱
	parsedURL, err := url.Parse(fileURL)
	if err != nil {
		return "", err
	}

	// 파일 경로 추출
	filePath := parsedURL.Path
	dirPath := filepath.Dir(filePath)

	return dirPath, nil
}

// AppendD 응답 D 생성 : org 의 d와 d를 병합하여 결과정보와 함께 응답메시지를 반환. org에 d가 없다면 인자의 d를 결과정보와 병합하여 응답메시지로 반환
// org : gin.H - d 가 없는 경우는 d를 추가하여 d, resultInfo가 함께 반환됨
// d : struct
func AppendD(org, d interface{}) gin.H {
	if d != nil {
		orgMap, isGinH := org.(gin.H)
		if isGinH {
			val, ok := orgMap[bcncommon.CommonResultD]
			if ok {
				dMap, isGinH := d.(gin.H)
				if isGinH {
					merged := DeepMergeMaps(val.(gin.H), dMap)
					orgMap[bcncommon.CommonResultD] = merged

					// TODO: val("d") 암호화
					NewEnc(nil, bcncommon.SystemLogDebug).Logging("encode d", merged)
				}
			} else {
				// orgMap에 bcncommon.CommonResultD 키가 없는 경우 새로운 맵을 생성하고 d 값을 넣어준다.
				// TODO: val("d") 암호화
				orgMap[bcncommon.CommonResultD] = d
			}
		}
	}
	return org.(gin.H)
}

// DeepMergeMaps 응답 D를 병합. 두 인자는 d 가 없어야 함.
func DeepMergeMaps(org, d gin.H) gin.H {
	merged := make(gin.H)

	for k, v := range org {
		merged[k] = v
	}

	for k, v := range d {
		existingVal, found := merged[k]
		if found {
			val, ok := v.(gin.H)
			if ok {
				existingValMap, ok := existingVal.(gin.H)
				if ok {
					merged[k] = DeepMergeMaps(existingValMap, val)
				} else {
					merged[k] = v
				}
			} else {
				merged[k] = v
			}
		} else {
			merged[k] = v
		}
	}

	return merged
}

// MergeNestedMaps 맵들을 병합
func MergeNestedMaps(maps ...map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for _, m := range maps {
		for k, v := range m {
			// 키가 이미 존재하는지 확인
			if val, exists := result[k]; exists {
				// 중첩된 맵인지 확인하고 중첩된 경우에만 재귀적으로 병합
				if subMap, ok := val.(map[string]interface{}); ok {
					if subInput, ok := v.(map[string]interface{}); ok {
						result[k] = MergeNestedMaps(subMap, subInput)
					} else {
						result[k] = v // 중첩된 맵이 아니면 새로운 값을 할당
					}
				} else {
					result[k] = v // 중첩된 맵이 아니면 새로운 값을 할당
				}
			} else {
				result[k] = v // 존재하지 않는 키는 새로운 값으로 할당
			}
		}
	}
	return result
}

// ConvtStructToMap : struct to map
func ConvtStructToMap(data interface{}) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	// struct to byte
	bMarshVal, err := json.Marshal(&data)
	if err != nil {
		return nil, err
	}

	// byte to map
	err = json.Unmarshal(bMarshVal, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// MergeMaps merges two maps into one
func MergeMaps(maps ...map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}

// MergeStructsToMap merges multiple structs into one map
func MergeStructsToMap(structs ...interface{}) (map[string]interface{}, error) {
	var maps []map[string]interface{}

	// Convert each non-nil struct to map
	for _, s := range structs {
		if s == nil {
			continue
		}
		m, err := ConvtStructToMap(s)
		if err != nil {
			return nil, err
		}
		maps = append(maps, m)
	}

	// Merge all maps into one
	return MergeMaps(maps...), nil
}

// TargetStruct 여러 구조체를 병합하기 위한 인자
type TargetStruct struct {
	FieldName string // 병합할 때 구조체를 병합할 키
	Struct    interface{}
}

// MergeStructsToField 여러 서로다른 구조체들을 맵으로 변환하고 target에 FieldName을 키로 병합
func MergeStructsToField(target interface{}, structs ...*TargetStruct) (map[string]interface{}, error) {
	// target이 구조체인 경우 맵으로 변환
	targetMap := make(map[string]interface{})
	targetValue := reflect.ValueOf(target)
	if targetValue.Kind() == reflect.Struct {
		targetMap, _ = ConvtStructToMap(target)
	} else if targetValue.Kind() == reflect.Map {
		targetMap = target.(map[string]interface{})
	} else {
		return nil, fmt.Errorf("target is not a struct or map[string]interface{}")
	}

	// structs가 nil이 아닐 경우 필드들을 추가
	for _, s := range structs {
		if s != nil {
			targetMap[s.FieldName] = s.Struct
		}
	}

	// 변환된 map 반환
	return targetMap, nil
}

// GetKeyByValue map의 값에 해당하는 키 가져오기
func GetKeyByValue(myMap map[string]int, targetValue int) (string, bool) {
	for key, value := range myMap {
		if value == targetValue {
			return key, true // 특정 값을 가지는 키를 찾은 경우
		}
	}
	return "", false // 특정 값을 가지는 키를 찾지 못한 경우
}

// DupleCheckForMysqlErr db.Create() 후 에러가 중복오류인지 확인
func DupleCheckForMysqlErr(err error) (re bool) {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		re = true
		return
	}
	fmt.Println("mysqlErr.Number", mysqlErr.Number)
	return
}

// StructToQueryParams : Struct를 QueryString으로 변환
func StructToQueryParams(data interface{}) string {
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	var queryParams []string

	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		value := fmt.Sprintf("%v", v.Field(i).Interface())
		key := url.QueryEscape(field.Name)
		val := url.QueryEscape(value)
		queryParams = append(queryParams, fmt.Sprintf("%s=%s", key, val))
	}

	return strings.Join(queryParams, "&")
}

// RemoveDuplicate 인터페이스 슬라이스에서 중복을 제거
func RemoveDuplicate(inputSlice interface{}) interface{} {
	resultMap := make(map[interface{}]struct{})
	resultSlice := reflect.MakeSlice(reflect.TypeOf(inputSlice), 0, 0)

	sliceValue := reflect.ValueOf(inputSlice)

	for i := 0; i < sliceValue.Len(); i++ {
		item := sliceValue.Index(i).Interface()

		// 중복된 값이 아니면 슬라이스에 추가
		if _, exists := resultMap[item]; !exists {
			resultMap[item] = struct{}{}
			resultSlice = reflect.Append(resultSlice, reflect.ValueOf(item))
		}
	}

	return resultSlice.Interface()
}
