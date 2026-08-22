package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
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

type cityLockResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type generatedCity struct {
	ID           uint   `json:"id"`
	History      string `json:"history"`
	LockedFields string `json:"locked_fields"`
}

func newCityLockServer(t *testing.T) (*gin.Engine, string) {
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
	auth := service.NewAuthService(users, "lock-regeneration-test-secret", 1, "city-generator")
	if _, err := auth.Register("lock-user", "password", "锁定用户"); err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.Login("lock-user", "password")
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

func cityRequest(t *testing.T, engine *gin.Engine, token string, method, path string, body any) (int, cityLockResponse) {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	var result cityLockResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("%s %s returned invalid JSON: %v (%s)", method, path, err, rec.Body.String())
	}
	return rec.Code, result
}

func generateCity(t *testing.T, engine *gin.Engine, token string) generatedCity {
	t.Helper()
	code, result := cityRequest(t, engine, token, http.MethodPost, "/api/v1/cities/generate", map[string]any{
		"name":  "锁定边界城",
		"style": "modern",
		"seed":  int64(314159),
	})
	if code != http.StatusOK || result.Code != 0 {
		t.Fatalf("generation returned HTTP %d, code %d, msg %q", code, result.Code, result.Msg)
	}
	var city generatedCity
	if err := json.Unmarshal(result.Data, &city); err != nil {
		t.Fatal(err)
	}
	if city.ID == 0 || city.History == "" {
		t.Fatalf("generated city missing id or history: %+v", city)
	}
	return city
}

func fetchCity(t *testing.T, engine *gin.Engine, token string, id uint) generatedCity {
	t.Helper()
	code, result := cityRequest(t, engine, token, http.MethodGet, "/api/v1/cities/"+itoa(id), nil)
	if code != http.StatusOK || result.Code != 0 {
		t.Fatalf("get city returned HTTP %d, code %d, msg %q", code, result.Code, result.Msg)
	}
	var city generatedCity
	if err := json.Unmarshal(result.Data, &city); err != nil {
		t.Fatal(err)
	}
	return city
}

func itoa(id uint) string {
	return strconv.FormatUint(uint64(id), 10)
}

func setLockedHistory(t *testing.T, engine *gin.Engine, token string, id uint) {
	t.Helper()
	// PUT /api/v1/cities/:id/lock
	code, result := cityRequest(t, engine, token, http.MethodPut, "/api/v1/cities/"+itoa(id)+"/lock", map[string]any{
		"fields": []string{" HISTORY ", "history", "History"},
	})
	if code != http.StatusOK || result.Code != 0 {
		t.Fatalf("lock returned HTTP %d, code %d, msg %q", code, result.Code, result.Msg)
	}
}

func regenerate(t *testing.T, engine *gin.Engine, token string, id uint, module string) (int, cityLockResponse) {
	t.Helper()
	// POST /api/v1/cities/:id/regenerate
	return cityRequest(t, engine, token, http.MethodPost, "/api/v1/cities/"+itoa(id)+"/regenerate", map[string]string{
		"module": module,
	})
}

func TestCityLockRegenerationBoundary(t *testing.T) {
	engine, token := newCityLockServer(t)
	city := generateCity(t, engine, token)
	setLockedHistory(t, engine, token, city.ID)

	for _, module := range []string{" history ", "history", "History"} {
		code, result := regenerate(t, engine, token, city.ID, module)
		if code == http.StatusOK && result.Code == 0 {
			t.Fatalf("locked history was regenerated for module %q", module)
		}
	}
	if after := fetchCity(t, engine, token, city.ID); after.History != city.History {
		t.Fatalf("locked history changed from %q to %q", city.History, after.History)
	}
}

func TestCityLockRegenerationNormalFlow(t *testing.T) {
	engine, token := newCityLockServer(t)
	city := generateCity(t, engine, token)
	code, result := regenerate(t, engine, token, city.ID, "economy")
	if code != http.StatusOK || result.Code != 0 {
		t.Fatalf("unlocked module regeneration returned HTTP %d, code %d, msg %q", code, result.Code, result.Msg)
	}
}
