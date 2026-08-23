package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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
	"gorm.io/gorm/logger"
)

type generationResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type generatedCity struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Style string `json:"style"`
	Seed  int64  `json:"seed"`
}

func newGenerationServer(t *testing.T) (*gin.Engine, string) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "city.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	conn.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		t.Fatal(err)
	}

	users := repository.NewUserRepo(db)
	cities := repository.NewCityRepo(db)
	auth := service.NewAuthService(users, "generation-concurrency-secret", 1, "city-generator")
	if _, err := auth.Register("generation-user", "password", "并发用户"); err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.Login("generation-user", "password")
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

func generationRequest(t *testing.T, engine *gin.Engine, token, name, style string, seed int64) (int, generationResponse, error) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"name": name, "style": style, "seed": seed})
	if err != nil {
		return 0, generationResponse{}, err
	}
	// POST /api/v1/cities/generate
	req := httptest.NewRequest(http.MethodPost, "/api/v1/cities/generate", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	var result generationResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		return rec.Code, generationResponse{}, fmt.Errorf("generation returned invalid JSON: %v (%s)", err, rec.Body.String())
	}
	return rec.Code, result, nil
}

func TestConcurrentGenerationIsolation(t *testing.T) {
	engine, token := newGenerationServer(t)
	const requestCount = 8
	start := make(chan struct{})
	errs := make(chan error, requestCount)
	var wg sync.WaitGroup
	styles := []string{"modern", "medieval", "cyberpunk", "steampunk"}

	for i := 0; i < requestCount; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			name := fmt.Sprintf("并发城-%02d", i)
			style := styles[i%len(styles)]
			seed := int64(7000 + i)
			code, result, err := generationRequest(t, engine, token, name, style, seed)
			if err != nil {
				errs <- err
				return
			}
			if code != http.StatusOK || result.Code != 0 {
				errs <- fmt.Errorf("request %d failed with HTTP %d code %d: %s", i, code, result.Code, result.Msg)
				return
			}
			var city generatedCity
			if err := json.Unmarshal(result.Data, &city); err != nil {
				errs <- fmt.Errorf("request %d returned invalid city: %w", i, err)
				return
			}
			if city.ID == 0 || city.Name != name || city.Style != style || city.Seed != seed {
				errs <- fmt.Errorf("request %d returned mismatched city: %+v, want name=%q style=%q seed=%d", i, city, name, style, seed)
			}
		}()
	}

	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestSingleGenerationFlow(t *testing.T) {
	engine, token := newGenerationServer(t)
	code, result, err := generationRequest(t, engine, token, "单请求城市", "modern", 8101)
	if err != nil {
		t.Fatal(err)
	}
	if code != http.StatusOK || result.Code != 0 {
		t.Fatalf("single generation failed with HTTP %d code %d: %s", code, result.Code, result.Msg)
	}
	var city generatedCity
	if err := json.Unmarshal(result.Data, &city); err != nil {
		t.Fatal(err)
	}
	if city.ID == 0 || city.Name != "单请求城市" || city.Style != "modern" || city.Seed != 8101 {
		t.Fatalf("single generation returned unexpected city: %+v", city)
	}
}
