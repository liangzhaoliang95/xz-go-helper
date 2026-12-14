package webSDK

import (
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/httpClient"
	"github.com/liangzhaoliang95/xz-go-helper/support/json_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"net/http"

	"github.com/go-resty/resty/v2"
)

const (
	CodeInternalServerError = "Internal Server Error"
	CodeBadRequest          = "Bad Request"
	CodeNotAuthorized       = "Not Authorized"
	CodeNotFound            = "Not Found"
	CodeUnknown             = "Unknown Error"
	CodeRateLimit           = "Rate Limit" // 限流
	TypeError               = "error"
)

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"status"`
	Type    string `json:"type"`
}

func (e *ErrorResponse) Error() string {
	return json_util.Prettify(e)
}

// Rest
/*
infi-websdk-api
survey-service
上述服务专用request client
*/
func Rest[T any](
	url string,
	method string,
	query httpClient.QueryParams,
	bodyParams httpClient.BodyParams,
	httpUtilConfig httpClient.HttpUtilConfig,
) (*T, *ErrorResponse) {
	reqClient, reqId := httpClient.ConstructRequest(url, query, bodyParams, &httpUtilConfig)

	var resp *resty.Response
	var err error
	switch method {
	case http.MethodGet:
		resp, err = reqClient.Get(url)
	case http.MethodPost:
		resp, err = reqClient.Post(url)
	case http.MethodPut:
		resp, err = reqClient.Put(url)
	case http.MethodDelete:
		resp, err = reqClient.Delete(url)
	default:
		break
	}
	if err != nil {
		errMsg := fmt.Sprintf("reqId:%s,url:%s,ResponseError:%s", reqId, url, err.Error())
		logger.Error(errMsg)
		return nil, &ErrorResponse{
			Code:    CodeInternalServerError,
			Status:  http.StatusInternalServerError,
			Message: errMsg, Type: TypeError}
	}

	if resp == nil {
		errMsg := fmt.Sprintf("reqId:%s,url:%s,Response nil", reqId, url)
		logger.Error(errMsg)
		return nil, &ErrorResponse{
			Code:    CodeInternalServerError,
			Status:  http.StatusInternalServerError,
			Message: errMsg, Type: TypeError}
	}

	// infi-websdk-api响应头带header X-Request-Id
	resId := resp.Header().Get("X-Request-Id")

	if resp.StatusCode() != http.StatusOK {
		var errResp ErrorResponse
		err = json_util.JsonUnmarshal(resp.Body(), &errResp)
		if err != nil {
			errMsg := fmt.Sprintf("reqId:%s,reqId:%s,url:%s,response:%s,json unmarshal error:%s",
				reqId, reqId, url, string(resp.Body()), err.Error())
			logger.Error(errMsg)
			return nil, &ErrorResponse{
				Code:    CodeInternalServerError,
				Status:  resp.StatusCode(),
				Message: errMsg, Type: TypeError,
			}
		}
		logger.Warn("reqId:%s,resId:%s,url:%s,err:%v", reqId, resId, url, errResp)
		return nil, &errResp
	}

	logger.Info(
		"reqId:%s,resId:%s,url:%s,ResponseData:%s",
		reqId,
		resId,
		url,
		string(resp.Body()),
	)

	// 对body进行解析
	var response T
	err = json_util.JsonUnmarshal(resp.Body(), &response)
	if err != nil {
		errMsg := fmt.Sprintf(
			"reqId:%s,resId:%s,jsonUnmarshalError:%s",
			reqId,
			resId,
			err.Error(),
		)
		logger.Warn(errMsg)
		return nil, &ErrorResponse{
			Code:    CodeInternalServerError,
			Status:  http.StatusInternalServerError,
			Message: errMsg, Type: TypeError}
	}
	return &response, nil
}
