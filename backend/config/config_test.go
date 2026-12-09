package config

import "testing"

func TestLargeWeightFromEnv(t *testing.T) {
	t.Setenv("QM_ERP_PURCHASE_LARGE_WEIGHT_KG", "")
	if got := largeWeightFromEnv(5000); got != 5000 {
		t.Fatalf("未配置时应回退 5000，实际 %v", got)
	}

	t.Setenv("QM_ERP_PURCHASE_LARGE_WEIGHT_KG", "8000")
	if got := largeWeightFromEnv(5000); got != 8000 {
		t.Fatalf("应读取环境变量 8000，实际 %v", got)
	}

	t.Setenv("QM_ERP_PURCHASE_LARGE_WEIGHT_KG", "abc")
	if got := largeWeightFromEnv(5000); got != 5000 {
		t.Fatalf("非法值应回退 5000，实际 %v", got)
	}

	t.Setenv("QM_ERP_PURCHASE_LARGE_WEIGHT_KG", "-1")
	if got := largeWeightFromEnv(5000); got != 5000 {
		t.Fatalf("非正数应回退 5000，实际 %v", got)
	}
}
