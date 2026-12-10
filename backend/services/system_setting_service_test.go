package services

import (
	"qm-erp/database"
	"qm-erp/models"
	"strings"
	"testing"
)

func TestDemoModeSettingIsIdempotent(t *testing.T) {
	setupTestDB(t)

	if IsDemoMode() {
		t.Fatal("配置缺失时演示模式必须默认关闭")
	}
	if err := SetDemoMode(true); err != nil {
		t.Fatalf("开启演示模式失败: %v", err)
	}
	if !IsDemoMode() {
		t.Fatal("SetDemoMode(true) 后 IsDemoMode 必须为 true")
	}
	// 重复写同一个 key 不能产生第二行。
	if err := SetDemoMode(true); err != nil {
		t.Fatalf("重复开启失败: %v", err)
	}
	var count int64
	_ = count
	if err := databaseCountDemoRows(&count); err != nil {
		t.Fatalf("统计 demo_mode 行数失败: %v", err)
	}
	if count != 1 {
		t.Fatalf("demo_mode 必须只有 1 行，实际 %d", count)
	}

	if err := SetDemoMode(false); err != nil {
		t.Fatalf("关闭演示模式失败: %v", err)
	}
	if IsDemoMode() {
		t.Fatal("SetDemoMode(false) 后 IsDemoMode 必须为 false")
	}
}

func TestDemoModeBlocksAdminPasswordOnly(t *testing.T) {
	setupTestDB(t)

	admin := models.User{Username: "admin", Password: "x", RealName: "管理员", Status: 1, IsAdmin: true, OpenID: "openid-admin"}
	if err := databaseCreateUser(&admin); err != nil {
		t.Fatalf("创建管理员失败: %v", err)
	}
	normal := mustCreateUser(t, "normal-user", 0)

	if !IsAdministrator(admin.ID) {
		t.Fatal("IsAdmin=true 必须识别为管理员")
	}
	if IsAdministrator(normal.ID) {
		t.Fatal("普通用户不能识别为管理员")
	}

	if err := SetDemoMode(true); err != nil {
		t.Fatalf("开启演示模式失败: %v", err)
	}

	// 管理员：自助改密与超管重置都必须拒绝。
	if err := ChangePassword(admin.ID, "x", "new-password"); err == nil || !strings.Contains(err.Error(), "不能修改管理员密码") {
		t.Fatalf("演示模式应拦截管理员自助改密，实际 err=%v", err)
	}
	if err := ResetPassword(admin.ID, "new-password"); err == nil || !strings.Contains(err.Error(), "不能修改管理员密码") {
		t.Fatalf("演示模式应拦截重置管理员密码，实际 err=%v", err)
	}

	// 普通用户：不受管理员密码规则影响，重置应成功。
	if err := ResetPassword(normal.ID, "new-password"); err != nil {
		t.Fatalf("演示模式不应拦截普通用户改密，实际 err=%v", err)
	}

	// 关闭后管理员改密恢复。
	if err := SetDemoMode(false); err != nil {
		t.Fatalf("关闭演示模式失败: %v", err)
	}
	if err := ResetPassword(admin.ID, "new-password"); err != nil {
		t.Fatalf("关闭演示模式后管理员重置密码应恢复，实际 err=%v", err)
	}
}

// 小包装避免测试文件直接散落 gorm 调用，保持测试意图清楚。
func databaseCountDemoRows(count *int64) error {
	return database.DB.Model(&models.SystemSetting{}).Where("key = ?", DemoModeKey).Count(count).Error
}

func databaseCreateUser(user *models.User) error {
	return database.DB.Create(user).Error
}
