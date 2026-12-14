package manager

// URLPath 文件路径映射表
type URLPath struct {
	ID         int64   `gorm:"primaryKey;autoIncrement:false;column:id" json:"-"`
	UniqueName string  `gorm:"column:unique_name"                       json:"uniqueName"`
	Name       string  `gorm:"column:name"                              json:"name"`
	Region     string  `gorm:"column:region"                            json:"region"`
	Bucket     string  `gorm:"column:bucket"                            json:"bucket"`
	Path       string  `gorm:"column:path"                              json:"path"`
	Provider   string  `gorm:"column:provider"                          json:"provider"`
	Host       *string `gorm:"column:host"                              json:"host"`     // cdn域名
	Note       *string `gorm:"column:note"                              json:"note"`     // 备注
	IsActive   int     `gorm:"column:is_active"                         json:"isActive"` // 状态 1启用 0禁用
}

// TableName get sql table name.获取数据库表名
func (m *URLPath) TableName() string {
	return "url_path"
}
