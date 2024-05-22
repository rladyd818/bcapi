package main

import (
	"bcapi/app"
	"bcapi/docs"
	"bcapi/mafiabatch"
	"bcapi/mafiamngapi"
	"bcapi/openapi"
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	ethrpc "github.com/ethereum/go-ethereum/rpc"
	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis"
	web3rpc "github.com/gochain/gochain/v3/rpc"
	"github.com/gochain/web3"
	ppgin "github.com/pinpoint-apm/pinpoint-go-agent/plugin/gin"
	"github.com/sirupsen/logrus"
	"github.com/vasiliyaltunin/gorobots"

	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"bcapi/database"
	"bcapi/lib/batch"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/mafiaapi"
	"bcapi/web"

	bcncommon "bcapi/com/bizconst/common"
	utility "bcapi/lib/utility"
)

func init() {
	{ // gin 설정
		// 콘솔 컬러 사용
		gin.ForceConsoleColor()
		// 로그 사용여부에 따른 분기 - log mode 가 Y 가 아니면 초기화하지 않음
		if strings.Compare(app.GetConfig().SystemLogFlag, "Y") != 0 {
			// 시스템로그를 출력할 경우 gin 을 릴리즈 모드로 변경
			gin.SetMode(gin.ReleaseMode)
			return
		}
		// gin 기본 모드
		gin.SetMode(gin.DebugMode)
	}

	// zerolog 초기화
	utility.InitLogger()
}

// @title Bcapi
// @version 1.0
// @description This is a Mafia server.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8081

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name a

