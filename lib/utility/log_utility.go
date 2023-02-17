package utility

import (
	"context"
	"errors"
	"gorm.io/gorm/logger"
	"os"
	"path/filepath"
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
	zlog "github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
	"io/ioutil"
	"runtime/debug"
	"strings"
	"sync"
)

func init() {
	//InitLogger()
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
		)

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
				PrintLog_Legacy(bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", string(byteBody))
				PrintLog_Legacy(bcncommon.SystemLogDebug, "PrettyString err", err.Error())
			}
		}
		//reqBody = string(byteBody)
		//PrintLog_Legacy(bcncommon.SystemLogDebug, ":::::::::::::: API Request", useConfig.AuthConfig.SvcURL+c.FullPath(), reqBody)
		PrintLog_Legacy(bcncommon.SystemLogDebug, "\n:::::::::::::: API Request", "\n", useConfig.AuthConfig.SvcURL+c.FullPath(), "\n", reqBody)
	}
}

// GinResponseBodyLogMiddleware gin 응답 본문 로깅 미들웨어
func GinResponseBodyLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			res string
			blw *bodyLogWriter
			err error
		)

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
				PrintLog_Legacy(bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", blw.body.String())
				PrintLog_Legacy(bcncommon.SystemLogDebug, "PrettyString err", err.Error())
			}
		}
		//res = blw.body.String()
		//PrintLog_Legacy(bcncommon.SystemLogDebug, "API Response ::::::::::::::", useConfig.AuthConfig.SvcURL+c.FullPath(), res)
		PrintLog_Legacy(bcncommon.SystemLogDebug, "\nAPI Response ::::::::::::::", "\n", useConfig.AuthConfig.SvcURL+c.FullPath(), "\n", res, "\n")
	}
}

// GUIDE DOCS - https://betterstack.com/community/guides/logging/zerolog/
// Logger
var (
	Logger zerolog.Logger
	logEvt *zerolog.Event

	lvlMap = map[string]zerolog.Level{
		bcncommon.SystemLogInfo:  zerolog.InfoLevel,
		bcncommon.SystemLogDebug: zerolog.DebugLevel,
		bcncommon.SystemLogTrace: zerolog.TraceLevel,
		bcncommon.SystemLogWarn:  zerolog.WarnLevel,
		bcncommon.SystemLogError: zerolog.ErrorLevel,
	}
)

func InitLogger() {
	// log mode 가 Y 가 아니면 초기화하지 않음
	if strings.Compare(useConfig.SystemLogFlag, "Y") != 0 {
		return
	}

	// file or console
	var logWriter *os.File
	if strings.Compare(useConfig.SystemLogPrintMode, "F") == 0 {
		file, err := os.OpenFile(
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
	// unix time
	//zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	zerolog.TimeFieldFormat = "2006-01-02 15:04:05"

	// new default logger
	Logger = zerolog.New(logWriter).Level(zerolog.ErrorLevel)

	// set log level from config
	zerolog.SetGlobalLevel(lvlMap[useConfig.SystemLogMode])

	// custom field name
	//zerolog.TimestampFieldName = "t"
	//zerolog.LevelFieldName = "l"
	zerolog.MessageFieldName = "msg"

	// log parts order
	//partsOrder := []string{"time", "level", "caller"}
	//partsOrder = append(partsOrder, "div")
	//partsOrder = append(partsOrder, "mmb")
	//partsOrder = append(partsOrder, "trx")
	//partsOrder = append(partsOrder, "pLogKey")
	//partsOrder = append(partsOrder, "message")

	// default log format
	//consoleWriter := horizontal.ConsoleWriter{Out: os.Stderr}
	//consoleWriter := zerolog.ConsoleWriter{Out: logWriter, TimeFormat: time.RFC3339}
	consoleWriter := zerolog.ConsoleWriter{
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
		//PartsExclude: []string{
		//	zerolog.TimestampFieldName,
		//},
		//PartsOrder: partsOrder,
	}

	// define log format : 시스템 모드에 따른 로그 출력방식 정의
	switch useConfig.SystemMode {
	case bcncommon.SystemModeLocal:
		// simple format
		Logger = zlog.Output(consoleWriter).With().
			Timestamp().
			Stack().
			Caller().
			Logger()
	case bcncommon.SystemModeDev:
		// multiple format log output : both simple and json
		multi := zerolog.MultiLevelWriter(consoleWriter, logWriter)
		Logger = zerolog.New(multi).With().
			Timestamp().
			Stack().
			Caller().
			Logger()
	default:
		// default json format
		Logger = zerolog.New(logWriter).With().
			Timestamp().
			Stack().
			Caller().
			Logger()
	}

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

func Sample_log() {
	Logger.Error().
		Stack().
		Err(errors.New("file open failed!")).
		Msg("something happened!")

	err := errors.New("failed to connect to database")
	Logger.Fatal().Err(err).Msg("something catastrophic happened!")

	Logger.WithLevel(zerolog.FatalLevel).
		Err(err).
		Msg("something catastrophic happened!")
}

// PrintLog_Legacy_logger :
func PrintLog_Legacy_logger(pLogMode string, pLogKey string, args ...any) {

	var (
		div string
		mmb string
		trx string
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
		logEvt = Logger.Error().Stack()
	}

	// 로그 분류 (식별자) : 요청 및 응답, 어플리케이션 로그, 어플리케이션 오류, 어플리케이션 예외, 데이터수집
	if len(div) > 0 {
		logEvt.Str("div", div)
	}

	// 사용자 (식별자) : 플랫폼 사용자 번호
	if len(mmb) > 0 {
		logEvt.Str("mmb", mmb)
	}

	// 트랜잭션 (식별자) : 트랜잭션 식별자를 어떻게 구성할지는 확인중임. gorm에서 지원하는 식별자가 있는지 또는 없다면 어떤 규칙으로 할지 등
	if len(trx) > 0 {
		logEvt.Str("trx", trx)
	}

	if len(pLogKey) > 0 {
		logEvt.Str("logKey", pLogKey)
	}

	if len(args) > 0 {
		//logEvt.Str("logMsg", fmt.Sprintln(args...))
		logEvt.Msg(fmt.Sprintln(args...))
	}

	//zerolog.MessageFieldName = "logKey"
	//
	//if len(pLogKey) > 0 {
	//	logEvt.Msg(pLogKey)
	//} else {
	//	logEvt.Send()
	//}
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
type GormLogger struct{}

// Print - Log Formatter
func (d *GormLogger) Print(v ...interface{}) {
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
			Str("type", "sql").
			Msg(fmt.Sprint(v[2]))
	}
}

func (d *GormLogger) LogMode(level logger.LogLevel) logger.Interface {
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
