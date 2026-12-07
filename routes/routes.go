package routes

import (
	"github.com/gin-gonic/gin"

	"leave-management-api/handlers"
	"leave-management-api/storage"
)

// SetupRouter configures and returns the Gin engine with all leave management routes.
func SetupRouter(store *storage.LeaveStore) *gin.Engine {
	router := gin.Default()
	leaveHandler := handlers.NewLeaveHandler(store)

	leaveGroup := router.Group("/leave-requests")
	{
		leaveGroup.POST("", leaveHandler.CreateLeaveRequest)
		leaveGroup.GET("", leaveHandler.GetAllLeaveRequests)
		leaveGroup.GET("/status/:status", leaveHandler.GetLeaveRequestsByStatus)
		leaveGroup.GET("/:id", leaveHandler.GetLeaveRequestByID)
	}

	return router
}
