package database

import "testing"

// TestDefaultDictionarySeeds 默认字典的 code 与字典项 value 必须唯一且非空。
func TestDefaultDictionarySeeds(t *testing.T) {
	if len(defaultDictionarySeeds) != 10 {
		t.Fatalf("默认字典应为 10 个，实际 %d", len(defaultDictionarySeeds))
	}
	seenCodes := map[string]bool{}
	for _, seed := range defaultDictionarySeeds {
		if seed.Code == "" || seed.Name == "" {
			t.Fatalf("默认字典缺少 code/name: %+v", seed)
		}
		if seenCodes[seed.Code] {
			t.Fatalf("默认字典 code 重复: %s", seed.Code)
		}
		seenCodes[seed.Code] = true
		if len(seed.Items) == 0 {
			t.Fatalf("默认字典 %s 没有字典项", seed.Code)
		}
		seenValues := map[string]bool{}
		for _, item := range seed.Items {
			if item.Label == "" || item.Value == "" {
				t.Fatalf("字典 %s 存在空 label/value", seed.Code)
			}
			if seenValues[item.Value] {
				t.Fatalf("字典 %s 的 value 重复: %s", seed.Code, item.Value)
			}
			seenValues[item.Value] = true
		}
	}
}

// TestDemoMemberSeeds 演示成员账号唯一，且角色必须来自 businessRoleSeeds。
func TestDemoMemberSeeds(t *testing.T) {
	roles := map[string]bool{}
	for _, role := range businessRoleSeeds {
		roles[role.Code] = true
	}
	seen := map[string]bool{}
	for _, seed := range demoMemberSeeds {
		if seed.Username == "" || seed.RealName == "" {
			t.Fatalf("演示成员缺少账号/姓名: %+v", seed)
		}
		if seen[seed.Username] {
			t.Fatalf("演示成员账号重复: %s", seed.Username)
		}
		seen[seed.Username] = true
		if !roles[seed.RoleCode] {
			t.Fatalf("演示成员 %s 引用了不存在的角色 %s", seed.Username, seed.RoleCode)
		}
	}
	if len(seen) != 6 {
		t.Fatalf("演示成员应为 6 个，实际 %d", len(seen))
	}
}