// @BasePath /mafiaa
func main() {

	var apmManager utility.PinpointManager
	utility.ApmConfig(&apmManager.PinpointConfig).SetDefaultOpts()
	utility.ApmManager(&apmManager).NewAgent()

	defer apmManager.Agent.Shutdown()

	/*
		gin.New() creates a blank engine with default settings. Default configuration is as below.

		RedirectTrailingSlash:  true
		RedirectFixedPath:      false
		HandleMethodNotAllowed: false
		ForwardedByClientIP:    true
		UseRawPath:             false
		UnescapePathValues:     true
	*/
	ginEngine := gin.New()         // Gin 엔진 생성
	ginEngine.Use(requestid.New()) // gin request id
	ginEngine.Use(ppgin.Middleware())
	ginEngine.Use(utility.DefaultStructuredLogger()) // adds our new middleware
	ginEngine.Use(gin.LoggerWithWriter(gin.DefaultWriter, "/mafiaa/alive/check/01rxMzNoOh93IXClzLEZR9R9PNDcVexK9sfqML4OvA01",
		"/mafiama/alive/check/01rxMzNoOh93IXClzLEZR9R9PNDcVexK9sfqML4OvA01"), gin.Recovery())

	// swagger
	if strings.Compare(app.GetConfig().SystemMode, bcncommon.SystemModeReal) != 0 {
		docs.SwaggerInfo.BasePath = "/mafiaa"
		ginSwagger.WrapHandler(swaggerfiles.Handler,
			ginSwagger.URL("http://localhost:8081/swagger/doc.json"),
			ginSwagger.DefaultModelsExpandDepth(-1))
		ginEngine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
		ginEngine.GET("/", func(c *gin.Context) {
			c.Redirect(http.StatusFound, "/swagger/index.html")
		})
	}

	//  시스템 실행 모드 별 멀티파트 메모리 설정
	// if strings.Compare(SystemRunMode, "MAPI") == 0 {
	ginEngine.MaxMultipartMemory = 50 << 20 // 50 MiB
	// } else {됨
	// 	ginEngine.MaxMultipartMemory = 8 << 20 // 8 MiB
	// }

	// 서버 기동 테스트
	ginEngine.GET("/servertest", func(c *gin.Context) {
		time.Sleep(5 * time.Second)
		c.String(http.StatusOK, "Welcome Gin Server")
	})

	// 개발 모드일 경우 로그 환경 설정
	if strings.Compare(app.GetConfig().SystemLogFlag, "Y") == 0 && strings.Compare(app.GetConfig().SystemLogPrintMode, "F") == 0 {

		var logFileName string = ""
		var logFilePath string = ""
		logFileName = utility.MakeFileLogName("SYS_LOG")

		gin.SetMode(gin.DebugMode)

		if _, err := os.Stat(logFileName); err != nil {
			logFilePath = utility.MakeFileLogPathName("SYS_LOG", app.GetConfig().SystemLogLocalDirectory, logFileName)
			lfile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_APPEND|os.O_RDWR|os.O_SYNC, 0644)
			if err != nil {
				lfile, _ = os.Create(logFilePath)
			}
			// defer lfile.Close()
			mw := io.MultiWriter(lfile, os.Stdout)
			logrus.SetOutput(mw)
			logrus.SetFormatter(&logrus.JSONFormatter{})
			// logrus.SetLevel(logrus.TraceLevel)
			// gin.DefaultWriter = mw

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
	switch app.GetConfig().SystemRunMode {
	case bcncommon.SystemRunModeWeb:

		log.Println("----------------------------------------------------------------------")
		log.Println("bcapi Web System [" + app.GetConfig().SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		ginEngine.Delims("{{", "}}")
		ginEngine.Static("/webresource", "./webresource")
		// ginEngine.LoadHTMLGlob("templates/html/**/*")
		ginEngine.LoadHTMLGlob("view/*")
		ginEngine.Use(gin.Recovery())
		web.ApplyRoutes(ginEngine)

		ginEngine.Use(gorobots.New("./view/robots.txt"))

		ginEngine.Run(":" + app.GetConfig().ServiceNetworkPort)

		// trust proxie off
		// if err := ginEngine.SetTrustedProxies(nil); err != nil {
		//	log.Fatalf("listen: %s\n", err)
		// }

		srvWeb := &http.Server{
			Addr:    ":" + app.GetConfig().ServiceNetworkPort,
			Handler: ginEngine,
		}

		printSystemInfo()

		go func() {
			// service connections
			if err := srvWeb.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()

	case bcncommon.SystemRunModeMafiaWebAPI:

		log.Println("----------------------------------------------------------------------")
		log.Println("MAFI API System [" + app.GetConfig().SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		// 초기 업무지갑용 키 설정
		setBizWltRedisKeys()

		// sqlDB 생성
		var gormManager database.GormManager
		ok := gormManager.SetSql(app.GetConfig().Rds.Master)
		if !ok {
			utility.PrintLog(nil, bcncommon.SystemLogError, "database.SetSql")
		}

		// gormDB 생성
		err := gormManager.Initialize(utility.GormLogLvl)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "database.Initialize", err)
		}

		db := gormManager.GetDB()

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
		if strings.Compare(app.GetConfig().SystemMode, bcncommon.SystemModeLocal) != 0 {
			utility.RunUpdaterForCoinPriceFromDb(db)
		}

		// ethereum sdk list 생성
		if strings.Compare(app.GetConfig().EthUseYn, "Y") == 0 {
			var ethsdk *ethclient.Client
			var ethUrl string
			switch app.GetConfig().SystemMode {
			case bcncommon.SystemModeReal:
				ethUrl = app.GetConfig().EthServer[1]
			default:
				ethUrl = app.GetConfig().EthServer[0]
			}

			if len(app.GetConfig().EthOrign) > 0 {
				rpc, rErr := ethrpc.Dial(ethUrl)
				if rErr == nil {
					rpc.SetHeader("Origin", app.GetConfig().EthOrign)
					ethsdk = ethclient.NewClient(rpc)
				}
			} else {
				ethsdk, err = ethclient.Dial(ethUrl)
			}
			ginEngine.Use(ethSdk(ethsdk))
		}

		// klaytn sdk list 생성
		var klaytnclient web3.Client
		if strings.Compare(app.GetConfig().KlaytnUseYn, "Y") == 0 {
			switch app.GetConfig().SystemMode {
			case bcncommon.SystemModeReal:
				klaytnclient, err = web3.Dial(app.GetConfig().KlaytnServer[1])
			default:
				klaytnclient, err = web3.Dial(app.GetConfig().KlaytnServer[0])
			}
			ginEngine.Use(klaytnClient(klaytnclient))
		}

		// polygon sdk list 생성
		if strings.Compare(app.GetConfig().PolygonUseYn, "Y") == 0 {
			var client web3.Client
			rpc, rErr := web3rpc.Dial(app.GetConfig().PolygonServer[0])
			if rErr == nil {
				if len(app.GetConfig().PolygonOrign) > 0 {
					rpc.SetHeader("Origin", app.GetConfig().PolygonOrign)
				}

				client = web3.NewClient(rpc)
			}

			ginEngine.Use(polygonClient(client))
		}

		ginEngine.Use(corsHeader())
		ginEngine.Use(gin.Recovery())
		ginEngine.Use(database.Inject(&gormManager))
		mafiaapi.ApplyRoutes(ginEngine)
		openapi.ApplyRoutes(ginEngine)
		printSystemInfo()

		ginEngine.Run(":" + app.GetConfig().ServiceNetworkPort)

		// trust proxie off
		// if err := ginEngine.SetTrustedProxies(nil); err != nil {
		//	log.Fatalf("listen: %s\n", err)
		// }

		srvAPI := &http.Server{
			Addr:    ":" + app.GetConfig().ServiceNetworkPort,
			Handler: ginEngine,
		}

		go func() {
			if err := srvAPI.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()

	case bcncommon.SystemRunModeMafiaMngWebAPI:

		log.Println("----------------------------------------------------------------------")
		log.Println("MAFI Mng API System [" + app.GetConfig().SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		// 초기 업무지갑용 키 설정
		setBizWltRedisKeys()

		// sqlDB 생성
		var gormManager database.GormManager
		ok := gormManager.SetSql(app.GetConfig().Rds.Master)
		if !ok {
			utility.PrintLog(nil, bcncommon.SystemLogError, "database.SetSql")
		}

		// gormDB 생성
		err := gormManager.Initialize(utility.GormLogLvl)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "database.Initialize", err)
		}

		db := gormManager.GetDB()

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
		if strings.Compare(app.GetConfig().SystemMode, bcncommon.SystemModeLocal) != 0 {
			utility.RunUpdaterForCoinPriceFromDb(db)
		}

		// ethereum sdk list 생성
		if strings.Compare(app.GetConfig().EthUseYn, "Y") == 0 {
			var ethsdk *ethclient.Client
			var ethUrl string
			switch app.GetConfig().SystemMode {
			case bcncommon.SystemModeReal:
				ethUrl = app.GetConfig().EthServer[1]
			default:
				ethUrl = app.GetConfig().EthServer[0]
			}

			if len(app.GetConfig().EthOrign) > 0 {
				rpc, rErr := ethrpc.Dial(ethUrl)
				if rErr == nil {
					rpc.SetHeader("Origin", app.GetConfig().EthOrign)
					ethsdk = ethclient.NewClient(rpc)
				}
			} else {
				ethsdk, err = ethclient.Dial(ethUrl)
			}
			ginEngine.Use(ethSdk(ethsdk))
		}

		var klaytnclient web3.Client

		switch app.GetConfig().SystemMode {
		case bcncommon.SystemModeReal:
			klaytnclient, err = web3.Dial(app.GetConfig().KlaytnServer[1])
		default:
			klaytnclient, err = web3.Dial(app.GetConfig().KlaytnServer[0])
		}
		ginEngine.Use(klaytnClient(klaytnclient))

		// polygon sdk list 생성
		if strings.Compare(app.GetConfig().PolygonUseYn, "Y") == 0 {
			var client web3.Client
			rpc, rErr := web3rpc.Dial(app.GetConfig().PolygonServer[0])
			if rErr == nil {
				if len(app.GetConfig().PolygonOrign) > 0 {
					rpc.SetHeader("Origin", app.GetConfig().PolygonOrign)
				}

				client = web3.NewClient(rpc)
			}

			ginEngine.Use(polygonClient(client))
		}

		ginEngine.Use(corsHeader())
		ginEngine.Use(gin.Recovery())
		ginEngine.Use(database.Inject(&gormManager))
		mafiamngapi.ApplyRoutes(ginEngine)
		printSystemInfo()
		ginEngine.Run(":" + app.GetConfig().ServiceNetworkPort)

		// trust proxie off
		// if err := ginEngine.SetTrustedProxies(nil); err != nil {
		//	log.Fatalf("listen: %s\n", err)
		// }

		srvAPI := &http.Server{
			Addr:           ":" + app.GetConfig().ServiceNetworkPort,
			Handler:        ginEngine,
			ReadTimeout:    10 * time.Second,
			WriteTimeout:   10 * time.Second,
			MaxHeaderBytes: 1 << 20,
		}

		go func() {
			if err := srvAPI.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	case bcncommon.SystemRunModeMafiaBatch:

		log.Println("----------------------------------------------------------------------")
		log.Println("MAFI Batch System [" + app.GetConfig().SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		// 배치 생성
		batch.SetLogFunc(utility.PrintLog) // set logger
		b := batch.NewBatch(nil)           // new batch

		// sqlDB 생성
		var gormManager database.GormManager
		ok := gormManager.SetSql(app.GetConfig().Rds.Master)
		if !ok {
			utility.PrintLog(nil, bcncommon.SystemLogError, "database.SetSql")
		}

		// gormDB 생성
		err := gormManager.Initialize(utility.GormLogLvl)
		if err == nil {
			b.Use("db", gormManager.GetDB())
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "database.Initialize", err)
			// return
		}

		db := gormManager.GetDB()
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
		if strings.Compare(app.GetConfig().EthUseYn, "Y") == 0 {
			var ethsdk *ethclient.Client
			var ethUrl string
			switch app.GetConfig().SystemMode {
			case bcncommon.SystemModeReal:
				ethUrl = app.GetConfig().EthServer[1]
			default:
				ethUrl = app.GetConfig().EthServer[0]
			}

			if len(app.GetConfig().EthOrign) > 0 {
				rpc, rErr := ethrpc.Dial(ethUrl)
				if rErr != nil {
					utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "main -> ethrpc.Dial(ethUrl)", "rErr:", rErr)
					utility.PrintLog(nil, bcncommon.SystemLogError, "main -> ethrpc.Dial(ethUrl)", "rErr:", rErr)
				}
				rpc.SetHeader("Origin", app.GetConfig().EthOrign)
				ethsdk = ethclient.NewClient(rpc)
			} else {
				ethsdk, err = ethclient.Dial(ethUrl)
				if err != nil {
					utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "main -> ethclient.Dial(ethUrl)", "err:", err)
					utility.PrintLog(nil, bcncommon.SystemLogError, "main -> ethclient.Dial(ethUrl)", "err:", err)
				}
			}

			b.Use("eth", ethsdk)
			b.Use("eth_url", ethUrl)
			b.Use("eth_origin", app.GetConfig().EthOrign)

			chainID, nodeErr := ethsdk.ChainID(context.TODO())
			if nodeErr == nil {
				b.Use("eth_signer", types.LatestSignerForChainID(chainID))
			} else {
				utility.PrintLog(nil, bcncommon.SystemLogError, "ChainID", nodeErr)
			}
		}

		// klaytn sdk list 생성
		if strings.Compare(app.GetConfig().KlaytnUseYn, "Y") == 0 {
			var (
				klaytnclient web3.Client
				klaytnUrl    string
			)

			if len(app.GetConfig().KlaytnServer) < 1 {
				utility.PrintLog(nil, bcncommon.SystemLogError, "len(app.GetConfig().KlaytnServer) < 1", "app.GetConfig().KlaytnServer:", app.GetConfig().KlaytnServer)
			}

			switch app.GetConfig().SystemMode {
			case bcncommon.SystemModeReal:
				if len(app.GetConfig().KlaytnServer[1]) < 1 {
					utility.PrintLog(nil, bcncommon.SystemLogError, "len(app.GetConfig().KlaytnServer[1]) < 1")
				}
				klaytnclient, err = web3.Dial(app.GetConfig().KlaytnServer[1])
				if err != nil {
					utility.PrintLog(nil, bcncommon.SystemLogError, "web3.Dial(KlaytnServer)", "err:", err)
				}
				klaytnUrl = app.GetConfig().KlaytnServer[1]
			default:
				if len(app.GetConfig().KlaytnServer[0]) < 1 {
					utility.PrintLog(nil, bcncommon.SystemLogError, "len(app.GetConfig().KlaytnServer[0]) < 1")
				}
				klaytnclient, err = web3.Dial(app.GetConfig().KlaytnServer[0])
				if err != nil {
					utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "web3.Dial(KlaytnServer)", "err:", err)
					utility.PrintLog(nil, bcncommon.SystemLogError, "web3.Dial(KlaytnServer)", "err:", err)
				}
				klaytnUrl = app.GetConfig().KlaytnServer[0]
			}

			b.Use("klaytn_url", klaytnUrl)
			b.Use("klaytn", klaytnclient)
		}

		// polygon
		if strings.Compare(app.GetConfig().PolygonUseYn, "Y") == 0 {
			var client web3.Client
			rpc, rErr := web3rpc.Dial(app.GetConfig().PolygonServer[0])
			if rErr != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "web3rpc.Dial()", rErr)
				utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "web3rpc.Dial()", "rErr:", rErr)
			}
			if len(app.GetConfig().PolygonOrign) > 0 {
				rpc.SetHeader("Origin", app.GetConfig().PolygonOrign)
			}

			client = web3.NewClient(rpc)

			b.Use("polygon", client)
			b.Use("polygon_url", app.GetConfig().PolygonServer[0])
			b.Use("polygon_origin", app.GetConfig().PolygonOrign)
		}

		printSystemInfo()

		err = mafiabatch.SetWorks(b)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "mafiabatch.SetWorks", err)
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "mafiabatch.SetWorks", "Failed run batch... Exiting...", err)
			return
		}

		b.Run()

	default:
	}

}

