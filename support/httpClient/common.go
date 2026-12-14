package httpClient

import (
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/json_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"github.com/liangzhaoliang95/xz-go-helper/support/util"
	"reflect"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	CodeOK = 0
)

type QueryParams map[string]string
type BodyParams any

type Response any

type HttpResponse[T any] struct {
	Code    int    `json:"code"`
	ReqId   string `json:"reqId"`
	ReqTime int64  `json:"reqTime"`
	Obj     T      `json:"obj"`
	ErrMsg  string `json:"errMsg,omitempty"`
}

type HttpUtilConfig struct {
	Timeout  int64
	Header   map[string]string
	IsForm   bool
	FormData map[string]string
	ReqId    string
}

// ConstructRequest 统一构造请求
func ConstructRequest(
	url string,
	query QueryParams,
	bodyParams BodyParams,
	httpUtilConfig *HttpUtilConfig,
) (*resty.Request, string) {
	client := resty.New()

	// form
	HandleFormData(client, httpUtilConfig)

	// set request timeout
	if httpUtilConfig != nil && httpUtilConfig.Timeout > 0 {
		client.SetTimeout(time.Duration(httpUtilConfig.Timeout) * time.Second)
	}

	reqClient := client.R()
	var reqId = GenRequestId()
	// set header
	if httpUtilConfig != nil {
		if httpUtilConfig.Header != nil {
			for k, v := range httpUtilConfig.Header {
				reqClient.SetHeader(k, v)
			}
		}
		if httpUtilConfig.ReqId != "" {
			reqClient.SetHeader("X-Request-Id", httpUtilConfig.ReqId)
			reqId = httpUtilConfig.ReqId
		}
		logger.Info("reqId:%s,url:%s,header:%s", reqId, url, json_util.Prettify(httpUtilConfig.Header))
	}

	// set query
	if query != nil {
		logger.Info("reqId:%s,url:%s,query:%s", reqId, url, json_util.Prettify(query))
		reqClient.SetQueryParams(query)
	}

	// set body
	if bodyParams != nil {
		logger.Info("reqId:%s,url:%s,BodyParams:%s", reqId, url,
			json_util.JsonMarshalWithDefaultValue(bodyParams, `{}`))
		reqClient.SetBody(bodyParams)
	}

	return reqClient, reqId
}

// HandleFormData 针对form表单处理
func HandleFormData(client *resty.Client, httpUtilConfig *HttpUtilConfig) {
	if httpUtilConfig != nil && httpUtilConfig.IsForm {
		client.SetHeader("Content-Type", "multipart/form-data;")
		client.SetFormData(httpUtilConfig.FormData)
	}
}

func GenRequestId() string {
	return util.GenObjectId()
}

func StructToQueryParams(s any) QueryParams {
	data := make(map[string]string)

	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i).Interface()

		// 忽略未导出的字段和非字符串类型的 tag
		if field.PkgPath != "" {
			continue
		}

		if field.Type.Kind() == reflect.Struct {
			// 递归处理嵌套的结构体
			for k, v := range StructToQueryParams(value) {
				data[k] = v
			}
			continue
		}

		tag := field.Tag.Get("json")
		if tag == "" {
			tag = field.Name
		}

		data[tag] = fmt.Sprintf("%v", value)
	}

	return data
}

func StructToQueryParamsSkipDefault(s any) QueryParams {
	data := make(map[string]string)

	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i).Interface()

		// 忽略未导出的字段和非字符串类型的 tag
		if field.PkgPath != "" {
			continue
		}

		if IsDefault(v.Field(i)) {
			continue
		}

		if field.Type.Kind() == reflect.Struct {
			// 递归处理嵌套的结构体
			for k, v := range StructToQueryParams(value) {
				data[k] = v
			}
			continue
		}

		tag := field.Tag.Get("json")
		if tag == "" {
			tag = field.Name
		}

		data[tag] = fmt.Sprintf("%v", value)
	}

	return data
}

func IsDefault(value reflect.Value) bool {
	// 获取字段的默认值
	defaultValue := reflect.Zero(value.Type()).Interface()

	// 判断字段的值是否等于默认值
	return reflect.DeepEqual(value.Interface(), defaultValue)
}
