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

type noteResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type noteCity struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	CustomNotes string `json:"custom_notes"`
}

type noteStack struct {
	engine *gin.Engine
	token  string
	cityID uint
}

func newNoteStack(t *testing.T) noteStack {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "notes.db")), &gorm.Config{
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
	auth := service.NewAuthService(users, "note-concurrency-secret", 72, "city-generator")
	user, err := auth.Register("note-user", "password", "备注用户")
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.Login("note-user", "password")
	if err != nil {
		t.Fatal(err)
	}

	repo := repository.NewCityRepo(db)
	city := &model.City{
		UserID:      user.ID,
		Name:        "备注城市",
		Style:       "modern",
		CustomNotes: "[]",
		Tags:        `["original"]`,
	}
	if err := repo.Create(city); err != nil {
		t.Fatal(err)
	}

	citySvc := service.NewCityService(repo, service.NewGenerator())
	engine := api.NewRouter(
		auth,
		handler.NewAuthHandler(auth),
		handler.NewCityHandler(citySvc),
		handler.NewExportHandler(citySvc, service.NewExportService()),
	).Setup(gin.TestMode, "")
	return noteStack{engine: engine, token: token, cityID: city.ID}
}

func postNote(t *testing.T, stack noteStack, title, body string) (int, noteResponse, error) {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"title": title, "body": body})
	if err != nil {
		return 0, noteResponse{}, err
	}
	req := httptest.NewRequest(
		http.MethodPost,
		fmt.Sprintf("/api/v1/cities/%d/notes", stack.cityID),
		bytes.NewReader(payload),
	)
	req.Header.Set("Authorization", "Bearer "+stack.token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	stack.engine.ServeHTTP(rec, req)
	var result noteResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		return rec.Code, noteResponse{}, fmt.Errorf("invalid note response: %w (%s)", err, rec.Body.String())
	}
	return rec.Code, result, nil
}

func getNoteCity(t *testing.T, stack noteStack) (int, noteCity, error) {
	t.Helper()
	req := httptest.NewRequest(
		http.MethodGet,
		fmt.Sprintf("/api/v1/cities/%d", stack.cityID),
		nil,
	)
	req.Header.Set("Authorization", "Bearer "+stack.token)
	rec := httptest.NewRecorder()
	stack.engine.ServeHTTP(rec, req)
	var result noteResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		return rec.Code, noteCity{}, fmt.Errorf("invalid city response: %w (%s)", err, rec.Body.String())
	}
	var city noteCity
	if err := json.Unmarshal(result.Data, &city); err != nil {
		return rec.Code, noteCity{}, err
	}
	return rec.Code, city, nil
}

func TestConcurrentNoteAppendPreservesAll(t *testing.T) {
	stack := newNoteStack(t)
	const requestCount = 8
	start := make(chan struct{})
	errs := make(chan error, requestCount)
	var wg sync.WaitGroup

	for i := 0; i < requestCount; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			title := fmt.Sprintf("并发备注-%02d", i)
			code, result, err := postNote(t, stack, title, "并发追加内容")
			if err != nil {
				errs <- err
				return
			}
			if code != http.StatusOK || result.Code != 0 {
				errs <- fmt.Errorf("note %d failed with HTTP %d code %d: %s", i, code, result.Code, result.Msg)
			}
		}()
	}

	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	code, city, err := getNoteCity(t, stack)
	if err != nil {
		t.Fatal(err)
	}
	if code != http.StatusOK {
		t.Fatalf("city detail failed with HTTP %d", code)
	}
	var notes []model.Note
	if err := json.Unmarshal([]byte(city.CustomNotes), &notes); err != nil {
		t.Fatal(err)
	}
	if len(notes) != requestCount {
		t.Fatalf("concurrent append kept %d notes, want %d: %s", len(notes), requestCount, city.CustomNotes)
	}
	seen := make(map[string]bool, len(notes))
	for _, note := range notes {
		seen[note.Title] = true
	}
	for i := 0; i < requestCount; i++ {
		if !seen[fmt.Sprintf("并发备注-%02d", i)] {
			t.Errorf("missing concurrent note %02d", i)
		}
	}
}

func TestSingleNoteAppendFlow(t *testing.T) {
	stack := newNoteStack(t)
	code, result, err := postNote(t, stack, "单次备注", "单次追加内容")
	if err != nil {
		t.Fatal(err)
	}
	if code != http.StatusOK || result.Code != 0 {
		t.Fatalf("single note failed with HTTP %d code %d: %s", code, result.Code, result.Msg)
	}

	code, city, err := getNoteCity(t, stack)
	if err != nil {
		t.Fatal(err)
	}
	if code != http.StatusOK || city.Name != "备注城市" {
		t.Fatalf("unexpected city response: HTTP %d %+v", code, city)
	}
	var notes []model.Note
	if err := json.Unmarshal([]byte(city.CustomNotes), &notes); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Title != "单次备注" || notes[0].Body != "单次追加内容" {
		t.Fatalf("unexpected single note result: %+v", notes)
	}
}
