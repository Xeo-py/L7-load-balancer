package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

type ServerPool struct {
	backends []*httputil.ReverseProxy
	current  atomic.Uint64
}

func (s *ServerPool) GetNextPeer() *httputil.ReverseProxy {
	if len(s.backends) == 0 {
		return nil
	}
	count := s.current.Add(1)
	count--
	return s.backends[count%uint64(len(s.backends))]
}
func (s *ServerPool) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	nextServer := s.GetNextPeer()
	if nextServer == nil {
		http.Error(w, "Server not available", http.StatusServiceUnavailable)
		return
	}
	nextServer.ServeHTTP(w, r)
}
func main() {
	servers := []string{"http://localhost:8081", "http://localhost:8082", "http://localhost:8083"}
	pool := &ServerPool{}
	for _, server := range servers {
		targetURL, err := url.Parse(server)
		if err != nil {
			log.Fatal(err)
		}
		proxy := httputil.NewSingleHostReverseProxy(targetURL)

		pool.backends = append(pool.backends, proxy)

	}
	log.Println("Server Started")
	err := http.ListenAndServe(":8000", pool)
	if err != nil {
		log.Fatalf("Server failed to start:%v", err)
	}
}
