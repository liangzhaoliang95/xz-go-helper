package sony_flake_util

import (
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"github.com/liangzhaoliang95/xz-go-helper/support/time_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/util"
	"github.com/liangzhaoliang95/xz-go-helper/support/util/retry"
	"runtime/debug"
	"time"

	"gorm.io/gorm"
)

const heartInternal = 5 * time.Minute
const maxApplyCountOLD = 1024
const maxApplyCount = 256

var workId uint16

var localRecord *TblSonyService

var getDbFunc func() *gorm.DB

// RegisterWithProvider 初始化云厂商 + 注册雪花id 服务
func RegisterWithProvider(provider, svcName string, getDb func() *gorm.DB) {
	Register(provider, svcName, getDb)
}

func Register(provider, svcName string, getDb func() *gorm.DB) {
	initTable(getDb)
	initProvider(provider)
	registerWoker(getCloudId(), svcName, getDb)
}

// register cloudId 占高两位0,1,2,3,
// 低10位可分配
// workId 总共12bit
func registerWoker(cloudId int, svcName string, getDb func() *gorm.DB) {
	if cloudId < 0 || cloudId > 3 {
		logger.Error("cloudId:%d is invalid", cloudId)
		panic("cloudId is invalid")
	}
	getDbFunc = getDb
	retryCreateRecord(cloudId, svcName)
	go monitorHeart()
}

func recordIsExpire(record *TblSonyService) bool {
	return time_util.NowMs()-record.HeartTime > 3*heartInternal.Milliseconds()
}

func monitorHeart() {
	defer func() {
		if err := recover(); err != nil {
			logger.Error("monitorHeart panic as: %v\n%s", err, debug.Stack())
		}
	}()
	ticker := time.NewTicker(heartInternal)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			sendRecordHeartbeat()
		}
	}
}

func sendRecordHeartbeat() {
	db := getDbFunc()
	record, err := getRecordByWorkId(db, int(workId))
	if err != nil {
		logger.Error("getRecordByWorkId error:%v", err)
		return
	}
	// 记录被别的service删掉了
	if record == nil || record.ID != localRecord.ID || recordIsExpire(record) {
		retryCreateRecord(localRecord.CloudId, localRecord.SvcName)
	} else {
		// 更新心跳
		localRecord.HeartTime = time_util.NowMs()
		if err := updateRecordHeart(db, record.WorkId, localRecord.HeartTime); err != nil {
			logger.Error("updateRecordHeart error:%v", err)
			return
		}
	}
}

func creatRecordForMode(cloudId int, svcName string) error {
	db := getDbFunc()
	// 兼容新老2个情况 后面做统一切换
	cid := uint16(cloudId) << 8

	startNum := util.RandomNum(0, maxApplyCount)
	records, err := getRecordByCloudId(db, cloudId)
	if err != nil {
		return fmt.Errorf("getRecordByWorkId failed err:%v", err)
	}
	recordsMap := records2Map(records)
	for i := 0; i <= maxApplyCount; i++ {
		if i == maxApplyCount {
			return fmt.Errorf("try maxApplyCount:%d, but no workId to use", maxApplyCount)
		}
		currNum := (startNum + i) % maxApplyCount
		wId := cid | uint16(currNum)
		record := recordsMap[int(wId)]

		if record != nil {
			// workId 被占用
			if !recordIsExpire(record) {
				continue
			}
			// 过期的workId删除
			err = deleteRecord(db, record.ID)
			if err != nil {
				return fmt.Errorf("deleteRecord error:%v", err)
			}
		}
		// 创建记录
		entity := buildRecord(int(wId), cloudId, svcName)
		if err := saveRecord(db, entity); err != nil {
			return fmt.Errorf("saveRecord error:%v", err)
		}
		workId = wId
		initShortSnowFlake()
		logger.Info("register workId:%d, cloudId:%d, svcName:%s", workId, cloudId, svcName)
		localRecord = entity
		return nil
	}
	return nil
}

func retryCreateRecord(cloudId int, svcName string) {
	retry.TickDo(func() bool {
		if err := creatRecordForMode(cloudId, svcName); err != nil {
			logger.Error("creatRecordForMode_RECOMMEND failed as err:%v", err)
			return false
		}
		return true
	}, 1)

}

func records2Map(records []TblSonyService) map[int]*TblSonyService {
	m := make(map[int]*TblSonyService, len(records))
	for i, v := range records {
		m[v.WorkId] = &records[i]
	}
	return m
}
