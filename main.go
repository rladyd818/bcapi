package main

import (
	"bcapi/auth"
	"bcapi/iotapi"
	"bcapi/lib/batch"
	"bcapi/mafiabatch"
	"bcapi/nftwebapi"
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"

	"bcapi/web"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"

	"github.com/gochain/web3"

	utility "bcapi/lib/utility"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/vasiliyaltunin/gorobots"
	"gopkg.in/yaml.v2"
)

// SystemRunMode : 시스템 실행 모드 : WEB(관리자웹), WAPI(앱용), AAPI(앱용), MAPI(관리자시스템용), BATCH
var SystemRunMode string = ""

// SystemMode : 시스템 모드 : LOC(로컬), DEV(개발), REL(운영)
var SystemMode string = ""

// SystemLogFlag : 로그 출력 여부 : Y(사용), N(미사용)
var SystemLogFlag string = ""

//SystemLogPrintMode : 로그 출력 모드 : F(파일), P(출력)
var SystemLogPrintMode string = ""

func main() {

	var config bmlcommon.APIConfig       // API 환경설정
	var useConfig bmlcommon.SysUseConfig // 환경설정
	var port string = ""                 // 서버 포트
	var logPath string = ""              // 로그 경로
	var dbTarget string = ""             // db 접속 경로

	// 환경설정 로드 : 미사용
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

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

	utility.PrintLog(bcncommon.SystemLogInfo, "os.Args[0:1]", os.Args[0])
	if len(os.Args) > 1 {
		config.SystemRunMode = utility.GetOSArgInfo(1)
		utility.PrintLog(bcncommon.SystemLogInfo, "os.Args[1:2]", os.Args[1])
	}

	if len(os.Args) > 2 {
		config.SystemMode = utility.GetOSArgInfo(2)
		utility.PrintLog(bcncommon.SystemLogInfo, "os.Args[2:3]", os.Args[2])
	}

	SystemRunMode = config.SystemRunMode           // 시스템 실행 모드
	SystemMode = config.SystemMode                 //시스템 모드
	SystemLogFlag = config.SystemLogFlag           // 시스템 로그 출력 여부
	SystemLogPrintMode = config.SystemLogPrintMode // 시스템 로그 출력 모드

	utility.PrintLog(bcncommon.SystemLogInfo, "config.SystemRunMode", config.SystemRunMode)
	utility.PrintLog(bcncommon.SystemLogInfo, "config.SystemMode", config.SystemMode)

	// 개발/운영모드 환경설정 가져오기
	useConfig = utility.GetConfig()

	if strings.Compare(SystemRunMode, bcncommon.SystemRunModeMafiaBatch) == 0 {
		batch_main(config, useConfig)
		return
	}

	// 시스템 모드 별 설정
	switch SystemMode {
	case bcncommon.SystemModeReal:
		if strings.Compare(SystemLogFlag, "N") == 0 {
			gin.SetMode(gin.ReleaseMode)
		} else {
			gin.SetMode(gin.DebugMode)
		}
		port = config.RealService.ServiceNetwork.Port
		dbTarget = config.RealService.DataBase.Target
	case bcncommon.SystemModeDev:
		gin.SetMode(gin.DebugMode)
		port = config.DevService.ServiceNetwork.Port
		dbTarget = config.DevService.DataBase.Target
	case bcncommon.SystemModeLocal:
		gin.SetMode(gin.DebugMode)
		port = config.LocalService.ServiceNetwork.Port
		dbTarget = config.DevService.DataBase.Target
	default:
	}

	// 서버 포트 및 데이터베이스 정보 로그 - 개발용 코드
	if SystemMode != bcncommon.SystemModeReal {
		dbEndIndex := strings.IndexAny(dbTarget, ")")
		dbLastIPIndex := strings.LastIndex(dbTarget, ":") - 7
		log.Println("-------------------- SERVICE PORT :", port, "--------------------")
		log.Println("-------------------- DATABASE INFO filter : ***.***.", dbTarget[dbLastIPIndex:dbEndIndex], "--------------------")
	}

	ginEngine := gin.Default() // Gin 엔진 생성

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
		}

		ginEngine.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
			utility.PrintLog(bcncommon.SystemLogInfo, "ClientIP", param.ClientIP)
			utility.PrintLog(bcncommon.SystemLogInfo, "TimeStamp", param.TimeStamp.Format(time.RFC1123))
			utility.PrintLog(bcncommon.SystemLogInfo, "Method", param.Method)
			utility.PrintLog(bcncommon.SystemLogInfo, "Path", param.Path)
			utility.PrintLog(bcncommon.SystemLogInfo, "Request.Proto", param.Request.Proto)
			utility.PrintLog(bcncommon.SystemLogInfo, "StatusCode", param.StatusCode)
			utility.PrintLog(bcncommon.SystemLogInfo, "Latency", param.Latency)
			utility.PrintLog(bcncommon.SystemLogInfo, "UserAgent", param.Request.UserAgent())
			utility.PrintLog(bcncommon.SystemLogInfo, "ErrorMessage", param.ErrorMessage)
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

		srvWeb := &http.Server{
			Addr:    ":" + port,
			Handler: ginEngine,
		}

		go func() {
			// service connections
			if err := srvWeb.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()

	case bcncommon.SystemRunModeIOTAPI:

		log.Println("----------------------------------------------------------------------")
		log.Println("bcapi Admin IOT API System [" + SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		ginEngine.Use(corsHeader())
		ginEngine.Use(gin.Recovery())
		iotapi.ApplyRoutes(ginEngine)
		ginEngine.Run(":" + port)

		srvAPI := &http.Server{
			Addr:    ":" + port,
			Handler: ginEngine,
		}

		go func() {
			if err := srvAPI.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	case bcncommon.SystemRunModeNFTWebAPI:

		log.Println("----------------------------------------------------------------------")
		log.Println("bcapi NFT WEB API System [" + SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		// db 생성
		/*
			db, err := database.Initialize(dbTarget)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "database.Initialize", err)
			}
		*/

		// ethereum sdk list 생성
		if strings.Compare(useConfig.EthUseYn, "Y") == 0 {
			var ethclientList []*ethclient.Client

			for _, elm := range useConfig.EthServer {
				ethSdkclient, err := ethclient.Dial(elm)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "ginEngine.Use(ethSdk(index, ethSdkclient))", err)
				}

				ethclientList = append(ethclientList, ethSdkclient)
			}

			ginEngine.Use(ethSdk(ethclientList))
		}

		// klaytn sdk list 생성
		if strings.Compare(useConfig.KlaytnUseYn, "Y") == 0 {
			var klaytnclientList []web3.Client

			for _, elm := range useConfig.KlaytnServer {
				klaytnclient, err := web3.Dial(elm)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "ginEngine.Use(klaytnClient(index, klaytnclient))", err)
				}

				klaytnclientList = append(klaytnclientList, klaytnclient)
			}

			ginEngine.Use(klaytnClient(klaytnclientList))
		}

		ginEngine.Use(corsHeader())
		ginEngine.Use(gin.Recovery())
		//ginEngine.Use(database.Inject(db))
		auth.ApplyRoutes(ginEngine)
		nftwebapi.ApplyRoutes(ginEngine)
		ginEngine.Run(":" + port)

		srvAPI := &http.Server{
			Addr:    ":" + port,
			Handler: ginEngine,
		}

		go func() {
			if err := srvAPI.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	default:
	}
}

