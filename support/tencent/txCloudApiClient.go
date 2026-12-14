/**
 * @author  zhaoliang.liang
 * @date  2024/9/5 下午3:31
 */

package tencent

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"strconv"
	"time"

	asr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/asr/v20190614"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/regions"
)

type TxCloudApiClient struct {
	client *asr.Client
}

var txCloudApiClient *TxCloudApiClient

func GetTxCloudApiClient(cfg *TencentNls) *TxCloudApiClient {
	if txCloudApiClient == nil {
		initTxCloudApiClient(cfg)
	}
	return txCloudApiClient
}

func initTxCloudApiClient(cfg *TencentNls) {
	txCloudApiClient = &TxCloudApiClient{}

	credential := common.NewCredential(
		cfg.SecretId,
		cfg.SecretKey,
	)
	client, err := asr.NewClient(credential, regions.Guangzhou, profile.NewClientProfile())
	if err != nil {
		logger.Error("init tencent audio client error: %s", err)
		panic(err)
	}
	txCloudApiClient.client = client
}

func (_this *TxCloudApiClient) SendAudio2TextRequest(
	audioUrl string,
) (string, error) {
	logger.Debug("audio ossPath: %s", audioUrl)
	request := asr.NewCreateRecTaskRequest()
	request.SetContentType("application/json")
	request.SetHttpMethod("POST")

	// 1：单声道（16k音频仅支持单声道，请勿设置为双声道）；
	var channelNum uint64 = 1
	request.ChannelNum = &channelNum

	// • **16k_zh_large：**普方英大模型引擎【大模型版】。当前模型同时支持中文、英文、[多种中文方言](https://cloud.tencent.com/document/product/1093/35682)等语言的识别，模型参数量极大，语言模型性能增强，针对噪声大、回音大、人声小、人声远等低质量音频的识别准确率极大提升，[点击这里](https://console.cloud.tencent.com/asr/demonstrate) 对比中文普通话常规版本与普方英大模型版本的识别效果；
	engineModelType := "16k_zh_large"
	request.EngineModelType = &engineModelType

	// 0：音频URL；
	var sourceType uint64
	request.SourceType = &sourceType

	// 1：基础识别结果之上，增加词粒度的[详细识别结果](https://cloud.tencent.com/document/api/1093/37824#SentenceDetail)（包含词级别时间戳、语速值，**不含标点**）；
	var resTextFormat uint64 = 1
	request.ResTextFormat = &resTextFormat

	// 语气词过滤（目前支持中文普通话引擎）
	// 0：不过滤语气词；
	// 1：过滤部分语气词；
	// 2：严格过滤语气词；
	// 默认值为 0
	var filterModal int64 = 1
	request.FilterModal = &filterModal

	// 脏词过滤（目前支持中文普通话引擎）
	// 0：不过滤脏词；
	// 1：过滤脏词；
	// 2：将脏词替换为 * ；
	var filterDirty int64 = 1
	request.FilterDirty = &filterDirty

	// 音频URL的地址（需要公网环境浏览器可下载）
	request.Url = &audioUrl

	request.SetHeader(map[string]string{
		"X-TC-TraceId": "ffe0c072-8a5d-4e17-8887-a8a60252abc1",
	})

	request.WithApiInfo("asr", "2019-06-14", "CreateRecTask")
	taskId := ""
	// 重试3次
	for i := 0; i < 3; i++ {
		response, err := _this.client.CreateRecTask(request)

		if err != nil {
			logger.Error("send audio to text request error: %s", err)
			time.Sleep(1 * time.Second)
			continue
		}

		logger.Info("get tencent result : %s", response.ToJsonString())
		taskId = strconv.Itoa(int(*response.Response.Data.TaskId))
		break
	}
	return taskId, nil
}

func (_this *TxCloudApiClient) GetAudio2TextTaskStatus(
	taskIdStr string,
) (*asr.TaskStatus, error) {
	request := asr.NewDescribeTaskStatusRequest()
	request.SetContentType("application/json")
	request.SetHttpMethod("POST")
	request.WithApiInfo("asr", "2019-06-14", "DescribeTaskStatus")

	taskId, err := strconv.ParseUint(taskIdStr, 10, 64)
	if err != nil {
		fmt.Println(err.Error())
	}

	request.TaskId = &taskId

	response, err := _this.client.DescribeTaskStatus(request)
	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}

	logger.Info("get tencent result : %s", response.ToJsonString())

	switch *response.Response.Data.Status {
	case 0, 1:
		return nil, nil
	case 3:
		return nil, errors.New(*response.Response.Data.ErrorMsg)
	default:
		return response.Response.Data, nil
	}
}

func (_this *TxCloudApiClient) GetAudio2TextResult(taskIdStr string) (string, error) {
	request := asr.NewDescribeTaskStatusRequest()
	request.SetContentType("application/json")
	request.SetHttpMethod("POST")
	request.WithApiInfo("asr", "2019-06-14", "DescribeTaskStatus")

	taskId, err := strconv.ParseUint(taskIdStr, 10, 64)
	if err != nil {
		fmt.Println(err.Error())
	}

	request.TaskId = &taskId

	response, err := _this.client.DescribeTaskStatus(request)
	if err != nil {
		fmt.Println(err.Error())
		return "", err
	}

	logger.Info("get tencent result : %s", response.ToJsonString())

	switch *response.Response.Data.Status {
	case 0, 1:
		return "", nil
	case 3:
		return "", errors.New(*response.Response.Data.ErrorMsg)
	default:
		resBytes, err := json.Marshal(response.Response.Data.ResultDetail)
		if err != nil {
			return "", fmt.Errorf("marshal ResultDetail failed: %w", err)
		}
		return string(resBytes), nil
	}
}
