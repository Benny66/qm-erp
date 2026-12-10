package services

import (
	"errors"
	"qm-erp/database"
	"qm-erp/models"
	"strings"

	"gorm.io/gorm"
)

const (
	// DemoModeKey 演示模式开关在 system_settings 中的键。
	DemoModeKey = "demo_mode"
)

// GetSetting 读取一条系统配置；不存在时返回空串。
func GetSetting(key string) (string, error) {
	if database.DB == nil {
		return "", errors.New("数据库未初始化")
	}
	var setting models.SystemSetting
	err := database.DB.Where("key = ?", key).First(&setting).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return setting.Value, nil
}

// SetSetting 幂等写入一条系统配置（不存在则创建，存在则更新值）。
func SetSetting(key, value, description string) error {
	if database.DB == nil {
		return errors.New("数据库未初始化")
	}
	var setting models.SystemSetting
	err := database.DB.Where("key = ?", key).First(&setting).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return database.DB.Create(&models.SystemSetting{
			Key: key, Value: value, Description: description,
		}).Error
	}
	if err != nil {
		return err
	}
	updates := map[string]interface{}{"value": value}
	if description != "" {
		updates["description"] = description
	}
	return database.DB.Model(&setting).Updates(updates).Error
}

// DemoModeEnabled 返回演示模式是否开启；配置缺失视为关闭。
func DemoModeEnabled() (bool, error) {
	value, err := GetSetting(DemoModeKey)
	if err != nil {
		return false, err
	}
	return strings.EqualFold(strings.TrimSpace(value), "true"), nil
}

// IsDemoMode 是中间件/服务的便捷判断：任何读取失败都按关闭处理，避免数据库抖动把系统锁死。
func IsDemoMode() bool {
	enabled, err := DemoModeEnabled()
	return err == nil && enabled
}

// SetDemoMode 写入演示模式开关。
func SetDemoMode(enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	return SetSetting(DemoModeKey, value, "演示模式：仅允许新增、修改、查看；禁止删除与修改管理员密码")
}
