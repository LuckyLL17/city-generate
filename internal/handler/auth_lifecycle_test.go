package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"city-generator/api"
	"city-generator/internal/handler"
	"city-generator/internal/model"
	"city-generator/internal/repository"
	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const authTestSecret = "auth-lifecycle-secret"

type authTestStack struct {
	engine *gin.Engine
	db     *gorm.DB
	auth   *service.AuthService
	userID uint
	token  string
}

func newAuthTestStack(t *testing.T) authTestStack {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "auth.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		t.Fatal(err)
	}
	users := repository.NewUserRepo(db)
	auth := service.NewAuthService(users, authTestSecret, 72, "city-generator")
	user, err := auth.Register("auth-user", "password", "认证用户")
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.Login("auth-user", "password")
	if err != nil {
		t.Fatal(err)
	}
	cityRepo := repository.NewCityRepo(db)
	citySvc := service.NewCityService(cityRepo, service.NewGenerator())
	engine := api.NewRouter(
		auth,
		handler.NewAuthHandler(auth),
		handler.NewCityHandler(citySvc),
		handler.NewExportHandler(citySvc, service.NewExportService()),
	).Setup(gin.TestMode, "")
	return authTestStack{engine: engine, db: db, auth: auth, userID: user.ID, token: token}
}

func authRequest(t *testing.T, stack authTestStack, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, bytes.NewReader(nil))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	stack.engine.ServeHTTP(rec, req)
	return rec
}

func tokenWithIssuer(t *testing.T, issuer string, exp time.Time) string {
	t.Helper()
	now := time.Now()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"uid":  1,
		"name": "auth-user",
		"exp":  exp.Unix(),
		"iat":  now.Unix(),
		"iss":  issuer,
	})
	signed, err := tok.SignedString([]byte(authTestSecret))
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func responseCode(t *testing.T, rec *httptest.ResponseRecorder) int {
	t.Helper()
	var body struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Code
}

func TestTokenIssuerAndDeletedUserRejected(t *testing.T) {
	stack := newAuthTestStack(t)

	wrongIssuer := tokenWithIssuer(t, "unexpected-issuer", time.Now().Add(time.Hour))
	rec := authRequest(t, stack, "/api/v1/auth/me", wrongIssuer)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong issuer token returned HTTP %d with body %s", rec.Code, rec.Body.String())
	}
	if responseCode(t, rec) == 0 {
		t.Fatalf("wrong issuer token unexpectedly established an auth context")
	}

	if err := stack.db.Delete(&model.User{}, stack.userID).Error; err != nil {
		t.Fatal(err)
	}
	rec = authRequest(t, stack, "/api/v1/auth/me", stack.token)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("deleted user token returned HTTP %d with body %s", rec.Code, rec.Body.String())
	}
}

func TestExpiredTokenRejected(t *testing.T) {
	stack := newAuthTestStack(t)
	expired := tokenWithIssuer(t, "city-generator", time.Now().Add(-time.Hour))
	rec := authRequest(t, stack, "/api/v1/auth/me", expired)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired token returned HTTP %d with body %s", rec.Code, rec.Body.String())
	}
}

func TestNormalAuthenticationFlow(t *testing.T) {
	stack := newAuthTestStack(t)
	rec := authRequest(t, stack, "/api/v1/auth/me", stack.token)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid token returned HTTP %d with body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Data struct {
			ID       uint   `json:"id"`
			Username string `json:"username"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.ID != stack.userID || body.Data.Username != "auth-user" {
		t.Fatalf("profile identity mismatch: %+v", body.Data)
	}
}
