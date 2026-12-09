package middleware

import (
	"qm-erp/database"
	"qm-erp/models"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

// PermissionRequired 权限检查中间件
func PermissionRequired(requiredCode string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !HasPermission(c, requiredCode) {
			utils.Forbidden(c, "您没有权限执行此操作")
			return
		}
		c.Next()
	}
}

// HasPermission 判断当前登录用户是否拥有指定权限码；超管直通。
// 供附件等需要按归属对象动态判权的控制器复用，避免复制角色查询逻辑。
func HasPermission(c *gin.Context, requiredCode string) bool {
	userID, exists := c.Get("userID")
	if !exists {
		return false
	}
	uid, ok := userID.(uint)
	if !ok {
		return false
	}

	isAdmin, _ := c.Get("isAdmin")
	if b, ok := isAdmin.(bool); ok && b {
		return true
	}

	var user models.User
	if err := database.DB.Preload("Roles").First(&user, uid).Error; err != nil {
		return false
	}

	var roleIDs []uint
	for _, role := range user.Roles {
		roleIDs = append(roleIDs, role.ID)
	}
	if len(roleIDs) == 0 {
		return false
	}

	var permissions []models.Permission
	database.DB.Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id IN ?", roleIDs).
		Find(&permissions)
	for _, perm := range permissions {
		if perm.Code == requiredCode {
			return true
		}
	}
	return false
}
