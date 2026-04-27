package main

import (
	"context"
	"crypto/tls"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/net/http2"
)

type Upstream struct {
	HTTPURL *url.URL
	GRPCURL *url.URL
	Alive   bool
	mu      sync.RWMutex
}

func (u *Upstream) IsAlive() bool {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.Alive
}

func (u *Upstream) SetAlive(alive bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.Alive != alive {
		log.Printf("Upstream %s state changed to %v", u.HTTPURL.String(), alive)
	}
	u.Alive = alive
}

type Balancer struct {
	upstreams []*Upstream
	current   uint64
}

func NewBalancer(httpAddrs, grpcAddrs []string) *Balancer {
	var upstreams []*Upstream
	for i := range httpAddrs {
		httpURL, _ := url.Parse("http://" + httpAddrs[i])
		grpcURL, _ := url.Parse("http://" + grpcAddrs[i]) // gRPC over h2c
		upstreams = append(upstreams, &Upstream{
			HTTPURL: httpURL,
			GRPCURL: grpcURL,
			Alive:   true,
		})
	}
	b := &Balancer{upstreams: upstreams}
	go b.healthCheckLoop()
	return b
}

func (b *Balancer) healthCheckLoop() {
	client := http.Client{
		Timeout: 2 * time.Second,
	}
	for {
		for _, u := range b.upstreams {
			resp, err := client.Get(u.HTTPURL.String() + "/health")
			if err != nil || resp.StatusCode != http.StatusOK {
				u.SetAlive(false)
			} else {
				u.SetAlive(true)
			}
			if resp != nil {
				resp.Body.Close()
			}
		}
		time.Sleep(5 * time.Second)
	}
}

func (b *Balancer) NextUpstream() *Upstream {
	// Round robin
	for i := 0; i < len(b.upstreams); i++ {
		idx := atomic.AddUint64(&b.current, 1) % uint64(len(b.upstreams))
		u := b.upstreams[idx]
		if u.IsAlive() {
			return u
		}
	}
	return nil
}

func (b *Balancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	u := b.NextUpstream()
	if u == nil {
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	isGRPC := r.ProtoMajor == 2 && strings.HasPrefix(r.Header.Get("Content-Type"), "application/grpc")

	var targetURL *url.URL
	if isGRPC {
		targetURL = u.GRPCURL
	} else {
		targetURL = u.HTTPURL
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	
	// Configure timeout for the proxy
	proxy.Transport = &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   2 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	if isGRPC {
		// Use h2c for gRPC upstream
		proxy.Transport = &http2.Transport{
			AllowHTTP: true,
			DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
				var d net.Dialer
				d.Timeout = 2 * time.Second
				return d.DialContext(ctx, network, addr)
			},
		}
	}

	// Modify the request to handle timeouts
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	r = r.WithContext(ctx)

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("Proxy error to %s: %v", targetURL, err)
		u.SetAlive(false) // Circuit breaker
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
	}

	proxy.ServeHTTP(w, r)
}

func main() {
	httpUpstreamsStr := os.Getenv("UPSTREAMS_HTTP")
	grpcUpstreamsStr := os.Getenv("UPSTREAMS_GRPC")

	if httpUpstreamsStr == "" || grpcUpstreamsStr == "" {
		log.Fatal("UPSTREAMS_HTTP and UPSTREAMS_GRPC env vars are required")
	}

	httpAddrs := strings.Split(httpUpstreamsStr, ",")
	grpcAddrs := strings.Split(grpcUpstreamsStr, ",")

	if len(httpAddrs) != len(grpcAddrs) {
		log.Fatal("Mismatched number of HTTP and GRPC upstreams")
	}

	balancer := NewBalancer(httpAddrs, grpcAddrs)

	server := &http.Server{
		Addr:    ":443",
		Handler: balancer,
		// Enable HTTP/2 for gRPC
		TLSConfig: &tls.Config{
			NextProtos: []string{"h2", "http/1.1"},
		},
	}

	log.Println("Balancer listening on :443 (HTTPS)")
	// We need certs for HTTPS
	err := server.ListenAndServeTLS("/certs/server.crt", "/certs/server.key")
	if err != nil {
		log.Fatalf("Failed to start balancer: %v", err)
	}
}
