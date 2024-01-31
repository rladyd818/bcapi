package database

import (
	_ "bcapi/app"
	bmlcommon "bcapi/com/bizmodels/common"
	"bcapi/lib/utility"
	"database/sql"
	"log" // "github.com/sirupsen/logrus"
	"strings"
	"time"

	ppgorm "github.com/pinpoint-apm/pinpoint-go-agent/plugin/gorm"
	_ "github.com/pinpoint-apm/pinpoint-go-agent/plugin/mysql"

	// user:password@cloudsql(project:zone:instanceId)/database
	// _ "github.com/GoogleCloudPlatform/cloudsql-proxy/proxy/dialers/mysql"
	bcncommon "bcapi/com/bizconst/common"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"gorm.io/plugin/dbresolver"
)

const (
	DBTypePure     = "0"
	DBTypePinpoint = "1"
)

type GormManager struct {
	db     *gorm.DB
	sqlDB  *sql.DB
	dbType string // "0":normal gorm, "1":pinpoint-gorm
	target string
}

func (g *GormManager) SetSql(target string) bool {
	// set mysql-pinpoint db
	ppSqlOk := g.SetPPSql(target)
	if !ppSqlOk {
		// set mysql db
		pureSqlOk := g.SetPureSql(target)
		if !pureSqlOk {
			return false
		}
	}

	return true
}

func (g *GormManager) SetPPSql(target string) bool {
	var sqlDB *sql.DB
	sqlDB, err := sql.Open("mysql-pinpoint", target)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "SetSql->sql.Open(mysql-pinpoint)", err.Error())
		return false
	}

	g.SetDBType(DBTypePinpoint)
	g.target = target
	g.sqlDB = sqlDB

	return true
}

func (g *GormManager) SetPureSql(target string) bool {
	var sqlDB *sql.DB
	sqlDB, err := sql.Open("mysql", target)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "SetSql->sql.Open(mysql)", err.Error())
		return false
	}

	g.SetDBType(DBTypePure)
	g.target = target
	g.sqlDB = sqlDB

	return true
}

func (g *GormManager) Initialize(lvl logger.LogLevel) error {
	if lvl == 0 {
		lvl = logger.Error
	}

	gormConfig := &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
		Logger:         logger.Default.LogMode(lvl),
	}

	recoverFn := g.makeInitRecover(lvl)

	defer func() {
		if r := recover(); r != nil {
			recoverFn()
		}
	}()

	var db *gorm.DB
	switch g.GetDBType() {
	case DBTypePure:
		puredb, err := gorm.Open(mysql.New(mysql.Config{Conn: g.sqlDB}), gormConfig)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "Initialize->gorm.Open", err.Error())
			return err
		}
		db = puredb
	case DBTypePinpoint:
		ppdb, err := ppgorm.Open(mysql.New(mysql.Config{Conn: g.sqlDB}), gormConfig)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "Initialize->ppgorm.Open", err.Error())
			return err
		}
		db = ppdb
	default:
	}

	db.Use(dbresolver.Register(dbresolver.Config{
		// use `db2` as sources, `db3`, `db4` as replicas
		Sources:  []gorm.Dialector{mysql.Open(bmlcommon.GetConfig().Rds.Master)},
		Replicas: []gorm.Dialector{mysql.Open(bmlcommon.GetConfig().Rds.Slave)},
		// sources/replicas load balancing policy
		Policy: dbresolver.RandomPolicy{},
		// print sources/replicas mode in logger
		TraceResolverMode: true,
	}).
		SetConnMaxIdleTime(time.Duration(3) * time.Second).
		// SetConnMaxLifetime(24 * time.Hour).
		SetConnMaxLifetime(time.Duration(30) * time.Second).
		SetMaxIdleConns(10).
		SetMaxOpenConns(100),
	) /*.Register(dbresolver.Config{
		// use `db1` as sources (DB's default connection), `db5` as replicas for `User`, `Address`
		Replicas: []gorm.Dialector{mysql.Open("db5_dsn")},
	}, &User{}, &Address{}).Register(dbresolver.Config{
		// use `db6`, `db7` as sources, `db8` as replicas for `orders`, `Product`
		Sources:  []gorm.Dialector{mysql.Open("db6_dsn"), mysql.Open("db7_dsn")},
		Replicas: []gorm.Dialector{mysql.Open("db8_dsn")},
	}, "orders", &Product{}, "secondary"))*/

	sqlDB, err := db.DB()
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "Initialize->failed db.DB()", err)
		return err
	}

	sqlDB.SetConnMaxLifetime(time.Duration(30) * time.Second)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	utility.PrintLog(nil, bcncommon.SystemLogTrace, "Database Initialize  sqlDB.Stats() :", sqlDB.Stats())

	db.Set("gorm:table_options", "charset=utf8mb4")

	g.db = db

	return err
}

func (g *GormManager) GetDBType() string {
	return g.dbType
}

func (g *GormManager) SetDBType(dbType string) bool {
	if strings.Compare(g.dbType, dbType) == 0 {
		return true
	}

	switch dbType {
	case DBTypePure:
	case DBTypePinpoint:
	default:
		return false
	}

	g.dbType = dbType
	return true
}

func (g *GormManager) GetDB() *gorm.DB {
	return g.db
}

func (g *GormManager) makeInitRecover(lvl logger.LogLevel) func() {
	return func() {
		if strings.Compare(g.GetDBType(), DBTypePinpoint) == 0 {
			sqlDB, err := sql.Open("mysql", g.target)
			if err != nil {
				log.Println("GormManager initialize recover failed", err.Error())
			}

			g.sqlDB = sqlDB
			g.SetDBType(DBTypePure)
			g.Initialize(lvl)
		}
	}
}

// // Initialize initializes the database
// func Initialize(target string, lvl logger.LogLevel) (*gorm.DB, error) {
// 	// log.Println("DB LOG S----------------------------------------------------------------------")
// 	// log.Println("Database Initialize Start")

// 	dbConfig := target
// 	gormConfig := &gorm.Config{NamingStrategy: schema.NamingStrategy{SingularTable: true}}

// 	// set mysql-pinpoint db
// 	ppdb, err := sql.Open("mysql-pinpoint", dbConfig)
// 	if nil != err {
// 		panic(err)
// 	}

// 	gormConfig = &gorm.Config{Logger: logger.Default.LogMode(lvl)}

// 	db, err := ppgorm.Open(mysql.New(mysql.Config{Conn: ppdb}), gormConfig)
// 	if err != nil {
// 		log.Println("Database Initialize  Error :", err)
// 		panic(err)
// 	}

// 	sqlDB, err := db.DB()

// 	if err != nil {
// 		log.Println("Database sqlDB  Error :", err)
// 		panic(err)
// 	}

// 	sqlDB.SetConnMaxLifetime(time.Duration(30) * time.Second)
// 	sqlDB.SetMaxIdleConns(10)
// 	sqlDB.SetMaxOpenConns(100)

// 	log.Println("Database Initialize  sqlDB.Stats() :", sqlDB.Stats())

// 	db.Set("gorm:table_options", "charset=utf8mb4")

// 	// log.Println("Database Initialize End")
// 	// log.Println("DBL LOG E----------------------------------------------------------------------")

// 	return db, err
// }
