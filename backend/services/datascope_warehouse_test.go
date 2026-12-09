package services

import (
	"testing"

	"qm-erp/database"
	"qm-erp/models"
)

// Test_DataScopeWarehouse 覆盖仓库档：解析去重升序、空集合拒绝、应用层按仓库过滤。
func Test_DataScopeWarehouse(t *testing.T) {
	setupTestDB(t)

	user := mustCreateUser(t, "u-warehouse", 0)
	role := mustCreateRole(t, "role-warehouse")
	bindUserRole(t, user.ID, role.ID)

	// 空集合必须拒绝：否则写入后解析成空集，列表会莫名全空。
	if err := SetRoleDataScopeWithWarehouses(role.ID, models.DataScopeWarehouse, nil, nil); err == nil {
		t.Fatal("仓库档不带仓库集合时必须报错")
	}

	if err := SetRoleDataScopeWithWarehouses(role.ID, models.DataScopeWarehouse, nil, []uint{9, 3, 9}); err != nil {
		t.Fatalf("写入仓库范围失败: %v", err)
	}

	scope, err := ResolveDataScope(user.ID, false, "inventory")
	if err != nil {
		t.Fatalf("解析仓库范围失败: %v", err)
	}
	if scope.All {
		t.Fatalf("仓库档不应解析为全量: %+v", scope)
	}
	if len(scope.WarehouseIDs) != 2 || scope.WarehouseIDs[0] != 3 || scope.WarehouseIDs[1] != 9 {
		t.Fatalf("仓库集合应去重升序为 [3 9]，实际 %v", scope.WarehouseIDs)
	}

	// 应用层：只放行授权仓库的行。
	if err := database.DB.Exec(`CREATE TABLE test_stock_rows (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		warehouse_id INTEGER NOT NULL
	)`).Error; err != nil {
		t.Fatalf("建临时表失败: %v", err)
	}
	for _, wh := range []int{3, 4, 9} {
		if err := database.DB.Exec("INSERT INTO test_stock_rows (warehouse_id) VALUES (?)", wh).Error; err != nil {
			t.Fatalf("插入临时行失败: %v", err)
		}
	}

	var count int64
	q := ApplyDataScope(database.DB.Table("test_stock_rows"), scope, ScopeColumns{Warehouse: "warehouse_id"})
	if err := q.Count(&count).Error; err != nil {
		t.Fatalf("按仓库范围查询失败: %v", err)
	}
	if count != 2 {
		t.Fatalf("应只看到 2 行（仓库 3、9），实际 %d", count)
	}

	// 切回部门档必须清空仓库集合，避免残留静默生效。
	if err := SetRoleDataScope(role.ID, models.DataScopeSelf, nil); err != nil {
		t.Fatalf("切回 self 失败: %v", err)
	}
	scope, _ = ResolveDataScope(user.ID, false, "inventory")
	if len(scope.WarehouseIDs) != 0 {
		t.Fatalf("切档后仓库集合必须清空，实际 %v", scope.WarehouseIDs)
	}
}
