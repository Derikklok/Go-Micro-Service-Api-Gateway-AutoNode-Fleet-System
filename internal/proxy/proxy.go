package proxy

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sony/gobreaker"
)

// OptimizedTransport provides a shared high-performance transport for all proxies
var OptimizedTransport = &http.Transport{
	Proxy: http.ProxyFromEnvironment,
	DialContext: (&net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          100,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
	MaxIdleConnsPerHost:   10,
	TLSClientConfig:       &tls.Config{InsecureSkipVerify: true},
}

func ProxyHandler(target string) gin.HandlerFunc {
	remote, _ := url.Parse(target)

	// Circuit Breaker configuration
	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        "Proxy to " + target,
		MaxRequests: 3,
		Interval:    5 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= 5 && failureRatio >= 0.6
		},
	})

	proxy := httputil.NewSingleHostReverseProxy(remote)
	proxy.Transport = OptimizedTransport

	proxy.Director = func(req *http.Request) {
		req.Header.Add("X-Forwarded-Host", req.Host)
		req.Header.Add("X-Origin-Host", remote.Host)
		req.Host = remote.Host
		req.URL.Scheme = remote.Scheme
		req.URL.Host = remote.Host
	}

	return func(c *gin.Context) {
		// Wrap the proxy call in a circuit breaker
		_, err := cb.Execute(func() (interface{}, error) {
			proxy.ServeHTTP(c.Writer, c.Request)
			return nil, nil // Error handling in ReverseProxy is handled by ErrorHandler
		})

		if err != nil {
			if err == gobreaker.ErrOpenState {
				c.JSON(http.StatusServiceUnavailable, gin.H{
					"error": "Service is temporarily unavailable (Circuit Breaker open)",
				})
			}
		}
	}
}
