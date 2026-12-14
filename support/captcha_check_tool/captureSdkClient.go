package captcha_check_tool

import (
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	captcha "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/captcha/v20190722"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
)

var tencentCaptchaClient *TencentCaptchaClient

type TencentCaptchaClient struct {
	instance *captcha.Client
	config   *TencentCaptchaConfig
}

func InitCaptureClient(cfg *TencentCaptchaConfig) {
	credential := common.NewCredential(
		cfg.SecretId,
		cfg.SecretKey,
	)
	// 实例化一个client选项，可选的，没有特殊需求可以跳过
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "captcha.tencentcloudapi.com"
	// 实例化要请求产品的client对象,clientProfile是可选的
	captureClient, err := captcha.NewClient(credential, "", cpf)
	if err != nil {
		panic(err)
	}
	tencentCaptchaClient = &TencentCaptchaClient{
		instance: captureClient,
		config:   cfg,
	}
}

func GetCaptureClient() *TencentCaptchaClient {
	if tencentCaptchaClient == nil {
		panic("capture client is nil, please init it")
	}
	return tencentCaptchaClient
}

func (_this TencentCaptchaClient) CheckCaptureTicket(
	ticket string,
	randstr string,
	userIp string,
) (bool, error) {
	request := captcha.NewDescribeCaptchaResultRequest()
	request.CaptchaType = common.Uint64Ptr(9)
	request.Ticket = common.StringPtr(ticket)
	request.UserIp = common.StringPtr(userIp)
	request.Randstr = common.StringPtr(randstr)
	request.CaptchaAppId = common.Uint64Ptr(_this.config.CaptureAppId)
	request.AppSecretKey = common.StringPtr(_this.config.CaptureSecretKey)
	response, err := _this.instance.DescribeCaptchaResult(request)
	if err != nil {
		logger.Warn("check capture ticket fail: %s", err)
		return false, err
	}
	if *response.Response.CaptchaCode == 1 {
		return true, nil
	}
	logger.Warn(
		"check capture ticket Code: %s,Msg: %s",
		*response.Response.CaptchaCode,
		*response.Response.CaptchaMsg,
	)
	return false, nil
}

func (_this TencentCaptchaClient) GetInstance() *captcha.Client {
	return _this.instance
}
