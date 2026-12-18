package app

import (
	"bytes"
	"crypto/hmac"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/liangzhaoliang95/xz-go-helper/support/http_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/sony_flake_util"

	"github.com/liangzhaoliang95/xz-go-helper/support/util"

	"github.com/gin-gonic/gin"
)

const (
	// maxBodySizeForLog 日志记录的最大 body 大小（64KB）
	maxBodySizeForLog = 512 * 1024
)

// Begin 初始化处理
// 1. 设置参数
// 2. 打印请求
func Begin(c *gin.Context) {
	setValue(c)
	logRequest(c)
}
func setValue(c *gin.Context) {
	c.Set(KReqTime, time.Now())
}

func logRequest(c *gin.Context) {
	name := c.Request.URL.String()
	method := c.Request.Method
	ip := http_util.RemoteIP(c.Request)
	params := parseRequestParams(c)
	log := GetLogger(c)
	traceId := GetTraceId(c.Request.Context())
	rkClient := c.Request.Header.Get("X-Rk-Client")
	c.Set(KTraceId, traceId)
	c.Set(KParams, params)
	log.Info(
		"[%s](%s)>>>>from:%s,rkClient:%s,params:%s",
		method,
		name,
		ip,
		rkClient,
		params,
	)
}

// parseRequestParams 解析请求参数，支持查询参数、JSON body、form-data 等
// 优化：减少 JSON 序列化次数，直接构建字符串
func parseRequestParams(c *gin.Context) string {
	var parts []string

	// 1. 解析查询参数（适用于 GET 请求和所有请求的 URL 参数）
	queryParams := c.Request.URL.Query()
	if len(queryParams) > 0 {
		queryStr := buildQueryString(queryParams)
		if queryStr != "" {
			parts = append(parts, fmt.Sprintf(`"query":%s`, queryStr))
		}
	}

	// 2. 解析请求体（适用于 POST、PUT、PATCH 等）
	bodyStr := parseRequestBody(c)
	if bodyStr != "" {
		parts = append(parts, fmt.Sprintf(`"body":%s`, bodyStr))
	}

	// 3. 如果没有参数，返回空对象
	if len(parts) == 0 {
		return "{}"
	}

	// 4. 直接拼接 JSON，避免额外的序列化
	return "{" + strings.Join(parts, ",") + "}"
}

