package controllers

import (
	"net/url"
	"strconv"

	"qm-erp/middleware"
	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

// attachmentPermission 返回某类附件的上传/查看权限码。
// 未列入的类型保留「登录即可」的历史行为，避免破坏既有附件。
func attachmentPermission(ownerType, action string) (string, bool) {
	switch ownerType {
	case "supplier", "supplier_evaluation":
		if action == "write" {
			return "suppliers:edit", true
		}
		return "suppliers:view", true
	case "settlement_payment":
		if action == "write" {
			return "settlements:pay", true
		}
		return "settlements:view", true
	}
	return "", false
}

// UploadAttachment 上传附件（multipart/form-data）。
// 表单字段：file、owner_type、owner_id（可空，先传后绑定）。
func UploadAttachment(c *gin.Context) {
	header, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, 400, "未收到文件: "+err.Error())
		return
	}
	ownerType := c.PostForm("owner_type")
	ownerID64, _ := strconv.ParseUint(c.PostForm("owner_id"), 10, 64)
	ownerID := uint(ownerID64)

	if code, guarded := attachmentPermission(ownerType, "write"); guarded && !middleware.HasPermission(c, code) {
		utils.Forbidden(c, "您没有权限上传该附件")
		return
	}
	if ownerID > 0 {
		exists, err := services.AttachmentOwnerExists(ownerType, ownerID)
		if err != nil {
			utils.Fail(c, 500, "校验附件归属失败")
			return
		}
		if !exists {
			utils.Fail(c, 400, "附件归属对象不存在")
			return
		}
	}

	item, err := services.SaveAttachment(ownerType, ownerID, header, c.GetUint("userID"))
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, item)
}

// ListAttachments 查询某业务对象下的附件。
func ListAttachments(c *gin.Context) {
	ownerID64, _ := strconv.ParseUint(c.Query("owner_id"), 10, 64)
	ownerType := c.Query("owner_type")
	if ownerType == "" {
		utils.Fail(c, 400, "owner_type 不能为空")
		return
	}
	if code, guarded := attachmentPermission(ownerType, "read"); guarded && !middleware.HasPermission(c, code) {
		utils.Forbidden(c, "您没有权限查看该附件")
		return
	}
	list, err := services.ListAttachments(ownerType, uint(ownerID64))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

// DownloadAttachment 下载附件。文件名由服务端生成，这里只回填原始文件名。
func DownloadAttachment(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的附件ID")
		return
	}
	item, err := services.GetAttachment(uint(id))
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	if code, guarded := attachmentPermission(item.OwnerType, "read"); guarded && !middleware.HasPermission(c, code) {
		utils.Forbidden(c, "您没有权限下载该附件")
		return
	}
	_, abs, err := services.AttachmentAbsPath(uint(id))
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	name := url.QueryEscape(item.FileName)
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+name)
	c.File(abs)
}
