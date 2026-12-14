package inner

import (
	"github.com/liangzhaoliang95/xz-go-helper/support/httpClient"
	"github.com/liangzhaoliang95/xz-go-helper/support/json_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	"github.com/go-resty/resty/v2"
)

// Post
/*
infi、rk内部调用request client，因为返回体一致
*/
func Post[T any](
	url string,
	query httpClient.QueryParams,
	bodyParams httpClient.BodyParams,
	httpUtilConfig *httpClient.HttpUtilConfig,
) *httpClient.HttpResponse[T] {
	request, reqId := httpClient.ConstructRequest(url, query, bodyParams, httpUtilConfig)
	resp, err := request.Post(url)

	return handleResponse[T](resp, err, reqId, url)
}

// Get
/*
infi、rk内部调用request client，因为返回体一致
*/
func Get[T any](
	url string,
	query httpClient.QueryParams,
	bodyParams httpClient.BodyParams,
	httpUtilConfig *httpClient.HttpUtilConfig,
) *httpClient.HttpResponse[T] {
	request, reqId := httpClient.ConstructRequest(url, query, bodyParams, httpUtilConfig)
	resp, err := request.Get(url)

	return handleResponse[T](resp, err, reqId, url)
}

// handleResponse 返回统一处理
func handleResponse[T any](
	resp *resty.Response,
	err error,
	curReqId, url string,
) *httpClient.HttpResponse[T] {
	if err != nil {
		logger.Error("curReqId:%s,url:%s,response err:%s", curReqId, url, err.Error())
		return nil
	}

	if resp == nil {
		logger.Error("curReqId:%s,url:%s,response nil", curReqId, url)
		return nil
	}

	// unmarshal resp
	var response httpClient.HttpResponse[T]
	err = json_util.JsonUnmarshal(resp.Body(), &response)
	if err != nil {
		logger.Error("curReqId:%s,url:%s,response:%s,json unmarshal error:%s",
			curReqId, url, string(resp.Body()), err.Error())
		return nil
	}

	// check resp
	if response.Code != httpClient.CodeOK {
		logger.Warn("curReqId:%s,url:%s,response err:%s", curReqId, url, string(resp.Body()))
	} else {
		logger.Info("curReqId:%s,url:%s,response success:%s", curReqId, url, string(resp.Body()))
	}
	return &response
}
