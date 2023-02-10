package utility

import (
	"context"
	"os"
	"path/filepath"
	"time"

	bcncommon "bcapi/com/bizconst/common"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/nikoksr/notify"
	"github.com/nikoksr/notify/service/telegram"
	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
	"github.com/sirupsen/logrus"
	"io/ioutil"
	"runtime/debug"
	"strings"
	"sync"
)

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
		PrintLog(bcncommon.SystemLogDebug, "SESSION_TOKEN", c.Request.Header.Get(bcncommon.HeaderA))

		// c.Request.Body 복사
		byteBody, _ = ioutil.ReadAll(c.Request.Body)
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(byteBody))

		if len(byteBody) > 0 {
			reqBody, err = PrettyString(string(byteBody))
			if err != nil {
				PrintLog(bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", string(byteBody))
				PrintLog(bcncommon.SystemLogDebug, "PrettyString err", err.Error())
			}
		}
		PrintLog(bcncommon.SystemLogDebug, "\n:::::::::::::: API Request", "\n", useConfig.AuthConfig.SvcURL+c.FullPath(), "\n", reqBody)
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
				PrintLog(bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", blw.body.String())
				PrintLog(bcncommon.SystemLogDebug, "PrettyString err", err.Error())
			}
		}
		PrintLog(bcncommon.SystemLogDebug, "\nAPI Response ::::::::::::::", "\n", useConfig.AuthConfig.SvcURL+c.FullPath(), "\n", res, "\n")
	}
}

// https://www.soberkoder.com/go-gorm-logging/
// GormLogger struct
type GormLogger struct{}

// Print - Log Formatter
func (*GormLogger) Print(v ...interface{}) {
	switch v[0] {
	case "sql":
		LogEvt.
			Str("module", "gorm").
			Str("type", "sql").
			Interface("rows_returned", v[5]).
			Interface("src", v[1]).
			Interface("values", v[4]).
			Interface("duration", v[2]).
			Msg(fmt.Sprint(v[3]))
	case "log":
		LogEvt.
			Str("module", "gorm").
			Str("type", "sql").
			Msg(fmt.Sprint(v[2]))
	}
}

// GUIDE DOCS - https://betterstack.com/community/guides/logging/zerolog/
// Logger
var (
	Logger zerolog.Logger
	LogEvt *zerolog.Event

	lvlMap = map[string]zerolog.Level{
		"I": zerolog.InfoLevel,
		"D": zerolog.DebugLevel,
		"T": zerolog.TraceLevel,
		"W": zerolog.WarnLevel,
		"E": zerolog.ErrorLevel,
	}
)

