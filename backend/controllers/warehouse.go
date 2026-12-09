package controllers

import (
	"strconv"

	"qm-erp/models"
	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

// ==================== 仓库 ====================

// GetWarehouseList 仓库列表
func GetWarehouseList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	list, total, err := services.ListWarehouses(services.WarehouseQuery{
		Keyword: c.Query("keyword"),
		Type:    c.Query("type"),
		Status:  masterStatusPtr(c),
		Page:    page,
		Size:    pageSize,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetWarehouse 仓库详情
func GetWarehouse(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	w, err := services.GetWarehouse(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, w)
}

// GetWarehouseOptions 仓库下拉项
func GetWarehouseOptions(c *gin.Context) {
	list, err := services.WarehouseOptions(c.Query("type"))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

// CreateWarehouse 新建仓库
func CreateWarehouse(c *gin.Context) {
	var req models.Warehouse
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	req.ID = 0
	if err := services.CreateWarehouse(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, req)
}

// UpdateWarehouse 更新仓库
func UpdateWarehouse(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req models.Warehouse
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := services.UpdateWarehouse(id, &req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// DeleteWarehouse 删除仓库
func DeleteWarehouse(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.DeleteWarehouse(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// GetWarehouseLocations 库位列表（?warehouse_id=）
func GetWarehouseLocations(c *gin.Context) {
	wid, _ := strconv.Atoi(c.Query("warehouse_id"))
	list, err := services.ListWarehouseLocations(uint(wid))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

// CreateWarehouseLocation 新建库位
func CreateWarehouseLocation(c *gin.Context) {
	var req models.WarehouseLocation
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	req.ID = 0
	if err := services.CreateWarehouseLocation(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, req)
}

// DeleteWarehouseLocation 删除库位
func DeleteWarehouseLocation(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.DeleteWarehouseLocation(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// ==================== 腌制池 ====================

// GetPoolList 腌制池列表
func GetPoolList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	list, total, err := services.ListPools(services.PoolQuery{
		Keyword:  c.Query("keyword"),
		Workshop: c.Query("workshop"),
		Status:   c.Query("status"),
		Page:     page,
		Size:     pageSize,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetPool 腌制池详情
func GetPool(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	p, err := services.GetPool(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, p)
}

// GetPoolOptions 腌制池下拉项
func GetPoolOptions(c *gin.Context) {
	list, err := services.PoolOptions(c.Query("status"))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

// GetPoolStats 池况统计
func GetPoolStats(c *gin.Context) {
	list, err := services.PoolZoneStats()
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

// CreatePool 新建腌制池
func CreatePool(c *gin.Context) {
	var req models.Pool
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	req.ID = 0
	if err := services.CreatePool(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, req)
}

// UpdatePool 更新腌制池
func UpdatePool(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req models.Pool
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := services.UpdatePool(id, &req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// DeletePool 删除腌制池
func DeletePool(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.DeletePool(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

var poolImportHeaders = []string{"池区", "库位编号", "容器类型", "车间", "容量(kg)", "状态"}

// GetPoolImportTemplate 下载腌制池导入模板
func GetPoolImportTemplate(c *gin.Context) {
	f, err := services.TemplateHeaders("腌制池", poolImportHeaders)
	if err != nil {
		utils.Fail(c, 500, "生成模板失败")
		return
	}
	serveXLSX(c, "腌制池导入模板.xlsx", f)
}

// ImportPools 导入腌制池
func ImportPools(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, 400, "请上传 Excel 文件")
		return
	}
	f, err := file.Open()
	if err != nil {
		utils.Fail(c, 400, "无法读取上传文件")
		return
	}
	defer f.Close()
	rows, err := services.ReadXLSXRows(f)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	count, issues, err := services.ImportPools(rows)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if len(issues) > 0 {
		utils.Fail(c, 400, masterIssueMessage(issues))
		return
	}
	utils.SuccessWithMsg(c, "导入成功", gin.H{"count": count})
}
