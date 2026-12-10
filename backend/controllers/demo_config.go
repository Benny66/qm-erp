package controllers

import (
	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

// GetDemoConfig 读取演示模式开关。
func GetDemoConfig(c *gin.Context) {
	enabled, err := services.DemoModeEnabled()
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, gin.H{"enabled": enabled})
}

// UpdateDemoConfig 修改演示模式开关。
func UpdateDemoConfig(c *gin.Context) {
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Enabled == nil {
		utils.Fail(c, 400, "参数错误: enabled 必须为布尔值")
		return
	}
	if err := services.SetDemoMode(*req.Enabled); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, gin.H{"enabled": *req.Enabled})
}
