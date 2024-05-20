package utility

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/awssdk"
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"strings"

	"github.com/atc0005/go-teams-notify/v2/adaptivecard"
)

type HookInterface interface {
	SetHookYn(yn bool)
	SetTitle(title string)
	SetContents(contents []string)
	MakeContentData(pLogMode bcncommon.SystemLogMode, title, mmbNo, st, reqId, fn string, pc uintptr, line int)
	Run(e *zerolog.Event, level zerolog.Level, msg string)
}

// 이메일 후크
type EmailHook struct {
	hookYn   bool
	title    string
	contents []string
	message  string
	wg       sync.WaitGroup
	mu       sync.Mutex // Mutex 추가
	HookInterface
}

func (h *EmailHook) Init() {
	h.title = ""
	h.contents = []string{}
	h.message = ""
}

func (h *EmailHook) SetHookYn(yn bool) {
	h.hookYn = yn
}

func (h *EmailHook) SetTitle(title string) {
	h.title = title
}

func (h *EmailHook) SetContents(contents []string) {
	h.contents = contents
}

// Run zerolog 이벤트를 통한 후킹 실행
func (h *EmailHook) Run(e *zerolog.Event, level zerolog.Level, message string) {
	// Mutex로 동기화
	h.mu.Lock()
	defer h.mu.Unlock()

	// 고루틴내에서 사용할 제목
	var title = h.title
	h.contents = append(h.contents, message)
	completeMessage := strings.Join(h.contents, "\r\n")

	if h.hookYn && len(completeMessage) > 0 {
		h.wg.Add(1)
		go func() {
			defer h.wg.Done()

			// 성공 여부 표시
			success := false

			// SMTP 전송
			// err := SendEmailUsingSMTP("smtp.gmail.com", 587, "minhenry747@gmail.com", "epgrtwyuxjriuegk", emails, title, message)

			// AWS SES 대량
			sesClient, err := awssdk.NewSesClient()
			if err != nil {
				log.Println("Failed to send email:", err)
			} else {
				_, err = sesClient.SendEmails("reappay@gmail.com", title, "", completeMessage, emails)
				// AWS SES 단일
				// _, err := SendingEmail("reappay@gmail.com", "minhenry747@gmail.com", title, "", completeMessage)
			}

			// 에러가 없을 경우 성공으로 표시
			if err == nil {
				success = true
			}

			if success {
				log.Println("Email sent successfully.")
			} else {
				log.Println("Failed to send email:", err)
			}
		}()
		h.wg.Wait()
		// 메일 전송 후 contents 초기화
		h.contents = nil
	}
}

func (h *EmailHook) MakeContentData(_ bcncommon.SystemLogMode, title, mmbNo, st, reqId, fn string, pc uintptr, line int) {
	// mailHook contents
	h.SetTitle(title)
	h.SetContents([]string{
		formatLogContents(true, "Member No.", mmbNo),
		formatLogContents(true, "Token", st),
		formatLogContents(true, "Gin Request ID", reqId),
		formatLogContents(true, "Func", "'"+getTail(fn, "/")+":"+strconv.Itoa(line)+"'-"+getTail(runtime.FuncForPC(pc).Name(), "/")+"() "),
	})
}

// 팀즈 후크
type TeamsHook struct {
	hookYn    bool
	title     string
	contents  []string
	message   string
	wg        sync.WaitGroup
	targetUrl string
	HookInterface
}

func (h *TeamsHook) Init() {
	h.title = ""
	h.contents = []string{}
	h.message = ""
	h.targetUrl = ""
}

func (h *TeamsHook) SetHookYn(yn bool) {
	h.hookYn = yn
}

func (h *TeamsHook) SetTitle(title string) {
	h.title = title
}

func (h *TeamsHook) SetContents(contents []string) {
	h.contents = contents
}

// Run zerolog 이벤트를 통한 후킹 실행
func (h *TeamsHook) Run(e *zerolog.Event, level zerolog.Level, msg string) {
	// 고루틴내에서 사용할 제목
	var (
		title   = h.title
		err     error
		message *adaptivecard.Message
	)
	h.contents = append(h.contents, msg)
	msg = strings.Join(h.contents, "\r\n") + "\r\n\r\n"
	if h.hookYn && len(msg) > 0 {
		h.wg.Add(1)
		go func() {
			defer h.wg.Done()
			// 웹훅 주소가 없으면 중지
			if len(h.targetUrl) < 1 {
				return
			}

			// Create message using provided formatted title and text.
			message, err = adaptivecard.NewSimpleMessage(msg, title, true)
			if err == nil {
				// send message
				err = mstClient.Send(h.targetUrl, message)
			} else {
				// 로컬인 경우만 오류 메시지 로깅
				if strings.Compare(app.GetConfig().LogSystemMode, bcncommon.SystemModeLocal) == 0 {
					fmt.Println(time.Now().Format(time.RFC3339) + " ..... WEBHOOK FAILED ..... : " + err.Error())
				}
			}
		}()
	}
}

func (h *TeamsHook) MakeContentData(pLogMode bcncommon.SystemLogMode, title, mmbNo, st, reqId, fn string, pc uintptr, line int) {
	// 웹훅 주소 - 시스템모드에 따른 기본값
	h.targetUrl = defaultHookTeamsChannels[bcncommon.LogSystemMode(app.GetConfig().LogSystemMode)]
	// 커스텀 모드인 경우
	if len(pLogMode) > 1 {
		// AllowsLogSystemModes == LogSystemMode 일치하여야만 url이 생성될 것임
		h.targetUrl = customHookTeamsChannels[pLogMode][bcncommon.LogSystemMode(app.GetConfig().LogSystemMode)]
	}

	hst, _ := os.Hostname()
	title = fmt.Sprintf("%s :: %s%s", hst, app.GetConfig().LogSystemMode, title)
	h.SetTitle(title)
	h.SetContents([]string{
		formatLogContents(false, "Member No.", mmbNo),
		formatLogContents(false, "Token", st),
		formatLogContents(false, "Gin Request ID", reqId),
		formatLogContents(false, "Func", "'"+getTail(fn, "/")+"'"+" : "+strconv.Itoa(line)+"-"+getTail(runtime.FuncForPC(pc).Name(), "/")+"() "),
	})
}
