package route

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewRouterRejectsMalformedJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/suggest", strings.NewReader("{"))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	NewRouter().ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusBadRequest)
	}
	if !strings.Contains(resp.Body.String(), "A-1-10001") {
		t.Fatalf("response = %s, want client validation code", resp.Body.String())
	}
}

func TestNewRouterHealthAndValidation(t *testing.T) {
	for _, tc := range []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/healthz", "", http.StatusOK},
		{http.MethodPost, "/suggest", `{"ingredients":""}`, http.StatusBadRequest},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		resp := httptest.NewRecorder()
		NewRouter().ServeHTTP(resp, req)
		if resp.Code != tc.want {
			t.Errorf("%s %s = %d, want %d", tc.method, tc.path, resp.Code, tc.want)
		}
	}
}
