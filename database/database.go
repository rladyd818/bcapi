package database

import (
	"log" // "github.com/sirupsen/logrus"
	"strings"

	// user:password@cloudsql(project:zone:instanceId)/database
	//_ "github.com/GoogleCloudPlatform/cloudsql-proxy/proxy/dialers/mysql"
	"github.com/jinzhu/gorm"

	_ "github.com/jinzhu/gorm/dialects/mysql" // configures mysql driver
	"github.com/sirupsen/logrus"

	bmlcommon "bcapi/com/bizmodels/common"
	"bcapi/lib/utility"
)

// 환경설정
var useConfig bmlcommon.SysUseConfig

// 패키지 로드시 초기화
func init() {
	// 개발/운영모드 환경설정 가져오기
	useConfig = utility.GetConfig()
}

// Initialize initializes the database
func Initialize(target string) (*gorm.DB, error) {
	// log.Println("DB LOG S----------------------------------------------------------------------")
	// log.Println("Database Initialize Start")

	dbConfig := target
	db, err := gorm.Open("mysql", dbConfig)

	if strings.Compare(useConfig.SystemLogFlag, "Y") == 0 {
		//db.SetLogger(log.New(os.Stdout, "\r\n", 0)) : 미사용
		db.SetLogger(&GormLogger{})
		db.LogMode(true) // logs SQL
	}

	db.Set("gorm:table_options", "charset=utf8mb4")

	if err != nil {
		log.Println("Database Initialize  Error :", err)
		panic(err)
	}

	// log.Println("Database Initialize End")
	// log.Println("DBL LOG E----------------------------------------------------------------------")

	return db, err
}

// GormLogger :
type GormLogger struct{}

// Print handles log events from Gorm for the custom logger.
func (*GormLogger) Print(v ...interface{}) {
	switch v[0] {
	case "sql":
		logrus.Println("SQL LOG S----------------------------------------------------------------------")
		logrus.Println(v[3])
		logrus.Println(v[4])
		logrus.Println("SQL LOG E----------------------------------------------------------------------")
	case "log":
		logrus.Println("DB LOG S----------------------------------------------------------------------")
		logrus.Println(v[3])
		logrus.Println(v[4])
		logrus.Println("DBL LOG E----------------------------------------------------------------------")
	}
}
