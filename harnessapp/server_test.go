package harnessapp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	deplugin "github.com/jeisenman/q2_bench/plugins/data-engineering"
)

func TestStatus(t *testing.T) {
	response := httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status code = %d", response.Code)
	}
	var status Status
	if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.Mode != "mock" || status.Plugin.Name != "Data Engineering" || status.Plugin.Version != "0.1.0-preview" {
		t.Errorf("unexpected preview status: %+v", status)
	}
	if status.RealSecrets || status.RealExecution || status.FactoryEnabled {
		t.Fatal("preview permits real execution or secrets")
	}
	if response.Header().Get("Content-Type") != "application/json" {
		t.Error("status response must be JSON")
	}
}

func TestPluginCatalog(t *testing.T) {
	response := httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/plugin", nil))
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected plugin response: %d %v", response.Code, response.Header())
	}
	if response.Body.String() != deplugin.Manifest() || !json.Valid(response.Body.Bytes()) {
		t.Fatal("plugin route must return the embedded JSON manifest")
	}
}

func TestReadOnlyRoutes(t *testing.T) {
	handler := Handler()
	for _, test := range []struct {
		method string
		path   string
		code   int
	}{
		{http.MethodGet, "/", http.StatusOK},
		{http.MethodGet, "/index.html", http.StatusOK},
		{http.MethodGet, "/harness.html", http.StatusOK},
		{http.MethodHead, "/", http.StatusOK},
		{http.MethodHead, "/api/status", http.StatusOK},
		{http.MethodHead, "/api/plugin", http.StatusOK},
		{http.MethodGet, "/api", http.StatusNotFound},
		{http.MethodGet, "/api/config", http.StatusNotFound},
		{http.MethodGet, "/.env", http.StatusNotFound},
		{http.MethodGet, "/server.go", http.StatusNotFound},
		{http.MethodGet, "/AGENTS.md", http.StatusNotFound},
		{http.MethodGet, "/web/", http.StatusNotFound},
		{http.MethodGet, "/../.env", http.StatusNotFound},
		{http.MethodGet, "/%2e%2e/.env", http.StatusNotFound},
		{http.MethodGet, "/missing.html", http.StatusNotFound},
		{http.MethodPost, "/api/status", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/plugin", http.StatusMethodNotAllowed},
		{http.MethodPut, "/api/config", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/", http.StatusMethodNotAllowed},
	} {
		t.Run(test.method+test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
			if response.Code != test.code {
				t.Errorf("code = %d, want %d", response.Code, test.code)
			}
			if response.Header().Get("Cache-Control") != "no-store" || response.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Error("required response headers missing")
			}
			if test.code == http.StatusMethodNotAllowed && response.Header().Get("Allow") != "GET, HEAD" {
				t.Error("method rejection must list allowed methods")
			}
			if test.method == http.MethodHead && response.Body.Len() != 0 {
				t.Error("HEAD must not return a response body")
			}
		})
	}
}

func TestAliasesServeSameHTML(t *testing.T) {
	handler := Handler()
	var expected string
	for _, route := range []string{"/", "/harness.html", "/index.html"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route, nil))
		if !strings.Contains(response.Header().Get("Content-Type"), "text/html") || response.Body.Len() == 0 {
			t.Fatalf("route %q did not serve HTML", route)
		}
		if expected != "" && response.Body.String() != expected {
			t.Errorf("route %q differs from root", route)
		}
		expected = response.Body.String()
	}
}
