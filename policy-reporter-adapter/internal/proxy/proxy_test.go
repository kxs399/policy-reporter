package proxy

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestIsPolicyReportRequest(t *testing.T) {
	proxy := &Proxy{}

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "wgpolicyk8s clusterpolicyreports should route to reports server",
			path:     "/apis/wgpolicyk8s.io/v1alpha2/namespaces/default/policyreports",
			expected: true,
		},
		{
			name:     "openreports.io reports should route to reports server",
			path:     "/apis/openreports.io/v1alpha1/namespaces/default/reports",
			expected: true,
		},
		{
			name:     "reports.kyverno.io clusterreports should route to reports server",
			path:     "/apis/reports.kyverno.io/v1/clusterreports",
			expected: true,
		},
		{
			name:     "non-policy report path should not route to reports server",
			path:     "/api/v1/namespaces/default/pods",
			expected: false,
		},
	}

	// The test loop using httptest for proper mocking
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a mock HTTP request using httptest
			req := httptest.NewRequest("GET", tt.path, nil)

			// Call the function we're testing
			result := proxy.isPolicyReportRequest(req)

			// Check if the result matches what we expected
			if result != tt.expected {
				t.Errorf("isPolicyReportRequest(%s) = %t, expected %t", tt.path, result, tt.expected)
			}
		})
	}
}

func TestServeHTTP(t *testing.T) {
	// Create mock servers to simulate reports server and kubernetes API
	reportsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("reports-server-response"))
	}))
	defer reportsServer.Close()

	kubernetesServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("kubernetes-api-response"))
	}))
	defer kubernetesServer.Close()

	// Create proxy with mock server URLs
	reportsURL, _ := url.Parse(reportsServer.URL)
	kubernetesURL, _ := url.Parse(kubernetesServer.URL)

	proxy := &Proxy{
		reportsServerURL:     reportsURL,
		kubernetesURL:        kubernetesURL,
		reportsServerSkipTLS: false,
		kubernetesSkipTLS:    false,
		logger:               nil,
	}

	tests := []struct {
		name         string
		requestPath  string
		expectedBody string
		description  string
	}{
		{
			name:         "policy report request routes to reports server",
			requestPath:  "/apis/wgpolicyk8s.io/v1alpha2/namespaces/default/policyreports",
			expectedBody: "reports-server-response",
			description:  "Policy report API calls should be forwarded to the reports server",
		},
		{
			name:         "kubernetes api request routes to kubernetes",
			requestPath:  "/api/v1/namespaces/default/pods",
			expectedBody: "kubernetes-api-response",
			description:  "Regular Kubernetes API calls should be forwarded to the Kubernetes API server",
		},
		{
			name:         "cluster policy reports route to reports server",
			requestPath:  "/apis/reports.kyverno.io/v1/clusterreports",
			expectedBody: "reports-server-response",
			description:  "Kyverno cluster reports should be forwarded to the reports server",
		},
		{
			name:         "health check endpoint returns OK",
			requestPath:  "/healthz",
			expectedBody: "OK",
			description:  "Health check endpoint should return OK without proxying",
		},
		{
			name:         "readiness check endpoint returns Ready",
			requestPath:  "/readyz",
			expectedBody: "Ready",
			description:  "Readiness check endpoint should return Ready without proxying",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test request
			req := httptest.NewRequest("GET", tt.requestPath, nil)

			// Create a response recorder to capture the response
			recorder := httptest.NewRecorder()

			// Call the proxy's ServeHTTP method
			proxy.ServeHTTP(recorder, req)

			// Check the response
			if recorder.Code != http.StatusOK {
				t.Errorf("Expected status %d, got %d", http.StatusOK, recorder.Code)
			}

			responseBody := strings.TrimSpace(recorder.Body.String())
			if responseBody != tt.expectedBody {
				t.Errorf("Expected body '%s', got '%s'", tt.expectedBody, responseBody)
			}

			t.Logf("✓ %s: %s", tt.description, tt.requestPath)
		})
	}
}
