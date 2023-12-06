package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"encoding/json"
	"fmt"
	"gorm.io/gorm/logger"
	"net/smtp"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"time"

	//"github.com/UnnoTed/horizontal"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"strings"

	goteamsnotify "github.com/atc0005/go-teams-notify/v2"
)

// Logger
// GUIDE DOCS - https://betterstack.com/community/guides/logging/zerolog/
// https://pkg.go.dev/github.com/rs/zerolog#readme-getting-started
// customize - https://github.com/rs/zerolog/issues/84
var (
	Logger    zerolog.Logger
	teamsHook TeamsHook
	emailHook EmailHook
	emails    []string

	GormLogLvl  logger.LogLevel // 데이터베이스 로그 레벨
	ZeroLogLvl  zerolog.Level
	HookLvl     zerolog.Level
	MailHookLvl zerolog.Level

	// 제로로그를 로그모드로 변환
	zeroLvlToLogMode = map[zerolog.Level]bcncommon.SystemLogMode{
		zerolog.TraceLevel: bcncommon.SystemLogTrace,
		zerolog.DebugLevel: bcncommon.SystemLogDebug,
		zerolog.InfoLevel:  bcncommon.SystemLogInfo,
		zerolog.WarnLevel:  bcncommon.SystemLogWarn,
		zerolog.ErrorLevel: bcncommon.SystemLogError,
		zerolog.FatalLevel: bcncommon.SystemLogFatal,
		zerolog.PanicLevel: bcncommon.SystemLogPanic,
	}

	// 로그모드를 제로로그로 변환
	logModeToZeroLog = map[bcncommon.SystemLogMode]zerolog.Level{
		bcncommon.SystemLogTrace: zerolog.TraceLevel,
		bcncommon.SystemLogDebug: zerolog.DebugLevel,
		bcncommon.SystemLogInfo:  zerolog.InfoLevel,
		bcncommon.SystemLogWarn:  zerolog.WarnLevel,
		bcncommon.SystemLogError: zerolog.ErrorLevel,
		bcncommon.SystemLogFatal: zerolog.FatalLevel,
		bcncommon.SystemLogPanic: zerolog.PanicLevel,
	}

	// 시스템 로그 모드별 각종 모듈의 로그레벨 정의 - 각종 로그레벨을 변경하고자 할 때 여기서 변경하면 됨.
	logsLvl = map[bcncommon.SystemLogMode]lvls{
		bcncommon.SystemLogTrace: lvls{
			bcncommon.SystemLogDebug, logger.Info, PpLogLvlInfo, zerolog.TraceLevel, zerolog.DebugLevel, zerolog.ErrorLevel},
		bcncommon.SystemLogDebug: lvls{
			bcncommon.SystemLogDebug, logger.Info, PpLogLvlDebug, zerolog.DebugLevel, zerolog.DebugLevel, zerolog.ErrorLevel},
		bcncommon.SystemLogInfo: lvls{
			bcncommon.SystemLogWarn, logger.Info, PpLogLvlDebug, zerolog.InfoLevel, zerolog.DebugLevel, zerolog.ErrorLevel},
		bcncommon.SystemLogWarn: lvls{
			bcncommon.SystemLogWarn, logger.Info, PpLogLvlError, zerolog.WarnLevel, zerolog.DebugLevel, zerolog.ErrorLevel},
		bcncommon.SystemLogError: lvls{
			bcncommon.SystemLogError, logger.Info, PpLogLvlError, zerolog.ErrorLevel, zerolog.DebugLevel, zerolog.ErrorLevel},
		bcncommon.SystemLogFatal: lvls{
			bcncommon.SystemLogError, logger.Info, PpLogLvlError, zerolog.ErrorLevel, zerolog.DebugLevel, zerolog.ErrorLevel},
		bcncommon.SystemLogPanic: lvls{
			bcncommon.SystemLogError, logger.Info, PpLogLvlFatal, zerolog.ErrorLevel, zerolog.DebugLevel, zerolog.ErrorLevel},
	}
)

