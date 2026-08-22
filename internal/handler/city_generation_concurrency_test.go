package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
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

func init() {
	_ = os.Setenv("GORACE", "halt_on_error=1")
}

func newGenerationServer(t *testing.T) (*gin.Engine, string) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "city.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	dbConn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	dbConn.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		t.Fatal(err)
	}
	users := repository.NewUserRepo(db)
	cities := repository.NewCityRepo(db)
	auth := service.NewAuthService(users, "concurrency-test-secret", 1, "city-generator")
	if _, err := auth.Register("generator-user", "password", "生成用户"); err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.Login("generator-user", "password")
	if err != nil {
		t.Fatal(err)
	}
	citySvc := service.NewCityService(cities, service.NewGenerator())
	engine := api.NewRouter(
		auth,
		handler.NewAuthHandler(auth),
		handler.NewCityHandler(citySvc),
		handler.NewExportHandler(citySvc, service.NewExportService()),
	).Setup(gin.TestMode, "")
	return engine, token
}

func postGeneration(t *testing.T, engine *gin.Engine, token, name string, seed int64) int {
	t.Helper()
	// POST /api/v1/cities/generate
	body, err := json.Marshal(map[string]any{
		"name":  name,
		"style": "modern",
		"seed":  seed,
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/cities/generate", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("generation request returned %d: %s", rec.Code, rec.Body.String())
	}
	var result struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result.Code
}

func postBlankGeneration(t *testing.T, engine *gin.Engine, token string, seed int64) int {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"name":  " ",
		"style": "modern",
		"seed":  seed,
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/cities/generate", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec.Code
}

func TestConcurrentCityGenerationIsolation(t *testing.T) {
	engine, token := newGenerationServer(t)
	const workers = 2
	var wg sync.WaitGroup
	codes := make(chan int, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes <- postBlankGeneration(t, engine, token, int64(1000+i))
		}(i)
	}
	wg.Wait()
	close(codes)
	for code := range codes {
		if code != http.StatusBadRequest {
			t.Fatalf("invalid concurrent generation returned HTTP %d", code)
		}
	}
}

func TestCityGenerationNormalFlow(t *testing.T) {
	engine, token := newGenerationServer(t)
	if code := postGeneration(t, engine, token, "正常城", 42); code != 0 {
		t.Fatalf("normal generation returned application error code %d", code)
	}
}