// printSystemInfo :
func printSystemInfo() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	conf := app.GetConfig()
	log.Println("-------Started System----------------------------------------------------------------------------")
	log.Println(fmt.Sprintf("%s(%s) v.%s Log[flag:%s, system_log_mode:%s, log_system_mod:%s]",
		conf.SystemRunMode, conf.SystemMode, conf.SystemVersion,
		conf.SystemLogMode, conf.SystemLogFlag, conf.LogSystemMode))
	log.Println(fmt.Sprintf("Usage CPUs[%d/%d] Memory[Alloc: %v MiB, Total: %v MiB, Sys: %v MiB, GC: %v]",
		runtime.NumCPU(), runtime.GOMAXPROCS(0), m.Alloc/1024/1024, m.TotalAlloc/1024/1024, m.Sys/1024/1024, m.NumGC))
	log.Println("-------------------------------------------------------------------------------------------------")
}

// requestBodyLog :
func requestBodyLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		var buf bytes.Buffer
		tee := io.TeeReader(c.Request.Body, &buf)
		body, _ := io.ReadAll(tee)
		c.Request.Body = io.NopCloser(&buf)
		// log.Println("{\"requestbody\": " + string(body) + "}")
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
	// log.Println("{\"responsebody\": " + w.body.String() + "}")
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