func batch_main(config bmlcommon.APIConfig, useConfig bmlcommon.SysUseConfig) {
	var logPath string = ""  // 로그 경로
	var dbTarget string = "" // db 접속 경로

	// 시스템 모드 별 설정
	switch SystemMode {
	case bcncommon.SystemModeReal:
		dbTarget = config.RealService.DataBase.Target
	case bcncommon.SystemModeDev:
		dbTarget = config.DevService.DataBase.Target
	case bcncommon.SystemModeLocal:
		dbTarget = config.DevService.DataBase.Target
	default:
	}

	// set logger
	batch.SetLogFunc(utility.PrintLog)

	// new batch
	b := batch.NewBatch(nil)

	// 개발 모드일 경우 로그 환경 설정
	if strings.Compare(SystemLogFlag, "Y") == 0 && strings.Compare(SystemLogPrintMode, "F") == 0 {

		var logFileName string = ""
		var logFilePath string = ""
		logFileName = utility.MakeFileLogName("SYS_LOG")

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
		}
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
	case bcncommon.SystemRunModeMafiaBatch:

		log.Println("----------------------------------------------------------------------")
		log.Println("NFT Batch System [" + SystemMode + "]")
		log.Println("----------------------------------------------------------------------")

		// db 생성
		/* db */
		//db, err := database.Initialize(dbTarget)
		//if err != nil {
		//	utility.PrintLog(bcncommon.SystemLogError, "database.Initialize", err)
		//}
		utility.PrintLog(bcncommon.SystemLogError, "batch_main", dbTarget)
		b.Use("db", nil)

		// ethereum sdk list 생성
		if strings.Compare(useConfig.EthUseYn, "Y") == 0 {
			var ethclientList []*ethclient.Client

			for _, elm := range useConfig.EthServer {
				ethSdkclient, err := ethclient.Dial(elm)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "ginEngine.Use(ethSdk(index, ethSdkclient))", err)
				}

				ethclientList = append(ethclientList, ethSdkclient)
			}

			b.Use("eth", ethclientList)
		}

		// klaytn sdk list 생성
		if strings.Compare(useConfig.KlaytnUseYn, "Y") == 0 {
			var klaytnclientList []web3.Client

			for _, elm := range useConfig.KlaytnServer {
				klaytnclient, err := web3.Dial(elm)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "ginEngine.Use(klaytnClient(index, klaytnclient))", err)
				}

				klaytnclientList = append(klaytnclientList, klaytnclient)
			}

			b.Use("klaytn", klaytnclientList)
		}

		mafiabatch.SetWorks(b)
		b.Run()

		fmt.Println("Mafia Batch: exiting")

	default:
	}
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
func ethSdk(pEthsdkList []*ethclient.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("ethsdk", pEthsdkList)
		c.Next()
	}
}

