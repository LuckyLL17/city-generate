package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"city-generator/internal/middleware"
	"city-generator/internal/model"
	"city-generator/internal/repository"
	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func init() { gin.SetMode(gin.TestMode) }

type testApp struct {
	db      *gorm.DB
	router  *gin.Engine
	authSvc *service.AuthService
}

func newDeleteTestApp(t *testing.T) *testApp {
	t.Helper()
	dsn := filepath.Join(t.TempDir(), "test.db")
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	secret := "test-secret"
	userRepo := repository.NewUserRepo(db)
	cityRepo := repository.NewCityRepo(db)
	authSvc := service.NewAuthService(userRepo, secret, 1, "test-issuer")
	citySvc := service.NewCityService(cityRepo, service.NewGenerator())

	r := gin.New()
	r.Use(gin.Recovery())
	v1 := r.Group("/api/v1")
	v1.Use(middleware.Auth(authSvc))
	v1.DELETE("/cities/:id/modules/:mid", NewCityHandler(citySvc).DeleteModule)

	return &testApp{db: db, router: r, authSvc: authSvc}
}

// registerAndLogin 注册一个用户并登录，返回其 ID 与可用 JWT。
func (a *testApp) registerAndLogin(t *testing.T, username string) (uint, string) {
	t.Helper()
	u, err := a.authSvc.Register(username, "secret123", "")
	if err != nil {
		t.Fatalf("注册用户失败: %v", err)
	}
	tok, _, err := a.authSvc.Login(username, "secret123")
	if err != nil {
		t.Fatalf("登录失败: %v", err)
	}
	return u.ID, tok
}

func (a *testApp) doDelete(token string, cityID, mid uint) (int, map[string]any) {
	url := "/api/v1/cities/" + strconv.FormatUint(uint64(cityID), 10) +
		"/modules/" + strconv.FormatUint(uint64(mid), 10)
	req := httptest.NewRequest(http.MethodDelete, url, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)
	var body map[string]any
	_ = json.NewDecoder(bytes.NewReader(w.Body.Bytes())).Decode(&body)
	return w.Code, body
}

// 删除他人城市中的模块必须返回 403，且不得报告“已删除”。
func TestDeleteModule_HTTP_ForbiddenForOtherUserCity(t *testing.T) {
	app := newDeleteTestApp(t)
	owner, _ := app.registerAndLogin(t, "owner")
	_, otherTok := app.registerAndLogin(t, "other")

	// 城市属于 owner，并挂一个自定义模块。
	city := &model.City{UserID: owner, Name: "雾城", Style: "medieval"}
	if err := app.db.Create(city).Error; err != nil {
		t.Fatalf("seed city: %v", err)
	}
	detail := &model.CityDetail{CityID: city.ID, ModuleName: "重要人物", Content: "船长"}
	if err := app.db.Create(detail).Error; err != nil {
		t.Fatalf("seed detail: %v", err)
	}

	code, body := app.doDelete(otherTok, city.ID, detail.ID)
	if code != http.StatusForbidden {
		t.Fatalf("无权删除他人城市模块应 403，实际 %d；body=%v", code, body)
	}
	if body["code"] != float64(-1) {
		t.Fatalf("失败响应 code 应为 -1，得到 %v", body["code"])
	}
	// 模块必须仍存在。
	var got model.CityDetail
	if err := app.db.First(&got, detail.ID).Error; err != nil {
		t.Fatalf("模块被误删: %v", err)
	}
}

// 目标模块不存在时必须返回明确失败（404），不得返回“已删除”。
func TestDeleteModule_HTTP_NotFoundIs404(t *testing.T) {
	app := newDeleteTestApp(t)
	owner, ownerTok := app.registerAndLogin(t, "owner")

	city := &model.City{UserID: owner, Name: "雾城", Style: "medieval"}
	if err := app.db.Create(city).Error; err != nil {
		t.Fatalf("seed city: %v", err)
	}

	code, body := app.doDelete(ownerTok, city.ID, 999)
	if code != http.StatusNotFound {
		t.Fatalf("模块不存在应 404，实际 %d；body=%v", code, body)
	}
	if body["msg"] == "已删除" {
		t.Fatalf("模块不存在时不得返回“已删除”")
	}
}

// 成功删除后，再次读取城市详情不得出现残留模块；响应为成功。
func TestDeleteModule_HTTP_SuccessNoResidue(t *testing.T) {
	app := newDeleteTestApp(t)
	owner, ownerTok := app.registerAndLogin(t, "owner")

	city := &model.City{UserID: owner, Name: "雾城", Style: "medieval"}
	if err := app.db.Create(city).Error; err != nil {
		t.Fatalf("seed city: %v", err)
	}
	detail := &model.CityDetail{CityID: city.ID, ModuleName: "重要人物", Content: "船长"}
	if err := app.db.Create(detail).Error; err != nil {
		t.Fatalf("seed detail: %v", err)
	}

	code, body := app.doDelete(ownerTok, city.ID, detail.ID)
	if code != http.StatusOK {
		t.Fatalf("删除自己的模块应 200，实际 %d；body=%v", code, body)
	}
	if body["msg"] != "已删除" {
		t.Fatalf("成功响应 msg 应为“已删除”，得到 %v", body["msg"])
	}

	// 数据库层：模块集合应为空。
	var details []model.CityDetail
	if err := app.db.Where("city_id = ?", city.ID).Find(&details).Error; err != nil {
		t.Fatalf("查询残留: %v", err)
	}
	if len(details) != 0 {
		t.Fatalf("删除成功后仍有残留模块 %d 条", len(details))
	}

	// 重复删除：模块已不存在，必须明确失败而非静默成功。
	code2, _ := app.doDelete(ownerTok, city.ID, detail.ID)
	if code2 == http.StatusOK {
		t.Fatalf("重复删除已不存在的模块必须失败，实际 200（静默成功）")
	}
}