func InitLogger() {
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

	// 콜러 스택 출력을 위한 설정
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	// unix time
	//zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	zerolog.TimeFieldFormat = "2006-01-02 15:04:05"

	// new default logger
	Logger = zerolog.New(os.Stdout).Level(zerolog.ErrorLevel)

	// set log level from config
	zerolog.SetGlobalLevel(lvlMap[useConfig.SystemLogMode])

	// default log format
	//consoleWriter := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: zerolog.TimeFieldFormat,
		//FormatLevel: func(i interface{}) string {
		//	return strings.ToUpper(fmt.Sprintf("[%s]", i))
		//},
		FormatMessage: func(i interface{}) string {
			return fmt.Sprintf("| %s |", i)
		},
		FormatCaller: func(i interface{}) string {
			return filepath.Base(fmt.Sprintf("%s", i))
		},
		//PartsExclude: []string{
		//	zerolog.TimestampFieldName,
		//},
	}

	// define log format : 시스템 모드에 따른 로그 출력방식 정의
	//switch useConfig.SystemMode {
	switch os.Args[2] {
	case "LOC":
		//partsOrder := []string{"time", "level", "caller"}
		//
		//if len(div) > 0 {
		//	partsOrder = append(partsOrder, "div")
		//}
		//
		//if len(mmb) > 0 {
		//	partsOrder = append(partsOrder, "mmb")
		//}
		//
		//if len(trx) > 0 {
		//	partsOrder = append(partsOrder, "trx")
		//}
		//
		//if len(pLogKey) > 0 {
		//	partsOrder = append(partsOrder, "pLogKey")
		//}
		//
		//partsOrder = append(partsOrder, "message")
		//
		//logger = zlog.Output(zerolog.ConsoleWriter{Out: os.Stderr, PartsOrder: partsOrder})

		// simple format
		Logger = zlog.Output(consoleWriter).With().
			Caller().
			Int("pid", os.Getpid()).
			Logger()
	case "DEV":
		// multiple format log output : both simple and json
		multi := zerolog.MultiLevelWriter(consoleWriter, os.Stdout)
		Logger = zerolog.New(multi).With().
			Timestamp().
			Caller().
			Int("pid", os.Getpid()).
			Logger()
	default:
		// default json format
		Logger = zerolog.New(os.Stdout).With().
			Int("pid", os.Getpid()).
			Logger()
	}

	// sampler - 메시지 중복 로그 처리
	infoSampler := &zerolog.BurstSampler{
		Burst:  3,
		Period: 1 * time.Second,
	}

	warnSampler := &zerolog.BurstSampler{
		Burst:  3,
		Period: 1 * time.Second,
		// Log every 5th message after exceeding the burst rate of 3 messages per
		// second
		NextSampler: &zerolog.BasicSampler{N: 5},
	}

	errorSampler := &zerolog.BasicSampler{N: 2}
	Logger = Logger.
		Sample(zerolog.LevelSampler{
			WarnSampler:  warnSampler,
			InfoSampler:  infoSampler,
			ErrorSampler: errorSampler,
		})

	//for i := 1; i <= 10; i++ {
	//	Logger.Info().Msgf("a message from the gods: %d", i)
	//	Logger.Warn().Msgf("warn message: %d", i)
	//	Logger.Error().Msgf("error message: %d", i)
	//}

	// print system info
	Logger.Info().
		Str("go_version", buildInfo.GoVersion).
		Str("git_revision", gitRevision).
		Msg("SYSTEM VERSION INFORMATION")

	// Hook logs
	Logger = Logger.Hook(&TelegramHook{})
}

// PrintLog :
func PrintLog(pLogMode string, pLogKey string, args ...interface{}) {
	// log flag
	if strings.Compare(useConfig.SystemLogFlag, "Y") != 0 {
		return
	}

	// log mode : 시스템 로그 모드와 일치할 때만 로그 출력
	if !strings.ContainsAny(useConfig.SystemLogMode, pLogMode) {
		return
	}

	if len(useConfig.SystemLogPrintMode) < 1 {
		return
	}

	// print mode : file(F), console(P)
	switch useConfig.SystemLogPrintMode {
	case "F":
		logrus.Println("")
		fmt.Println("")
	case "P":
		var (
			div string
			mmb string
			trx string
		)

		// log level
		switch pLogMode {
		case "I":
			LogEvt = Logger.Info()
		case "D":
			// 콜러를 출력하고 싶은데, 이곳에서 호출하기 때문에 이 함수가 항상 출력되고 있음
			//logger = logger.With().Caller().Logger()
			LogEvt = Logger.Debug()
		case "T":
			LogEvt = Logger.Trace()
		case "W":
			LogEvt = Logger.Warn()
		case "E":
			// 에러인 경우 함수 콜러 스택 모두 출력
			LogEvt = Logger.Error().Stack()
		}

		// 로그 분류 (식별자) : 요청 및 응답, 어플리케이션 로그, 어플리케이션 오류, 어플리케이션 예외, 데이터수집
		if len(div) > 0 {
			LogEvt.Str("div", div)
		}

		// 사용자 (식별자) : 플랫폼 사용자 번호
		if len(mmb) > 0 {
			LogEvt.Str("mmb", mmb)
		}

		// 트랜잭션 (식별자) : 트랜잭션 식별자를 어떻게 구성할지는 확인중임. gorm에서 지원하는 식별자가 있는지 또는 없다면 어떤 규칙으로 할지 등
		if len(trx) > 0 {
			LogEvt.Str("trx", trx)
		}

		if len(pLogKey) > 0 {
			LogEvt.Str("logKey", pLogKey)
		}

		LogEvt.Msg(fmt.Sprint(args...))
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