// klaytnClient :
func klaytnClient(wc []web3.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("client", wc)
		c.Next()
	}
}

// corsHeader :
func corsHeader() gin.HandlerFunc {
	return func(c *gin.Context) {

		//allowURLList := []string{"https://bcapi.ly/", "https://www.bcapi.ly/", "https://mng.bcapi.ly/", "https://devweb.bcapi.ly/", "http://localhost:8081/", "http://localhost:3000/", "http://localhost:3001/"}
		////allowHeadersList := []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Encoding", "X-CSRF-Token", "Authorization", "accept", "origin", "Cache-Control", "X-Requested-With"}
		//contentType := c.Request.Header.Get("Content-Type")
		//requestMehtod := c.Request.Header.Get("Access-Control-Request-Method")
		//accessOrigin := c.Request.Header.Get("Access-Origin")
		//referer := c.Request.Referer()
		//domainParts := strings.Split(c.Request.Host, ".")
		//isACRH := c.Request.Header.Get("Access-Control-Request-Headers")
		//
		//fmt.Println("c.Request.Header Content-Type:", contentType)
		//fmt.Println("c.Request.Header Access-Control-Request-Method:", requestMehtod)
		//fmt.Println("c.Request.Header Access-Origin:", accessOrigin)
		//fmt.Println("c.Request.Header Referer:", referer)
		//fmt.Println("c.Request.Header Request.Host:", domainParts)
		//fmt.Println("c.Request.Header Access-Control-Request-Headers:", isACRH)
		//
		//var allowURL string = ""
		//for _, url := range allowURLList {
		//	if strings.Compare(url, accessOrigin) == 0 {
		//		allowURL = url
		//		fmt.Println("{\"allowURL set\": " + allowURL + "}")
		//		break
		//	}
		//}
		//
		//// urlLen := len(allowURL) - 1
		//// fmt.Println("allowURL Final:", allowURL[:urlLen])
		//
		//c.Header("Access-Control-Allow-Origin", "*")
		//
		//if c.Request.Method == "OPTIONS" {
		//	if strings.Compare(contentType, "multipart/form-data") == 0 {
		//		c.Header("Access-Control-Allow-Methods", "POST")
		//		c.Header("Access-Control-Allow-Headers", "Access-Origin,Content-Type,v,a")
		//		c.Header("Access-Control-Allow-Credentials", "true")
		//		c.Header("Content-Type", "multipart/form-data")
		//		fmt.Println("OPTIONS multipart/form-data Set")
		//	} else {
		//		c.Header("Access-Control-Allow-Methods", "*")
		//		c.Header("Access-Control-Allow-Headers", "*")
		//		c.Header("Content-Type", "application/json")
		//		fmt.Println("OPTIONS application/json Set")
		//	}
		//	fmt.Println("OPTIONS Set")
		//} else {
		//	if strings.Compare(contentType, "multipart/form-data") == 0 {
		//		c.Header("Access-Control-Allow-Methods", "POST")
		//		c.Header("Access-Control-Allow-Headers", "Access-Origin,Content-Type,v,a")
		//		c.Header("Access-Control-Allow-Credentials", "true")
		//		c.Header("Content-Type", "multipart/form-data")
		//		fmt.Println("multipart/form-data Set")
		//	} else {
		//		c.Header("Access-Control-Allow-Methods", "*")
		//		c.Header("Access-Control-Allow-Headers", "*")
		//		c.Header("Content-Type", "application/json")
		//		fmt.Println("application/json Set")
		//	}
		//}
		//
		//c.Header("Access-Control-Max-Age", "3600")
		//
		//if c.Request.Method != "OPTIONS" {
		//	c.Next()
		//} else {
		//	c.AbortWithStatus(http.StatusNoContent)
		//}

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
