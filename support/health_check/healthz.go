package health_check

import (
	"context"
	"errors"
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/http_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/redis"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	HealthzPath = "/healthz"
)

var (
	ok = gin.H{
		"code":   0,
		"status": "UP",
	}

	failed = gin.H{
		"code":   1,
		"status": "DOWN",
	}

	errMysql = errors.New("failed to check database connection")
)

func Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, ok)
}

func HealthzWithObj(obj gin.H) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 创建新的 map 副本,避免并发写冲突
		result := make(gin.H, len(obj)+1)
		for k, v := range obj {
			result[k] = v
		}
		result["reqIp"] = http_util.RemoteIP(c.Request)
		c.JSON(http.StatusOK, gin.H{
			"code":   0,
			"status": "UP",
			"obj":    result,
		})
	}
}

func CheckRedis() gin.HandlerFunc {
	return func(c *gin.Context) {
		client, err := redis.GetRedisClient()
		if err != nil {
			c.Abort()
			fmt.Printf("redis health check error %s", err)
			c.JSON(http.StatusInternalServerError, failed)
			return
		}
		err = client.Ping(context.Background())
		if err != nil {
			c.Abort()
			fmt.Printf("redis health check error %s", err)
			c.JSON(http.StatusInternalServerError, failed)
			return
		}
		c.Next()
	}
}

func CheckMysql(db DBChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := db.Check()
		if err != nil {
			c.Abort()
			c.JSON(http.StatusInternalServerError, failed)
			return
		}
		c.Next()
	}
}

type DBChecker interface {
	Check() error
}

type SqlxDBChecker struct {
	db *sqlx.DB
}

func NewSqlxDBChecker(db *sqlx.DB) *SqlxDBChecker {
	return &SqlxDBChecker{
		db: db,
	}
}

func (s *SqlxDBChecker) Check() error {
	var res []int
	err := s.db.Select(&res, "select 1")
	if err != nil {
		return err
	}
	if res[0] != 1 {
		return errMysql
	}
	return nil
}

type GormDBChecker struct {
	db *gorm.DB
}

func NewGormDBChecker(db *gorm.DB) *GormDBChecker {
	db = db.Session(&gorm.Session{Logger: logger.Discard})
	return &GormDBChecker{
		db: db,
	}
}

func (g *GormDBChecker) Check() error {
	var res int
	err := g.db.Raw("select 1").Scan(&res).Error
	if err != nil {
		return err
	}
	if res != 1 {
		return errMysql
	}
	return nil
}
