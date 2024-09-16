package tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"scream_server/controllers"
	"scream_server/middleware"
	"scream_server/util"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// CustomResponseWriter wraps httptest.ResponseRecorder and implements http.CloseNotifier
type CustomResponseWriter struct {
	*httptest.ResponseRecorder
}

func (w *CustomResponseWriter) CloseNotify() <-chan bool {
	return make(chan bool)
}

func TestStreamRoute(t *testing.T) {
	router := gin.Default()
	router.Use(middleware.AuthRequired)

	router.POST("/stream", controllers.StreamRandom)

	// Generate a valid token
	token, err := util.GenerateToken("testuser")
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Generate random text and create request body
	randomText := util.GenerateRandomText(100)
	body := []byte(`{"text":"` + randomText + `"}`)
	req, _ := http.NewRequest("POST", "/stream", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+token)   // Set the generated token
	req.Header.Set("Content-Type", "application/json") // Set content type

	// Use CustomResponseWriter instead of httptest.ResponseRecorder
	w := &CustomResponseWriter{httptest.NewRecorder()}
	go router.ServeHTTP(w, req)

	time.Sleep(1 * time.Second) // Wait for the stream to complete

	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotEmpty(t, w.Body.String())
}
