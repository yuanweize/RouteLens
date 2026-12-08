package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHistoryRejectsInvalidBounds(t *testing.T) {
	for _, query := range []string{
		"target=example.com&start=bad",
		"target=example.com&end=bad",
		"target=example.com&start=2026-12-09T00%3A00%3A00Z&end=2026-12-08T00%3A00%3A00Z",
	} {
		t.Run(query, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(recorder)
			context.Request = httptest.NewRequest(http.MethodGet, "/history?"+query, nil)
			// No DB: rejected input must not reach storage.
			(&Server{}).handleHistory(context)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}
}
