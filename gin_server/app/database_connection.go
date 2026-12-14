package app

import (
	"context"

	"github.com/liangzhaoliang95/xz-go-helper/support/database"
	"github.com/liangzhaoliang95/xz-go-helper/support/gin_extend/kratosmw"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetGormCtx(c *gin.Context) {
	// 1. 注入当前项目使用的contextDB
	c.Set(
		database.Context_DBW,
		database.GetConnection(database.DBType_WRITE).WithContext(c.Request.Context()),
	)
	// 2. 注入微服务阶段需要用的db标志
	ctx := kratosmw.AppendToClientContext(c.Request.Context(), kratosmw.Context_Kratos_DBW, "true")
	// 3. 将context塞入request中
	c.Request = c.Request.WithContext(ctx)
	c.Next()
}

// SetWriteDBCtx gin框架用于请求过程中,全程使用写db,不需要读写分离,只有立马写完又需要读的情况下使用
func SetWriteDBCtx() gin.HandlerFunc {
	return SetGormCtx
}

// SetWriteDBContext context注入
func SetWriteDBContext(c context.Context) context.Context {
	return context.WithValue(
		c,
		database.Context_DBW,
		database.GetConnection(database.DBType_WRITE).WithContext(c),
	)
}

func MustGetDbConnection(c *gin.Context, dbType ...database.DBType) *gorm.DB {
	if c == nil {
		return database.GetConnection(dbType...)
	}

	if c.Request == nil {
		return database.GetConnection(dbType...)
	}

	if len(dbType) != 0 {
		return database.GetConnection(dbType...).WithContext(c.Request.Context())
	}

	dbConnection, ok := c.Value(database.Context_DBW).(*gorm.DB)
	if !ok {
		return database.GetConnection(dbType...).WithContext(c.Request.Context())
	}
	return dbConnection
}

func MustGetDbConnectionFromCtx(ctx context.Context, dbType ...database.DBType) *gorm.DB {
	if ctx == nil {
		return database.GetConnection(dbType...)
	}
	return database.GetConnection(dbType...).WithContext(ctx)
}

func MustGetDbConnectionFromAny(c any, dbType ...database.DBType) *gorm.DB {
	if c == nil {
		return database.GetConnection(dbType...)
	}
	switch v := c.(type) {
	case *gin.Context:
		return MustGetDbConnection(v)
	case context.Context:
		return MustGetDbConnectionFromCtx(v)
	default:
		return database.GetConnection(dbType...)
	}
}
