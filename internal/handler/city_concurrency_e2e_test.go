package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"city-generator/internal/middleware"
	"city-generator/internal/model"
	"city-generator/internal/repository"
	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// buildTestEngine 装配与 main.go 一致的真实服务栈，用于端到端测试。
// 使用文件 SQLite（WAL + busy_timeout + 单连接），复现生产并发环境。
func buildTestEngine(t *testing.T) (*gin.Engine, *repository.CityRepo, *service.AuthService, func()) {
	t.Helper()
	dsn := fmt.Sprintf("%s/e2e_%s.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)",
		t.TempDir(), strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	cleanup := func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}

	userRepo := repository.NewUserRepo(db)
	cityRepo := repository.NewCityRepo(db)
	authSvc := service.NewAuthService(userRepo, "test-secret", 72, "test")
	genSvc := service.NewGenerator()
	citySvc := service.NewCityService(cityRepo, genSvc)

	cityH := NewCityHandler(citySvc)
	authH := NewAuthHandler(authSvc)

	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(gin.Recovery())
	v1 := e.Group("/api/v1")
	v1.POST("/auth/register", authH.Register)
	v1.POST("/auth/login", authH.Login)
	cities := v1.Group("/cities")
	cities.Use(middleware.Auth(authSvc))
	cities.POST("/generate", cityH.Generate)
	cities.GET("/:id", cityH.Get)
	cities.POST("/:id/regenerate", cityH.Regenerate)
	return e, cityRepo, authSvc, cleanup
}

func registerAndLogin(t *testing.T, e *gin.Engine, username, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"username": username, "password": password, "nickname": "n"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("register status %d: %s", w.Code, w.Body.String())
	}
	body, _ = json.Marshal(map[string]string{"username": username, "password": password})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	e.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("login status %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Data.Token == "" {
		t.Fatalf("no token in login response: %s", w.Body.String())
	}
	return resp.Data.Token
}

func generateCity(t *testing.T, e *gin.Engine, token, name, style string, seed int64) map[string]any {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"name": name, "style": style, "seed": seed})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/cities/generate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("generate status %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal generate: %v body=%s", err, w.Body.String())
	}
	return resp.Data
}

func regenerate(t *testing.T, e *gin.Engine, token string, id float64, module string) map[string]any {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"module": module})
	path := fmt.Sprintf("/api/v1/cities/%v/regenerate", uint(id))
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("regenerate status %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data map[string]any `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return resp.Data
}

// TestGenerateEndpointConcurrentIsolation 通过真实 HTTP 栈并发生成多个城市，
// 验证：每个请求落库的城市与其请求的 name/style/seed 一致，且各模块内容与
// 该 (name,style,seed) 的确定性基准逐字段匹配（未被其它请求污染）。
func TestGenerateEndpointConcurrentIsolation(t *testing.T) {
	e, cityRepo, authSvc, cleanup := buildTestEngine(t)
	defer cleanup()
	token := registerAndLogin(t, e, "writer", "password123")

	uid, _ := authSvc.ParseToken(token)
	cases := []struct {
		name, style string
		seed        int64
	}{
		{"晨曦之城", "medieval", 1001},
		{"霓虹都市", "cyberpunk", 2002},
		{"齿轮炉城", "steampunk", 3003},
		{"滨海新都会", "modern", 4004},
		{"雾城", "medieval", 5005},
		{"数据枢纽", "cyberpunk", 6006},
	}

	// 1) 先单线程生成一组基准（直接走服务层）。
	baseline := make([]map[string]any, len(cases))
	for i, cs := range cases {
		// 使用独立的 service 实例生成基准，避免与 handler 路径共享任何状态。
		g := service.NewGenerator()
		c, err := g.Generate(cs.name, cs.style, cs.seed, nil)
		if err != nil {
			t.Fatalf("baseline %d: %v", i, err)
		}
		baseline[i] = cityToMap(c)
	}

	// 2) 并发通过 HTTP 生成。
	httpResults := make([]map[string]any, len(cases))
	var wg sync.WaitGroup
	for i, cs := range cases {
		wg.Add(1)
		go func(i int, cs struct{ name, style string; seed int64 }) {
			defer wg.Done()
			httpResults[i] = generateCity(t, e, token, cs.name, cs.style, cs.seed)
		}(i, cs)
	}
	wg.Wait()

	// 3) 校验：身份字段与基准一致；各模块内容与基准逐字段一致。
	for i, cs := range cases {
		got := httpResults[i]
		if got["name"] != cs.name {
			t.Fatalf("case %d name swapped: got %v want %s", i, got["name"], cs.name)
		}
		if got["style"] != cs.style {
			t.Fatalf("case %d style swapped: got %v want %s", i, got["style"], cs.style)
		}
		if seedNum(got["seed"]) != cs.seed {
			t.Fatalf("case %d seed swapped: got %v want %d", i, got["seed"], cs.seed)
		}
		b := baseline[i]
		for _, fld := range []string{"aliases", "history", "districts", "landmarks", "residents", "economy", "transport", "social_classes", "current_conflicts", "atmosphere"} {
			if got[fld] != b[fld] {
				t.Fatalf("case %d field %s polluted by concurrent request", i, fld)
			}
		}
	}

	// 4) 持久化校验：落库的 city 数量与请求数一致，且每个城市归属当前用户。
	list, total, err := cityRepo.List(uid, 1, 100, "", "")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != int64(len(cases)) {
		t.Fatalf("expected %d persisted cities, got %d", len(cases), total)
	}
	if len(list) != len(cases) {
		t.Fatalf("expected %d list rows, got %d", len(cases), len(list))
	}
	for _, c := range list {
		if c.UserID != uid {
			t.Fatalf("city %d owner mismatch: got %d want %d", c.ID, c.UserID, uid)
		}
	}
}

