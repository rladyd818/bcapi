package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-contrib/requestid"
	"io"
	"log"
	"net"
	"net/http"
	"net/smtp"
	"os"
	"path/filepath"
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
	"strings"

	goteamsnotify "github.com/atc0005/go-teams-notify/v2"
	"github.com/atc0005/go-teams-notify/v2/adaptivecard"
)

// ApiRequestLogBaseLvl API request 로그 기준레벨
var ApiRequestLogBaseLvl bcncommon.SystemLogMode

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

// ipRange - a structure that holds the start and end of a range of ip addresses
type ipRange struct {
	start net.IP
	end   net.IP
}

// inRange - check to see if a given ip address is within a range given
func inRange(r ipRange, ipAddress net.IP) bool {
	// strcmp type byte comparison
	if bytes.Compare(ipAddress, r.start) >= 0 && bytes.Compare(ipAddress, r.end) < 0 {
		return true
	}
	return false
}

var privateRanges = []ipRange{
	ipRange{
		start: net.ParseIP("10.0.0.0"),
		end:   net.ParseIP("10.255.255.255"),
	},
	ipRange{
		start: net.ParseIP("100.64.0.0"),
		end:   net.ParseIP("100.127.255.255"),
	},
	ipRange{
		start: net.ParseIP("172.16.0.0"),
		end:   net.ParseIP("172.31.255.255"),
	},
	ipRange{
		start: net.ParseIP("192.0.0.0"),
		end:   net.ParseIP("192.0.0.255"),
	},
	ipRange{
		start: net.ParseIP("192.168.0.0"),
		end:   net.ParseIP("192.168.255.255"),
	},
	ipRange{
		start: net.ParseIP("198.18.0.0"),
		end:   net.ParseIP("198.19.255.255"),
	},
}

// isPrivateSubnet - check to see if this ip is in a private subnet
func isPrivateSubnet(ipAddress net.IP) bool {
	// my use case is only concerned with ipv4 atm
	if ipCheck := ipAddress.To4(); ipCheck != nil {
		// iterate over all our ranges
		for _, r := range privateRanges {
			// check if this ip is in a private range
			if inRange(r, ipAddress) {
				return true
			}
		}
	}
	return false
}

func getIPAdress(r *http.Request) string {
	var ipAddress string
	for _, h := range []string{"X-Forwarded-For", "X-Real-Ip", "CF-Connecting-IP", "x-original-forwarded-for"} {
		for _, ip := range strings.Split(r.Header.Get(h), ",") {
			// header can contain spaces too, strip those out.
			ip = strings.TrimSpace(ip)
			realIP := net.ParseIP(ip)
			if !realIP.IsGlobalUnicast() || isPrivateSubnet(realIP) {
				// bad address, go to next
				continue
			} else {
				ipAddress = ip
				goto Done
			}
		}
	}
Done:
	return ipAddress
}

func PrettyString(str string) (string, error) {
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, []byte(str), "", "    "); err != nil {
		return "", err
	}
	return prettyJSON.String(), nil
}

// GinGetRequestLogMiddleware gin GET 요청 로깅 미들웨어
func GinGetRequestLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			reqInfo RequestInfo
		)

		reqInfo.ReqId = requestid.Get(c)
		reqInfo.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		// 요청 토큰
		PrintLog(reqInfo, bcncommon.SystemLogDebug, "SESSION_TOKEN", c.Request.Header.Get(bcncommon.HeaderA))

		// 쿼리 파라미터를 키와 값으로 예쁘게 출력
		queryParams := c.Request.URL.Query()
		queryString := ""
		for key, values := range queryParams {
			for _, value := range values {
				queryString += fmt.Sprintf(" %s=%s ", key, value)
			}
		}

		PrintLog(reqInfo, ApiRequestLogBaseLvl, ":::::::::::::: API Request (GET)", getIPAdress(c.Request), c.Request.Header.Get(bcncommon.HeaderV), useConfig.AuthConfig.SvcURL+c.FullPath(), "Query Parameters:", queryString)
	}
}

