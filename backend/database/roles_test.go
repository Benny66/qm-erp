package database

import "testing"

// TestBusinessRolePermissionMatrix 业务角色权限矩阵的最小断言。
// 12 个角色中 admin 由基座单独种子创建，这里校验其余 11 个业务角色的关键审核权限。
func TestBusinessRolePermissionMatrix(t *testing.T) {
	required := map[string]string{
		"purchase_manager": "purchase_prices:audit",
		"qc":               "purchase_receipts:audit",
		"qc_manager":       "purchase_receipts:audit",
		"boss":             "settlements:audit",
		"finance":          "settlements:audit",
	}
	seen := make(map[string]bool, len(businessRoleSeeds))
	for _, role := range businessRoleSeeds {
		if seen[role.Code] {
			t.Fatalf("角色 %s 重复定义", role.Code)
		}
		seen[role.Code] = true
		if code, ok := required[role.Code]; ok {
			found := false
			for _, p := range role.Perms {
				if p == code {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("角色 %s 缺少权限 %s", role.Code, code)
			}
		}
	}
	if len(seen) != 11 {
		t.Fatalf("业务角色应为 11 个（另加 admin 共 12 个），实际 %d", len(seen))
	}
}
