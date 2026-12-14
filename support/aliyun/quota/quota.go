// This file is auto-generated, don't edit it. Thanks.
package aliyun_quota

import (
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	quotas20200510 "github.com/alibabacloud-go/quotas-20200510/v2/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
)

var AliQuotaHelper *AliQuota

func createAliQuotaClient(
	accessKeyId *string,
	accessKeySecret *string,
) (_result *quotas20200510.Client, _err error) {
	_result = &quotas20200510.Client{}
	_result, _err = quotas20200510.NewClient(&openapi.Config{
		AccessKeyId:     accessKeyId,
		AccessKeySecret: accessKeySecret,
		Endpoint:        tea.String("quotas.aliyuncs.com"),
	})
	return _result, _err
}

type AliQuota struct {
	client *quotas20200510.Client
	cfg    *AliQuotaConfig
}

const (
	AliProductCode_EIP = "eip"
)

func (_this *AliQuota) GetEipQuota() (*quotas20200510.GetProductQuotaResponseBodyQuota, error) {
	describeLiveStreamStateRequest := &quotas20200510.GetProductQuotaRequest{}
	describeLiveStreamStateRequest.ProductCode = tea.String(AliProductCode_EIP)
	describeLiveStreamStateRequest.QuotaActionCode = tea.String(
		_this.cfg.EipQuotaActionCode,
	)
	logger.Info("GetProductQuota request: %s", describeLiveStreamStateRequest)
	runtime := &util.RuntimeOptions{}
	response, _err := _this.client.GetProductQuotaWithOptions(
		describeLiveStreamStateRequest,
		runtime,
	)
	if _err != nil {
		return nil, _err
	}
	logger.Info("GetProductQuota response: %s", tea.Prettify(response))
	return response.Body.Quota, nil
}

func (_this *AliQuota) GetProductQuota(
	productCode string,
	quotaActionCode string,
) (*quotas20200510.GetProductQuotaResponseBodyQuota, error) {
	describeLiveStreamStateRequest := &quotas20200510.GetProductQuotaRequest{}
	describeLiveStreamStateRequest.ProductCode = tea.String(productCode)
	describeLiveStreamStateRequest.QuotaActionCode = tea.String(quotaActionCode)
	logger.Info("GetProductQuota request: %s", describeLiveStreamStateRequest)
	runtime := &util.RuntimeOptions{}
	response, _err := _this.client.GetProductQuotaWithOptions(
		describeLiveStreamStateRequest,
		runtime,
	)
	if _err != nil {
		return nil, _err
	}
	logger.Info("GetProductQuota response: %s", tea.Prettify(response))
	return response.Body.Quota, nil
}

func InitAliQuotaHelper(cfg *AliQuotaConfig) {
	liveConfig := cfg
	client, err := createAliQuotaClient(&liveConfig.AccessKeyId, &liveConfig.AccessKeySecret)
	if err != nil {
		panic(err)
	}
	AliQuotaHelper = &AliQuota{
		client: client,
		cfg:    cfg,
	}
}

func GetAliQuotaHelper() *AliQuota {
	if AliQuotaHelper == nil {
		panic("AliQuotaHelper is nil")
	}
	return AliQuotaHelper
}
