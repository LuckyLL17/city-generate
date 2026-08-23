package service

import (
	"strconv"
	"sync"
	"testing"

	"city-generator/internal/model"
	"city-generator/internal/repository"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newTestCityService(t *testing.T) *CityService {
	t.Helper()
	// cache=shared 让同一进程内连接共享内存库；busy_timeout 让并发读写等待而非报错。
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared&_pragma=busy_timeout(5000)"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开内存数据库失败: %v", err)
	}
	t.Cleanup(func() { sqlDB, _ := db.DB(); _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.City{}, &model.CityDetail{}); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	repo := repository.NewCityRepo(db)
	gen := NewGenerator()
	return NewCityService(repo, gen)
}

func TestAddNoteConcurrentAllRetained(t *testing.T) {
	svc := newTestCityService(t)

	city, err := svc.Generate(1, "晨曦之城", "medieval", 42)
	if err != nil {
		t.Fatalf("生成城市失败: %v", err)
	}

	const n = 50
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = svc.AddNote(1, city.ID, title(i), body(i))
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("第 %d 条备注追加失败: %v", i, err)
		}
	}

	got, err := svc.Get(1, city.ID)
	if err != nil {
		t.Fatalf("读取城市详情失败: %v", err)
	}
	notes := decodeNotes(got.CustomNotes)
	if len(notes) != n {
		t.Fatalf("备注数量不完整: got %d, want %d", len(notes), n)
	}
	seen := map[string]bool{}
	for _, nt := range notes {
		seen[nt.Title] = true
	}
	for i := 0; i < n; i++ {
		if !seen[title(i)] {
			t.Fatalf("第 %d 条备注丢失: %q", i, title(i))
		}
	}
}

func title(i int) string { return "灵感" + strconv.Itoa(i) }
func body(i int) string  { return "正文" + strconv.Itoa(i) }

// TestAddNoteSingleRetainsAndQuery 验证单条备注追加后，读取城市详情能完整拿到该备注。
func TestAddNoteSingleRetainsAndQuery(t *testing.T) {
	svc := newTestCityService(t)
	city, err := svc.Generate(1, "雾都", "cyberpunk", 7)
	if err != nil {
		t.Fatalf("生成城市失败: %v", err)
	}
	wantName := city.Name

	if _, err := svc.AddNote(1, city.ID, "灵感A", "霓虹下的雨"); err != nil {
		t.Fatalf("追加备注失败: %v", err)
	}

	got, err := svc.Get(1, city.ID)
	if err != nil {
		t.Fatalf("读取城市详情失败: %v", err)
	}
	// 正常查询流程不受影响：城市名称等其它字段保持不变。
	if got.Name != wantName {
		t.Fatalf("城市名称被改动: got %q, want %q", got.Name, wantName)
	}
	notes := decodeNotes(got.CustomNotes)
	if len(notes) != 1 || notes[0].Title != "灵感A" || notes[0].Body != "霓虹下的雨" {
		t.Fatalf("备注查询不完整: %+v", notes)
	}
}

// TestAddNoteConcurrentKeepsOtherFields 验证并发追加备注不会覆盖城市的其他字段。
func TestAddNoteConcurrentKeepsOtherFields(t *testing.T) {
	svc := newTestCityService(t)
	city, err := svc.Generate(1, "蒸汽港", "steampunk", 11)
	if err != nil {
		t.Fatalf("生成城市失败: %v", err)
	}
	wantName := city.Name
	wantTags := city.Tags

	const n = 30
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = svc.AddNote(1, city.ID, title(i), body(i))
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("第 %d 条备注追加失败: %v", i, err)
		}
	}

	got, err := svc.Get(1, city.ID)
	if err != nil {
		t.Fatalf("读取城市详情失败: %v", err)
	}
	if got.Name != wantName {
		t.Fatalf("城市名称被并发追加覆盖: got %q, want %q", got.Name, wantName)
	}
	if got.Tags != wantTags {
		t.Fatalf("城市标签被并发追加覆盖: got %q, want %q", got.Tags, wantTags)
	}
	if len(decodeNotes(got.CustomNotes)) != n {
		t.Fatalf("备注数量不完整: got %d, want %d", len(decodeNotes(got.CustomNotes)), n)
	}
}
