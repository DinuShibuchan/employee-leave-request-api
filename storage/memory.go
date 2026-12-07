package storage

import (
	"sync"

	"leave-management-api/models"
)

// LeaveStore provides thread-safe in-memory storage for leave requests using a slice.
type LeaveStore struct {
	mu       sync.RWMutex
	requests []models.LeaveRequest
}

// NewLeaveStore creates a new initialized LeaveStore.
func NewLeaveStore() *LeaveStore {
	return &LeaveStore{
		requests: make([]models.LeaveRequest, 0),
	}
}

// Add appends a new leave request to the in-memory slice.
func (s *LeaveStore) Add(req models.LeaveRequest) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, req)
}

// GetAll returns a copy of all stored leave requests.
func (s *LeaveStore) GetAll() []models.LeaveRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.LeaveRequest, len(s.requests))
	copy(result, s.requests)
	return result
}

// GetByID finds a leave request by its unique ID.
func (s *LeaveStore) GetByID(id string) (models.LeaveRequest, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, req := range s.requests {
		if req.ID == id {
			return req, true
		}
	}
	return models.LeaveRequest{}, false
}

// GetByStatus returns all leave requests matching the given status.
func (s *LeaveStore) GetByStatus(status string) []models.LeaveRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := make([]models.LeaveRequest, 0)
	for _, req := range s.requests {
		if req.Status == status {
			filtered = append(filtered, req)
		}
	}
	return filtered
}
