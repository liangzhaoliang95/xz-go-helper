/**
 * @author  zhaoliang.liang
 * @date  2023/11/16 0016 9:54
 */

package sms_tool

import (
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dysmsapi20170525 "github.com/alibabacloud-go/dysmsapi-20170525/v3/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/pkg/errors"
)

var client *AliyunSmsClient

type AliyunSmsClient struct {
	instance *dysmsapi20170525.Client
	config   *AliyunSmsConfig
}

func InitAliyunSmsClient(
	cfg *AliyunSmsConfig,
) {
	openapiConfig := &openapi.Config{
		// 必填，您的 AccessKey ID
		AccessKeyId: tea.String(cfg.AccessKeyId),
		// 必填，您的 AccessKey Secret
		AccessKeySecret: tea.String(cfg.AccessKeySecret),
	}
	// 访问的域名
	openapiConfig.Endpoint = tea.String("dysmsapi.aliyuncs.com")
	openapiConfig.Protocol = tea.String("HTTP")
	_result, _err := dysmsapi20170525.NewClient(openapiConfig)
	if _err != nil {
		panic(_err)
	}
	client = &AliyunSmsClient{instance: _result, config: cfg}
}

func GetAliyunSmsClient() *AliyunSmsClient {
	if client == nil {
		panic("AliyunSmsClient is not initialized")
	}
	return client
}

func (_this AliyunSmsClient) SendSms(signName, phoneNumber string, code string) (err error) {
	// 工程代码泄露可能会导致AccessKey泄露，并威胁账号下所有资源的安全性。以下代码示例仅供参考，建议使用更安全的 STS 方式，更多鉴权访问方式请参见：https://help.aliyun.com/document_detail/378661.html

	logger.Info(
		"signName: %s phoneNumber: %s code: %s templateCode: %s",
		signName,
		phoneNumber,
		code,
		_this.config.TemplateCode,
	)
	sendSmsRequest := &dysmsapi20170525.SendSmsRequest{
		PhoneNumbers:  tea.String(phoneNumber),
		SignName:      tea.String(signName),
		TemplateCode:  tea.String(_this.config.TemplateCode),
		TemplateParam: tea.String(fmt.Sprintf("{\"code\":\"%s\"}", code)),
	}
	runtime := &util.RuntimeOptions{
		IgnoreSSL: tea.Bool(true),
	}
	res, _err := _this.instance.SendSmsWithOptions(sendSmsRequest, runtime)
	if _err != nil {
		logger.Error("短信发送失败：%#v", _err)
		return _err
	}
	if *res.Body.Code != "OK" {
		logger.Error("短信发送失败：%#v", *res.Body.Message)
		return errors.New(*res.Body.Message)
	}
	logger.Info("短信发送成功：%#v", res)
	return nil
}

func (_this AliyunSmsClient) SendSmsMessage(
	signName, templateCode string,
	phoneNumber string,
	message string,
) (err error) {
	// 工程代码泄露可能会导致AccessKey泄露，并威胁账号下所有资源的安全性。以下代码示例仅供参考，建议使用更安全的 STS 方式，更多鉴权访问方式请参见：https://help.aliyun.com/document_detail/378661.html
	sendSmsRequest := &dysmsapi20170525.SendSmsRequest{
		PhoneNumbers:  tea.String(phoneNumber),
		SignName:      tea.String(signName),
		TemplateCode:  tea.String(templateCode),
		TemplateParam: tea.String(message),
	}
	runtime := &util.RuntimeOptions{
		IgnoreSSL: tea.Bool(true),
	}
	res, _err := _this.instance.SendSmsWithOptions(sendSmsRequest, runtime)
	if _err != nil {
		return _err
	}
	if *res.Body.Code != "OK" {
		return errors.New(*res.Body.Message)
	}
	return nil
}
