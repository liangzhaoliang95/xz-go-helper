/**
 * @author  zhaoliang.liang
 * @date  2026/7/17 15:43
 */

package database

import glog "gorm.io/gorm/logger"

type DataBaseConfig struct {
	Dialect      string        `json:"dialect"`
	Host         string        `json:"host"`
	Port         string        `json:"port"`
	User         string        `json:"user"`
	Password     string        `json:"password"`
	DbName       string        `json:"db"`
	Pool         MysqlPool     `json:"pool"`         // 当前环境命名空间
	GormLogLevel glog.LogLevel `json:"gormLogLevel"` // gorm日志级别 1静默 4info
}

type MysqlPool struct {
	MaxIdleConns int `json:"maxIdleConns"`
	MaxOpenConns int `json:"maxOpenConns"`
}
