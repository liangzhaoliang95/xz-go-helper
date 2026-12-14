package sony_flake_util

import (
	"errors"
	"github.com/liangzhaoliang95/xz-go-helper/support/json_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/time_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/util"

	"gorm.io/gorm"
)

func (s *TblSonyService) String() string {
	return json_util.Prettify(s)
}

func buildRecord(workId, cloudId int, svcName string) *TblSonyService {
	return &TblSonyService{
		ID:        util.GenObjectId(),
		SvcName:   svcName,
		WorkId:    workId,
		CloudId:   cloudId,
		HeartTime: time_util.NowMs(),
	}
}

func getRecordByCloudId(db *gorm.DB, cloudId int) ([]TblSonyService, error) {
	var records []TblSonyService
	err := db.Table(tblSonyService).
		Where("cloudId", cloudId).
		Find(&records).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return records, err
}

func getRecordByWorkId(db *gorm.DB, workId int) (*TblSonyService, error) {
	var record TblSonyService
	err := db.Table(tblSonyService).
		Where("workId", workId).
		First(&record).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		} else {
			return nil, err
		}
	}
	return &record, err
}

func saveRecord(db *gorm.DB, record *TblSonyService) error {
	return db.Table(tblSonyService).Create(record).Error
}

func updateRecordHeart(db *gorm.DB, workId int, heartTime int64) error {
	return db.Table(tblSonyService).
		Where("workId", workId).
		Update("heartTime", heartTime).Error
}

func deleteRecord(db *gorm.DB, id string) error {
	return db.Table(tblSonyService).
		Where("id", id).
		Delete(nil).Error
}
