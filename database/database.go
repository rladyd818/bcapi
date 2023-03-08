package database

import (
	"database/sql"
	"log" // "github.com/sirupsen/logrus"
	"time"

	ppgorm "github.com/pinpoint-apm/pinpoint-go-agent/plugin/gorm"
	_ "github.com/pinpoint-apm/pinpoint-go-agent/plugin/mysql"

	// user:password@cloudsql(project:zone:instanceId)/database
	//_ "github.com/GoogleCloudPlatform/cloudsql-proxy/proxy/dialers/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var GormLogLvl logger.LogLevel = logger.Silent // 데이터베이스 로그 레벨

// Initialize initializes the database
func Initialize(target string, lvl logger.LogLevel) (*gorm.DB, error) {
	// log.Println("DB LOG S----------------------------------------------------------------------")
	// log.Println("Database Initialize Start")

	dbConfig := target
	gormConfig := &gorm.Config{NamingStrategy: schema.NamingStrategy{SingularTable: true}}

	// set mysql-pinpoint db
	ppdb, err := sql.Open("mysql-pinpoint", dbConfig)
	if nil != err {
		panic(err)
	}

	gormConfig = &gorm.Config{Logger: logger.Default.LogMode(lvl)}

	db, err := ppgorm.Open(mysql.New(mysql.Config{Conn: ppdb}), gormConfig)
	if err != nil {
		log.Println("Database Initialize  Error :", err)
		panic(err)
	}

	sqlDB, err := db.DB()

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
