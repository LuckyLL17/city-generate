package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"city-generator/internal/model"
	"city-generator/internal/repository"
	"city-generator/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// newTestEngine 构建一个接入内存 SQLite 的完整 city 路由引擎，
// 并以指定 uid 注入鉴权中间件，便于直接测试 HTTP 层行为。
func newTestEngine(t *testing.T, uid uint) (*gin.Engine, *service.CityService) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.City{}, &model.CityDetail{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	repo := repository.NewCityRepo(db)
	svc := service.NewCityService(repo, service.NewGenerator())
	h := NewCityHandler(svc)

	gin.SetMode(gin.TestMode)
	e := gin.New()
	v1 := e.Group("/api/v1")
	cities := v1.Group("/cities")
	cities.Use(func(c *gin.Context) { c.Set("uid", uid); c.Next() })
	{
		cities.POST("/:id/modules", h.AddModule)
		cities.PUT("/:id/modules/:mid", h.UpdateModule)
	}
	return e, svc
}

// seedCity 落库一个属于 owner 的城市，返回其 ID。
func seedCity(t *testing.T, svc *service.CityService, owner uint) uint {
	t.Helper()
	c, err := svc.Generate(owner, "晨曦之城", "medieval", 1)
	if err != nil {
		t.Fatalf("generate city: %v", err)
	}
	return c.ID
}

func doPut(t *testing.T, e *gin.Engine, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	return w
}

func doPost(t *testing.T, e *gin.Engine, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	return w
}

func decodeCode(t *testing.T, w *httptest.ResponseRecorder) int {
	t.Helper()
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	v, _ := resp["code"].(float64)
	return int(v)
}

func itoa(n uint) string { return fmt.Sprintf("%d", n) }

// getDetail 经城市预加载取出指定模块，校验最终落库状态。
func getDetail(svc *service.CityService, cityID, mid uint) (*model.CityDetail, error) {
	c, err := svc.Get(1, cityID) // 测试城市均属于 uid=1（归属不匹配用例在外层已拦截）
	if err != nil {
		return nil, err
	}
	for i := range c.Details {
		if c.Details[i].ID == mid {
			return &c.Details[i], nil
		}
	}
	return nil, nil
}

// 正常更新：命中目标模块，仅改名称与内容，返回成功。
func TestUpdateModule_HitsTarget(t *testing.T) {
	e, svc := newTestEngine(t, 1)
	cid := seedCity(t, svc, 1)
	add := doPost(t, e, "/api/v1/cities/"+itoa(cid)+"/modules",
		map[string]any{"name": "重要人物", "type": "custom", "content": "旧内容"})
	var addResp struct {
		Data struct{ ID float64 } `json:"data"`
	}
	_ = json.Unmarshal(add.Body.Bytes(), &addResp)
	mid := uint(addResp.Data.ID)
	if mid == 0 {
		t.Fatalf("missing module id in add response: %s", add.Body.String())
	}

	w := doPut(t, e, "/api/v1/cities/"+itoa(cid)+"/modules/"+itoa(mid),
		map[string]any{"name": "著名事件", "content": "新内容"})
	if w.Code != 200 || decodeCode(t, w) != 0 {
		t.Fatalf("expected success, got status=%d body=%s", w.Code, w.Body.String())
	}

	// 校验仅 module_name 与 content 改变，且 city_id 保持绑定。
	d, err := getDetail(svc, cid, mid)
	if err != nil {
		t.Fatalf("reload detail: %v", err)
	}
	if d.ModuleName != "著名事件" || d.Content != "新内容" {
		t.Fatalf("name/content not updated: %+v", d)
	}
	if d.CityID != cid {
		t.Fatalf("city_id tampered: got %d want %d", d.CityID, cid)
	}
}

// 目标模块不存在：必须失败（404），而非返回成功。
func TestUpdateModule_NotFound(t *testing.T) {
	e, svc := newTestEngine(t, 1)
	cid := seedCity(t, svc, 1)
	w := doPut(t, e, "/api/v1/cities/"+itoa(cid)+"/modules/9999",
		map[string]any{"name": "x", "content": "y"})
	if decodeCode(t, w) == 0 {
		t.Fatalf("expected failure for missing module, got success: %s", w.Body.String())
	}
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// 归属不匹配：城市属于他人，更新其下任何模块必须失败（403）。
func TestUpdateModule_ForbiddenCity(t *testing.T) {
	e, svc := newTestEngine(t, 2) // 当前用户 uid=2
	cid := seedCity(t, svc, 1)    // 城市属于 uid=1
	w := doPut(t, e, "/api/v1/cities/"+itoa(cid)+"/modules/1",
		map[string]any{"name": "x", "content": "y"})
	if decodeCode(t, w) == 0 {
		t.Fatalf("expected failure for foreign city, got success: %s", w.Body.String())
	}
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", w.Code, w.Body.String())
	}
}

// 复合归属约束：模块存在但不归属该城市（被搬到别的城市），
// 必须失败（404），不能误改他城模块。
func TestUpdateModule_DetachedDetail(t *testing.T) {
	e, svc := newTestEngine(t, 1)
	owner := uint(1)
	c1 := seedCity(t, svc, owner)
	c2 := seedCity(t, svc, owner)
	// 在城市2下建模块，却试图在城市1路径下更新它：city_id 不匹配。
	add := doPost(t, e, "/api/v1/cities/"+itoa(c2)+"/modules",
		map[string]any{"name": "n", "content": "c"})
	var addResp struct {
		Data struct{ ID float64 } `json:"data"`
	}
	_ = json.Unmarshal(add.Body.Bytes(), &addResp)
	mid := uint(addResp.Data.ID)

	w := doPut(t, e, "/api/v1/cities/"+itoa(c1)+"/modules/"+itoa(mid),
		map[string]any{"name": "hack", "content": "pwn"})
	if decodeCode(t, w) == 0 {
		t.Fatalf("expected failure for detached module, got success: %s", w.Body.String())
	}
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for detached module, got %d body=%s", w.Code, w.Body.String())
	}
	// 原模块不应被改写。
	d, _ := getDetail(svc, c2, mid)
	if d != nil && (d.ModuleName != "n" || d.Content != "c") {
		t.Fatalf("detached module was mutated: %+v", d)
	}
}
