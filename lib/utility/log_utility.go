package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafiamnglgn "bcapi/database/dbmodels/mafia/mng"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-contrib/requestid"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"runtime/debug"
	"strconv"
	"sync"
	"time"

	//"github.com/UnnoTed/horizontal"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"io/ioutil"
	"strings"

	goteamsnotify "github.com/atc0005/go-teams-notify/v2"
	"github.com/atc0005/go-teams-notify/v2/adaptivecard"
)

// ApiRequestLogBaseLvl API request 로그 기준레벨
var ApiRequestLogBaseLvl string

// gin 응답 본문 로그 객체
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w bodyLogWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

func PrettyString(str string) (string, error) {
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, []byte(str), "", "    "); err != nil {
		return "", err
	}
	return prettyJSON.String(), nil
}

// GinRequestLogMiddleware gin 요청 로깅 미들웨어
func GinRequestLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			byteBody []byte
			reqBody  string
			err      error
			reqInfo  RequestInfo
		)

		reqInfo.ReqId = requestid.Get(c)
		reqInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		// 요청 토큰
		PrintLog(reqInfo, bcncommon.SystemLogDebug, "SESSION_TOKEN", c.Request.Header.Get(bcncommon.HeaderA))

		// c.Request.Body 복사
		byteBody, _ = ioutil.ReadAll(c.Request.Body)
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(byteBody))

		reqBody = string(byteBody)
		// 특정 로그레벨에서는 개행문자를 제거
		switch useConfig.SystemLogMode {
		case bcncommon.SystemLogPanic, bcncommon.SystemLogFatal, bcncommon.SystemLogError, bcncommon.SystemLogWarn:
			reqBody = regexp.MustCompile(`\n`).ReplaceAllString(reqBody, "")
			reqBody = regexp.MustCompile(`\r`).ReplaceAllString(reqBody, "")
			reqBody = regexp.MustCompile(`\"`).ReplaceAllString(reqBody, "'")
			reqBody = regexp.MustCompile(`  `).ReplaceAllString(reqBody, "")
		default:
			if len(byteBody) > 0 {
				reqBody, err = PrettyString(string(byteBody))
				if err != nil {
					PrintLog(reqInfo, bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", string(byteBody))
					PrintLog(reqInfo, bcncommon.SystemLogDebug, "PrettyString err", err.Error())
				}
			}
		}

		PrintLog(reqInfo, ApiRequestLogBaseLvl, ":::::::::::::: API Request", c.Request.Header.Get(bcncommon.HeaderV), useConfig.AuthConfig.SvcURL+c.FullPath(), reqBody)
	}
}

// GinResponseBodyLogMiddleware gin 응답 본문 로깅 미들웨어
func GinResponseBodyLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			res     string
			blw     *bodyLogWriter
			err     error
			reqInfo RequestInfo
		)

		reqInfo.ReqId = requestid.Get(c)
		reqInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		blw = &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw
		c.Next()

		res = blw.body.String()
		// 특정 로그레벨에서는 개행문자를 제거
		switch useConfig.SystemLogMode {
		case bcncommon.SystemLogPanic, bcncommon.SystemLogFatal, bcncommon.SystemLogError, bcncommon.SystemLogWarn:
			res = regexp.MustCompile(`\n`).ReplaceAllString(blw.body.String(), "")
			res = regexp.MustCompile(`\r`).ReplaceAllString(blw.body.String(), "")
			res = regexp.MustCompile(`\"`).ReplaceAllString(blw.body.String(), "'")
			res = regexp.MustCompile(`  `).ReplaceAllString(blw.body.String(), "")
		default:
			if blw.body.Len() > 0 {
				res, err = PrettyString(blw.body.String())
				if err != nil {
					PrintLog(reqInfo, bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", blw.body.String())
					PrintLog(reqInfo, bcncommon.SystemLogDebug, "PrettyString err", err.Error())
				}
			}
		}

		PrintLog(reqInfo, bcncommon.SystemLogDebug, "API Response ::::::::::::::", useConfig.AuthConfig.SvcURL+c.FullPath(), res)
	}
}

// Logger
// GUIDE DOCS - https://betterstack.com/community/guides/logging/zerolog/
// https://pkg.go.dev/github.com/rs/zerolog#readme-getting-started
// customize - https://github.com/rs/zerolog/issues/84
var (
	Logger     zerolog.Logger
	ZeroLogLvl zerolog.Level
	logEvt     *zerolog.Event // 이벤트는 로그 이벤트를 나타냅니다. Logger의 레벨 방식 중 하나에 의해 인스턴스화되고 Msg 또는 Msgf 방식에 의해 종료됩니다.
	hook       TeamsHook
)

type RequestInfo struct {
	ReqId        string
	SessionToken string
}

