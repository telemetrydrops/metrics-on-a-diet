package main

import (
	"io"
	"net/http"
	"sync"
)

// CaptureServer is an HTTP server that captures request body sizes
type CaptureServer struct {
	mu              sync.Mutex
	lastProtoSize   int
	lastJSONSize    int
	totalProtoBytes int
	totalJSONBytes  int
	exportCount     int
}

// NewCaptureServer creates a new capture server
func NewCaptureServer() *CaptureServer {
	return &CaptureServer{}
}

// ProtoHandler handles OTLP protobuf requests (Content-Type: application/x-protobuf)
func (s *CaptureServer) ProtoHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		s.mu.Lock()
		s.lastProtoSize = len(body)
		s.totalProtoBytes += len(body)
		s.mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}
}

// JSONHandler handles OTLP JSON requests (Content-Type: application/json)
func (s *CaptureServer) JSONHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		s.mu.Lock()
		s.lastJSONSize = len(body)
		s.totalJSONBytes += len(body)
		s.exportCount++
		s.mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}
}

// Stats returns the current capture statistics
func (s *CaptureServer) Stats() (lastProto, lastJSON, totalProto, totalJSON, count int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastProtoSize, s.lastJSONSize, s.totalProtoBytes, s.totalJSONBytes, s.exportCount
}

// Reset clears all statistics
func (s *CaptureServer) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastProtoSize = 0
	s.lastJSONSize = 0
	s.totalProtoBytes = 0
	s.totalJSONBytes = 0
	s.exportCount = 0
}