// buildQueryString 构建查询参数的 JSON 字符串，避免 map 序列化
func buildQueryString(queryParams url.Values) string {
	if len(queryParams) == 0 {
		return ""
	}
	var parts []string
	for key, values := range queryParams {
		if len(values) > 0 {
			// 对 key 和 value 进行 JSON 转义
			keyEscaped := escapeJSONString(key)
			valEscaped := escapeJSONString(values[0])
			parts = append(parts, fmt.Sprintf(`%s:%s`, keyEscaped, valEscaped))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// escapeJSONString 转义字符串为 JSON 格式
func escapeJSONString(s string) string {
	// 使用 json.Marshal 来转义，但只转义字符串部分
	b, _ := json.Marshal(s)
	return string(b)
}

// parseRequestBody 解析请求体，支持 JSON 和 form-data
// 优化：限制大小，JSON 直接使用原始字符串（如果有效）
func parseRequestBody(c *gin.Context) string {
	// 对于 GET 请求或没有 body 的请求，直接返回
	if c.Request.Method == http.MethodGet || c.Request.ContentLength == 0 {
		return ""
	}

	contentType := c.Request.Header.Get("Content-Type")

	// 读取原始 body，限制大小
	body, err := c.GetRawData()
	if err != nil || len(body) == 0 {
		return ""
	}

	// 恢复 body，以便后续处理
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

	// 限制 body 大小，避免大文件影响性能
	bodySize := len(body)
	if bodySize > maxBodySizeForLog {
		body = body[:maxBodySizeForLog]
	}

	// 根据 Content-Type 处理
	if strings.Contains(contentType, "application/json") {
		return parseJSONBody(body, bodySize)
	} else if strings.Contains(contentType, "application/x-www-form-urlencoded") {
		return parseFormBody(body)
	} else if strings.Contains(contentType, "multipart/form-data") {
		// multipart 数据通常较大，只记录简要信息
		return fmt.Sprintf(`{"type":"multipart","size":%d}`, bodySize)
	}

	// 其他类型，尝试作为 JSON 解析，失败则返回原始字符串（截断）
	return parseRawBody(body)
}

// parseJSONBody 解析 JSON 格式的请求体
// 优化：如果 JSON 格式正确，直接使用原始字符串，避免解析再序列化
func parseJSONBody(body []byte, originalSize int) string {
	if len(body) == 0 {
		return "{}"
	}

	// 如果被截断了，需要特殊处理
	truncated := originalSize > maxBodySizeForLog
	if truncated {
		// 截断的 JSON 可能不完整，包装成对象并标记
		bodyEscaped := escapeJSONString(string(body))
		return fmt.Sprintf(`{"_truncated":true,"size":%d,"data":%s}`, originalSize, bodyEscaped)
	}

	// 验证是否是有效的 JSON
	if !json.Valid(body) {
		// 不是有效 JSON，返回转义后的字符串
		return escapeJSONString(string(body))
	}

	// 是有效的 JSON，直接使用原始字符串，避免解析再序列化
	return string(body)
}

// parseFormBody 解析 form-urlencoded 格式的请求体
// 优化：直接构建 JSON 字符串，避免 map 序列化
func parseFormBody(body []byte) string {
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return "{}"
	}
	if len(values) == 0 {
		return "{}"
	}

	var parts []string
	for key, val := range values {
		if len(val) > 0 {
			keyEscaped := escapeJSONString(key)
			valEscaped := escapeJSONString(val[0])
			parts = append(parts, fmt.Sprintf(`%s:%s`, keyEscaped, valEscaped))
		}
	}
	if len(parts) == 0 {
		return "{}"
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// parseRawBody 解析原始 body（非 JSON、非 form）
func parseRawBody(body []byte) string {
	// 尝试作为 JSON 解析
	if json.Valid(body) {
		return string(body)
	}

	// 不是 JSON，返回转义后的字符串（限制长度）
	bodyStr := string(body)
	if len(bodyStr) > 1024 {
		bodyStr = bodyStr[:1024] + "..."
	}
	return escapeJSONString(bodyStr)
}

// ResponseFormatter 自定义正常响应和异常响应的 JSON 结构。
type ResponseFormatter func(*HttpResponse) any

const formatterKey = "xz-go-helper.responseFormatter"

// WithResponseFormatter 为当前路由组指定响应格式。未设置时使用 HttpResponse。
func WithResponseFormatter(format ResponseFormatter) gin.HandlerFunc {
	return func(c *gin.Context) { c.Set(formatterKey, format) }
}

func formatResponse(c *gin.Context, response *HttpResponse) any {
	if v, ok := c.Get(formatterKey); ok {
		if format, ok := v.(ResponseFormatter); ok && format != nil {
			return format(response)
		}
	}
	return response
}

func responseHandled(c *gin.Context) bool {
	return c.Writer.Written() || strings.EqualFold(c.GetHeader("Upgrade"), "websocket")
}

// EndJSON 结束时处理
func EndJSON(c *gin.Context) {
	c.Next()
	method := c.Request.Method
	reqTime := c.GetTime(KReqTime)
	name := c.Request.URL.String()
	// 如果请求中断了，不打印日志
	if c.IsAborted() || responseHandled(c) {
		return
	}

	response := BuildResponse(c)
	c.JSON(http.StatusOK, formatResponse(c, response))
	GetLogger(c).Info(
		"[%s](%s)<<<<ResponseData:%s,duration:%s",
		method,
		name,
		response,
		time.Since(reqTime),
	)
}

func BuildResponse(c *gin.Context) *HttpResponse {
	reqTime := c.GetTime(KReqTime)
	res := &HttpResponse{
		ReqId:        GetTraceId(c.Request.Context()),
		ReqTime:      reqTime.UnixNano() / 1e6,
		ServiceCloud: sony_flake_util.GetProvider(),
	}
	code, exists := c.Get(KCode)
	if !exists {
		res.ReqId = GetTraceId(c.Request.Context())
		res.Code = ErrInner
		res.ErrMsg = "server inner error"
		return res
	}
	res.Code = code.(CODE)
	res.Obj, _ = c.Get(KObj)
	if res.Code != Ok {
		res.ErrMsg = c.GetString(KErrMsg)
	}
	return res
}

// CheckSign 校验过期时间和签名
func CheckSign(getAppKey func(string) string) func(c *gin.Context) {
	return func(c *gin.Context) {
		if err := checkSign(c.Request.URL.Query(), getAppKey); err != nil {
			GetLogger(c).Error("check signature failed: %s", err)
			SetFail(c, err)
			c.AbortWithStatusJSON(http.StatusOK, formatResponse(c, BuildResponse(c)))
		}
	}
}

func checkSign(query url.Values, getAppKey func(string) string) *HttpError {
	// 校验过期时间
	expire, err := strconv.ParseInt(query.Get("expire"), 10, 64)
	if err != nil {
		return HttpErrorTokenWrong
	}
	if time.Now().UnixNano()/1e6 > expire {
		return HttpErrorTokenExpired
	}
	// appKey
	if getAppKey == nil || query.Get("appId") == "" {
		return HttpErrorTokenWrong
	}
	signature, err := util.EncryptUrlValue(query, getAppKey(query.Get("appId")))
	querySignature := query.Get("signature")
	if err != nil || querySignature == "" || !hmac.Equal([]byte(signature), []byte(querySignature)) {
		return HttpErrorTokenWrong
	}
	return nil
}