// polygonClient :
func polygonClient(wc web3.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("polygon", wc)
		c.Next()
	}
}

// corsHeader :
func corsHeader() gin.HandlerFunc {
	return func(c *gin.Context) {

		// allowURLList := []string{"https://mafinft.com/", "http://localhost:8081/", "http://localhost:8080/"}
		// allowHeadersList := []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Encoding", "X-CSRF-Token", "Authorization", "accept", "origin", "Cache-Control", "X-Requested-With"}
		contentType := c.Request.Header.Get("Content-Type")
		requestMehtod := c.Request.Header.Get("Access-Control-Request-Method")
		accessOrigin := c.Request.Header.Get("Origin")
		referer := c.Request.Referer()
		domainParts := strings.Split(c.Request.Host, ".")
		isACRH := c.Request.Header.Get("Access-Control-Request-Headers")

		// fmt.Println("c.Request.Header Content-Type:", contentType)
		// fmt.Println("c.Request.Header Access-Control-Request-Method:", requestMehtod)
		// fmt.Println("c.Request.Header Access-Origin:", accessOrigin)
		// fmt.Println("c.Request.Header Referer:", referer)
		// fmt.Println("c.Request.Header Request.Host:", domainParts)
		// fmt.Println("c.Request.Header Access-Control-Request-Headers:", isACRH)
		logEvt := utility.Logger.Trace().
			Str("Content-Type", contentType).
			Str("Access-Control-Request-Method", requestMehtod).
			Str("Access-Origin", accessOrigin).
			Str("Referer", referer).
			Strs("Request.Host", domainParts).
			Str("Access-Control-Request-Headers", isACRH)

		// var allowURL string = ""
		// for _, url := range allowURLList {
		//	if strings.Compare(url, accessOrigin) == 0 {
		//		allowURL = url
		//		fmt.Println("{\"allowURL set\": " + allowURL + "}")
		//		break
		//	}
		// }
		//
		// urlLen := len(allowURL) - 1
		// fmt.Println("allowURL Final:", allowURL[:urlLen])

		c.Header("Access-Control-Allow-Origin", accessOrigin)

		if c.Request.Method == "OPTIONS" {
			if strings.Compare(contentType, "multipart/form-data") == 0 {
				c.Header("Access-Control-Allow-Methods", "POST")
				c.Header("Access-Control-Allow-Headers", "Access-Origin,Content-Type,v,a")
				c.Header("Access-Control-Allow-Credentials", "true")
				c.Header("Content-Type", "multipart/form-data")
				// fmt.Println("OPTIONS multipart/form-data Set")
				logEvt.Str("Content-Type", "OPTIONS multipart/form-data Set")
			} else {
				c.Header("Access-Control-Allow-Methods", "POST")
				c.Header("Access-Control-Allow-Headers", "a,v,Accept,Content-Security-Policy,Content-Type,Referer,User-Agent")
				c.Header("Access-Control-Allow-Credentials", "true")
				c.Header("Content-Type", "application/json")
				// fmt.Println("OPTIONS application/json Set")
				logEvt.Str("Content-Type", "OPTIONS application/json Set")
			}
			fmt.Println("OPTIONS Set")
		} else {
			if strings.Compare(contentType, "multipart/form-data") == 0 {
				c.Header("Access-Control-Allow-Methods", "POST")
				c.Header("Access-Control-Allow-Headers", "Access-Origin,Content-Type,v,a")
				c.Header("Access-Control-Allow-Credentials", "true")
				c.Header("Content-Type", "multipart/form-data")
				// fmt.Println("multipart/form-data Set")
				logEvt.Str("Content-Type", "multipart/form-data Set")
			} else {
				c.Header("Access-Control-Allow-Methods", "*")
				c.Header("Access-Control-Allow-Headers", "*")
				c.Header("Content-Type", "application/json")
				// fmt.Println("application/json Set")
				logEvt.Str("Content-Type", "application/json Set")
			}
		}

		logEvt.Msg("c.Request.Header")

		c.Header("Access-Control-Max-Age", "3600")

		if c.Request.Method != "OPTIONS" {
			c.Next()
		} else {
			c.AbortWithStatus(http.StatusNoContent)
		}

	}
}

