package httpClient

import (
	"errors"
	"github.com/liangzhaoliang95/xz-go-helper/support/json_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	"github.com/go-resty/resty/v2"
)

func HttpPost[T any](url string, query QueryParams, bodyParams BodyParams) *T {
	reqClient, reqId := ConstructRequest(url, query, bodyParams, &HttpUtilConfig{})
	resp, err := reqClient.Post(url)
	return handleResp[T](resp, err, reqId, url)
}

func HttpPostWithHeader[T any](
	url string,
	query QueryParams,
	bodyParams BodyParams,
	header map[string]string,
) *T {
	reqClient, reqId := ConstructRequest(url, query, bodyParams, &HttpUtilConfig{
		Header: header,
	})
	resp, err := reqClient.Post(url)
	return handleResp[T](resp, err, reqId, url)
}

func HttpPostByFrom[T any](url string, params map[string]string) (*T, error) {
	reqClient, reqId := ConstructRequest(url, nil, params, &HttpUtilConfig{
		IsForm: true,
	})
	resp, err := reqClient.Post(url)
	if err != nil {
		logger.Warn("curReqId:%s,url:%s,response err:%s", reqId, url, err.Error())
		return nil, err
	}
	if resp == nil {
		logger.Warn("curReqId:%s,url:%s,response nil", reqId, url)
		return nil, err
	}
	logger.Debug("curReqId:%s,url:%s,response:%s", reqId, url, string(resp.Body()))

	// 判断是否请求失败
	switch resp.StatusCode() {
	case 200:
		// 对body进行解析
		var response T
		err = json_util.JsonUnmarshal(resp.Body(), &response)
		if err != nil {
			logger.Warn("curReqId:%s,url:%s,response:%s,json unmarshal error:%s",
				"", url, string(resp.Body()), err.Error())
			return nil, err
		}
		return &response, nil
	default:
		return nil, errors.New(string(resp.Body()))
	}
}

// HttpPostByFromV2 使用form-data方式发送POST请求（修复版本）
// 与 HttpPostByFrom 的区别：将 params 正确传入 FormData 而不是 BodyParams
func HttpPostByFromV2[T any](url string, params map[string]string) (*T, error) {
	reqClient, reqId := ConstructRequest(url, nil, nil, &HttpUtilConfig{
		IsForm:   true,
		FormData: params,
	})
	resp, err := reqClient.Post(url)
	if err != nil {
		logger.Warn("reqId:%s,url:%s,response err:%s", reqId, url, err.Error())
		return nil, err
	}
	if resp == nil {
		logger.Warn("reqId:%s,url:%s,response nil", reqId, url)
		return nil, err
	}
	logger.Debug("reqId:%s,url:%s,response:%s", reqId, url, string(resp.Body()))

	// 判断是否请求失败
	switch resp.StatusCode() {
	case 200:
		// 对body进行解析
		var response T
		err = json_util.JsonUnmarshal(resp.Body(), &response)
		if err != nil {
			logger.Warn("reqId:%s,url:%s,response:%s,json unmarshal error:%s",
				reqId, url, string(resp.Body()), err.Error())
			return nil, err
		}
		return &response, nil
	default:
		return nil, errors.New(string(resp.Body()))
	}
}

func HttpGet[T any](
	url string,
	query QueryParams,
) *T {
	reqClient, reqId := ConstructRequest(url, query, nil, &HttpUtilConfig{})
	resp, err := reqClient.Get(url)
	return handleResp[T](resp, err, reqId, reqClient.URL)
}

func HttpGetWithHeader[T any](url string, header map[string]string, query QueryParams) *T {
	reqClient, reqId := ConstructRequest(url, query, nil, &HttpUtilConfig{
		Header: header,
	})
	resp, err := reqClient.Get(url)
	return handleResp[T](resp, err, reqId, url)
}

func handleResp[T any](resp *resty.Response, err error, reqId, url string) *T {
	if err != nil {
		logger.Warn("reqId:%s,url:%s,response err:%s", reqId, url, err.Error())
		return nil
	}
	if resp == nil {
		logger.Warn("reqId:%s,url:%s,response nil", reqId, url)
		return nil
	}
	logger.Debug("reqId:%s,url:%s,response:%s", reqId, url, string(resp.Body()))
	// 对body进行解析
	var response T
	err = json_util.JsonUnmarshal(resp.Body(), &response)
	if err != nil {
		logger.Warn("reqId:%s,url:%s,response:%s,json unmarshal error:%s",
			reqId, url, string(resp.Body()), err.Error())
		return nil
	}
	return &response
}
