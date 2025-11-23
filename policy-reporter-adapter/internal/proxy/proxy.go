package proxy

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

type Proxy struct {
	reportsServerURL     *url.URL
	kubernetesURL        *url.URL
	reportsServerSkipTLS bool
	kubernetesSkipTLS    bool
	logger               interface{}
}

func New(reportsServerURL string, kubernetesURL string, reportsServerSkipTLS bool, kubernetesSkipTLS bool, logger interface{}) (*Proxy, error) {
	reportsURL, err := url.Parse(reportsServerURL)
	if err != nil {
		return nil, err
	}
	kubernetesURLParsed, err := url.Parse(kubernetesURL)
	if err != nil {
		return nil, err
	}
	return &Proxy{
		reportsServerURL:     reportsURL,
		kubernetesURL:        kubernetesURLParsed,
		reportsServerSkipTLS: reportsServerSkipTLS,
		kubernetesSkipTLS:    kubernetesSkipTLS,
		logger:               logger,
	}, nil
}
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Handle health check endpoints
	if r.URL.Path == "/healthz" {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
		return
	}

	if r.URL.Path == "/readyz" {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Ready"))
		return
	}

	// Proxy logic for API requests
	if p.isPolicyReportRequest(r) {
		// Proxy to Reports Server
		p.forwardToReportsServer(w, r)
	} else {
		p.forwardToKubernetes(w, r)
	}
}

func (p *Proxy) isPolicyReportRequest(r *http.Request) bool {
	path := r.URL.Path
	// Check for Kyverno reports server API paths
	return strings.HasPrefix(path, "/apis/wgpolicyk8s.io/v1alpha2/") ||
		strings.HasPrefix(path, "/apis/openreports.io/v1alpha1/") ||
		strings.HasPrefix(path, "/apis/reports.kyverno.io/v1/")
}

func (p *Proxy) forwardToReportsServer(w http.ResponseWriter, r *http.Request) {
	// Debug logging
	fmt.Printf("DEBUG: Forwarding %s %s to reports server: %s\n", r.Method, r.URL.Path, p.reportsServerURL)

	proxy := httputil.NewSingleHostReverseProxy(p.reportsServerURL)

	// Configure TLS transport if needed
	if p.reportsServerSkipTLS && p.reportsServerURL.Scheme == "https" {
		proxy.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}

	proxy.ServeHTTP(w, r)
}

func (p *Proxy) forwardToKubernetes(w http.ResponseWriter, r *http.Request) {
	// Debug logging
	fmt.Printf("DEBUG: Forwarding %s %s to kubernetes: %s\n", r.Method, r.URL.Path, p.kubernetesURL)

	proxy := httputil.NewSingleHostReverseProxy(p.kubernetesURL)

	// Configure TLS transport if needed
	if p.kubernetesSkipTLS && p.kubernetesURL.Scheme == "https" {
		proxy.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}

	proxy.ServeHTTP(w, r)
}
