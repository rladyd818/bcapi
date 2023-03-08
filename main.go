package main

import (
	"bcapi/mafiamngapi"
	"bytes"
	"context"
	"fmt"
	"github.com/rs/zerolog"
	"gorm.io/gorm/logger"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pinpoint-apm/pinpoint-go-agent"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis"
	ppgin "github.com/pinpoint-apm/pinpoint-go-agent/plugin/gin"
	"github.com/sirupsen/logrus"
	"github.com/vasiliyaltunin/gorobots"
	"gopkg.in/yaml.v2"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	ethrpc "github.com/ethereum/go-ethereum/rpc"
	"github.com/gochain/web3"

	"bcapi/database"
	"bcapi/lib/batch"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/mafiaapi"
	"bcapi/mafiabatch"
	"bcapi/web"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	utility "bcapi/lib/utility"
)

// SystemRunMode : 시스템 실행 모드 : WEB(관리자웹), WAPI(앱용), AAPI(앱용), MAPI(관리자시스템용), BATCH
var SystemRunMode string = ""

// SystemMode : 시스템 모드 : LOC(로컬), DEV(개발), REL(운영)
var SystemMode string = ""

// SystemLogFlag : 로그 출력 여부 : Y(사용), N(미사용)
var SystemLogFlag string = ""

//SystemLogPrintMode : 로그 출력 모드 : F(파일), P(출력)
var SystemLogPrintMode string = ""

var useConfig bmlcommon.SysUseConfig // 환경설정
var port string = ""                 // 서버 포트
var logPath string = ""              // 로그 경로
var dbTarget string = ""             // db 접속 경로
var config bmlcommon.APIConfig       // API 환경설정

var systemLogMode string
var ppLogLvl string = bcncommon.PpLogLvlFatal // 핀포인트 로그 레벨

func init() {
	// 환경설정 로드 : 미사용
	//err := godotenv.Load()
	//if err != nil {
	//	panic(err)
	//}

	// 환경 YML 파일 로드
	yamlFilePath, _ := filepath.Abs("./config.yml")
	yamlFile, err := ioutil.ReadFile(yamlFilePath)
	if err != nil {
		panic(err)
	}

	// 환경 YML 마샬
	err = yaml.Unmarshal(yamlFile, &config)
	if err != nil {
		panic(err)
	}

	utility.PrintLog(nil, bcncommon.SystemLogInfo, "os.Args[0:1]", os.Args[0])
	if len(os.Args) > 1 {
		config.SystemRunMode = utility.GetOSArgInfo(1)
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "os.Args[1:2]", os.Args[1])
	}

	if len(os.Args) > 2 {
		config.SystemMode = utility.GetOSArgInfo(2)
		utility.PrintLog(nil, bcncommon.SystemLogInfo, "os.Args[2:3]", os.Args[2])
	}

	SystemRunMode = config.SystemRunMode // 시스템 실행 모드
	SystemMode = config.SystemMode       //시스템 모드

	utility.PrintLog(nil, bcncommon.SystemLogInfo, "config.SystemRunMode", config.SystemRunMode)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "config.SystemMode", config.SystemMode)

	// 개발/운영모드 환경설정 가져오기
	useConfig = utility.GetConfig()

	// 시스템 모드 별 설정
	switch SystemMode {
	case bcncommon.SystemModeReal:
		SystemLogFlag = config.RealService.SystemLogFlag           // 시스템 로그 출력 여부
		SystemLogPrintMode = config.RealService.SystemLogPrintMode // 시스템 로그 출력 모드
		systemLogMode = config.RealService.SystemLogMode           // 시스템 로그 모드
		port = config.RealService.ServiceNetwork.Port
		dbTarget = config.RealService.DataBase.Target
	case bcncommon.SystemModeDev:
		SystemLogFlag = config.DevService.SystemLogFlag           // 시스템 로그 출력 여부
		SystemLogPrintMode = config.DevService.SystemLogPrintMode // 시스템 로그 출력 모드
		systemLogMode = config.DevService.SystemLogMode           // 시스템 로그 모드
		port = config.DevService.ServiceNetwork.Port
		dbTarget = config.DevService.DataBase.Target
	case bcncommon.SystemModeLocal:
		SystemLogFlag = config.LocalService.SystemLogFlag           // 시스템 로그 출력 여부
		SystemLogPrintMode = config.LocalService.SystemLogPrintMode // 시스템 로그 출력 모드
		systemLogMode = config.LocalService.SystemLogMode           // 시스템 로그 모드
		port = config.LocalService.ServiceNetwork.Port
		dbTarget = config.LocalService.DataBase.Target
	default:
	}

	// 각종 로그레벨 기준 설정

	// API request 미들웨어 로그 기준레벨 - 시스템로그가 워닝일 때, 미들웨어 로그 출력됨
	utility.ApiRequestLogBaseLvl = bcncommon.SystemLogWarn

	// gin 기본 모드 - release
	gin.SetMode(gin.ReleaseMode)

	// 각종 로그레벨
	if strings.Compare(useConfig.SystemLogFlag, "Y") == 0 {
		// 시스템로그를 출력할 경우 gin 을 릴리즈 모드로 변경
		gin.SetMode(gin.DebugMode)

		// 데이터베이스, 핀포인트 로그레벨
		switch useConfig.SystemMode {
		case bcncommon.SystemModeReal:
			database.GormLogLvl = logger.Info
			ppLogLvl = bcncommon.PpLogLvlError
		case bcncommon.SystemModeDev:
			database.GormLogLvl = logger.Info
			ppLogLvl = bcncommon.PpLogLvlDebug
		case bcncommon.SystemModeLocal:
			database.GormLogLvl = logger.Info
			ppLogLvl = bcncommon.PpLogLvlInfo
		}
	}

	// zerolog level
	utility.SystemLogModeToLevel = map[string]zerolog.Level{
		bcncommon.SystemLogTrace: zerolog.TraceLevel,
		bcncommon.SystemLogDebug: zerolog.DebugLevel,
		bcncommon.SystemLogInfo:  zerolog.InfoLevel,
		bcncommon.SystemLogWarn:  zerolog.WarnLevel,
		bcncommon.SystemLogError: zerolog.ErrorLevel,
		bcncommon.SystemLogFatal: zerolog.FatalLevel,
		bcncommon.SystemLogPanic: zerolog.PanicLevel,
	}

	// zerolog 초기화
	utility.InitLogger()
}

