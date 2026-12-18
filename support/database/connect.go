/**
 * @author  zhaoliang.liang
 * @date  2026/7/17 15:43
 */

package database

import (
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"github.com/liangzhaoliang95/xz-go-helper/support/sony_flake_util"
	"log"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	dameng "github.com/talentkai/gorm-dameng"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var rdb *gorm.DB
var wdb *gorm.DB
var dateBaseConfig DataBaseConfig

var err error

func Init(cfg DataBaseConfig, cloudProvider, serviceName string) {
	InitConnection(cfg)
	// 初始化雪花id生成器
	sony_flake_util.Register(
		cloudProvider,
		serviceName,
		func() *gorm.DB {
			return GetConnection()
		},
	)
}

// InitConnection 初始化连接池，不注册雪花 ID 或写入业务数据库。
func InitConnection(cfg DataBaseConfig) {
	dateBaseConfig = cfg
	dbLogger := GormDefaultLogger.LogMode(cfg.GormLogLevel)
	var dsn string
	var dialector gorm.Dialector
	switch cfg.Dialect {
	case "mysql":
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
			cfg.User,
			cfg.Password,
			cfg.Host,
			cfg.Port,
			cfg.DbName)
		dialector = mysql.Open(dsn)
	case "dameng":
		options := map[string]string{
			"schema": cfg.DbName,
		}

		port, _ := strconv.Atoi(cfg.Port)
		dsn = dameng.BuildUrl(
			cfg.User,
			cfg.Password,
			cfg.Host,
			port,
			options,
		)
		dialector = dameng.Open(dsn)
	default:
		panic(fmt.Sprintf("unsupported database type: %s", cfg.Dialect))
	}
	// 初始化wdb
	wdb, err = gorm.Open(dialector, &gorm.Config{
		Logger:                 dbLogger,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		logger.Error("mysql connect error: %s", err)
		panic(fmt.Sprintf("mysql connect error: %s", err))
	}
	// 设置连接池
	setPool(wdb)

	// 设置读db，目前没有读写分离，共用一个
	rdb = wdb

	// 启动连接池监控
	go monitorConnectionPool(wdb)
}

func GetConnection(dbType ...DBType) *gorm.DB {
	var db *gorm.DB
	if rdb == nil || wdb == nil {
		logger.Fatal("please init db first,then you can getConnection")
	}

	if len(dbType) > 0 {
		t := dbType[0]
		if t == DBType_READ {
			db = rdb
		} else if t == DBType_WRITE {
			db = wdb
		} else {
			db = wdb
		}
	} else {
		db = wdb
	}
	if db == nil {
		logger.Fatal(fmt.Sprintf("please init db first,then you can getConnection"))
	}

	// 获取 connection_id 并打印
	// printConnectionID(db)
	return db
}

func printConnectionID(db *gorm.DB) {
	var connectionID int
	var connectionIDSql string
	if dateBaseConfig.Dialect == "mysql" {
		connectionIDSql = "SELECT CONNECTION_ID();"
	} else if dateBaseConfig.Dialect == "dameng" {
		connectionIDSql = "SELECT SESSID();"
	} else {
		// 不做处理
	}
	if connectionIDSql == "" {
		return
	}
	err := db.Raw(connectionIDSql).Scan(&connectionID).Error
	if err != nil {
		log.Printf("failed to get connection id: %v", err)
	} else {
		log.Printf("Current connection ID: %d", connectionID)
	}
}

func monitorConnectionPool(db *gorm.DB) {
	sqlDB, err := db.DB()
	if err != nil {
		logger.Fatal("failed to get sql.DB from gorm.DB: %v", err)
	}
	for {
		time.Sleep(10 * time.Minute)
		stats := sqlDB.Stats()
		logger.Info(
			"Connection pool stats: MaxOpenConnections = %d, OpenConnections = %d, InUse = %d, Idle = %d",
			stats.MaxOpenConnections,
			stats.OpenConnections,
			stats.InUse,
			stats.Idle,
		)
	}
}

// getDefaultIfZero返回一个int，如果提供的n值小于或等于0，则返回默认值d，否则返回n。
func getDefaultIfZero(n int, d int) int {
	if n <= 0 {
		return d
	}
	return n
}

func setPool(db *gorm.DB) {
	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxIdleConns(getDefaultIfZero(dateBaseConfig.Pool.MaxIdleConns, 5))
	sqlDB.SetMaxOpenConns(getDefaultIfZero(dateBaseConfig.Pool.MaxOpenConns, 10))
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(30 * time.Minute)
}

// CustomizeExternalDB 支持外部系统自己定义rdb，然后赋值
func CustomizeExternalDB(rdbInput, wdbInput *gorm.DB) {
	rdb = rdbInput
	wdb = wdbInput
}

func GetSqlxConnection(dbType ...DBType) *sqlx.DB {
	db, _ := GetConnection(dbType...).DB()
	mysqlDB := sqlx.NewDb(db, "mysql")
	return mysqlDB
}
