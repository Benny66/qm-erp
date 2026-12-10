package models

// SystemSetting 运行时系统配置（键值对）。
// 只存需要管理员在界面切换、且重启后仍生效的少量开关；品牌/端口等启动配置仍走 config.yaml。
type SystemSetting struct {
	BaseModel
	Key         string `gorm:"uniqueIndex;size:100;not null" json:"key"`
	Value       string `gorm:"size:500" json:"value"`
	Description string `gorm:"size:500" json:"description"`
}
