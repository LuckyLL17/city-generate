package handler_test

import (
	"bytes"
	"encoding/json"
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

type moduleUpdateStack struct {
	engine *gin.Engine
	db     *gorm.DB
	token  string
	cityID uint
	detail *model.CityDetail
}

func newModuleUpdateStack(t *testing.T) moduleUpdateStack {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "modules.db")), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		t.Fatal(err)
	}
	users := repository.NewUserRepo(db)
	auth := service.NewAuthService(users, "module-update-secret", 72, "city-generator")
	user, err := auth.Register("module-user", "password", "模块用户")
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.Login("module-user", "password")
	if err != nil {
		t.Fatal(err)
	}
	cityRepo := repository.NewCityRepo(db)
	city := &model.City{UserID: user.ID, Name: "模块城市", Style: "modern", CustomNotes: "[]"}
	if err := cityRepo.Create(city); err != nil {
		t.Fatal(err)
	}
	detail := &model.CityDetail{CityID: city.ID, ModuleName: "旧模块", ModuleType: "custom", Content: "旧内容"}
	if err := cityRepo.AddDetail(detail); err != nil {
		t.Fatal(err)
	}
	citySvc := service.NewCityService(cityRepo, service.NewGenerator())
	engine := api.NewRouter(auth, handler.NewAuthHandler(auth), handler.NewCityHandler(citySvc), handler.NewExportHandler(citySvc, service.NewExportService())).Setup(gin.TestMode, "")
	return moduleUpdateStack{engine: engine, db: db, token: token, cityID: city.ID, detail: detail}
}

func updateModuleRequest(t *testing.T, stack moduleUpdateStack, cityID, detailID uint, name, content string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"name": name, "content": content})
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/cities/%d/modules/%d", cityID, detailID), bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+stack.token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	stack.engine.ServeHTTP(rec, req)
	return rec
}

func updateResponseCode(t *testing.T, rec *httptest.ResponseRecorder) int {
	t.Helper()
	var body struct{ Code int `json:"code"` }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Code
}

func TestCustomModuleUpdateOwnershipAndResult(t *testing.T) {
	stack := newModuleUpdateStack(t)

	rec := updateModuleRequest(t, stack, stack.cityID, stack.detail.ID, "新模块", "新内容")
	if rec.Code != http.StatusOK || updateResponseCode(t, rec) != 0 {
		t.Fatalf("normal module update failed: HTTP %d body=%s", rec.Code, rec.Body.String())
	}
	var got model.CityDetail
	if err := stack.db.First(&got, stack.detail.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.ModuleName != "新模块" || got.Content != "新内容" || got.ModuleType != "custom" {
		t.Fatalf("normal update changed unexpected fields: %+v", got)
	}

	rec = updateModuleRequest(t, stack, stack.cityID, stack.detail.ID+1000, "不存在", "不得写入")
	if rec.Code == http.StatusOK && updateResponseCode(t, rec) == 0 {
		t.Fatalf("missing module update unexpectedly succeeded: %s", rec.Body.String())
	}

	otherCity := &model.City{UserID: 999, Name: "他人城市", Style: "modern", CustomNotes: "[]"}
	if err := stack.db.Create(otherCity).Error; err != nil {
		t.Fatal(err)
	}
	rec = updateModuleRequest(t, stack, otherCity.ID, stack.detail.ID, "越权", "不得写入")
	if rec.Code == http.StatusOK && updateResponseCode(t, rec) == 0 {
		t.Fatalf("mismatched city update unexpectedly succeeded: %s", rec.Body.String())
	}

	if err := stack.db.First(&got, stack.detail.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.ModuleName != "新模块" || got.Content != "新内容" {
		t.Fatalf("failed updates changed the module: %+v", got)
	}
}
