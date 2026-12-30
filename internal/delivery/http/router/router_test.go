package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHealthCheck(t *testing.T) {
	// Initialize route
	router := NewRouter(gin.New())

	// Create a test server
	req := httptest.NewRequest("GET", "/health", nil)

	// Create response recorder
	recorder := httptest.NewRecorder()

	// Execute request
	router.ServeHTTP(recorder, req)

	// Assert status code
	assert.Equal(t, http.StatusOK, recorder.Code)

	assert.Contains(t, recorder.Body.String(), "WH API is running")
}
