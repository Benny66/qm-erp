package controllers

import "testing"

// TestAttachmentPermission 附件归属类型必须映射到对应的业务权限码。
func TestAttachmentPermission(t *testing.T) {
	cases := []struct {
		ownerType string
		action    string
		want      string
		guarded   bool
	}{
		{"supplier", "write", "suppliers:edit", true},
		{"supplier", "read", "suppliers:view", true},
		{"supplier_evaluation", "write", "suppliers:edit", true},
		{"supplier_evaluation", "read", "suppliers:view", true},
		{"settlement_payment", "write", "settlements:pay", true},
		{"settlement_payment", "read", "settlements:view", true},
		{"purchase_receipt", "read", "", false},
	}
	for _, tc := range cases {
		got, guarded := attachmentPermission(tc.ownerType, tc.action)
		if got != tc.want || guarded != tc.guarded {
			t.Fatalf("%s/%s 期望 %q/%v，实际 %q/%v", tc.ownerType, tc.action, tc.want, tc.guarded, got, guarded)
		}
	}
}