func main() {

	hostname, err := os.Hostname()
	if err != nil {
		log.Fatal("hostname err", err)
	}

	opts := []pinpoint.ConfigOption{
		pinpoint.WithAppName(fmt.Sprintf("MAFIA-%s-%s", SystemRunMode, SystemMode)),
		pinpoint.WithAgentId(hostname),
	}

	switch SystemMode {
	case bcncommon.SystemModeReal:
		opts = append(opts, pinpoint.WithCollectorHost(config.RealService.PinpointInfo.Host))
	case bcncommon.SystemModeDev:
		opts = append(opts, pinpoint.WithCollectorHost(config.DevService.PinpointInfo.Host))
	case bcncommon.SystemModeLocal:
		opts = append(opts, pinpoint.WithCollectorHost(config.LocalService.PinpointInfo.Host))
	}

	// 로그레벨
	opts = append(opts, pinpoint.WithLogLevel(ppLogLvl))
	// 시스템 로그를 출력하지 않을 때는 핀포인트 로그의 fatal 레벨 이상만 출력
	if strings.Compare(SystemLogFlag, "N") == 0 {
		opts = append(opts, pinpoint.WithLogLevel(bcncommon.PpLogLvlFatal))
	}

	cfg, _ := pinpoint.NewConfig(opts...)
	agent, err := pinpoint.NewAgent(cfg)

	if err != nil {
		log.Println("pinpoint agent start err", err)
	}
	defer agent.Shutdown()

	ginEngine := gin.Default() // Gin 엔진 생성
	ginEngine.Use(ppgin.Middleware())

	//  시스템 실행 모드 별 멀티파트 메모리 설정
	// if strings.Compare(SystemRunMode, "MAPI") == 0 {
	ginEngine.MaxMultipartMemory = 50 << 20 // 50 MiB
	// } else {
	// 	ginEngine.MaxMultipartMemory = 8 << 20 // 8 MiB
	// }

	// 서버 기동 테스트
	ginEngine.GET("/servertest", func(c *gin.Context) {
		time.Sleep(5 * time.Second)
		c.String(http.StatusOK, "Welcome Gin Server")
	})

	// 개발 모드일 경우 로그 환경 설정
	if strings.Compare(SystemLogFlag, "Y") == 0 && strings.Compare(SystemLogPrintMode, "F") == 0 {

		var logFileName string = ""
		var logFilePath string = ""
		logFileName = utility.MakeFileLogName("SYS_LOG")

		gin.SetMode(gin.DebugMode)

		if strings.Compare(SystemMode, bcncommon.SystemModeReal) == 0 {
			logPath = config.RealService.SystemLog.LocalDirectory
		}
		if strings.Compare(SystemMode, bcncommon.SystemModeDev) == 0 {
			logPath = config.DevService.SystemLog.LocalDirectory
		}
		if strings.Compare(SystemMode, bcncommon.SystemModeLocal) == 0 {
			logPath = config.LocalService.SystemLog.LocalDirectory
		}

		if _, err := os.Stat(logFileName); err != nil {
			logFilePath = utility.MakeFileLogPathName("SYS_LOG", logPath, logFileName)
			lfile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_APPEND|os.O_RDWR|os.O_SYNC, 0644)
			if err != nil {
				lfile, _ = os.Create(logFilePath)
			}
			//defer lfile.Close()
			mw := io.MultiWriter(lfile, os.Stdout)
			logrus.SetOutput(mw)
			logrus.SetFormatter(&logrus.JSONFormatter{})
			// logrus.SetLevel(logrus.TraceLevel)
			//gin.DefaultWriter = mw

			// Logging to a file.
			f, _ := os.Create("gin.log")
			gin.DefaultWriter = io.MultiWriter(f)
		}

		f, _ := os.Create("gin.log")
		gin.DefaultWriter = io.MultiWriter(f)

		ginEngine.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "ClientIP", param.ClientIP)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "TimeStamp", param.TimeStamp.Format(time.RFC1123))
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "Method", param.Method)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "Path", param.Path)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "Request.Proto", param.Request.Proto)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "StatusCode", param.StatusCode)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "Latency", param.Latency)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "UserAgent", param.Request.UserAgent())
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "ErrorMessage", param.ErrorMessage)
			return ""
		}))

		ginEngine.Use(gin.Logger())
		ginEngine.Use(requestBodyLog())
		ginEngine.Use(responseBodyLog)
	}

	t := time.Now()
	zone, offset := t.Zone()
	log.Println("----------------------------------------------------------------------")
	log.Println("zone:", zone)
	log.Println("offset:", offset)
	log.Println("----------------------------------------------------------------------")

	// if err := redisExample(); err != nil {
	// 	log.Fatal(err)
	// }

	// WEB/API 환경 설정
	switch SystemRunMode {
	case bcncommon.SystemRunModeWeb:

		log.Println("----------------------------------------------------------------------")
		log.Println("bcapi Web System [" + SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		ginEngine.Delims("{{", "}}")
		ginEngine.Static("/webresource", "./webresource")
		//ginEngine.LoadHTMLGlob("templates/html/**/*")
		ginEngine.LoadHTMLGlob("view/*")
		ginEngine.Use(gin.Recovery())
		web.ApplyRoutes(ginEngine)

		ginEngine.Use(gorobots.New("./view/robots.txt"))

		ginEngine.Run(":" + port)

		// trust proxie off
		//if err := ginEngine.SetTrustedProxies(nil); err != nil {
		//	log.Fatalf("listen: %s\n", err)
		//}

		srvWeb := &http.Server{
			Addr:    ":" + port,
			Handler: ginEngine,
		}

		printSystemInfo(config)

		go func() {
			// service connections
			if err := srvWeb.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()

	case bcncommon.SystemRunModeMafiaWebAPI:

		log.Println("----------------------------------------------------------------------")
		log.Println("MAFI API System [" + SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		// 초기 업무지갑용 키 설정
		setBizWltRedisKeys()

		// db 생성
		db, err := database.Initialize(dbTarget, database.GormLogLvl)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "database.Initialize", err)
		}

		// 서버실행시 최초 1회 실행
		klaytnsdkservice.GetLatestAbiMap(db)

		go func() {
			ticker := time.NewTicker(time.Hour * 24)
			for {
				select {
				case <-ticker.C:
					klaytnsdkservice.GetLatestAbiMap(db)
				}
			}
		}()

		// 코인 시세 업데이트가 필요한 "run mode"인 경우 1회 실행
		utility.RunUpdaterForCoinPriceFromDb(db)

		// ethereum sdk list 생성
		if strings.Compare(useConfig.EthUseYn, "Y") == 0 {
			var ethsdk *ethclient.Client
			var ethUrl string
			switch SystemMode {
			case bcncommon.SystemModeReal:
				ethUrl = useConfig.EthServer[1]
			default:
				ethUrl = useConfig.EthServer[0]
			}

			if len(useConfig.EthOrign) > 0 {
				rpc, rErr := ethrpc.Dial(ethUrl)
				if rErr == nil {
					rpc.SetHeader("Origin", useConfig.EthOrign)
					ethsdk = ethclient.NewClient(rpc)
				}
			} else {
				ethsdk, err = ethclient.Dial(ethUrl)
			}
			ginEngine.Use(ethSdk(ethsdk))
		}

		// klaytn sdk list 생성
		var klaytnclient web3.Client
		if strings.Compare(useConfig.KlaytnUseYn, "Y") == 0 {
			switch SystemMode {
			case bcncommon.SystemModeReal:
				klaytnclient, err = web3.Dial(useConfig.KlaytnServer[1])
			default:
				klaytnclient, err = web3.Dial(useConfig.KlaytnServer[0])
			}
			ginEngine.Use(klaytnClient(klaytnclient))
		}

		ginEngine.Use(corsHeader())
		ginEngine.Use(gin.Recovery())
		ginEngine.Use(database.Inject(db))
		mafiaapi.ApplyRoutes(ginEngine)
		printSystemInfo(config)
		ginEngine.Run(":" + port)

		// trust proxie off
		//if err := ginEngine.SetTrustedProxies(nil); err != nil {
		//	log.Fatalf("listen: %s\n", err)
		//}

		srvAPI := &http.Server{
			Addr:    ":" + port,
			Handler: ginEngine,
		}

		go func() {
			if err := srvAPI.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()

	case bcncommon.SystemRunModeMafiaMngWebAPI:

		log.Println("----------------------------------------------------------------------")
		log.Println("MAFI Mng API System [" + SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		// 초기 업무지갑용 키 설정
		setBizWltRedisKeys()

		// db 생성
		db, err := database.Initialize(dbTarget, database.GormLogLvl)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "database.Initialize", err)
		}

		// 서버실행시 최초 1회 실행
		klaytnsdkservice.GetLatestAbiMap(db)

		go func() {
			ticker := time.NewTicker(time.Hour * 24)
			for {
				select {
				case <-ticker.C:
					klaytnsdkservice.GetLatestAbiMap(db)
				}
			}
		}()

		// 코인 시세 업데이트가 필요한 "run mode"인 경우 1회 실행
		utility.RunUpdaterForCoinPriceFromDb(db)

		// ethereum sdk list 생성
		if strings.Compare(useConfig.EthUseYn, "Y") == 0 {
			var ethsdk *ethclient.Client
			var ethUrl string
			switch SystemMode {
			case bcncommon.SystemModeReal:
				ethUrl = useConfig.EthServer[1]
			default:
				ethUrl = useConfig.EthServer[0]
			}

			if len(useConfig.EthOrign) > 0 {
				rpc, rErr := ethrpc.Dial(ethUrl)
				if rErr == nil {
					rpc.SetHeader("Origin", useConfig.EthOrign)
					ethsdk = ethclient.NewClient(rpc)
				}
			} else {
				ethsdk, err = ethclient.Dial(ethUrl)
			}
			ginEngine.Use(ethSdk(ethsdk))
		}

		var klaytnclient web3.Client

		switch SystemMode {
		case bcncommon.SystemModeReal:
			klaytnclient, err = web3.Dial(useConfig.KlaytnServer[1])
		default:
			klaytnclient, err = web3.Dial(useConfig.KlaytnServer[0])
		}
		ginEngine.Use(klaytnClient(klaytnclient))

		ginEngine.Use(corsHeader())
		ginEngine.Use(gin.Recovery())
		ginEngine.Use(database.Inject(db))
		mafiamngapi.ApplyRoutes(ginEngine)
		printSystemInfo(config)
		ginEngine.Run(":" + port)

		// trust proxie off
		//if err := ginEngine.SetTrustedProxies(nil); err != nil {
		//	log.Fatalf("listen: %s\n", err)
		//}

		srvAPI := &http.Server{
			Addr:    ":" + port,
			Handler: ginEngine,
		}

		go func() {
			if err := srvAPI.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	case bcncommon.SystemRunModeMafiaBatch:

		log.Println("----------------------------------------------------------------------")
		log.Println("MAFI Batch System [" + SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		// 배치 생성
		batch.SetLogFunc(utility.PrintLog) // set logger
		b := batch.NewBatch(nil)           // new batch

		// db 생성
		db, err := database.Initialize(dbTarget, database.GormLogLvl)
		if err == nil {
			b.Use("db", db)
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "database.Initialize", err)
			// return
		}

		// 서버실행시 최초 1회 실행
		klaytnsdkservice.GetLatestAbiMap(db)

		go func() {
			ticker := time.NewTicker(time.Hour * 24)
			for {
				select {
				case <-ticker.C:
					klaytnsdkservice.GetLatestAbiMap(db)
				}
			}
		}()

		// ethereum sdk list 생성
		if strings.Compare(useConfig.EthUseYn, "Y") == 0 {
			var ethsdk *ethclient.Client
			var ethUrl string
			switch SystemMode {
			case bcncommon.SystemModeReal:
				ethUrl = useConfig.EthServer[1]
			default:
				ethUrl = useConfig.EthServer[0]
			}

			if len(useConfig.EthOrign) > 0 {
				rpc, rErr := ethrpc.Dial(ethUrl)
				if rErr == nil {
					rpc.SetHeader("Origin", useConfig.EthOrign)
					ethsdk = ethclient.NewClient(rpc)
				}
			} else {
				ethsdk, err = ethclient.Dial(ethUrl)
			}

			b.Use("eth", ethsdk)
			b.Use("eth_url", ethUrl)

			chainID, nodeErr := ethsdk.ChainID(context.TODO())
			if nodeErr == nil {
				b.Use("eth_signer", types.LatestSignerForChainID(chainID))
			} else {
				utility.PrintLog(nil, bcncommon.SystemLogError, "ChainID", nodeErr)
			}
		}

		// klaytn sdk list 생성
		if strings.Compare(useConfig.KlaytnUseYn, "Y") == 0 {
			var (
				klaytnclient web3.Client
				klaytnUrl    string
			)

			switch SystemMode {
			case bcncommon.SystemModeReal:
				klaytnclient, err = web3.Dial(useConfig.KlaytnServer[1])
				klaytnUrl = useConfig.KlaytnServer[1]
			default:
				klaytnclient, err = web3.Dial(useConfig.KlaytnServer[0])
				klaytnUrl = useConfig.KlaytnServer[0]
			}

			b.Use("klaytn_url", klaytnUrl)
			b.Use("klaytn", klaytnclient)
		}

		printSystemInfo(config)

		if mafiabatch.SetWorks(b) != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "mafiabatch.SetWorks", err)
			utility.PrintLog(nil, bcncommon.SystemLogError, "mafiabatch.SetWorks", "Failed run batch... Exiting...")
			return
		}

		b.Run()

	default:
	}

}

