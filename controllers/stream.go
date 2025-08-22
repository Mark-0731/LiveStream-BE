package controllers

import (
	"live-be/config"
	"live-be/request"
	"live-be/services"
	"live-be/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type StreamController struct {
	streamService *services.StreamService
}

func NewStreamController() *StreamController {
	return &StreamController{
		streamService: services.NewStreamService(),
	}
}

// GetAllStreams gets all available streams (live and scheduled) for viewers
func (sc *StreamController) GetAllStreams(c *gin.Context) {
	streams, err := sc.streamService.GetLiveStreams()
	if err != nil {
		utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		return
	}

	utils.RespondWithSuccess(c, 200, "Live streams retrieved successfully", streams)
}

// GetStreamByID gets stream details by ID
func (sc *StreamController) GetStreamByID(c *gin.Context) {
	streamID := c.Param("stream_id")
	if streamID == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "is required"})
		return
	}

	stream, err := sc.streamService.GetStreamByID(streamID)
	if err != nil {
		// Handle specific error types
		switch {
		case err.Error() == "stream not found" || err.Error() == "not found":
			utils.RespondWithAPIError(c, utils.ErrResourceNotFoundError("Stream"))
		case err.Error() == "invalid stream ID":
			utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "invalid format"})
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	utils.RespondWithSuccess(c, 200, "Stream retrieved successfully", stream)
}

// GetStreamerStreams gets streams for a specific streamer with pagination
func (sc *StreamController) GetStreamerStreams(c *gin.Context) {
	streamerID := c.GetString("user_id")
	if streamerID == "" {
		utils.RespondWithAPIError(c, utils.ErrUnauthorizedError())
		return
	}

	// Parse pagination parameters
	page := 1
	limit := 10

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

	streams, total, err := sc.streamService.GetStreamerStreams(streamerID, page, limit)
	if err != nil {
		utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		return
	}

	// Create pagination metadata
	meta := utils.CalculatePagination(total, page, limit)
	utils.RespondWithPaginatedSuccess(c, 200, "Streamer streams retrieved successfully", streams, meta)
}

// StartStream starts a stream (after payment verification)
func (sc *StreamController) StartStream(c *gin.Context) {
	streamerID := c.GetString("user_id")
	if streamerID == "" {
		utils.RespondWithAPIError(c, utils.ErrUnauthorizedError())
		return
	}

	var req struct {
		StreamID string `json:"stream_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInvalidInput, "Invalid request data", 400))
		return
	}

	// Validate required fields
	if req.StreamID == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "is required"})
		return
	}

	err := sc.streamService.StartStream(req.StreamID, streamerID)
	if err != nil {
		// Handle specific error types
		switch {
		case err.Error() == "stream not found":
			utils.RespondWithAPIError(c, utils.ErrResourceNotFoundError("Stream"))
		case err.Error() == "stream already live":
			utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrResourceConflict, "Stream is already live", 409))
		case err.Error() == "unauthorized":
			utils.RespondWithAPIError(c, utils.ErrForbiddenError())
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	utils.RespondWithSuccess(c, 200, "Stream started successfully", nil)
}

// StopStream stops a stream
func (sc *StreamController) StopStream(c *gin.Context) {
	streamerID := c.GetString("user_id")
	if streamerID == "" {
		utils.RespondWithAPIError(c, utils.ErrUnauthorizedError())
		return
	}

	var req struct {
		StreamID string `json:"stream_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInvalidInput, "Invalid request data", 400))
		return
	}

	// Validate required fields
	if req.StreamID == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "is required"})
		return
	}

	err := sc.streamService.StopStream(req.StreamID, streamerID)
	if err != nil {
		// Handle specific error types
		switch {
		case err.Error() == "stream not found":
			utils.RespondWithAPIError(c, utils.ErrResourceNotFoundError("Stream"))
		case err.Error() == "stream not live":
			utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrResourceConflict, "Stream is not currently live", 409))
		case err.Error() == "unauthorized":
			utils.RespondWithAPIError(c, utils.ErrForbiddenError())
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	utils.RespondWithSuccess(c, 200, "Stream stopped successfully", nil)
}

// UpdateViewerCount updates viewer count for a stream
func (sc *StreamController) UpdateViewerCount(c *gin.Context) {
	streamID := c.Param("stream_id")
	if streamID == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "is required"})
		return
	}

	var req struct {
		ViewerCount int `json:"viewer_count" binding:"required,min=0"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInvalidInput, "Invalid request data", 400))
		return
	}

	// Additional validation
	if req.ViewerCount < 0 {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"viewer_count": "must be non-negative"})
		return
	}

	err := sc.streamService.UpdateViewerCount(streamID, req.ViewerCount)
	if err != nil {
		// Handle specific error types
		switch {
		case err.Error() == "stream not found":
			utils.RespondWithAPIError(c, utils.ErrResourceNotFoundError("Stream"))
		case err.Error() == "invalid stream ID":
			utils.RespondWithValidationError(c, "Validation failed", map[string]string{"stream_id": "invalid format"})
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	utils.RespondWithSuccess(c, 200, "Viewer count updated successfully", nil)
}

// CreateStream creates a new stream with complete data
func (sc *StreamController) CreateStream(c *gin.Context) {
	streamerID := c.GetString("user_id")
	if streamerID == "" {
		utils.RespondWithAPIError(c, utils.ErrUnauthorizedError())
		return
	}

	var req request.CreateStreamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInvalidInput, "Invalid request data", 400))
		return
	}

	// Create stream
	stream, err := sc.streamService.CreateStream(streamerID, &req)
	if err != nil {
		// Handle specific error types
		switch {
		case err.Error() == "invalid streamer ID":
			utils.RespondWithValidationError(c, "Validation failed", map[string]string{"streamer_id": "invalid format"})
		case err.Error() == "streamer not found":
			utils.RespondWithAPIError(c, utils.ErrResourceNotFoundError("Streamer"))
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	// Generate streaming URLs
	streamingURLs := config.MediaMTX.GenerateStreamingURLs(stream.StreamKey)

	// Complete response with all data needed by frontend
	response := map[string]any{
		"stream":         stream,
		"streaming_urls": streamingURLs,
		"obs_setup": map[string]string{
			"server":     "rtmp://localhost:1935",
			"stream_key": stream.StreamKey,
		},
		"viewer_urls": map[string]string{
			"hls":    streamingURLs["hls_play"],
			"rtsp":   streamingURLs["rtsp_play"],
			"webrtc": streamingURLs["webrtc_play"],
		},
		"instructions": "Use OBS with the server and stream key above. Share viewer URLs with your audience.",
	}

	utils.RespondWithSuccess(c, 201, "Stream created successfully with all streaming data", response)
}

// Removed complex MediaMTX controller methods - simplified for frontend
