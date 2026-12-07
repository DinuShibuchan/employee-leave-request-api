package models

import (
	"strings"
	"time"
)

// DateLayout defines the expected date format (YYYY-MM-DD) for leave requests.
const DateLayout = "2006-01-02"

// Allowed leave statuses.
const (
	StatusPending   = "Pending"
	StatusApproved  = "Approved"
	StatusRejected  = "Rejected"
	StatusCancelled = "Cancelled"
)

// ValidStatuses maps lowercase status names to their canonical representation.
var ValidStatuses = map[string]string{
	"pending":   StatusPending,
	"approved":  StatusApproved,
	"rejected":  StatusRejected,
	"cancelled": StatusCancelled,
}

// NormalizeStatus validates and returns the canonical leave status.
func NormalizeStatus(status string) (string, bool) {
	canonical, ok := ValidStatuses[strings.ToLower(strings.TrimSpace(status))]
	return canonical, ok
}

// CreateLeaveRequestInput represents the JSON payload for submitting a new leave request.
type CreateLeaveRequestInput struct {
	EmployeeID    string `json:"employee_id" binding:"required,min=2,max=50"`
	EmployeeName  string `json:"employee_name" binding:"required,min=2,max=100"`
	EmployeeEmail string `json:"employee_email" binding:"required,email"`
	Department    string `json:"department" binding:"required,min=2,max=100"`
	LeaveType     string `json:"leave_type" binding:"required,oneof=Annual Sick Casual Maternity Paternity Unpaid"`
	StartDate     string `json:"start_date" binding:"required,datetime=2006-01-02"`
	EndDate       string `json:"end_date" binding:"required,datetime=2006-01-02"`
	Reason        string `json:"reason" binding:"required,min=5,max=500"`
}

// LeaveRequest represents a stored employee leave request.
type LeaveRequest struct {
	ID            string    `json:"id"`
	EmployeeID    string    `json:"employee_id"`
	EmployeeName  string    `json:"employee_name"`
	EmployeeEmail string    `json:"employee_email"`
	Department    string    `json:"department"`
	LeaveType     string    `json:"leave_type"`
	StartDate     string    `json:"start_date"`
	EndDate       string    `json:"end_date"`
	TotalDays     int       `json:"total_days"`
	Reason        string    `json:"reason"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// ErrorResponse represents a structured API error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Details any    `json:"details,omitempty"`
}