// printSystemInfo :
func printSystemInfo(config bmlcommon.APIConfig) {
	log.Println("---------------------------------------------------------------------------")
	log.Println("Started System - " + config.SystemRunMode + "(" + config.SystemMode + "), v." + config.SystemVersion + ", Log(Flag:" + SystemLogFlag + ", Mode:" + systemLogMode + ")")
	log.Println("---------------------------------------------------------------------------")
}

// requestBodyLog :
func requestBodyLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		var buf bytes.Buffer
		tee := io.TeeReader(c.Request.Body, &buf)
		body, _ := ioutil.ReadAll(tee)
		c.Request.Body = ioutil.NopCloser(&buf)
		//log.Println("{\"requestbody\": " + string(body) + "}")
		fmt.Println("{\"requestbody\": " + string(body) + "}")
		c.Next()
	}
}

// responseBodyWriter :
type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

// responseBodyWriter :
func (r responseBodyWriter) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

// responseBodyLog :
func responseBodyLog(c *gin.Context) {
	w := &responseBodyWriter{body: &bytes.Buffer{}, ResponseWriter: c.Writer}
	c.Writer = w
	c.Next()
	//log.Println("{\"responsebody\": " + w.body.String() + "}")
	fmt.Println("{\"responsebody\": " + w.body.String() + "}")
}

