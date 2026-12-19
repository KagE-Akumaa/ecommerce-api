// Package server responsible for creating a HTTP-Server
package server

import "net/http"

func NewServer(addr string) *http.Server {
	mux := http.NewServeMux()

	registerRoutes(mux)

	return &http.Server{
		Addr:    addr,
		Handler: mux,
	}
}
