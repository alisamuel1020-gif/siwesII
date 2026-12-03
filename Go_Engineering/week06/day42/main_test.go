package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSecurityMiddleware(t *testing.T) {
	handler := securityMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Test successful"))
	}))

	request := httptest.NewRequest(http.MethodGet, "/employees", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("Expected X-Content-Type-Options header to be nosniff")
	}

	if recorder.Header().Get("X-Frame-Options") != "DENY" {
		t.Error("Expected X-Frame-Options header to be DENY")
	}

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestLoggingMiddleware(t *testing.T) {
	handler := loggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Handler reached"))
	}))

	request := httptest.NewRequest(http.MethodGet, "/employees", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	if recorder.Body.String() != "Handler reached" {
		t.Errorf("Expected body %q, got %q",
			"Handler reached", recorder.Body.String())
	}
}

func TestGetEmployeesHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/employees", nil)
	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	var result []Employee

	err := json.NewDecoder(recorder.Body).Decode(&result)
	if err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(result) == 0 {
		t.Error("Expected employee records, got none")
	}

	if result[0].ID != "EMP001" {
		t.Errorf("Expected EMP001, got %s", result[0].ID)
	}
}

func TestCreateEmployeeHandler(t *testing.T) {
	originalEmployees := append([]Employee(nil), employees...)
	defer func() {
		employees = originalEmployees
	}()

	t.Run("Create employee successfully", func(t *testing.T) {
		body := `{"id":"EMP003","name":"Samuel John","department":"IT","age":28}`

		request := httptest.NewRequest(
			http.MethodPost,
			"/employees",
			strings.NewReader(body),
		)

		recorder := httptest.NewRecorder()

		getEmployeesHandler(recorder, request)

		if recorder.Code != http.StatusCreated {
			t.Errorf("Expected status %d, got %d",
				http.StatusCreated, recorder.Code)
		}

		if !strings.Contains(recorder.Body.String(), "EMP003") {
			t.Error("Expected response to contain EMP003")
		}
	})

	t.Run("Reject duplicate employee", func(t *testing.T) {
		body := `{"id":"EMP001","name":"Another Person","department":"IT","age":28}`

		request := httptest.NewRequest(
			http.MethodPost,
			"/employees",
			strings.NewReader(body),
		)

		recorder := httptest.NewRecorder()

		getEmployeesHandler(recorder, request)

		if recorder.Code != http.StatusConflict {
			t.Errorf("Expected status %d, got %d",
				http.StatusConflict, recorder.Code)
		}
	})
}

func TestUpdateEmployeeHandler(t *testing.T) {
	originalEmployees := append([]Employee(nil), employees...)
	defer func() {
		employees = originalEmployees
	}()

	body := `{"name":"Ali Samuel Updated","department":"Software Engineering","age":26}`

	request := httptest.NewRequest(
		http.MethodPut,
		"/employees/EMP001",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	var updatedEmployee Employee

	err := json.NewDecoder(recorder.Body).Decode(&updatedEmployee)
	if err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if updatedEmployee.Name != "Ali Samuel Updated" {
		t.Errorf("Expected updated name, got %s", updatedEmployee.Name)
	}

	if updatedEmployee.Department != "Software Engineering" {
		t.Errorf("Expected updated department, got %s", updatedEmployee.Department)
	}
}

func TestDeleteEmployeeHandler(t *testing.T) {
	originalEmployees := append([]Employee(nil), employees...)
	defer func() {
		employees = originalEmployees
	}()

	request := httptest.NewRequest(
		http.MethodDelete,
		"/employees/EMP001",
		nil,
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Errorf("Expected status %d, got %d",
			http.StatusNoContent, recorder.Code)
	}

	for _, employee := range employees {
		if employee.ID == "EMP001" {
			t.Error("Expected EMP001 to be deleted")
		}
	}
}

func TestGetEmployeeNotFound(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodGet,
		"/employees/UNKNOWN",
		nil,
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d",
			http.StatusNotFound, recorder.Code)
	}
}

func TestCreateEmployeeInvalidJSON(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodPost,
		"/employees",
		strings.NewReader(`{"id": "EMP003", "name":`),
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}
}

func TestCreateEmployeeInvalidDetails(t *testing.T) {
	requestBody := `{
		"id": "EMP003",
		"name": "Samuel John",
		"department": "Engineering",
		"age": 0
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/employees",
		strings.NewReader(requestBody),
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}
}

func TestUpdateEmployeeNotFound(t *testing.T) {
	requestBody := `{
		"name": "Samuel John",
		"department": "Engineering",
		"age": 25
	}`

	request := httptest.NewRequest(
		http.MethodPut,
		"/employees/UNKNOWN",
		strings.NewReader(requestBody),
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d",
			http.StatusNotFound, recorder.Code)
	}
}

func TestDeleteEmployeeNotFound(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodDelete,
		"/employees/UNKNOWN",
		nil,
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d",
			http.StatusNotFound, recorder.Code)
	}
}

func TestUnsupportedMethod(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodPatch,
		"/employees",
		nil,
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d",
			http.StatusMethodNotAllowed, recorder.Code)
	}
}

func TestUpdateEmployeeMissingID(t *testing.T) {
	requestBody := `{
		"name": "Samuel John",
		"department": "Engineering",
		"age": 25
	}`

	request := httptest.NewRequest(
		http.MethodPut,
		"/employees/",
		strings.NewReader(requestBody),
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}
}

func TestUpdateEmployeeInvalidJSON(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodPut,
		"/employees/EMP001",
		strings.NewReader(`{"name": "Samuel",`),
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}
}

func TestUpdateEmployeeInvalidDetails(t *testing.T) {
	requestBody := `{
		"name": "",
		"department": "Engineering",
		"age": 25
	}`

	request := httptest.NewRequest(
		http.MethodPut,
		"/employees/EMP001",
		strings.NewReader(requestBody),
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}
}

func TestGetEmployeeByID(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodGet,
		"/employees/EMP001",
		nil,
	)

	recorder := httptest.NewRecorder()

	getEmployeesHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	var employee Employee

	err := json.NewDecoder(recorder.Body).Decode(&employee)
	if err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if employee.ID != "EMP001" {
		t.Errorf("Expected EMP001, got %s", employee.ID)
	}
}
