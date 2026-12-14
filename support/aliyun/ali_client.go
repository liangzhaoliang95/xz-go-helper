package aliyun

import (
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	live20161101 "github.com/alibabacloud-go/live-20161101/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
)

var AliLiveHelper *AliLive

func createAliLiveClient(
	accessKeyId *string,
	accessKeySecret *string,
) (_result *live20161101.Client, _err error) {
	_result, _err = live20161101.NewClient(&openapi.Config{
		// 必填，您的 AccessKey ID
		AccessKeyId: accessKeyId,
		// 必填，您的 AccessKey Secret
		AccessKeySecret: accessKeySecret,
		Endpoint:        tea.String("live.aliyuncs.com"),
	})
	return _result, _err
}

type AliLive struct {
	client *live20161101.Client
	config AliLiveConfig
}

const (
	LiveStreamStateOnline    = "online"
	LiveStreamStateOffline   = "offline"
	LiveStreamStateForbidden = "forbidden"
)

func (_this *AliLive) DescribeLiveStreamState(streamName string) (string, error) {
	liveConfig := _this.config
	describeLiveStreamStateRequest := &live20161101.DescribeLiveStreamStateRequest{
		AppName:    &liveConfig.AppName,
		StreamName: &streamName,
		DomainName: &liveConfig.PushDomain,
	}
	logger.Info("DescribeLiveStreamState request: %s", describeLiveStreamStateRequest)
	runtime := &util.RuntimeOptions{}
	// 复制代码运行请自行打印 API 的返回值
	response, _err := _this.client.DescribeLiveStreamStateWithOptions(
		describeLiveStreamStateRequest,
		runtime,
	)
	if _err != nil {
		return "", _err
	}
	/*
		流状态。取值：
		online：推流中，表示正常推流中。
		offline：不在线（推流失败或者推流结束，具体状态根据推流回调返回，此API不细分）。
		forbidden：已禁推。
	*/
	logger.Info("DescribeLiveStreamStateWithOptions response: %s", response.Body)
	return *response.Body.StreamState, nil // online/offline
}

func (_this *AliLive) ForbidLiveStream(streamName string) (string, error) {
	liveConfig := _this.config
	forbidLiveStramRequest := &live20161101.ForbidLiveStreamRequest{
		AppName:        &liveConfig.AppName,
		StreamName:     &streamName,
		DomainName:     &liveConfig.PushDomain,
		LiveStreamType: tea.String("publisher"),
		Oneshot:        tea.String("no"),
	}
	runtime := &util.RuntimeOptions{}
	// 复制代码运行请自行打印 API 的返回值
	response, _err := _this.client.ForbidLiveStreamWithOptions(forbidLiveStramRequest, runtime)
	if _err != nil {
		return "", _err
	}
	logger.Info("ForbidLiveStream response: %s", response.Body)
	return "", nil
}

func InitAliLiveHelper(cfg AliLiveConfig) {
	liveConfig := cfg
	client, err := createAliLiveClient(&liveConfig.AccessKeyId, &liveConfig.AccessKeySecret)
	if err != nil {
		panic(err)
	}
	AliLiveHelper = &AliLive{
		client: client,
		config: cfg,
	}
}

func GetAliLiveHelper() *AliLive {
	return AliLiveHelper
}