// ethSdk :
func ethSdk(pEthsdk *ethclient.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("ethsdk", pEthsdk)
		c.Next()
	}
}

// klaytnClient :
func klaytnClient(wc web3.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("client", wc)
		c.Next()
	}
}

// corsHeader :
func corsHeader() gin.HandlerFunc {
	return func(c *gin.Context) {

		//allowURLList := []string{"https://mafinft.com/", "http://localhost:8081/", "http://localhost:8080/"}
		//allowHeadersList := []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Encoding", "X-CSRF-Token", "Authorization", "accept", "origin", "Cache-Control", "X-Requested-With"}
		contentType := c.Request.Header.Get("Content-Type")
		requestMehtod := c.Request.Header.Get("Access-Control-Request-Method")
		accessOrigin := c.Request.Header.Get("Access-Origin")
		referer := c.Request.Referer()
		domainParts := strings.Split(c.Request.Host, ".")
		isACRH := c.Request.Header.Get("Access-Control-Request-Headers")

		fmt.Println("c.Request.Header Content-Type:", contentType)
		fmt.Println("c.Request.Header Access-Control-Request-Method:", requestMehtod)
		fmt.Println("c.Request.Header Access-Origin:", accessOrigin)
		fmt.Println("c.Request.Header Referer:", referer)
		fmt.Println("c.Request.Header Request.Host:", domainParts)
		fmt.Println("c.Request.Header Access-Control-Request-Headers:", isACRH)

		//var allowURL string = ""
		//for _, url := range allowURLList {
		//	if strings.Compare(url, accessOrigin) == 0 {
		//		allowURL = url
		//		fmt.Println("{\"allowURL set\": " + allowURL + "}")
		//		break
		//	}
		//}
		//
		//urlLen := len(allowURL) - 1
		//fmt.Println("allowURL Final:", allowURL[:urlLen])

		c.Header("Access-Control-Allow-Origin", "*")

		if c.Request.Method == "OPTIONS" {
			if strings.Compare(contentType, "multipart/form-data") == 0 {
				c.Header("Access-Control-Allow-Methods", "POST")
				c.Header("Access-Control-Allow-Headers", "Access-Origin,Content-Type,v,a")
				c.Header("Access-Control-Allow-Credentials", "true")
				c.Header("Content-Type", "multipart/form-data")
				fmt.Println("OPTIONS multipart/form-data Set")
			} else {
				c.Header("Access-Control-Allow-Methods", "*")
				c.Header("Access-Control-Allow-Headers", "*")
				c.Header("Content-Type", "application/json")
				fmt.Println("OPTIONS application/json Set")
			}
			fmt.Println("OPTIONS Set")
		} else {
			if strings.Compare(contentType, "multipart/form-data") == 0 {
				c.Header("Access-Control-Allow-Methods", "POST")
				c.Header("Access-Control-Allow-Headers", "Access-Origin,Content-Type,v,a")
				c.Header("Access-Control-Allow-Credentials", "true")
				c.Header("Content-Type", "multipart/form-data")
				fmt.Println("multipart/form-data Set")
			} else {
				c.Header("Access-Control-Allow-Methods", "*")
				c.Header("Access-Control-Allow-Headers", "*")
				c.Header("Content-Type", "application/json")
				fmt.Println("application/json Set")
			}
		}

		c.Header("Access-Control-Max-Age", "3600")

		if c.Request.Method != "OPTIONS" {
			c.Next()
		} else {
			c.AbortWithStatus(http.StatusNoContent)
		}

	}
}