func InitLogger() {
	// log mode 가 Y 가 아니면 초기화하지 않음
	if strings.Compare(useConfig.SystemLogFlag, "Y") != 0 {
		return
	}

	var (
		logWriter, file *os.File
		err             error
		output          zerolog.ConsoleWriter
		multi           zerolog.LevelWriter
		//partsOrder []string
	)

	// file or console
	if strings.Compare(useConfig.SystemLogPrintMode, "F") == 0 {
		file, err = os.OpenFile(
			"myapp.log",
			os.O_APPEND|os.O_CREATE|os.O_WRONLY,
			0664,
		)
		if err != nil {
			Logger.Error().Err(err).Msg("Failed Write File Log ..... ")
		}
		defer file.Close()

		logWriter = file
	} else {
		logWriter = os.Stderr
	}

	// 콜러 스택 출력을 위한 설정
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	zerolog.CallerSkipFrameCount = 3
	//zerolog.TimeFieldFormat = zerolog.TimeFormatUnix 		// unix time
	zerolog.TimeFieldFormat = "2006-01-02 15:04:05"

	// set log level from config
	zerolog.SetGlobalLevel(ZeroLogLvl)

	// custom field name
	//zerolog.TimestampFieldName = "t"
	//zerolog.LevelFieldName = "l"
	//zerolog.MessageFieldName = "msg"

	// log parts order
	//partsOrder = []string{"time", "level", "caller"}
	//partsOrder = append(partsOrder, "div")
	//partsOrder = append(partsOrder, "mmb")
	//partsOrder = append(partsOrder, "trx")
	//partsOrder = append(partsOrder, "logKey")
	//partsOrder = append(partsOrder, "message")
	//partsOrder = append(partsOrder, "callFile")
	//partsOrder = append(partsOrder, "callFunc")

	// default log format
	//output := horizontal.ConsoleWriter{Out: os.Stderr}
	//output := zerolog.ConsoleWriter{Out: logWriter, TimeFormat: time.RFC3339}
	output = zerolog.ConsoleWriter{
		Out:        logWriter,
		TimeFormat: zerolog.TimeFieldFormat,
		//FormatLevel: func(i interface{}) string {
		//	return strings.ToUpper(fmt.Sprintf("[%s]", i))
		//},
		FormatMessage: func(i interface{}) string {
			if i == nil {
				return "|"
			}
			return fmt.Sprintf("| %s |", i)
		},
		FormatCaller: func(i interface{}) string {
			return filepath.Base(fmt.Sprintf("%s", i))
		},
		//FormatFieldName: func(i interface{}) string {
		//	return fmt.Sprintf("%s:", i)
		//},
		//FormatFieldValue: func(i interface{}) string {
		//	return strings.ToUpper(fmt.Sprintf("%s", i))
		//},
		//PartsExclude: []string{
		//	zerolog.TimestampFieldName,
		//},
		//PartsOrder: partsOrder,
	}

	// 로그 모드에 따른 io 설정 - simple or json format
	switch useConfig.SystemLogMode {
	case bcncommon.SystemLogPanic, bcncommon.SystemLogFatal, bcncommon.SystemLogError, bcncommon.SystemLogWarn:
		// new default logger
		Logger = zerolog.New(logWriter)
	case bcncommon.SystemLogInfo, bcncommon.SystemLogDebug, bcncommon.SystemLogTrace:
		// simple format
		Logger = zerolog.New(output)
	default:
		// multiple format log output : both simple and json
		multi = zerolog.MultiLevelWriter(output, logWriter)
		Logger = zerolog.New(multi)
	}
	Logger = Logger.With().
		Timestamp().
		Stack().
		Caller().
		Logger()
	//// define log format : 시스템 모드에 따른 로그 출력방식 정의
	//switch useConfig.SystemMode {
	//case bcncommon.SystemModeLocal:
	//	// simple format
	//	Logger = zerolog.New(output)
	//case bcncommon.SystemModeDev:
	//	// multiple format log output : both simple and json
	//	multi = zerolog.MultiLevelWriter(output, logWriter)
	//	Logger = zerolog.New(multi)
	//default:
	//	// new default logger
	//	Logger = zerolog.New(logWriter).Level(zerolog.ErrorLevel)
	//}
	//
	//// 공통 항목 추가
	//Logger = Logger.With().
	//	Timestamp().
	//	Caller().
	//	Logger()

	// sampler - 메시지 중복 로그 처리
	//infoSampler := &zerolog.BurstSampler{
	//	Burst:  3,
	//	Period: 1 * time.Second,
	//}
	//warnSampler := &zerolog.BurstSampler{
	//	Burst:  3,
	//	Period: 1 * time.Second,
	//	// Log every 5th message after exceeding the burst rate of 3 messages per
	//	// second
	//	NextSampler: &zerolog.BasicSampler{N: 5},
	//}
	//errorSampler := &zerolog.BasicSampler{N: 2}
	//
	//Logger = Logger.
	//	Sample(zerolog.LevelSampler{
	//		WarnSampler:  warnSampler,
	//		InfoSampler:  infoSampler,
	//		ErrorSampler: errorSampler,
	//	})

	//for i := 1; i <= 10; i++ {
	//	Logger.Info().Msgf("a message from the gods: %d", i)
	//	Logger.Warn().Msgf("warn message: %d", i)
	//	Logger.Error().Msgf("error message: %d", i)
	//}

	// get git Revision
	var gitRevision string
	buildInfo, ok := debug.ReadBuildInfo()
	if ok {
		for _, v := range buildInfo.Settings {
			if v.Key == "vcs.revision" {
				gitRevision = v.Value
				break
			}
		}
	}

	// print system info
	Logger.Info().
		Str("go_version", buildInfo.GoVersion).
		Str("git_revision", gitRevision).
		Str("zerolog_global_level", strconv.Itoa(int(zerolog.GlobalLevel()))).
		Msg("SYSTEM VERSION INFORMATION")

	// Hook logs
	hook = TeamsHook{
		hookYn: false,
	}
	Logger = Logger.Hook(&hook)

	wg.Wait()
}

