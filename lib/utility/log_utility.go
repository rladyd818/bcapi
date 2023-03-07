package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"strconv"
	"sync"
	//"github.com/UnnoTed/horizontal"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"io/ioutil"
	"strings"

	goteamsnotify "github.com/atc0005/go-teams-notify/v2"
	"github.com/atc0005/go-teams-notify/v2/adaptivecard"
)

func init() {
	InitLogger()
}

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
			mmbInfo  bmlmafiamem.MmbInfo
		)
		mmbInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		// 디버그 모드일 때만 동작
		if !strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) {
			return
		}

		// 요청 토큰
		PrintLog(nil, bcncommon.SystemLogDebug, "SESSION_TOKEN", c.Request.Header.Get(bcncommon.HeaderA))

		// c.Request.Body 복사
		byteBody, _ = ioutil.ReadAll(c.Request.Body)
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(byteBody))

		if len(byteBody) > 0 {
			reqBody, err = PrettyString(string(byteBody))
			if err != nil {
				PrintLog(mmbInfo, bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", string(byteBody))
				PrintLog(mmbInfo, bcncommon.SystemLogDebug, "PrettyString err", err.Error())
			}
		}
		//reqBody = string(byteBody)
		PrintLog(mmbInfo, bcncommon.SystemLogDebug, ":::::::::::::: API Request v."+c.Request.Header.Get(bcncommon.HeaderV), useConfig.AuthConfig.SvcURL+c.FullPath(), reqBody)

		//Logger.Debug().
		//	Str("sessionToken", mmbInfo.SessionToken).
		//	Str("mmbNo", mmbInfo.MmbNo).
		//	Str("logKey", ":::::::::::::: API Request").
		//	Str("APIPath", useConfig.AuthConfig.SvcURL+c.FullPath()).
		//	Msg(fmt.Sprintln(reqBody))
		//Logger.Debug().
		//	Str("sessionToken", mmbInfo.SessionToken).
		//	Str("mmbNo", mmbInfo.MmbNo).
		//	Str("logKey", ":::::::::::::: API Request").
		//	Str("APIPath", useConfig.AuthConfig.SvcURL+c.FullPath()).
		//	Msg(string(byteBody))
	}
}

// GinResponseBodyLogMiddleware gin 응답 본문 로깅 미들웨어
func GinResponseBodyLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			res     string
			blw     *bodyLogWriter
			err     error
			mmbInfo bmlmafiamem.MmbInfo
		)
		mmbInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		// 디버그 모드일 때만 동작
		if !strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) {
			return
		}
		blw = &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw
		c.Next()

		if blw.body.Len() > 0 {
			res, err = PrettyString(blw.body.String())
			if err != nil {
				PrintLog(mmbInfo, bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", blw.body.String())
				PrintLog(mmbInfo, bcncommon.SystemLogDebug, "PrettyString err", err.Error())
			}
		}
		//res = blw.body.String()
		PrintLog(mmbInfo, bcncommon.SystemLogDebug, "API Response ::::::::::::::", useConfig.AuthConfig.SvcURL+c.FullPath(), res)

		//Logger.Debug().
		//	Str("sessionToken", mmbInfo.SessionToken).
		//	Str("mmbNo", mmbInfo.MmbNo).
		//	Str("logKey", "API Response ::::::::::::::").
		//	Str("APIPath", useConfig.AuthConfig.SvcURL+c.FullPath()).
		//	Msg(fmt.Sprintln(res))
		//Logger.Debug().
		//	Str("sessionToken", mmbInfo.SessionToken).
		//	Str("mmbNo", mmbInfo.MmbNo).
		//	Str("logKey", "API Response ::::::::::::::").
		//	Str("APIPath", useConfig.AuthConfig.SvcURL+c.FullPath()).
		//	Msg(blw.body.String())
	}
}

// Logger
// GUIDE DOCS - https://betterstack.com/community/guides/logging/zerolog/
// https://pkg.go.dev/github.com/rs/zerolog#readme-getting-started
// customize - https://github.com/rs/zerolog/issues/84
var (
	Logger zerolog.Logger
)

func InitLogger() {
	// log mode 가 Y 가 아니면 초기화하지 않음
	if strings.Compare(useConfig.SystemLogFlag, "Y") != 0 {
		return
	}

	var (
		logWriter, file *os.File
		err             error
		output          zerolog.ConsoleWriter
		//multi           zerolog.LevelWriter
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
			panic(err)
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
	if strings.ContainsAny(useConfig.SystemLogMode, "T") {
		zerolog.SetGlobalLevel(zerolog.TraceLevel)
	} else if strings.ContainsAny(useConfig.SystemLogMode, "D") {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	} else if strings.ContainsAny(useConfig.SystemLogMode, "I") {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	} else if strings.ContainsAny(useConfig.SystemLogMode, "W") {
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	} else if strings.ContainsAny(useConfig.SystemLogMode, "E") {
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	}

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

	Logger = zerolog.New(output).With().
		Timestamp().
		//Stack().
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
		Msg("SYSTEM VERSION INFORMATION")

	// Hook logs
	Logger = Logger.Hook(&TeamsHook{})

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
		"DEV": "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/d93ad2ce9e164135af1d0b91ba42bcf9/c9c4954e-c88f-4c59-a773-2149e7857b22",
		"LOC": "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/3788f4a5349c4712930bf8ec9c209ad0/c9c4954e-c88f-4c59-a773-2149e7857b22",
	}
)

