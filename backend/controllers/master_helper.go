package controllers

import (
	"fmt"
	"strconv"
	"strings"

	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

// masterID 解析路径上的 :id，失败时已写响应。
func masterID(c *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		utils.Fail(c, 400, "无效的ID")
		return 0, false
	}
	return uint(id), true
}

// masterOperator 取当前登录用户，用于审计字段。
func masterOperator(c *gin.Context) (uint, string) {
	uid := uint(0)
	if v, ok := c.Get("userID"); ok {
		if n, ok := v.(uint); ok {
			uid = n
		}
	}
	name := ""
	if v, ok := c.Get("username"); ok {
		if s, ok := v.(string); ok {
			name = s
		}
	}
	return uid, name
}

// masterIsAdmin 取 JWT 中的超管标记，用于「超管特批」分支。
func masterIsAdmin(c *gin.Context) bool {
	if v, ok := c.Get("isAdmin"); ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

// masterStatusPtr 解析 ?status=0/1，缺省返回 nil（不过滤）。
func masterStatusPtr(c *gin.Context) *int {
	v := strings.TrimSpace(c.Query("status"))
	if v == "" {
		return nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return nil
	}
	return &n
}

// masterIssueMessage 把逐行错误压成一条可读提示（最多 5 行）。
func masterIssueMessage(issues []services.ImportIssue) string {
	if len(issues) == 0 {
		return ""
	}
	parts := make([]string, 0, len(issues))
	for i, it := range issues {
		if i >= 5 {
			parts = append(parts, fmt.Sprintf("……另有 %d 行错误", len(issues)-5))
			break
		}
		parts = append(parts, it.String())
	}
	return "导入失败：" + strings.Join(parts, "；")
}
