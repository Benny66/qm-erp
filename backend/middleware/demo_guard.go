package middleware

import (
	"net/http"
	"qm-erp/services"
	"qm-erp/utils"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// DemoGuard 演示模式写保护。
//
// 必须在 JWTAuth 之后注册：需要 userID 判断当前账号，也需要保证未登录请求先走 401。
// 规则刻意只拦两条最危险的写操作，不拦新增/修改：
//  1. 所有 DELETE 请求：演示库只允许新增、修改、查看，不允许删除；
//  2. 修改管理员密码：当前管理员自助改密（PUT /auth/password）与超管重置
//     管理员密码（PUT /users/:id/password）。
//
// 返回 HTTP 200 + 业务码 403，而不是 HTTP 403：前端共享请求层对 HTTP 403 只显示
// 统一的「没有权限」，会吞掉这里更具体的演示模式提示；业务码 403 能原样展示 message。
func DemoGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !services.IsDemoMode() {
			c.Next()
			return
		}

		if c.Request.Method == http.MethodDelete {
			demoReject(c, "演示模式已开启：数据只能新增、修改、查看，不能删除")
			return
		}

		if c.Request.Method == http.MethodPut {
			path := strings.TrimSuffix(c.Request.URL.Path, "/")

			// 当前登录人修改自己的密码。
			if path == "/api/auth/password" && services.IsAdministrator(c.GetUint("userID")) {
				demoReject(c, "演示模式已开启：不能修改管理员密码")
				return
			}

			// 管理员重置指定用户的密码。
			if strings.HasPrefix(path, "/api/users/") && strings.HasSuffix(path, "/password") {
				idText := strings.TrimSuffix(strings.TrimPrefix(path, "/api/users/"), "/password")
				if id, err := strconv.ParseUint(idText, 10, 64); err == nil && services.IsAdministrator(uint(id)) {
					demoReject(c, "演示模式已开启：不能修改管理员密码")
					return
				}
			}
		}

		c.Next()
	}
}

func demoReject(c *gin.Context, message string) {
	utils.Fail(c, 403, message)
	c.Abort()
}
