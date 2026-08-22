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

type compareResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type compareCity struct {
	ID uint `json:"id"`
}

func newCompareServer(t *testing.T) (*gin.Engine, string, string) {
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
	auth := service.NewAuthService(users, "compare-boundary-test-secret", 1, "city-generator")
	if _, err := auth.Register("compare-user-a", "password", "对比用户A"); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Register("compare-user-b", "password", "对比用户B"); err != nil {
		t.Fatal(err)
	}
	tokenA, _, err := auth.Login("compare-user-a", "password")
	if err != nil {
		t.Fatal(err)
	}
	tokenB, _, err := auth.Login("compare-user-b", "password")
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
	return engine, tokenA, tokenB
}

func compareRequest(t *testing.T, engine *gin.Engine, token string, ids string) (int, compareResponse) {
	t.Helper()
	// GET /api/v1/cities/compare
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cities/compare?ids="+ids, bytes.NewReader(nil))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	var result compareResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("compare returned invalid JSON: %v (%s)", err, rec.Body.String())
	}
	return rec.Code, result
}

func generateCompareCity(t *testing.T, engine *gin.Engine, token string, name string, seed int64) compareCity {
	t.Helper()
	body, err := json.Marshal(map[string]any{"name": name, "style": "modern", "seed": seed})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/cities/generate", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("generation returned HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var result compareResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	var city compareCity
	if err := json.Unmarshal(result.Data, &city); err != nil {
		t.Fatal(err)
	}
	if city.ID == 0 {
		t.Fatal("generated city has no id")
	}
	return city
}

func compareIDs(ids ...uint) string {
	out := ""
	for i, id := range ids {
		if i > 0 {
			out += ","
		}
		out += strconv.FormatUint(uint64(id), 10)
	}
	return out
}

func TestCityCompareBoundary(t *testing.T) {
	engine, tokenA, tokenB := newCompareServer(t)
	own := generateCompareCity(t, engine, tokenA, "对比自有城", 11)
	foreign := generateCompareCity(t, engine, tokenB, "对比他人城", 22)

	code, result := compareRequest(t, engine, tokenA, compareIDs(own.ID, foreign.ID))
	if code == http.StatusOK && result.Code == 0 {
		t.Fatalf("compare accepted a city outside the current user's ownership")
	}

	code, result = compareRequest(t, engine, tokenA, compareIDs(own.ID, 999999))
	if code == http.StatusOK && result.Code == 0 {
		t.Fatalf("compare accepted a missing city and returned a partial success")
	}
}

func TestCityCompareNormalFlow(t *testing.T) {
	engine, tokenA, _ := newCompareServer(t)
	first := generateCompareCity(t, engine, tokenA, "对比城一", 31)
	second := generateCompareCity(t, engine, tokenA, "对比城二", 32)
	code, result := compareRequest(t, engine, tokenA, compareIDs(first.ID, second.ID))
	if code != http.StatusOK || result.Code != 0 {
		t.Fatalf("normal compare returned HTTP %d, code %d, msg %q", code, result.Code, result.Msg)
	}
	var cities []compareCity
	if err := json.Unmarshal(result.Data, &cities); err != nil {
		t.Fatal(err)
	}
	if len(cities) != 2 {
		t.Fatalf("normal compare returned %d cities, want 2", len(cities))
	}
}
