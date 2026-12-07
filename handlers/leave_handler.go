package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"leave-management-api/models"
	"leave-management-api/storage"
)

// LeaveHandler handles HTTP requests for employee leave management.
type LeaveHandler struct {
	store *storage.LeaveStore
}

// NewLeaveHandler creates a new LeaveHandler with the given store.
func NewLeaveHandler(store *storage.LeaveStore) *LeaveHandler {
	return &LeaveHandler{store: store}
}

// CreateLeaveRequest handles POST /leave-requests.
func (h *LeaveHandler) CreateLeaveRequest(c *gin.Context) {
	var input models.CreateLeaveRequestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Validation failed",
			Details: formatBindingErrors(err),
		})
		return
	}

	// Additional validation beyond struct tags (whitespace trimming & date range checks)
	if validationErrs := validateBusinessRules(&input); len(validationErrs) > 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Validation failed",
			Details: validationErrs,
		})
		return
	}

	startDate, _ := time.Parse(models.DateLayout, input.StartDate)
	endDate, _ := time.Parse(models.DateLayout, input.EndDate)
	totalDays := int(endDate.Sub(startDate).Hours()/24) + 1

	leaveReq := models.LeaveRequest{
		ID:            uuid.NewString(),
		EmployeeID:    input.EmployeeID,
		EmployeeName:  input.EmployeeName,
		EmployeeEmail: input.EmployeeEmail,
		Department:    input.Department,
		LeaveType:     input.LeaveType,
		StartDate:     input.StartDate,
		EndDate:       input.EndDate,
		TotalDays:     totalDays,
		Reason:        input.Reason,
		Status:        models.StatusPending,
		CreatedAt:     time.Now().UTC(),
	}

	h.store.Add(leaveReq)

	c.JSON(http.StatusCreated, gin.H{
		"message":       "Leave request submitted successfully",
		"leave_request": leaveReq,
	})
}

// GetAllLeaveRequests handles GET /leave-requests.
func (h *LeaveHandler) GetAllLeaveRequests(c *gin.Context) {
	requests := h.store.GetAll()
	c.JSON(http.StatusOK, gin.H{
		"count":          len(requests),
		"leave_requests": requests,
	})
}

// GetLeaveRequestByID handles GET /leave-requests/:id.
func (h *LeaveHandler) GetLeaveRequestByID(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Leave request ID is required",
		})
		return
	}

	req, found := h.store.GetByID(id)
	if !found {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: fmt.Sprintf("Leave request with ID '%s' not found", id),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"leave_request": req,
	})
}

// GetLeaveRequestsByStatus handles GET /leave-requests/status/:status.
func (h *LeaveHandler) GetLeaveRequestsByStatus(c *gin.Context) {
	rawStatus := c.Param("status")
	status, valid := models.NormalizeStatus(rawStatus)
	if !valid {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   fmt.Sprintf("Invalid status '%s'", rawStatus),
			Details: "Allowed statuses: Pending, Approved, Rejected, Cancelled",
		})
		return
	}

	requests := h.store.GetByStatus(status)
	c.JSON(http.StatusOK, gin.H{
		"status":         status,
		"count":          len(requests),
		"leave_requests": requests,
	})
}

// validateBusinessRules performs trimming and custom validation not covered by struct tags.
func validateBusinessRules(input *models.CreateLeaveRequestInput) map[string]string {
	errs := make(map[string]string)

	input.EmployeeID = strings.TrimSpace(input.EmployeeID)
	input.EmployeeName = strings.TrimSpace(input.EmployeeName)
	input.EmployeeEmail = strings.TrimSpace(input.EmployeeEmail)
	input.Department = strings.TrimSpace(input.Department)
	input.Reason = strings.TrimSpace(input.Reason)

	if len(input.EmployeeID) < 2 {
		errs["employee_id"] = "employee_id must be at least 2 non-whitespace characters"
	}
	if len(input.EmployeeName) < 2 {
		errs["employee_name"] = "employee_name must be at least 2 non-whitespace characters"
	}
	if len(input.Department) < 2 {
		errs["department"] = "department must be at least 2 non-whitespace characters"
	}
	if len(input.Reason) < 5 {
		errs["reason"] = "reason must be at least 5 non-whitespace characters"
	}

	startDate, errStart := time.Parse(models.DateLayout, input.StartDate)
	endDate, errEnd := time.Parse(models.DateLayout, input.EndDate)
	if errStart == nil && errEnd == nil {
		todayStr := time.Now().Format(models.DateLayout)
		today, _ := time.Parse(models.DateLayout, todayStr)

		if startDate.Before(today) {
			errs["start_date"] = "start_date cannot be in the past"
		}
		if endDate.Before(startDate) {
			errs["end_date"] = "end_date must be on or after start_date"
		}
	}

	return errs
}

// formatBindingErrors converts Gin/validator binding errors into readable field messages.
func formatBindingErrors(err error) any {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		fieldErrors := make(map[string]string, len(validationErrs))
		for _, fe := range validationErrs {
			field := toSnakeCase(fe.Field())
			fieldErrors[field] = validationMessage(fe)
		}
		return fieldErrors
	}
	return err.Error()
}

func validationMessage(fe validator.FieldError) string {
	field := toSnakeCase(fe.Field())
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, fe.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of [%s]", field, fe.Param())
	case "datetime":
		return fmt.Sprintf("%s must be in YYYY-MM-DD format", field)
	default:
		return fmt.Sprintf("%s failed validation (%s)", field, fe.Tag())
	}
}

func toSnakeCase(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				prev := s[i-1]
				isNextLower := i+1 < len(s) && s[i+1] >= 'a' && s[i+1] <= 'z'
				if (prev >= 'a' && prev <= 'z') || isNextLower {
					b.WriteByte('_')
				}
			}
			b.WriteRune(r + ('a' - 'A'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
