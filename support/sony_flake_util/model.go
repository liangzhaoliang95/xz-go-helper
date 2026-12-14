/**
 * @author  zhaoliang.liang
 * @date  2026/7/21 19:18
 */

package sony_flake_util

import "gorm.io/gorm"

const tblSonyService = "tbl_sony_service"

type TblSonyService struct {
	ID        string `gorm:"column:id;primaryKey;autoIncrement:false;"`
	SvcName   string `gorm:"column:svcName"`
	WorkId    int    `gorm:"column:workId"`
	CloudId   int    `gorm:"column:cloudId"`
	HeartTime int64  `gorm:"column:heartTime"`
}

// TableName 设置表名
func (TblSonyService) TableName() string {
	return tblSonyService
}

func initTable(getDb func() *gorm.DB) {
	getDb().AutoMigrate(&TblSonyService{})
}
