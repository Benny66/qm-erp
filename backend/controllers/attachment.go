package controllers

import (
	"net/url"
	"strconv"

	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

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

	item, err := services.SaveAttachment(ownerType, uint(ownerID64), header, c.GetUint("userID"))
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, item)
}

// ListAttachments 查询某业务对象下的附件。
func ListAttachments(c *gin.Context) {
	ownerID64, _ := strconv.ParseUint(c.Query("owner_id"), 10, 64)
	list, err := services.ListAttachments(c.Query("owner_type"), uint(ownerID64))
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
	item, abs, err := services.AttachmentAbsPath(uint(id))
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	name := url.QueryEscape(item.FileName)
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+name)
	c.File(abs)
}