// TestRegenerateEndpointConcurrentIsolation 并发对多个城市的不同模块重生成，
// 验证：每次重生成只改动目标模块，保留身份字段与其它未锁定模块。
func TestRegenerateEndpointConcurrentIsolation(t *testing.T) {
	e, _, _, cleanup := buildTestEngine(t)
	defer cleanup()
	token := registerAndLogin(t, e, "writer2", "password123")

	type seed struct {
		name, style, module string
		seed                int64
	}
	cases := []seed{
		{"晨曦之城", "medieval", "history", 1001},
		{"霓虹都市", "cyberpunk", "districts", 2002},
		{"齿轮炉城", "steampunk", "landmarks", 3003},
		{"滨海新都会", "modern", "economy", 4004},
		{"雾城", "medieval", "atmosphere", 5005},
	}

	// 先顺序生成城市，拿到 id 与各模块的初始内容。
	ids := make([]float64, len(cases))
	initial := make([]map[string]any, len(cases))
	for i, cs := range cases {
		c := generateCity(t, e, token, cs.name, cs.style, cs.seed)
		ids[i] = c["id"].(float64)
		initial[i] = c
	}

	// 并发重生成不同城市的不同模块。
	var wg sync.WaitGroup
	regenResults := make([]map[string]any, len(cases))
	for i, cs := range cases {
		wg.Add(1)
		go func(i int, cs seed) {
			defer wg.Done()
			regenResults[i] = regenerate(t, e, token, ids[i], cs.module)
		}(i, cs)
	}
	wg.Wait()

	for i, cs := range cases {
		got := regenResults[i]
		// 身份字段不被重生成改动。
		if got["name"] != cs.name || got["style"] != cs.style {
			t.Fatalf("case %d identity changed by regenerate", i)
		}
		if seedNum(got["seed"]) != cs.seed {
			t.Fatalf("case %d seed changed by regenerate", i)
		}
		// 目标模块应已变化（这些模块模板充分，必变）。
		if got[cs.module] == initial[i][cs.module] {
			t.Fatalf("case %d module %s did not change", i, cs.module)
		}
		// 抽检：非目标模块 history/atmosphere 之一（与 cs.module 不同者）应保持不变。
		for _, fld := range []string{"history", "atmosphere", "districts"} {
			if fld == cs.module {
				continue
			}
			if got[fld] != initial[i][fld] {
				t.Fatalf("case %d non-target field %s changed by regenerate of %s", i, fld, cs.module)
			}
		}
	}
}

func cityToMap(c *model.City) map[string]any {
	return map[string]any{
		"name":               c.Name,
		"style":              c.Style,
		"seed":               c.Seed,
		"aliases":            c.Aliases,
		"history":            c.History,
		"districts":          c.Districts,
		"landmarks":          c.Landmarks,
		"residents":          c.Residents,
		"economy":            c.Economy,
		"transport":          c.Transport,
		"social_classes":     c.SocialClasses,
		"current_conflicts":  c.CurrentConflicts,
		"atmosphere":         c.Atmosphere,
	}
}

func seedNum(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	}
	return 0
}
