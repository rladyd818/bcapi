package utility

import (
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"context"
	"gorm.io/gorm/logger"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	bcncommon "bcapi/com/bizconst/common"
	"bytes"
	"encoding/json"
	"fmt"
	//"github.com/UnnoTed/horizontal"
	"github.com/gin-gonic/gin"
	"github.com/nikoksr/notify"
	"github.com/nikoksr/notify/service/telegram"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"io/ioutil"
	"runtime/debug"
	"strings"
	"sync"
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
		mmbInfo.InitMmbInfo()
		mmbInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		// 디버그 모드일 때만 동작
		if !strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) {
			return
		}

		// 요청 토큰
		PrintLog_Legacy(bcncommon.SystemLogDebug, "SESSION_TOKEN", c.Request.Header.Get(bcncommon.HeaderA))

		// c.Request.Body 복사
		byteBody, _ = ioutil.ReadAll(c.Request.Body)
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(byteBody))

		if len(byteBody) > 0 {
			reqBody, err = PrettyString(string(byteBody))
			if err != nil {
				PrintLog(mmbInfo.SessionToken, mmbInfo.MmbNo, bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", string(byteBody))
				PrintLog(mmbInfo.SessionToken, mmbInfo.MmbNo, bcncommon.SystemLogDebug, "PrettyString err", err.Error())
			}
		}
		//reqBody = string(byteBody)
		//PrintLog(bcncommon.SystemLogDebug, ":::::::::::::: API Request", useConfig.AuthConfig.SvcURL+c.FullPath(), reqBody)

		Logger.Debug().
			Str("sessionToken", mmbInfo.SessionToken).
			Str("mmbNo", mmbInfo.MmbNo).
			Str("logKey", ":::::::::::::: API Request").
			Str("APIPath", useConfig.AuthConfig.SvcURL+c.FullPath()).
			Msg(fmt.Sprintln(reqBody))
		Logger.Debug().
			Str("sessionToken", mmbInfo.SessionToken).
			Str("mmbNo", mmbInfo.MmbNo).
			Str("logKey", ":::::::::::::: API Request").
			Str("APIPath", useConfig.AuthConfig.SvcURL+c.FullPath()).
			Msg(string(byteBody))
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
		mmbInfo.InitMmbInfo()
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
				PrintLog(mmbInfo.SessionToken, mmbInfo.MmbNo, bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", blw.body.String())
				PrintLog(mmbInfo.SessionToken, mmbInfo.MmbNo, bcncommon.SystemLogDebug, "PrettyString err", err.Error())
			}
		}
		//res = blw.body.String()
		//PrintLog(bcncommon.SystemLogDebug, "API Response ::::::::::::::", useConfig.AuthConfig.SvcURL+c.FullPath(), res)

		Logger.Debug().
			Str("sessionToken", mmbInfo.SessionToken).
			Str("mmbNo", mmbInfo.MmbNo).
			Str("logKey", "API Response ::::::::::::::").
			Str("APIPath", useConfig.AuthConfig.SvcURL+c.FullPath()).
			Msg(fmt.Sprintln(res))
		Logger.Debug().
			Str("sessionToken", mmbInfo.SessionToken).
			Str("mmbNo", mmbInfo.MmbNo).
			Str("logKey", "API Response ::::::::::::::").
			Str("APIPath", useConfig.AuthConfig.SvcURL+c.FullPath()).
			Msg(blw.body.String())
	}
}

// GUIDE DOCS - https://betterstack.com/community/guides/logging/zerolog/
// https://pkg.go.dev/github.com/rs/zerolog#readme-getting-started
// customize - https://github.com/rs/zerolog/issues/84
// Logger
var (
	// Logger는 io.Writer에 대한 JSON 출력 라인을 생성하는 활성 로깅 개체를 나타냅니다.
	// 각 로깅 작업은 작성기의 Write 메서드를 한 번 호출합니다.
	// Writer에 대한 액세스 직렬화에 대한 보장은 없습니다.
	// 작성기가 스레드로부터 안전하지 않은 경우 동기화 래퍼를 고려할 수 있습니다.
	Logger zerolog.Logger

	lvlMap = map[string]zerolog.Level{
		bcncommon.SystemLogTrace: zerolog.TraceLevel,
		bcncommon.SystemLogDebug: zerolog.DebugLevel,
		bcncommon.SystemLogInfo:  zerolog.InfoLevel,
		bcncommon.SystemLogWarn:  zerolog.WarnLevel,
		bcncommon.SystemLogError: zerolog.ErrorLevel,
	}

	//panic (zerolog.PanicLevel, 5)
	//fatal (zerolog.FatalLevel, 4)
	//error (zerolog.ErrorLevel, 3)
	//warn (zerolog.WarnLevel, 2)
	//info (zerolog.InfoLevel, 1)
	//debug (zerolog.DebugLevel, 0)
	//trace (zerolog.TraceLevel, -1)
)

type ReqSession struct {
	SessionToken string
	MmbInfo      bmlmafiamem.MmbInfo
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
	Logger = Logger.Hook(&TelegramHook{})
}

