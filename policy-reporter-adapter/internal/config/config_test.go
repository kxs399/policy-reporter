package config

import (
	"os"
	"testing"
)

//	func TestLoadConfig(t *testing.T) {
//		t.Errorf("something failed: %v",err)
//		t.Fatalf("critical failure so stop: %v",err)
//		t.Logf("debug info: %s",msg)
//	}
// func TestLoadConfig(t *testing.T) {
// 	cfg := Load()

// 	if cfg.Port != 8080 {
// 		t.Errorf("Expected Port to be 8080, got %d", cfg.Port)
// 	}
// 	if cfg.LogLevel != "info" {
// 		t.Errorf("Expected LogLevel to be 'info', got '%s'", cfg.LogLevel)
// 	}
// 	if cfg.ReportsServerURL != "https://kyverno-reports-server.reports-server.svc.cluster.local" {
// 		t.Errorf("Expected ReportsServerURL to be 'https://kyverno-reports-server.reports-server.svc.cluster.local', got '%s'", cfg.ReportsServerURL)
// 	}
// 	if !cfg.ReportsServerSkipTLS {
// 		t.Errorf("Expected ReportsServerSkipTLS to be true, got false")
// 	}
// }

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		envs     map[string]string
		expected Config
	}{
		{
			name: "default values",
			envs: map[string]string{},
			expected: Config{
				Port:                 8080,
				ReportsServerURL:     "https://kyverno-reports-server.reports-server.svc.cluster.local",
				ReportsServerSkipTLS: true,
				KubernetesURL:        "https://kubernetes.default.svc",
				KubernetesSkipTLS:    true,
				LogLevel:             "info",
			},
		},
		{
			name: "custom values",
			envs: map[string]string{
				"ADAPTER_PORT":            "9090",
				"REPORTS_SERVER_URL":      "https://custom-reports-server",
				"REPORTS_SERVER_SKIP_TLS": "false",
			},
			expected: Config{
				Port:                 9090,
				ReportsServerURL:     "https://custom-reports-server",
				ReportsServerSkipTLS: false,
				KubernetesURL:        "https://kubernetes.default.svc",
				KubernetesSkipTLS:    true,
				LogLevel:             "info",
			},
		},
		{
			name: "invalid boolean for REPORTS_SERVER_SKIP_TLS",
			envs: map[string]string{
				"REPORTS_SERVER_SKIP_TLS": "invalid",
				"KUBERNETES_SKIP_TLS":     "not_a_boolean",
				"ADAPTER_PORT":            "not_a_number",
			},
			expected: Config{
				Port:                 8080,
				ReportsServerURL:     "https://kyverno-reports-server.reports-server.svc.cluster.local",
				ReportsServerSkipTLS: true, // should fallback to default
				KubernetesURL:        "https://kubernetes.default.svc",
				KubernetesSkipTLS:    true,
				LogLevel:             "info",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment variables
			for k, v := range tt.envs {
				os.Setenv(k, v)
			}
			defer func() {
				// Unset environment variables after test
				for k := range tt.envs {
					os.Unsetenv(k)
				}
			}()

			cfg := Load()

			if cfg.Port != tt.expected.Port {
				t.Errorf("Expected Port to be %d, got %d", tt.expected.Port, cfg.Port)
			}
			if cfg.ReportsServerURL != tt.expected.ReportsServerURL {
				t.Errorf("Expected ReportsServerURL to be '%s', got '%s'", tt.expected.ReportsServerURL, cfg.ReportsServerURL)
			}
			if cfg.ReportsServerSkipTLS != tt.expected.ReportsServerSkipTLS {
				t.Errorf("Expected ReportsServerSkipTLS to be %t, got %t", tt.expected.ReportsServerSkipTLS, cfg.ReportsServerSkipTLS)
			}
		})
	}

}

func TestHelperFunctions(t *testing.T) {
	t.Run("getEnvInt with valid values", func(t *testing.T) {
		os.Setenv("TEST_INT", "123")
		defer os.Unsetenv("TEST_INT")

		value := getEnvInt("TEST_INT", 456)
		if value != 123 {
			t.Errorf("Expected 123, got %d", value)
		}

	})

}