// NOTI
// https://github.com/nikoksr/notify
// https://betterstack.com/community/guides/logging/zerolog/

var (
	wg        sync.WaitGroup
	mstClient = goteamsnotify.NewTeamsClient()
	// webhookUrls 팀즈 '서비스 개발' 팀의 'incomming webhook' 앱으로 생성한 웹훅 주소
	webhookUrls = map[string]string{"REL": "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/0bc1dbfd7210478889cd74e3924cff26/c9c4954e-c88f-4c59-a773-2149e7857b22",
		"DEV":                          "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/d93ad2ce9e164135af1d0b91ba42bcf9/c9c4954e-c88f-4c59-a773-2149e7857b22",
		"LOC":                          "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/3788f4a5349c4712930bf8ec9c209ad0/c9c4954e-c88f-4c59-a773-2149e7857b22",
		bcncommon.SystemLogHookMSTeams: "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/6d9c1dcf08614a5284ec1606229bae30/c9c4954e-c88f-4c59-a773-2149e7857b22",
	}
	targetUrl string
)

type HookInterface interface {
	SetHookYn()
}

type TeamsHook struct {
	hookYn bool
	HookInterface
}

func (t *TeamsHook) SetHookYn(yn bool) {
	t.hookYn = yn
}

// Run zerolog 이벤트를 통한 후킹 실행
func (t *TeamsHook) Run(e *zerolog.Event, level zerolog.Level, message string) {
	if t.hookYn {
		wg.Add(1)
		go func() {
			if err := notifyMSTeams("", message); err != nil {
				fmt.Println(time.Now().Format(time.RFC3339) + " ..... WEBHOOK Error() FAILED ..... : " + err.Error())
			}
			t.SetHookYn(false)
			wg.Done()
		}()
	}
}

// notifyMSTeams 메시지 전송
func notifyMSTeams(title, msg string) (err error) {
	var (
		message *adaptivecard.Message
	)

	// 웹훅 주소가 없으면 중지
	if len(targetUrl) < 1 {
		return errors.New("empty webhook url")
	}

	// Create message using provided formatted title and text.
	message, err = adaptivecard.NewSimpleMessage(msg, title, true)
	if err == nil {
		err = mstClient.Send(targetUrl, message)
	}

	return
}

