package controllers

import (
	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

// GetProcessTemplateList 工序模板列表
func GetProcessTemplateList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	list, total, err := services.ListProcessTemplates(services.ProcessQuery{
		Keyword: c.Query("keyword"),
		Line:    c.Query("line"),
		Status:  c.Query("status"),
		Page:    page,
		Size:    pageSize,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetProcessTemplate 工序模板详情
func GetProcessTemplate(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	detail, err := services.GetProcessTemplate(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, detail)
}

// CreateProcessTemplate 新建工序模板
func CreateProcessTemplate(c *gin.Context) {
	var req services.ProcessInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	t, err := services.CreateProcessTemplate(req)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, t)
}

// NewProcessVersion 新建模板版本
func NewProcessVersion(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	t, err := services.NewProcessVersion(id)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, t)
}

// UpdateProcessTemplate 修改草稿模板
func UpdateProcessTemplate(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.ProcessInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := services.UpdateProcessTemplate(id, req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// PublishProcessTemplate 发布模板
func PublishProcessTemplate(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.PublishProcessTemplate(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// DisableProcessTemplate 停用模板
func DisableProcessTemplate(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.DisableProcessTemplate(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// DeleteProcessTemplate 删除草稿模板
func DeleteProcessTemplate(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.DeleteProcessTemplate(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}
