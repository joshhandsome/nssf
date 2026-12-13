package util_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/free5gc/nssf/internal/util"
	"github.com/free5gc/openapi/models"
)

func TestGinProblemJson_ContentType(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	util.GinProblemJson(c, &models.ProblemDetails{
		Status: http.StatusBadRequest,
		Cause:  "UNSPECIFIED",
	})

	result := w.Result()
	defer func() {
		if err := result.Body.Close(); err != nil {
			t.Errorf("failed to close response body: %v", err)
		}
	}()

	if result.StatusCode != http.StatusBadRequest {
		t.Errorf("expected HTTP 400, got %d", result.StatusCode)
	}

	if contentType := result.Header.Get("Content-Type"); contentType != "application/problem+json" {
		t.Errorf("expected Content-Type application/problem+json, got %q", contentType)
	}
}
