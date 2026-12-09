package controllers

import (
	"net/url"

	"qm-erp/utils"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

const xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// serveXLSX 把 excelize 文件写入缓冲区并以下载形式返回（业务模块统一复用）。
func serveXLSX(c *gin.Context, filename string, f *excelize.File) {
	buf, err := f.WriteToBuffer()
	if err != nil {
		utils.Fail(c, 500, "生成文件失败")
		return
	}
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filename))
	c.Data(200, xlsxContentType, buf.Bytes())
}

// serveFile 下载前端上传的二进制文件（无 excelize 包装）。
func serveFile(c *gin.Context, filename, contentType string, data []byte) {
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filename))
	c.Data(200, contentType, data)
}