// PrintLog :
func PrintLog(pInfo interface{}, pLogMode string, pLogKey string, args ...any) {

	var (
		reqId, mmbNo, st, argsStr string
	)

	// 로그의 종류에 따른 로거레벨이 반영된 이벤트
	switch pLogMode {
	case bcncommon.SystemLogTrace:
		logEvt = Logger.Trace()
	case bcncommon.SystemLogDebug:
		logEvt = Logger.Debug()
	case bcncommon.SystemLogInfo:
		logEvt = Logger.Info()
	case bcncommon.SystemLogWarn:
		logEvt = Logger.Warn()
	case bcncommon.SystemLogError, bcncommon.SystemLogHookMSTeams:
		logEvt = Logger.Error()
	case bcncommon.SystemLogFatal:
		logEvt = Logger.Fatal()
	case bcncommon.SystemLogPanic:
		logEvt = Logger.Panic()
	}

	// 계정정보 타입에 따른 분기로 회원번호 및 세션토큰 가져오기
	switch reflect.TypeOf(pInfo) {
	// 앱 회원정보
	case reflect.TypeOf(bmlmafiamem.MmbInfo{}), reflect.TypeOf(dbmlmafiamem.MmbInfo{}), reflect.TypeOf(&bmlmafiamem.MmbInfo{}), reflect.TypeOf(&dbmlmafiamem.MmbInfo{}):
		var mmbInfo bmlmafiamem.MmbInfo
		RecastStruct(pInfo, &mmbInfo)
		reqId = mmbInfo.ReqId
		mmbNo = mmbInfo.MmbNo
		st = mmbInfo.SessionToken
	// 관리자 정보
	case reflect.TypeOf(bmlmafiamnglgn.AdmnInfo{}), reflect.TypeOf(dbmlmafiamnglgn.AdmnInfo{}), reflect.TypeOf(&bmlmafiamnglgn.AdmnInfo{}), reflect.TypeOf(&dbmlmafiamnglgn.AdmnInfo{}):
		var admnInfo bmlmafiamnglgn.AdmnInfo
		RecastStruct(pInfo, &admnInfo)
		reqId = admnInfo.ReqId
		mmbNo = admnInfo.AdmnNo
		st = admnInfo.SessionToken
	case reflect.TypeOf(RequestInfo{}):
		var reqInfo RequestInfo
		reqInfo = pInfo.(RequestInfo)
		reqId = reqInfo.ReqId
		st = reqInfo.SessionToken
	default:

	}

	// SystemLogHookMSTeams 에서 중복이지만, aws athena 에서 다음항목들의 키로 쿼리하기 위함.
	logEvt.Str("LK", pLogKey)
	logEvt.Str("NO", mmbNo)
	logEvt.Str("TK", st)
	logEvt.Str("REQID", reqId)

	// args 가 nil 일 때 오류를 방지하기 위해 길이를 확인하여 문자열로 반환
	if len(args) > 0 {
		argsStr = fmt.Sprint(args...)
	}

	// 웹훅 주소 - 시스템모드에 따른 기본값
	targetUrl = webhookUrls[useConfig.SystemMode]

	if strings.Compare(pLogMode, bcncommon.SystemLogHookMSTeams) == 0 {
		hook.SetHookYn(true)
		// 에러 후크 주소
		targetUrl = webhookUrls[bcncommon.SystemLogHookMSTeams]
		// 메시지를 회원번호 및 토큰정보를 포함하여 웹훅이 될 수 있도록 메시지를 통합 - msg 키의 값으로 들어가므로 aws athena 에서는 msg 로 쿼리하여 볼 수 있음
		logEvt.MsgFunc(func() string {
			var c int
			// 콜러 스킵 계산
			if args == nil || len(args) < 1 {
				c = 1
			} else {
				c = len(args)
			}
			pc, fn, line, _ := runtime.Caller(c)
			// 웹훅에서는 메시지만 출력되기 때문에 이곳에 모두 넣음
			return " > NO [" + mmbNo +
				"] | TK [" + st +
				"] | [" + getTail(runtime.FuncForPC(pc).Name(), "/") + "() " + "'" + getTail(fn, "/") + "'" + " Line : " + strconv.Itoa(line) +
				"] | LK [" + pLogKey +
				"] | MSG [" + argsStr + "]"
		})
	} else {
		logEvt.Msgf("", argsStr)
	}
}

// gin json log middleware
// https://learninggolang.com/it5-gin-structured-logging.html

// DefaultStructuredLogger logs a gin HTTP request in JSON format. Uses the
// default logger from rs/zerolog.
func DefaultStructuredLogger() gin.HandlerFunc {
	return StructuredLogger(&Logger)
}

// StructuredLogger logs a gin HTTP request in JSON format. Allows to set the
// logger for testing purposes.
func StructuredLogger(logger *zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {

		start := time.Now() // Start timer
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Fill the params
		param := gin.LogFormatterParams{}

		param.TimeStamp = time.Now() // Stop timer
		param.Latency = param.TimeStamp.Sub(start)
		if param.Latency > time.Minute {
			param.Latency = param.Latency.Truncate(time.Second)
		}

		param.ClientIP = c.ClientIP()
		param.Method = c.Request.Method
		param.StatusCode = c.Writer.Status()
		param.ErrorMessage = c.Errors.ByType(gin.ErrorTypePrivate).String()
		param.BodySize = c.Writer.Size()
		if raw != "" {
			path = path + "?" + raw
		}
		param.Path = path

		// Log using the params
		var logEvent *zerolog.Event
		if c.Writer.Status() >= 500 {
			logEvent = logger.Error()
		} else {
			logEvent = logger.Info()
		}

		logEvent.Str("client_id", param.ClientIP).
			Str("method", param.Method).
			Int("status_code", param.StatusCode).
			Int("body_size", param.BodySize).
			Str("path", param.Path).
			Str("latency", param.Latency.String()).
			Msg(param.ErrorMessage)
	}
}
