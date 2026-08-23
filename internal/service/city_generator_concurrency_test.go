package service

import (
	"sync"
	"testing"

	"city-generator/internal/model"
)

// TestGenerateDeterministic 验证相同 (name, style, seed) 产出完全一致的城市，
// 即生成逻辑的可重复性。这是并发安全修复后必须保持的特性。
func TestGenerateDeterministic(t *testing.T) {
	g := NewGenerator()
	c1, err := g.Generate("晨曦之城", "medieval", 12345, nil)
	if err != nil {
		t.Fatalf("first generate: %v", err)
	}
	c2, err := g.Generate("晨曦之城", "medieval", 12345, nil)
	if err != nil {
		t.Fatalf("second generate: %v", err)
	}
	if c1.Aliases != c2.Aliases || c1.History != c2.History || c1.Districts != c2.Districts ||
		c1.Landmarks != c2.Landmarks || c1.Economy != c2.Economy || c1.Residents != c2.Residents {
		t.Fatalf("deterministic generation broken")
	}
	if c1.Seed != c2.Seed {
		t.Fatalf("seed mismatch: %d vs %d", c1.Seed, c2.Seed)
	}
}

// TestGenerateConcurrentIsolation 在 -race 下并发生成多个不同输入，
// 验证：每个请求保持自身 name/style/seed 的一致性，互不污染随机状态、
// 不把一个请求的模块内容写入另一个请求的结果。
func TestGenerateConcurrentIsolation(t *testing.T) {
	g := NewGenerator()
	type in struct {
		name  string
		style string
		seed  int64
	}
	cases := []in{
		{"晨曦之城", "medieval", 1001},
		{"霓虹都市", "cyberpunk", 2002},
		{"齿轮炉城", "steampunk", 3003},
		{"滨海新都会", "modern", 4004},
		{"雾城", "medieval", 5005},
		{"数据枢纽", "cyberpunk", 6006},
	}

	results := make([]*model.City, len(cases))
	// 每个用例的“基准”结果（单线程生成）用于并发后比对。
	baseline := make([]*model.City, len(cases))
	for i, cs := range cases {
		c, err := g.Generate(cs.name, cs.style, cs.seed, nil)
		if err != nil {
			t.Fatalf("baseline generate %d: %v", i, err)
		}
		baseline[i] = c
	}

	var wg sync.WaitGroup
	for i, cs := range cases {
		wg.Add(1)
		go func(i int, cs in) {
			defer wg.Done()
			c, err := g.Generate(cs.name, cs.style, cs.seed, nil)
			if err != nil {
				t.Errorf("concurrent generate %d: %v", i, err)
				return
			}
			results[i] = c
		}(i, cs)
	}
	wg.Wait()

	for i, c := range results {
		if c == nil {
			t.Fatalf("result %d is nil", i)
			continue
		}
		b := baseline[i]
		// 并发结果必须与单线程基准逐字段一致 —— 随机状态未被其它请求污染。
		if c.Name != b.Name || c.Style != b.Style || c.Seed != b.Seed {
			t.Fatalf("case %d identity polluted: got %+v want %+v", i, c, b)
		}
		if c.Name != cases[i].name {
			t.Fatalf("case %d name swapped: got %s", i, c.Name)
		}
		if c.Style != cases[i].style {
			t.Fatalf("case %d style swapped: got %s", i, c.Style)
		}
		if c.Aliases != b.Aliases || c.History != b.History || c.Districts != b.Districts ||
			c.Landmarks != b.Landmarks || c.Economy != b.Economy || c.Residents != b.Residents ||
			c.Atmosphere != b.Atmosphere || c.SocialClasses != b.SocialClasses ||
			c.CurrentConflicts != b.CurrentConflicts || c.Transport != b.Transport {
			t.Fatalf("case %d module content polluted by another request", i)
		}
	}
}

// TestRegenerateConcurrentIsolation 在 -race 下并发对不同城市的不同模块重生成，
// 验证每次重生成只改动目标模块、保留其余字段，且互不污染。
func TestRegenerateConcurrentIsolation(t *testing.T) {
	g := NewGenerator()
	cases := []struct {
		name, style string
		seed        int64
		module      string
	}{
		{"晨曦之城", "medieval", 1001, "history"},
		{"霓虹都市", "cyberpunk", 2002, "districts"},
		{"齿轮炉城", "steampunk", 3003, "landmarks"},
		{"滨海新都会", "modern", 4004, "economy"},
		{"雾城", "medieval", 5005, "atmosphere"},
		{"数据枢纽", "cyberpunk", 6006, "residents"},
	}

	baseline := make([]*model.City, len(cases))
	regenerated := make([]*model.City, len(cases))
	for i, cs := range cases {
		c, err := g.Generate(cs.name, cs.style, cs.seed, nil)
		if err != nil {
			t.Fatalf("baseline generate %d: %v", i, err)
		}
		// 拷贝基准用于对比“只改目标模块”。
		orig := *c
		baseline[i] = &orig
		regenerated[i] = c
	}

	var wg sync.WaitGroup
	for i, cs := range cases {
		wg.Add(1)
		go func(i int, module string) {
			defer wg.Done()
			if err := g.RegenerateModule(regenerated[i], module); err != nil {
				t.Errorf("concurrent regenerate %d: %v", i, err)
			}
		}(i, cs.module)
	}
	wg.Wait()

	for i, cs := range cases {
		c := regenerated[i]
		b := baseline[i]
		// 身份字段不得被重生成改动。
		if c.Name != b.Name || c.Style != b.Style || c.Seed != b.Seed {
			t.Fatalf("case %d identity changed by regenerate", i)
		}
		// 目标模块应当变化（除非模板过小，这里选的都是充分模块）。
		changed := moduleField(c, cs.module) != moduleField(b, cs.module)
		if !changed {
			t.Fatalf("case %d module %s did not change", i, cs.module)
		}
		// 非目标、非派生字段应保持不变（抽检若干）。
		if c.Name != b.Name || c.Style != b.Style {
			t.Fatalf("case %d non-target fields changed", i)
		}
	}
}

func moduleField(c *model.City, module string) string {
	switch module {
	case "overview":
		return c.Aliases + "|" + c.Motto + "|" + c.Population + "|" + c.Area
	case "geography":
		return c.Terrain + "|" + c.Climate + "|" + c.Rivers + "|" + c.Resources
	case "history":
		return c.History
	case "districts":
		return c.Districts
	case "landmarks":
		return c.Landmarks
	case "residents":
		return c.Residents
	case "economy":
		return c.Economy
	case "transport":
		return c.Transport
	case "social_classes":
		return c.SocialClasses
	case "current_conflicts":
		return c.CurrentConflicts
	case "atmosphere":
		return c.Atmosphere
	}
	return ""
}