// GinPostRequestLogMiddleware gin 요청 로깅 미들웨어
func GinPostRequestLogMiddleware() gin.HandlerFunc {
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
		byteBody, _ = io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(byteBody))

		reqBody = string(byteBody)
		// 특정 로그레벨에서는 개행문자를 제거
		switch bcncommon.SystemLogMode(useConfig.SystemLogMode) {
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

		fmt.Println("~~~~", getIPAdress(c.Request))
		PrintLog(reqInfo, ApiRequestLogBaseLvl, ":::::::::::::: API Request", getIPAdress(c.Request), c.Request.Header.Get(bcncommon.HeaderV), useConfig.AuthConfig.SvcURL+c.FullPath(), reqBody)
	}
}

// GinPostResponseBodyLogMiddleware gin 응답 본문 로깅 미들웨어
func GinPostResponseBodyLogMiddleware() gin.HandlerFunc {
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
		switch bcncommon.SystemLogMode(useConfig.SystemLogMode) {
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
	Logger           zerolog.Logger
	ZeroLogLvl       zerolog.Level
	HookLvl          zerolog.Level
	MailHookLvl      zerolog.Level
	hook             TeamsHook
	mailHook         MailHook
	zeroLvlToLogMode = map[zerolog.Level]bcncommon.SystemLogMode{
		zerolog.TraceLevel: bcncommon.SystemLogTrace,
		zerolog.DebugLevel: bcncommon.SystemLogDebug,
		zerolog.InfoLevel:  bcncommon.SystemLogInfo,
		zerolog.WarnLevel:  bcncommon.SystemLogWarn,
		zerolog.ErrorLevel: bcncommon.SystemLogError,
		zerolog.FatalLevel: bcncommon.SystemLogFatal,
		zerolog.PanicLevel: bcncommon.SystemLogPanic,
	}
	logModeToZeroLog = map[bcncommon.SystemLogMode]zerolog.Level{
		bcncommon.SystemLogTrace:       zerolog.TraceLevel,
		bcncommon.SystemLogDebug:       zerolog.DebugLevel,
		bcncommon.SystemLogInfo:        zerolog.InfoLevel,
		bcncommon.SystemLogWarn:        zerolog.WarnLevel,
		bcncommon.SystemLogError:       zerolog.ErrorLevel,
		bcncommon.SystemLogFatal:       zerolog.FatalLevel,
		bcncommon.SystemLogPanic:       zerolog.PanicLevel,
		bcncommon.SystemLogHookMSTeams: zerolog.ErrorLevel,
	}
)

type RequestInfo struct {
	ReqId        string `json:"request_id"`                                          // gin request id
	SessionToken string `json:"session_token"`                                       // session token
	MmbRegId     string `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	MmbNo        string `json:"member_number" gorm:"column:mmb_no"`                  //회원번호
	AdmnRegId    string `json:"admin_reg_id" gorm:"primary_key; column:admn_reg_id"` //관리자등록ID
	AdmnNo       string `json:"admin_number" gorm:"column:admn_no"`                  //관리자번호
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
	switch bcncommon.SystemLogMode(useConfig.SystemLogMode) {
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
	//switch useConfig.LogSystemMode {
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

	// Hook logs
	hook = TeamsHook{
		hookYn: true,
		title:  string(zeroLvlToLogMode[ZeroLogLvl]),
	}
	Logger = Logger.Hook(&hook)

	if strings.Compare(useConfig.LogSystemMode, bcncommon.SystemModeReal) == 0 {
		// Hook logs
		mailHook = MailHook{
			hookYn: true,
			title:  string(zeroLvlToLogMode[ZeroLogLvl]),
		}
		Logger = Logger.Hook(&mailHook)
	}

	wg.Wait()
}

// NOTI
// https://github.com/nikoksr/notify
// https://betterstack.com/community/guides/logging/zerolog/

var (
	wg        sync.WaitGroup
	mstClient = goteamsnotify.NewTeamsClient()
	// webhookUrls 팀즈 '서비스 개발' 팀의 'incomming webhook' 앱으로 생성한 웹훅 주소
	webhookUrls = map[string]string{bcncommon.SystemModeReal: "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/0bc1dbfd7210478889cd74e3924cff26/c9c4954e-c88f-4c59-a773-2149e7857b22",
		bcncommon.SystemModeStage:              "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/abde89b8e2714f9bb02456b98ee4dff3/c9c4954e-c88f-4c59-a773-2149e7857b22",
		bcncommon.SystemModeDev:                "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/d93ad2ce9e164135af1d0b91ba42bcf9/c9c4954e-c88f-4c59-a773-2149e7857b22",
		bcncommon.SystemModeLocal:              "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/3788f4a5349c4712930bf8ec9c209ad0/c9c4954e-c88f-4c59-a773-2149e7857b22",
		string(bcncommon.SystemLogHookMSTeams): "https://coinvestkr.webhook.office.com/webhookb2/9a8856df-d137-4ca1-9c84-9f393938ac11@39f7a433-8d5e-4731-9b26-1e4fd432ff58/IncomingWebhook/6d9c1dcf08614a5284ec1606229bae30/c9c4954e-c88f-4c59-a773-2149e7857b22",
	}
	targetUrl string
)

type HookInterface interface {
	SetHookYn()
	SetTitle()
}

type MailHook struct {
	hookYn   bool
	title    string
	contents []string
	HookInterface
}

func (h *MailHook) SetHookYn(yn bool) {
	h.hookYn = yn
}

func (h *MailHook) SetTitle(title string) {
	h.title = title
}

// Run zerolog 이벤트를 통한 후킹 실행
func (h *MailHook) Run(e *zerolog.Event, level zerolog.Level, message string) {
	// 고루틴내에서 사용할 제목
	var title = h.title
	h.contents = append(h.contents, message)
	message = strings.Join(h.contents, "\r\n")
	if h.hookYn && len(message) > 0 {
		wg.Add(1)
		go func() {
			//err := SendEmailUsingSMTP("smtp.gmail.com", 587, "minhenry747@gmail.com", "epgrtwyuxjriuegk", []string{"minhenry747@gmail.com"}, title, message)
			_, err := SendEmails("reappay@gmail.com", title, "", message,
				[]string{"mohora@reappay.co.kr",
					"lhy7@reappay.co.kr",
					"yc7210@reappay.co.kr",
					"rladyd818@reappay.co.kr",
					"minhenry747@reappay.co.kr",
					"chronos@reappay.co.kr"})
			//_, err := SendEmails("reappay@gmail.com", title, "", message,
			//	[]string{
			//		"minhenry747@reappay.co.kr",
			//	})
			//_, err := SendingEmail("reappay@gmail.com", "minhenry747@gmail.com", title, "", message)
			if err != nil {
				log.Println("Failed to send email:", err)
			} else {
				log.Println("Email sent successfully.")
			}
			wg.Done()
		}()
	}
}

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

type TeamsHook struct {
	hookYn   bool
	title    string
	contents []string
	HookInterface
}

func (h *TeamsHook) SetHookYn(yn bool) {
	h.hookYn = yn
}

func (h *TeamsHook) SetTitle(title string) {
	h.title = title
}

// Run zerolog 이벤트를 통한 후킹 실행
func (h *TeamsHook) Run(e *zerolog.Event, level zerolog.Level, message string) {
	// 고루틴내에서 사용할 제목
	var title = h.title
	h.contents = append(h.contents, message)
	message = strings.Join(h.contents, "\r\n") + "\r\n\r\n"
	if h.hookYn && len(message) > 0 {
		wg.Add(1)
		go func() {
			if err := notifyMSTeams(title, message); err != nil {
				if strings.Compare(useConfig.LogSystemMode, bcncommon.SystemModeLocal) != 0 {
					fmt.Println(time.Now().Format(time.RFC3339) + " ..... WEBHOOK FAILED ..... : " + err.Error())
				}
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
func PrintLog(pInfo interface{}, pLogMode bcncommon.SystemLogMode, pLogKey string, args ...any) {

	var (
		reqId, mmbNo, st, argsStr, lvlStr string

		ri         RequestInfo
		logEvt     *zerolog.Event // 이벤트는 로그 이벤트를 나타냅니다. Logger의 레벨 방식 중 하나에 의해 인스턴스화되고 Msg 또는 Msgf 방식에 의해 종료됩니다.
		title      string
		contents   []string
		hookYn     bool
		mailHookYn bool
	)

	// main 에서 설정한 후크레벨에 따라 후킹설정. 후크팀즈는 항상 참
	hookYn = logModeToZeroLog[pLogMode] >= HookLvl || pLogMode == bcncommon.SystemLogHookMSTeams
	hook.SetHookYn(hookYn)

	// 메일은 운영에서만 사용
	mailHookYn = logModeToZeroLog[pLogMode] >= MailHookLvl
	mailHook.SetHookYn(mailHookYn)

	// 로그의 종류에 따른 로거레벨이 반영된 이벤트
	if pLogMode == bcncommon.SystemLogFatal ||
		pLogMode == bcncommon.SystemLogPanic ||
		pLogMode == bcncommon.SystemLogHookMSTeams {
		logEvt = Logger.WithLevel(zerolog.ErrorLevel)
	} else {
		logEvt = Logger.WithLevel(logModeToZeroLog[pLogMode])
	}
	logEvt.Caller()

	// 계정정보에서 회원번호 및 세션토큰 가져오기
	info, _ := json.Marshal(pInfo)
	_ = json.Unmarshal(info, &ri)

	reqId = ri.ReqId
	if len(ri.MmbNo) > 0 {
		mmbNo = ri.MmbNo
	}
	if len(ri.AdmnNo) > 0 {
		mmbNo = ri.AdmnNo
	}
	st = ri.SessionToken

	// SystemLogHookMSTeams 에서 중복이지만, aws athena 에서 다음항목들의 키로 쿼리하기 위함.
	logEvt.Str("Key", pLogKey).
		Str("MmbNo", mmbNo).
		Str("T", st).
		Str("ReqID", reqId)

	// 웹훅 주소 - 시스템모드에 따른 기본값
	targetUrl = webhookUrls[useConfig.LogSystemMode]
	lvlStr = strings.ToUpper(logModeToZeroLog[pLogMode].String())
	// 팀즈후킹채널로의 로깅은 운영만 로깅하도록 함. 개발 및 로컬에서는 해당 서버로그채널로 로깅됨
	if pLogMode == bcncommon.SystemLogHookMSTeams && strings.Compare(useConfig.LogSystemMode, bcncommon.SystemModeReal) == 0 {
		targetUrl = webhookUrls[string(bcncommon.SystemLogHookMSTeams)]
		lvlStr = "TEAMS"
	}

	pc, fn, line, _ := runtime.Caller(1)

	// hook title
	title = "[" + lvlStr + "] " + pLogKey

	// hook contents
	contents = []string{
		formatLogContents(false, "Member No.", mmbNo),
		formatLogContents(false, "Token", st),
		formatLogContents(false, "Gin Request ID", reqId),
		formatLogContents(false, "Func", "'"+getTail(fn, "/")+"'"+" : "+strconv.Itoa(line)+"-"+getTail(runtime.FuncForPC(pc).Name(), "/")+"() "),
	}

	h, _ := os.Hostname()
	title = fmt.Sprintf("%s :: %s%s", h, useConfig.LogSystemMode, title)
	hook.SetTitle(title)
	hook.contents = contents

	// mailHook contents
	contents = []string{
		formatLogContents(true, "Member No.", mmbNo),
		formatLogContents(true, "Token", st),
		formatLogContents(true, "Gin Request ID", reqId),
		formatLogContents(true, "Func", "'"+getTail(fn, "/")+":"+strconv.Itoa(line)+"'-"+getTail(runtime.FuncForPC(pc).Name(), "/")+"() "),
	}
	mailHook.SetTitle(title)
	mailHook.contents = contents

	if len(args) > 0 {
		argsStr = printArgs(args...)
	}
	logEvt.Msg(argsStr)
}

func printArgs(args ...interface{}) string {
	var formattedArgs []string

	for _, arg := range args {
		switch v := arg.(type) {
		case int:
			formattedArgs = append(formattedArgs, fmt.Sprintf("%d", v))
		case float64:
			formattedArgs = append(formattedArgs, fmt.Sprintf("%f", v))
		case string:
			formattedArgs = append(formattedArgs, fmt.Sprintf("%s", v))
		case bool:
			formattedArgs = append(formattedArgs, fmt.Sprintf("%t", v))
		default:
			formattedArgs = append(formattedArgs, fmt.Sprintf("%v", v))
		}
	}

	return strings.Join(formattedArgs, " | ")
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
