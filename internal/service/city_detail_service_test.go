package service

import (
	"errors"
	"path/filepath"
	"testing"

	"city-generator/internal/model"
	"city-generator/internal/repository"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newSvcDB(t *testing.T) *gorm.DB {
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

// seedCityWithDetail 写入一座城市及其自定义模块，返回城市与模块 ID。
func seedCityWithDetail(t *testing.T, db *gorm.DB, owner uint) (uint, uint) {
	t.Helper()
	city := &model.City{UserID: owner, Name: "雾城", Style: "medieval"}
	if err := db.Create(city).Error; err != nil {
		t.Fatalf("seed city: %v", err)
	}
	d := &model.CityDetail{CityID: city.ID, ModuleName: "重要人物", Content: "船长"}
	if err := db.Create(d).Error; err != nil {
		t.Fatalf("seed detail: %v", err)
	}
	return city.ID, d.ID
}

// 删除他人城市中的模块必须以权限错误失败，模块不得被删除。
func TestDeleteCustomModule_ForbiddenWhenNotOwner(t *testing.T) {
	db := newSvcDB(t)
	repo := repository.NewCityRepo(db)
	svc := NewCityService(repo, NewGenerator())

	cityID, mid := seedCityWithDetail(t, db, 10) // 城市属于 uid=10

	err := svc.DeleteCustomModule(20, cityID, mid) // uid=20 无权访问
	if err == nil {
		t.Fatalf("无权用户删除他人城市模块必须失败，实际返回 nil")
	}
	if !errors.Is(err, repository.ErrForbidden) {
		t.Fatalf("期望 ErrForbidden(403)，得到 %v", err)
	}

	// 模块必须仍在数据库中。
	city, err := repo.FindByID(cityID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if len(city.Details) != 1 {
		t.Fatalf("模块被误删，残留 %d 条", len(city.Details))
	}
}

// 目标模块不存在（或不属于该城市）必须明确失败，不得静默成功。
func TestDeleteCustomModule_NotFoundIsError(t *testing.T) {
	db := newSvcDB(t)
	repo := repository.NewCityRepo(db)
	svc := NewCityService(repo, NewGenerator())

	cityID, _ := seedCityWithDetail(t, db, 10)

	if err := svc.DeleteCustomModule(10, cityID, 999); err == nil {
		t.Fatalf("删除不存在的模块必须失败，不得静默成功")
	}
}

// 删除成功后，再次读取城市详情不应出现残留模块。
func TestDeleteCustomModule_NoResidueAfterDelete(t *testing.T) {
	db := newSvcDB(t)
	repo := repository.NewCityRepo(db)
	svc := NewCityService(repo, NewGenerator())

	cityID, mid := seedCityWithDetail(t, db, 10)

	if err := svc.DeleteCustomModule(10, cityID, mid); err != nil {
		t.Fatalf("删除自己的模块应成功，得到 %v", err)
	}

	// 通过城市详情接口再读：模块集合必须为空。
	city, err := repo.FindByID(cityID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if len(city.Details) != 0 {
		t.Fatalf("删除成功后仍有残留模块 %d 条", len(city.Details))
	}

	// 重复删除同一模块也应失败（已不存在），而非静默成功。
	if err := svc.DeleteCustomModule(10, cityID, mid); err == nil {
		t.Fatalf("重复删除已不存在的模块必须失败，不得静默成功")
	}
}
