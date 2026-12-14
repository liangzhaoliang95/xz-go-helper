/**
 * @author  zhaoliang.liang
 * @date  2026/7/8 17:32
 */

package app

import (
	"strings"

	"github.com/liangzhaoliang95/xz-go-helper/support/json_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	"github.com/gin-gonic/gin"
)

const (
	CloudAliyun = "ALIYUN"
	CloudEcloud = "ECLOUD"
	CloudEnvKey = "GIN_RONGKE_CLOUD"
)

type HttpResponse struct {
	Code         CODE   `json:"code"`
	ReqId        string `json:"reqId"`
	ReqTime      int64  `json:"reqTime"`
	Obj          any    `json:"obj,omitempty"`
	ErrMsg       string `json:"errMsg,omitempty"`
	ErrStack     any    `json:"errStack,omitempty"`
	ServiceCloud string `json:"serviceCloud,omitempty"`
}

func (r *HttpResponse) String() string {
	return json_util.Prettify(r)
}

func SetFail(c *gin.Context, err *HttpError) {
	c.Set(KCode, err.Code())
	c.Set(KErrMsg, err.Error())
	c.Set(KObj, err.ErrObj())
}

func SetOk(c *gin.Context, obj any) {
	c.Set(KCode, Ok)
	if obj != nil {
		c.Set(KObj, obj)
	}
}

func SetHtml(c *gin.Context, format string, values ...any) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	// 禁用缓存
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, proxy-revalidate, max-age=0")
	c.String(200, format, values...)
	c.Abort()
}

func SetManual(c *gin.Context, header map[string]string, format string, values ...any) {
	for k, v := range header {
		c.Header(k, v)
	}
	// 禁用缓存
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, proxy-revalidate, max-age=0")
	c.String(200, format, values...)
	c.Abort()
}

// 获取当前域名对应的云环境
func GetCloudEnv(c *gin.Context) string {
	if c == nil {
		logger.Error("GetCloudEnv c is nil, as it should not occur, please check !")
		return CloudAliyun
	}
	// 根据域名判断
	// 域名中含ecloud的就是移动云 其余都为阿里云
	if c.Request != nil {
		host := c.Request.Host
		if strings.Contains(host, "ecloud") {
			return CloudEcloud
		}
		return CloudAliyun
	}

	if value, ok := c.Get(CloudEnvKey); ok {
		if cloud, ok := value.(string); ok {
			return cloud
		}
	}
	logger.Error("GetCloudEnv failed, as it should not occur, please check !")
	return CloudAliyun
}

// GetCloudEnvFromHeader 从header中获取当前域名对应的云环境
func GetCloudEnvFromHeader(c *gin.Context) string {
	// 根据header头中的cloud_env判断,
	// cloud-env字段取自前端env.js中的platform字段
	env := GetHeaderAttr(c, "cloud-env")
	envLower := strings.ToLower(env)
	switch envLower {
	case "ecloud":
		return CloudEcloud
	default:
		// 默认为阿里云
		return CloudAliyun
	}
}

// 标准化Header键格式的版本
func GetHeaderAttr(c *gin.Context, key string) string {
	if c == nil || c.Request == nil || c.Request.Header == nil {
		return ""
	}
	// 自动转换Header键格式
	return c.Request.Header.Get(key)
}
