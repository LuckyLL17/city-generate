package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"city-generator/api"
	"city-generator/internal/handler"
	"city-generator/internal/model"
	"city-generator/internal/repository"
	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type moduleUpdateFixture struct {
	engine *gin.Engine
	db     *gorm.DB
	token  string
	cityA  *model.City
	cityB  *model.City
	detail *model.CityDetail
}

func newModuleUpdateFixture(t *testing.T) *moduleUpdateFixture {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "module-update.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	userRepo := repository.NewUserRepo(db)
	cityRepo := repository.NewCityRepo(db)
	authSvc := service.NewAuthService(userRepo, "module-update-secret", 72, "module-update")
	user, err := authSvc.Register("module-owner", "module-password", "Owner")
	if err != nil {
		t.Fatalf("register user: %v", err)
	}

	citySvc := service.NewCityService(cityRepo, service.NewGenerator())
	cityA, err := citySvc.Generate(user.ID, "Alpha", "modern", 101)
	if err != nil {
		t.Fatalf("create first city: %v", err)
	}
	cityB, err := citySvc.Generate(user.ID, "Beta", "modern", 202)
	if err != nil {
		t.Fatalf("create second city: %v", err)
	}
	detail := &model.CityDetail{
		CityID:     cityB.ID,
		ModuleName: "Original Module",
		ModuleType: "event",
		Content:    "Original content",
	}
	if err := cityRepo.AddDetail(detail); err != nil {
		t.Fatalf("create module: %v", err)
	}

	token, _, err := authSvc.Login("module-owner", "module-password")
	if err != nil {
		t.Fatalf("login user: %v", err)
	}

	authHandler := handler.NewAuthHandler(authSvc)
	cityHandler := handler.NewCityHandler(citySvc)
	exportHandler := handler.NewExportHandler(citySvc, service.NewExportService())
	engine := api.NewRouter(authSvc, authHandler, cityHandler, exportHandler).Setup("test", "")
	return &moduleUpdateFixture{
		engine: engine,
		db:     db,
		token:  token,
		cityA:  cityA,
		cityB:  cityB,
		detail: detail,
	}
}

func (f *moduleUpdateFixture) updateModule(t *testing.T, cityID, detailID uint, name, content string) *httptest.ResponseRecorder {
	t.Helper()
	// PUT /api/v1/cities/:id/modules/:mid
	body := fmt.Sprintf(`{"name":%q,"content":%q}`, name, content)
	req := httptest.NewRequest(
		http.MethodPut,
		fmt.Sprintf("/api/v1/cities/%d/modules/%d", cityID, detailID),
		strings.NewReader(body),
	)
	req.Header.Set("Authorization", "Bearer "+f.token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	f.engine.ServeHTTP(rec, req)
	return rec
}

func (f *moduleUpdateFixture) reloadDetail(t *testing.T) model.CityDetail {
	t.Helper()
	var detail model.CityDetail
	if err := f.db.First(&detail, f.detail.ID).Error; err != nil {
		t.Fatalf("reload module: %v", err)
	}
	return detail
}

func TestCustomModuleUpdateBoundary(t *testing.T) {
	t.Run("cross-city module", func(t *testing.T) {
		fixture := newModuleUpdateFixture(t)
		rec := fixture.updateModule(t, fixture.cityA.ID, fixture.detail.ID, "Hijacked", "Changed from another city")
		if rec.Code == http.StatusOK {
			t.Fatalf("cross-city module update unexpectedly succeeded")
		}
		detail := fixture.reloadDetail(t)
		if detail.ModuleName != "Original Module" || detail.Content != "Original content" {
			t.Fatalf("cross-city module was modified")
		}
	})

	t.Run("missing module", func(t *testing.T) {
		fixture := newModuleUpdateFixture(t)
		rec := fixture.updateModule(t, fixture.cityA.ID, 999999, "Missing", "Missing content")
		if rec.Code == http.StatusOK {
			t.Fatalf("missing module unexpectedly succeeded")
		}
	})
}

func TestCustomModuleUpdateNormalFlow(t *testing.T) {
	fixture := newModuleUpdateFixture(t)
	rec := fixture.updateModule(t, fixture.cityB.ID, fixture.detail.ID, "Updated Module", "Updated content")
	if rec.Code != http.StatusOK {
		t.Fatalf("normal module update failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	detail := fixture.reloadDetail(t)
	if detail.ModuleName != "Updated Module" || detail.Content != "Updated content" {
		t.Fatalf("normal module update did not persist changes")
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}
