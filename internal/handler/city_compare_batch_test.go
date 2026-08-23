package handler_test

import (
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
)

type cityCompareStack struct {
	router *gin.Engine
	token  string
	cities []*model.City
	other  *model.City
}

func newCityCompareStack(t *testing.T) cityCompareStack {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "compare.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		t.Fatal(err)
	}

	users := repository.NewUserRepo(db)
	auth := service.NewAuthService(users, "compare-secret", 24, "city-generator")
	owner, err := auth.Register("compare-owner", "password", "对比用户")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Register("compare-other", "password", "其他用户"); err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.Login("compare-owner", "password")
	if err != nil {
		t.Fatal(err)
	}

	repo := repository.NewCityRepo(db)
	owned := make([]*model.City, 0, 5)
	for i := 1; i <= 5; i++ {
		city := &model.City{UserID: owner.ID, Name: fmt.Sprintf("对比城市%d", i), Style: "modern"}
		if err := repo.Create(city); err != nil {
			t.Fatal(err)
		}
		owned = append(owned, city)
	}
	other := &model.City{UserID: owner.ID + 1, Name: "无权城市", Style: "modern"}
	if err := repo.Create(other); err != nil {
		t.Fatal(err)
	}

	citySvc := service.NewCityService(repo, service.NewGenerator())
	router := api.NewRouter(
		auth,
		handler.NewAuthHandler(auth),
		handler.NewCityHandler(citySvc),
		handler.NewExportHandler(citySvc, service.NewExportService()),
	).Setup(gin.TestMode, "")
	return cityCompareStack{router: router, token: token, cities: owned, other: other}
}

func compareRequest(t *testing.T, stack cityCompareStack, ids string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cities/compare?ids="+ids, nil)
	req.Header.Set("Authorization", "Bearer "+stack.token)
	rec := httptest.NewRecorder()
	stack.router.ServeHTTP(rec, req)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("解析响应失败: %v; body=%s", err, rec.Body.String())
	}
	return rec.Code, body
}

func cityIDs(cities []*model.City) string {
	ids := ""
	for i, city := range cities {
		if i > 0 {
			ids += ","
		}
		ids += fmt.Sprintf("%d", city.ID)
	}
	return ids
}

func TestCityCompareBatchOwnershipAndCompleteness(t *testing.T) {
	stack := newCityCompareStack(t)

	code, body := compareRequest(t, stack, cityIDs(stack.cities[:2]))
	if code != http.StatusOK {
		t.Fatalf("正常对比应成功，实际 %d；body=%v", code, body)
	}
	data, ok := body["data"].([]any)
	if !ok || len(data) != 2 {
		t.Fatalf("正常对比应返回两个城市，得到 %v", body["data"])
	}

	code, _ = compareRequest(t, stack, fmt.Sprintf("%d,not-a-city", stack.cities[0].ID))
	if code == http.StatusOK {
		t.Fatal("包含非法标识的批量请求不得返回成功")
	}

	code, _ = compareRequest(t, stack, fmt.Sprintf("%d,%d", stack.cities[0].ID, stack.other.ID))
	if code == http.StatusOK {
		t.Fatal("包含无权城市的批量请求不得返回部分成功")
	}

	code, _ = compareRequest(t, stack, fmt.Sprintf("%d,999999", stack.cities[0].ID))
	if code == http.StatusOK {
		t.Fatal("包含不存在城市的批量请求不得返回部分成功")
	}

	code, body = compareRequest(t, stack, cityIDs(stack.cities))
	if code != http.StatusOK {
		t.Fatalf("完整的五城市对比应成功，实际 %d", code)
	}
	data, ok = body["data"].([]any)
	if !ok || len(data) != len(stack.cities) {
		t.Fatalf("完整请求应返回全部五个城市，得到 %v", body["data"])
	}
}
