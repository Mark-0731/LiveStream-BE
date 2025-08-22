package controllers

import (
	"live-be/models"
	"live-be/request"
	"live-be/services"
	"live-be/utils"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ChatController struct {
	chatService *services.ChatService
}

func NewChatController() *ChatController {
	return &ChatController{
		chatService: services.NewChatService(),
	}
}

// SendChatMessage sends a regular chat message
func (cc *ChatController) SendChatMessage(c *gin.Context) {
	var req request.SendChatMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInvalidInput, "Invalid request data", 400))
		return
	}

	// Validate required fields
	if req.StreamID == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "is required"})
		return
	}
	if req.Message == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"message": "is required"})
		return
	}
	if req.Username == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"username": "is required"})
		return
	}

	// Get user info from context (optional - can be anonymous)
	userID := c.GetString("user_id")
	userRole := c.GetString("user_role")

	// Convert to pointers for optional parameters
	var userIDPtr, userRolePtr *string
	if userID != "" {
		userIDPtr = &userID
	}
	if userRole != "" {
		userRolePtr = &userRole
	}

	// Send the chat message
	chat, err := cc.chatService.SendChatMessage(&req, userIDPtr, userRolePtr)
	if err != nil {
		// Handle specific error types
		switch {
		case err.Error() == "stream not found":
			utils.RespondWithAPIError(c, utils.ErrResourceNotFoundError("Stream"))
		case err.Error() == "stream is not live":
			utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrResourceConflict, "Stream is not currently live", 409))
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	// Convert to response format
	response := map[string]interface{}{
		"message_id": chat.ID.Hex(),
		"stream_id":  chat.StreamID.Hex(),
		"username":   chat.Username,
		"message":    chat.Message,
		"chat_type":  string(chat.ChatType),
		"timestamp":  chat.CreatedAt,
	}

	utils.RespondWithSuccess(c, 201, "Message sent successfully", response)
}

// GetChatHistory retrieves chat history for a stream
func (cc *ChatController) GetChatHistory(c *gin.Context) {
	streamID := c.Param("stream_id")
	if streamID == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "is required"})
		return
	}

	// Parse pagination parameters
	page := 1
	limit := 50
	before := c.Query("before")
	after := c.Query("after")

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		} else {
			utils.RespondWithValidationError(c, "Validation failed", map[string]string{"page": "must be a positive integer"})
			return
		}
	}

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		} else {
			utils.RespondWithValidationError(c, "Validation failed", map[string]string{"limit": "must be between 1 and 100"})
			return
		}
	}

	// Get chat history
	history, err := cc.chatService.GetChatHistory(streamID, page, limit, before, after)
	if err != nil {
		// Handle specific error types
		switch {
		case err.Error() == "invalid stream ID":
			utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "invalid format"})
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	// Create pagination metadata
	meta := utils.CalculatePagination(history.Total, page, limit)
	utils.RespondWithPaginatedSuccess(c, 200, "Chat history retrieved successfully", history.Messages, meta)
}

// DeleteChatMessage deletes/moderates a chat message
func (cc *ChatController) DeleteChatMessage(c *gin.Context) {
	messageID := c.Param("message_id")
	if messageID == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"message_id": "is required"})
		return
	}

	userID := c.GetString("user_id")
	userRole := c.GetString("user_role")
	if userID == "" {
		utils.RespondWithAPIError(c, utils.ErrUnauthorizedError())
		return
	}

	var req request.DeleteChatMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// If no body provided, use empty reason
		req.Reason = ""
	}

	// Convert user ID
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"user_id": "invalid format"})
		return
	}

	// Delete the message
	err = cc.chatService.DeleteChatMessage(messageID, userObjID, models.UserRole(userRole), req.Reason)
	if err != nil {
		// Handle specific error types
		switch {
		case strings.Contains(err.Error(), "message not found"):
			utils.RespondWithAPIError(c, utils.ErrResourceNotFoundError("Message"))
		case strings.Contains(err.Error(), "insufficient permissions"):
			utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrForbidden, "You don't have permission to delete this message", 403))
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	utils.RespondWithSuccess(c, 200, "Message deleted successfully", nil)
}

// GetChatStats gets chat statistics for a stream
func (cc *ChatController) GetChatStats(c *gin.Context) {
	streamID := c.Param("stream_id")
	if streamID == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "is required"})
		return
	}

	// Parse time frame parameter (in minutes)
	timeFrame := 0 // 0 means all time
	if tf := c.Query("timeframe"); tf != "" {
		if parsed, err := strconv.Atoi(tf); err == nil && parsed > 0 {
			timeFrame = parsed
		} else {
			utils.RespondWithValidationError(c, "Validation failed", map[string]string{"timeframe": "must be a positive integer"})
			return
		}
	}

	// Get chat statistics
	stats, err := cc.chatService.GetChatStats(streamID, timeFrame)
	if err != nil {
		utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		return
	}

	utils.RespondWithSuccess(c, 200, "Chat statistics retrieved successfully", stats)
}

// SendSystemMessage sends a system message (admin/streamer only)
func (cc *ChatController) SendSystemMessage(c *gin.Context) {
	streamID := c.Param("stream_id")
	if streamID == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "is required"})
		return
	}

	var req struct {
		Message string `json:"message" binding:"required,min=1,max=200"`
		Type    string `json:"type" binding:"required,oneof=info warning error"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInvalidInput, "Invalid request data", 400))
		return
	}

	// Validate required fields
	if req.Message == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"message": "is required"})
		return
	}
	if req.Type == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"type": "is required"})
		return
	}

	// Send system message
	err := cc.chatService.SendSystemMessage(streamID, req.Message, req.Type)
	if err != nil {
		utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		return
	}

	utils.RespondWithSuccess(c, 200, "System message sent successfully", nil)
}

// GetLiveChatMessages gets recent chat messages for live display (WebSocket alternative)
func (cc *ChatController) GetLiveChatMessages(c *gin.Context) {
	streamID := c.Param("stream_id")
	if streamID == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "is required"})
		return
	}

	// Get the last message ID from query for incremental updates
	after := c.Query("after")

	// Get recent messages (last 50 messages or after specific message)
	history, err := cc.chatService.GetChatHistory(streamID, 1, 50, "", after)
	if err != nil {
		utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		return
	}

	utils.RespondWithSuccess(c, 200, "Live chat messages retrieved successfully", history.Messages)
}