//log.Println("{\"c.Request.Referer\": " + c.Request.Referer() + "}log")
//fmt.Println("{\"c.Request.Referer\": " + c.Request.Referer() + "}")
//log.Println("{\"accessOrigin\": " + accessOrigin + "}")
//fmt.Println("{\"accessOrigin\": " + accessOrigin + "}")
//log.Println("{\"referer\": " + referer + "}")
//fmt.Println("{\"referer\": " + referer + "}")
//log.Println("{\"domainParts\": " + domainParts[0] + "}")
//fmt.Println("{\"domainParts\": " + domainParts[0] + "}")
// var allowHeader string = ""
// for _, url := range allowHeadersList {
// 	if strings.Compare(url, referer) == 0 {
// 		allowHeader = "*"
// 		fmt.Println("{\"allowURL set\": " + allowURL + "}")
// 		break
// 	}
// }

//func redisExample() error {
//	// create a new client connected to the default socket path for containerd
//	client, err := containerd.New("/run/containerd/containerd.sock")
//	if err != nil {
//		return err
//	}
//	defer client.Close()
//
//	// create a new context with an "example" namespace
//	ctx := namespaces.WithNamespace(context.Background(), "example")
//
//	// pull the redis image from DockerHub
//	image, err := client.Pull(ctx, "docker.io/library/redis:alpine", containerd.WithPullUnpack)
//	if err != nil {
//		return err
//	}
//
//	// create a container
//	container, err := client.NewContainer(
//		ctx,
//		"redis-server",
//		containerd.WithImage(image),
//		containerd.WithNewSnapshot("redis-server-snapshot", image),
//		containerd.WithNewSpec(oci.WithImageConfig(image)),
//	)
//	if err != nil {
//		return err
//	}
//	defer container.Delete(ctx, containerd.WithSnapshotCleanup)
//
//	// create a task from the container
//	task, err := container.NewTask(ctx, cio.NewCreator(cio.WithStdio))
//	if err != nil {
//		return err
//	}
//	defer task.Delete(ctx)
//
//	// make sure we wait before calling start
//	exitStatusC, err := task.Wait(ctx)
//	if err != nil {
//		fmt.Println(err)
//	}
//
//	// call start on the task to execute the redis server
//	if err := task.Start(ctx); err != nil {
//		return err
//	}
//
//	// sleep for a lil bit to see the logs
//	time.Sleep(3 * time.Second)
//
//	// kill the process and get the exit status
//	if err := task.Kill(ctx, syscall.SIGTERM); err != nil {
//		return err
//	}
//
//	// wait for the process to fully exit and print out the exit status
//
//	status := <-exitStatusC
//	code, _, err := status.Result()
//	if err != nil {
//		return err
//	}
//	fmt.Printf("redis-server exited with status: %d\n", code)
//
//	return nil
//}

