package services

import (
	"testing"

	"qm-erp/database"
	"qm-erp/models"
)

// TestAttachmentOwnerExists 附件归属对象不存在时必须拒绝，未知类型保留旧行为。
func TestAttachmentOwnerExists(t *testing.T) {
	setupMasterTestDB(t)
	if err := database.DB.AutoMigrate(&models.SupplierEvaluation{}, &models.Settlement{}); err != nil {
		t.Fatalf("迁移附件归属表失败: %v", err)
	}

	for _, tc := range []struct {
		ownerType string
		ownerID   uint
	}{
		{"supplier", 999999},
		{"supplier_evaluation", 999999},
		{"settlement_payment", 999999},
	} {
		ok, err := AttachmentOwnerExists(tc.ownerType, tc.ownerID)
		if err != nil {
			t.Fatalf("%s/%d 查询失败: %v", tc.ownerType, tc.ownerID, err)
		}
		if ok {
			t.Fatalf("%s/%d 不存在，应返回 false", tc.ownerType, tc.ownerID)
		}
	}

	if ok, err := AttachmentOwnerExists("supplier", 0); err != nil || ok {
		t.Fatalf("owner_id=0 应返回 false，实际 %v %v", ok, err)
	}
	if ok, err := AttachmentOwnerExists("unknown_type", 1); err != nil || !ok {
		t.Fatalf("未知类型应保留旧行为，实际 %v %v", ok, err)
	}
}