// 시스템 로그 모드 설정을 위한 각종 모듈
type lvls struct {
	// API 미들웨어 Req/Res
	apiRequestLogBaseLvl bcncommon.SystemLogMode
	// 데이터베이스 Grom
	gormLogLvl logger.LogLevel
	// 핀포인트
	ppLogLvl PpLogLvlType
	// 제로로그
	zeroLogLvl zerolog.Level
	// 팀즈 후킹
	hookLvl zerolog.Level
	// 이메일 후킹
	mailHookLvl zerolog.Level
}

// 각 모듈에 로그레벨 설정
func setLogLvls(lvls lvls) {
	ApiRequestLogBaseLvl = lvls.apiRequestLogBaseLvl
	GormLogLvl = lvls.gormLogLvl
	PpLogLvl = lvls.ppLogLvl
	ZeroLogLvl = lvls.zeroLogLvl
	HookLvl = lvls.hookLvl
	MailHookLvl = lvls.mailHookLvl
}

func InitLogger() {

	var (
		logWriter, file *os.File
		err             error
		output          zerolog.ConsoleWriter
		multi           zerolog.LevelWriter
		//partsOrder []string
	)

	// 각 모듈에 로그레벨 설정 - SystemLogMode 기준으로 설정됨
	setLogLvls(logsLvl[bcncommon.SystemLogMode(bmlcommon.GetConfig().SystemLogMode)])

	// file or console
	if strings.Compare(bmlcommon.GetConfig().SystemLogPrintMode, "F") == 0 {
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
	switch bcncommon.LogSystemMode(bmlcommon.GetConfig().LogSystemMode) {
	case bcncommon.LogSystemModeReal:
		// new default logger
		Logger = zerolog.New(logWriter)
	case bcncommon.LogSystemModeStage, bcncommon.LogSystemModeDev, bcncommon.LogSystemModeLocal:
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
	//switch bmlcommon.GetConfig().LogSystemMode {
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
		Int("pid", os.Getpid()).
		Str("go_version", buildInfo.GoVersion).
		Str("git_revision", gitRevision).
		Str("zerolog_global_level", strconv.Itoa(int(zerolog.GlobalLevel()))).
		Msg("SYSTEM VERSION INFORMATION")

	// PrintLog() 에서 동일 파라미터로 사용하려다 보니 복합적으로 쓰임새가 생김
	for _, v := range bmlcommon.GetConfig().LogConfig.TeamsChannel {
		// v.Name은 LogSystemMode 전체와, SystemLogMode의 커스텀명이 복합적으로 들어가 있음 그러므로 해당하는 키에 대해서만 설정될 것임
		defaultHookTeamsChannels[bcncommon.LogSystemMode(v.Name)] = v.Info.Url
		customHookTeamsChannels[bcncommon.SystemLogMode(v.Name)] = make(map[bcncommon.LogSystemMode]string)
		for _, w := range strings.Split(v.Info.AllowsLogSystemModes, ",") {
			// LogSystemMode 키값으로 url을 조회하기 위해 AllowsLogSystemModes를 키로 동일한 url을 넣어줌
			customHookTeamsChannels[bcncommon.SystemLogMode(v.Name)][bcncommon.LogSystemMode(w)] = v.Info.Url
		}
	}

	for _, v := range bmlcommon.GetConfig().LogConfig.Emails {
		emails = append(emails, v.Email)
	}

	// Hook logs
	teamsHook = TeamsHook{
		hookYn: true,
		title:  string(zeroLvlToLogMode[ZeroLogLvl]),
	}
	Logger = Logger.Hook(&teamsHook)
	teamsHook.wg.Wait()
	// 로그 메일 전송은 운영에서만 사용
	if strings.Compare(bmlcommon.GetConfig().LogSystemMode, bcncommon.SystemModeReal) == 0 {
		emailHook = EmailHook{
			hookYn: true,
			title:  string(zeroLvlToLogMode[ZeroLogLvl]),
		}
		Logger = Logger.Hook(&emailHook)
		emailHook.wg.Wait()
	}
}

// NOTI
// https://github.com/nikoksr/notify
// https://betterstack.com/community/guides/logging/zerolog/

var (
	mstClient = goteamsnotify.NewTeamsClient()
	//targetUrl string

	// 팀즈 '서비스 개발' 팀의 'incomming webhook' 앱으로 생성한 웹훅 주소
	defaultHookTeamsChannels = make(map[bcncommon.LogSystemMode]string)
	customHookTeamsChannels  = make(map[bcncommon.SystemLogMode]map[bcncommon.LogSystemMode]string)
)

// SendEmailUsingSMTP SMTP 메일 전송
func SendEmailUsingSMTP(smtpServer string, smtpPort int, username, password string, to []string, subject, body string) error {
	// 인증 정보 설정
	auth := smtp.PlainAuth("", username, password, smtpServer)

	// 메일 헤더 설정
	header := make(map[string]string)
	header["From"] = username
	header["To"] = to[0]
	header["Subject"] = subject

	// 메일 내용 설정
	message := ""
	for key, value := range header {
		message += fmt.Sprintf("%s: %s\r\n", key, value)
	}
	message += "\r\n" + body

	// SMTP 서버 연결 및 전송
	err := smtp.SendMail(fmt.Sprintf("%s:%d", smtpServer, smtpPort), auth, username, to, []byte(message))
	if err != nil {
		return err
	}

	return nil
}

// PrintLog :
func PrintLog(pInfo interface{}, pLogMode bcncommon.SystemLogMode, pLogKey string, args ...any) {

	// 로그 사용여부에 따른 분기
	if strings.Compare(bmlcommon.GetConfig().SystemLogFlag, "Y") != 0 {
		return
	}

	var (
		reqId, mmbNo, st, argsStr, lvlStr string

		ri     RequestInfo
		logEvt *zerolog.Event // 이벤트는 로그 이벤트를 나타냅니다. Logger의 레벨 방식 중 하나에 의해 인스턴스화되고 Msg 또는 Msgf 방식에 의해 종료됩니다.
		title  string
	)

	{ // 로그 레벨
		// 커스텀 로그인 경우
		if len(pLogMode) > 1 {
			// 디버그 레벨로 설정
			logEvt = Logger.WithLevel(zerolog.DebugLevel)
		} else {
			// 로그의 종류에 따른 로거레벨이 반영된 이벤트
			if pLogMode == bcncommon.SystemLogFatal ||
				pLogMode == bcncommon.SystemLogPanic ||
				pLogMode == bcncommon.SystemLogHookMSTeams {
				logEvt = Logger.WithLevel(zerolog.ErrorLevel)
			} else {
				logEvt = Logger.WithLevel(logModeToZeroLog[pLogMode])
			}
		}
		logEvt.Caller()
	}

	{ // pInfo(회원 또는 관리자 계정정보) 계정정보에서 회원번호 및 세션토큰 가져오기
		info, _ := json.Marshal(pInfo)
		_ = json.Unmarshal(info, &ri)

		// 회원번호
		reqId = ri.ReqId
		if len(ri.MmbNo) > 0 {
			mmbNo = ri.MmbNo
		}
		// 관리자 번호
		if len(ri.AdmnNo) > 0 {
			mmbNo = ri.AdmnNo
		}
		// 세션토큰
		st = ri.SessionToken
	}

	// SystemLogHookMSTeams 에서 중복이지만, aws athena 에서 다음항목들의 키로 쿼리하기 위함.
	logEvt.Str("Key", pLogKey).
		Str("MmbNo", mmbNo).
		Str("T", st).
		Str("ReqID", reqId)

	pc, fn, line, _ := runtime.Caller(1)

	{ // 팀즈 및 메일 로그 생성
		lvlStr = strings.ToUpper(logModeToZeroLog[pLogMode].String())
		// 커스텀 모드인 경우
		if len(pLogMode) > 1 {
			lvlStr = string(pLogMode)
		}

		// hook title
		title = "[" + lvlStr + "] " + pLogKey

		// 팀즈 컨텐츠 설정
		configContentsOfTeamsLog(pLogMode, title, mmbNo, st, reqId, fn, pc, line)

		// 괄호의 조건일 때, yn이 false 가 되어 후킹되지 않음
		teamsHook.SetHookYn(!(logModeToZeroLog[pLogMode] < HookLvl &&
			(pLogMode == bcncommon.SystemLogTrace ||
				pLogMode == bcncommon.SystemLogDebug ||
				pLogMode == bcncommon.SystemLogInfo ||
				pLogMode == bcncommon.SystemLogWarn ||
				pLogMode == bcncommon.SystemLogError ||
				pLogMode == bcncommon.SystemLogFatal ||
				pLogMode == bcncommon.SystemLogPanic)))

		// 메일 컨텐츠 설정
		configContentsOfMailLog(title, mmbNo, st, reqId, fn, pc, line)

		// 로그레벨에 따른 메일로그 비활성화
		if logModeToZeroLog[pLogMode] < MailHookLvl {
			emailHook.SetHookYn(false)
		}
	}

	if len(args) > 0 {
		//argsStr = fmt.Sprint(args...)
		argsStr = concatenateWithSeparator(" | ", args...)
	}
	logEvt.Msg(argsStr)
}

func configContentsOfTeamsLog(pLogMode bcncommon.SystemLogMode, title, mmbNo, st, reqId, fn string, pc uintptr, line int) {
	// 웹훅 주소 - 시스템모드에 따른 기본값
	teamsHook.targetUrl = defaultHookTeamsChannels[bcncommon.LogSystemMode(bmlcommon.GetConfig().LogSystemMode)]
	// 커스텀 모드인 경우
	if len(pLogMode) > 1 {
		// AllowsLogSystemModes == LogSystemMode 일치하여야만 url이 생성될 것임
		teamsHook.targetUrl = customHookTeamsChannels[pLogMode][bcncommon.LogSystemMode(bmlcommon.GetConfig().LogSystemMode)]
	}

	h, _ := os.Hostname()
	title = fmt.Sprintf("%s :: %s%s", h, bmlcommon.GetConfig().LogSystemMode, title)
	teamsHook.SetTitle(title)
	teamsHook.SetContents([]string{
		formatLogContents(false, "Member No.", mmbNo),
		formatLogContents(false, "Token", st),
		formatLogContents(false, "Gin Request ID", reqId),
		formatLogContents(false, "Func", "'"+getTail(fn, "/")+"'"+" : "+strconv.Itoa(line)+"-"+getTail(runtime.FuncForPC(pc).Name(), "/")+"() "),
	})
}

func configContentsOfMailLog(title, mmbNo, st, reqId, fn string, pc uintptr, line int) {
	// mailHook contents
	emailHook.SetTitle(title)
	emailHook.SetContents([]string{
		formatLogContents(true, "Member No.", mmbNo),
		formatLogContents(true, "Token", st),
		formatLogContents(true, "Gin Request ID", reqId),
		formatLogContents(true, "Func", "'"+getTail(fn, "/")+":"+strconv.Itoa(line)+"'-"+getTail(runtime.FuncForPC(pc).Name(), "/")+"() "),
	})
}

func concatenateWithSeparator(separator string, values ...interface{}) string {
	var result []string

	// 모든 값에 대해 문자열로 변환하고 구분자로 연결
	for _, value := range values {
		result = append(result, fmt.Sprintf("%v", value))
	}

	// 문자열 슬라이스를 구분자로 연결하여 반환
	return strings.Join(result, separator)
}

// 메일 컨텐츠로 변환
func formatLogContents(html bool, heading, content string) string {
	if html {
		return fmt.Sprintf("<p><strong>%s</strong>: %s</p>", heading, content)
	}
	return fmt.Sprintf("* %s : %s", heading, content)
}

func getTail(str string, div string) string {
	if str == "" {
		return ""
	}
	funcStrs := strings.Split(str, div)
	return funcStrs[len(funcStrs)-1]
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
