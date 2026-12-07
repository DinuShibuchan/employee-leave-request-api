package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"leave-management-api/models"
	"leave-management-api/routes"
	"leave-management-api/storage"
)

func setupTestRouter() (*gin.Engine, *storage.LeaveStore) {
	gin.SetMode(gin.TestMode)
	store := storage.NewLeaveStore()
	router := routes.SetupRouter(store)
	return router, store
}

func futureDate(daysFromNow int) string {
	return time.Now().AddDate(0, 0, daysFromNow).Format(models.DateLayout)
}

func createSamplePayload(startOffset, endOffset int) map[string]any {
	return map[string]any{
		"employee_id":    "EMP-101",
		"employee_name":  "Aarav Sharma",
		"employee_email": "aarav.sharma@company.com",
		"department":     "Engineering",
		"leave_type":     "Annual",
		"start_date":     futureDate(startOffset),
		"end_date":       futureDate(endOffset),
		"reason":         "Family vacation out of town",
	}
}

func performRequest(router *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		switch v := body.(type) {
		case string:
			buf.WriteString(v)
		default:
			_ = json.NewEncoder(&buf).Encode(v)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestCreateLeaveRequest_Success(t *testing.T) {
	router, _ := setupTestRouter()

	payload := createSamplePayload(1, 3)
	w := performRequest(router, http.MethodPost, "/leave-requests", payload)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Message      string              `json:"message"`
		LeaveRequest models.LeaveRequest `json:"leave_request"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.LeaveRequest.ID == "" {
		t.Error("expected generated ID, got empty string")
	}
	if resp.LeaveRequest.Status != models.StatusPending {
		t.Errorf("expected status %q, got %q", models.StatusPending, resp.LeaveRequest.Status)
	}
	if resp.LeaveRequest.TotalDays != 3 {
		t.Errorf("expected total_days 3, got %d", resp.LeaveRequest.TotalDays)
	}
}

func TestCreateLeaveRequest_ValidationErrors(t *testing.T) {
	router, _ := setupTestRouter()

	tests := []struct {
		name    string
		payload any
	}{
		{
			name:    "malformed JSON",
			payload: `{"employee_id": "EMP-101",`,
		},
		{
			name:    "missing required fields",
			payload: map[string]any{"employee_id": "EMP-101"},
		},
		{
			name: "invalid email",
			payload: func() map[string]any {
				p := createSamplePayload(1, 2)
				p["employee_email"] = "not-an-email"
				return p
			}(),
		},
		{
			name: "invalid leave type",
			payload: func() map[string]any {
				p := createSamplePayload(1, 2)
				p["leave_type"] = "Sabbatical"
				return p
			}(),
		},
		{
			name: "invalid date format",
			payload: func() map[string]any {
				p := createSamplePayload(1, 2)
				p["start_date"] = "12-10-2026"
				return p
			}(),
		},
		{
			name:    "start_date in the past",
			payload: createSamplePayload(-2, 1),
		},
		{
			name:    "end_date before start_date",
			payload: createSamplePayload(5, 2),
		},
		{
			name: "whitespace only reason",
			payload: func() map[string]any {
				p := createSamplePayload(1, 2)
				p["reason"] = "     "
				return p
			}(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := performRequest(router, http.MethodPost, "/leave-requests", tc.payload)
			if w.Code != http.StatusBadRequest {
				t.Errorf("expected status 400, got %d: %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestGetAllLeaveRequests(t *testing.T) {
	router, _ := setupTestRouter()

	// Empty initially
	w := performRequest(router, http.MethodGet, "/leave-requests", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	// Create two requests
	performRequest(router, http.MethodPost, "/leave-requests", createSamplePayload(1, 2))
	performRequest(router, http.MethodPost, "/leave-requests", createSamplePayload(3, 4))

	w = performRequest(router, http.MethodGet, "/leave-requests", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Count         int                   `json:"count"`
		LeaveRequests []models.LeaveRequest `json:"leave_requests"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.Count != 2 || len(resp.LeaveRequests) != 2 {
		t.Errorf("expected 2 leave requests, got count=%d len=%d", resp.Count, len(resp.LeaveRequests))
	}
}

func TestGetLeaveRequestByID(t *testing.T) {
	router, _ := setupTestRouter()

	createResp := performRequest(router, http.MethodPost, "/leave-requests", createSamplePayload(1, 1))
	var created struct {
		LeaveRequest models.LeaveRequest `json:"leave_request"`
	}
	_ = json.Unmarshal(createResp.Body.Bytes(), &created)

	// Valid ID
	w := performRequest(router, http.MethodGet, "/leave-requests/"+created.LeaveRequest.ID, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var fetched struct {
		LeaveRequest models.LeaveRequest `json:"leave_request"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &fetched); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if fetched.LeaveRequest.ID != created.LeaveRequest.ID {
		t.Errorf("expected ID %q, got %q", created.LeaveRequest.ID, fetched.LeaveRequest.ID)
	}

	// Not found ID
	wNotFound := performRequest(router, http.MethodGet, "/leave-requests/non-existent-id", nil)
	if wNotFound.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", wNotFound.Code)
	}
}

func TestGetLeaveRequestsByStatus(t *testing.T) {
	router, _ := setupTestRouter()

	performRequest(router, http.MethodPost, "/leave-requests", createSamplePayload(1, 2))

	// Case-insensitive "pending"
	w := performRequest(router, http.MethodGet, "/leave-requests/status/pending", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Status        string                `json:"status"`
		Count         int                   `json:"count"`
		LeaveRequests []models.LeaveRequest `json:"leave_requests"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp.Status != models.StatusPending || resp.Count != 1 {
		t.Errorf("expected status=Pending and count=1, got status=%q count=%d", resp.Status, resp.Count)
	}

	// Valid status with zero matches
	wApproved := performRequest(router, http.MethodGet, "/leave-requests/status/Approved", nil)
	if wApproved.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", wApproved.Code)
	}
	var approvedResp struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(wApproved.Body.Bytes(), &approvedResp)
	if approvedResp.Count != 0 {
		t.Errorf("expected count=0 for Approved, got %d", approvedResp.Count)
	}

	// Invalid status
	wInvalid := performRequest(router, http.MethodGet, "/leave-requests/status/Unknown", nil)
	if wInvalid.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 for invalid status, got %d", wInvalid.Code)
	}
}