// PrintLog :
func PrintLog_new(pLogMode string, pLogKey string, args ...interface{}) {

	var (
		logEvt *zerolog.Event // 이벤트는 로그 이벤트를 나타냅니다. Logger의 레벨 방식 중 하나에 의해 인스턴스화되고 Msg 또는 Msgf 방식에 의해 종료됩니다.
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

	if len(pLogKey) > 0 {
		logEvt.Str("logKey", pLogKey)
	}

	var c int
	if args == nil || len(args) < 1 {
		c = 1
	} else {
		c = len(args)
	}
	pc, fn, line, _ := runtime.Caller(c)

	logEvt.Str("callFunc", getTail(runtime.FuncForPC(pc).Name(), "/")+"()")
	logEvt.Str("callFile", "'"+getTail(fn, "/")+"'"+" Line : "+strconv.Itoa(line))

	logEvt = logEvt.Stack().Caller(c)

	if len(args) > 0 {
		//logEvt.Msg(fmt.Sprint(args...))
		logEvt.Msgf("", args...)
	} else {
		logEvt.Send()
	}
}

// PrintLog :
func PrintLog(pSt string, pMmbNo string, pLogMode string, pLogKey string, args ...interface{}) {

	var (
		pDiv   string
		pTrxId string
		logEvt *zerolog.Event // 이벤트는 로그 이벤트를 나타냅니다. Logger의 레벨 방식 중 하나에 의해 인스턴스화되고 Msg 또는 Msgf 방식에 의해 종료됩니다.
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

	// 로그 분류 (세션토큰)
	if len(pSt) > 0 {
		logEvt.Str("st", pSt)
	}

	// 로그 분류 (회원번호)
	if len(pMmbNo) > 0 {
		logEvt.Str("mmbNo", pMmbNo)
	}

	// 로그 분류 (식별자) : 요청 및 응답, 어플리케이션 로그, 어플리케이션 오류, 어플리케이션 예외, 데이터수집
	if len(pDiv) > 0 {
		logEvt.Str("div", pDiv)
	}

	// 트랜잭션 (식별자) : 트랜잭션 식별자를 어떻게 구성할지는 확인중임. gorm에서 지원하는 식별자가 있는지 또는 없다면 어떤 규칙으로 할지 등
	if len(pTrxId) > 0 {
		logEvt.Str("trx", pTrxId)
	}

	if len(pLogKey) > 0 {
		logEvt.Str("logKey", pLogKey)
	}

	var c int
	if args == nil || len(args) < 1 {
		c = 1
	} else {
		c = len(args)
	}
	pc, fn, line, _ := runtime.Caller(c)

	logEvt.Str("callFunc", getTail(runtime.FuncForPC(pc).Name(), "/")+"()")
	logEvt.Str("callFile", "'"+getTail(fn, "/")+"'"+" Line : "+strconv.Itoa(line))

	logEvt = logEvt.Stack().Caller(c)

	if len(args) > 0 {
		//logEvt.Msg(fmt.Sprint(args...))
		//logEvt.Msgf("", args...)
		logEvt.Msgf("", fmt.Sprint(args...))
	} else {
		logEvt.Send()
	}
}

// https://github.com/nikoksr/notify
// 텔레그램으로의 로그 후킹
var wg sync.WaitGroup

type TelegramHook struct{}

func (t *TelegramHook) Run(
	e *zerolog.Event,
	level zerolog.Level,
	message string,
) {
	if level > zerolog.TraceLevel {
		wg.Add(1)
		go func() {
			_ = notifyTelegram("", message)
			wg.Done()
		}()
	}
}

func notifyTelegram(title, msg string) error {
	telegramService, err := telegram.New(
		"<telegram bot token>",
	)
	if err != nil {
		return err
	}

	telegramService.AddReceivers(5656329083)

	notifier := notify.New()

	notifier.UseServices(telegramService)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	defer cancel()

	return notifier.Send(ctx, title, msg)
}

//func main() {
//	logger := zerolog.New(os.Stdout).
//		Level(zerolog.TraceLevel).
//		With().
//		Timestamp().
//		Logger()
//
//	logger = logger.Hook(&TelegramHook{})
//
//	logger.Trace().Msg("trace message")
//	logger.Debug().Msg("debug message")
//	logger.Info().Msg("info message")
//	logger.Warn().Msg("warn message")
//	logger.Error().Msg("error message")
//	logger.WithLevel(zerolog.FatalLevel).Msg("fatal message")
//	logger.WithLevel(zerolog.PanicLevel).Msg("panic message")
//
//	wg.Wait()
//}

// https://www.soberkoder.com/go-gorm-logging/
// GormLogger struct
type GormLogger struct {
	logger.Writer
	logger.Config
	infoStr, warnStr, errStr            string
	traceStr, traceErrStr, traceWarnStr string
}

// Print - Log Formatter
func (d *GormLogger) Print(v ...interface{}) {
	var logEvt *zerolog.Event
	switch v[0] {
	case "sql":
		logEvt.
			Str("module", "gorm").
			Str("type", "sql").
			Interface("rows_returned", v[5]).
			Interface("src", v[1]).
			Interface("values", v[4]).
			Interface("duration", v[2]).
			Msg(fmt.Sprint(v[3]))
	case "log":
		logEvt.
			Str("module", "gorm").
			Str("type", "log").
			Msg(fmt.Sprint(v[2]))
	}
}

func (d *GormLogger) LogMode(l logger.LogLevel) *GormLogger {
	newlogger := d
	newlogger.LogLevel = l
	return d
}
func (d *GormLogger) Info(ctx context.Context, s string, i ...interface{}) {
	Logger.Info().Msgf(s, i)
}
func (d *GormLogger) Warn(ctx context.Context, s string, i ...interface{}) {
	Logger.Warn().Msgf(s, i)
}
func (d *GormLogger) Error(ctx context.Context, s string, i ...interface{}) {
	Logger.Error().Msgf(s, i)
}
func (d *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	sql, rowsAffected := fc()
	Logger.Info().
		Str("sql", sql).
		Int64("rowsAffected", rowsAffected).
		Str("begin", begin.Format(time.RFC3339)).
		Err(err).
		Send()
}
