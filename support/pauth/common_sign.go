package pauth

import (
	"crypto/hmac"
	"crypto/sha1"
	"errors"
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type AppKeySignClient struct {
	appId   string //应用id
	signKey string //签名key

	logger *logger.Logger
}

// NowS 当前时间戳（秒）
func nowS() int64 {
	return time.Now().Unix()
}

// Encrypt
func (_this *AppKeySignClient) Encrypt(params map[string]string) (string, error) {
	if len(_this.signKey) == 0 {
		return "", fmt.Errorf("miss signKey")
	}
	keys := make([]string, 0, len(params))
	for k, _ := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	keyValues := []string{}
	for _, k := range keys {
		if k == "signature" || len(k) == 0 {
			continue
		}
		keyValues = append(keyValues, k+"="+params[k])
	}
	p := strings.Join(keyValues, "&")
	mac := hmac.New(sha1.New, []byte(_this.signKey))
	mac.Write([]byte(p))
	var signature = fmt.Sprintf("%X", mac.Sum(nil))
	return signature, nil
}

// CheckSign
func (_this *AppKeySignClient) CheckSign(urlParams url.Values) error {
	params := make(map[string]string)
	for k, v := range urlParams {
		params[k] = v[0]
	}
	//签名有效期
	validTime, _ := strconv.ParseInt(urlParams.Get("validTime"), 10, 64)
	//签名开始时间
	validBegin, _ := strconv.ParseInt(urlParams.Get("validBegin"), 10, 64)
	if (validBegin + validTime) < nowS() {
		return errors.New("签名过期")
	}
	sign := params["signature"]
	delete(params, "signature")
	signature, err := _this.Encrypt(params)
	if err != nil {
		return errors.New("签名失败")
	}
	if sign != signature {
		_this.logger.Error("sign:%s, signature:%s", sign, signature)
		return errors.New("签名失败")
	}
	return nil
}

func NewAppKeySignClient(appId, signKey string) *AppKeySignClient {
	return &AppKeySignClient{
		appId:   appId,
		signKey: signKey,
		logger:  logger.GetLogger(),
	}
}