// log.Println("{\"c.Request.Referer\": " + c.Request.Referer() + "}log")
// fmt.Println("{\"c.Request.Referer\": " + c.Request.Referer() + "}")
// log.Println("{\"accessOrigin\": " + accessOrigin + "}")
// fmt.Println("{\"accessOrigin\": " + accessOrigin + "}")
// log.Println("{\"referer\": " + referer + "}")
// fmt.Println("{\"referer\": " + referer + "}")
// log.Println("{\"domainParts\": " + domainParts[0] + "}")
// fmt.Println("{\"domainParts\": " + domainParts[0] + "}")
// var allowHeader string = ""
// for _, url := range allowHeadersList {
// 	if strings.Compare(url, referer) == 0 {
// 		allowHeader = "*"
// 		fmt.Println("{\"allowURL set\": " + allowURL + "}")
// 		break
// 	}
// }

// func redisExample() error {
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
// }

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
		"BWTXBC00100002BC00700007",
		"BWMWBC00100003BC00700001",
		"BWMWBC00100003BC00700002",
		"BWMWBC00100003BC00700003",
		"BWMWBC00100003BC00700004",
		"BWMWBC00100003BC00700005",
		"BWMWBC00100003BC00700006",
		"BWMWBC00100003BC00700007",
		"BWTXBC00100003BC00700001",
		"BWTXBC00100003BC00700002",
		"BWTXBC00100003BC00700003",
		"BWTXBC00100003BC00700004",
		"BWTXBC00100003BC00700005",
		"BWTXBC00100003BC00700006",
		"BWTXBC00100003BC00700007",
	}

	for _, key := range bizWltKeyList {

		var value int64
		err := rClient.GetKey(key, &value)
		if err == redis.Nil {
			setKeyErr := rClient.SetKey(key, 0, 0)
			if setKeyErr != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "업무 지갑 회원 지갑 생성용 라우팅키 SetKey 오류", setKeyErr)
				// panic(setKeyErr)
			}
		} else if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "업무 지갑 회원 지갑 생성용 라우팅키 GetKey 오류", err)
			// panic(err)
		}
	}
}