// setBizWltRedisKeys : 업무 지갑 회원 지갑 생성용 라우팅키 & 엄무 지갑 트랜잭션용 라우팅키 초기화
func setBizWltRedisKeys() {
	rClient := utility.RedisInit()
	defer rClient.Close()

	// 업무 지갑 회원 지갑 생성용 라우팅키 & 업무 지갑 트랜잭션용 라우팅키
	bizWltKeyList := []string{
		"BWMWBC00100001BC00700001",
		"BWMWBC00100001BC00700002",
		"BWMWBC00100001BC00700003",
		"BWMWBC00100001BC00700004",
		"BWMWBC00100001BC00700005",
		"BWMWBC00100001BC00700006",
		"BWMWBC00100001BC00700007",
		"BWTXBC00100001BC00700001",
		"BWTXBC00100001BC00700002",
		"BWTXBC00100001BC00700003",
		"BWTXBC00100001BC00700004",
		"BWTXBC00100001BC00700005",
		"BWTXBC00100001BC00700006",
		"BWTXBC00100001BC00700007",
		"BWMWBC00100002BC00700001",
		"BWMWBC00100002BC00700002",
		"BWMWBC00100002BC00700003",
		"BWMWBC00100002BC00700004",
		"BWMWBC00100002BC00700005",
		"BWMWBC00100002BC00700006",
		"BWMWBC00100002BC00700007",
		"BWTXBC00100002BC00700001",
		"BWTXBC00100002BC00700002",
		"BWTXBC00100002BC00700003",
		"BWTXBC00100002BC00700004",
		"BWTXBC00100002BC00700005",
		"BWTXBC00100002BC00700006",
		"BWTXBC00100002BC00700007"}

	for _, key := range bizWltKeyList {

		var value int64
		err := rClient.GetKey(key, &value)
		if err == redis.Nil {
			setKeyErr := rClient.SetKey(key, 0, 0)
			if setKeyErr != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "업무 지갑 회원 지갑 생성용 라우팅키 SetKey 오류", setKeyErr)
				//panic(setKeyErr)
			}
		} else if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "업무 지갑 회원 지갑 생성용 라우팅키 GetKey 오류", err)
			//panic(err)
		}
	}
}
