package database

import (
	"log" // "github.com/sirupsen/logrus"
	"strings"
	"time"

	// user:password@cloudsql(project:zone:instanceId)/database
	//_ "github.com/GoogleCloudPlatform/cloudsql-proxy/proxy/dialers/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"

	// configures mysql driver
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
	gormConfig := &gorm.Config{NamingStrategy: schema.NamingStrategy{SingularTable: true}}

	if strings.Compare(useConfig.SystemLogFlag, "Y") == 0 {
		gormConfig = &gorm.Config{Logger: logger.Default.LogMode(logger.Info)}
	}

	db, err := gorm.Open(mysql.Open(dbConfig), gormConfig)
	if err != nil {
		log.Println("Database Initialize  Error :", err)
		panic(err)
	}

	sqlDB, err := db.DB()
	defer sqlDB.Close()

	if err != nil {
		log.Println("Database sqlDB  Error :", err)
		panic(err)
	}

	sqlDB.SetConnMaxLifetime(time.Duration(30) * time.Second)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	log.Println("Database Initialize  sqlDB.Stats() :", sqlDB.Stats())

	db.Set("gorm:table_options", "charset=utf8mb4")

	// log.Println("Database Initialize End")
	// log.Println("DBL LOG E----------------------------------------------------------------------")

	return db, err
}