type TeamsHook struct{}

// Run zerolog 이벤트를 통한 후킹 실행
func (t *TeamsHook) Run(e *zerolog.Event, level zerolog.Level, message string) {
	if level >= zerolog.ErrorLevel {
		wg.Add(1)
		go func() {
			if err := notifyMSTeams("", message); err != nil {
				Logger.Error().Err(err).Msg("WEBHOOK FAILED ..... ")
			}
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
	if len(webhookUrls[useConfig.SystemMode]) < 1 {
		return errors.New("empty webhook url")
	}

	// Create message using provided formatted title and text.
	message, err = adaptivecard.NewSimpleMessage(msg, title, true)
	if err == nil {
		err = mstClient.Send(webhookUrls[useConfig.SystemMode], message)
	}

	return
}

// PrintLogger :
func PrintLogger(pInfo interface{}, pLogMode string, pLogKey string, args ...interface{}) {

	var (
		mmbNo, st string
		logEvt    *zerolog.Event // 이벤트는 로그 이벤트를 나타냅니다. Logger의 레벨 방식 중 하나에 의해 인스턴스화되고 Msg 또는 Msgf 방식에 의해 종료됩니다.
	)

	// log level
	switch pLogMode {
	case bcncommon.SystemLogInfo:
		logEvt = Logger.Info()
	case bcncommon.SystemLogDebug:
		logEvt = Logger.Debug()
	case bcncommon.SystemLogTrace:
		logEvt = Logger.Trace()
	case bcncommon.SystemLogWarn:
		logEvt = Logger.Warn()
	case bcncommon.SystemLogError:
		// 에러인 경우 함수 콜러 스택 모두 출력
		logEvt = Logger.Error()
	}

	// 회원번호와 토큰의 문자열이 없는 경우에 대한 처리
	if reflect.TypeOf(pInfo) == reflect.TypeOf(bmlmafiamem.MmbInfo{}) {
		// pInfo = bmlmafiamem.MmbInfo 인 경우
		var mmbInfo bmlmafiamem.MmbInfo
		RecastStruct(pInfo, &mmbInfo)
		if len(mmbInfo.MmbNo) > 0 && len(mmbInfo.SessionToken) > 0 {
			mmbNo = mmbInfo.MmbNo
			st = mmbInfo.SessionToken
		} else if len(mmbInfo.MmbNo) > 0 && len(mmbInfo.SessionToken) < 1 {
			mmbNo = mmbInfo.MmbNo
		} else if len(mmbInfo.MmbNo) < 1 && len(mmbInfo.SessionToken) > 0 {
			st = mmbInfo.SessionToken
		}
	} else if reflect.TypeOf(pInfo) == reflect.TypeOf(bmlmafiamnglgn.AdmnInfo{}) {
		// pInfo = bmlmafiamnglgn.AdmnInfo 인 경우
		var admnInfo bmlmafiamnglgn.AdmnInfo
		RecastStruct(pInfo, &admnInfo)
		if len(admnInfo.AdmnNo) > 0 && len(admnInfo.SessionToken) > 0 {
			mmbNo = admnInfo.AdmnNo
			st = admnInfo.SessionToken
		} else if len(admnInfo.AdmnNo) > 0 && len(admnInfo.SessionToken) < 1 {
			mmbNo = admnInfo.AdmnNo
		} else if len(admnInfo.AdmnNo) < 1 && len(admnInfo.SessionToken) > 0 {
			st = admnInfo.SessionToken
		}
	}

	var c int
	if args == nil || len(args) < 1 {
		c = 1
	} else {
		c = len(args)
	}
	pc, fn, line, _ := runtime.Caller(c)

	logEvt = logEvt.Stack().Caller(c)

	// 웹훅에서는 메시지만 출력되기 때문에 이곳에 모두 넣음
	logEvt.Msgf("",
		" > INFO ["+mmbNo+
			"] | TOKEN ["+st+
			"] | ["+getTail(runtime.FuncForPC(pc).Name(), "/")+"() "+"'"+getTail(fn, "/")+"'"+" Line : "+strconv.Itoa(line)+
			"] | LOGKEY ["+pLogKey+
			"] | MSG ["+fmt.Sprint(args...)+"]",
	)
}
