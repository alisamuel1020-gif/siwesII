package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHomeHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "GET request",
			method:         http.MethodGet,
			expectedStatus: http.StatusOK,
			expectedBody:   "Employee API is running\n",
		},
		{
			name:           "POST request",
			method:         http.MethodPost,
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   "Method not allowed\n",
		},
		{
			name:           "DELETE request",
			method:         http.MethodDelete,
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   "Method not allowed\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, "/", nil)

			recorder := httptest.NewRecorder()

			homeHandler(recorder, request)

			if recorder.Code != test.expectedStatus {
				t.Errorf("Expected status %d, got %d",
					test.expectedStatus, recorder.Code)
			}

			if recorder.Body.String() != test.expectedBody {
				t.Errorf("Expected body %q, got %q",
					test.expectedBody, recorder.Body.String())
			}
		})
	}
}
