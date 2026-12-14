// This file is auto-generated, don't edit it. Thanks.
package aliyun

import (
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"time"

	live20161101 "github.com/alibabacloud-go/live-20161101/client"
)

// cancel_delay：重置断流延迟时间，完全停止录制。如果任务已停止，立即生成录制文件
func (_this *AliLive) CancelDelayRecord(streamName string) (string, error) {
	liveConfig := _this.config
	cmd := "cancel_delay"
	logger.Info("CancelDelayRecord streamName: %s", liveConfig.AppName+"/"+streamName)
	forbidLiveStreamRequest := &live20161101.RealTimeRecordCommandRequest{
		AppName:    &liveConfig.AppName,
		StreamName: &streamName,
		DomainName: &liveConfig.PullDomain,
		Command:    &cmd,
	}

	response, _err := _this.client.RealTimeRecordCommand(forbidLiveStreamRequest)
	if _err != nil {
		return "", _err
	}
	logger.Info("CancelDelayRecord response: %s", response.Body)
	return "", nil
}

// 查询直播流录制内容
func (_this *AliLive) DescribeLiveStreamRecordContent(
	streamName string,
	startTime, endTime int64,
) (*live20161101.DescribeLiveStreamRecordContentResponseBody, error) {
	// 时间戳转 2017-12-21T08:00:00Z
	startTimeStr := time.Unix(startTime/1000, 0).Format("2006-01-02T15:04:05Z")
	endTimeStr := time.Unix(endTime/1000, 0).Format("2006-01-02T15:04:05Z")
	liveConfig := _this.config
	params := &live20161101.DescribeLiveStreamRecordContentRequest{
		AppName:    &liveConfig.AppName,
		StreamName: &streamName,
		DomainName: &liveConfig.PullDomain,
		StartTime:  &startTimeStr,
		EndTime:    &endTimeStr,
	}

	response, _err := _this.client.DescribeLiveStreamRecordContent(params)
	if _err != nil {
		return nil, _err
	}
	logger.Info("DescribeLiveStreamRecordContent response: %s", response.Body)
	return response.Body, nil
}

func (_this *AliLive) StopLivePush(streamName string) (string, error) {
	_, err := _this.CancelDelayRecord(streamName)
	if err != nil {
		logger.Warn("CancelDelayRecord err: %s %s", streamName, err)
	}
	// time.Sleep(2 * time.Second)
	res, err := _this.ForbidLiveStream(streamName)
	if err != nil {
		logger.Warn("StopLivePush err: %s %s", streamName, err)
		return "", err
	}
	return res, nil
}
