package tests

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"scream_server/controllers"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestResponseWriter wraps httptest.ResponseRecorder and implements http.CloseNotifier
type TestResponseWriter struct {
	*httptest.ResponseRecorder
	done chan bool
}

func (w *TestResponseWriter) CloseNotify() <-chan bool {
	return w.done
}

func (w *TestResponseWriter) Write(p []byte) (int, error) {
	n, err := w.ResponseRecorder.Write(p)
	if err == nil {
		select {
		case w.done <- true:
		default:
		}
	}
	return n, err
}

func TestChatCompletion(t *testing.T) {
	fmt.Println("Testing...")
	router := gin.Default()

	router.POST("/chat_completion", controllers.ChatCompletion)

	body := []byte(`{
		"history": [
			{
				"parts": [{"text": "Hello, I have 2 dogs in my house."}],
				"role": "user"
			},
			{
				"parts": [{"text": "Great to meet you. What would you like to know?"}],
				"role": "model"
			}
		],
		"message": "How many paws are in my house?"
	}`)
	req, _ := http.NewRequest("POST", "/chat_completion", bytes.NewBuffer(body))

	done := make(chan bool)
	w := &TestResponseWriter{httptest.NewRecorder(), done}
	go router.ServeHTTP(w, req)

	// Wait for the streaming to complete
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Test timed out waiting for response")
	}

	// Print the response body
	t.Log("Response Body:", w.Body.String())
	t.Logf("Response Body Length: %d", w.Body.Len())

	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotEmpty(t, w.Body.String())
}
