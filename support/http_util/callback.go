/**
 * @author  zhaoliang.liang
 * @date  2025/4/28 14:29
 */

package http_util

import (
	"github.com/liangzhaoliang95/xz-go-helper/support/httpClient"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"time"
)

type HttpParamsInterface interface {
	String() string
}

const maxRetryNum = 3

// 通用回调重试
func CommonCallbackRetry[P, R HttpParamsInterface](tryNum int64, callbackUrl string, params P) {
	if callbackUrl == "" {
		logger.Warn("callbackRetry callbackUrl is empty")
		return
	}
	if tryNum > maxRetryNum {
		logger.Warn("callbackRetry maxNum is %s,so return", maxRetryNum)
		return
	}
	res := CommonCallback[P, R](callbackUrl, params)
	if res == nil {
		logger.Warn("callbackRetry fail %s", res)
		time.Sleep(time.Minute * 1)
		CommonCallbackRetry[P, R](tryNum+1, callbackUrl, params)
	} else {
		logger.Debug("callbackRetry success %s", res)
	}

}

// 通用回调函数封装
func CommonCallback[P, R HttpParamsInterface](callbackUrl string, params P) *R {
	logger.Debug("commonCallback url: %s, params: %s\n", callbackUrl, params)
	return httpClient.HttpPost[R](
		callbackUrl,
		nil,
		params,
	)
}
