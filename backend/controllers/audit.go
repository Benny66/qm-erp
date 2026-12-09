package controllers

import (
	"fmt"
	"time"

	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

// GetAuditChanges 查询关键字段变更记录。
func GetAuditChanges(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	list, total, err := services.ListAuditChanges(services.AuditChangeQuery{
		Entity:   c.Query("entity"),
		DocNo:    c.Query("doc_no"),
		Field:    c.Query("field"),
		Operator: c.Query("operator"),
		Start:    c.Query("start"),
		End:      c.Query("end"),
		Page:     page,
		Size:     pageSize,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// ExportAuditChanges 导出变更记录（Excel）。
func ExportAuditChanges(c *gin.Context) {
	list, _, err := services.ListAuditChanges(services.AuditChangeQuery{
		Entity:   c.Query("entity"),
		DocNo:    c.Query("doc_no"),
		Field:    c.Query("field"),
		Operator: c.Query("operator"),
		Start:    c.Query("start"),
		End:      c.Query("end"),
		Page:     1,
		Size:     5000,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	headers := []string{"时间", "业务对象", "单据号", "字段", "变更前", "变更后", "原因", "操作人", "IP"}
	rows := make([][]string, 0, len(list))
	for _, item := range list {
		rows = append(rows, []string{
			item.CreatedAt.Format("2006-01-02 15:04:05"),
			item.Entity,
			item.DocNo,
			item.Field,
			item.OldValue,
			item.NewValue,
			item.Reason,
			item.OperatorName,
			item.IP,
		})
	}
	f, err := services.NewXLSX("变更记录", headers, rows)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	defer f.Close()
	filename := fmt.Sprintf("变更记录-%s.xlsx", time.Now().Format("20060102-150405"))
	serveXLSX(c, filename, f)
}
