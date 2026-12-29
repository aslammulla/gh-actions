package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/aslammulla/gh-actions/internal/handler"
	"github.com/aslammulla/gh-actions/internal/repository"
	"github.com/aslammulla/gh-actions/internal/service"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	repo := repository.NewUserRepository()
	userService := service.NewUserService(repo)
	userHandler := handler.NewUserHandler(userService)

	router := gin.New()
	router.POST("/users", userHandler.CreateUser)
	router.GET("/users", userHandler.GetUsers)
	router.GET("/users/:id", userHandler.GetUser)
	return router
}

func TestCreateAndGetUserAPI(t *testing.T) {
	router := setupRouter()

	payload := map[string]string{
		"name":  "Aslam",
		"email": "aslam@example.com",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	createReq.Header.Set("Content-Type", "application/json")
	createRecorder := httptest.NewRecorder()
	router.ServeHTTP(createRecorder, createReq)

	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("POST /users status = %d, want %d; body: %s",
			createRecorder.Code, http.StatusCreated, createRecorder.Body.String())
	}

	getReq := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	getRecorder := httptest.NewRecorder()
	router.ServeHTTP(getRecorder, getReq)

	if getRecorder.Code != http.StatusOK {
		t.Fatalf("GET /users/1 status = %d, want %d; body: %s",
			getRecorder.Code, http.StatusOK, getRecorder.Body.String())
	}
}

func TestGetMissingUserAPI(t *testing.T) {
	router := setupRouter()
	req := httptest.NewRequest(http.MethodGet, "/users/999", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}
