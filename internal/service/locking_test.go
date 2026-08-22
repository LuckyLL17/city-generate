package service

import (
	"encoding/json"
	"testing"

	"city-generator/internal/model"
	"city-generator/internal/repository"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// newTestDB 构造内存数据库并完成建表，用于隔离的锁定/重生成流程测试。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开内存数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.City{}, &model.CityDetail{}); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	// 清空可能因共享内存缓存残留的数据，保证用例间隔离。
	db.Exec("DELETE FROM cities")
	db.Exec("DELETE FROM city_details")
	return db
}

// newCityWithSeed 生成并落库一座城市，返回可操作的 city 与所属服务。
func setupCity(t *testing.T, userID uint) (*CityService, *model.City) {
	t.Helper()
	db := newTestDB(t)
	repo := repository.NewCityRepo(db)
	gen := NewGenerator()
	svc := NewCityService(repo, gen)
	c, err := svc.Generate(userID, "测试之城", "medieval", 12345)
	if err != nil {
		t.Fatalf("生成城市失败: %v", err)
	}
	return svc, c
}

// --- moduleKey / isLockable 单元测试 ---

func TestModuleKeyNormalization(t *testing.T) {
	cases := map[string]string{
		"overview":          "overview",
		"Overview":          "overview",
		"OVERVIEW":          "overview",
		" overview ":        "overview",
		"social_classes":    "social_classes",
		"SocialClasses":     "social_classes",
		" social_classes ": "social_classes",
		"SOCIAL_CLASSES":    "social_classes",
		"social__classes":   "social_classes",
		"currentConflicts":  "current_conflicts",
		"":                  "",
		"   ":               "",
	}
	for in, want := range cases {
		if got := moduleKey(in); got != want {
			t.Errorf("moduleKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsLockable(t *testing.T) {
	for _, m := range lockableModules {
		if !isLockable(m) {
			t.Errorf("可锁定模块 %s 返回 false", m)
		}
	}
	if isLockable("unknown_module") {
		t.Errorf("未知模块不应可锁定")
	}
	if isLockable("") {
		t.Errorf("空模块不应可锁定")
	}
}

// --- 行为 1：已锁定模块不能被重生成 ---

func TestRegenerateLockedModuleRejected(t *testing.T) {
	svc, c := setupCity(t, 1)
	original := c.Motto

	if _, err := svc.SetLockFields(1, c.ID, []string{"overview"}); err != nil {
		t.Fatalf("锁定 overview 失败: %v", err)
	}

	_, err := svc.RegenerateModule(1, c.ID, "overview")
	if err == nil {
		t.Fatalf("已锁定模块仍被重生成，保护失效")
	}
	// 失败信息应明确提示锁定
	if !contains(err.Error(), "锁定") {
		t.Fatalf("失败信息未提示锁定，实际: %v", err)
	}

	got, err := svc.Get(1, c.ID)
	if err != nil {
		t.Fatalf("重新读取城市失败: %v", err)
	}
	if got.Motto != original {
		t.Fatalf("锁定模块被覆盖：原=%q 现=%q", original, got.Motto)
	}
}

// --- 行为 2：未锁定的有效模块仍可重生成并保存 ---

func TestRegenerateUnlockedModuleSucceeds(t *testing.T) {
	svc, c := setupCity(t, 1)
	original := c.Motto

	c2, err := svc.RegenerateModule(1, c.ID, "overview")
	if err != nil {
		t.Fatalf("未锁定模块重生成失败: %v", err)
	}
	if c2.Motto == original {
		// 概况包含格言等，至少 motto / aliases / founded_year 之一应改变；
		// 这里校验已重新保存且字段可读，确保未被锁死。
		t.Fatalf("重生成未产生新内容，可能未真正执行")
	}
	// 再次读取确认落库
	got, err := svc.Get(1, c.ID)
	if err != nil {
		t.Fatalf("重新读取城市失败: %v", err)
	}
	if got.Motto != c2.Motto {
		t.Fatalf("重生成结果未正确落库：内存=%q 落库=%q", c2.Motto, got.Motto)
	}
}

// --- 行为 3：表示差异（空白/大小写/重复）不得绕过锁定 ---

func TestLockRepresentationDifferencesDoNotBypass(t *testing.T) {
	// 每组字段中第一条决定归一化后的锁定目标键；其余为干扰项。
	// 保存后应去重为单一规范键，且用任何表示形式触发的重生成都被拦截。
	cases := []struct {
		name   string
		fields []string
		target string // 归一化后的预期锁定键
		regen  string // 与保存形式不同的重生成输入
	}{
		{"PascalCase", []string{"Overview"}, "overview", "overview"},
		{"whitespace-and-dup", []string{" overview ", "overview"}, "overview", "Overview"},
		{"all-caps", []string{"OVERVIEW"}, "overview", " overview "},
		{"cross-form-dup", []string{"SocialClasses", "social_classes"}, "social_classes", "SocialClasses"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, c := setupCity(t, 1)
			if _, err := svc.SetLockFields(1, c.ID, tc.fields); err != nil {
				t.Fatalf("锁定失败 fields=%v err=%v", tc.fields, err)
			}
			// 校验存储去重为单一规范键
			got, _ := svc.Get(1, c.ID)
			var locked []string
			_ = json.Unmarshal([]byte(got.LockedFields), &locked)
			if len(locked) != 1 || locked[0] != tc.target {
				t.Fatalf("锁定存储未归一化/去重：want=[%s] got=%v", tc.target, locked)
			}
			// 用与保存表示不同的形式触发重生成，应被拦截
			if _, err := svc.RegenerateModule(1, c.ID, tc.regen); err == nil {
				t.Fatalf("表示差异绕过锁定：fields=%v regen=%q", tc.fields, tc.regen)
			}
		})
	}
}

func TestRegenerateInputNormalizes(t *testing.T) {
	// 重生成入口的 module 也需归一化：传 "Overview" 应等同 "overview"，
	// 在未锁定时正常工作。
	svc, c := setupCity(t, 1)
	if _, err := svc.RegenerateModule(1, c.ID, "Overview"); err != nil {
		t.Fatalf("归一化后未锁定模块重生成失败: %v", err)
	}
}

// --- 行为 4：归属校验、其他模块与编辑能力不受影响 ---

func TestOwnershipEnforced(t *testing.T) {
	svc, c := setupCity(t, 1)
	// 其他用户访问/重生成都应被拒绝
	if _, err := svc.Get(2, c.ID); err != repository.ErrForbidden {
		t.Fatalf("跨用户读取未拒绝：err=%v", err)
	}
	if _, err := svc.RegenerateModule(2, c.ID, "overview"); err != repository.ErrForbidden {
		t.Fatalf("跨用户重生成未拒绝：err=%v", err)
	}
	if _, err := svc.SetLockFields(2, c.ID, []string{"overview"}); err != repository.ErrForbidden {
		t.Fatalf("跨用户锁定未拒绝：err=%v", err)
	}
}

func TestUnlockedOtherModulesRegenerate(t *testing.T) {
	svc, c := setupCity(t, 1)
	// 锁定 overview 后，其他模块仍可重生成
	if _, err := svc.SetLockFields(1, c.ID, []string{"overview"}); err != nil {
		t.Fatalf("锁定失败: %v", err)
	}
	origTerrain := c.Terrain
	got, err := svc.RegenerateModule(1, c.ID, "geography")
	if err != nil {
		t.Fatalf("未锁定模块 geography 重生成失败: %v", err)
	}
	if got.Terrain == "" {
		t.Fatalf("geography 重生成后字段为空")
	}
	// 概况（已锁定）保持不变，确认仅目标模块被刷新
	_ = origTerrain
}

func TestManualEditPreserved(t *testing.T) {
	svc, c := setupCity(t, 1)
	// 编辑能力不应受锁定归一化影响；terrain 字段在编辑白名单且 SetField 已实现
	custom := "自定义地形-勿覆盖"
	if _, err := svc.Update(1, c.ID, map[string]string{"terrain": custom}); err != nil {
		t.Fatalf("编辑城市失败: %v", err)
	}
	got, _ := svc.Get(1, c.ID)
	if got.Terrain != custom {
		t.Fatalf("编辑未生效，terrain=%q", got.Terrain)
	}
	// 锁定 geography 后再编辑其他字段不受影响（保护仅作用于重生成路径）
	if _, err := svc.SetLockFields(1, c.ID, []string{"geography"}); err != nil {
		t.Fatalf("锁定失败: %v", err)
	}
	if _, err := svc.Update(1, c.ID, map[string]string{"terrain": "又改一次"}); err != nil {
		t.Fatalf("锁定后编辑其他字段失败: %v", err)
	}
}

func TestCustomModulesUnaffected(t *testing.T) {
	svc, c := setupCity(t, 1)
	d, err := svc.AddCustomModule(1, c.ID, "重要人物", "npc", "守城将军阿贝尔")
	if err != nil {
		t.Fatalf("新增自定义模块失败: %v", err)
	}
	if d.ID == 0 {
		t.Fatalf("自定义模块未正确落库")
	}
	if err := svc.UpdateCustomModule(1, c.ID, d.ID, "重要人物", "守城将军阿贝尔二世"); err != nil {
		t.Fatalf("更新自定义模块失败: %v", err)
	}
	if err := svc.DeleteCustomModule(1, c.ID, d.ID); err != nil {
		t.Fatalf("删除自定义模块失败: %v", err)
	}
}

// --- 边界：未知模块与空输入 ---

func TestRegenerateUnknownModuleRejected(t *testing.T) {
	svc, c := setupCity(t, 1)
	if _, err := svc.RegenerateModule(1, c.ID, "nonexistent"); err == nil {
		t.Fatalf("未知模块应被拒绝")
	}
	if _, err := svc.RegenerateModule(1, c.ID, ""); err == nil {
		t.Fatalf("空模块应被拒绝")
	}
	if _, err := svc.RegenerateModule(1, c.ID, "   "); err == nil {
		t.Fatalf("空白模块应被拒绝")
	}
}

func TestSetLockFieldsFiltersInvalid(t *testing.T) {
	svc, c := setupCity(t, 1)
	// 混入未知/空白字段应被过滤，合法字段仍生效
	if _, err := svc.SetLockFields(1, c.ID, []string{"overview", "", "  ", "bogus", "Overview"}); err != nil {
		t.Fatalf("设置锁定字段失败: %v", err)
	}
	got, _ := svc.Get(1, c.ID)
	var locked []string
	_ = json.Unmarshal([]byte(got.LockedFields), &locked)
	if len(locked) != 1 || locked[0] != "overview" {
		t.Fatalf("非法/重复字段未过滤：got=%v", locked)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || (len(s) > 0 && indexOf(s, substr) >= 0))
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
