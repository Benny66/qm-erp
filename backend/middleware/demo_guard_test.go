package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"qm-erp/database"
	"qm-erp/models"
	"qm-erp/services"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupDemoGuardDB(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "guard.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开临时 SQLite 失败: %v", err)
	}
	if err := db.AutoMigrate(&models.SystemSetting{}, &models.User{}); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	original := database.DB
	database.DB = db
	t.Cleanup(func() {
		database.DB = original
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
}

func demoGuardRouter(userID uint) *gin.Engine {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", userID)
		c.Next()
	})
	r.Use(DemoGuard())
	ok := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok"}) }
	r.DELETE("/api/things/:id", ok)
	r.PUT("/api/things/:id", ok)
	r.PUT("/api/auth/password", ok)
	r.PUT("/api/users/:id/password", ok)
	return r
}

func bodyCode(t *testing.T, w *httptest.ResponseRecorder) int {
	t.Helper()
	var body struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("解析响应失败: %v, body=%s", err, w.Body.String())
	}
	return body.Code
}

func TestDemoGuardBlocksDeleteAndAdminPassword(t *testing.T) {
	setupDemoGuardDB(t)

	admin := models.User{Username: "admin", Password: "x", Status: 1, IsAdmin: true, OpenID: "guard-admin"}
	if err := database.DB.Create(&admin).Error; err != nil {
		t.Fatalf("创建管理员失败: %v", err)
	}
	normal := models.User{Username: "normal", Password: "x", Status: 1, OpenID: "guard-normal"}
	if err := database.DB.Create(&normal).Error; err != nil {
		t.Fatalf("创建普通用户失败: %v", err)
	}
	if err := services.SetDemoMode(true); err != nil {
		t.Fatalf("开启演示模式失败: %v", err)
	}

	// 所有 DELETE 一律拦截，与账号无关。
	w := httptest.NewRecorder()
	demoGuardRouter(admin.ID).ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/things/1", nil))
	if w.Code != http.StatusOK || bodyCode(t, w) != 403 {
		t.Fatalf("DELETE 应被演示拦截，实际 HTTP %d body=%s", w.Code, w.Body.String())
	}

	// 管理员自助改密拦截。
	w = httptest.NewRecorder()
	demoGuardRouter(admin.ID).ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/api/auth/password", nil))
	if bodyCode(t, w) != 403 {
		t.Fatalf("管理员自助改密应被拦截，实际 body=%s", w.Body.String())
	}

	// 超管重置管理员密码拦截。
	w = httptest.NewRecorder()
	demoGuardRouter(admin.ID).ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/api/users/1/password", nil))
	if bodyCode(t, w) != 403 {
		t.Fatalf("重置管理员密码应被拦截，实际 body=%s", w.Body.String())
	}

	// 普通用户改密、普通用户重置、普通修改不拦。
	for _, tc := range []struct {
		method string
		path   string
		userID uint
	}{
		{http.MethodPut, "/api/auth/password", normal.ID},
		{http.MethodPut, "/api/users/2/password", admin.ID},
		{http.MethodPut, "/api/things/1", normal.ID},
	} {
		w = httptest.NewRecorder()
		demoGuardRouter(tc.userID).ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if bodyCode(t, w) != 0 {
			t.Fatalf("%s %s 不应被拦截，实际 body=%s", tc.method, tc.path, w.Body.String())
		}
	}

	// 关闭后 DELETE 放行。
	if err := services.SetDemoMode(false); err != nil {
		t.Fatalf("关闭演示模式失败: %v", err)
	}
	w = httptest.NewRecorder()
	demoGuardRouter(admin.ID).ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/things/1", nil))
	if bodyCode(t, w) != 0 {
		t.Fatalf("关闭演示模式后 DELETE 应放行，实际 body=%s", w.Body.String())
	}
}
