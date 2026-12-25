package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"

	"github.com/yuanweize/RouteLens/pkg/storage"
	"testing"
)

func TestAllowedOrigin(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "https://routelens.example/api", nil)
	tests := map[string]bool{
		"https://routelens.example":     true,
		"http://localhost:5173":         true,
		"http://127.0.0.1:8080":         true,
		"http://[::1]:5173":             true,
		"http://localhost.evil.example": false,
		"http://127.0.0.1.evil.example": false,
		"http://localhost@evil.example": false,
		"http://evil.example":           false,
		"http://localhost/path":         false,
		"null":                          false,
		"":                              false,
	}
	for origin, want := range tests {
		if got := isAllowedOrigin(origin, req); got != want {
			t.Errorf("origin %q: got %t, want %t", origin, got, want)
		}
	}
}

func TestCleanSSHKeyInConfig(t *testing.T) {
	raw := `{"key_text":"  test\r\nline  ","ssh_key":"old\rline","port":22}`
	var got map[string]interface{}
	if err := json.Unmarshal([]byte(cleanSSHKeyInConfig(raw)), &got); err != nil {
		t.Fatal(err)
	}
	if got["key_text"] != "test\nline\n" || got["ssh_key"] != "oldline\n" || got["port"] != float64(22) {
		t.Fatal("key fields were not normalized or unrelated field changed")
	}
}

func TestSetupLoginAndProtectedRoute(t *testing.T) {
	db, err := storage.NewDB(filepath.Join(t.TempDir(), "flow.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := NewServer(db, nil, nil, "")
	call := func(method, path, body, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		s.router.ServeHTTP(w, req)
		return w
	}
	if w := call(http.MethodGet, "/api/v1/need-setup", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"need_setup":true`) {
		t.Fatalf("setup status: %d %s", w.Code, w.Body.String())
	}
	if w := call(http.MethodPost, "/api/v1/setup", `{"username":"fixture-admin","password":"fixture-password"}`, ""); w.Code != 200 {
		t.Fatalf("setup: %d %s", w.Code, w.Body.String())
	}
	if w := call(http.MethodPost, "/api/v1/setup", `{"username":"second-admin","password":"fixture-password"}`, ""); w.Code != 403 {
		t.Fatalf("second setup: %d", w.Code)
	}
	if w := call(http.MethodGet, "/api/v1/targets", "", ""); w.Code != 401 {
		t.Fatalf("unauthorized targets: %d", w.Code)
	}
	w := call(http.MethodPost, "/login", `{"username":"fixture-admin","password":"fixture-password"}`, "")
	if w.Code != 200 {
		t.Fatalf("login: %d", w.Code)
	}
	var response struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Token == "" {
		t.Fatal("login did not return token")
	}
	if w := call(http.MethodGet, "/api/v1/targets", "", response.Token); w.Code != 200 {
		t.Fatalf("authorized targets: %d", w.Code)
	}
}
