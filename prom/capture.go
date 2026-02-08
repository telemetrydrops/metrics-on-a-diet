package main

import (
	"net/http"
)

// responseCapture wraps http.ResponseWriter to capture bytes written
type responseCapture struct {
	http.ResponseWriter
	bytesWritten int
}

// Write captures the number of bytes written to the response
func (r *responseCapture) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.bytesWritten += n
	return n, err
}

// newCaptureHandler wraps an HTTP handler to measure response size
func newCaptureHandler(h http.Handler) (*responseCapture, http.Handler) {
	capture := &responseCapture{}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capture.ResponseWriter = w
		capture.bytesWritten = 0
		h.ServeHTTP(capture, r)
	})

	return capture, handler
}
