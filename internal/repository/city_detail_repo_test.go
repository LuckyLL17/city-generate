package repository

import (
	"errors"
	"path/filepath"
	"testing"

	"city-generator/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// newTestDB 构建一座临时文件 SQLite，并迁移全部相关表。
// 每个测试独占一个文件，避免共享内存库导致的跨用例冲突。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := filepath.Join(t.TempDir(), "test.db")
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	return db
}

func TestDeleteDetail_CityMismatchMustFail(t *testing.T) {
	db := newTestDB(t)
	r := NewCityRepo(db)

	// 模块属于城市 1，却以城市 2 的身份删除：必须失败，不得静默成功。
	if err := db.Create(&model.City{ID: 1, UserID: 10, Name: "雾城", Style: "medieval"}).Error; err != nil {
		t.Fatalf("seed city: %v", err)
	}
	if err := db.Create(&model.CityDetail{ID: 7, CityID: 1, ModuleName: "重要人物", Content: "..."}).Error; err != nil {
		t.Fatalf("seed detail: %v", err)
	}

	err := r.DeleteDetail(7, 2)
	if err == nil {
		t.Fatalf("期望因城市不匹配而失败，实际返回 nil（静默成功）")
	}
	if !errors.Is(err, ErrCityNotFound) {
		t.Fatalf("期望 ErrCityNotFound，得到 %v", err)
	}

	// 模块必须仍然存在——数据库结果与响应一致。
	var got model.CityDetail
	if err := db.First(&got, 7).Error; err != nil {
		t.Fatalf("模块不应被误删: %v", err)
	}
}

func TestDeleteDetail_NotFoundMustFail(t *testing.T) {
	db := newTestDB(t)
	r := NewCityRepo(db)

	if err := db.Create(&model.City{ID: 1, UserID: 10, Name: "雾城", Style: "medieval"}).Error; err != nil {
		t.Fatalf("seed city: %v", err)
	}

	err := r.DeleteDetail(999, 1)
	if err == nil {
		t.Fatalf("目标模块不存在时必须明确失败，不得静默成功")
	}
	if !errors.Is(err, ErrCityNotFound) {
		t.Fatalf("期望 ErrCityNotFound，得到 %v", err)
	}
}

func TestDeleteDetail_OwnerDeletesOwnModule(t *testing.T) {
	db := newTestDB(t)
	r := NewCityRepo(db)

	if err := db.Create(&model.City{ID: 1, UserID: 10, Name: "雾城", Style: "medieval"}).Error; err != nil {
		t.Fatalf("seed city: %v", err)
	}
	if err := db.Create(&model.CityDetail{ID: 7, CityID: 1, ModuleName: "重要人物", Content: "..."}).Error; err != nil {
		t.Fatalf("seed detail: %v", err)
	}

	if err := r.DeleteDetail(7, 1); err != nil {
		t.Fatalf("删除自己的模块应成功，得到 %v", err)
	}
}
