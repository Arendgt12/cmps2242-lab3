package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlers(t *testing.T) {
	// Table-driven test cases
	tests := []struct {
		name           string
		handler        http.HandlerFunc
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "Home Handler",
			handler:        homeHandler,
			expectedStatus: http.StatusOK,
			expectedBody:   "Welcome to the Shapes API",
		},
		{
			name:           "Health Handler",
			handler:        healthHandler,
			expectedStatus: http.StatusOK,
			expectedBody:   "Server is running",
		},
		{
			name:           "About Handler",
			handler:        aboutHandler,
			expectedStatus: http.StatusOK,
			expectedBody:   "Jael Johnson",
		},
		{
			name:           "Time Handler",
			handler:        timeHandler,
			expectedStatus: http.StatusOK,
			expectedBody:   "Current server time",
		},
		{
			name:           "Quote Handler",
			handler:        quoteHandler,
			expectedStatus: http.StatusOK,
			expectedBody:   " - ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)

			rr := httptest.NewRecorder()

			tt.handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("%s: got status %v, expected %v", tt.name, rr.Code, tt.expectedStatus)
			}

			if !strings.Contains(rr.Body.String(), tt.expectedBody) {
				t.Errorf("%s: got body %q, expected to contain %q", tt.name, rr.Body.String(), tt.expectedBody)
			}
		})
	}
}
