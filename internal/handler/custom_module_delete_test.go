package handler_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"city-generator/api"
	"city-generator/internal/handler"
	"city-generator/internal/model"
	"city-generator/internal/repository"
	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type moduleDeleteStack struct {
	engine      *gin.Engine
	db          *gorm.DB
	token       string
	city        *model.City
	module      *model.CityDetail
	foreignCity *model.City
	foreign     *model.CityDetail
}

func newModuleDeleteStack(t *testing.T) moduleDeleteStack {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "delete-modules.db")), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		t.Fatal(err)
	}
	users := repository.NewUserRepo(db)
	auth := service.NewAuthService(users, "module-delete-secret", 72, "city-generator")
	user, err := auth.Register("delete-user", "password", "删除用户")
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.Login("delete-user", "password")
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewCityRepo(db)
	city := &model.City{UserID: user.ID, Name: "当前城市", Style: "modern", CustomNotes: "[]"}
	if err := repo.Create(city); err != nil {
		t.Fatal(err)
	}
	module := &model.CityDetail{CityID: city.ID, ModuleName: "待删模块", ModuleType: "custom", Content: "当前内容"}
	if err := repo.AddDetail(module); err != nil {
		t.Fatal(err)
	}
	foreignCity := &model.City{UserID: user.ID + 100, Name: "他人城市", Style: "modern", CustomNotes: "[]"}
	if err := db.Create(foreignCity).Error; err != nil {
		t.Fatal(err)
	}
	foreign := &model.CityDetail{CityID: foreignCity.ID, ModuleName: "他人模块", ModuleType: "custom", Content: "不得删除"}
	if err := repo.AddDetail(foreign); err != nil {
		t.Fatal(err)
	}
	citySvc := service.NewCityService(repo, service.NewGenerator())
	engine := api.NewRouter(auth, handler.NewAuthHandler(auth), handler.NewCityHandler(citySvc), handler.NewExportHandler(citySvc, service.NewExportService())).Setup(gin.TestMode, "")
	return moduleDeleteStack{engine: engine, db: db, token: token, city: city, module: module, foreignCity: foreignCity, foreign: foreign}
}

func deleteModuleRequest(t *testing.T, stack moduleDeleteStack, cityID, moduleID uint) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/cities/%d/modules/%d", cityID, moduleID), nil)
	req.Header.Set("Authorization", "Bearer "+stack.token)
	rec := httptest.NewRecorder()
	stack.engine.ServeHTTP(rec, req)
	return rec
}

func moduleExists(t *testing.T, db *gorm.DB, id uint) bool {
	t.Helper()
	var detail model.CityDetail
	err := db.First(&detail, id).Error
	if err == nil {
		return true
	}
	if err == gorm.ErrRecordNotFound {
		return false
	}
	t.Fatal(err)
	return false
}

func TestCustomModuleDeleteOwnershipAndResult(t *testing.T) {
	stack := newModuleDeleteStack(t)

	rec := deleteModuleRequest(t, stack, stack.city.ID, stack.module.ID+1000)
	if rec.Code == http.StatusOK {
		t.Fatalf("missing module delete unexpectedly succeeded: %s", rec.Body.String())
	}
	if !moduleExists(t, stack.db, stack.module.ID) {
		t.Fatal("missing-module request changed the existing module")
	}

	rec = deleteModuleRequest(t, stack, stack.city.ID, stack.foreign.ID)
	if rec.Code == http.StatusOK {
		t.Fatalf("mismatched city delete unexpectedly succeeded: %s", rec.Body.String())
	}
	if !moduleExists(t, stack.db, stack.foreign.ID) {
		t.Fatal("mismatched city request deleted another city's module")
	}

	rec = deleteModuleRequest(t, stack, stack.foreignCity.ID, stack.foreign.ID)
	if rec.Code == http.StatusOK {
		t.Fatalf("foreign city delete unexpectedly succeeded: %s", rec.Body.String())
	}
	if !moduleExists(t, stack.db, stack.foreign.ID) {
		t.Fatal("foreign-city request deleted a protected module")
	}

	rec = deleteModuleRequest(t, stack, stack.city.ID, stack.module.ID)
	if rec.Code != http.StatusOK {
		t.Fatalf("normal module delete failed: HTTP %d body=%s", rec.Code, rec.Body.String())
	}
	if moduleExists(t, stack.db, stack.module.ID) {
		t.Fatal("successful delete left a module visible in city details")
	}
}
