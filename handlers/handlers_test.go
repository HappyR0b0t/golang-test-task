package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type MockDataStore struct {
	MockSaveNumberAndGetAll func(number int) ([]int, error)
}

func (m *MockDataStore) SaveNumberAndGetAll(number int) ([]int, error) {
	return m.MockSaveNumberAndGetAll(number)
}

func TestHandleData_Success(t *testing.T) {
	expectedData := []int{10, 20, 30, 42}
	mockStorage := &MockDataStore{
		MockSaveNumberAndGetAll: func(number int) ([]int, error) {
			if number != 42 {
				t.Fatalf("Mock received unexpected number: %d", number)
			}
			return expectedData, nil
		},
	}

	handler := NewHandler(mockStorage)

	requestBody, _ := json.Marshal(RequestData{Number: 42})
	req := httptest.NewRequest(http.MethodPost, "/data", bytes.NewReader(requestBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	handler.HandleData(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var response ResponseData
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Fatalf("Could not decode response body: %v", err)
	}

	if len(response.Data) != len(expectedData) {
		t.Fatalf("Expected data length %d, got %d", len(expectedData), len(response.Data))
	}

	for i, v := range response.Data {
		if v != expectedData[i] {
			t.Errorf("Mismatched data at index %d: got %d want %d", i, v, expectedData[i])
		}
	}
}

func TestHandleData_DBError(t *testing.T) {
	mockError := errors.New("simulated database connection failure")
	mockStorage := &MockDataStore{
		MockSaveNumberAndGetAll: func(number int) ([]int, error) {
			return nil, mockError
		},
	}

	handler := NewHandler(mockStorage)

	requestBody, _ := json.Marshal(RequestData{Number: 100})
	req := httptest.NewRequest(http.MethodPost, "/data", bytes.NewReader(requestBody))

	rr := httptest.NewRecorder()

	handler.HandleData(rr, req)

	if status := rr.Code; status != http.StatusInternalServerError {
		t.Errorf("Handler returned wrong status code: got %v want %v",
			status, http.StatusInternalServerError)
	}
	expectedBody := "Database operation error"
	if !bytes.Contains(rr.Body.Bytes(), []byte(expectedBody)) {
		t.Errorf("Expected body to contain '%s', got '%s'", expectedBody, rr.Body.String())
	}
}

func TestHandleData_InvalidJSON(t *testing.T) {
	mockStorage := &MockDataStore{}
	handler := NewHandler(mockStorage)

	invalidBody := io.NopCloser(bytes.NewBufferString(`{"number": "not_an_int"}`))
	req := httptest.NewRequest(http.MethodPost, "/data", invalidBody)

	rr := httptest.NewRecorder()

	handler.HandleData(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("Handler returned wrong status code: got %v want %v",
			status, http.StatusBadRequest)
	}
}

func TestHandleData_WrongMethod(t *testing.T) {
	mockStorage := &MockDataStore{}
	handler := NewHandler(mockStorage)

	req := httptest.NewRequest(http.MethodGet, "/data", nil)

	rr := httptest.NewRecorder()

	handler.HandleData(rr, req)

	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("Handler returned wrong status code: got %v want %v",
			status, http.StatusMethodNotAllowed)
	}
}
